package upload

import (
	"context"
	"errors"
	"fmt"
	"io"
)

type storage struct {
	backend Backend
	cfg     Config
}

var _ Storage = (*storage)(nil)

func newStorage(cfg Config, backend Backend) *storage {
	return &storage{backend: backend, cfg: cfg}
}

// NewStorage creates a storage client with optional startup ping retry.
// ctx bounds the startup ping and its retries.
func NewStorage(ctx context.Context, cfg Config) (Storage, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	backend, err := buildBackend(cfg)
	if err != nil {
		return nil, err
	}
	rm := newRetryManager(cfg.Retry)
	if err := rm.execute(ctx, backend.Ping); err != nil {
		_ = backend.Close()
		return nil, fmt.Errorf("upload ping: %w", err)
	}
	return newStorage(cfg, backend), nil
}

func (s *storage) Upload(ctx context.Context, key string, r io.Reader, opts ...PutOption) error {
	if s == nil || s.backend == nil {
		return ErrNotInitialized
	}
	if err := RejectPathTraversal(key); err != nil {
		return err
	}
	o := applyPutOptions(opts)
	size := o.contentLength
	if err := checkMaxPutBytes(o); err != nil {
		return err
	}
	lr := newLimitedReader(r, o.maxPutBytes)
	var err error
	if o.useMultipart || (size > 0 && size >= s.cfg.Multipart.Threshold) {
		err = uploadInParts(ctx, s.backend, key, lr, size, s.cfg.Multipart)
	} else {
		err = s.backend.Put(ctx, key, lr, size, o.contentType)
	}
	return lr.result(err)
}

func (s *storage) UploadLarge(ctx context.Context, key string, r io.Reader, size int64, opts ...PutOption) error {
	if s == nil || s.backend == nil {
		return ErrNotInitialized
	}
	if err := RejectPathTraversal(key); err != nil {
		return err
	}
	o := applyPutOptions(opts)
	if size <= 0 {
		size = o.contentLength
	}
	if o.maxPutBytes > 0 {
		o.contentLength = size
		if err := checkMaxPutBytes(o); err != nil {
			return err
		}
	}
	lr := newLimitedReader(r, o.maxPutBytes)
	return lr.result(uploadInParts(ctx, s.backend, key, lr, size, s.cfg.Multipart))
}

func (s *storage) Download(ctx context.Context, key string, w io.Writer, opts ...GetOption) error {
	if s == nil || s.backend == nil {
		return ErrNotInitialized
	}
	if err := RejectPathTraversal(key); err != nil {
		return err
	}
	o := applyGetOptions(opts)
	size, err := s.backend.Head(ctx, key)
	if err != nil {
		return err
	}
	if o.useMultipart || size >= s.cfg.Multipart.Threshold {
		return downloadInParts(ctx, s.backend, key, w, size, s.cfg.Multipart)
	}
	return s.backend.Get(ctx, key, w)
}

func (s *storage) DownloadLarge(ctx context.Context, key string, w io.Writer, size int64, opts ...GetOption) error {
	if s == nil || s.backend == nil {
		return ErrNotInitialized
	}
	if err := RejectPathTraversal(key); err != nil {
		return err
	}
	if size <= 0 {
		var err error
		size, err = s.backend.Head(ctx, key)
		if err != nil {
			return err
		}
	}
	return downloadInParts(ctx, s.backend, key, w, size, s.cfg.Multipart)
}

func (s *storage) List(ctx context.Context, prefix string, opts ...ListOption) ([]ObjectInfo, *ListPage, error) {
	if s == nil || s.backend == nil {
		return nil, nil, ErrNotInitialized
	}
	if prefix != "" {
		if err := RejectPathTraversal(prefix); err != nil {
			return nil, nil, err
		}
	}
	return s.backend.List(ctx, prefix, applyListOptions(opts))
}

func (s *storage) Delete(ctx context.Context, key string) error {
	if s == nil || s.backend == nil {
		return ErrNotInitialized
	}
	if err := RejectPathTraversal(key); err != nil {
		return err
	}
	return s.backend.Delete(ctx, key)
}

func checkMaxPutBytes(o putOptions) error {
	if o.maxPutBytes <= 0 {
		return nil
	}
	if o.contentLength > 0 && o.contentLength > o.maxPutBytes {
		return fmt.Errorf("%w: content-length %d exceeds max %d", ErrObjectTooLarge, o.contentLength, o.maxPutBytes)
	}
	return nil
}

// limitedReader enforces WithMaxPutBytes on the bytes actually read, so the limit also holds when
// Content-Length is unknown, zero or wrong. A nil limit (max <= 0) passes the reader through.
type limitedReader struct {
	r        io.Reader
	max      int64
	read     int64
	exceeded bool
}

func newLimitedReader(r io.Reader, maxBytes int64) *limitedReader {
	return &limitedReader{r: r, max: maxBytes}
}

func (l *limitedReader) Read(p []byte) (int, error) {
	if l.max <= 0 {
		return l.r.Read(p)
	}
	if l.exceeded {
		return 0, l.tooLarge()
	}
	// Allow one byte beyond max so that "exactly max" is accepted and "max+1" is detected.
	if remaining := l.max + 1 - l.read; int64(len(p)) > remaining {
		p = p[:remaining]
	}
	n, err := l.r.Read(p)
	l.read += int64(n)
	if l.read > l.max {
		l.exceeded = true
		return n - int(l.read-l.max), l.tooLarge()
	}
	return n, err
}

func (l *limitedReader) tooLarge() error {
	return fmt.Errorf("%w: body exceeds max %d bytes", ErrObjectTooLarge, l.max)
}

// result maps whatever error the backend returned to ErrObjectTooLarge when the limit tripped,
// even if the SDK wrapped or replaced the reader error.
func (l *limitedReader) result(err error) error {
	if l.exceeded && !errors.Is(err, ErrObjectTooLarge) {
		return l.tooLarge()
	}
	return err
}

func (s *storage) PublicURL(key string) string {
	if s == nil || s.backend == nil {
		return ""
	}
	return s.backend.PublicURL(key)
}

func (s *storage) Close() error {
	if s == nil || s.backend == nil {
		return nil
	}
	return s.backend.Close()
}

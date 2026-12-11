package upload

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
)

type countingInfiniteReader struct{ n int64 }

// Read serves an "unbounded" stream, capped at 8 MiB so a missing limit fails the test instead of hanging.
func (r *countingInfiniteReader) Read(p []byte) (int, error) {
	if r.n >= 8<<20 {
		return 0, io.EOF
	}
	for i := range p {
		p[i] = 'x'
	}
	r.n += int64(len(p))
	return len(p), nil
}

func TestS053_Upload_UnknownLengthIsLimited(t *testing.T) {
	s := mustTestStorage(t, ProviderAliyun)
	defer s.Close()
	body := bytes.Repeat([]byte("a"), 1024)

	for name, opts := range map[string][]PutOption{
		"no length":       {WithMaxPutBytes(100)},
		"zero length":     {WithContentLength(0), WithMaxPutBytes(100)},
		"forced multiple": {WithMultipart(), WithMaxPutBytes(100)},
		"lying length":    {WithContentLength(10), WithMaxPutBytes(100)},
	} {
		t.Run(name, func(t *testing.T) {
			err := s.Upload(context.Background(), "big-"+name, bytes.NewReader(body), opts...)
			if !errors.Is(err, ErrObjectTooLarge) {
				t.Fatalf("err = %v, want ErrObjectTooLarge", err)
			}
			if derr := s.Download(context.Background(), "big-"+name, io.Discard); derr == nil {
				t.Fatal("oversized object was stored")
			}
		})
	}
}

func TestS053_Upload_InfiniteStreamStopsNearLimit(t *testing.T) {
	s := mustTestStorage(t, ProviderAliyun)
	defer s.Close()
	r := &countingInfiniteReader{}
	err := s.Upload(context.Background(), "inf", r, WithMaxPutBytes(1000))
	if !errors.Is(err, ErrObjectTooLarge) {
		t.Fatalf("err = %v, want ErrObjectTooLarge", err)
	}
	if r.n > 64<<10 {
		t.Fatalf("read %d bytes from an unbounded stream with a 1000 byte limit", r.n)
	}
}

func TestS053_Upload_AtLimitIsAccepted(t *testing.T) {
	s := mustTestStorage(t, ProviderAliyun)
	defer s.Close()
	body := bytes.Repeat([]byte("a"), 100)
	if err := s.Upload(context.Background(), "ok", bytes.NewReader(body), WithMaxPutBytes(100)); err != nil {
		t.Fatalf("body of exactly max bytes rejected: %v", err)
	}
	var out bytes.Buffer
	if err := s.Download(context.Background(), "ok", &out); err != nil || out.Len() != 100 {
		t.Fatalf("download err=%v len=%d", err, out.Len())
	}
}

func TestS053_UploadLarge_UnknownLengthIsLimited(t *testing.T) {
	s := mustTestStorage(t, ProviderAliyun)
	defer s.Close()
	body := bytes.Repeat([]byte("a"), 1024)
	err := s.UploadLarge(context.Background(), "big-large", bytes.NewReader(body), 0, WithMaxPutBytes(100))
	if !errors.Is(err, ErrObjectTooLarge) {
		t.Fatalf("err = %v, want ErrObjectTooLarge", err)
	}
}

func TestS053_Upload_NoLimitUnchanged(t *testing.T) {
	s := mustTestStorage(t, ProviderAliyun)
	defer s.Close()
	body := bytes.Repeat([]byte("a"), 1024)
	if err := s.Upload(context.Background(), "free", bytes.NewReader(body)); err != nil {
		t.Fatal(err)
	}
}

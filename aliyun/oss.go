package aliyun

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	upload "github.com/andywang2011/go-upload"
)

type ossBackend struct {
	client ossClientAPI
	cfg    upload.AliyunConfig
	mp     upload.MultipartConfig
}

func newOSSBackend(cfg upload.AliyunConfig, mp upload.MultipartConfig) (upload.Backend, error) {
	client, err := newOSSClient(cfg)
	if err != nil {
		return nil, err
	}
	return &ossBackend{client: client, cfg: cfg, mp: mp}, nil
}

func (b *ossBackend) bucket() *string { return oss.Ptr(b.cfg.Bucket) }

func (b *ossBackend) Ping(ctx context.Context) error {
	_, err := b.client.ListObjectsV2(ctx, &oss.ListObjectsV2Request{Bucket: b.bucket(), MaxKeys: 1})
	return err
}

func (b *ossBackend) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	req := &oss.PutObjectRequest{Bucket: b.bucket(), Key: oss.Ptr(key), Body: r}
	if size > 0 {
		req.ContentLength = oss.Ptr(size)
	}
	if contentType != "" {
		req.ContentType = oss.Ptr(contentType)
	}
	_, err := b.client.PutObject(ctx, req)
	return err
}

func (b *ossBackend) Get(ctx context.Context, key string, w io.Writer) error {
	return b.get(ctx, &oss.GetObjectRequest{Bucket: b.bucket(), Key: oss.Ptr(key)}, w)
}

func (b *ossBackend) GetRange(ctx context.Context, key string, w io.Writer, offset, length int64) error {
	end, err := upload.ValidateRange(offset, length)
	if err != nil {
		return err
	}
	return b.get(ctx, &oss.GetObjectRequest{
		Bucket: b.bucket(),
		Key:    oss.Ptr(key),
		Range:  oss.Ptr(fmt.Sprintf("bytes=%d-%d", offset, end)),
		// "standard" makes OSS reject an unsatisfiable range instead of
		// silently returning the whole object.
		RangeBehavior: oss.Ptr("standard"),
	}, w)
}

func (b *ossBackend) get(ctx context.Context, req *oss.GetObjectRequest, w io.Writer) error {
	res, err := b.client.GetObject(ctx, req)
	if err != nil {
		return mapOSSErr(err)
	}
	defer res.Body.Close()
	_, err = io.Copy(w, res.Body)
	return err
}

func (b *ossBackend) List(ctx context.Context, prefix string, opts upload.ListOptions) ([]upload.ObjectInfo, *upload.ListPage, error) {
	req := &oss.ListObjectsV2Request{Bucket: b.bucket(), Prefix: oss.Ptr(prefix)}
	if opts.MaxKeys > 0 {
		req.MaxKeys = int32(min(opts.MaxKeys, 1000)) //nolint:gosec // G115: clamped to the OSS maximum
	}
	if opts.ContinuationToken != "" {
		req.ContinuationToken = oss.Ptr(opts.ContinuationToken)
	}
	if opts.Delimiter != "" {
		req.Delimiter = oss.Ptr(opts.Delimiter)
	}
	res, err := b.client.ListObjectsV2(ctx, req)
	if err != nil {
		return nil, nil, err
	}
	out := make([]upload.ObjectInfo, 0, len(res.Contents))
	for _, o := range res.Contents {
		info := upload.ObjectInfo{
			Key:  oss.ToString(o.Key),
			Size: o.Size,
			ETag: strings.Trim(oss.ToString(o.ETag), "\""),
		}
		if o.LastModified != nil {
			info.LastModified = o.LastModified.Unix()
		}
		out = append(out, info)
	}
	page := &upload.ListPage{
		NextContinuationToken: oss.ToString(res.NextContinuationToken),
		IsTruncated:           res.IsTruncated,
	}
	return out, page, nil
}

func (b *ossBackend) Delete(ctx context.Context, key string) error {
	_, err := b.client.DeleteObject(ctx, &oss.DeleteObjectRequest{Bucket: b.bucket(), Key: oss.Ptr(key)})
	return err
}

func (b *ossBackend) Head(ctx context.Context, key string) (int64, error) {
	res, err := b.client.HeadObject(ctx, &oss.HeadObjectRequest{Bucket: b.bucket(), Key: oss.Ptr(key)})
	if err != nil {
		return 0, mapOSSErr(err)
	}
	return max(res.ContentLength, 0), nil // -1 means the header was absent
}

func (b *ossBackend) UploadMultipart(ctx context.Context, key string, r io.Reader, size int64, mp upload.MultipartConfig) error {
	init, err := b.client.InitiateMultipartUpload(ctx, &oss.InitiateMultipartUploadRequest{Bucket: b.bucket(), Key: oss.Ptr(key)})
	if err != nil {
		return err
	}
	uploadID := init.UploadId
	abort := func(cause error) error {
		actx, cancel := upload.AbortContext(ctx)
		defer cancel()
		_, abortErr := b.client.AbortMultipartUpload(actx, &oss.AbortMultipartUploadRequest{
			Bucket: b.bucket(), Key: oss.Ptr(key), UploadId: uploadID,
		})
		return upload.JoinAbortErr(cause, abortErr)
	}
	parts, err := upload.Parts(ctx, r, size, mp, func(ctx context.Context, partNum int, data []byte) (oss.UploadPart, error) {
		n := int32(partNum) //nolint:gosec // G115: OSS allows at most 10000 parts
		res, err := b.client.UploadPart(ctx, &oss.UploadPartRequest{
			Bucket:        b.bucket(),
			Key:           oss.Ptr(key),
			UploadId:      uploadID,
			PartNumber:    n,
			Body:          bytes.NewReader(data),
			ContentLength: oss.Ptr(int64(len(data))),
		})
		if err != nil {
			return oss.UploadPart{}, err
		}
		return oss.UploadPart{PartNumber: n, ETag: res.ETag}, nil
	})
	if err != nil {
		return abort(err)
	}
	_, err = b.client.CompleteMultipartUpload(ctx, &oss.CompleteMultipartUploadRequest{
		Bucket:                  b.bucket(),
		Key:                     oss.Ptr(key),
		UploadId:                uploadID,
		CompleteMultipartUpload: &oss.CompleteMultipartUpload{Parts: parts},
	})
	if err != nil {
		// Uploaded parts are billed until aborted.
		return abort(err)
	}
	return nil
}

func (b *ossBackend) DownloadMultipart(ctx context.Context, key string, w io.Writer, size int64, mp upload.MultipartConfig) error {
	partSize := mp.DownloadPartSize
	if partSize <= 0 {
		partSize = mp.PartSize
	}
	if partSize <= 0 {
		partSize = upload.DefaultPartSize
	}
	for off := int64(0); off < size; off += partSize {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n := min(partSize, size-off)
		if err := b.GetRange(ctx, key, w, off, n); err != nil {
			return err
		}
	}
	return nil
}

func (b *ossBackend) PublicURL(key string) string {
	return upload.PublicURLFromHost(b.cfg.CDNHost, key)
}

func (b *ossBackend) Close() error { return nil }

// mapOSSErr maps a missing object (HTTP 404 / NoSuchKey) to upload.ErrNotFound.
func mapOSSErr(err error) error {
	var se *oss.ServiceError
	if errors.As(err, &se) && (se.StatusCode == http.StatusNotFound || se.Code == "NoSuchKey") {
		return upload.ErrNotFound
	}
	return err
}

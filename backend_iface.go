package upload

import (
	"context"
	"io"
)

// Backend is the driver contract. Vendor modules implement it and call Register.
type Backend interface {
	Ping(ctx context.Context) error
	Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string, w io.Writer) error
	GetRange(ctx context.Context, key string, w io.Writer, offset, length int64) error
	List(ctx context.Context, prefix string, opts ListOptions) ([]ObjectInfo, *ListPage, error)
	Delete(ctx context.Context, key string) error
	UploadMultipart(ctx context.Context, key string, r io.Reader, size int64, mp MultipartConfig) error
	DownloadMultipart(ctx context.Context, key string, w io.Writer, size int64, mp MultipartConfig) error
	Head(ctx context.Context, key string) (int64, error)
	PublicURL(key string) string
	Close() error
}

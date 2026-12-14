package upload

import (
	"context"
	"io"
)

// Uploader is a minimal upload-only view of Storage for callers that need only Upload and public URLs.
type Uploader interface {
	Upload(ctx context.Context, path string, reader io.Reader) error
	CdnUrl(path string) string
	BaseURL() string
}

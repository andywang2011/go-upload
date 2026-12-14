package upload

import (
	"context"
	"io"
	"strings"
)

// uploaderAdapter adapts Storage to Uploader.
type uploaderAdapter struct {
	s Storage
}

// AsUploader returns a Uploader view of Storage.
func AsUploader(s Storage) Uploader {
	if s == nil {
		return nil
	}
	return &uploaderAdapter{s: s}
}

func (a *uploaderAdapter) Upload(ctx context.Context, path string, reader io.Reader) error {
	return a.s.Upload(ctx, path, reader)
}

func (a *uploaderAdapter) CdnUrl(path string) string {
	return a.s.PublicURL(path)
}

func (a *uploaderAdapter) BaseURL() string {
	return strings.TrimSuffix(a.s.PublicURL(""), "/")
}

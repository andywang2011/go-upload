package tencent

import (
	"bytes"
	"context"
	"testing"

	upload "github.com/andywang2011/go-upload"
)

func TestCOSBackend_uploadMultipartCanceled(t *testing.T) {
	b := &cosBackend{client: &mockCOS{objects: map[string][]byte{}}, cfg: upload.COSConfig{}, mp: upload.MultipartConfig{PartSize: 4}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := b.UploadMultipart(ctx, "k", bytes.NewReader([]byte("12345678")), 8, b.mp); err == nil {
		t.Fatal()
	}
}

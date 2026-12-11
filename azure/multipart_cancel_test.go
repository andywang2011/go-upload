package azure

import (
	"bytes"
	"context"
	"testing"

	upload "github.com/andywang2011/go-upload"
)

func TestAzureBackend_uploadMultipartCanceled(t *testing.T) {
	b := &azureBackend{container: "ctr", cfg: upload.AzureConfig{}, mp: upload.MultipartConfig{PartSize: 4}}
	restore := saveAzureHooks()
	defer restore()
	newAzureBlockBlob = func(ab *azureBackend, key string) blockBlobAPI { return &mockAzureBlob{data: map[string][]byte{}} }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := azureUploadMultipart(b, ctx, "obj", bytes.NewReader([]byte("12345678")), 8, b.mp); err == nil {
		t.Fatal()
	}
}

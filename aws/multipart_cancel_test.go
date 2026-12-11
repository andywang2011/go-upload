package aws

import (
	"bytes"
	"context"
	"testing"

	upload "github.com/andywang2011/go-upload"
)

func TestAWSBackend_uploadMultipartCanceled(t *testing.T) {
	b := &awsBackend{client: &mockAWS{objects: map[string][]byte{}}, cfg: upload.AWSConfig{Bucket: "bk"}, mp: upload.MultipartConfig{PartSize: 4}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := b.UploadMultipart(ctx, "k", bytes.NewReader([]byte("12345678")), 8, b.mp); err == nil {
		t.Fatal()
	}
}

package aliyun

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	upload "github.com/andywang2011/go-upload"
)

type mockOSSPartFail struct{ mockOSS }

func (m *mockOSSPartFail) UploadPart(context.Context, *oss.UploadPartRequest, ...func(*oss.Options)) (*oss.UploadPartResult, error) {
	return nil, errors.New("part failed")
}

func TestOSSBackend_multipartPartFail(t *testing.T) {
	b := &ossBackend{
		client: &mockOSSPartFail{},
		cfg:    upload.AliyunConfig{},
		mp:     upload.MultipartConfig{PartSize: 4},
	}
	err := b.UploadMultipart(context.Background(), "k", bytes.NewReader([]byte("12345678")), 8, b.mp)
	if err == nil {
		t.Fatal("expected error")
	}
}

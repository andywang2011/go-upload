package aliyun

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	upload "github.com/andywang2011/go-upload"
)

type mockOSSPartFail struct{ mockOSSBucket }

func (m *mockOSSPartFail) UploadPart(imur oss.InitiateMultipartUploadResult, reader io.Reader, size int64, partNumber int, _ ...oss.Option) (oss.UploadPart, error) {
	return oss.UploadPart{}, errors.New("part failed")
}

func TestOSSBackend_multipartPartFail(t *testing.T) {
	b := &ossBackend{
		bucket: &mockOSSPartFail{mockOSSBucket: mockOSSBucket{objects: map[string][]byte{}}},
		cfg:    upload.AliyunConfig{},
		mp:     upload.MultipartConfig{PartSize: 4},
	}
	err := b.UploadMultipart(context.Background(), "k", bytes.NewReader([]byte("12345678")), 8, b.mp)
	if err == nil {
		t.Fatal("expected error")
	}
}

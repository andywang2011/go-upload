package aliyun

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	upload "github.com/andywang2011/go-upload"
)

type ossAbortFail struct{ mockOSS }

func (m *ossAbortFail) UploadPart(context.Context, *oss.UploadPartRequest, ...func(*oss.Options)) (*oss.UploadPartResult, error) {
	return nil, errors.New("part failed")
}

func (m *ossAbortFail) AbortMultipartUpload(context.Context, *oss.AbortMultipartUploadRequest, ...func(*oss.Options)) (*oss.AbortMultipartUploadResult, error) {
	return nil, errAbort
}

func TestOSSUploadMultipartAbortErrorJoined(t *testing.T) {
	b := &ossBackend{client: &ossAbortFail{}, mp: upload.MultipartConfig{PartSize: 4}}
	err := b.UploadMultipart(context.Background(), "k", bytes.NewReader([]byte("12345678")), 8, b.mp)
	if err == nil || !errors.Is(err, errAbort) {
		t.Fatalf("err = %v, want to wrap abort error", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = b.UploadMultipart(ctx, "k", bytes.NewReader([]byte("12345678")), 8, b.mp)
	if !errors.Is(err, context.Canceled) || !errors.Is(err, errAbort) {
		t.Fatalf("canceled err = %v", err)
	}
}

var errAbort = errors.New("abort failed")

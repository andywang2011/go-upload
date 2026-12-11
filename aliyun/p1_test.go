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

type ossAbortFail struct{ mockOSSBucket }

func (m *ossAbortFail) UploadPart(oss.InitiateMultipartUploadResult, io.Reader, int64, int, ...oss.Option) (oss.UploadPart, error) {
	return oss.UploadPart{}, errors.New("part failed")
}

func (m *ossAbortFail) AbortMultipartUpload(oss.InitiateMultipartUploadResult, ...oss.Option) error {
	return errAbort
}

func TestOSSUploadMultipartAbortErrorJoined(t *testing.T) {
	b := &ossBackend{bucket: &ossAbortFail{}, mp: upload.MultipartConfig{PartSize: 4}}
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

package tencent

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	upload "github.com/andywang2011/go-upload"
	cos "github.com/tencentyun/cos-go-sdk-v5"
)

type cosAbortFail struct {
	mockCOS
	abortCtxErr error
}

func (m *cosAbortFail) ObjectAbortMultipartUpload(ctx context.Context, name, uploadID string) (*cos.Response, error) {
	m.abortCtxErr = ctx.Err()
	return nil, errAbort
}

func (m *cosAbortFail) ObjectUploadPart(ctx context.Context, name, uploadID string, partNumber int, r io.Reader, opt *cos.ObjectUploadPartOptions) (*cos.Response, error) {
	return nil, errors.New("part failed")
}

func TestCOSUploadMultipartAbortErrorJoined(t *testing.T) {
	m := &cosAbortFail{}
	b := &cosBackend{client: m, mp: upload.MultipartConfig{PartSize: 4}}
	err := b.UploadMultipart(context.Background(), "k", bytes.NewReader([]byte("12345678")), 8, b.mp)
	if !errors.Is(err, errAbort) {
		t.Fatalf("err = %v", err)
	}

	// Abort must still run with a live context when the caller's ctx is canceled.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = b.UploadMultipart(ctx, "k", bytes.NewReader([]byte("12345678")), 8, b.mp)
	if !errors.Is(err, context.Canceled) || !errors.Is(err, errAbort) {
		t.Fatalf("canceled err = %v", err)
	}
	if m.abortCtxErr != nil {
		t.Fatalf("abort ctx was canceled: %v", m.abortCtxErr)
	}
}

var errAbort = errors.New("abort failed")

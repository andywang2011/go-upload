package aliyun

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	upload "github.com/andywang2011/go-upload"
)

func newTestBackend(m *mockOSS, mp upload.MultipartConfig) *ossBackend {
	return &ossBackend{client: m, cfg: upload.AliyunConfig{Bucket: "b", CDNHost: "https://cdn"}, mp: mp}
}

func TestOSSBackend_putError(t *testing.T) {
	b := newTestBackend(&mockOSS{putErr: errors.New("put failed")}, upload.ConfigDefault().Multipart)
	if err := b.Put(context.Background(), "k", bytes.NewReader(nil), 0, ""); err == nil {
		t.Fatal("want error")
	}
}

func TestOSSBackend_pingListError(t *testing.T) {
	b := newTestBackend(&mockOSS{listErr: errors.New("list failed")}, upload.ConfigDefault().Multipart)
	if err := b.Ping(context.Background()); err == nil {
		t.Fatal("want error")
	}
}

func TestOSSBackend_putGetList(t *testing.T) {
	b := newTestBackend(&mockOSS{}, upload.ConfigDefault().Multipart)
	ctx := context.Background()
	if err := b.Put(ctx, "k", bytes.NewReader([]byte("data")), 4, "text/plain"); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := b.Get(ctx, "k", &buf); err != nil || buf.String() != "data" {
		t.Fatal(err, buf.String())
	}
	objs, page, err := b.List(ctx, "k", upload.ListOptions{MaxKeys: 10, Delimiter: "/", ContinuationToken: "t"})
	if err != nil || page == nil || len(objs) != 1 || objs[0].Key != "k" || objs[0].Size != 4 || objs[0].ETag != "e" {
		t.Fatal(err, objs, page)
	}
	if b.PublicURL("k") != "https://cdn/k" {
		t.Fatal(b.PublicURL("k"))
	}
}

func TestMapOSSErr(t *testing.T) {
	if mapOSSErr(nil) != nil {
		t.Fatal("nil")
	}
	if !errors.Is(mapOSSErr(fmt.Errorf("wrapped: %w", notFound())), upload.ErrNotFound) {
		t.Fatal("NoSuchKey not mapped")
	}
	// A 403 is not "not found", whatever its message says.
	denied := &oss.ServiceError{StatusCode: 403, Code: "AccessDenied", Message: "404 NoSuchKey in text"}
	if errors.Is(mapOSSErr(denied), upload.ErrNotFound) {
		t.Fatal("403 mapped to not found")
	}
}

func TestOSSBackend_mapNotFound(t *testing.T) {
	b := newTestBackend(&mockOSS{}, upload.ConfigDefault().Multipart)
	if err := b.Get(context.Background(), "missing", &bytes.Buffer{}); !errors.Is(err, upload.ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := b.Head(context.Background(), "missing"); !errors.Is(err, upload.ErrNotFound) {
		t.Fatal(err)
	}
}

func TestOSSBackend_multipartUnknownSize(t *testing.T) {
	b := newTestBackend(&mockOSS{}, upload.MultipartConfig{PartSize: 2})
	if err := b.UploadMultipart(context.Background(), "m", bytes.NewReader([]byte("abc")), 0, b.mp); err != nil {
		t.Fatal(err)
	}
}

func TestOSSBackend_multipartAndRange(t *testing.T) {
	m := &mockOSS{}
	b := newTestBackend(m, upload.MultipartConfig{PartSize: 4})
	ctx := context.Background()
	data := []byte("12345678")
	if err := b.UploadMultipart(ctx, "m", bytes.NewReader(data), int64(len(data)), b.mp); err != nil {
		t.Fatal(err)
	}
	if err := b.DownloadMultipart(ctx, "m", &bytes.Buffer{}, int64(len(data)), b.mp); err != nil {
		t.Fatal(err)
	}
	if err := b.GetRange(ctx, "m", &bytes.Buffer{}, 2, 3); err != nil {
		t.Fatal(err)
	}
	if got := oss.ToString(m.lastGet.Range); got != "bytes=2-4" {
		t.Fatalf("Range = %q", got)
	}
	if got := oss.ToString(m.lastGet.RangeBehavior); got != "standard" {
		t.Fatalf("RangeBehavior = %q", got)
	}
	if n, err := b.Head(ctx, "m"); err != nil || n <= 0 {
		t.Fatal(n, err)
	}
	if err := b.Delete(ctx, "m"); err != nil {
		t.Fatal(err)
	}
}

type completeFail struct{ mockOSS }

func (m *completeFail) CompleteMultipartUpload(context.Context, *oss.CompleteMultipartUploadRequest, ...func(*oss.Options)) (*oss.CompleteMultipartUploadResult, error) {
	return nil, errors.New("complete failed")
}

// A failed Complete aborts the upload so the parts are not billed.
func TestOSSBackend_completeFailureAborts(t *testing.T) {
	m := &completeFail{}
	b := &ossBackend{client: m, cfg: upload.AliyunConfig{Bucket: "b"}, mp: upload.MultipartConfig{PartSize: 4}}
	if err := b.UploadMultipart(context.Background(), "k", bytes.NewReader([]byte("12345678")), 8, b.mp); err == nil {
		t.Fatal("want error")
	}
	if m.aborted != 1 {
		t.Fatalf("aborted = %d", m.aborted)
	}
}

func TestNewOSSBackend_hook(t *testing.T) {
	old := newOSSClient
	newOSSClient = func(upload.AliyunConfig) (ossClientAPI, error) { return &mockOSS{}, nil }
	defer func() { newOSSClient = old }()
	backend, err := newOSSBackend(upload.AliyunConfig{Endpoint: "e", AccessKeyID: "a", AccessKeySecret: "b", Bucket: "bk"}, upload.ConfigDefault().Multipart)
	if err != nil {
		t.Fatal(err)
	}
	if err := backend.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := backend.Close(); err != nil {
		t.Fatal(err)
	}
}

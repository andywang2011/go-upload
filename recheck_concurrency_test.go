package upload

import (
	"bytes"
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blockblob"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	cos "github.com/tencentyun/cos-go-sdk-v5"
)

type inflight struct{ now, max, calls atomic.Int32 }

func (f *inflight) track() {
	f.calls.Add(1)
	n := f.now.Add(1)
	for {
		m := f.max.Load()
		if n <= m || f.max.CompareAndSwap(m, n) {
			break
		}
	}
	time.Sleep(30 * time.Millisecond)
	f.now.Add(-1)
}

type slowAWS struct {
	mockAWS
	f     inflight
	order []int32
}

func (m *slowAWS) UploadPart(_ context.Context, p *s3.UploadPartInput, _ ...func(*s3.Options)) (*s3.UploadPartOutput, error) {
	_, _ = io.ReadAll(p.Body)
	m.f.track()
	etag := "e"
	return &s3.UploadPartOutput{ETag: &etag}, nil
}

func (m *slowAWS) CompleteMultipartUpload(_ context.Context, p *s3.CompleteMultipartUploadInput, _ ...func(*s3.Options)) (*s3.CompleteMultipartUploadOutput, error) {
	for _, part := range p.MultipartUpload.Parts {
		m.order = append(m.order, *part.PartNumber)
	}
	return &s3.CompleteMultipartUploadOutput{}, nil
}

type slowOSS struct {
	mockOSSBucket
	f inflight
}

func (m *slowOSS) UploadPart(_ oss.InitiateMultipartUploadResult, r io.Reader, _ int64, n int, _ ...oss.Option) (oss.UploadPart, error) {
	_, _ = io.ReadAll(r)
	m.f.track()
	return oss.UploadPart{PartNumber: n}, nil
}

type slowCOS struct {
	mockCOS
	f inflight
}

func (m *slowCOS) ObjectUploadPart(_ context.Context, _, _ string, _ int, r io.Reader, _ *cos.ObjectUploadPartOptions) (*cos.Response, error) {
	_, _ = io.ReadAll(r)
	m.f.track()
	return nil, nil
}

type slowAzure struct {
	mockAzureBlob
	f inflight
}

func (m *slowAzure) StageBlock(_ context.Context, _ string, r io.ReadSeekCloser, _ *blockblob.StageBlockOptions) (blockblob.StageBlockResponse, error) {
	_, _ = io.ReadAll(r)
	m.f.track()
	return blockblob.StageBlockResponse{}, nil
}

// S-123: MultipartConfig.Concurrency must bound parallel part uploads.
func TestRecheckS123_MultipartConcurrencyTakesEffect(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 32)
	mp := MultipartConfig{PartSize: 4, Concurrency: 3}
	ctx := context.Background()
	check := func(name string, f *inflight, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if f.calls.Load() != 8 || f.max.Load() != 3 {
			t.Errorf("%s: parts=%d max in flight=%d, want 8 and 3", name, f.calls.Load(), f.max.Load())
		}
	}

	a := &slowAWS{}
	ab := &awsBackend{client: a, cfg: AWSConfig{Bucket: "bk"}, mp: mp}
	check("aws", &a.f, ab.UploadMultipart(ctx, "k", bytes.NewReader(data), 32, mp))
	for i, n := range a.order {
		if int(n) != i+1 {
			t.Fatalf("aws: parts completed out of order: %v", a.order)
		}
	}

	o := &slowOSS{}
	ob := &ossBackend{bucket: o, mp: mp}
	check("oss", &o.f, ob.UploadMultipart(ctx, "k", bytes.NewReader(data), 32, mp))

	c := &slowCOS{mockCOS: mockCOS{objects: map[string][]byte{}}}
	cb := &cosBackend{client: c, mp: mp}
	check("cos", &c.f, cb.UploadMultipart(ctx, "k", bytes.NewReader(data), 32, mp))

	z := &slowAzure{mockAzureBlob: mockAzureBlob{data: map[string][]byte{}}}
	restore := saveAzureHooks()
	defer restore()
	newAzureBlockBlob = func(*azureBackend, string) blockBlobAPI { return z }
	zb := &azureBackend{container: "ctr", mp: mp}
	check("azure", &z.f, zb.UploadMultipart(ctx, "obj", bytes.NewReader(data), 32, mp))
}

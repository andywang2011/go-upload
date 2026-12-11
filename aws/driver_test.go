package aws

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"sync/atomic"
	"testing"
	"time"

	upload "github.com/andywang2011/go-upload"
	"github.com/aws/aws-sdk-go-v2/service/s3"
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

// S-123: MultipartConfig.Concurrency must bound parallel part uploads.
func TestRecheckS123_MultipartConcurrencyTakesEffect(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 32)
	mp := upload.MultipartConfig{PartSize: 4, Concurrency: 3}
	a := &slowAWS{}
	b, f := &awsBackend{client: a, cfg: upload.AWSConfig{Bucket: "bk"}, mp: mp}, &a.f
	if err := b.UploadMultipart(context.Background(), "k", bytes.NewReader(data), 32, mp); err != nil {
		t.Fatal(err)
	}
	if f.calls.Load() != 8 || f.max.Load() != 3 {
		t.Errorf("parts=%d max in flight=%d, want 8 and 3", f.calls.Load(), f.max.Load())
	}
	for i, n := range a.order {
		if int(n) != i+1 {
			t.Fatalf("parts completed out of order: %v", a.order)
		}
	}
}

func TestGetRangeOverflow(t *testing.T) {
	b := &awsBackend{client: &mockAWS{objects: map[string][]byte{"k": []byte("abc")}}, cfg: upload.AWSConfig{Bucket: "b"}}
	for _, tc := range []struct{ off, n int64 }{{math.MaxInt64 - 1, 10}, {-1, 1}, {0, 0}} {
		if err := b.GetRange(context.Background(), "k", &bytes.Buffer{}, tc.off, tc.n); !errors.Is(err, upload.ErrInvalidRange) {
			t.Errorf("GetRange(%d,%d) err = %v", tc.off, tc.n, err)
		}
	}
}

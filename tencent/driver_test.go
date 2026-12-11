package tencent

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

type slowCOS struct {
	mockCOS
	f inflight
}

func (m *slowCOS) ObjectUploadPart(_ context.Context, _, _ string, _ int, r io.Reader, _ *cos.ObjectUploadPartOptions) (*cos.Response, error) {
	_, _ = io.ReadAll(r)
	m.f.track()
	return nil, nil
}

// S-123: MultipartConfig.Concurrency must bound parallel part uploads.
func TestRecheckS123_MultipartConcurrencyTakesEffect(t *testing.T) {
	data := bytes.Repeat([]byte("x"), 32)
	mp := upload.MultipartConfig{PartSize: 4, Concurrency: 3}
	c := &slowCOS{mockCOS: mockCOS{objects: map[string][]byte{}}}
	b, f := &cosBackend{client: c, mp: mp}, &c.f
	if err := b.UploadMultipart(context.Background(), "k", bytes.NewReader(data), 32, mp); err != nil {
		t.Fatal(err)
	}
	if f.calls.Load() != 8 || f.max.Load() != 3 {
		t.Errorf("parts=%d max in flight=%d, want 8 and 3", f.calls.Load(), f.max.Load())
	}
}

func TestGetRangeOverflow(t *testing.T) {
	b := &cosBackend{client: &mockCOS{objects: map[string][]byte{"k": []byte("abc")}}}
	for _, tc := range []struct{ off, n int64 }{{math.MaxInt64 - 1, 10}, {-1, 1}, {0, 0}} {
		if err := b.GetRange(context.Background(), "k", &bytes.Buffer{}, tc.off, tc.n); !errors.Is(err, upload.ErrInvalidRange) {
			t.Errorf("GetRange(%d,%d) err = %v", tc.off, tc.n, err)
		}
	}
}

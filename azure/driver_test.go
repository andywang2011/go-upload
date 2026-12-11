package azure

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob/blockblob"
	upload "github.com/andywang2011/go-upload"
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
	mp := upload.MultipartConfig{PartSize: 4, Concurrency: 3}
	z := &slowAzure{mockAzureBlob: mockAzureBlob{data: map[string][]byte{}}}
	restore := saveAzureHooks()
	defer restore()
	newAzureBlockBlob = func(*azureBackend, string) blockBlobAPI { return z }
	b, f := &azureBackend{container: "ctr", mp: mp}, &z.f
	if err := b.UploadMultipart(context.Background(), "k", bytes.NewReader(data), 32, mp); err != nil {
		t.Fatal(err)
	}
	if f.calls.Load() != 8 || f.max.Load() != 3 {
		t.Errorf("parts=%d max in flight=%d, want 8 and 3", f.calls.Load(), f.max.Load())
	}
}

func TestGetRangeOverflow(t *testing.T) {
	b := &azureBackend{container: "c"}
	for _, tc := range []struct{ off, n int64 }{{math.MaxInt64 - 1, 10}, {-1, 1}, {0, 0}} {
		if err := b.GetRange(context.Background(), "k", &bytes.Buffer{}, tc.off, tc.n); !errors.Is(err, upload.ErrInvalidRange) {
			t.Errorf("GetRange(%d,%d) err = %v", tc.off, tc.n, err)
		}
	}
}

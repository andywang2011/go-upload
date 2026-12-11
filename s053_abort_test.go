package upload

import (
	"bytes"
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type abortCountingAWS struct {
	mockAWS
	aborted, completed atomic.Int32
}

func (m *abortCountingAWS) UploadPart(context.Context, *s3.UploadPartInput, ...func(*s3.Options)) (*s3.UploadPartOutput, error) {
	etag := "e"
	return &s3.UploadPartOutput{ETag: &etag}, nil
}

func (m *abortCountingAWS) AbortMultipartUpload(context.Context, *s3.AbortMultipartUploadInput, ...func(*s3.Options)) (*s3.AbortMultipartUploadOutput, error) {
	m.aborted.Add(1)
	return &s3.AbortMultipartUploadOutput{}, nil
}

func (m *abortCountingAWS) CompleteMultipartUpload(context.Context, *s3.CompleteMultipartUploadInput, ...func(*s3.Options)) (*s3.CompleteMultipartUploadOutput, error) {
	m.completed.Add(1)
	return &s3.CompleteMultipartUploadOutput{}, nil
}

// S-053: a stream that turns out too large aborts the multipart upload.
func TestS053_OversizedStreamAbortsMultipart(t *testing.T) {
	for _, max := range []int64{4, 5, 8, 9} {
		client := &abortCountingAWS{}
		st := newStorage(ConfigDefault(), &awsBackend{client: client, cfg: AWSConfig{Bucket: "b"}})
		st.cfg.Multipart = MultipartConfig{PartSize: 4, Concurrency: 2}
		err := st.UploadLarge(context.Background(), "k", bytes.NewReader(make([]byte, 20)), 0, WithMaxPutBytes(max))
		if !errors.Is(err, ErrObjectTooLarge) {
			t.Fatalf("max %d: err=%v", max, err)
		}
		if client.aborted.Load() != 1 || client.completed.Load() != 0 {
			t.Fatalf("max %d: aborted=%d completed=%d", max, client.aborted.Load(), client.completed.Load())
		}
	}
}

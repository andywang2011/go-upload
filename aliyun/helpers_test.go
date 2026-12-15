package aliyun

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"sync"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
)

// mockOSS is an in-memory ossClientAPI. Embed it and override a method to
// inject failures.
type mockOSS struct {
	mu      sync.Mutex
	objects map[string][]byte
	putErr  error
	listErr error
	aborted int
	lastGet *oss.GetObjectRequest
}

func notFound() error {
	return &oss.ServiceError{StatusCode: http.StatusNotFound, Code: "NoSuchKey"}
}

func (m *mockOSS) PutObject(_ context.Context, req *oss.PutObjectRequest, _ ...func(*oss.Options)) (*oss.PutObjectResult, error) {
	if m.putErr != nil {
		return nil, m.putErr
	}
	data, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.objects == nil {
		m.objects = make(map[string][]byte)
	}
	m.objects[oss.ToString(req.Key)] = data
	return &oss.PutObjectResult{}, nil
}

func (m *mockOSS) GetObject(_ context.Context, req *oss.GetObjectRequest, _ ...func(*oss.Options)) (*oss.GetObjectResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastGet = req
	data, ok := m.objects[oss.ToString(req.Key)]
	if !ok {
		return nil, notFound()
	}
	return &oss.GetObjectResult{Body: io.NopCloser(bytes.NewReader(data)), ContentLength: int64(len(data))}, nil
}

func (m *mockOSS) DeleteObject(_ context.Context, req *oss.DeleteObjectRequest, _ ...func(*oss.Options)) (*oss.DeleteObjectResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.objects, oss.ToString(req.Key))
	return &oss.DeleteObjectResult{}, nil
}

func (m *mockOSS) ListObjectsV2(_ context.Context, _ *oss.ListObjectsV2Request, _ ...func(*oss.Options)) (*oss.ListObjectsV2Result, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	res := &oss.ListObjectsV2Result{}
	for k, v := range m.objects {
		res.Contents = append(res.Contents, oss.ObjectProperties{Key: oss.Ptr(k), Size: int64(len(v)), ETag: oss.Ptr(`"e"`)})
	}
	return res, nil
}

func (m *mockOSS) HeadObject(_ context.Context, req *oss.HeadObjectRequest, _ ...func(*oss.Options)) (*oss.HeadObjectResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	data, ok := m.objects[oss.ToString(req.Key)]
	if !ok {
		return nil, notFound()
	}
	return &oss.HeadObjectResult{ContentLength: int64(len(data))}, nil
}

func (m *mockOSS) InitiateMultipartUpload(_ context.Context, req *oss.InitiateMultipartUploadRequest, _ ...func(*oss.Options)) (*oss.InitiateMultipartUploadResult, error) {
	return &oss.InitiateMultipartUploadResult{Bucket: req.Bucket, Key: req.Key, UploadId: oss.Ptr("up")}, nil
}

func (m *mockOSS) UploadPart(ctx context.Context, req *oss.UploadPartRequest, _ ...func(*oss.Options)) (*oss.UploadPartResult, error) {
	if _, err := m.PutObject(ctx, &oss.PutObjectRequest{Key: req.Key, Body: req.Body}); err != nil {
		return nil, err
	}
	return &oss.UploadPartResult{ETag: oss.Ptr("etag")}, nil
}

func (m *mockOSS) CompleteMultipartUpload(_ context.Context, req *oss.CompleteMultipartUploadRequest, _ ...func(*oss.Options)) (*oss.CompleteMultipartUploadResult, error) {
	return &oss.CompleteMultipartUploadResult{Key: req.Key}, nil
}

func (m *mockOSS) AbortMultipartUpload(_ context.Context, _ *oss.AbortMultipartUploadRequest, _ ...func(*oss.Options)) (*oss.AbortMultipartUploadResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.aborted++
	return &oss.AbortMultipartUploadResult{}, nil
}

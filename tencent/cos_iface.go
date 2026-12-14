package tencent

import (
	"context"
	"io"

	cos "github.com/tencentyun/cos-go-sdk-v5"
)

// cosAPI is the subset of COS SDK calls used by the driver (mockable in tests).
type cosAPI interface {
	BucketGet(ctx context.Context, opt *cos.BucketGetOptions) (*cos.BucketGetResult, *cos.Response, error)
	ObjectPut(ctx context.Context, name string, r io.Reader, opt *cos.ObjectPutOptions) (*cos.Response, error)
	ObjectGet(ctx context.Context, name string, opt *cos.ObjectGetOptions) (*cos.Response, error)
	ObjectHead(ctx context.Context, name string, opt *cos.ObjectHeadOptions) (*cos.Response, error)
	ObjectDelete(ctx context.Context, name string) (*cos.Response, error)
	ObjectInitiateMultipartUpload(ctx context.Context, name string, opt *cos.InitiateMultipartUploadOptions) (*cos.InitiateMultipartUploadResult, *cos.Response, error)
	ObjectUploadPart(ctx context.Context, name, uploadID string, partNumber int, r io.Reader, opt *cos.ObjectUploadPartOptions) (*cos.Response, error)
	ObjectCompleteMultipartUpload(ctx context.Context, name, uploadID string, opt *cos.CompleteMultipartUploadOptions) (*cos.CompleteMultipartUploadResult, *cos.Response, error)
	ObjectAbortMultipartUpload(ctx context.Context, name, uploadID string) (*cos.Response, error)
	BucketBaseURL() string
}

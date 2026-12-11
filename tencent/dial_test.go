package tencent

import (
	"context"
	"testing"

	upload "github.com/andywang2011/go-upload"
)

func TestDefaultNewCOSClient(t *testing.T) {
	api, err := defaultNewCOSClient(upload.COSConfig{
		SecretID: "id", SecretKey: "sec", Bucket: "bk", Region: "ap-shanghai",
	})
	if err != nil {
		t.Fatal(err)
	}
	if api.BucketBaseURL() == "" {
		t.Fatal("expected bucket url")
	}
	_, _, _ = api.BucketGet(context.Background(), nil)
}

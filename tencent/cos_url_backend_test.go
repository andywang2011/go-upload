package tencent

import (
	"testing"

	upload "github.com/andywang2011/go-upload"
)

func TestBuildBackend_cosURL(t *testing.T) {
	cfg := upload.COSConfig{SecretID: "a", SecretKey: "b", Bucket: "mybucket", Region: "ap-guangzhou"}
	u, err := cosBucketURL(cfg)
	if err != nil || u.Host == "" {
		t.Fatal(err, u)
	}
}

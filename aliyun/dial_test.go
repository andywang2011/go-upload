package aliyun

import (
	"testing"

	upload "github.com/andywang2011/go-upload"
)

func TestDefaultNewOSSBucket(t *testing.T) {
	_, err := defaultNewOSSBucket(upload.AliyunConfig{
		Endpoint: "oss-cn-hangzhou.aliyuncs.com", AccessKeyID: "id", AccessKeySecret: "sec", Bucket: "mybucket",
	})
	if err != nil {
		t.Fatal(err)
	}
}

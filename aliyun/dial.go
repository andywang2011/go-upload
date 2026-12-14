package aliyun

import (
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/andywang2011/go-upload"
)

func init() {
	upload.Register(upload.ProviderAliyun, func(cfg upload.Config) (upload.Backend, error) {
		return newOSSBackend(cfg.Aliyun, cfg.Multipart)
	})
}

var newOSSBucket = defaultNewOSSBucket

func defaultNewOSSBucket(cfg upload.AliyunConfig) (ossBucketAPI, error) {
	client, err := oss.New(cfg.Endpoint, cfg.AccessKeyID, cfg.AccessKeySecret, oss.AuthVersion(oss.AuthV4))
	if err != nil {
		return nil, err
	}
	return client.Bucket(cfg.Bucket)
}

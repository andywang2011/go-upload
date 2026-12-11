package tencent

import (
	"net/http"

	upload "github.com/andywang2011/go-upload"
	cos "github.com/tencentyun/cos-go-sdk-v5"
)

func init() {
	upload.Register(upload.ProviderTencent, func(cfg upload.Config) (upload.Backend, error) {
		return newCOSBackend(cfg.Tencent, cfg.Multipart)
	})
	upload.Register(upload.ProviderWechat, func(cfg upload.Config) (upload.Backend, error) {
		return newCOSBackend(cfg.Wechat, cfg.Multipart)
	})
}

var newCOSClient = defaultNewCOSClient

func defaultNewCOSClient(cfg upload.COSConfig) (cosAPI, error) {
	u, err := cosBucketURL(cfg)
	if err != nil {
		return nil, err
	}
	c := cos.NewClient(&cos.BaseURL{BucketURL: u}, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  cfg.SecretID,
			SecretKey: cfg.SecretKey,
		},
	})
	return &cosClientAdapter{c}, nil
}

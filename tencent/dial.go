package tencent

import (
	"net/http"
	"time"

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
			Transport: headerTimeoutTransport(),
			SecretID:  cfg.SecretID,
			SecretKey: cfg.SecretKey,
		},
	})
	return &cosClientAdapter{c}, nil
}

// headerTimeoutTransport gives up on a server that accepts a request and never
// answers. It does not limit how long a body takes to transfer; ctx does that.
func headerTimeoutTransport() http.RoundTripper {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = 60 * time.Second
	return t
}

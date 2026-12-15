package aliyun

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
	"github.com/andywang2011/go-upload"
)

func init() {
	upload.Register(upload.ProviderAliyun, func(cfg upload.Config) (upload.Backend, error) {
		return newOSSBackend(cfg.Aliyun, cfg.Multipart)
	})
}

var newOSSClient = defaultNewOSSClient

func defaultNewOSSClient(cfg upload.AliyunConfig) (ossClientAPI, error) {
	c, err := ossClientConfig(cfg)
	if err != nil {
		return nil, err
	}
	return oss.NewClient(c), nil
}

// ossClientConfig builds the SDK config. oss.NewConfig (not LoadDefaultConfig)
// keeps the driver free of environment reads; the SDK signs with V4 by default.
func ossClientConfig(cfg upload.AliyunConfig) (*oss.Config, error) {
	region := cfg.Region
	if region == "" {
		region = regionFromEndpoint(cfg.Endpoint)
	}
	if region == "" {
		return nil, fmt.Errorf("%w: aliyun region is required for a non-standard endpoint", upload.ErrInvalidConfig)
	}
	return oss.NewConfig().
		WithRegion(region).
		WithEndpoint(cfg.Endpoint).
		WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.AccessKeySecret)), nil
}

// regionFromEndpoint returns "cn-hangzhou" for oss-cn-hangzhou.aliyuncs.com and
// oss-cn-hangzhou-internal.aliyuncs.com (with or without a scheme), and "" for
// anything else (custom domains, accelerate endpoints, loopback).
func regionFromEndpoint(endpoint string) string {
	host := endpoint
	if u, err := url.Parse(endpoint); err == nil && u.Host != "" {
		host = u.Hostname()
	}
	host = strings.ToLower(host)
	rest, ok := strings.CutSuffix(host, ".aliyuncs.com")
	if !ok {
		return ""
	}
	rest, ok = strings.CutPrefix(rest, "oss-")
	if !ok || strings.Contains(rest, ".") {
		return ""
	}
	rest = strings.TrimSuffix(rest, "-internal")
	if rest == "" || rest == "accelerate" || rest == "accelerate-overseas" {
		return ""
	}
	return rest
}

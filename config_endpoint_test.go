package upload

import (
	"errors"
	"testing"
)

func TestEndpointsAreForcedToHTTPS(t *testing.T) {
	c := baseAliyun("oss-cn-hangzhou.aliyuncs.com") // the SDK would assume http for a bare host
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if c.Aliyun.Endpoint != "https://oss-cn-hangzhou.aliyuncs.com" {
		t.Fatalf("endpoint = %q", c.Aliyun.Endpoint)
	}
	for ep, ok := range map[string]bool{
		"https://oss.example.com": true,
		"http://127.0.0.1:9000":   true,
		"http://localhost:9000":   true,
		"http://oss.example.com":  false,
		"ftp://oss.example.com":   false,
	} {
		c := baseAliyun(ep)
		if err := c.Validate(); (err == nil) != ok {
			t.Errorf("%s: err=%v want ok=%v", ep, err, ok)
		} else if err != nil && !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("%s: %v does not wrap ErrInvalidConfig", ep, err)
		}
	}
	aws := ConfigDefault()
	aws.Provider.Name = ProviderAWS
	aws.AWS = AWSConfig{Region: "r", AccessKeyID: "i", SecretAccessKey: "s", Bucket: "b", Endpoint: "http://minio.internal:9000"}
	if aws.Validate() == nil {
		t.Error("aws http endpoint to a remote host accepted")
	}
}

func baseAliyun(endpoint string) Config {
	c := ConfigDefault()
	c.Provider.Name = ProviderAliyun
	c.Aliyun = AliyunConfig{Endpoint: endpoint, AccessKeyID: "id", AccessKeySecret: "s", Bucket: "b"}
	return c
}

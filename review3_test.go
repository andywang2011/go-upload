package upload

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func baseAliyun(endpoint string) Config {
	c := ConfigDefault()
	c.Provider.Name = ProviderAliyun
	c.Aliyun = AliyunConfig{Endpoint: endpoint, AccessKeyID: "id", AccessKeySecret: "s", Bucket: "b"}
	return c
}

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

func TestConfigNeverPrintsSecrets(t *testing.T) {
	c := ConfigDefault()
	c.Aliyun = AliyunConfig{AccessKeyID: "id", AccessKeySecret: "ali-secret"}
	c.Tencent = COSConfig{SecretID: "sid", SecretKey: "cos-secret"}
	c.AWS = AWSConfig{AccessKeyID: "i", SecretAccessKey: "aws-secret", SessionToken: "aws-token"}
	c.Azure = AzureConfig{AccountName: "a", AccountKey: "az-secret"}
	var js strings.Builder
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	out := fmt.Sprintf("%v %+v %#v %v %v", c, c, c, c.Aliyun, c.AWS) + js.String()
	for _, s := range []string{"ali-secret", "cos-secret", "aws-secret", "aws-token", "az-secret"} {
		if strings.Contains(out, s) {
			t.Fatalf("%s leaked", s)
		}
	}
}

func TestListRejectsTraversalPrefix(t *testing.T) {
	s := newStorage(ConfigDefault(), newMemBackend("https://cdn"))
	if _, _, err := s.List(context.Background(), "a/../../b/"); !errors.Is(err, ErrPathTraversal) {
		t.Fatalf("err = %v", err)
	}
	if _, _, err := s.List(context.Background(), ""); err != nil {
		t.Fatalf("empty prefix: %v", err)
	}
}

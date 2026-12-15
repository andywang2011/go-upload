package aliyun

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	upload "github.com/andywang2011/go-upload"
)

func TestRegionFromEndpoint(t *testing.T) {
	for in, want := range map[string]string{
		"oss-cn-hangzhou.aliyuncs.com":                     "cn-hangzhou",
		"https://oss-cn-hangzhou.aliyuncs.com":             "cn-hangzhou",
		"https://oss-ap-southeast-1-internal.aliyuncs.com": "ap-southeast-1",
		"OSS-CN-BEIJING.ALIYUNCS.COM":                      "cn-beijing",
		"https://oss-accelerate.aliyuncs.com":              "",
		"https://files.example.com":                        "",
		"https://bucket.oss-cn-hangzhou.aliyuncs.com":      "",
		"http://127.0.0.1:9000":                            "",
		"":                                                 "",
	} {
		if got := regionFromEndpoint(in); got != want {
			t.Errorf("regionFromEndpoint(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDefaultNewOSSClient(t *testing.T) {
	if _, err := defaultNewOSSClient(upload.AliyunConfig{
		Endpoint: "https://oss-cn-hangzhou.aliyuncs.com", AccessKeyID: "id", AccessKeySecret: "sec", Bucket: "mybucket",
	}); err != nil {
		t.Fatal(err)
	}
	// A custom domain needs an explicit Region.
	_, err := defaultNewOSSClient(upload.AliyunConfig{Endpoint: "https://files.example.com", AccessKeyID: "id", AccessKeySecret: "sec", Bucket: "b"})
	if !errors.Is(err, upload.ErrInvalidConfig) {
		t.Fatalf("err = %v, want ErrInvalidConfig", err)
	}
	if _, err := defaultNewOSSClient(upload.AliyunConfig{Endpoint: "https://files.example.com", Region: "cn-shanghai", AccessKeyID: "id", AccessKeySecret: "sec", Bucket: "b"}); err != nil {
		t.Fatal(err)
	}
}

// The real SDK client against a fake OSS: V4 signature scoped to the region,
// object path, body, and 404 mapping.
func TestOSSBackend_realClientWire(t *testing.T) {
	var gotAuth, gotPath string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotPath = r.Header.Get("Authorization"), r.URL.Path
		switch r.Method {
		case http.MethodPut:
			gotBody, _ = io.ReadAll(r.Body)
			w.Header().Set("ETag", `"x"`)
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `<Error><Code>NoSuchKey</Code><Message>missing</Message><RequestId>r</RequestId></Error>`)
		}
	}))
	defer srv.Close()

	cfg := upload.AliyunConfig{Endpoint: srv.URL, Region: "cn-hangzhou", AccessKeyID: "AKID", AccessKeySecret: "secret", Bucket: "my-bucket"}
	c, err := ossClientConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	b := &ossBackend{client: oss.NewClient(c.WithUsePathStyle(true)), cfg: cfg}

	if err := b.Put(context.Background(), "dir/a.txt", bytes.NewReader([]byte("hello")), 5, "text/plain"); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/my-bucket/dir/a.txt" || string(gotBody) != "hello" {
		t.Fatalf("path=%q body=%q", gotPath, gotBody)
	}
	if !strings.HasPrefix(gotAuth, "OSS4-HMAC-SHA256 Credential=AKID/") || !strings.Contains(gotAuth, "/cn-hangzhou/oss/aliyun_v4_request") {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if strings.Contains(gotAuth, "secret") {
		t.Fatal("secret leaked into Authorization")
	}
	if err := b.Get(context.Background(), "missing", &bytes.Buffer{}); !errors.Is(err, upload.ErrNotFound) {
		t.Fatalf("Get missing: %v", err)
	}
}

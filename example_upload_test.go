package upload_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/andywang2011/go-upload"
)

// Upload a small object. The driver registers itself on import
// (_ "github.com/andywang2011/go-upload/tencent" for COS, aliyun for OSS, and so on);
// needs real credentials, so it is compiled but not run.
func ExampleStorage_Upload() {
	cfg := upload.ConfigDefault()
	cfg.Provider.Name = upload.ProviderAliyun
	cfg.Aliyun = upload.AliyunConfig{
		Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
		AccessKeyID:     "from-your-secret-store",
		AccessKeySecret: "from-your-secret-store",
		Bucket:          "my-bucket",
	}
	ctx := context.Background()
	store, err := upload.NewStorage(ctx, cfg)
	if err != nil {
		fmt.Println("new storage:", err)
		return
	}
	defer store.Close()

	body := "hello from go-upload"
	key := "examples/hello.txt"
	if err := store.Upload(ctx, key, strings.NewReader(body), upload.WithContentLength(int64(len(body)))); err != nil {
		fmt.Println("upload:", err)
		return
	}
	fmt.Println("uploaded:", store.PublicURL(key))
}

package upload_test

import (
	"context"

	"github.com/andywang2011/go-upload"
)

func ExampleNewStorage() {
	// The driver registers on import: _ "github.com/andywang2011/go-upload/aliyun"
	cfg := upload.ConfigDefault()
	cfg.Provider.Name = upload.ProviderAliyun
	cfg.Aliyun = upload.AliyunConfig{
		Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
		AccessKeyID:     "...",
		AccessKeySecret: "...",
		Bucket:          "my-bucket",
	}
	store, err := upload.NewStorage(context.Background(), cfg)
	if err != nil {
		return
	}
	defer store.Close()
}

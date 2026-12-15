package aliyun

import (
	"context"
	"testing"

	upload "github.com/andywang2011/go-upload"
)

// L19: importing the module is enough for NewStorage to find the driver.
func TestDriverRegisters(t *testing.T) {
	old := newOSSClient
	newOSSClient = func(upload.AliyunConfig) (ossClientAPI, error) { return &mockOSS{}, nil }
	defer func() { newOSSClient = old }()
	{
		cfg := upload.ConfigDefault()
		cfg.Provider.Name = upload.ProviderAliyun
		cfg.Aliyun = upload.AliyunConfig{Endpoint: "e", AccessKeyID: "a", AccessKeySecret: "s", Bucket: "b"}
		st, err := upload.NewStorage(context.Background(), cfg)
		if err != nil {
			t.Fatalf("%s: %v", cfg.Provider.Name, err)
		}
		_ = st.Close()
	}
}

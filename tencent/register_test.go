package tencent

import (
	"context"
	"testing"

	upload "github.com/andywang2011/go-upload"
)

// L19: importing the module is enough for NewStorage to find the driver.
func TestS053_DriverRegisters(t *testing.T) {
	old := newCOSClient
	newCOSClient = func(upload.COSConfig) (cosAPI, error) { return &mockCOS{objects: map[string][]byte{}}, nil }
	defer func() { newCOSClient = old }()
	{
		cfg := upload.ConfigDefault()
		cfg.Provider.Name = upload.ProviderTencent
		cfg.Tencent = upload.COSConfig{SecretID: "a", SecretKey: "b", Bucket: "bk"}
		st, err := upload.NewStorage(context.Background(), cfg)
		if err != nil {
			t.Fatalf("%s: %v", cfg.Provider.Name, err)
		}
		_ = st.Close()
	}
	{
		cfg := upload.ConfigDefault()
		cfg.Provider.Name = upload.ProviderWechat
		cfg.Wechat = upload.COSConfig{SecretID: "a", SecretKey: "b", Bucket: "bk"}
		st, err := upload.NewStorage(context.Background(), cfg)
		if err != nil {
			t.Fatalf("%s: %v", cfg.Provider.Name, err)
		}
		_ = st.Close()
	}
}

package aws

import (
	"context"
	"testing"

	upload "github.com/andywang2011/go-upload"
)

// L19: importing the module is enough for NewStorage to find the driver.
func TestS053_DriverRegisters(t *testing.T) {
	old := newAWSClient
	newAWSClient = func(upload.AWSConfig) (awsAPI, error) { return &mockAWS{objects: map[string][]byte{}}, nil }
	defer func() { newAWSClient = old }()
	{
		cfg := upload.ConfigDefault()
		cfg.Provider.Name = upload.ProviderAWS
		cfg.AWS = upload.AWSConfig{Region: "r", AccessKeyID: "a", SecretAccessKey: "s", Bucket: "b"}
		st, err := upload.NewStorage(context.Background(), cfg)
		if err != nil {
			t.Fatalf("%s: %v", cfg.Provider.Name, err)
		}
		_ = st.Close()
	}
}

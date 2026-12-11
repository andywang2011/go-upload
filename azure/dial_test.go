package azure

import (
	"encoding/base64"
	"testing"

	upload "github.com/andywang2011/go-upload"
)

func TestNewAzureClientFromConfig_validKey(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("01234567890123456789012345678901"))
	_, err := newAzureClientFromConfig(upload.AzureConfig{AccountName: "acct", AccountKey: key})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDefaultNewAzureClient(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("01234567890123456789012345678901"))
	_, err := defaultNewAzureClient(upload.AzureConfig{AccountName: "acct", AccountKey: key, Container: "c"})
	if err != nil {
		t.Fatal(err)
	}
}

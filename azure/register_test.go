package azure

import (
	"context"
	"testing"

	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
	upload "github.com/andywang2011/go-upload"
)

// L19: importing the module is enough for NewStorage to find the driver.
func TestS053_DriverRegisters(t *testing.T) {
	restore := saveAzureHooks()
	defer restore()
	old := newAzureClient
	defer func() { newAzureClient = old }()
	newAzureClient = func(upload.AzureConfig) (*azblob.Client, error) { return &azblob.Client{}, nil }
	azurePing = func(*azureBackend, context.Context) error { return nil }
	{
		cfg := upload.ConfigDefault()
		cfg.Provider.Name = upload.ProviderAzure
		cfg.Azure = upload.AzureConfig{AccountName: "a", AccountKey: "k", Container: "c"}
		st, err := upload.NewStorage(context.Background(), cfg)
		if err != nil {
			t.Fatalf("%s: %v", cfg.Provider.Name, err)
		}
		_ = st.Close()
	}
}

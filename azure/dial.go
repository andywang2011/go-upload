package azure

import (
	upload "github.com/andywang2011/go-upload"
)

func init() {
	upload.Register(upload.ProviderAzure, func(cfg upload.Config) (upload.Backend, error) {
		return newAzureBackend(cfg.Azure, cfg.Multipart)
	})
}

var newAzureClient = defaultNewAzureClient

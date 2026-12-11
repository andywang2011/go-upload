package aws

import (
	upload "github.com/andywang2011/go-upload"
)

func init() {
	upload.Register(upload.ProviderAWS, func(cfg upload.Config) (upload.Backend, error) {
		return newAWSBackend(cfg.AWS, cfg.Multipart)
	})
}

var newAWSClient = defaultNewAWSClient

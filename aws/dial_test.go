package aws

import (
	"testing"

	upload "github.com/andywang2011/go-upload"
)

func TestDefaultNewAWSClient(t *testing.T) {
	_, err := defaultNewAWSClient(upload.AWSConfig{
		Region: "us-east-1", AccessKeyID: "a", SecretAccessKey: "b", Bucket: "bk",
	})
	if err != nil {
		t.Fatal(err)
	}
}

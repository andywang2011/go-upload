package upload_test

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	upload "github.com/andywang2011/go-upload"
)

// L19: the root package carries no cloud SDK; drivers register themselves.
func TestRootHasNoCloudSDK(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", ".").Output()
	if err != nil {
		t.Skip(err)
	}
	for _, sdk := range []string{"aliyun-oss-go-sdk", "alibabacloud-oss-go-sdk", "aws-sdk-go-v2", "azure-sdk-for-go", "cos-go-sdk"} {
		if strings.Contains(string(out), sdk) {
			t.Errorf("root package still links %s", sdk)
		}
	}
}

func TestUnregisteredProviderNamesTheImport(t *testing.T) {
	cfg := upload.Config{}
	cfg.Provider.Name = upload.ProviderAWS
	cfg.AWS = upload.AWSConfig{Region: "r", Bucket: "b", AccessKeyID: "a", SecretAccessKey: "s"}
	_, err := upload.NewStorage(context.Background(), cfg)
	if !errors.Is(err, upload.ErrInvalidConfig) || !strings.Contains(err.Error(), "go-upload/aws") {
		t.Fatalf("err=%v", err)
	}
}

package upload

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestConfigNeverPrintsSecrets(t *testing.T) {
	c := ConfigDefault()
	c.Aliyun = AliyunConfig{AccessKeyID: "id", AccessKeySecret: "ali-secret"}
	c.Tencent = COSConfig{SecretID: "sid", SecretKey: "cos-secret"}
	c.AWS = AWSConfig{AccessKeyID: "i", SecretAccessKey: "aws-secret", SessionToken: "aws-token"}
	c.Azure = AzureConfig{AccountName: "a", AccountKey: "az-secret"}
	var js strings.Builder
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	out := fmt.Sprintf("%v %+v %#v %v %v", c, c, c, c.Aliyun, c.AWS) + js.String()
	for _, s := range []string{"ali-secret", "cos-secret", "aws-secret", "aws-token", "az-secret"} {
		if strings.Contains(out, s) {
			t.Fatalf("%s leaked", s)
		}
	}
}

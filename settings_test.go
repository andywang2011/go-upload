package upload

import (
	"errors"
	"testing"
)

// S-123: one mapping from settings keys to provider fields, shared by every app.
func TestApplySettings(t *testing.T) {
	values := map[string]string{
		"endpoint": "e", "bucket": "b", "region": "r", "host": "https://cdn", "base_url": "https://base", "app_id": "125",
		"access_key_id": "id", "access_key_secret": "sec", "secret_id": "sid", "secret_key": "skey",
		"secret_access_key": "sak", "session_token": "st", "account_name": "acc", "account_key": "ak", "container": "c",
	}
	get := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	apply := func(provider string, m map[string]string) Config {
		cfg := ConfigDefault()
		cfg.Provider.Name = provider
		if err := cfg.ApplySettings(get(m)); err != nil {
			t.Fatalf("%s: %v", provider, err)
		}
		return cfg
	}
	if got, want := apply(ProviderAliyun, values).Aliyun, (AliyunConfig{Endpoint: "e", Region: "r", AccessKeyID: "id", AccessKeySecret: "sec", Bucket: "b", CDNHost: "https://cdn"}); got != want {
		t.Errorf("aliyun %+v", got)
	}
	old := apply(ProviderAliyun, map[string]string{"access_keyid": "id2", "access_keysecret": "sec2", "cdn_host": "https://c2"}).Aliyun
	if old.AccessKeyID != "id2" || old.AccessKeySecret != "sec2" || old.CDNHost != "https://c2" {
		t.Errorf("aliyun legacy keys %+v", old)
	}
	cos := COSConfig{Region: "r", SecretID: "sid", SecretKey: "skey", Bucket: "b", AppID: "125", CDNHost: "https://cdn", BaseURL: "https://base"}
	if got := apply(ProviderTencent, values).Tencent; got != cos {
		t.Errorf("tencent %+v", got)
	}
	if got := apply(ProviderWechat, values).Wechat; got != cos {
		t.Errorf("wechat %+v", got)
	}
	if got := apply(ProviderTencent, map[string]string{"secretid": "x", "secretkey": "y"}).Tencent; got.SecretID != "x" || got.SecretKey != "y" {
		t.Errorf("tencent legacy keys %+v", got)
	}
	if got, want := apply(ProviderAWS, values).AWS, (AWSConfig{Region: "r", AccessKeyID: "id", SecretAccessKey: "sak", SessionToken: "st", Bucket: "b", Endpoint: "e", CDNHost: "https://cdn"}); got != want {
		t.Errorf("aws %+v", got)
	}
	if got, want := apply(ProviderAzure, values).Azure, (AzureConfig{AccountName: "acc", AccountKey: "ak", Container: "c", Endpoint: "e", CDNHost: "https://cdn"}); got != want {
		t.Errorf("azure %+v", got)
	}
	cfg := ConfigDefault()
	cfg.Provider.Name = "nope"
	if err := cfg.ApplySettings(get(values)); !errors.Is(err, ErrInvalidConfig) {
		t.Errorf("unknown provider err=%v", err)
	}
}

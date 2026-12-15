package upload

import "fmt"

// ApplySettings fills the section of c that belongs to c.Provider.Name from
// string settings, so callers share one mapping from keys to fields whatever
// they load configuration with. get returns "" for a key that is not set.
//
// Keys are endpoint, region, bucket, container, host (or cdn_host), base_url,
// app_id, session_token, account_name, account_key and the credential names of
// each provider: access_key_id / access_key_secret (Aliyun, also written
// access_keyid / access_keysecret), secret_id / secret_key (COS, also secretid /
// secretkey) and access_key_id / secret_access_key (AWS).
func (c *Config) ApplySettings(get func(key string) string) error {
	first := func(keys ...string) string {
		for _, k := range keys {
			if v := get(k); v != "" {
				return v
			}
		}
		return ""
	}
	host := first("host", "cdn_host")
	cos := func() COSConfig {
		return COSConfig{
			Region: get("region"), SecretID: first("secret_id", "secretid"), SecretKey: first("secret_key", "secretkey"),
			Bucket: get("bucket"), AppID: get("app_id"), CDNHost: host, BaseURL: get("base_url"),
		}
	}
	switch c.Provider.Name {
	case ProviderAliyun:
		c.Aliyun = AliyunConfig{
			Endpoint: get("endpoint"), Region: get("region"), AccessKeyID: first("access_key_id", "access_keyid"),
			AccessKeySecret: first("access_key_secret", "access_keysecret"), Bucket: get("bucket"), CDNHost: host,
		}
	case ProviderTencent:
		c.Tencent = cos()
	case ProviderWechat:
		c.Wechat = cos()
	case ProviderAWS:
		c.AWS = AWSConfig{
			Region: get("region"), AccessKeyID: get("access_key_id"), SecretAccessKey: get("secret_access_key"),
			SessionToken: get("session_token"), Bucket: get("bucket"), Endpoint: get("endpoint"), CDNHost: host,
		}
	case ProviderAzure:
		c.Azure = AzureConfig{
			AccountName: get("account_name"), AccountKey: get("account_key"), Container: get("container"),
			Endpoint: get("endpoint"), CDNHost: host,
		}
	default:
		return fmt.Errorf("%w: provider %q", ErrInvalidConfig, c.Provider.Name)
	}
	return nil
}

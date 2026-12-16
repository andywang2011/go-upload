package upload

import (
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// Provider names accepted by Config.Provider.
const (
	ProviderAliyun  = "aliyun"
	ProviderTencent = "tencent"
	ProviderWechat  = "wechat"
	ProviderAWS     = "aws"
	ProviderAzure   = "azure"
)

const (
	// DefaultPartSize is the multipart part size used when none is configured.
	DefaultPartSize      = 8 * 1024 * 1024
	defaultConcurrency   = 4
	defaultThreshold     = 100 * 1024 * 1024
	defaultTencentRegion = "ap-shanghai"
)

// MultipartConfig controls chunked transfers.
type MultipartConfig struct {
	// PartSize is the upload part size in bytes.
	PartSize int64
	// Concurrency is the number of parallel part uploads (default 4; 1 uploads one
	// part at a time). Up to Concurrency * PartSize bytes are buffered.
	Concurrency int
	// Threshold is the file size above which multipart upload is used.
	Threshold int64
	// DownloadPartSize is the chunk size for ranged downloads.
	DownloadPartSize int64
}

// RetryConfig controls startup connectivity retry.
type RetryConfig struct {
	// MaxAttempts is the total number of connection attempts.
	MaxAttempts int
	// InitialDelay is the base delay before the first retry.
	InitialDelay time.Duration
	// MaxDelay caps exponential backoff delay.
	MaxDelay time.Duration
	// Multiplier scales delay after each failed attempt.
	Multiplier float64
}

// Config holds provider credentials and tuning.
type Config struct {
	// Provider selects the active storage backend.
	Provider ProviderSettings
	// Aliyun holds Aliyun OSS credentials when Provider is aliyun.
	Aliyun AliyunConfig
	// Tencent holds Tencent COS credentials when Provider is tencent.
	Tencent COSConfig
	// Wechat holds WeChat COS credentials when Provider is wechat.
	Wechat COSConfig
	// AWS holds Amazon S3 credentials when Provider is aws.
	AWS AWSConfig
	// Azure holds Azure Blob credentials when Provider is azure.
	Azure AzureConfig
	// Multipart tunes chunked upload/download behavior.
	Multipart MultipartConfig
	// Retry controls startup connectivity retry.
	Retry RetryConfig
}

// ProviderSettings selects active backend.
type ProviderSettings struct {
	// Name is one of ProviderAliyun, ProviderTencent, ProviderWechat, ProviderAWS, ProviderAzure.
	Name string
}

// AliyunConfig is Aliyun OSS settings.
type AliyunConfig struct {
	// Endpoint is the OSS endpoint URL, e.g. oss-cn-hangzhou.aliyuncs.com.
	Endpoint string
	// Region is the OSS region used for V4 signing, e.g. cn-hangzhou. Optional:
	// when empty it is derived from a standard endpoint
	// (oss-<region>[-internal].aliyuncs.com); set it for custom domains.
	Region string
	// AccessKeyID is the Aliyun access key ID.
	AccessKeyID string
	// AccessKeySecret is the Aliyun access key secret.
	AccessKeySecret string
	// Bucket is the target OSS bucket name.
	Bucket string
	// CDNHost is the optional CDN base URL for public object URLs.
	CDNHost string
}

// COSConfig is Tencent/WeChat COS settings.
type COSConfig struct {
	// Region is the COS region (e.g. ap-shanghai).
	Region string
	// SecretID is the Tencent Cloud secret ID.
	SecretID string
	// SecretKey is the Tencent Cloud secret key.
	SecretKey string
	// Bucket is the bucket name without app ID suffix.
	Bucket string
	// AppID is the Tencent Cloud app ID appended to the bucket.
	AppID string
	// CDNHost is the optional CDN base URL for public object URLs.
	CDNHost string
	// BaseURL is an optional custom API base URL.
	BaseURL string
}

// AWSConfig is Amazon S3 settings.
type AWSConfig struct {
	// Region is the AWS region (e.g. us-east-1).
	Region string
	// AccessKeyID is the AWS access key ID.
	AccessKeyID string
	// SecretAccessKey is the AWS secret access key.
	SecretAccessKey string
	// SessionToken is the optional STS session token.
	SessionToken string
	// Bucket is the S3 bucket name.
	Bucket string
	// Endpoint is an optional custom S3-compatible endpoint.
	Endpoint string
	// CDNHost is the optional CDN base URL for public object URLs.
	CDNHost string
}

// AzureConfig is Azure Blob settings.
type AzureConfig struct {
	// AccountName is the storage account name.
	AccountName string
	// AccountKey is the storage account access key.
	AccountKey string
	// Container is the blob container name.
	Container string
	// Endpoint is an optional custom blob endpoint.
	Endpoint string
	// CDNHost is the optional CDN base URL for public object URLs.
	CDNHost string
}

// ConfigDefault returns tuning defaults (provider block must still be set).
func ConfigDefault() Config {
	return Config{
		Multipart: MultipartConfig{
			PartSize:         DefaultPartSize,
			Concurrency:      defaultConcurrency,
			Threshold:        defaultThreshold,
			DownloadPartSize: DefaultPartSize,
		},
		Retry: DefaultRetryConfig(),
	}
}

// DefaultRetryConfig returns startup retry defaults.
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
	}
}

// Validate applies defaults and checks provider-specific required fields.
func (c *Config) Validate() error {
	if c.Provider.Name == "" {
		return fmt.Errorf("%w: provider name is required", ErrInvalidConfig)
	}
	if c.Multipart.PartSize <= 0 {
		c.Multipart.PartSize = DefaultPartSize
	}
	if c.Multipart.Concurrency <= 0 {
		c.Multipart.Concurrency = defaultConcurrency
	}
	if c.Multipart.Threshold <= 0 {
		c.Multipart.Threshold = defaultThreshold
	}
	if c.Multipart.DownloadPartSize <= 0 {
		c.Multipart.DownloadPartSize = c.Multipart.PartSize
	}
	if c.Retry.MaxAttempts <= 0 {
		c.Retry = DefaultRetryConfig()
	} else {
		normalizeRetry(&c.Retry)
	}
	if err := c.secureEndpoints(); err != nil {
		return err
	}
	switch c.Provider.Name {
	case ProviderAliyun:
		if !c.Aliyun.valid() {
			return fmt.Errorf("%w: aliyun endpoint, keys, and bucket required", ErrInvalidConfig)
		}
	case ProviderTencent:
		if !c.Tencent.valid() {
			return fmt.Errorf("%w: tencent cos region, keys, and bucket required", ErrInvalidConfig)
		}
	case ProviderWechat:
		if !c.Wechat.valid() {
			return fmt.Errorf("%w: wechat cos region, keys, and bucket required", ErrInvalidConfig)
		}
	case ProviderAWS:
		if !c.AWS.valid() {
			return fmt.Errorf("%w: aws region, keys, and bucket required", ErrInvalidConfig)
		}
	case ProviderAzure:
		if !c.Azure.valid() {
			return fmt.Errorf("%w: azure account, key, and container required", ErrInvalidConfig)
		}
	default:
		return fmt.Errorf("%w: unknown provider %q", ErrInvalidConfig, c.Provider.Name)
	}
	return nil
}

func (a AliyunConfig) valid() bool {
	return a.Endpoint != "" && a.AccessKeyID != "" && a.AccessKeySecret != "" && a.Bucket != ""
}

func (c COSConfig) valid() bool {
	return c.SecretID != "" && c.SecretKey != "" && c.Bucket != ""
}

func (a AWSConfig) valid() bool {
	return a.Region != "" && a.AccessKeyID != "" && a.SecretAccessKey != "" && a.Bucket != ""
}

func (a AzureConfig) valid() bool {
	return a.AccountName != "" && a.AccountKey != "" && a.Container != ""
}

// RegionOrDefault returns Region, or the default Tencent region when empty.
func (c COSConfig) RegionOrDefault() string {
	if c.Region != "" {
		return c.Region
	}
	return defaultTencentRegion
}

// secureEndpoints normalizes every endpoint override to an explicit https URL.
// A bare host gets "https://" (the Aliyun OSS SDK would otherwise assume plain
// http for it); plain http is refused unless the host is loopback (local
// MinIO, Azurite and similar). Credentials and object data travel to these URLs.
func (c *Config) secureEndpoints() error {
	for _, e := range []struct {
		name string
		p    *string
	}{
		{"aliyun endpoint", &c.Aliyun.Endpoint},
		{"tencent base url", &c.Tencent.BaseURL},
		{"wechat base url", &c.Wechat.BaseURL},
		{"aws endpoint", &c.AWS.Endpoint},
		{"azure endpoint", &c.Azure.Endpoint},
	} {
		v, err := secureEndpoint(*e.p)
		if err != nil {
			return fmt.Errorf("%w: %s: %v", ErrInvalidConfig, e.name, err)
		}
		*e.p = v
	}
	return nil
}

func secureEndpoint(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("not a valid URL")
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		return raw, nil
	case "http":
		h := u.Hostname()
		if ip, perr := netip.ParseAddr(h); strings.EqualFold(h, "localhost") || (perr == nil && ip.IsLoopback()) {
			return raw, nil
		}
	}
	return "", fmt.Errorf("must be https (http is allowed for loopback only)")
}

func mask(s string) string {
	if s == "" {
		return ""
	}
	return "***"
}

// String implementations mask every secret so %v, %+v and %#v are safe.
// GoString and LogValue (slog, JSON handlers included) reuse them.
func (a AliyunConfig) String() string {
	return fmt.Sprintf("upload.AliyunConfig{Endpoint:%q Region:%q AccessKeyID:%q AccessKeySecret:%q Bucket:%q CDNHost:%q}", a.Endpoint, a.Region, a.AccessKeyID, mask(a.AccessKeySecret), a.Bucket, a.CDNHost)
}

// GoString implements fmt.GoStringer.
func (a AliyunConfig) GoString() string { return a.String() }

// LogValue implements slog.LogValuer.
func (a AliyunConfig) LogValue() slog.Value { return slog.StringValue(a.String()) }

// String masks SecretKey so %v, %+v and %#v are safe.
func (c COSConfig) String() string {
	return fmt.Sprintf("upload.COSConfig{Region:%q SecretID:%q SecretKey:%q Bucket:%q AppID:%q CDNHost:%q BaseURL:%q}", c.Region, c.SecretID, mask(c.SecretKey), c.Bucket, c.AppID, c.CDNHost, c.BaseURL)
}

// GoString implements fmt.GoStringer.
func (c COSConfig) GoString() string { return c.String() }

// LogValue implements slog.LogValuer.
func (c COSConfig) LogValue() slog.Value { return slog.StringValue(c.String()) }

// String masks SecretAccessKey and SessionToken so %v, %+v and %#v are safe.
func (a AWSConfig) String() string {
	return fmt.Sprintf("upload.AWSConfig{Region:%q AccessKeyID:%q SecretAccessKey:%q SessionToken:%q Bucket:%q Endpoint:%q CDNHost:%q}", a.Region, a.AccessKeyID, mask(a.SecretAccessKey), mask(a.SessionToken), a.Bucket, a.Endpoint, a.CDNHost)
}

// GoString implements fmt.GoStringer.
func (a AWSConfig) GoString() string { return a.String() }

// LogValue implements slog.LogValuer.
func (a AWSConfig) LogValue() slog.Value { return slog.StringValue(a.String()) }

// String masks AccountKey so %v, %+v and %#v are safe.
func (a AzureConfig) String() string {
	return fmt.Sprintf("upload.AzureConfig{AccountName:%q AccountKey:%q Container:%q Endpoint:%q CDNHost:%q}", a.AccountName, mask(a.AccountKey), a.Container, a.Endpoint, a.CDNHost)
}

// GoString implements fmt.GoStringer.
func (a AzureConfig) GoString() string { return a.String() }

// LogValue implements slog.LogValuer.
func (a AzureConfig) LogValue() slog.Value { return slog.StringValue(a.String()) }

// String renders the selected provider and every provider config in its masked
// form, so no credential reaches a log through a Config.
func (c Config) String() string {
	return fmt.Sprintf("upload.Config{Provider:%q Aliyun:%s Tencent:%s Wechat:%s AWS:%s Azure:%s}", c.Provider.Name, c.Aliyun, c.Tencent, c.Wechat, c.AWS, c.Azure)
}

// GoString implements fmt.GoStringer.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

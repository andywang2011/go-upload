// Package aliyun is the Aliyun OSS driver for ProviderAliyun of go-upload.
//
// Importing it registers the driver; use upload.NewStorage as usual:
//
//	import _ "github.com/andywang2011/go-upload/aliyun"
//
// It is built on the official OSS SDK v2 (github.com/aliyun/alibabacloud-oss-go-sdk-v2)
// and signs every request with signature V4, which is scoped to a region.
// AliyunConfig.Region may be left empty for a standard endpoint such as
// oss-cn-hangzhou.aliyuncs.com (or its -internal form); set it for a custom
// domain or an accelerate endpoint. The driver reads no environment variables.
package aliyun

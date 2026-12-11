// Package upload provides a thin, testable object storage client for major cloud providers.
//
// Design constraints (for use in application frameworks):
//   - No viper, no global singletons, no log.Fatal inside the library.
//   - Storage interface covers upload, download, list, delete, and multipart transfers.
//   - One Storage per process; reuse it across goroutines.
//   - Call Close on shutdown.
//   - Object keys are checked with RejectPathTraversal; Put may use WithMaxPutBytes.
//   - A failed or oversized multipart upload is aborted (S3, OSS, COS). Azure has no
//     abort call: uncommitted blocks are never visible and Azure removes them after
//     seven days. If a process dies mid-upload, use a bucket lifecycle rule to expire
//     incomplete uploads.
//
// Supported providers: Aliyun OSS, Tencent COS, WeChat (COS config), AWS S3, Azure Blob.
//
// Each cloud SDK lives in its own module and registers itself when imported, so a
// program only links the SDKs it uses:
//
//	import _ "github.com/andywang2011/go-upload/aliyun"  // ProviderAliyun
//	import _ "github.com/andywang2011/go-upload/tencent" // ProviderTencent, ProviderWechat
//	import _ "github.com/andywang2011/go-upload/aws"     // ProviderAWS
//	import _ "github.com/andywang2011/go-upload/azure"   // ProviderAzure
//
// Other drivers can implement Backend and call Register.
package upload

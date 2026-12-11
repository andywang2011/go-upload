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
// Nested per-provider modules are planned; drivers remain in this module for now.
package upload

# go-upload

Object storage library for Go: upload, download, list, and multipart transfers across major cloud providers.

## Install

```bash
go get github.com/andywang2011/go-upload@latest
```

## Quick start

```go
// The driver registers on import: _ "github.com/andywang2011/go-upload/aliyun"
cfg := upload.ConfigDefault()
cfg.Provider.Name = upload.ProviderAliyun
cfg.Aliyun = upload.AliyunConfig{
	Endpoint:        "oss-cn-hangzhou.aliyuncs.com",
	AccessKeyID:     "...",
	AccessKeySecret: "...",
	Bucket:          "my-bucket",
}
store, err := upload.NewStorage(ctx, cfg)
if err != nil {
	// handle
}
defer store.Close()
```

## Examples

Runnable, compile-checked examples live in the `example_test.go` files and render on pkg.go.dev (see `ExampleNewStorage` and `ExampleStorage_Upload`).

One repository, several Go modules, so you only download the SDK you use. The root module has no cloud SDK in its dependency graph:

- Drivers (import the ones you use): [aliyun](aliyun/), [tencent](tencent/), [aws](aws/), [azure](azure/).
- [ftp](ftp/): FTP / FTPS client (`github.com/andywang2011/go-upload/ftp`, merged from the former go-ftp).
- Browser STS upload helpers: `aliyun/osscred` (Aliyun OSS) and `tencent/coscred` (Tencent COS).

## License

MIT — see [LICENSE](LICENSE).

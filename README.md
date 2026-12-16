# go-upload

Object storage library for Go: upload, download, list, and multipart transfers across major cloud providers.

[![Go Reference](https://pkg.go.dev/badge/github.com/andywang2011/go-upload.svg)](https://pkg.go.dev/github.com/andywang2011/go-upload)
[![test](https://github.com/andywang2011/go-upload/actions/workflows/test.yml/badge.svg)](https://github.com/andywang2011/go-upload/actions/workflows/test.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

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

Runnable examples are the `Example*` functions in `example_test.go`; they compile and run with the test suite and render on [pkg.go.dev](https://pkg.go.dev/github.com/andywang2011/go-upload#pkg-examples).

## License

MIT — see [LICENSE](LICENSE).

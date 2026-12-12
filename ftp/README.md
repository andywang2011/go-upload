# go-upload/ftp

> Merged into the go-upload repository as a nested module (`github.com/andywang2011/go-upload/ftp`); the standalone go-ftp repository is deprecated.

Thin, testable FTP client built on [jlaffaye/ftp](https://github.com/jlaffaye/ftp).

## Install

```bash
go get github.com/andywang2011/go-upload/ftp@latest
```

## Quick start

```go
import (
	"fmt"

	"github.com/andywang2011/go-upload/ftp"
)

cfg := ftp.ConfigDefault()
cfg.Host = "127.0.0.1"
cfg.Port = 65530
cfg.User = "user"
cfg.Password = "secret"

cli, err := ftp.NewClient(cfg)
if err != nil {
	fmt.Println("connect failed")
	return
}
defer cli.Close()
fmt.Println("ok")
```

## Examples

Runnable, compile-checked examples live in `example_test.go` and `example_transfer_test.go` and render on pkg.go.dev (see `ExampleNewClient`, `ExampleClient_Upload`, `ExampleClient_Download`). Examples that need a live server are compiled but not run.

## License

MIT — see [LICENSE](LICENSE).

package ftp_test

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/andywang2011/go-upload/ftp"
)

func exampleConfig() ftp.Config {
	cfg := ftp.ConfigDefault()
	cfg.Host = "ftp.example.com"
	cfg.Port = 21
	cfg.User = "app"
	cfg.Password = "from-your-secret-store"
	cfg.TLSEnable = true // explicit FTPS
	cfg.Timeout = 30 * time.Second
	return cfg
}

// Upload from memory, list and walk a directory. Needs an FTP server, so it is
// compiled but not run.
func ExampleClient_Upload() {
	cli, err := ftp.NewClient(exampleConfig())
	if err != nil {
		fmt.Println("connect:", err)
		return
	}
	defer cli.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	if err := cli.UploadReader(ctx, strings.NewReader("stream upload\n"), "/from-memory.txt"); err != nil {
		fmt.Println("upload:", err)
		return
	}
	files := 0
	err = cli.ListEach(ctx, "/", func(e ftp.Entry) error {
		if e.Type != ftp.EntryTypeFile {
			return nil
		}
		files++
		if files >= 20 {
			return ftp.ErrStopIteration
		}
		fmt.Println(e.Name, e.Size)
		return nil
	})
	if err != nil {
		fmt.Println("list:", err)
	}
}

// Resume an interrupted download. Needs an FTP server, so it is compiled but
// not run.
func ExampleClient_Download() {
	cli, err := ftp.NewClient(exampleConfig())
	if err != nil {
		fmt.Println("connect:", err)
		return
	}
	defer cli.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	err = cli.Download(ctx, "/large-file.bin", "large-file.bin",
		ftp.WithResume(true), ftp.WithBufferSize(1<<20))
	if err != nil {
		fmt.Println("download:", err)
	}
}

package ftp

import (
	"bytes"
	"context"
	"testing"
)

// S-119: implicit FTPS speaks TLS from the first byte on every connection.
func TestImplicitFTPS(t *testing.T) {
	srv := startFTPS(t, true)
	cfg := s119Config(srv.port)
	cfg.TLSImplicit = true
	cfg.TLSCA = srv.caPEM
	old := connectFTP
	connectFTP = defaultConnectFTP
	defer func() { connectFTP = old }()

	cli, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient over implicit FTPS: %v", err)
	}
	defer cli.Close()
	var got bytes.Buffer
	if err := cli.DownloadWriter(context.Background(), "a.txt", &got); err != nil {
		t.Fatalf("download: %v", err)
	}
	if got.String() != "secret-file-contents" {
		t.Fatalf("content = %q", got.String())
	}
	if !srv.tlsPass.Load() || srv.plainPass.Load() {
		t.Fatal("password must travel inside TLS")
	}
	if !srv.protP.Load() || !srv.dataTLS.Load() || srv.dataPlain.Load() {
		t.Fatal("data connection must be TLS")
	}
}

func TestImplicitFTPSDefaultsToPort990(t *testing.T) {
	cfg := Config{Host: "h", User: "u", Password: "p", TLSImplicit: true}
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 990 {
		t.Fatalf("port = %d", cfg.Port)
	}
}

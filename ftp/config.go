package ftp

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"
)

// Config holds FTP connection settings. Credentials must be set by the caller (no anonymous default).
//
// TLS / FTPS: set TLSEnable for explicit FTPS (AUTH TLS, with PROT P so data connections are
// encrypted as well) and optionally TLSCA to pin the root CA. Plain FTP sends the password and file
// contents in the clear and must be requested explicitly with AllowCleartext (for example when an
// external proxy or VPN already protects the link). Set TLSImplicit for implicit FTPS (port 990).
type Config struct {
	// Host is the server hostname or IP (required).
	Host string
	// Port is the control port (default 21).
	Port int
	// User is the login name (required).
	User string
	// Password is the login password (required).
	Password string
	// Timeout bounds the dial, the server banner, each control command and each data-connection
	// read/write (a refreshed per-I/O deadline, not a total transfer limit). Default 30s.
	Timeout time.Duration
	// TransferBufferSize is the default io buffer for uploads/downloads (default 256KiB).
	TransferBufferSize int
	// TLSEnable turns on explicit FTPS (AUTH TLS, then PBSZ 0 / PROT P so data connections are TLS too).
	TLSEnable bool
	// TLSImplicit selects implicit FTPS: TLS from the first byte, port 990 by default. It turns TLS
	// on by itself; TLSEnable is then not needed.
	TLSImplicit bool
	// TLSCA is an optional PEM root CA used to verify the server certificate (system roots when empty).
	TLSCA string
	// TLSServerName overrides the name verified in the server certificate (default Host).
	TLSServerName string
	// AllowCleartext permits plain FTP (USER/PASS and file contents unencrypted). Required when TLSEnable is false.
	AllowCleartext bool
}

const (
	defaultPort           = 21
	defaultImplicitPort   = 990
	defaultTransferBuffer = 256 << 10
)

// ConfigDefault returns port, timeout, and buffer defaults only. Host, User, and Password must be set by the caller.
func ConfigDefault() Config {
	return Config{
		Port:               defaultPort,
		Timeout:            30 * time.Second,
		TransferBufferSize: defaultTransferBuffer,
	}
}

// Validate checks required fields and fills defaults for port, timeout, and buffer size.
func (c *Config) Validate() error {
	if c.Host == "" {
		return errors.New("ftp: host is required")
	}
	if c.User == "" {
		return errors.New("ftp: user is required")
	}
	if c.Password == "" {
		return errors.New("ftp: password is required")
	}
	if err := c.validateTransportSecurity(); err != nil {
		return err
	}
	if c.Port == 0 && c.TLSImplicit {
		c.Port = defaultImplicitPort
	}
	if c.Port == 0 {
		c.Port = defaultPort
	}
	if c.Timeout == 0 {
		c.Timeout = 30 * time.Second
	}
	if c.TransferBufferSize == 0 {
		c.TransferBufferSize = defaultTransferBuffer
	}
	return nil
}

// validateTransportSecurity refuses plain FTP unless AllowCleartext is set, and checks the TLS settings.
func (c *Config) validateTransportSecurity() error {
	if !c.useTLS() {
		if !c.AllowCleartext {
			return ErrCleartextNotAllowed
		}
		return nil
	}
	if _, err := c.tlsConfig(); err != nil {
		return err
	}
	return nil
}

func (c Config) useTLS() bool { return c.TLSEnable || c.TLSImplicit }

// tlsConfig builds the client TLS config for FTPS; it returns nil when TLS is off.
func (c Config) tlsConfig() (*tls.Config, error) {
	if !c.useTLS() {
		return nil, nil
	}
	name := c.TLSServerName
	if name == "" {
		name = c.Host
	}
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, ServerName: name}
	if c.TLSCA != "" {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM([]byte(c.TLSCA)) {
			return nil, errors.New("ftp: failed to parse tls_ca PEM")
		}
		cfg.RootCAs = pool
	}
	return cfg, nil
}

func (c Config) transferBufferSize() int {
	if c.TransferBufferSize > 0 {
		return c.TransferBufferSize
	}
	return defaultTransferBuffer
}

// Addr returns host:port (call Validate first to apply default port).
func (c Config) Addr() string {
	return c.Host + ":" + strconv.Itoa(c.Port)
}

// String masks the password; GoString and LogValue keep %#v and slog handlers
// (JSON included) on the same masked form.
func (c Config) String() string {
	pw := ""
	if c.Password != "" {
		pw = "***"
	}
	return fmt.Sprintf("ftp.Config{Host:%q Port:%d User:%q Password:%q Timeout:%s TLSEnable:%t TLSImplicit:%t AllowCleartext:%t}",
		c.Host, c.Port, c.User, pw, c.Timeout, c.TLSEnable, c.TLSImplicit, c.AllowCleartext)
}

// GoString implements fmt.GoStringer.
func (c Config) GoString() string { return c.String() }

// LogValue implements slog.LogValuer.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

package ftp

import (
	"crypto/tls"
	"fmt"
	"net"
	"sync/atomic"

	ftplib "github.com/jlaffaye/ftp"
)

// Client is the full FTP capability set (upload, download, list, close). Use narrow interfaces when mocking.
type Client interface {
	Uploader
	Downloader
	Lister
	Close() error
}

var _ Client = (*ftpClient)(nil)

type ftpClient struct {
	conn        ftpConn
	transferBuf int
}

// connectFTP is replaced in tests; production uses defaultConnectFTP.
var connectFTP = defaultConnectFTP

func defaultConnectFTP(cfg Config) (ftpConn, error) {
	if !cfg.useTLS() && !cfg.AllowCleartext {
		return nil, ErrCleartextNotAllowed
	}
	tlsCfg, err := cfg.tlsConfig()
	if err != nil {
		return nil, err
	}
	tracker := &connTracker{}
	opts := []ftplib.DialOption{
		ftplib.DialWithTimeout(cfg.Timeout),
		ftplib.DialWithDialFunc(newDialFunc(cfg, tlsCfg, tracker)),
	}
	switch {
	case cfg.TLSImplicit:
		// The dial func performs TLS; this makes the library send PBSZ / PROT P.
		opts = append(opts, ftplib.DialWithTLS(tlsCfg))
	case tlsCfg != nil:
		opts = append(opts, ftplib.DialWithExplicitTLS(tlsCfg))
	}
	conn, err := ftplib.Dial(cfg.Addr(), opts...)
	if err != nil {
		return nil, fmt.Errorf("ftp dial: %w", err)
	}
	if err = conn.Login(cfg.User, cfg.Password); err != nil {
		_ = conn.Quit()
		return nil, fmt.Errorf("ftp login: %w", err)
	}
	return &jlaffayeConn{ServerConn: conn, tracker: tracker}, nil
}

// newDialFunc dials both the control connection (first call) and the data connections (later
// calls) with Config.Timeout applied to every read and write. When a dial func is set, the FTP
// library no longer wraps data connections in TLS itself, so this does it for PROT P.
func newDialFunc(cfg Config, tlsCfg *tls.Config, tracker *connTracker) func(network, address string) (net.Conn, error) {
	dialer := net.Dialer{Timeout: cfg.Timeout}
	var calls atomic.Int32
	return func(network, address string) (net.Conn, error) {
		raw, err := dialer.Dial(network, address)
		if err != nil {
			return nil, err
		}
		dc := &deadlineConn{Conn: raw, timeout: cfg.Timeout}
		tracker.add(dc)
		first := calls.Add(1) == 1
		if tlsCfg == nil || (first && !cfg.TLSImplicit) {
			return dc, nil // explicit FTPS: the library upgrades the control connection after AUTH TLS
		}
		return tls.Client(dc, tlsCfg), nil
	}
}

// NewClient dials, logs in, and returns a ready Client. Caller must Close when done.
func NewClient(cfg Config) (Client, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	conn, err := connectFTP(cfg)
	if err != nil {
		return nil, err
	}
	return &ftpClient{conn: conn, transferBuf: cfg.transferBufferSize()}, nil
}

// Close sends QUIT and releases the connection. Safe on nil receiver.
func (c *ftpClient) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	err := c.conn.Quit()
	c.conn = nil
	return err
}

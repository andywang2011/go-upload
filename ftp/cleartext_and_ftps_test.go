package ftp

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/textproto"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// tlsFTPServer is a minimal explicit-FTPS server (AUTH TLS) that records how credentials arrived.
type tlsFTPServer struct {
	ln       net.Listener
	port     int
	caPEM    string
	wg       sync.WaitGroup
	mu       sync.Mutex
	conns    []net.Conn
	accepted atomic.Int32

	plainPass atomic.Bool // PASS seen on the cleartext channel
	tlsPass   atomic.Bool // PASS seen inside TLS
	protP     atomic.Bool // PROT P seen
	dataTLS   atomic.Bool // a data connection completed a TLS handshake
	dataPlain atomic.Bool // a data connection spoke cleartext
}

func newTestCert(t *testing.T) (tls.Certificate, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "ftp.test"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		DNSNames:              []string{"ftp.test"},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	pemCert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, string(pemCert)
}

func startTLSFTP(t *testing.T) *tlsFTPServer { return startFTPS(t, false) }

// startFTPS serves explicit FTPS, or implicit FTPS (TLS from the first byte).
func startFTPS(t *testing.T, implicit bool) *tlsFTPServer {
	t.Helper()
	cert, caPEM := newTestCert(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &tlsFTPServer{ln: ln, port: ln.Addr().(*net.TCPAddr).Port, caPEM: caPEM}
	tlsCfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			s.accepted.Add(1)
			s.mu.Lock()
			s.conns = append(s.conns, c)
			s.mu.Unlock()
			s.wg.Add(1)
			go func() {
				defer s.wg.Done()
				if implicit {
					s.handle(tls.Server(c, tlsCfg), tlsCfg, true)
					return
				}
				s.handle(c, tlsCfg, false)
			}()
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		s.mu.Lock()
		for _, c := range s.conns {
			_ = c.Close()
		}
		s.mu.Unlock()
		s.wg.Wait()
	})
	return s
}

func (s *tlsFTPServer) handle(c net.Conn, tlsCfg *tls.Config, secure bool) {
	defer c.Close()
	tc := textproto.NewConn(c)
	_ = tc.PrintfLine("220 tls ftp ready")
	var pasv net.Listener
	defer func() {
		if pasv != nil {
			_ = pasv.Close()
		}
	}()
	for {
		line, err := tc.ReadLine()
		if err != nil {
			return
		}
		cmd, _, _ := strings.Cut(line, " ")
		switch cmd {
		case "AUTH":
			_ = tc.PrintfLine("234 AUTH TLS ok")
			tconn := tls.Server(c, tlsCfg)
			if err := tconn.Handshake(); err != nil {
				return
			}
			tc = textproto.NewConn(tconn)
			secure = true
		case "USER":
			_ = tc.PrintfLine("331 password")
		case "PASS":
			if secure {
				s.tlsPass.Store(true)
			} else {
				s.plainPass.Store(true)
			}
			_ = tc.PrintfLine("230 logged in")
		case "PBSZ":
			_ = tc.PrintfLine("200 PBSZ=0")
		case "PROT":
			if strings.HasSuffix(line, " P") {
				s.protP.Store(true)
			}
			_ = tc.PrintfLine("200 PROT ok")
		case "FEAT":
			_ = tc.PrintfLine("211-Features:\r\n AUTH TLS\r\n PBSZ\r\n PROT\r\n211 End")
		case "TYPE", "OPTS":
			_ = tc.PrintfLine("200 ok")
		case "PASV":
			dl, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				_ = tc.PrintfLine("425 fail")
				continue
			}
			pasv = dl
			p := dl.Addr().(*net.TCPAddr).Port
			_ = tc.PrintfLine("227 Entering Passive Mode (127,0,0,1,%d,%d).", p/256, p%256)
		case "RETR":
			if pasv == nil {
				_ = tc.PrintfLine("425 no PASV")
				continue
			}
			_ = tc.PrintfLine("150 opening")
			s.serveData(pasv, tlsCfg)
			pasv = nil
			_ = tc.PrintfLine("226 done")
		case "QUIT":
			_ = tc.PrintfLine("221 bye")
			return
		default:
			_ = tc.PrintfLine("502 %s", cmd)
		}
	}
}

// serveData accepts one data connection and sends a payload, recording whether it was TLS.
func (s *tlsFTPServer) serveData(dl net.Listener, tlsCfg *tls.Config) {
	defer dl.Close()
	dc, err := dl.Accept()
	if err != nil {
		return
	}
	defer dc.Close()
	tconn := tls.Server(dc, tlsCfg)
	_ = tconn.SetDeadline(time.Now().Add(2 * time.Second))
	if err := tconn.Handshake(); err != nil {
		s.dataPlain.Store(true)
		return
	}
	s.dataTLS.Store(true)
	_, _ = tconn.Write([]byte("secret-file-contents"))
	_ = tconn.Close()
}

func s119Config(port int) Config {
	return Config{Host: "127.0.0.1", Port: port, User: "u", Password: "p", Timeout: 3 * time.Second}
}

func TestValidate_CleartextRequiresExplicitOptIn(t *testing.T) {
	cfg := s119Config(21)
	err := cfg.Validate()
	if !errors.Is(err, ErrCleartextNotAllowed) {
		t.Fatalf("Validate = %v, want ErrCleartextNotAllowed", err)
	}
	cfg.AllowCleartext = true
	if err := cfg.Validate(); err != nil {
		t.Fatalf("explicit AllowCleartext rejected: %v", err)
	}
	cfg = s119Config(21)
	cfg.TLSEnable = true
	if err := cfg.Validate(); err != nil {
		t.Fatalf("TLSEnable rejected: %v", err)
	}
	cfg.TLSCA = "not a pem"
	if err := cfg.Validate(); err == nil {
		t.Fatal("garbage TLSCA accepted")
	}
}

func TestNewClient_DoesNotDialCleartextByDefault(t *testing.T) {
	srv := startTLSFTP(t)
	_, err := NewClient(s119Config(srv.port))
	if !errors.Is(err, ErrCleartextNotAllowed) {
		t.Fatalf("NewClient = %v, want ErrCleartextNotAllowed", err)
	}
	if n := srv.accepted.Load(); n != 0 {
		t.Fatalf("server saw %d connection(s); nothing may be dialed without TLS or AllowCleartext", n)
	}
	if srv.plainPass.Load() {
		t.Fatal("password was sent in cleartext")
	}
}

func TestDefaultConnect_RefusesCleartextToo(t *testing.T) {
	srv := startTLSFTP(t)
	if _, err := defaultConnectFTP(s119Config(srv.port)); !errors.Is(err, ErrCleartextNotAllowed) {
		t.Fatalf("defaultConnectFTP = %v, want ErrCleartextNotAllowed", err)
	}
	if n := srv.accepted.Load(); n != 0 {
		t.Fatalf("server saw %d connection(s)", n)
	}
}

func TestExplicitFTPS_LoginInsideTLS(t *testing.T) {
	srv := startTLSFTP(t)
	cfg := s119Config(srv.port)
	cfg.TLSEnable = true
	cfg.TLSCA = srv.caPEM
	old := connectFTP
	connectFTP = defaultConnectFTP
	defer func() { connectFTP = old }()

	cli, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("NewClient over FTPS: %v", err)
	}
	defer cli.Close()
	if !srv.tlsPass.Load() || srv.plainPass.Load() {
		t.Fatalf("PASS tls=%v plain=%v, want TLS only", srv.tlsPass.Load(), srv.plainPass.Load())
	}
	if !srv.protP.Load() {
		t.Fatal("PROT P not negotiated: data connections would be cleartext")
	}
}

func TestExplicitFTPS_UnknownCAIsRejected(t *testing.T) {
	srv := startTLSFTP(t)
	cfg := s119Config(srv.port)
	cfg.TLSEnable = true // no TLSCA: system roots do not trust the test certificate
	old := connectFTP
	connectFTP = defaultConnectFTP
	defer func() { connectFTP = old }()

	if _, err := NewClient(cfg); err == nil {
		t.Fatal("server certificate signed by an unknown CA was accepted")
	}
	if srv.tlsPass.Load() || srv.plainPass.Load() {
		t.Fatal("password was sent to an unverified server")
	}
}

func TestExplicitFTPS_ServerNameOverride(t *testing.T) {
	srv := startTLSFTP(t)
	cfg := s119Config(srv.port)
	cfg.Host = "localhost" // not in the certificate SAN list
	cfg.TLSEnable = true
	cfg.TLSCA = srv.caPEM
	old := connectFTP
	connectFTP = defaultConnectFTP
	defer func() { connectFTP = old }()

	if _, err := NewClient(cfg); err == nil {
		t.Fatal("hostname mismatch accepted")
	}
	cfg.TLSServerName = "ftp.test"
	cli, err := NewClient(cfg)
	if err != nil {
		t.Fatalf("TLSServerName override failed: %v", err)
	}
	_ = cli.Close()
}

func TestExplicitFTPS_DataConnectionIsTLS(t *testing.T) {
	srv := startTLSFTP(t)
	cfg := s119Config(srv.port)
	cfg.TLSEnable = true
	cfg.TLSCA = srv.caPEM
	old := connectFTP
	connectFTP = defaultConnectFTP
	defer func() { connectFTP = old }()

	cli, err := NewClient(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	var sink bytesSink
	if err := cli.DownloadWriter(context.Background(), "/file.txt", &sink); err != nil {
		t.Fatalf("download over FTPS: %v", err)
	}
	if string(sink.b) != "secret-file-contents" {
		t.Fatalf("payload = %q", sink.b)
	}
	if !srv.dataTLS.Load() || srv.dataPlain.Load() {
		t.Fatalf("data connection tls=%v plain=%v, want TLS only", srv.dataTLS.Load(), srv.dataPlain.Load())
	}
}

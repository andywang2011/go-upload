package ftp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/textproto"
	"strings"
	"sync"
	"testing"
	"time"
)

// stallServer accepts connections and stalls: either it never sends the 220 banner, or it
// logs in normally and then never answers any further command.
type stallServer struct {
	ln   net.Listener
	port int
	wg   sync.WaitGroup
	mu   sync.Mutex
	cs   []net.Conn
}

func startStallServer(t *testing.T, sendBanner bool) *stallServer {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := &stallServer{ln: ln, port: ln.Addr().(*net.TCPAddr).Port}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			s.mu.Lock()
			s.cs = append(s.cs, c)
			s.mu.Unlock()
			s.wg.Add(1)
			go func() {
				defer s.wg.Done()
				defer c.Close()
				if !sendBanner {
					_, _ = c.Read(make([]byte, 1)) // hold the connection open and silent
					return
				}
				tc := textproto.NewConn(c)
				_ = tc.PrintfLine("220 ready")
				for {
					line, err := tc.ReadLine()
					if err != nil {
						return
					}
					switch cmd, _, _ := strings.Cut(line, " "); cmd {
					case "FEAT":
						_ = tc.PrintfLine("211 End")
					case "USER":
						_ = tc.PrintfLine("331 password")
					case "PASS":
						_ = tc.PrintfLine("230 ok")
					case "TYPE", "OPTS":
						_ = tc.PrintfLine("200 ok")
					case "QUIT":
						return
					default:
						// SIZE, PASV, EPSV, LIST, STOR, RETR ...: no answer, ever.
					}
				}
			}()
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		s.mu.Lock()
		for _, c := range s.cs {
			_ = c.Close()
		}
		s.mu.Unlock()
		s.wg.Wait()
	})
	return s
}

func stallConfig(port int, timeout time.Duration) Config {
	return Config{Host: "127.0.0.1", Port: port, User: "u", Password: "p", Timeout: timeout, AllowCleartext: true}
}

// within runs fn and fails the test if it does not return in d. fn returns a failure message
// ("" when fine) so that nothing touches t from a goroutine that may outlive the test.
func within(t *testing.T, d time.Duration, what string, fn func() string) {
	t.Helper()
	done := make(chan string, 1)
	go func() { done <- fn() }()
	select {
	case msg := <-done:
		if msg != "" {
			t.Fatalf("%s: %s", what, msg)
		}
	case <-time.After(d):
		t.Fatalf("%s did not return within %v", what, d)
	}
}

func TestTimeout_CoversBanner(t *testing.T) {
	srv := startStallServer(t, false)
	old := connectFTP
	connectFTP = defaultConnectFTP
	defer func() { connectFTP = old }()

	within(t, 2*time.Second, "NewClient against a server that never sends the banner", func() string {
		start := time.Now()
		_, err := NewClient(stallConfig(srv.port, 200*time.Millisecond))
		if err == nil {
			return "expected a timeout error"
		}
		if d := time.Since(start); d > time.Second {
			return "took " + d.String() + " for a 200ms timeout"
		}
		return ""
	})
}

func TestTimeout_CoversCommands(t *testing.T) {
	srv := startStallServer(t, true)
	old := connectFTP
	connectFTP = defaultConnectFTP
	defer func() { connectFTP = old }()

	cli, err := NewClient(stallConfig(srv.port, 300*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	within(t, 3*time.Second, "List against a server that stops answering", func() string {
		if _, err := cli.List(context.Background(), "/"); err == nil {
			return "expected a timeout error"
		}
		return ""
	})
}

func TestContextCancelInterruptsBlockedCommands(t *testing.T) {
	old := connectFTP
	connectFTP = defaultConnectFTP
	defer func() { connectFTP = old }()

	cases := map[string]func(ctx context.Context, c Client) error{
		"List": func(ctx context.Context, c Client) error {
			_, err := c.List(ctx, "/")
			return err
		},
		"ListEach": func(ctx context.Context, c Client) error {
			return c.ListEach(ctx, "/", func(Entry) error { return nil })
		},
		"ListIter": func(ctx context.Context, c Client) error {
			_, err := c.ListIter(ctx, "/")
			return err
		},
		"UploadReader": func(ctx context.Context, c Client) error {
			return c.UploadReader(ctx, bytes.NewReader([]byte("data")), "/x.txt")
		},
		"DownloadWriter": func(ctx context.Context, c Client) error {
			return c.DownloadWriter(ctx, "/x.txt", &bytesSink{})
		},
		"WalkEach": func(ctx context.Context, c Client) error {
			return c.WalkEach(ctx, "/", func(Entry) error { return nil })
		},
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			srv := startStallServer(t, true)
			// Long Timeout: only ctx cancellation can end the call quickly.
			cli, err := NewClient(stallConfig(srv.port, 30*time.Second))
			if err != nil {
				t.Fatal(err)
			}
			defer cli.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()
			within(t, 3*time.Second, name+" with a cancelled context", func() string {
				err := call(ctx, cli)
				if !errors.Is(err, context.DeadlineExceeded) {
					return "err = " + fmt.Sprint(err) + ", want context.DeadlineExceeded"
				}
				return ""
			})
		})
	}
}

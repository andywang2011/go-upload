package ftp

import (
	"context"
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// deadlineConn refreshes an I/O deadline before every Read and Write, so Config.Timeout bounds
// the banner, each control command and each data-connection read/write instead of only the dial.
type deadlineConn struct {
	net.Conn
	timeout time.Duration
}

func (c *deadlineConn) Read(p []byte) (int, error) {
	if c.timeout > 0 {
		if err := c.Conn.SetReadDeadline(time.Now().Add(c.timeout)); err != nil {
			return 0, err
		}
	}
	return c.Conn.Read(p)
}

func (c *deadlineConn) Write(p []byte) (int, error) {
	if c.timeout > 0 {
		if err := c.Conn.SetWriteDeadline(time.Now().Add(c.timeout)); err != nil {
			return 0, err
		}
	}
	return c.Conn.Write(p)
}

// connTracker remembers every connection (control and data) opened for one client so a
// cancelled context can close them all and unblock whatever is reading or writing.
type connTracker struct {
	mu      sync.Mutex
	conns   []net.Conn
	aborted bool
}

func (t *connTracker) add(c net.Conn) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.aborted {
		_ = c.Close()
		return
	}
	t.conns = append(t.conns, c)
}

func (t *connTracker) abort() {
	t.mu.Lock()
	t.aborted = true
	conns := t.conns
	t.conns = nil
	t.mu.Unlock()
	for _, c := range conns {
		_ = c.Close()
	}
}

// aborter is implemented by connections that can be force-closed when a context ends.
type aborter interface{ abort() }

// withAbort runs fn and, if ctx ends first, force-closes the connection so a blocked
// LIST/STOR/RETR returns. The client must not be reused after the context error.
func (c *ftpClient) withAbort(ctx context.Context, fn func() error) error {
	a, ok := c.conn.(aborter)
	if !ok || ctx.Done() == nil {
		return fn()
	}
	var fired atomic.Bool
	stop := make(chan struct{})
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		select {
		case <-ctx.Done():
			fired.Store(true)
			a.abort()
		case <-stop:
		}
	}()
	err := fn()
	close(stop)
	<-exited
	if fired.Load() {
		if err == nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: %w", ctx.Err(), err)
	}
	return err
}

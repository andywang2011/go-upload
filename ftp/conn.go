package ftp

import (
	"io"

	ftplib "github.com/jlaffaye/ftp"
)

type jlaffayeConn struct {
	*ftplib.ServerConn
	tracker *connTracker
}

// abort closes the control and data connections so blocked calls return.
func (c *jlaffayeConn) abort() {
	if c.tracker != nil {
		c.tracker.abort()
	}
}

func (c *jlaffayeConn) RetrFrom(path string, offset uint64) (io.ReadCloser, error) {
	return c.ServerConn.RetrFrom(path, offset)
}

func (c *jlaffayeConn) Walk(root string) dirWalker {
	return c.ServerConn.Walk(root)
}

var _ ftpConn = (*jlaffayeConn)(nil)

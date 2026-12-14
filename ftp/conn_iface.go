package ftp

import (
	"io"

	ftplib "github.com/jlaffaye/ftp"
)

// dirWalker matches jlaffaye/ftp.Walker for test mocks.
type dirWalker interface {
	Next() bool
	Err() error
	Stat() *ftplib.Entry
	Path() string
}

// ftpConn is the minimal connection surface used by ftpClient (mock-friendly).
type ftpConn interface {
	RetrFrom(path string, offset uint64) (io.ReadCloser, error)
	Stor(path string, r io.Reader) error
	StorFrom(path string, r io.Reader, offset uint64) error
	FileSize(path string) (int64, error)
	List(path string) ([]*ftplib.Entry, error)
	Walk(root string) dirWalker
	Quit() error
}

package ftp

// Client is the full FTP capability set (upload, download, list, close). Use narrow interfaces when mocking.
type Client interface {
	Uploader
	Downloader
	Lister
	Close() error
}

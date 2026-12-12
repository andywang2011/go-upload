package ftp

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Downloader downloads remote paths to local paths or io.Writer.
type Downloader interface {
	// Download copies remotePath to localPath.
	Download(ctx context.Context, remotePath, localPath string, opts ...TransferOption) error
	// DownloadWriter streams remotePath into w.
	DownloadWriter(ctx context.Context, remotePath string, w io.Writer, opts ...TransferOption) error
}

var _ Downloader = (*ftpClient)(nil)

func (c *ftpClient) Download(ctx context.Context, remotePath, localPath string, opts ...TransferOption) error {
	if c == nil || c.conn == nil {
		return ErrNotConnected
	}
	if err := validateRemotePath(remotePath); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(localPath), 0o750); err != nil {
		return err
	}
	to := applyTransferOpts(opts, c.transferBuf)
	plan, err := c.planDownloadResume(ctx, remotePath, localPath, to)
	if err != nil {
		return err
	}
	if plan.done {
		return nil
	}

	var f *os.File
	var openErr error
	if to.resumeEnabled() {
		if plan.truncateLocal {
			f, openErr = os.Create(localPath) //nolint:gosec // G304: localPath is chosen by the caller
		} else {
			f, openErr = os.OpenFile(localPath, os.O_CREATE|os.O_WRONLY, 0o644) //nolint:gosec // G304: localPath is chosen by the caller
		}
		if openErr != nil {
			return openErr
		}
		if plan.offset > 0 {
			if _, err = f.Seek(plan.offset, io.SeekStart); err != nil {
				_ = f.Close()
				return err
			}
		}
	} else {
		f, openErr = os.Create(localPath) //nolint:gosec // G304: localPath is chosen by the caller
		if openErr != nil {
			return openErr
		}
	}
	if err := c.downloadAtOffset(ctx, remotePath, f, plan.offset, to); err != nil {
		_ = f.Close()
		return err
	}
	// The file was written to: a failed Close can mean lost data, so report it.
	if err := f.Close(); err != nil {
		return err
	}
	return c.verifyDownloadSize(ctx, remotePath, localPath, plan)
}

func (c *ftpClient) DownloadWriter(ctx context.Context, remotePath string, w io.Writer, opts ...TransferOption) error {
	if c == nil || c.conn == nil {
		return ErrNotConnected
	}
	if err := validateRemotePath(remotePath); err != nil {
		return err
	}
	to := applyTransferOpts(opts, c.transferBuf)
	plan, err := c.planDownloadResumeStream(ctx, remotePath, to, w)
	if err != nil {
		return err
	}
	if plan.done {
		return nil
	}
	return c.downloadAtOffset(ctx, remotePath, w, plan.offset, to)
}

func (c *ftpClient) downloadAtOffset(ctx context.Context, remotePath string, w io.Writer, offset int64, to transferOpts) error {
	return c.withAbort(ctx, func() error {
		resp, err := c.conn.RetrFrom(remotePath, uint64(offset)) //nolint:gosec // G115: offset is a non-negative file size
		if err != nil {
			if offset > 0 {
				return fmt.Errorf("ftp retr from %d: %w", offset, wrapResumeNotSupported(err))
			}
			return fmt.Errorf("ftp retr: %w", err)
		}
		defer resp.Close()
		buf := make([]byte, to.bufferSize)
		if _, err = copyWithContext(ctx, w, resp, buf); err != nil {
			return fmt.Errorf("ftp download: %w", err)
		}
		return nil
	})
}

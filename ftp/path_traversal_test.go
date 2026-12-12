package ftp

import (
	"context"
	"errors"
	"testing"
)

// S-050: every entry point rejects traversal, percent encoded forms included.
func TestValidateRemotePath_traversal(t *testing.T) {
	for _, p := range []string{"..", "../x", "a/../b", `..\x`, "%2e%2e/x", "%2E./x", ".%2e", "%252e%252e/x", "a%2f..%2fb", "a\r\nDELE b", "a\x00b"} {
		if err := validateRemotePath(p); !errors.Is(err, ErrInvalidRemotePath) {
			t.Errorf("%q accepted", p)
		}
	}
	for _, p := range []string{"a/b.txt", "/ok/file.txt", "100%.txt", "a%20b", ".hidden"} {
		if err := validateRemotePath(p); err != nil {
			t.Errorf("%q rejected: %v", p, err)
		}
	}
}

func TestListingRejectsTraversal(t *testing.T) {
	c := &ftpClient{conn: &jlaffayeConn{}} // must fail before touching the connection
	ctx := context.Background()
	each := func(Entry) error { return nil }
	_, listErr := c.List(ctx, "../secret")
	_, iterErr := c.ListIter(ctx, "%2e%2e/secret")
	for name, err := range map[string]error{
		"List":     listErr,
		"ListIter": iterErr,
		"ListEach": c.ListEach(ctx, "a/../..", each),
		"WalkEach": c.WalkEach(ctx, "..", each),
	} {
		if !errors.Is(err, ErrInvalidRemotePath) {
			t.Errorf("%s: err=%v", name, err)
		}
	}
}

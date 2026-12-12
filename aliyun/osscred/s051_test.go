package osscred

import (
	"context"
	"errors"
	"testing"
)

// S-051: a key that widens the grant is refused before anything is signed.
func TestUnsafeUploadPathRejected(t *testing.T) {
	c := &Client{doer: &httpDoer{}}
	for _, p := range []string{"*", "/*", "uploads/*", "a?.jpg", "../other/x", "a/../b", "a\nb"} {
		if _, err := c.GetPostPolicy(context.Background(), p, 900); !errors.Is(err, ErrUnsafePath) {
			t.Errorf("%q: err=%v", p, err)
		}
	}
}

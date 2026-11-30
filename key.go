package upload

import (
	"errors"
	"fmt"
	"strings"
)

// ErrPathTraversal is returned when an object key contains ".." path segments
// or other unsafe path elements.
var ErrPathTraversal = errors.New("upload: path traversal")

// RejectPathTraversal returns an error when key is empty or contains unsafe
// path segments ("..") or backslashes.
func RejectPathTraversal(key string) error {
	if key == "" {
		return fmt.Errorf("%w: empty key", ErrPathTraversal)
	}
	if strings.Contains(key, "\\") {
		return fmt.Errorf("%w: backslash not allowed", ErrPathTraversal)
	}
	for _, part := range strings.Split(key, "/") {
		if part == ".." {
			return fmt.Errorf("%w: %q", ErrPathTraversal, key)
		}
	}
	return nil
}

package upload

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ErrPathTraversal is returned when an object key contains ".." path segments
// or other unsafe path elements.
var ErrPathTraversal = errors.New("upload: path traversal")

// RejectPathTraversal returns an error when key is empty or contains unsafe
// path segments ("..") or backslashes, also after one or two rounds of
// percent-decoding.
func RejectPathTraversal(key string) error {
	if key == "" {
		return fmt.Errorf("%w: empty key", ErrPathTraversal)
	}
	for decoded, i := key, 0; i < 3; i++ {
		if err := rejectUnsafeSegments(decoded); err != nil {
			return err
		}
		next, err := url.PathUnescape(decoded)
		if err != nil || next == decoded {
			break
		}
		decoded = next
	}
	return nil
}

func rejectUnsafeSegments(key string) error {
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

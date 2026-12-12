package upload

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode"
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
	return nil //nolint:nilerr // a malformed escape only stops further decoding; every decoded layer was already checked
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

// ErrUnsafeCredentialKey reports an object key that could widen a temporary
// credential beyond the single object it was meant for.
var ErrUnsafeCredentialKey = errors.New("upload: object key must not contain *, ?, .. or control characters")

// CheckCredentialKey rejects keys that are unsafe to embed in the policy of a
// temporary (STS) credential: wildcards (a CAM resource treats "*" as one),
// path traversal and control characters. Credential helpers such as
// aliyun/osscred and tencent/coscred call it before signing a grant.
func CheckCredentialKey(key string) error {
	if strings.ContainsAny(key, "*?") || strings.Contains(key, "..") || strings.IndexFunc(key, unicode.IsControl) >= 0 {
		return ErrUnsafeCredentialKey
	}
	return nil
}

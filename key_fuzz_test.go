package upload

import (
	"net/url"
	"strings"
	"testing"
	"unicode"
)

func hasDotDotSegment(s string) bool {
	for _, p := range strings.Split(s, "/") {
		if p == ".." {
			return true
		}
	}
	return false
}

func FuzzRejectPathTraversal(f *testing.F) {
	for _, s := range []string{"a/b.txt", "../x", "a/../b", "%2e%2e/x", "%252e%252e/x", "a\\b", "", "a/%2e%2e", "..%2f"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, key string) {
		if RejectPathTraversal(key) != nil {
			return
		}
		if key == "" || strings.Contains(key, "\\") || hasDotDotSegment(key) {
			t.Fatalf("accepted %q", key)
		}
		// Documented contract: one or two rounds of percent-decoding are checked.
		cur := key
		for i := 0; i < 2; i++ {
			next, err := url.PathUnescape(cur)
			if err != nil || next == cur {
				break
			}
			cur = next
			if strings.Contains(cur, "\\") || hasDotDotSegment(cur) {
				t.Fatalf("accepted %q (decodes to %q)", key, cur)
			}
		}
	})
}

func FuzzCheckCredentialKey(f *testing.F) {
	for _, s := range []string{"a/b", "a/*", "..", "a\x00b", "a?b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, key string) {
		if CheckCredentialKey(key) != nil {
			return
		}
		if strings.ContainsAny(key, "*?") || strings.Contains(key, "..") || strings.IndexFunc(key, unicode.IsControl) >= 0 {
			t.Fatalf("accepted %q", key)
		}
	})
}

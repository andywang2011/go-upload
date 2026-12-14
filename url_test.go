package upload

import "testing"

// SEC-011 / SEC-012.
func TestPublicURLAndEncodedTraversal(t *testing.T) {
	for _, key := range []string{"../../other/secret", "%2e%2e/x", "a/%252e%252e/b", "a%2f..%2fb"} {
		if err := RejectPathTraversal(key); err == nil {
			t.Errorf("RejectPathTraversal(%q) accepted", key)
		}
		if got := PublicURLFromHost("https://cdn.example.com/b", key); got != "" {
			t.Errorf("PublicURL(%q) = %q", key, got)
		}
	}
	for key, want := range map[string]string{
		"img/a.png":      "https://cdn.example.com/b/img/a.png",
		"/img/a b?#.png": "https://cdn.example.com/b/img/a%20b%3F%23.png",
		"100%.txt":       "https://cdn.example.com/b/100%25.txt",
		"":               "https://cdn.example.com/b",
	} {
		if got := PublicURLFromHost("https://cdn.example.com/b/", key); got != want {
			t.Errorf("PublicURL(%q) = %q, want %q", key, got, want)
		}
	}
}

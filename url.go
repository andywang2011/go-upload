package upload

import (
	"net/url"
	"strings"
)

// PublicURLFromHost joins CDN host and object key, percent-encoding each path
// segment. It returns "" for a key that [RejectPathTraversal] refuses.
func PublicURLFromHost(host, key string) string {
	host = strings.TrimSuffix(host, "/")
	key = strings.TrimPrefix(key, "/")
	if key == "" {
		return host
	}
	if RejectPathTraversal(key) != nil {
		return ""
	}
	segments := strings.Split(key, "/")
	for i, s := range segments {
		segments[i] = url.PathEscape(s)
	}
	return host + "/" + strings.Join(segments, "/")
}

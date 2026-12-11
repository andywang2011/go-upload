// Package stskey checks the object key a temporary credential is scoped to.
package stskey

import (
	"errors"
	"strings"
	"unicode"
)

// ErrUnsafe reports a key that could widen the grant beyond what was meant.
var ErrUnsafe = errors.New("object key must not contain *, ?, .. or control characters")

// Check rejects wildcards (a CAM resource treats "*" as one), traversal and
// control characters.
func Check(key string) error {
	if strings.ContainsAny(key, "*?") || strings.Contains(key, "..") || strings.IndexFunc(key, unicode.IsControl) >= 0 {
		return ErrUnsafe
	}
	return nil
}

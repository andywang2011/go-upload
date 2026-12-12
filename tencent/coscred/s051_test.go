package coscred

import (
	"context"
	"errors"
	"testing"
)

// S-051: a key that widens the grant is refused before anything is signed.
func TestUnsafeUploadPathRejected(t *testing.T) {
	c, err := NewClientWithGetter(validConfig(), &mockGetter{})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"*", "/*", "uploads/*", "a?.jpg", "../other/x", "a/../b", "a\nb"} {
		if _, err := c.GetCredential(context.Background(), p); !errors.Is(err, ErrUnsafePath) {
			t.Errorf("%q: err=%v", p, err)
		}
	}
}

func TestConfig_durationCapped(t *testing.T) {
	cfg := validConfig()
	cfg.DurationSeconds = 86400
	if err := cfg.Validate(); err != nil || cfg.DurationSeconds != 7200 {
		t.Fatalf("duration=%d err=%v", cfg.DurationSeconds, err)
	}
}

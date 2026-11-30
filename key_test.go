package upload

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestRejectPathTraversal(t *testing.T) {
	cases := []struct {
		key  string
		want bool
	}{
		{"a/b.txt", false},
		{"", true},
		{"../etc/passwd", true},
		{"a/../b", true},
		{`a\b`, true},
		{"a/b/c", false},
	}
	for _, tc := range cases {
		err := RejectPathTraversal(tc.key)
		if tc.want && err == nil {
			t.Fatalf("%q: expected error", tc.key)
		}
		if !tc.want && err != nil {
			t.Fatalf("%q: unexpected %v", tc.key, err)
		}
		if tc.want && !errors.Is(err, ErrPathTraversal) {
			t.Fatalf("%q: %v not ErrPathTraversal", tc.key, err)
		}
	}
}

func TestUpload_RejectsPathTraversal(t *testing.T) {
	s := mustTestStorage(t, ProviderAliyun)
	defer s.Close()
	err := s.Upload(context.Background(), "../x", bytes.NewReader([]byte("a")), WithContentLength(1))
	if !errors.Is(err, ErrPathTraversal) {
		t.Fatalf("err=%v", err)
	}
}

func TestUpload_MaxPutBytes(t *testing.T) {
	s := mustTestStorage(t, ProviderAliyun)
	defer s.Close()
	body := []byte("hello-upload")
	err := s.Upload(context.Background(), "ok.txt", bytes.NewReader(body),
		WithContentLength(int64(len(body))), WithMaxPutBytes(4))
	if !errors.Is(err, ErrObjectTooLarge) {
		t.Fatalf("err=%v", err)
	}
	if err := s.Upload(context.Background(), "ok.txt", bytes.NewReader(body),
		WithContentLength(int64(len(body))), WithMaxPutBytes(100)); err != nil {
		t.Fatal(err)
	}
}

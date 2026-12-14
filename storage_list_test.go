package upload

import (
	"context"
	"errors"
	"testing"
)

func TestListRejectsTraversalPrefix(t *testing.T) {
	s := newStorage(ConfigDefault(), newMemBackend("https://cdn"))
	if _, _, err := s.List(context.Background(), "a/../../b/"); !errors.Is(err, ErrPathTraversal) {
		t.Fatalf("err = %v", err)
	}
	if _, _, err := s.List(context.Background(), ""); err != nil {
		t.Fatalf("empty prefix: %v", err)
	}
}

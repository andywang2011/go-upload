package ftp

import (
	"fmt"
	"log/slog"
	"strings"
	"testing"
)

func TestConfigNeverPrintsPassword(t *testing.T) {
	c := Config{Host: "h", User: "u", Password: "pw-secret", TLSEnable: true}
	var js strings.Builder
	slog.New(slog.NewJSONHandler(&js, nil)).Info("c", "config", c)
	if out := fmt.Sprintf("%v %+v %#v", c, c, c) + js.String(); strings.Contains(out, "pw-secret") {
		t.Fatalf("leaked: %s", out)
	}
}

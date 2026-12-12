package osscred

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

type errDoer struct {
	raw string
}

func (d *errDoer) Do(req *http.Request) (*http.Response, error) {
	d.raw = req.URL.String()
	return nil, &url.Error{Op: "Get", URL: req.URL.String(), Err: context.DeadlineExceeded}
}

type bigBodyDoer struct{ n int }

func (d bigBodyDoer) Do(req *http.Request) (*http.Response, error) {
	body := assumeRoleOKBody + strings.Repeat(" ", d.n)
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
}

func TestS052_GenerateSignedURL_EscapesSessionName(t *testing.T) {
	// Bypass Config.Validate on purpose: the URL builder must be safe on its own.
	c := &Client{
		cfg: Config{
			AccessKeyID: "AKIDexample", AccessKeySecret: "secret", RoleARN: "acs:ram::1:role/upload",
			SessionName: "user&DurationSeconds=129600&RoleArn=acs:ram::1:role/admin",
		},
		now: func() time.Time { return time.Unix(1700000000, 0) },
	}
	raw, err := c.generateSignedURL(900)
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if got := q["DurationSeconds"]; len(got) != 1 || got[0] != "900" {
		t.Fatalf("DurationSeconds = %v, want [900]; raw=%s", got, raw)
	}
	if got := q["RoleArn"]; len(got) != 1 || got[0] != "acs:ram::1:role/upload" {
		t.Fatalf("RoleArn = %v; raw=%s", got, raw)
	}
	if got := q.Get("RoleSessionName"); got != c.cfg.SessionName {
		t.Fatalf("RoleSessionName = %q, want literal session name", got)
	}
}

func TestS052_Validate_RejectsUnsafeSessionName(t *testing.T) {
	for _, name := range []string{"a&b", "a=b", "a b", "a\tb", "a\nb"} {
		cfg := validConfig()
		cfg.SessionName = name
		if err := cfg.Validate(); err == nil {
			t.Errorf("SessionName %q accepted, want error", name)
		}
	}
	cfg := validConfig()
	cfg.SessionName = "upload-1.a@b_c"
	if err := cfg.Validate(); err != nil {
		t.Fatalf("safe session name rejected: %v", err)
	}
}

func TestS052_AssumeRole_ErrorDoesNotLeakSignedURL(t *testing.T) {
	d := &errDoer{}
	c, err := NewClientWithDoer(Config{AccessKeyID: "AKIDexample", AccessKeySecret: "secret", RoleARN: "acs:ram::1:role/upload"}, d)
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.AssumeRole(context.Background(), 900)
	if err == nil {
		t.Fatal("expected error")
	}
	for _, leak := range []string{"AKIDexample", "Signature=", "SignatureNonce", "RoleArn"} {
		if strings.Contains(err.Error(), leak) {
			t.Fatalf("error leaks %q: %v", leak, err)
		}
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		t.Fatalf("error still wraps *url.Error with the signed URL: %v", err)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cause lost: %v", err)
	}
	if !strings.Contains(err.Error(), "sts.aliyuncs.com") {
		t.Fatalf("host missing from error: %v", err)
	}
}

func TestS052_AssumeRole_ResponseBodyLimited(t *testing.T) {
	c, err := NewClientWithDoer(validConfig(), bigBodyDoer{n: 2 << 20})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.AssumeRole(context.Background(), 900); err == nil {
		t.Fatal("oversized STS response accepted")
	}
	c, _ = NewClientWithDoer(validConfig(), bigBodyDoer{n: 10})
	if _, err := c.AssumeRole(context.Background(), 900); err != nil {
		t.Fatalf("normal response rejected: %v", err)
	}
}

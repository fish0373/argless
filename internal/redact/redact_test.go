package redact

import (
	"strings"
	"testing"
)

func TestText(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "sample-known")
	t.Setenv("GOOGLE_API_KEY", "sample-known-longer")
	for _, input := range []string{
		"Authorization: Bearer sample-private",
		"authorization: Basic sample-private",
		"Cookie: session=sample-private; id=sample-other",
		"X-API-Key: sample-private",
		"url=https://example.org/?access_token=sample-private&ok=true",
		"postgres://user:sample-private@localhost/db",
		"AWS_SECRET_ACCESS_KEY=sample-private",
		"tool --token=sample-private",
		"tool --password 'first sample-private last'",
		"tool --user=user:sample-private",
		`{"apiKey":"sample-private","password":"one sample-more"}`,
		"-----BEGIN PRIVATE KEY-----\nsample-private\n-----END PRIVATE KEY-----",
		"unknown sample-known-longer sample-known saved-value",
	} {
		got := Text(input, "saved-value")
		if !strings.Contains(got, Marker) || strings.Contains(got, "sample-") || strings.Contains(got, "saved-value") || strings.Contains(got, "longer") {
			t.Errorf("incomplete masking for fixture %q", input)
		}
	}
	for _, input := range []string{"find . -name '*.log'", "explain basic usage", "list token names", "awk '{print $1}'", "git status --short"} {
		if Text(input, "") != input {
			t.Error(input)
		}
	}
}

func TestRetainDiagnostic(t *testing.T) {
	if got := Text("HTTP 401\nAuthorization: Bearer fake\nrequest failed", ""); got != "HTTP 401\nAuthorization: [REDACTED]\nrequest failed" {
		t.Fatal(got)
	}
}

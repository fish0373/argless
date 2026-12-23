package provider

import (
	"strings"
	"testing"
)

func TestOpenAIHint(t *testing.T) {
	for _, tc := range []struct{ body, want string }{
		{`{"error":{"code":"model_not_found","message":"Project private-id does not have access to model example"}}`, "Project > Limits"},
		{`{"error":{"code":"model_not_found"}}`, "unavailable"},
		{`{"error":{"message":"Missing scopes: api.model.request"}}`, "request permission"},
		{`{"error":{"message":"private-id"}}`, "fallback"},
		{"not JSON", "fallback"},
	} {
		got := openAIHint(strings.NewReader(tc.body), "fallback")
		if !strings.Contains(got, tc.want) || strings.Contains(got, "private-id") {
			t.Error(got)
		}
	}
}

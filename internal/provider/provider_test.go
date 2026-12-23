package provider

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestListModels(t *testing.T) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = testutil.MockTransport(func(r *http.Request) (*http.Response, error) {
		body := `{"data":[{"id":"one"},{"id":"one"},{"id":"bad\u001b"},{"id":""}],"has_more":true,"last_id":"one"}`
		if r.URL.Query().Get("after_id") == "one" {
			body = `{"data":[{"id":"two"}]}`
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	models, err := ListModels("anthropic", apis["anthropic"], "token", settings.Debug{})
	if err != nil || !slices.Equal(models, []string{"one", "two"}) {
		t.Fatal(models, err)
	}
}

func TestGoogleCredentialPriority(t *testing.T) {
	t.Setenv("ARGLESS_BASE_URL", "")
	cfg := settings.Config{Provider: "google", Model: "test-model", APIKey: "saved"}
	for _, tc := range []struct{ google, gemini, want string }{
		{"google", "gemini", "google"}, {"google", "", "google"}, {"", "gemini", "gemini"}, {"  ", "gemini", "gemini"}, {"", "", "saved"},
	} {
		t.Setenv("GOOGLE_API_KEY", tc.google)
		t.Setenv("GEMINI_API_KEY", tc.gemini)
		if _, key, _, err := Connection(cfg); err != nil || key != tc.want {
			t.Fatal("wrong Google credential priority", err)
		}
	}
}

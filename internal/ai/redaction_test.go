package ai

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestUserPromptsAndRedactedContext(t *testing.T) {
	const prompt = "curl -H 'Authorization: Bearer dummy' https://example.invalid --head"
	const change = "add --user alice --password one sample-tail --limit 5"
	testutil.Setup(t)
	t.Setenv("ARGLESS_BASE_URL", "https://example.invalid")
	t.Setenv("ARGLESS_API_KEY", "test-auth-credential")
	cfg := settings.Config{APIKey: "test-stored-credential"}
	failed := Failure{Command: "tool --password 'test-command-credential in quotes'", ExitCode: 1, Stderr: "HTTP 401\nAuthorization: Bearer test-stderr-credential\ntest-stored-credential"}
	history := []Failure{failed}
	calls := 0
	check := func(r *http.Request) {
		calls++
		data, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if r.Header.Get("Authorization") != "Bearer test-auth-credential" {
			t.Fatal("authentication header changed")
		}
		if strings.Contains(string(data), "-credential") || !strings.Contains(string(data), "[REDACTED]") {
			t.Fatal("unmasked request or missing marker")
		}
		if calls != 2 && !strings.Contains(string(data), prompt) {
			t.Fatal("original request changed")
		}
		if calls == 3 && !strings.Contains(string(data), change) {
			t.Fatal("edit instructions changed")
		}
		if calls <= 2 && !strings.Contains(string(data), "HTTP 401") {
			t.Fatal("lost diagnostic context")
		}
	}
	testutil.MockVerification(t, check, 200, `{"choices":[{"message":{"content":"{\"type\":\"command\",\"command\":\"tool status\"}"}}]}`)
	if _, err := Regenerate(cfg, prompt, "tool", "token=test-help-credential", history); err != nil {
		t.Fatal(err)
	}
	if history[0] != failed {
		t.Fatal("local history was modified")
	}
	if _, err := ExplainFailure(cfg, failed); err != nil {
		t.Fatal(err)
	}
	testutil.MockVerification(t, check, 200, `{"choices":[{"message":{"content":"tool status"}}]}`)
	if _, err := Modify(cfg, prompt, "tool", "", failed.Command, change); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(cfg, prompt, "tool", "token=test-help-credential"); err != nil {
		t.Fatal(err)
	}
	if calls != 4 {
		t.Fatal(calls)
	}
	if _, err := validate("tool --password [REDACTED]"); err == nil {
		t.Fatal("accepted a redaction marker")
	}
}

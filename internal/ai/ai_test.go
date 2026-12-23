package ai

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/provider"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestReject(t *testing.T) {
	for _, value := range []string{"", "UNSURE", "testcli run\necho bad", "testcli \x1b[2J", "testcli \u202e", "```sh echo hi```"} {
		if _, err := validate(value); err == nil {
			t.Error(value)
		}
	}
}

func TestCorrectionRequest(t *testing.T) {
	testutil.Setup(t)
	t.Setenv("ARGLESS_BASE_URL", "https://example.invalid")
	testutil.MockVerification(t, func(r *http.Request) {
		var payload provider.Request
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.Model != "test-model" {
			t.Fatal("unexpected regeneration model", payload.Model)
		}
		messages := payload.Messages
		if len(messages) != 5 || !strings.Contains(messages[2].Content, "usage text") || messages[3].Content != "original request" || !strings.Contains(messages[4].Content, "bad argument") || !strings.Contains(messages[4].Content, "testcli bad") {
			t.Fatal(messages)
		}
	}, 200, `{"choices":[{"message":{"content":"{\"type\":\"command\",\"command\":\"testcli run\"}"}}]}`)
	cmd, err := Regenerate(settings.Config{}, "original request", "testcli", "usage text", []Failure{{"testcli bad", 2, "bad argument"}})
	if err != nil || cmd != "testcli run" {
		t.Fatal(cmd, err)
	}
}

func TestInvalidCommandReason(t *testing.T) {
	for input, reason := range map[string]string{"UNSURE": "UNSURE", "echo a\necho b": "multiple lines", "```sh\nls\n```": "Markdown", "ls\x1b": "control"} {
		if _, err := validate(input); err == nil || !strings.Contains(err.Error(), reason) {
			t.Fatal(input, err)
		}
	}
}

func TestModifyCommand(t *testing.T) {
	testutil.Setup(t)
	calls := 0
	testutil.MockVerification(t, func(r *http.Request) {
		calls++
		var req provider.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		last := req.Messages[len(req.Messages)-1].Content
		for _, want := range []string{"list files", "only logs", "find /tmp -name '*.log'", "larger than 10 MB"} {
			if !strings.Contains(last, want) {
				t.Fatal(last)
			}
		}
		if !strings.Contains(req.Messages[2].Content, "local usage") {
			t.Fatal(req.Messages)
		}
	}, 200, `{"choices":[{"message":{"content":"{\"command\":\"find /tmp -name '*.log' -size +10M\",\"explanation\":\"Lists large logs.\"}"}}]}`)
	got, err := Modify(settings.Config{ExplainCommand: true}, "list files\nRequested change: only logs", "find", "local usage", "find /tmp -name '*.log'", "larger than 10 MB")
	if err != nil || calls != 1 || got.Command != "find /tmp -name '*.log' -size +10M" || got.Explanation != "Lists large logs." {
		t.Fatal(got, err, calls)
	}
}

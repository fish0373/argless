package runner

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/ai"
	"github.com/fish0373/argless/internal/provider"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestRegenerationOutcomes(t *testing.T) {
	for _, tc := range []struct {
		name, response string
		choices        []int
	}{
		{"correction", `{"type":"command","command":"testcli run"}`, []int{0, 0, -1}},
		{"diagnostic", `{"type":"diagnostic","reason":"Check the selected account.","command":"testcli run"}`, []int{0, 0, -1}},
		{"missing details", `{"type":"unresolved","reason":"The required identifier is missing."}`, []int{0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testutil.Setup(t)
			calls := 0
			body, _ := json.Marshal(map[string]any{"choices": []messageEnvelope{{provider.Message{Role: "assistant", Content: tc.response}}}})
			testutil.MockVerification(t, func(r *http.Request) {
				calls++
				var req provider.Request
				if json.NewDecoder(r.Body).Decode(&req) != nil || !strings.Contains(req.Messages[0].Content, "diagnostic") || strings.Contains(req.Messages[0].Content, "UNSURE") {
					t.Fatal(req)
				}
			}, 200, string(body))
			picks := testutil.Picker(t, tc.choices...)
			menus := 0
			err := Execute(ai.Suggestion{Command: "exit 7"}, settings.Config{}, nil, func(title string, options []string, selected int) (int, error) {
				menus++
				if menus == 3 && title != "Command" {
					t.Fatal(title)
				}
				return picks(title, options, selected)
			}, func(history []ai.Failure) (string, error) {
				return ai.Regenerate(settings.Config{}, "task", "", "", history)
			})
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 7 || calls != 1 || menus != len(tc.choices) {
				t.Fatal(err, calls, menus)
			}
			if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
				t.Fatal("ran without review")
			}
		})
	}
}

type messageEnvelope struct {
	Message provider.Message `json:"message"`
}

func TestExplainExitsWithOriginalStatus(t *testing.T) {
	testutil.Setup(t)
	calls := 0
	testutil.MockVerification(t, func(r *http.Request) {
		calls++
		var payload provider.Request
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		var f ai.Failure
		if len(payload.Messages) != 2 || json.Unmarshal([]byte(payload.Messages[1].Content), &f) != nil || f.ExitCode != 7 || f.Stderr != "missing" || f.Command != "echo missing >&2; exit 7" {
			t.Fatal(payload)
		}
	}, 200, `{"choices":[{"message":{"content":"Missing resource.\nCheck the name."}}]}`)
	err := Execute(ai.Suggestion{Command: "echo missing >&2; exit 7"}, settings.Config{}, nil, testutil.Picker(t, 0, 2), nil)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 || calls != 1 {
		t.Fatal(err, calls)
	}
}

func TestExplanationErrorExits(t *testing.T) {
	testutil.Setup(t)
	testutil.MockVerification(t, func(*http.Request) {}, 403, `{}`)
	err := Execute(ai.Suggestion{Command: "exit 7"}, settings.Config{}, nil, testutil.Picker(t, 0, 2), nil)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatal(err)
	}
}

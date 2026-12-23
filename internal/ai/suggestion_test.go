package ai

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/provider"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestSingleRequestClassification(t *testing.T) {
	testutil.Setup(t)
	calls := 0
	testutil.MockVerification(t, func(r *http.Request) {
		calls++
		var req provider.Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(req.Messages[0].Content, "readOnly") || req.Messages[len(req.Messages)-1].Content != "inspect jobs" {
			t.Fatal(req.Messages)
		}
	}, 200, `{"choices":[{"message":{"content":"{\"command\":\"custom inspect jobs\",\"readOnly\":true}"}}]}`)
	got, err := Generate(settings.Config{Mode: settings.ExecuteReadOnly}, "inspect jobs", "custom", "help")
	if err != nil || calls != 1 || !got.ReadOnly || got.Command != "custom inspect jobs" {
		t.Fatal(got, calls, err)
	}
}

func TestClassificationRequiresExplicitTrue(t *testing.T) {
	for _, s := range []string{"ls", `{"command":"ls"}`, `{"command":"ls","readOnly":"true"}`, `{"command":"ls","readOnly":null}`, `{"command":"ls","readOnly":false}`, `{"command":"ls","readonly":true}`, `{"command":"ls","readOnly":true,"other":1}`} {
		got, err := parseSuggestion(s, false)
		if err != nil || got.ReadOnly || got.Command != "ls" {
			t.Fatal(s, got, err)
		}
	}
	for _, s := range []string{`{"command":"ls","command":"pwd","readOnly":true}`, `{"command":"ls","readOnly":false,"readOnly":true}`, `{"command":"ls","readOnly":true} {}`, `{"command":"ls\npwd","readOnly":true}`, `{"readOnly":true}`} {
		if _, err := parseSuggestion(s, false); err == nil {
			t.Fatal(s)
		}
	}
	if _, err := parseSuggestion("UNSURE", false); !errors.Is(err, ErrUnsure) {
		t.Fatal(err)
	}
}

func TestExplanationSingleRequest(t *testing.T) {
	for _, mode := range []string{settings.AskAll, settings.ExecuteReadOnly} {
		t.Run(mode, func(t *testing.T) {
			testutil.Setup(t)
			calls := 0
			classify := mode == settings.ExecuteReadOnly
			content := map[string]any{"command": "find . -type f", "explanation": "Lists regular files."}
			if classify {
				content["readOnly"] = true
			}
			raw, _ := json.Marshal(content)
			quoted, _ := json.Marshal(string(raw))
			testutil.MockVerification(t, func(r *http.Request) {
				calls++
				var req provider.Request
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Fatal(err)
				}
				system := req.Messages[0].Content
				if !strings.Contains(system, "explanation") || strings.Contains(system, "readOnly") != classify {
					t.Fatal(system)
				}
			}, 200, `{"choices":[{"message":{"content":`+string(quoted)+`}}]}`)
			got, err := Generate(settings.Config{Mode: mode, ExplainCommand: true}, "list files", "", "")
			if err != nil || calls != 1 || got.Command != "find . -type f" || got.Explanation != "Lists regular files." || got.ReadOnly != classify {
				t.Fatal(got, err, calls)
			}
		})
	}
}

func TestRejectInvalidExplanations(t *testing.T) {
	for _, raw := range []string{"ls", `{"command":"ls"}`, `{"command":"ls","explanation":" "}`, `{"command":"ls","explanation":"hello\u001b[2J"}`, `{"command":"ls","explanation":"one","explanation":"two"}`} {
		if _, err := parseSuggestion(raw, true); err == nil {
			t.Fatal(raw)
		}
	}
	if _, err := parseSuggestion("UNSURE", true); !errors.Is(err, ErrUnsure) {
		t.Fatal(err)
	}
}

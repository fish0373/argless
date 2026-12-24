package config

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/provider"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func answers(t *testing.T, values ...string) func(string, bool) (string, error) {
	i := 0
	return func(_ string, hidden bool) (string, error) {
		if i >= len(values) || hidden != (i == 0) {
			t.Fatal("unexpected prompt or credential visibility")
		}
		i++
		return values[i-1], nil
	}
}

const verified = `{"choices":[{"message":{"content":"OK"}}]}`

func TestInitProviders(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, v := range []string{"OPENAI_API_KEY", "ANTHROPIC_API_KEY", "GOOGLE_API_KEY", "GEMINI_API_KEY", "ARGLESS_API_KEY", "ARGLESS_MODEL", "ARGLESS_BASE_URL"} {
		t.Setenv(v, "")
	}
	path := filepath.Join(home, ".argless", "config.yaml")
	for index, tc := range []struct{ choice, endpoint string }{
		{"1", "https://api.openai.com/v1"},
		{"2", "https://generativelanguage.googleapis.com/v1beta/openai"},
		{"3", "https://api.anthropic.com/v1"},
	} {
		called := false
		testutil.MockVerification(t, func(r *http.Request) {
			if r.Method == http.MethodGet {
				if r.URL.String() != tc.endpoint+"/models" {
					t.Fatal("unexpected token endpoint")
				}
				if tc.choice == "3" {
					if r.Header.Get("x-api-key") != "secret-3" || r.Header.Get("anthropic-version") == "" {
						t.Fatal("missing Anthropic headers")
					}
				} else if r.Header.Get("Authorization") != "Bearer secret-"+tc.choice {
					t.Fatal("missing bearer token")
				}
				return
			}
			called = true
			var payload provider.Request
			if r.URL.String() != tc.endpoint+"/chat/completions" || r.Header.Get("Authorization") != "Bearer secret-"+tc.choice || json.NewDecoder(r.Body).Decode(&payload) != nil || payload.Model != "model-"+tc.choice || len(payload.Messages) != 1 {
				t.Fatal("wrong verification request")
			}
		}, 200, verified)
		if err := configure(answers(t, "secret-"+tc.choice), func(title string, models []string, selected int) (int, error) {
			if title == "Provider" {
				if !slices.Equal(models, []string{"OpenAI (API)", "Google Gemini (API)", "Anthropic (API)", "Codex CLI (Subscription)", "Claude Code (Subscription)"}) {
					t.Fatal(models)
				}
				keys := strings.Repeat("\x1b[B", index) + "\r"
				return menu.Choose(bufio.NewReader(strings.NewReader(keys)), io.Discard, title, models, selected, 80, 24)
			}
			if title == "Execution mode" || title == "Explain command" {
				return 0, nil
			}
			return slices.Index(models, "model-"+tc.choice), nil
		}); err != nil {
			t.Fatal(err)
		}
		if !called {
			t.Fatal("skipped verification")
		}
		info, err := os.Stat(path)
		if err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("expected private config")
		}
		var cfg settings.Config
		if _, err := settings.Read("config.yaml", &cfg); err != nil {
			t.Fatal(err)
		}
		base, key, model, err := provider.Connection(cfg)
		if err != nil || base != tc.endpoint || key != "secret-"+tc.choice || model != "model-"+tc.choice {
			t.Fatal("wrong connection", tc.choice, err)
		}
	}
}

func TestInitPreservesSettings(t *testing.T) {
	dir := testutil.Setup(t)
	path := filepath.Join(dir, ".argless/config.yaml")
	original := `{"custom":["git status"],"provider":"openai","apiKey":"old"}`
	testutil.Write(t, path, original)
	t.Setenv("GEMINI_API_KEY", "env-key")
	testutil.MockVerification(t, func(r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer env-key" {
			t.Fatal("wrong environment credential")
		}
	}, 200, verified)
	if err := configure(answers(t), func(title string, _ []string, _ int) (int, error) {
		if title == "Provider" {
			return 1, nil
		}
		return 0, nil
	}); err != nil {
		t.Fatal(err)
	}
	var cfg settings.Config
	if _, err := settings.Read("config.yaml", &cfg); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "git status") || cfg.APIKey != "" {
		t.Fatal("unexpected settings")
	}
	t.Setenv("GEMINI_API_KEY", "env-key")
	t.Setenv("ARGLESS_BASE_URL", "")
	_, key, model, err := provider.Connection(cfg)
	if err != nil || key != "env-key" || model != "test-model" {
		t.Fatal("environment overrides failed")
	}
	cfg.APIKey = "saved"
	t.Setenv("ARGLESS_BASE_URL", "https://example.invalid")
	if _, key, _, _ := provider.Connection(cfg); key != "" {
		t.Fatal("custom endpoint received provider credential")
	}
}

func TestInitRetries(t *testing.T) {
	dir := testutil.Setup(t)
	path := filepath.Join(dir, ".argless/config.yaml")
	original := `{"provider":"openai","apiKey":"old"}`
	testutil.Write(t, path, original)
	t.Setenv("ARGLESS_BASE_URL", "https://example.invalid")
	t.Setenv("ARGLESS_API_KEY", "override")
	t.Setenv("GEMINI_API_KEY", "")
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	steps := []struct {
		method, key string
		status      int
		body        string
	}{
		{"GET", "invalid", 401, ""},
		{"GET", "first", 200, `{"data":[{"id":"wrong"},{"id":"busy"},{"id":"empty"},{"id":"expired"}]}`},
		{"POST", "first", 404, ""},
		{"POST", "first", 429, ""},
		{"POST", "first", 200, `{"choices":[]}`},
		{"POST", "first", 401, ""},
		{"GET", "second", 200, `{"data":[{"id":"valid"}]}`},
		{"POST", "second", 200, verified},
	}
	http.DefaultTransport = testutil.MockTransport(func(r *http.Request) (*http.Response, error) {
		if len(steps) == 0 {
			t.Fatal("unexpected request")
		}
		step := steps[0]
		steps = steps[1:]
		if r.URL.Host != "generativelanguage.googleapis.com" || r.Method != step.method || r.Header.Get("Authorization") != "Bearer "+step.key {
			t.Fatal("unexpected request or credential")
		}
		if data, _ := os.ReadFile(path); string(data) != original {
			t.Fatal("settings changed before verification")
		}
		return &http.Response{StatusCode: step.status, Body: io.NopCloser(strings.NewReader(step.body))}, nil
	})
	prompts := []struct {
		input        string
		hidden       bool
		requestsLeft int
	}{
		{"", true, 8}, {"invalid", true, 8}, {"first", true, 7},
		{"wrong", false, 6}, {"busy", false, 5}, {"empty", false, 4}, {"expired", false, 3},
		{"second", true, 2}, {"valid", false, 1},
	}
	answer := func(label string, hidden bool) (string, error) {
		if len(prompts) == 0 {
			t.Fatal("unexpected prompt", label)
		}
		next := prompts[0]
		prompts = prompts[1:]
		if hidden != next.hidden || len(steps) != next.requestsLeft {
			t.Fatal("wrong prompt order", label)
		}
		return next.input, nil
	}
	err := configure(answer, func(title string, models []string, selected int) (int, error) {
		if title == "Provider" {
			return 1, nil
		}
		if title == "Execution mode" || title == "Explain command" {
			return 0, nil
		}
		id, _ := answer("menu", false)
		index := slices.Index(models, id)
		if index < 0 || selected != 0 {
			t.Fatal("unexpected menu state", models, selected, id)
		}
		return index, nil
	})
	if err != nil || len(prompts) != 0 || len(steps) != 0 {
		t.Fatal("incomplete setup", err)
	}
	var cfg settings.Config
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Model != "valid" || cfg.APIKey != "second" {
		t.Fatal("wrong saved settings")
	}
}

func TestManualModel(t *testing.T) {
	for _, list := range []string{`{"data":[{"id":"listed"}]}`, `{"data":[]}`} {
		t.Run(list, func(t *testing.T) {
			testutil.Setup(t)
			t.Setenv("OPENAI_API_KEY", "")
			old := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = old })
			var checked []string
			http.DefaultTransport = testutil.MockTransport(func(r *http.Request) (*http.Response, error) {
				body, status := list, 200
				if r.Method == "POST" {
					var req provider.Request
					if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
						t.Fatal(err)
					}
					checked = append(checked, req.Model)
					body = verified
					if req.Model == "invalid" {
						status = 404
					}
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			err := configure(answers(t, "token", "", "invalid", " custom-model "), func(title string, options []string, selected int) (int, error) {
				if title == "Provider" {
					return 0, nil
				}
				if title == "Execution mode" || title == "Explain command" {
					return 0, nil
				}
				last := len(options) - 1
				if options[last] != "Enter model ID manually..." {
					t.Fatal(options)
				}
				if selected != 0 {
					t.Fatal("expected first option")
				}
				keys := "\x1b[A\x1b[A\r"
				return menu.Choose(bufio.NewReader(strings.NewReader(keys)), io.Discard, title, options, selected, 80, 24)
			})
			if err != nil {
				t.Fatal(err)
			}
			var cfg settings.Config
			if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Model != "custom-model" || !slices.Equal(checked, []string{"invalid", "custom-model"}) {
				t.Fatal("unexpected validation or saved model", err, checked)
			}
		})
	}
}

func TestInitAutoDetect(t *testing.T) {
	for _, tc := range []struct {
		name   string
		index  int
		custom bool
	}{
		{"OPENAI_API_KEY", 0, false}, {"GOOGLE_API_KEY", 1, false}, {"GEMINI_API_KEY", 1, false}, {"ANTHROPIC_API_KEY", 2, false}, {"ARGLESS_API_KEY", 0, false}, {"OPENAI_API_KEY", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testutil.Setup(t)
			t.Setenv("ARGLESS_BASE_URL", "")
			if tc.custom {
				t.Setenv("ARGLESS_BASE_URL", "https://example.invalid")
				t.Setenv("ARGLESS_API_KEY", "custom-key")
			}
			if tc.name == "GOOGLE_API_KEY" {
				t.Setenv("GEMINI_API_KEY", "lower-priority")
			}
			t.Setenv(tc.name, "env-secret")
			calls := 0
			testutil.MockVerification(t, func(r *http.Request) {
				calls++
				if tc.index == 2 && r.Method == "GET" {
					if r.Header.Get("x-api-key") != "env-secret" {
						t.Fatal("missing token")
					}
				} else if r.Header.Get("Authorization") != "Bearer env-secret" {
					t.Fatal("wrong token")
				}
			}, 200, verified)
			err := configure(answers(t), func(title string, _ []string, _ int) (int, error) {
				if title == "Provider" {
					return tc.index, nil
				}
				return 0, nil
			})
			var cfg settings.Config
			if err != nil || calls != 2 {
				t.Fatal("auto verification failed", err)
			}
			if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.APIKey != "" {
				t.Fatal("unexpected stored credential")
			}
		})
	}
}

func TestInitRejectedEnvironmentToken(t *testing.T) {
	testutil.Setup(t)
	t.Setenv("ARGLESS_BASE_URL", "")
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = testutil.MockTransport(func(r *http.Request) (*http.Response, error) {
		status, body := 200, verified
		if r.Header.Get("Authorization") == "Bearer mock" {
			status, body = 401, ""
		} else if r.Method == "GET" {
			body = `{"data":[{"id":"model"}]}`
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	err := configure(answers(t, "replacement"), func(string, []string, int) (int, error) { return 0, nil })
	var cfg settings.Config
	if err != nil {
		t.Fatal(err)
	}
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.APIKey != "replacement" {
		t.Fatal("missing replacement")
	}
}

func TestInitExecutionChoices(t *testing.T) {
	dir := testutil.Setup(t)
	path := filepath.Join(dir, ".argless/config.yaml")
	original := "mode: print_only\nexplainCommand: false\n"
	testutil.Write(t, path, original)
	t.Setenv("OPENAI_API_KEY", "test-key")
	testutil.MockVerification(t, func(*http.Request) {}, 200, verified)
	for _, cancel := range []string{"Execution mode", "Explain command", ""} {
		titles := []string{}
		err := configure(answers(t), func(title string, options []string, initial int) (int, error) {
			titles = append(titles, title)
			if initial != 0 {
				t.Fatal(title, initial)
			}
			if title == cancel {
				return 0, menu.ErrCancelled
			}
			switch title {
			case "Execution mode":
				if !slices.Equal(options, modeLabels) {
					t.Fatal(options)
				}
				return 1, nil
			case "Explain command":
				if !slices.Equal(options, []string{"Yes", "No"}) {
					t.Fatal(options)
				}
				return 0, nil
			}
			return 0, nil
		})
		if cancel != "" {
			data, readErr := os.ReadFile(path)
			if err != menu.ErrCancelled || readErr != nil || string(data) != original {
				t.Fatal(cancel, err, readErr)
			}
			continue
		}
		if err != nil || !slices.Equal(titles, []string{"Provider", "Model", "Execution mode", "Explain command"}) {
			t.Fatal(titles, err)
		}
		var cfg settings.Config
		if _, err := settings.LoadConfig(&cfg); err != nil || cfg.Mode != settings.ExecuteReadOnly || !cfg.ExplainCommand {
			t.Fatal(err, cfg.Mode, cfg.ExplainCommand)
		}
	}
}

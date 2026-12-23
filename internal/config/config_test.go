package config

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestConfigLocalEdits(t *testing.T) {
	dir := testutil.Setup(t)
	path := filepath.Join(dir, ".argless/config.yaml")
	original := `apiKey: private-key
allow: [echo hi]
extra: 123
debug:
  prompt: true
  other: 42
`
	testutil.Write(t, path, original)
	for _, choices := range [][]int{{-1}, {1, 2, -1, -1}, {0, 0, -1, -1}} {
		if err := editConfig(answers(t), testutil.Picker(t, choices...)); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(path); string(data) != original {
			t.Fatal("cancel modified config")
		}
	}
	for _, choices := range [][]int{{1, 0, 3, -1}, {2, 0, -1}, {2, 2, -1}} {
		if err := editConfig(answers(t), testutil.Picker(t, choices...)); err != nil {
			t.Fatal(err)
		}
	}
	var cfg settings.Config
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Mode != settings.PrintOnly || !cfg.Debug.Enabled || cfg.Debug.Prompt || cfg.APIKey != "private-key" {
		t.Fatal("settings not preserved")
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `extra: 123`) || !strings.Contains(string(data), `other: 42`) {
		t.Fatal("lost unknown fields")
	}
}

func TestConfigProviderEdits(t *testing.T) {
	dir := testutil.Setup(t)
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("ARGLESS_BASE_URL", "")
	testutil.Write(t, filepath.Join(dir, ".argless/config.yaml"), `{"provider":"openai","apiKey":"private-key","model":"original","mode":"print"}`)
	want := "private-key"
	testutil.MockVerification(t, func(r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+want {
			t.Fatal("unexpected credential")
		}
	}, 200, verified)
	if err := editConfig(answers(t), testutil.Picker(t, 0, 1, 1, -1)); err != nil {
		t.Fatal(err)
	}
	var cfg settings.Config
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Model != "model-2" || cfg.APIKey != want {
		t.Fatal("model change failed")
	}
	want = "replacement"
	if err := editConfig(answers(t, want), testutil.Picker(t, 0, 2, -1)); err != nil {
		t.Fatal(err)
	}
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Model != "model-2" || cfg.APIKey != want {
		t.Fatal("key change failed")
	}
	want = "google-key"
	if err := editConfig(answers(t, want), testutil.Picker(t, 0, 0, 1, 0, -1)); err != nil {
		t.Fatal(err)
	}
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Provider != "google" || cfg.Model != "model-1" || cfg.APIKey != want || cfg.Mode != "print" {
		t.Fatal("provider change failed")
	}
}

func TestConfigRefreshAndReturn(t *testing.T) {
	testutil.Setup(t)
	steps := []struct {
		title          string
		cursor, choice int
		label          string
	}{
		{"Config", 0, 2, "Provider & Model\nArgless\nDebug"},
		{"Debug", 0, 0, "Enabled: No"},
		{"Debug", 0, 1, "Enabled: Yes"},
		{"Debug", 1, 2, "Log requests: No"},
		{"Debug", 2, -1, "Log Prompts: Yes"},
		{"Config", 0, 1, "Argless"},
		{"Argless", 0, 0, "Execution mode: Ask all\nExplain command: No\nCommand color: Blue"},
		{"Execution mode", 0, -1, "Ask all\nExecute read-only (AI-determined)\nExecute all\nPrint only"},
		{"Argless", 0, 0, "Execution mode: Ask all"},
		{"Execution mode", 0, 3, "Ask all"},
		{"Argless", 0, 1, "Explain command: No"},
		{"Argless", 1, 2, "Execution mode: Print only\nExplain command: Yes\nCommand color: Blue"},
		{menu.ColorTitle, 0, -1, "Blue"},
		{"Argless", 2, -1, "Command color: Blue"},
		{"Config", 0, -1, "Debug"},
	}
	err := editConfig(answers(t), func(title string, options []string, initial int) (int, error) {
		if len(steps) == 0 {
			t.Fatal("unexpected menu")
		}
		step := steps[0]
		steps = steps[1:]
		if title != step.title || initial != step.cursor || !strings.Contains(strings.Join(options, "\n"), step.label) {
			t.Fatal(title, initial, options)
		}
		if step.choice < 0 {
			return 0, menu.ErrCancelled
		}
		return step.choice, nil
	})
	if err != nil || len(steps) != 0 {
		t.Fatal("unexpected exit", err)
	}
	var cfg settings.Config
	if _, err := settings.Read("config.yaml", &cfg); err != nil || !cfg.ExplainCommand || !cfg.Debug.Enabled || cfg.Debug.LogRequests() || !cfg.Debug.Prompt || cfg.Mode != settings.PrintOnly {
		t.Fatal("expected both changes to persist")
	}
}

func TestCommandColor(t *testing.T) {
	testutil.Setup(t)
	if err := editConfig(answers(t), testutil.Picker(t, 1, 2, 1, -1, -1)); err != nil {
		t.Fatal(err)
	}
	var cfg settings.Config
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.CommandColor != "green" {
		t.Fatal(cfg.CommandColor, err)
	}
}

func TestProviderSpecificOptions(t *testing.T) {
	testutil.FakeCodex(t)
	for _, name := range []string{"OPENAI_API_KEY", "ARGLESS_API_KEY", "GOOGLE_API_KEY", "GEMINI_API_KEY", "ANTHROPIC_API_KEY", "ARGLESS_MODEL", "ARGLESS_BASE_URL"} {
		t.Setenv(name, "")
	}
	for _, tc := range []struct{ name, option string }{
		{"codex", "Login Status: Logged"},
		{"openai", "API key: saved"},
		{"google", "API key: saved"},
		{"anthropic", "API key: saved"},
	} {
		options, err := providerOptions(settings.Config{Provider: tc.name, Model: "example", APIKey: "private-key"})
		if err != nil || len(options) != 3 || options[1] != "Model: example" || options[2] != tc.option {
			t.Fatal(tc.name, options, err)
		}
	}
}

func TestLoginStatusColors(t *testing.T) {
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "")
	t.Setenv("PATH", t.TempDir())
	options, err := providerOptions(settings.Config{Provider: "codex"})
	if err != nil || options[2] != "Login Status: Not logged in" {
		t.Fatal(options, err)
	}
	if !strings.Contains(styleLogin(options[2]), "\x1b[31mNot logged in\x1b[0m") || !strings.Contains(styleLogin("Login Status: Logged"), "\x1b[32mLogged\x1b[0m") {
		t.Fatal("missing status color")
	}
	t.Setenv("NO_COLOR", "1")
	if styleLogin(options[2]) != options[2] {
		t.Fatal("unexpected color")
	}
}

func TestSaveConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		choices []int
		want    string
	}{
		{"cancel", []int{1, 2, -1, -1, -1}, ""},
		{"multiple sections", []int{2, 0, 1, 2, -1, 1, 1, -1, -1}, "Saved ~/.argless/config.yaml\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testutil.Setup(t)
			out, err := os.CreateTemp(t.TempDir(), "stderr")
			if err != nil {
				t.Fatal(err)
			}
			defer out.Close()
			old := os.Stderr
			os.Stderr = out
			defer func() { os.Stderr = old }()
			pick := testutil.Picker(t, tc.choices...)
			err = editConfig(answers(t), func(title string, options []string, initial int) (int, error) {
				if offset, err := out.Seek(0, 1); err != nil || offset != 0 {
					t.Fatal("unexpected output before exit", err)
				}
				return pick(title, options, initial)
			})
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(out.Name())
			if err != nil || string(data) != tc.want {
				t.Fatal(string(data), err)
			}
		})
	}
}

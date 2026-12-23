package provider_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/ai"
	"github.com/fish0373/argless/internal/provider"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestCodexGeneration(t *testing.T) {
	dir := testutil.FakeCodex(t)
	cfg := settings.Config{Provider: "codex", Model: "default", APIKey: "ignored"}
	result := filepath.Join(dir, "result")
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(string(b))
	}
	testutil.Write(t, result, "echo hello")
	if got, err := ai.Generate(cfg, "say hello", "", ""); err != nil || got.Command != "echo hello" {
		t.Fatal(got, err)
	}
	args := read("args")
	for _, flag := range []string{"--ignore-user-config", "--ephemeral", "--disable shell_tool", "--sandbox read-only", "forced_login_method=chatgpt", "--output-last-message"} {
		if !strings.Contains(args, flag) {
			t.Fatal(args)
		}
	}
	if strings.Contains(args, "--model") || strings.Contains(args, "hello") || !strings.Contains(read("input"), "say hello") {
		t.Fatal(args)
	}
	if _, err := os.Stat(read("cwd")); !os.IsNotExist(err) {
		t.Fatal("temporary directory not removed")
	}
	failed := ai.Failure{Command: "echo bad", ExitCode: 2, Stderr: "invalid argument"}
	testutil.Write(t, result, `{"type":"command","command":"echo fixed"}`)
	if got, err := ai.Regenerate(cfg, "task", "", "", []ai.Failure{failed}); err != nil || got != "echo fixed" || strings.Contains(read("args"), "--model") || !strings.Contains(read("input"), "invalid argument") {
		t.Fatal(got, err)
	}
	testutil.Write(t, result, "Invalid argument.")
	if got, err := ai.ExplainFailure(cfg, failed); err != nil || got != "Invalid argument." {
		t.Fatal(got, err)
	}
}

func TestCodexNoAPIFallback(t *testing.T) {
	dir := testutil.FakeCodex(t)
	cfg := settings.Config{Provider: "codex", APIKey: "saved"}
	if _, _, _, err := provider.Connection(cfg); err == nil {
		t.Fatal("accepted API configuration")
	}
	for _, tc := range []struct{ script, want string }{
		{"echo 'Logged in using an API key'", "ChatGPT login required"},
		{"exit 1", "ChatGPT login required"},
		{`if [ "$1" = login ]; then echo "Logged in using ChatGPT"; exit 0; fi
echo "usage limit exceeded" >&2; exit 1`, "usage limit"},
		{"echo 'Logged in using ChatGPT'", "no final message"},
	} {
		testutil.Write(t, filepath.Join(dir, "codex"), "#!/bin/sh\n"+tc.script)
		if _, err := ai.Generate(cfg, "task", "", ""); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := ai.Generate(cfg, "task", "", ""); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatal(err)
	}
}

func TestCodexLegacyModelName(t *testing.T) {
	dir := testutil.FakeCodex(t)
	testutil.Write(t, filepath.Join(dir, "result"), "echo hi")
	_, err := provider.Respond(settings.Config{Provider: "codex", Model: "Sample Luna"}, nil)
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	if err != nil || !strings.Contains(string(args), "--model sample-luna") {
		t.Fatal(err, string(args))
	}
}

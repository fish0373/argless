package provider

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestClaudeSubscription(t *testing.T) {
	dir := testutil.Setup(t)
	for _, k := range []string{"ARGLESS_BASE_URL", "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN", "CLAUDE_CODE_USE_BEDROCK"} {
		t.Setenv(k, "fixture")
	}
	cfg := settings.Config{Provider: "claude", Model: "sonnet", APIKey: "old"}
	if _, _, _, err := Connection(cfg); err == nil {
		t.Fatal("API connection allowed")
	}
	testutil.Write(t, filepath.Join(dir, "claude"), `#!/bin/sh
set -eu
[ -z "${ARGLESS_BASE_URL-}${ANTHROPIC_API_KEY-}${ANTHROPIC_AUTH_TOKEN-}${CLAUDE_CODE_OAUTH_TOKEN-}${CLAUDE_CODE_USE_BEDROCK-}" ]
[ "$1" = --restricted ] && [ "$2" = --setting-sources ] && [ -z "$3" ] || exit 1
shift 3
if [ "$*" = "auth status --json" ]; then cat "$HOME/status"; exit; fi
case "$*" in
  *"--tools  --strict-mcp-config"*"--no-session-persistence"*"--system-prompt rules"*"--model sonnet") ;;
  *) exit 2;;
esac
cat > "$HOME/input"
cat "$HOME/result"
`)
	input := filepath.Join(dir, "input")
	status := filepath.Join(dir, "status")
	result := filepath.Join(dir, "result")
	messages := []Message{{Role: "system", Content: "rules"}, {Role: "user", Content: "list files"}}
	for _, method := range []string{"none", "api_key", "console"} {
		testutil.Write(t, status, `{"loggedIn":true,"authMethod":"`+method+`","apiProvider":"firstParty"}`)
		if _, err := Respond(cfg, messages); err == nil {
			t.Fatal(method)
		}
		if _, err := os.Stat(input); !os.IsNotExist(err) {
			t.Fatal("sent prompt before login")
		}
	}
	testutil.Write(t, status, `{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty","subscriptionType":"pro"}`)
	testutil.Write(t, result, `{"type":"result","subtype":"success","is_error":false,"result":"ls"}`)
	if got, err := Respond(cfg, messages); err != nil || got != "ls" {
		t.Fatal(got, err)
	}
	if data, err := os.ReadFile(input); err != nil || string(data) != "list files" {
		t.Fatal(string(data), err)
	}
	for _, out := range []string{"private", `{"type":"result","subtype":"success","is_error":true,"result":"private"}`} {
		testutil.Write(t, result, out)
		if got, err := Respond(cfg, messages); err == nil || got != "" || strings.Contains(err.Error(), "private") {
			t.Fatal(got, err)
		}
	}
}

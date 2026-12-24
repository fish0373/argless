package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/settings"
)

var ClaudeModelID = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:\[\]-]*$`)

func claudeCommand(ctx context.Context, path, dir string, args ...string) *exec.Cmd {
	flags := []string{"--restricted", "--setting-sources", ""}
	return subscriptionCommand(ctx, path, dir, "CLAUDE_CONFIG_DIR", append(flags, args...)...)
}

func CheckClaude(dir string) (string, error) {
	path, err := exec.LookPath("claude")
	if err != nil {
		return "", errors.New("Claude Code not found on PATH. Install Claude Code and run claude auth login")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := claudeCommand(ctx, path, dir, "auth", "status", "--json").Output()
	if ctx.Err() != nil {
		return "", errors.New("Claude Code login check timed out")
	}
	var status struct {
		LoggedIn                                                bool
		AuthMethod, APIProvider, APIKeySource, SubscriptionType string
	}
	if json.Unmarshal(out, &status) != nil {
		return "", errors.New("cannot verify Claude Code login. Update Claude Code and check claude auth status")
	}
	if err != nil || !status.LoggedIn || status.AuthMethod != "claude.ai" || status.APIProvider != "firstParty" || (status.APIKeySource != "" && status.APIKeySource != "none") || strings.EqualFold(status.SubscriptionType, "free") {
		return "", errors.New("Claude subscription login required. Run claude auth login with your Claude account and check claude auth status")
	}
	return path, nil
}

func claudeComplete(payload Request, debug settings.Debug) (string, error) {
	dir, err := os.MkdirTemp("", "argless-claude-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	if payload.interactive {
		defer menu.StartSpinner()()
	}
	path, err := CheckClaude(dir)
	if err != nil {
		return "", err
	}
	var system, user []string
	for _, m := range payload.Messages {
		if m.Role == "system" {
			system = append(system, m.Content)
		} else {
			user = append(user, m.Content)
		}
	}
	args := []string{"-p", "--output-format", "json", "--tools", "", "--strict-mcp-config", "--disallowedTools", "mcp__*", "--no-session-persistence", "--disable-slash-commands", "--no-chrome", "--system-prompt", strings.Join(system, "\n")}
	if payload.Model != "" && payload.Model != "default" {
		if !ClaudeModelID.MatchString(payload.Model) {
			return "", errors.New("invalid Claude model ID. Select a model in argless config")
		}
		args = append(args, "--model", payload.Model)
	}
	debug.RequestLog("provider=claude auth=claude.ai")
	logRequest(debug, payload, "")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := claudeCommand(ctx, path, dir, args...)
	cmd.Stdin = strings.NewReader(strings.Join(user, "\n\n"))
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	err = cmd.Run()
	if ctx.Err() != nil {
		return "", errors.New("Claude Code timed out")
	}
	var result struct {
		Type, Subtype, Result string
		IsError               bool `json:"is_error"`
	}
	// Never treat CLI diagnostics as a command, even on a zero exit code.
	if err != nil || json.Unmarshal(stdout.Bytes(), &result) != nil || result.Type != "result" || result.Subtype != "success" || result.IsError || strings.TrimSpace(result.Result) == "" {
		return "", errors.New("Claude Code failed. Check your login, model, plan limits and CLI version")
	}
	return strings.TrimSpace(result.Result), nil
}

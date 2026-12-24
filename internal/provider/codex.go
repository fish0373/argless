package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/shell"
)

func codexCommand(ctx context.Context, path, dir string, args ...string) *exec.Cmd {
	return subscriptionCommand(ctx, path, dir, "CODEX_HOME", args...)
}

// Keep CLI login access without inheriting API credentials or provider overrides.
func subscriptionCommand(ctx context.Context, path, dir, configEnv string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	cmd.Env = []string{"PWD=" + dir}
	for _, name := range []string{"HOME", "PATH", "USER", "LOGNAME", "LANG", "LC_ALL", "TMPDIR", configEnv, "XDG_CONFIG_HOME", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS", "SSL_CERT_FILE", "SSL_CERT_DIR", "HTTPS_PROXY", "HTTP_PROXY", "NO_PROXY"} {
		if v, ok := os.LookupEnv(name); ok {
			cmd.Env = append(cmd.Env, name+"="+v)
		}
	}
	cmd.WaitDelay = time.Second
	return cmd
}

func CheckCodex(dir string) (string, error) {
	path, err := exec.LookPath("codex")
	if err != nil {
		return "", errors.New("Codex CLI not found on PATH. Install Codex CLI and run codex login")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := codexCommand(ctx, path, dir, "login", "status").CombinedOutput()
	if ctx.Err() != nil {
		return "", errors.New("Codex login check timed out")
	}
	if err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			if strings.TrimSpace(line) == "Logged in using ChatGPT" {
				return path, nil
			}
		}
	}
	return "", errors.New("ChatGPT login required. Check codex login status and sign in with ChatGPT using codex login. API key login is not supported")
}

func codexComplete(payload Request, debug settings.Debug) (string, error) {
	dir, err := os.MkdirTemp("", "argless-codex-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	path, err := CheckCodex(dir)
	if err != nil {
		return "", err
	}
	if strings.Contains(payload.Model, " ") {
		models, _ := ListCodexModels(path)
		payload.Model = ResolveCodexModel(payload.Model, models)
		if strings.Contains(payload.Model, " ") {
			return "", errors.New("unknown Codex model name. Select a model ID in argless config")
		}
	}
	debug.RequestLog("provider=codex auth=chatgpt")
	logRequest(debug, payload, "")
	output := filepath.Join(dir, "response.txt")
	args := []string{"exec", "--ephemeral", "--skip-git-repo-check", "--ignore-user-config", "--sandbox", "read-only", "-c", "forced_login_method=chatgpt", "-c", "model_provider=openai", "-c", "approval_policy=never", "-c", "web_search=disabled", "--disable", "shell_tool", "--disable", "apps", "--disable", "plugins", "--disable", "hooks", "--output-last-message", output}
	if payload.Model != "" && payload.Model != "default" {
		args = append(args, "--model", payload.Model)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := codexCommand(ctx, path, dir, append(args, "-")...)
	data, err := json.Marshal(payload.Messages)
	if err != nil {
		return "", err
	}
	cmd.Stdin = strings.NewReader("Answer the following JSON conversation as the assistant. Follow the system messages. Do not call tools, inspect files or execute commands. Output only the requested final answer.\n" + string(data))
	var tail shell.ErrorTail
	cmd.Stderr = &tail
	if payload.interactive {
		defer menu.StartSpinner()()
	}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return "", errors.New("Codex CLI timed out")
		}
		// Codex stderr can echo prompts and private diagnostics.
		detail := strings.ToLower(string(tail))
		switch {
		case strings.Contains(detail, "usage limit"), strings.Contains(detail, "quota"), strings.Contains(detail, "rate limit"):
			return "", errors.New("Codex usage limit reached. Check your ChatGPT plan and try again later")
		case strings.Contains(detail, "model_not_found"), strings.Contains(detail, "not supported when using codex"), strings.Contains(detail, "unsupported model"):
			return "", fmt.Errorf("Codex model %q is unavailable. Select a model in argless config", payload.Model)
		case strings.Contains(detail, "unexpected argument"), strings.Contains(detail, "unknown feature"):
			return "", errors.New("unsupported Codex CLI version. Update Codex CLI")
		default:
			return "", fmt.Errorf("Codex CLI failed (%v). Check your ChatGPT login, model and Codex availability", err)
		}
	}
	text, err := os.ReadFile(output)
	if err != nil || len(strings.TrimSpace(string(text))) == 0 {
		return "", errors.New("Codex CLI returned no final message")
	}
	return string(text), nil
}

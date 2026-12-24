package shell

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// Probe with a no-op: retrying the user's command in a different shell could
// repeat side effects. Some Linux distributions use dash without pipefail.
func Command(command string) *exec.Cmd {
	if !strings.Contains(command, "|") {
		return exec.Command("/bin/sh", "-c", command)
	}
	if exec.Command("/bin/sh", "-o", "pipefail", "-c", ":").Run() == nil {
		return exec.Command("/bin/sh", "-o", "pipefail", "-c", command)
	}
	if _, err := exec.LookPath("/bin/bash"); err == nil {
		return exec.Command("/bin/bash", "--posix", "-o", "pipefail", "-c", command)
	}
	fmt.Fprintln(os.Stderr, "Warning: pipefail unavailable. Earlier pipeline failures may go undetected.")
	return exec.Command("/bin/sh", "-c", command)
}

func ChildEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(s string) bool {
		name, _, _ := strings.Cut(s, "=")
		switch name {
		case "CODEX_API_KEY", "OPENAI_API_KEY", "ARGLESS_API_KEY", "GOOGLE_API_KEY", "GEMINI_API_KEY", "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN":
			return true
		}
		return false
	})
}

package shell

import (
	"regexp"
	"strings"
)

var plainArgs = regexp.MustCompile(`^[a-zA-Z0-9_./:=,@%+ -]+$`)
var forceFlag = regexp.MustCompile(`^-[a-z]*f[a-z]*$`)
var executableName = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.+-]*$`)

// SimpleCommand is a second guard after AI classification, not proof of safety.
// Only plain argv can bypass review. Never pass it to a shell for interpretation.
func SimpleCommand(command string) bool {
	if !plainArgs.MatchString(command) {
		return false
	}
	args := strings.Fields(command)
	if len(args) == 0 || !executableName.MatchString(args[0]) {
		return false
	}
	for _, arg := range args {
		word, _, _ := strings.Cut(strings.ToLower(arg), "=")
		// A short option cluster may include force. Ambiguous flags require review.
		if forceFlag.MatchString(word) || strings.HasPrefix(word, "--force-") {
			return false
		}
		switch word {
		case "sudo", "doas", "su", "env", "exec", "eval", "xargs", "sh", "bash", "zsh", "fish", "dash",
			"push", "kill", "pkill", "killall", "dd", "scale", "stop", "restart", "shutdown", "reboot", "patch", "write", "deploy", "publish",
			"rm", "rmdir", "mv", "cp", "chmod", "chown", "delete", "remove", "destroy", "reset", "apply", "create", "edit", "update", "install", "uninstall", "truncate", "tee",
			"-exec", "-execdir", "-delete", "--exec", "--eval", "--force", "--output", "--write", "--in-place":
			return false
		}
	}
	return true
}

package runner

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/fish0373/argless/internal/ai"
	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/shell"
)

const maxFailureHistory = 3

// A status can describe a result rather than an error. Suppress speculative
// corrections without changing the status returned to the caller.
func shouldCorrect(code int, pipeline bool, stderr []byte) bool {
	switch code {
	case 1:
		return len(bytes.TrimSpace(stderr)) != 0
	case 128 + int(syscall.SIGPIPE):
		return !pipeline || len(bytes.TrimSpace(stderr)) != 0
	case 128 + int(syscall.SIGINT), 128 + int(syscall.SIGTERM):
		return false
	default:
		return code > 0
	}
}

// The terminal sends Ctrl+C to the entire foreground process group. Keep
// Argless alive until Wait completes, without sending the child a second SIGINT.
func runForeground(cmd *exec.Cmd) error {
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	err := cmd.Run()
	signal.Stop(interrupts)
	select {
	case <-interrupts:
		return menu.ErrInterrupted
	default:
	}
	if cmd.ProcessState != nil {
		if status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && status.Signaled() && status.Signal() == syscall.SIGINT {
			return menu.ErrInterrupted
		}
	}
	return err
}

func Execute(proposal ai.Suggestion, cfg settings.Config, modify Modifier, pick menu.Picker, suggest func([]ai.Failure) (string, error)) error {
	command := proposal.Command
	var shared []ai.Failure
	var lastErr error
	for {
		var cmd *exec.Cmd
		if lastErr == nil && cfg.Mode == settings.ExecuteAll {
			cfg.Debug.Log("execution=all")
			cmd = shell.Command(command)
		} else if lastErr == nil && cfg.Mode == settings.ExecuteReadOnly && proposal.ReadOnly && shell.SimpleCommand(command) {
			cfg.Debug.Log("execution=read-only")
			argv := strings.Fields(command)
			cmd = exec.Command(argv[0], argv[1:]...)
		} else {
			cfg.Debug.Log("execution=confirm")
			selected, err := reviewCommand(command, cfg.CommandColor, modify, pick)
			if errors.Is(err, menu.ErrCancelled) {
				return lastErr
			}
			if err != nil {
				return err
			}
			if selected == "" {
				return nil
			}
			command = selected
			cmd = shell.Command(command)
		}
		var tail shell.ErrorTail
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, io.MultiWriter(os.Stderr, &tail)
		cmd.WaitDelay = time.Second
		cmd.Env = shell.ChildEnv()
		lastErr = runForeground(cmd)
		if errors.Is(lastErr, menu.ErrInterrupted) {
			return lastErr
		}
		if lastErr == nil || errors.Is(lastErr, exec.ErrWaitDelay) {
			return nil
		}
		code := -1
		var exit *exec.ExitError
		if errors.As(lastErr, &exit) {
			code = exit.ExitCode()
			if !shouldCorrect(code, strings.Contains(command, "|"), tail) {
				cfg.Debug.Log("exit_code=%d correction=skipped", code)
				return lastErr
			}
		} else {
			fmt.Fprintln(os.Stderr, lastErr)
			tail.Write([]byte(lastErr.Error()))
		}
		failed := ai.Failure{Command: command, ExitCode: code, Stderr: strings.TrimSpace(string(tail))}
		next, err := failureMenu(cfg, failed, pick, func() (string, error) {
			history := append(shared, failed)
			if len(history) > maxFailureHistory {
				history = history[1:]
			}
			generated, err := suggest(history)
			if err == nil {
				shared = history
			}
			return generated, err
		})
		if errors.Is(err, menu.ErrCancelled) {
			return lastErr
		}
		if err != nil {
			return err
		}
		if next == "" {
			return lastErr
		}
		command = next
		ShowCommand(command, cfg.CommandColor)
	}
}

// An empty result ends the session with the failed command’s exit status.
func failureMenu(cfg settings.Config, failed ai.Failure, pick menu.Picker, regenerate func() (string, error)) (string, error) {
	options := []string{"Regenerate with AI", "Edit", "Ask AI why it failed"}
	for {
		choice, err := pick("Command failed", options, 0)
		if err != nil {
			return "", err
		}
		var next string
		switch choice {
		case 0:
			next, err = regenerate()
		case 1:
			next, err = editCommand(failed.Command)
			if errors.Is(err, menu.ErrInterrupted) {
				return "", err
			}
		case 2:
			explanation, err := ai.ExplainFailure(cfg, failed)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Explanation failed:", err)
			} else {
				fmt.Fprintln(os.Stderr, explanation)
			}
			return "", nil
		default:
			return "", menu.ErrCancelled
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		return next, nil
	}
}

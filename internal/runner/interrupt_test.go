package runner

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/fish0373/argless/internal/ai"
	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

// Isolate SIGINT from the test runner, as a terminal would for a foreground job.
func TestForegroundInterrupt(t *testing.T) {
	if mode := os.Getenv("ARGLESS_TEST_FOREGROUND"); mode != "" {
		cfg := settings.Config{Mode: settings.ExecuteAll}
		choices := []int{}
		if mode == "editor" {
			cfg.Mode = settings.AskAll
			choices = []int{1}
		}
		err := Execute(ai.Suggestion{Command: "exec interrupt-helper"}, cfg, nil, testutil.Picker(t, choices...), nil)
		if !errors.Is(err, menu.ErrInterrupted) {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(os.Getenv("HOME"), "finished")); err != nil {
			t.Fatal("child was not awaited", err)
		}
		return
	}
	for _, mode := range []string{"command", "editor"} {
		t.Run(mode, func(t *testing.T) {
			dir := testutil.Setup(t)
			testutil.Write(t, filepath.Join(dir, "interrupt-helper"), `#!/bin/sh
trap 'sleep 0.1; touch "$HOME/finished"; exit 0' INT
kill -INT 0
exit 1`)
			t.Setenv("VISUAL", "interrupt-helper")
			cmd := exec.Command(os.Args[0], "-test.run=^TestForegroundInterrupt$")
			cmd.Env = append(os.Environ(), "ARGLESS_TEST_FOREGROUND="+mode)
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatal(err, string(out))
			}
		})
	}
}

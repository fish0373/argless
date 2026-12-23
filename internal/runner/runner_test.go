package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/fish0373/argless/internal/ai"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestCorrections(t *testing.T) {
	for _, tc := range []struct {
		name     string
		answers  []int
		count    int
		succeeds bool
	}{
		{"decline original", []int{-1}, 0, true},
		{"cancel without AI", []int{0, -1}, 0, false},
		{"decline correction", []int{0, 0, -1}, 1, false},
		{"successful correction", []int{0, 0, 0}, 1, true},
		{"cancel after three corrections", []int{0, 0, 0, 0, 0, 0, 0, -1}, 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := testutil.Setup(t)
			testutil.Write(t, filepath.Join(dir, "failcli"), `#!/bin/sh
echo "$1" >> "$HOME/log"
echo "error $1" >&2
exit 7`)
			calls := 0
			suggest := func(history []ai.Failure) (string, error) {
				calls++
				if calls > 3 || len(history) != calls {
					t.Fatal("incorrect retry count")
				}
				for i, f := range history {
					if f.Command != fmt.Sprintf("failcli %d", i) || f.ExitCode != 7 || f.Stderr != fmt.Sprintf("error %d", i) {
						t.Fatal(history)
					}
				}
				if tc.succeeds {
					return "testcli run", nil
				}
				return fmt.Sprintf("failcli %d", calls), nil
			}
			err := Execute(ai.Suggestion{Command: "failcli 0"}, settings.Config{}, nil, testutil.Picker(t, tc.answers...), suggest)
			if calls != tc.count || (err == nil) != tc.succeeds {
				t.Fatal(calls, err)
			}
			if !tc.succeeds {
				var exit *exec.ExitError
				if !errors.As(err, &exit) || exit.ExitCode() != 7 {
					t.Fatal("lost exit status")
				}
			}
			if tc.count == 3 {
				log, _ := os.ReadFile(filepath.Join(dir, "log"))
				if string(log) != "0\n1\n2\n3\n" {
					t.Fatal("wrong number of executions")
				}
			}
		})
	}
}

func TestReadOnlyCorrectionRequiresConfirmation(t *testing.T) {
	dir := testutil.Setup(t)
	cfg := settings.Config{Mode: settings.ExecuteReadOnly}
	testutil.Write(t, filepath.Join(dir, "ls"), "#!/bin/sh\ntouch \"$HOME/ran\"")
	called := false
	err := Execute(ai.Suggestion{Command: "cat /argless-missing-file-for-test", ReadOnly: true}, cfg, nil, testutil.Picker(t, 0, -1), func(history []ai.Failure) (string, error) {
		called = true
		return "ls", nil
	})
	if !called || err == nil {
		t.Fatal("expected declined correction")
	}
	if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
		t.Fatal("auto-executed correction")
	}
}

func TestMiddlePipelineFailureTriggersSecondCorrection(t *testing.T) {
	testutil.Setup(t)
	calls := 0
	suggest := func(history []ai.Failure) (string, error) {
		calls++
		switch calls {
		case 1:
			return `printf 'input' | (echo 'invalid input' >&2; exit 5) | cat`, nil
		case 2:
			if len(history) != 2 || history[1].ExitCode != 5 || history[1].Stderr != "invalid input" {
				t.Fatal(history)
			}
			return "printf 'ok' | cat", nil
		default:
			t.Fatal("successful pipeline retried")
			return "", nil
		}
	}
	err := Execute(ai.Suggestion{Command: "echo failed >&2; exit 1"}, settings.Config{}, nil, testutil.Picker(t, 0, 0, 0, 0, 0), suggest)
	if err != nil || calls != 2 {
		t.Fatal(calls, err)
	}
}
func TestExecute(t *testing.T) {
	for _, tc := range []struct {
		command             string
		answer              int
		auto, readOnly, ran bool
	}{
		{"testcli run", -1, false, true, false},
		{"testcli run | cat", 0, false, false, true},
		{"testcli run", -1, true, false, false},
		{"testcli run", -1, true, true, true},
		{"ls", -1, true, true, true},
		{"ls", -1, false, true, false},
		{"testcli run; echo more", -1, true, true, false},
	} {
		dir := testutil.Setup(t)
		testutil.Write(t, filepath.Join(dir, "ls"), "#!/bin/sh\ntouch \"$HOME/ran\"")
		cfg := settings.Config{Mode: settings.AskAll}
		if tc.auto {
			cfg.Mode = settings.ExecuteReadOnly
		}
		if err := Execute(ai.Suggestion{Command: tc.command, ReadOnly: tc.readOnly}, cfg, nil, testutil.Picker(t, tc.answer), nil); err != nil {
			t.Fatal(err)
		}
		_, err := os.Stat(filepath.Join(dir, "ran"))
		if (err == nil) != tc.ran {
			t.Error(tc)
		}
	}
}

func TestExitStatusAndCorrection(t *testing.T) {
	dir := testutil.Setup(t)
	testutil.Write(t, filepath.Join(dir, "a"), "alpha\n")
	testutil.Write(t, filepath.Join(dir, "b"), "beta\n")
	for _, tc := range []struct {
		name, cmd string
		code      int
		correct   bool
	}{
		{"no matches", `grep missing "$HOME/a"`, 1, false},
		{"different files", `diff "$HOME/a" "$HOME/b"`, 1, false},
		{"unknown silent status", "exit 1", 1, false},
		{"no matches in pipeline", `grep missing "$HOME/a" | cat`, 1, false},
		{"missing input", `grep missing "$HOME/absent"`, 2, true},
		{"error message", "echo failed >&2; exit 1", 1, true},
		{"pipeline error", "(echo failed >&2; exit 1) | cat", 1, true},
		{"early reader exit", "yes | head -n 1", 141, false},
		{"pipeline diagnostic", "(echo failed >&2; exit 141) | cat", 141, true},
		{"unrelated status", "exit 141", 141, true},
		{"other silent error", "exit 7", 7, true},
		{"interrupt", "exit 130", 130, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			err := Execute(ai.Suggestion{Command: tc.cmd}, settings.Config{}, nil, testutil.Picker(t, 0, 0, -1), func(history []ai.Failure) (string, error) {
				calls++
				return "true", nil
			})
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != tc.code {
				t.Fatalf("want exit %d, got %v", tc.code, err)
			}
			if (calls == 1) != tc.correct || calls > 1 {
				t.Fatalf("unexpected correction count: %d", calls)
			}
		})
	}
}

func TestFailureEditStaysLocal(t *testing.T) {
	dir := testutil.Setup(t)
	t.Setenv("VISUAL", "fake-editor")
	testutil.Write(t, filepath.Join(dir, "fake-editor"), `#!/bin/sh
echo 'testcli run' > "$1"`)
	err := Execute(ai.Suggestion{Command: "exit 7"}, settings.Config{}, nil, testutil.Picker(t, 0, 1, -1), nil)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
		t.Fatal("ran without review")
	}
}

func TestRegenerationFailureReopensMenu(t *testing.T) {
	dir := testutil.Setup(t)
	t.Setenv("VISUAL", "fake-editor")
	testutil.Write(t, filepath.Join(dir, "fake-editor"), `#!/bin/sh
echo true > "$1"`)
	err := Execute(ai.Suggestion{Command: "exit 7"}, settings.Config{}, nil, testutil.Picker(t, 0, 0, 1, 0), func([]ai.Failure) (string, error) { return "", errors.New("UNSURE") })
	if err != nil {
		t.Fatal(err)
	}
}

func TestManualRegenerationBeyondThree(t *testing.T) {
	calls := 0
	err := Execute(ai.Suggestion{Command: "exit 2"}, settings.Config{}, nil, testutil.Picker(t, 0, 0, 0, 0, 0, 0, 0, 0, 0), func(history []ai.Failure) (string, error) {
		calls++
		if len(history) != min(calls, 3) {
			t.Fatal(history)
		}
		if calls == 4 {
			return "true", nil
		}
		return "exit 2", nil
	})
	if err != nil || calls != 4 {
		t.Fatal(err, calls)
	}
}

func TestExecuteAll(t *testing.T) {
	dir := testutil.Setup(t)
	cfg := settings.Config{Mode: settings.ExecuteAll}
	if err := Execute(ai.Suggestion{Command: "printf hello | cat > \"$HOME/result\""}, cfg, nil, testutil.Picker(t), nil); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "result")); err != nil || string(data) != "hello" {
		t.Fatal(string(data), err)
	}
	err := Execute(ai.Suggestion{Command: "exit 7"}, cfg, nil, testutil.Picker(t, 0, -1), func([]ai.Failure) (string, error) { return "testcli run", nil })
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
		t.Fatal("regenerated command ran without review")
	}
}

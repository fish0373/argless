package runner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/fish0373/argless/internal/ai"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestEditThenCopy(t *testing.T) {
	dir := testutil.Setup(t)
	t.Setenv("VISUAL", "fake-editor")
	t.Setenv("WAYLAND_DISPLAY", "mock")
	testutil.Write(t, filepath.Join(dir, "fake-editor"), `#!/bin/sh
[ "$(cat "$1")" = "testcli run" ] || exit 1
echo 'touch "$HOME/ran"' > "$1"`)
	for _, tool := range []string{"pbcopy", "wl-copy"} {
		testutil.Write(t, filepath.Join(dir, tool), `#!/bin/sh
cat > "$HOME/copied"`)
	}
	if err := Execute(ai.Suggestion{Command: "testcli run"}, settings.Config{}, nil, testutil.Picker(t, 1, 3), nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "copied"))
	if err != nil || string(data) != `touch "$HOME/ran"` {
		t.Fatal(string(data), err)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
		t.Fatal("unexpected execution")
	}
}

func TestEditBeforeCorrection(t *testing.T) {
	dir := testutil.Setup(t)
	t.Setenv("VISUAL", "fake-editor")
	testutil.Write(t, filepath.Join(dir, "fake-editor"), `#!/bin/sh
echo 'exit 7' > "$1"`)
	calls := 0
	err := Execute(ai.Suggestion{Command: "true"}, settings.Config{}, nil, testutil.Picker(t, 1, 0, 0, 0), func(history []ai.Failure) (string, error) {
		calls++
		if history[0].Command != "exit 7" || history[0].ExitCode != 7 {
			t.Fatal(history)
		}
		return "true", nil
	})
	if err != nil || calls != 1 {
		t.Fatal(err, calls)
	}
}

func TestModifyRequiresReview(t *testing.T) {
	dir := testutil.Setup(t)
	calls := 0
	modify := func(command string) (ai.Suggestion, error) {
		calls++
		switch calls {
		case 1:
			if command != "initial" {
				t.Fatal(command)
			}
			return ai.Suggestion{Command: "testcli run", ReadOnly: true}, nil
		case 2:
			if command != "testcli run" {
				t.Fatal(command)
			}
			return ai.Suggestion{}, ai.ErrUnsure
		default:
			if command != "testcli run" {
				t.Fatal(command)
			}
			return ai.Suggestion{Command: "testcli run", ReadOnly: true}, nil
		}
	}
	err := Execute(ai.Suggestion{Command: "initial"}, settings.Config{Mode: settings.ExecuteReadOnly}, modify, testutil.Picker(t, 2, 2, 2, -1), nil)
	if err != nil || calls != 3 {
		t.Fatal(err, calls)
	}
	if _, err := os.Stat(filepath.Join(dir, "ran")); !os.IsNotExist(err) {
		t.Fatal("revision ran without review")
	}
}

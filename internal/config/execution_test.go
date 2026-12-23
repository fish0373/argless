package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestExecutionModes(t *testing.T) {
	dir := testutil.Setup(t)
	path := filepath.Join(dir, ".argless/config.yaml")
	testutil.Write(t, path, `{"mode":"ask","autoExecute":true,"allow":["rm file"]}`)
	for i, want := range []string{"ask_all", "execute_read_only", "execute_all", "print_only"} {
		if err := editConfig(answers(t), testutil.Picker(t, 1, 0, i, -1)); err != nil {
			t.Fatal(err)
		}
		var cfg settings.Config
		if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Mode != want {
			t.Fatal("incorrect mode", cfg.Mode, err)
		}
		data, _ := os.ReadFile(path)
		if strings.Contains(string(data), "autoExecute") || strings.Contains(string(data), "allow") {
			t.Fatal("legacy settings still active")
		}
	}
}

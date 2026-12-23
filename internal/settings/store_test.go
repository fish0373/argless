package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	var cfg Config
	if found, err := Read(ConfigFile, &cfg); found || err != nil {
		t.Fatal(found, err)
	}
	doc, err := LoadConfig(&cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"ask_all", "print_only"} {
		if err := doc.Set("mode", mode); err != nil {
			t.Fatal(err)
		}
		if err := SaveConfig(doc); err != nil {
			t.Fatal(err)
		}
		if found, err := Read(ConfigFile, &cfg); !found || err != nil || cfg.Mode != mode {
			t.Fatal(found, err, cfg)
		}
	}
	info, err := os.Stat(filepath.Join(home, ".argless", ConfigFile))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("expected owner-only configuration")
	}
}

func TestPreserveYAML(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".argless")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, ConfigFile)
	original := `# Provider
provider: codex
model: 'example' # selected
description: |
  First line
  Second line
debug:
  enabled: false # toggle
  extra: keep
`
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	doc, err := LoadConfig(&Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = doc.Set("model", "updated"); err != nil {
		t.Fatal(err)
	}
	if err = doc.SetDebug("enabled", true); err != nil {
		t.Fatal(err)
	}
	if err = SaveConfig(doc); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	want := strings.NewReplacer("example", "updated", "false", "true").Replace(original)
	if err != nil || string(data) != want {
		t.Fatal(err, string(data))
	}
}

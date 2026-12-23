package config

import (
	"path/filepath"
	"testing"

	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestCodexSetupAndConfig(t *testing.T) {
	dir := testutil.FakeCodex(t)
	path := filepath.Join(dir, ".argless/config.yaml")
	testutil.Write(t, path, `{"provider":"openai","apiKey":"old","mode":"print_only","explainCommand":true}`)
	if err := configure(answers(t), testutil.Picker(t, 3, 0, 3, 1)); err != nil {
		t.Fatal(err)
	}
	var cfg settings.Config
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Provider != "codex" || cfg.Model != "default" || cfg.Mode != "print_only" || cfg.ExplainCommand || cfg.APIKey != "" {
		t.Fatal(cfg, err)
	}
	ask := func(_ string, secret bool) (string, error) {
		if secret {
			t.Fatal("requested API key")
		}
		return "custom", nil
	}
	if err := editConfig(ask, testutil.Picker(t, 0, 2, 1, 3, -1)); err != nil {
		t.Fatal(err)
	}
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Model != "custom" {
		t.Fatal(cfg, err)
	}
}

func TestCodexModelPicker(t *testing.T) {
	testutil.FakeCodex(t)
	model, err := chooseCodexModel(answers(t), func(title string, options []string, initial int) (int, error) {
		if initial != 0 || len(options) != 4 || options[1] != "Sample-Luna (sample-luna)" || options[2] != "other" {
			t.Fatal(options)
		}
		return 1, nil
	})
	if err != nil || model != "sample-luna" {
		t.Fatal(model, err)
	}
}

func TestCodexModelListUnavailable(t *testing.T) {
	dir := testutil.FakeCodex(t)
	testutil.Write(t, filepath.Join(dir, "codex"), "#!/bin/sh\nif [ \"$1\" = login ]; then echo 'Logged in using ChatGPT'; else exit 1; fi")
	model, err := chooseCodexModel(answers(t), testutil.Picker(t, 0))
	if err != nil || model != "default" {
		t.Fatal(model, err)
	}
}

func TestCodexProviderLabel(t *testing.T) {
	dir := testutil.FakeCodex(t)
	testutil.Write(t, filepath.Join(dir, ".argless/config.yaml"), `{"provider":"codex"}`)
	pick := testutil.Picker(t, 0, 0, -1, -1, -1)
	err := editConfig(answers(t), func(title string, options []string, initial int) (int, error) {
		if title == "Provider & Model" && options[0] != "Provider: Codex CLI (Subscription)" {
			t.Fatal(options)
		}
		if title == "Provider" && options[3] != "Codex CLI (Subscription)" {
			t.Fatal(options)
		}
		return pick(title, options, initial)
	})
	if err != nil {
		t.Fatal(err)
	}
}

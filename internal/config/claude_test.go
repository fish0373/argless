package config

import (
	"path/filepath"
	"testing"

	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/testutil"
)

func TestClaudeSetupAndConfig(t *testing.T) {
	dir := testutil.Setup(t)
	testutil.Write(t, filepath.Join(dir, "claude"), `#!/bin/sh
echo '{"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty","subscriptionType":"max"}'`)
	testutil.Write(t, filepath.Join(dir, ".argless/config.yaml"), "provider: anthropic\napiKey: old\n")
	if err := configure(answers(t), testutil.Picker(t, 4, 1, 0, 0)); err != nil {
		t.Fatal(err)
	}
	var cfg settings.Config
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Provider != "claude" || cfg.Model != "sonnet" || cfg.APIKey != "" {
		t.Fatal(cfg, err)
	}
	options, err := providerOptions(cfg)
	if err != nil || options[2] != "Login Status: Logged" {
		t.Fatal(options, err)
	}
	askModel := func(_ string, secret bool) (string, error) {
		if secret {
			t.Fatal("unexpected credential prompt")
		}
		return "claude-custom", nil
	}
	if err := editConfig(askModel, testutil.Picker(t, 0, 2, 1, 4, -1)); err != nil {
		t.Fatal(err)
	}
	if _, err := settings.Read("config.yaml", &cfg); err != nil || cfg.Model != "claude-custom" {
		t.Fatal(cfg, err)
	}
}

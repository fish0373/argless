package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/provider"
)

func subscription(name string) bool { return name == "codex" || name == "claude" }

func chooseSubscriptionModel(name string, ask func(string, bool) (string, error), pick menu.Picker) (string, error) {
	if name == "codex" {
		return chooseCodexModel(ask, pick)
	}
	if _, err := provider.CheckClaude(os.TempDir()); err != nil {
		return "", err
	}
	models := []string{"default", "sonnet", "opus", "haiku"}
	for {
		i, err := pick("Claude model", []string{"Default (Claude Code)", "Sonnet", "Opus", "Haiku", "Enter model ID manually..."}, 0)
		if err != nil {
			return "", err
		}
		if i < len(models) {
			return models[i], nil
		}
		model, err := ask("Claude model ID (blank to return): ", false)
		if err != nil {
			return "", err
		}
		model = strings.TrimSpace(model)
		if provider.ClaudeModelID.MatchString(model) {
			return model, nil
		}
		if model != "" {
			fmt.Fprintln(os.Stderr, "Invalid Claude model ID.")
		}
	}
}

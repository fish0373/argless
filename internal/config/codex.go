package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/provider"
	"github.com/fish0373/argless/internal/shell"
)

func chooseCodexModel(ask func(string, bool) (string, error), pick menu.Picker) (string, error) {
	path, err := provider.CheckCodex(os.TempDir())
	if err != nil {
		return "", err
	}
	models, err := provider.ListCodexModels(path)
	if err != nil || len(models) == 0 {
		fmt.Fprintln(os.Stderr, "Could not load Codex models. Choose the CLI default or enter a model ID manually.")
	}
	options := []string{"Default (Codex CLI)"}
	for _, m := range models {
		label := m.Model
		if m.DisplayName != "" && m.DisplayName != m.Model {
			label = m.DisplayName + " (" + m.Model + ")"
		}
		options = append(options, label)
	}
	options = append(options, "Enter model ID manually...")
	for {
		i, err := pick("Codex model", options, 0)
		if err != nil {
			return "", err
		}
		if i == 0 {
			return "default", nil
		}
		if i <= len(models) {
			return models[i-1].Model, nil
		}
		model, err := ask("Codex model ID (blank to return): ", false)
		if err != nil {
			return "", err
		}
		model = provider.ResolveCodexModel(strings.TrimSpace(model), models)
		if model != "" && !shell.ControlChars.MatchString(model) && !strings.HasPrefix(model, "-") && !strings.Contains(model, " ") {
			return model, nil
		}
		if model != "" {
			fmt.Fprintln(os.Stderr, "Invalid model ID. Select a listed model or enter its exact ID.")
		}
	}
}

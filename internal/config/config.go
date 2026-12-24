package config

import (
	"cmp"

	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/provider"
	"github.com/fish0373/argless/internal/settings"
)

func yesNo(value bool) string {
	if value {
		return "Yes"
	}
	return "No"
}

var modeValues = []string{settings.AskAll, settings.ExecuteReadOnly, settings.ExecuteAll, settings.PrintOnly}
var modeLabels = []string{"Ask all", "Execute read-only (AI-determined)", "Execute all", "Print only"}

const (
	providerSection = iota
	arglessSection
	debugSection
)

const configTitle = "Config"

var sections = []string{"Provider & Model", "Argless", "Debug"}

func editConfig(ask func(string, bool) (string, error), pick menu.Picker) error {
	saved := false
	for {
		section, err := pick(configTitle, sections, 0)
		if errors.Is(err, menu.ErrCancelled) {
			if saved {
				fmt.Fprintln(os.Stderr, "Saved ~/.argless/config.yaml")
			}
			return nil
		}
		if err != nil {
			return err
		}
		if err = editSection(section, ask, pick, &saved); err != nil {
			return err
		}
	}
}

func editSection(section int, ask func(string, bool) (string, error), pick menu.Picker, saved *bool) error {
	cursor := 0
	for {
		cfg := settings.Config{Provider: "openai", Mode: "ask"}
		fields, err := settings.LoadConfig(&cfg)
		if err != nil {
			return err
		}
		var options []string
		switch section {
		case providerSection:
			if cfg.Model == "" && cfg.Provider == "openai" {
				cfg.Model = "gpt-4o-mini"
			}
			options, err = providerOptions(cfg)
			if err != nil {
				return err
			}
		case arglessSection:
			mode, err := settings.ExecutionMode(cfg.Mode)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				mode = settings.AskAll
			}
			options = []string{
				"Execution mode: " + modeLabels[slices.Index(modeValues, mode)],
				"Explain command: " + yesNo(cfg.ExplainCommand),
				menu.ColorTitle + ": " + menu.ColorName(cfg.CommandColor),
			}
		case debugSection:
			options = []string{
				"Enabled: " + yesNo(cfg.Debug.Enabled),
				"Log requests: " + yesNo(cfg.Debug.LogRequests()),
				"Log Prompts: " + yesNo(cfg.Debug.Prompt),
			}
		}
		choice, err := pick(sections[section], options, cursor)
		if errors.Is(err, menu.ErrCancelled) {
			return nil
		}
		if err != nil {
			return err
		}
		cursor = choice
		if section == providerSection && subscription(cfg.Provider) && choice == 2 {
			// Reopening the section refreshes the status without saving.
			continue
		}
		switch section {
		case providerSection:
			err = editProvider(choice, fields, cfg, ask, pick)
		case arglessSection:
			err = editArgless(choice, fields, cfg, pick)
		case debugSection:
			err = toggleDebug(choice, fields, cfg.Debug)
		}
		if errors.Is(err, menu.ErrCancelled) {
			continue
		}
		if err != nil {
			return err
		}
		*saved = true
	}
}

func providerOptions(cfg settings.Config) ([]string, error) {
	if subscription(cfg.Provider) {
		var err error
		if cfg.Provider == "claude" {
			_, err = provider.CheckClaude(os.TempDir())
		} else {
			_, err = provider.CheckCodex(os.TempDir())
		}
		status := "Logged"
		if err != nil {
			status = "Not logged in"
		}
		return []string{"Provider: " + providerLabels[cfg.Provider], "Model: " + cmp.Or(cfg.Model, "default"), "Login Status: " + status}, nil
	}
	p, ok := provider.Lookup(cfg.Provider)
	if !ok {
		return nil, errors.New("unknown provider. Run argless init")
	}
	source := "not set"
	if name, key := p.Credential(); key != "" {
		source = name
	} else if cfg.APIKey != "" {
		source = "saved"
	}
	if os.Getenv("ARGLESS_BASE_URL") != "" {
		fmt.Fprintln(os.Stderr, "Custom endpoint active. Provider edits use the official provider endpoint.")
	}
	if override := os.Getenv("ARGLESS_MODEL"); override != "" {
		fmt.Fprintf(os.Stderr, "ARGLESS_MODEL overrides the saved model: %q\n", override)
	}
	return []string{"Provider: " + providerLabels[cfg.Provider], "Model: " + cmp.Or(cfg.Model, "not set"), "API key: " + source}, nil
}

func editProvider(choice int, fields *settings.Document, cfg settings.Config, ask func(string, bool) (string, error), pick menu.Picker) error {
	p, _ := provider.Lookup(cfg.Provider)
	envName, envKey := p.Credential()
	switch choice {
	case 0:
		if err := configureProvider(fields, cfg.Debug, ask, pick); err != nil {
			return err
		}
	case 1:
		if subscription(cfg.Provider) {
			model, err := chooseSubscriptionModel(cfg.Provider, ask, pick)
			if err != nil {
				return err
			}
			if err = fields.Set("model", model); err != nil {
				return err
			}
			break
		}
		token := cmp.Or(envKey, cfg.APIKey)
		if token == "" {
			return errors.New("no API key available. Run argless init")
		}
		models, err := provider.ListModels(cfg.Provider, p, token, cfg.Debug)
		if err != nil {
			return err
		}
		selected, err := verifyModel(ask, pick, p, token, cfg.Debug, models)
		if err != nil {
			return err
		}
		if err = fields.Set("model", selected); err != nil {
			return err
		}
	case 2:
		for {
			key, err := ask("New API key (hidden, saved as plaintext, blank to use environment): ", true)
			if err != nil {
				return err
			}
			token := cmp.Or(key, envKey)
			if token == "" {
				fmt.Fprintln(os.Stderr, "No environment key detected. Enter an API key.")
				continue
			}
			if _, err = provider.ListModels(cfg.Provider, p, token, cfg.Debug); err != nil {
				fmt.Fprintln(os.Stderr, "Token verification failed:", err)
				continue
			}
			if model := cfg.Model; model != "" {
				fmt.Fprintln(os.Stderr, "Verifying current model. This may incur a small charge.")
				if _, err = provider.Complete(p.Base, token, provider.Request{Model: model, Messages: []provider.Message{{Role: "user", Content: "Reply only with OK."}}}, cfg.Debug); err != nil {
					fmt.Fprintln(os.Stderr, "Model check failed:", err)
					continue
				}
			}
			if key == "" {
				fields.Delete("apiKey")
			} else {
				if envKey != "" {
					fmt.Fprintln(os.Stderr, envName, "overrides the saved key at runtime.")
				}
				if err = fields.Set("apiKey", key); err != nil {
					return err
				}
			}
			break
		}

	}
	return settings.SaveConfig(fields)
}

func chooseExecutionMode(fields *settings.Document, pick menu.Picker) error {
	selected, err := pick("Execution mode", modeLabels, 0)
	if err != nil {
		return err
	}
	if err = fields.Set("mode", modeValues[selected]); err != nil {
		return err
	}
	fields.Delete("autoExecute")
	fields.Delete("allow")
	return nil
}

func editArgless(choice int, fields *settings.Document, cfg settings.Config, pick menu.Picker) error {
	switch choice {
	case 0:
		if err := chooseExecutionMode(fields, pick); err != nil {
			return err
		}
	case 1:
		if err := fields.Set("explainCommand", !cfg.ExplainCommand); err != nil {
			return err
		}
	case 2:
		labels := menu.ColorLabels()
		selected, err := pick(menu.ColorTitle, labels, 0)
		if err != nil {
			return err
		}
		if err = fields.Set("commandColor", strings.ToLower(labels[selected])); err != nil {
			return err
		}
	}
	return settings.SaveConfig(fields)
}

func toggleDebug(choice int, fields *settings.Document, debug settings.Debug) error {
	keys := []string{"enabled", "requests", "prompt"}
	values := []bool{debug.Enabled, debug.LogRequests(), debug.Prompt}
	if err := fields.SetDebug(keys[choice], !values[choice]); err != nil {
		return err
	}
	return settings.SaveConfig(fields)
}

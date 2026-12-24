package config

import (
	"bufio"
	"cmp"

	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"

	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/provider"
	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/shell"
	"golang.org/x/term"
)

func Initialize(action string) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stderr.Fd())) {
		return fmt.Errorf("argless %s requires an interactive terminal", action)
	}
	// ReadPassword disables echo. Restore it even if interrupted during input.
	fd := int(os.Stdin.Fd())
	state, err := term.GetState(fd)
	if err != nil {
		return err
	}
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer func() { signal.Stop(interrupts); close(interrupts) }()
	go func() {
		if _, ok := <-interrupts; ok {
			term.Restore(fd, state)
			fmt.Fprintln(os.Stderr, "\nSetup cancelled.")
			os.Exit(130)
		}
	}()
	input := bufio.NewReader(os.Stdin)
	ask := func(label string, secret bool) (string, error) {
		fmt.Fprint(os.Stderr, label)
		if secret {
			data, err := term.ReadPassword(int(os.Stdin.Fd()))
			fmt.Fprintln(os.Stderr)
			return strings.TrimSpace(string(data)), err
		}
		line, err := input.ReadString('\n')
		return strings.TrimSpace(line), err
	}
	if action == "config" {
		return editConfig(ask, configPicker)
	}
	if err := configure(ask, menu.Select); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Saved ~/.argless/config.yaml")
	if os.Getenv("ARGLESS_BASE_URL") != "" {
		fmt.Fprintln(os.Stderr, "ARGLESS_BASE_URL overrides API providers only. Subscription providers ignore it.")
	}
	return nil
}

var providerIDs = []string{"openai", "google", "anthropic", "codex", "claude"}
var providerLabels = map[string]string{
	"openai":    "OpenAI (API)",
	"google":    "Google Gemini (API)",
	"anthropic": "Anthropic (API)",
	"codex":     "Codex CLI (Subscription)",
	"claude":    "Claude Code (Subscription)",
}

func configure(ask func(string, bool) (string, error), pick menu.Picker) error {
	var cfg settings.Config
	fields, err := settings.LoadConfig(&cfg)
	if err != nil {
		return err
	}
	if err := configureProvider(fields, cfg.Debug, ask, pick); err != nil {
		return err
	}
	if err := chooseExecutionMode(fields, pick); err != nil {
		return err
	}
	explain, err := pick("Explain command", []string{yesNo(true), yesNo(false)}, 0)
	if err != nil {
		return err
	}
	if err := fields.Set("explainCommand", explain == 0); err != nil {
		return err
	}
	if !fields.Has("debug") {
		if err = fields.Set("debug", cfg.Debug); err != nil {
			return err
		}
	}
	return settings.SaveConfig(fields)
}

func configureProvider(fields *settings.Document, debug settings.Debug, ask func(string, bool) (string, error), pick menu.Picker) error {
	labels := make([]string, len(providerIDs))
	for i, id := range providerIDs {
		labels[i] = providerLabels[id]
	}
	selected, err := pick("Provider", labels, 0)
	if err != nil {
		return err
	}
	name := providerIDs[selected]
	fmt.Fprintln(os.Stderr, "Provider:", labels[selected])
	var key, model string
	if subscription(name) {
		model, err = chooseSubscriptionModel(name, ask, pick)
		if err != nil {
			return err
		}
	} else {
		p, _ := provider.Lookup(name)
		envName, envKey := p.Credential()
		if envKey != "" {
			fmt.Fprintf(os.Stderr, "Token detected in environment variable %s. Using it for verification.\n", envName)
		}
		key, model, err = verifySetup(ask, pick, name, p, envKey, debug)
		if err != nil {
			return err
		}
		if key != "" && envKey != "" && key != envKey {
			fmt.Fprintf(os.Stderr, "Warning: update or unset %s before using the saved key.\n", envName)
		}
		if override := os.Getenv("ARGLESS_MODEL"); override != "" && override != model {
			fmt.Fprintln(os.Stderr, "Warning: ARGLESS_MODEL overrides the verified model at runtime.")
		}
	}
	if err = fields.Set("provider", name); err != nil {
		return err
	}
	if err = fields.Set("model", model); err != nil {
		return err
	}
	if key == "" {
		fields.Delete("apiKey")
	} else if err = fields.Set("apiKey", key); err != nil {
		return err
	}
	return nil
}

func verifySetup(ask func(string, bool) (string, error), pick menu.Picker, name string, p provider.API, envKey string, debug settings.Debug) (string, string, error) {
	for first := true; ; first = false {
		var key string
		if !first || envKey == "" {
			label := "API key/token (hidden, saved as plaintext): "
			if envKey != "" {
				label = "API key/token (hidden, saved as plaintext, blank to retry environment token): "
			}
			input, err := ask(label, true)
			if err != nil {
				return "", "", err
			}
			key = input
		}
		token := cmp.Or(key, envKey)
		if token == "" {
			fmt.Fprintln(os.Stderr, "Enter an API key or set", p.Env)
			continue
		}
		fmt.Fprintln(os.Stderr, "Verifying token...")
		models, err := provider.ListModels(name, p, token, debug)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Cannot list models with this token:", err)
			continue
		}
		fmt.Fprintln(os.Stderr, "Token verified.")
		model, err := verifyModel(ask, pick, p, token, debug, models)
		if err == nil {
			return key, model, nil
		}
		var httpErr provider.HTTPError
		if !errors.As(err, &httpErr) || httpErr.Status != http.StatusUnauthorized {
			return "", "", err
		}
	}
}

func verifyModel(ask func(string, bool) (string, error), pick menu.Picker, p provider.API, token string, debug settings.Debug, models []string) (string, error) {
	fmt.Fprintln(os.Stderr, "Each model check sends a short request and may incur a charge.")
	for {
		model, err := chooseModel(ask, pick, models)
		if err != nil {
			return "", err
		}
		fmt.Fprintln(os.Stderr, "Verifying model:", model)
		_, err = provider.Complete(p.Base, token, provider.Request{Model: model, Messages: []provider.Message{{Role: "user", Content: "Reply only with OK."}}}, debug)
		if err == nil {
			return model, nil
		}
		fmt.Fprintln(os.Stderr, "Model check failed:", err)
		var httpErr provider.HTTPError
		if errors.As(err, &httpErr) && httpErr.Status == http.StatusUnauthorized {
			return "", err
		}
	}
}

func chooseModel(ask func(string, bool) (string, error), pick menu.Picker, models []string) (string, error) {
	options := append(models, "Enter model ID manually...")

	for {
		selected, err := pick("Model", options, 0)
		if err != nil {
			return "", err
		}
		model := options[selected]
		if selected == len(models) {
			model, err = ask("Model ID (blank to return to the list): ", false)
			if err != nil {
				return "", err
			}
			model = strings.TrimSpace(model)
			if model == "" {
				continue
			}
			if shell.ControlChars.MatchString(model) {
				fmt.Fprintln(os.Stderr, "Invalid model ID.")
				continue
			}
		}
		return model, nil
	}
}

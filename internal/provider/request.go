package provider

import (
	"github.com/fish0373/argless/internal/redact"
	"github.com/fish0373/argless/internal/settings"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Request struct {
	interactive bool
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
}

func Respond(cfg settings.Config, messages []Message) (string, error) {
	if cfg.Provider == "claude" {
		return claudeComplete(Request{Model: cfg.Model, Messages: messages, interactive: cfg.Interactive}, cfg.Debug)
	}
	if cfg.Provider == "codex" {
		return codexComplete(Request{Model: cfg.Model, Messages: messages, interactive: cfg.Interactive}, cfg.Debug)
	}
	base, key, model, err := Connection(cfg)
	if err != nil {
		return "", err
	}
	return Complete(base, key, Request{Model: model, Messages: messages, interactive: cfg.Interactive}, cfg.Debug)
}

func logRequest(d settings.Debug, payload Request, key string) {
	if !d.Enabled {
		return
	}
	d.RequestLog("model=%q messages=%d", redact.Text(payload.Model, key), len(payload.Messages))
	if d.Prompt {
		for i, msg := range payload.Messages {
			d.Log("prompt[%d] %s: %q", i, msg.Role, redact.Text(msg.Content, key))
		}
	}
}

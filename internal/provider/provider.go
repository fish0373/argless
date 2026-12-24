package provider

import (
	"cmp"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/shell"
)

type API struct {
	Base string
	Env  string
}

var apis = map[string]API{
	"openai":    {"https://api.openai.com/v1", "OPENAI_API_KEY"},
	"google":    {"https://generativelanguage.googleapis.com/v1beta/openai", "GEMINI_API_KEY"},
	"anthropic": {"https://api.anthropic.com/v1", "ANTHROPIC_API_KEY"},
}

func Lookup(name string) (API, bool) { p, ok := apis[name]; return p, ok }

func (p API) Credential() (string, string) {
	var preferred string
	switch {
	case p.Env == "GEMINI_API_KEY":
		preferred = "GOOGLE_API_KEY"
	case p.Env == "OPENAI_API_KEY" && os.Getenv("ARGLESS_BASE_URL") == "":
		preferred = "ARGLESS_API_KEY"
	}
	if preferred != "" {
		if key := strings.TrimSpace(os.Getenv(preferred)); key != "" {
			return preferred, key
		}
	}
	return p.Env, strings.TrimSpace(os.Getenv(p.Env))
}

func Connection(cfg settings.Config) (base, key, model string, err error) {
	if cfg.Provider == "claude" {
		return "", "", "", errors.New("API access is disabled for Claude Code")
	}
	if cfg.Provider == "codex" {
		return "", "", "", errors.New("API access is disabled for Codex CLI")
	}
	model = cmp.Or(os.Getenv("ARGLESS_MODEL"), cfg.Model)
	// Custom endpoints must never receive credentials saved for a provider.
	if base = os.Getenv("ARGLESS_BASE_URL"); base != "" {
		return base, os.Getenv("ARGLESS_API_KEY"), cmp.Or(model, "gpt-4o-mini"), nil
	}
	name := cmp.Or(cfg.Provider, "openai")
	p, ok := apis[name]
	if !ok {
		return "", "", "", errors.New("unknown provider. Run argless init")
	}
	_, envKey := p.Credential()
	key = cmp.Or(envKey, cfg.APIKey)
	if name == "openai" {
		model = cmp.Or(model, "gpt-4o-mini")
	}
	if key == "" {
		return "", "", "", fmt.Errorf("run argless init or set %s", p.Env)
	}
	if model == "" {
		return "", "", "", errors.New("missing model. Run argless init")
	}
	return p.Base, key, model, nil
}

func ListModels(name string, p API, token string, debug settings.Debug) ([]string, error) {
	var models []string
	seen := map[string]bool{}
	endpoint := strings.TrimRight(p.Base, "/") + "/models"
	for {
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return nil, err
		}
		if name == "anthropic" {
			req.Header.Set("x-api-key", token)
			req.Header.Set("anthropic-version", "2023-06-01")
		} else if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		var list struct {
			Data    []struct{ ID string }
			HasMore bool   `json:"has_more"`
			LastID  string `json:"last_id"`
		}
		if err := providerRequest(req, &list, debug, false); err != nil {
			return nil, err
		}
		if list.Data == nil {
			return nil, errors.New("invalid model list response")
		}
		before := len(models)
		for _, item := range list.Data {
			id := strings.TrimSpace(item.ID)
			if id != "" && !shell.ControlChars.MatchString(id) && !seen[id] {
				seen[id] = true
				models = append(models, id)
			}
		}
		if name != "anthropic" || !list.HasMore {
			break
		}
		if list.LastID == "" || before == len(models) {
			return nil, errors.New("invalid model pagination")
		}
		endpoint = p.Base + "/models?after_id=" + url.QueryEscape(list.LastID)
	}
	return models, nil
}

package provider

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/settings"
)

func Complete(base, key string, payload Request, debug settings.Debug) (string, error) {
	logRequest(debug, payload, key)
	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	var result struct{ Choices []struct{ Message Message } }
	if err := providerRequest(req, &result, debug, payload.interactive); err != nil {
		return "", err
	}
	if len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		return "", errors.New("empty provider response")
	}
	return result.Choices[0].Message.Content, nil
}

type HTTPError struct {
	Status int
	hint   string
}

func (e HTTPError) Error() string { return fmt.Sprintf("provider HTTP %d: %s", e.Status, e.hint) }

func providerRequest(req *http.Request, result any, debug settings.Debug, interactive bool) error {
	providerName := "custom"
	for name, p := range apis {
		if strings.HasPrefix(req.URL.String(), p.Base+"/") {
			providerName = name
			break
		}
	}
	debug.RequestLog("provider=%s method=%s", providerName, req.Method)
	start := time.Now()
	status := 0
	defer func() {
		debug.RequestLog("http_status=%d elapsed=%s", status, time.Since(start).Round(time.Millisecond))
	}()
	if interactive {
		defer menu.StartSpinner()()
	}
	client := http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	status = resp.StatusCode
	if resp.StatusCode/100 != 2 {
		hint := "request rejected by provider"
		switch resp.StatusCode {
		case 400, 422:
			hint = "check the API key, model ID and Chat Completions support"
		case 401:
			hint = "check the API key or token"
		case 403:
			hint = "check account permissions and model access"
		case 404:
			hint = "check the model ID and endpoint"
		case 429:
			hint = "check quota or retry after the rate limit resets"
		default:
			if resp.StatusCode >= 500 {
				hint = "provider error, try again later"
			}
		}
		if req.URL.Hostname() == "api.openai.com" && (resp.StatusCode == 403 || resp.StatusCode == 404) {
			hint = openAIHint(resp.Body, hint)
		}
		return HTTPError{resp.StatusCode, hint}
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(result)
}

// Map known errors to local text. Provider messages can include private identifiers.
func openAIHint(body io.Reader, fallback string) string {
	var response struct {
		Error struct {
			Code    string
			Message string
		}
	}
	if err := json.NewDecoder(io.LimitReader(body, 64<<10)).Decode(&response); err != nil {
		return fallback
	}
	msg := strings.ToLower(response.Error.Message)
	switch {
	case strings.Contains(msg, "does not have access to model") && strings.Contains(msg, "project"):
		return "This OpenAI project cannot use the selected model. Choose another model or check Project > Limits > Model usage."
	case response.Error.Code == "model_not_found":
		return "The OpenAI model is unavailable or inaccessible. Choose another model or check project access."
	case strings.Contains(msg, "missing scopes") && strings.Contains(msg, "model.request"):
		return "OpenAI model request permission is missing. Check the API key and project role."
	}
	return fallback
}

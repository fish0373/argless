package provider

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/fish0373/argless/internal/shell"
)

type CodexModel struct {
	Model       string
	DisplayName string
	Hidden      bool
}

// Use the signed-in CLI's model catalog without starting an inference turn.
func ListCodexModels(path string) ([]CodexModel, error) {
	dir, err := os.MkdirTemp("", "argless-models-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := codexCommand(ctx, path, dir, "app-server", "-c", "forced_login_method=chatgpt", "-c", "model_provider=openai", "--disable", "plugins", "--disable", "hooks", "--disable", "apps")
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	defer in.Close()
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	defer func() { in.Close(); cancel(); cmd.Wait() }()
	enc, dec := json.NewEncoder(in), json.NewDecoder(out)
	call := func(id int, method string, params any) (json.RawMessage, error) {
		if err := enc.Encode(map[string]any{"id": id, "method": method, "params": params}); err != nil {
			return nil, err
		}
		for {
			var reply struct {
				ID     json.RawMessage
				Result json.RawMessage
			}
			if err := dec.Decode(&reply); err != nil {
				return nil, err
			}
			var got int
			if json.Unmarshal(reply.ID, &got) != nil || got != id {
				continue
			}
			if len(reply.Result) == 0 {
				return nil, errors.New("Codex rejected " + method)
			}
			return reply.Result, nil
		}
	}
	if _, err = call(1, "initialize", map[string]any{"clientInfo": map[string]string{"name": "argless", "version": "1"}}); err != nil {
		return nil, err
	}
	if err = enc.Encode(map[string]string{"method": "initialized"}); err != nil {
		return nil, err
	}
	var models []CodexModel
	seen := map[string]bool{}
	params := map[string]any{"includeHidden": false}
	for id := 2; id < 102; id++ {
		raw, err := call(id, "model/list", params)
		if err != nil {
			return nil, err
		}
		var page struct {
			Data       []CodexModel
			NextCursor string
		}
		if err = json.Unmarshal(raw, &page); err != nil {
			return nil, err
		}
		for _, m := range page.Data {
			if m.Hidden || m.Model == "" || seen[m.Model] || shell.ControlChars.MatchString(m.Model+m.DisplayName) || strings.HasPrefix(m.Model, "-") {
				continue
			}
			seen[m.Model] = true
			models = append(models, m)
		}
		if page.NextCursor == "" {
			return models, nil
		}
		if params["cursor"] == page.NextCursor {
			break
		}
		params["cursor"] = page.NextCursor
	}
	return nil, errors.New("invalid Codex model pagination")
}

// Resolve legacy display names only when the catalog has a unique match.
func ResolveCodexModel(value string, models []CodexModel) string {
	key := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), "-")) }
	target := key(value)
	match := ""
	for _, m := range models {
		if m.Model == value {
			return value
		}
		if target == key(m.Model) || target == key(m.DisplayName) {
			if match != "" && match != m.Model {
				return value
			}
			match = m.Model
		}
	}
	if match != "" {
		return match
	}
	return value
}

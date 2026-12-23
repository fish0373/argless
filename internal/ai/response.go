package ai

import (
	"encoding/json"
	"io"
	"strings"
)

// Unwrap only a complete Markdown block containing a JSON object. Never
// turn a fenced shell command into executable text.
func jsonObjectText(text string) string {
	raw := strings.TrimSpace(text)
	first, body, ok := strings.Cut(raw, "\n")
	if !ok {
		return raw
	}
	switch strings.ToLower(strings.TrimSpace(first)) {
	case "```", "```json":
	default:
		return raw
	}
	end := strings.LastIndexByte(body, '\n')
	if end < 0 || strings.TrimSpace(body[end+1:]) != "```" {
		return raw
	}
	object := strings.TrimSpace(body[:end])
	if !strings.HasPrefix(object, "{") {
		return raw
	}
	return object
}

// Read the top-level keys explicitly. Unmarshalling directly into a struct
// would silently accept duplicate fields and case-insensitive aliases.
func responseFields(raw string) map[string]json.RawMessage {
	dec := json.NewDecoder(strings.NewReader(raw))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		return nil
	}
	fields := make(map[string]json.RawMessage)
	for dec.More() {
		token, err := dec.Token()
		key, ok := token.(string)
		if err != nil || !ok || fields[key] != nil {
			return nil
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil
		}
		fields[key] = value
	}
	if _, err := dec.Token(); err != nil || dec.Decode(new(any)) != io.EOF {
		return nil
	}
	return fields
}

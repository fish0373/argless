package ai

import "testing"

func TestInvalidRegeneration(t *testing.T) {
	for _, raw := range []string{
		"UNSURE", "raw text", `{"type":"clarification","question":"Which name?"}`,
		`{"type":"diagnostic","command":"ls"}`,
		`{"type":"unresolved","reason":"Missing name","command":"ls"}`,
		`{"type":"command","command":"ls\necho bad"}`,
		`{"type":"command","command":"failed"}`,
		`{"type":"command","command":"ls"} {}`,
		`{"type":"command","command":"ls","command":"pwd"}`,
		`{"type":"command","command":"ls","Command":"pwd"}`,
		`{"type":"command","command":"ls","c\u006fmmand":"pwd"}`,
		`{"type":"command","type":"command","command":"ls"}`,
		`{"type":"command","command":"ls","reason":"a","reason":"b"}`,
		`{"type":"command","command":"ls","reason":null}`,
		"```json\n" + `{"type":"command","command":"ls","command":"pwd"}` + "\n```",
		`{"type":"unresolved","reason":"\u001b[2J"}`,
	} {
		if _, err := parseRegeneration(raw, []Failure{{Command: "failed"}}); err == nil {
			t.Error(raw)
		}
	}
}

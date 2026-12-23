package ai

import "testing"

func TestFencedObjects(t *testing.T) {
	for _, open := range []string{"```json\n", "```\n", "  ```JSON\r\n"} {
		wrap := func(body string) string { return open + body + "\r\n```\n" }
		got, err := parseSuggestion(wrap(`{"command":"ls","readOnly":true,"explanation":"Lists files."}`), true)
		if err != nil || !got.ReadOnly || got.Command != "ls" || got.Explanation != "Lists files." {
			t.Fatal(got, err)
		}
		fixed, err := parseRegeneration(wrap(`{"type":"command","command":"ls"}`), nil)
		if err != nil || fixed.Command != "ls" {
			t.Fatal(fixed, err)
		}
		for _, bad := range []string{"ls", `{"command":"ls","command":"pwd"}`, `{"command":"ls"} {}`, `{"command":"ls\npwd"}`} {
			if _, err := parseSuggestion(wrap(bad), false); err == nil {
				t.Fatal(bad)
			}
		}
		if _, err := parseRegeneration(wrap(`{"type":"command","command":"ls","other":1}`), nil); err == nil {
			t.Fatal("accepted unknown field")
		}
	}
}

func TestRejectPartialFences(t *testing.T) {
	body := "```json\n{\"command\":\"ls\"}\n```"
	for _, raw := range []string{"intro\n" + body, body + "\nextra", body + "\n" + body, body[:len(body)-3], "```sh\n{\"command\":\"ls\"}\n```"} {
		if _, err := parseSuggestion(raw, false); err == nil {
			t.Fatal(raw)
		}
	}
}

package settings

import "testing"

func TestLegacyExecutionModes(t *testing.T) {
	for old, want := range map[string]string{"": AskAll, "ask": AskAll, "print": PrintOnly} {
		if got, err := ExecutionMode(old); err != nil || got != want {
			t.Fatal(old, got, err)
		}
	}
}

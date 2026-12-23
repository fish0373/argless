package plugin

import (
	"path/filepath"
	"testing"

	"github.com/fish0373/argless/internal/testutil"
)

func TestHelp(t *testing.T) {
	dir := testutil.Setup(t)
	for _, tc := range []struct {
		plugin, want string
		fail         bool
	}{
		{"", "Usage: testcli", false},
		{`usage: custom`, "custom", false},
		{`helpArgs: [help, run]
usage: |-
  custom`, "custom\n\nRun docs", false},
		{`helpArgs: [missing]
usage: fallback`, "fallback", false},
		{`helpArgs: [missing]`, "", true},
		{`helpArgs: -h`, "", true},
		{`{}`, "", true},
	} {
		if tc.plugin != "" {
			testutil.Write(t, filepath.Join(dir, ".argless/plugins/testcli.yaml"), tc.plugin)
		}
		got, err := Help(filepath.Join(dir, "testcli"), "testcli")
		if got != tc.want || (err != nil) != tc.fail {
			t.Errorf("%s got %q %v", tc.plugin, got, err)
		}
	}
}

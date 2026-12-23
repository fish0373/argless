package cli

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/testutil"
)

func TestDebugOutput(t *testing.T) {
	dir := testutil.Setup(t)
	t.Setenv("ARGLESS_BASE_URL", "https://example.invalid/private-url")
	t.Setenv("ARGLESS_API_KEY", "private-key")
	testutil.MockVerification(t, func(*http.Request) {}, 200, `{"choices":[{"message":{"content":"testcli run"}}]}`)
	for _, tc := range []struct{ enabled, requests, prompt bool }{{false, false, false}, {false, true, true}, {true, false, false}, {true, false, true}, {true, true, false}, {true, true, true}} {
		testutil.Write(t, filepath.Join(dir, ".argless/config.yaml"), fmt.Sprintf(`{"debug":{"enabled":%t,"requests":%t,"prompt":%t}}`, tc.enabled, tc.requests, tc.prompt))
		stderr, err := os.CreateTemp(dir, "logs")
		if err != nil {
			t.Fatal(err)
		}
		original := os.Stderr
		os.Stderr = stderr
		err = Run([]string{"--print", "testcli", "private-key user-request --password test-log-value"})
		os.Stderr = original
		if err != nil {
			t.Fatal(err)
		}
		if _, err := stderr.Seek(0, 0); err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(stderr)
		stderr.Close()
		if err != nil {
			t.Fatal(err)
		}
		log := string(data)
		if !tc.enabled && log != "" {
			t.Fatal("unexpected debug output")
		}
		for _, s := range []string{"private-key", "private-url", "Authorization", "test-log-value"} {
			if strings.Contains(log, s) {
				t.Fatal("sensitive output")
			}
		}
		if strings.Contains(log, "execution=print-only") != tc.enabled {
			t.Fatal("incorrect execution log")
		}
		for _, s := range []string{"test-model", "provider=custom", "http_status=200"} {
			if strings.Contains(log, s) != (tc.enabled && tc.requests) {
				t.Fatal("incorrect diagnostics", s)
			}
		}
		for _, s := range []string{"prompt[0] system", "Usage: testcli", "user-request", "[REDACTED]"} {
			if strings.Contains(log, s) != (tc.enabled && tc.prompt) {
				t.Fatal("incorrect prompt logging", s)
			}
		}
	}
}

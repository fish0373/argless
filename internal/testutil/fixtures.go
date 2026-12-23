package testutil

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/menu"
)

func Setup(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("OPENAI_API_KEY", "mock")
	t.Setenv("GOOGLE_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("ARGLESS_API_KEY", "")
	t.Setenv("ARGLESS_MODEL", "test-model")
	if err := os.MkdirAll(filepath.Join(dir, ".argless/plugins"), 0700); err != nil {
		t.Fatal(err)
	}
	Write(t, filepath.Join(dir, "testcli"), `#!/bin/sh
[ -z "$OPENAI_API_KEY" ] || exit 1
case "$*" in
-h) echo 'Usage: testcli' >&2; exit 1;;
"help run") echo "Run docs";;
run) touch "$HOME/ran";;
*) exit 1;;
esac`)
	return dir
}

func Write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0700); err != nil {
		t.Fatal(err)
	}
}

func Picker(t *testing.T, choices ...int) menu.Picker {
	t.Helper()
	return func(title string, options []string, initial int) (int, error) {
		if initial < 0 || initial >= len(options) {
			t.Fatal("invalid cursor", title, initial)
		}
		if initial != 0 && title != "Argless" && title != "Debug" && title != "Provider & Model" {
			t.Fatal("expected first option", title, initial)
		}
		if strings.Contains(strings.Join(options, " "), "private-key") {
			t.Fatal("key exposed")
		}
		if len(choices) == 0 && title == "Config" {
			return 0, menu.ErrCancelled
		}
		if len(choices) == 0 {
			t.Fatal("unexpected menu", title)
		}
		i := choices[0]
		choices = choices[1:]
		if i < 0 {
			return 0, menu.ErrCancelled
		}
		return i, nil
	}
}

type MockTransport func(*http.Request) (*http.Response, error)

func (f MockTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func MockVerification(t *testing.T, check func(*http.Request), status int, body string) {
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = MockTransport(func(r *http.Request) (*http.Response, error) {
		check(r)
		if r.Method == http.MethodGet {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"model-1"},{"id":"model-2"},{"id":"model-3"}]}`))}, nil
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
}

func FakeCodex(t *testing.T) string {
	t.Helper()
	dir := Setup(t)
	t.Setenv("CODEX_HOME", dir)
	t.Setenv("ARGLESS_BASE_URL", "https://example.invalid/api")
	t.Setenv("CODEX_API_KEY", "api-secret")
	t.Setenv("ARGLESS_API_KEY", "api-secret")
	t.Setenv("OPENAI_BASE_URL", "https://example.invalid")
	MockVerification(t, func(*http.Request) { t.Fatal("unexpected HTTP fallback") }, 500, "")
	Write(t, filepath.Join(dir, "codex"), `#!/bin/sh
set -eu
[ -z "${OPENAI_API_KEY-}${CODEX_API_KEY-}${ARGLESS_API_KEY-}${ARGLESS_BASE_URL-}${ARGLESS_MODEL-}${OPENAI_BASE_URL-}" ]
if [ "$1" = login ]; then
  [ "$2" = status ]
  echo "Logged in using ChatGPT" >&2
  exit 0
fi
if [ "$1" = app-server ]; then
 read -r init
 echo '{"id":1,"result":{}}'
 read -r ready
 read -r list
 echo '{"method":"notification"}'
 echo '{"id":2,"result":{"data":[{"model":"sample-luna","displayName":"Sample-Luna"},{"model":"secret","hidden":true}],"nextCursor":"next"}}'
 read -r list
 echo '{"id":3,"result":{"data":[{"model":"other"},{"model":"sample-luna"}]}}'
 exit 0
fi
[ "$1" = exec ]
echo "$*" > "$HOME/args"
pwd > "$HOME/cwd"
cat > "$HOME/input"
while [ "$1" != --output-last-message ]; do shift; done
echo "stdout should be ignored"
cat "$HOME/result" > "$2"`)
	return dir
}

package cli

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/fish0373/argless/internal/testutil"
)

func TestUnknownOptionStopsBeforeAI(t *testing.T) {
	testutil.Setup(t)
	testutil.MockVerification(t, func(*http.Request) { t.Fatal("unexpected AI request") }, 200, "")
	for _, args := range [][]string{{"--pritn", "testcli"}, {"ask", "--pritn", "inspect"}, {"--print", "--bad"}, {"--print=false", "task"}} {
		if err := Run(args); err == nil || !strings.Contains(err.Error(), "unknown option") {
			t.Fatal(args, err)
		}
	}
}

func TestOptionBoundaries(t *testing.T) {
	for _, tc := range []struct {
		input, want          string
		printOnly, ask, help bool
	}{
		{"ask --print list files", "list files", true, true, false},
		{"--print ask list files", "list files", true, true, false},
		{"--print find -name *.log", "find -name *.log", true, false, false},
		{"kubectl get pods -A", "kubectl get pods -A", false, false, false},
		{"ask -- -n sample", "-n sample", false, true, false},
		{"ask ask again", "ask again", false, true, false},
		{"ask --print", "", true, true, false},
		{"ask -h", "", false, true, true},
		{"--help", "", false, false, true},
		{"", "", false, false, true},
	} {
		got, err := parseOptions(strings.Fields(tc.input))
		if err != nil || !slices.Equal(got.request, strings.Fields(tc.want)) || got.printOnly != tc.printOnly || got.ask != tc.ask || got.help != tc.help {
			t.Fatal(tc.input, got, err)
		}
	}
}

func TestVersionFlags(t *testing.T) {
	testutil.Setup(t)
	testutil.MockVerification(t, func(*http.Request) { t.Fatal("version contacted AI") }, 200, "")
	for _, flag := range []string{"-v", "--version"} {
		opts, err := parseOptions([]string{flag})
		if err != nil || !opts.version || opts.help {
			t.Fatal(opts, err)
		}
		if err := Run([]string{flag}); err != nil {
			t.Fatal(err)
		}
	}
}

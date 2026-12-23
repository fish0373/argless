package menu

import (
	"bufio"
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestMenu(t *testing.T) {
	models := []string{"alpha", "beta", "gamma", "delta"}
	for _, tc := range []struct {
		keys string
		want int
	}{
		{"\r", 0}, {"\x1b[B\r", 1}, {"\x1b[A\x1b[A\r", 3}, {"\x1b[B\x1b[B\x1b[A\r", 1}, {"\x1bOB\x1bOB\r", 2},
	} {
		var out bytes.Buffer
		got, err := Choose(bufio.NewReader(strings.NewReader(tc.keys)), &out, "Model", models, 0, 80, 4)
		if err != nil || got != tc.want || !strings.Contains(out.String(), "> "+models[tc.want]) {
			t.Fatal(tc, got, err)
		}
	}
	_, err := Choose(bufio.NewReader(strings.NewReader("\x03")), io.Discard, "Model", models, 0, 80, 20)
	if err != ErrInterrupted {
		t.Fatal("Ctrl+C should cancel")
	}
}

func TestCancelOption(t *testing.T) {
	for _, title := range []string{"Provider", "Model"} {
		var out bytes.Buffer
		_, err := Choose(bufio.NewReader(strings.NewReader("\x1b[A\r")), &out, title, []string{"first", "second"}, 0, 80, 24)
		if err != ErrCancelled || !strings.Contains(out.String(), "> Cancel") {
			t.Fatal(title, err, out.String())
		}
	}
}

func TestLivePreview(t *testing.T) {
	var out bytes.Buffer
	preview := func(i, width int) string { return []string{"blue sample", "green sample", "cancel sample"}[i] }
	got, err := choose(bufio.NewReader(strings.NewReader("\x1b[B\r")), &out, "Color", []string{"Blue", "Green"}, 0, 80, 24, Display{Preview: preview})
	if err != nil || got != 1 || !strings.Contains(out.String(), "blue sample") || !strings.Contains(out.String(), "green sample") {
		t.Fatal(got, err, out.String())
	}
}

func TestExitLabels(t *testing.T) {
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "")
	for _, label := range []string{"End", "Return"} {
		var out strings.Builder
		_, err := choose(bufio.NewReader(strings.NewReader("\x1b[A\r")), &out, "Config", []string{"Debug"}, 0, 80, 24, Display{ExitLabel: label})
		if err != ErrCancelled || !strings.Contains(out.String(), "\x1b[90m  "+label+"\x1b[0m") || !strings.Contains(out.String(), "\x1b[7m> "+label+"\x1b[0m") || strings.Contains(out.String(), "Cancel") {
			t.Fatal(out.String(), err)
		}
	}
}

func TestExitLabelWithoutColor(t *testing.T) {
	for _, tc := range []struct{ label, term, noColor string }{{"End", "xterm", "1"}, {"Return", "dumb", ""}, {"Cancel", "xterm", ""}} {
		t.Setenv("TERM", tc.term)
		t.Setenv("NO_COLOR", tc.noColor)
		var out strings.Builder
		_, err := choose(bufio.NewReader(strings.NewReader("\r")), &out, "Menu", []string{"Option"}, 0, 80, 24, Display{ExitLabel: tc.label})
		if err != nil || strings.Contains(out.String(), "\x1b[90m") {
			t.Fatal(out.String(), err)
		}
	}
}

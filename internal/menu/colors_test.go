package menu

import "testing"

func TestCommandPreview(t *testing.T) {
	const command = "printf '%s' hello | grep hello"
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	if got := CommandPreview(command, "", true); got != "\x1b[34m"+command+"\x1b[0m" {
		t.Fatalf("preview: %q", got)
	}
	if got := CommandPreview(command, "", false); got != command {
		t.Fatalf("redirected: %q", got)
	}
	t.Setenv("NO_COLOR", "1")
	if got := CommandPreview(command, "", true); got != command {
		t.Fatalf("NO_COLOR: %q", got)
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if got := CommandPreview(command, "", true); got != command {
		t.Fatalf("dumb terminal: %q", got)
	}
}

func TestColorSample(t *testing.T) {
	t.Setenv("TERM", "xterm")
	t.Setenv("NO_COLOR", "")
	if ColorSample(1, 7) != "\x1b[32mkubectl\x1b[0m" || ColorSample(len(colors), 80) != "" {
		t.Fatal("invalid preview")
	}
	if CommandPreview("ls", "green", true) != "\x1b[32mls\x1b[0m" || CommandPreview("ls", "none", true) != "ls" || CommandPreview("ls", "invalid", true) != "\x1b[34mls\x1b[0m" {
		t.Fatal("unexpected color")
	}
}

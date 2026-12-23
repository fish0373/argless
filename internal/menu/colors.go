package menu

import (
	"os"
	"strings"
)

const ColorTitle = "Command color"

var colors = []struct{ name, style string }{
	{"Blue", "\x1b[34m"},
	{"Green", "\x1b[32m"},
	{"Yellow", "\x1b[33m"},
	{"Magenta", "\x1b[35m"},
	{"Cyan", "\x1b[36m"},
	{"Red", "\x1b[31m"},
	{"White", "\x1b[37m"},
	{"None", ""},
}

func ColorName(value string) string { return colors[colorIndex(value)].name }

func ColorLabels() []string {
	labels := make([]string, len(colors))
	for i, c := range colors {
		labels[i] = c.name
	}
	return labels
}

func colorIndex(name string) int {
	for i, c := range colors {
		if strings.EqualFold(c.name, name) {
			return i
		}
	}
	return 0
}

func ColorSample(selected, width int) string {
	if selected >= len(colors) {
		return ""
	}
	const sample = "kubectl get pods -A"
	return CommandPreview(sample[:min(width, len(sample))], colors[selected].name, true)
}

func colorEnabled() bool {
	return os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
}

func CommandPreview(command, color string, tty bool) string {
	if !tty || !colorEnabled() {
		return command
	}
	style := colors[colorIndex(color)].style
	if style == "" {
		return command
	}
	return style + command + "\x1b[0m"
}

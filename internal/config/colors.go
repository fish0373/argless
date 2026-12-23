package config

import (
	"github.com/fish0373/argless/internal/menu"
	"strings"
)

func configPicker(title string, options []string, selected int) (int, error) {
	display := menu.Display{ExitLabel: "Return"}
	switch title {
	case configTitle:
		display.ExitLabel = "End"
	case sections[providerSection]:
		display.Style = styleLogin
	case menu.ColorTitle:
		display.Preview = menu.ColorSample
	}
	return display.Select(title, options, selected)
}

func styleLogin(line string) string {
	for _, status := range []struct{ label, color string }{{"Logged", "green"}, {"Not logged in", "red"}} {
		if strings.HasSuffix(line, "Login Status: "+status.label) {
			styled := menu.CommandPreview(status.label, status.color, true)
			if styled != status.label {
				return strings.TrimSuffix(line, status.label) + "\x1b[27m" + styled
			}
		}
	}
	return line
}

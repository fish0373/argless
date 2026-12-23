package menu

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"golang.org/x/term"
)

var ErrCancelled = errors.New("menu cancelled")
var ErrInterrupted = errors.New("setup interrupted")

type Picker func(string, []string, int) (int, error)

func Select(title string, options []string, selected int) (int, error) {
	return Display{}.Select(title, options, selected)
}

// Preview renders one line within the supplied terminal width.
type Preview func(selected, width int) string

type Display struct {
	ExitLabel string
	Preview   Preview
	Style     func(string) string
}

func (d Display) Select(title string, options []string, selected int) (int, error) {
	fd := int(os.Stdin.Fd())
	state, err := term.MakeRaw(fd)
	if err != nil {
		return 0, err
	}
	defer term.Restore(fd, state)
	width, height, err := term.GetSize(int(os.Stderr.Fd()))
	if err != nil || width < 1 || height < 1 {
		width, height = 80, 24
	}
	return choose(bufio.NewReader(os.Stdin), os.Stderr, title, options, selected, width, height, d)
}

func Choose(in *bufio.Reader, out io.Writer, title string, options []string, selected, width, height int) (int, error) {
	return choose(in, out, title, options, selected, width, height, Display{})
}

func choose(in *bufio.Reader, out io.Writer, title string, options []string, selected, width, height int, d Display) (int, error) {
	extra := 0
	if d.Preview != nil && height >= 4 {
		extra = 1
	}
	if d.ExitLabel == "" {
		d.ExitLabel = "Cancel"
	}
	grayExit := (d.ExitLabel == "End" || d.ExitLabel == "Return") && colorEnabled()
	options = append(options, d.ExitLabel)
	rows := min(10, len(options), max(1, height-2-extra))
	clear := "\r\x1b[2K" + strings.Repeat("\x1b[A\r\x1b[2K", rows+extra)
	defer fmt.Fprint(out, clear)
	for {
		start := min(max(0, selected-rows/2), len(options)-rows)
		var view strings.Builder
		line := func(s string) {
			chars := []rune(s)
			s = string(chars[:min(len(chars), max(1, width-1))])
			if d.Style != nil {
				s = d.Style(s)
			}
			view.WriteString(s)
		}
		heading := title
		if len(options) > rows {
			heading += fmt.Sprintf(" %d/%d", selected+1, len(options))
		}
		line(heading + "  [Up/Down] Move  [Enter] Select")
		if extra != 0 {
			view.WriteString("\r\n")
			view.WriteString(d.Preview(selected, max(1, width-1)))
		}
		for i := start; i < start+rows; i++ {
			view.WriteString("\r\n")
			if i == selected {
				view.WriteString("\x1b[7m")
				line("> " + options[i])
				view.WriteString("\x1b[0m")
			} else if grayExit && i == len(options)-1 {
				view.WriteString("\x1b[90m")
				line("  " + options[i])
				view.WriteString("\x1b[0m")
			} else {
				line("  " + options[i])
			}
		}
		fmt.Fprint(out, view.String())
		for {
			key, err := in.ReadByte()
			if err != nil {
				return 0, err
			}
			switch key {
			case 3:
				return 0, ErrInterrupted
			case '\r', '\n':
				if selected == len(options)-1 {
					return 0, ErrCancelled
				}
				return selected, nil
			case 27:
				prefix, err := in.ReadByte()
				if err != nil {
					return 0, err
				}
				if prefix == 3 {
					return 0, ErrInterrupted
				}
				if prefix != '[' && prefix != 'O' {
					continue
				}
				arrow, err := in.ReadByte()
				if err != nil {
					return 0, err
				}
				switch arrow {
				case 3:
					return 0, ErrInterrupted
				case 'A':
					selected = (selected + len(options) - 1) % len(options)
				case 'B':
					selected = (selected + 1) % len(options)
				default:
					continue
				}
			default:
				continue
			}
			break
		}
		fmt.Fprint(out, clear)
	}
}

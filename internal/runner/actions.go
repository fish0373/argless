package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/fish0373/argless/internal/ai"
	"github.com/fish0373/argless/internal/menu"
	"github.com/fish0373/argless/internal/shell"
	"golang.org/x/term"
)

// Style only the preview. Execution, editing and copying use the original text.
func ShowCommand(command, color string) {
	fmt.Println(menu.CommandPreview(command, color, term.IsTerminal(int(os.Stdout.Fd()))))
}

type Modifier func(command string) (ai.Suggestion, error)

func ShowSuggestion(proposal ai.Suggestion, color string) {
	if proposal.Explanation != "" {
		fmt.Fprintln(os.Stderr, proposal.Explanation)
	}
	ShowCommand(proposal.Command, color)
}

// An empty result means the command was copied without running it.
func reviewCommand(command, color string, modify Modifier, pick menu.Picker) (string, error) {
	options := []string{"Execute", "Edit", "Edit with AI", "Copy"}
	for {
		choice, err := pick("Command", options, 0)
		if err != nil {
			return "", err
		}
		switch choice {
		case 0:
			return command, nil
		case 1:
			edited, err := editCommand(command)
			if errors.Is(err, menu.ErrInterrupted) {
				return "", err
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "Edit failed:", err)
			} else {
				command = edited
			}
			ShowCommand(command, color)
		case 2:
			revised, err := modify(command)
			if errors.Is(err, menu.ErrCancelled) {
				return "", err
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "Modification failed:", err)
				ShowCommand(command, color)
				continue
			}
			command = revised.Command
			ShowSuggestion(revised, color)
		case 3:
			if err := copyCommand(command); err != nil {
				fmt.Fprintln(os.Stderr, "Copy failed:", err)
				continue
			}
			fmt.Fprintln(os.Stderr, "Copied to clipboard.")
			return "", nil
		default:
			return "", menu.ErrCancelled
		}
	}
}

func editCommand(command string) (string, error) {
	dir, err := os.MkdirTemp("", "argless-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "command.sh")
	if err := os.WriteFile(path, []byte(command+"\n"), 0600); err != nil {
		return "", err
	}
	editor := strings.Fields(os.Getenv("VISUAL"))
	if len(editor) == 0 {
		editor = strings.Fields(os.Getenv("EDITOR"))
	}
	if len(editor) == 0 {
		editor = []string{"vi"}
	}
	cmd := exec.Command(editor[0], append(editor[1:], path)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Env = shell.ChildEnv()
	if err := runForeground(cmd); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	edited := strings.TrimSpace(string(data))
	if edited == "" || shell.ControlChars.MatchString(edited) {
		return "", errors.New("expected a single non-empty command line")
	}
	return edited, nil
}

func copyCommand(command string) error {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("pbcopy")
	} else {
		_, wlErr := exec.LookPath("wl-copy")
		_, xErr := exec.LookPath("xclip")
		_, selErr := exec.LookPath("xsel")
		switch {
		case os.Getenv("WAYLAND_DISPLAY") != "" && wlErr == nil:
			cmd = exec.Command("wl-copy")
		case xErr == nil:
			cmd = exec.Command("xclip", "-selection", "clipboard")
		case selErr == nil:
			cmd = exec.Command("xsel", "--clipboard", "--input")
		default:
			return errors.New("use wl-copy on Wayland or install xclip or xsel for X11")
		}
	}
	cmd.Env = shell.ChildEnv()
	cmd.Stdin = strings.NewReader(command)
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

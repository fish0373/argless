package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/fish0373/argless/internal/cli"
	"github.com/fish0373/argless/internal/menu"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		if errors.Is(err, menu.ErrCancelled) || errors.Is(err, menu.ErrInterrupted) {
			fmt.Fprintln(os.Stderr, "Cancelled.")
			os.Exit(130)
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() >= 0 {
			os.Exit(exit.ExitCode())
		}
		fmt.Fprintln(os.Stderr, "argless:", err)
		os.Exit(1)
	}
}

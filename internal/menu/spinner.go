package menu

import (
	"fmt"
	"io"
	"os"
	"time"

	"golang.org/x/term"
)

const spinnerFrames = "⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏"

// StartSpinner returns a stop function that waits for the final redraw.
func StartSpinner() func() {
	fd := int(os.Stderr.Fd())
	if os.Getenv("TERM") == "dumb" || !term.IsTerminal(fd) {
		return func() {}
	}
	width, _, err := term.GetSize(fd)
	if err == nil && width > 0 && width < 24 {
		return func() {}
	}
	return startSpinner(os.Stderr, 200*time.Millisecond, 90*time.Millisecond)
}

func startSpinner(out io.Writer, delay, interval time.Duration) func() {
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-stop:
			return
		case <-timer.C:
		}
		defer fmt.Fprint(out, "\r\x1b[2K")
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			for _, frame := range spinnerFrames {
				fmt.Fprintf(out, "\r%c Waiting for AI...", frame)
				select {
				case <-stop:
					return
				case <-ticker.C:
				}
			}
		}
	}()
	return func() { close(stop); <-done }
}

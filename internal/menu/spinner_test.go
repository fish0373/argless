package menu

import (
	"strings"
	"testing"
	"time"
)

func TestQuickResponseSkipsSpinner(t *testing.T) {
	var output strings.Builder
	stop := startSpinner(&output, time.Hour, time.Second)
	stop()
	if output.Len() != 0 {
		t.Fatalf("unexpected output %q", output.String())
	}
}

type spinnerOutput struct {
	strings.Builder
	animated chan struct{}
	frames   int
}

func (w *spinnerOutput) Write(p []byte) (int, error) {
	w.frames++
	if w.frames == 2 {
		close(w.animated)
	}
	return w.Builder.Write(p)
}

func TestSpinnerAnimatesAndClears(t *testing.T) {
	output := &spinnerOutput{animated: make(chan struct{})}
	stop := startSpinner(output, 0, time.Millisecond)
	select {
	case <-output.animated:
	case <-time.After(3 * time.Second):
		stop()
		t.Fatal("spinner did not advance")
	}
	stop()
	got := output.String()
	if !strings.HasPrefix(got, "\r⠋ Waiting for AI...\r⠙ Waiting for AI...") || !strings.HasSuffix(got, "\r\x1b[2K") {
		t.Fatalf("unexpected spinner %q", got)
	}
}

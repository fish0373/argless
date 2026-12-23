package shell

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

// Keep draining noisy help commands without accumulating unbounded output.
type preview struct{ buf bytes.Buffer }

func (b *preview) Write(data []byte) (int, error) {
	n := len(data)
	b.buf.Write(data[:min(n, 512*1024-b.buf.Len())])
	return n, nil
}

func Capture(file string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, file, args...)
	cmd.WaitDelay = 250 * time.Millisecond
	cmd.Env = append(ChildEnv(), "PAGER=cat", "MANPAGER=cat", "NO_COLOR=1")
	var out, diagnostics preview
	cmd.Stdout, cmd.Stderr = &out, &diagnostics
	err := cmd.Run()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	text := strings.TrimSpace(out.buf.String())
	if text == "" {
		text = strings.TrimSpace(diagnostics.buf.String())
	}
	return text, err
}

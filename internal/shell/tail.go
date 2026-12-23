package shell

// Stream stderr to the terminal while keeping only the most recent diagnostics.
type ErrorTail []byte

func (tail *ErrorTail) Write(p []byte) (int, error) {
	const limit = 8192
	n := len(p)
	if n >= limit {
		*tail = append((*tail)[:0], p[n-limit:]...)
	} else {
		*tail = append((*tail)[max(0, len(*tail)+n-limit):], p...)
	}
	return n, nil
}

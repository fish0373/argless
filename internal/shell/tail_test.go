package shell

import (
	"strings"
	"testing"
)

func TestErrorTail(t *testing.T) {
	var tail ErrorTail
	tail.Write([]byte(strings.Repeat("a", 9000)))
	tail.Write([]byte("last"))
	if len(tail) != 8192 || !strings.HasSuffix(string(tail), "last") {
		t.Fatal("missing tail")
	}
}

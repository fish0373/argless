package settings

import "fmt"

const (
	AskAll          = "ask_all"
	ExecuteReadOnly = "execute_read_only"
	ExecuteAll      = "execute_all"
	PrintOnly       = "print_only"
)

func ExecutionMode(value string) (string, error) {
	switch value {
	case "", "ask", AskAll:
		return AskAll, nil
	case "print", PrintOnly:
		return PrintOnly, nil
	case ExecuteReadOnly, ExecuteAll:
		return value, nil
	default:
		return "", fmt.Errorf("unknown execution mode %q; use argless config", value)
	}
}

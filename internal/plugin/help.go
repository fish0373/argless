package plugin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/fish0373/argless/internal/settings"
	"github.com/fish0373/argless/internal/shell"
)

var unknown = regexp.MustCompile(`(?i)^(?:.*?: )?(unknown|illegal|invalid|unrecognized|unsupported) (option|flag|argument)`)
var usageLine = regexp.MustCompile(`(?i)usage:|options:|用法`)

func Help(file, tool string) (string, error) {
	path := "plugins/" + tool + ".yaml"
	var p settings.Plugin
	found, err := settings.Read(path, &p)
	if err != nil {
		return "", err
	}
	attempts := [][]string{{"--help"}, {"-help"}, {"-h"}, {"-H"}}
	if found {
		p.Usage = strings.TrimSpace(p.Usage)
		if p.HelpArgs == nil && p.Usage != "" {
			return p.Usage, nil
		}
		if len(p.HelpArgs) == 0 {
			return "", fmt.Errorf("%s requires usage or helpArgs", path)
		}
		for _, arg := range p.HelpArgs {
			if strings.TrimSpace(arg) == "" || strings.ContainsRune(arg, 0) {
				return "", fmt.Errorf("invalid helpArgs in %s", path)
			}
		}
		attempts = [][]string{p.HelpArgs}
	}
	for _, args := range attempts {
		text, err := shell.Capture(file, args...)
		if errors.Is(err, context.DeadlineExceeded) {
			break
		}
		if text != "" && !unknown.MatchString(text) && (err == nil || usageLine.MatchString(text)) {
			if p.Usage != "" {
				return p.Usage + "\n\n" + text, nil
			}
			return text, nil
		}
	}
	if found {
		if p.Usage == "" {
			return "", fmt.Errorf("could not retrieve help using helpArgs in %s", path)
		}
		fmt.Fprintln(os.Stderr, "Could not retrieve help. Using only the usage text from", path)
		return p.Usage, nil
	}
	text, err := shell.Capture("/usr/bin/man", tool)
	if err != nil {
		return "", nil
	}
	return regexp.MustCompile(".\x08").ReplaceAllString(text, ""), nil
}

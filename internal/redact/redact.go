// Package redact masks common secrets in outbound text and debug logs.
// It is intentionally independent of local command execution.
package redact

import (
	"os"
	"regexp"
	"sort"
	"strings"
)

const Marker = "[REDACTED]"

const value = `(?:"(?:\\.|[^"\\])*"|'[^']*'|[^\s"',;&}]+)`

var (
	privateKey = regexp.MustCompile(`(?s)-----BEGIN (?:[A-Z0-9 ]+ )?PRIVATE KEY-----.*?(?:-----END (?:[A-Z0-9 ]+ )?PRIVATE KEY-----|$)`)
	header     = regexp.MustCompile(`(?i)(\b(?:authorization|proxy-authorization|cookie|set-cookie)\b["']?[ \t]*[:=][ \t]*)[^\r\n]+`)
	bearer     = regexp.MustCompile(`(?i)(\bbearer[ \t]+)[a-z0-9._~+/=-]+`)
	userinfo   = regexp.MustCompile(`(?i)([a-z][a-z0-9+.\-]*://)[^/\s@"']+@`)
	assignment = regexp.MustCompile(`(?i)(\b(?:[a-z0-9]+[-_])*(?:password|passwd|pwd|secret|token|api[-_]?key|access[-_]?key(?:[-_]?id)?|private[-_]?key|client[-_]?secret|session[-_]?id|signature)\b["']?[ \t]*[:=][ \t]*)` + value)
	flag       = regexp.MustCompile(`(?i)(--(?:[a-z0-9]+-)*(?:password|passwd|secret|token|api-key|access-key|client-secret|user)(?:[ \t]+|=))` + value)
	token      = regexp.MustCompile(`\b(?:sk-[a-zA-Z0-9_-]{16,}|gh[pousr]_[a-zA-Z0-9_]{16,}|github_pat_[a-zA-Z0-9_]{16,}|AIza[a-zA-Z0-9_-]{30,}|(?:AKIA|ASIA)[A-Z0-9]{16}|eyJ[a-zA-Z0-9_-]+\.[a-zA-Z0-9_-]+\.[a-zA-Z0-9_-]+)`)
)

// Text also protects known credentials when they occur outside labeled fields.
func Text(text, key string) string {
	if text == "" {
		return ""
	}
	keys := []string{key}
	for _, name := range []string{"ARGLESS_API_KEY", "OPENAI_API_KEY", "GOOGLE_API_KEY", "GEMINI_API_KEY", "ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN", "CODEX_API_KEY"} {
		if v := strings.TrimSpace(os.Getenv(name)); v != "" {
			keys = append(keys, v)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	for _, v := range keys {
		if v != "" {
			text = strings.ReplaceAll(text, v, Marker)
		}
	}
	text = privateKey.ReplaceAllString(text, Marker)
	text = header.ReplaceAllString(text, "${1}"+Marker)
	text = bearer.ReplaceAllString(text, "${1}"+Marker)
	text = userinfo.ReplaceAllString(text, "${1}"+Marker+"@")
	text = assignment.ReplaceAllString(text, "${1}"+Marker)
	text = flag.ReplaceAllString(text, "${1}"+Marker)
	return token.ReplaceAllString(text, Marker)
}

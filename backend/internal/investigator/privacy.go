package investigator

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var sensitivePatterns = []struct {
	pattern     *regexp.Regexp
	replacement string
}{
	{regexp.MustCompile(`(?is)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$)`), "[REDIGIDO]"},
	{regexp.MustCompile(`(?i)(\b(?:bearer|basic)\s+)[A-Za-z0-9._~+/=-]+`), "${1}[REDIGIDO]"},
	{regexp.MustCompile(`(?i)(\b(?:authorization|password|passwd|pwd|token|secret|api[-_ ]?key|access[-_ ]?key|client[-_ ]?secret)\b["']?\s*[:=]\s*)(?:"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|[^\s,;&}]+)`), "${1}[REDIGIDO]"},
	{regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://)[^/\s@]+@`), "${1}[REDIGIDO]@"},
	{regexp.MustCompile(`\beyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\b`), "[REDIGIDO]"},
	{regexp.MustCompile(`\b(?:(?:AKIA|ASIA)[A-Z0-9]{16}|(?:gh[pousr]_|github_pat_|sk-|xox[baprs]-)[A-Za-z0-9_-]{8,})\b`), "[REDIGIDO]"},
	{regexp.MustCompile(`[A-Za-z0-9+/=]{64,}`), "[REDIGIDO]"},
}

func Redact(value string, limit int) string {
	value = strings.ToValidUTF8(value, "�")
	for _, rule := range sensitivePatterns {
		value = rule.pattern.ReplaceAllString(value, rule.replacement)
	}
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
	if len(value) <= limit {
		return value
	}
	end := limit
	for end > 0 && !utf8.RuneStart(value[end]) {
		end--
	}
	return value[:end]
}

func (p Privacy) Decision() string {
	if p.LocalOnly {
		return "blocked_local_only"
	}
	if !p.AllowExternal {
		return "blocked_external_disabled"
	}
	return "eligible_at_preparation"
}

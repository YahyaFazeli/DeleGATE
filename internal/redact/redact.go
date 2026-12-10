// Package redact implements pre-persistence secret scrubbing and pre-review diff scanning.
// Secrets, fragments, and hashes are stripped prior to writing events, logs, errors, or profiles.
package redact

import (
	"maps"
	"regexp"
	"strings"
)

const Placeholder = "[REDACTED:POLICY_ENV]"

var (
	secretPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`),
		regexp.MustCompile(`(?i)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
		regexp.MustCompile(`(?i)-----END [A-Z0-9 ]*PRIVATE KEY-----`),
		regexp.MustCompile(`(?i)Authorization:\s*Bearer\s+[A-Za-z0-9._\-+/=]{8,}`),
		regexp.MustCompile(`(?i)x-api-key:\s*[^\s"'\n]{8,}`),
		regexp.MustCompile(`(?i)Bearer\s+[A-Za-z0-9._\-+/=]{16,}`),
		regexp.MustCompile(`\beyJ[A-Za-z0-9\-_]{10,}\.[A-Za-z0-9\-_]{10,}\.[A-Za-z0-9\-_]{10,}\b`),
		regexp.MustCompile(`https?://[^/\s:@]+:[^/\s@]+@`),
		regexp.MustCompile(`\bsk-[A-Za-z0-9\-_]{12,}\b`),
		regexp.MustCompile(`\bgh[pou]_[A-Za-z0-9_]{12,}\b`),
		regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{12,}\b`),
		regexp.MustCompile(`\bAIza[0-9A-Za-z\-_]{16,}\b`),
		regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
		regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9\-]{10,}\b`),
	}
	envAssignRe = regexp.MustCompile(`(?i)\b([A-Z0-9_]*(?:KEY|TOKEN|SECRET|PASSWORD|PASS|CREDENTIAL)[A-Z0-9_]*)=("[^"\n]+"|'[^'\n]+'|[^\s"'` + "`" + `]+)`)
)

// Scrubber scrubs known literal values and regex secret signatures before disk writes.
type Scrubber struct {
	literals []string
}

// NewScrubber creates a Scrubber seeded with any registered secret literals (e.g., canary tokens).
func NewScrubber(extraLiterals ...string) *Scrubber {
	var clean []string
	for _, s := range extraLiterals {
		if len(strings.TrimSpace(s)) >= 6 {
			clean = append(clean, s)
		}
	}
	return &Scrubber{literals: clean}
}

// String replaces secret occurrences inside s with Placeholder.
func (sc *Scrubber) String(s string) string {
	if s == "" {
		return s
	}
	out := s
	if sc != nil {
		for _, lit := range sc.literals {
			out = strings.ReplaceAll(out, lit, Placeholder)
		}
	}
	for _, re := range secretPatterns {
		out = re.ReplaceAllString(out, Placeholder)
	}
	out = envAssignRe.ReplaceAllString(out, "$1="+Placeholder)
	return out
}

// Map recursively scrubs string values and sensitive map keys in a shallow/nested JSON-like map.
func (sc *Scrubber) Map(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	maps.Copy(out, in)
	for k, v := range out {
		if isSensitiveKeyName(k) {
			out[k] = Placeholder
			continue
		}
		out[k] = sc.value(v)
	}
	return out
}

func (sc *Scrubber) value(v any) any {
	switch tv := v.(type) {
	case string:
		return sc.String(tv)
	case map[string]any:
		return sc.Map(tv)
	case []any:
		res := make([]any, len(tv))
		for i, item := range tv {
			res[i] = sc.value(item)
		}
		return res
	case []string:
		res := make([]string, len(tv))
		for i, item := range tv {
			res[i] = sc.String(item)
		}
		return res
	default:
		return v
	}
}

func isSensitiveKeyName(k string) bool {
	up := strings.ToUpper(k)
	for _, marker := range []string{"API_KEY", "SECRET", "TOKEN", "PASSWORD", "PRIVATE_KEY", "AUTHORIZATION"} {
		if strings.Contains(up, marker) {
			return true
		}
	}
	return false
}

// ContainsSecret reports whether raw text matches any known secret pattern or registered literal.
func (sc *Scrubber) ContainsSecret(s string) bool {
	if s == "" {
		return false
	}
	if sc != nil {
		for _, lit := range sc.literals {
			if strings.Contains(s, lit) {
				return true
			}
		}
	}
	for _, re := range secretPatterns {
		if re.MatchString(s) {
			return true
		}
	}
	return envAssignRe.MatchString(s)
}

// ScanDiffForSecrets returns "clean" if diffText contains no secret patterns, else "flagged_blocked".
func (sc *Scrubber) ScanDiffForSecrets(diffText string) string {
	for _, line := range strings.Split(diffText, "\n") {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			if sc.ContainsSecret(strings.TrimPrefix(line, "+")) {
				return "flagged_blocked"
			}
		}
	}
	return "clean"
}

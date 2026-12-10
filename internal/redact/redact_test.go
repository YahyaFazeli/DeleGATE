package redact_test

import (
	"strings"
	"testing"

	"delegate/internal/redact"
)

func TestScrubberAndDiffScanner(t *testing.T) {
	canary := "syn_canary_token_987654321"
	sc := redact.NewScrubber(canary)

	samples := []string{
		"header Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.syntheticpayload.sig",
		"OPENAI_API_KEY=sk-synthetickey1234567890",
		"github ghp_synthetic1234567890abcdef",
		"literal " + canary + " leaked",
		"MY_CUSTOM_SECRET=verysecretvalue",
		"-----BEGIN PRIVATE KEY-----\nSYNTHETIC\n-----END PRIVATE KEY-----",
	}

	for _, s := range samples {
		redacted := sc.String(s)
		if !strings.Contains(redacted, redact.Placeholder) {
			t.Fatalf("expected redaction on %q, got %q", s, redacted)
		}
		if strings.Contains(redacted, canary) || strings.Contains(redacted, "synthetickey") || strings.Contains(redacted, "verysecretvalue") {
			t.Fatalf("secret fragment remained after redaction: %q", redacted)
		}
	}

	nested := sc.Map(map[string]any{
		"safe":    "hello",
		"API_KEY": "should-hide",
		"nested":  map[string]any{"line": "tok=" + canary},
	})
	if nested["API_KEY"] != redact.Placeholder {
		t.Fatalf("expected sensitive key value redacted")
	}
	inner := nested["nested"].(map[string]any)
	if strings.Contains(inner["line"].(string), canary) {
		t.Fatalf("expected canary redacted in nested map")
	}

	dirtyDiff := "+++ b/foo.go\n+const key = \"sk-abcdefghijklmnop\"\n"
	if got := sc.ScanDiffForSecrets(dirtyDiff); got != "flagged_blocked" {
		t.Fatalf("expected flagged_blocked, got %q", got)
	}
	cleanDiff := "+++ b/foo.go\n+func Add(a, b int) int { return a + b }\n"
	if got := sc.ScanDiffForSecrets(cleanDiff); got != "clean" {
		t.Fatalf("expected clean, got %q", got)
	}
}

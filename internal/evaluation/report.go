package evaluation

import (
	"fmt"
	"strings"

	"delegate/internal/contracts"
)

// FormatBenchmarkMarkdown produces a concise, non-misleading comparative report separating
// operational eligibility from task quality metrics and stating scope & limitations explicitly.
func FormatBenchmarkMarkdown(rep contracts.BenchmarkRunReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# DeleGATE Benchmark Report — `%s`\n\n", rep.EvalRunID)
	fmt.Fprintf(&b, "- **Suite:** `%s` (`%s`, digest `%s`)\n", rep.SuiteID, rep.SuiteVersion, rep.SuiteDigest)
	fmt.Fprintf(&b, "- **Comparison Mode:** `%s` (native vs controlled runs are never combined)\n", rep.ComparisonMode)
	fmt.Fprintf(&b, "- **Repeats / Task:** `%d` · **Sealed Sandbox Verified:** `%v` · **Live API Mode:** `%v`\n", rep.RepeatsPerTask, rep.SealedSandboxVerified, rep.LiveAPIMode)
	fmt.Fprintf(&b, "- **Notice:** %s\n\n", rep.UniversalRankingNotice)

	b.WriteString("## Operational Eligibility (Separate from Quality)\n\n")
	b.WriteString("| Fingerprint | Agent | Model | Effort | Sandbox | Unattended Eligible | Verified Tiers | Note |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|\n")
	for _, el := range rep.OperationalEligibility {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` | `%s` | `%v` | `%v` | %s |\n",
			shortFP(el.FingerprintID), el.AgentID, el.Model, el.Effort, el.SandboxProvider, el.UnattendedEligible, el.VerifiedUnattendedTiers, el.StatusNote)
	}

	b.WriteString("\n## Task-Quality & Operational Performance Metrics (All Outcomes Retained)\n\n")
	b.WriteString("| Fingerprint | Model | Trials | Passed | Failed | Partial | TimedOut | Blocked | Pass Rate | Wilson 95% CI | Clustered SE | pass^k | Latency P50 / P90 (ms) | Cost / Verified |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|---|---|---|---|---|---|\n")
	for _, m := range rep.CandidateMetrics {
		pkStr := "-"
		if m.PassPowK != nil {
			pkStr = fmt.Sprintf("%.3f (k=%d)", m.PassPowK.Rate, m.PassPowK.K)
		}
		costStr := "unknown"
		if m.CostPerVerifiedSuccessUSD.Known {
			costStr = fmt.Sprintf("$%.4f", m.CostPerVerifiedSuccessUSD.Value)
		}
		fmt.Fprintf(&b, "| `%s` | `%s` | %d | %d | %d | %d | %d | %d | %.3f | [%.3f, %.3f] | %.3f | %s | %d / %d | %s |\n",
			shortFP(m.FingerprintID), m.Model, m.TotalTrials, m.PassedTrials, m.FailedTrials, m.PartialTrials, m.TimedOutTrials, m.BlockedTrials,
			m.PassRate, m.WilsonCILow, m.WilsonCIHigh, m.TaskClusteredSE, pkStr, m.LatencyMS.P50MS, m.LatencyMS.P90MS, costStr)
	}
	return b.String()
}

func shortFP(fp string) string {
	s := strings.TrimPrefix(fp, "sha256:")
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

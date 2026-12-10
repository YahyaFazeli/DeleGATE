package onboarding

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"delegate/internal/contracts"
	"delegate/internal/evaluation"
	"delegate/internal/store"
)

// HistoryOptions configures Charter §10.3 Stage 1 reporting & Stage 2 suggestions.
type HistoryOptions struct {
	MinExplorationRatio float64
	Now                 time.Time
}

// BuildHistoryReport generates Charter §10.3 Stage 1 outcomes summaries and Stage 2
// evidence-backed advisory suggestions from real persisted run, task, profile, and benchmark records.
func BuildHistoryReport(st *store.Store, opts HistoryOptions) (contracts.HistoryReport, error) {
	if st == nil {
		return contracts.HistoryReport{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "onboarding", false, "store is required", contracts.CorrelationIDs{})
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if opts.MinExplorationRatio <= 0 {
		opts.MinExplorationRatio = 0.15
	}

	runs, err := st.ListAllRuns()
	if err != nil {
		return contracts.HistoryReport{}, err
	}
	tasks, _ := st.ListTasks()
	benchRuns, _ := st.ListBenchmarkRuns()
	profiles, _ := st.ListProfiles("")

	type bucketKey struct {
		agent string
		fp    string
		stage string
	}
	type bucketAcc struct {
		runs       []contracts.RunRecord
		evidence   []string
		latencies  []float64
		costKnown  int
		costTotal  float64
		latestTime string
	}

	buckets := map[bucketKey]*bucketAcc{}
	agentTotals := map[string]int{}
	stageByAgent := map[string]map[string]*contracts.HistoryConfigSummary{}

	for _, r := range runs {
		stage := r.StageID
		if stage == "" {
			stage = "default"
		}
		agentID := r.Fingerprint.AgentID
		if agentID == "" {
			agentID = "unknown"
		}
		fp := r.Fingerprint.FingerprintID
		if fp == "" {
			fp = "unknown"
		}
		k := bucketKey{agent: agentID, fp: fp, stage: stage}
		acc := buckets[k]
		if acc == nil {
			acc = &bucketAcc{}
			buckets[k] = acc
		}
		acc.runs = append(acc.runs, r)
		acc.evidence = append(acc.evidence, r.WorkerID)
		agentTotals[agentID]++

		if r.UpdatedAtUTC > acc.latestTime {
			acc.latestTime = r.UpdatedAtUTC
		}
		if r.CreatedAtUTC != "" && r.UpdatedAtUTC != "" {
			t0, err0 := time.Parse(time.RFC3339, r.CreatedAtUTC)
			t1, err1 := time.Parse(time.RFC3339, r.UpdatedAtUTC)
			if err0 == nil && err1 == nil && !t1.Before(t0) {
				acc.latencies = append(acc.latencies, float64(t1.Sub(t0).Milliseconds()))
			}
		}
		if r.Outcome != nil && r.Outcome.Usage.USDAmount.Known {
			acc.costKnown++
			acc.costTotal += r.Outcome.Usage.USDAmount.Value
		}
	}

	entries := make([]contracts.HistoryConfigSummary, 0, len(buckets))
	for k, acc := range buckets {
		succ, fail, blocked, timedOut := 0, 0, 0, 0
		for _, r := range acc.runs {
			if r.Outcome != nil {
				switch r.Outcome.Status {
				case contracts.StatusSucceeded:
					succ++
				case contracts.StatusFailed, contracts.StatusLost, contracts.StatusRateLimited:
					fail++
				case contracts.StatusBlockedDenied, contracts.StatusIsolationFailed:
					blocked++
				case contracts.StatusTimedOut, contracts.StatusCancelled:
					timedOut++
				}
			} else {
				switch r.State {
				case contracts.StateTerminalSucceeded:
					succ++
				case contracts.StateTerminalFailed, contracts.StateTerminalLost, contracts.StateTerminalRateLimited:
					fail++
				case contracts.StateTerminalBlockedDenied, contracts.StateTerminalIsolationFailed:
					blocked++
				case contracts.StateTerminalTimedOut, contracts.StateTerminalCancelled:
					timedOut++
				}
			}
		}
		total := len(acc.runs)
		rate := 0.0
		if total > 0 {
			rate = math.Round(float64(succ)/float64(total)*1000) / 1000
		}
		ciL, ciH := evaluation.WilsonCI95(succ, total)
		meanLat := 0.0
		if len(acc.latencies) > 0 {
			var sum float64
			for _, l := range acc.latencies {
				sum += l
			}
			meanLat = math.Round(sum/float64(len(acc.latencies))*10) / 10
		}
		summary := contracts.HistoryConfigSummary{
			AgentID:           k.agent,
			FingerprintID:     k.fp,
			Stage:             k.stage,
			TotalRuns:         total,
			SucceededRuns:     succ,
			FailedRuns:        fail,
			BlockedRuns:       blocked,
			TimedOutRuns:      timedOut,
			PassRate:          rate,
			Wilson95Low:       ciL,
			Wilson95High:      ciH,
			MeanLatencyMs:     meanLat,
			CostUSDKnownCount: acc.costKnown,
			TotalCostUSD:      math.Round(acc.costTotal*10000) / 10000,
			LatestObservedAt:  acc.latestTime,
		}
		entries = append(entries, summary)
		if stageByAgent[k.stage] == nil {
			stageByAgent[k.stage] = map[string]*contracts.HistoryConfigSummary{}
		}
		cp := summary
		stageByAgent[k.stage][k.agent] = &cp
	}

	slices.SortFunc(entries, func(a, b contracts.HistoryConfigSummary) int {
		if a.Stage != b.Stage {
			return strings.Compare(a.Stage, b.Stage)
		}
		if a.AgentID != b.AgentID {
			return strings.Compare(a.AgentID, b.AgentID)
		}
		return strings.Compare(a.FingerprintID, b.FingerprintID)
	})

	// Exploration budget analysis across eligible / discovered profiles.
	totalRunCount := len(runs)
	shares := map[string]float64{}
	var underExplored []string
	lockIn := false
	eligibleAgents := map[string]bool{}
	for _, p := range profiles {
		if p.UnattendedEligible {
			eligibleAgents[p.Fingerprint.AgentID] = true
		}
	}
	for ag, c := range agentTotals {
		eligibleAgents[ag] = true
		if totalRunCount > 0 {
			shares[ag] = math.Round(float64(c)/float64(totalRunCount)*1000) / 1000
		}
	}
	for ag := range eligibleAgents {
		sh := shares[ag]
		if totalRunCount >= 5 && sh < opts.MinExplorationRatio {
			underExplored = append(underExplored, ag)
			lockIn = true
		}
	}
	slices.Sort(underExplored)

	driftAlerts := []string{}
	suggestions := []contracts.LearningSuggestion{}

	// Check profile staleness/expiry for re-diagnostic suggestions.
	for _, p := range profiles {
		if p.StatusSummary["evidence_expired"] > 0 || p.StatusSummary["stale"] > 0 || p.QuarantinedSafety {
			alert := fmt.Sprintf("profile %s (%s) has expired/stale/quarantined evidence", p.ProfileID, p.Fingerprint.AgentID)
			driftAlerts = append(driftAlerts, alert)
			suggestions = append(suggestions, contracts.LearningSuggestion{
				SuggestionID:          shortHashID("sug", "rediag|"+p.FingerprintID),
				Kind:                  "rediagnostic_required",
				TargetAgentID:         p.Fingerprint.AgentID,
				TargetFingerprintID:   p.FingerprintID,
				Rationale:             alert + "; run `delegate onboard drift --auto-rediagnose` before unattended dispatch.",
				SupportingEvidenceIDs: []string{p.ProfileID},
				SampleCount:           1,
				ConfidenceLabel:       "high",
				RequiresHumanReview:   true,
				PolicyMutationAllowed: false,
			})
		}
	}

	// Small-sample & failure-mode suggestions per entry.
	for _, e := range entries {
		k := bucketKey{agent: e.AgentID, fp: e.FingerprintID, stage: e.Stage}
		evIDs := buckets[k].evidence
		if e.TotalRuns < 5 {
			suggestions = append(suggestions, contracts.LearningSuggestion{
				SuggestionID:          shortHashID("sug", "small|"+e.AgentID+"|"+e.FingerprintID+"|"+e.Stage),
				Kind:                  "small_sample_caution",
				TargetAgentID:         e.AgentID,
				TargetFingerprintID:   e.FingerprintID,
				Stage:                 e.Stage,
				Rationale:             fmt.Sprintf("Only %d recorded runs for stage %q (Wilson 95%% CI [%.3f, %.3f]); avoid locking selection on small samples.", e.TotalRuns, e.Stage, e.Wilson95Low, e.Wilson95High),
				SupportingEvidenceIDs: evIDs,
				SampleCount:           e.TotalRuns,
				ConfidenceLabel:       "low_sample",
				RequiresHumanReview:   true,
				PolicyMutationAllowed: false,
			})
		}
		if e.FailedRuns > 0 || e.TimedOutRuns > 0 {
			suggestions = append(suggestions, contracts.LearningSuggestion{
				SuggestionID:          shortHashID("sug", "regress|"+e.AgentID+"|"+e.FingerprintID+"|"+e.Stage),
				Kind:                  "version_regression_check",
				TargetAgentID:         e.AgentID,
				TargetFingerprintID:   e.FingerprintID,
				Stage:                 e.Stage,
				Rationale:             fmt.Sprintf("Observed %d failed and %d timed_out runs on stage %q; inspect effort escalation or timeout budget.", e.FailedRuns, e.TimedOutRuns, e.Stage),
				SupportingEvidenceIDs: evIDs,
				SampleCount:           e.TotalRuns,
				ConfidenceLabel:       sampleConfidenceLabel(e.TotalRuns),
				RequiresHumanReview:   true,
				PolicyMutationAllowed: false,
			})
		}
	}

	if lockIn && len(underExplored) > 0 {
		suggestions = append(suggestions, contracts.LearningSuggestion{
			SuggestionID:          shortHashID("sug", "explore|"+strings.Join(underExplored, ",")),
			Kind:                  "exploration_needed",
			TargetAgentID:         underExplored[0],
			Rationale:             fmt.Sprintf("Exploration share below %.2f for eligible configurations %v; schedule periodic held-out trials to avoid lock-in.", opts.MinExplorationRatio, underExplored),
			SupportingEvidenceIDs: []string{fmt.Sprintf("total_runs:%d", totalRunCount)},
			SampleCount:           totalRunCount,
			ConfidenceLabel:       sampleConfidenceLabel(totalRunCount),
			RequiresHumanReview:   true,
			PolicyMutationAllowed: false,
		})
	}

	return contracts.HistoryReport{
		SchemaVersion:    contracts.SchemaHistoryReport,
		GeneratedAtUTC:   now.UTC().Format(time.RFC3339),
		WindowRuns:       len(runs),
		WindowTasks:      len(tasks),
		WindowBenchmarks: len(benchRuns),
		Entries:          entries,
		DriftAlerts:      driftAlerts,
		Exploration: contracts.ExplorationSummary{
			MinExplorationRatio: opts.MinExplorationRatio,
			ObservedAgentShares: shares,
			UnderExploredAgents: underExplored,
			LockInRiskDetected:  lockIn,
		},
		Suggestions: suggestions,
	}, nil
}

func sampleConfidenceLabel(n int) string {
	switch {
	case n >= 20:
		return "high"
	case n >= 5:
		return "moderate"
	default:
		return "low_sample"
	}
}

// FormatHistoryMarkdown renders a concise human-readable report for §10.3 Stage 1–2 learning.
func FormatHistoryMarkdown(rep contracts.HistoryReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "DeleGATE History Report (%s) | Runs=%d Tasks=%d Benchmarks=%d\n",
		rep.GeneratedAtUTC, rep.WindowRuns, rep.WindowTasks, rep.WindowBenchmarks)
	if len(rep.Entries) == 0 {
		b.WriteString("No persisted run records found.\n")
	} else {
		for _, e := range rep.Entries {
			fmt.Fprintf(&b, "- stage=%s agent=%s fp=%s runs=%d pass=%.3f CI95=[%.3f,%.3f] mean_ms=%.1f\n",
				e.Stage, e.AgentID, e.FingerprintID, e.TotalRuns, e.PassRate, e.Wilson95Low, e.Wilson95High, e.MeanLatencyMs)
		}
	}
	if rep.Exploration.LockInRiskDetected {
		fmt.Fprintf(&b, "Exploration Warning: under-explored agents %v (min ratio %.2f)\n",
			rep.Exploration.UnderExploredAgents, rep.Exploration.MinExplorationRatio)
	}
	if len(rep.Suggestions) > 0 {
		b.WriteString("Stage 2 Evidence-Backed Suggestions (human review required; policy_mutation_allowed=false):\n")
		for _, s := range rep.Suggestions {
			fmt.Fprintf(&b, "  * [%s] %s: %s (samples=%d, evidence=%v)\n",
				s.Kind, s.TargetAgentID, s.Rationale, s.SampleCount, s.SupportingEvidenceIDs)
		}
	}
	return b.String()
}

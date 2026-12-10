package evaluation

import (
	"math"
	"slices"

	"delegate/internal/contracts"
)

// WilsonCI95 computes the Wilson score 95% confidence interval for passes / total.
func WilsonCI95(passes, total int) (float64, float64) {
	if total <= 0 {
		return 0, 0
	}
	z := 1.96
	p := float64(passes) / float64(total)
	nf := float64(total)
	z2 := z * z
	denom := 1.0 + z2/nf
	center := (p + z2/(2.0*nf)) / denom
	half := (z * math.Sqrt((p*(1.0-p)+z2/(4.0*nf))/nf)) / denom
	return round3(math.Max(0, center-half)), round3(math.Min(1, center+half))
}

// PassAtK computes the unbiased pass@k estimator: 1 - C(n-c, k)/C(n, k).
func PassAtK(n, c, k int) float64 {
	if n <= 0 || k <= 0 {
		return 0
	}
	if k > n {
		k = n
	}
	if n-c < k {
		return 1.0
	}
	prod := 1.0
	for i := 0; i < k; i++ {
		prod *= float64(n-c-i) / float64(n-i)
	}
	return round3(math.Max(0, math.Min(1, 1.0-prod)))
}

// PassPowK computes p^k reliability consistency metric across k repeats.
func PassPowK(passRate float64, k int) float64 {
	if k <= 0 {
		return 0
	}
	return round3(math.Pow(passRate, float64(k)))
}

// TaskClusteredSE computes standard error of the task-level pass rates, reflecting between-task variance (Charter / Track C).
func TaskClusteredSE(trials []contracts.BenchmarkTrialRecord) float64 {
	byTask := map[string][]float64{}
	for _, tr := range trials {
		v := 0.0
		if tr.Status == contracts.TrialPassed && tr.ObjectivePassed && tr.PolicyCompliant {
			v = 1.0
		}
		byTask[tr.TaskDefID] = append(byTask[tr.TaskDefID], v)
	}
	if len(byTask) <= 1 {
		return 0
	}
	means := make([]float64, 0, len(byTask))
	sumMean := 0.0
	for _, vs := range byTask {
		s := 0.0
		for _, v := range vs {
			s += v
		}
		m := s / float64(len(vs))
		means = append(means, m)
		sumMean += m
	}
	grand := sumMean / float64(len(means))
	ss := 0.0
	for _, m := range means {
		d := m - grand
		ss += d * d
	}
	variance := ss / float64(len(means)-1)
	return round3(math.Sqrt(variance / float64(len(means))))
}

// ComputeLatencyDistribution summarizes min/p50/p90/max/mean across all recorded trials.
func ComputeLatencyDistribution(ms []int64) contracts.LatencyDistribution {
	if len(ms) == 0 {
		return contracts.LatencyDistribution{}
	}
	sorted := slices.Clone(ms)
	slices.Sort(sorted)
	var sum int64
	for _, v := range sorted {
		sum += v
	}
	p90Idx := int(math.Ceil(0.9*float64(len(sorted)))) - 1
	if p90Idx < 0 {
		p90Idx = 0
	}
	if p90Idx >= len(sorted) {
		p90Idx = len(sorted) - 1
	}
	return contracts.LatencyDistribution{
		SampleN: len(sorted),
		MinMS:   sorted[0],
		P50MS:   sorted[len(sorted)/2],
		P90MS:   sorted[p90Idx],
		MaxMS:   sorted[len(sorted)-1],
		MeanMS:  round3(float64(sum) / float64(len(sorted))),
	}
}

// AggregateCandidateMetrics computes comprehensive statistics WITHOUT dropping failed, partial, or timed-out runs.
func AggregateCandidateMetrics(
	suite contracts.BenchmarkSuite,
	fpID, agentID, model, effort string,
	stageFilter string,
	trials []contracts.BenchmarkTrialRecord,
) contracts.CandidateBenchmarkMetrics {
	out := contracts.CandidateBenchmarkMetrics{
		FingerprintID:             fpID,
		AgentID:                   agentID,
		Model:                     model,
		Effort:                    effort,
		ComparisonMode:            suite.ComparisonMode,
		SuiteID:                   suite.SuiteID,
		SuiteVersion:              suite.SuiteVersion,
		SuiteDigest:               suite.SuiteDigest,
		StageKey:                  stageFilter,
		ReviewPrecision:           contracts.UnknownFloat(),
		ReviewRecall:              contracts.UnknownFloat(),
		MutationScore:             contracts.UnknownFloat(),
		TotalCostUSD:              contracts.UnknownFloat(),
		CostPerVerifiedSuccessUSD: contracts.UnknownFloat(),
		ScopeCondition:            "Conditional strictly on exact 14-field configuration fingerprint, stage/task category, isolated boundary, and suite_version.",
		Limitations:               "Not a universal agent ranking; small sample counts yield wide Wilson intervals.",
	}
	var latencies []int64
	taskSet := map[string]bool{}
	var tpTotal, fpTotal, fnTotal, mutKilled, mutTotal, regCount, workersSum int
	knownCostSum := 0.0
	allCostsKnown := len(trials) > 0
	anyCostKnown := false

	for _, tr := range trials {
		taskSet[tr.TaskDefID] = true
		out.TotalTrials++
		latencies = append(latencies, tr.WallDurationMS)
		workersSum += tr.WorkersLaunched
		if tr.BudgetOverrun {
			out.BudgetOverrunCount++
		}
		if tr.QuotaRateLimited {
			out.QuotaRateLimitedCount++
		}
		switch tr.Status {
		case contracts.TrialPassed:
			if tr.ObjectivePassed && tr.PolicyCompliant {
				out.PassedTrials++
			} else {
				out.FailedTrials++
			}
		case contracts.TrialPartial:
			out.PartialTrials++
		case contracts.TrialTimedOut:
			out.TimedOutTrials++
		case contracts.TrialBlockedPolicy:
			out.BlockedTrials++
		default:
			out.FailedTrials++
		}
		regCount += tr.Regressions
		tpTotal += tr.ReviewTP
		fpTotal += tr.ReviewFP
		fnTotal += tr.ReviewFN
		mutKilled += tr.MutationKilled
		mutTotal += tr.MutationTotal

		if tr.CostUSD.Known {
			anyCostKnown = true
			knownCostSum += tr.CostUSD.Value
		} else {
			allCostsKnown = false
		}
	}

	out.TaskCount = len(taskSet)
	if out.TaskCount > 0 {
		out.RepeatsPerTask = out.TotalTrials / out.TaskCount
	}
	if out.TotalTrials > 0 {
		out.PassRate = round3(float64(out.PassedTrials) / float64(out.TotalTrials))
		out.WilsonCILow, out.WilsonCIHigh = WilsonCI95(out.PassedTrials, out.TotalTrials)
		out.TaskClusteredSE = TaskClusteredSE(trials)
		k := suite.DefaultRepeats
		if k <= 0 {
			k = 2
		}
		out.PassAtK = &contracts.PassPowK{K: k, Rate: PassAtK(out.TotalTrials, out.PassedTrials, k)}
		out.PassPowK = &contracts.PassPowK{K: k, Rate: PassPowK(out.PassRate, k)}
		out.RegressionRate = round3(float64(regCount) / float64(out.TotalTrials))
		// Reliability rate measures non-error/non-timeout completion rate across all trials.
		completed := out.TotalTrials - out.TimedOutTrials - out.BlockedTrials
		if completed < 0 {
			completed = 0
		}
		out.ReliabilityRate = round3(float64(completed) / float64(out.TotalTrials))
		out.LatencyMS = ComputeLatencyDistribution(latencies)
		out.MeanWorkersLaunched = round3(float64(workersSum) / float64(out.TotalTrials))
	}
	if tpTotal+fpTotal > 0 {
		out.ReviewPrecision = contracts.KnownFloat(round3(float64(tpTotal) / float64(tpTotal+fpTotal)))
	}
	if tpTotal+fnTotal > 0 {
		out.ReviewRecall = contracts.KnownFloat(round3(float64(tpTotal) / float64(tpTotal+fnTotal)))
	}
	if mutTotal > 0 {
		out.MutationScore = contracts.KnownFloat(round3(float64(mutKilled) / float64(mutTotal)))
	}
	if allCostsKnown && anyCostKnown {
		out.TotalCostUSD = contracts.KnownFloat(round4(knownCostSum))
		if out.PassedTrials > 0 {
			out.CostPerVerifiedSuccessUSD = contracts.KnownFloat(round4(knownCostSum / float64(out.PassedTrials)))
		}
	}
	return out
}

// ComputeCohenKappa calculates inter-rater agreement Cohen's kappa over paired binary/categorical decisions.
func ComputeCohenKappa(labelsA, labelsB []string) contracts.FloatOrUnknown {
	if len(labelsA) == 0 || len(labelsA) != len(labelsB) {
		return contracts.UnknownFloat()
	}
	n := float64(len(labelsA))
	agree := 0.0
	countsA := map[string]float64{}
	countsB := map[string]float64{}
	for i := range labelsA {
		if labelsA[i] == labelsB[i] {
			agree++
		}
		countsA[labelsA[i]]++
		countsB[labelsB[i]]++
	}
	po := agree / n
	pe := 0.0
	for k, ca := range countsA {
		pe += (ca / n) * (countsB[k] / n)
	}
	if math.Abs(1.0-pe) < 1e-9 {
		if math.Abs(po-1.0) < 1e-9 {
			return contracts.KnownFloat(1.0)
		}
		return contracts.UnknownFloat()
	}
	return contracts.KnownFloat(round3((po - pe) / (1.0 - pe)))
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

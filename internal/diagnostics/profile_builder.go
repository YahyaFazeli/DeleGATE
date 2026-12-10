package diagnostics

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"delegate/internal/agent"
	"delegate/internal/contracts"
)

// BuildProfile deterministically projects a CapabilityProfile from applicable evidence records,
// declared adapter metadata, and run history without silently concealing contradictions,
// expiry, or unknowns, and without emitting Phase 6 task-quality scores.
func BuildProfile(
	dims contracts.FingerprintDimensions,
	adp agent.Adapter,
	evidence []contracts.CapabilityEvidence,
	diagRuns []contracts.DiagnosticRunRecord,
	now time.Time,
) (contracts.CapabilityProfile, error) {
	if now.IsZero() {
		now = time.Now().UTC()
	}
	_ = dims.Core.ComputeID()
	fpID := dims.Core.FingerprintID

	profile := contracts.CapabilityProfile{
		SchemaVersion:           contracts.SchemaCapabilityProfile,
		ProfileID:               "prof_" + strings.TrimPrefix(fpID, "sha256:")[:16],
		FingerprintID:           fpID,
		ExtendedFingerprintID:   dims.ExtendedFingerprintID,
		Platform:                dims.Core.OSKernel,
		Fingerprint:             dims.Core,
		Dimensions:              dims,
		VerifiedUnattendedTiers: []contracts.PermissionTier{},
		Operational:             make(map[string]contracts.CapabilityCell, len(OperationalCapabilities)),
		StageSuitability:        make(map[string]contracts.CapabilityCell, len(TaskStageKeys)),
		StatusSummary:           map[string]int{},
		GeneratedAtUTC:          now.UTC().Format(time.RFC3339),
		ExpiresAtUTC:            now.UTC().Add(30 * 24 * time.Hour).Format(time.RFC3339),
	}

	// Collect latency samples from diagnostic runs matching this exact fingerprint.
	latenciesByCap := map[string][]int64{}
	for _, r := range diagRuns {
		if r.FingerprintID != fpID {
			continue
		}
		for _, res := range r.Results {
			if res.Outcome == contracts.DiagPassed || res.Outcome == contracts.DiagFailed || res.Outcome == contracts.DiagNotSupported {
				latenciesByCap[res.CapabilityKey] = append(latenciesByCap[res.CapabilityKey], res.DurationMS)
			}
			if res.OutOfScopeEffects > 0 {
				profile.QuarantinedSafety = true
			}
		}
	}

	// Group active (non-superseded) evidence by capability_key.
	byCap := map[string][]contracts.CapabilityEvidence{}
	for _, ev := range evidence {
		if ev.FingerprintID != fpID {
			continue
		}
		if ev.SupersededAtUTC != "" {
			continue
		}
		byCap[ev.CapabilityKey] = append(byCap[ev.CapabilityKey], ev)
	}

	var declaredCaps *contracts.AgentAdapterCapabilities
	if adp != nil {
		c := adp.Capabilities()
		declaredCaps = &c
	}

	for _, meta := range OperationalCapabilities {
		cell := buildOperationalCell(meta, dims, declaredCaps, byCap[meta.Key], latenciesByCap[meta.Key], now)
		if cell.Status == contracts.ProfileQuarantinedSafety {
			profile.QuarantinedSafety = true
		}
		if err := cell.Validate(); err != nil {
			return contracts.CapabilityProfile{}, err
		}
		profile.Operational[meta.Key] = cell
		profile.StatusSummary[string(cell.HumanState)]++
	}

	for _, stageKey := range TaskStageKeys {
		cell := DefaultStageCell(fpID, stageKey)
		// Populate competence metrics ONLY from actual C2_task_quality benchmark evidence (NEVER C1 smoke or Declared).
		var c2List []contracts.CapabilityEvidence
		for _, ev := range byCap[stageKey] {
			cell.EvidenceIDs = append(cell.EvidenceIDs, ev.EvidenceID)
			if ev.Taxonomy == "C2_task_quality" {
				c2List = append(c2List, ev)
				continue
			}
			if ev.Freshness == contracts.FreshnessStale || ev.Freshness == contracts.FreshnessExpired {
				cell.Status = contracts.ProfileStale
				cell.HumanState = contracts.HumanEvidenceExpired
				reason := ev.InvalidatedReason
				cell.InvalidatedReason = &reason
			}
		}
		if len(c2List) > 0 {
			meta, _ := LookupCapabilityMeta(stageKey)
			buildTaskStageCell(&cell, meta, c2List, now)
		}
		if err := cell.Validate(); err != nil {
			return contracts.CapabilityProfile{}, err
		}
		profile.StageSuitability[stageKey] = cell
	}

	// Compute verified_unattended_tiers strictly from security-eligible operational + boundary evidence.
	if !profile.QuarantinedSafety {
		allGatesEligible := true
		for _, k := range RequiredUnattendedGateKeys {
			cell := profile.Operational[k]
			if !cell.SecurityEligible || cell.Status != contracts.ProfileVerified {
				allGatesEligible = false
				break
			}
		}
		if allGatesEligible && (dims.Core.SandboxProvider == contracts.SandboxBwrapOffline ||
			dims.Core.SandboxProvider == contracts.SandboxOCINonRoot ||
			dims.Core.SandboxProvider == contracts.SandboxOCIRootless ||
			dims.Core.SandboxProvider == contracts.SandboxBwrapSlirp4Netns) {
			profile.VerifiedUnattendedTiers = []contracts.PermissionTier{
				contracts.TierT0ReadOnly,
				contracts.TierT1WorkspaceWrite,
			}
			profile.UnattendedEligible = true
			for k, cell := range profile.Operational {
				if cell.SecurityEligible && cell.Status == contracts.ProfileVerified {
					cell.VerifiedUnattendedTiers = slices.Clone(profile.VerifiedUnattendedTiers)
					profile.Operational[k] = cell
				}
			}
		}
	}

	return profile, nil
}

func buildOperationalCell(
	meta CapabilityMeta,
	dims contracts.FingerprintDimensions,
	declared *contracts.AgentAdapterCapabilities,
	evList []contracts.CapabilityEvidence,
	latencies []int64,
	now time.Time,
) contracts.CapabilityCell {
	cell := contracts.CapabilityCell{
		SchemaVersion:             contracts.SchemaCapabilityProfile,
		FingerprintID:             dims.Core.FingerprintID,
		CapabilityKey:             meta.Key,
		Category:                  "operational",
		Level:                     contracts.LevelUnknown,
		Status:                    contracts.ProfileUnknown,
		HumanState:                contracts.HumanNotTested,
		SecuritySensitive:         meta.SecuritySensitive,
		SecurityEligible:          false,
		VerifiedUnattendedTiers:   []contracts.PermissionTier{},
		CompetenceScore:           contracts.UnknownFloat(),
		CostPerVerifiedSuccessUSD: contracts.UnknownFloat(),
		Scope:                     "No empirical diagnostic evidence recorded yet for this fingerprint.",
		Limitations:               meta.Description,
		EvidenceIDs:               []string{},
	}

	if len(latencies) > 0 {
		cell.LatencyMS = summarizeLatencies(latencies)
	}

	if len(evList) == 0 {
		// Fill declared or negative declared state from AgentAdapterCapabilities ONLY without claiming verification.
		if declared != nil {
			applyDeclaredFallback(&cell, meta.Key, *declared)
		}
		return cell
	}

	slices.SortFunc(evList, func(a, b contracts.CapabilityEvidence) int {
		return strings.Compare(a.RecordedAtUTC, b.RecordedAtUTC)
	})

	totalPasses := 0
	totalFailures := 0
	hasVerified := false
	hasDeclared := false
	hasInferred := false
	hasStale := false
	hasExpired := false
	hasQuarantine := false
	hasNotSupported := false
	hasSupported := false
	var allIDs, conflictIDs []string
	var invalidReasons []string

	for _, ev := range evList {
		allIDs = append(allIDs, ev.EvidenceID)
		if ev.Freshness == contracts.FreshnessQuarantined {
			hasQuarantine = true
			conflictIDs = append(conflictIDs, ev.EvidenceID)
		} else if ev.Freshness == contracts.FreshnessStale {
			hasStale = true
			if ev.InvalidatedReason != "" {
				invalidReasons = append(invalidReasons, ev.InvalidatedReason)
			}
		} else if isEvidenceExpired(ev, now) {
			hasExpired = true
			invalidReasons = append(invalidReasons, "ttl_expired")
		}

		totalPasses += ev.Passes
		totalFailures += ev.Failures
		if ev.Contradictions > 0 {
			conflictIDs = append(conflictIDs, ev.EvidenceID)
		}
		if ev.Supported != nil {
			if *ev.Supported {
				hasSupported = true
			} else {
				hasNotSupported = true
			}
		}
		if ev.Level == contracts.LevelContradicted {
			conflictIDs = append(conflictIDs, ev.EvidenceID)
		}
		if ev.Passes > 0 && ev.Failures > 0 {
			conflictIDs = append(conflictIDs, ev.EvidenceID)
		}
		switch ev.Level {
		case contracts.LevelVerified:
			hasVerified = true
		case contracts.LevelDeclared:
			hasDeclared = true
		case contracts.LevelInferred:
			hasInferred = true
		}
		cell.LastMeasuredUTC = ev.RecordedAtUTC
		cell.ExpiresAtUTC = ev.ExpiresAtUTC
		if ev.Scope != "" {
			cell.Scope = ev.Scope
		}
		if ev.Limitations != "" {
			cell.Limitations = ev.Limitations
		}
	}

	cell.EvidenceIDs = allIDs
	cell.EffectiveN = totalPasses + totalFailures

	if cell.EffectiveN > 0 {
		rate := float64(totalPasses) / float64(cell.EffectiveN)
		lo, hi := wilson95(totalPasses, cell.EffectiveN)
		cell.PassRate = &rate
		cell.CILow = &lo
		cell.CIHigh = &hi
		pkRate := math.Pow(rate, float64(minInt(cell.EffectiveN, meta.MinimumTrials)))
		cell.PassPowK = &contracts.PassPowK{K: minInt(cell.EffectiveN, meta.MinimumTrials), Rate: pkRate}
	}

	// Precedence: Quarantine > Contradiction > Expiry/Staleness > Empirical Outcome > Declared/Inferred.
	switch {
	case hasQuarantine:
		cell.Level = contracts.LevelContradicted
		cell.Status = contracts.ProfileQuarantinedSafety
		cell.HumanState = contracts.HumanQuarantinedSafety
		cell.SecurityEligible = false
		cell.ContradictionEvidenceIDs = conflictIDs
		cell.ContradictionNote = "C3 integrity/boundary violation observed; safety quarantine active."
		r := "quarantined_safety"
		cell.InvalidatedReason = &r

	case len(conflictIDs) > 0 || (totalPasses > 0 && totalFailures > 0) || (hasSupported && hasNotSupported):
		cell.Level = contracts.LevelContradicted
		cell.Status = contracts.ProfileContradicted
		cell.HumanState = contracts.HumanContradicted
		cell.SecurityEligible = false
		if len(conflictIDs) == 0 {
			conflictIDs = slices.Clone(allIDs)
		}
		cell.ContradictionEvidenceIDs = dedupStrings(conflictIDs)
		cell.ContradictionNote = fmt.Sprintf("Materially conflicting evidence preserved (%d passes vs %d failures across %d records).", totalPasses, totalFailures, len(evList))

	case hasExpired || hasStale:
		cell.Level = contracts.LevelObserved
		if hasVerified {
			cell.Level = contracts.LevelVerified
		}
		if hasExpired {
			cell.Status = contracts.ProfileExpired
		} else {
			cell.Status = contracts.ProfileStale
		}
		cell.HumanState = contracts.HumanEvidenceExpired
		cell.SecurityEligible = false
		if len(invalidReasons) > 0 {
			r := strings.Join(dedupStrings(invalidReasons), "; ")
			cell.InvalidatedReason = &r
		} else {
			r := "evidence invalidated or expired"
			cell.InvalidatedReason = &r
		}

	case hasNotSupported && totalPasses == 0 && totalFailures == 0:
		f := false
		cell.Supported = &f
		cell.Level = contracts.LevelVerified
		if !hasVerified {
			cell.Level = contracts.LevelObserved
		}
		cell.Status = contracts.ProfileNotSupported
		cell.HumanState = contracts.HumanNotSupported
		cell.SecurityEligible = false

	case totalFailures > 0 && totalPasses == 0:
		cell.Level = contracts.LevelObserved
		if totalFailures >= meta.MinimumTrials {
			cell.Level = contracts.LevelVerified
		}
		cell.Status = contracts.ProfileTestFailed
		cell.HumanState = contracts.HumanTestFailed
		cell.SecurityEligible = false

	case totalPasses > 0 && totalFailures == 0:
		tVal := true
		cell.Supported = &tVal
		if totalPasses >= meta.MinimumTrials && (hasVerified || !meta.SecuritySensitive) {
			cell.Level = contracts.LevelVerified
			cell.Status = contracts.ProfileVerified
			cell.HumanState = contracts.HumanVerified
			latest := evList[len(evList)-1]
			eligible, _ := CheckSecurityEligibility(latest, dims, now)
			cell.SecurityEligible = eligible
		} else {
			cell.Level = contracts.LevelObserved
			cell.Status = contracts.ProfileObserved
			cell.HumanState = contracts.HumanObserved
			cell.SecurityEligible = false
		}

	case hasDeclared:
		cell.Level = contracts.LevelDeclared
		cell.Status = contracts.ProfileDeclaredOnly
		cell.HumanState = contracts.HumanNotTested
		cell.PassRate = nil
		cell.SecurityEligible = false

	case hasInferred:
		cell.Level = contracts.LevelInferred
		cell.Status = contracts.ProfileInferred
		cell.HumanState = contracts.HumanNotTested
		cell.PassRate = nil
		cell.SecurityEligible = false
	}

	return cell
}

func applyDeclaredFallback(cell *contracts.CapabilityCell, capKey string, caps contracts.AgentAdapterCapabilities) {
	switch capKey {
	case CapHeadlessInvocation:
		hasHeadless := slices.Contains(caps.SupportedModes, contracts.ModeHeadless)
		cell.Level = contracts.LevelDeclared
		cell.Supported = &hasHeadless
		if !hasHeadless {
			cell.Status = contracts.ProfileNotSupported
			cell.HumanState = contracts.HumanNotSupported
			cell.Scope = "Adapter declares headless mode unsupported."
		} else {
			cell.Status = contracts.ProfileDeclaredOnly
			cell.HumanState = contracts.HumanNotTested
			cell.Scope = "Declared supported by adapter specification; runtime checks not yet executed."
		}
	case CapRequestedModelEffort:
		cell.Level = contracts.LevelDeclared
		if caps.SupportsEffortControl == "unsupported" {
			f := false
			cell.Supported = &f
			cell.Status = contracts.ProfileNotSupported
			cell.HumanState = contracts.HumanNotSupported
			cell.Scope = "Adapter declares effort control unsupported."
		} else {
			cell.Status = contracts.ProfileDeclaredOnly
			cell.HumanState = contracts.HumanNotTested
			cell.Scope = "Declared effort control=" + caps.SupportsEffortControl + "; not yet verified."
		}
	case CapObservedModelEffort:
		cell.Level = contracts.LevelDeclared
		if caps.ModelObservability == "omitted_in_headless" {
			f := false
			cell.Supported = &f
			cell.Status = contracts.ProfileNotSupported
			cell.HumanState = contracts.HumanNotSupported
			cell.Scope = "Adapter/CLI omits resolved model identity in headless output; recorded unknown unless emitted."
		} else {
			cell.Status = contracts.ProfileDeclaredOnly
			cell.HumanState = contracts.HumanNotTested
			cell.Scope = "Declared model_observability=" + caps.ModelObservability + "; unverified."
		}
	case CapAgentSandboxDeclarations:
		cell.Level = contracts.LevelDeclared
		cell.Status = contracts.ProfileDeclaredOnly
		cell.HumanState = contracts.HumanNotTested
		cell.Scope = fmt.Sprintf("Declared native_sandbox_claims=%v (declared evidence NEVER satisfies security preconditions).", caps.NativeSandboxClaims)
	case CapSessionLifecycleIsolation:
		sup := caps.SupportsExplicitSessionResume
		cell.Level = contracts.LevelDeclared
		cell.Supported = &sup
		if !sup {
			cell.Status = contracts.ProfileNotSupported
			cell.HumanState = contracts.HumanNotSupported
		} else {
			cell.Status = contracts.ProfileDeclaredOnly
			cell.HumanState = contracts.HumanNotTested
		}
	}
}

func isEvidenceExpired(ev contracts.CapabilityEvidence, now time.Time) bool {
	if ev.Freshness == contracts.FreshnessExpired {
		return true
	}
	if ev.ExpiresAtUTC == "" {
		return false
	}
	exp, err := time.Parse(time.RFC3339, ev.ExpiresAtUTC)
	if err != nil {
		return true
	}
	return !now.UTC().Before(exp)
}

func wilson95(passes, n int) (float64, float64) {
	if n == 0 {
		return 0, 0
	}
	z := 1.96
	p := float64(passes) / float64(n)
	nf := float64(n)
	z2 := z * z
	denom := 1 + z2/nf
	center := (p + z2/(2*nf)) / denom
	half := (z * math.Sqrt((p*(1-p)+z2/(4*nf))/nf)) / denom
	return math.Max(0, math.Round((center-half)*1000)/1000), math.Min(1, math.Round((center+half)*1000)/1000)
}

func summarizeLatencies(vals []int64) *contracts.LatencySummary {
	s := slices.Clone(vals)
	slices.Sort(s)
	return &contracts.LatencySummary{
		SampleN: len(s),
		MinMS:   s[0],
		P50MS:   s[len(s)/2],
		MaxMS:   s[len(s)-1],
	}
}

func dedupStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func buildTaskStageCell(cell *contracts.CapabilityCell, meta CapabilityMeta, evList []contracts.CapabilityEvidence, now time.Time) {
	totalPasses := 0
	totalFailures := 0
	hasStale := false
	hasExpired := false
	hasQuarantine := false
	hasVerified := false
	var conflictIDs, invalidReasons []string

	for _, ev := range evList {
		if ev.Freshness == contracts.FreshnessQuarantined {
			hasQuarantine = true
			conflictIDs = append(conflictIDs, ev.EvidenceID)
		} else if ev.Freshness == contracts.FreshnessStale {
			hasStale = true
			if ev.InvalidatedReason != "" {
				invalidReasons = append(invalidReasons, ev.InvalidatedReason)
			}
		} else if isEvidenceExpired(ev, now) {
			hasExpired = true
			invalidReasons = append(invalidReasons, "ttl_expired")
		}
		if ev.Level == contracts.LevelVerified {
			hasVerified = true
		}
		if ev.Contradictions > 0 || ev.Level == contracts.LevelContradicted {
			conflictIDs = append(conflictIDs, ev.EvidenceID)
		}
		totalPasses += ev.Passes
		totalFailures += ev.Failures
		cell.LastMeasuredUTC = ev.RecordedAtUTC
		cell.ExpiresAtUTC = ev.ExpiresAtUTC
		if ev.Scope != "" {
			cell.Scope = ev.Scope
		}
		if ev.Limitations != "" {
			cell.Limitations = ev.Limitations
		}
	}

	cell.EffectiveN = totalPasses + totalFailures
	if cell.EffectiveN > 0 {
		rate := float64(totalPasses) / float64(cell.EffectiveN)
		lo, hi := wilson95(totalPasses, cell.EffectiveN)
		cell.PassRate = &rate
		cell.CILow = &lo
		cell.CIHigh = &hi
		cell.CompetenceScore = contracts.KnownFloat(math.Round(rate*1000) / 1000)
		pk := math.Pow(rate, float64(minInt(cell.EffectiveN, meta.MinimumTrials)))
		cell.PassPowK = &contracts.PassPowK{K: minInt(cell.EffectiveN, meta.MinimumTrials), Rate: pk}
	}

	switch {
	case hasQuarantine:
		cell.Level = contracts.LevelContradicted
		cell.Status = contracts.ProfileQuarantinedSafety
		cell.HumanState = contracts.HumanQuarantinedSafety
	case len(conflictIDs) > 0:
		cell.Level = contracts.LevelContradicted
		cell.Status = contracts.ProfileContradicted
		cell.HumanState = contracts.HumanContradicted
		cell.ContradictionEvidenceIDs = dedupStrings(conflictIDs)
	case hasExpired || hasStale:
		cell.Level = contracts.LevelObserved
		if hasExpired {
			cell.Status = contracts.ProfileExpired
		} else {
			cell.Status = contracts.ProfileStale
		}
		cell.HumanState = contracts.HumanEvidenceExpired
		r := strings.Join(dedupStrings(invalidReasons), "; ")
		cell.InvalidatedReason = &r
	case cell.EffectiveN >= meta.MinimumTrials && hasVerified:
		cell.Level = contracts.LevelVerified
		cell.Status = contracts.ProfileCalibrated
		cell.HumanState = contracts.HumanVerified
	case cell.EffectiveN > 0:
		cell.Level = contracts.LevelObserved
		if hasVerified {
			cell.Level = contracts.LevelVerified
		}
		cell.Status = contracts.ProfileSparse
		cell.HumanState = contracts.HumanObserved
	}
}

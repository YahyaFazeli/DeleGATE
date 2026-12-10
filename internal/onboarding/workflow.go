package onboarding

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/evaluation"
	"delegate/internal/redact"
	"delegate/internal/store"
)

// OnboardOptions configures one repeatable Phase 7 staged onboarding workflow run.
type OnboardOptions struct {
	AgentID          string
	BinaryOverride   string
	SandboxProvider  contracts.SandboxProviderID
	RequestedModel   string
	RequestedEffort  string
	Trials           int
	AllowLiveAPI     bool
	WithBenchmark    bool
	MockBenchProfile string // "strong" | "weak" (mock ONLY)
	Now              time.Time
}

// RunOnboarding executes the explicit Phase 7 9-stage onboarding workflow:
// 1. Discovery -> 2. Risk classification -> 3. Adapter conformance ->
// 4. Safe smoke diagnostics -> 5. Profile creation -> 6. Optional Phase 6 benchmark ->
// 7. Proposal-only Skill generation -> 8. Human review gate checklist -> 9. Drift readiness.
func RunOnboarding(ctx context.Context, cfg config.Config, st *store.Store, scrubber *redact.Scrubber, opts OnboardOptions) (contracts.OnboardingReport, error) {
	if opts.AgentID == "" {
		return contracts.OnboardingReport{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "onboarding", false, "agent_id is required", contracts.CorrelationIDs{})
	}
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if opts.SandboxProvider == "" {
		opts.SandboxProvider = cfg.Isolation.Provider
		if opts.SandboxProvider == "" {
			opts.SandboxProvider = contracts.SandboxBwrapOffline
		}
	}
	if opts.Trials <= 0 {
		opts.Trials = 3
	}

	// Stage 1: Safe Discovery & version/help inspection.
	disc := DiscoverAndInspect(ctx, opts.AgentID, opts.BinaryOverride, cfg, scrubber, now)

	// Stage 2 & 3: Risk classification + Adapter conformance.
	adp, _ := agent.Resolve(opts.AgentID)
	risk := ClassifyRisk(disc, adp)
	conf := AssessConformance(disc)

	rep := contracts.OnboardingReport{
		SchemaVersion:         contracts.SchemaOnboardingReport,
		SandboxProvider:       opts.SandboxProvider,
		RunAtUTC:              now.UTC().Format(time.RFC3339),
		Discovery:             disc,
		Risk:                  risk,
		Conformance:           conf,
		HumanApprovalRequired: true,
		ApprovalPoints: []string{
			string(contracts.ActionActivateSkill) + ": explicit human review required before activating generated guidance",
			string(contracts.ActionEnableDispatch) + ": explicit human review required before enabling unattended dispatch",
		},
	}

	if conf.Status == "proposal_required" {
		rep.ApprovalPoints = append(rep.ApprovalPoints,
			string(contracts.ActionActivateAdapter)+": manual Go adapter implementation & human approval required",
		)
	}
	if risk.NetworkUse == "external_required" {
		rep.ApprovalPoints = append(rep.ApprovalPoints,
			string(contracts.ActionAllowNetwork)+": external API/network allowlist requires explicit T2 proxy & human approval",
		)
	}

	// Stage 4 & 5: Safe smoke diagnostics & CapabilityProfile generation.
	targetSpec := diagnostics.TargetSpec{
		AgentID:             opts.AgentID,
		AgentBinaryOverride: opts.BinaryOverride,
		RequestedModel:      opts.RequestedModel,
		RequestedEffort:     opts.RequestedEffort,
		ExecutionMode:       contracts.ModeHeadless,
		SandboxProvider:     opts.SandboxProvider,
		RuntimeID:           contracts.RuntimeDirectSubprocess,
		AuthClass:           inferAuthClass(opts.AgentID),
	}

	var diagProfile *contracts.CapabilityProfile
	if !disc.Installed {
		rep.SkippedOrBlockedSteps = append(rep.SkippedOrBlockedSteps, "safe_smoke_diagnostics: binary not installed")
		rep.ManualSteps = append(rep.ManualSteps, fmt.Sprintf("Install %s cleanly as non-root user without running untrusted setup scripts", disc.BinaryName))
	} else {
		eng := diagnostics.NewEngine(cfg, st, scrubber)
		summary, dErr := eng.RunDiagnostics(ctx, diagnostics.DiagRunOptions{
			Target:           targetSpec,
			Trials:           opts.Trials,
			MockWorkerBinary: opts.BinaryOverride,
			AllowLiveAPI:     opts.AllowLiveAPI,
			Now:              now,
		})
		if dErr != nil {
			rep.SkippedOrBlockedSteps = append(rep.SkippedOrBlockedSteps, fmt.Sprintf("safe_smoke_diagnostics_error: %v", dErr))
		} else {
			rep.DiagnosticSummary = &summary.DiagRun
			diagProfile = &summary.Profile
			rep.Profile = diagProfile
			for k, cell := range summary.Profile.Operational {
				if cell.Status == contracts.ProfileUnknown || cell.HumanState == contracts.HumanNotTested {
					rep.UnknownCapabilities = append(rep.UnknownCapabilities, k)
				}
			}
			slices.Sort(rep.UnknownCapabilities)
		}
	}

	// Stage 6: Optional Phase 6 benchmark evaluation (only when requested, never inferred from mock).
	if opts.WithBenchmark && diagProfile != nil {
		suite := evaluation.CoreStagesSuite(contracts.ComparisonControlled)
		benchRes, bErr := evaluation.RunSuite(ctx, cfg, st, scrubber, evaluation.RunSuiteRequest{
			Suite: suite,
			Candidates: []evaluation.EvalCandidate{{
				AgentID:             opts.AgentID,
				AgentBinaryOverride: opts.BinaryOverride,
				Model:               opts.RequestedModel,
				Effort:              opts.RequestedEffort,
				SandboxProvider:     opts.SandboxProvider,
				RuntimeID:           contracts.RuntimeDirectSubprocess,
				AuthClass:           inferAuthClass(opts.AgentID),
				MockProfile:         opts.MockBenchProfile,
			}},
			RepeatsPerTask:      1,
			TaskIDs:             calibrationTaskIDs(suite),
			ProbeBinaryPath:     opts.BinaryOverride,
			LiveAPIMode:         opts.AllowLiveAPI,
			ConfirmPaidAPIOptIn: opts.AllowLiveAPI,
			Unattended:          true,
			RecordC2Evidence:    true,
			Now:                 now,
		})
		if bErr != nil {
			rep.SkippedOrBlockedSteps = append(rep.SkippedOrBlockedSteps, fmt.Sprintf("benchmark_suite: %v", bErr))
		} else {
			rep.BenchmarkSummary = &benchRes.Report
			// Rebuild profile so C2_task_quality cells attach cleanly without mutating C1/C3.
			if st != nil {
				evs, _ := st.ListEvidence(opts.AgentID, diagProfile.FingerprintID, "", false)
				runs, _ := st.ListDiagnosticRuns(opts.AgentID, diagProfile.FingerprintID)
				if updated, uErr := diagnostics.BuildProfile(diagProfile.Dimensions, adp, evs, runs, now); uErr == nil {
					_, _ = st.SaveProfile(updated)
					diagProfile = &updated
					rep.Profile = diagProfile
				}
			}
		}
	}

	// Stage 7: Guidance / Skill Proposal Generation (strictly inactive & policy-checked).
	prop, gErr := GenerateSkillProposal(disc, risk, conf, diagProfile, now)
	if gErr != nil {
		return contracts.OnboardingReport{}, gErr
	}
	rep.SkillProposal = prop

	// Evaluate whether full charter bar (installed + matched adapter + unattended C1/C3 verified) is met.
	if diagProfile != nil && conf.Status == "matched_existing" && diagProfile.UnattendedEligible && len(rep.UnknownCapabilities) <= 1 {
		rep.MeetsCharterFullBar = true
	}
	if !rep.MeetsCharterFullBar {
		rep.ManualSteps = append(rep.ManualSteps,
			"Review unknown capabilities and skipped steps; authenticate non-root operator account and enable opt-in live diagnostics if required.",
		)
	}
	rep.ManualSteps = append(rep.ManualSteps,
		fmt.Sprintf("Review SkillProposal %s and explicitly approve via `delegate onboard approve`.", prop.ProposalID),
	)

	// Compute deterministic idempotency digest over structural state (ignoring wall-clock timestamps/run IDs).
	rep.IdempotencyDigest = computeOnboardingDigest(rep)
	rep.OnboardingID = shortHashID("onb", opts.AgentID+"|"+rep.IdempotencyDigest+"|"+now.UTC().Format(time.RFC3339Nano))

	if st != nil {
		saved, sErr := st.SaveOnboardingReport(rep)
		if sErr != nil {
			return contracts.OnboardingReport{}, sErr
		}
		rep = saved
	}
	return rep, nil
}

func calibrationTaskIDs(suite contracts.BenchmarkSuite) []string {
	limit := 3
	if len(suite.Tasks) < limit {
		limit = len(suite.Tasks)
	}
	ids := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		ids = append(ids, suite.Tasks[i].TaskDefID)
	}
	return ids
}

func inferAuthClass(agentID string) contracts.AuthClass {
	if agentID == "mock" || agentID == "mockworker" {
		return contracts.AuthNone
	}
	return contracts.AuthOAuthSubscription
}

func computeOnboardingDigest(rep contracts.OnboardingReport) string {
	type canonicalCap struct {
		Status     contracts.ProfileCellStatus    `json:"status"`
		HumanState contracts.HumanCapabilityState `json:"human_state"`
	}
	caps := map[string]canonicalCap{}
	fpID := ""
	unattended := false
	if rep.Profile != nil {
		fpID = rep.Profile.FingerprintID
		unattended = rep.Profile.UnattendedEligible
		for k, c := range rep.Profile.Operational {
			caps[k] = canonicalCap{Status: c.Status, HumanState: c.HumanState}
		}
	}
	// Strip timestamp line from SkillProposal markdown hash by hashing core non-temporal structure.
	payload := map[string]any{
		"agent_id":              rep.Discovery.AgentID,
		"installed":             rep.Discovery.Installed,
		"version":               rep.Discovery.Version,
		"binary_digest":         rep.Discovery.BinaryDigest,
		"unsupported_malformed": rep.Discovery.UnsupportedOrMalformedCLI,
		"risk_tier":             rep.Risk.OverallRiskTier,
		"conformance_status":    rep.Conformance.Status,
		"fingerprint_id":        fpID,
		"unattended_eligible":   unattended,
		"operational_caps":      caps,
		"skill_content_hash":    rep.SkillProposal.ContentHash,
		"unknown_caps":          rep.UnknownCapabilities,
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// DiffOnboardingReports compares two OnboardingReport snapshots and reports whether onboarding is idempotent
// or which structural dimensions/capabilities changed.
func DiffOnboardingReports(prev *contracts.OnboardingReport, curr contracts.OnboardingReport) contracts.OnboardingDiff {
	diff := contracts.OnboardingDiff{
		AgentID:             curr.Discovery.AgentID,
		CurrentOnboardingID: curr.OnboardingID,
		CurrentDigest:       curr.IdempotencyDigest,
	}
	if prev == nil {
		diff.Idempotent = false
		diff.ChangedSections = []string{"initial_onboarding"}
		return diff
	}
	diff.PreviousOnboardingID = prev.OnboardingID
	diff.PreviousDigest = prev.IdempotencyDigest
	if prev.IdempotencyDigest == curr.IdempotencyDigest {
		diff.Idempotent = true
		return diff
	}
	if prev.Discovery.Version != curr.Discovery.Version || prev.Discovery.BinaryDigest != curr.Discovery.BinaryDigest {
		diff.VersionChanged = true
		diff.ChangedSections = append(diff.ChangedSections, "discovery.version_or_digest")
	}
	prevFP, currFP := "", ""
	if prev.Profile != nil {
		prevFP = prev.Profile.FingerprintID
	}
	if curr.Profile != nil {
		currFP = curr.Profile.FingerprintID
	}
	if prevFP != currFP {
		diff.FingerprintChanged = true
		diff.ChangedSections = append(diff.ChangedSections, "profile.fingerprint")
	}
	if prev.SkillProposal.ContentHash != curr.SkillProposal.ContentHash {
		diff.SkillContentChanged = true
		diff.ChangedSections = append(diff.ChangedSections, "skill_proposal.content")
	}
	if prev.Profile != nil && curr.Profile != nil {
		for k, cCurr := range curr.Profile.Operational {
			cPrev, ok := prev.Profile.Operational[k]
			if !ok || cPrev.Status != cCurr.Status || cPrev.HumanState != cCurr.HumanState {
				diff.ChangedCapabilities = append(diff.ChangedCapabilities, k)
			}
		}
		slices.Sort(diff.ChangedCapabilities)
	}
	if len(diff.ChangedCapabilities) > 0 {
		diff.ChangedSections = append(diff.ChangedSections, "profile.capabilities")
	}
	return diff
}

// FormatOnboardingMarkdown renders a readable summary of an OnboardingReport for human operators.
func FormatOnboardingMarkdown(rep contracts.OnboardingReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Onboarding ID: %s | Agent: %s | Version: %s | Digest: %s\n",
		rep.OnboardingID, rep.Discovery.AgentID, rep.Discovery.Version, rep.IdempotencyDigest)
	fmt.Fprintf(&b, "Conformance: %s | Risk Tier: %s | Meets Charter Full Bar: %v\n",
		rep.Conformance.Status, rep.Risk.OverallRiskTier, rep.MeetsCharterFullBar)
	if rep.Profile != nil {
		fmt.Fprintf(&b, "Profile: %s (Fingerprint: %s, UnattendedEligible: %v)\n",
			rep.Profile.ProfileID, rep.Profile.FingerprintID, rep.Profile.UnattendedEligible)
	}
	fmt.Fprintf(&b, "Skill Proposal: %s (Status: %s, Active: %v, GuardrailPassed: %v)\n",
		rep.SkillProposal.ProposalID, rep.SkillProposal.Status, rep.SkillProposal.Active, rep.SkillProposal.PolicyGuardrailCheckPassed)
	if len(rep.UnknownCapabilities) > 0 {
		fmt.Fprintf(&b, "Unknown Capabilities (%d): %s\n", len(rep.UnknownCapabilities), strings.Join(rep.UnknownCapabilities, ", "))
	}
	if len(rep.ApprovalPoints) > 0 {
		b.WriteString("Required Human Approval Points:\n")
		for _, ap := range rep.ApprovalPoints {
			fmt.Fprintf(&b, "  - %s\n", ap)
		}
	}
	return b.String()
}

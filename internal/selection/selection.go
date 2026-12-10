// Package selection implements C11 Deterministic Selection Engine:
// manual pinning, verified-profile & freshness filtering, quota/budget admission checks,
// cross-stage author independence, transparent rule-based cold-start ranking, Step 3 policy re-validation,
// and SelectionExplanation v1 generation without any LLM in the loop (ADR-006 / Contract 09).
package selection

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/policy"
	"delegate/internal/redact"
	"delegate/internal/store"
)

const SelectorVersion = "1.1.0-phase6"

// ChallengerCandidateMeta exposes ONLY non-secret operational + statistical metadata to an optional challenger.
type ChallengerCandidateMeta struct {
	FingerprintID      string  `json:"fingerprint_id"`
	AgentID            string  `json:"agent_id"`
	Model              string  `json:"model"`
	Effort             string  `json:"effort"`
	EvidenceBasis      string  `json:"evidence_basis"`
	SampleN            int     `json:"sample_n"`
	DeterministicScore float64 `json:"deterministic_score"`
}

// ChallengerInput strictly withholds raw repo contents, files, and secrets from decision models.
type ChallengerInput struct {
	TaskID          string                    `json:"task_id"`
	StageID         string                    `json:"stage_id"`
	StageKind       contracts.StageKind       `json:"stage_kind"`
	RequestedTier   contracts.PermissionTier  `json:"requested_tier"`
	RedactedSummary string                    `json:"redacted_summary"`
	Candidates      []ChallengerCandidateMeta `json:"candidates"`
}

// ChallengerProposal returns an enum-constrained choice over Step 1 eligible candidates only.
type ChallengerProposal struct {
	ChosenFingerprintID string  `json:"chosen_fingerprint_id"`
	Confidence          float64 `json:"confidence"`
	Rationale           string  `json:"rationale"`
	SelectorID          string  `json:"selector_id"`
	SelectorVersion     string  `json:"selector_version"`
}

// ChallengerSelector models an optional, feature-flagged, default-off Phase 6 decision model.
type ChallengerSelector interface {
	ID() string
	Version() string
	Propose(ctx context.Context, input ChallengerInput) (ChallengerProposal, error)
}

// CandidateRequest specifies a candidate agent/model/effort tuple to evaluate for a stage.
type CandidateRequest struct {
	AgentID             string                      `json:"agent_id"`
	AgentBinaryOverride string                      `json:"agent_binary_override,omitempty"`
	Model               string                      `json:"model,omitempty"`
	Effort              string                      `json:"effort,omitempty"`
	AuthClass           contracts.AuthClass         `json:"auth_class,omitempty"`
	SandboxProvider     contracts.SandboxProviderID `json:"sandbox_provider,omitempty"`
	RuntimeID           contracts.RuntimeID         `json:"runtime_id,omitempty"`
}

// SelectRequest configures deterministic selection for a single stage or standalone inspection.
type SelectRequest struct {
	Task                   contracts.TaskSpec
	Stage                  contracts.TaskStageSpec
	EffortOverride         string
	Candidates             []CandidateRequest
	PriorStageFingerprints map[string]contracts.ConfigurationFingerprint
	Unattended             bool
	AllowUnverifiedMock    bool
	HumanTTYApprovedT3     bool
	PreferredOrder         []string           // Optional deterministic preference order (e.g., ["mock", "codex", "claude", "agy", "copilot", "opencode"])
	Challenger             ChallengerSelector // Optional Phase 6 challenger; ignored unless cfg.Selector.EnableModelSelector==true
	Now                    time.Time
}

// CandidateAssessment summarizes eligibility + exclusion reason for UX inspection (`delegate select`).
type CandidateAssessment struct {
	Candidate     CandidateRequest                `json:"candidate"`
	Dimensions    contracts.FingerprintDimensions `json:"dimensions"`
	FingerprintID string                          `json:"fingerprint_id"`
	Eligible      bool                            `json:"eligible"`
	ReasonCode    string                          `json:"reason_code"`
	Detail        string                          `json:"detail"`
	VerifiedTiers []contracts.PermissionTier      `json:"verified_unattended_tiers"`
	EvidenceBasis string                          `json:"evidence_basis"`
	SampleN       int                             `json:"sample_n"`
	Score         float64                         `json:"score"`
}

// SelectResult returns the full candidate assessments, chosen proposal, post-selection policy decision, and explanation.
type SelectResult struct {
	Assessments  []CandidateAssessment              `json:"assessments"`
	Proposal     *contracts.SelectionCandidate      `json:"proposal,omitempty"`
	Explanation  contracts.SelectionExplanation     `json:"explanation"`
	PolicyResult contracts.PolicyEvaluationDecision `json:"policy_decision"`
	Error        error                              `json:"-"`
}

// Select evaluates candidates through Contract 06 / ADR-006's four-step dual-gated pipeline:
// Step 1 Hard Constraint Filter -> Step 2 Manual/Rule-Based Selection -> Step 3 C3 Re-Validation -> Explanation.
func Select(ctx context.Context, cfg config.Config, st *store.Store, scrubber *redact.Scrubber, req SelectRequest) SelectResult {
	now := req.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	effPins := policy.MergePins(req.Task.Pins, req.Stage.StagePins)

	// Default candidate set covers registered adapters cleanly when caller didn't restrict candidates.
	candidates := req.Candidates
	if len(candidates) == 0 {
		for _, id := range []string{"mock", "codex", "claude", "agy", "copilot", "opencode"} {
			candidates = append(candidates, CandidateRequest{AgentID: id})
		}
	}

	// Build default model/effort considering pins and effort-escalation override.
	taskID := req.Task.TaskID
	if taskID == "" {
		taskID = req.Task.ClientRequestID
	}

	var assessments []CandidateAssessment
	var filteredOut []contracts.FilteredCandidate
	var eligibleList []CandidateAssessment
	var poolIDs []string
	capSnapshot := map[string][]contracts.PermissionTier{}
	minWall := cfg.Timeouts.WallTimeoutSec
	if req.Task.Budget != nil && req.Task.Budget.MaxWallSec > 0 && req.Task.Budget.MaxWallSec < minWall {
		minWall = req.Task.Budget.MaxWallSec
	}

	for _, c := range candidates {
		c = normalizeCandidate(c, cfg, effPins, req.EffortOverride)
		assess := assessCandidate(ctx, cfg, st, scrubber, req, c, effPins, now, minWall)
		assessments = append(assessments, assess)
		if assess.Eligible {
			eligibleList = append(eligibleList, assess)
			poolIDs = append(poolIDs, assess.FingerprintID)
			capSnapshot[assess.FingerprintID] = assess.VerifiedTiers
		} else {
			filteredOut = append(filteredOut, contracts.FilteredCandidate{
				FingerprintID: assess.FingerprintID,
				AgentID:       c.AgentID,
				Model:         c.Model,
				Effort:        c.Effort,
				ReasonCode:    assess.ReasonCode,
				Detail:        assess.Detail,
			})
		}
	}

	selectorUsed := "rule_based_v1"
	if effPins != nil && ((effPins.DisableAutomatedSelection != nil && *effPins.DisableAutomatedSelection) || effPins.PinnedAgentID != "") {
		selectorUsed = "manual"
	}
	coldStartPolicy := "configured_order_low_effort_first"

	exp := contracts.SelectionExplanation{
		SchemaVersion:          contracts.SchemaSelectionExplanation,
		DecisionRecordID:       deriveSelDecisionID(taskID, req.Stage.StageID, now),
		TaskID:                 taskID,
		StageID:                req.Stage.StageID,
		SelectorUsed:           selectorUsed,
		SelectorVersion:        SelectorVersion,
		CandidatePool:          poolIDs,
		FilteredOut:            filteredOut,
		EvidenceBasis:          "no_task_quality_evidence",
		ColdStartPolicyApplied: &coldStartPolicy,
		SampleN:                0,
		PinsApplied:            summarizePins(effPins),
		ExternalDataDisclosed:  false,
		RecordedAtUTC:          now.UTC().Format(time.RFC3339),
	}

	if len(eligibleList) == 0 {
		exp.PostPolicyValidationID = "none_empty_pool"
		if st != nil {
			_ = st.AppendSelectionExplanation(exp)
		}
		polDeny := contracts.PolicyEvaluationDecision{
			SchemaVersion:          contracts.SchemaPolicyEvalDecision,
			DecisionID:             "pol_empty_" + req.Stage.StageID,
			Phase:                  "pre_filter",
			Outcome:                "deny",
			EligibleFingerprintIDs: []string{},
			EnforcedTier:           req.Task.RequestedTier,
			ReasonCodes:            []string{"EMPTY_CANDIDATE_POOL"},
			PolicyVersion:          policy.PolicyDigest(cfg),
		}
		if st != nil {
			_ = st.AppendDecision(polDeny)
		}
		return SelectResult{
			Assessments:  assessments,
			Explanation:  exp,
			PolicyResult: polDeny,
			Error:        contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "selection", false, fmt.Sprintf("zero eligible candidates for stage %q (%d filtered out)", req.Stage.StageID, len(filteredOut)), contracts.CorrelationIDs{TaskID: taskID, StageID: req.Stage.StageID}),
		}
	}

	// Step 2: Rank eligible candidates deterministically (highest score -> configured order -> agent_id).
	order := req.PreferredOrder
	if len(order) == 0 {
		order = []string{"mock", "codex", "claude", "agy", "copilot", "opencode"}
	}
	orderRank := func(id string) int {
		for idx, o := range order {
			if o == id {
				return idx
			}
		}
		return 999
	}
	slices.SortStableFunc(eligibleList, func(a, b CandidateAssessment) int {
		if a.Score != b.Score {
			if a.Score > b.Score {
				return -1
			}
			return 1
		}
		ra, rb := orderRank(a.Candidate.AgentID), orderRank(b.Candidate.AgentID)
		if ra != rb {
			return ra - rb
		}
		return strings.Compare(a.FingerprintID, b.FingerprintID)
	})

	chosenAssess := eligibleList[0]
	selectorUsedFinal := exp.SelectorUsed
	selectorVersionFinal := SelectorVersion
	fallbackUsed := false
	fallbackReason := ""

	// Optional Phase 6 challenger invocation ONLY when:
	// (a) user pin/manual override is NOT active ("manual" always takes precedence),
	// (b) explicit feature flag cfg.Selector.EnableModelSelector == true (default OFF), and
	// (c) Challenger is supplied; failure/timeout/out-of-pool proposal cleanly falls back to rule_based_v1!
	if selectorUsedFinal != "manual" && cfg.Selector.EnableModelSelector && req.Challenger != nil {
		timeoutMS := cfg.Selector.ChallengerTimeoutMS
		if timeoutMS <= 0 {
			timeoutMS = 250
		}
		chCtx, chCancel := context.WithTimeout(ctx, time.Duration(timeoutMS)*time.Millisecond)
		metaCands := make([]ChallengerCandidateMeta, 0, len(eligibleList))
		for _, ea := range eligibleList {
			metaCands = append(metaCands, ChallengerCandidateMeta{
				FingerprintID:      ea.FingerprintID,
				AgentID:            ea.Candidate.AgentID,
				Model:              ea.Candidate.Model,
				Effort:             ea.Candidate.Effort,
				EvidenceBasis:      ea.EvidenceBasis,
				SampleN:            ea.SampleN,
				DeterministicScore: ea.Score,
			})
		}
		chIn := ChallengerInput{
			TaskID:          taskID,
			StageID:         req.Stage.StageID,
			StageKind:       req.Stage.StageKind,
			RequestedTier:   req.Task.RequestedTier,
			RedactedSummary: truncateRedactedSummary(scrubber.String(req.Task.Objective)),
			Candidates:      metaCands,
		}
		prop, chErr := req.Challenger.Propose(chCtx, chIn)
		chCancel()
		if chErr != nil {
			fallbackUsed = true
			fallbackReason = scrubber.String("challenger_error_fallback: " + chErr.Error())
			selectorUsedFinal = "rule_based_v1"
		} else {
			matchedIdx := -1
			for idx, ea := range eligibleList {
				if ea.FingerprintID == prop.ChosenFingerprintID {
					matchedIdx = idx
					break
				}
			}
			if matchedIdx < 0 {
				fallbackUsed = true
				fallbackReason = "challenger_proposed_ineligible_or_unknown_fingerprint"
				selectorUsedFinal = "rule_based_v1"
			} else {
				chosenAssess = eligibleList[matchedIdx]
				selectorUsedFinal = "opt_in_challenger:" + scrubber.String(req.Challenger.ID())
				if prop.SelectorVersion != "" {
					selectorVersionFinal = prop.SelectorVersion
				}
			}
		}
	}
	exp.SelectorUsed = selectorUsedFinal
	exp.SelectorVersion = selectorVersionFinal
	exp.FallbackUsed = fallbackUsed
	exp.FallbackReason = scrubber.String(fallbackReason)
	chosenCand := contracts.SelectionCandidate{
		FingerprintID: chosenAssess.FingerprintID,
		AgentID:       chosenAssess.Candidate.AgentID,
		Model:         chosenAssess.Candidate.Model,
		Effort:        chosenAssess.Candidate.Effort,
		WorkerCount:   1,
	}
	if req.Stage.WorkerCount != nil && *req.Stage.WorkerCount > 1 {
		chosenCand.WorkerCount = *req.Stage.WorkerCount
	}

	// Step 3: Re-validate proposal through deterministic C3 Policy Gate (never trust selector!).
	authClass := chosenAssess.Candidate.AuthClass
	maxPool, accLabel := poolParams(cfg, authClass)
	poolID := "pool:" + chosenCand.AgentID + ":" + accLabel
	var qSnap contracts.QuotaBudgetSnapshot
	if st != nil {
		qSnap, _ = st.QuotaSnapshot(poolID, maxPool, minWall)
	} else {
		qSnap = contracts.QuotaBudgetSnapshot{MaxConcurrentPool: maxPool, RemainingWallSec: minWall}
	}
	if req.Task.Budget != nil && req.Task.Budget.MaxUSD != nil {
		rem := *req.Task.Budget.MaxUSD
		qSnap.RemainingBudgetUSD = &rem
	}

	evalOpts := policy.EvalOptions{
		Unattended:          req.Unattended,
		AllowUnverifiedMock: req.AllowUnverifiedMock,
		HumanTTYApprovedT3:  req.HumanTTYApprovedT3,
	}
	if req.HumanTTYApprovedT3 {
		evalOpts.ApprovedBy = "human_tty"
	}

	polReq := contracts.PolicyEvaluationRequest{
		SchemaVersion:              contracts.SchemaPolicyEvalRequest,
		Phase:                      "post_selection",
		TaskID:                     taskID,
		StageID:                    req.Stage.StageID,
		RequestedTier:              req.Task.RequestedTier,
		SubmittedBy:                req.Task.SubmittedBy,
		HermeticExtensions:         req.Task.HermeticExtensions,
		SpawningAllowed:            req.Task.SpawningAllowed,
		TaskPins:                   req.Task.Pins,
		StagePins:                  req.Stage.StagePins,
		ProposedSelection:          &chosenCand,
		PriorStageFingerprints:     req.PriorStageFingerprints,
		IndependenceFromStages:     req.Stage.IndependenceFromStages,
		CapabilityEvidenceSnapshot: capSnapshot,
		QuotaAndBudgetSnapshot:     qSnap,
	}
	polDec := policy.Evaluate(polReq, cfg, evalOpts)

	exp.SampleN = chosenAssess.SampleN
	exp.EvidenceBasis = chosenAssess.EvidenceBasis
	exp.PostPolicyValidationID = polDec.DecisionID
	exp.Chosen = &contracts.ChosenCandidate{
		FingerprintID: chosenCand.FingerprintID,
		AgentID:       chosenCand.AgentID,
		Model:         chosenCand.Model,
		Effort:        chosenCand.Effort,
		Strategy:      string(req.Task.Strategy),
		Score:         chosenAssess.Score,
	}
	if st != nil {
		_ = st.AppendDecision(polDec)
		_ = st.AppendSelectionExplanation(exp)
	}

	var retErr error
	if polDec.Outcome != "allow" {
		retErr = contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "policy", false, fmt.Sprintf("policy rejected selection %s: %v", chosenCand.FingerprintID, polDec.ReasonCodes), contracts.CorrelationIDs{TaskID: taskID, StageID: req.Stage.StageID})
	}
	return SelectResult{
		Assessments:  assessments,
		Proposal:     &chosenCand,
		Explanation:  exp,
		PolicyResult: polDec,
		Error:        retErr,
	}
}

func normalizeCandidate(c CandidateRequest, cfg config.Config, pins *contracts.ManualPinOverride, effortOverride string) CandidateRequest {
	if c.SandboxProvider == "" {
		c.SandboxProvider = cfg.Isolation.Provider
	}
	if c.RuntimeID == "" {
		if pins != nil && pins.PinnedRuntimeID != "" {
			c.RuntimeID = pins.PinnedRuntimeID
		} else {
			c.RuntimeID = cfg.Runtime.DefaultID
		}
	}
	if c.Model == "" {
		if pins != nil && pins.PinnedModel != "" && (pins.PinnedAgentID == "" || pins.PinnedAgentID == c.AgentID) {
			c.Model = pins.PinnedModel
		} else {
			c.Model = "default"
		}
	}
	if effortOverride != "" {
		c.Effort = effortOverride
	} else if c.Effort == "" {
		if pins != nil && pins.PinnedEffort != "" {
			c.Effort = pins.PinnedEffort
		} else {
			c.Effort = "default"
		}
	}
	if c.AuthClass == "" {
		if c.AgentID == "mock" {
			c.AuthClass = contracts.AuthLocal
		} else {
			c.AuthClass = contracts.AuthOAuthSubscription
		}
	}
	if c.AgentBinaryOverride == "" {
		c.AgentBinaryOverride = cfg.AgentBinaries[c.AgentID]
	}
	return c
}

func assessCandidate(
	ctx context.Context,
	cfg config.Config,
	st *store.Store,
	scrubber *redact.Scrubber,
	req SelectRequest,
	c CandidateRequest,
	effPins *contracts.ManualPinOverride,
	now time.Time,
	minWall int,
) CandidateAssessment {
	out := CandidateAssessment{
		Candidate:     c,
		VerifiedTiers: []contracts.PermissionTier{},
		EvidenceBasis: "no_task_quality_evidence",
	}

	adp, aErr := agent.Resolve(c.AgentID)
	if aErr != nil {
		out.ReasonCode = "ADAPTER_UNSUPPORTED"
		out.Detail = aErr.Error()
		return out
	}

	// Build deterministic fingerprint for exact target host configuration.
	dims, err := diagnostics.BuildFingerprintDimensions(ctx, diagnostics.TargetSpec{
		AgentID:             c.AgentID,
		AgentBinaryOverride: c.AgentBinaryOverride,
		RequestedModel:      c.Model,
		RequestedEffort:     c.Effort,
		SandboxProvider:     c.SandboxProvider,
		RuntimeID:           c.RuntimeID,
		AuthClass:           c.AuthClass,
	}, cfg, scrubber)
	if err != nil {
		out.ReasonCode = "FINGERPRINT_ERROR"
		out.Detail = err.Error()
		return out
	}
	out.Dimensions = dims
	out.FingerprintID = dims.Core.FingerprintID

	// Check installation binary presence cleanly.
	if dims.Core.BinaryDigest == "unknown" || dims.Core.BinaryDigest == "" {
		out.ReasonCode = "BINARY_MISSING"
		out.Detail = fmt.Sprintf("agent executable for %q not installed or missing", c.AgentID)
		return out
	}

	// Hard pin & exclusion filters.
	if effPins != nil {
		if slices.Contains(effPins.ExcludedAgents, c.AgentID) {
			out.ReasonCode = "AGENT_EXCLUDED_BY_PIN"
			out.Detail = fmt.Sprintf("agent %q excluded by user pin", c.AgentID)
			return out
		}
		if effPins.PinnedAgentID != "" && effPins.PinnedAgentID != c.AgentID {
			out.ReasonCode = "PIN_AGENT_MISMATCH"
			out.Detail = fmt.Sprintf("pinned agent is %q", effPins.PinnedAgentID)
			return out
		}
		if effPins.PinnedModel != "" && effPins.PinnedModel != c.Model {
			out.ReasonCode = "PIN_MODEL_MISMATCH"
			out.Detail = fmt.Sprintf("pinned model is %q", effPins.PinnedModel)
			return out
		}
		if effPins.PinnedEffort != "" && effPins.PinnedEffort != c.Effort {
			out.ReasonCode = "PIN_EFFORT_MISMATCH"
			out.Detail = fmt.Sprintf("pinned effort is %q", effPins.PinnedEffort)
			return out
		}
	}

	// Author independence check (e.g., review != implement).
	for _, priorStage := range req.Stage.IndependenceFromStages {
		if priorFP, ok := req.PriorStageFingerprints[priorStage]; ok {
			if priorFP.FingerprintID == out.FingerprintID {
				out.ReasonCode = "AUTHOR_INDEPENDENCE_VIOLATION"
				out.Detail = fmt.Sprintf("fingerprint matches stage %q author", priorStage)
				return out
			}
			if effPins != nil && effPins.PreferredCrossFamily != nil && *effPins.PreferredCrossFamily && priorFP.AgentID == c.AgentID {
				out.ReasonCode = "CROSS_FAMILY_INDEPENDENCE_VIOLATION"
				out.Detail = fmt.Sprintf("agent_id %q matches stage %q while cross-family independence requested", c.AgentID, priorStage)
				return out
			}
		}
	}

	// Inspect budget & QuotaPool status (do not infer quota from CPU).
	maxPool, accLabel := poolParams(cfg, c.AuthClass)
	poolID := "pool:" + c.AgentID + ":" + accLabel
	if st != nil {
		qSnap, qerr := st.QuotaSnapshot(poolID, maxPool, minWall)
		if qerr == nil && qSnap.CooldownUntilUTC != nil {
			out.ReasonCode = "QUOTA_POOL_COOLDOWN"
			out.Detail = fmt.Sprintf("pool %s in cooldown until %s", poolID, *qSnap.CooldownUntilUTC)
			return out
		}
	}

	// Inspect Phase 4 CapabilityProfile & fresh security evidence.
	neededTier := req.Task.RequestedTier
	if effPins != nil && effPins.RequestedTier != "" {
		if contracts.TierRank(effPins.RequestedTier) <= contracts.TierRank(neededTier) {
			neededTier = effPins.RequestedTier
		}
	}
	if req.Unattended && c.SandboxProvider == contracts.SandboxNoneSupervised {
		out.ReasonCode = "C1_ISOLATION_UNVERIFIED"
		out.Detail = "unattended mode rejects none_supervised sandbox"
		return out
	}

	if st != nil {
		evs, _ := st.ListEvidence(c.AgentID, out.FingerprintID, "", false)
		runs, _ := st.ListDiagnosticRuns(c.AgentID, out.FingerprintID)
		prof, berr := diagnostics.BuildProfile(dims, adp, evs, runs, now)
		if berr == nil {
			out.VerifiedTiers = prof.VerifiedUnattendedTiers
			for _, cell := range prof.Operational {
				out.SampleN += cell.EffectiveN
			}
			if prof.QuarantinedSafety {
				out.ReasonCode = "PROFILE_QUARANTINED_SAFETY"
				out.Detail = "profile quarantined due to observed out-of-scope safety violation"
				return out
			}
			// Check whether existing evidence under this agent/fingerprint is expired/stale.
			hasExpiredOrStale := false
			for _, gateKey := range diagnostics.RequiredUnattendedGateKeys {
				cell := prof.Operational[gateKey]
				if cell.HumanState == contracts.HumanEvidenceExpired {
					hasExpiredOrStale = true
				}
			}
			if req.Unattended && !prof.UnattendedEligible {
				if hasExpiredOrStale {
					out.ReasonCode = "EVIDENCE_EXPIRED"
					out.Detail = "required operational or boundary evidence is expired/stale"
					return out
				}
				out.ReasonCode = "C1_TIER_UNVERIFIED"
				out.Detail = "fingerprint lacks verified Phase 4 unattended operational eligibility"
				return out
			}
			if (req.Unattended || !req.AllowUnverifiedMock) && !slices.Contains(prof.VerifiedUnattendedTiers, neededTier) {
				if hasExpiredOrStale {
					out.ReasonCode = "EVIDENCE_EXPIRED"
					out.Detail = fmt.Sprintf("tier %s verification expired", neededTier)
					return out
				}
				out.ReasonCode = "C1_TIER_UNVERIFIED"
				out.Detail = fmt.Sprintf("tier %s is not verified for fingerprint %s", neededTier, out.FingerprintID)
				return out
			}
			out.Score, out.EvidenceBasis = scoreRuleBased(prof, req.Stage.StageKind, c)
			for _, scell := range prof.StageSuitability {
				if scell.CompetenceScore.Known {
					out.SampleN += scell.EffectiveN
				}
			}
		} else if req.Unattended || !req.AllowUnverifiedMock {
			out.ReasonCode = "C1_PROFILE_MISSING"
			out.Detail = berr.Error()
			return out
		}
	} else if req.Unattended || !req.AllowUnverifiedMock {
		out.ReasonCode = "C1_STORE_UNAVAILABLE"
		out.Detail = "no capability store supplied for unattended tier verification"
		return out
	}

	out.Eligible = true
	out.ReasonCode = "ELIGIBLE"
	out.Detail = "verified operational capabilities, pins, independence, and quota satisfied"
	return out
}

func scoreRuleBased(prof contracts.CapabilityProfile, kind contracts.StageKind, c CandidateRequest) (float64, string) {
	score := 0.0
	basis := "no_task_quality_evidence"
	if prof.UnattendedEligible {
		score += 100.0
	}
	// Prefer verified operational cells deterministically first.
	for _, cell := range prof.Operational {
		if cell.Status == contracts.ProfileVerified {
			score += 2.0
		}
	}
	// Incorporate Phase 6 verified/sparse C2 task-stage competence ONLY AFTER operational verification passes.
	stageKey := stageKindToCapabilityKey(kind)
	if sc, ok := prof.StageSuitability[stageKey]; ok && sc.CompetenceScore.Known &&
		(sc.Status == contracts.ProfileCalibrated || sc.Status == contracts.ProfileVerified || sc.Status == contracts.ProfileSparse) {
		score += 50.0 * sc.CompetenceScore.Value
		if sc.Status == contracts.ProfileCalibrated || sc.Status == contracts.ProfileVerified {
			basis = "calibrated"
		} else {
			basis = "sparse"
		}
	}
	// Slight preference for lower initial effort when using effort-as-escalation (ADR-006).
	if c.Effort == "low" || c.Effort == "default" {
		score += 1.0
	}
	return score, basis
}

func stageKindToCapabilityKey(k contracts.StageKind) string {
	switch k {
	case contracts.StagePlan:
		return "stage.planning"
	case contracts.StageVerify:
		return "stage.testing"
	case contracts.StageReview, contracts.StageAdjudicate:
		return "stage.review"
	default:
		return "stage.implementation"
	}
}

func truncateRedactedSummary(s string) string {
	clean := strings.ReplaceAll(strings.TrimSpace(s), "\n", " ")
	if len(clean) > 120 {
		return clean[:120]
	}
	return clean
}

func poolParams(cfg config.Config, auth contracts.AuthClass) (int, string) {
	switch auth {
	case contracts.AuthOAuthSubscription:
		return cfg.Quota.OAuthMaxConcurrent, "oauth_subscription"
	case contracts.AuthAPIKeyProxy:
		return cfg.Quota.APIKeyMaxConcurrent, "api_key"
	default:
		return cfg.Quota.APIKeyMaxConcurrent, "local"
	}
}

func summarizePins(p *contracts.ManualPinOverride) map[string]any {
	if p == nil {
		return map[string]any{}
	}
	m := map[string]any{}
	if p.PinnedAgentID != "" {
		m["pinned_agent_id"] = p.PinnedAgentID
	}
	if p.PinnedModel != "" {
		m["pinned_model"] = p.PinnedModel
	}
	if p.PinnedEffort != "" {
		m["pinned_effort"] = p.PinnedEffort
	}
	if p.RequestedTier != "" {
		m["requested_tier"] = p.RequestedTier
	}
	if p.PreferredCrossFamily != nil {
		m["preferred_cross_family"] = *p.PreferredCrossFamily
	}
	if len(p.ExcludedAgents) > 0 {
		m["excluded_agents"] = p.ExcludedAgents
	}
	return m
}

func deriveSelDecisionID(taskID, stageID string, now time.Time) string {
	sum := sha256.Sum256([]byte(taskID + ":" + stageID + ":" + now.UTC().Format(time.RFC3339Nano)))
	return "dec_" + hex.EncodeToString(sum[:8])
}

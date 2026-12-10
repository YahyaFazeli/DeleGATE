// Package policy implements C3 Deterministic Policy Service and closed env -i scrubbing.
// Zero LLMs or prompts influence policy evaluation outcomes.
package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"delegate/internal/config"
	"delegate/internal/contracts"
)

// EvalOptions carries execution-mode options explicitly set by the human host.
type EvalOptions struct {
	Unattended          bool
	AllowUnverifiedMock bool
	HumanTTYApprovedT3  bool
	ApprovedBy          string
}

// PolicyDigest returns the deterministic SHA-256 policy version string for auditing.
// Selector strategy preferences (Layer 2) do not widen/alter worker execution permissions (Layer 1/3).
func PolicyDigest(cfg config.Config) string {
	norm := cfg
	norm.Selector = config.SelectorConfig{}
	b, _ := json.Marshal(norm)
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Evaluate deterministically validates PreFilter and PostSelection policy rules (Contract 06).
func Evaluate(req contracts.PolicyEvaluationRequest, cfg config.Config, opts EvalOptions) contracts.PolicyEvaluationDecision {
	dec := contracts.PolicyEvaluationDecision{
		SchemaVersion:          contracts.SchemaPolicyEvalDecision,
		DecisionID:             deriveDecisionID(req),
		Phase:                  req.Phase,
		Outcome:                "deny",
		EligibleFingerprintIDs: []string{},
		EnforcedTier:           req.RequestedTier,
		ReasonCodes:            []string{},
		PolicyVersion:          PolicyDigest(cfg),
	}

	// Rule 1: Monotonic tier check & anti-widening guard.
	reqRank := contracts.TierRank(req.RequestedTier)
	maxRank := contracts.TierRank(cfg.MaxAllowedTier)
	if reqRank < 0 || maxRank < 0 {
		dec.ReasonCodes = append(dec.ReasonCodes, "INVALID_TIER")
		return dec
	}
	if req.SubmittedBy == contracts.SubmitterLLMSession && reqRank >= contracts.TierRank(contracts.TierT3Elevated) {
		dec.ReasonCodes = append(dec.ReasonCodes, "LLM_T3_FORBIDDEN")
		return dec
	}
	if reqRank >= contracts.TierRank(contracts.TierT3Elevated) {
		if opts.Unattended || !opts.HumanTTYApprovedT3 || opts.ApprovedBy != "human_tty" {
			dec.Outcome = "require_human_approval"
			dec.ReasonCodes = append(dec.ReasonCodes, "T3_REQUIRES_HUMAN_TTY_APPROVAL")
			return dec
		}
	}
	if reqRank > maxRank && (reqRank != contracts.TierRank(contracts.TierT3Elevated) || !opts.HumanTTYApprovedT3) {
		dec.ReasonCodes = append(dec.ReasonCodes, "TIER_EXCEEDS_MAX_POLICY")
		return dec
	}

	// Enforce hermetic & non-spawning policy rules deterministically.
	if (opts.Unattended || (cfg.Worker.HermeticExtensions != nil && *cfg.Worker.HermeticExtensions)) &&
		req.HermeticExtensions != nil && !*req.HermeticExtensions {
		dec.ReasonCodes = append(dec.ReasonCodes, "HERMETIC_EXTENSIONS_REQUIRED")
		return dec
	}
	if req.SpawningAllowed != nil && *req.SpawningAllowed {
		if req.SubmittedBy == contracts.SubmitterLLMSession || cfg.Worker.SpawningAllowed == nil || !*cfg.Worker.SpawningAllowed {
			dec.ReasonCodes = append(dec.ReasonCodes, "SPAWNING_FORBIDDEN")
			return dec
		}
	}

	// Rule 2: Stage pins override Task pins (never widening security).
	effPins := MergePins(req.TaskPins, req.StagePins)
	if effPins != nil && effPins.RequestedTier != "" {
		pinRank := contracts.TierRank(effPins.RequestedTier)
		if pinRank < 0 {
			dec.ReasonCodes = append(dec.ReasonCodes, "INVALID_PIN_TIER")
			return dec
		}
		if pinRank > contracts.TierRank(req.RequestedTier) {
			dec.ReasonCodes = append(dec.ReasonCodes, "PIN_CANNOT_WIDEN_TIER")
			return dec
		}
		dec.EnforcedTier = effPins.RequestedTier
	}

	// Rule 3: Budget & QuotaPool availability.
	if req.QuotaAndBudgetSnapshot.RemainingWallSec <= 0 {
		dec.ReasonCodes = append(dec.ReasonCodes, "BUDGET_WALL_EXHAUSTED")
		return dec
	}
	if req.QuotaAndBudgetSnapshot.RemainingBudgetUSD != nil && *req.QuotaAndBudgetSnapshot.RemainingBudgetUSD <= 0 {
		dec.ReasonCodes = append(dec.ReasonCodes, "BUDGET_USD_EXHAUSTED")
		return dec
	}
	if req.QuotaAndBudgetSnapshot.CooldownUntilUTC != nil {
		dec.ReasonCodes = append(dec.ReasonCodes, "QUOTA_POOL_COOLDOWN")
		return dec
	}
	if req.QuotaAndBudgetSnapshot.MaxConcurrentPool > 0 &&
		req.QuotaAndBudgetSnapshot.ActivePoolLeases >= req.QuotaAndBudgetSnapshot.MaxConcurrentPool {
		dec.ReasonCodes = append(dec.ReasonCodes, "QUOTA_POOL_SATURATED")
		return dec
	}

	// Rule 4: Candidate verification / pins / cross-stage independence.
	if req.Phase == "post_selection" {
		if req.ProposedSelection == nil || req.ProposedSelection.FingerprintID == "" {
			dec.ReasonCodes = append(dec.ReasonCodes, "MISSING_PROPOSED_SELECTION")
			return dec
		}
		cand := req.ProposedSelection
		if effPins != nil {
			if effPins.PinnedAgentID != "" && effPins.PinnedAgentID != cand.AgentID {
				dec.ReasonCodes = append(dec.ReasonCodes, "PIN_AGENT_MISMATCH")
				return dec
			}
			if effPins.PinnedModel != "" && effPins.PinnedModel != cand.Model {
				dec.ReasonCodes = append(dec.ReasonCodes, "PIN_MODEL_MISMATCH")
				return dec
			}
			if effPins.PinnedEffort != "" && effPins.PinnedEffort != cand.Effort {
				dec.ReasonCodes = append(dec.ReasonCodes, "PIN_EFFORT_MISMATCH")
				return dec
			}
			if slices.Contains(effPins.ExcludedAgents, cand.AgentID) {
				dec.ReasonCodes = append(dec.ReasonCodes, "AGENT_EXCLUDED_BY_PIN")
				return dec
			}
		}
		// Enforce author independence across dependent stages (Contract 01 / ADR-006).
		for _, priorStage := range req.IndependenceFromStages {
			if priorFP, ok := req.PriorStageFingerprints[priorStage]; ok {
				if priorFP.FingerprintID == cand.FingerprintID {
					dec.ReasonCodes = append(dec.ReasonCodes, "AUTHOR_INDEPENDENCE_VIOLATION")
					return dec
				}
				if effPins != nil && effPins.PreferredCrossFamily != nil && *effPins.PreferredCrossFamily && priorFP.AgentID == cand.AgentID {
					dec.ReasonCodes = append(dec.ReasonCodes, "CROSS_FAMILY_INDEPENDENCE_VIOLATION")
					return dec
				}
			}
		}
		// Verify operational capability tier; AllowUnverifiedMock never bypasses unattended verification.
		if opts.Unattended {
			verifiedTiers := req.CapabilityEvidenceSnapshot[cand.FingerprintID]
			if !slices.Contains(verifiedTiers, dec.EnforcedTier) {
				dec.ReasonCodes = append(dec.ReasonCodes, "C1_TIER_UNVERIFIED")
				return dec
			}
		} else if !opts.AllowUnverifiedMock {
			verifiedTiers := req.CapabilityEvidenceSnapshot[cand.FingerprintID]
			if !slices.Contains(verifiedTiers, dec.EnforcedTier) {
				dec.ReasonCodes = append(dec.ReasonCodes, "C1_TIER_UNVERIFIED")
				return dec
			}
		}
		dec.EligibleFingerprintIDs = []string{cand.FingerprintID}
		dec.Outcome = "allow"
		dec.ReasonCodes = append(dec.ReasonCodes, "POLICY_ALLOW", "PINS_SATISFIED", "BUDGET_OK")
		return dec
	}

	// Pre-filter computes full eligible candidate fingerprint pool.
	for fpID, verifiedTiers := range req.CapabilityEvidenceSnapshot {
		if opts.Unattended || !opts.AllowUnverifiedMock {
			if !slices.Contains(verifiedTiers, dec.EnforcedTier) {
				continue
			}
		}
		dec.EligibleFingerprintIDs = append(dec.EligibleFingerprintIDs, fpID)
	}
	slices.Sort(dec.EligibleFingerprintIDs)
	if len(dec.EligibleFingerprintIDs) == 0 {
		dec.ReasonCodes = append(dec.ReasonCodes, "EMPTY_CANDIDATE_POOL")
		return dec
	}
	dec.Outcome = "allow"
	dec.ReasonCodes = append(dec.ReasonCodes, "PREFILTER_ALLOW", "BUDGET_OK")
	return dec
}

// MergePins applies StagePins on top of TaskPins per Contract 09 §1.
func MergePins(taskPins, stagePins *contracts.ManualPinOverride) *contracts.ManualPinOverride {
	if taskPins == nil && stagePins == nil {
		return nil
	}
	merged := contracts.ManualPinOverride{}
	if taskPins != nil {
		merged = *taskPins
	}
	if stagePins != nil {
		if stagePins.PinnedAgentID != "" {
			merged.PinnedAgentID = stagePins.PinnedAgentID
		}
		if stagePins.PinnedModel != "" {
			merged.PinnedModel = stagePins.PinnedModel
		}
		if stagePins.PinnedEffort != "" {
			merged.PinnedEffort = stagePins.PinnedEffort
		}
		if stagePins.PinnedStrategy != "" {
			merged.PinnedStrategy = stagePins.PinnedStrategy
		}
		if stagePins.PinnedRuntimeID != "" {
			merged.PinnedRuntimeID = stagePins.PinnedRuntimeID
		}
		if len(stagePins.PinnedSkills) > 0 {
			merged.PinnedSkills = stagePins.PinnedSkills
		}
		if len(stagePins.ExcludedAgents) > 0 {
			merged.ExcludedAgents = append(append([]string{}, merged.ExcludedAgents...), stagePins.ExcludedAgents...)
		}
		if stagePins.DisableAutomatedSelection != nil {
			merged.DisableAutomatedSelection = stagePins.DisableAutomatedSelection
		}
		if stagePins.PreferredCrossFamily != nil {
			merged.PreferredCrossFamily = stagePins.PreferredCrossFamily
		}
		if stagePins.RequestedTier != "" {
			merged.RequestedTier = stagePins.RequestedTier
		}
	}
	return &merged
}

// BuildScrubbedEnv creates a closed env -i map containing strictly allowlisted non-secret host variables
// plus adapter overrides, guaranteeing zero host credential inheritance.
func BuildScrubbedEnv(allowlist []string, overrides map[string]string, hostEnviron []string) (map[string]string, error) {
	hostMap := make(map[string]string, len(hostEnviron))
	for _, entry := range hostEnviron {
		k, v, ok := strings.Cut(entry, "=")
		if ok {
			hostMap[k] = v
		}
	}
	out := make(map[string]string)
	for _, k := range allowlist {
		if config.IsForbiddenEnvVar(k) {
			return nil, contracts.NewContractError(contracts.ErrCodeSecretPolicyViolation, "policy", false, fmt.Sprintf("credential var %q refused in worker env allowlist", k), contracts.CorrelationIDs{})
		}
		if val, ok := hostMap[k]; ok {
			out[k] = val
		}
	}
	for k, v := range overrides {
		if config.IsForbiddenEnvVar(k) {
			return nil, contracts.NewContractError(contracts.ErrCodeSecretPolicyViolation, "policy", false, fmt.Sprintf("credential var %q refused in worker env overrides", k), contracts.CorrelationIDs{})
		}
		out[k] = v
	}
	if _, ok := out["PATH"]; !ok {
		out["PATH"] = "/usr/local/bin:/usr/bin:/bin"
	}
	return out, nil
}

func deriveDecisionID(req contracts.PolicyEvaluationRequest) string {
	sum := sha256.Sum256([]byte(req.TaskID + ":" + req.StageID + ":" + req.Phase))
	return "pol_" + hex.EncodeToString(sum[:8])
}

package onboarding

import (
	"fmt"
	"time"

	"delegate/internal/agent"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/store"
)

// ActivationRequest describes an explicit human review action on an onboarded agent, adapter, permission profile, or skill.
type ActivationRequest struct {
	AgentID           string
	FingerprintID     string
	SkillProposalID   string
	AdapterProposalID string
	Action            contracts.ActivationAction
	RequestedTier     contracts.PermissionTier
	AllowNetwork      bool
	Approve           bool   // true -> APPROVED, false -> REJECTED
	ReviewedBy        string // Must be an explicit human reviewer ("human_tty" or operator username), never "llm_session" or "auto".
	Rationale         string
	Now               time.Time
}

// ReviewAndRecordActivation enforces human-gated approval for adapter registration, skill activation,
// dispatch enablement, network allowlisting, and permission profile changes.
func ReviewAndRecordActivation(st *store.Store, req ActivationRequest) (contracts.ActivationRecord, error) {
	if st == nil {
		return contracts.ActivationRecord{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "onboarding", false, "store is required", contracts.CorrelationIDs{})
	}
	if req.AgentID == "" || req.Action == "" {
		return contracts.ActivationRecord{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "onboarding", false, "agent_id and action are required", contracts.CorrelationIDs{})
	}
	if req.ReviewedBy == "" || req.ReviewedBy == "auto" || req.ReviewedBy == "llm_session" || req.ReviewedBy == "agent" {
		return contracts.ActivationRecord{}, contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "onboarding", false, "explicit human reviewer identity required; automated/LLM activation is forbidden", contracts.CorrelationIDs{})
	}
	now := req.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}

	var loadedProp *contracts.SkillProposal
	if req.SkillProposalID != "" {
		prop, ok, err := st.GetSkillProposal(req.SkillProposalID)
		if err != nil {
			return contracts.ActivationRecord{}, err
		}
		if !ok {
			return contracts.ActivationRecord{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "onboarding", false, fmt.Sprintf("unknown skill proposal %q", req.SkillProposalID), contracts.CorrelationIDs{})
		}
		loadedProp = &prop
		if req.FingerprintID == "" {
			req.FingerprintID = prop.FingerprintID
		}
	}

	// Check current security eligibility from Phase 4 diagnostics if activating dispatch or network.
	secEligible := false
	if req.FingerprintID != "" {
		if prof, ok, err := st.GetProfile(req.FingerprintID); err == nil && ok {
			evs, _ := st.ListEvidence(req.AgentID, req.FingerprintID, "", false)
			runs, _ := st.ListDiagnosticRuns(req.AgentID, req.FingerprintID)
			adp, _ := agent.Resolve(req.AgentID)
			if liveProf, bErr := diagnostics.BuildProfile(prof.Dimensions, adp, evs, runs, now); bErr == nil {
				if elig, reasons := checkProfileSecurityEligibility(liveProf, evs, now); elig && len(reasons) == 0 {
					secEligible = true
				}
			}
		}
	}

	if req.Approve && (req.Action == contracts.ActionEnableDispatch || req.Action == contracts.ActionAllowNetwork || req.Action == contracts.ActionChangePermissionProfile) && !secEligible {
		return contracts.ActivationRecord{}, contracts.NewContractError(
			contracts.ErrCodePolicyWideningDenied,
			"onboarding",
			false,
			fmt.Sprintf("cannot approve %s: profile fingerprint %q lacks current verified security eligibility", req.Action, req.FingerprintID),
			contracts.CorrelationIDs{},
		)
	}

	status := contracts.ProposalRejected
	if req.Approve {
		status = contracts.ProposalApproved
	}

	// If reviewing a SkillProposal, enforce guardrail verification and update status explicitly.
	if loadedProp != nil {
		prop := *loadedProp
		if req.Approve && !prop.PolicyGuardrailCheckPassed {
			return contracts.ActivationRecord{}, contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "onboarding", false, "cannot approve skill proposal that failed policy guardrails", contracts.CorrelationIDs{})
		}
		prop.Status = status
		prop.Active = req.Approve
		if err := st.SaveSkillProposal(prop); err != nil {
			return contracts.ActivationRecord{}, err
		}
	}

	actID := shortHashID("act", string(req.Action)+"|"+req.AgentID+"|"+req.FingerprintID+"|"+now.UTC().Format(time.RFC3339Nano))
	rec := contracts.ActivationRecord{
		SchemaVersion:            contracts.SchemaActivationRecord,
		ActivationID:             actID,
		AgentID:                  req.AgentID,
		FingerprintID:            req.FingerprintID,
		SkillProposalID:          req.SkillProposalID,
		AdapterProposalID:        req.AdapterProposalID,
		Action:                   req.Action,
		RequestedTier:            req.RequestedTier,
		AllowNetwork:             req.AllowNetwork,
		Status:                   status,
		ReviewedBy:               req.ReviewedBy,
		ReviewedAtUTC:            now.UTC().Format(time.RFC3339),
		Rationale:                req.Rationale,
		SecurityEligibleAtReview: secEligible,
	}
	if err := st.SaveActivationRecord(rec); err != nil {
		return contracts.ActivationRecord{}, err
	}
	return rec, nil
}

func checkProfileSecurityEligibility(prof contracts.CapabilityProfile, evs []contracts.CapabilityEvidence, now time.Time) (bool, []string) {
	var reasons []string
	if prof.QuarantinedSafety {
		reasons = append(reasons, "quarantined_safety")
	}
	if !prof.UnattendedEligible {
		reasons = append(reasons, "unattended_not_eligible")
	}
	latestByCap := map[string]contracts.CapabilityEvidence{}
	for _, ev := range evs {
		if ev.FingerprintID != prof.FingerprintID {
			continue
		}
		if prev, ok := latestByCap[ev.CapabilityKey]; !ok || ev.RecordedAtUTC > prev.RecordedAtUTC {
			latestByCap[ev.CapabilityKey] = ev
		}
	}
	for _, reqCap := range diagnostics.RequiredUnattendedGateKeys {
		ev, ok := latestByCap[reqCap]
		if !ok {
			reasons = append(reasons, "missing_evidence:"+reqCap)
			continue
		}
		if elig, why := diagnostics.CheckSecurityEligibility(ev, prof.Dimensions, now); !elig {
			reasons = append(reasons, reqCap+":"+why)
		}
	}
	return len(reasons) == 0, reasons
}

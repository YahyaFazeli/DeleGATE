package policy_test

import (
	"testing"

	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/policy"
)

func TestPolicyPreFilterPostSelectionAndScrubbedEnv(t *testing.T) {
	cfg := config.Default()
	fpImpl := contracts.ConfigurationFingerprint{AgentID: "codex"}
	fpImplID := fpImpl.ComputeID()
	fpRev := contracts.ConfigurationFingerprint{AgentID: "claude"}
	fpRevID := fpRev.ComputeID()

	// PreFilter denies unverified unattended candidate.
	req := contracts.PolicyEvaluationRequest{
		SchemaVersion:              contracts.SchemaPolicyEvalRequest,
		Phase:                      "pre_filter",
		TaskID:                     "t1",
		StageID:                    "s1",
		RequestedTier:              contracts.TierT1WorkspaceWrite,
		CapabilityEvidenceSnapshot: map[string][]contracts.PermissionTier{fpImplID: {contracts.TierT0ReadOnly}},
		QuotaAndBudgetSnapshot:     contracts.QuotaBudgetSnapshot{MaxConcurrentPool: 2, RemainingWallSec: 60},
	}
	dec := policy.Evaluate(req, cfg, policy.EvalOptions{Unattended: true})
	if dec.Outcome != "deny" {
		t.Fatalf("expected pre_filter deny when T1 unverified, got %s (%v)", dec.Outcome, dec.ReasonCodes)
	}

	// Cross-stage author independence enforcement.
	post := contracts.PolicyEvaluationRequest{
		SchemaVersion:          contracts.SchemaPolicyEvalRequest,
		Phase:                  "post_selection",
		TaskID:                 "t1",
		StageID:                "stg_rev",
		RequestedTier:          contracts.TierT0ReadOnly,
		IndependenceFromStages: []string{"stg_impl"},
		PriorStageFingerprints: map[string]contracts.ConfigurationFingerprint{"stg_impl": fpImpl},
		ProposedSelection:      &contracts.SelectionCandidate{FingerprintID: fpImplID, AgentID: "codex", Model: "m", Effort: "low", WorkerCount: 1},
		CapabilityEvidenceSnapshot: map[string][]contracts.PermissionTier{
			fpImplID: {contracts.TierT0ReadOnly},
			fpRevID:  {contracts.TierT0ReadOnly},
		},
		QuotaAndBudgetSnapshot: contracts.QuotaBudgetSnapshot{MaxConcurrentPool: 2, RemainingWallSec: 60},
	}
	if d := policy.Evaluate(post, cfg, policy.EvalOptions{Unattended: true}); d.Outcome != "deny" {
		t.Fatalf("expected author independence denial when reviewer == implementer")
	}

	// Stage pin overrides task pin cleanly and distinct cross-family reviewer is allowed.
	post.ProposedSelection = &contracts.SelectionCandidate{FingerprintID: fpRevID, AgentID: "claude", Model: "m2", Effort: "low", WorkerCount: 1}
	if d := policy.Evaluate(post, cfg, policy.EvalOptions{Unattended: true}); d.Outcome != "allow" {
		t.Fatalf("expected allow for independent reviewer, got %v", d.ReasonCodes)
	}

	// T3 always requires human_tty approval.
	t3Req := req
	t3Req.RequestedTier = contracts.TierT3Elevated
	if d := policy.Evaluate(t3Req, cfg, policy.EvalOptions{Unattended: true}); d.Outcome != "require_human_approval" {
		t.Fatalf("expected T3 require_human_approval, got %s", d.Outcome)
	}

	// Scrubbed environment strips all host secrets.
	hostEnv := []string{"PATH=/usr/bin", "ANTHROPIC_API_KEY=sk-ant-secret", "GITHUB_TOKEN=ghp_secret", "MY_TOKEN=xyz"}
	scrubbed, err := policy.BuildScrubbedEnv([]string{"PATH"}, map[string]string{"CODEX_HOME": "/tmp/w1"}, hostEnv)
	if err != nil {
		t.Fatal(err)
	}
	if _, leaked := scrubbed["ANTHROPIC_API_KEY"]; leaked {
		t.Fatalf("credential leaked into scrubbed env")
	}
	if _, err := policy.BuildScrubbedEnv([]string{"OPENAI_API_KEY"}, nil, hostEnv); err == nil {
		t.Fatalf("expected secret policy rejection when allowlisting OPENAI_API_KEY")
	}
}

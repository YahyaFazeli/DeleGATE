package selection_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/redact"
	"delegate/internal/selection"
	"delegate/internal/store"
)

func buildTestMockWorker(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "mockworker")
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/mockworker")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build mockworker: %v (%s)", err, string(out))
	}
	return bin
}

func seedVerifiedProfile(t *testing.T, st *store.Store, cfg config.Config, scrubber *redact.Scrubber, mockBin, model, effort string, now time.Time) contracts.FingerprintDimensions {
	t.Helper()
	dims, err := diagnostics.BuildFingerprintDimensions(context.Background(), diagnostics.TargetSpec{
		AgentID:             "mock",
		AgentBinaryOverride: mockBin,
		RequestedModel:      model,
		RequestedEffort:     effort,
		SandboxProvider:     cfg.Isolation.Provider,
		RuntimeID:           cfg.Runtime.DefaultID,
		AuthClass:           contracts.AuthLocal,
	}, cfg, scrubber)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range diagnostics.RequiredUnattendedGateKeys {
		meta, _ := diagnostics.LookupCapabilityMeta(k)
		sup := true
		ev := contracts.CapabilityEvidence{
			SchemaVersion:         contracts.SchemaCapabilityEvidence,
			EvidenceID:            "ev_" + model + "_" + k,
			FingerprintID:         dims.Core.FingerprintID,
			ExtendedFingerprintID: dims.ExtendedFingerprintID,
			AgentID:               "mock",
			Taxonomy:              meta.Taxonomy,
			CapabilityKey:         k,
			Level:                 contracts.LevelVerified,
			Supported:             &sup,
			SuiteID:               "suite_c1_operational_v1",
			SuiteVersion:          "1.0.0",
			SampleN:               3,
			Passes:                3,
			Failures:              0,
			Freshness:             contracts.FreshnessFresh,
			SecuritySensitive:     meta.SecuritySensitive,
			SecurityEligible:      true,
			Scope:                 "verified mock test",
			Limitations:           "synthetic test fixture",
			RecordedAtUTC:         now.Format(time.RFC3339),
			ExpiresAtUTC:          now.Add(30 * 24 * time.Hour).Format(time.RFC3339),
			ArtifactRefs:          []string{},
		}
		if _, err := st.SaveEvidence(ev); err != nil {
			t.Fatal(err)
		}
	}
	return dims
}

func TestSelectionPinsFreshnessExpiryAndCrossStageIndependence(t *testing.T) {
	mockBin := buildTestMockWorker(t)
	cfg := config.Default()
	cfg.Paths.DataDir = filepath.Join(t.TempDir(), "data")
	cfg.Paths.StateDir = filepath.Join(t.TempDir(), "state")
	cfg.Isolation.Provider = contracts.SandboxBwrapOffline
	scrubber := redact.NewScrubber()
	st, err := store.Open(cfg.Paths.DataDir, "repo_sel_1", scrubber)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	implDims := seedVerifiedProfile(t, st, cfg, scrubber, mockBin, "mock-v1", "low", now)
	revDims := seedVerifiedProfile(t, st, cfg, scrubber, mockBin, "mock-rev", "low", now)

	task := contracts.TaskSpec{
		SchemaVersion:   contracts.SchemaTaskSpec,
		TaskID:          "tsk_sel_1",
		ClientRequestID: "req-sel-001",
		RepoRootID:      "repo_sel_1",
		BaseRev:         "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
		Objective:       "Verify deterministic selection",
		Strategy:        contracts.StrategyImplementReview,
		RequestedTier:   contracts.TierT1WorkspaceWrite,
		Budget:          &contracts.BudgetSpec{MaxWallSec: 60, MaxWorkers: 2},
		Stages: []contracts.TaskStageSpec{
			{
				StageID:          "stg_impl",
				StageKind:        contracts.StageImplement,
				DependsOn:        []string{},
				Instructions:     "impl",
				AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "t", Command: "true", TimeoutSec: 5}},
			},
			{
				StageID:                "stg_rev",
				StageKind:              contracts.StageReview,
				DependsOn:              []string{"stg_impl"},
				Instructions:           "review",
				AcceptanceChecks:       []contracts.AcceptanceCheck{},
				IndependenceFromStages: []string{"stg_impl"},
			},
		},
	}

	// 1. Review stage must filter out impl's fingerprint and select distinct model/fingerprint cleanly.
	resRev := selection.Select(context.Background(), cfg, st, scrubber, selection.SelectRequest{
		Task:  task,
		Stage: task.Stages[1],
		Candidates: []selection.CandidateRequest{
			{AgentID: "mock", AgentBinaryOverride: mockBin, Model: "mock-v1", Effort: "low"},
			{AgentID: "mock", AgentBinaryOverride: mockBin, Model: "mock-rev", Effort: "low"},
		},
		PriorStageFingerprints: map[string]contracts.ConfigurationFingerprint{"stg_impl": implDims.Core},
		Unattended:             true,
		Now:                    now,
	})
	if resRev.Error != nil || resRev.Proposal == nil || resRev.Proposal.FingerprintID != revDims.Core.FingerprintID {
		t.Fatalf("expected distinct reviewer fingerprint %s, got err=%v proposal=%+v", revDims.Core.FingerprintID, resRev.Error, resRev.Proposal)
	}
	if len(resRev.Explanation.FilteredOut) == 0 || resRev.Explanation.FilteredOut[0].ReasonCode != "AUTHOR_INDEPENDENCE_VIOLATION" {
		t.Fatalf("expected AUTHOR_INDEPENDENCE_VIOLATION recorded in FilteredOut, got %+v", resRev.Explanation.FilteredOut)
	}

	// 2. Expired evidence strictly blocks unattended eligibility cleanly (no fallback).
	futureNow := now.Add(31 * 24 * time.Hour)
	resExpired := selection.Select(context.Background(), cfg, st, scrubber, selection.SelectRequest{
		Task:       task,
		Stage:      task.Stages[0],
		Candidates: []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, Model: "mock-v1", Effort: "low"}},
		Unattended: true,
		Now:        futureNow,
	})
	if resExpired.Error == nil || len(resExpired.Explanation.FilteredOut) != 1 || resExpired.Explanation.FilteredOut[0].ReasonCode != "EVIDENCE_EXPIRED" {
		t.Fatalf("expected fail-closed EVIDENCE_EXPIRED, got err=%v filtered=%+v", resExpired.Error, resExpired.Explanation.FilteredOut)
	}

	// 3. Unverified external CLI cannot silently pass unattended gate.
	resCodex := selection.Select(context.Background(), cfg, st, scrubber, selection.SelectRequest{
		Task:       task,
		Stage:      task.Stages[0],
		Candidates: []selection.CandidateRequest{{AgentID: "codex"}},
		Unattended: true,
		Now:        now,
	})
	if resCodex.Error == nil || resCodex.Proposal != nil {
		t.Fatalf("expected unverified codex refused in unattended mode")
	}
}

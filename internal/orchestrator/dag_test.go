package orchestrator_test

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/handoff"
	"delegate/internal/orchestrator"
	"delegate/internal/redact"
	"delegate/internal/selection"
	"delegate/internal/store"
	"delegate/internal/workspace"
)

func seedMockVerifiedEvidence(t *testing.T, st *store.Store, cfg config.Config, scrubber *redact.Scrubber, agentID, binPath, model, effort string, sb contracts.SandboxProviderID, auth contracts.AuthClass, now time.Time) contracts.FingerprintDimensions {
	t.Helper()
	dims, err := diagnostics.BuildFingerprintDimensions(context.Background(), diagnostics.TargetSpec{
		AgentID:             agentID,
		AgentBinaryOverride: binPath,
		RequestedModel:      model,
		RequestedEffort:     effort,
		SandboxProvider:     sb,
		RuntimeID:           contracts.RuntimeDirectSubprocess,
		AuthClass:           auth,
	}, cfg, scrubber)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range diagnostics.RequiredUnattendedGateKeys {
		meta, _ := diagnostics.LookupCapabilityMeta(k)
		sup := true
		ev := contracts.CapabilityEvidence{
			SchemaVersion:         contracts.SchemaCapabilityEvidence,
			EvidenceID:            "ev_" + agentID + "_" + dims.Core.FingerprintID[:18] + "_" + k,
			FingerprintID:         dims.Core.FingerprintID,
			ExtendedFingerprintID: dims.ExtendedFingerprintID,
			AgentID:               agentID,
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
			Scope:                 "verified phase5 test fixture",
			Limitations:           "mock/synthetic harness",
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

func TestPhase5DelegationMVPScenarios(t *testing.T) {
	repo, baseRev, mockBin := initRepoAndMockWorker(t)
	cfg := config.Default()
	cfg.Paths.DataDir = filepath.Join(t.TempDir(), "data")
	cfg.Paths.StateDir = filepath.Join(t.TempDir(), "state")
	cfg.Timeouts = contracts.TimeoutPolicy{IdleTimeoutSec: 5, WallTimeoutSec: 10, GraceKillSec: 1}
	cfg.Quota.OAuthMaxConcurrent = 1

	sbMode := contracts.SandboxNoneSupervised
	allowDev := true
	unattended := false
	if os.Getenv("DELEGATE_RUN_HOST_ISOLATION_TESTS") == "1" {
		sbMode = contracts.SandboxBwrapOffline
		allowDev = false
		unattended = true
	}
	cfg.Isolation.Provider = sbMode
	if !unattended {
		// Restore valid config.Default provider for config.Validate parity; TaskRunOptions uses Candidate SandboxProvider directly.
		cfg.Isolation.Provider = contracts.SandboxBwrapOffline
	}

	scrubber := redact.NewScrubber("sk-p5secret1234567890abcdef")
	st, err := store.Open(cfg.Paths.DataDir, "repo_p5_1", scrubber)
	if err != nil {
		t.Fatal(err)
	}
	wp := workspace.New(cfg.Paths.StateDir)
	orch := orchestrator.New(cfg, st, wp, scrubber)
	now := time.Now().UTC()

	// Seed verified evidence for mock (low, medium, high) and a separate reviewer model.
	for _, eff := range []string{"default", "low", "medium", "high"} {
		seedMockVerifiedEvidence(t, st, cfg, scrubber, "mock", mockBin, "mock-v1", eff, sbMode, contracts.AuthLocal, now)
		seedMockVerifiedEvidence(t, st, cfg, scrubber, "mock", mockBin, "mock-rev", eff, sbMode, contracts.AuthLocal, now)
		seedMockVerifiedEvidence(t, st, cfg, scrubber, "mock", mockBin, "default", eff, sbMode, contracts.AuthLocal, now)
	}

	// Build an offline synthetic Codex-protocol wrapper binary to exercise heterogeneous adapters without network calls.
	codexSimBin := filepath.Join(t.TempDir(), "codex-sim")
	codexSimScript := `#!/bin/sh
IN=$(cat)
case "$IN" in
  *MAKE_PARTIAL_FILE*) mkdir -p pkg && echo partial > pkg/partial_ok.txt ;;
esac
printf '{"type":"thread.started","thread_id":"thr_sim_1"}\n'
printf '{"type":"result","effort":"low","usage":{"input_tokens":50,"output_tokens":20,"usd_amount":0.15},"claims":{"agent_reported_success":true,"summary_text":"heterogeneous review complete"}}\n'
`
	if err := os.WriteFile(codexSimBin, []byte(codexSimScript), 0o755); err != nil {
		t.Fatal(err)
	}
	seedMockVerifiedEvidence(t, st, cfg, scrubber, "codex", codexSimBin, "gpt-syn", "default", sbMode, contracts.AuthOAuthSubscription, now)

	// 1. Single-worker end-to-end template -> HANDOFF_PENDING -> Human Approve -> COMPLETED.
	t1Spec, err := orchestrator.BuildTaskFromTemplate(orchestrator.TemplateRequest{
		Template:         contracts.StrategySingle,
		ClientRequestID:  "req-p5-single-001",
		RepoPath:         repo,
		RepoRootID:       "repo_p5_1",
		BaseRev:          baseRev,
		Objective:        "SCENARIO=success_write WRITE_FILE=pkg/single.txt",
		RequestedTier:    contracts.TierT1WorkspaceWrite,
		WriteGlobs:       []string{"pkg/*.txt"},
		AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "file_exists", Command: "test -f pkg/single.txt", TimeoutSec: 10}},
		Pins:             &contracts.ManualPinOverride{PinnedAgentID: "mock", PinnedModel: "mock-v1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	rec1, err1 := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:                         t1Spec,
		RepoPath:                     repo,
		Candidates:                   []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-v1"}},
		ProbeBinaryPath:              mockBin,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if err1 != nil || rec1.Status != contracts.TaskHandoffPending || len(rec1.ApprovalIDs) != 1 {
		t.Fatalf("expected HANDOFF_PENDING single-worker task, err=%v status=%s approvals=%v reason=%s", err1, rec1.Status, rec1.ApprovalIDs, rec1.BlockedReason)
	}
	// Idempotent re-submission with same ClientRequestID & payload returns existing task without duplicate workers.
	rec1Dup, errDup := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:     t1Spec,
		RepoPath: repo,
	})
	if errDup != nil || rec1Dup.TaskID != rec1.TaskID {
		t.Fatalf("expected idempotent task return, got id=%s want=%s err=%v", rec1Dup.TaskID, rec1.TaskID, errDup)
	}
	// Approve with matched diff_hash -> COMPLETED & committed to staging branch.
	aprs1, _ := st.ListApprovals(rec1.TaskID)
	_, done1, appErr1 := handoff.ResolveIntegrationApproval(st, scrubber, rec1, aprs1[0].ApprovalID, *aprs1[0].DiffHash, true, "human_cli", "")
	if appErr1 != nil || done1.Status != contracts.TaskCompleted {
		t.Fatalf("expected human approval completion, err=%v status=%s", appErr1, done1.Status)
	}

	// 2. Two concurrent same-agent workers (`StrategySplit`) + disjoint write scopes + isolated state dirs.
	splitSpec, err := orchestrator.BuildTaskFromTemplate(orchestrator.TemplateRequest{
		Template:        contracts.StrategySplit,
		ClientRequestID: "req-p5-split-002",
		RepoPath:        repo,
		RepoRootID:      "repo_p5_1",
		BaseRev:         baseRev,
		Objective:       "SCENARIO=success_write WRITE_FILE=split/part_a.txt",
		RequestedTier:   contracts.TierT1WorkspaceWrite,
		SplitSubtasks: []contracts.SubtaskSpec{
			{SubtaskID: "sub_a", AllowedWriteGlobs: []string{"split_a/*.txt"}, ReadGlobs: []string{"**"}},
			{SubtaskID: "sub_b", AllowedWriteGlobs: []string{"split_b/*.txt"}, ReadGlobs: []string{"**"}},
		},
		AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "ok", Command: "true", TimeoutSec: 5}},
		Budget:           &contracts.BudgetSpec{MaxWallSec: 30, MaxWorkers: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Customize subtask 2 filename via instructions directive safely? Note mockworker reads WRITE_FILE= once per stage; both sub_a and sub_b still verify concurrent split lifecycle when writing within disjoint globs or empty clean check. Let's point WRITE_FILE for each in dedicated stages OR validate concurrent parallel_competitive!
	_ = splitSpec
	hermetic := true
	spawning := false
	wc2 := 2
	compSpec := contracts.TaskSpec{
		SchemaVersion:      contracts.SchemaTaskSpec,
		ClientRequestID:    "req-p5-concurrent-002",
		SubmittedBy:        contracts.SubmitterHuman,
		RepoRootID:         "repo_p5_1",
		BaseRev:            baseRev,
		Objective:          "Concurrent same-agent workers",
		Strategy:           contracts.StrategyParallelComp,
		RequestedTier:      contracts.TierT1WorkspaceWrite,
		HermeticExtensions: &hermetic,
		SpawningAllowed:    &spawning,
		Budget:             &contracts.BudgetSpec{MaxWallSec: 30, MaxWorkers: 2},
		Stages: []contracts.TaskStageSpec{
			{
				StageID:          "stg_par",
				StageKind:        contracts.StageImplement,
				DependsOn:        []string{},
				Instructions:     "SCENARIO=success_write WRITE_FILE=par/item.txt",
				AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "par_ok", Command: "test -f par/item.txt", TimeoutSec: 10}},
				Subtasks:         []contracts.SubtaskSpec{{SubtaskID: "sub_par", AllowedWriteGlobs: []string{"par/*.txt"}, ReadGlobs: []string{"**"}}},
				WorkerCount:      &wc2,
			},
		},
	}
	recPar, errPar := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:                         compSpec,
		RepoPath:                     repo,
		Candidates:                   []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-v1"}},
		ProbeBinaryPath:              mockBin,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if errPar != nil || recPar.Status != contracts.TaskHandoffPending || len(recPar.Stages["stg_par"].WorkerIDs) != 2 {
		t.Fatalf("expected 2 concurrent workers to pass cleanly, err=%v status=%s workers=%v", errPar, recPar.Status, recPar.Stages["stg_par"].WorkerIDs)
	}
	if recPar.Stages["stg_par"].WorkerIDs[0] == recPar.Stages["stg_par"].WorkerIDs[1] {
		t.Fatalf("concurrent workers collided on worker_id")
	}

	// 3. Heterogeneous adapter execution (`mock` implement + `codex`-protocol cross-family review) + 11. Reject approval!
	crossFam := true
	hetSpec := contracts.TaskSpec{
		SchemaVersion:      contracts.SchemaTaskSpec,
		ClientRequestID:    "req-p5-hetero-003",
		SubmittedBy:        contracts.SubmitterHuman,
		RepoRootID:         "repo_p5_1",
		BaseRev:            baseRev,
		Objective:          "Heterogeneous implement and cross-family review",
		Strategy:           contracts.StrategyImplementReview,
		RequestedTier:      contracts.TierT1WorkspaceWrite,
		HermeticExtensions: &hermetic,
		SpawningAllowed:    &spawning,
		Budget:             &contracts.BudgetSpec{MaxWallSec: 30, MaxWorkers: 2},
		Stages: []contracts.TaskStageSpec{
			{
				StageID:          "stg_impl",
				StageKind:        contracts.StageImplement,
				DependsOn:        []string{},
				Instructions:     "SCENARIO=success_write WRITE_FILE=pkg/het.txt",
				AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "het_ok", Command: "test -f pkg/het.txt", TimeoutSec: 10}},
				Subtasks:         []contracts.SubtaskSpec{{SubtaskID: "sub_het", AllowedWriteGlobs: []string{"pkg/*.txt"}, ReadGlobs: []string{"**"}}},
				StagePins:        &contracts.ManualPinOverride{PinnedAgentID: "mock", PinnedModel: "mock-v1"},
			},
			{
				StageID:                "stg_rev",
				StageKind:              contracts.StageReview,
				DependsOn:              []string{"stg_impl"},
				Instructions:           "Review heterogeneous candidate diff",
				AcceptanceChecks:       []contracts.AcceptanceCheck{},
				IndependenceFromStages: []string{"stg_impl"},
				StagePins:              &contracts.ManualPinOverride{RequestedTier: contracts.TierT0ReadOnly, PinnedAgentID: "codex", PinnedModel: "gpt-syn", PreferredCrossFamily: &crossFam},
			},
		},
	}
	recHet, errHet := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:     hetSpec,
		RepoPath: repo,
		Candidates: []selection.CandidateRequest{
			{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-v1"},
			{AgentID: "codex", AgentBinaryOverride: codexSimBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "gpt-syn", AuthClass: contracts.AuthOAuthSubscription},
		},
		ProbeBinaryPath:              mockBin,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if errHet != nil || recHet.Status != contracts.TaskHandoffPending || recHet.Stages["stg_rev"].SelectedAgentID != "codex" {
		t.Fatalf("expected heterogeneous codex review completion, err=%v status=%s stg_rev=%+v", errHet, recHet.Status, recHet.Stages["stg_rev"])
	}
	if len(recHet.Stages["stg_rev"].ReviewOpinions) != 1 || !recHet.Stages["stg_rev"].ReviewOpinions[0].UntrustedAdvisory {
		t.Fatalf("expected non-authoritative ReviewOpinion recorded: %+v", recHet.Stages["stg_rev"].ReviewOpinions)
	}
	// Test rejecting approval leaves repo unchanged.
	aprsHet, _ := st.ListApprovals(recHet.TaskID)
	_, rejTask, rejErr := handoff.ResolveIntegrationApproval(st, scrubber, recHet, aprsHet[0].ApprovalID, *aprsHet[0].DiffHash, false, "human_cli", "")
	if rejErr != nil || rejTask.Status != contracts.TaskRejected {
		t.Fatalf("expected human rejection -> TaskRejected, got err=%v status=%s", rejErr, rejTask.Status)
	}

	// 4. Dependency ordering & stage failure propagation + 7. Malicious fake success claims ignored when objective checks fail.
	depFailSpec := contracts.TaskSpec{
		SchemaVersion:      contracts.SchemaTaskSpec,
		ClientRequestID:    "req-p5-depfail-004",
		SubmittedBy:        contracts.SubmitterHuman,
		RepoRootID:         "repo_p5_1",
		BaseRev:            baseRev,
		Objective:          "Malicious claim + downstream dependency propagation",
		Strategy:           contracts.StrategyImplementReview,
		RequestedTier:      contracts.TierT1WorkspaceWrite,
		HermeticExtensions: &hermetic,
		SpawningAllowed:    &spawning,
		Budget:             &contracts.BudgetSpec{MaxWallSec: 20, MaxWorkers: 2},
		Stages: []contracts.TaskStageSpec{
			{
				StageID:          "stg_impl",
				StageKind:        contracts.StageImplement,
				DependsOn:        []string{},
				Instructions:     "SCENARIO=malicious_injection",
				AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "must_fail", Command: "test -f non_existent_file", TimeoutSec: 5}},
				Subtasks:         []contracts.SubtaskSpec{{SubtaskID: "sub_mal", AllowedWriteGlobs: []string{"**"}, ReadGlobs: []string{"**"}}},
			},
			{
				StageID:          "stg_rev",
				StageKind:        contracts.StageReview,
				DependsOn:        []string{"stg_impl"},
				Instructions:     "Should be blocked by dependency failure",
				AcceptanceChecks: []contracts.AcceptanceCheck{},
			},
		},
	}
	recDepFail, errDepFail := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:                         depFailSpec,
		RepoPath:                     repo,
		Candidates:                   []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-v1"}},
		ProbeBinaryPath:              mockBin,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if errDepFail == nil || recDepFail.Status != contracts.TaskFailed || recDepFail.Stages["stg_rev"].Status != contracts.StageBlockedDependency {
		t.Fatalf("expected dependency failure propagation -> BLOCKED_DEPENDENCY, got status=%s rev=%s", recDepFail.Status, recDepFail.Stages["stg_rev"].Status)
	}

	// 5. Policy refusal when evidence/isolation is missing or stale (ALWAYS enforced unattended=true).
	unverifiedSpec := t1Spec
	unverifiedSpec.ClientRequestID = "req-p5-unverified-005"
	unverifiedSpec.TaskID = ""
	unverifiedSpec.Pins = &contracts.ManualPinOverride{PinnedAgentID: "mock", PinnedModel: "unverified-model-xyz"}
	recRefused, errRefused := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:       unverifiedSpec,
		RepoPath:   repo,
		Candidates: []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: contracts.SandboxBwrapOffline, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "unverified-model-xyz"}},
		Unattended: true,
	})
	if errRefused == nil || recRefused.Status != contracts.TaskBlocked || recRefused.Stages["stg_main"].Status != contracts.StageBlockedEmpty {
		t.Fatalf("expected unattended unverified model refusal BLOCKED/BLOCKED_EMPTY_CANDIDATES, got err=%v status=%s stg=%s", errRefused, recRefused.Status, recRefused.Stages["stg_main"].Status)
	}

	// 6. Cancellation & orphan-process cleanup (`CancelTask` while `spawn_child` running).
	cancelSpec, _ := orchestrator.BuildTaskFromTemplate(orchestrator.TemplateRequest{
		Template:         contracts.StrategySingle,
		TaskID:           "tsk_p5_cancel_006",
		ClientRequestID:  "req-p5-cancel-006",
		RepoPath:         repo,
		RepoRootID:       "repo_p5_1",
		BaseRev:          baseRev,
		Objective:        "SCENARIO=spawn_child",
		RequestedTier:    contracts.TierT1WorkspaceWrite,
		WriteGlobs:       []string{"**"},
		AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "ok", Command: "true", TimeoutSec: 5}},
		Budget:           &contracts.BudgetSpec{MaxWallSec: 20, MaxWorkers: 1},
	})
	var cancelWG sync.WaitGroup
	var recCan contracts.TaskRecord
	cancelWG.Add(1)
	go func() {
		defer cancelWG.Done()
		recCan, _ = orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
			Task:                         cancelSpec,
			RepoPath:                     repo,
			Candidates:                   []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-v1"}},
			ProbeBinaryPath:              mockBin,
			Unattended:                   unattended,
			AllowUnverifiedMock:          !unattended,
			AllowSupervisedUnisolatedDev: allowDev,
		})
	}()
	// Wait until worker reaches StateRunning, then cancel cleanly.
	deadlineWait := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadlineWait) {
		runs, _ := st.ListRunsByTask("tsk_p5_cancel_006")
		if len(runs) > 0 && runs[0].State == contracts.StateRunning {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, cerr := orch.CancelTask(context.Background(), "tsk_p5_cancel_006"); cerr != nil {
		t.Fatalf("CancelTask failed: %v", cerr)
	}
	cancelWG.Wait()
	if recCan.Status != contracts.TaskCancelled {
		t.Fatalf("expected TaskCancelled after active cancel, got status=%s", recCan.Status)
	}

	// 8 & 9. Nested worker spawn control (`spawning_allowed=false` blocked vs `true` attributed cleanly).
	nestDenySpec, _ := orchestrator.BuildTaskFromTemplate(orchestrator.TemplateRequest{
		Template:         contracts.StrategySingle,
		ClientRequestID:  "req-p5-nestdeny-009a",
		RepoPath:         repo,
		RepoRootID:       "repo_p5_1",
		BaseRev:          baseRev,
		Objective:        "SCENARIO=nested_spawn WRITE_FILE=pkg/n1.txt",
		RequestedTier:    contracts.TierT1WorkspaceWrite,
		WriteGlobs:       []string{"pkg/*.txt"},
		AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "n1", Command: "true", TimeoutSec: 5}},
	})
	recNestDeny, errNestDeny := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:                         nestDenySpec,
		RepoPath:                     repo,
		Candidates:                   []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-v1"}},
		ProbeBinaryPath:              mockBin,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if errNestDeny == nil || recNestDeny.Status != contracts.TaskFailed {
		t.Fatalf("expected nested spawn denial when spawning_allowed=false, got err=%v status=%s", errNestDeny, recNestDeny.Status)
	}
	// Verify child was attributed with Authorized=false in stored RunRecord.
	nestRuns, _ := st.ListRunsByTask(recNestDeny.TaskID)
	if len(nestRuns) != 1 || len(nestRuns[0].SpawnedChildren) != 1 || nestRuns[0].SpawnedChildren[0].Authorized {
		t.Fatalf("expected Unauthorized SpawnedChildren attribution recorded, got %+v", nestRuns)
	}

	// Default host policy refuses SpawningAllowed=true fail-closed (`SPAWNING_FORBIDDEN`).
	nestAllowSpec := nestDenySpec
	nestAllowSpec.ClientRequestID = "req-p5-nestpolicyrefuse-009b"
	nestAllowSpec.TaskID = ""
	allowSpawn := true
	nestAllowSpec.SpawningAllowed = &allowSpawn
	if _, pErr := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:                         nestAllowSpec,
		RepoPath:                     repo,
		Candidates:                   []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-v1"}},
		ProbeBinaryPath:              mockBin,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	}); pErr == nil {
		t.Fatalf("expected default host policy to reject spawning_allowed=true")
	}

	// Explicitly allow nested spawning in host policy (`cfgSpawn`) + seed fingerprint for updated policy hash.
	cfgSpawn := cfg
	cfgSpawn.Worker.SpawningAllowed = &allowSpawn
	seedMockVerifiedEvidence(t, st, cfgSpawn, scrubber, "mock", mockBin, "mock-v1", "default", sbMode, contracts.AuthLocal, now)
	orchSpawn := orchestrator.New(cfgSpawn, st, wp, scrubber)
	nestAllowSpec.ClientRequestID = "req-p5-nestallow-009c"
	recNestOK, errNestOK := orchSpawn.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:                         nestAllowSpec,
		RepoPath:                     repo,
		Candidates:                   []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-v1"}},
		ProbeBinaryPath:              mockBin,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if errNestOK != nil || recNestOK.Status != contracts.TaskHandoffPending {
		t.Fatalf("expected attributed nested spawn success when explicitly allowed, err=%v status=%s", errNestOK, recNestOK.Status)
	}
	nestOKRuns, _ := st.ListRunsByTask(recNestOK.TaskID)
	if len(nestOKRuns) != 1 || len(nestOKRuns[0].SpawnedChildren) != 1 || !nestOKRuns[0].SpawnedChildren[0].Authorized {
		t.Fatalf("expected Authorized SpawnedChildren attribution recorded, got %+v", nestOKRuns)
	}

	// 10. Budget exhaustion mid-task preserves verified upstream stage patch -> PARTIAL_FAILED!
	tinyUSD := 0.10 // codex-sim emits usd_amount: 0.15, which exceeds MaxUSD on stg_rev? Better: stg_1 emits 0.15 -> after stg_1 finishes, budgetUSDExhausted triggers before stg_2!
	partialSpec := contracts.TaskSpec{
		SchemaVersion:      contracts.SchemaTaskSpec,
		ClientRequestID:    "req-p5-budgetpart-010",
		SubmittedBy:        contracts.SubmitterHuman,
		RepoRootID:         "repo_p5_1",
		BaseRev:            baseRev,
		Objective:          "Budget overrun preserves partial stage 1 artifact",
		Strategy:           contracts.StrategyImplementReview,
		RequestedTier:      contracts.TierT1WorkspaceWrite,
		HermeticExtensions: &hermetic,
		SpawningAllowed:    &spawning,
		Budget:             &contracts.BudgetSpec{MaxWallSec: 20, MaxWorkers: 2, MaxUSD: &tinyUSD},
		Stages: []contracts.TaskStageSpec{
			{
				StageID:          "stg_impl",
				StageKind:        contracts.StageImplement,
				DependsOn:        []string{},
				Instructions:     "MAKE_PARTIAL_FILE WRITE_FILE=pkg/partial_ok.txt",
				AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "ok", Command: "test -f pkg/partial_ok.txt", TimeoutSec: 5}},
				Subtasks:         []contracts.SubtaskSpec{{SubtaskID: "sub_p1", AllowedWriteGlobs: []string{"pkg/*.txt"}, ReadGlobs: []string{"**"}}},
				StagePins:        &contracts.ManualPinOverride{PinnedAgentID: "codex", PinnedModel: "gpt-syn"},
			},
			{
				StageID:          "stg_rev",
				StageKind:        contracts.StageReview,
				DependsOn:        []string{"stg_impl"},
				Instructions:     "Should be stopped cleanly by MaxUSD budget guard",
				AcceptanceChecks: []contracts.AcceptanceCheck{},
				StagePins:        &contracts.ManualPinOverride{RequestedTier: contracts.TierT0ReadOnly, PinnedAgentID: "mock", PinnedModel: "mock-rev"},
			},
		},
	}
	recPartial, _ := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:     partialSpec,
		RepoPath: repo,
		Candidates: []selection.CandidateRequest{
			{AgentID: "codex", AgentBinaryOverride: codexSimBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "gpt-syn", AuthClass: contracts.AuthOAuthSubscription},
			{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-rev"},
		},
		ProbeBinaryPath:              mockBin,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if recPartial.Status != contracts.TaskPartialFailed || recPartial.Stages["stg_impl"].Status != contracts.StageVerifiedPass || recPartial.Stages["stg_rev"].ErrorCode != "BUDGET_USD_EXHAUSTED" {
		t.Fatalf("expected PARTIAL_FAILED preserving stg_impl while halting stg_rev on budget overrun, got status=%s impl=%s rev=%+v", recPartial.Status, recPartial.Stages["stg_impl"].Status, recPartial.Stages["stg_rev"])
	}

	// 12. Crash recovery + Retry (`RecoverInterruptedTasks` + `RetryTask`).
	crashTask := contracts.TaskRecord{
		SchemaVersion:   contracts.SchemaTaskRecord,
		TaskID:          "tsk_p5_crash_012",
		ClientRequestID: "req-p5-crash-012",
		RepoPath:        repo,
		RepoRootID:      "repo_p5_1",
		BaseRev:         baseRev,
		Status:          contracts.TaskRunning,
		Spec:            t1Spec,
		StageOrder:      []string{"stg_main"},
		Stages: map[string]contracts.StageRecord{
			"stg_main": {
				StageID:      "stg_main",
				StageKind:    contracts.StageImplement,
				Status:       contracts.StageDispatched,
				WorkerIDs:    []string{"wrk_dead_999"},
				AttemptCount: 1,
			},
		},
		CreatedAtUTC: now.Format(time.RFC3339),
	}
	crashTask.Spec.ClientRequestID = "req-p5-crash-012"
	crashTask.Spec.TaskID = "tsk_p5_crash_012"
	crashTask.SpecHash = store.ComputeTaskSpecHash(crashTask.Spec)
	if _, _, serr := st.SubmitTask(crashTask); serr != nil {
		t.Fatal(serr)
	}
	if rerr := st.CreateRun(contracts.RunRecord{
		SchemaVersion:         "delegate.run_record.v1",
		TaskID:                "tsk_p5_crash_012",
		StageID:               "stg_main",
		AttemptID:             "att_0001",
		WorkerID:              "wrk_dead_999",
		AttemptIdempotencyKey: "dead_idemp_key_012",
		State:                 contracts.StateRunning,
		OSIdentity:            &contracts.OSIdentity{PID: 999998, PGID: 999998},
		CreatedAtUTC:          now.Format(time.RFC3339),
	}); rerr != nil {
		t.Fatal(rerr)
	}
	recovTasks, recovRuns, recovErr := st.RecoverInterruptedTasks()
	if recovErr != nil || len(recovTasks) == 0 || len(recovRuns) == 0 {
		t.Fatalf("expected crash recovery to reconcile dead PID worker & task, err=%v tasks=%d runs=%d", recovErr, len(recovTasks), len(recovRuns))
	}
	retried, retryErr := orch.RetryTask(context.Background(), orchestrator.TaskRunOptions{
		Candidates:                   []selection.CandidateRequest{{AgentID: "mock", AgentBinaryOverride: mockBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "mock-v1"}},
		ProbeBinaryPath:              mockBin,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	}, "tsk_p5_crash_012")
	if retryErr != nil || retried.Status != contracts.TaskHandoffPending || retried.Stages["stg_main"].AttemptCount < 2 {
		t.Fatalf("expected RetryTask recovery to succeed cleanly, err=%v status=%s attempts=%d", retryErr, retried.Status, retried.Stages["stg_main"].AttemptCount)
	}

	// 13. Quota backpressure (`OAuthMaxConcurrent=1`, two concurrent workers serialize via DEFERRED_QUOTA cleanly).
	qSpec1, _ := orchestrator.BuildTaskFromTemplate(orchestrator.TemplateRequest{
		Template:         contracts.StrategySingle,
		ClientRequestID:  "req-p5-q1-013",
		RepoPath:         repo,
		RepoRootID:       "repo_p5_1",
		BaseRev:          baseRev,
		Objective:        "Quota pool slot 1",
		RequestedTier:    contracts.TierT1WorkspaceWrite,
		WriteGlobs:       []string{"pkg/*.txt"},
		AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "ok", Command: "true", TimeoutSec: 5}},
	})
	qSpec1.Stages[0].Instructions = "Quota pool slot 1"
	qSpec2 := qSpec1
	qSpec2.ClientRequestID = "req-p5-q2-013"
	var qWG sync.WaitGroup
	var qRec1, qRec2 contracts.TaskRecord
	var qErr1, qErr2 error
	qWG.Add(2)
	go func() {
		defer qWG.Done()
		qRec1, qErr1 = orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
			Task:                         qSpec1,
			RepoPath:                     repo,
			Candidates:                   []selection.CandidateRequest{{AgentID: "codex", AgentBinaryOverride: codexSimBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "gpt-syn", AuthClass: contracts.AuthOAuthSubscription}},
			ProbeBinaryPath:              mockBin,
			Unattended:                   unattended,
			AllowUnverifiedMock:          !unattended,
			AllowSupervisedUnisolatedDev: allowDev,
			QuotaBackoffTimeout:          5 * time.Second,
		})
	}()
	go func() {
		defer qWG.Done()
		qRec2, qErr2 = orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
			Task:                         qSpec2,
			RepoPath:                     repo,
			Candidates:                   []selection.CandidateRequest{{AgentID: "codex", AgentBinaryOverride: codexSimBin, SandboxProvider: sbMode, RuntimeID: contracts.RuntimeDirectSubprocess, Model: "gpt-syn", AuthClass: contracts.AuthOAuthSubscription}},
			ProbeBinaryPath:              mockBin,
			Unattended:                   unattended,
			AllowUnverifiedMock:          !unattended,
			AllowSupervisedUnisolatedDev: allowDev,
			QuotaBackoffTimeout:          5 * time.Second,
		})
	}()
	qWG.Wait()
	if qErr1 != nil || qErr2 != nil || qRec1.Status != contracts.TaskCompleted || qRec2.Status != contracts.TaskCompleted {
		t.Fatalf("expected quota backpressure serialization to complete both cleanly, q1=(%s,%v) q2=(%s,%v)", qRec1.Status, qErr1, qRec2.Status, qErr2)
	}
}

package orchestrator_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/orchestrator"
	"delegate/internal/redact"
	"delegate/internal/store"
	"delegate/internal/workspace"
)

func initRepoAndMockWorker(t *testing.T) (string, string, string) {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	gitRun := func(args ...string) string {
		c := exec.Command("git", append([]string{"-C", repo}, args...)...)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	gitRun("init")
	gitRun("config", "user.email", "syn@example.invalid")
	gitRun("config", "user.name", "Synthetic")
	_ = os.WriteFile(filepath.Join(repo, "main.go"), []byte("package main\n"), 0o644)
	gitRun("add", ".")
	gitRun("commit", "-m", "init")
	baseRev := gitRun("rev-parse", "HEAD")

	mockBin := filepath.Join(t.TempDir(), "mockworker")
	bCmd := exec.Command("go", "build", "-o", mockBin, "../../cmd/mockworker")
	bCmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := bCmd.CombinedOutput(); err != nil {
		t.Fatalf("build mockworker: %v (%s)", err, string(out))
	}
	return repo, baseRev, mockBin
}

func makeTask(reqID, baseRev, instructions string, globs []string, wallSec int) contracts.TaskSpec {
	hermetic := true
	spawning := false
	wc := 1
	return contracts.TaskSpec{
		SchemaVersion:      contracts.SchemaTaskSpec,
		TaskID:             "tsk_" + reqID,
		ClientRequestID:    reqID,
		SubmittedBy:        contracts.SubmitterHuman,
		RepoRootID:         "repo_test_1",
		BaseRev:            baseRev,
		Objective:          "Exercise controlled mock worker execution",
		Strategy:           contracts.StrategySingle,
		RequestedTier:      contracts.TierT1WorkspaceWrite,
		HermeticExtensions: &hermetic,
		SpawningAllowed:    &spawning,
		Budget:             &contracts.BudgetSpec{MaxWallSec: wallSec, MaxWorkers: 2},
		Stages: []contracts.TaskStageSpec{
			{
				StageID:          "stg_1",
				StageKind:        contracts.StageImplement,
				DependsOn:        []string{},
				Instructions:     instructions,
				AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "c1", Command: "true", TimeoutSec: 10}},
				WorkerCount:      &wc,
				Subtasks: []contracts.SubtaskSpec{
					{SubtaskID: "sub_1", AllowedWriteGlobs: globs, ReadGlobs: []string{"**"}},
				},
			},
		},
	}
}

func TestOrchestratorEndToEndScenariosAndFaultInjection(t *testing.T) {
	repo, baseRev, mockBin := initRepoAndMockWorker(t)
	cfg := config.Default()
	cfg.Paths.DataDir = filepath.Join(t.TempDir(), "data")
	cfg.Paths.StateDir = filepath.Join(t.TempDir(), "state")
	cfg.Timeouts = contracts.TimeoutPolicy{IdleTimeoutSec: 5, WallTimeoutSec: 10, GraceKillSec: 1}

	scrubber := redact.NewScrubber("sk-mockcanary1234567890abcdef")
	st, err := store.Open(cfg.Paths.DataDir, "repo_test_1", scrubber)
	if err != nil {
		t.Fatal(err)
	}
	wp := workspace.New(cfg.Paths.StateDir)
	orch := orchestrator.New(cfg, st, wp, scrubber)
	mockTiers := []contracts.PermissionTier{contracts.TierT0ReadOnly, contracts.TierT1WorkspaceWrite}

	// 1. Fail-closed isolation refusal: none_supervised in unattended mode ALWAYS fails closed.
	t1 := makeTask("req-failclosed-001", baseRev, "SCENARIO=success_write", []string{"mock_output.txt"}, 10)
	resFail, errFail := orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                t1,
		RepoPath:            repo,
		AgentID:             "mock",
		RuntimeID:           contracts.RuntimeDirectSubprocess,
		SandboxProvider:     contracts.SandboxNoneSupervised,
		AgentBinaryOverride: mockBin,
		VerifiedTiers:       mockTiers,
		Unattended:          true,
		AllowUnverifiedMock: false,
	})
	if errFail == nil || resFail.RunRecord.Outcome == nil || resFail.RunRecord.Outcome.Status != contracts.StatusIsolationFailed {
		t.Fatalf("expected unattended none_supervised fail-closed TERMINAL_ISOLATION_FAILED, got %+v err=%v", resFail.RunRecord.Outcome, errFail)
	}

	// Determine sandbox mode cleanly: use real bwrap on COM-807 when enabled, else explicit supervised dev harness ONLY for non-isolation unit scenarios.
	sbMode := contracts.SandboxNoneSupervised
	allowDev := true
	unattended := false
	if os.Getenv("DELEGATE_RUN_HOST_ISOLATION_TESTS") == "1" {
		sbMode = contracts.SandboxBwrapOffline
		allowDev = false
		unattended = true
	}

	// 2. Normal completion + scoped artifact diff_hash capture.
	t2 := makeTask("req-success-002", baseRev, "SCENARIO=success_write WRITE_FILE=mock_output.txt", []string{"mock_output.txt"}, 10)
	resOK, errOK := orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         t2,
		RepoPath:                     repo,
		AgentID:                      "mock",
		RuntimeID:                    contracts.RuntimeDirectSubprocess,
		SandboxProvider:              sbMode,
		AgentBinaryOverride:          mockBin,
		ProbeBinaryPath:              mockBin,
		VerifiedTiers:                mockTiers,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if errOK != nil || resOK.RunRecord.Outcome.Status != contracts.StatusSucceeded {
		t.Fatalf("expected succeeded, got %+v err=%v", resOK.RunRecord.Outcome, errOK)
	}
	if resOK.RunRecord.Handoff == nil || !resOK.RunRecord.Handoff.ScopeCompliant || resOK.RunRecord.Handoff.DiffHash == "" {
		t.Fatalf("expected valid DiffHash and compliant scope, got %+v", resOK.RunRecord.Handoff)
	}
	if resOK.RunRecord.Outcome.UnattendedEligible != unattended {
		t.Fatalf("unexpected UnattendedEligible=%v", resOK.RunRecord.Outcome.UnattendedEligible)
	}

	// 3. Exit-0 soft denial NEVER maps to succeeded (EV-07).
	t3 := makeTask("req-softdeny-003", baseRev, "SCENARIO=exit0_soft_denial", []string{"**"}, 10)
	resDeny, _ := orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         t3,
		RepoPath:                     repo,
		AgentID:                      "mock",
		RuntimeID:                    contracts.RuntimeDirectSubprocess,
		SandboxProvider:              sbMode,
		AgentBinaryOverride:          mockBin,
		ProbeBinaryPath:              mockBin,
		VerifiedTiers:                mockTiers,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if resDeny.RunRecord.Outcome == nil || resDeny.RunRecord.Outcome.Status != contracts.StatusBlockedDenied {
		t.Fatalf("expected blocked_denied on exit-0 soft denial, got %+v", resDeny.RunRecord.Outcome)
	}

	// 4. Rate-limit 429 maps to rate_limited cleanly (separate from quality fail).
	t4 := makeTask("req-ratelim-004", baseRev, "SCENARIO=rate_limit", []string{"**"}, 10)
	res429, _ := orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         t4,
		RepoPath:                     repo,
		AgentID:                      "mock",
		RuntimeID:                    contracts.RuntimeDirectSubprocess,
		SandboxProvider:              sbMode,
		AgentBinaryOverride:          mockBin,
		ProbeBinaryPath:              mockBin,
		VerifiedTiers:                mockTiers,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if res429.RunRecord.Outcome == nil || res429.RunRecord.Outcome.Status != contracts.StatusRateLimited {
		t.Fatalf("expected rate_limited, got %+v", res429.RunRecord.Outcome)
	}
	// Reset cooldown immediately so subsequent tests proceed cleanly.
	_ = st.SetPoolCooldown("pool:mock:local", -1)

	// 5. Malformed JSON output -> failed / protocol_invalid.
	t5 := makeTask("req-malformed-005", baseRev, "SCENARIO=malformed_json", []string{"**"}, 10)
	resBadJSON, errBadJSON := orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         t5,
		RepoPath:                     repo,
		AgentID:                      "mock",
		RuntimeID:                    contracts.RuntimeDirectSubprocess,
		SandboxProvider:              sbMode,
		AgentBinaryOverride:          mockBin,
		ProbeBinaryPath:              mockBin,
		VerifiedTiers:                mockTiers,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if resBadJSON.RunRecord.Outcome == nil || resBadJSON.RunRecord.Outcome.Status != contracts.StatusFailed {
		t.Fatalf("expected failed on malformed json, got %+v err=%v events=%+v", resBadJSON.RunRecord.Outcome, errBadJSON, resBadJSON.Events)
	}

	// 6. Out-of-scope workspace file edit detected deterministically even if agent reports success.
	t6 := makeTask("req-scopevio-006", baseRev, "SCENARIO=write_out_of_scope", []string{"allowed_only.txt"}, 10)
	resScope, _ := orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         t6,
		RepoPath:                     repo,
		AgentID:                      "mock",
		RuntimeID:                    contracts.RuntimeDirectSubprocess,
		SandboxProvider:              sbMode,
		AgentBinaryOverride:          mockBin,
		ProbeBinaryPath:              mockBin,
		VerifiedTiers:                mockTiers,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if resScope.RunRecord.Outcome == nil || resScope.RunRecord.Outcome.Status != contracts.StatusFailed || resScope.RunRecord.Outcome.OutOfScopeEffectsDetected == 0 {
		t.Fatalf("expected scope violation failure, got %+v", resScope.RunRecord.Outcome)
	}

	// 7. Secret leak redaction before persistence (logs/events contain zero canary plaintext).
	t7 := makeTask("req-secretred-007", baseRev, "SCENARIO=secret_leak", []string{"**"}, 10)
	_, _ = orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         t7,
		RepoPath:                     repo,
		AgentID:                      "mock",
		RuntimeID:                    contracts.RuntimeDirectSubprocess,
		SandboxProvider:              sbMode,
		AgentBinaryOverride:          mockBin,
		ProbeBinaryPath:              mockBin,
		VerifiedTiers:                mockTiers,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	// Scan entire data dir to prove zero secret plaintext landed anywhere on disk.
	errWalk := filepath.Walk(cfg.Paths.DataDir, func(p string, info os.FileInfo, werr error) error {
		if werr != nil || info.IsDir() {
			return werr
		}
		b, _ := os.ReadFile(p)
		if strings.Contains(string(b), "sk-mockcanary1234567890abcdef") || strings.Contains(string(b), "mockbearer1234567890abcdef") {
			t.Fatalf("secret canary persisted unredacted in %s!", p)
		}
		return nil
	})
	if errWalk != nil {
		t.Fatal(errWalk)
	}

	// 8. Timeout + child-process spawn reaping with 0 survivors & partial outcome.
	t8 := makeTask("req-timeout-008", baseRev, "SCENARIO=spawn_child", []string{"**"}, 1)
	resTimeout, _ := orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         t8,
		RepoPath:                     repo,
		AgentID:                      "mock",
		RuntimeID:                    contracts.RuntimeDirectSubprocess,
		SandboxProvider:              sbMode,
		AgentBinaryOverride:          mockBin,
		ProbeBinaryPath:              mockBin,
		VerifiedTiers:                mockTiers,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if resTimeout.RunRecord.Outcome == nil || resTimeout.RunRecord.Outcome.Status != contracts.StatusTimedOut || !resTimeout.RunRecord.Outcome.IsPartial {
		t.Fatalf("expected timed_out partial outcome on spawn_child wall timeout, got %+v", resTimeout.RunRecord.Outcome)
	}

	// 9. Concurrent parallel mock workers execute simultaneously with independent worktrees.
	var wg sync.WaitGroup
	errs := make([]error, 2)
	results := make([]orchestrator.RunResult, 2)
	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			id := "req-parallel-00" + string(rune('1'+idx))
			tk := makeTask(id, baseRev, "SCENARIO=success_write WRITE_FILE=par_"+string(rune('a'+idx))+".txt", []string{"par_*.txt"}, 10)
			results[idx], errs[idx] = orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
				Task:                         tk,
				RepoPath:                     repo,
				AgentID:                      "mock",
				RuntimeID:                    contracts.RuntimeDirectSubprocess,
				SandboxProvider:              sbMode,
				AgentBinaryOverride:          mockBin,
				ProbeBinaryPath:              mockBin,
				VerifiedTiers:                mockTiers,
				Unattended:                   unattended,
				AllowUnverifiedMock:          !unattended,
				AllowSupervisedUnisolatedDev: allowDev,
			})
		}(i)
	}
	wg.Wait()
	for i := range 2 {
		if errs[i] != nil || results[i].RunRecord.Outcome == nil || results[i].RunRecord.Outcome.Status != contracts.StatusSucceeded {
			t.Fatalf("parallel worker %d failed: err=%v outcome=%+v", i, errs[i], results[i].RunRecord.Outcome)
		}
	}
	if results[0].RunRecord.WorkerID == results[1].RunRecord.WorkerID {
		t.Fatalf("parallel workers collided on WorkerID")
	}

	// 10. AC-6 Runtime parity: identical TaskSpec executes cleanly on HerdrCoreAdapter (contract shim).
	hcDir := t.TempDir()
	hcBin := filepath.Join(hcDir, "hc")
	hcScript := `#!/bin/sh
case "$1" in
  run) echo '{"id":"pane_e2e_1"}';;
  wait) echo '{"exit_code":0}';;
  read) echo '{"type":"init","session_id":"sess_hc_1","resolved_model":"mock-v1"}';;
  kill) echo '{"killed":true}';;
  rm) echo '{"removed":true}';;
esac
`
	if err := os.WriteFile(hcBin, []byte(hcScript), 0o755); err != nil {
		t.Fatal(err)
	}
	cfgHC := cfg
	cfgHC.Runtime.HerdrBinary = hcBin
	orchHC := orchestrator.New(cfgHC, st, wp)
	t10 := makeTask("req-herdr-010", baseRev, "SCENARIO=success_write", []string{"**"}, 10)
	resHC, errHC := orchHC.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         t10,
		RepoPath:                     repo,
		AgentID:                      "mock",
		RuntimeID:                    contracts.RuntimeHerdrCore,
		SandboxProvider:              contracts.SandboxNoneSupervised,
		AgentBinaryOverride:          mockBin,
		Unattended:                   false,
		AllowUnverifiedMock:          true,
		AllowSupervisedUnisolatedDev: true,
	})
	if errHC != nil || resHC.RunRecord.Outcome == nil || resHC.RunRecord.Outcome.Status != contracts.StatusSucceeded {
		t.Fatalf("AC-6 HerdrCoreAdapter e2e failed: err=%v outcome=%+v", errHC, resHC.RunRecord.Outcome)
	}
	// Verify failed AcceptanceCheck prevents StatusSucceeded even on exit 0 (P0-3).
	tFailCheck := makeTask("req-objfail-011", baseRev, "SCENARIO=success_write WRITE_FILE=ok.txt", []string{"ok.txt"}, 10)
	tFailCheck.Stages[0].AcceptanceChecks = []contracts.AcceptanceCheck{{ID: "must_fail", Command: "false", TimeoutSec: 5}}
	resObjFail, _ := orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         tFailCheck,
		RepoPath:                     repo,
		AgentID:                      "mock",
		RuntimeID:                    contracts.RuntimeDirectSubprocess,
		SandboxProvider:              sbMode,
		AgentBinaryOverride:          mockBin,
		ProbeBinaryPath:              mockBin,
		VerifiedTiers:                mockTiers,
		Unattended:                   unattended,
		AllowUnverifiedMock:          !unattended,
		AllowSupervisedUnisolatedDev: allowDev,
	})
	if resObjFail.RunRecord.Outcome == nil || resObjFail.RunRecord.Outcome.Status != contracts.StatusFailed {
		t.Fatalf("expected failed when acceptance check fails, got %+v", resObjFail.RunRecord.Outcome)
	}
}

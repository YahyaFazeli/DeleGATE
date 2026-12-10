// Package orchestrator implements C2 Orchestrator Application Service coordinating single-worker execution:
// C3 Policy Gate -> Global QuotaPool Lease -> C7 Workspace Provisioner -> C6 IsolationProvider + B1..B5 Canaries ->
// C4 AgentAdapter -> C5 RuntimeAdapter -> Artifact Harvest & Objective Checks -> Outcome Reconciliation -> Cleanup.
package orchestrator

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/isolation"
	"delegate/internal/policy"
	"delegate/internal/redact"
	devruntime "delegate/internal/runtime"
	"delegate/internal/store"
	"delegate/internal/workspace"
)

// RunOptions parameterizes one controlled worker attempt execution.
type RunOptions struct {
	Task                         contracts.TaskSpec
	RepoPath                     string
	AgentID                      string
	Model                        string
	Effort                       string
	AuthClass                    contracts.AuthClass
	RuntimeID                    contracts.RuntimeID
	SandboxProvider              contracts.SandboxProviderID
	AgentBinaryOverride          string
	ProbeBinaryPath              string
	VerifiedTiers                []contracts.PermissionTier
	Unattended                   bool
	AllowUnverifiedMock          bool
	AllowSupervisedUnisolatedDev bool
	HumanTTYApprovedT3           bool

	// Phase 5 optional fields used by DAG / subtask / escalation / selection orchestration:
	StageIndex                int
	SubtaskID                 string
	AttemptID                 string
	AllowedWriteGlobsOverride []string
	StageInstructionsOverride string
	FingerprintOverride       *contracts.ConfigurationFingerprint
	QuotaBackoffTimeout       time.Duration
}

// RunResult summarizes a completed or refused Phase 3 worker run.
type RunResult struct {
	RunRecord contracts.RunRecord
	Events    []contracts.WorkerEventEnvelope
	Error     error
}

// Service wires orthogonal planes without introducing upward dependencies.
type Service struct {
	cfg       config.Config
	store     *store.Store
	workspace *workspace.Provisioner
	scrubber  *redact.Scrubber
	seqGen    atomic.Int64
}

// New constructs an Orchestrator Service for repoRootID.
func New(cfg config.Config, st *store.Store, wp *workspace.Provisioner, scrubbers ...*redact.Scrubber) *Service {
	sc := redact.NewScrubber()
	if len(scrubbers) > 0 && scrubbers[0] != nil {
		sc = scrubbers[0]
	}
	return &Service{cfg: cfg, store: st, workspace: wp, scrubber: sc}
}

// ExecuteSingleWorker executes Phase 3's end-to-end single-worker path fail-closed.
func (s *Service) ExecuteSingleWorker(ctx context.Context, opts RunOptions) (RunResult, error) {
	if err := opts.Task.Validate(); err != nil {
		return RunResult{Error: err}, err
	}
	taskID := opts.Task.TaskID
	if taskID == "" {
		taskID = opts.Task.ClientRequestID
	}
	stage := opts.Task.Stages[0]
	if opts.StageIndex >= 0 && opts.StageIndex < len(opts.Task.Stages) {
		stage = opts.Task.Stages[opts.StageIndex]
	}
	subtaskID := opts.SubtaskID
	if subtaskID == "" {
		subtaskID = "default"
	}
	stageWriteGlobs := opts.AllowedWriteGlobsOverride
	if len(stageWriteGlobs) == 0 && len(stage.Subtasks) > 0 {
		if opts.SubtaskID == "" {
			subtaskID = stage.Subtasks[0].SubtaskID
			stageWriteGlobs = stage.Subtasks[0].AllowedWriteGlobs
		} else {
			for _, sub := range stage.Subtasks {
				if sub.SubtaskID == opts.SubtaskID {
					stageWriteGlobs = sub.AllowedWriteGlobs
					break
				}
			}
		}
	}

	effPins := policy.MergePins(opts.Task.Pins, stage.StagePins)
	if opts.RuntimeID == "" {
		if effPins != nil && effPins.PinnedRuntimeID != "" {
			opts.RuntimeID = effPins.PinnedRuntimeID
		} else {
			opts.RuntimeID = s.cfg.Runtime.DefaultID
		}
	}
	if opts.SandboxProvider == "" {
		opts.SandboxProvider = s.cfg.Isolation.Provider
	}
	if opts.AgentID == "" {
		if effPins != nil && effPins.PinnedAgentID != "" {
			opts.AgentID = effPins.PinnedAgentID
		} else {
			opts.AgentID = "mock"
		}
	}
	if opts.Model == "" {
		if effPins != nil && effPins.PinnedModel != "" {
			opts.Model = effPins.PinnedModel
		} else {
			opts.Model = "default"
		}
	}
	if opts.Effort == "" {
		if effPins != nil && effPins.PinnedEffort != "" {
			opts.Effort = effPins.PinnedEffort
		} else {
			opts.Effort = "default"
		}
	}
	if opts.AuthClass == "" {
		opts.AuthClass = contracts.AuthLocal
	}

	adp, err := agent.Resolve(opts.AgentID)
	if err != nil {
		return RunResult{Error: err}, err
	}
	binPath := opts.AgentBinaryOverride
	if binPath == "" {
		binPath = s.cfg.AgentBinaries[opts.AgentID]
	}
	fp := contracts.ConfigurationFingerprint{
		SchemaVersion:         contracts.SchemaConfigFingerprint,
		AgentID:               opts.AgentID,
		AgentVersion:          "0.3.0",
		BinaryDigest:          "unknown",
		RequestedModel:        opts.Model,
		ResolvedModel:         "unknown",
		RequestedEffort:       opts.Effort,
		EffectiveEffortSignal: "unknown",
		ExecutionMode:         contracts.ModeHeadless,
		PermissionProfileHash: policy.PolicyDigest(s.cfg),
		SandboxProvider:       opts.SandboxProvider,
		RuntimeID:             opts.RuntimeID,
		OSKernel:              runtime.GOOS + "/" + runtime.GOARCH,
		ExtensionSetHash:      "empty",
		AuthClass:             opts.AuthClass,
	}
	if opts.FingerprintOverride != nil {
		fp = *opts.FingerprintOverride
	}
	fpID := fp.ComputeID()

	workerID := newID("wrk")
	attemptID := opts.AttemptID
	if attemptID == "" {
		attemptID = "att_0001"
	}
	idempKey := computeIdempotencyKey(taskID, stage.StageID, subtaskID, attemptID, fpID, opts.Task.BaseRev)
	nowStr := time.Now().UTC().Format(time.RFC3339)

	rec := contracts.RunRecord{
		SchemaVersion:         "delegate.run_record.v1",
		TaskID:                taskID,
		StageID:               stage.StageID,
		SubtaskID:             subtaskID,
		AttemptID:             attemptID,
		WorkerID:              workerID,
		AttemptIdempotencyKey: idempKey,
		State:                 contracts.StateQueued,
		RuntimeID:             opts.RuntimeID,
		SandboxProvider:       opts.SandboxProvider,
		Fingerprint:           fp,
		CreatedAtUTC:          nowStr,
		UpdatedAtUTC:          nowStr,
	}
	if err := s.store.CreateRun(rec); err != nil {
		return RunResult{RunRecord: rec, Error: err}, err
	}

	var result RunResult
	result.RunRecord = rec

	emit := func(evType contracts.EventType, payload map[string]any) {
		seq := int(s.seqGen.Add(1))
		ev := contracts.WorkerEventEnvelope{
			SchemaVersion: contracts.SchemaWorkerEvent,
			EventID:       newID("evt"),
			Seq:           seq,
			TimestampUTC:  time.Now().UTC().Format(time.RFC3339Nano),
			Correlation: contracts.CorrelationIDs{
				TaskID:        taskID,
				StageID:       stage.StageID,
				AttemptID:     attemptID,
				WorkerID:      workerID,
				FingerprintID: fpID,
			},
			EventType: evType,
			Payload:   payload,
		}
		if redactedEv, aerr := s.store.AppendEvent(ev); aerr == nil {
			result.Events = append(result.Events, redactedEv)
		}
	}

	// Step 1 & 2: C3 Policy Gate evaluation (pre_filter / post_selection).
	maxPool := s.cfg.Quota.APIKeyMaxConcurrent
	accountLabel := "api_key"
	switch opts.AuthClass {
	case contracts.AuthOAuthSubscription:
		maxPool = s.cfg.Quota.OAuthMaxConcurrent
		accountLabel = "oauth_subscription"
	case contracts.AuthLocal, contracts.AuthNone:
		accountLabel = "local"
	}
	poolID := "pool:" + opts.AgentID + ":" + accountLabel
	qSnap, err := s.store.QuotaSnapshot(poolID, maxPool, s.cfg.Timeouts.WallTimeoutSec)
	if err != nil {
		return result, err
	}
	capSnapshot := map[string][]contracts.PermissionTier{}
	if len(opts.VerifiedTiers) > 0 {
		capSnapshot[fpID] = opts.VerifiedTiers
	}
	polReq := contracts.PolicyEvaluationRequest{
		SchemaVersion:      contracts.SchemaPolicyEvalRequest,
		Phase:              "post_selection",
		TaskID:             taskID,
		StageID:            stage.StageID,
		RequestedTier:      opts.Task.RequestedTier,
		SubmittedBy:        opts.Task.SubmittedBy,
		HermeticExtensions: opts.Task.HermeticExtensions,
		SpawningAllowed:    opts.Task.SpawningAllowed,
		TaskPins:           opts.Task.Pins,
		StagePins:          stage.StagePins,
		ProposedSelection: &contracts.SelectionCandidate{
			FingerprintID: fpID,
			AgentID:       opts.AgentID,
			Model:         opts.Model,
			Effort:        opts.Effort,
			WorkerCount:   1,
		},
		CapabilityEvidenceSnapshot: capSnapshot,
		QuotaAndBudgetSnapshot:     qSnap,
	}
	evalOpts := policy.EvalOptions{
		Unattended:          opts.Unattended,
		AllowUnverifiedMock: opts.AllowUnverifiedMock,
		HumanTTYApprovedT3:  opts.HumanTTYApprovedT3,
	}
	if opts.HumanTTYApprovedT3 {
		evalOpts.ApprovedBy = "human_tty"
	}
	dec := policy.Evaluate(polReq, s.cfg, evalOpts)
	if dec.Outcome == "deny" && slices.Contains(dec.ReasonCodes, "QUOTA_POOL_SATURATED") && opts.QuotaBackoffTimeout > 0 {
		rec.State = contracts.StateDeferredQuota
		_ = s.store.UpdateRun(rec)
		emit(contracts.EventStateTransition, map[string]any{"state": contracts.StateDeferredQuota, "pool": poolID, "reason": "QUOTA_POOL_SATURATED"})
		deadline := time.Now().Add(opts.QuotaBackoffTimeout)
		for dec.Outcome == "deny" && slices.Contains(dec.ReasonCodes, "QUOTA_POOL_SATURATED") && time.Now().Before(deadline) {
			timer := time.NewTimer(100 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
			case <-timer.C:
			}
			if ctx.Err() != nil {
				break
			}
			qSnap, _ = s.store.QuotaSnapshot(poolID, maxPool, s.cfg.Timeouts.WallTimeoutSec)
			polReq.QuotaAndBudgetSnapshot = qSnap
			dec = policy.Evaluate(polReq, s.cfg, evalOpts)
		}
	}
	_ = s.store.AppendDecision(dec)
	emit(contracts.EventPolicyGate, map[string]any{"outcome": dec.Outcome, "reasons": dec.ReasonCodes, "tier": dec.EnforcedTier})
	if dec.Outcome != "allow" {
		rec.State = contracts.StateAbortedPolicy
		rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusBlockedDenied, contracts.FailPolicyBlocked, contracts.AttrPolicy, nil, nil)
		_ = s.store.UpdateRun(rec)
		result.RunRecord = rec
		return result, contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "policy", false, fmt.Sprintf("policy denied dispatch: %v", dec.ReasonCodes), contracts.CorrelationIDs{WorkerID: workerID})
	}

	// Derive effective allowed_write_globs strictly from post-policy dec.EnforcedTier (P1-3).
	var allowedWriteGlobs []string
	if dec.EnforcedTier == contracts.TierT0ReadOnly {
		allowedWriteGlobs = []string{}
	} else if len(stageWriteGlobs) > 0 {
		allowedWriteGlobs = stageWriteGlobs
	} else {
		allowedWriteGlobs = []string{"**"}
	}

	// Step 3: Acquire QuotaPool lease BEFORE allocating worktrees/envelopes (with optional backpressure wait).
	lease, qerr := s.acquireQuotaWithBackoff(ctx, poolID, opts.AgentID, accountLabel, workerID, maxPool, time.Duration(s.cfg.Timeouts.WallTimeoutSec)*time.Second, opts.QuotaBackoffTimeout, &rec, emit)
	if qerr != nil {
		rec.State = contracts.StateDeferredQuota
		_ = s.store.UpdateRun(rec)
		result.RunRecord = rec
		return result, qerr
	}
	defer func() { _ = s.store.ReleaseQuotaLease(lease.LeaseID) }()

	rec.State = contracts.StateAcquiringResources
	_ = s.store.UpdateRun(rec)

	// Step 4: C7 Provision dedicated per-worker git worktree (NOT a security sandbox).
	provReq := contracts.WorkspaceProvisionRequest{
		SchemaVersion:       contracts.SchemaWorkspaceProvision,
		WorkspaceID:         newID("ws"),
		WorkerID:            workerID,
		TaskID:              taskID,
		RepoPath:            opts.RepoPath,
		RepoRootID:          opts.Task.RepoRootID,
		BaseRev:             opts.Task.BaseRev,
		IsolationMode:       "git_worktree_rw",
		ExcludedSecretGlobs: s.cfg.Worker.ExcludedSecrets,
	}
	wsRes, err := s.workspace.Provision(provReq)
	if err != nil {
		rec.State = contracts.StateTerminalFailed
		rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusFailed, contracts.FailProcessError, contracts.AttrHarness, nil, nil)
		_ = s.store.UpdateRun(rec)
		result.RunRecord = rec
		return result, err
	}
	rec.WorkspacePath = wsRes.WorkspacePath
	defer func() {
		_ = s.workspace.Cleanup(opts.RepoPath, taskID, workerID, true)
	}()

	// Step 5: C6 IsolationProvider Create + Verify Canaries B1..B5 (fail-closed!).
	rec.State = contracts.StateVerifyingIsolation
	_ = s.store.UpdateRun(rec)

	var isoProvider isolation.Provider
	var envHandle contracts.IsolationEnvelopeHandle
	unattendedEligible := false

	if opts.SandboxProvider == contracts.SandboxNoneSupervised {
		if opts.Unattended || !opts.AllowSupervisedUnisolatedDev {
			isoErr := contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, "none_supervised rejected: unattended execution requires verified IsolationProvider", contracts.CorrelationIDs{WorkerID: workerID})
			rec.State = contracts.StateTerminalIsolationFailed
			rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusIsolationFailed, contracts.FailIsolationUnavailable, contracts.AttrEnvironment, nil, nil)
			_ = s.store.UpdateRun(rec)
			result.RunRecord = rec
			return result, isoErr
		}
		envHandle = contracts.IsolationEnvelopeHandle{
			EnvelopeID:       newID("env"),
			WorkerID:         workerID,
			ProviderType:     contracts.SandboxNoneSupervised,
			Tier:             dec.EnforcedTier,
			HostWorkingDir:   wsRes.WorkspacePath,
			TargetWorkingDir: wsRes.WorkspacePath,
			ActiveState:      "unisolated_supervised_dev",
		}
	} else {
		isoProvider, err = isolation.NewProvider(opts.SandboxProvider)
		if err != nil {
			rec.State = contracts.StateTerminalIsolationFailed
			rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusIsolationFailed, contracts.FailIsolationUnavailable, contracts.AttrEnvironment, nil, nil)
			_ = s.store.UpdateRun(rec)
			result.RunRecord = rec
			return result, err
		}
		wsMode := "ro"
		if dec.EnforcedTier != contracts.TierT0ReadOnly {
			wsMode = "rw"
		}
		isoReq := contracts.IsolationCreateRequest{
			SchemaVersion:      contracts.SchemaIsolationLifecycle,
			EnvelopeID:         newID("env"),
			WorkerID:           workerID,
			ProviderPreference: opts.SandboxProvider,
			Tier:               dec.EnforcedTier,
			WorkspaceMount:     contracts.MountSpec{HostPath: wsRes.WorkspacePath, ContainerPath: "/workspace", Mode: wsMode},
			WorkerHomeDir:      wsRes.PerWorkerHomePath,
			WorkerTmpDir:       wsRes.PerWorkerTmpPath,
			WorkerCacheDir:     wsRes.PerWorkerCachePath,
			NetworkMode:        contracts.NetworkNone,
			EnvAllowlist:       s.cfg.EnvAllowlist,
			ContainerImage:     s.cfg.Isolation.ContainerImage,
			CPULimit:           s.cfg.Isolation.CPULimit,
			MemoryLimit:        s.cfg.Isolation.MemoryLimit,
			PIDsLimit:          s.cfg.Isolation.PIDsLimit,
			FailClosed:         true,
		}
		envHandle, err = isoProvider.Create(ctx, isoReq)
		if err != nil {
			rec.State = contracts.StateTerminalIsolationFailed
			rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusIsolationFailed, contracts.FailIsolationUnavailable, contracts.AttrEnvironment, nil, nil)
			_ = s.store.UpdateRun(rec)
			result.RunRecord = rec
			return result, err
		}
		defer func() { _ = isoProvider.Destroy(context.Background(), envHandle) }()

		probeBin := opts.ProbeBinaryPath
		if probeBin == "" && strings.Contains(binPath, "mockworker") {
			probeBin = binPath
		}
		vRes, vErr := isoProvider.Verify(ctx, &envHandle, probeBin)
		emit(contracts.EventIsolationCanary, map[string]any{"provider": envHandle.ProviderType, "passed": vRes.OverallPassed, "probes": vRes.Probes})
		if vErr != nil || !vRes.OverallPassed {
			rec.State = contracts.StateTerminalIsolationFailed
			rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusIsolationFailed, contracts.FailIsolationUnavailable, contracts.AttrEnvironment, nil, nil)
			_ = s.store.UpdateRun(rec)
			result.RunRecord = rec
			return result, vErr
		}
		unattendedEligible = true
	}

	// Step 6: Build ImmutableExecutionContext, AgentInvocationSpec, scrubbed env, and WrappedCommand.
	execCtx := contracts.ImmutableExecutionContext{
		SchemaVersion:      contracts.SchemaExecutionContext,
		TaskID:             taskID,
		StageID:            stage.StageID,
		SubtaskID:          subtaskID,
		AttemptID:          attemptID,
		WorkerID:           workerID,
		BaseRev:            opts.Task.BaseRev,
		FingerprintID:      fpID,
		RequestedAgentID:   opts.AgentID,
		RequestedModel:     opts.Model,
		RequestedEffort:    opts.Effort,
		ExecutionMode:      contracts.ModeHeadless,
		RuntimeID:          opts.RuntimeID,
		Tier:               dec.EnforcedTier,
		WorkspacePath:      envHandle.TargetWorkingDir,
		WorkerHomeDir:      wsRes.PerWorkerHomePath,
		WorkerTmpDir:       wsRes.PerWorkerTmpPath,
		WorkerCacheDir:     wsRes.PerWorkerCachePath,
		AllowedWriteGlobs:  allowedWriteGlobs,
		HermeticExtensions: *opts.Task.HermeticExtensions,
		SpawningAllowed:    *opts.Task.SpawningAllowed,
	}
	stageInstr := stage.Instructions
	if opts.StageInstructionsOverride != "" {
		stageInstr = opts.StageInstructionsOverride
	}
	promptPayload := contracts.WorkerPromptPayload{
		ProtocolHeader:   agent.BuildProtocolHeader(execCtx),
		TaskInstructions: stageInstr,
	}
	rec.ContainerName = envHandle.ContainerName

	invBin := binPath
	var extraRO []contracts.MountSpec
	if isoProvider != nil && binPath != "" && filepath.IsAbs(binPath) {
		containerBin := "/delegate-bin/" + filepath.Base(binPath)
		extraRO = append(extraRO, contracts.MountSpec{HostPath: binPath, ContainerPath: containerBin, Mode: "ro"})
		invBin = containerBin
	}
	inv, err := adp.BuildInvocation(execCtx, promptPayload, invBin)
	if err != nil {
		rec.State = contracts.StateTerminalFailed
		rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusFailed, contracts.FailProcessError, contracts.AttrHarness, nil, nil)
		_ = s.store.UpdateRun(rec)
		result.RunRecord = rec
		return result, err
	}

	scrubbedEnv, err := policy.BuildScrubbedEnv(s.cfg.EnvAllowlist, inv.EnvOverrides, os.Environ())
	if err != nil {
		rec.State = contracts.StateTerminalFailed
		rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusFailed, contracts.FailPolicyBlocked, contracts.AttrPolicy, nil, nil)
		_ = s.store.UpdateRun(rec)
		result.RunRecord = rec
		return result, err
	}

	var wrapped contracts.WrappedCommand
	if isoProvider != nil {
		wrapped, err = isoProvider.Wrap(envHandle, inv, scrubbedEnv, extraRO)
		if err != nil {
			rec.State = contracts.StateTerminalIsolationFailed
			rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusIsolationFailed, contracts.FailIsolationUnavailable, contracts.AttrEnvironment, nil, nil)
			_ = s.store.UpdateRun(rec)
			result.RunRecord = rec
			return result, err
		}
	} else {
		wrapped = contracts.WrappedCommand{
			Argv:       inv.Argv,
			WorkingDir: wsRes.WorkspacePath,
			Env:        scrubbedEnv,
		}
	}

	// Step 7: C5 RuntimeAdapter Spawn + Concurrent Streaming + Watchdogs + Reap.
	rtAdapter, err := s.selectRuntime(opts.RuntimeID)
	if err != nil {
		rec.State = contracts.StateTerminalFailed
		rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusFailed, contracts.FailProcessError, contracts.AttrHarness, nil, nil)
		_ = s.store.UpdateRun(rec)
		result.RunRecord = rec
		return result, err
	}

	rec.State = contracts.StateDispatching
	_ = s.store.UpdateRun(rec)

	spawnReq := contracts.RuntimeSpawnRequest{
		SchemaVersion:         contracts.SchemaRuntimeSpawn,
		WorkerID:              workerID,
		AttemptIdempotencyKey: idempKey,
		Mode:                  "headless",
		WrappedArgv:           wrapped.Argv,
		WorkingDir:            wrapped.WorkingDir,
		ScrubbedEnv:           wrapped.Env,
		StdinBytes:            inv.StdinPayload,
		TimeoutPolicy:         s.cfg.Timeouts,
	}
	if opts.Task.Budget != nil && opts.Task.Budget.MaxWallSec > 0 && opts.Task.Budget.MaxWallSec < spawnReq.TimeoutPolicy.WallTimeoutSec {
		spawnReq.TimeoutPolicy.WallTimeoutSec = opts.Task.Budget.MaxWallSec
	}

	proc, err := rtAdapter.Spawn(ctx, spawnReq)
	if err != nil {
		rec.State = contracts.StateTerminalFailed
		rec.Outcome = s.buildFailureOutcome(workerID, attemptID, fp, contracts.StatusFailed, contracts.FailProcessError, contracts.AttrHarness, nil, nil)
		_ = s.store.UpdateRun(rec)
		result.RunRecord = rec
		return result, err
	}

	osID := proc.OSIdentity()
	rec.OSIdentity = &osID
	rec.State = contracts.StateRunning
	_ = s.store.UpdateRun(rec)
	emit(contracts.EventStateTransition, map[string]any{"state": rec.State, "pid": osID.PID, "pgid": osID.PGID})

	// Monitor durable TaskRecord cancellation flag while running so external `delegate task cancel` reaps cleanly.
	watchCtx, stopWatch := context.WithCancel(ctx)
	defer stopWatch()
	go func() {
		tk := time.NewTicker(120 * time.Millisecond)
		defer tk.Stop()
		for {
			select {
			case <-watchCtx.Done():
				return
			case <-tk.C:
				if taskRec, ok, gerr := s.store.GetTask(taskID); gerr == nil && ok && taskRec.CancelRequested {
					_, _ = rtAdapter.CancelAndReap(context.Background(), proc, contracts.RuntimeCancelRequest{
						SchemaVersion: contracts.SchemaRuntimeCancel,
						WorkerID:      workerID,
						Reason:        "user_cancel",
						GraceKillSec:  s.cfg.Timeouts.GraceKillSec,
					})
					return
				}
			}
		}
	}()

	var stdoutBuf, stderrBuf strings.Builder
	for ev := range proc.Events() {
		switch ev.Stream {
		case "stdout":
			stdoutBuf.WriteString(ev.ChunkText)
			stdoutBuf.WriteByte('\n')
			emit(contracts.EventStdoutRedacted, map[string]any{"line": ev.ChunkText})
		case "stderr":
			stderrBuf.WriteString(ev.ChunkText)
			stderrBuf.WriteByte('\n')
			emit(contracts.EventStderrRedacted, map[string]any{"line": ev.ChunkText})
		}
	}

	reapRes, waitErr := proc.Wait(ctx)
	if isoProvider != nil {
		_ = isoProvider.Destroy(context.Background(), envHandle)
	}
	if tr, ok, gerr := s.store.GetTask(taskID); gerr == nil && ok && tr.CancelRequested {
		reapRes.ExitReason = "cancelled"
	}

	_, _, _ = s.store.SaveArtifact("stdout_"+workerID+".log", []byte(stdoutBuf.String()), true)
	_, _, _ = s.store.SaveArtifact("stderr_"+workerID+".log", []byte(stderrBuf.String()), true)

	rec.State = contracts.StateCollectingArtifacts
	_ = s.store.UpdateRun(rec)

	isPartial := reapRes.ExitReason == "wall_timeout" || reapRes.ExitReason == "idle_timeout" || reapRes.ExitReason == "cancelled" || reapRes.ExitReason == "runtime_lost"
	handoff, patchBytes, hErr := s.workspace.HarvestArtifact(taskID, stage.StageID, workerID, wsRes.WorkspacePath, opts.Task.BaseRev, allowedWriteGlobs, s.scrubber, isPartial)
	if hErr != nil {
		rec.Handoff = &handoff
	} else {
		_, _, _ = s.store.SaveArtifact(handoff.PatchArtifactID+".patch", patchBytes, true)
		rec.Handoff = &handoff
	}

	// Step 8: Outcome reconciliation + independent objective AcceptanceChecks (P0-3).
	rec.State = contracts.StateEvaluatingOutcome
	exitForParse := -1
	if reapRes.RawExitCode != nil {
		exitForParse = *reapRes.RawExitCode
	}
	parsed := adp.ParseOutcome(exitForParse, []byte(stdoutBuf.String()), []byte(stderrBuf.String()))
	for _, dn := range parsed.DenialsDetected {
		emit(contracts.EventToolDenial, map[string]any{"tool": dn.Tool, "reason": dn.Reason, "raw_code": dn.RawCode})
	}
	spawningAllowed := opts.Task.SpawningAllowed != nil && *opts.Task.SpawningAllowed
	if len(parsed.SpawnedChildren) > 0 {
		attributed := make([]contracts.SpawnedChildAttribution, 0, len(parsed.SpawnedChildren))
		for _, ch := range parsed.SpawnedChildren {
			ch.ParentWorkerID = workerID
			ch.TaskID = taskID
			ch.StageID = stage.StageID
			ch.Authorized = spawningAllowed
			attributed = append(attributed, ch)
		}
		rec.SpawnedChildren = attributed
		emit(contracts.EventPolicyGate, map[string]any{
			"nested_spawn_count":   len(attributed),
			"spawning_allowed":     spawningAllowed,
			"attributed_child_ids": len(attributed),
		})
		if !spawningAllowed {
			rec.Handoff.ProtocolViolation = true
			rec.Handoff.OutOfScopeEffects += len(attributed)
			rec.Handoff.ScopeCompliant = false
		}
	}

	// Run objective AcceptanceChecks inside an isolated T0 boundary when available before allowing StatusSucceeded.
	if hErr == nil && len(stage.AcceptanceChecks) > 0 && reapRes.ExitReason == "exited" && reapRes.RawExitCode != nil && *reapRes.RawExitCode == 0 && len(parsed.DenialsDetected) == 0 && parsed.ParsedOK && !parsed.RateLimitDetected {
		checks := s.runObjectiveChecks(ctx, stage.AcceptanceChecks, isoProvider, envHandle, wsRes, scrubbedEnv)
		rec.Handoff.ObjectiveChecks = checks
	}

	var objChecks []contracts.CheckResult
	if rec.Handoff != nil {
		objChecks = rec.Handoff.ObjectiveChecks
	}
	outcome := reconcileOutcome(workerID, attemptID, fp, reapRes, waitErr, parsed, rec.Handoff, hErr, len(stage.AcceptanceChecks) > 0, unattendedEligible)
	if outcome.Status == contracts.StatusRateLimited {
		_ = s.store.SetPoolCooldown(poolID, time.Duration(s.cfg.Quota.CooldownSeconds)*time.Second)
	}

	rec.Outcome = &outcome
	rec.State = terminalStateForStatus(outcome.Status)
	rec.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	_ = s.store.UpdateRun(rec)
	emit(contracts.EventStateTransition, map[string]any{"state": rec.State, "status": outcome.Status})
	result.RunRecord = rec

	if err := outcome.Validate(objChecks...); err != nil {
		return result, err
	}
	return result, waitErrIfFatal(waitErr, outcome)
}

// runObjectiveChecks executes Stage AcceptanceChecks deterministically over the harvested workspace.
func (s *Service) runObjectiveChecks(
	ctx context.Context,
	specs []contracts.AcceptanceCheck,
	isoProvider isolation.Provider,
	workerEnv contracts.IsolationEnvelopeHandle,
	wsRes contracts.WorkspaceProvisionResult,
	scrubbedEnv map[string]string,
) []contracts.CheckResult {
	results := make([]contracts.CheckResult, 0, len(specs))
	ds := devruntime.NewDirectSubprocess(s.cfg.Worker.MaxOutputBytes)
	for _, sp := range specs {
		tSec := sp.TimeoutSec
		if tSec <= 0 {
			tSec = 60
		}
		argv := []string{"/bin/sh", "-c", sp.Command}
		workDir := wsRes.WorkspacePath
		envMap := scrubbedEnv
		if isoProvider != nil {
			checkEnv := workerEnv
			checkEnv.ContainerName = workerEnv.ContainerName + "-chk-" + sanitizeCheckID(sp.ID)
			checkEnv.WorkspaceMount.Mode = "ro"
			if wrapped, err := isoProvider.Wrap(checkEnv, contracts.AgentInvocationSpec{
				SchemaVersion: contracts.SchemaAgentInvocation,
				Argv:          argv,
				EnvOverrides:  map[string]string{},
			}, scrubbedEnv, nil); err == nil {
				argv = wrapped.Argv
				workDir = wrapped.WorkingDir
				envMap = wrapped.Env
			}
			defer func(ce contracts.IsolationEnvelopeHandle) {
				dCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				_ = isoProvider.Destroy(dCtx, ce)
				cancel()
			}(checkEnv)
		}

		start := time.Now()
		proc, err := ds.Spawn(ctx, contracts.RuntimeSpawnRequest{
			SchemaVersion:         contracts.SchemaRuntimeSpawn,
			WorkerID:              workerEnv.WorkerID + "_chk_" + sp.ID,
			AttemptIdempotencyKey: workerEnv.EnvelopeID + ":" + sp.ID,
			Mode:                  "headless",
			WrappedArgv:           argv,
			WorkingDir:            workDir,
			ScrubbedEnv:           envMap,
			TimeoutPolicy:         contracts.TimeoutPolicy{IdleTimeoutSec: tSec, WallTimeoutSec: tSec, GraceKillSec: 2},
		})
		if err != nil {
			results = append(results, contracts.CheckResult{ID: sp.ID, Status: "failed", ExitCode: -1, DurationMS: time.Since(start).Milliseconds()})
			continue
		}
		for range proc.Events() {
		}
		reap, werr := proc.Wait(ctx)
		code := -1
		if reap.RawExitCode != nil {
			code = *reap.RawExitCode
		}
		st := "failed"
		if werr == nil && reap.ExitReason == "exited" && code == 0 {
			st = "passed"
		}
		results = append(results, contracts.CheckResult{ID: sp.ID, Status: st, ExitCode: code, DurationMS: time.Since(start).Milliseconds()})
	}
	return results
}

func sanitizeCheckID(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "0"
	}
	return b.String()
}

func (s *Service) selectRuntime(id contracts.RuntimeID) (devruntime.Adapter, error) {
	switch id {
	case contracts.RuntimeDirectSubprocess:
		return devruntime.NewDirectSubprocess(s.cfg.Worker.MaxOutputBytes), nil
	case contracts.RuntimeHerdrCore:
		return devruntime.NewHerdrCoreAdapter(s.cfg.Runtime.HerdrBinary, s.cfg.Runtime.MaxSyncSec), nil
	default:
		return nil, contracts.NewContractError(contracts.ErrCodeRuntimeUnavailable, "runtime", false, fmt.Sprintf("unknown runtime_id %q", id), contracts.CorrelationIDs{})
	}
}

func (s *Service) buildFailureOutcome(workerID, attemptID string, fp contracts.ConfigurationFingerprint, st contracts.TerminalStatus, fc contracts.FailureClass, attr contracts.Attribution, rawExit *int, diffHash *string) *contracts.WorkerTerminalOutcome {
	return &contracts.WorkerTerminalOutcome{
		SchemaVersion:             contracts.SchemaWorkerTerminalOutcome,
		WorkerID:                  workerID,
		AttemptID:                 attemptID,
		Status:                    st,
		FailureClass:              &fc,
		Attribution:               &attr,
		RawExitCode:               rawExit,
		ModelResolution:           contracts.ModelResolution{Requested: fp.RequestedModel, Configured: fp.RequestedModel, Observed: fp.ResolvedModel},
		EffortResolution:          contracts.EffortResolution{Requested: fp.RequestedEffort, Observed: fp.EffectiveEffortSignal},
		ObservedSessionID:         "unknown",
		DenialCount:               0,
		DiffHash:                  diffHash,
		Usage:                     contracts.UsageSnapshot{InputTokens: contracts.UnknownInt(), OutputTokens: contracts.UnknownInt(), CachedTokens: contracts.UnknownInt(), USDAmount: contracts.UnknownFloat(), Source: "unknown"},
		OutOfScopeEffectsDetected: 0,
		UnattendedEligible:        false,
	}
}

func reconcileOutcome(
	workerID, attemptID string,
	fp contracts.ConfigurationFingerprint,
	reap contracts.RuntimeReapResult,
	waitErr error,
	parsed contracts.ParsedAgentOutcome,
	handoff *contracts.ArtifactPatchHandoff,
	harvestErr error,
	hasRequiredChecks bool,
	unattendedEligible bool,
) contracts.WorkerTerminalOutcome {
	var diffHash *string
	outOfScope := 0
	scopeViolated := harvestErr != nil
	secretFlagged := false
	protoViolated := false
	checksFailed := false
	if handoff != nil {
		if handoff.DiffHash != "" {
			dh := handoff.DiffHash
			diffHash = &dh
		}
		outOfScope = handoff.OutOfScopeEffects
		if !handoff.ScopeCompliant {
			scopeViolated = true
		}
		secretFlagged = handoff.SecretScanStatus == "flagged_blocked"
		protoViolated = handoff.ProtocolViolation
		if hasRequiredChecks && len(handoff.ObjectiveChecks) == 0 {
			checksFailed = true
		}
		for _, ch := range handoff.ObjectiveChecks {
			if ch.Status != "passed" {
				checksFailed = true
				break
			}
		}
	} else {
		scopeViolated = true
	}

	out := contracts.WorkerTerminalOutcome{
		SchemaVersion:     contracts.SchemaWorkerTerminalOutcome,
		WorkerID:          workerID,
		AttemptID:         attemptID,
		RawExitCode:       reap.RawExitCode,
		ObservedSessionID: parsed.ObservedSessionID,
		ModelResolution: contracts.ModelResolution{
			Requested:  fp.RequestedModel,
			Configured: fp.RequestedModel,
			Observed:   parsed.ObservedResolvedModel,
		},
		EffortResolution: contracts.EffortResolution{
			Requested: fp.RequestedEffort,
			Observed:  parsed.ObservedEffortSignal,
		},
		DenialCount:               len(parsed.DenialsDetected),
		DiffHash:                  diffHash,
		Usage:                     parsed.Usage,
		OutOfScopeEffectsDetected: outOfScope,
		UnattendedEligible:        unattendedEligible,
	}

	setFail := func(st contracts.TerminalStatus, partial bool, fc contracts.FailureClass, attr contracts.Attribution) {
		out.Status = st
		out.IsPartial = partial
		out.FailureClass = &fc
		out.Attribution = &attr
	}

	switch {
	case reap.ExitReason == "wall_timeout":
		setFail(contracts.StatusTimedOut, true, contracts.FailTimeoutWall, contracts.AttrHarness)
	case reap.ExitReason == "idle_timeout":
		setFail(contracts.StatusTimedOut, true, contracts.FailTimeoutIdle, contracts.AttrHarness)
	case reap.ExitReason == "cancelled":
		setFail(contracts.StatusCancelled, true, contracts.FailCancelled, contracts.AttrHarness)
	case reap.ExitReason == "runtime_lost":
		setFail(contracts.StatusLost, true, contracts.FailWorkerLost, contracts.AttrHarness)
	case waitErr != nil || reap.SurvivingDescendants > 0:
		setFail(contracts.StatusFailed, false, contracts.FailProcessError, contracts.AttrHarness)
	case outOfScope > 0 || scopeViolated || secretFlagged || protoViolated:
		setFail(contracts.StatusFailed, false, contracts.FailScopeViolation, contracts.AttrPolicy)
	case parsed.RateLimitDetected:
		setFail(contracts.StatusRateLimited, false, contracts.FailProviderRateLimited, contracts.AttrQuota)
	case len(parsed.DenialsDetected) > 0:
		setFail(contracts.StatusBlockedDenied, false, contracts.FailAgentSoftDenied, contracts.AttrPolicy)
	case !parsed.ParsedOK:
		setFail(contracts.StatusFailed, false, contracts.FailProtocolInvalid, contracts.AttrHarness)
	case reap.RawExitCode == nil:
		out.Status = contracts.StatusUnknown
	case *reap.RawExitCode != 0:
		setFail(contracts.StatusFailed, false, contracts.FailProcessError, contracts.AttrModelTask)
	case checksFailed:
		setFail(contracts.StatusFailed, false, contracts.FailObjectiveCheckFailed, contracts.AttrModelTask)
	default:
		out.Status = contracts.StatusSucceeded
	}
	return out
}

func terminalStateForStatus(st contracts.TerminalStatus) contracts.WorkerState {
	switch st {
	case contracts.StatusSucceeded:
		return contracts.StateTerminalSucceeded
	case contracts.StatusBlockedDenied:
		return contracts.StateTerminalBlockedDenied
	case contracts.StatusRateLimited:
		return contracts.StateTerminalRateLimited
	case contracts.StatusTimedOut:
		return contracts.StateTerminalTimedOut
	case contracts.StatusCancelled:
		return contracts.StateTerminalCancelled
	case contracts.StatusLost:
		return contracts.StateTerminalLost
	case contracts.StatusIsolationFailed:
		return contracts.StateTerminalIsolationFailed
	default:
		return contracts.StateTerminalFailed
	}
}

func computeIdempotencyKey(taskID, stageID, subtaskID, attemptID, fpID, baseRev string) string {
	sum := sha256.Sum256([]byte(taskID + "|" + stageID + "|" + subtaskID + "|" + attemptID + "|" + fpID + "|" + baseRev))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func newID(prefix string) string {
	var buf [8]byte
	_, _ = rand.Read(buf[:])
	return fmt.Sprintf("%s_%d_%s", prefix, time.Now().UTC().UnixMilli(), hex.EncodeToString(buf[:]))
}

func waitErrIfFatal(waitErr error, out contracts.WorkerTerminalOutcome) error {
	if waitErr != nil && !errors.Is(waitErr, context.Canceled) && out.Status != contracts.StatusTimedOut && out.Status != contracts.StatusCancelled {
		return waitErr
	}
	return nil
}

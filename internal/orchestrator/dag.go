package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"delegate/internal/agent"
	"delegate/internal/contracts"
	"delegate/internal/handoff"
	"delegate/internal/policy"
	"delegate/internal/selection"
)

// TaskRunOptions parameterizes end-to-end Phase 5 multi-stage Task DAG execution.
type TaskRunOptions struct {
	Task                         contracts.TaskSpec
	RepoPath                     string
	Candidates                   []selection.CandidateRequest
	PreferredOrder               []string
	ProbeBinaryPath              string
	Unattended                   bool
	AllowUnverifiedMock          bool
	AllowSupervisedUnisolatedDev bool
	HumanTTYApprovedT3           bool
	RetryAttemptSeqBase          int
	ForceRerunAll                bool
	QuotaBackoffTimeout          time.Duration
}

// acquireQuotaWithBackoff enforces QuotaPool concurrency limits with bounded backoff when QuotaBackoffTimeout > 0.
func (s *Service) acquireQuotaWithBackoff(
	ctx context.Context,
	poolID, agentID, accountLabel, workerID string,
	maxPool int,
	ttl, backoffTimeout time.Duration,
	rec *contracts.RunRecord,
	emit func(contracts.EventType, map[string]any),
) (contracts.QuotaLease, error) {
	lease, err := s.store.AcquireQuotaLease(poolID, agentID, accountLabel, workerID, maxPool, ttl)
	if err == nil || backoffTimeout <= 0 {
		return lease, err
	}
	var ce *contracts.ContractError
	if !errors.As(err, &ce) || ce.Code != contracts.ErrCodeQuotaSaturated {
		return contracts.QuotaLease{}, err
	}

	rec.State = contracts.StateDeferredQuota
	_ = s.store.UpdateRun(*rec)
	emit(contracts.EventStateTransition, map[string]any{
		"state":  contracts.StateDeferredQuota,
		"pool":   poolID,
		"reason": ce.Message,
	})

	deadline := time.Now().Add(backoffTimeout)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return contracts.QuotaLease{}, ctx.Err()
		case <-ticker.C:
			if taskRec, ok, gerr := s.store.GetTask(rec.TaskID); gerr == nil && ok && taskRec.CancelRequested {
				return contracts.QuotaLease{}, context.Canceled
			}
			lease, err = s.store.AcquireQuotaLease(poolID, agentID, accountLabel, workerID, maxPool, ttl)
			if err == nil {
				return lease, nil
			}
		}
	}
	return contracts.QuotaLease{}, err
}

// ComputeStageOrder validates and returns topological order of stages in TaskSpec.
func ComputeStageOrder(spec contracts.TaskSpec) ([]string, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	inDeg := make(map[string]int, len(spec.Stages))
	adj := make(map[string][]string, len(spec.Stages))
	for _, st := range spec.Stages {
		inDeg[st.StageID] = len(st.DependsOn)
		for _, dep := range st.DependsOn {
			adj[dep] = append(adj[dep], st.StageID)
		}
	}
	var queue []string
	for _, st := range spec.Stages {
		if inDeg[st.StageID] == 0 {
			queue = append(queue, st.StageID)
		}
	}
	var order []string
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)
		for _, nxt := range adj[cur] {
			inDeg[nxt]--
			if inDeg[nxt] == 0 {
				queue = append(queue, nxt)
			}
		}
	}
	if len(order) != len(spec.Stages) {
		return nil, contracts.NewContractError(contracts.ErrCodeStageCycle, "orchestrator", false, "stage DAG contains a cycle", contracts.CorrelationIDs{TaskID: spec.TaskID})
	}
	return order, nil
}

// ExecuteTask orchestrates a complete Phase 5 multi-stage TaskSpec DAG end-to-end:
// Validation -> Idempotent TaskRecord -> Stage Selection & Policy Re-validation ->
// Bounded Parallel Workers -> Artifact Conflict & Patch Verification -> Escalation ->
// Human Integration Approval Gate (`HANDOFF_PENDING`) or Safe Partial/Terminal State.
func (s *Service) ExecuteTask(ctx context.Context, opts TaskRunOptions) (contracts.TaskRecord, error) {
	if err := opts.Task.Validate(); err != nil {
		return contracts.TaskRecord{}, err
	}
	if opts.Task.TaskID == "" {
		opts.Task.TaskID = newID("tsk")
	}
	taskID := opts.Task.TaskID
	order, err := ComputeStageOrder(opts.Task)
	if err != nil {
		return contracts.TaskRecord{}, err
	}

	nowStr := time.Now().UTC().Format(time.RFC3339)
	stagesMap := make(map[string]contracts.StageRecord, len(opts.Task.Stages))
	stageIndexByID := make(map[string]int, len(opts.Task.Stages))
	for i, st := range opts.Task.Stages {
		stageIndexByID[st.StageID] = i
		stagesMap[st.StageID] = contracts.StageRecord{
			StageID:   st.StageID,
			StageKind: st.StageKind,
			Status:    contracts.StagePending,
			WorkerIDs: []string{},
		}
	}

	initialRec := contracts.TaskRecord{
		SchemaVersion:   contracts.SchemaTaskRecord,
		TaskID:          taskID,
		ClientRequestID: opts.Task.ClientRequestID,
		RepoPath:        opts.RepoPath,
		RepoRootID:      opts.Task.RepoRootID,
		BaseRev:         opts.Task.BaseRev,
		Status:          contracts.TaskValidating,
		Spec:            opts.Task,
		StageOrder:      order,
		Stages:          stagesMap,
		Totals: contracts.TaskUsageSummary{
			InputTokens:  contracts.UnknownInt(),
			OutputTokens: contracts.UnknownInt(),
			CachedTokens: contracts.UnknownInt(),
			USDAmount:    contracts.UnknownFloat(),
		},
		CreatedAtUTC: nowStr,
		UpdatedAtUTC: nowStr,
	}

	taskRec, dedup, err := s.store.SubmitTask(initialRec)
	if err != nil {
		return contracts.TaskRecord{}, err
	}
	if dedup && opts.RetryAttemptSeqBase == 0 {
		// Contract 01 §3: identical idempotent submission returns existing record without duplicate dispatch.
		switch taskRec.Status {
		case contracts.TaskCompleted, contracts.TaskHandoffPending, contracts.TaskRejected, contracts.TaskCancelled, contracts.TaskRunning:
			return taskRec, nil
		}
	}

	if opts.RetryAttemptSeqBase > 0 {
		// On explicit retry/resume, reset non-passed (or all) stages cleanly to PENDING.
		taskRec.CancelRequested = false
		taskRec.BlockedReason = ""
		taskRec.ErrorCode = ""
		for sid, stg := range taskRec.Stages {
			if opts.ForceRerunAll || stg.Status != contracts.StageVerifiedPass {
				stg.Status = contracts.StagePending
				stg.BlockedReason = ""
				stg.ErrorCode = ""
				taskRec.Stages[sid] = stg
			}
		}
	}

	taskRec.Status = contracts.TaskPlanningStages
	_ = s.store.UpdateTask(taskRec)
	taskRec.Status = contracts.TaskRunning
	_ = s.store.UpdateTask(taskRec)

	taskWallSec := opts.Task.Budget.MaxWallSec
	if taskWallSec <= 0 {
		taskWallSec = s.cfg.Timeouts.WallTimeoutSec
	}
	taskCtx, cancelTask := context.WithTimeout(ctx, time.Duration(taskWallSec)*time.Second)
	defer cancelTask()

	// Semaphore limiting total concurrent workers for this task (Budget.MaxWorkers).
	maxWorkers := opts.Task.Budget.MaxWorkers
	if maxWorkers <= 0 {
		maxWorkers = 1
	}
	workerSem := make(chan struct{}, maxWorkers)

	var mu sync.Mutex
	priorFPs := make(map[string]contracts.ConfigurationFingerprint)
	upstreamHandoffs := make(map[string][]contracts.ArtifactPatchHandoff)
	// Seed prior state if resuming partial task on retry.
	for sid, stg := range taskRec.Stages {
		if stg.Status == contracts.StageVerifiedPass {
			upstreamHandoffs[sid] = append([]contracts.ArtifactPatchHandoff(nil), stg.Handoffs...)
			if len(stg.WorkerIDs) > 0 {
				if rr, ok, _ := s.store.GetRun(stg.WorkerIDs[len(stg.WorkerIDs)-1]); ok {
					priorFPs[sid] = rr.Fingerprint
				}
			}
		}
	}

	taskStart := time.Now()
	var totalInTok, totalOutTok, totalCachedTok int64
	var inKnown, outKnown, cachedKnown, usdKnown bool
	var totalUSD float64
	workersLaunched := taskRec.Totals.WorkersLaunched

	addUsage := func(u contracts.UsageSnapshot) {
		mu.Lock()
		defer mu.Unlock()
		if u.InputTokens.Known {
			totalInTok += u.InputTokens.Value
			inKnown = true
		}
		if u.OutputTokens.Known {
			totalOutTok += u.OutputTokens.Value
			outKnown = true
		}
		if u.CachedTokens.Known {
			totalCachedTok += u.CachedTokens.Value
			cachedKnown = true
		}
		if u.USDAmount.Known {
			totalUSD += u.USDAmount.Value
			usdKnown = true
		}
	}

	budgetUSDExhausted := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return opts.Task.Budget != nil && opts.Task.Budget.MaxUSD != nil && usdKnown && totalUSD >= *opts.Task.Budget.MaxUSD
	}

	for {
		// Propagate dependency failure/block/cancel cleanly across DAG.
		mu.Lock()
		for _, sid := range order {
			stg := taskRec.Stages[sid]
			if stg.Status != contracts.StagePending {
				continue
			}
			spec := opts.Task.Stages[stageIndexByID[sid]]
			blockedDep := ""
			for _, dep := range spec.DependsOn {
				dst := taskRec.Stages[dep].Status
				switch dst {
				case contracts.StageFailed, contracts.StageBlockedEmpty, contracts.StageBlockedDenied,
					contracts.StageBlockedDependency, contracts.StageCancelled, contracts.StageTimedOut, contracts.StageWaitingApproval:
					blockedDep = dep + ":" + string(dst)
				}
				if blockedDep != "" {
					break
				}
			}
			if blockedDep != "" {
				stg.Status = contracts.StageBlockedDependency
				stg.BlockedReason = "upstream dependency blocked (" + blockedDep + ")"
				stg.ErrorCode = "E_DEPENDENCY_BLOCKED"
				stg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
				taskRec.Stages[sid] = stg
			}
		}

		// Collect runnable stages where all dependencies are VERIFIED_PASS.
		var ready []string
		for _, sid := range order {
			stg := taskRec.Stages[sid]
			if stg.Status != contracts.StagePending {
				continue
			}
			spec := opts.Task.Stages[stageIndexByID[sid]]
			allPass := true
			for _, dep := range spec.DependsOn {
				if taskRec.Stages[dep].Status != contracts.StageVerifiedPass {
					allPass = false
					break
				}
			}
			if allPass {
				ready = append(ready, sid)
			}
		}
		curRec, _, _ := s.store.GetTask(taskID)
		cancelReq := curRec.CancelRequested || taskRec.CancelRequested || taskCtx.Err() != nil
		mu.Unlock()

		if len(ready) == 0 {
			break
		}
		if cancelReq {
			mu.Lock()
			for _, sid := range ready {
				stg := taskRec.Stages[sid]
				stg.Status = contracts.StageCancelled
				stg.BlockedReason = "task cancelled or deadline reached prior to stage dispatch"
				stg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
				taskRec.Stages[sid] = stg
			}
			mu.Unlock()
			continue
		}
		if budgetUSDExhausted() {
			mu.Lock()
			for _, sid := range ready {
				stg := taskRec.Stages[sid]
				stg.Status = contracts.StageBlockedDenied
				stg.ErrorCode = "BUDGET_USD_EXHAUSTED"
				stg.BlockedReason = fmt.Sprintf("cumulative task USD budget reached ($%.4f)", totalUSD)
				stg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
				taskRec.Stages[sid] = stg
			}
			mu.Unlock()
			continue
		}

		// Execute runnable DAG wave in parallel.
		var waveWG sync.WaitGroup
		for _, sid := range ready {
			waveWG.Add(1)
			go func(stageID string) {
				defer waveWG.Done()
				stageIdx := stageIndexByID[stageID]
				stageSpec := opts.Task.Stages[stageIdx]

				// Compute max escalation attempts for this stage cleanly.
				maxEsc := 0
				var ladder []string
				if stageSpec.EffortEscalation != nil && stageSpec.EffortEscalation.Enabled && len(stageSpec.EffortEscalation.Ladder) > 0 {
					ladder = stageSpec.EffortEscalation.Ladder
					maxEsc = stageSpec.EffortEscalation.MaxEscalations
					if maxEsc > len(ladder)-1 {
						maxEsc = len(ladder) - 1
					}
				}

				prevFailureSummary := ""
				for escIdx := 0; escIdx <= maxEsc; escIdx++ {
					if budgetUSDExhausted() {
						mu.Lock()
						stg := taskRec.Stages[stageID]
						stg.Status = contracts.StageBlockedDenied
						stg.ErrorCode = "BUDGET_USD_EXHAUSTED"
						stg.BlockedReason = "USD budget exhausted before effort escalation"
						taskRec.Stages[stageID] = stg
						mu.Unlock()
						return
					}

					effortOverride := ""
					effPins := policy.MergePins(opts.Task.Pins, stageSpec.StagePins)
					if len(ladder) > 0 && escIdx < len(ladder) && (effPins == nil || effPins.PinnedEffort == "") {
						effortOverride = ladder[escIdx]
					}

					mu.Lock()
					priorSnap := make(map[string]contracts.ConfigurationFingerprint, len(priorFPs))
					for k, v := range priorFPs {
						priorSnap[k] = v
					}
					var depHandoffs []contracts.ArtifactPatchHandoff
					for _, dep := range stageSpec.DependsOn {
						depHandoffs = append(depHandoffs, upstreamHandoffs[dep]...)
					}
					stg := taskRec.Stages[stageID]
					stg.Status = contracts.StageFilteredCandidates
					if escIdx > 0 {
						stg.Status = contracts.StageEscalatingEffort
						stg.EffortEscalationsUsed = escIdx
					}
					stg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
					taskRec.Stages[stageID] = stg
					_ = s.store.UpdateTask(taskRec)
					mu.Unlock()

					var selRes selection.SelectResult
					selDeadline := time.Now().Add(opts.QuotaBackoffTimeout)
					for {
						selRes = selection.Select(taskCtx, s.cfg, s.store, s.scrubber, selection.SelectRequest{
							Task:                   opts.Task,
							Stage:                  stageSpec,
							EffortOverride:         effortOverride,
							Candidates:             opts.Candidates,
							PriorStageFingerprints: priorSnap,
							Unattended:             opts.Unattended,
							AllowUnverifiedMock:    opts.AllowUnverifiedMock,
							HumanTTYApprovedT3:     opts.HumanTTYApprovedT3,
							PreferredOrder:         opts.PreferredOrder,
						})
						if selRes.PolicyResult.Outcome == "deny" &&
							slices.Contains(selRes.PolicyResult.ReasonCodes, "QUOTA_POOL_SATURATED") &&
							opts.QuotaBackoffTimeout > 0 &&
							time.Now().Before(selDeadline) &&
							taskCtx.Err() == nil {
							select {
							case <-taskCtx.Done():
							case <-time.After(100 * time.Millisecond):
								continue
							}
						}
						break
					}

					if selRes.Error != nil || selRes.PolicyResult.Outcome != "allow" || selRes.Proposal == nil {
						mu.Lock()
						stg := taskRec.Stages[stageID]
						stg.SelectionDecisionID = selRes.Explanation.DecisionRecordID
						if len(selRes.Explanation.CandidatePool) == 0 {
							stg.Status = contracts.StageBlockedEmpty
							stg.ErrorCode = "EMPTY_CANDIDATE_POOL"
							var details []string
							for _, f := range selRes.Explanation.FilteredOut {
								details = append(details, fmt.Sprintf("%s:%s(%s)", f.AgentID, f.ReasonCode, f.Detail))
							}
							stg.BlockedReason = "no eligible candidate: " + strings.Join(details, "; ")
						} else if selRes.PolicyResult.Outcome == "require_human_approval" {
							stg.Status = contracts.StageWaitingApproval
							stg.ErrorCode = "T3_REQUIRES_HUMAN_TTY_APPROVAL"
							stg.BlockedReason = "requires human TTY approval before execution"
						} else {
							stg.Status = contracts.StageBlockedDenied
							stg.ErrorCode = contracts.ErrCodePolicyWideningDenied
							stg.BlockedReason = strings.Join(selRes.PolicyResult.ReasonCodes, ",")
						}
						stg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
						taskRec.Stages[stageID] = stg
						_ = s.store.UpdateTask(taskRec)
						mu.Unlock()
						return
					}

					var chosenAssess selection.CandidateAssessment
					for _, a := range selRes.Assessments {
						if a.FingerprintID == selRes.Proposal.FingerprintID {
							chosenAssess = a
							break
						}
					}

					mu.Lock()
					stg = taskRec.Stages[stageID]
					stg.Status = contracts.StagePolicyRevalidated
					stg.SelectedFingerprintID = selRes.Proposal.FingerprintID
					stg.SelectedAgentID = selRes.Proposal.AgentID
					stg.SelectedModel = selRes.Proposal.Model
					stg.SelectedEffort = selRes.Proposal.Effort
					stg.SelectionDecisionID = selRes.Explanation.DecisionRecordID
					stg.AttemptCount++
					stg.Status = contracts.StageDispatched
					stg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
					if stg.StartedAtUTC == "" {
						stg.StartedAtUTC = stg.UpdatedAtUTC
					}
					attemptNum := stg.AttemptCount + opts.RetryAttemptSeqBase
					taskRec.Stages[stageID] = stg
					_ = s.store.UpdateTask(taskRec)
					mu.Unlock()

					// Prepare worker units (split subtasks, parallel_competitive workers, or single worker).
					type workerUnit struct {
						subtaskID string
						globs     []string
					}
					var units []workerUnit
					if opts.Task.Strategy == contracts.StrategySplit && len(stageSpec.Subtasks) > 0 {
						for _, sub := range stageSpec.Subtasks {
							units = append(units, workerUnit{subtaskID: sub.SubtaskID, globs: sub.AllowedWriteGlobs})
						}
					} else {
						wc := 1
						if stageSpec.WorkerCount != nil && *stageSpec.WorkerCount > 1 {
							wc = *stageSpec.WorkerCount
						}
						var globs []string
						baseSub := "default"
						if len(stageSpec.Subtasks) > 0 {
							baseSub = stageSpec.Subtasks[0].SubtaskID
							globs = stageSpec.Subtasks[0].AllowedWriteGlobs
						}
						for wIdx := 0; wIdx < wc; wIdx++ {
							subName := baseSub
							if wc > 1 {
								subName = fmt.Sprintf("%s_%d", baseSub, wIdx+1)
							}
							units = append(units, workerUnit{subtaskID: subName, globs: globs})
						}
					}

					// Prepare blinded untrusted review context for review/adjudicate stages + escalation context.
					instr := stageSpec.Instructions
					if (stageSpec.StageKind == contracts.StageReview || stageSpec.StageKind == contracts.StageAdjudicate) && len(depHandoffs) > 0 {
						instr = instr + "\n\n" + handoff.FormatUntrustedReviewContext(s.store, depHandoffs, time.Now().UnixNano())
					}
					if prevFailureSummary != "" {
						instr = instr + "\n\n[PREVIOUS_ATTEMPT_FAILURE_SUMMARY (re-run cleanly at higher effort)]:\n" + prevFailureSummary
					}

					unitResults := make([]RunResult, len(units))
					unitErrs := make([]error, len(units))
					var unitWG sync.WaitGroup
					for uIdx, u := range units {
						unitWG.Add(1)
						go func(idx int, unit workerUnit) {
							defer unitWG.Done()
							select {
							case workerSem <- struct{}{}:
								defer func() { <-workerSem }()
							case <-taskCtx.Done():
								unitErrs[idx] = taskCtx.Err()
								return
							}

							mu.Lock()
							workersLaunched++
							mu.Unlock()

							attID := fmt.Sprintf("att_%04d_w%d", attemptNum, idx+1)
							ro := RunOptions{
								Task:                         opts.Task,
								RepoPath:                     opts.RepoPath,
								StageIndex:                   stageIdx,
								SubtaskID:                    unit.subtaskID,
								AttemptID:                    attID,
								AgentID:                      selRes.Proposal.AgentID,
								Model:                        selRes.Proposal.Model,
								Effort:                       selRes.Proposal.Effort,
								AuthClass:                    chosenAssess.Candidate.AuthClass,
								RuntimeID:                    chosenAssess.Candidate.RuntimeID,
								SandboxProvider:              chosenAssess.Candidate.SandboxProvider,
								AgentBinaryOverride:          chosenAssess.Candidate.AgentBinaryOverride,
								ProbeBinaryPath:              opts.ProbeBinaryPath,
								VerifiedTiers:                chosenAssess.VerifiedTiers,
								Unattended:                   opts.Unattended,
								AllowUnverifiedMock:          opts.AllowUnverifiedMock,
								AllowSupervisedUnisolatedDev: opts.AllowSupervisedUnisolatedDev,
								HumanTTYApprovedT3:           opts.HumanTTYApprovedT3,
								AllowedWriteGlobsOverride:    unit.globs,
								StageInstructionsOverride:    instr,
								FingerprintOverride:          &chosenAssess.Dimensions.Core,
								QuotaBackoffTimeout:          opts.QuotaBackoffTimeout,
							}
							res, werr := s.ExecuteSingleWorker(taskCtx, ro)
							unitResults[idx] = res
							unitErrs[idx] = werr
							if res.RunRecord.Outcome != nil {
								addUsage(res.RunRecord.Outcome.Usage)
							}
						}(uIdx, u)
					}
					unitWG.Wait()

					// Evaluate worker results, artifact conflicts, patch validation, and review opinions.
					var waveHandoffs []contracts.ArtifactPatchHandoff
					var waveWorkerIDs []string
					var reviewOps []contracts.ReviewOpinion
					allWorkersSucceeded := true
					canEscalateObjective := false
					anyCancelled := false
					anyTimedOut := false
					anyDenied := false
					var failureNotes []string

					for idx, res := range unitResults {
						if res.RunRecord.WorkerID != "" {
							waveWorkerIDs = append(waveWorkerIDs, res.RunRecord.WorkerID)
						}
						if res.RunRecord.Handoff != nil {
							waveHandoffs = append(waveHandoffs, *res.RunRecord.Handoff)
						}
						out := res.RunRecord.Outcome
						if out == nil || out.Status != contracts.StatusSucceeded {
							allWorkersSucceeded = false
							if out != nil {
								switch out.Status {
								case contracts.StatusCancelled:
									anyCancelled = true
								case contracts.StatusTimedOut:
									anyTimedOut = true
								case contracts.StatusBlockedDenied:
									anyDenied = true
								}
								if out.FailureClass != nil && *out.FailureClass == contracts.FailObjectiveCheckFailed && res.RunRecord.Handoff != nil {
									canEscalateObjective = true
									for _, chk := range res.RunRecord.Handoff.ObjectiveChecks {
										if chk.Status != "passed" {
											failureNotes = append(failureNotes, fmt.Sprintf("check %q failed (exit=%d)", chk.ID, chk.ExitCode))
										}
									}
								} else if out.FailureClass != nil {
									failureNotes = append(failureNotes, string(*out.FailureClass))
								}
							} else if unitErrs[idx] != nil {
								if errors.Is(unitErrs[idx], context.Canceled) {
									anyCancelled = true
								} else if errors.Is(unitErrs[idx], context.DeadlineExceeded) {
									anyTimedOut = true
								}
								failureNotes = append(failureNotes, unitErrs[idx].Error())
							}
						} else if stageSpec.StageKind == contracts.StageReview || stageSpec.StageKind == contracts.StageAdjudicate {
							// Parse review opinion cleanly, always tagged UntrustedAdvisory=true!
							rawLog, _, _ := s.store.ReadArtifact("stdout_" + res.RunRecord.WorkerID + ".log")
							adp, aErr := agent.Resolve(selRes.Proposal.AgentID)
							var parsedReview contracts.ParsedAgentOutcome
							if aErr == nil {
								parsedReview = adp.ParseOutcome(0, rawLog, nil)
							}
							cited := ""
							if len(depHandoffs) > 0 {
								cited = depHandoffs[0].DiffHash
							}
							reviewOps = append(reviewOps, contracts.ReviewOpinion{
								SchemaVersion:      contracts.SchemaReviewOpinion,
								ReviewID:           "rev_" + res.RunRecord.WorkerID,
								StageID:            stageID,
								WorkerID:           res.RunRecord.WorkerID,
								AgentID:            selRes.Proposal.AgentID,
								Model:              selRes.Proposal.Model,
								FingerprintID:      selRes.Proposal.FingerprintID,
								ApprovedByReviewer: parsedReview.RawClaims.AgentReportedSuccess,
								CitedDiffHash:      cited,
								Summary:            s.scrubber.String(parsedReview.RawClaims.SummaryText),
								UntrustedAdvisory:  true,
							})
						}
					}

					// Deterministic conflict detection & patch validation across stage handoffs.
					var conflicts []contracts.ArtifactConflict
					if opts.Task.Strategy == contracts.StrategySplit || len(units) == 1 {
						conflicts = handoff.DetectConflicts(waveHandoffs)
					}
					var validations []contracts.PatchValidationResult
					patchesValid := true
					if stageSpec.StageKind == contracts.StageImplement {
						for _, h := range waveHandoffs {
							if h.PatchArtifactID != "" {
								val := handoff.ValidatePatch(s.store, h, conflicts, s.scrubber)
								validations = append(validations, val)
								if !val.Approved {
									patchesValid = false
									failureNotes = append(failureNotes, strings.Join(val.Errors, "; "))
								}
							}
						}
					}

					mu.Lock()
					stg = taskRec.Stages[stageID]
					stg.WorkerIDs = append(stg.WorkerIDs, waveWorkerIDs...)
					stg.Handoffs = waveHandoffs
					stg.ArtifactConflicts = conflicts
					stg.PatchValidations = validations
					stg.ReviewOpinions = reviewOps
					stg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)

					if allWorkersSucceeded && patchesValid && len(conflicts) == 0 {
						stg.Status = contracts.StageVerifiedPass
						stg.BlockedReason = ""
						stg.ErrorCode = ""
						taskRec.Stages[stageID] = stg
						priorFPs[stageID] = chosenAssess.Dimensions.Core
						upstreamHandoffs[stageID] = waveHandoffs
						_ = s.store.UpdateTask(taskRec)
						mu.Unlock()
						return
					}

					if !anyCancelled && !anyTimedOut && canEscalateObjective && escIdx < maxEsc && len(conflicts) == 0 {
						prevFailureSummary = strings.Join(failureNotes, "; ")
						taskRec.Stages[stageID] = stg
						_ = s.store.UpdateTask(taskRec)
						mu.Unlock()
						continue
					}

					switch {
					case anyCancelled:
						stg.Status = contracts.StageCancelled
						stg.ErrorCode = "TASK_CANCELLED"
					case anyTimedOut:
						stg.Status = contracts.StageTimedOut
						stg.ErrorCode = string(contracts.FailTimeoutWall)
					case anyDenied:
						stg.Status = contracts.StageBlockedDenied
						stg.ErrorCode = string(contracts.FailAgentSoftDenied)
					default:
						stg.Status = contracts.StageFailed
						stg.ErrorCode = string(contracts.FailObjectiveCheckFailed)
					}
					stg.BlockedReason = strings.Join(failureNotes, "; ")
					taskRec.Stages[stageID] = stg
					_ = s.store.UpdateTask(taskRec)
					mu.Unlock()
					return
				}
			}(sid)
		}
		waveWG.Wait()
	}

	// Reconcile final task-level outcome, usage metrics, partial preservation, and human approval gate.
	taskRec.Totals = contracts.TaskUsageSummary{
		InputTokens:     contracts.UnknownInt(),
		OutputTokens:    contracts.UnknownInt(),
		CachedTokens:    contracts.UnknownInt(),
		USDAmount:       contracts.UnknownFloat(),
		WallDurationMS:  time.Since(taskStart).Milliseconds(),
		WorkersLaunched: workersLaunched,
	}
	if inKnown {
		taskRec.Totals.InputTokens = contracts.KnownInt(totalInTok)
	}
	if outKnown {
		taskRec.Totals.OutputTokens = contracts.KnownInt(totalOutTok)
	}
	if cachedKnown {
		taskRec.Totals.CachedTokens = contracts.KnownInt(totalCachedTok)
	}
	if usdKnown {
		taskRec.Totals.USDAmount = contracts.KnownFloat(totalUSD)
	}

	var verifiedImplHandoffs []contracts.ArtifactPatchHandoff
	var hasCancelled, hasTimedOut, hasBlocked, hasFailed, hasAnyVerifiedWithEdits bool
	var blockedReasons []string

	for _, sid := range order {
		stg := taskRec.Stages[sid]
		switch stg.Status {
		case contracts.StageVerifiedPass:
			for _, h := range stg.Handoffs {
				if stg.StageKind == contracts.StageImplement && h.DiffHash != "" && len(h.TouchedPaths) > 0 {
					verifiedImplHandoffs = append(verifiedImplHandoffs, h)
					hasAnyVerifiedWithEdits = true
				}
			}
		case contracts.StageCancelled:
			hasCancelled = true
		case contracts.StageTimedOut:
			hasTimedOut = true
		case contracts.StageBlockedEmpty, contracts.StageBlockedDenied, contracts.StageWaitingApproval:
			hasBlocked = true
			if stg.BlockedReason != "" {
				blockedReasons = append(blockedReasons, sid+": "+stg.BlockedReason)
			}
		case contracts.StageFailed, contracts.StageBlockedDependency:
			hasFailed = true
			if stg.BlockedReason != "" {
				blockedReasons = append(blockedReasons, sid+": "+stg.BlockedReason)
			}
		}
	}

	// Refresh CancelRequested state in case an external process cancelled cleanly.
	if latest, ok, _ := s.store.GetTask(taskID); ok && latest.CancelRequested {
		taskRec.CancelRequested = true
		hasCancelled = true
	}

	var retErr error
	nowDone := time.Now().UTC().Format(time.RFC3339)
	switch {
	case hasCancelled:
		taskRec.Status = contracts.TaskCancelled
		taskRec.BlockedReason = "task cancelled"
		taskRec.CompletedAtUTC = nowDone
	case hasTimedOut:
		if hasAnyVerifiedWithEdits {
			taskRec.Status = contracts.TaskPartialFailed
		} else {
			taskRec.Status = contracts.TaskTimedOut
		}
		taskRec.BlockedReason = strings.Join(blockedReasons, " | ")
		taskRec.CompletedAtUTC = nowDone
	case hasBlocked && !hasFailed:
		if hasAnyVerifiedWithEdits {
			taskRec.Status = contracts.TaskPartialFailed
		} else {
			taskRec.Status = contracts.TaskBlocked
		}
		taskRec.BlockedReason = strings.Join(blockedReasons, " | ")
		retErr = contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "task", false, taskRec.BlockedReason, contracts.CorrelationIDs{TaskID: taskID})
	case hasFailed:
		if hasAnyVerifiedWithEdits {
			taskRec.Status = contracts.TaskPartialFailed
		} else {
			taskRec.Status = contracts.TaskFailed
		}
		taskRec.BlockedReason = strings.Join(blockedReasons, " | ")
		taskRec.CompletedAtUTC = nowDone
		retErr = contracts.NewContractError(contracts.ErrCodeInvalidInput, "task", false, taskRec.BlockedReason, contracts.CorrelationIDs{TaskID: taskID})
	case len(verifiedImplHandoffs) > 0:
		combinedHash := handoff.ComputeCombinedDiffHash(verifiedImplHandoffs)
		apr, aerr := handoff.CreateIntegrationApproval(s.store, taskID, verifiedImplHandoffs[0].WorkerID, combinedHash,
			fmt.Sprintf("Integrate %d verified implement artifact(s) for task %s", len(verifiedImplHandoffs), taskID),
			30*time.Minute)
		if aerr != nil {
			taskRec.Status = contracts.TaskFailed
			retErr = aerr
		} else {
			taskRec.ApprovalIDs = append(taskRec.ApprovalIDs, apr.ApprovalID)
			taskRec.Status = contracts.TaskHandoffPending
		}
	default:
		taskRec.Status = contracts.TaskCompleted
		taskRec.CompletedAtUTC = nowDone
	}

	_ = s.store.UpdateTask(taskRec)
	return taskRec, retErr
}

// CancelTask initiates out-of-band or in-process cancellation across every running worker of taskID,
// signaling PGID process trees and Docker containers, reaping orphans, preserving partial patches,
// and releasing quota leases cleanly.
func (s *Service) CancelTask(ctx context.Context, taskID string) (contracts.TaskRecord, error) {
	taskRec, activeRuns, err := s.store.MarkTaskCancelRequested(taskID)
	if err != nil {
		return contracts.TaskRecord{}, err
	}
	graceSec := s.cfg.Timeouts.GraceKillSec
	if graceSec <= 0 {
		graceSec = 5
	}
	for _, r := range activeRuns {
		if r.ContainerName != "" {
			dCtx, cancel := context.WithTimeout(ctx, time.Duration(graceSec+3)*time.Second)
			_ = exec.CommandContext(dCtx, "docker", "rm", "-f", r.ContainerName).Run()
			cancel()
		}
		if r.OSIdentity != nil && r.OSIdentity.PGID > 0 {
			_ = syscall.Kill(-r.OSIdentity.PGID, syscall.SIGTERM)
			deadline := time.Now().Add(time.Duration(graceSec) * time.Second)
			for time.Now().Before(deadline) {
				if syscall.Kill(-r.OSIdentity.PGID, 0) != nil {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			_ = syscall.Kill(-r.OSIdentity.PGID, syscall.SIGKILL)
		}
		// Ensure durable RunRecord moves to TERMINAL_CANCELLED and partial diff is harvested if in-process loop didn't update yet.
		if curRun, ok, _ := s.store.GetRun(r.WorkerID); ok && isActiveRunState(curRun.State) {
			if curRun.WorkspacePath != "" && taskRec.BaseRev != "" {
				h, pb, herr := s.workspace.HarvestArtifact(taskID, curRun.StageID, curRun.WorkerID, curRun.WorkspacePath, taskRec.BaseRev, []string{"**"}, s.scrubber, true)
				if herr == nil {
					_, _, _ = s.store.SaveArtifact(h.PatchArtifactID+".patch", pb, true)
					curRun.Handoff = &h
				}
			}
			curRun.State = contracts.StateTerminalCancelled
			curRun.Outcome = s.buildFailureOutcome(curRun.WorkerID, curRun.AttemptID, curRun.Fingerprint, contracts.StatusCancelled, contracts.FailCancelled, contracts.AttrHarness, nil, nil)
			curRun.Outcome.IsPartial = true
			curRun.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
			_ = s.store.UpdateRun(curRun)
		}
	}

	// Reload latest TaskRecord and mark remaining non-terminal stages CANCELLED.
	if latest, ok, _ := s.store.GetTask(taskID); ok {
		taskRec = latest
	}
	if taskRec.Status == contracts.TaskRunning || taskRec.Status == contracts.TaskPlanningStages || taskRec.Status == contracts.TaskWaitingApproval || taskRec.Status == contracts.TaskHandoffPending {
		for sid, stg := range taskRec.Stages {
			if stg.Status != contracts.StageVerifiedPass && stg.Status != contracts.StageFailed {
				stg.Status = contracts.StageCancelled
				stg.BlockedReason = "cancelled by operator"
				stg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
				taskRec.Stages[sid] = stg
			}
		}
		taskRec.Status = contracts.TaskCancelled
		taskRec.CompletedAtUTC = time.Now().UTC().Format(time.RFC3339)
		_ = s.store.UpdateTask(taskRec)
	}
	return taskRec, nil
}

// RetryTask reconciles any crashed runs first, then re-executes failed/cancelled/incomplete stages
// under incremented attempt sequence numbers (preserving verified stages unless forceAll=true).
func (s *Service) RetryTask(ctx context.Context, opts TaskRunOptions, taskID string) (contracts.TaskRecord, error) {
	_, _, _ = s.store.RecoverInterruptedTasks()
	existing, ok, err := s.store.GetTask(taskID)
	if err != nil || !ok {
		return contracts.TaskRecord{}, contracts.NewContractError(contracts.ErrCodeNotFound, "orchestrator", false, "unknown task_id "+taskID, contracts.CorrelationIDs{TaskID: taskID})
	}
	maxAtt := 1
	for _, stg := range existing.Stages {
		if stg.AttemptCount > maxAtt {
			maxAtt = stg.AttemptCount
		}
	}
	opts.Task = existing.Spec
	opts.Task.TaskID = existing.TaskID
	if opts.RepoPath == "" {
		opts.RepoPath = existing.RepoPath
	}
	opts.RetryAttemptSeqBase = maxAtt + 1
	// Ensure previously failed task transitions cleanly through ExecuteTask retry path.
	return s.ExecuteTask(ctx, opts)
}

func isActiveRunState(st contracts.WorkerState) bool {
	switch st {
	case contracts.StateQueued, contracts.StateAcquiringResources, contracts.StateVerifyingIsolation,
		contracts.StateDispatching, contracts.StateRunning, contracts.StateSuspendedApproval,
		contracts.StateReaping, contracts.StateCollectingArtifacts, contracts.StateEvaluatingOutcome:
		return true
	default:
		return false
	}
}

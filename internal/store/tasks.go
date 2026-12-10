package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"delegate/internal/contracts"
)

type taskIndexState struct {
	Tasks          map[string]contracts.TaskRecord      `json:"tasks"`           // task_id -> TaskRecord
	IdempotencyMap map[string]string                    `json:"idempotency_map"` // client_request_id|repo_root_id|base_rev -> task_id
	Approvals      map[string]contracts.ApprovalRequest `json:"approvals"`       // approval_id -> ApprovalRequest
}

func (s *Store) loadTasksLocked() (*taskIndexState, error) {
	st := &taskIndexState{
		Tasks:          map[string]contracts.TaskRecord{},
		IdempotencyMap: map[string]string{},
		Approvals:      map[string]contracts.ApprovalRequest{},
	}
	if err := readJSONFile(filepath.Join(s.rootDir, "tasks.json"), st); err != nil {
		return nil, err
	}
	if st.Tasks == nil {
		st.Tasks = map[string]contracts.TaskRecord{}
	}
	if st.IdempotencyMap == nil {
		st.IdempotencyMap = map[string]string{}
	}
	if st.Approvals == nil {
		st.Approvals = map[string]contracts.ApprovalRequest{}
	}
	return st, nil
}

func (s *Store) saveTasksLocked(st *taskIndexState) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	scrubbed := []byte(s.scrubber.String(string(raw)))
	return writeBytesAtomic(filepath.Join(s.rootDir, "tasks.json"), scrubbed)
}

func taskIdempCompositeKey(clientReqID, repoRootID, baseRev string) string {
	return clientReqID + "|" + repoRootID + "|" + baseRev
}

// ComputeTaskSpecHash computes a canonical SHA-256 over the immutable submission parameters
// (excluding task_id if server-assigned) to enforce Contract 01 idempotency checks.
func ComputeTaskSpecHash(spec contracts.TaskSpec) string {
	clone := spec
	clone.TaskID = ""
	b, _ := json.Marshal(clone)
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// SubmitTask persists a new TaskRecord idempotently. Identical (client_request_id, repo_root_id, base_rev)
// with matching SpecHash returns (existing, true, nil); mismatched SpecHash returns E_IDEMPOTENCY_CONFLICT.
func (s *Store) SubmitTask(rec contracts.TaskRecord) (contracts.TaskRecord, bool, error) {
	if rec.TaskID == "" || rec.ClientRequestID == "" {
		return contracts.TaskRecord{}, false, contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "task_id and client_request_id are required", contracts.CorrelationIDs{})
	}
	if rec.SpecHash == "" {
		rec.SpecHash = ComputeTaskSpecHash(rec.Spec)
	}
	rec.SchemaVersion = contracts.SchemaTaskRecord
	compKey := taskIdempCompositeKey(rec.ClientRequestID, rec.RepoRootID, rec.BaseRev)

	var out contracts.TaskRecord
	var dedup bool
	err := s.withLock(func() error {
		st, err := s.loadTasksLocked()
		if err != nil {
			return err
		}
		if existingID, ok := st.IdempotencyMap[compKey]; ok {
			if existing, exists := st.Tasks[existingID]; exists {
				if existing.SpecHash != rec.SpecHash {
					return contracts.NewContractError(contracts.ErrCodeIdempotencyConflict, "store", false, "client_request_id already registered with different TaskSpec payload", contracts.CorrelationIDs{TaskID: existingID})
				}
				out = existing
				dedup = true
				return nil
			}
		}
		if _, dupID := st.Tasks[rec.TaskID]; dupID {
			return contracts.NewContractError(contracts.ErrCodeIdempotencyConflict, "store", false, "duplicate task_id", contracts.CorrelationIDs{TaskID: rec.TaskID})
		}
		st.Tasks[rec.TaskID] = rec
		st.IdempotencyMap[compKey] = rec.TaskID
		if err := s.saveTasksLocked(st); err != nil {
			return err
		}
		out = rec
		return s.appendJSONL("tasks.jsonl", rec)
	})
	return out, dedup, err
}

// UpdateTask atomically updates a TaskRecord and appends its transition to tasks.jsonl.
func (s *Store) UpdateTask(rec contracts.TaskRecord) error {
	rec.SchemaVersion = contracts.SchemaTaskRecord
	rec.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	return s.withLock(func() error {
		st, err := s.loadTasksLocked()
		if err != nil {
			return err
		}
		existing, ok := st.Tasks[rec.TaskID]
		if !ok {
			return contracts.NewContractError(contracts.ErrCodeNotFound, "store", false, "unknown task_id "+rec.TaskID, contracts.CorrelationIDs{TaskID: rec.TaskID})
		}
		// Preserve sticky cancellation signal across concurrent in-memory updates.
		if existing.CancelRequested {
			rec.CancelRequested = true
		}
		st.Tasks[rec.TaskID] = rec
		if err := s.saveTasksLocked(st); err != nil {
			return err
		}
		return s.appendJSONL("tasks.jsonl", rec)
	})
}

// GetTask fetches a TaskRecord by ID.
func (s *Store) GetTask(taskID string) (contracts.TaskRecord, bool, error) {
	var rec contracts.TaskRecord
	var ok bool
	err := s.withLock(func() error {
		st, err := s.loadTasksLocked()
		if err != nil {
			return err
		}
		rec, ok = st.Tasks[taskID]
		return nil
	})
	return rec, ok, err
}

// ListTasks returns all recorded tasks sorted deterministically by CreatedAtUTC then TaskID.
func (s *Store) ListTasks() ([]contracts.TaskRecord, error) {
	var out []contracts.TaskRecord
	err := s.withLock(func() error {
		st, err := s.loadTasksLocked()
		if err != nil {
			return err
		}
		for _, t := range st.Tasks {
			out = append(out, t)
		}
		return nil
	})
	slices.SortFunc(out, func(a, b contracts.TaskRecord) int {
		if c := strings.Compare(a.CreatedAtUTC, b.CreatedAtUTC); c != 0 {
			return c
		}
		return strings.Compare(a.TaskID, b.TaskID)
	})
	return out, err
}

// AppendSelectionExplanation stores a scrubbed SelectionExplanation v1 before dispatch.
func (s *Store) AppendSelectionExplanation(exp contracts.SelectionExplanation) error {
	exp.SchemaVersion = contracts.SchemaSelectionExplanation
	return s.withLock(func() error {
		return s.appendJSONL("selections.jsonl", exp)
	})
}

// SaveApprovalRequest persists or updates an ApprovalRequest v1.
func (s *Store) SaveApprovalRequest(req contracts.ApprovalRequest) error {
	req.SchemaVersion = contracts.SchemaApprovalRequest
	return s.withLock(func() error {
		st, err := s.loadTasksLocked()
		if err != nil {
			return err
		}
		st.Approvals[req.ApprovalID] = req
		if err := s.saveTasksLocked(st); err != nil {
			return err
		}
		return s.appendJSONL("approvals.jsonl", req)
	})
}

// GetApprovalRequest returns an approval record by approval_id.
func (s *Store) GetApprovalRequest(approvalID string) (contracts.ApprovalRequest, bool, error) {
	var req contracts.ApprovalRequest
	var ok bool
	err := s.withLock(func() error {
		st, err := s.loadTasksLocked()
		if err != nil {
			return err
		}
		req, ok = st.Approvals[approvalID]
		return nil
	})
	return req, ok, err
}

// ListApprovals returns approval requests optionally filtered by taskID.
func (s *Store) ListApprovals(taskID string) ([]contracts.ApprovalRequest, error) {
	var out []contracts.ApprovalRequest
	err := s.withLock(func() error {
		st, err := s.loadTasksLocked()
		if err != nil {
			return err
		}
		for _, a := range st.Approvals {
			if taskID == "" || a.TaskID == taskID {
				out = append(out, a)
			}
		}
		return nil
	})
	slices.SortFunc(out, func(a, b contracts.ApprovalRequest) int {
		return strings.Compare(a.ApprovalID, b.ApprovalID)
	})
	return out, err
}

// ListActiveQuotaLeases returns currently active non-expired quota leases for CLI inspection.
func (s *Store) ListActiveQuotaLeases() ([]contracts.QuotaLease, map[string]string, error) {
	var leases []contracts.QuotaLease
	cooldowns := map[string]string{}
	now := time.Now().UTC()
	err := s.withQuotaLock(func() error {
		qs, err := s.loadQuotaLocked()
		if err != nil {
			return err
		}
		for _, l := range qs.Leases {
			exp, err := time.Parse(time.RFC3339, l.ExpiresAt)
			if (err == nil && now.After(exp)) || (l.OwnerPID > 0 && !isPIDAlive(l.OwnerPID)) {
				continue
			}
			leases = append(leases, l)
		}
		for poolID, until := range qs.CooldownUntil {
			if t, err := time.Parse(time.RFC3339, until); err == nil && now.Before(t) {
				cooldowns[poolID] = until
			}
		}
		return nil
	})
	return leases, cooldowns, err
}

// MarkTaskCancelRequested sets CancelRequested atomically and returns currently active workers
// belonging to taskID so an external `delegate task cancel` can reap running worker processes.
func (s *Store) MarkTaskCancelRequested(taskID string) (contracts.TaskRecord, []contracts.RunRecord, error) {
	var task contracts.TaskRecord
	var active []contracts.RunRecord
	err := s.withLock(func() error {
		tst, err := s.loadTasksLocked()
		if err != nil {
			return err
		}
		t, ok := tst.Tasks[taskID]
		if !ok {
			return contracts.NewContractError(contracts.ErrCodeNotFound, "store", false, "unknown task_id "+taskID, contracts.CorrelationIDs{TaskID: taskID})
		}
		t.CancelRequested = true
		t.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
		tst.Tasks[taskID] = t
		if err := s.saveTasksLocked(tst); err != nil {
			return err
		}
		_ = s.appendJSONL("tasks.jsonl", t)
		task = t

		rst, err := s.loadRunsLocked()
		if err != nil {
			return err
		}
		for _, r := range rst.Runs {
			if r.TaskID == taskID && !isTerminalState(r.State) {
				active = append(active, r)
			}
		}
		return nil
	})
	return task, active, err
}

// RecoverInterruptedTasks reconciles non-terminal tasks whose worker processes died ungracefully
// (marking active dead runs as TERMINAL_LOST via RecoverLostRuns and transitioning orphaned
// RUNNING/PLANNING tasks to PARTIAL_FAILED or FAILED so recovery/retry decisions are explicit).
func (s *Store) RecoverInterruptedTasks() ([]contracts.TaskRecord, []contracts.RunRecord, error) {
	lostRuns, err := s.RecoverLostRuns(func(r contracts.RunRecord) bool {
		if r.OSIdentity != nil && r.OSIdentity.PID > 0 {
			return syscall.Kill(r.OSIdentity.PID, 0) == nil
		}
		return false
	})
	if err != nil {
		return nil, nil, err
	}
	var recoveredTasks []contracts.TaskRecord
	err = s.withLock(func() error {
		tst, err := s.loadTasksLocked()
		if err != nil {
			return err
		}
		rst, err := s.loadRunsLocked()
		if err != nil {
			return err
		}
		changed := false
		for tid, t := range tst.Tasks {
			switch t.Status {
			case contracts.TaskCompleted, contracts.TaskRejected, contracts.TaskCancelled, contracts.TaskFailed, contracts.TaskPartialFailed, contracts.TaskBlocked, contracts.TaskTimedOut, contracts.TaskHandoffPending:
				continue
			}
			// Check if any stage still claims DISPATCHED / OBJECTIVE_VERIFYING without an active live process.
			stageInterrupted := false
			hasPartialSuccess := false
			for sid, stg := range t.Stages {
				if stg.Status == contracts.StageVerifiedPass {
					hasPartialSuccess = true
					continue
				}
				if stg.Status == contracts.StageDispatched || stg.Status == contracts.StageSelected || stg.Status == contracts.StageFilteredCandidates || stg.Status == contracts.StagePolicyRevalidated || stg.Status == contracts.StageObjectiveVerifying {
					anyLive := false
					for _, wid := range stg.WorkerIDs {
						if rr, ok := rst.Runs[wid]; ok && !isTerminalState(rr.State) {
							anyLive = true
							break
						}
					}
					if !anyLive {
						stg.Status = contracts.StageFailed
						stg.BlockedReason = "interrupted_by_restart"
						stg.ErrorCode = "E_WORKER_LOST"
						stg.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
						t.Stages[sid] = stg
						stageInterrupted = true
					}
				}
			}
			if stageInterrupted || t.Status == contracts.TaskRunning || t.Status == contracts.TaskPlanningStages {
				if t.CancelRequested {
					t.Status = contracts.TaskCancelled
				} else if hasPartialSuccess {
					t.Status = contracts.TaskPartialFailed
				} else {
					t.Status = contracts.TaskFailed
				}
				t.BlockedReason = "recovered_after_orchestrator_or_worker_restart"
				t.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
				tst.Tasks[tid] = t
				recoveredTasks = append(recoveredTasks, t)
				changed = true
				_ = s.appendJSONL("tasks.jsonl", t)
			}
		}
		if changed {
			return s.saveTasksLocked(tst)
		}
		return nil
	})
	return recoveredTasks, lostRuns, err
}

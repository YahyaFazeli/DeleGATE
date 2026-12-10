// Package store implements DeleGATE's zero-dependency local persistence layer
// (flock-synchronized atomic JSON state + append-only JSONL audit streams + pre-write redaction).
// Record types mirror ADR-004 / Contract 07-09 cleanly for future SQLite WAL backend parity.
package store

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"delegate/internal/contracts"
	"delegate/internal/redact"
)

// Store manages durable runs, events, decisions, global quota leases, artifacts, and tombstones.
type Store struct {
	dataDir  string
	rootDir  string
	scrubber *redact.Scrubber
}

type quotaState struct {
	Leases        []contracts.QuotaLease `json:"leases"`
	CooldownUntil map[string]string      `json:"cooldown_until"` // pool_id -> RFC3339
}

type runIndexState struct {
	Runs           map[string]contracts.RunRecord `json:"runs"`            // worker_id -> RunRecord
	IdempotencyMap map[string]string              `json:"idempotency_map"` // attempt_idempotency_key -> worker_id
	EventSeqs      map[string]int                 `json:"event_seqs"`      // worker_id -> max seq
}

// Open initializes a repository-partitioned store directory under dataDir.
func Open(dataDir, repoRootID string, scrubber *redact.Scrubber) (*Store, error) {
	if dataDir == "" || repoRootID == "" {
		return nil, contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "dataDir and repoRootID are required", contracts.CorrelationIDs{})
	}
	safeRepo := sanitizeID(repoRootID)
	dir := filepath.Join(dataDir, "repos", safeRepo)
	for _, sub := range []string{dir, filepath.Join(dir, "artifacts")} {
		if err := os.MkdirAll(sub, 0o700); err != nil {
			return nil, fmt.Errorf("create store dir %q: %w", sub, err)
		}
	}
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	return &Store{dataDir: dataDir, rootDir: dir, scrubber: scrubber}, nil
}

func sanitizeID(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:16])
}

func (s *Store) withLock(fn func() error) error {
	lockPath := filepath.Join(s.rootDir, ".store.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("open store lock: %w", err)
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("flock store: %w", err)
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()
	return fn()
}

func (s *Store) withQuotaLock(fn func() error) error {
	lockPath := filepath.Join(s.dataDir, ".quota.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("open quota lock: %w", err)
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("flock quota: %w", err)
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()
	return fn()
}

func readJSONFile[T any](path string, dst *T) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, dst)
}

func writeBytesAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func writeJSONAtomic(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeBytesAtomic(path, data)
}

func (s *Store) appendJSONL(filename string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	clean := s.scrubber.String(string(raw))
	f, err := os.OpenFile(filepath.Join(s.rootDir, filename), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString(clean + "\n"); err != nil {
		return err
	}
	return f.Sync()
}

func (s *Store) loadRunsLocked() (*runIndexState, error) {
	st := &runIndexState{
		Runs:           map[string]contracts.RunRecord{},
		IdempotencyMap: map[string]string{},
		EventSeqs:      map[string]int{},
	}
	if err := readJSONFile(filepath.Join(s.rootDir, "runs.json"), st); err != nil {
		return nil, err
	}
	if st.Runs == nil {
		st.Runs = map[string]contracts.RunRecord{}
	}
	if st.IdempotencyMap == nil {
		st.IdempotencyMap = map[string]string{}
	}
	if st.EventSeqs == nil {
		st.EventSeqs = map[string]int{}
	}
	return st, nil
}

func (s *Store) saveRunsLocked(st *runIndexState) error {
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	scrubbed := []byte(s.scrubber.String(string(raw)))
	return writeBytesAtomic(filepath.Join(s.rootDir, "runs.json"), scrubbed)
}

// CreateRun atomically registers a new RunRecord protected by attempt_idempotency_key.
// Duplicate active dispatches return E_DUPLICATE_DISPATCH cleanly without double spawning.
func (s *Store) CreateRun(rec contracts.RunRecord) error {
	if rec.WorkerID == "" || rec.AttemptIdempotencyKey == "" {
		return contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "worker_id and attempt_idempotency_key required", contracts.CorrelationIDs{})
	}
	return s.withLock(func() error {
		st, err := s.loadRunsLocked()
		if err != nil {
			return err
		}
		if existingID, ok := st.IdempotencyMap[rec.AttemptIdempotencyKey]; ok {
			return contracts.NewContractError(
				contracts.ErrCodeDuplicateDispatch,
				"store",
				false,
				fmt.Sprintf("duplicate attempt_idempotency_key %q (existing worker %q)", rec.AttemptIdempotencyKey, existingID),
				contracts.CorrelationIDs{TaskID: rec.TaskID, WorkerID: existingID},
			)
		}
		st.Runs[rec.WorkerID] = rec
		st.IdempotencyMap[rec.AttemptIdempotencyKey] = rec.WorkerID
		if err := s.saveRunsLocked(st); err != nil {
			return err
		}
		return s.appendJSONL("runs.jsonl", rec)
	})
}

// UpdateRun updates the state/outcome/handoff of an existing RunRecord atomically.
func (s *Store) UpdateRun(rec contracts.RunRecord) error {
	return s.withLock(func() error {
		st, err := s.loadRunsLocked()
		if err != nil {
			return err
		}
		if _, ok := st.Runs[rec.WorkerID]; !ok {
			return contracts.NewContractError(contracts.ErrCodeNotFound, "store", false, fmt.Sprintf("unknown worker_id %q", rec.WorkerID), contracts.CorrelationIDs{WorkerID: rec.WorkerID})
		}
		st.Runs[rec.WorkerID] = rec
		if err := s.saveRunsLocked(st); err != nil {
			return err
		}
		return s.appendJSONL("runs.jsonl", rec)
	})
}

// GetRun retrieves the latest state for a worker_id.
func (s *Store) GetRun(workerID string) (contracts.RunRecord, bool, error) {
	var rec contracts.RunRecord
	var ok bool
	err := s.withLock(func() error {
		st, err := s.loadRunsLocked()
		if err != nil {
			return err
		}
		rec, ok = st.Runs[workerID]
		return nil
	})
	return rec, ok, err
}

// ListRunsByTask lists all RunRecords belonging to taskID.
func (s *Store) ListRunsByTask(taskID string) ([]contracts.RunRecord, error) {
	var out []contracts.RunRecord
	err := s.withLock(func() error {
		st, err := s.loadRunsLocked()
		if err != nil {
			return err
		}
		for _, r := range st.Runs {
			if taskID == "" || r.TaskID == taskID {
				out = append(out, r)
			}
		}
		return nil
	})
	return out, err
}

// ListAllRuns returns all persisted RunRecords for this store.
func (s *Store) ListAllRuns() ([]contracts.RunRecord, error) {
	return s.ListRunsByTask("")
}

// AppendEvent redacts the event payload before persistence, rejects duplicate/out-of-order seq,
// and returns the redacted envelope so callers never retain unredacted stdout copies.
func (s *Store) AppendEvent(ev contracts.WorkerEventEnvelope) (contracts.WorkerEventEnvelope, error) {
	if ev.Correlation.WorkerID == "" || ev.Seq <= 0 {
		return ev, contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "worker_id and seq > 0 required", ev.Correlation)
	}
	ev.SchemaVersion = contracts.SchemaWorkerEvent
	ev.Payload = s.scrubber.Map(ev.Payload)
	ev.RedactionApplied = true

	err := s.withLock(func() error {
		st, err := s.loadRunsLocked()
		if err != nil {
			return err
		}
		lastSeq := st.EventSeqs[ev.Correlation.WorkerID]
		if ev.Seq <= lastSeq {
			return contracts.NewContractError(contracts.ErrCodeDuplicateEventSeq, "store", false, fmt.Sprintf("duplicate or non-monotonic event seq %d <= %d", ev.Seq, lastSeq), ev.Correlation)
		}
		st.EventSeqs[ev.Correlation.WorkerID] = ev.Seq
		if err := s.saveRunsLocked(st); err != nil {
			return err
		}
		return s.appendJSONL("events.jsonl", ev)
	})
	return ev, err
}

// AppendDecision logs a deterministic policy evaluation record.
func (s *Store) AppendDecision(dec contracts.PolicyEvaluationDecision) error {
	return s.withLock(func() error {
		return s.appendJSONL("decisions.jsonl", dec)
	})
}

// SaveArtifact redacts text if requested, stores content cleanly outside workspace, and returns artifact ID & sha256.
func (s *Store) SaveArtifact(artifactID string, raw []byte, redactBeforeSave bool) (string, string, error) {
	content := raw
	if redactBeforeSave {
		content = []byte(s.scrubber.String(string(raw)))
	}
	sum := sha256.Sum256(content)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	cleanID := filepath.Base(artifactID)
	if cleanID == "." || cleanID == ".." || cleanID == "" {
		return "", "", contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "invalid artifactID", contracts.CorrelationIDs{})
	}
	p := filepath.Join(s.rootDir, "artifacts", cleanID)
	if err := os.WriteFile(p, content, 0o600); err != nil {
		return "", "", err
	}
	return p, digest, nil
}

// ReadArtifact reads a persisted artifact payload and returns its bytes and SHA-256 digest.
func (s *Store) ReadArtifact(artifactID string) ([]byte, string, error) {
	cleanID := filepath.Base(artifactID)
	if cleanID == "." || cleanID == ".." || cleanID == "" {
		return nil, "", contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "invalid artifactID", contracts.CorrelationIDs{})
	}
	p := filepath.Join(s.rootDir, "artifacts", cleanID)
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, "", contracts.NewContractError(contracts.ErrCodeNotFound, "store", false, fmt.Sprintf("read artifact %q: %v", cleanID, err), contracts.CorrelationIDs{})
	}
	sum := sha256.Sum256(data)
	return data, "sha256:" + hex.EncodeToString(sum[:]), nil
}

// AcquireQuotaLease allocates an admission slot in the host-wide QuotaPool, reclaiming expired leases from dead PIDs.
func (s *Store) AcquireQuotaLease(poolID, providerID, accountLabel, workerID string, maxConcurrent int, ttl time.Duration) (contracts.QuotaLease, error) {
	if maxConcurrent <= 0 {
		return contracts.QuotaLease{}, contracts.NewContractError(contracts.ErrCodeQuotaSaturated, "quota", false, "maxConcurrent <= 0", contracts.CorrelationIDs{WorkerID: workerID})
	}
	var acquired contracts.QuotaLease
	now := time.Now().UTC()
	quotaPath := filepath.Join(s.dataDir, "quotas.json")
	err := s.withQuotaLock(func() error {
		qs, err := s.loadQuotaLocked()
		if err != nil {
			return err
		}
		if untilStr, ok := qs.CooldownUntil[poolID]; ok && untilStr != "" {
			if until, err := time.Parse(time.RFC3339, untilStr); err == nil && now.Before(until) {
				return contracts.NewContractError(contracts.ErrCodeQuotaSaturated, "quota", true, fmt.Sprintf("pool %q in cooldown until %s", poolID, untilStr), contracts.CorrelationIDs{WorkerID: workerID})
			}
		}
		active := make([]contracts.QuotaLease, 0, len(qs.Leases))
		poolCount := 0
		for _, l := range qs.Leases {
			exp, err := time.Parse(time.RFC3339, l.ExpiresAt)
			expired := err == nil && now.After(exp)
			pidAlive := l.OwnerPID > 0 && isPIDAlive(l.OwnerPID)
			if expired || !pidAlive {
				continue
			}
			active = append(active, l)
			if l.PoolID == poolID {
				poolCount++
			}
		}
		if poolCount >= maxConcurrent {
			qs.Leases = active
			_ = writeJSONAtomic(quotaPath, qs)
			return contracts.NewContractError(contracts.ErrCodeQuotaSaturated, "quota", true, fmt.Sprintf("quota pool %q saturated (%d/%d active leases)", poolID, poolCount, maxConcurrent), contracts.CorrelationIDs{WorkerID: workerID})
		}
		sum := sha256.Sum256([]byte(poolID + ":" + workerID))
		acquired = contracts.QuotaLease{
			LeaseID:      "qlease_" + hex.EncodeToString(sum[:8]),
			PoolID:       poolID,
			ProviderID:   providerID,
			AccountLabel: accountLabel,
			WorkerID:     workerID,
			OwnerPID:     os.Getpid(),
			AcquiredAt:   now.Format(time.RFC3339),
			ExpiresAt:    now.Add(ttl).Format(time.RFC3339),
		}
		qs.Leases = append(active, acquired)
		return writeJSONAtomic(quotaPath, qs)
	})
	return acquired, err
}

// ReleaseQuotaLease frees an acquired concurrency lease.
func (s *Store) ReleaseQuotaLease(leaseID string) error {
	if leaseID == "" {
		return nil
	}
	quotaPath := filepath.Join(s.dataDir, "quotas.json")
	return s.withQuotaLock(func() error {
		qs, err := s.loadQuotaLocked()
		if err != nil {
			return err
		}
		kept := make([]contracts.QuotaLease, 0, len(qs.Leases))
		for _, l := range qs.Leases {
			if l.LeaseID != leaseID {
				kept = append(kept, l)
			}
		}
		qs.Leases = kept
		return writeJSONAtomic(quotaPath, qs)
	})
}

// SetPoolCooldown sets a 429 cooldown backoff on poolID without penalizing quality scores.
func (s *Store) SetPoolCooldown(poolID string, duration time.Duration) error {
	quotaPath := filepath.Join(s.dataDir, "quotas.json")
	return s.withQuotaLock(func() error {
		qs, err := s.loadQuotaLocked()
		if err != nil {
			return err
		}
		qs.CooldownUntil[poolID] = time.Now().UTC().Add(duration).Format(time.RFC3339)
		return writeJSONAtomic(quotaPath, qs)
	})
}

// QuotaSnapshot reads current pool utilization for C3 policy gating.
func (s *Store) QuotaSnapshot(poolID string, maxConcurrent, remainingWallSec int) (contracts.QuotaBudgetSnapshot, error) {
	snap := contracts.QuotaBudgetSnapshot{
		MaxConcurrentPool: maxConcurrent,
		RemainingWallSec:  remainingWallSec,
	}
	now := time.Now().UTC()
	err := s.withQuotaLock(func() error {
		qs, err := s.loadQuotaLocked()
		if err != nil {
			return err
		}
		for _, l := range qs.Leases {
			if l.PoolID != poolID {
				continue
			}
			exp, err := time.Parse(time.RFC3339, l.ExpiresAt)
			if (err == nil && now.After(exp)) || (l.OwnerPID > 0 && !isPIDAlive(l.OwnerPID)) {
				continue
			}
			snap.ActivePoolLeases++
		}
		if until, ok := qs.CooldownUntil[poolID]; ok && until != "" {
			if t, err := time.Parse(time.RFC3339, until); err == nil && now.Before(t) {
				u := until
				snap.CooldownUntilUTC = &u
			}
		}
		return nil
	})
	return snap, err
}

func (s *Store) loadQuotaLocked() (*quotaState, error) {
	qs := &quotaState{CooldownUntil: map[string]string{}}
	if err := readJSONFile(filepath.Join(s.dataDir, "quotas.json"), qs); err != nil {
		return nil, err
	}
	if qs.CooldownUntil == nil {
		qs.CooldownUntil = map[string]string{}
	}
	return qs, nil
}

func isPIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// PurgeRecord deletes stored artifact payloads and transcripts matching exact recordID
// (or worker_id correlation), strips derived run summaries if matched, and appends a
// strictly non-disclosing AuditTombstone v1 record (Charter §10.2 / Q-15).
func (s *Store) PurgeRecord(recordID string, category contracts.PurgeCategory, actor contracts.PurgeActor, policyRef string) (contracts.AuditTombstone, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	sum := sha256.Sum256([]byte(recordID + "|" + now))
	tombstone := contracts.AuditTombstone{
		SchemaVersion:   contracts.SchemaAuditTombstone,
		TombstoneID:     "tmb_" + hex.EncodeToString(sum[:8]),
		RemovedRecordID: recordID,
		Category:        category,
		PurgedAtUTC:     now,
		Actor:           actor,
		PolicyRef:       policyRef,
	}
	if err := tombstone.Validate(); err != nil {
		return contracts.AuditTombstone{}, err
	}
	baseRec := filepath.Base(recordID)
	err := s.withLock(func() error {
		// Remove exact artifact files inside artifacts/ (exact ID, "<id>.<ext>", or "stdout_<id>."/"stderr_<id>.").
		artDir := filepath.Join(s.rootDir, "artifacts")
		if entries, err := os.ReadDir(artDir); err == nil {
			for _, ent := range entries {
				name := ent.Name()
				if name == baseRec ||
					strings.HasPrefix(name, baseRec+".") ||
					strings.HasPrefix(name, "stdout_"+baseRec+".") ||
					strings.HasPrefix(name, "stderr_"+baseRec+".") {
					_ = os.Remove(filepath.Join(artDir, name))
				}
			}
		}
		if err := s.rewritePurgedEventsLocked(recordID); err != nil {
			return err
		}
		if err := s.rewritePurgedRunsLocked(recordID); err != nil {
			return err
		}
		if err := s.appendJSONL("tombstones.jsonl", tombstone); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return tombstone, err
	}
	if derr := s.PurgeDiagnosticRecord(recordID); derr != nil {
		return tombstone, derr
	}
	if oerr := s.PurgeOnboardingRecord(recordID); oerr != nil {
		return tombstone, oerr
	}
	return tombstone, nil
}

func (s *Store) rewritePurgedEventsLocked(recordID string) error {
	evPath := filepath.Join(s.rootDir, "events.jsonl")
	f, err := os.Open(evPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var kept []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for sc.Scan() {
		line := sc.Text()
		var ev contracts.WorkerEventEnvelope
		if json.Unmarshal([]byte(line), &ev) == nil {
			if ev.EventID == recordID || ev.Correlation.WorkerID == recordID || ev.Correlation.TaskID == recordID {
				continue
			}
		}
		kept = append(kept, line)
	}
	scanErr := sc.Err()
	_ = f.Close()
	if scanErr != nil {
		return scanErr
	}
	return writeJSONLinesAtomic(evPath, kept)
}

func (s *Store) rewritePurgedRunsLocked(recordID string) error {
	st, err := s.loadRunsLocked()
	if err == nil {
		if r, ok := st.Runs[recordID]; ok {
			delete(st.IdempotencyMap, r.AttemptIdempotencyKey)
			delete(st.Runs, recordID)
			delete(st.EventSeqs, recordID)
			if err := s.saveRunsLocked(st); err != nil {
				return err
			}
		}
	}
	runsPath := filepath.Join(s.rootDir, "runs.jsonl")
	f, err := os.Open(runsPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var kept []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for sc.Scan() {
		line := sc.Text()
		var rr contracts.RunRecord
		if json.Unmarshal([]byte(line), &rr) == nil {
			if rr.WorkerID == recordID || rr.TaskID == recordID {
				continue
			}
		}
		kept = append(kept, line)
	}
	scanErr := sc.Err()
	_ = f.Close()
	if scanErr != nil {
		return scanErr
	}
	return writeJSONLinesAtomic(runsPath, kept)
}

func writeJSONLinesAtomic(path string, lines []string) error {
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return writeBytesAtomic(path, []byte(b.String()))
}

// RecoverLostRuns inspects non-terminal runs on startup/status/resume (Reliability §4)
// and marks interrupted workers as TERMINAL_LOST cleanly without ever guessing --last resume.
func (s *Store) RecoverLostRuns(isAlive func(r contracts.RunRecord) bool) ([]contracts.RunRecord, error) {
	var lost []contracts.RunRecord
	err := s.withLock(func() error {
		st, err := s.loadRunsLocked()
		if err != nil {
			return err
		}
		changed := false
		for wid, r := range st.Runs {
			if isTerminalState(r.State) {
				continue
			}
			if isAlive != nil && isAlive(r) {
				continue
			}
			fc := contracts.FailWorkerLost
			attr := contracts.AttrHarness
			r.State = contracts.StateTerminalLost
			r.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
			r.Outcome = &contracts.WorkerTerminalOutcome{
				SchemaVersion:             contracts.SchemaWorkerTerminalOutcome,
				WorkerID:                  r.WorkerID,
				AttemptID:                 r.AttemptID,
				Status:                    contracts.StatusLost,
				IsPartial:                 true,
				FailureClass:              &fc,
				Attribution:               &attr,
				ObservedSessionID:         "unknown",
				ModelResolution:           contracts.ModelResolution{Requested: r.Fingerprint.RequestedModel, Configured: r.Fingerprint.RequestedModel, Observed: r.Fingerprint.ResolvedModel},
				EffortResolution:          contracts.EffortResolution{Requested: r.Fingerprint.RequestedEffort, Observed: r.Fingerprint.EffectiveEffortSignal},
				Usage:                     contracts.UsageSnapshot{InputTokens: contracts.UnknownInt(), OutputTokens: contracts.UnknownInt(), CachedTokens: contracts.UnknownInt(), USDAmount: contracts.UnknownFloat(), Source: "unknown"},
				OutOfScopeEffectsDetected: 0,
			}
			st.Runs[wid] = r
			lost = append(lost, r)
			changed = true
			if err := s.appendJSONL("runs.jsonl", r); err != nil {
				return err
			}
		}
		if changed {
			return s.saveRunsLocked(st)
		}
		return nil
	})
	return lost, err
}

func isTerminalState(st contracts.WorkerState) bool {
	switch st {
	case contracts.StateAbortedPolicy,
		contracts.StateDeferredQuota,
		contracts.StateTerminalIsolationFailed,
		contracts.StateTerminalFailed,
		contracts.StateTerminalSucceeded,
		contracts.StateTerminalBlockedDenied,
		contracts.StateTerminalRateLimited,
		contracts.StateTerminalTimedOut,
		contracts.StateTerminalLost,
		contracts.StateTerminalCancelled:
		return true
	default:
		return false
	}
}

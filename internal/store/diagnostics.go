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
	"slices"
	"strings"
	"syscall"
	"time"

	"delegate/internal/contracts"
)

type diagRegistryIndex struct {
	Evidence map[string]contracts.CapabilityEvidence  `json:"evidence"`  // evidence_id -> CapabilityEvidence
	Profiles map[string]contracts.CapabilityProfile   `json:"profiles"`  // fingerprint_id -> CapabilityProfile
	DiagRuns map[string]contracts.DiagnosticRunRecord `json:"diag_runs"` // diag_run_id -> DiagnosticRunRecord
}

func (s *Store) diagDir() string {
	return filepath.Join(s.dataDir, "diagnostics")
}

func (s *Store) ensureDiagDirs() error {
	for _, d := range []string{s.diagDir(), filepath.Join(s.diagDir(), "artifacts")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return fmt.Errorf("create diag dir %q: %w", d, err)
		}
	}
	return nil
}

func (s *Store) withDiagLock(fn func() error) error {
	if err := s.ensureDiagDirs(); err != nil {
		return err
	}
	lockPath := filepath.Join(s.diagDir(), ".diag.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("open diag lock: %w", err)
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("flock diag: %w", err)
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()
	return fn()
}

func (s *Store) loadDiagIndexLocked() (*diagRegistryIndex, error) {
	idx := &diagRegistryIndex{
		Evidence: map[string]contracts.CapabilityEvidence{},
		Profiles: map[string]contracts.CapabilityProfile{},
		DiagRuns: map[string]contracts.DiagnosticRunRecord{},
	}
	if err := readJSONFile(filepath.Join(s.diagDir(), "registry.json"), idx); err != nil {
		return nil, err
	}
	if idx.Evidence == nil {
		idx.Evidence = map[string]contracts.CapabilityEvidence{}
	}
	if idx.Profiles == nil {
		idx.Profiles = map[string]contracts.CapabilityProfile{}
	}
	if idx.DiagRuns == nil {
		idx.DiagRuns = map[string]contracts.DiagnosticRunRecord{}
	}
	return idx, nil
}

func (s *Store) saveDiagIndexLocked(idx *diagRegistryIndex) error {
	raw, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	scrubbed := []byte(s.scrubber.String(string(raw)))
	return writeBytesAtomic(filepath.Join(s.diagDir(), "registry.json"), scrubbed)
}

func (s *Store) appendDiagJSONL(filename string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	clean := s.scrubber.String(string(raw))
	f, err := os.OpenFile(filepath.Join(s.diagDir(), filename), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString(clean + "\n"); err != nil {
		return err
	}
	return f.Sync()
}

// SaveDiagArtifact persists redacted diagnostic probe/command logs cleanly under diagnostics/artifacts/.
func (s *Store) SaveDiagArtifact(name string, raw []byte) (string, string, error) {
	if err := s.ensureDiagDirs(); err != nil {
		return "", "", err
	}
	cleanName := filepath.Base(name)
	if cleanName == "." || cleanName == ".." || cleanName == "" {
		return "", "", contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "invalid diagnostic artifact name", contracts.CorrelationIDs{})
	}
	scrubbed := []byte(s.scrubber.String(string(raw)))
	sum := sha256.Sum256(scrubbed)
	digest := "sha256:" + hex.EncodeToString(sum[:])
	p := filepath.Join(s.diagDir(), "artifacts", cleanName)
	if err := writeBytesAtomic(p, scrubbed); err != nil {
		return "", "", err
	}
	return p, digest, nil
}

// SaveEvidence appends a redacted CapabilityEvidence record to history and updates the active index.
func (s *Store) SaveEvidence(ev contracts.CapabilityEvidence) (contracts.CapabilityEvidence, error) {
	if ev.EvidenceID == "" || ev.FingerprintID == "" || ev.CapabilityKey == "" {
		return ev, contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "evidence_id, fingerprint_id, and capability_key are required", contracts.CorrelationIDs{})
	}
	ev.SchemaVersion = contracts.SchemaCapabilityEvidence
	ev.Scope = s.scrubber.String(ev.Scope)
	ev.Limitations = s.scrubber.String(ev.Limitations)
	ev.InvalidatedReason = s.scrubber.String(ev.InvalidatedReason)
	err := s.withDiagLock(func() error {
		idx, err := s.loadDiagIndexLocked()
		if err != nil {
			return err
		}
		idx.Evidence[ev.EvidenceID] = ev
		if err := s.saveDiagIndexLocked(idx); err != nil {
			return err
		}
		return s.appendDiagJSONL("evidence_history.jsonl", ev)
	})
	return ev, err
}

// ListEvidence retrieves persisted evidence records filtered by optional criteria.
func (s *Store) ListEvidence(agentID, fingerprintID, capabilityKey string, includeSuperseded bool) ([]contracts.CapabilityEvidence, error) {
	var out []contracts.CapabilityEvidence
	err := s.withDiagLock(func() error {
		idx, err := s.loadDiagIndexLocked()
		if err != nil {
			return err
		}
		for _, ev := range idx.Evidence {
			if agentID != "" && ev.AgentID != agentID {
				continue
			}
			if fingerprintID != "" && ev.FingerprintID != fingerprintID {
				continue
			}
			if capabilityKey != "" && ev.CapabilityKey != capabilityKey {
				continue
			}
			if !includeSuperseded && ev.SupersededAtUTC != "" {
				continue
			}
			out = append(out, ev)
		}
		return nil
	})
	slices.SortFunc(out, func(a, b contracts.CapabilityEvidence) int {
		if c := strings.Compare(a.RecordedAtUTC, b.RecordedAtUTC); c != 0 {
			return c
		}
		return strings.Compare(a.EvidenceID, b.EvidenceID)
	})
	return out, err
}

// UpdateEvidenceFreshness updates freshness & invalidation reason in place cleanly while logging history.
func (s *Store) UpdateEvidenceFreshness(evidenceIDs []string, freshness contracts.EvidenceFreshness, invalidatedBy []string, reason string) error {
	if len(evidenceIDs) == 0 {
		return nil
	}
	target := make(map[string]bool, len(evidenceIDs))
	for _, id := range evidenceIDs {
		target[id] = true
	}
	cleanReason := s.scrubber.String(reason)
	return s.withDiagLock(func() error {
		idx, err := s.loadDiagIndexLocked()
		if err != nil {
			return err
		}
		changed := false
		for id, ev := range idx.Evidence {
			if !target[id] {
				continue
			}
			ev.Freshness = freshness
			ev.InvalidatedBy = append([]string(nil), invalidatedBy...)
			ev.InvalidatedReason = cleanReason
			if freshness == contracts.FreshnessStale || freshness == contracts.FreshnessExpired || freshness == contracts.FreshnessQuarantined {
				ev.SecurityEligible = false
			}
			idx.Evidence[id] = ev
			changed = true
			if err := s.appendDiagJSONL("evidence_history.jsonl", ev); err != nil {
				return err
			}
		}
		if changed {
			return s.saveDiagIndexLocked(idx)
		}
		return nil
	})
}

// SaveDiagnosticRun persists a redacted DiagnosticRunRecord and its append-only history line.
func (s *Store) SaveDiagnosticRun(run contracts.DiagnosticRunRecord) (contracts.DiagnosticRunRecord, error) {
	if run.DiagRunID == "" || run.FingerprintID == "" {
		return run, contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "diag_run_id and fingerprint_id are required", contracts.CorrelationIDs{})
	}
	run.SchemaVersion = contracts.SchemaDiagnosticRun
	for i := range run.Results {
		run.Results[i].Summary = s.scrubber.String(run.Results[i].Summary)
		run.Results[i].SkipOrBlockReason = s.scrubber.String(run.Results[i].SkipOrBlockReason)
		run.Results[i].Limitations = s.scrubber.String(run.Results[i].Limitations)
	}
	err := s.withDiagLock(func() error {
		idx, err := s.loadDiagIndexLocked()
		if err != nil {
			return err
		}
		idx.DiagRuns[run.DiagRunID] = run
		if err := s.saveDiagIndexLocked(idx); err != nil {
			return err
		}
		return s.appendDiagJSONL("diag_runs.jsonl", run)
	})
	return run, err
}

// ListDiagnosticRuns lists recorded diagnostic executions filtered by agent or fingerprint.
func (s *Store) ListDiagnosticRuns(agentID, fingerprintID string) ([]contracts.DiagnosticRunRecord, error) {
	var out []contracts.DiagnosticRunRecord
	err := s.withDiagLock(func() error {
		idx, err := s.loadDiagIndexLocked()
		if err != nil {
			return err
		}
		for _, r := range idx.DiagRuns {
			if agentID != "" && r.AgentID != agentID {
				continue
			}
			if fingerprintID != "" && r.FingerprintID != fingerprintID {
				continue
			}
			out = append(out, r)
		}
		return nil
	})
	slices.SortFunc(out, func(a, b contracts.DiagnosticRunRecord) int {
		if c := strings.Compare(a.StartedAtUTC, b.StartedAtUTC); c != 0 {
			return c
		}
		return strings.Compare(a.DiagRunID, b.DiagRunID)
	})
	return out, err
}

// SaveProfile saves the derived CapabilityProfile with monotonically incremented history revision.
func (s *Store) SaveProfile(prof contracts.CapabilityProfile) (contracts.CapabilityProfile, error) {
	if prof.FingerprintID == "" {
		return prof, contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "fingerprint_id required", contracts.CorrelationIDs{})
	}
	prof.SchemaVersion = contracts.SchemaCapabilityProfile
	err := s.withDiagLock(func() error {
		idx, err := s.loadDiagIndexLocked()
		if err != nil {
			return err
		}
		if prev, ok := idx.Profiles[prof.FingerprintID]; ok {
			prof.HistoryRevision = prev.HistoryRevision + 1
		} else if prof.HistoryRevision == 0 {
			prof.HistoryRevision = 1
		}
		idx.Profiles[prof.FingerprintID] = prof
		if err := s.saveDiagIndexLocked(idx); err != nil {
			return err
		}
		return s.appendDiagJSONL("profile_history.jsonl", prof)
	})
	return prof, err
}

// GetProfile retrieves the latest CapabilityProfile for fingerprintID.
func (s *Store) GetProfile(fingerprintID string) (contracts.CapabilityProfile, bool, error) {
	var prof contracts.CapabilityProfile
	var ok bool
	err := s.withDiagLock(func() error {
		idx, err := s.loadDiagIndexLocked()
		if err != nil {
			return err
		}
		prof, ok = idx.Profiles[fingerprintID]
		return nil
	})
	return prof, ok, err
}

// ListProfiles retrieves persisted CapabilityProfiles filtered optionally by agentID.
func (s *Store) ListProfiles(agentID string) ([]contracts.CapabilityProfile, error) {
	var out []contracts.CapabilityProfile
	err := s.withDiagLock(func() error {
		idx, err := s.loadDiagIndexLocked()
		if err != nil {
			return err
		}
		for _, p := range idx.Profiles {
			if agentID != "" && p.Fingerprint.AgentID != agentID {
				continue
			}
			out = append(out, p)
		}
		return nil
	})
	slices.SortFunc(out, func(a, b contracts.CapabilityProfile) int {
		if c := strings.Compare(a.Fingerprint.AgentID, b.Fingerprint.AgentID); c != 0 {
			return c
		}
		return strings.Compare(a.FingerprintID, b.FingerprintID)
	})
	return out, err
}

// ListProfileHistory returns all historical revisions appended to profile_history.jsonl.
func (s *Store) ListProfileHistory(agentID, fingerprintID string) ([]contracts.CapabilityProfile, error) {
	var out []contracts.CapabilityProfile
	err := s.withDiagLock(func() error {
		histPath := filepath.Join(s.diagDir(), "profile_history.jsonl")
		f, err := os.Open(histPath)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
		for sc.Scan() {
			var p contracts.CapabilityProfile
			if json.Unmarshal([]byte(sc.Text()), &p) == nil {
				if agentID != "" && p.Fingerprint.AgentID != agentID {
					continue
				}
				if fingerprintID != "" && p.FingerprintID != fingerprintID {
					continue
				}
				out = append(out, p)
			}
		}
		return sc.Err()
	})
	return out, err
}

// PurgeDiagnosticRecord removes any matching diagnostic artifact, diag run, or evidence record
// without adding sensitive metadata (invoked during AuditTombstone purge).
func (s *Store) PurgeDiagnosticRecord(recordID string) error {
	if recordID == "" {
		return nil
	}
	baseRec := filepath.Base(recordID)
	return s.withDiagLock(func() error {
		artDir := filepath.Join(s.diagDir(), "artifacts")
		if entries, err := os.ReadDir(artDir); err == nil {
			for _, ent := range entries {
				name := ent.Name()
				if name == baseRec || strings.HasPrefix(name, baseRec+".") || strings.Contains(name, "_"+baseRec+"_") || strings.Contains(name, "_"+baseRec+".") {
					_ = os.Remove(filepath.Join(artDir, name))
				}
			}
		}
		idx, err := s.loadDiagIndexLocked()
		if err != nil {
			return err
		}
		changed := false
		if _, ok := idx.Evidence[recordID]; ok {
			delete(idx.Evidence, recordID)
			changed = true
		}
		if _, ok := idx.DiagRuns[recordID]; ok {
			delete(idx.DiagRuns, recordID)
			changed = true
		}
		if changed {
			if err := s.saveDiagIndexLocked(idx); err != nil {
				return err
			}
		}
		if err := rewriteFilteredDiagJSONL(filepath.Join(s.diagDir(), "diag_runs.jsonl"), func(line string) bool {
			var r contracts.DiagnosticRunRecord
			if json.Unmarshal([]byte(line), &r) == nil {
				return r.DiagRunID != recordID && r.FingerprintID != recordID
			}
			return true
		}); err != nil {
			return err
		}
		return rewriteFilteredDiagJSONL(filepath.Join(s.diagDir(), "evidence_history.jsonl"), func(line string) bool {
			var ev contracts.CapabilityEvidence
			if json.Unmarshal([]byte(line), &ev) == nil {
				return ev.EvidenceID != recordID && ev.FingerprintID != recordID
			}
			return true
		})
	})
}

func rewriteFilteredDiagJSONL(path string, keep func(line string) bool) error {
	f, err := os.Open(path)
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
		l := sc.Text()
		if keep(l) {
			kept = append(kept, l)
		}
	}
	scanErr := sc.Err()
	_ = f.Close()
	if scanErr != nil {
		return scanErr
	}
	return writeJSONLinesAtomic(path, kept)
}

// ComputeDefaultExpiry computes standard ADR-005 expiry timestamp (30 days C1/C3, 90 days C2).
func ComputeDefaultExpiry(now time.Time, taxonomy string) string {
	days := 30
	if taxonomy == "C2_task_quality" {
		days = 90
	}
	return now.UTC().Add(time.Duration(days) * 24 * time.Hour).Format(time.RFC3339)
}

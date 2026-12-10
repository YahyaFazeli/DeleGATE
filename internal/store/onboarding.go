package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"delegate/internal/contracts"
)

type onboardingIndex struct {
	Reports     map[string]contracts.OnboardingReport `json:"reports"`      // onboarding_id -> OnboardingReport
	LatestAgent map[string]string                     `json:"latest_agent"` // agent_id -> latest onboarding_id
	Proposals   map[string]contracts.SkillProposal    `json:"proposals"`    // proposal_id -> SkillProposal
	Activations map[string]contracts.ActivationRecord `json:"activations"`  // activation_id -> ActivationRecord
}

func (s *Store) onboardDir() string {
	return filepath.Join(s.dataDir, "onboarding")
}

func (s *Store) withOnboardLock(fn func() error) error {
	dir := s.onboardDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create onboarding dir %q: %w", dir, err)
	}
	lockPath := filepath.Join(dir, ".onboarding.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("open onboarding lock: %w", err)
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("flock onboarding: %w", err)
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()
	return fn()
}

func (s *Store) loadOnboardIndexLocked() (*onboardingIndex, error) {
	idx := &onboardingIndex{
		Reports:     map[string]contracts.OnboardingReport{},
		LatestAgent: map[string]string{},
		Proposals:   map[string]contracts.SkillProposal{},
		Activations: map[string]contracts.ActivationRecord{},
	}
	if err := readJSONFile(filepath.Join(s.onboardDir(), "index.json"), idx); err != nil {
		return nil, err
	}
	if idx.Reports == nil {
		idx.Reports = map[string]contracts.OnboardingReport{}
	}
	if idx.LatestAgent == nil {
		idx.LatestAgent = map[string]string{}
	}
	if idx.Proposals == nil {
		idx.Proposals = map[string]contracts.SkillProposal{}
	}
	if idx.Activations == nil {
		idx.Activations = map[string]contracts.ActivationRecord{}
	}
	return idx, nil
}

func (s *Store) saveOnboardIndexLocked(idx *onboardingIndex) error {
	raw, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	clean := []byte(s.scrubber.String(string(raw)))
	return writeBytesAtomic(filepath.Join(s.onboardDir(), "index.json"), clean)
}

func (s *Store) appendOnboardJSONL(filename string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	clean := s.scrubber.String(string(raw))
	f, err := os.OpenFile(filepath.Join(s.onboardDir(), filename), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString(clean + "\n"); err != nil {
		return err
	}
	return f.Sync()
}

// SaveOnboardingReport persists a scrubbed OnboardingReport and its SkillProposal (initially PROPOSED, inactive).
func (s *Store) SaveOnboardingReport(rep contracts.OnboardingReport) (contracts.OnboardingReport, error) {
	if rep.OnboardingID == "" || rep.Discovery.AgentID == "" {
		return rep, contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "onboarding_id and agent_id are required", contracts.CorrelationIDs{})
	}
	if rep.SchemaVersion == "" {
		rep.SchemaVersion = contracts.SchemaOnboardingReport
	}
	// Scrub before persistence.
	raw, err := json.Marshal(rep)
	if err != nil {
		return rep, err
	}
	var clean contracts.OnboardingReport
	if err := json.Unmarshal([]byte(s.scrubber.String(string(raw))), &clean); err != nil {
		return rep, err
	}
	err = s.withOnboardLock(func() error {
		idx, err := s.loadOnboardIndexLocked()
		if err != nil {
			return err
		}
		idx.Reports[clean.OnboardingID] = clean
		idx.LatestAgent[clean.Discovery.AgentID] = clean.OnboardingID
		if clean.SkillProposal.ProposalID != "" {
			idx.Proposals[clean.SkillProposal.ProposalID] = clean.SkillProposal
			if err := s.appendOnboardJSONL("skill_proposals.jsonl", clean.SkillProposal); err != nil {
				return err
			}
		}
		if err := s.saveOnboardIndexLocked(idx); err != nil {
			return err
		}
		return s.appendOnboardJSONL("onboarding_reports.jsonl", clean)
	})
	return clean, err
}

// ListOnboardingReports returns persisted OnboardingReports filtered optionally by agentID, sorted oldest-to-newest.
func (s *Store) ListOnboardingReports(agentID string) ([]contracts.OnboardingReport, error) {
	var out []contracts.OnboardingReport
	err := s.withOnboardLock(func() error {
		f, err := os.Open(filepath.Join(s.onboardDir(), "onboarding_reports.jsonl"))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			var r contracts.OnboardingReport
			if json.Unmarshal([]byte(line), &r) == nil {
				if agentID == "" || r.Discovery.AgentID == agentID {
					out = append(out, r)
				}
			}
		}
		return sc.Err()
	})
	return out, err
}

// GetSkillProposal retrieves a persisted SkillProposal by ID.
func (s *Store) GetSkillProposal(proposalID string) (contracts.SkillProposal, bool, error) {
	var out contracts.SkillProposal
	var found bool
	err := s.withOnboardLock(func() error {
		idx, err := s.loadOnboardIndexLocked()
		if err != nil {
			return err
		}
		out, found = idx.Proposals[proposalID]
		return nil
	})
	return out, found, err
}

// SaveSkillProposal updates a persisted SkillProposal record.
func (s *Store) SaveSkillProposal(prop contracts.SkillProposal) error {
	if prop.ProposalID == "" {
		return contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "proposal_id is required", contracts.CorrelationIDs{})
	}
	return s.withOnboardLock(func() error {
		idx, err := s.loadOnboardIndexLocked()
		if err != nil {
			return err
		}
		idx.Proposals[prop.ProposalID] = prop
		if err := s.saveOnboardIndexLocked(idx); err != nil {
			return err
		}
		return s.appendOnboardJSONL("skill_proposals.jsonl", prop)
	})
}

// SaveActivationRecord persists an explicit human activation/rejection decision.
func (s *Store) SaveActivationRecord(rec contracts.ActivationRecord) error {
	if rec.ActivationID == "" || rec.AgentID == "" {
		return contracts.NewContractError(contracts.ErrCodeInvalidInput, "store", false, "activation_id and agent_id are required", contracts.CorrelationIDs{})
	}
	if rec.SchemaVersion == "" {
		rec.SchemaVersion = contracts.SchemaActivationRecord
	}
	return s.withOnboardLock(func() error {
		idx, err := s.loadOnboardIndexLocked()
		if err != nil {
			return err
		}
		idx.Activations[rec.ActivationID] = rec
		if err := s.saveOnboardIndexLocked(idx); err != nil {
			return err
		}
		return s.appendOnboardJSONL("activations.jsonl", rec)
	})
}

// ListActivations returns persisted ActivationRecords filtered optionally by agentID.
func (s *Store) ListActivations(agentID string) ([]contracts.ActivationRecord, error) {
	var out []contracts.ActivationRecord
	err := s.withOnboardLock(func() error {
		idx, err := s.loadOnboardIndexLocked()
		if err != nil {
			return err
		}
		for _, a := range idx.Activations {
			if agentID == "" || a.AgentID == agentID {
				out = append(out, a)
			}
		}
		slices.SortFunc(out, func(a, b contracts.ActivationRecord) int {
			return strings.Compare(a.ActivationID, b.ActivationID)
		})
		return nil
	})
	return out, err
}

// PurgeOnboardingRecord sweeps onboarding reports, proposals, and activations matching recordID cleanly (Q-15).
func (s *Store) PurgeOnboardingRecord(recordID string) error {
	if recordID == "" {
		return nil
	}
	return s.withOnboardLock(func() error {
		idx, err := s.loadOnboardIndexLocked()
		if err != nil {
			return err
		}
		changed := false
		if _, ok := idx.Reports[recordID]; ok {
			delete(idx.Reports, recordID)
			changed = true
		}
		if _, ok := idx.Proposals[recordID]; ok {
			delete(idx.Proposals, recordID)
			changed = true
		}
		if _, ok := idx.Activations[recordID]; ok {
			delete(idx.Activations, recordID)
			changed = true
		}
		if changed {
			if err := s.saveOnboardIndexLocked(idx); err != nil {
				return err
			}
		}
		if err := rewriteFilteredDiagJSONL(filepath.Join(s.onboardDir(), "onboarding_reports.jsonl"), func(line string) bool {
			var r contracts.OnboardingReport
			if json.Unmarshal([]byte(line), &r) == nil {
				return r.OnboardingID != recordID && r.Discovery.AgentID != recordID
			}
			return true
		}); err != nil {
			return err
		}
		if err := rewriteFilteredDiagJSONL(filepath.Join(s.onboardDir(), "skill_proposals.jsonl"), func(line string) bool {
			var p contracts.SkillProposal
			if json.Unmarshal([]byte(line), &p) == nil {
				return p.ProposalID != recordID && p.FingerprintID != recordID
			}
			return true
		}); err != nil {
			return err
		}
		return rewriteFilteredDiagJSONL(filepath.Join(s.onboardDir(), "activations.jsonl"), func(line string) bool {
			var a contracts.ActivationRecord
			if json.Unmarshal([]byte(line), &a) == nil {
				return a.ActivationID != recordID && a.FingerprintID != recordID
			}
			return true
		})
	})
}

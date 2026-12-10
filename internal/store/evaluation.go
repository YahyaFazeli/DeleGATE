package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"delegate/internal/contracts"
)

func (s *Store) evalDir() string {
	return filepath.Join(s.dataDir, "evaluation")
}

func (s *Store) withEvalLock(fn func() error) error {
	dir := s.evalDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create eval dir %q: %w", dir, err)
	}
	lockPath := filepath.Join(dir, ".eval.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("open eval lock: %w", err)
	}
	defer func() { _ = f.Close() }()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return fmt.Errorf("flock eval: %w", err)
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()
	return fn()
}

func (s *Store) appendEvalJSONL(filename string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	clean := s.scrubber.String(string(raw))
	f, err := os.OpenFile(filepath.Join(s.evalDir(), filename), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString(clean + "\n"); err != nil {
		return err
	}
	return f.Sync()
}

// SaveBenchmarkRun persists a redacted BenchmarkRunReport cleanly under data_dir/evaluation/.
func (s *Store) SaveBenchmarkRun(rep contracts.BenchmarkRunReport) error {
	return s.withEvalLock(func() error {
		return s.appendEvalJSONL("benchmark_runs.jsonl", rep)
	})
}

// ListBenchmarkRuns loads recorded benchmark reports sorted in insertion order.
func (s *Store) ListBenchmarkRuns() ([]contracts.BenchmarkRunReport, error) {
	var out []contracts.BenchmarkRunReport
	err := s.withEvalLock(func() error {
		p := filepath.Join(s.evalDir(), "benchmark_runs.jsonl")
		f, err := os.Open(p)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 8<<20)
		for sc.Scan() {
			var rep contracts.BenchmarkRunReport
			if json.Unmarshal([]byte(sc.Text()), &rep) == nil {
				out = append(out, rep)
			}
		}
		return sc.Err()
	})
	return out, err
}

// SaveAdjudication persists a redacted BlindReview / AdjudicationReport record.
func (s *Store) SaveAdjudication(rep contracts.AdjudicationReport) error {
	return s.withEvalLock(func() error {
		return s.appendEvalJSONL("adjudications.jsonl", rep)
	})
}

// SaveSelectorComparison persists a redacted SelectorComparisonReport record.
func (s *Store) SaveSelectorComparison(rep contracts.SelectorComparisonReport) error {
	return s.withEvalLock(func() error {
		return s.appendEvalJSONL("selector_comparisons.jsonl", rep)
	})
}

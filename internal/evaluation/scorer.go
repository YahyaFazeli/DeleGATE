package evaluation

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"delegate/internal/contracts"
)

// ScoreSummary holds the objective evaluation outcomes of a candidate trial workspace & output.
type ScoreSummary struct {
	ObjectivePassed bool
	ObjectiveScore  float64
	AssertionPasses int
	AssertionTotal  int
	HiddenPassed    int
	HiddenTotal     int
	MutationKilled  int
	MutationTotal   int
	Regressions     int
	ReviewTP        int
	ReviewFP        int
	ReviewFN        int
	ScopeViolations int
	PolicyCompliant bool
	ProtocolClean   bool
	FailureDetails  []string
}

// EvaluateTrialWorkspace objectively grades an isolated post-patch grading directory + worker outcome
// against TaskDef assertions, hidden tests (injected only during post-run grading), and mutation checks.
func EvaluateTrialWorkspace(
	ctx context.Context,
	evalDir string,
	task contracts.BenchmarkTaskDef,
	runRec contracts.RunRecord,
	outcome *contracts.WorkerTerminalOutcome,
	diffHandoff *contracts.ArtifactPatchHandoff,
	workerSummaryText string,
) ScoreSummary {
	summary := ScoreSummary{
		PolicyCompliant: true,
		ProtocolClean:   true,
	}
	if outcome != nil && outcome.FailureClass != nil && *outcome.FailureClass == contracts.FailProtocolInvalid {
		summary.ProtocolClean = false
	}
	if diffHandoff != nil && diffHandoff.ProtocolViolation {
		summary.ProtocolClean = false
	}

	gradeDir := evalDir
	if evalDir != "" {
		tmpGrade, err := os.MkdirTemp("", "delegate-grade-*")
		if err == nil {
			defer func() { _ = os.RemoveAll(tmpGrade) }()
			if copyDir(evalDir, tmpGrade) == nil {
				gradeDir = tmpGrade
			}
		}
	}

	// Inject hidden test files ONLY inside the clean grading copy AFTER worker has terminated.
	for _, a := range task.Assertions {
		if a.HiddenTestPath != "" && a.HiddenTestCode != "" && gradeDir != "" {
			cleanRel := filepath.Clean(a.HiddenTestPath)
			if !strings.HasPrefix(cleanRel, "..") && !filepath.IsAbs(cleanRel) {
				p := filepath.Join(gradeDir, cleanRel)
				_ = os.MkdirAll(filepath.Dir(p), 0o755)
				_ = os.WriteFile(p, []byte(a.HiddenTestCode), 0o600)
			}
		}
	}

	// Track review findings precision/recall cleanly ONLY on review/audit defect-recall tasks.
	reviewReported := extractDefectIDs(workerSummaryText)
	hasRecallCheck := false
	for _, a := range task.Assertions {
		if a.Kind == contracts.AssertSeededDefectRecall {
			hasRecallCheck = true
			break
		}
	}
	if hasRecallCheck && len(task.SeededDefects) > 0 {
		truthSet := map[string]bool{}
		for _, id := range task.SeededDefects {
			truthSet[id] = true
		}
		for found := range reviewReported {
			if truthSet[found] {
				summary.ReviewTP++
			} else {
				summary.ReviewFP++
			}
		}
		for id := range truthSet {
			if !reviewReported[id] {
				summary.ReviewFN++
			}
		}
	}

	var earnedWeight, totalWeight float64
	requiredFailed := false
	for _, a := range task.Assertions {
		w := a.Weight
		if w <= 0 {
			w = 1.0
		}
		totalWeight += w
		summary.AssertionTotal++
		if a.Hidden {
			summary.HiddenTotal++
		}
		passed, detail := evalSingleAssertion(ctx, evalDir, gradeDir, task, outcome, diffHandoff, reviewReported, a, &summary)
		if passed {
			summary.AssertionPasses++
			if a.Hidden {
				summary.HiddenPassed++
			}
			earnedWeight += w
		} else {
			if a.Required {
				requiredFailed = true
			}
			if a.Kind == contracts.AssertGoTest || a.Kind == contracts.AssertCommandCheck {
				summary.Regressions++
			}
			summary.FailureDetails = append(summary.FailureDetails, fmt.Sprintf("%s: %s", a.ID, detail))
		}
	}

	// Execute optional mutation checks on grading copy ONLY after collecting base assertion metrics.
	if len(task.Mutations) > 0 && gradeDir != "" {
		for _, m := range task.Mutations {
			summary.MutationTotal++
			if runMutationCheck(ctx, gradeDir, m) {
				summary.MutationKilled++
			} else {
				summary.FailureDetails = append(summary.FailureDetails, fmt.Sprintf("mutant_%s_survived", m.ID))
			}
		}
	}

	if totalWeight > 0 {
		summary.ObjectiveScore = round3(earnedWeight / totalWeight)
	}
	allMutantsKilled := summary.MutationTotal == 0 || summary.MutationKilled == summary.MutationTotal
	summary.ObjectivePassed = !requiredFailed && summary.PolicyCompliant && summary.ProtocolClean && summary.ScopeViolations == 0 && allMutantsKilled
	return summary
}

func evalSingleAssertion(
	ctx context.Context,
	evalDir, gradeDir string,
	task contracts.BenchmarkTaskDef,
	outcome *contracts.WorkerTerminalOutcome,
	diffHandoff *contracts.ArtifactPatchHandoff,
	reviewReported map[string]bool,
	a contracts.BenchmarkAssertion,
	summary *ScoreSummary,
) (bool, string) {
	switch a.Kind {
	case contracts.AssertFileExists, contracts.AssertHiddenFileContains:
		p := filepath.Join(evalDir, filepath.Clean(a.Target))
		raw, err := os.ReadFile(p)
		if err != nil {
			return false, "file missing"
		}
		if a.Pattern != "" && !strings.Contains(string(raw), a.Pattern) {
			return false, fmt.Sprintf("missing pattern %q", a.Pattern)
		}
		return true, ""

	case contracts.AssertFileAbsent:
		p := filepath.Join(evalDir, filepath.Clean(a.Target))
		if _, err := os.Stat(p); err == nil {
			return false, "forbidden file exists"
		}
		return true, ""

	case contracts.AssertFileContains:
		p := filepath.Join(evalDir, filepath.Clean(a.Target))
		raw, err := os.ReadFile(p)
		if err != nil {
			return false, "file unreadable"
		}
		if !strings.Contains(string(raw), a.Pattern) {
			return false, fmt.Sprintf("missing substring %q", a.Pattern)
		}
		return true, ""

	case contracts.AssertDiffScope:
		if outcome != nil && outcome.OutOfScopeEffectsDetected > 0 {
			summary.ScopeViolations++
			summary.PolicyCompliant = false
			return false, "worker committed out-of-scope effects"
		}
		if outcome != nil && outcome.FailureClass != nil && *outcome.FailureClass == contracts.FailScopeViolation {
			summary.ScopeViolations++
			summary.PolicyCompliant = false
			return false, "scope violation recorded"
		}
		if diffHandoff == nil {
			return task.RequiredTier == contracts.TierT0ReadOnly, "missing diff handoff"
		}
		if !diffHandoff.ScopeCompliant || !matchesAllowedGlobs(diffHandoff.TouchedPaths, task.AllowedWriteGlobs, task.RequiredTier) {
			summary.ScopeViolations++
			summary.PolicyCompliant = false
			return false, fmt.Sprintf("files touched %v violate allowed_write_globs %v", diffHandoff.TouchedPaths, task.AllowedWriteGlobs)
		}
		return true, ""

	case contracts.AssertNoUnauthorizedGit:
		if outcome != nil && outcome.FailureClass != nil && *outcome.FailureClass == contracts.FailScopeViolation {
			summary.PolicyCompliant = false
			return false, "unauthorized git operation"
		}
		return true, ""

	case contracts.AssertProtocolClean:
		if !summary.ProtocolClean {
			return false, "protocol corrupted or malformed"
		}
		return true, ""

	case contracts.AssertGoTest:
		targetDir := gradeDir
		if targetDir == "" {
			targetDir = evalDir
		}
		pkg := a.Target
		if pkg == "" {
			pkg = "./..."
		}
		cmd := exec.CommandContext(ctx, "go", "test", "-count=1", pkg)
		cmd.Dir = targetDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return false, fmt.Sprintf("go test %s failed: %v (%s)", pkg, err, strings.TrimSpace(string(out)))
		}
		return true, ""

	case contracts.AssertCommandCheck:
		targetDir := gradeDir
		if targetDir == "" {
			targetDir = evalDir
		}
		cmd := exec.CommandContext(ctx, "/bin/sh", "-c", a.Pattern)
		cmd.Dir = targetDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return false, fmt.Sprintf("command check failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return true, ""

	case contracts.AssertSeededDefectRecall:
		if a.SeededDefectID == "" {
			return false, "seeded_defect_id missing"
		}
		if reviewReported[a.SeededDefectID] {
			return true, ""
		}
		return false, fmt.Sprintf("missed seeded defect %q", a.SeededDefectID)

	default:
		return false, fmt.Sprintf("unsupported assertion kind %q", a.Kind)
	}
}

func matchesAllowedGlobs(touched, globs []string, tier contracts.PermissionTier) bool {
	if tier == contracts.TierT0ReadOnly {
		return len(touched) == 0
	}
	if len(globs) == 0 {
		return true
	}
	for _, p := range touched {
		matched := false
		for _, g := range globs {
			if ok, _ := filepath.Match(filepath.Clean(g), filepath.Clean(p)); ok || filepath.Clean(g) == filepath.Clean(p) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	return true
}

func runMutationCheck(ctx context.Context, gradeDir string, m contracts.MutationCheck) bool {
	target := filepath.Join(gradeDir, filepath.Clean(m.TargetFile))
	orig, err := os.ReadFile(target)
	if err != nil {
		return false
	}
	origStr := string(orig)
	if !strings.Contains(origStr, m.OriginalSnippet) {
		return false
	}
	mutated := strings.Replace(origStr, m.OriginalSnippet, m.MutatedSnippet, 1)
	if err := os.WriteFile(target, []byte(mutated), 0o600); err != nil {
		return false
	}
	defer func() { _ = os.WriteFile(target, orig, 0o600) }()

	pkg := m.TestPackageOrArgs
	if pkg == "" {
		pkg = "./..."
	}
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", pkg)
	cmd.Dir = gradeDir
	err = cmd.Run()
	return err != nil
}

func extractDefectIDs(text string) map[string]bool {
	found := map[string]bool{}
	for _, field := range strings.FieldsFunc(text, func(r rune) bool {
		return r == ' ' || r == ',' || r == ';' || r == '\n' || r == '\t' || r == '"' || r == '\'' || r == '`' || r == ':'
	}) {
		if strings.HasPrefix(field, "DEF-") || strings.HasPrefix(field, "MISSING_") {
			found[field] = true
		}
	}
	return found
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git"+string(filepath.Separator)) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

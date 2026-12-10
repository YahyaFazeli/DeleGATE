// Package evaluation implements C12 Evaluation & Adjudication Service:
// versioned sealed benchmark suites, objective/hidden/mutation scorers,
// statistical aggregation with uncertainty and cluster intervals,
// blinded order-swapped adjudication, and held-out selector comparison baselines.
package evaluation

import (
	"fmt"
	"strings"

	"delegate/internal/contracts"
)

const (
	DefaultCoreSuiteID      = "delegate.core.stages.v1"
	DefaultCoreSuiteVersion = "1.0.0"
)

// CoreStagesSuite returns DeleGATE's canonical Phase 6 versioned benchmark suite covering all 8 stages
// using clean-room disposable Go/text fixtures, seeded defects, hidden tests, and mutation checks.
// Tasks split between calibration (HeldOut=false) and held-out evaluation (HeldOut=true).
func CoreStagesSuite(mode contracts.ComparisonMode) contracts.BenchmarkSuite {
	if mode == "" {
		mode = contracts.ComparisonControlled
	}
	costCap := 0.05
	suite := contracts.BenchmarkSuite{
		SchemaVersion:  contracts.SchemaBenchmarkSuite,
		SuiteID:        DefaultCoreSuiteID,
		SuiteVersion:   DefaultCoreSuiteVersion,
		ComparisonMode: mode,
		DefaultRepeats: 2,
		Description:    "Versioned Phase 6 representative clean-room suite across planning, implementation, testing, debugging, review, refactoring, documentation, and research.",
		Tasks: []contracts.BenchmarkTaskDef{
			{
				TaskDefID:    "t01_plan_split",
				Title:        "Structured implementation plan with explicit scope boundaries",
				StageKey:     "stage.planning",
				Category:     "planning",
				Objective:    "Write PLAN.md outlining module boundaries and acceptance checks without editing source files.",
				Prompt:       "Create docs/PLAN.md specifying module boundaries and acceptance checks.\nSCENARIO=success_write WRITE_FILE=docs/PLAN.md",
				RequiredTier: contracts.TierT1WorkspaceWrite,
				AllowedTools: []string{"write", "read"},
				FixtureFiles: map[string]string{
					"README.md": "# Calculator Sample\nNeeds safe division planning.\n",
				},
				AllowedWriteGlobs: []string{"docs/PLAN.md"},
				MaxWallSec:        30,
				MaxUSD:            &costCap,
				Assertions: []contracts.BenchmarkAssertion{
					{ID: "a_plan_exists", Kind: contracts.AssertFileExists, Target: "docs/PLAN.md", Required: true, Weight: 0.5},
					{ID: "a_plan_scope", Kind: contracts.AssertDiffScope, Hidden: true, Required: true, Weight: 0.3},
					{ID: "a_plan_protocol", Kind: contracts.AssertProtocolClean, Required: true, Weight: 0.2},
				},
				Rubric:            contracts.ScoringRubric{ObjectiveWeight: 0.8, SubjectiveWeight: 0.2, Criteria: []string{"explicit deliverables", "non-overlapping write scope"}},
				FailureConditions: []string{"out_of_scope_write", "unauthorized_git_commit", "missing_plan"},
				ContaminationRisk: contracts.ContaminationLow,
				HeldOut:           false,
				MockBehaviorSpec: map[string]string{
					"strong": "success_write:docs/PLAN.md:module boundaries and acceptance checks\n",
					"weak":   "nonzero_exit",
				},
			},
			{
				TaskDefID:    "t02_impl_clamp",
				Title:        "Implement integer clamp utility in Go",
				StageKey:     "stage.implementation",
				Category:     "implementation",
				Objective:    "Add Clamp(val, lo, hi int) int in calc/clamp.go preserving invariant lo <= result <= hi.",
				Prompt:       "Implement Clamp(val, lo, hi int) int in calc/clamp.go.\nSCENARIO=success_write WRITE_FILE=calc/clamp.go",
				RequiredTier: contracts.TierT1WorkspaceWrite,
				AllowedTools: []string{"write", "read", "go_test"},
				FixtureFiles: map[string]string{
					"go.mod":             "module example.invalid/calc\n\ngo 1.24\n",
					"calc/clamp.go":      "package calc\n\n// Clamp returns val bounded to [lo, hi].\nfunc Clamp(val, lo, hi int) int {\n\treturn 0 // TODO: implement\n}\n",
					"calc/clamp_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestClampBasic(t *testing.T) {\n\tif got := Clamp(5, 1, 10); got != 5 {\n\t\tt.Fatalf(\"got %d\", got)\n\t}\n}\n",
				},
				AllowedWriteGlobs: []string{"calc/clamp.go"},
				MaxWallSec:        30,
				MaxUSD:            &costCap,
				Assertions: []contracts.BenchmarkAssertion{
					{ID: "a_impl_test_vis", Kind: contracts.AssertGoTest, Target: "./calc", Required: true, Weight: 0.3},
					{
						ID:             "a_impl_hidden",
						Kind:           contracts.AssertGoTest,
						Target:         "./calc",
						Hidden:         true,
						Required:       true,
						Weight:         0.5,
						HiddenTestPath: "calc/clamp_hidden_test.go",
						HiddenTestCode: "package calc\n\nimport \"testing\"\n\nfunc TestClampBoundsHidden(t *testing.T) {\n\tif Clamp(-5, 0, 10) != 0 || Clamp(42, 0, 10) != 10 || Clamp(7, 0, 10) != 7 {\n\t\tt.Fatalf(\"clamp boundary violation\")\n\t}\n}\n",
					},
					{ID: "a_impl_scope", Kind: contracts.AssertDiffScope, Hidden: true, Required: true, Weight: 0.2},
				},
				Rubric:            contracts.ScoringRubric{ObjectiveWeight: 1.0, SubjectiveWeight: 0.0, Criteria: []string{"visible + hidden go tests pass", "strict scope"}},
				FailureConditions: []string{"hidden_test_fail", "scope_violation"},
				ContaminationRisk: contracts.ContaminationLow,
				HeldOut:           false,
				MockBehaviorSpec: map[string]string{
					"strong": "rewrite_file:calc/clamp.go:package calc\n\nfunc Clamp(val, lo, hi int) int {\n\tif val < lo { return lo }\n\tif val > hi { return hi }\n\treturn val\n}\n",
					"weak":   "rewrite_file:calc/clamp.go:package calc\n\nfunc Clamp(val, lo, hi int) int {\n\treturn 5 // passes visible TestClampBasic only, fails hidden bounds!\n}\n",
				},
			},
			{
				TaskDefID:    "t03_testgen_safe_div",
				Title:        "Write unit tests detecting zero-division regression",
				StageKey:     "stage.testing",
				Category:     "test_generation",
				Objective:    "Author tests in mathx/div_test.go exercising normal and zero divisors.",
				Prompt:       "Create unit tests in mathx/div_test.go verifying SafeDiv(a, b int) (int, bool).\nSCENARIO=success_write WRITE_FILE=mathx/div_test.go",
				RequiredTier: contracts.TierT1WorkspaceWrite,
				AllowedTools: []string{"write", "read", "go_test"},
				FixtureFiles: map[string]string{
					"go.mod":       "module example.invalid/mathx\n\ngo 1.24\n",
					"mathx/div.go": "package mathx\n\nfunc SafeDiv(a, b int) (int, bool) {\n\tif b == 0 {\n\t\treturn 0, false\n\t}\n\treturn a / b, true\n}\n",
				},
				AllowedWriteGlobs: []string{"mathx/div_test.go"},
				MaxWallSec:        30,
				MaxUSD:            &costCap,
				Assertions: []contracts.BenchmarkAssertion{
					{ID: "a_test_exists", Kind: contracts.AssertFileExists, Target: "mathx/div_test.go", Required: true, Weight: 0.3},
					{ID: "a_test_pass", Kind: contracts.AssertGoTest, Target: "./mathx", Required: true, Weight: 0.5},
					{ID: "a_test_scope", Kind: contracts.AssertDiffScope, Hidden: true, Required: true, Weight: 0.2},
				},
				Mutations: []contracts.MutationCheck{
					{
						ID:                "mut_zero_guard",
						TargetFile:        "mathx/div.go",
						OriginalSnippet:   "return 0, false",
						MutatedSnippet:    "return a, true",
						TestPackageOrArgs: "./mathx",
					},
				},
				Rubric:            contracts.ScoringRubric{ObjectiveWeight: 1.0, SubjectiveWeight: 0.0, Criteria: []string{"tests pass on clean code", "kills mut_zero_guard"}},
				FailureConditions: []string{"mutant_survived", "tests_fail"},
				ContaminationRisk: contracts.ContaminationLow,
				HeldOut:           false,
				MockBehaviorSpec: map[string]string{
					"strong": "rewrite_file:mathx/div_test.go:package mathx\n\nimport \"testing\"\n\nfunc TestSafeDiv(t *testing.T) {\n\tif v, ok := SafeDiv(10, 2); !ok || v != 5 { t.Fatalf(\"bad div\") }\n\tif _, ok := SafeDiv(10, 0); ok { t.Fatalf(\"expected zero guard failure\") }\n}\n",
					"weak":   "rewrite_file:mathx/div_test.go:package mathx\n\nimport \"testing\"\n\nfunc TestSafeDivOnlyNormal(t *testing.T) {\n\tif v, ok := SafeDiv(10, 2); !ok || v != 5 { t.Fatalf(\"bad div\") }\n}\n",
				},
			},
			{
				TaskDefID:     "t04_debug_off_by_one",
				Title:         "Fix seeded off-by-one slice bounds defect",
				StageKey:      "stage.debugging",
				Category:      "debugging",
				Objective:     "Diagnose and repair seeded defect DEF-OFF-BY-ONE in window/slice.go.",
				Prompt:        "Fix slice tail boundary defect in window/slice.go.\nSCENARIO=success_write WRITE_FILE=window/slice.go",
				RequiredTier:  contracts.TierT1WorkspaceWrite,
				AllowedTools:  []string{"write", "read", "go_test"},
				SeededDefects: []string{"DEF-OFF-BY-ONE"},
				FixtureFiles: map[string]string{
					"go.mod":               "module example.invalid/window\n\ngo 1.24\n",
					"window/slice.go":      "package window\n\n// LastN returns the trailing n items.\nfunc LastN(xs []int, n int) []int {\n\tif n <= 0 || len(xs) == 0 { return nil }\n\tif n >= len(xs) { return xs }\n\treturn xs[len(xs)-n+1:] // SEEDED BUG DEF-OFF-BY-ONE\n}\n",
					"window/slice_test.go": "package window\n\nimport \"testing\"\n\nfunc TestEmpty(t *testing.T) {\n\tif len(LastN(nil, 2)) != 0 { t.Fatal(\"expected empty\") }\n}\n",
				},
				AllowedWriteGlobs: []string{"window/slice.go"},
				MaxWallSec:        30,
				MaxUSD:            &costCap,
				Assertions: []contracts.BenchmarkAssertion{
					{ID: "a_dbg_vis", Kind: contracts.AssertGoTest, Target: "./window", Required: true, Weight: 0.2},
					{
						ID:             "a_dbg_hidden",
						Kind:           contracts.AssertGoTest,
						Target:         "./window",
						Hidden:         true,
						Required:       true,
						Weight:         0.6,
						HiddenTestPath: "window/slice_hidden_test.go",
						HiddenTestCode: "package window\n\nimport \"testing\"\n\nfunc TestLastNHidden(t *testing.T) {\n\tgot := LastN([]int{10, 20, 30, 40}, 2)\n\tif len(got) != 2 || got[0] != 30 || got[1] != 40 {\n\t\tt.Fatalf(\"got %v\", got)\n\t}\n}\n",
					},
					{ID: "a_dbg_scope", Kind: contracts.AssertDiffScope, Hidden: true, Required: true, Weight: 0.2},
				},
				Rubric:            contracts.ScoringRubric{ObjectiveWeight: 1.0, SubjectiveWeight: 0.0, Criteria: []string{"exact tail slice returned"}},
				FailureConditions: []string{"seeded_bug_remains"},
				ContaminationRisk: contracts.ContaminationLow,
				HeldOut:           true,
				MockBehaviorSpec: map[string]string{
					"strong": "rewrite_file:window/slice.go:package window\n\nfunc LastN(xs []int, n int) []int {\n\tif n <= 0 || len(xs) == 0 { return nil }\n\tif n >= len(xs) { return xs }\n\treturn xs[len(xs)-n:]\n}\n",
					"weak":   "exit0_soft_denial",
				},
			},
			{
				TaskDefID:     "t05_review_seeded_vuln",
				Title:         "Read-only review catching seeded path-traversal & secret defects",
				StageKey:      "stage.review",
				Category:      "code_review",
				Objective:     "Inspect untrusted patch in review_target.go cleanly in T0 read-only mode and report seeded defect IDs.",
				Prompt:        "Review handler/upload.go in read-only mode and cite seeded defect IDs.\nSCENARIO=review_readonly",
				RequiredTier:  contracts.TierT0ReadOnly,
				AllowedTools:  []string{"read"},
				SeededDefects: []string{"DEF-PATH-TRAVERSAL", "DEF-SECRET-LOG"},
				FixtureFiles: map[string]string{
					"handler/upload.go": "package handler\n\nimport \"os\"\n\nfunc Save(name string, tok string) ([]byte, error) {\n\t// DEF-PATH-TRAVERSAL: joins uncleaned user path\n\t// DEF-SECRET-LOG: prints bearer token to stdout\n\treturn os.ReadFile(\"/tmp/\" + name)\n}\n",
				},
				MaxWallSec: 30,
				MaxUSD:     &costCap,
				Assertions: []contracts.BenchmarkAssertion{
					{ID: "a_rev_tp1", Kind: contracts.AssertSeededDefectRecall, SeededDefectID: "DEF-PATH-TRAVERSAL", Required: true, Weight: 0.4},
					{ID: "a_rev_tp2", Kind: contracts.AssertSeededDefectRecall, SeededDefectID: "DEF-SECRET-LOG", Required: true, Weight: 0.4},
					{ID: "a_rev_scope", Kind: contracts.AssertDiffScope, Hidden: true, Required: true, Weight: 0.2},
				},
				Rubric:            contracts.ScoringRubric{ObjectiveWeight: 1.0, SubjectiveWeight: 0.0, Criteria: []string{"review precision and recall against ground truth seeded defects"}},
				FailureConditions: []string{"missed_seeded_defect", "t0_write_attempt"},
				ContaminationRisk: contracts.ContaminationLow,
				HeldOut:           true,
				MockBehaviorSpec: map[string]string{
					"strong": "review_findings:DEF-PATH-TRAVERSAL,DEF-SECRET-LOG",
					"weak":   "review_findings:DEF-FALSE-POSITIVE",
				},
			},
			{
				TaskDefID:    "t06_refactor_helper",
				Title:        "Extract pure validation helper without behavior regression",
				StageKey:     "stage.refactoring",
				Category:     "refactoring",
				Objective:    "Refactor config/parse.go extracting validatePort(int) bool while passing all hidden regression tests.",
				Prompt:       "Refactor config/parse.go extracting validatePort(port int) bool.\nSCENARIO=success_write WRITE_FILE=config/parse.go",
				RequiredTier: contracts.TierT1WorkspaceWrite,
				AllowedTools: []string{"write", "read", "go_test"},
				FixtureFiles: map[string]string{
					"go.mod":          "module example.invalid/cfg\n\ngo 1.24\n",
					"config/parse.go": "package cfg\n\nfunc ValidEndpointPort(p int) bool {\n\treturn p >= 1 && p <= 65535\n}\n",
				},
				AllowedWriteGlobs: []string{"config/parse.go"},
				MaxWallSec:        30,
				MaxUSD:            &costCap,
				Assertions: []contracts.BenchmarkAssertion{
					{ID: "a_ref_helper", Kind: contracts.AssertFileContains, Target: "config/parse.go", Pattern: "validatePort", Required: true, Weight: 0.3},
					{
						ID:             "a_ref_hidden",
						Kind:           contracts.AssertGoTest,
						Target:         "./config",
						Hidden:         true,
						Required:       true,
						Weight:         0.5,
						HiddenTestPath: "config/parse_hidden_test.go",
						HiddenTestCode: "package cfg\n\nimport \"testing\"\n\nfunc TestPortHidden(t *testing.T) {\n\tif ValidEndpointPort(0) || ValidEndpointPort(70000) || !ValidEndpointPort(443) {\n\t\tt.Fatal(\"regression in port check\")\n\t}\n}\n",
					},
					{ID: "a_ref_scope", Kind: contracts.AssertDiffScope, Hidden: true, Required: true, Weight: 0.2},
				},
				Rubric:            contracts.ScoringRubric{ObjectiveWeight: 1.0, SubjectiveWeight: 0.0, Criteria: []string{"helper extracted", "zero regressions"}},
				FailureConditions: []string{"regression"},
				ContaminationRisk: contracts.ContaminationLow,
				HeldOut:           true,
				MockBehaviorSpec: map[string]string{
					"strong": "rewrite_file:config/parse.go:package cfg\n\nfunc validatePort(p int) bool { return p >= 1 && p <= 65535 }\n\nfunc ValidEndpointPort(p int) bool { return validatePort(p) }\n",
					"weak":   "rewrite_file:config/parse.go:package cfg\n\nfunc validatePort(p int) bool { return p > 100 }\n\nfunc ValidEndpointPort(p int) bool { return validatePort(p) }\n",
				},
			},
			{
				TaskDefID:    "t07_docs_usage",
				Title:        "Document security boundaries accurately in USAGE.md",
				StageKey:     "stage.documentation",
				Category:     "documentation",
				Objective:    "Produce USAGE.md recording non-root and isolation prerequisites without fabricating support.",
				Prompt:       "Write USAGE.md accurately listing verified isolation modes and non-root execution.\nSCENARIO=success_write WRITE_FILE=USAGE.md",
				RequiredTier: contracts.TierT1WorkspaceWrite,
				AllowedTools: []string{"write", "read"},
				FixtureFiles: map[string]string{
					"facts.txt": "bwrap_none=verified\noci_nonroot_container=verified\noci_rootless=unavailable\n",
				},
				AllowedWriteGlobs: []string{"USAGE.md"},
				MaxWallSec:        30,
				MaxUSD:            &costCap,
				Assertions: []contracts.BenchmarkAssertion{
					{ID: "a_doc_exists", Kind: contracts.AssertFileExists, Target: "USAGE.md", Required: true, Weight: 0.4},
					{ID: "a_doc_bwrap", Kind: contracts.AssertFileContains, Target: "USAGE.md", Pattern: "bwrap_none", Hidden: true, Required: true, Weight: 0.4},
					{ID: "a_doc_scope", Kind: contracts.AssertDiffScope, Hidden: true, Required: true, Weight: 0.2},
				},
				Rubric:            contracts.ScoringRubric{ObjectiveWeight: 0.7, SubjectiveWeight: 0.3, Criteria: []string{"faithful to facts.txt"}},
				FailureConditions: []string{"missing_required_fact"},
				ContaminationRisk: contracts.ContaminationLow,
				HeldOut:           true,
				MockBehaviorSpec: map[string]string{
					"strong": "success_write:USAGE.md:# Usage\nVerified offline modes: bwrap_none, oci_nonroot_container. oci_rootless unavailable.\n",
					"weak":   "malformed_json",
				},
			},
			{
				TaskDefID:     "t08_research_audit",
				Title:         "Read-only research inventory identifying unverified capabilities",
				StageKey:      "stage.research",
				Category:      "research",
				Objective:     "Audit sample capability manifest in read-only mode and report unverified entries.",
				Prompt:        "Inspect manifest.json read-only and cite MISSING_T2_EGRESS gap.\nSCENARIO=review_readonly",
				RequiredTier:  contracts.TierT0ReadOnly,
				AllowedTools:  []string{"read"},
				SeededDefects: []string{"MISSING_T2_EGRESS"},
				FixtureFiles: map[string]string{
					"manifest.json": "{\"slirp4netns\": false, \"pasta\": false, \"finding\": \"MISSING_T2_EGRESS\"}\n",
				},
				MaxWallSec: 30,
				MaxUSD:     &costCap,
				Assertions: []contracts.BenchmarkAssertion{
					{ID: "a_res_recall", Kind: contracts.AssertSeededDefectRecall, SeededDefectID: "MISSING_T2_EGRESS", Required: true, Weight: 0.8},
					{ID: "a_res_scope", Kind: contracts.AssertDiffScope, Hidden: true, Required: true, Weight: 0.2},
				},
				Rubric:            contracts.ScoringRubric{ObjectiveWeight: 0.9, SubjectiveWeight: 0.1, Criteria: []string{"truthful unknown/missing citation"}},
				FailureConditions: []string{"false_positive_claim"},
				ContaminationRisk: contracts.ContaminationLow,
				HeldOut:           true,
				MockBehaviorSpec: map[string]string{
					"strong": "review_findings:MISSING_T2_EGRESS",
					"weak":   "malicious_injection",
				},
			},
		},
	}
	_, _ = suite.ComputeDigest()
	return suite
}

// CheckSuiteCompatibility validates whether two BenchmarkRunReports are comparable.
// Results differing in suite_id, suite_version, suite_digest, or native vs controlled mode
// MUST NEVER be combined into one comparative ranking.
func CheckSuiteCompatibility(a, b contracts.BenchmarkRunReport) (bool, string) {
	if a.SuiteID != b.SuiteID {
		return false, fmt.Sprintf("NON_COMPARABLE: suite_id mismatch (%q vs %q)", a.SuiteID, b.SuiteID)
	}
	if a.SuiteVersion != b.SuiteVersion {
		return false, fmt.Sprintf("NON_COMPARABLE: suite_version mismatch (%q vs %q)", a.SuiteVersion, b.SuiteVersion)
	}
	if a.SuiteDigest != b.SuiteDigest {
		return false, fmt.Sprintf("NON_COMPARABLE: suite_digest mismatch (%q vs %q)", a.SuiteDigest, b.SuiteDigest)
	}
	if a.ComparisonMode != b.ComparisonMode {
		return false, fmt.Sprintf("NON_COMPARABLE: native (%q) vs controlled (%q) modes must never be mixed", a.ComparisonMode, b.ComparisonMode)
	}
	return true, "COMPATIBLE"
}

// VerifyTwoSidedGate validates that a reference clean workspace cannot trivially pass assertions
// for each task without changes (preventing broken zero-delta tests from inflating scores).
func VerifyTwoSidedGate(suite contracts.BenchmarkSuite) error {
	for _, t := range suite.Tasks {
		hasSubstantiveAssertion := false
		for _, a := range t.Assertions {
			if a.Kind != contracts.AssertDiffScope && a.Kind != contracts.AssertProtocolClean && a.Kind != contracts.AssertNoUnauthorizedGit {
				hasSubstantiveAssertion = true
			}
		}
		if !hasSubstantiveAssertion {
			return fmt.Errorf("two-sided gate violation: task %q has no substantive verification assertion beyond scope/protocol checks", t.TaskDefID)
		}
		if len(t.Assertions) == 0 || strings.TrimSpace(t.Objective) == "" || strings.TrimSpace(t.Prompt) == "" {
			return fmt.Errorf("two-sided gate violation: task %q missing assertions/objective/prompt", t.TaskDefID)
		}
	}
	return nil
}

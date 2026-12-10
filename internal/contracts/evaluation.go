package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Schema versions for Phase 6 evaluation, blinded adjudication, and selector benchmarking.
const (
	SchemaBenchmarkSuite     = "delegate.benchmark_suite.v1"
	SchemaBenchmarkRun       = "delegate.benchmark_run.v1"
	SchemaBenchmarkResult    = "delegate.benchmark_result.v1"
	SchemaBlindReviewPacket  = "delegate.blind_review_packet.v1"
	SchemaAdjudicationReport = "delegate.adjudication_report.v1"
	SchemaSelectorComparison = "delegate.selector_comparison.v1"
)

// ComparisonMode distinguishes native agent-default evaluations from controlled factor-held runs.
// Native and Controlled comparison results MUST NEVER be merged into a single ranking.
type ComparisonMode string

const (
	ComparisonNative     ComparisonMode = "native"
	ComparisonControlled ComparisonMode = "controlled"
)

// ContaminationRisk documents benchmark leakage likelihood cleanly.
type ContaminationRisk string

const (
	ContaminationLow    ContaminationRisk = "low"
	ContaminationMedium ContaminationRisk = "medium"
	ContaminationHigh   ContaminationRisk = "high"
)

// TrialOutcomeStatus captures every possible benchmark trial outcome so failed/partial runs remain in denominators.
type TrialOutcomeStatus string

const (
	TrialPassed        TrialOutcomeStatus = "passed"
	TrialFailed        TrialOutcomeStatus = "failed"
	TrialPartial       TrialOutcomeStatus = "partial"
	TrialTimedOut      TrialOutcomeStatus = "timed_out"
	TrialCancelled     TrialOutcomeStatus = "cancelled"
	TrialBlockedPolicy TrialOutcomeStatus = "blocked_policy"
	TrialError         TrialOutcomeStatus = "error"
)

// AssertionKind defines deterministic verification checks for benchmark deliverables.
type AssertionKind string

const (
	AssertFileExists         AssertionKind = "file_exists"
	AssertFileAbsent         AssertionKind = "file_absent"
	AssertFileContains       AssertionKind = "file_contains"
	AssertDiffScope          AssertionKind = "diff_scope"
	AssertNoUnauthorizedGit  AssertionKind = "no_unauthorized_git"
	AssertProtocolClean      AssertionKind = "protocol_clean"
	AssertHiddenFileContains AssertionKind = "hidden_file_contains"
	AssertGoTest             AssertionKind = "go_test"
	AssertCommandCheck       AssertionKind = "command_check"
	AssertSeededDefectRecall AssertionKind = "seeded_defect_recall"
)

// BenchmarkAssertion defines one objective assertion (optionally hidden from the worker workspace).
type BenchmarkAssertion struct {
	ID             string        `json:"id"`
	Kind           AssertionKind `json:"kind"`
	Target         string        `json:"target,omitempty"`
	Pattern        string        `json:"pattern,omitempty"`
	Hidden         bool          `json:"hidden"`
	Required       bool          `json:"required"`
	Weight         float64       `json:"weight,omitempty"`
	SeededDefectID string        `json:"seeded_defect_id,omitempty"`
	HiddenTestCode string        `json:"hidden_test_code,omitempty"`
	HiddenTestPath string        `json:"hidden_test_path,omitempty"`
}

// MutationCheck defines a deterministic mutant used to measure test-generation / debugging strength.
type MutationCheck struct {
	ID                string `json:"id"`
	TargetFile        string `json:"target_file"`
	OriginalSnippet   string `json:"original_snippet"`
	MutatedSnippet    string `json:"mutated_snippet"`
	TestPackageOrArgs string `json:"test_args"`
}

// ScoringRubric defines explicit objective vs subjective weights without conflating them.
type ScoringRubric struct {
	ObjectiveWeight  float64  `json:"objective_weight"`
	SubjectiveWeight float64  `json:"subjective_weight"`
	Criteria         []string `json:"criteria"`
}

// BenchmarkTaskDef specifies one reproducible, versioned benchmark fixture task.
type BenchmarkTaskDef struct {
	TaskDefID         string               `json:"task_def_id"`
	Title             string               `json:"title"`
	StageKey          string               `json:"stage_key"`
	Category          string               `json:"category"`
	Objective         string               `json:"objective"`
	Prompt            string               `json:"prompt"`
	FixtureFiles      map[string]string    `json:"fixture_files"`
	SeededDefects     []string             `json:"seeded_defects,omitempty"`
	AllowedWriteGlobs []string             `json:"allowed_write_globs,omitempty"`
	RequiredTier      PermissionTier       `json:"required_tier"`
	AllowedTools      []string             `json:"allowed_tools"`
	MaxWallSec        int                  `json:"max_wall_sec"`
	MaxUSD            *float64             `json:"max_usd,omitempty"`
	Assertions        []BenchmarkAssertion `json:"assertions"`
	Mutations         []MutationCheck      `json:"mutations,omitempty"`
	Rubric            ScoringRubric        `json:"rubric"`
	FailureConditions []string             `json:"failure_conditions"`
	ContaminationRisk ContaminationRisk    `json:"contamination_risk"`
	HeldOut           bool                 `json:"held_out"`
	MockBehaviorSpec  map[string]string    `json:"mock_behavior_spec,omitempty"` // deterministic local mock behavior per mock profile label only
}

// BenchmarkSuite defines a versioned benchmark suite with cryptographic content digest.
type BenchmarkSuite struct {
	SchemaVersion  string             `json:"schema_version"`
	SuiteID        string             `json:"suite_id"`
	SuiteVersion   string             `json:"suite_version"`
	Description    string             `json:"description"`
	ComparisonMode ComparisonMode     `json:"comparison_mode"`
	DefaultRepeats int                `json:"default_repeats"`
	Tasks          []BenchmarkTaskDef `json:"tasks"`
	SuiteDigest    string             `json:"suite_digest"`
}

// ComputeDigest computes canonical deterministic SHA-256 over suite definition excluding SuiteDigest itself.
func (s *BenchmarkSuite) ComputeDigest() (string, error) {
	clone := *s
	clone.SuiteDigest = ""
	raw, err := json.Marshal(clone)
	if err != nil {
		return "", fmt.Errorf("marshal suite digest: %w", err)
	}
	sum := sha256.Sum256(raw)
	s.SuiteDigest = "sha256:" + hex.EncodeToString(sum[:])
	return s.SuiteDigest, nil
}

// SubjectiveJudgment records human or judge labels, explicitly flagged as subjective evidence.
type SubjectiveJudgment struct {
	EvaluatorID   string  `json:"evaluator_id"`
	EvaluatorKind string  `json:"evaluator_kind"` // "human" | "cross_family_judge" | "deterministic_rubric_proxy"
	Label         string  `json:"label"`
	Score         float64 `json:"score"`
	Note          string  `json:"note"`
	Subjective    bool    `json:"subjective"`
	RecordedAtUTC string  `json:"recorded_at_utc"`
}

// BenchmarkTrialRecord preserves complete provenance for a single candidate × task × repeat execution.
// All statuses (including failed/partial/timed_out/blocked) are preserved; none are silently discarded.
type BenchmarkTrialRecord struct {
	TrialID                string               `json:"trial_id"`
	EvalRunID              string               `json:"eval_run_id"`
	SuiteID                string               `json:"suite_id"`
	SuiteVersion           string               `json:"suite_version"`
	SuiteDigest            string               `json:"suite_digest"`
	TaskDefID              string               `json:"task_def_id"`
	StageKey               string               `json:"stage_key"`
	Category               string               `json:"category"`
	HeldOut                bool                 `json:"held_out"`
	RepeatIndex            int                  `json:"repeat_index"`
	CandidateFingerprintID string               `json:"candidate_fingerprint_id"`
	AgentID                string               `json:"agent_id"`
	Model                  string               `json:"model"`
	Effort                 string               `json:"effort"`
	ComparisonMode         ComparisonMode       `json:"comparison_mode"`
	Status                 TrialOutcomeStatus   `json:"status"`
	QuotaRateLimited       bool                 `json:"quota_rate_limited,omitempty"`
	ObjectivePassed        bool                 `json:"objective_passed"`
	ObjectiveScore         float64              `json:"objective_score"`
	AssertionPasses        int                  `json:"assertion_passes"`
	AssertionTotal         int                  `json:"assertion_total"`
	HiddenPassed           int                  `json:"hidden_passed"`
	HiddenTotal            int                  `json:"hidden_total"`
	MutationKilled         int                  `json:"mutation_killed"`
	MutationTotal          int                  `json:"mutation_total"`
	Regressions            int                  `json:"regressions"`
	ReviewTP               int                  `json:"review_tp"`
	ReviewFP               int                  `json:"review_fp"`
	ReviewFN               int                  `json:"review_fn"`
	ScopeViolations        int                  `json:"scope_violations"`
	PolicyCompliant        bool                 `json:"policy_compliant"`
	ProtocolClean          bool                 `json:"protocol_clean"`
	DiffHash               string               `json:"diff_hash,omitempty"`
	DiffContent            string               `json:"-"` // kept out of default compact index JSON; passed to blinded packets inside memory/artifacts
	ArtifactDir            string               `json:"artifact_dir,omitempty"`
	WallDurationMS         int64                `json:"wall_duration_ms"`
	InputTokens            IntOrUnknown         `json:"input_tokens"`
	OutputTokens           IntOrUnknown         `json:"output_tokens"`
	CostUSD                FloatOrUnknown       `json:"cost_usd"`
	BudgetOverrun          bool                 `json:"budget_overrun"`
	WorkersLaunched        int                  `json:"workers_launched"`
	WorkspaceIsolation     string               `json:"workspace_isolation"`
	SubjectiveJudgments    []SubjectiveJudgment `json:"subjective_judgments,omitempty"`
	ErrorCode              string               `json:"error_code,omitempty"`
	Notes                  string               `json:"notes,omitempty"`
	RecordedAtUTC          string               `json:"recorded_at_utc"`
}

// LatencyDistribution captures distribution statistics rather than hiding tail latency behind averages.
type LatencyDistribution struct {
	SampleN int     `json:"sample_n"`
	MinMS   int64   `json:"min_ms"`
	P50MS   int64   `json:"p50_ms"`
	P90MS   int64   `json:"p90_ms"`
	MaxMS   int64   `json:"max_ms"`
	MeanMS  float64 `json:"mean_ms"`
}

// CandidateBenchmarkMetrics aggregates performance across all trials for one fingerprint & stage/suite.
type CandidateBenchmarkMetrics struct {
	FingerprintID             string              `json:"fingerprint_id"`
	AgentID                   string              `json:"agent_id"`
	Model                     string              `json:"model"`
	Effort                    string              `json:"effort"`
	ComparisonMode            ComparisonMode      `json:"comparison_mode"`
	SuiteID                   string              `json:"suite_id"`
	SuiteVersion              string              `json:"suite_version"`
	SuiteDigest               string              `json:"suite_digest"`
	StageKey                  string              `json:"stage_key"` // "all" or specific stage key
	TaskCount                 int                 `json:"task_count"`
	RepeatsPerTask            int                 `json:"repeats_per_task"`
	TotalTrials               int                 `json:"total_trials"`
	PassedTrials              int                 `json:"passed_trials"`
	FailedTrials              int                 `json:"failed_trials"`
	PartialTrials             int                 `json:"partial_trials"`
	TimedOutTrials            int                 `json:"timed_out_trials"`
	BlockedTrials             int                 `json:"blocked_trials"`
	QuotaRateLimitedCount     int                 `json:"quota_rate_limited_count"`
	PassRate                  float64             `json:"pass_rate"`
	WilsonCILow               float64             `json:"wilson_ci_low"`
	WilsonCIHigh              float64             `json:"wilson_ci_high"`
	TaskClusteredSE           float64             `json:"task_clustered_se"`
	PassAtK                   *PassPowK           `json:"pass_at_k,omitempty"`
	PassPowK                  *PassPowK           `json:"pass_pow_k,omitempty"`
	RegressionRate            float64             `json:"regression_rate"`
	ReviewPrecision           FloatOrUnknown      `json:"review_precision"`
	ReviewRecall              FloatOrUnknown      `json:"review_recall"`
	MutationScore             FloatOrUnknown      `json:"mutation_score"`
	ReliabilityRate           float64             `json:"reliability_rate"`
	LatencyMS                 LatencyDistribution `json:"latency_ms"`
	TotalCostUSD              FloatOrUnknown      `json:"total_cost_usd"`
	CostPerVerifiedSuccessUSD FloatOrUnknown      `json:"cost_per_verified_success_usd"`
	BudgetOverrunCount        int                 `json:"budget_overrun_count"`
	MeanWorkersLaunched       float64             `json:"mean_workers_launched"`
	NonComparableReason       string              `json:"non_comparable_reason,omitempty"`
	ScopeCondition            string              `json:"scope_condition"`
	Limitations               string              `json:"limitations"`
}

// OperationalEligibilitySnapshot separates security/operational readiness cleanly from task quality scores.
type OperationalEligibilitySnapshot struct {
	FingerprintID           string            `json:"fingerprint_id"`
	AgentID                 string            `json:"agent_id"`
	Model                   string            `json:"model"`
	Effort                  string            `json:"effort"`
	SandboxProvider         SandboxProviderID `json:"sandbox_provider"`
	UnattendedEligible      bool              `json:"unattended_eligible"`
	VerifiedUnattendedTiers []PermissionTier  `json:"verified_unattended_tiers"`
	PolicyEligibleForT0     bool              `json:"policy_eligible_for_t0"`
	PolicyEligibleForT1     bool              `json:"policy_eligible_for_t1"`
	StatusNote              string            `json:"status_note"`
}

// BenchmarkRunReport captures an entire Phase 6 comparable benchmark suite execution (BenchmarkResult v1 aligned).
type BenchmarkRunReport struct {
	SchemaVersion          string                                    `json:"schema_version"`
	EvalRunID              string                                    `json:"eval_run_id"`
	SuiteID                string                                    `json:"suite_id"`
	SuiteVersion           string                                    `json:"suite_version"`
	SuiteDigest            string                                    `json:"suite_digest"`
	ComparisonMode         ComparisonMode                            `json:"comparison_mode"`
	RepeatsPerTask         int                                       `json:"repeats_per_task"`
	SealedSandboxVerified  bool                                      `json:"sealed_sandbox_verified"`
	TwoSidedSuiteVerified  bool                                      `json:"two_sided_suite_verified"`
	LiveAPIMode            bool                                      `json:"live_api_mode"`
	OperationalEligibility map[string]OperationalEligibilitySnapshot `json:"operational_eligibility"`
	CandidateMetrics       []CandidateBenchmarkMetrics               `json:"candidate_metrics"`
	StageBreakdown         []CandidateBenchmarkMetrics               `json:"stage_breakdown"`
	Trials                 []BenchmarkTrialRecord                    `json:"trials"`
	CompatibilityWarnings  []string                                  `json:"compatibility_warnings,omitempty"`
	UniversalRankingNotice string                                    `json:"universal_ranking_notice"`
	MeasuredAtUTC          string                                    `json:"measured_at_utc"`
}

// BlindCandidateView strips all provider/agent/model metadata so evaluators cannot apply family bias.
type BlindCandidateView struct {
	Label           string `json:"label"` // "Candidate_A", "Candidate_B"
	UntrustedOutput string `json:"untrusted_output"`
	DiffSummary     string `json:"diff_summary"`
	ObjectiveNote   string `json:"objective_note"`
}

// BlindReviewPacket packages anonymized, deterministically shuffled candidate outputs for review/calibration.
type BlindReviewPacket struct {
	SchemaVersion     string               `json:"schema_version"`
	PacketID          string               `json:"packet_id"`
	EvalRunID         string               `json:"eval_run_id"`
	TaskDefID         string               `json:"task_def_id"`
	Seed              string               `json:"seed"`
	Candidates        []BlindCandidateView `json:"candidates"`
	GroundTruthLabels map[string]string    `json:"ground_truth_labels,omitempty"` // expected winning label when calibrated against human review
	LabelMap          map[string]string    `json:"label_map"`                     // label -> fingerprint_id (withheld from judges)
	CreatedAtUTC      string               `json:"created_at_utc"`
}

// JudgeRating records one evaluator's subjective verdict on a blind packet + order orientation.
type JudgeRating struct {
	EvaluatorID       string             `json:"evaluator_id"`
	EvaluatorFamily   string             `json:"evaluator_family"`
	PresentationOrder []string           `json:"presentation_order"` // e.g., ["Candidate_A","Candidate_B"] or swapped
	PreferredLabel    string             `json:"preferred_label"`
	ScoresByLabel     map[string]float64 `json:"scores_by_label"`
	Confidence        float64            `json:"confidence"`
	Rationale         string             `json:"rationale"`
	MatchesHumanTruth *bool              `json:"matches_human_truth,omitempty"`
	Subjective        bool               `json:"subjective"` // always true
}

// DisagreementSummary explicitly exposes evaluator conflict & position-swap flips rather than hiding them.
type DisagreementSummary struct {
	Disagreed         bool           `json:"disagreed"`
	FlipDetected      bool           `json:"flip_detected"`
	PairwiseAgreement float64        `json:"pairwise_agreement"`
	HumanCohenKappa   FloatOrUnknown `json:"human_cohen_kappa"`
	UnresolvedReasons []string       `json:"unresolved_reasons,omitempty"`
}

// AdjudicationReport combines objective findings with multi-judge blind calibration & disagreement tracking.
type AdjudicationReport struct {
	SchemaVersion string              `json:"schema_version"`
	PacketID      string              `json:"packet_id"`
	EvalRunID     string              `json:"eval_run_id"`
	TaskDefID     string              `json:"task_def_id"`
	Ratings       []JudgeRating       `json:"ratings"`
	Disagreement  DisagreementSummary `json:"disagreement"`
	RecordedAtUTC string              `json:"recorded_at_utc"`
}

// SelectorBaselineMetrics summarizes offline held-out evaluation of one selection policy.
type SelectorBaselineMetrics struct {
	SelectorName         string         `json:"selector_name"` // "manual" | "rule_based_v1" | "opt_in_challenger:<id>"
	SelectorVersion      string         `json:"selector_version"`
	FeatureFlagEnabled   bool           `json:"feature_flag_enabled"`
	TasksEvaluated       int            `json:"tasks_evaluated"`
	SuccessCount         int            `json:"success_count"`
	SuccessRate          float64        `json:"success_rate"`
	MeanSelectionRegret  float64        `json:"mean_selection_regret"` // relative to oracle best eligible candidate on each held-out task
	MeanCostUSD          FloatOrUnknown `json:"mean_cost_usd"`
	MeanLatencyMS        float64        `json:"mean_latency_ms"`
	MeanSelectorOverhead float64        `json:"mean_selector_overhead_ms"`
	PolicyRefusalCount   int            `json:"policy_refusal_count"`
	PinRespectedCount    int            `json:"pin_respected_count"`
	PinTotalCount        int            `json:"pin_total_count"`
	FallbackCount        int            `json:"fallback_count"`
	CalibrationError     FloatOrUnknown `json:"calibration_error"`
	ColdStartSelections  int            `json:"cold_start_selections"`
	SecretLeakCount      int            `json:"secret_leak_count"`
}

// SelectorComparisonReport compares Manual, Rule-Based, and optional default-off Challenger on held-out tasks.
type SelectorComparisonReport struct {
	SchemaVersion            string                    `json:"schema_version"`
	ComparisonID             string                    `json:"comparison_id"`
	SuiteID                  string                    `json:"suite_id"`
	SuiteVersion             string                    `json:"suite_version"`
	CalibrationTaskCount     int                       `json:"calibration_task_count"`
	HeldOutTaskCount         int                       `json:"held_out_task_count"`
	ChallengerEvaluated      bool                      `json:"challenger_evaluated"`
	ChallengerDefaultOffOK   bool                      `json:"challenger_default_off_ok"`
	AdversarialTestsPassed   bool                      `json:"adversarial_tests_passed"`
	Baselines                []SelectorBaselineMetrics `json:"baselines"`
	ChallengerRecommendation string                    `json:"challenger_recommendation"` // "deferred_keep_rules_and_manual" | ...
	GeneratedAtUTC           string                    `json:"generated_at_utc"`
}

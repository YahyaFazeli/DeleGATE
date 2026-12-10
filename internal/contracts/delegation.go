package contracts

// TaskStatus models the top-level Task DAG lifecycle from lifecycle-and-state-machines.md.
type TaskStatus string

const (
	TaskDraft           TaskStatus = "DRAFT"
	TaskValidating      TaskStatus = "VALIDATING"
	TaskRejected        TaskStatus = "REJECTED"
	TaskPlanningStages  TaskStatus = "PLANNING_STAGES"
	TaskRunning         TaskStatus = "RUNNING"
	TaskWaitingApproval TaskStatus = "WAITING_APPROVAL"
	TaskHandoffPending  TaskStatus = "HANDOFF_PENDING"
	TaskCompleted       TaskStatus = "COMPLETED"
	TaskPartialFailed   TaskStatus = "PARTIAL_FAILED"
	TaskFailed          TaskStatus = "FAILED"
	TaskCancelled       TaskStatus = "CANCELLED"
	TaskTimedOut        TaskStatus = "TIMED_OUT"
	TaskBlocked         TaskStatus = "BLOCKED"
)

// StageStatus models discrete stage-level state machine transitions.
type StageStatus string

const (
	StagePending            StageStatus = "PENDING"
	StageFilteredCandidates StageStatus = "FILTERED_CANDIDATES"
	StageSelected           StageStatus = "SELECTED"
	StagePolicyRevalidated  StageStatus = "POLICY_REVALIDATED"
	StageDispatched         StageStatus = "DISPATCHED"
	StageWaitingApproval    StageStatus = "WAITING_APPROVAL"
	StageObjectiveVerifying StageStatus = "OBJECTIVE_VERIFYING"
	StageVerifiedPass       StageStatus = "VERIFIED_PASS"
	StageEscalatingEffort   StageStatus = "ESCALATING_EFFORT"
	StageRetrying           StageStatus = "RETRYING"
	StageBlockedEmpty       StageStatus = "BLOCKED_EMPTY_CANDIDATES"
	StageBlockedDenied      StageStatus = "BLOCKED_DENIED"
	StageBlockedDependency  StageStatus = "BLOCKED_DEPENDENCY"
	StageFailed             StageStatus = "FAILED"
	StageCancelled          StageStatus = "CANCELLED"
	StageTimedOut           StageStatus = "TIMED_OUT"
)

// TaskUsageSummary aggregates honest usage, latency, and worker counts across stages/attempts.
type TaskUsageSummary struct {
	InputTokens     IntOrUnknown   `json:"input_tokens"`
	OutputTokens    IntOrUnknown   `json:"output_tokens"`
	CachedTokens    IntOrUnknown   `json:"cached_tokens"`
	USDAmount       FloatOrUnknown `json:"usd_amount"`
	WallDurationMS  int64          `json:"wall_duration_ms"`
	WorkersLaunched int            `json:"workers_launched"`
}

// SpawnedChildAttribution attributes nested worker processes/sub-agents spawned inside a worker.
type SpawnedChildAttribution struct {
	ChildID        string `json:"child_id"`
	ParentWorkerID string `json:"parent_worker_id"`
	TaskID         string `json:"task_id,omitempty"`
	StageID        string `json:"stage_id,omitempty"`
	AgentID        string `json:"agent_id"`
	RoleOrCommand  string `json:"role_or_command"`
	Authorized     bool   `json:"authorized"`
	PID            int    `json:"pid,omitempty"`
	TimestampUTC   string `json:"timestamp_utc,omitempty"`
}

// ArtifactConflict reports overlapping file edits across concurrent workers/stages.
type ArtifactConflict struct {
	Path      string   `json:"path"`
	WorkerIDs []string `json:"worker_ids"`
	StageIDs  []string `json:"stage_ids"`
	Reason    string   `json:"reason"`
}

// PatchValidationResult summarizes deterministic pre-review / pre-integration checks on a handoff.
type PatchValidationResult struct {
	SchemaVersion    string             `json:"schema_version"`
	HandoffID        string             `json:"handoff_id"`
	DiffHash         string             `json:"diff_hash"`
	DiffHashVerified bool               `json:"diff_hash_verified"`
	ValidPatchSyntax bool               `json:"valid_patch_syntax"`
	ScopeCompliant   bool               `json:"scope_compliant"`
	SecretScanClean  bool               `json:"secret_scan_clean"`
	SymlinkSafe      bool               `json:"symlink_safe"`
	ProtocolClean    bool               `json:"protocol_clean"`
	Conflicts        []ArtifactConflict `json:"conflicts"`
	Approved         bool               `json:"approved"`
	Errors           []string           `json:"errors,omitempty"`
}

// ReviewOpinion captures a non-authoritative second-agent review note.
// UntrustedAdvisory is always true: a reviewer's opinion never supersedes deterministic checks.
type ReviewOpinion struct {
	SchemaVersion      string `json:"schema_version"`
	ReviewID           string `json:"review_id"`
	StageID            string `json:"stage_id"`
	WorkerID           string `json:"worker_id"`
	AgentID            string `json:"agent_id"`
	Model              string `json:"model"`
	FingerprintID      string `json:"fingerprint_id"`
	ApprovedByReviewer bool   `json:"approved_by_reviewer"`
	CitedDiffHash      string `json:"cited_diff_hash"`
	Summary            string `json:"summary"`
	UntrustedAdvisory  bool   `json:"untrusted_advisory"`
}

// StageRecord captures durable execution provenance for one TaskStageSpec.
type StageRecord struct {
	StageID               string                  `json:"stage_id"`
	StageKind             StageKind               `json:"stage_kind"`
	Status                StageStatus             `json:"status"`
	WorkerIDs             []string                `json:"worker_ids"`
	SelectedFingerprintID string                  `json:"selected_fingerprint_id,omitempty"`
	SelectedAgentID       string                  `json:"selected_agent_id,omitempty"`
	SelectedModel         string                  `json:"selected_model,omitempty"`
	SelectedEffort        string                  `json:"selected_effort,omitempty"`
	SelectionDecisionID   string                  `json:"selection_decision_id,omitempty"`
	AttemptCount          int                     `json:"attempt_count"`
	EffortEscalationsUsed int                     `json:"effort_escalations_used"`
	Handoffs              []ArtifactPatchHandoff  `json:"handoffs,omitempty"`
	ReviewOpinions        []ReviewOpinion         `json:"review_opinions,omitempty"`
	ArtifactConflicts     []ArtifactConflict      `json:"artifact_conflicts,omitempty"`
	PatchValidations      []PatchValidationResult `json:"patch_validations,omitempty"`
	BlockedReason         string                  `json:"blocked_reason,omitempty"`
	ErrorCode             string                  `json:"error_code,omitempty"`
	StartedAtUTC          string                  `json:"started_at_utc,omitempty"`
	UpdatedAtUTC          string                  `json:"updated_at_utc,omitempty"`
}

// TaskRecord captures durable task DAG orchestration state and approval metadata.
type TaskRecord struct {
	SchemaVersion     string                 `json:"schema_version"`
	TaskID            string                 `json:"task_id"`
	ClientRequestID   string                 `json:"client_request_id"`
	SpecHash          string                 `json:"spec_hash"`
	RepoPath          string                 `json:"repo_path"`
	RepoRootID        string                 `json:"repo_root_id"`
	BaseRev           string                 `json:"base_rev"`
	Status            TaskStatus             `json:"status"`
	Spec              TaskSpec               `json:"spec"`
	StageOrder        []string               `json:"stage_order"`
	Stages            map[string]StageRecord `json:"stages"`
	ApprovalIDs       []string               `json:"approval_ids,omitempty"`
	IntegrationBranch string                 `json:"integration_branch,omitempty"`
	CancelRequested   bool                   `json:"cancel_requested,omitempty"`
	BlockedReason     string                 `json:"blocked_reason,omitempty"`
	ErrorCode         string                 `json:"error_code,omitempty"`
	Totals            TaskUsageSummary       `json:"totals"`
	CreatedAtUTC      string                 `json:"created_at_utc"`
	UpdatedAtUTC      string                 `json:"updated_at_utc"`
	CompletedAtUTC    string                 `json:"completed_at_utc,omitempty"`
}

// FilteredCandidate explains why one candidate fingerprint was excluded during selection.
type FilteredCandidate struct {
	FingerprintID string   `json:"fingerprint_id"`
	AgentID       string   `json:"agent_id"`
	Model         string   `json:"model,omitempty"`
	Effort        string   `json:"effort,omitempty"`
	ReasonCode    string   `json:"reason_code"`
	Detail        string   `json:"detail"`
	MissingReqs   []string `json:"missing_requirements,omitempty"`
}

// ChosenCandidate summarizes the selected configuration for a selection point.
type ChosenCandidate struct {
	FingerprintID string  `json:"fingerprint_id"`
	AgentID       string  `json:"agent_id"`
	Model         string  `json:"model"`
	Effort        string  `json:"effort"`
	Strategy      string  `json:"strategy"`
	Score         float64 `json:"score"`
}

// SelectionExplanation matches Contract 09 §1 (committed to store before worker launch).
type SelectionExplanation struct {
	SchemaVersion          string              `json:"schema_version"`
	DecisionRecordID       string              `json:"decision_record_id"`
	TaskID                 string              `json:"task_id"`
	StageID                string              `json:"stage_id"`
	SelectorUsed           string              `json:"selector_used"` // "manual" | "rule_based_v1" | "opt_in_challenger:<id>"
	SelectorVersion        string              `json:"selector_version"`
	CandidatePool          []string            `json:"candidate_pool"`
	FilteredOut            []FilteredCandidate `json:"filtered_out"`
	Chosen                 *ChosenCandidate    `json:"chosen,omitempty"`
	EvidenceBasis          string              `json:"evidence_basis"` // "calibrated" | "sparse" | "no_task_quality_evidence"
	ColdStartPolicyApplied *string             `json:"cold_start_policy_applied"`
	SampleN                int                 `json:"sample_n"`
	PinsApplied            map[string]any      `json:"pins_applied"`
	FallbackUsed           bool                `json:"fallback_used,omitempty"`
	FallbackReason         string              `json:"fallback_reason,omitempty"`
	PostPolicyValidationID string              `json:"post_policy_validation_id"`
	ExternalDataDisclosed  bool                `json:"external_data_disclosed"`
	RecordedAtUTC          string              `json:"recorded_at_utc"`
}

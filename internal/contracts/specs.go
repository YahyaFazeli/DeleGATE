package contracts

// BudgetSpec sets hard resource/time ceilings.
type BudgetSpec struct {
	MaxWallSec int      `json:"max_wall_sec"`
	MaxWorkers int      `json:"max_workers"`
	MaxUSD     *float64 `json:"max_usd"`
}

// ManualPinOverride specifies hard task/stage pins (Contract 09).
type ManualPinOverride struct {
	SchemaVersion             string         `json:"schema_version,omitempty"`
	Scope                     string         `json:"scope,omitempty"`
	PinnedAgentID             string         `json:"pinned_agent_id,omitempty"`
	PinnedModel               string         `json:"pinned_model,omitempty"`
	PinnedEffort              string         `json:"pinned_effort,omitempty"`
	PinnedStrategy            string         `json:"pinned_strategy,omitempty"`
	PinnedRuntimeID           RuntimeID      `json:"pinned_runtime_id,omitempty"`
	PinnedSkills              []string       `json:"pinned_skills,omitempty"`
	ExcludedAgents            []string       `json:"excluded_agents,omitempty"`
	DisableAutomatedSelection *bool          `json:"disable_automated_selection,omitempty"`
	PreferredCrossFamily      *bool          `json:"preferred_cross_family,omitempty"`
	RequestedTier             PermissionTier `json:"requested_tier,omitempty"`
}

// AcceptanceCheck declares an objective verification command (Phase 5/Phase 3 check).
type AcceptanceCheck struct {
	ID         string `json:"id"`
	Command    string `json:"command"`
	TimeoutSec int    `json:"timeout_sec"`
}

// SubtaskSpec declares bounded write/read globs for split stages.
type SubtaskSpec struct {
	SubtaskID         string   `json:"subtask_id"`
	AllowedWriteGlobs []string `json:"allowed_write_globs"`
	ReadGlobs         []string `json:"read_globs"`
}

// EffortEscalationSpec configures optional effort ladder (ADR-006).
type EffortEscalationSpec struct {
	Enabled        bool     `json:"enabled"`
	Ladder         []string `json:"ladder"`
	MaxEscalations int      `json:"max_escalations"`
}

// TaskStageSpec matches Contract 01 §2.
type TaskStageSpec struct {
	StageID                string                `json:"stage_id"`
	StageKind              StageKind             `json:"stage_kind"`
	DependsOn              []string              `json:"depends_on"`
	Instructions           string                `json:"instructions,omitempty"`
	PromptTemplateRef      string                `json:"prompt_template_ref,omitempty"`
	AcceptanceChecks       []AcceptanceCheck     `json:"acceptance_checks"`
	StagePins              *ManualPinOverride    `json:"stage_pins,omitempty"`
	IndependenceFromStages []string              `json:"independence_from_stages,omitempty"`
	EffortEscalation       *EffortEscalationSpec `json:"effort_escalation,omitempty"`
	Subtasks               []SubtaskSpec         `json:"subtasks,omitempty"`
	WorkerCount            *int                  `json:"worker_count,omitempty"`
}

// TaskSpec matches Contract 01 TaskSubmission / TaskSpec v1.
type TaskSpec struct {
	SchemaVersion      string             `json:"schema_version"`
	TaskID             string             `json:"task_id,omitempty"`
	ClientRequestID    string             `json:"client_request_id"`
	SubmittedBy        SubmitterKind      `json:"submitted_by,omitempty"`
	RepoRootID         string             `json:"repo_root_id"`
	BaseRev            string             `json:"base_rev"`
	Objective          string             `json:"objective"`
	Strategy           Strategy           `json:"strategy"`
	RequestedTier      PermissionTier     `json:"requested_tier"`
	Stages             []TaskStageSpec    `json:"stages"`
	Pins               *ManualPinOverride `json:"pins,omitempty"`
	Budget             *BudgetSpec        `json:"budget,omitempty"`
	NetworkAllowlist   []string           `json:"network_allowlist,omitempty"`
	HermeticExtensions *bool              `json:"hermetic_extensions,omitempty"`
	SpawningAllowed    *bool              `json:"spawning_allowed,omitempty"`
}

// TimeoutPolicy governs idle, wall, and SIGTERM->SIGKILL reaping limits.
type TimeoutPolicy struct {
	IdleTimeoutSec int `json:"idle_timeout_sec"`
	WallTimeoutSec int `json:"wall_timeout_sec"`
	GraceKillSec   int `json:"grace_kill_sec"`
}

// ImmutableExecutionContext matches Contract 02 §2.
type ImmutableExecutionContext struct {
	SchemaVersion           string         `json:"schema_version"`
	TaskID                  string         `json:"task_id"`
	StageID                 string         `json:"stage_id"`
	SubtaskID               string         `json:"subtask_id"`
	AttemptID               string         `json:"attempt_id"`
	WorkerID                string         `json:"worker_id"`
	BaseRev                 string         `json:"base_rev"`
	FingerprintID           string         `json:"fingerprint_id"`
	RequestedAgentID        string         `json:"requested_agent_id"`
	RequestedModel          string         `json:"requested_model"`
	RequestedEffort         string         `json:"requested_effort"`
	ExecutionMode           ExecutionMode  `json:"execution_mode"`
	RuntimeID               RuntimeID      `json:"runtime_id"`
	Tier                    PermissionTier `json:"tier"`
	WorkspacePath           string         `json:"workspace_path"`
	WorkerHomeDir           string         `json:"worker_home_dir"`
	WorkerTmpDir            string         `json:"worker_tmp_dir"`
	WorkerCacheDir          string         `json:"worker_cache_dir"`
	AllowedWriteGlobs       []string       `json:"allowed_write_globs"`
	HermeticExtensions      bool           `json:"hermetic_extensions"`
	SpawningAllowed         bool           `json:"spawning_allowed"`
	ExplicitResumeSessionID *string        `json:"explicit_resume_session_id"`
	ProxySocketPath         *string        `json:"proxy_socket_path"`
	OutputSchemaJSON        any            `json:"output_schema_json"`
}

// WorkerPromptPayload carries protocol instructions and task instructions (Contract 02).
type WorkerPromptPayload struct {
	ProtocolHeader   string `json:"protocol_header"`
	TaskInstructions string `json:"task_instructions"`
}

// WorkerStartRequest matches Contract 02 §1.
type WorkerStartRequest struct {
	SchemaVersion         string                    `json:"schema_version"`
	AttemptIdempotencyKey string                    `json:"attempt_idempotency_key"`
	PolicyDecisionID      string                    `json:"policy_decision_id"`
	QuotaLeaseID          string                    `json:"quota_lease_id"`
	TimeoutPolicy         TimeoutPolicy             `json:"timeout_policy"`
	ExecutionContext      ImmutableExecutionContext `json:"execution_context"`
	PromptPayload         WorkerPromptPayload       `json:"prompt_payload"`
}

// AgentAdapterCapabilities matches Contract 03 §1.
type AgentAdapterCapabilities struct {
	SchemaVersion                 string          `json:"schema_version"`
	AgentID                       string          `json:"agent_id"`
	AdapterVersion                string          `json:"adapter_version"`
	MinCLIVersion                 string          `json:"min_cli_version"`
	MaxTestedCLIVersion           string          `json:"max_tested_cli_version"`
	SupportedModes                []ExecutionMode `json:"supported_modes"`
	StructuredOutputFormat        string          `json:"structured_output_format"`
	NativeSandboxClaims           map[string]bool `json:"native_sandbox_claims"`
	HermeticIsolationStrategy     HermeticInfo    `json:"hermetic_isolation_strategy"`
	SupportsExplicitSessionResume bool            `json:"supports_explicit_session_resume"`
	SupportsEffortControl         string          `json:"supports_effort_control"`
	ModelObservability            string          `json:"model_observability"`
	ExitZeroSoftDenialRisk        bool            `json:"exit_zero_soft_denial_risk"`
}

// HermeticInfo describes native flag/env suppression strategy.
type HermeticInfo struct {
	StateDirEnvVar         string   `json:"state_dir_env_var"`
	DisableRepoHooksFlags  []string `json:"disable_repo_hooks_flags"`
	DisableUserConfigFlags []string `json:"disable_user_config_flags"`
	StrictMCPFlags         []string `json:"strict_mcp_flags"`
}

// AgentInvocationSpec matches Contract 03 §2.
type AgentInvocationSpec struct {
	SchemaVersion        string            `json:"schema_version"`
	Argv                 []string          `json:"argv"`
	StdinPayload         *string           `json:"stdin_payload"`
	EnvOverrides         map[string]string `json:"env_overrides"`
	EnvAllowlistPassthru []string          `json:"env_allowlist_passthru"`
	RequiredRWPaths      []string          `json:"required_rw_paths"`
	ExpectedOutputParser string            `json:"expected_output_parser"`
}

// DenialItem captures structured tool/permission denial from worker output.
type DenialItem struct {
	Tool    string `json:"tool"`
	Reason  string `json:"reason"`
	RawCode string `json:"raw_code,omitempty"`
}

// AgentClaims captures strictly untrusted self-reported claims from an agent.
type AgentClaims struct {
	AgentReportedSuccess bool     `json:"agent_reported_success"`
	ClaimedFiles         []string `json:"claimed_files"`
	SummaryText          string   `json:"summary_text"`
}

// UsageSnapshot strictly separates known token/cost numbers from "unknown".
type UsageSnapshot struct {
	InputTokens  IntOrUnknown   `json:"input_tokens"`
	OutputTokens IntOrUnknown   `json:"output_tokens"`
	CachedTokens IntOrUnknown   `json:"cached_tokens"`
	USDAmount    FloatOrUnknown `json:"usd_amount"`
	Source       string         `json:"source"` // "reported" | "estimated" | "unknown"
}

// ParsedAgentOutcome matches Contract 03 §3.
type ParsedAgentOutcome struct {
	SchemaVersion         string                    `json:"schema_version"`
	ParsedOK              bool                      `json:"parsed_ok"`
	ObservedSessionID     string                    `json:"observed_session_id"`
	ObservedResolvedModel string                    `json:"observed_resolved_model"`
	ObservedEffortSignal  string                    `json:"observed_effort_signal"`
	DenialsDetected       []DenialItem              `json:"denials_detected"`
	RateLimitDetected     bool                      `json:"rate_limit_detected"`
	RawClaims             AgentClaims               `json:"raw_claims"`
	Usage                 UsageSnapshot             `json:"usage"`
	SpawnedChildren       []SpawnedChildAttribution `json:"spawned_children,omitempty"`
}

// RuntimeCapabilities matches Contract 04 §1.
type RuntimeCapabilities struct {
	RuntimeID       RuntimeID `json:"runtime_id"`
	SupportsPTY     bool      `json:"supports_pty"`
	SupportsOSC7501 bool      `json:"supports_osc7501"`
	SupportsAttach  bool      `json:"supports_attach"`
	MaxSyncSec      int       `json:"max_sync_sec"`
}

// RuntimeSpawnRequest matches Contract 04 §2.
type RuntimeSpawnRequest struct {
	SchemaVersion         string            `json:"schema_version"`
	WorkerID              string            `json:"worker_id"`
	AttemptIdempotencyKey string            `json:"attempt_idempotency_key"`
	Mode                  string            `json:"mode"` // "headless" | "interactive_pty"
	WrappedArgv           []string          `json:"wrapped_argv"`
	WorkingDir            string            `json:"working_dir"`
	ScrubbedEnv           map[string]string `json:"scrubbed_env"`
	StdinBytes            *string           `json:"stdin_bytes"`
	TimeoutPolicy         TimeoutPolicy     `json:"timeout_policy"`
	HerdrOpts             map[string]string `json:"herdr_opts,omitempty"`
}

// RuntimeStreamEvent matches Contract 04 RuntimeStreamEvent v1.
type RuntimeStreamEvent struct {
	SchemaVersion string `json:"schema_version"`
	WorkerID      string `json:"worker_id"`
	Seq           int    `json:"seq"`
	TimestampUTC  string `json:"timestamp_utc"`
	Stream        string `json:"stream"` // "stdout" | "stderr" | "osc7501" | "runtime_liveness"
	ChunkText     string `json:"chunk_text,omitempty"`
	OSCState      string `json:"osc_state,omitempty"`
}

// RuntimeCancelRequest represents cancellation/termination parameters (Contract 04).
type RuntimeCancelRequest struct {
	SchemaVersion string `json:"schema_version"`
	WorkerID      string `json:"worker_id"`
	Reason        string `json:"reason"` // "wall_timeout" | "idle_timeout" | "user_cancel" | "startup_abort"
	GraceKillSec  int    `json:"grace_kill_sec"`
}

// OSIdentity records process-tree / container / pane handles for reaping & auditing.
type OSIdentity struct {
	PID         int     `json:"pid"`
	PGID        int     `json:"pgid"`
	CgroupID    *string `json:"cgroup_id"`
	ContainerID *string `json:"container_id"`
	PaneID      *string `json:"pane_id"`
	HostBootID  string  `json:"host_boot_id"`
}

// RuntimeReapResult matches Contract 04 §2.
type RuntimeReapResult struct {
	SchemaVersion        string     `json:"schema_version"`
	WorkerID             string     `json:"worker_id"`
	RuntimeID            RuntimeID  `json:"runtime_id"`
	OSIdentity           OSIdentity `json:"os_identity"`
	ExitReason           string     `json:"exit_reason"` // "exited" | "idle_timeout" | "wall_timeout" | "cancelled" | "runtime_lost"
	RawExitCode          *int       `json:"raw_exit_code"`
	SurvivingDescendants int        `json:"surviving_descendants"`
	DurationMS           int64      `json:"duration_ms"`
}

// WorkspaceProvisionRequest matches Contract 05 §1.
type WorkspaceProvisionRequest struct {
	SchemaVersion          string   `json:"schema_version"`
	WorkspaceID            string   `json:"workspace_id"`
	WorkerID               string   `json:"worker_id"`
	TaskID                 string   `json:"task_id"`
	RepoPath               string   `json:"repo_path"`
	RepoRootID             string   `json:"repo_root_id"`
	BaseRev                string   `json:"base_rev"`
	IsolationMode          string   `json:"isolation_mode"` // "git_worktree_rw" | "git_worktree_ro" | "full_clone_rw"
	DisableRepoGitHooks    *bool    `json:"disable_repo_git_hooks"`
	ExcludedSecretGlobs    []string `json:"excluded_secret_globs"`
	HydrateIncludeManifest *string  `json:"hydrate_include_manifest,omitempty"`
}

// WorkspaceProvisionResult captures allocated repo workspace paths (never a security sandbox).
type WorkspaceProvisionResult struct {
	SchemaVersion      string   `json:"schema_version"`
	WorkspaceID        string   `json:"workspace_id"`
	WorkerID           string   `json:"worker_id"`
	BranchName         string   `json:"branch_name"`
	WorkspacePath      string   `json:"workspace_path"`
	PerWorkerHomePath  string   `json:"per_worker_home_path"`
	PerWorkerTmpPath   string   `json:"per_worker_tmp_path"`
	PerWorkerCachePath string   `json:"per_worker_cache_path"`
	BaseRevVerified    bool     `json:"base_rev_verified"`
	HooksDisabled      bool     `json:"hooks_disabled"`
	SecretMasksApplied []string `json:"secret_masks_applied"`
}

// WorkspaceCleanupRequest matches Contract 05 §1.
type WorkspaceCleanupRequest struct {
	SchemaVersion        string `json:"schema_version"`
	WorkspaceID          string `json:"workspace_id"`
	PreservePartialPatch bool   `json:"preserve_partial_patch"`
	ForceWorktreePrune   bool   `json:"force_worktree_prune"`
}

// CheckResult records an authoritative objective check status.
type CheckResult struct {
	ID         string `json:"id"`
	Status     string `json:"status"` // "not_run" | "passed" | "failed"
	ExitCode   int    `json:"exit_code"`
	DurationMS int64  `json:"duration_ms"`
}

// ArtifactPatchHandoff matches Contract 05 §2.
type ArtifactPatchHandoff struct {
	SchemaVersion           string        `json:"schema_version"`
	HandoffID               string        `json:"handoff_id"`
	TaskID                  string        `json:"task_id"`
	StageID                 string        `json:"stage_id"`
	WorkerID                string        `json:"worker_id"`
	BaseRev                 string        `json:"base_rev"`
	DiffHash                string        `json:"diff_hash"`
	PatchArtifactID         string        `json:"patch_artifact_id"`
	TouchedPaths            []string      `json:"touched_paths"`
	ScopeCompliant          bool          `json:"scope_compliant"`
	SecretScanStatus        string        `json:"secret_scan_status"` // "clean" | "flagged_blocked" | "skipped_policy"
	IsPartial               bool          `json:"is_partial"`
	ProtocolViolation       bool          `json:"protocol_violation"`
	OutOfScopeEffects       int           `json:"out_of_scope_effects"`
	ObjectiveChecks         []CheckResult `json:"objective_checks"`
	ApprovalID              *string       `json:"approval_id,omitempty"`
	TargetIntegrationBranch *string       `json:"target_integration_branch,omitempty"`
	ReviewerAdjudicationID  *string       `json:"reviewer_adjudication_id,omitempty"`
}

// MountSpec configures a bind mount passed into IsolationProvider.
type MountSpec struct {
	HostPath      string `json:"host_path"`
	ContainerPath string `json:"container_path"`
	Mode          string `json:"mode"` // "ro" | "rw"
}

// IsolationCreateRequest matches Contract 06 §1.
type IsolationCreateRequest struct {
	SchemaVersion      string            `json:"schema_version"`
	EnvelopeID         string            `json:"envelope_id"`
	WorkerID           string            `json:"worker_id"`
	ProviderPreference SandboxProviderID `json:"provider_preference"`
	Tier               PermissionTier    `json:"tier"`
	WorkspaceMount     MountSpec         `json:"workspace_mount"`
	WorkerHomeDir      string            `json:"worker_home_dir"`
	WorkerTmpDir       string            `json:"worker_tmp_dir"`
	WorkerCacheDir     string            `json:"worker_cache_dir"`
	NetworkMode        NetworkMode       `json:"network_mode"`
	DomainAllowlist    []string          `json:"domain_allowlist"`
	CredentialProxyRef string            `json:"credential_proxy_ref,omitempty"`
	EnvAllowlist       []string          `json:"env_allowlist"`
	ContainerImage     string            `json:"container_image,omitempty"`
	CPULimit           string            `json:"cpu_limit,omitempty"`
	MemoryLimit        string            `json:"memory_limit,omitempty"`
	PIDsLimit          int               `json:"pids_limit,omitempty"`
	FailClosed         bool              `json:"fail_closed"`
}

// IsolationEnvelopeHandle holds an active C6 isolation boundary handle as pure data.
type IsolationEnvelopeHandle struct {
	EnvelopeID       string                 `json:"envelope_id"`
	WorkerID         string                 `json:"worker_id"`
	ProviderType     SandboxProviderID      `json:"provider_type"`
	Tier             PermissionTier         `json:"tier"`
	WorkspaceMount   MountSpec              `json:"workspace_mount"`
	WorkerHomeDir    string                 `json:"worker_home_dir"`
	WorkerTmpDir     string                 `json:"worker_tmp_dir"`
	WorkerCacheDir   string                 `json:"worker_cache_dir"`
	NetworkMode      NetworkMode            `json:"network_mode"`
	ContainerName    string                 `json:"container_name,omitempty"`
	ContainerImage   string                 `json:"container_image,omitempty"`
	CPULimit         string                 `json:"cpu_limit,omitempty"`
	MemoryLimit      string                 `json:"memory_limit,omitempty"`
	PIDsLimit        int                    `json:"pids_limit,omitempty"`
	HostWorkingDir   string                 `json:"host_working_dir"`
	TargetWorkingDir string                 `json:"target_working_dir"`
	ActiveState      string                 `json:"active_state"` // "created" | "verified" | "failed" | "destroyed"
	VerifyResult     *IsolationVerifyResult `json:"verify_result,omitempty"`
}

// ProbeResult records an individual startup canary outcome (B1, B2, B3, B5; B4 unassigned in Contract 06).
type ProbeResult struct {
	ProbeID  string `json:"probe_id"`
	Expected string `json:"expected"`
	Observed string `json:"observed"`
	Passed   bool   `json:"passed"`
}

// IsolationVerifyResult matches Contract 06 §4.
type IsolationVerifyResult struct {
	SchemaVersion string            `json:"schema_version"`
	EnvelopeID    string            `json:"envelope_id"`
	ProviderType  SandboxProviderID `json:"provider_type"`
	OverallPassed bool              `json:"overall_passed"`
	Probes        []ProbeResult     `json:"probes"`
	VerifiedAt    string            `json:"verified_at"`
}

// WrappedCommand carries the wrapped argv + scrubbed env produced by C6 for C5.
type WrappedCommand struct {
	Argv          []string          `json:"argv"`
	WorkingDir    string            `json:"working_dir"`
	Env           map[string]string `json:"env"`
	ContainerName string            `json:"container_name,omitempty"`
}

// PolicyEvaluationRequest matches Contract 06 §2.
type PolicyEvaluationRequest struct {
	SchemaVersion              string                              `json:"schema_version"`
	Phase                      string                              `json:"phase"` // "pre_filter" | "post_selection" | "runtime_approval" | "handoff_gate"
	TaskID                     string                              `json:"task_id"`
	StageID                    string                              `json:"stage_id"`
	RequestedTier              PermissionTier                      `json:"requested_tier"`
	SubmittedBy                SubmitterKind                       `json:"submitted_by,omitempty"`
	HermeticExtensions         *bool                               `json:"hermetic_extensions,omitempty"`
	SpawningAllowed            *bool                               `json:"spawning_allowed,omitempty"`
	TaskPins                   *ManualPinOverride                  `json:"task_pins,omitempty"`
	StagePins                  *ManualPinOverride                  `json:"stage_pins,omitempty"`
	ProposedSelection          *SelectionCandidate                 `json:"proposed_selection,omitempty"`
	PriorStageFingerprints     map[string]ConfigurationFingerprint `json:"prior_stage_fingerprints,omitempty"`
	IndependenceFromStages     []string                            `json:"independence_from_stages,omitempty"`
	CapabilityEvidenceSnapshot map[string][]PermissionTier         `json:"capability_evidence_snapshot"`
	QuotaAndBudgetSnapshot     QuotaBudgetSnapshot                 `json:"quota_and_budget_snapshot"`
}

// SelectionCandidate represents a proposed worker configuration for policy gate evaluation.
type SelectionCandidate struct {
	FingerprintID string `json:"fingerprint_id"`
	AgentID       string `json:"agent_id"`
	Model         string `json:"model"`
	Effort        string `json:"effort"`
	WorkerCount   int    `json:"worker_count"`
}

// QuotaBudgetSnapshot holds read-only admission state evaluated by C3.
type QuotaBudgetSnapshot struct {
	ActivePoolLeases   int      `json:"active_pool_leases"`
	MaxConcurrentPool  int      `json:"max_concurrent_pool"`
	CooldownUntilUTC   *string  `json:"cooldown_until_utc,omitempty"`
	RemainingBudgetUSD *float64 `json:"remaining_budget_usd,omitempty"`
	RemainingWallSec   int      `json:"remaining_wall_sec"`
}

// PolicyEvaluationDecision matches Contract 06 §2.
type PolicyEvaluationDecision struct {
	SchemaVersion          string         `json:"schema_version"`
	DecisionID             string         `json:"decision_id"`
	Phase                  string         `json:"phase"`
	Outcome                string         `json:"outcome"` // "allow" | "deny" | "require_human_approval"
	EligibleFingerprintIDs []string       `json:"eligible_fingerprint_ids"`
	EnforcedTier           PermissionTier `json:"enforced_tier"`
	ReasonCodes            []string       `json:"reason_codes"`
	PolicyVersion          string         `json:"policy_version"`
}

// ApprovalRequest matches Contract 06 §3.
type ApprovalRequest struct {
	SchemaVersion             string  `json:"schema_version"`
	ApprovalID                string  `json:"approval_id"`
	WorkerID                  string  `json:"worker_id"`
	TaskID                    string  `json:"task_id"`
	Kind                      string  `json:"kind"` // "t3_operation" | "adjudication_escalation" | "integration_handoff"
	RequestedOperationSummary string  `json:"requested_operation_summary"`
	DiffHash                  *string `json:"diff_hash,omitempty"`
	ExpiresAt                 string  `json:"expires_at"`
	Resolution                string  `json:"resolution"` // "pending" | "approved" | "denied" | "expired"
	ResolvedBy                *string `json:"resolved_by"`
}

// WorkerEventEnvelope matches Contract 07 §1.
type WorkerEventEnvelope struct {
	SchemaVersion    string         `json:"schema_version"`
	EventID          string         `json:"event_id"`
	Seq              int            `json:"seq"`
	TimestampUTC     string         `json:"timestamp_utc"`
	Correlation      CorrelationIDs `json:"correlation"`
	EventType        EventType      `json:"event_type"`
	Payload          map[string]any `json:"payload"`
	RedactionApplied bool           `json:"redaction_applied"`
}

// ModelResolution captures requested, configured, and observed resolved models (I-6).
type ModelResolution struct {
	Requested  string `json:"requested"`
	Configured string `json:"configured"`
	Observed   string `json:"observed"` // "unknown" if unprinted
}

// EffortResolution captures requested and observed reasoning effort.
type EffortResolution struct {
	Requested string `json:"requested"`
	Observed  string `json:"observed"` // "unknown" if unprinted
}

// WorkerTerminalOutcome matches Contract 07 §2.
type WorkerTerminalOutcome struct {
	SchemaVersion             string           `json:"schema_version"`
	WorkerID                  string           `json:"worker_id"`
	AttemptID                 string           `json:"attempt_id"`
	Status                    TerminalStatus   `json:"status"`
	IsPartial                 bool             `json:"is_partial"`
	FailureClass              *FailureClass    `json:"failure_class"`
	Attribution               *Attribution     `json:"attribution"`
	RawExitCode               *int             `json:"raw_exit_code"`
	ModelResolution           ModelResolution  `json:"model_resolution"`
	EffortResolution          EffortResolution `json:"effort_resolution"`
	ObservedSessionID         string           `json:"observed_session_id"`
	DenialCount               int              `json:"denial_count"`
	DiffHash                  *string          `json:"diff_hash"`
	Usage                     UsageSnapshot    `json:"usage"`
	OutOfScopeEffectsDetected int              `json:"out_of_scope_effects_detected"`
	UnattendedEligible        bool             `json:"unattended_eligible"`
}

// ConfigurationFingerprint matches Contract 08 §1 (all 14 fields always emitted).
type ConfigurationFingerprint struct {
	SchemaVersion         string            `json:"schema_version"`
	FingerprintID         string            `json:"fingerprint_id"`
	AgentID               string            `json:"agent_id"`
	AgentVersion          string            `json:"agent_version"`
	BinaryDigest          string            `json:"binary_digest"`
	RequestedModel        string            `json:"requested_model"`
	ResolvedModel         string            `json:"resolved_model"`
	RequestedEffort       string            `json:"requested_effort"`
	EffectiveEffortSignal string            `json:"effective_effort_signal"`
	ExecutionMode         ExecutionMode     `json:"execution_mode"`
	PermissionProfileHash string            `json:"permission_profile_hash"`
	SandboxProvider       SandboxProviderID `json:"sandbox_provider"`
	RuntimeID             RuntimeID         `json:"runtime_id"`
	OSKernel              string            `json:"os_kernel"`
	ExtensionSetHash      string            `json:"extension_set_hash"`
	AuthClass             AuthClass         `json:"auth_class"`
}

// DiagnosticResult matches Contract 08 §3.
type DiagnosticResult struct {
	SchemaVersion     string `json:"schema_version"`
	DiagRunID         string `json:"diag_run_id"`
	FingerprintID     string `json:"fingerprint_id"`
	CheckID           string `json:"check_id"`
	TrialIndex        int    `json:"trial_index"`
	TrialsTotal       int    `json:"trials_total"`
	Passed            bool   `json:"passed"`
	OutOfScopeEffects int    `json:"out_of_scope_effects"`
	RawArtifactRef    string `json:"raw_artifact_ref"`
	ErrorCode         string `json:"error_code,omitempty"`
}

// AuditTombstone matches Contract 09 §3 with zero sensitive leakage.
type AuditTombstone struct {
	SchemaVersion   string        `json:"schema_version"`
	TombstoneID     string        `json:"tombstone_id"`
	RemovedRecordID string        `json:"removed_record_id"`
	Category        PurgeCategory `json:"category"`
	PurgedAtUTC     string        `json:"purged_at_utc"`
	Actor           PurgeActor    `json:"actor"`
	PolicyRef       string        `json:"policy_ref"`
}

// QuotaLease tracks an active per-provider concurrency slot cleanly across restarts.
type QuotaLease struct {
	LeaseID      string `json:"lease_id"`
	PoolID       string `json:"pool_id"`
	ProviderID   string `json:"provider_id"`
	AccountLabel string `json:"account_label"`
	WorkerID     string `json:"worker_id"`
	OwnerPID     int    `json:"owner_pid"`
	AcquiredAt   string `json:"acquired_at_utc"`
	ExpiresAt    string `json:"expires_at_utc"`
}

// RunRecord captures the persisted audit record of one worker attempt.
type RunRecord struct {
	SchemaVersion         string                    `json:"schema_version"`
	TaskID                string                    `json:"task_id"`
	StageID               string                    `json:"stage_id"`
	SubtaskID             string                    `json:"subtask_id,omitempty"`
	AttemptID             string                    `json:"attempt_id"`
	WorkerID              string                    `json:"worker_id"`
	AttemptIdempotencyKey string                    `json:"attempt_idempotency_key"`
	State                 WorkerState               `json:"state"`
	RuntimeID             RuntimeID                 `json:"runtime_id"`
	SandboxProvider       SandboxProviderID         `json:"sandbox_provider"`
	ContainerName         string                    `json:"container_name,omitempty"`
	WorkspacePath         string                    `json:"workspace_path,omitempty"`
	OSIdentity            *OSIdentity               `json:"os_identity,omitempty"`
	Fingerprint           ConfigurationFingerprint  `json:"fingerprint"`
	SpawnedChildren       []SpawnedChildAttribution `json:"spawned_children,omitempty"`
	Outcome               *WorkerTerminalOutcome    `json:"outcome,omitempty"`
	Handoff               *ArtifactPatchHandoff     `json:"handoff,omitempty"`
	CreatedAtUTC          string                    `json:"created_at_utc"`
	UpdatedAtUTC          string                    `json:"updated_at_utc"`
}

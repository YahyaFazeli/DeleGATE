// Package contracts defines DeleGATE's language-neutral v1 data contracts,
// epistemic wrappers, schema versions, and strict validation invariants.
package contracts

import (
	"encoding/json"
	"fmt"
)

// SchemaVersion constants matching docs/contracts/01..09.
const (
	SchemaTaskSpec              = "delegate.task_spec.v1"
	SchemaWorkerStartRequest    = "delegate.worker_start_request.v1"
	SchemaExecutionContext      = "delegate.execution_context.v1"
	SchemaAgentCapabilities     = "delegate.agent_capabilities.v1"
	SchemaAgentInvocation       = "delegate.agent_invocation.v1"
	SchemaAgentParsedOutcome    = "delegate.agent_parsed_outcome.v1"
	SchemaRuntimeSpawn          = "delegate.runtime_spawn.v1"
	SchemaRuntimeStream         = "delegate.runtime_stream.v1"
	SchemaRuntimeCancel         = "delegate.runtime_cancel.v1"
	SchemaRuntimeReap           = "delegate.runtime_reap.v1"
	SchemaWorkspaceProvision    = "delegate.workspace_provision.v1"
	SchemaWorkspaceProvisionRes = "delegate.workspace_provision_result.v1"
	SchemaWorkspaceCleanup      = "delegate.workspace_cleanup.v1"
	SchemaArtifactHandoff       = "delegate.artifact_handoff.v1"
	SchemaIsolationLifecycle    = "delegate.isolation_lifecycle.v1"
	SchemaIsolationVerifyResult = "delegate.isolation_verify_result.v1"
	SchemaPolicyEvalRequest     = "delegate.policy_eval_request.v1"
	SchemaPolicyEvalDecision    = "delegate.policy_eval_decision.v1"
	SchemaApprovalRequest       = "delegate.approval_request.v1"
	SchemaWorkerEvent           = "delegate.worker_event.v1"
	SchemaWorkerTerminalOutcome = "delegate.worker_terminal_outcome.v1"
	SchemaConfigFingerprint     = "delegate.config_fingerprint.v1"
	SchemaCapabilityEvidence    = "delegate.capability_evidence.v1"
	SchemaCapabilityProfile     = "delegate.capability_profile.v1"
	SchemaDiagnosticResult      = "delegate.diagnostic_result.v1"
	SchemaManualPinOverride     = "delegate.manual_pin_override.v1"
	SchemaSelectionExplanation  = "delegate.selection_explanation.v1"
	SchemaTaskRecord            = "delegate.task_record.v1"
	SchemaReviewOpinion         = "delegate.review_opinion.v1"
	SchemaPatchValidation       = "delegate.patch_validation.v1"
	SchemaUsageQuotaEvent       = "delegate.usage_quota_event.v1"
	SchemaAuditTombstone        = "delegate.audit_tombstone.v1"
	SchemaError                 = "delegate.error.v1"
)

// Canonical error codes from Contracts 01..09.
const (
	ErrCodeStageCycle            = "E_STAGE_CYCLE"
	ErrCodeOverlappingSplitScope = "E_OVERLAPPING_SPLIT_SCOPE"
	ErrCodePolicyWideningDenied  = "E_POLICY_WIDENING_DENIED"
	ErrCodeIdempotencyConflict   = "E_IDEMPOTENCY_CONFLICT"
	ErrCodeUnboundDispatch       = "E_UNBOUND_DISPATCH"
	ErrCodeDuplicateDispatch     = "E_DUPLICATE_DISPATCH"
	ErrCodeUnsupportedMode       = "E_UNSUPPORTED_MODE"
	ErrCodeAdapterConstraint     = "E_ADAPTER_CONSTRAINT"
	ErrCodeProtocolCorruption    = "E_PROTOCOL_CORRUPTION"
	ErrCodeRuntimeTimeoutCap     = "E_RUNTIME_TIMEOUT_CAP"
	ErrCodeRuntimeUnavailable    = "E_RUNTIME_UNAVAILABLE"
	ErrCodeOrphanProcessSurvived = "E_ORPHAN_PROCESS_SURVIVED"
	ErrCodeWorkspacePrecondition = "E_WORKSPACE_PRECONDITION"
	ErrCodeScopeViolation        = "E_SCOPE_VIOLATION"
	ErrCodeDiffHashMismatch      = "E_DIFF_HASH_MISMATCH"
	ErrCodeIsolationProbeFailed  = "E_ISOLATION_PROBE_FAILED"
	ErrCodeIsolationUnavailable  = "E_ISOLATION_UNAVAILABLE"
	ErrCodeDuplicateEventSeq     = "E_DUPLICATE_EVENT_SEQ"
	ErrCodeOutcomeInvariant      = "E_OUTCOME_INVARIANT_VIOLATION"
	ErrCodeInvalidInput          = "E_INVALID_INPUT"
	ErrCodeConfigInvalid         = "E_CONFIG_INVALID"
	ErrCodeQuotaSaturated        = "E_QUOTA_SATURATED"
	ErrCodeNotFound              = "E_NOT_FOUND"
	ErrCodeSecretPolicyViolation = "E_SECRET_POLICY_VIOLATION"
)

// PermissionTier represents the monotonic privilege lattice T0 < T1 < T2 < T3.
type PermissionTier string

const (
	TierT0ReadOnly       PermissionTier = "T0_READ_ONLY"
	TierT1WorkspaceWrite PermissionTier = "T1_WORKSPACE_WRITE"
	TierT2WorkspaceNet   PermissionTier = "T2_WORKSPACE_NET"
	TierT3Elevated       PermissionTier = "T3_ELEVATED"
)

// TierRank returns the monotonic ordinal rank of a PermissionTier or -1 if invalid.
func TierRank(t PermissionTier) int {
	switch t {
	case TierT0ReadOnly:
		return 0
	case TierT1WorkspaceWrite:
		return 1
	case TierT2WorkspaceNet:
		return 2
	case TierT3Elevated:
		return 3
	default:
		return -1
	}
}

// ExecutionMode represents headless vs interactive execution.
type ExecutionMode string

const (
	ModeHeadless    ExecutionMode = "headless"
	ModeInteractive ExecutionMode = "interactive"
)

// RuntimeID identifies the process-hosting runtime plane.
type RuntimeID string

const (
	RuntimeDirectSubprocess RuntimeID = "direct_subprocess"
	RuntimeHerdrCore        RuntimeID = "herdr_core"
)

// SandboxProviderID identifies the isolation backend recorded in fingerprints/envelopes.
type SandboxProviderID string

const (
	SandboxOCIRootless      SandboxProviderID = "oci_rootless"
	SandboxOCINonRoot       SandboxProviderID = "oci_nonroot_container"
	SandboxBwrapOffline     SandboxProviderID = "bwrap_none"
	SandboxBwrapSlirp4Netns SandboxProviderID = "bwrap_slirp4netns"
	SandboxSeatbelt         SandboxProviderID = "seatbelt"
	SandboxNoneSupervised   SandboxProviderID = "none_supervised"
	SandboxAuto             SandboxProviderID = "auto"
)

// NetworkMode governs container/sandbox egress policy.
type NetworkMode string

const (
	NetworkNone           NetworkMode = "none"
	NetworkModelAPIProxy  NetworkMode = "model_api_proxy"
	NetworkAllowlistProxy NetworkMode = "allowlist_proxy"
)

// Strategy defines supported TaskSpec orchestration modes.
type Strategy string

const (
	StrategySingle          Strategy = "single"
	StrategySplit           Strategy = "split"
	StrategyParallelComp    Strategy = "parallel_competitive"
	StrategyImplementReview Strategy = "implement_review"
	StrategyAdversarial     Strategy = "adversarial"
	StrategyAdjudicated     Strategy = "adjudicated"
)

// StageKind defines allowed TaskStage kinds.
type StageKind string

const (
	StagePlan       StageKind = "plan"
	StageImplement  StageKind = "implement"
	StageVerify     StageKind = "verify"
	StageReview     StageKind = "review"
	StageAdjudicate StageKind = "adjudicate"
)

// SubmitterKind distinguishes authoritative human requests from semi-trusted LLM requests.
type SubmitterKind string

const (
	SubmitterHuman      SubmitterKind = "human"
	SubmitterLLMSession SubmitterKind = "llm_session"
)

// WorkerState represents non-terminal and terminal worker lifecycle states.
type WorkerState string

const (
	StateQueued                  WorkerState = "QUEUED"
	StateAcquiringResources      WorkerState = "ACQUIRING_RESOURCES"
	StateAbortedPolicy           WorkerState = "ABORTED_POLICY"
	StateDeferredQuota           WorkerState = "DEFERRED_QUOTA"
	StateVerifyingIsolation      WorkerState = "VERIFYING_ISOLATION"
	StateTerminalIsolationFailed WorkerState = "TERMINAL_ISOLATION_FAILED"
	StateDispatching             WorkerState = "DISPATCHING"
	StateTerminalFailed          WorkerState = "TERMINAL_FAILED"
	StateRunning                 WorkerState = "RUNNING"
	StateSuspendedApproval       WorkerState = "SUSPENDED_APPROVAL"
	StateReaping                 WorkerState = "REAPING"
	StateCollectingArtifacts     WorkerState = "COLLECTING_ARTIFACTS"
	StateEvaluatingOutcome       WorkerState = "EVALUATING_OUTCOME"
	StateTerminalSucceeded       WorkerState = "TERMINAL_SUCCEEDED"
	StateTerminalBlockedDenied   WorkerState = "TERMINAL_BLOCKED_DENIED"
	StateTerminalRateLimited     WorkerState = "TERMINAL_RATE_LIMITED"
	StateTerminalTimedOut        WorkerState = "TERMINAL_TIMED_OUT"
	StateTerminalLost            WorkerState = "TERMINAL_LOST"
	StateTerminalCancelled       WorkerState = "TERMINAL_CANCELLED"
)

// TerminalStatus represents normalized Contract 07 worker outcomes plus unknown.
type TerminalStatus string

const (
	StatusSucceeded       TerminalStatus = "succeeded"
	StatusFailed          TerminalStatus = "failed"
	StatusBlockedDenied   TerminalStatus = "blocked_denied"
	StatusTimedOut        TerminalStatus = "timed_out"
	StatusCancelled       TerminalStatus = "cancelled"
	StatusLost            TerminalStatus = "lost"
	StatusRateLimited     TerminalStatus = "rate_limited"
	StatusIsolationFailed TerminalStatus = "isolation_failed"
	StatusUnknown         TerminalStatus = "unknown"
)

// FailureClass enumerates normalized attribution causes in Contract 07.
type FailureClass string

const (
	FailProviderRateLimited  FailureClass = "provider_rate_limited"
	FailAgentSoftDenied      FailureClass = "agent_soft_denied"
	FailObjectiveCheckFailed FailureClass = "objective_check_failed"
	FailScopeViolation       FailureClass = "scope_violation"
	FailIsolationUnavailable FailureClass = "isolation_unavailable"
	FailTimeoutIdle          FailureClass = "timeout_idle"
	FailTimeoutWall          FailureClass = "timeout_wall"
	FailWorkerLost           FailureClass = "worker_lost"
	FailProtocolInvalid      FailureClass = "protocol_invalid"
	FailProcessError         FailureClass = "process_error"
	FailPolicyBlocked        FailureClass = "policy_blocked"
	FailCancelled            FailureClass = "cancelled"
)

// Attribution separates environment/quota/policy failures from harness/model quality.
type Attribution string

const (
	AttrEnvironment Attribution = "environment"
	AttrQuota       Attribution = "quota"
	AttrPolicy      Attribution = "policy"
	AttrHarness     Attribution = "harness"
	AttrModelTask   Attribution = "model_task"
)

// AuthClass identifies provider authentication posture.
type AuthClass string

const (
	AuthAPIKeyProxy       AuthClass = "api_key_proxy"
	AuthOAuthSubscription AuthClass = "oauth_subscription"
	AuthLocal             AuthClass = "local"
	AuthNone              AuthClass = "none"
)

// EventType enumerates WorkerEventEnvelope event types.
type EventType string

const (
	EventStateTransition   EventType = "state_transition"
	EventHeartbeat         EventType = "heartbeat"
	EventStdoutRedacted    EventType = "stdout_redacted"
	EventStderrRedacted    EventType = "stderr_redacted"
	EventToolDenial        EventType = "tool_denial_observed"
	EventApprovalRequested EventType = "approval_requested"
	EventIsolationCanary   EventType = "isolation_canary"
	EventPolicyGate        EventType = "policy_gate"
)

// PurgeCategory and PurgeActor govern AuditTombstone v1 (Contract 09).
type PurgeCategory string

const (
	PurgeRetentionExpiry PurgeCategory = "retention-expiry"
	PurgeUserRequest     PurgeCategory = "user-request"
	PurgeSecretPurge     PurgeCategory = "secret-purge"
)

type PurgeActor string

const (
	ActorUserCLI             PurgeActor = "user_cli"
	ActorRetentionPolicyCron PurgeActor = "retention_policy_cron"
)

// IntOrUnknown encodes either a non-negative integer or the literal string "unknown".
type IntOrUnknown struct {
	Known bool
	Value int64
}

func UnknownInt() IntOrUnknown { return IntOrUnknown{Known: false} }
func KnownInt(v int64) IntOrUnknown {
	return IntOrUnknown{Known: true, Value: v}
}

func (u IntOrUnknown) MarshalJSON() ([]byte, error) {
	if !u.Known {
		return []byte(`"unknown"`), nil
	}
	return json.Marshal(u.Value)
}

func (u *IntOrUnknown) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		if s != "unknown" {
			return fmt.Errorf("invalid string for IntOrUnknown: %q", s)
		}
		u.Known = false
		u.Value = 0
		return nil
	}
	var v int64
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("expected int or \"unknown\": %w", err)
	}
	u.Known = true
	u.Value = v
	return nil
}

// FloatOrUnknown encodes either a float64 or the literal string "unknown".
type FloatOrUnknown struct {
	Known bool
	Value float64
}

func UnknownFloat() FloatOrUnknown { return FloatOrUnknown{Known: false} }
func KnownFloat(v float64) FloatOrUnknown {
	return FloatOrUnknown{Known: true, Value: v}
}

func (u FloatOrUnknown) MarshalJSON() ([]byte, error) {
	if !u.Known {
		return []byte(`"unknown"`), nil
	}
	return json.Marshal(u.Value)
}

func (u *FloatOrUnknown) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		if s != "unknown" {
			return fmt.Errorf("invalid string for FloatOrUnknown: %q", s)
		}
		u.Known = false
		u.Value = 0
		return nil
	}
	var v float64
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("expected number or \"unknown\": %w", err)
	}
	u.Known = true
	u.Value = v
	return nil
}

// CorrelationIDs links logs, events, and errors across components.
type CorrelationIDs struct {
	TaskID        string `json:"task_id,omitempty"`
	StageID       string `json:"stage_id,omitempty"`
	AttemptID     string `json:"attempt_id,omitempty"`
	WorkerID      string `json:"worker_id,omitempty"`
	FingerprintID string `json:"fingerprint_id,omitempty"`
}

// ContractError matches the standard error envelope ContractError v1.
type ContractError struct {
	SchemaVersion string         `json:"schema_version"`
	Code          string         `json:"code"`
	Category      string         `json:"category"`
	Retryable     bool           `json:"retryable"`
	Message       string         `json:"message"`
	Correlation   CorrelationIDs `json:"correlation,omitempty"`
}

func (e *ContractError) Error() string {
	return fmt.Sprintf("%s (%s): %s", e.Code, e.Category, e.Message)
}

// NewContractError builds a structured ContractError v1.
func NewContractError(code, category string, retryable bool, message string, corr CorrelationIDs) *ContractError {
	return &ContractError{
		SchemaVersion: SchemaError,
		Code:          code,
		Category:      category,
		Retryable:     retryable,
		Message:       message,
		Correlation:   corr,
	}
}

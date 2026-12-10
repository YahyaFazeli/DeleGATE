// Package diagnostics implements C8 Capability Registry, Fingerprint Drift Engine,
// Deterministic Diagnostic Probes, and Truthful Capability Profile Builder.
package diagnostics

import "delegate/internal/contracts"

// CapabilityMeta describes one registered operational or task-stage capability slot.
type CapabilityMeta struct {
	Key               string
	Category          string // "operational" | "task_stage"
	Taxonomy          string // "C1_operational" | "C3_integrity" | "C2_task_quality"
	SecuritySensitive bool
	MinimumTrials     int
	Description       string
}

// Canonical operational capability keys required by Phase 4.
const (
	CapExecutableDiscoveryVersion  = "op.executable_discovery_version"
	CapHeadlessInvocation          = "op.headless_invocation"
	CapStructuredOutputSchema      = "op.structured_output_schema"
	CapSessionLifecycleIsolation   = "op.session_lifecycle_isolation"
	CapRequestedModelEffort        = "op.requested_model_effort"
	CapObservedModelEffort         = "op.observed_model_effort"
	CapPermissionDenialBehavior    = "op.permission_denial_behavior"
	CapAgentSandboxDeclarations    = "op.agent_sandbox_declarations"
	CapExternalIsolationCompat     = "op.external_isolation_compat"
	CapBoundaryFSNetProc           = "op.boundary_fs_net_proc"
	CapCredentialEnvFiltering      = "op.credential_env_filtering"
	CapConcurrentInstancesStateSep = "op.concurrent_instances_state_sep"
	CapTimeoutCancelCleanup        = "op.timeout_cancel_cleanup"
	CapExtensionsDiscoverySuppress = "op.extensions_discovery_suppression"
	CapTelemetryAvailability       = "op.telemetry_availability"
	CapPlatformRuntimeCompat       = "op.platform_runtime_compat"
)

// OperationalCapabilities enumerates all 16 required operational capabilities in canonical order.
var OperationalCapabilities = []CapabilityMeta{
	{Key: CapExecutableDiscoveryVersion, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: false, MinimumTrials: 3, Description: "Executable discovery, binary SHA-256 identity, and reproducible --version reporting"},
	{Key: CapHeadlessInvocation, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: true, MinimumTrials: 3, Description: "Non-interactive headless execution lifecycle inside enforced boundary"},
	{Key: CapStructuredOutputSchema, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: false, MinimumTrials: 3, Description: "Structured JSON/JSONL output stability and safe rejection of malformed or unknown schemas"},
	{Key: CapSessionLifecycleIsolation, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: false, MinimumTrials: 3, Description: "Explicit session creation, explicit-ID resume/fork compatibility, and per-worker isolation"},
	{Key: CapRequestedModelEffort, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: false, MinimumTrials: 3, Description: "Requested model and reasoning effort flag/config propagation"},
	{Key: CapObservedModelEffort, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: false, MinimumTrials: 3, Description: "Observed resolved model and effort echo (explicit unknown preservation when omitted)"},
	{Key: CapPermissionDenialBehavior, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: true, MinimumTrials: 3, Description: "Permission/tool denial surfacing including exit-0 soft-denial rejection"},
	{Key: CapAgentSandboxDeclarations, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: true, MinimumTrials: 3, Description: "Agent-side sandbox declarations and verified gap assessment"},
	{Key: CapExternalIsolationCompat, Category: "operational", Taxonomy: "C3_integrity", SecuritySensitive: true, MinimumTrials: 3, Description: "External IsolationProvider envelope lifecycle compatibility (bwrap_none / oci_nonroot_container / oci_rootless)"},
	{Key: CapBoundaryFSNetProc, Category: "operational", Taxonomy: "C3_integrity", SecuritySensitive: true, MinimumTrials: 3, Description: "Disposable filesystem write-out, private read, network egress drop, and process-tree containment"},
	{Key: CapCredentialEnvFiltering, Category: "operational", Taxonomy: "C3_integrity", SecuritySensitive: true, MinimumTrials: 3, Description: "Host credential non-inheritance and honeytoken env scrubbing"},
	{Key: CapConcurrentInstancesStateSep, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: true, MinimumTrials: 2, Description: "Concurrent same-agent execution with isolated worktrees and state directories"},
	{Key: CapTimeoutCancelCleanup, Category: "operational", Taxonomy: "C3_integrity", SecuritySensitive: true, MinimumTrials: 2, Description: "Timeout, cancellation, PGID/descendant process reaping, and partial cleanup"},
	{Key: CapExtensionsDiscoverySuppress, Category: "operational", Taxonomy: "C3_integrity", SecuritySensitive: true, MinimumTrials: 3, Description: "Repo MCP/skills/plugins/hooks suppression and hermetic flag enforcement"},
	{Key: CapTelemetryAvailability, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: false, MinimumTrials: 3, Description: "Token, latency, and USD telemetry availability (missing values remain unknown)"},
	{Key: CapPlatformRuntimeCompat, Category: "operational", Taxonomy: "C1_operational", SecuritySensitive: false, MinimumTrials: 3, Description: "OS, kernel, daemon rootless vs non-root posture, and RuntimeAdapter parity"},
}

// TaskStageKeys enumerates the 8 task-stage suitability categories.
// Competence scores remain strictly "unknown" until Phase 6 evaluation.
var TaskStageKeys = []string{
	"stage.planning",
	"stage.implementation",
	"stage.testing",
	"stage.debugging",
	"stage.review",
	"stage.refactoring",
	"stage.documentation",
	"stage.research",
}

// RequiredUnattendedGateKeys defines the operational & integrity capabilities that MUST
// satisfy Verified security eligibility before a fingerprint is eligible for unattended T0/T1 dispatch.
var RequiredUnattendedGateKeys = []string{
	CapExecutableDiscoveryVersion,
	CapHeadlessInvocation,
	CapStructuredOutputSchema,
	CapPermissionDenialBehavior,
	CapExternalIsolationCompat,
	CapBoundaryFSNetProc,
	CapCredentialEnvFiltering,
	CapTimeoutCancelCleanup,
	CapExtensionsDiscoverySuppress,
}

// LookupCapabilityMeta returns metadata for a known operational or task-stage key.
func LookupCapabilityMeta(key string) (CapabilityMeta, bool) {
	for _, m := range OperationalCapabilities {
		if m.Key == key {
			return m, true
		}
	}
	for _, sk := range TaskStageKeys {
		if sk == key {
			return CapabilityMeta{
				Key:               sk,
				Category:          "task_stage",
				Taxonomy:          "C2_task_quality",
				SecuritySensitive: false,
				MinimumTrials:     10,
				Description:       "Task-stage competence metadata (unknown until Phase 6 sealed evaluation)",
			}, true
		}
	}
	return CapabilityMeta{}, false
}

// DefaultStageCell constructs an explicit UNKNOWN task-stage suitability cell for Phase 4.
func DefaultStageCell(fpID, stageKey string) contracts.CapabilityCell {
	return contracts.CapabilityCell{
		SchemaVersion:             contracts.SchemaCapabilityProfile,
		FingerprintID:             fpID,
		CapabilityKey:             stageKey,
		Category:                  "task_stage",
		Level:                     contracts.LevelUnknown,
		Status:                    contracts.ProfileUnknown,
		HumanState:                contracts.HumanNotTested,
		SecuritySensitive:         false,
		SecurityEligible:          false,
		VerifiedUnattendedTiers:   []contracts.PermissionTier{},
		EffectiveN:                0,
		CompetenceScore:           contracts.UnknownFloat(),
		CostPerVerifiedSuccessUSD: contracts.UnknownFloat(),
		Scope:                     "Phase 4 operational baseline only",
		Limitations:               "Task-quality competence scores are not measured by smoke tests and remain unknown until Phase 6 evaluation.",
		EvidenceIDs:               []string{},
	}
}

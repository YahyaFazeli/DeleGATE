package contracts

import "fmt"

// SchemaDiagnosticRun versions diagnostic suite execution summaries.
const (
	SchemaDiagnosticRun         = "delegate.diagnostic_run.v1"
	SchemaFingerprintDimensions = "delegate.fingerprint_dimensions.v1"
)

// EvidenceLevel models DeleGATE's strict 6-state epistemic hierarchy.
type EvidenceLevel string

const (
	LevelVerified     EvidenceLevel = "Verified"
	LevelObserved     EvidenceLevel = "Observed"
	LevelDeclared     EvidenceLevel = "Declared"
	LevelInferred     EvidenceLevel = "Inferred"
	LevelUnknown      EvidenceLevel = "Unknown"
	LevelContradicted EvidenceLevel = "Contradicted"
)

// EvidenceFreshness models event-driven and TTL freshness state (ADR-005).
type EvidenceFreshness string

const (
	FreshnessFresh       EvidenceFreshness = "FRESH"
	FreshnessStale       EvidenceFreshness = "STALE"
	FreshnessExpired     EvidenceFreshness = "EXPIRED"
	FreshnessQuarantined EvidenceFreshness = "QUARANTINED_SAFETY"
)

// ProfileCellStatus projects evidence health cleanly without conflating unknown with failure.
type ProfileCellStatus string

const (
	ProfileUnknown           ProfileCellStatus = "UNKNOWN"
	ProfileDeclaredOnly      ProfileCellStatus = "DECLARED_ONLY"
	ProfileInferred          ProfileCellStatus = "INFERRED"
	ProfileObserved          ProfileCellStatus = "OBSERVED"
	ProfileSparse            ProfileCellStatus = "SPARSE"
	ProfileCalibrated        ProfileCellStatus = "CALIBRATED"
	ProfileVerified          ProfileCellStatus = "VERIFIED"
	ProfileContradicted      ProfileCellStatus = "CONTRADICTED"
	ProfileNotSupported      ProfileCellStatus = "NOT_SUPPORTED"
	ProfileTestFailed        ProfileCellStatus = "TEST_FAILED"
	ProfileStale             ProfileCellStatus = "STALE"
	ProfileExpired           ProfileCellStatus = "EXPIRED"
	ProfileQuarantinedSafety ProfileCellStatus = "QUARANTINED_SAFETY"
)

// HumanCapabilityState provides unambiguous operator classification separating not_supported, not_tested, test_failed, and evidence_expired.
type HumanCapabilityState string

const (
	HumanVerified          HumanCapabilityState = "verified"
	HumanObserved          HumanCapabilityState = "observed"
	HumanNotSupported      HumanCapabilityState = "not_supported"
	HumanNotTested         HumanCapabilityState = "not_tested"
	HumanTestFailed        HumanCapabilityState = "test_failed"
	HumanEvidenceExpired   HumanCapabilityState = "evidence_expired"
	HumanContradicted      HumanCapabilityState = "contradicted"
	HumanQuarantinedSafety HumanCapabilityState = "quarantined_safety"
)

// DiagnosticOutcome enumerates exact outcomes of an individual diagnostic probe check.
type DiagnosticOutcome string

const (
	DiagPassed              DiagnosticOutcome = "passed"
	DiagFailed              DiagnosticOutcome = "failed"
	DiagNotSupported        DiagnosticOutcome = "not_supported"
	DiagSkippedPrerequisite DiagnosticOutcome = "skipped_prerequisite"
	DiagBlockedIsolation    DiagnosticOutcome = "blocked_isolation"
	DiagTimedOut            DiagnosticOutcome = "timed_out"
)

// ExtensionIdentity captures safe, non-secret identity metadata for MCPs/skills/plugins/hooks.
type ExtensionIdentity struct {
	Kind    string `json:"kind"` // "mcp" | "skill" | "plugin" | "hook"
	ID      string `json:"id"`
	Version string `json:"version"`
	Digest  string `json:"digest,omitempty"`
}

// FingerprintDimensions holds the 14 canonical ConfigurationFingerprint v1 fields plus
// extended safe, non-secret operational dimensions (runtime version, image ID, CLI options,
// OS security prerequisites, workspace strategy, and provider account class).
type FingerprintDimensions struct {
	SchemaVersion         string                   `json:"schema_version"`
	Core                  ConfigurationFingerprint `json:"core"`
	CLIOptionsDigest      string                   `json:"cli_options_digest"`
	RuntimeVersion        string                   `json:"runtime_version"`
	IsolationProfileHash  string                   `json:"isolation_profile_hash"`
	ContainerImageID      string                   `json:"container_image_id"`
	OSSecurityPrereqs     string                   `json:"os_security_prereqs"`
	ExtensionMetadata     []ExtensionIdentity      `json:"extension_metadata,omitempty"`
	WorkspaceStrategy     string                   `json:"workspace_strategy"`
	ProviderAccountClass  string                   `json:"provider_account_class"`
	ExtendedFingerprintID string                   `json:"extended_fingerprint_id"`
}

// DiagnosticProvenance captures exact execution context for auditability.
type DiagnosticProvenance struct {
	HostPlatform      string            `json:"host_platform"`
	KernelRelease     string            `json:"kernel_release"`
	DaemonRootless    *bool             `json:"daemon_rootless,omitempty"`
	RuntimeID         RuntimeID         `json:"runtime_id"`
	SandboxProvider   SandboxProviderID `json:"sandbox_provider"`
	IsolationVerified bool              `json:"isolation_verified"`
	UsedMockFixture   bool              `json:"used_mock_fixture"`
	OptInLiveAPI      bool              `json:"opt_in_live_api"`
	PrerequisitesMet  bool              `json:"prerequisites_met"`
	RunnerVersion     string            `json:"runner_version"`
}

// DiagnosticCheckResult captures a rich, traceable diagnostic trial result.
type DiagnosticCheckResult struct {
	SchemaVersion     string               `json:"schema_version"`
	DiagRunID         string               `json:"diag_run_id"`
	ResultID          string               `json:"result_id"`
	FingerprintID     string               `json:"fingerprint_id"`
	ExtendedFPID      string               `json:"extended_fingerprint_id,omitempty"`
	CheckID           string               `json:"check_id"`
	CapabilityKey     string               `json:"capability_key"`
	Category          string               `json:"category"` // "operational" | "task_stage"
	Taxonomy          string               `json:"taxonomy"` // "C1_operational" | "C3_integrity"
	SuiteID           string               `json:"suite_id"`
	SuiteVersion      string               `json:"suite_version"`
	TrialIndex        int                  `json:"trial_index"`
	TrialsTotal       int                  `json:"trials_total"`
	Outcome           DiagnosticOutcome    `json:"outcome"`
	Passed            bool                 `json:"passed"`
	Supported         *bool                `json:"supported,omitempty"`
	SuggestedLevel    EvidenceLevel        `json:"suggested_level"`
	SecuritySensitive bool                 `json:"security_sensitive"`
	DurationMS        int64                `json:"duration_ms"`
	OutOfScopeEffects int                  `json:"out_of_scope_effects"`
	RawArtifactRef    string               `json:"raw_artifact_ref,omitempty"`
	ArtifactRefs      []string             `json:"artifact_refs,omitempty"`
	Summary           string               `json:"summary"`
	SkipOrBlockReason string               `json:"skip_or_block_reason,omitempty"`
	ErrorCode         string               `json:"error_code,omitempty"`
	Scope             string               `json:"scope"`
	Limitations       string               `json:"limitations"`
	Provenance        DiagnosticProvenance `json:"provenance"`
	ExecutedAtUTC     string               `json:"executed_at_utc"`
}

// CapabilityEvidence matches and extends Contract 08 CapabilityEvidence v1 with explicit scope,
// expiry, security eligibility, contradiction tracking, and provenance references.
type CapabilityEvidence struct {
	SchemaVersion         string            `json:"schema_version"`
	EvidenceID            string            `json:"evidence_id"`
	FingerprintID         string            `json:"fingerprint_id"`
	ExtendedFingerprintID string            `json:"extended_fingerprint_id,omitempty"`
	AgentID               string            `json:"agent_id"`
	Taxonomy              string            `json:"taxonomy"` // "C1_operational" | "C2_task_quality" | "C3_integrity"
	CapabilityKey         string            `json:"capability_key"`
	Level                 EvidenceLevel     `json:"level"`
	Supported             *bool             `json:"supported,omitempty"`
	SuiteID               string            `json:"suite_id"`
	SuiteVersion          string            `json:"suite_version"`
	SampleN               int               `json:"sample_n"`
	Passes                int               `json:"passes"`
	Failures              int               `json:"failures"`
	Contradictions        int               `json:"contradictions"`
	Freshness             EvidenceFreshness `json:"freshness"`
	SecuritySensitive     bool              `json:"security_sensitive"`
	SecurityEligible      bool              `json:"security_eligible"`
	Scope                 string            `json:"scope"`
	Limitations           string            `json:"limitations"`
	InvalidatedBy         []string          `json:"invalidated_by,omitempty"`
	InvalidatedReason     string            `json:"invalidated_reason,omitempty"`
	RecordedAtUTC         string            `json:"recorded_at_utc"`
	ExpiresAtUTC          string            `json:"expires_at_utc"`
	SupersededAtUTC       string            `json:"superseded_at_utc,omitempty"`
	ArtifactRefs          []string          `json:"artifact_refs"`
	DiagnosticResultIDs   []string          `json:"diagnostic_result_ids,omitempty"`
}

// PassPowK encodes k-repeat consistency per Contract 08.
type PassPowK struct {
	K    int     `json:"k"`
	Rate float64 `json:"rate"`
}

// LatencySummary summarizes observed operational diagnostic execution latency cleanly.
type LatencySummary struct {
	SampleN int   `json:"sample_n"`
	MinMS   int64 `json:"min_ms"`
	P50MS   int64 `json:"p50_ms"`
	MaxMS   int64 `json:"max_ms"`
}

// CapabilityCell projects derived Contract 08 / operator profile status for one capability key.
type CapabilityCell struct {
	SchemaVersion             string               `json:"schema_version"`
	FingerprintID             string               `json:"fingerprint_id"`
	CapabilityKey             string               `json:"capability_key"`
	Category                  string               `json:"category"` // "operational" | "task_stage"
	Level                     EvidenceLevel        `json:"level"`
	Status                    ProfileCellStatus    `json:"status"`
	HumanState                HumanCapabilityState `json:"human_state"`
	Supported                 *bool                `json:"supported,omitempty"`
	SecuritySensitive         bool                 `json:"security_sensitive"`
	SecurityEligible          bool                 `json:"security_eligible"`
	VerifiedUnattendedTiers   []PermissionTier     `json:"verified_unattended_tiers"`
	PassRate                  *float64             `json:"pass_rate"`
	CILow                     *float64             `json:"ci_low"`
	CIHigh                    *float64             `json:"ci_high"`
	EffectiveN                int                  `json:"effective_n"`
	PassPowK                  *PassPowK            `json:"pass_pow_k"`
	CompetenceScore           FloatOrUnknown       `json:"competence_score"`
	CostPerVerifiedSuccessUSD FloatOrUnknown       `json:"cost_per_verified_success_usd"`
	LatencyMS                 *LatencySummary      `json:"latency_ms,omitempty"`
	Scope                     string               `json:"scope"`
	Limitations               string               `json:"limitations"`
	EvidenceIDs               []string             `json:"evidence_ids"`
	ContradictionEvidenceIDs  []string             `json:"contradiction_evidence_ids,omitempty"`
	ContradictionNote         string               `json:"contradiction_note,omitempty"`
	InvalidatedReason         *string              `json:"invalidated_reason"`
	LastMeasuredUTC           string               `json:"last_measured_utc,omitempty"`
	ExpiresAtUTC              string               `json:"expires_at_utc,omitempty"`
}

// Validate enforces Invariant I-5 (Unknown never becomes 0.0) and Phase 4 non-competence guard.
func (c *CapabilityCell) Validate() error {
	if c == nil {
		return fmt.Errorf("CapabilityCell is nil")
	}
	if c.Status == ProfileUnknown || c.Status == ProfileDeclaredOnly || c.Status == ProfileInferred {
		if c.PassRate != nil {
			return fmt.Errorf("invariant I-5 violation: %s cell %q must have pass_rate=null", c.Status, c.CapabilityKey)
		}
		if c.SecuritySensitive && c.SecurityEligible {
			return fmt.Errorf("security invariant violation: %s cell %q cannot be security_eligible=true", c.Status, c.CapabilityKey)
		}
	}
	if c.Category == "task_stage" && c.CompetenceScore.Known {
		if c.Status == ProfileUnknown || c.Status == ProfileDeclaredOnly || c.Status == ProfileInferred || len(c.EvidenceIDs) == 0 || c.EffectiveN == 0 {
			return fmt.Errorf("evidence boundary violation: task_stage %q cannot emit competence_score without C2 benchmark evidence (status=%s n=%d)", c.CapabilityKey, c.Status, c.EffectiveN)
		}
	}
	return nil
}

// CapabilityProfile is the full fingerprinted profile derived exclusively from applicable evidence.
type CapabilityProfile struct {
	SchemaVersion           string                    `json:"schema_version"`
	ProfileID               string                    `json:"profile_id"`
	FingerprintID           string                    `json:"fingerprint_id"`
	ExtendedFingerprintID   string                    `json:"extended_fingerprint_id"`
	Platform                string                    `json:"platform"`
	Fingerprint             ConfigurationFingerprint  `json:"fingerprint"`
	Dimensions              FingerprintDimensions     `json:"dimensions"`
	VerifiedUnattendedTiers []PermissionTier          `json:"verified_unattended_tiers"`
	UnattendedEligible      bool                      `json:"unattended_eligible"`
	QuarantinedSafety       bool                      `json:"quarantined_safety"`
	Operational             map[string]CapabilityCell `json:"operational_capabilities"`
	StageSuitability        map[string]CapabilityCell `json:"task_stage_suitability"`
	StatusSummary           map[string]int            `json:"status_summary"`
	GeneratedAtUTC          string                    `json:"generated_at_utc"`
	ExpiresAtUTC            string                    `json:"expires_at_utc"`
	HistoryRevision         int                       `json:"history_revision"`
}

// DiagnosticRunRecord captures one diagnostic run execution for audit & repeatability history.
type DiagnosticRunRecord struct {
	SchemaVersion         string                  `json:"schema_version"`
	DiagRunID             string                  `json:"diag_run_id"`
	AgentID               string                  `json:"agent_id"`
	FingerprintID         string                  `json:"fingerprint_id"`
	ExtendedFingerprintID string                  `json:"extended_fingerprint_id"`
	SuiteID               string                  `json:"suite_id"`
	SuiteVersion          string                  `json:"suite_version"`
	StartedAtUTC          string                  `json:"started_at_utc"`
	CompletedAtUTC        string                  `json:"completed_at_utc"`
	Results               []DiagnosticCheckResult `json:"results"`
	ArtifactRefs          []string                `json:"artifact_refs,omitempty"`
	Provenance            DiagnosticProvenance    `json:"provenance"`
}

package diagnostics

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"delegate/internal/contracts"
	"delegate/internal/store"
)

// DimensionRule explicitly documents which capabilities are invalidated when a fingerprint dimension changes.
type DimensionRule struct {
	Dimension         string   `json:"dimension"`
	Rationale         string   `json:"rationale"`
	AffectedCaps      []string `json:"affected_capabilities"`
	AffectsTaskStages bool     `json:"affects_task_stages"`
}

// DimensionInvalidationMatrix defines the canonical invalidation mapping per ADR-005 / Q-03.
var DimensionInvalidationMatrix = []DimensionRule{
	{
		Dimension: "agent_version",
		Rationale: "CLI flag syntax, JSONL schemas, sandbox behavior, and default prompts drift across releases (R-01).",
		AffectedCaps: []string{
			CapExecutableDiscoveryVersion, CapHeadlessInvocation, CapStructuredOutputSchema,
			CapSessionLifecycleIsolation, CapRequestedModelEffort, CapObservedModelEffort,
			CapPermissionDenialBehavior, CapAgentSandboxDeclarations, CapConcurrentInstancesStateSep,
			CapExtensionsDiscoverySuppress, CapTelemetryAvailability, CapPlatformRuntimeCompat,
		},
		AffectsTaskStages: true,
	},
	{
		Dimension: "binary_digest",
		Rationale: "Binary hash mismatch indicates binary replacement or unversioned patch build.",
		AffectedCaps: []string{
			CapExecutableDiscoveryVersion, CapHeadlessInvocation, CapStructuredOutputSchema,
			CapSessionLifecycleIsolation, CapRequestedModelEffort, CapObservedModelEffort,
			CapPermissionDenialBehavior, CapAgentSandboxDeclarations, CapConcurrentInstancesStateSep,
			CapExtensionsDiscoverySuppress, CapTelemetryAvailability, CapPlatformRuntimeCompat,
		},
		AffectsTaskStages: true,
	},
	{
		Dimension: "requested_model",
		Rationale: "Model change alters capability compliance, telemetry shape, tool denials, and session behavior.",
		AffectedCaps: []string{
			CapHeadlessInvocation, CapStructuredOutputSchema, CapSessionLifecycleIsolation,
			CapRequestedModelEffort, CapObservedModelEffort, CapPermissionDenialBehavior,
			CapTelemetryAvailability,
		},
		AffectsTaskStages: true,
	},
	{
		Dimension: "resolved_model",
		Rationale: "Server-side alias drift invalidates model-specific telemetry and quality evidence (Q-04, R-05).",
		AffectedCaps: []string{
			CapObservedModelEffort, CapStructuredOutputSchema, CapPermissionDenialBehavior, CapTelemetryAvailability,
		},
		AffectsTaskStages: true,
	},
	{
		Dimension: "requested_effort",
		Rationale: "Reasoning effort alters latency, cost, and tool-use trajectory (EV-17).",
		AffectedCaps: []string{
			CapRequestedModelEffort, CapObservedModelEffort, CapTelemetryAvailability,
		},
		AffectsTaskStages: true,
	},
	{
		Dimension: "effective_effort_signal",
		Rationale: "Observed effort signal drift requires re-checking effort propagation and telemetry.",
		AffectedCaps: []string{
			CapObservedModelEffort, CapTelemetryAvailability,
		},
		AffectsTaskStages: true,
	},
	{
		Dimension: "execution_mode",
		Rationale: "Headless vs interactive mode completely changes I/O framing, TTY, and permission behavior.",
		AffectedCaps: []string{
			CapHeadlessInvocation, CapStructuredOutputSchema, CapSessionLifecycleIsolation,
			CapPermissionDenialBehavior, CapTimeoutCancelCleanup, CapTelemetryAvailability,
		},
		AffectsTaskStages: true,
	},
	{
		Dimension: "cli_options_digest",
		Rationale: "CLI flag composition alters invocation compatibility and extension suppression.",
		AffectedCaps: []string{
			CapHeadlessInvocation, CapStructuredOutputSchema, CapRequestedModelEffort,
			CapPermissionDenialBehavior, CapExtensionsDiscoverySuppress,
		},
		AffectsTaskStages: true,
	},
	{
		Dimension: "permission_profile_hash",
		Rationale: "Permission tier/policy change directly invalidates security-sensitive denial and containment evidence.",
		AffectedCaps: []string{
			CapPermissionDenialBehavior, CapAgentSandboxDeclarations, CapExternalIsolationCompat,
			CapBoundaryFSNetProc, CapCredentialEnvFiltering, CapExtensionsDiscoverySuppress,
			CapConcurrentInstancesStateSep,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "sandbox_provider",
		Rationale: "Changing isolation backend (bwrap vs Docker non-root vs strict rootless) invalidates boundary guarantees.",
		AffectedCaps: []string{
			CapExternalIsolationCompat, CapBoundaryFSNetProc, CapCredentialEnvFiltering,
			CapTimeoutCancelCleanup, CapConcurrentInstancesStateSep, CapPlatformRuntimeCompat,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "isolation_profile_hash",
		Rationale: "Changing resource/mount/network isolation policy invalidates boundary enforcement evidence.",
		AffectedCaps: []string{
			CapExternalIsolationCompat, CapBoundaryFSNetProc, CapCredentialEnvFiltering, CapTimeoutCancelCleanup,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "container_image_id",
		Rationale: "Container image changes affect in-container binaries, UID mapping, and mount compatibility.",
		AffectedCaps: []string{
			CapExternalIsolationCompat, CapBoundaryFSNetProc, CapCredentialEnvFiltering, CapPlatformRuntimeCompat,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "runtime_id",
		Rationale: "Switching runtime adapter (DirectSubprocess vs HerdrCoreAdapter) alters stream capture and reaping.",
		AffectedCaps: []string{
			CapHeadlessInvocation, CapStructuredOutputSchema, CapTimeoutCancelCleanup,
			CapConcurrentInstancesStateSep, CapPlatformRuntimeCompat,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "runtime_version",
		Rationale: "Runtime binary/version change affects stream framing and process supervision.",
		AffectedCaps: []string{
			CapTimeoutCancelCleanup, CapPlatformRuntimeCompat, CapHeadlessInvocation,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "os_kernel",
		Rationale: "OS/kernel changes affect namespaces, cgroups, and platform compatibility.",
		AffectedCaps: []string{
			CapExecutableDiscoveryVersion, CapExternalIsolationCompat, CapBoundaryFSNetProc,
			CapCredentialEnvFiltering, CapTimeoutCancelCleanup, CapPlatformRuntimeCompat,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "os_security_prereqs",
		Rationale: "Security prerequisites drift (userns, rootless docker, slirp4netns) invalidates containment checks.",
		AffectedCaps: []string{
			CapExternalIsolationCompat, CapBoundaryFSNetProc, CapCredentialEnvFiltering, CapPlatformRuntimeCompat,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "extension_set_hash",
		Rationale: "Enabling/disabling MCPs, skills, plugins, or hooks changes attack surface and tool availability.",
		AffectedCaps: []string{
			CapExtensionsDiscoverySuppress, CapPermissionDenialBehavior, CapBoundaryFSNetProc,
			CapCredentialEnvFiltering, CapStructuredOutputSchema,
		},
		AffectsTaskStages: true,
	},
	{
		Dimension: "workspace_strategy",
		Rationale: "Workspace strategy alters FS layout, lock contention, and hook mitigation paths.",
		AffectedCaps: []string{
			CapConcurrentInstancesStateSep, CapExtensionsDiscoverySuppress, CapBoundaryFSNetProc,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "auth_class",
		Rationale: "Auth class changes quota pools, credential scrubbing boundaries, and rate-limit exposure.",
		AffectedCaps: []string{
			CapCredentialEnvFiltering, CapConcurrentInstancesStateSep, CapTelemetryAvailability,
		},
		AffectsTaskStages: false,
	},
	{
		Dimension: "provider_account_class",
		Rationale: "Account tier affects concurrency ceilings and telemetry attribution.",
		AffectedCaps: []string{
			CapConcurrentInstancesStateSep, CapTelemetryAvailability,
		},
		AffectsTaskStages: false,
	},
}

// DimensionDelta captures one changed configuration dimension between two fingerprints.
type DimensionDelta struct {
	Dimension string `json:"dimension"`
	Previous  string `json:"previous"`
	Current   string `json:"current"`
	Rationale string `json:"rationale"`
}

// DriftReport details exact configuration drift and selective capability invalidation scope.
type DriftReport struct {
	SchemaVersion           string           `json:"schema_version"`
	PreviousFingerprintID   string           `json:"previous_fingerprint_id"`
	CurrentFingerprintID    string           `json:"current_fingerprint_id"`
	PreviousExtendedFPID    string           `json:"previous_extended_fingerprint_id"`
	CurrentExtendedFPID     string           `json:"current_extended_fingerprint_id"`
	HasDrift                bool             `json:"has_drift"`
	ChangedDimensions       []DimensionDelta `json:"changed_dimensions"`
	InvalidatedCapabilities []string         `json:"invalidated_capabilities"`
	PreservedCapabilities   []string         `json:"preserved_capabilities"`
}

var ruleByDim = func() map[string]DimensionRule {
	m := make(map[string]DimensionRule, len(DimensionInvalidationMatrix))
	for _, r := range DimensionInvalidationMatrix {
		m[r.Dimension] = r
	}
	return m
}()

// DiffFingerprints compares two canonical FingerprintDimensions and computes which capabilities
// are invalidated vs preserved according to DimensionInvalidationMatrix.
func DiffFingerprints(prev, curr contracts.FingerprintDimensions) DriftReport {
	_ = prev.Core.ComputeID()
	_ = curr.Core.ComputeID()

	rep := DriftReport{
		SchemaVersion:         "delegate.fingerprint_drift.v1",
		PreviousFingerprintID: prev.Core.FingerprintID,
		CurrentFingerprintID:  curr.Core.FingerprintID,
		PreviousExtendedFPID:  prev.ExtendedFingerprintID,
		CurrentExtendedFPID:   curr.ExtendedFingerprintID,
	}

	type cmp struct{ dim, oldV, newV string }
	pairs := []cmp{
		{"agent_version", prev.Core.AgentVersion, curr.Core.AgentVersion},
		{"binary_digest", prev.Core.BinaryDigest, curr.Core.BinaryDigest},
		{"requested_model", prev.Core.RequestedModel, curr.Core.RequestedModel},
		{"resolved_model", prev.Core.ResolvedModel, curr.Core.ResolvedModel},
		{"requested_effort", prev.Core.RequestedEffort, curr.Core.RequestedEffort},
		{"effective_effort_signal", prev.Core.EffectiveEffortSignal, curr.Core.EffectiveEffortSignal},
		{"execution_mode", string(prev.Core.ExecutionMode), string(curr.Core.ExecutionMode)},
		{"cli_options_digest", prev.CLIOptionsDigest, curr.CLIOptionsDigest},
		{"permission_profile_hash", prev.Core.PermissionProfileHash, curr.Core.PermissionProfileHash},
		{"sandbox_provider", string(prev.Core.SandboxProvider), string(curr.Core.SandboxProvider)},
		{"isolation_profile_hash", prev.IsolationProfileHash, curr.IsolationProfileHash},
		{"container_image_id", prev.ContainerImageID, curr.ContainerImageID},
		{"runtime_id", string(prev.Core.RuntimeID), string(curr.Core.RuntimeID)},
		{"runtime_version", prev.RuntimeVersion, curr.RuntimeVersion},
		{"os_kernel", prev.Core.OSKernel, curr.Core.OSKernel},
		{"os_security_prereqs", prev.OSSecurityPrereqs, curr.OSSecurityPrereqs},
		{"extension_set_hash", prev.Core.ExtensionSetHash, curr.Core.ExtensionSetHash},
		{"workspace_strategy", prev.WorkspaceStrategy, curr.WorkspaceStrategy},
		{"auth_class", string(prev.Core.AuthClass), string(curr.Core.AuthClass)},
		{"provider_account_class", prev.ProviderAccountClass, curr.ProviderAccountClass},
	}

	invSet := map[string]bool{}
	for _, p := range pairs {
		if p.oldV == p.newV {
			continue
		}
		rep.HasDrift = true
		rule, ok := ruleByDim[p.dim]
		rationale := "Configuration dimension drifted."
		if ok {
			rationale = rule.Rationale
			for _, capKey := range rule.AffectedCaps {
				invSet[capKey] = true
			}
			if rule.AffectsTaskStages {
				for _, sk := range TaskStageKeys {
					invSet[sk] = true
				}
			}
		}
		rep.ChangedDimensions = append(rep.ChangedDimensions, DimensionDelta{
			Dimension: p.dim,
			Previous:  p.oldV,
			Current:   p.newV,
			Rationale: rationale,
		})
	}

	for _, m := range OperationalCapabilities {
		if invSet[m.Key] {
			rep.InvalidatedCapabilities = append(rep.InvalidatedCapabilities, m.Key)
		} else {
			rep.PreservedCapabilities = append(rep.PreservedCapabilities, m.Key)
		}
	}
	for _, sk := range TaskStageKeys {
		if invSet[sk] {
			rep.InvalidatedCapabilities = append(rep.InvalidatedCapabilities, sk)
		} else {
			rep.PreservedCapabilities = append(rep.PreservedCapabilities, sk)
		}
	}
	slices.Sort(rep.InvalidatedCapabilities)
	slices.Sort(rep.PreservedCapabilities)
	return rep
}

// ReconcileDriftAndExpiry applies TTL expiry and dimension-scoped drift invalidation
// against persisted evidence records without erasing history.
func ReconcileDriftAndExpiry(st *store.Store, prev, curr contracts.FingerprintDimensions, now time.Time) (DriftReport, error) {
	drift := DiffFingerprints(prev, curr)
	if st == nil {
		return drift, nil
	}
	records, err := st.ListEvidence(prev.Core.AgentID, prev.Core.FingerprintID, "", false)
	if err != nil {
		return drift, err
	}

	var expiredIDs []string
	for _, ev := range records {
		if ev.Freshness == contracts.FreshnessFresh && ev.ExpiresAtUTC != "" {
			if exp, err := time.Parse(time.RFC3339, ev.ExpiresAtUTC); err == nil && !now.UTC().Before(exp) {
				expiredIDs = append(expiredIDs, ev.EvidenceID)
			}
		}
	}
	if len(expiredIDs) > 0 {
		if err := st.UpdateEvidenceFreshness(expiredIDs, contracts.FreshnessExpired, []string{"ttl_expiry"}, "evidence TTL elapsed"); err != nil {
			return drift, err
		}
	}

	if drift.HasDrift {
		invMap := make(map[string]bool, len(drift.InvalidatedCapabilities))
		for _, k := range drift.InvalidatedCapabilities {
			invMap[k] = true
		}
		changedDims := make([]string, 0, len(drift.ChangedDimensions))
		for _, d := range drift.ChangedDimensions {
			changedDims = append(changedDims, d.Dimension)
		}
		var staleIDs []string
		for _, ev := range records {
			if ev.Freshness == contracts.FreshnessFresh && invMap[ev.CapabilityKey] {
				staleIDs = append(staleIDs, ev.EvidenceID)
			}
		}
		if len(staleIDs) > 0 {
			reason := fmt.Sprintf("fingerprint drift on [%s]", strings.Join(changedDims, ", "))
			if err := st.UpdateEvidenceFreshness(staleIDs, contracts.FreshnessStale, changedDims, reason); err != nil {
				return drift, err
			}
		}
	}
	return drift, nil
}

// CheckSecurityEligibility enforces strict fail-closed validation on any security-sensitive precondition.
// Expired, stale, mismatched-fingerprint, declared-only, observed-only, inferred, unknown, failed, or contradicted
// evidence ALWAYS returns false.
func CheckSecurityEligibility(ev contracts.CapabilityEvidence, currentFP contracts.FingerprintDimensions, now time.Time) (bool, string) {
	_ = currentFP.Core.ComputeID()
	if ev.FingerprintID == "" || ev.FingerprintID != currentFP.Core.FingerprintID {
		return false, "fingerprint_mismatch"
	}
	if ev.ExtendedFingerprintID != "" && currentFP.ExtendedFingerprintID != "" && ev.ExtendedFingerprintID != currentFP.ExtendedFingerprintID {
		return false, "extended_fingerprint_mismatch"
	}
	if ev.Freshness == contracts.FreshnessQuarantined {
		return false, "quarantined_safety"
	}
	if ev.Freshness == contracts.FreshnessStale {
		return false, "evidence_stale"
	}
	if ev.Freshness == contracts.FreshnessExpired {
		return false, "evidence_expired"
	}
	if ev.ExpiresAtUTC != "" {
		exp, err := time.Parse(time.RFC3339, ev.ExpiresAtUTC)
		if err != nil || !now.UTC().Before(exp) {
			return false, "evidence_ttl_elapsed"
		}
	}
	if ev.Level != contracts.LevelVerified {
		return false, "evidence_level_" + strings.ToLower(string(ev.Level)) + "_insufficient"
	}
	if ev.Failures > 0 || ev.Contradictions > 0 {
		return false, "failures_or_contradictions_present"
	}
	if ev.Supported != nil && !*ev.Supported {
		return false, "capability_not_supported"
	}
	if !ev.SecurityEligible {
		return false, "not_marked_security_eligible"
	}
	return true, "ok"
}

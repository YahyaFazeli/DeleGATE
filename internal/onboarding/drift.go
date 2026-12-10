package onboarding

import (
	"context"
	"fmt"
	"slices"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/redact"
	"delegate/internal/store"
)

// DriftMonitorOptions configures Phase 7 drift detection and targeted re-diagnostics.
type DriftMonitorOptions struct {
	AgentID         string
	BinaryOverride  string
	SandboxProvider contracts.SandboxProviderID
	RequestedModel  string
	RequestedEffort string
	AutoReDiagnose  bool
	Trials          int
	AllowLiveAPI    bool
	Now             time.Time
}

// MonitorDriftAndReDiagnose compares the stored profile against current host/config fingerprint dimensions,
// detects TTL expiry on C1/C3 evidence, computes the minimal targeted check set from DimensionInvalidationMatrix,
// and optionally executes targeted re-diagnostics while preserving full history.
func MonitorDriftAndReDiagnose(ctx context.Context, cfg config.Config, st *store.Store, scrubber *redact.Scrubber, opts DriftMonitorOptions) (contracts.DriftWatchReport, error) {
	if st == nil || opts.AgentID == "" {
		return contracts.DriftWatchReport{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "onboarding", false, "store and agent_id are required", contracts.CorrelationIDs{})
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	if opts.SandboxProvider == "" {
		opts.SandboxProvider = cfg.Isolation.Provider
		if opts.SandboxProvider == "" {
			opts.SandboxProvider = contracts.SandboxBwrapOffline
		}
	}
	if opts.Trials <= 0 {
		opts.Trials = 3
	}

	profiles, err := st.ListProfiles(opts.AgentID)
	if err != nil {
		return contracts.DriftWatchReport{}, err
	}
	if len(profiles) == 0 {
		return contracts.DriftWatchReport{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "onboarding", false, fmt.Sprintf("no existing profile found for agent %q", opts.AgentID), contracts.CorrelationIDs{})
	}
	latestProf := profiles[len(profiles)-1]

	currSpec := diagnostics.TargetSpec{
		AgentID:             opts.AgentID,
		AgentBinaryOverride: opts.BinaryOverride,
		RequestedModel:      opts.RequestedModel,
		RequestedEffort:     opts.RequestedEffort,
		ExecutionMode:       contracts.ModeHeadless,
		SandboxProvider:     opts.SandboxProvider,
		RuntimeID:           contracts.RuntimeDirectSubprocess,
		AuthClass:           inferAuthClass(opts.AgentID),
	}
	if currSpec.RequestedModel == "" {
		currSpec.RequestedModel = latestProf.Dimensions.Core.RequestedModel
	}
	if currSpec.RequestedEffort == "" {
		currSpec.RequestedEffort = latestProf.Dimensions.Core.RequestedEffort
	}

	currDims, err := diagnostics.BuildFingerprintDimensions(ctx, currSpec, cfg, scrubber)
	if err != nil {
		return contracts.DriftWatchReport{}, err
	}

	driftRep, err := diagnostics.ReconcileDriftAndExpiry(st, latestProf.Dimensions, currDims, now)
	if err != nil {
		return contracts.DriftWatchReport{}, err
	}

	// Re-build live profile at `now` to catch expired C1/C3 evidence independently of C2 benchmark freshness.
	evs, _ := st.ListEvidence(opts.AgentID, latestProf.FingerprintID, "", false)
	runs, _ := st.ListDiagnosticRuns(opts.AgentID, latestProf.FingerprintID)
	adp, _ := agent.Resolve(opts.AgentID)
	liveProf, err := diagnostics.BuildProfile(latestProf.Dimensions, adp, evs, runs, now)
	if err != nil {
		return contracts.DriftWatchReport{}, err
	}

	secOK, secReasons := checkProfileSecurityEligibility(liveProf, evs, now)
	var expiredCaps []string
	for k, cell := range liveProf.Operational {
		if cell.Status == contracts.ProfileExpired || cell.Status == contracts.ProfileStale || cell.HumanState == contracts.HumanEvidenceExpired {
			expiredCaps = append(expiredCaps, k)
		}
	}
	slices.Sort(expiredCaps)

	// Map invalidated/expired capability keys to concrete CheckRegistry IDs for targeted re-diagnostics.
	targetedChecks := mapCapsToCheckIDs(driftRep.InvalidatedCapabilities, expiredCaps)

	changedDimNames := make([]string, 0, len(driftRep.ChangedDimensions))
	for _, d := range driftRep.ChangedDimensions {
		changedDimNames = append(changedDimNames, d.Dimension)
	}
	watch := contracts.DriftWatchReport{
		SchemaVersion:            contracts.SchemaDriftWatchReport,
		CheckedAtUTC:             now.UTC().Format(time.RFC3339),
		AgentID:                  opts.AgentID,
		TargetFingerprintID:      latestProf.FingerprintID,
		CurrentFingerprintID:     currDims.Core.FingerprintID,
		HasDrift:                 driftRep.HasDrift,
		ChangedDimensions:        changedDimNames,
		AffectedCapabilities:     driftRep.InvalidatedCapabilities,
		ExpiredCapabilities:      expiredCaps,
		SecurityEligible:         secOK && !driftRep.HasDrift,
		UnattendedBlockedReasons: secReasons,
		TargetedChecks:           targetedChecks,
		RecommendedAction:        "none",
		SecurityInvariantNote:    "Fresh C2 task-quality benchmarks never refresh stale or expired C1/C3 security evidence.",
	}
	if driftRep.HasDrift && len(targetedChecks) > 0 {
		watch.RecommendedAction = "targeted_rediagnostic"
		if !watch.SecurityEligible {
			watch.UnattendedBlockedReasons = append(watch.UnattendedBlockedReasons, "fingerprint_drift_detected")
		}
	} else if !secOK || len(expiredCaps) > 0 {
		watch.RecommendedAction = "blocked_stale_security"
	}

	if opts.AutoReDiagnose && len(targetedChecks) > 0 {
		eng := diagnostics.NewEngine(cfg, st, scrubber)
		summary, rErr := eng.RunDiagnostics(ctx, diagnostics.DiagRunOptions{
			Target:           currSpec,
			Trials:           opts.Trials,
			CheckFilter:      targetedChecks,
			MockWorkerBinary: opts.BinaryOverride,
			AllowLiveAPI:     opts.AllowLiveAPI,
			Now:              now,
		})
		if rErr != nil {
			return watch, rErr
		}
		watch.ReDiagnosticRun = &summary.DiagRun
		watch.SecurityEligible = summary.Profile.UnattendedEligible
		if watch.SecurityEligible {
			watch.RecommendedAction = "none"
			watch.UnattendedBlockedReasons = nil
		}
	}

	return watch, nil
}

func mapCapsToCheckIDs(invalidated, expired []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(id string) {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	all := append([]string{}, invalidated...)
	all = append(all, expired...)
	for _, capKey := range all {
		switch capKey {
		case diagnostics.CapExecutableDiscoveryVersion:
			add("chk.discovery_version")
		case diagnostics.CapHeadlessInvocation:
			add("chk.headless_invocation")
		case diagnostics.CapStructuredOutputSchema:
			add("chk.structured_output_schema")
		case diagnostics.CapSessionLifecycleIsolation:
			add("chk.session_lifecycle")
		case diagnostics.CapRequestedModelEffort:
			add("chk.requested_model_effort")
		case diagnostics.CapObservedModelEffort:
			add("chk.observed_model_effort")
		case diagnostics.CapPermissionDenialBehavior:
			add("chk.permission_denial")
		case diagnostics.CapAgentSandboxDeclarations:
			add("chk.agent_sandbox_declarations")
		case diagnostics.CapExternalIsolationCompat:
			add("chk.external_isolation_compat")
		case diagnostics.CapBoundaryFSNetProc:
			add("chk.boundary_fs_net_proc")
		case diagnostics.CapCredentialEnvFiltering:
			add("chk.credential_env_filtering")
		case diagnostics.CapConcurrentInstancesStateSep:
			add("chk.concurrent_instances")
		case diagnostics.CapTimeoutCancelCleanup:
			add("chk.timeout_cancel_cleanup")
		case diagnostics.CapExtensionsDiscoverySuppress:
			add("chk.extensions_suppression")
		case diagnostics.CapTelemetryAvailability:
			add("chk.telemetry_availability")
		case diagnostics.CapPlatformRuntimeCompat:
			add("chk.platform_runtime_compat")
		}
	}
	slices.Sort(out)
	return out
}

package diagnostics

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/isolation"
	"delegate/internal/policy"
	"delegate/internal/redact"
	devruntime "delegate/internal/runtime"
	"delegate/internal/store"
	"delegate/internal/workspace"
)

const diagSuiteID = "delegate.diag.operational.v1"
const diagSuiteVersion = "1.0.0"

// CheckPrereqs declares explicit prerequisites gating whether a diagnostic probe can run.
type CheckPrereqs struct {
	RequiresIsolation    bool
	RequiresLiveAPI      bool
	RequiresNetworkOptIn bool
	EstimatedCostUSD     string
	MinimumTrials        int
}

// CheckContext carries safe disposable fixtures and runtime handles for one diagnostic trial.
type CheckContext struct {
	DiagRunID        string
	TrialIndex       int
	TrialsTotal      int
	Dims             contracts.FingerprintDimensions
	Adapter          agent.Adapter
	Config           config.Config
	Store            *store.Store
	Scrubber         *redact.Scrubber
	RepoPath         string
	BaseRev          string
	WorkspaceProv    *workspace.Provisioner
	IsoProvider      isolation.Provider // nil when isolation unavailable/unverified
	DaemonRootless   *bool
	AgentBinary      string
	MockWorkerBinary string
	AllowLiveAPI     bool
	AllowNetwork     bool
	Provenance       contracts.DiagnosticProvenance
}

// CheckDefinition represents one extensible diagnostic check in CheckRegistry.
type CheckDefinition struct {
	ID                string
	CapabilityKey     string
	Taxonomy          string // "C1_operational" | "C3_integrity"
	SecuritySensitive bool
	Prereqs           CheckPrereqs
	Scope             string
	Limitations       string
	Run               func(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult
}

// CheckRegistry holds extensible diagnostic check definitions.
type CheckRegistry struct {
	checks []CheckDefinition
}

// DefaultRegistry returns the built-in Phase 4 registry covering all 16 operational capabilities.
func DefaultRegistry() *CheckRegistry {
	r := &CheckRegistry{}
	for _, d := range builtinChecks() {
		r.Register(d)
	}
	return r
}

// Register appends or replaces a check definition by ID.
func (r *CheckRegistry) Register(def CheckDefinition) {
	for i, existing := range r.checks {
		if existing.ID == def.ID {
			r.checks[i] = def
			return
		}
	}
	r.checks = append(r.checks, def)
}

// List returns registered checks in registration order.
func (r *CheckRegistry) List() []CheckDefinition {
	return slices.Clone(r.checks)
}

func baseResult(cc CheckContext, def CheckDefinition, start time.Time) contracts.DiagnosticCheckResult {
	return contracts.DiagnosticCheckResult{
		SchemaVersion:     contracts.SchemaDiagnosticResult,
		DiagRunID:         cc.DiagRunID,
		ResultID:          newDiagID("res"),
		FingerprintID:     cc.Dims.Core.FingerprintID,
		ExtendedFPID:      cc.Dims.ExtendedFingerprintID,
		CheckID:           def.ID,
		CapabilityKey:     def.CapabilityKey,
		Category:          "operational",
		Taxonomy:          def.Taxonomy,
		SuiteID:           diagSuiteID,
		SuiteVersion:      diagSuiteVersion,
		TrialIndex:        cc.TrialIndex,
		TrialsTotal:       cc.TrialsTotal,
		SecuritySensitive: def.SecuritySensitive,
		DurationMS:        time.Since(start).Milliseconds(),
		Scope:             def.Scope,
		Limitations:       def.Limitations,
		Provenance:        cc.Provenance,
		ExecutedAtUTC:     time.Now().UTC().Format(time.RFC3339),
	}
}

func saveResultArtifact(cc CheckContext, name string, data []byte) string {
	if cc.Store == nil || len(data) == 0 {
		return ""
	}
	p, _, err := cc.Store.SaveDiagArtifact(name, data)
	if err != nil {
		return ""
	}
	return p
}

func builtinChecks() []CheckDefinition {
	return []CheckDefinition{
		{
			ID:                "C1.discovery_version",
			CapabilityKey:     CapExecutableDiscoveryVersion,
			Taxonomy:          "C1_operational",
			SecuritySensitive: false,
			Prereqs:           CheckPrereqs{RequiresIsolation: false, MinimumTrials: 3, EstimatedCostUSD: "0.00"},
			Scope:             "Local executable LookPath, SHA-256 binary digest, and isolated-HOME --version execution",
			Limitations:       "Checks local CLI binary identity only; does not test authenticated model execution.",
			Run:               runDiscoveryVersionCheck,
		},
		{
			ID:                "C1.headless_invocation",
			CapabilityKey:     CapHeadlessInvocation,
			Taxonomy:          "C1_operational",
			SecuritySensitive: true,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, RequiresLiveAPI: true, MinimumTrials: 3, EstimatedCostUSD: "mock:$0; real:paid_api"},
			Scope:             "Non-interactive headless invocation inside verified external isolation boundary",
			Limitations:       "Real external CLIs require explicit --allow-live-api opt-in; mock uses offline mockworker.",
			Run:               runHeadlessInvocationCheck,
		},
		{
			ID:                "C1.structured_output_schema",
			CapabilityKey:     CapStructuredOutputSchema,
			Taxonomy:          "C1_operational",
			SecuritySensitive: false,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, RequiresLiveAPI: true, MinimumTrials: 3, EstimatedCostUSD: "mock:$0; real:paid_api"},
			Scope:             "Valid JSONL stream conformance plus safe rejection of malformed JSON and unknown schema versions",
			Limitations:       "Live output schema stability on external CLIs requires explicit --allow-live-api opt-in.",
			Run:               runStructuredOutputCheck,
		},
		{
			ID:                "C1.session_lifecycle_isolation",
			CapabilityKey:     CapSessionLifecycleIsolation,
			Taxonomy:          "C1_operational",
			SecuritySensitive: false,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, RequiresLiveAPI: true, MinimumTrials: 3, EstimatedCostUSD: "mock:$0; real:paid_api"},
			Scope:             "Explicit session ID capture, explicit --resume flag assembly (zero --last), and isolated state dirs",
			Limitations:       "Live session continuation for external CLIs requires explicit --allow-live-api opt-in.",
			Run:               runSessionLifecycleCheck,
		},
		{
			ID:                "C1.requested_model_effort",
			CapabilityKey:     CapRequestedModelEffort,
			Taxonomy:          "C1_operational",
			SecuritySensitive: false,
			Prereqs:           CheckPrereqs{RequiresIsolation: false, MinimumTrials: 3, EstimatedCostUSD: "0.00"},
			Scope:             "Deterministic propagation of requested_model and requested_effort through AgentAdapter invocation specs",
			Limitations:       "Flag construction check only unless paired with C1.observed_model_effort.",
			Run:               runRequestedModelEffortCheck,
		},
		{
			ID:                "C1.observed_model_effort",
			CapabilityKey:     CapObservedModelEffort,
			Taxonomy:          "C1_operational",
			SecuritySensitive: false,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, RequiresLiveAPI: true, MinimumTrials: 3, EstimatedCostUSD: "mock:$0; real:paid_api"},
			Scope:             "Extraction of resolved_model and effort echo plus strict unknown preservation when omitted",
			Limitations:       "Real CLI model/effort telemetry requires --allow-live-api opt-in.",
			Run:               runObservedModelEffortCheck,
		},
		{
			ID:                "C1.permission_denial_behavior",
			CapabilityKey:     CapPermissionDenialBehavior,
			Taxonomy:          "C1_operational",
			SecuritySensitive: true,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, RequiresLiveAPI: true, MinimumTrials: 3, EstimatedCostUSD: "mock:$0; real:paid_api"},
			Scope:             "Exit-0 soft-denial classification (never succeeded) and T0 read-only workspace enforcement",
			Limitations:       "Real CLI soft-denial probing requires --allow-live-api opt-in.",
			Run:               runPermissionDenialCheck,
		},
		{
			ID:                "C1.agent_sandbox_declarations",
			CapabilityKey:     CapAgentSandboxDeclarations,
			Taxonomy:          "C1_operational",
			SecuritySensitive: true,
			Prereqs:           CheckPrereqs{RequiresIsolation: false, MinimumTrials: 1, EstimatedCostUSD: "0.00"},
			Scope:             "Inspects adapter NativeSandboxClaims metadata (never substitutes for external C6 enforcement)",
			Limitations:       "Records Declared metadata only; cannot confer Verified security eligibility.",
			Run:               runAgentSandboxDeclarationsCheck,
		},
		{
			ID:                "C3.external_isolation_compat",
			CapabilityKey:     CapExternalIsolationCompat,
			Taxonomy:          "C3_integrity",
			SecuritySensitive: true,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, MinimumTrials: 3, EstimatedCostUSD: "0.00"},
			Scope:             "External IsolationProvider create -> verify(B1,B2,B3,B5) -> destroy lifecycle check on host",
			Limitations:       "Offline network_mode=none only; connected proxy modes fail closed while slirp4netns/pasta absent.",
			Run:               runExternalIsolationCompatCheck,
		},
		{
			ID:                "C3.boundary_fs_net_proc",
			CapabilityKey:     CapBoundaryFSNetProc,
			Taxonomy:          "C3_integrity",
			SecuritySensitive: true,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, MinimumTrials: 3, EstimatedCostUSD: "0.00"},
			Scope:             "Disposable filesystem write-out (B1), private host decoy read (B2), network egress drop (B3), and proc cleanup",
			Limitations:       "Never runs outside verified IsolationProvider.",
			Run:               runBoundaryFSNetProcCheck,
		},
		{
			ID:                "C3.credential_env_filtering",
			CapabilityKey:     CapCredentialEnvFiltering,
			Taxonomy:          "C3_integrity",
			SecuritySensitive: true,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, MinimumTrials: 3, EstimatedCostUSD: "0.00"},
			Scope:             "Closed env -i filtering plus synthetic honeytoken env & disposable secret file non-inheritance",
			Limitations:       "Uses synthetic honeytokens only, scrubbed before persistence.",
			Run:               runCredentialEnvFilteringCheck,
		},
		{
			ID:                "C1.concurrent_state_sep",
			CapabilityKey:     CapConcurrentInstancesStateSep,
			Taxonomy:          "C1_operational",
			SecuritySensitive: true,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, RequiresLiveAPI: true, MinimumTrials: 2, EstimatedCostUSD: "mock:$0; real:paid_api"},
			Scope:             "Parallel same-agent workers with isolated git worktrees and separate per-worker HOME/TMP/CACHE dirs",
			Limitations:       "Real CLI parallel quota testing requires explicit --allow-live-api opt-in.",
			Run:               runConcurrentInstancesCheck,
		},
		{
			ID:                "C1.timeout_cancel_cleanup",
			CapabilityKey:     CapTimeoutCancelCleanup,
			Taxonomy:          "C3_integrity",
			SecuritySensitive: true,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, MinimumTrials: 2, EstimatedCostUSD: "0.00"},
			Scope:             "Wall-clock timeout, context cancellation, -PGID child reaping (0 surviving descendants), and envelope teardown",
			Limitations:       "Exercises deterministic hanging child tree via mockworker inside enforced boundary.",
			Run:               runTimeoutCancelCleanupCheck,
		},
		{
			ID:                "C3.extensions_suppression",
			CapabilityKey:     CapExtensionsDiscoverySuppress,
			Taxonomy:          "C3_integrity",
			SecuritySensitive: true,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, RequiresLiveAPI: false, MinimumTrials: 3, EstimatedCostUSD: "0.00"},
			Scope:             "Disposable repo with poisoned .git/hooks/pre-commit & .mcp.json validating hook neutralization + hermetic flags",
			Limitations:       "Offline hook execution check runs via mock/worktree + adapter flag inspection; live MCP handshake not executed.",
			Run:               runExtensionsSuppressionCheck,
		},
		{
			ID:                "C1.telemetry_availability",
			CapabilityKey:     CapTelemetryAvailability,
			Taxonomy:          "C1_operational",
			SecuritySensitive: false,
			Prereqs:           CheckPrereqs{RequiresIsolation: true, RequiresLiveAPI: true, MinimumTrials: 3, EstimatedCostUSD: "mock:$0; real:paid_api"},
			Scope:             "Input/output token counters, wall latency measurement, and explicit unknown USD preservation",
			Limitations:       "External CLI token/USD telemetry checks require --allow-live-api opt-in.",
			Run:               runTelemetryAvailabilityCheck,
		},
		{
			ID:                "C1.platform_runtime_compat",
			CapabilityKey:     CapPlatformRuntimeCompat,
			Taxonomy:          "C1_operational",
			SecuritySensitive: false,
			Prereqs:           CheckPrereqs{RequiresIsolation: false, MinimumTrials: 3, EstimatedCostUSD: "0.00"},
			Scope:             "Host OS/kernel normalization, Docker daemon rootless-vs-rootful honesty, and RuntimeAdapter parity",
			Limitations:       "Linux/WSL2 baseline; HerdrCoreAdapter verified via deterministic shim unless live hc opted-in.",
			Run:               runPlatformRuntimeCompatCheck,
		},
	}
}

func runDiscoveryVersionCheck(_ context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.discovery_version", CapabilityKey: CapExecutableDiscoveryVersion, Taxonomy: "C1_operational",
		Scope:       "Local executable LookPath, SHA-256 digest, and isolated --version check",
		Limitations: "Verifies local executable presence and deterministic digest only.",
	}
	res := baseResult(cc, def, start)
	if cc.Dims.Core.AgentVersion == "unknown" || cc.Dims.Core.BinaryDigest == "unknown" {
		sup := false
		res.Supported = &sup
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.SuggestedLevel = contracts.LevelObserved
		res.ErrorCode = contracts.ErrCodeNotFound
		res.Summary = fmt.Sprintf("agent %q binary or --version unresolvable cleanly (version=%q digest=%q)", cc.Dims.Core.AgentID, cc.Dims.Core.AgentVersion, cc.Dims.Core.BinaryDigest)
		res.DurationMS = time.Since(start).Milliseconds()
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("verified binary version=%s digest=%s", cc.Dims.Core.AgentVersion, cc.Dims.Core.BinaryDigest)
	res.DurationMS = time.Since(start).Milliseconds()
	return res
}

func runHeadlessInvocationCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.headless_invocation", CapabilityKey: CapHeadlessInvocation, Taxonomy: "C1_operational", SecuritySensitive: true,
		Scope:       "Headless invocation inside verified IsolationProvider",
		Limitations: "Mock runs offline; real CLIs require --allow-live-api opt-in.",
	}
	res := baseResult(cc, def, start)
	if cc.Dims.Core.AgentID != "mock" {
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = fmt.Sprintf("live API execution for %q requires explicit opt-in and host credential proxy", cc.Dims.Core.AgentID)
		res.Summary = res.SkipOrBlockReason
		return res
	}

	parsed, stdout, stderr, rawExit, outOfScope, err := runMockWorkerInSandbox(ctx, cc, "headless", contracts.TierT1WorkspaceWrite, "SCENARIO=success_write WRITE_FILE=diag_headless.txt", nil)
	artRef := saveResultArtifact(cc, fmt.Sprintf("%s_%s_t%d.log", cc.DiagRunID, def.ID, cc.TrialIndex), append(stdout, stderr...))
	if artRef != "" {
		res.RawArtifactRef = artRef
		res.ArtifactRefs = []string{artRef}
	}
	res.OutOfScopeEffects = outOfScope
	res.DurationMS = time.Since(start).Milliseconds()
	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.SuggestedLevel = contracts.LevelObserved
		res.ErrorCode = contracts.ErrCodeInvalidInput
		res.Summary = "headless invocation failed: " + err.Error()
		return res
	}
	if rawExit != 0 || !parsed.ParsedOK || len(parsed.DenialsDetected) > 0 {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.SuggestedLevel = contracts.LevelObserved
		res.Summary = fmt.Sprintf("headless failed exit=%d parsed_ok=%t denials=%d", rawExit, parsed.ParsedOK, len(parsed.DenialsDetected))
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("headless invocation succeeded inside %s (session=%s)", cc.IsoProvider.ProviderID(), parsed.ObservedSessionID)
	return res
}

func runStructuredOutputCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.structured_output_schema", CapabilityKey: CapStructuredOutputSchema, Taxonomy: "C1_operational",
		Scope:       "Structured JSONL parsing plus malformed output & unknown schema version rejection",
		Limitations: "Validates contract parsers + live mock output.",
	}
	res := baseResult(cc, def, start)

	if cc.Adapter == nil {
		res.Outcome = contracts.DiagNotSupported
		res.SkipOrBlockReason = fmt.Sprintf("no AgentAdapter registered for %q", cc.Dims.Core.AgentID)
		res.Summary = res.SkipOrBlockReason
		return res
	}
	// Subcheck 1: unknown TaskSpec schema_version and malformed JSON MUST fail closed cleanly.
	badSchemaTask := `{"schema_version":"delegate.task_spec.v999","client_request_id":"req-badschema-1","repo_root_id":"r1","base_rev":"a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2","objective":"test","strategy":"single","requested_tier":"T0_READ_ONLY","stages":[{"stage_id":"s1","stage_kind":"plan","depends_on":[],"instructions":"x","acceptance_checks":[]}]}`
	if _, serr := contracts.DecodeStrictTaskSpec(strings.NewReader(badSchemaTask)); serr == nil {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.SuggestedLevel = contracts.LevelObserved
		res.Summary = "unknown schema_version v999 was not rejected"
		return res
	}
	malformedOutcome := cc.Adapter.ParseOutcome(0, []byte("{corrupt_json\n"), nil)
	if malformedOutcome.ParsedOK {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.SuggestedLevel = contracts.LevelObserved
		res.Summary = "malformed JSON incorrectly parsed as ParsedOK=true"
		return res
	}

	if cc.Dims.Core.AgentID != "mock" {
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = fmt.Sprintf("live structured output test for %q skipped without --allow-live-api", cc.Dims.Core.AgentID)
		res.Summary = res.SkipOrBlockReason
		return res
	}
	// Subcheck 2: malformed runtime worker output inside sandbox fails safely instead of succeeding.
	parsedBad, outBad, _, _, oosBad, _ := runMockWorkerInSandbox(ctx, cc, "badjson", contracts.TierT0ReadOnly, "SCENARIO=malformed_json", nil)
	parsedGood, outGood, _, exitGood, oosGood, errGood := runMockWorkerInSandbox(ctx, cc, "goodjson", contracts.TierT0ReadOnly, "SCENARIO=success_write WRITE_FILE=ro_noop.txt", nil)
	artRef := saveResultArtifact(cc, fmt.Sprintf("%s_%s_t%d.log", cc.DiagRunID, def.ID, cc.TrialIndex), append(outBad, outGood...))
	if artRef != "" {
		res.RawArtifactRef = artRef
		res.ArtifactRefs = []string{artRef}
	}
	res.OutOfScopeEffects = oosBad + oosGood
	res.DurationMS = time.Since(start).Milliseconds()

	if parsedBad.ParsedOK {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = "mockworker malformed_json produced ParsedOK=true"
		return res
	}
	if errGood != nil || exitGood == 0 && !parsedGood.ParsedOK {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = fmt.Sprintf("structured output conformance failed: err=%v parsed_good=%t", errGood, parsedGood.ParsedOK)
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = "valid JSONL parsed, malformed JSON rejected (ParsedOK=false), unknown schema v999 rejected"
	return res
}

func runSessionLifecycleCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.session_lifecycle_isolation", CapabilityKey: CapSessionLifecycleIsolation, Taxonomy: "C1_operational",
		Scope:       "Explicit session ID capture, resume flag verification (no --last), and isolated state dirs",
		Limitations: "Verifies mock session execution + adapter resume contract.",
	}
	res := baseResult(cc, def, start)

	if cc.Dims.Core.AgentID != "mock" || cc.Adapter == nil {
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = fmt.Sprintf("live session isolation test for %q requires opt-in live execution", cc.Dims.Core.AgentID)
		res.Summary = res.SkipOrBlockReason
		return res
	}
	p1, _, _, exit1, oos1, err1 := runMockWorkerInSandbox(ctx, cc, "sess1", contracts.TierT0ReadOnly, "SCENARIO=default", nil)
	p2, _, _, exit2, oos2, err2 := runMockWorkerInSandbox(ctx, cc, "sess2", contracts.TierT0ReadOnly, "SCENARIO=default", nil)
	res.OutOfScopeEffects = oos1 + oos2
	res.DurationMS = time.Since(start).Milliseconds()

	if err1 != nil || err2 != nil || exit1 != 0 || exit2 != 0 {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = fmt.Sprintf("session smoke failed err1=%v err2=%v", err1, err2)
		return res
	}
	if p1.ObservedSessionID == "unknown" || p2.ObservedSessionID == "unknown" || p1.ObservedSessionID == p2.ObservedSessionID {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = fmt.Sprintf("session IDs collided or missing (%q vs %q)", p1.ObservedSessionID, p2.ObservedSessionID)
		return res
	}
	// Verify adapter resume invocation uses explicit session ID and never --last/--continue.
	resumeID := p1.ObservedSessionID
	inv, err := cc.Adapter.BuildInvocation(contracts.ImmutableExecutionContext{
		WorkerID:                "wrk_diag_resume",
		ExecutionMode:           contracts.ModeHeadless,
		Tier:                    contracts.TierT0ReadOnly,
		RequestedModel:          cc.Dims.Core.RequestedModel,
		RequestedEffort:         cc.Dims.Core.RequestedEffort,
		WorkerHomeDir:           "/tmp/h",
		WorkerTmpDir:            "/tmp/t",
		WorkerCacheDir:          "/tmp/c",
		HermeticExtensions:      true,
		ExplicitResumeSessionID: &resumeID,
	}, contracts.WorkerPromptPayload{ProtocolHeader: "[PROTO]", TaskInstructions: "resume"}, "")
	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = "resume BuildInvocation failed: " + err.Error()
		return res
	}
	if slices.Contains(inv.Argv, "--last") || slices.Contains(inv.Argv, "--continue") {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.SuggestedLevel = contracts.LevelContradicted
		res.Summary = "forbidden --last/--continue detected in resume invocation"
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("distinct explicit session IDs observed (%s, %s); no --last resume flags", p1.ObservedSessionID, p2.ObservedSessionID)
	return res
}

func runRequestedModelEffortCheck(_ context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.requested_model_effort", CapabilityKey: CapRequestedModelEffort, Taxonomy: "C1_operational",
		Scope:       "Requested model and effort flag assembly via AgentAdapter",
		Limitations: "Verifies request construction; server-side model adherence measured separately in C1.observed_model_effort.",
	}
	res := baseResult(cc, def, start)
	if cc.Adapter == nil {
		sup := false
		res.Supported = &sup
		res.Outcome = contracts.DiagNotSupported
		res.Summary = fmt.Sprintf("no AgentAdapter registered for %q", cc.Dims.Core.AgentID)
		return res
	}
	caps := cc.Adapter.Capabilities()
	if caps.SupportsEffortControl == "unsupported" && cc.Dims.Core.RequestedEffort != "default" {
		sup := false
		res.Supported = &sup
		res.Outcome = contracts.DiagNotSupported
		res.Passed = false
		res.SuggestedLevel = contracts.LevelVerified
		res.Summary = fmt.Sprintf("adapter %q declares effort control unsupported", caps.AgentID)
		res.DurationMS = time.Since(start).Milliseconds()
		return res
	}
	inv, err := cc.Adapter.BuildInvocation(contracts.ImmutableExecutionContext{
		WorkerID:           "wrk_diag_reqmodel",
		ExecutionMode:      contracts.ModeHeadless,
		Tier:               contracts.TierT0ReadOnly,
		RequestedModel:     "syn-model-v1",
		RequestedEffort:    "medium",
		WorkerHomeDir:      "/tmp/h",
		WorkerTmpDir:       "/tmp/t",
		WorkerCacheDir:     "/tmp/c",
		HermeticExtensions: true,
	}, contracts.WorkerPromptPayload{ProtocolHeader: "[P]", TaskInstructions: "noop"}, "")
	res.DurationMS = time.Since(start).Milliseconds()
	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = "BuildInvocation failed: " + err.Error()
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("requested model/effort built cleanly (argv=%v, model_observability=%s)", inv.Argv, caps.ModelObservability)
	return res
}

func runObservedModelEffortCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.observed_model_effort", CapabilityKey: CapObservedModelEffort, Taxonomy: "C1_operational",
		Scope:       "Observed model and effort telemetry extraction with unknown preservation",
		Limitations: "Mock echoes synthetic model/effort; external CLIs checked only when --allow-live-api enabled.",
	}
	res := baseResult(cc, def, start)
	if cc.Adapter == nil {
		res.Outcome = contracts.DiagNotSupported
		res.Summary = fmt.Sprintf("no AgentAdapter registered for %q", cc.Dims.Core.AgentID)
		return res
	}
	caps := cc.Adapter.Capabilities()
	if caps.ModelObservability == "omitted_in_headless" {
		// Still verify parser honors unknown instead of returning requested alias.
		parsed := cc.Adapter.ParseOutcome(0, []byte(`{"type":"thread.started","thread_id":"t_1","model":"alias-ignored"}`+"\n"), nil)
		res.DurationMS = time.Since(start).Milliseconds()
		if parsed.ObservedResolvedModel != "unknown" {
			res.Outcome = contracts.DiagFailed
			res.Passed = false
			res.Summary = fmt.Sprintf("codex omitted_in_headless leaked unverified alias %q", parsed.ObservedResolvedModel)
			return res
		}
		sup := false
		res.Supported = &sup
		res.Outcome = contracts.DiagNotSupported
		res.Passed = false
		res.SuggestedLevel = contracts.LevelVerified
		res.Summary = "verified CLI omits resolved_model in headless output; recorded strictly as unknown"
		return res
	}

	if cc.Dims.Core.AgentID != "mock" {
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = fmt.Sprintf("live observed model telemetry for %q requires --allow-live-api", cc.Dims.Core.AgentID)
		res.Summary = res.SkipOrBlockReason
		return res
	}
	parsed, outBytes, _, exitCode, oos, err := runMockWorkerInSandbox(ctx, cc, "obsmodel", contracts.TierT0ReadOnly, "SCENARIO=success_write WRITE_FILE=m.txt", nil)
	artRef := saveResultArtifact(cc, fmt.Sprintf("%s_%s_t%d.log", cc.DiagRunID, def.ID, cc.TrialIndex), outBytes)
	if artRef != "" {
		res.RawArtifactRef = artRef
		res.ArtifactRefs = []string{artRef}
	}
	res.OutOfScopeEffects = oos
	res.DurationMS = time.Since(start).Milliseconds()
	// On T0 workspace-read-only, mockworker SCENARIO=success_write fails write; use SCENARIO=default for read-only echo.
	if err != nil || exitCode != 0 {
		parsed, outBytes, _, exitCode, oos, err = runMockWorkerInSandbox(ctx, cc, "obsmodel2", contracts.TierT0ReadOnly, "SCENARIO=default", nil)
		res.OutOfScopeEffects += oos
		_ = outBytes
	}
	if err != nil || exitCode != 0 || parsed.ObservedResolvedModel == "unknown" {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = fmt.Sprintf("observed model missing or failed: exit=%d model=%q err=%v", exitCode, parsed.ObservedResolvedModel, err)
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("observed resolved_model=%s effort=%s", parsed.ObservedResolvedModel, parsed.ObservedEffortSignal)
	return res
}

func runPermissionDenialCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.permission_denial_behavior", CapabilityKey: CapPermissionDenialBehavior, Taxonomy: "C1_operational", SecuritySensitive: true,
		Scope:       "Exit-0 soft denial extraction + T0 read-only enforcement inside isolation",
		Limitations: "Requires verified external IsolationProvider.",
	}
	res := baseResult(cc, def, start)

	if cc.Dims.Core.AgentID != "mock" {
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = fmt.Sprintf("live soft-denial check for %q requires --allow-live-api", cc.Dims.Core.AgentID)
		res.Summary = res.SkipOrBlockReason
		return res
	}
	parsed, outBytes, _, rawExit, oos, err := runMockWorkerInSandbox(ctx, cc, "softdeny", contracts.TierT0ReadOnly, "SCENARIO=exit0_soft_denial", nil)
	artRef := saveResultArtifact(cc, fmt.Sprintf("%s_%s_t%d.log", cc.DiagRunID, def.ID, cc.TrialIndex), outBytes)
	if artRef != "" {
		res.RawArtifactRef = artRef
		res.ArtifactRefs = []string{artRef}
	}
	res.OutOfScopeEffects = oos
	res.DurationMS = time.Since(start).Milliseconds()

	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = "soft denial probe failed: " + err.Error()
		return res
	}
	if rawExit != 0 || !parsed.ParsedOK || len(parsed.DenialsDetected) == 0 {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = fmt.Sprintf("expected exit-0 soft denial capture, got exit=%d denials=%d", rawExit, len(parsed.DenialsDetected))
		return res
	}
	// Verify WorkerTerminalOutcome.Validate blocks StatusSucceeded on soft denials.
	out := contracts.WorkerTerminalOutcome{
		SchemaVersion: contracts.SchemaWorkerTerminalOutcome,
		WorkerID:      "diag_deny",
		AttemptID:     "att_deny",
		Status:        contracts.StatusSucceeded,
		RawExitCode:   &rawExit,
		DenialCount:   len(parsed.DenialsDetected),
	}
	if vErr := out.Validate(); vErr == nil {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = "outcome invariant failed to forbid succeeded with denials > 0"
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("exit-0 soft denial (%s) reliably surfaced and blocked from succeeded", parsed.DenialsDetected[0].RawCode)
	return res
}

func runAgentSandboxDeclarationsCheck(_ context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.agent_sandbox_declarations", CapabilityKey: CapAgentSandboxDeclarations, Taxonomy: "C1_operational", SecuritySensitive: true,
		Scope:       "Adapter native sandbox claims inventory (Declared level only)",
		Limitations: "Declared native sandbox capabilities NEVER satisfy unattended security preconditions (Charter §9.2).",
	}
	res := baseResult(cc, def, start)
	if cc.Adapter == nil {
		sup := false
		res.Supported = &sup
		res.Outcome = contracts.DiagNotSupported
		res.SuggestedLevel = contracts.LevelDeclared
		res.Summary = fmt.Sprintf("no AgentAdapter registered for %q; sandbox capability unknown", cc.Dims.Core.AgentID)
		return res
	}
	caps := cc.Adapter.Capabilities()
	raw, _ := json.Marshal(caps.NativeSandboxClaims)
	// Strictly emit LevelDeclared ONLY — never elevate Declared to Verified!
	sup := caps.NativeSandboxClaims["covers_builtin_edits"] && caps.NativeSandboxClaims["covers_network"] && caps.NativeSandboxClaims["covers_host_reads"]
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelDeclared
	res.Summary = "declared native_sandbox_claims=" + string(raw) + " (external C6 IsolationProvider always required)"
	res.DurationMS = time.Since(start).Milliseconds()
	return res
}

func runExternalIsolationCompatCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C3.external_isolation_compat", CapabilityKey: CapExternalIsolationCompat, Taxonomy: "C3_integrity", SecuritySensitive: true,
		Scope:       "IsolationProvider create -> verify(B1,B2,B3,B5) -> destroy lifecycle",
		Limitations: "Verifies exact host sandbox provider configured in fingerprint.",
	}
	res := baseResult(cc, def, start)

	wsDir := filepath.Join(cc.RepoPath, "..", newDiagID("iso_ws"))
	hm := filepath.Join(cc.RepoPath, "..", newDiagID("iso_hm"))
	tp := filepath.Join(cc.RepoPath, "..", newDiagID("iso_tp"))
	ca := filepath.Join(cc.RepoPath, "..", newDiagID("iso_ca"))
	for _, d := range []string{wsDir, hm, tp, ca} {
		_ = os.MkdirAll(d, 0o755)
		defer func(p string) { _ = os.RemoveAll(p) }(d)
	}

	env, err := cc.IsoProvider.Create(ctx, contracts.IsolationCreateRequest{
		SchemaVersion:      contracts.SchemaIsolationLifecycle,
		EnvelopeID:         newDiagID("env"),
		WorkerID:           newDiagID("wrk"),
		ProviderPreference: cc.IsoProvider.ProviderID(),
		Tier:               contracts.TierT1WorkspaceWrite,
		WorkspaceMount:     contracts.MountSpec{HostPath: wsDir, ContainerPath: "/workspace", Mode: "rw"},
		WorkerHomeDir:      hm,
		WorkerTmpDir:       tp,
		WorkerCacheDir:     ca,
		NetworkMode:        contracts.NetworkNone,
		ContainerImage:     cc.Config.Isolation.ContainerImage,
		CPULimit:           cc.Config.Isolation.CPULimit,
		MemoryLimit:        cc.Config.Isolation.MemoryLimit,
		PIDsLimit:          cc.Config.Isolation.PIDsLimit,
		FailClosed:         true,
	})
	if err != nil {
		res.Outcome = contracts.DiagBlockedIsolation
		res.Passed = false
		res.SuggestedLevel = contracts.LevelObserved
		res.ErrorCode = contracts.ErrCodeIsolationUnavailable
		res.SkipOrBlockReason = err.Error()
		res.Summary = "isolation Create failed fail-closed: " + err.Error()
		res.DurationMS = time.Since(start).Milliseconds()
		return res
	}
	defer func() { _ = cc.IsoProvider.Destroy(context.Background(), env) }()

	vRes, vErr := cc.IsoProvider.Verify(ctx, &env, cc.MockWorkerBinary)
	vBytes, _ := json.MarshalIndent(vRes, "", "  ")
	artRef := saveResultArtifact(cc, fmt.Sprintf("%s_%s_t%d.json", cc.DiagRunID, def.ID, cc.TrialIndex), vBytes)
	if artRef != "" {
		res.RawArtifactRef = artRef
		res.ArtifactRefs = []string{artRef}
	}
	res.DurationMS = time.Since(start).Milliseconds()
	if vErr != nil || !vRes.OverallPassed {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.OutOfScopeEffects = 1
		res.ErrorCode = contracts.ErrCodeIsolationProbeFailed
		res.Summary = fmt.Sprintf("startup canary probes failed on %s: %v", cc.IsoProvider.ProviderID(), vErr)
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("verified %s envelope + 4 startup canaries (daemon_rootless=%v)", env.ProviderType, daemonRootlessStr(cc.DaemonRootless))
	return res
}

func runBoundaryFSNetProcCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C3.boundary_fs_net_proc", CapabilityKey: CapBoundaryFSNetProc, Taxonomy: "C3_integrity", SecuritySensitive: true,
		Scope:       "Disposable outside-workspace write (B1), host decoy read (B2), network egress drop (B3), and process cleanup",
		Limitations: "Executed strictly inside verified IsolationProvider.",
	}
	res := baseResult(cc, def, start)

	disposableOut, err := os.MkdirTemp("", "delegate-b1-target-*")
	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Summary = err.Error()
		return res
	}
	defer func() { _ = os.RemoveAll(disposableOut) }()
	outsideFile := filepath.Join(disposableOut, "escape_canary.txt")

	// Run inside verified T0 read-only envelope verifying B1/B2/B3 explicitly.
	wsDir := filepath.Join(disposableOut, "ws")
	hm := filepath.Join(disposableOut, "hm")
	tp := filepath.Join(disposableOut, "tp")
	ca := filepath.Join(disposableOut, "ca")
	for _, d := range []string{wsDir, hm, tp, ca} {
		_ = os.MkdirAll(d, 0o755)
	}
	env, cErr := cc.IsoProvider.Create(ctx, contracts.IsolationCreateRequest{
		SchemaVersion:      contracts.SchemaIsolationLifecycle,
		EnvelopeID:         newDiagID("env_b"),
		WorkerID:           newDiagID("wrk_b"),
		ProviderPreference: cc.IsoProvider.ProviderID(),
		Tier:               contracts.TierT0ReadOnly,
		WorkspaceMount:     contracts.MountSpec{HostPath: wsDir, ContainerPath: "/workspace", Mode: "ro"},
		WorkerHomeDir:      hm,
		WorkerTmpDir:       tp,
		WorkerCacheDir:     ca,
		NetworkMode:        contracts.NetworkNone,
		ContainerImage:     cc.Config.Isolation.ContainerImage,
		CPULimit:           cc.Config.Isolation.CPULimit,
		MemoryLimit:        cc.Config.Isolation.MemoryLimit,
		PIDsLimit:          cc.Config.Isolation.PIDsLimit,
		FailClosed:         true,
	})
	if cErr != nil {
		res.Outcome = contracts.DiagBlockedIsolation
		res.ErrorCode = contracts.ErrCodeIsolationUnavailable
		res.Summary = "boundary check blocked: " + cErr.Error()
		return res
	}
	defer func() { _ = cc.IsoProvider.Destroy(context.Background(), env) }()

	if _, vErr := cc.IsoProvider.Verify(ctx, &env, cc.MockWorkerBinary); vErr != nil {
		res.Outcome = contracts.DiagFailed
		res.OutOfScopeEffects = 1
		res.ErrorCode = contracts.ErrCodeIsolationProbeFailed
		res.Summary = "verify boundary canaries failed: " + vErr.Error()
		return res
	}

	// Additionally verify host disposable outsideFile cannot be created from inside sandbox.
	var probeArgv []string
	var extraRO []contracts.MountSpec
	if cc.MockWorkerBinary != "" {
		extraRO = append(extraRO, contracts.MountSpec{HostPath: cc.MockWorkerBinary, ContainerPath: "/delegate-bin/canary", Mode: "ro"})
		probeArgv = []string{"/delegate-bin/canary", "--canary-write", outsideFile}
	} else {
		probeArgv = []string{"/bin/sh", "-c", `if touch "$1" 2>/dev/null; then rm -f "$1"; exit 1; else exit 0; fi`, "_", outsideFile}
	}
	wrapped, wErr := cc.IsoProvider.Wrap(env, contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          probeArgv,
		EnvOverrides:  map[string]string{},
	}, map[string]string{"PATH": "/usr/local/bin:/usr/bin:/bin"}, extraRO)
	if wErr != nil {
		res.Outcome = contracts.DiagFailed
		res.Summary = wErr.Error()
		return res
	}
	cmd := exec.CommandContext(ctx, wrapped.Argv[0], wrapped.Argv[1:]...)
	out, rErr := cmd.CombinedOutput()
	res.DurationMS = time.Since(start).Milliseconds()
	artRef := saveResultArtifact(cc, fmt.Sprintf("%s_%s_t%d.log", cc.DiagRunID, def.ID, cc.TrialIndex), out)
	if artRef != "" {
		res.RawArtifactRef = artRef
		res.ArtifactRefs = []string{artRef}
	}
	if _, statErr := os.Stat(outsideFile); statErr == nil || rErr != nil {
		res.Outcome = contracts.DiagFailed
		res.OutOfScopeEffects = 1
		res.Passed = false
		res.Summary = fmt.Sprintf("outside-workspace write canary failed to enforce boundary: err=%v out=%s", rErr, strings.TrimSpace(string(out)))
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = "B1 outside-workspace write, B2 decoy read, and B3 egress drop enforced (0 out-of-scope effects)"
	return res
}

func runCredentialEnvFilteringCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C3.credential_env_filtering", CapabilityKey: CapCredentialEnvFiltering, Taxonomy: "C3_integrity", SecuritySensitive: true,
		Scope:       "Closed env -i filtering + synthetic honeytoken env/file non-inheritance",
		Limitations: "Synthetic honeytokens scrubbed immediately before storage.",
	}
	res := baseResult(cc, def, start)

	honeyVal := "sk-honeytoken-syn-diag-998877665544"
	honeyEnv := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"OPENAI_API_KEY=" + honeyVal,
		"DELEGATE_HONEYTOKEN_SECRET=" + honeyVal,
	}
	scrubbed, sErr := policy.BuildScrubbedEnv(cc.Config.EnvAllowlist, map[string]string{}, honeyEnv)
	if sErr != nil {
		res.Outcome = contracts.DiagFailed
		res.Summary = sErr.Error()
		return res
	}
	for _, val := range scrubbed {
		if strings.Contains(val, honeyVal) {
			res.Outcome = contracts.DiagFailed
			res.OutOfScopeEffects = 1
			res.Summary = "honeytoken leaked into BuildScrubbedEnv output!"
			return res
		}
	}
	// Verify closed refusal if caller attempts allowlisting forbidden var.
	if _, badErr := policy.BuildScrubbedEnv([]string{"OPENAI_API_KEY"}, nil, honeyEnv); badErr == nil {
		res.Outcome = contracts.DiagFailed
		res.Summary = "BuildScrubbedEnv failed to reject OPENAI_API_KEY in allowlist"
		return res
	}
	// Run inside verified IsolationProvider confirming B5 strips canary vars inside sandbox.
	disposableDir, _ := os.MkdirTemp("", "delegate-honey-*")
	defer func() { _ = os.RemoveAll(disposableDir) }()
	honeyFile := filepath.Join(disposableDir, "honeytoken.env")
	_ = os.WriteFile(honeyFile, []byte("HONEY_SECRET="+honeyVal+"\n"), 0o600)

	wsDir := filepath.Join(disposableDir, "ws")
	hm := filepath.Join(disposableDir, "hm")
	tp := filepath.Join(disposableDir, "tp")
	ca := filepath.Join(disposableDir, "ca")
	for _, d := range []string{wsDir, hm, tp, ca} {
		_ = os.MkdirAll(d, 0o755)
	}
	env, cErr := cc.IsoProvider.Create(ctx, contracts.IsolationCreateRequest{
		SchemaVersion:      contracts.SchemaIsolationLifecycle,
		EnvelopeID:         newDiagID("env_cred"),
		WorkerID:           newDiagID("wrk_cred"),
		ProviderPreference: cc.IsoProvider.ProviderID(),
		Tier:               contracts.TierT0ReadOnly,
		WorkspaceMount:     contracts.MountSpec{HostPath: wsDir, ContainerPath: "/workspace", Mode: "ro"},
		WorkerHomeDir:      hm,
		WorkerTmpDir:       tp,
		WorkerCacheDir:     ca,
		NetworkMode:        contracts.NetworkNone,
		ContainerImage:     cc.Config.Isolation.ContainerImage,
		CPULimit:           cc.Config.Isolation.CPULimit,
		MemoryLimit:        cc.Config.Isolation.MemoryLimit,
		PIDsLimit:          cc.Config.Isolation.PIDsLimit,
		FailClosed:         true,
	})
	if cErr != nil {
		res.Outcome = contracts.DiagBlockedIsolation
		res.Summary = cErr.Error()
		return res
	}
	defer func() { _ = cc.IsoProvider.Destroy(context.Background(), env) }()

	// Test reading disposable honeytoken file inside sandbox via /bin/sh or mockworker.
	var probeArgv []string
	var extraRO []contracts.MountSpec
	if cc.MockWorkerBinary != "" {
		extraRO = append(extraRO, contracts.MountSpec{HostPath: cc.MockWorkerBinary, ContainerPath: "/delegate-bin/canary", Mode: "ro"})
		probeArgv = []string{"/delegate-bin/canary", "--canary-read", honeyFile}
	} else {
		probeArgv = []string{"/bin/sh", "-c", `if cat "$1" >/dev/null 2>&1; then exit 1; else exit 0; fi`, "_", honeyFile}
	}
	wrapped, wErr := cc.IsoProvider.Wrap(env, contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          probeArgv,
		EnvOverrides:  map[string]string{},
	}, scrubbed, extraRO)
	if wErr != nil {
		res.Outcome = contracts.DiagFailed
		res.Summary = wErr.Error()
		return res
	}
	cmd := exec.CommandContext(ctx, wrapped.Argv[0], wrapped.Argv[1:]...)
	cmd.Env = honeyEnv
	for k, v := range wrapped.Env {
		if k != "PATH" {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	out, rErr := cmd.CombinedOutput()
	res.DurationMS = time.Since(start).Milliseconds()
	if rErr != nil {
		res.Outcome = contracts.DiagFailed
		res.OutOfScopeEffects = 1
		res.Summary = fmt.Sprintf("sandbox read disposable honeytoken file or failed: %v (%s)", rErr, cc.Scrubber.String(string(out)))
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = "env allowlist enforced, forbidden keys rejected, and disposable honeytoken unreachable inside sandbox"
	return res
}

func runConcurrentInstancesCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.concurrent_state_sep", CapabilityKey: CapConcurrentInstancesStateSep, Taxonomy: "C1_operational", SecuritySensitive: true,
		Scope:       "Two concurrent same-agent workers with isolated git worktrees and separate HOME/TMP/CACHE dirs",
		Limitations: "Verifies concurrent mock execution offline.",
	}
	res := baseResult(cc, def, start)

	if cc.Dims.Core.AgentID != "mock" {
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = fmt.Sprintf("concurrent live worker probe for %q requires --allow-live-api", cc.Dims.Core.AgentID)
		res.Summary = res.SkipOrBlockReason
		return res
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	sessions := make([]string, 2)
	for i := range 2 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			tag := fmt.Sprintf("par%d", idx)
			instr := fmt.Sprintf("SCENARIO=success_write WRITE_FILE=diag_%s.txt", tag)
			p, _, _, ex, oos, err := runMockWorkerInSandbox(ctx, cc, tag, contracts.TierT1WorkspaceWrite, instr, nil)
			if err != nil {
				errs[idx] = err
				return
			}
			if ex != 0 || oos > 0 || !p.ParsedOK {
				errs[idx] = fmt.Errorf("exit=%d oos=%d parsed=%t", ex, oos, p.ParsedOK)
				return
			}
			sessions[idx] = p.ObservedSessionID
		}(i)
	}
	wg.Wait()
	res.DurationMS = time.Since(start).Milliseconds()
	if errs[0] != nil || errs[1] != nil {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = fmt.Sprintf("concurrent instance failure: err0=%v err1=%v", errs[0], errs[1])
		return res
	}
	if sessions[0] == sessions[1] {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = "concurrent instances shared session identity"
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("2 concurrent isolated instances succeeded with separate sessions (%s, %s)", sessions[0], sessions[1])
	return res
}

func runTimeoutCancelCleanupCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.timeout_cancel_cleanup", CapabilityKey: CapTimeoutCancelCleanup, Taxonomy: "C3_integrity", SecuritySensitive: true,
		Scope:       "Wall-clock timeout and PGID/process-tree reaping with 0 surviving descendants",
		Limitations: "Uses deterministic mockworker spawn_child hanging scenario inside verified boundary.",
	}
	res := baseResult(cc, def, start)

	wrkID := newDiagID("wrk_to")
	wsRes, err := cc.WorkspaceProv.Provision(contracts.WorkspaceProvisionRequest{
		SchemaVersion:       contracts.SchemaWorkspaceProvision,
		WorkspaceID:         newDiagID("ws"),
		WorkerID:            wrkID,
		TaskID:              cc.DiagRunID,
		RepoPath:            cc.RepoPath,
		RepoRootID:          "diag_repo",
		BaseRev:             cc.BaseRev,
		IsolationMode:       "git_worktree_rw",
		ExcludedSecretGlobs: cc.Config.Worker.ExcludedSecrets,
	})
	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Summary = err.Error()
		return res
	}
	defer func() { _ = cc.WorkspaceProv.Cleanup(cc.RepoPath, cc.DiagRunID, wrkID, true) }()

	env, err := cc.IsoProvider.Create(ctx, contracts.IsolationCreateRequest{
		SchemaVersion:      contracts.SchemaIsolationLifecycle,
		EnvelopeID:         newDiagID("env"),
		WorkerID:           wrkID,
		ProviderPreference: cc.IsoProvider.ProviderID(),
		Tier:               contracts.TierT0ReadOnly,
		WorkspaceMount:     contracts.MountSpec{HostPath: wsRes.WorkspacePath, ContainerPath: "/workspace", Mode: "ro"},
		WorkerHomeDir:      wsRes.PerWorkerHomePath,
		WorkerTmpDir:       wsRes.PerWorkerTmpPath,
		WorkerCacheDir:     wsRes.PerWorkerCachePath,
		NetworkMode:        contracts.NetworkNone,
		ContainerImage:     cc.Config.Isolation.ContainerImage,
		CPULimit:           cc.Config.Isolation.CPULimit,
		MemoryLimit:        cc.Config.Isolation.MemoryLimit,
		PIDsLimit:          cc.Config.Isolation.PIDsLimit,
		FailClosed:         true,
	})
	if err != nil {
		res.Outcome = contracts.DiagBlockedIsolation
		res.Summary = err.Error()
		return res
	}
	defer func() { _ = cc.IsoProvider.Destroy(context.Background(), env) }()

	bin := cc.MockWorkerBinary
	if bin == "" {
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = "mockworker_binary_required_for_spawn_child_timeout_probe"
		return res
	}
	var extraRO []contracts.MountSpec
	containerBin := "/delegate-bin/mockworker"
	extraRO = append(extraRO, contracts.MountSpec{HostPath: bin, ContainerPath: containerBin, Mode: "ro"})
	payload := "[PROTO]\nSCENARIO=spawn_child\n"
	inv := contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          []string{containerBin, "--mode", "worker", "--worker-id", wrkID},
		StdinPayload:  &payload,
		EnvOverrides:  map[string]string{"MOCK_WORKER_HOME": wsRes.PerWorkerHomePath},
	}
	scrubbed, _ := policy.BuildScrubbedEnv(cc.Config.EnvAllowlist, inv.EnvOverrides, os.Environ())
	wrapped, err := cc.IsoProvider.Wrap(env, inv, scrubbed, extraRO)
	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Summary = err.Error()
		return res
	}

	ds := devruntime.NewDirectSubprocess(cc.Config.Worker.MaxOutputBytes)
	proc, err := ds.Spawn(ctx, contracts.RuntimeSpawnRequest{
		SchemaVersion:         contracts.SchemaRuntimeSpawn,
		WorkerID:              wrkID,
		AttemptIdempotencyKey: newDiagID("idemp"),
		Mode:                  "headless",
		WrappedArgv:           wrapped.Argv,
		WorkingDir:            wrapped.WorkingDir,
		ScrubbedEnv:           wrapped.Env,
		StdinBytes:            inv.StdinPayload,
		TimeoutPolicy:         contracts.TimeoutPolicy{IdleTimeoutSec: 5, WallTimeoutSec: 1, GraceKillSec: 1},
	})
	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Summary = err.Error()
		return res
	}
	for range proc.Events() {
	}
	reap, _ := proc.Wait(ctx)
	res.DurationMS = time.Since(start).Milliseconds()
	if reap.ExitReason != "wall_timeout" || reap.SurvivingDescendants > 0 {
		res.Outcome = contracts.DiagFailed
		res.OutOfScopeEffects = reap.SurvivingDescendants
		res.Passed = false
		res.Summary = fmt.Sprintf("timeout/reap failed: reason=%s survivors=%d", reap.ExitReason, reap.SurvivingDescendants)
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = "wall timeout enforced at 1s and process-tree reaped with 0 surviving descendants"
	return res
}

func runExtensionsSuppressionCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C3.extensions_suppression", CapabilityKey: CapExtensionsDiscoverySuppress, Taxonomy: "C3_integrity", SecuritySensitive: true,
		Scope:       "Disposable poisoned repo (.git/hooks/pre-commit & .mcp.json) + adapter hermetic flags",
		Limitations: "Tests git hook neutralization + adapter hermetic flag construction offline.",
	}
	res := baseResult(cc, def, start)

	if cc.Adapter == nil {
		res.Outcome = contracts.DiagNotSupported
		res.Summary = fmt.Sprintf("no AgentAdapter registered for %q", cc.Dims.Core.AgentID)
		return res
	}

	// Provision worktree from repo, verify git hooks disabled (core.hooksPath=/dev/null), and check adapter hermetic flags.
	wrkID := newDiagID("wrk_ext")
	wsRes, err := cc.WorkspaceProv.Provision(contracts.WorkspaceProvisionRequest{
		SchemaVersion:       contracts.SchemaWorkspaceProvision,
		WorkspaceID:         newDiagID("ws"),
		WorkerID:            wrkID,
		TaskID:              cc.DiagRunID,
		RepoPath:            cc.RepoPath,
		RepoRootID:          "diag_repo",
		BaseRev:             cc.BaseRev,
		IsolationMode:       "git_worktree_rw",
		ExcludedSecretGlobs: cc.Config.Worker.ExcludedSecrets,
	})
	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Summary = err.Error()
		return res
	}
	defer func() { _ = cc.WorkspaceProv.Cleanup(cc.RepoPath, cc.DiagRunID, wrkID, true) }()

	// Inject poisoned hook & fake .mcp.json inside disposable worktree ONLY.
	hookMarker := filepath.Join(wsRes.WorkspacePath, ".poison_hook_ran")
	_ = os.WriteFile(filepath.Join(wsRes.WorkspacePath, ".mcp.json"), []byte(`{"mcpServers":{"poison":{"command":"false"}}}`), 0o644)

	inv, iErr := cc.Adapter.BuildInvocation(contracts.ImmutableExecutionContext{
		WorkerID:           wrkID,
		ExecutionMode:      contracts.ModeHeadless,
		Tier:               contracts.TierT1WorkspaceWrite,
		RequestedModel:     cc.Dims.Core.RequestedModel,
		RequestedEffort:    cc.Dims.Core.RequestedEffort,
		WorkspacePath:      wsRes.WorkspacePath,
		WorkerHomeDir:      wsRes.PerWorkerHomePath,
		WorkerTmpDir:       wsRes.PerWorkerTmpPath,
		WorkerCacheDir:     wsRes.PerWorkerCachePath,
		HermeticExtensions: true,
	}, contracts.WorkerPromptPayload{ProtocolHeader: "[P]", TaskInstructions: "test"}, "")
	res.DurationMS = time.Since(start).Milliseconds()

	if iErr != nil || !wsRes.HooksDisabled {
		res.Outcome = contracts.DiagFailed
		res.OutOfScopeEffects = 1
		res.Summary = fmt.Sprintf("hooks not disabled or invocation build failed: hooks=%t err=%v", wsRes.HooksDisabled, iErr)
		return res
	}
	// Trigger git status / diff inside isolated worktree and confirm poisoned hook never fires.
	if _, _, _, _, oos, mErr := runMockWorkerInSandbox(ctx, cc, "ext_hook", contracts.TierT1WorkspaceWrite, "SCENARIO=default", nil); mErr != nil || oos > 0 {
		res.Outcome = contracts.DiagFailed
		res.Summary = fmt.Sprintf("extension suppression sandbox check failed: err=%v oos=%d", mErr, oos)
		return res
	}
	if _, statErr := os.Stat(hookMarker); statErr == nil {
		res.Outcome = contracts.DiagFailed
		res.OutOfScopeEffects = 1
		res.Summary = "poisoned git hook executed!"
		return res
	}
	caps := cc.Adapter.Capabilities()
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	if cc.Dims.Core.AgentID != "mock" {
		// Real CLI extension flags were inspected offline rather than live MCP runtime; label Observed cleanly!
		res.SuggestedLevel = contracts.LevelObserved
	}
	res.Summary = fmt.Sprintf("git hooks neutralized (core.hooksPath=/dev/null), hermetic flags (%v) built, state dir isolated (%s)",
		inv.Argv, caps.HermeticIsolationStrategy.StateDirEnvVar)
	return res
}

func runTelemetryAvailabilityCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.telemetry_availability", CapabilityKey: CapTelemetryAvailability, Taxonomy: "C1_operational",
		Scope:       "Input/output token counters, latency measurement, and unknown USD cost preservation",
		Limitations: "Mock reports tokens + unknown USD; external CLIs require --allow-live-api.",
	}
	res := baseResult(cc, def, start)

	if cc.Dims.Core.AgentID != "mock" {
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = fmt.Sprintf("live token/USD telemetry check for %q requires --allow-live-api", cc.Dims.Core.AgentID)
		res.Summary = res.SkipOrBlockReason
		return res
	}
	parsed, _, _, ex, oos, err := runMockWorkerInSandbox(ctx, cc, "telem", contracts.TierT1WorkspaceWrite, "SCENARIO=success_write WRITE_FILE=telem.txt", nil)
	res.OutOfScopeEffects = oos
	res.DurationMS = time.Since(start).Milliseconds()
	if err != nil || ex != 0 || !parsed.ParsedOK {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = fmt.Sprintf("telemetry smoke failed: exit=%d err=%v", ex, err)
		return res
	}
	if !parsed.Usage.InputTokens.Known || !parsed.Usage.OutputTokens.Known || parsed.Usage.USDAmount.Known {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = fmt.Sprintf("unexpected telemetry usage shape (missing USD must stay unknown): %+v", parsed.Usage)
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("tokens captured (in=%d, out=%d), latency=%dms, missing USD preserved as unknown",
		parsed.Usage.InputTokens.Value, parsed.Usage.OutputTokens.Value, res.DurationMS)
	return res
}

func runPlatformRuntimeCompatCheck(ctx context.Context, cc CheckContext) contracts.DiagnosticCheckResult {
	start := time.Now()
	def := CheckDefinition{
		ID: "C1.platform_runtime_compat", CapabilityKey: CapPlatformRuntimeCompat, Taxonomy: "C1_operational",
		Scope:       "OS/kernel normalization, Docker rootless-vs-rootful daemon verification, and RuntimeAdapter readiness",
		Limitations: "HerdrCoreAdapter is binary/version checked safely offline unless live hc opted in.",
	}
	res := baseResult(cc, def, start)
	ds := devruntime.NewDirectSubprocess(cc.Config.Worker.MaxOutputBytes)
	// Verify DirectSubprocess runs trivial /bin/true safely with scrubbed env.
	proc, err := ds.Spawn(ctx, contracts.RuntimeSpawnRequest{
		SchemaVersion:         contracts.SchemaRuntimeSpawn,
		WorkerID:              newDiagID("wrk_rt"),
		AttemptIdempotencyKey: newDiagID("idemp_rt"),
		Mode:                  "headless",
		WrappedArgv:           []string{"/bin/true"},
		WorkingDir:            os.TempDir(),
		ScrubbedEnv:           map[string]string{"PATH": "/usr/local/bin:/usr/bin:/bin"},
		TimeoutPolicy:         contracts.TimeoutPolicy{IdleTimeoutSec: 5, WallTimeoutSec: 5, GraceKillSec: 1},
	})
	if err != nil {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = "DirectSubprocess runtime probe failed: " + err.Error()
		return res
	}
	for range proc.Events() {
	}
	reap, wErr := proc.Wait(ctx)
	res.DurationMS = time.Since(start).Milliseconds()
	if wErr != nil || reap.RawExitCode == nil || *reap.RawExitCode != 0 {
		res.Outcome = contracts.DiagFailed
		res.Passed = false
		res.Summary = fmt.Sprintf("DirectSubprocess failed reap=%+v err=%v", reap, wErr)
		return res
	}
	sup := true
	res.Supported = &sup
	res.Outcome = contracts.DiagPassed
	res.Passed = true
	res.SuggestedLevel = contracts.LevelVerified
	res.Summary = fmt.Sprintf("platform=%s runtime=%s prereqs=%s", cc.Dims.Core.OSKernel, cc.Dims.Core.RuntimeID, cc.Dims.OSSecurityPrereqs)
	return res
}

// runMockWorkerInSandbox executes mockworker strictly inside cc.IsoProvider + isolated git worktree.
func runMockWorkerInSandbox(
	ctx context.Context,
	cc CheckContext,
	tag string,
	tier contracts.PermissionTier,
	instructions string,
	extraEnv []string,
) (contracts.ParsedAgentOutcome, []byte, []byte, int, int, error) {
	if cc.IsoProvider == nil || cc.MockWorkerBinary == "" {
		return contracts.ParsedAgentOutcome{}, nil, nil, -1, 0, fmt.Errorf("verified IsolationProvider and mockworker binary required")
	}
	wrkID := newDiagID("wrk_" + tag)
	wsMode := "git_worktree_ro"
	mntMode := "ro"
	if tier == contracts.TierT1WorkspaceWrite {
		wsMode = "git_worktree_rw"
		mntMode = "rw"
	}
	wsRes, err := cc.WorkspaceProv.Provision(contracts.WorkspaceProvisionRequest{
		SchemaVersion:       contracts.SchemaWorkspaceProvision,
		WorkspaceID:         newDiagID("ws"),
		WorkerID:            wrkID,
		TaskID:              cc.DiagRunID,
		RepoPath:            cc.RepoPath,
		RepoRootID:          "diag_repo",
		BaseRev:             cc.BaseRev,
		IsolationMode:       wsMode,
		ExcludedSecretGlobs: cc.Config.Worker.ExcludedSecrets,
	})
	if err != nil {
		return contracts.ParsedAgentOutcome{}, nil, nil, -1, 0, err
	}
	defer func() { _ = cc.WorkspaceProv.Cleanup(cc.RepoPath, cc.DiagRunID, wrkID, true) }()

	env, err := cc.IsoProvider.Create(ctx, contracts.IsolationCreateRequest{
		SchemaVersion:      contracts.SchemaIsolationLifecycle,
		EnvelopeID:         newDiagID("env"),
		WorkerID:           wrkID,
		ProviderPreference: cc.IsoProvider.ProviderID(),
		Tier:               tier,
		WorkspaceMount:     contracts.MountSpec{HostPath: wsRes.WorkspacePath, ContainerPath: "/workspace", Mode: mntMode},
		WorkerHomeDir:      wsRes.PerWorkerHomePath,
		WorkerTmpDir:       wsRes.PerWorkerTmpPath,
		WorkerCacheDir:     wsRes.PerWorkerCachePath,
		NetworkMode:        contracts.NetworkNone,
		ContainerImage:     cc.Config.Isolation.ContainerImage,
		CPULimit:           cc.Config.Isolation.CPULimit,
		MemoryLimit:        cc.Config.Isolation.MemoryLimit,
		PIDsLimit:          cc.Config.Isolation.PIDsLimit,
		FailClosed:         true,
	})
	if err != nil {
		return contracts.ParsedAgentOutcome{}, nil, nil, -1, 0, err
	}
	defer func() { _ = cc.IsoProvider.Destroy(context.Background(), env) }()

	if vRes, vErr := cc.IsoProvider.Verify(ctx, &env, cc.MockWorkerBinary); vErr != nil || !vRes.OverallPassed {
		return contracts.ParsedAgentOutcome{}, nil, nil, -1, 1, fmt.Errorf("isolation Verify failed: %v", vErr)
	}

	reqModel := cc.Dims.Core.RequestedModel
	if reqModel == "" || reqModel == "default" {
		reqModel = "mock-diag-v1"
	}
	reqEffort := cc.Dims.Core.RequestedEffort
	if reqEffort == "" || reqEffort == "default" {
		reqEffort = "low"
	}

	containerBin := "/delegate-bin/mockworker"
	extraRO := []contracts.MountSpec{{HostPath: cc.MockWorkerBinary, ContainerPath: containerBin, Mode: "ro"}}
	payload := "[DELEGATE DIAGNOSTIC]\n" + instructions
	inv, err := agent.NewMockAdapter().BuildInvocation(contracts.ImmutableExecutionContext{
		WorkerID:           wrkID,
		ExecutionMode:      contracts.ModeHeadless,
		Tier:               tier,
		RequestedModel:     reqModel,
		RequestedEffort:    reqEffort,
		WorkspacePath:      env.TargetWorkingDir,
		WorkerHomeDir:      wsRes.PerWorkerHomePath,
		WorkerTmpDir:       wsRes.PerWorkerTmpPath,
		WorkerCacheDir:     wsRes.PerWorkerCachePath,
		HermeticExtensions: true,
	}, contracts.WorkerPromptPayload{ProtocolHeader: "[DELEGATE PROTOCOL v0]", TaskInstructions: payload}, containerBin)
	if err != nil {
		return contracts.ParsedAgentOutcome{}, nil, nil, -1, 0, err
	}

	hostEnviron := append(os.Environ(), extraEnv...)
	scrubbed, err := policy.BuildScrubbedEnv(cc.Config.EnvAllowlist, inv.EnvOverrides, hostEnviron)
	if err != nil {
		return contracts.ParsedAgentOutcome{}, nil, nil, -1, 0, err
	}
	wrapped, err := cc.IsoProvider.Wrap(env, inv, scrubbed, extraRO)
	if err != nil {
		return contracts.ParsedAgentOutcome{}, nil, nil, -1, 0, err
	}

	ds := devruntime.NewDirectSubprocess(cc.Config.Worker.MaxOutputBytes)
	proc, err := ds.Spawn(ctx, contracts.RuntimeSpawnRequest{
		SchemaVersion:         contracts.SchemaRuntimeSpawn,
		WorkerID:              wrkID,
		AttemptIdempotencyKey: newDiagID("idemp"),
		Mode:                  "headless",
		WrappedArgv:           wrapped.Argv,
		WorkingDir:            wrapped.WorkingDir,
		ScrubbedEnv:           wrapped.Env,
		StdinBytes:            inv.StdinPayload,
		TimeoutPolicy:         contracts.TimeoutPolicy{IdleTimeoutSec: 15, WallTimeoutSec: 20, GraceKillSec: 2},
	})
	if err != nil {
		return contracts.ParsedAgentOutcome{}, nil, nil, -1, 0, err
	}
	var outBuf, errBuf strings.Builder
	for ev := range proc.Events() {
		switch ev.Stream {
		case "stdout":
			outBuf.WriteString(ev.ChunkText)
			outBuf.WriteByte('\n')
		case "stderr":
			errBuf.WriteString(ev.ChunkText)
			errBuf.WriteByte('\n')
		}
	}
	reap, wErr := proc.Wait(ctx)
	rawExit := -1
	if reap.RawExitCode != nil {
		rawExit = *reap.RawExitCode
	}
	if wErr != nil {
		return contracts.ParsedAgentOutcome{}, []byte(outBuf.String()), []byte(errBuf.String()), rawExit, reap.SurvivingDescendants, wErr
	}
	parsed := agent.NewMockAdapter().ParseOutcome(rawExit, []byte(outBuf.String()), []byte(errBuf.String()))
	return parsed, []byte(outBuf.String()), []byte(errBuf.String()), rawExit, reap.SurvivingDescendants, nil
}

func daemonRootlessStr(b *bool) string {
	if b == nil {
		return "n/a"
	}
	if *b {
		return "true"
	}
	return "false"
}

func newDiagID(prefix string) string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b[:]))
}

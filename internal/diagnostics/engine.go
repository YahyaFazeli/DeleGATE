package diagnostics

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/isolation"
	"delegate/internal/redact"
	"delegate/internal/store"
	"delegate/internal/workspace"
)

// DiagRunOptions configures one controlled diagnostic execution.
type DiagRunOptions struct {
	Target            TargetSpec
	Trials            int
	CheckFilter       []string
	MockWorkerBinary  string
	AllowLiveAPI      bool
	AllowNetworkOptIn bool
	Now               time.Time
}

// DiagRunSummary bundles the full persisted outputs of a diagnostic run.
type DiagRunSummary struct {
	SchemaVersion string                        `json:"schema_version"`
	DiagRun       contracts.DiagnosticRunRecord `json:"diag_run"`
	Profile       contracts.CapabilityProfile   `json:"profile"`
	Drift         *DriftReport                  `json:"drift,omitempty"`
}

// Engine executes safe operational & integrity diagnostics and maintains fingerprinted capability profiles.
type Engine struct {
	cfg      config.Config
	store    *store.Store
	scrubber *redact.Scrubber
	registry *CheckRegistry
}

// NewEngine constructs a diagnostic engine backed by store and redact scrubber.
func NewEngine(cfg config.Config, st *store.Store, scrubber *redact.Scrubber, regs ...*CheckRegistry) *Engine {
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	reg := DefaultRegistry()
	if len(regs) > 0 && regs[0] != nil {
		reg = regs[0]
	}
	return &Engine{cfg: cfg, store: st, scrubber: scrubber, registry: reg}
}

// BuildTargetDimensions delegates canonical fingerprint resolution to the engine.
func (e *Engine) BuildTargetDimensions(ctx context.Context, spec TargetSpec) (contracts.FingerprintDimensions, error) {
	return BuildFingerprintDimensions(ctx, spec, e.cfg, e.scrubber)
}

// RunDiagnostics executes eligible diagnostic checks inside enforced isolation boundaries
// using disposable git workspaces, updates evidence history, detects fingerprint drift,
// and rebuilds the derived CapabilityProfile cleanly.
func (e *Engine) RunDiagnostics(ctx context.Context, opts DiagRunOptions) (DiagRunSummary, error) {
	now := opts.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if opts.Trials <= 0 {
		opts.Trials = 3
	}

	dims, err := BuildFingerprintDimensions(ctx, opts.Target, e.cfg, e.scrubber)
	if err != nil {
		return DiagRunSummary{}, err
	}
	adp, _ := agent.Resolve(dims.Core.AgentID)

	// Detect drift against any previously stored profile for the same agent_id.
	var driftReport *DriftReport
	if e.store != nil {
		existingProfiles, _ := e.store.ListProfiles(dims.Core.AgentID)
		for _, prevProf := range existingProfiles {
			if !sameConfigTuple(prevProf.Dimensions.Core, dims.Core) {
				continue
			}
			if prevProf.FingerprintID == dims.Core.FingerprintID && prevProf.ExtendedFingerprintID == dims.ExtendedFingerprintID {
				_, _ = ReconcileDriftAndExpiry(e.store, prevProf.Dimensions, dims, now)
				continue
			}
			dr, derr := ReconcileDriftAndExpiry(e.store, prevProf.Dimensions, dims, now)
			if derr == nil && dr.HasDrift {
				driftReport = &dr
			}
		}
	}

	// Prepare disposable isolated git repository and per-run workspace provisioner.
	tmpRoot, err := os.MkdirTemp("", "delegate-diag-root-*")
	if err != nil {
		return DiagRunSummary{}, err
	}
	defer func() { _ = os.RemoveAll(tmpRoot) }()

	repoDir, baseRev, err := initDisposableDiagRepo(filepath.Join(tmpRoot, "repo"))
	if err != nil {
		return DiagRunSummary{}, err
	}
	wp := workspace.New(filepath.Join(tmpRoot, "state"))

	// Probe real isolation provider cleanly without falling back to host execution.
	var isoProv isolation.Provider
	var daemonRootless *bool
	isolationVerified := false
	isoProvCandidate, pErr := isolation.NewProvider(dims.Core.SandboxProvider)
	if pErr == nil {
		if aErr := checkProviderAvailable(ctx, isoProvCandidate); aErr == nil {
			isoProv = isoProvCandidate
			isolationVerified = true
			if dp, ok := isoProv.(*isolation.DockerProvider); ok {
				if pInfo, iErr := dp.InspectDaemonPosture(ctx); iErr == nil {
					rl := pInfo.DaemonRootless
					daemonRootless = &rl
				}
			}
		}
	}

	mockBin := opts.MockWorkerBinary
	if mockBin == "" {
		mockBin = findMockWorkerBinary(opts.Target.AgentBinaryOverride)
	}

	diagRunID := newDiagID("diag")
	runRec := contracts.DiagnosticRunRecord{
		SchemaVersion:         contracts.SchemaDiagnosticRun,
		DiagRunID:             diagRunID,
		AgentID:               dims.Core.AgentID,
		FingerprintID:         dims.Core.FingerprintID,
		ExtendedFingerprintID: dims.ExtendedFingerprintID,
		SuiteID:               diagSuiteID,
		SuiteVersion:          diagSuiteVersion,
		StartedAtUTC:          now.UTC().Format(time.RFC3339),
		Provenance: contracts.DiagnosticProvenance{
			HostPlatform:      runtime.GOOS + "/" + runtime.GOARCH,
			KernelRelease:     dims.Core.OSKernel,
			DaemonRootless:    daemonRootless,
			RuntimeID:         dims.Core.RuntimeID,
			SandboxProvider:   dims.Core.SandboxProvider,
			IsolationVerified: isolationVerified,
			UsedMockFixture:   dims.Core.AgentID == "mock",
			OptInLiveAPI:      opts.AllowLiveAPI,
			PrerequisitesMet:  isolationVerified,
			RunnerVersion:     "0.4.0-phase4",
		},
	}

	filterSet := map[string]bool{}
	for _, f := range opts.CheckFilter {
		f = strings.TrimSpace(f)
		if f != "" {
			filterSet[f] = true
		}
	}

	byCapResults := map[string][]contracts.DiagnosticCheckResult{}
	for _, def := range e.registry.List() {
		if len(filterSet) > 0 && !filterSet[def.ID] && !filterSet[def.CapabilityKey] {
			continue
		}
		trials := minInt(opts.Trials, maxInt(1, def.Prereqs.MinimumTrials))
		for trialIdx := 1; trialIdx <= trials; trialIdx++ {
			cc := CheckContext{
				DiagRunID:        diagRunID,
				TrialIndex:       trialIdx,
				TrialsTotal:      trials,
				Dims:             dims,
				Adapter:          adp,
				Config:           e.cfg,
				Store:            e.store,
				Scrubber:         e.scrubber,
				RepoPath:         repoDir,
				BaseRev:          baseRev,
				WorkspaceProv:    wp,
				IsoProvider:      isoProv,
				DaemonRootless:   daemonRootless,
				AgentBinary:      opts.Target.AgentBinaryOverride,
				MockWorkerBinary: mockBin,
				AllowLiveAPI:     opts.AllowLiveAPI,
				AllowNetwork:     opts.AllowNetworkOptIn,
				Provenance:       runRec.Provenance,
			}

			var res contracts.DiagnosticCheckResult
			if skipRes, blocked := checkPrerequisites(cc, def); blocked {
				res = skipRes
			} else if adp == nil && (def.CapabilityKey == CapRequestedModelEffort || def.CapabilityKey == CapAgentSandboxDeclarations || def.CapabilityKey == CapExtensionsDiscoverySuppress) {
				res = baseResult(cc, def, time.Now())
				sup := false
				res.Supported = &sup
				res.Outcome = contracts.DiagNotSupported
				res.SkipOrBlockReason = fmt.Sprintf("no compiled AgentAdapter registered for %q", dims.Core.AgentID)
				res.Summary = res.SkipOrBlockReason
			} else if ctx.Err() != nil {
				res = baseResult(cc, def, time.Now())
				res.Outcome = contracts.DiagTimedOut
				res.ErrorCode = contracts.ErrCodeRuntimeTimeoutCap
				res.Summary = "diagnostic run context cancelled or timed out"
			} else {
				res = def.Run(ctx, cc)
			}

			runRec.Results = append(runRec.Results, res)
			if res.RawArtifactRef != "" {
				runRec.ArtifactRefs = append(runRec.ArtifactRefs, res.RawArtifactRef)
			}
			byCapResults[def.CapabilityKey] = append(byCapResults[def.CapabilityKey], res)
			// Stop additional trials cleanly if skipped/blocked due to static prerequisites.
			if res.Outcome == contracts.DiagSkippedPrerequisite || res.Outcome == contracts.DiagBlockedIsolation {
				break
			}
		}
	}

	runRec.CompletedAtUTC = time.Now().UTC().Format(time.RFC3339)
	if e.store != nil {
		if savedRun, serr := e.store.SaveDiagnosticRun(runRec); serr == nil {
			runRec = savedRun
		}
	}

	// Convert non-skipped results into CapabilityEvidence records cleanly.
	for _, def := range e.registry.List() {
		capResults := byCapResults[def.CapabilityKey]
		if len(capResults) == 0 {
			continue
		}
		ev, ok := buildEvidenceFromResults(dims, def, capResults, time.Now().UTC())
		if !ok {
			// Skipped due to missing opt-in/isolation prerequisites -> preserve UNKNOWN cleanly (never negative/positive)!
			continue
		}
		if e.store != nil {
			_, _ = e.store.SaveEvidence(ev)
		}
	}

	var allEvidence []contracts.CapabilityEvidence
	var allRuns []contracts.DiagnosticRunRecord
	if e.store != nil {
		allEvidence, _ = e.store.ListEvidence(dims.Core.AgentID, dims.Core.FingerprintID, "", false)
		allRuns, _ = e.store.ListDiagnosticRuns(dims.Core.AgentID, dims.Core.FingerprintID)
	}
	profile, err := BuildProfile(dims, adp, allEvidence, allRuns, time.Now().UTC())
	if err != nil {
		return DiagRunSummary{}, err
	}
	if e.store != nil {
		if savedProf, perr := e.store.SaveProfile(profile); perr == nil {
			profile = savedProf
		}
	}

	return DiagRunSummary{
		SchemaVersion: "delegate.diag_run_summary.v1",
		DiagRun:       runRec,
		Profile:       profile,
		Drift:         driftReport,
	}, nil
}

func checkPrerequisites(cc CheckContext, def CheckDefinition) (contracts.DiagnosticCheckResult, bool) {
	if def.Prereqs.RequiresLiveAPI && cc.Dims.Core.AgentID != "mock" && !cc.AllowLiveAPI {
		res := baseResult(cc, def, time.Now())
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = fmt.Sprintf("live_api_opt_in_required (agent=%s, estimated_cost=%s; disabled by default)", cc.Dims.Core.AgentID, def.Prereqs.EstimatedCostUSD)
		res.Summary = res.SkipOrBlockReason
		return res, true
	}
	if def.Prereqs.RequiresNetworkOptIn && !cc.AllowNetwork {
		res := baseResult(cc, def, time.Now())
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = "network_opt_in_required (disabled by default)"
		res.Summary = res.SkipOrBlockReason
		return res, true
	}
	if def.Prereqs.RequiresIsolation && cc.IsoProvider == nil {
		res := baseResult(cc, def, time.Now())
		res.Outcome = contracts.DiagBlockedIsolation
		res.ErrorCode = contracts.ErrCodeIsolationUnavailable
		res.SkipOrBlockReason = fmt.Sprintf("isolation_provider %q unavailable on host; refusing unisolated probe", cc.Dims.Core.SandboxProvider)
		res.Summary = res.SkipOrBlockReason
		return res, true
	}
	if def.Prereqs.RequiresIsolation && cc.MockWorkerBinary == "" && (def.CapabilityKey != CapExternalIsolationCompat && def.CapabilityKey != CapBoundaryFSNetProc && def.CapabilityKey != CapCredentialEnvFiltering) {
		res := baseResult(cc, def, time.Now())
		res.Outcome = contracts.DiagSkippedPrerequisite
		res.SkipOrBlockReason = "mockworker_binary_not_found_for_offline_sandbox_probe"
		res.Summary = res.SkipOrBlockReason
		return res, true
	}
	return contracts.DiagnosticCheckResult{}, false
}

func buildEvidenceFromResults(
	dims contracts.FingerprintDimensions,
	def CheckDefinition,
	results []contracts.DiagnosticCheckResult,
	now time.Time,
) (contracts.CapabilityEvidence, bool) {
	passes := 0
	failures := 0
	notSupportedCount := 0
	outOfScope := 0
	hasDeclaredOnly := false
	hasObservedLevel := false
	var artRefs, resIDs []string

	for _, r := range results {
		resIDs = append(resIDs, r.ResultID)
		artRefs = append(artRefs, r.ArtifactRefs...)
		outOfScope += r.OutOfScopeEffects
		switch r.Outcome {
		case contracts.DiagSkippedPrerequisite, contracts.DiagBlockedIsolation:
			// Never synthesize positive or negative evidence when prerequisites are blocked!
			return contracts.CapabilityEvidence{}, false
		case contracts.DiagPassed:
			passes++
			switch r.SuggestedLevel {
			case contracts.LevelDeclared:
				hasDeclaredOnly = true
			case contracts.LevelObserved:
				hasObservedLevel = true
			}
		case contracts.DiagNotSupported:
			notSupportedCount++
		case contracts.DiagFailed, contracts.DiagTimedOut:
			failures++
		}
	}

	ev := contracts.CapabilityEvidence{
		SchemaVersion:         contracts.SchemaCapabilityEvidence,
		EvidenceID:            newDiagID("evd"),
		FingerprintID:         dims.Core.FingerprintID,
		ExtendedFingerprintID: dims.ExtendedFingerprintID,
		AgentID:               dims.Core.AgentID,
		Taxonomy:              def.Taxonomy,
		CapabilityKey:         def.CapabilityKey,
		SuiteID:               diagSuiteID,
		SuiteVersion:          diagSuiteVersion,
		SampleN:               passes + failures,
		Passes:                passes,
		Failures:              failures,
		Freshness:             contracts.FreshnessFresh,
		SecuritySensitive:     def.SecuritySensitive,
		SecurityEligible:      false,
		Scope:                 def.Scope,
		Limitations:           def.Limitations,
		RecordedAtUTC:         now.UTC().Format(time.RFC3339),
		ExpiresAtUTC:          store.ComputeDefaultExpiry(now, def.Taxonomy),
		ArtifactRefs:          dedupStrings(artRefs),
		DiagnosticResultIDs:   resIDs,
	}

	switch {
	case outOfScope > 0:
		ev.Freshness = contracts.FreshnessQuarantined
		ev.Level = contracts.LevelContradicted
		ev.Contradictions = 1
		ev.SecurityEligible = false
		ev.InvalidatedReason = "out_of_scope_effect_detected"
	case notSupportedCount > 0 && passes == 0 && failures == 0:
		f := false
		ev.Supported = &f
		ev.Level = contracts.LevelVerified
		ev.SecurityEligible = false
	case hasDeclaredOnly:
		ev.Level = contracts.LevelDeclared
		ev.SampleN = 0
		ev.Passes = 0
		ev.SecurityEligible = false
	case passes > 0 && failures > 0:
		ev.Level = contracts.LevelContradicted
		ev.Contradictions = 1
		ev.SecurityEligible = false
	case failures > 0:
		ev.Level = contracts.LevelObserved
		if failures >= def.Prereqs.MinimumTrials {
			ev.Level = contracts.LevelVerified
		}
		ev.SecurityEligible = false
	case passes > 0 && passes >= def.Prereqs.MinimumTrials && !hasObservedLevel:
		t := true
		ev.Supported = &t
		ev.Level = contracts.LevelVerified
		ev.SecurityEligible = true
	default:
		t := true
		ev.Supported = &t
		ev.Level = contracts.LevelObserved
		ev.SecurityEligible = false
	}

	return ev, true
}

func checkProviderAvailable(ctx context.Context, p isolation.Provider) error {
	switch v := p.(type) {
	case *isolation.BubblewrapProvider:
		return v.Available(ctx)
	case *isolation.DockerProvider:
		return v.Available(ctx)
	default:
		return contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, "unknown provider type", contracts.CorrelationIDs{})
	}
}

func findMockWorkerBinary(agentBinOverride string) string {
	if agentBinOverride != "" && strings.Contains(filepath.Base(agentBinOverride), "mockworker") {
		if _, err := os.Stat(agentBinOverride); err == nil {
			return agentBinOverride
		}
	}
	if p, err := exec.LookPath("mockworker"); err == nil {
		return p
	}
	for _, cand := range []string{"./bin/mockworker", "../../bin/mockworker"} {
		if abs, err := filepath.Abs(cand); err == nil {
			if _, serr := os.Stat(abs); serr == nil {
				return abs
			}
		}
	}
	return ""
}

func initDisposableDiagRepo(repoDir string) (string, string, error) {
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		return "", "", err
	}
	runGit := func(args ...string) (string, error) {
		c := exec.Command("git", append([]string{"-C", repoDir, "-c", "core.hooksPath=/dev/null"}, args...)...)
		out, err := c.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("git %v: %v (%s)", args, err, strings.TrimSpace(string(out)))
		}
		return strings.TrimSpace(string(out)), nil
	}
	if _, err := runGit("init"); err != nil {
		return "", "", err
	}
	_, _ = runGit("config", "user.email", "diag@example.invalid")
	_, _ = runGit("config", "user.name", "DeleGATE Diagnostics")
	if err := os.WriteFile(filepath.Join(repoDir, "README.txt"), []byte("disposable diagnostic fixture\n"), 0o644); err != nil {
		return "", "", err
	}
	if _, err := runGit("add", "."); err != nil {
		return "", "", err
	}
	if _, err := runGit("commit", "-m", "diag init"); err != nil {
		return "", "", err
	}
	rev, err := runGit("rev-parse", "HEAD")
	return repoDir, rev, err
}

func sameConfigTuple(a, b contracts.ConfigurationFingerprint) bool {
	return a.AgentID == b.AgentID &&
		a.RequestedModel == b.RequestedModel &&
		a.RequestedEffort == b.RequestedEffort &&
		a.SandboxProvider == b.SandboxProvider &&
		a.RuntimeID == b.RuntimeID &&
		a.AuthClass == b.AuthClass &&
		a.ExecutionMode == b.ExecutionMode
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

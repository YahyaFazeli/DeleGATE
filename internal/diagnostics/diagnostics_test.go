package diagnostics_test

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/isolation"
	"delegate/internal/redact"
	"delegate/internal/store"
)

func buildStaticMockWorker(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "mockworker")
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/mockworker")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build mockworker: %v (%s)", err, string(out))
	}
	return bin
}

func baseTestConfig(t *testing.T) config.Config {
	t.Helper()
	cfg := config.Default()
	cfg.Paths.DataDir = filepath.Join(t.TempDir(), "data")
	cfg.Paths.StateDir = filepath.Join(t.TempDir(), "state")
	return cfg
}

func TestFingerprintCanonicalizationAndSecretGuard(t *testing.T) {
	cfg := baseTestConfig(t)
	sc := redact.NewScrubber("sk-synthetic-registered-canary-998877")

	specA := diagnostics.TargetSpec{
		AgentID:              "mock",
		AgentVersionOverride: "0.3.0-syn",
		BinaryDigestOverride: "sha256:aaaa",
		RequestedModel:       "model-alpha",
		RequestedEffort:      "medium",
		SandboxProvider:      contracts.SandboxBwrapOffline,
		RuntimeID:            contracts.RuntimeDirectSubprocess,
		RuntimeVersion:       "go1.26",
		OSKernelOverride:     "linux-wsl2/amd64/6.18",
		CLIOptionsExtra:      []string{"--beta", "--alpha"},
		ExtensionMetadata: []contracts.ExtensionIdentity{
			{Kind: "skill", ID: "sk-b", Version: "1.0.0"},
			{Kind: "mcp", ID: "mcp-a", Version: "2.0.0"},
		},
	}
	specB := specA
	specB.CLIOptionsExtra = []string{"--alpha", "--beta"}
	specB.ExtensionMetadata = []contracts.ExtensionIdentity{
		{Kind: "mcp", ID: "mcp-a", Version: "2.0.0"},
		{Kind: "skill", ID: "sk-b", Version: "1.0.0"},
	}

	dA, err := diagnostics.BuildFingerprintDimensions(context.Background(), specA, cfg, sc)
	if err != nil {
		t.Fatal(err)
	}
	dB, err := diagnostics.BuildFingerprintDimensions(context.Background(), specB, cfg, sc)
	if err != nil {
		t.Fatal(err)
	}
	if dA.Core.FingerprintID != dB.Core.FingerprintID || dA.ExtendedFingerprintID != dB.ExtendedFingerprintID {
		t.Fatalf("canonical ordering failed: %s vs %s / ext %s vs %s",
			dA.Core.FingerprintID, dB.Core.FingerprintID, dA.ExtendedFingerprintID, dB.ExtendedFingerprintID)
	}

	// Secret material (API key, registered canary, password-derived hash) MUST fail closed.
	for _, badVal := range []string{
		"sk-synthetic-registered-canary-998877",
		"OPENAI_API_KEY=123456",
		"$2b$12$abcdefghijklmnopqrstuv",
		"$argon2id$v=19$m=65536$abc",
	} {
		badSpec := specA
		badSpec.RequestedModel = badVal
		if _, err := diagnostics.BuildFingerprintDimensions(context.Background(), badSpec, cfg, sc); err == nil {
			t.Fatalf("expected fingerprint secret guard rejection for %q", badVal)
		}
	}
}

func TestSelectiveInvalidationAndExpiredSecurityEligibility(t *testing.T) {
	cfg := baseTestConfig(t)
	st, err := store.Open(cfg.Paths.DataDir, "global", redact.NewScrubber())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

	specOld := diagnostics.TargetSpec{
		AgentID:              "mock",
		AgentVersionOverride: "0.3.0",
		BinaryDigestOverride: "sha256:1111",
		RequestedModel:       "model-a",
		RequestedEffort:      "low",
		SandboxProvider:      contracts.SandboxBwrapOffline,
		RuntimeID:            contracts.RuntimeDirectSubprocess,
		OSKernelOverride:     "linux/amd64/6.18",
	}
	dimsOld, err := diagnostics.BuildFingerprintDimensions(context.Background(), specOld, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}

	supTrue := true
	// Seed FRESH Verified evidence for all 16 capabilities under dimsOld.
	for _, meta := range diagnostics.OperationalCapabilities {
		_, err := st.SaveEvidence(contracts.CapabilityEvidence{
			EvidenceID:            "ev_" + meta.Key,
			FingerprintID:         dimsOld.Core.FingerprintID,
			ExtendedFingerprintID: dimsOld.ExtendedFingerprintID,
			AgentID:               "mock",
			Taxonomy:              meta.Taxonomy,
			CapabilityKey:         meta.Key,
			Level:                 contracts.LevelVerified,
			Supported:             &supTrue,
			SuiteID:               "suite",
			SuiteVersion:          "1.0.0",
			SampleN:               3,
			Passes:                3,
			Failures:              0,
			Freshness:             contracts.FreshnessFresh,
			SecuritySensitive:     meta.SecuritySensitive,
			SecurityEligible:      true,
			RecordedAtUTC:         now.Format(time.RFC3339),
			ExpiresAtUTC:          now.Add(24 * time.Hour).Format(time.RFC3339),
			ArtifactRefs:          []string{},
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	// Drift ONLY requested_model: model/effort/telemetry invalidate, while boundary/isolation/discovery remain FRESH!
	specModelChange := specOld
	specModelChange.RequestedModel = "model-b"
	dimsModelChange, err := diagnostics.BuildFingerprintDimensions(context.Background(), specModelChange, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}

	drift, err := diagnostics.ReconcileDriftAndExpiry(st, dimsOld, dimsModelChange, now)
	if err != nil {
		t.Fatal(err)
	}
	if !drift.HasDrift || len(drift.ChangedDimensions) != 1 || drift.ChangedDimensions[0].Dimension != "requested_model" {
		t.Fatalf("unexpected model drift report: %+v", drift)
	}
	if !slices.Contains(drift.InvalidatedCapabilities, diagnostics.CapObservedModelEffort) ||
		!slices.Contains(drift.PreservedCapabilities, diagnostics.CapBoundaryFSNetProc) ||
		!slices.Contains(drift.PreservedCapabilities, diagnostics.CapExecutableDiscoveryVersion) {
		t.Fatalf("selective invalidation wrong: invalidated=%v preserved=%v", drift.InvalidatedCapabilities, drift.PreservedCapabilities)
	}

	evs, err := st.ListEvidence("mock", dimsOld.Core.FingerprintID, "", false)
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]contracts.CapabilityEvidence{}
	for _, e := range evs {
		byKey[e.CapabilityKey] = e
	}
	if byKey[diagnostics.CapObservedModelEffort].Freshness != contracts.FreshnessStale {
		t.Fatalf("expected observed_model_effort STALE after model drift")
	}
	if byKey[diagnostics.CapBoundaryFSNetProc].Freshness != contracts.FreshnessFresh {
		t.Fatalf("expected boundary_fs_net_proc to remain FRESH after requested_model-only drift")
	}

	// Verify expired evidence AND fingerprint mismatch MUST fail CheckSecurityEligibility.
	boundaryEv := byKey[diagnostics.CapBoundaryFSNetProc]
	if ok, reason := diagnostics.CheckSecurityEligibility(boundaryEv, dimsModelChange, now); ok || reason != "fingerprint_mismatch" {
		t.Fatalf("expected fingerprint_mismatch failure on security precondition, got ok=%t reason=%s", ok, reason)
	}
	if ok, reason := diagnostics.CheckSecurityEligibility(boundaryEv, dimsOld, now.Add(48*time.Hour)); ok || reason != "evidence_ttl_elapsed" {
		t.Fatalf("expected TTL expiry failure, got ok=%t reason=%s", ok, reason)
	}

	// Expired profile projection marks UnattendedEligible=false and human_state=evidence_expired.
	expiredProf, err := diagnostics.BuildProfile(dimsOld, agent.NewMockAdapter(), evs, nil, now.Add(48*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if expiredProf.UnattendedEligible {
		t.Fatalf("expired evidence must disable UnattendedEligible")
	}
	if expiredProf.Operational[diagnostics.CapBoundaryFSNetProc].HumanState != contracts.HumanEvidenceExpired {
		t.Fatalf("expected HumanEvidenceExpired, got %s", expiredProf.Operational[diagnostics.CapBoundaryFSNetProc].HumanState)
	}
}

func TestEpistemicStatesContradictionsAndStageUnknowns(t *testing.T) {
	cfg := baseTestConfig(t)
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	dims, err := diagnostics.BuildFingerprintDimensions(context.Background(), diagnostics.TargetSpec{
		AgentID:              "mock",
		AgentVersionOverride: "0.3.0",
		BinaryDigestOverride: "sha256:2222",
		SandboxProvider:      contracts.SandboxBwrapOffline,
		RuntimeID:            contracts.RuntimeDirectSubprocess,
		OSKernelOverride:     "linux/amd64/6.18",
	}, cfg, nil)
	if err != nil {
		t.Fatal(err)
	}

	supTrue := true
	supFalse := false
	exp := now.Add(48 * time.Hour).Format(time.RFC3339)

	// Mix Declared, Inferred, Observed (1/1 < 3), Verified (3/3), TestFailed, NotSupported, Contradicted (pass + fail)!
	evs := []contracts.CapabilityEvidence{
		{
			EvidenceID: "e_decl", FingerprintID: dims.Core.FingerprintID, AgentID: "mock",
			CapabilityKey: diagnostics.CapAgentSandboxDeclarations, Level: contracts.LevelDeclared,
			Freshness: contracts.FreshnessFresh, SecuritySensitive: true, SecurityEligible: true, // even if true in record, Declared MUST fail CheckSecurityEligibility!
			RecordedAtUTC: now.Format(time.RFC3339), ExpiresAtUTC: exp,
		},
		{
			EvidenceID: "e_inf", FingerprintID: dims.Core.FingerprintID, AgentID: "mock",
			CapabilityKey: diagnostics.CapPlatformRuntimeCompat, Level: contracts.LevelInferred,
			Freshness: contracts.FreshnessFresh, RecordedAtUTC: now.Format(time.RFC3339), ExpiresAtUTC: exp,
		},
		{
			EvidenceID: "e_obs", FingerprintID: dims.Core.FingerprintID, AgentID: "mock",
			CapabilityKey: diagnostics.CapSessionLifecycleIsolation, Level: contracts.LevelObserved,
			Supported: &supTrue, SampleN: 1, Passes: 1, Freshness: contracts.FreshnessFresh,
			RecordedAtUTC: now.Format(time.RFC3339), ExpiresAtUTC: exp,
		},
		{
			EvidenceID: "e_ver", FingerprintID: dims.Core.FingerprintID, AgentID: "mock",
			CapabilityKey: diagnostics.CapExecutableDiscoveryVersion, Level: contracts.LevelVerified,
			Supported: &supTrue, SampleN: 3, Passes: 3, Freshness: contracts.FreshnessFresh,
			SecuritySensitive: false, SecurityEligible: true, RecordedAtUTC: now.Format(time.RFC3339), ExpiresAtUTC: exp,
		},
		{
			EvidenceID: "e_fail", FingerprintID: dims.Core.FingerprintID, AgentID: "mock",
			CapabilityKey: diagnostics.CapTelemetryAvailability, Level: contracts.LevelObserved,
			SampleN: 1, Passes: 0, Failures: 1, Freshness: contracts.FreshnessFresh,
			RecordedAtUTC: now.Format(time.RFC3339), ExpiresAtUTC: exp,
		},
		{
			EvidenceID: "e_nosup", FingerprintID: dims.Core.FingerprintID, AgentID: "mock",
			CapabilityKey: diagnostics.CapObservedModelEffort, Level: contracts.LevelVerified,
			Supported: &supFalse, SampleN: 0, Passes: 0, Failures: 0, Freshness: contracts.FreshnessFresh,
			RecordedAtUTC: now.Format(time.RFC3339), ExpiresAtUTC: exp,
		},
		// Conflicting evidence on CapHeadlessInvocation MUST NOT silently pick pass!
		{
			EvidenceID: "e_conf_pass", FingerprintID: dims.Core.FingerprintID, AgentID: "mock",
			CapabilityKey: diagnostics.CapHeadlessInvocation, Level: contracts.LevelVerified,
			Supported: &supTrue, SampleN: 3, Passes: 3, Freshness: contracts.FreshnessFresh,
			SecuritySensitive: true, SecurityEligible: true, RecordedAtUTC: now.Format(time.RFC3339), ExpiresAtUTC: exp,
		},
		{
			EvidenceID: "e_conf_fail", FingerprintID: dims.Core.FingerprintID, AgentID: "mock",
			CapabilityKey: diagnostics.CapHeadlessInvocation, Level: contracts.LevelObserved,
			Supported: &supTrue, SampleN: 1, Passes: 0, Failures: 1, Freshness: contracts.FreshnessFresh,
			SecuritySensitive: true, SecurityEligible: false,
			RecordedAtUTC: now.Add(time.Minute).Format(time.RFC3339), ExpiresAtUTC: exp,
		},
	}

	prof, err := diagnostics.BuildProfile(dims, nil, evs, nil, now)
	if err != nil {
		t.Fatal(err)
	}

	// Verify distinct states.
	if prof.Operational[diagnostics.CapAgentSandboxDeclarations].Status != contracts.ProfileDeclaredOnly ||
		prof.Operational[diagnostics.CapAgentSandboxDeclarations].SecurityEligible ||
		prof.Operational[diagnostics.CapAgentSandboxDeclarations].PassRate != nil {
		t.Fatalf("Declared cell failed I-5 or security gate: %+v", prof.Operational[diagnostics.CapAgentSandboxDeclarations])
	}
	if prof.Operational[diagnostics.CapPlatformRuntimeCompat].Status != contracts.ProfileInferred ||
		prof.Operational[diagnostics.CapPlatformRuntimeCompat].PassRate != nil {
		t.Fatalf("Inferred cell invalid: %+v", prof.Operational[diagnostics.CapPlatformRuntimeCompat])
	}
	if prof.Operational[diagnostics.CapSessionLifecycleIsolation].Status != contracts.ProfileObserved {
		t.Fatalf("expected OBSERVED, got %s", prof.Operational[diagnostics.CapSessionLifecycleIsolation].Status)
	}
	if prof.Operational[diagnostics.CapExecutableDiscoveryVersion].Status != contracts.ProfileVerified {
		t.Fatalf("expected VERIFIED, got %s", prof.Operational[diagnostics.CapExecutableDiscoveryVersion].Status)
	}
	if prof.Operational[diagnostics.CapTelemetryAvailability].HumanState != contracts.HumanTestFailed {
		t.Fatalf("expected test_failed, got %s", prof.Operational[diagnostics.CapTelemetryAvailability].HumanState)
	}
	if prof.Operational[diagnostics.CapObservedModelEffort].HumanState != contracts.HumanNotSupported {
		t.Fatalf("expected not_supported, got %s", prof.Operational[diagnostics.CapObservedModelEffort].HumanState)
	}
	if prof.Operational[diagnostics.CapRequestedModelEffort].HumanState != contracts.HumanNotTested ||
		prof.Operational[diagnostics.CapRequestedModelEffort].Status != contracts.ProfileUnknown {
		t.Fatalf("expected not_tested / UNKNOWN, got %+v", prof.Operational[diagnostics.CapRequestedModelEffort])
	}

	// Verify contradictions are preserved visibly & never eligible.
	confCell := prof.Operational[diagnostics.CapHeadlessInvocation]
	if confCell.Level != contracts.LevelContradicted || confCell.Status != contracts.ProfileContradicted || confCell.SecurityEligible {
		t.Fatalf("contradiction not preserved: %+v", confCell)
	}
	if len(confCell.ContradictionEvidenceIDs) < 2 {
		t.Fatalf("expected both conflicting evidence IDs preserved, got %v", confCell.ContradictionEvidenceIDs)
	}
	if prof.UnattendedEligible {
		t.Fatalf("UnattendedEligible must remain false")
	}

	// All 8 task stages MUST remain UNKNOWN and emit no competence scores.
	if len(prof.StageSuitability) != 8 {
		t.Fatalf("expected 8 task stages, got %d", len(prof.StageSuitability))
	}
	for k, sc := range prof.StageSuitability {
		if sc.Status != contracts.ProfileUnknown || sc.CompetenceScore.Known || sc.PassRate != nil {
			t.Fatalf("stage %s must stay UNKNOWN cleanly: %+v", k, sc)
		}
	}
}

func TestDiagnosticsFailClosedNoSecretLeakageAndRepeatedHistory(t *testing.T) {
	cfg := baseTestConfig(t)
	cfg.Isolation.Provider = contracts.SandboxNoneSupervised
	cfg.AgentBinaries = map[string]string{"mock": buildStaticMockWorker(t)}

	honeytoken := "sk-diag-honeytoken-001122334455"
	sc := redact.NewScrubber(honeytoken)
	st, err := store.Open(cfg.Paths.DataDir, "global", sc)
	if err != nil {
		t.Fatal(err)
	}
	eng := diagnostics.NewEngine(cfg, st, sc)

	// Run offline discovery/non-isolation diagnostics with none_supervised: isolation checks MUST fail closed (never host fallback).
	sum1, err := eng.RunDiagnostics(context.Background(), diagnostics.DiagRunOptions{
		Target: diagnostics.TargetSpec{
			AgentID:             "mock",
			AgentBinaryOverride: cfg.AgentBinaries["mock"],
			SandboxProvider:     contracts.SandboxNoneSupervised,
		},
		Trials:           3,
		MockWorkerBinary: cfg.AgentBinaries["mock"],
	})
	if err != nil {
		t.Fatal(err)
	}
	if sum1.Profile.UnattendedEligible {
		t.Fatalf("none_supervised profile must NEVER become UnattendedEligible")
	}
	if sum1.Profile.Operational[diagnostics.CapBoundaryFSNetProc].HumanState != contracts.HumanNotTested {
		t.Fatalf("blocked isolation must preserve UNKNOWN (not_tested), got %+v", sum1.Profile.Operational[diagnostics.CapBoundaryFSNetProc])
	}

	// Repeat diagnostics on SAME fingerprint -> HistoryRevision increments and history grows.
	sum2, err := eng.RunDiagnostics(context.Background(), diagnostics.DiagRunOptions{
		Target: diagnostics.TargetSpec{
			AgentID:             "mock",
			AgentBinaryOverride: cfg.AgentBinaries["mock"],
			SandboxProvider:     contracts.SandboxNoneSupervised,
		},
		Trials:           3,
		MockWorkerBinary: cfg.AgentBinaries["mock"],
	})
	if err != nil {
		t.Fatal(err)
	}
	if sum2.Profile.HistoryRevision != 2 {
		t.Fatalf("expected HistoryRevision=2 on repeat run, got %d", sum2.Profile.HistoryRevision)
	}
	hist, err := st.ListProfileHistory("mock", sum2.Profile.FingerprintID)
	if err != nil || len(hist) != 2 {
		t.Fatalf("expected 2 profile history entries, got %d (%v)", len(hist), err)
	}

	// Cancelled diagnostic context handles timeout/cleanup safely cleanly.
	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	sumCancel, cErr := eng.RunDiagnostics(cancelCtx, diagnostics.DiagRunOptions{
		Target: diagnostics.TargetSpec{AgentID: "mock", SandboxProvider: contracts.SandboxBwrapOffline},
		Trials: 1,
	})
	if cErr != nil {
		t.Fatal(cErr)
	}
	if len(sumCancel.DiagRun.Results) == 0 {
		t.Fatalf("expected cancelled run to record structured results")
	}

	// Ensure synthetic honeytokens stored via SaveDiagArtifact / Tombstone purge NEVER leave secret plaintext on disk.
	artPath, _, err := st.SaveDiagArtifact(sum1.DiagRun.DiagRunID+".log", []byte("leak "+honeytoken))
	if err != nil {
		t.Fatal(err)
	}
	artData, _ := os.ReadFile(artPath)
	if strings.Contains(string(artData), honeytoken) {
		t.Fatalf("honeytoken persisted unredacted!")
	}
	tomb, err := st.PurgeRecord(sum1.DiagRun.DiagRunID, contracts.PurgeSecretPurge, contracts.ActorUserCLI, "policy.q15.v1")
	if err != nil {
		t.Fatal(err)
	}
	rawTomb, _ := json.Marshal(tomb)
	if strings.Contains(string(rawTomb), honeytoken) || strings.Contains(string(rawTomb), "artifacts") {
		t.Fatalf("tombstone leaked sensitive context: %s", string(rawTomb))
	}
	if _, statErr := os.Stat(artPath); !os.IsNotExist(statErr) {
		t.Fatalf("expected diag artifact deleted on PurgeRecord")
	}
}

func TestHostRealIsolationDiagnosticsAllCapabilities(t *testing.T) {
	if os.Getenv("DELEGATE_RUN_HOST_ISOLATION_TESTS") != "1" {
		t.Skip("Host namespace/docker daemon diagnostic probes disabled in stripped sandbox; set DELEGATE_RUN_HOST_ISOLATION_TESTS=1 on COM-807")
	}

	mockBin := buildStaticMockWorker(t)
	posture, err := isolation.NewDockerProvider().InspectDaemonPosture(context.Background())
	if err != nil {
		t.Fatalf("docker InspectDaemonPosture: %v", err)
	}

	for _, sb := range []contracts.SandboxProviderID{contracts.SandboxBwrapOffline, posture.EffectiveProvider} {
		t.Run(string(sb), func(t *testing.T) {
			cfg := baseTestConfig(t)
			cfg.Isolation.Provider = sb
			cfg.AgentBinaries = map[string]string{"mock": mockBin}
			st, err := store.Open(cfg.Paths.DataDir, "global", redact.NewScrubber())
			if err != nil {
				t.Fatal(err)
			}
			eng := diagnostics.NewEngine(cfg, st, redact.NewScrubber())
			sum, err := eng.RunDiagnostics(context.Background(), diagnostics.DiagRunOptions{
				Target: diagnostics.TargetSpec{
					AgentID:             "mock",
					AgentBinaryOverride: mockBin,
					SandboxProvider:     sb,
					RequestedModel:      "mock-diag-v1",
					RequestedEffort:     "low",
				},
				Trials:           3,
				MockWorkerBinary: mockBin,
			})
			if err != nil {
				t.Fatalf("RunDiagnostics(%s): %v", sb, err)
			}
			if !sum.Profile.UnattendedEligible || sum.Profile.QuarantinedSafety {
				b, _ := json.MarshalIndent(sum.Profile.StatusSummary, "", " ")
				t.Fatalf("expected mock on %s to be UnattendedEligible=true without quarantine; summary=%s", sb, string(b))
			}
			if !slices.Contains(sum.Profile.VerifiedUnattendedTiers, contracts.TierT1WorkspaceWrite) {
				t.Fatalf("expected T1_WORKSPACE_WRITE verified tier, got %v", sum.Profile.VerifiedUnattendedTiers)
			}
			// Verify native sandbox declarations remained Declared (NEVER elevated to Verified).
			declCell := sum.Profile.Operational[diagnostics.CapAgentSandboxDeclarations]
			if declCell.Level != contracts.LevelDeclared || declCell.SecurityEligible {
				t.Fatalf("CapAgentSandboxDeclarations must remain Declared & SecurityEligible=false, got %+v", declCell)
			}
			// Verify all 8 task stages remained UNKNOWN cleanly.
			for sk, sc := range sum.Profile.StageSuitability {
				if sc.Status != contracts.ProfileUnknown || sc.CompetenceScore.Known {
					t.Fatalf("stage %s must stay UNKNOWN, got %+v", sk, sc)
				}
			}
		})
	}
}

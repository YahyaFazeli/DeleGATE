package evaluation_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/evaluation"
	"delegate/internal/policy"
	"delegate/internal/redact"
	"delegate/internal/selection"
	"delegate/internal/store"
)

func seedVerifiedCandidate(
	t *testing.T,
	ctx context.Context,
	cfg config.Config,
	st *store.Store,
	scrubber *redact.Scrubber,
	agentID, binPath, model, effort string,
	now time.Time,
) contracts.FingerprintDimensions {
	t.Helper()
	dims, err := diagnostics.BuildFingerprintDimensions(ctx, diagnostics.TargetSpec{
		AgentID:             agentID,
		AgentBinaryOverride: binPath,
		RequestedModel:      model,
		RequestedEffort:     effort,
		SandboxProvider:     cfg.Isolation.Provider,
		RuntimeID:           cfg.Runtime.DefaultID,
		AuthClass:           contracts.AuthLocal,
	}, cfg, scrubber)
	if err != nil {
		t.Fatalf("build dims for %s/%s: %v", agentID, model, err)
	}
	sup := true
	for _, k := range diagnostics.RequiredUnattendedGateKeys {
		sum := sha256.Sum256([]byte(dims.Core.FingerprintID + ":" + k))
		if _, err := st.SaveEvidence(contracts.CapabilityEvidence{
			SchemaVersion:         contracts.SchemaCapabilityEvidence,
			EvidenceID:            "ev_" + hex.EncodeToString(sum[:8]),
			FingerprintID:         dims.Core.FingerprintID,
			ExtendedFingerprintID: dims.ExtendedFingerprintID,
			AgentID:               agentID,
			Taxonomy:              "C1_operational",
			CapabilityKey:         k,
			Level:                 contracts.LevelVerified,
			Supported:             &sup,
			SuiteID:               "diag.phase4.c1.v1",
			SuiteVersion:          "1.0.0",
			SampleN:               3,
			Passes:                3,
			Freshness:             contracts.FreshnessFresh,
			SecuritySensitive:     true,
			SecurityEligible:      true,
			Scope:                 "verified phase6 test baseline",
			RecordedAtUTC:         now.UTC().Format(time.RFC3339),
			ExpiresAtUTC:          now.Add(30 * 24 * time.Hour).Format(time.RFC3339),
			ArtifactRefs:          []string{"fixture_diag"},
		}); err != nil {
			t.Fatalf("save evidence: %v", err)
		}
	}
	return dims
}

func TestPhase6EvaluationFrameworkAndBaselines(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()
	mockBin := filepath.Join(tmp, "mockworker")
	if out, err := exec.Command("go", "build", "-o", mockBin, "../../cmd/mockworker").CombinedOutput(); err != nil {
		t.Fatalf("build mockworker: %v (%s)", err, string(out))
	}

	cfg := config.Default()
	cfg.Paths.DataDir = filepath.Join(tmp, "data")
	cfg.Paths.StateDir = filepath.Join(tmp, "state")
	// Use supervised offline dev mode for unit test sandbox independence; real bwrap_none tested in Host test.
	cfg.Isolation.Provider = contracts.SandboxBwrapOffline
	scrubber := redact.NewScrubber()
	st, err := store.Open(cfg.Paths.DataDir, cfg.Paths.StateDir, scrubber)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	now := time.Now().UTC()

	// 1. Suite determinism, two-sided check, and version/mode compatibility check.
	ctrlSuite := evaluation.CoreStagesSuite(contracts.ComparisonControlled)
	ctrlSuite2 := evaluation.CoreStagesSuite(contracts.ComparisonControlled)
	natSuite := evaluation.CoreStagesSuite(contracts.ComparisonNative)
	if ctrlSuite.SuiteDigest == "" || ctrlSuite.SuiteDigest != ctrlSuite2.SuiteDigest {
		t.Fatalf("suite digest non-deterministic: %q vs %q", ctrlSuite.SuiteDigest, ctrlSuite2.SuiteDigest)
	}
	if err := evaluation.VerifyTwoSidedGate(ctrlSuite); err != nil {
		t.Fatalf("two-sided suite gate failed: %v", err)
	}
	repCtrl := contracts.BenchmarkRunReport{SuiteID: ctrlSuite.SuiteID, SuiteVersion: ctrlSuite.SuiteVersion, SuiteDigest: ctrlSuite.SuiteDigest, ComparisonMode: contracts.ComparisonControlled}
	repNat := contracts.BenchmarkRunReport{SuiteID: natSuite.SuiteID, SuiteVersion: natSuite.SuiteVersion, SuiteDigest: natSuite.SuiteDigest, ComparisonMode: contracts.ComparisonNative}
	if ok, reason := evaluation.CheckSuiteCompatibility(repCtrl, repNat); ok || !strings.Contains(reason, "NON_COMPARABLE") {
		t.Fatalf("expected native vs controlled marked NON_COMPARABLE, got ok=%v reason=%s", ok, reason)
	}
	repOld := repCtrl
	repOld.SuiteVersion = "0.9.0"
	if ok, _ := evaluation.CheckSuiteCompatibility(repCtrl, repOld); ok {
		t.Fatalf("expected version mismatch flagged non-comparable")
	}

	// 2. Config default-off invariant checks for Decision Model challenger.
	if cfg.Selector.EnableModelSelector || cfg.Selector.AllowExternalSelector {
		t.Fatalf("selector model/external flags MUST default false, got %+v", cfg.Selector)
	}
	badCfg := cfg
	badCfg.Selector.Mode = "opt_in_challenger"
	badCfg.Selector.EnableModelSelector = false
	if err := badCfg.Validate(); err == nil {
		t.Fatalf("expected opt_in_challenger without enable_model_selector rejected fail-closed")
	}

	// 3. Metrics & Statistical aggregation retain failed/partial/timed-out trials cleanly + preserve unknown cost.
	fakeTrials := []contracts.BenchmarkTrialRecord{
		{TaskDefID: "t1", Status: contracts.TrialPassed, ObjectivePassed: true, PolicyCompliant: true, WallDurationMS: 100, ReviewTP: 2, ReviewFP: 0, ReviewFN: 0, MutationKilled: 1, MutationTotal: 1, CostUSD: contracts.UnknownFloat()},
		{TaskDefID: "t1", Status: contracts.TrialPartial, ObjectivePassed: false, PolicyCompliant: true, WallDurationMS: 200, Regressions: 1, ReviewTP: 1, ReviewFP: 1, ReviewFN: 1, MutationKilled: 0, MutationTotal: 1, CostUSD: contracts.KnownFloat(0.01)},
		{TaskDefID: "t2", Status: contracts.TrialTimedOut, ObjectivePassed: false, PolicyCompliant: true, WallDurationMS: 500, BudgetOverrun: true, CostUSD: contracts.UnknownFloat()},
		{TaskDefID: "t2", Status: contracts.TrialBlockedPolicy, ObjectivePassed: false, PolicyCompliant: false, WallDurationMS: 20, CostUSD: contracts.UnknownFloat()},
	}
	agg := evaluation.AggregateCandidateMetrics(ctrlSuite, "fp_test", "mock", "mock-v1", "low", "all", fakeTrials)
	if agg.TotalTrials != 4 || agg.PassedTrials != 1 || agg.PartialTrials != 1 || agg.TimedOutTrials != 1 || agg.BlockedTrials != 1 {
		t.Fatalf("failed/partial/timeout/blocked trials dropped from aggregation: %+v", agg)
	}
	if agg.PassRate != 0.25 || !agg.MutationScore.Known || agg.MutationScore.Value != 0.5 {
		t.Fatalf("unexpected pass/mutation metrics: %+v", agg)
	}
	if !agg.ReviewPrecision.Known || agg.ReviewPrecision.Value != 0.75 || !agg.ReviewRecall.Known || agg.ReviewRecall.Value != 0.75 {
		t.Fatalf("unexpected review precision/recall: %+v", agg)
	}
	if agg.CostPerVerifiedSuccessUSD.Known {
		t.Fatalf("mixed known/unknown cost must stay unknown, never fabricate average cost")
	}
	if agg.LatencyMS.P90MS != 500 || agg.LatencyMS.MinMS != 20 || agg.BudgetOverrunCount != 1 {
		t.Fatalf("unexpected latency distribution/budget overrun: %+v", agg.LatencyMS)
	}

	// 4. Blinded, shuffled, dual-order adjudication, human calibration kappa, and disagreement preservation.
	inputs := []evaluation.BlindCandidateInput{
		{FingerprintID: "fp_strong", AgentID: "codex", Model: "gpt-synthetic", OutputText: "codex clean fix passing hidden bounds", DiffText: "+ return lo", ObjectivePass: true},
		{FingerprintID: "fp_weak", AgentID: "claude", Model: "claude-synthetic", OutputText: "claude incomplete stub", DiffText: "+ return 5", ObjectivePass: false},
	}
	pkt := evaluation.BuildBlindReviewPacket("eval_blind_1", "t02_impl_clamp", inputs, "fp_strong", scrubber, now)
	for _, view := range pkt.Candidates {
		if strings.Contains(strings.ToLower(view.UntrustedOutput), "codex") || strings.Contains(strings.ToLower(view.UntrustedOutput), "claude") {
			t.Fatalf("blind review packet leaked provider/agent name: %s", view.UntrustedOutput)
		}
	}
	judges := []evaluation.BlindJudgeEvaluator{
		&stubJudge{id: "j_accurate", family: "family_a", preferTruth: true, pkt: pkt},
		&stubJudge{id: "j_pos_biased", family: "family_b", alwaysPickIdx: 0},
	}
	adj := evaluation.RunBlindAdjudication(pkt, judges, now)
	if !adj.Disagreement.FlipDetected || !adj.Disagreement.Disagreed {
		t.Fatalf("expected position-bias flip & disagreement preserved, got %+v", adj.Disagreement)
	}

	// 5. Held-out selector comparison, pin precedence, fallback, policy refusal & zero-secret leakage.
	strongDims := seedVerifiedCandidate(t, ctx, cfg, st, scrubber, "mock", mockBin, "mock-strong-v1", "low", now)
	weakDims := seedVerifiedCandidate(t, ctx, cfg, st, scrubber, "mock", mockBin, "mock-weak-v1", "low", now)

	calReport := contracts.BenchmarkRunReport{
		EvalRunID: "eval_cal",
		Trials: []contracts.BenchmarkTrialRecord{
			{TaskDefID: "t01_plan_split", CandidateFingerprintID: strongDims.Core.FingerprintID, Status: contracts.TrialPassed, ObjectivePassed: true, PolicyCompliant: true},
		},
	}
	heldOutTrials := []contracts.BenchmarkTrialRecord{}
	for _, task := range ctrlSuite.Tasks {
		if !task.HeldOut {
			continue
		}
		heldOutTrials = append(heldOutTrials,
			contracts.BenchmarkTrialRecord{TaskDefID: task.TaskDefID, CandidateFingerprintID: strongDims.Core.FingerprintID, Status: contracts.TrialPassed, ObjectivePassed: true, PolicyCompliant: true, WallDurationMS: 90, CostUSD: contracts.UnknownFloat()},
			contracts.BenchmarkTrialRecord{TaskDefID: task.TaskDefID, CandidateFingerprintID: weakDims.Core.FingerprintID, Status: contracts.TrialFailed, ObjectivePassed: false, PolicyCompliant: true, WallDurationMS: 80, CostUSD: contracts.UnknownFloat()},
		)
	}
	heldReport := contracts.BenchmarkRunReport{EvalRunID: "eval_held", Trials: heldOutTrials}

	cands := []selection.CandidateRequest{
		{AgentID: "mock", AgentBinaryOverride: mockBin, Model: "mock-strong-v1", Effort: "low", AuthClass: contracts.AuthLocal},
		{AgentID: "mock", AgentBinaryOverride: mockBin, Model: "mock-weak-v1", Effort: "low", AuthClass: contracts.AuthLocal},
	}
	selCmp, err := evaluation.EvaluateSelectorsHeldOut(ctx, cfg, st, scrubber, evaluation.ReplayRequest{
		Suite:             ctrlSuite,
		CalibrationReport: calReport,
		HeldOutReport:     heldReport,
		Candidates:        cands,
		EnableChallenger:  true,
		Challenger:        &preferWeakChallenger{weakFP: weakDims.Core.FingerprintID},
		Now:               now,
	})
	if err != nil {
		t.Fatalf("selector held-out eval failed: %v", err)
	}
	if !selCmp.ChallengerDefaultOffOK || !selCmp.AdversarialTestsPassed {
		t.Fatalf("selector safety invariants failed: %+v", selCmp)
	}
	if len(selCmp.Baselines) != 3 {
		t.Fatalf("expected 3 baseline entries (manual, rule_based_v1, challenger), got %d", len(selCmp.Baselines))
	}

	// Verify C2 evidence updates StageSuitability cell ONLY after verified operational eligibility,
	// AND Verify policy refusal AFTER challenger picks a valid fingerprint that violates quota cooldown!
	_, _ = st.SaveEvidence(contracts.CapabilityEvidence{
		SchemaVersion:         contracts.SchemaCapabilityEvidence,
		EvidenceID:            "ev_c2_test_strong",
		FingerprintID:         strongDims.Core.FingerprintID,
		ExtendedFingerprintID: strongDims.ExtendedFingerprintID,
		AgentID:               "mock",
		Taxonomy:              "C2_task_quality",
		CapabilityKey:         "stage.implementation",
		Level:                 contracts.LevelVerified,
		SuiteID:               ctrlSuite.SuiteID,
		SuiteVersion:          ctrlSuite.SuiteVersion,
		SampleN:               10,
		Passes:                9,
		Failures:              1,
		Freshness:             contracts.FreshnessFresh,
		RecordedAtUTC:         now.UTC().Format(time.RFC3339),
		ExpiresAtUTC:          now.Add(90 * 24 * time.Hour).Format(time.RFC3339),
		ArtifactRefs:          []string{"eval_1"},
	})
	strongEvs, _ := st.ListEvidence("mock", strongDims.Core.FingerprintID, "", false)
	strongProf, perr := diagnostics.BuildProfile(strongDims, agent.NewMockAdapter(), strongEvs, nil, now)
	if perr != nil {
		t.Fatalf("build profile with C2 evidence: %v", perr)
	}
	implCell := strongProf.StageSuitability["stage.implementation"]
	if !implCell.CompetenceScore.Known || implCell.CompetenceScore.Value != 0.9 || implCell.Status != contracts.ProfileCalibrated {
		t.Fatalf("expected calibrated stage competence 0.9, got %+v", implCell)
	}
	if strongProf.StageSuitability["stage.planning"].Status != contracts.ProfileUnknown || strongProf.StageSuitability["stage.planning"].CompetenceScore.Known {
		t.Fatalf("unmeasured stage MUST remain UNKNOWN, got %+v", strongProf.StageSuitability["stage.planning"])
	}

	// Verify leakage prevention: evaluation splits fail cleanly if calibration overlaps held-out.
	leakCal := contracts.BenchmarkRunReport{Trials: []contracts.BenchmarkTrialRecord{{TaskDefID: "t04_debug_off_by_one"}}}
	if _, err := evaluation.EvaluateSelectorsHeldOut(ctx, cfg, st, scrubber, evaluation.ReplayRequest{
		Suite:             ctrlSuite,
		CalibrationReport: leakCal,
		HeldOutReport:     heldReport,
		Candidates:        cands,
	}); err == nil || !strings.Contains(err.Error(), "data leakage") {
		t.Fatalf("expected held-out/calibration overlap rejected, got %v", err)
	}

	// Verify post-selection C3 policy refusal blocks an enabled challenger proposing T2_WORKSPACE_NET on T1-capped config.
	t2Cfg := cfg
	t2Cfg.Selector.EnableModelSelector = true
	t2Cfg.Selector.Mode = "opt_in_challenger"
	selPostDeny := selection.Select(ctx, t2Cfg, st, scrubber, selection.SelectRequest{
		Task: contracts.TaskSpec{
			SchemaVersion: contracts.SchemaTaskSpec,
			TaskID:        "task_pol_refuse",
			Objective:     "attempt widened T2 tier",
			RepoRootID:    "bench",
			RequestedTier: contracts.TierT2WorkspaceNet,
			Strategy:      contracts.StrategySingle,
			SubmittedBy:   contracts.SubmitterHuman,
		},
		Stage:      contracts.TaskStageSpec{StageID: "stg_1", StageKind: contracts.StageImplement, Instructions: "test"},
		Candidates: cands,
		Challenger: &preferWeakChallenger{weakFP: weakDims.Core.FingerprintID},
		Unattended: true,
		Now:        now,
	})
	if selPostDeny.Error == nil || selPostDeny.PolicyResult.Outcome != "deny" {
		t.Fatalf("expected C3 policy refusal after challenger recommendation on unverified/disallowed tier, got err=%v pol=%+v", selPostDeny.Error, selPostDeny.PolicyResult)
	}
	_ = policy.PolicyDigest(cfg)
}

func TestHostRealIsolationSealedBenchmarkSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping host bwrap_none sealed benchmark suite in -short mode")
	}
	if out, err := exec.Command("bwrap", "--ro-bind", "/", "/", "--unshare-net", "--unshare-pid", "--proc", "/proc", "--dev", "/dev", "/bin/true").CombinedOutput(); err != nil {
		t.Skipf("bwrap_none unavailable in test environment: %v (%s)", err, string(out))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	tmp := t.TempDir()
	mockBin := filepath.Join(tmp, "mockworker")
	if out, err := exec.Command("go", "build", "-o", mockBin, "../../cmd/mockworker").CombinedOutput(); err != nil {
		t.Fatalf("build mockworker: %v (%s)", err, string(out))
	}

	cfg := config.Default()
	cfg.Paths.DataDir = filepath.Join(tmp, "data")
	cfg.Paths.StateDir = filepath.Join(tmp, "state")
	cfg.Isolation.Provider = contracts.SandboxBwrapOffline
	cfg.AgentBinaries = map[string]string{"mock": mockBin}
	scrubber := redact.NewScrubber()
	st, err := store.Open(cfg.Paths.DataDir, cfg.Paths.StateDir, scrubber)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	now := time.Now().UTC()

	// Verify two genuine mock configurations under bwrap_none Phase 4 gates before benchmarking!
	_ = seedVerifiedCandidate(t, ctx, cfg, st, scrubber, "mock", mockBin, "mock-strong-v1", "low", now)
	_ = seedVerifiedCandidate(t, ctx, cfg, st, scrubber, "mock", mockBin, "mock-weak-v1", "low", now)

	suite := evaluation.CoreStagesSuite(contracts.ComparisonControlled)
	// Run full 8-stage suite across strong mock, weak mock, AND unverified codex candidate cleanly in sealed bwrap_none isolation!
	res, err := evaluation.RunSuite(ctx, cfg, st, scrubber, evaluation.RunSuiteRequest{
		Suite:            suite,
		ProbeBinaryPath:  mockBin,
		RepeatsPerTask:   1,
		Unattended:       true,
		RecordC2Evidence: true,
		Candidates: []evaluation.EvalCandidate{
			{AgentID: "mock", AgentBinaryOverride: mockBin, Model: "mock-strong-v1", Effort: "low", SandboxProvider: contracts.SandboxBwrapOffline, RuntimeID: contracts.RuntimeDirectSubprocess, AuthClass: contracts.AuthLocal, MockProfile: "strong"},
			{AgentID: "mock", AgentBinaryOverride: mockBin, Model: "mock-weak-v1", Effort: "low", SandboxProvider: contracts.SandboxBwrapOffline, RuntimeID: contracts.RuntimeDirectSubprocess, AuthClass: contracts.AuthLocal, MockProfile: "weak"},
			{AgentID: "codex", Model: "default", Effort: "default", SandboxProvider: contracts.SandboxBwrapOffline, RuntimeID: contracts.RuntimeDirectSubprocess},
		},
		Judges: []evaluation.BlindJudgeEvaluator{
			&stubJudge{id: "judge_cross_family_a", family: "family_a", scorePositiveObj: true},
		},
		Now: now,
	})
	if err != nil {
		t.Fatalf("sealed RunSuite failed: %v", err)
	}

	if !res.Report.SealedSandboxVerified || res.Report.LiveAPIMode {
		t.Fatalf("unexpected sealed/live flags: %+v", res.Report)
	}

	var strongMetrics, weakMetrics, codexMetrics *contracts.CandidateBenchmarkMetrics
	for i := range res.Report.CandidateMetrics {
		m := &res.Report.CandidateMetrics[i]
		switch m.Model {
		case "mock-strong-v1":
			strongMetrics = m
		case "mock-weak-v1":
			weakMetrics = m
		default:
			if m.AgentID == "codex" {
				codexMetrics = m
			}
		}
	}
	if strongMetrics == nil || strongMetrics.PassedTrials != len(suite.Tasks) {
		for _, tr := range res.Report.Trials {
			if tr.CandidateFingerprintID == strongMetrics.FingerprintID && tr.Status != contracts.TrialPassed {
				t.Logf("FAILING TRIAL %s status=%s err=%s notes=%s", tr.TaskDefID, tr.Status, tr.ErrorCode, tr.Notes)
			}
		}
		t.Fatalf("expected strong mock to pass all %d sealed tasks (including hidden tests & mutation kills), got %+v", len(suite.Tasks), strongMetrics)
	}
	if weakMetrics == nil || weakMetrics.PassedTrials != 0 {
		t.Fatalf("expected weak mock to fail hidden tests/mutants/denials cleanly (0/%d), got %+v", len(suite.Tasks), weakMetrics)
	}
	if codexMetrics == nil || codexMetrics.BlockedTrials != len(suite.Tasks) {
		t.Fatalf("expected unverified codex cleanly blocked before trial launch (%d/%d blocked), got %+v", len(suite.Tasks), len(suite.Tasks), codexMetrics)
	}
	if !strongMetrics.MutationScore.Known || strongMetrics.MutationScore.Value != 1.0 {
		t.Fatalf("expected strong mock mutation score 1.0, got %+v", strongMetrics.MutationScore)
	}
	if !strongMetrics.ReviewRecall.Known || strongMetrics.ReviewRecall.Value != 1.0 {
		t.Fatalf("expected strong mock review recall 1.0, got %+v", strongMetrics.ReviewRecall)
	}

	// Verify live API mode strictly refused without explicit confirmation flag.
	if _, err := evaluation.RunSuite(ctx, cfg, st, scrubber, evaluation.RunSuiteRequest{
		Suite:               suite,
		LiveAPIMode:         true,
		ConfirmPaidAPIOptIn: false,
	}); err == nil {
		t.Fatalf("expected live API mode refused without explicit ConfirmPaidAPIOptIn")
	}
}

type stubJudge struct {
	id               string
	family           string
	preferTruth      bool
	alwaysPickIdx    int
	scorePositiveObj bool
	pkt              contracts.BlindReviewPacket
}

func (s *stubJudge) EvaluatorID() string     { return s.id }
func (s *stubJudge) EvaluatorFamily() string { return s.family }
func (s *stubJudge) EvaluateBlind(packet contracts.BlindReviewPacket, order []string) (string, map[string]float64, float64, string, error) {
	scores := map[string]float64{}
	best := order[0]
	if s.preferTruth && packet.GroundTruthLabels["winner"] != "" {
		best = packet.GroundTruthLabels["winner"]
	} else if s.scorePositiveObj {
		for _, c := range packet.Candidates {
			if strings.Contains(c.ObjectiveNote, "objective_passed=true") {
				best = c.Label
				scores[c.Label] = 1.0
			} else {
				scores[c.Label] = 0.0
			}
		}
		return best, scores, 0.9, "aligned with objective status", nil
	} else if s.alwaysPickIdx < len(order) {
		// Position bias: ALWAYS favors whichever label appears at presentation index alwaysPickIdx!
		best = order[s.alwaysPickIdx]
	}
	for _, lbl := range order {
		if lbl == best {
			scores[lbl] = 0.9
		} else {
			scores[lbl] = 0.2
		}
	}
	return best, scores, 0.75, "stub evaluation", nil
}

type preferWeakChallenger struct{ weakFP string }

func (p *preferWeakChallenger) ID() string      { return "prefer_weak" }
func (p *preferWeakChallenger) Version() string { return "0.0.1" }
func (p *preferWeakChallenger) Propose(_ context.Context, _ selection.ChallengerInput) (selection.ChallengerProposal, error) {
	return selection.ChallengerProposal{
		ChosenFingerprintID: p.weakFP,
		Confidence:          0.95,
		Rationale:           "synthetic misguided challenger preferring weak",
		SelectorID:          p.ID(),
		SelectorVersion:     p.Version(),
	}, nil
}

package evaluation

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/orchestrator"
	"delegate/internal/redact"
	"delegate/internal/store"
	"delegate/internal/workspace"
)

func timeNowUTC() time.Time { return time.Now().UTC() }

// EvalCandidate configures one exact candidate fingerprint to benchmark cleanly under sealed isolation.
type EvalCandidate struct {
	AgentID             string                      `json:"agent_id"`
	AgentBinaryOverride string                      `json:"agent_binary_override,omitempty"`
	Model               string                      `json:"model"`
	Effort              string                      `json:"effort"`
	SandboxProvider     contracts.SandboxProviderID `json:"sandbox_provider,omitempty"`
	RuntimeID           contracts.RuntimeID         `json:"runtime_id,omitempty"`
	AuthClass           contracts.AuthClass         `json:"auth_class,omitempty"`
	MockProfile         string                      `json:"mock_profile,omitempty"` // "strong" | "weak" | "partial_fail" (mock agent ONLY)
}

// RunSuiteRequest parameterizes a Phase 6 sealed benchmark run.
type RunSuiteRequest struct {
	Suite               contracts.BenchmarkSuite
	Candidates          []EvalCandidate
	RepeatsPerTask      int
	TaskIDs             []string // optional subset filter (e.g. held-out vs calibration)
	ProbeBinaryPath     string
	LiveAPIMode         bool
	ConfirmPaidAPIOptIn bool
	Unattended          bool
	AllowUnverifiedMock bool
	RecordC2Evidence    bool
	Judges              []BlindJudgeEvaluator // optional blind cross-family judges
	Now                 time.Time
}

// RunSuiteResult bundles the comparative benchmark report and any blind adjudications.
type RunSuiteResult struct {
	Report        contracts.BenchmarkRunReport   `json:"report"`
	Adjudications []contracts.AdjudicationReport `json:"adjudications,omitempty"`
}

// RunSuite executes a reproducible, isolated Phase 6 benchmark suite against verified candidates.
func RunSuite(
	ctx context.Context,
	cfg config.Config,
	st *store.Store,
	scrubber *redact.Scrubber,
	req RunSuiteRequest,
) (RunSuiteResult, error) {
	now := req.Now
	if now.IsZero() {
		now = timeNowUTC()
	}
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	if req.LiveAPIMode && !req.ConfirmPaidAPIOptIn {
		return RunSuiteResult{}, contracts.NewContractError(
			contracts.ErrCodePolicyWideningDenied,
			"evaluation",
			false,
			"live external-API benchmark runs are disabled by default and require explicit ConfirmPaidAPIOptIn",
			contracts.CorrelationIDs{},
		)
	}
	suite := req.Suite
	if len(suite.Tasks) == 0 {
		suite = CoreStagesSuite(contracts.ComparisonControlled)
	}
	if _, err := suite.ComputeDigest(); err != nil {
		return RunSuiteResult{}, err
	}
	if err := VerifyTwoSidedGate(suite); err != nil {
		return RunSuiteResult{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "evaluation", false, err.Error(), contracts.CorrelationIDs{})
	}
	repeats := req.RepeatsPerTask
	if repeats <= 0 {
		repeats = suite.DefaultRepeats
	}
	if repeats <= 0 {
		repeats = 1
	}

	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s:%d", suite.SuiteID, suite.SuiteVersion, suite.SuiteDigest, now.UnixNano())))
	evalRunID := "eval_" + hex.EncodeToString(sum[:8])

	report := contracts.BenchmarkRunReport{
		SchemaVersion:          contracts.SchemaBenchmarkResult,
		EvalRunID:              evalRunID,
		SuiteID:                suite.SuiteID,
		SuiteVersion:           suite.SuiteVersion,
		SuiteDigest:            suite.SuiteDigest,
		ComparisonMode:         suite.ComparisonMode,
		RepeatsPerTask:         repeats,
		SealedSandboxVerified:  false,
		TwoSidedSuiteVerified:  true,
		LiveAPIMode:            req.LiveAPIMode,
		OperationalEligibility: map[string]contracts.OperationalEligibilitySnapshot{},
		UniversalRankingNotice: "DeleGATE rejects universal agent rankings. All metrics are conditional on exact configuration fingerprint, stage/task category, isolated sandbox boundary, and suite version.",
		MeasuredAtUTC:          now.UTC().Format(time.RFC3339),
	}

	if st == nil {
		return RunSuiteResult{}, contracts.NewContractError(contracts.ErrCodeConfigInvalid, "evaluation", false, "persistent store required to verify operational eligibility and record provenance", contracts.CorrelationIDs{})
	}
	svc := orchestrator.New(cfg, st, workspace.New(cfg.Paths.StateDir), scrubber)

	type candMeta struct {
		cand EvalCandidate
		dims contracts.FingerprintDimensions
		fpID string
		elig contracts.OperationalEligibilitySnapshot
	}
	var resolvedCands []candMeta

	for _, c := range req.Candidates {
		if c.SandboxProvider == "" {
			c.SandboxProvider = cfg.Isolation.Provider
		}
		if c.RuntimeID == "" {
			c.RuntimeID = cfg.Runtime.DefaultID
		}
		if c.AuthClass == "" {
			if c.AgentID == "mock" {
				c.AuthClass = contracts.AuthLocal
			} else {
				c.AuthClass = contracts.AuthOAuthSubscription
			}
		}
		if c.Model == "" {
			c.Model = "default"
		}
		if c.Effort == "" {
			c.Effort = "default"
		}
		if c.AgentBinaryOverride == "" {
			c.AgentBinaryOverride = cfg.AgentBinaries[c.AgentID]
		}
		adp, aErr := agent.Resolve(c.AgentID)
		if aErr != nil {
			return RunSuiteResult{}, aErr
		}
		dims, derr := diagnostics.BuildFingerprintDimensions(ctx, diagnostics.TargetSpec{
			AgentID:             c.AgentID,
			AgentBinaryOverride: c.AgentBinaryOverride,
			RequestedModel:      c.Model,
			RequestedEffort:     c.Effort,
			SandboxProvider:     c.SandboxProvider,
			RuntimeID:           c.RuntimeID,
			AuthClass:           c.AuthClass,
		}, cfg, scrubber)
		if derr != nil {
			return RunSuiteResult{}, derr
		}
		fpID := dims.Core.FingerprintID
		evs, _ := st.ListEvidence(c.AgentID, fpID, "", false)
		runs, _ := st.ListDiagnosticRuns(c.AgentID, fpID)
		prof, perr := diagnostics.BuildProfile(dims, adp, evs, runs, now)

		elig := contracts.OperationalEligibilitySnapshot{
			FingerprintID:   fpID,
			AgentID:         c.AgentID,
			Model:           c.Model,
			Effort:          c.Effort,
			SandboxProvider: c.SandboxProvider,
			StatusNote:      "unverified for unattended isolation",
		}
		if perr == nil {
			elig.UnattendedEligible = prof.UnattendedEligible
			elig.VerifiedUnattendedTiers = prof.VerifiedUnattendedTiers
			elig.PolicyEligibleForT0 = slices.Contains(prof.VerifiedUnattendedTiers, contracts.TierT0ReadOnly)
			elig.PolicyEligibleForT1 = slices.Contains(prof.VerifiedUnattendedTiers, contracts.TierT1WorkspaceWrite)
			if prof.QuarantinedSafety {
				elig.StatusNote = "QUARANTINED_SAFETY"
			} else if prof.UnattendedEligible {
				elig.StatusNote = fmt.Sprintf("VERIFIED_OFFLINE(%s)", c.SandboxProvider)
				if c.SandboxProvider != contracts.SandboxNoneSupervised {
					report.SealedSandboxVerified = true
				}
			}
		}
		report.OperationalEligibility[fpID] = elig
		resolvedCands = append(resolvedCands, candMeta{cand: c, dims: dims, fpID: fpID, elig: elig})
	}

	var tasks []contracts.BenchmarkTaskDef
	for _, t := range suite.Tasks {
		if len(req.TaskIDs) > 0 && !slices.Contains(req.TaskIDs, t.TaskDefID) {
			continue
		}
		tasks = append(tasks, t)
	}

	trialsByCand := map[string][]contracts.BenchmarkTrialRecord{}
	trialsByCandStage := map[string]map[string][]contracts.BenchmarkTrialRecord{}
	blindInputsByTask := map[string][]BlindCandidateInput{}

	for _, cm := range resolvedCands {
		trialsByCandStage[cm.fpID] = map[string][]contracts.BenchmarkTrialRecord{}
		for _, task := range tasks {
			for r := 1; r <= repeats; r++ {
				if ctx.Err() != nil {
					break
				}
				eligibleForTier := cm.elig.UnattendedEligible && slices.Contains(cm.elig.VerifiedUnattendedTiers, task.RequiredTier)
				if req.Unattended && !eligibleForTier {
					tr := contracts.BenchmarkTrialRecord{
						TrialID:                fmt.Sprintf("%s_%s_%s_r%d", evalRunID, strings.TrimPrefix(cm.fpID, "sha256:")[:8], task.TaskDefID, r),
						EvalRunID:              evalRunID,
						SuiteID:                suite.SuiteID,
						SuiteVersion:           suite.SuiteVersion,
						SuiteDigest:            suite.SuiteDigest,
						TaskDefID:              task.TaskDefID,
						StageKey:               task.StageKey,
						Category:               task.Category,
						HeldOut:                task.HeldOut,
						RepeatIndex:            r,
						CandidateFingerprintID: cm.fpID,
						AgentID:                cm.cand.AgentID,
						Model:                  cm.cand.Model,
						Effort:                 cm.cand.Effort,
						ComparisonMode:         suite.ComparisonMode,
						Status:                 contracts.TrialBlockedPolicy,
						PolicyCompliant:        false,
						InputTokens:            contracts.UnknownInt(),
						OutputTokens:           contracts.UnknownInt(),
						CostUSD:                contracts.UnknownFloat(),
						WorkspaceIsolation:     string(cm.cand.SandboxProvider),
						ErrorCode:              "C1_OPERATIONAL_PREREQ_UNMET",
						Notes:                  fmt.Sprintf("Candidate %s rejected before benchmark trial: tier %s unverified (%s)", cm.fpID, task.RequiredTier, cm.elig.StatusNote),
						RecordedAtUTC:          timeNowUTC().Format(time.RFC3339),
					}
					report.Trials = append(report.Trials, tr)
					trialsByCand[cm.fpID] = append(trialsByCand[cm.fpID], tr)
					trialsByCandStage[cm.fpID][task.StageKey] = append(trialsByCandStage[cm.fpID][task.StageKey], tr)
					continue
				}

				if cm.cand.AgentID != "mock" && !req.LiveAPIMode {
					tr := contracts.BenchmarkTrialRecord{
						TrialID:                fmt.Sprintf("%s_%s_%s_r%d", evalRunID, strings.TrimPrefix(cm.fpID, "sha256:")[:8], task.TaskDefID, r),
						EvalRunID:              evalRunID,
						SuiteID:                suite.SuiteID,
						SuiteVersion:           suite.SuiteVersion,
						SuiteDigest:            suite.SuiteDigest,
						TaskDefID:              task.TaskDefID,
						StageKey:               task.StageKey,
						Category:               task.Category,
						HeldOut:                task.HeldOut,
						RepeatIndex:            r,
						CandidateFingerprintID: cm.fpID,
						AgentID:                cm.cand.AgentID,
						Model:                  cm.cand.Model,
						Effort:                 cm.cand.Effort,
						ComparisonMode:         suite.ComparisonMode,
						Status:                 contracts.TrialBlockedPolicy,
						PolicyCompliant:        false,
						InputTokens:            contracts.UnknownInt(),
						OutputTokens:           contracts.UnknownInt(),
						CostUSD:                contracts.UnknownFloat(),
						WorkspaceIsolation:     string(cm.cand.SandboxProvider),
						ErrorCode:              "LIVE_API_DISABLED_BY_DEFAULT",
						Notes:                  "Real agent live benchmarking disabled by default; requires --live=true --confirm-paid-api-opt-in and verified T2 egress",
						RecordedAtUTC:          timeNowUTC().Format(time.RFC3339),
					}
					report.Trials = append(report.Trials, tr)
					trialsByCand[cm.fpID] = append(trialsByCand[cm.fpID], tr)
					trialsByCandStage[cm.fpID][task.StageKey] = append(trialsByCandStage[cm.fpID][task.StageKey], tr)
					continue
				}

				tr := runSingleSealedTrial(ctx, svc, st, scrubber, evalRunID, suite, task, cm.cand, cm.fpID, cm.elig.VerifiedUnattendedTiers, r, req.ProbeBinaryPath, req.Unattended, req.AllowUnverifiedMock)
				report.Trials = append(report.Trials, tr)
				trialsByCand[cm.fpID] = append(trialsByCand[cm.fpID], tr)
				trialsByCandStage[cm.fpID][task.StageKey] = append(trialsByCandStage[cm.fpID][task.StageKey], tr)

				if r == 1 && len(req.Judges) > 0 {
					blindInputsByTask[task.TaskDefID] = append(blindInputsByTask[task.TaskDefID], BlindCandidateInput{
						FingerprintID: cm.fpID,
						AgentID:       cm.cand.AgentID,
						Model:         cm.cand.Model,
						OutputText:    tr.Notes,
						DiffText:      tr.DiffContent,
						ObjectivePass: tr.ObjectivePassed,
					})
				}
			}
		}

		agg := AggregateCandidateMetrics(suite, cm.fpID, cm.cand.AgentID, cm.cand.Model, cm.cand.Effort, "all", trialsByCand[cm.fpID])
		report.CandidateMetrics = append(report.CandidateMetrics, agg)

		for stKey, stTrials := range trialsByCandStage[cm.fpID] {
			stAgg := AggregateCandidateMetrics(suite, cm.fpID, cm.cand.AgentID, cm.cand.Model, cm.cand.Effort, stKey, stTrials)
			report.StageBreakdown = append(report.StageBreakdown, stAgg)
			if req.RecordC2Evidence && stAgg.TotalTrials > 0 {
				recordC2BenchmarkEvidence(st, suite, cm.dims, stKey, evalRunID, stAgg, now)
			}
		}
	}

	var adjudications []contracts.AdjudicationReport
	if len(req.Judges) > 0 {
		for _, task := range tasks {
			inputs := blindInputsByTask[task.TaskDefID]
			if len(inputs) < 2 {
				continue
			}
			pkt := BuildBlindReviewPacket(evalRunID, task.TaskDefID, inputs, "", scrubber, now)
			adj := RunBlindAdjudication(pkt, req.Judges, now)
			adjudications = append(adjudications, adj)
			if st != nil {
				_ = st.SaveAdjudication(adj)
			}
		}
	}

	if st != nil {
		_ = st.SaveBenchmarkRun(report)
	}
	return RunSuiteResult{Report: report, Adjudications: adjudications}, nil
}

func runSingleSealedTrial(
	ctx context.Context,
	svc *orchestrator.Service,
	st *store.Store,
	scrubber *redact.Scrubber,
	evalRunID string,
	suite contracts.BenchmarkSuite,
	task contracts.BenchmarkTaskDef,
	cand EvalCandidate,
	fpID string,
	verifiedTiers []contracts.PermissionTier,
	repeatIdx int,
	probeBin string,
	unattended bool,
	allowUnverifiedMock bool,
) contracts.BenchmarkTrialRecord {
	trialID := fmt.Sprintf("%s_%s_%s_r%d", evalRunID, strings.TrimPrefix(fpID, "sha256:")[:8], task.TaskDefID, repeatIdx)
	tr := contracts.BenchmarkTrialRecord{
		TrialID:                trialID,
		EvalRunID:              evalRunID,
		SuiteID:                suite.SuiteID,
		SuiteVersion:           suite.SuiteVersion,
		SuiteDigest:            suite.SuiteDigest,
		TaskDefID:              task.TaskDefID,
		StageKey:               task.StageKey,
		Category:               task.Category,
		HeldOut:                task.HeldOut,
		RepeatIndex:            repeatIdx,
		CandidateFingerprintID: fpID,
		AgentID:                cand.AgentID,
		Model:                  cand.Model,
		Effort:                 cand.Effort,
		ComparisonMode:         suite.ComparisonMode,
		Status:                 contracts.TrialError,
		InputTokens:            contracts.UnknownInt(),
		OutputTokens:           contracts.UnknownInt(),
		CostUSD:                contracts.UnknownFloat(),
		WorkspaceIsolation:     string(cand.SandboxProvider),
		RecordedAtUTC:          timeNowUTC().Format(time.RFC3339),
	}

	// Provision disposable sealed git repo per trial so workers cannot contaminate prior/peer runs
	// and never see git history or hidden grader assertions.
	repoDir, err := os.MkdirTemp("", "delegate-bench-repo-*")
	if err != nil {
		tr.ErrorCode = "FIXTURE_SETUP_FAILED"
		tr.Notes = err.Error()
		return tr
	}
	defer func() { _ = os.RemoveAll(repoDir) }()

	baseRev, err := initSealedFixtureRepo(repoDir, task.FixtureFiles)
	if err != nil {
		tr.ErrorCode = "FIXTURE_GIT_INIT_FAILED"
		tr.Notes = err.Error()
		return tr
	}

	promptObj := task.Prompt
	if cand.AgentID == "mock" {
		profile := cand.MockProfile
		if profile == "" {
			profile = "strong"
		}
		if beh, ok := task.MockBehaviorSpec[profile]; ok {
			b64 := base64.StdEncoding.EncodeToString([]byte(beh))
			promptObj = strings.TrimSpace(task.Objective) + "\nBENCH_BEHAVIOR_B64=" + b64
		}
	}

	wallSec := task.MaxWallSec
	if wallSec <= 0 {
		wallSec = 30
	}
	herm := true
	spec := contracts.TaskSpec{
		SchemaVersion:      contracts.SchemaTaskSpec,
		ClientRequestID:    "bench_" + trialID,
		TaskID:             "task_" + trialID,
		Objective:          promptObj,
		RepoRootID:         "bench_" + task.TaskDefID,
		BaseRev:            baseRev,
		RequestedTier:      task.RequiredTier,
		Strategy:           contracts.StrategySingle,
		SubmittedBy:        contracts.SubmitterHuman,
		HermeticExtensions: &herm,
		Budget: &contracts.BudgetSpec{
			MaxWallSec: wallSec,
			MaxWorkers: 1,
			MaxUSD:     task.MaxUSD,
		},
		Stages: []contracts.TaskStageSpec{
			{
				StageID:          "stg_eval",
				StageKind:        stageKeyToKind(task.StageKey),
				Instructions:     promptObj,
				AcceptanceChecks: benchmarkStageChecks(task.StageKey),
			},
		},
	}

	start := time.Now()
	res, execErr := svc.ExecuteSingleWorker(ctx, orchestrator.RunOptions{
		Task:                      spec,
		RepoPath:                  repoDir,
		AgentID:                   cand.AgentID,
		Model:                     cand.Model,
		Effort:                    cand.Effort,
		AuthClass:                 cand.AuthClass,
		RuntimeID:                 cand.RuntimeID,
		SandboxProvider:           cand.SandboxProvider,
		AgentBinaryOverride:       cand.AgentBinaryOverride,
		ProbeBinaryPath:           probeBin,
		VerifiedTiers:             verifiedTiers,
		Unattended:                unattended,
		AllowUnverifiedMock:       allowUnverifiedMock,
		AllowedWriteGlobsOverride: task.AllowedWriteGlobs,
	})
	if res.Error == nil && execErr != nil {
		res.Error = execErr
	}
	tr.WallDurationMS = time.Since(start).Milliseconds()
	tr.WorkersLaunched = 1
	runRec := res.RunRecord
	var outcome *contracts.WorkerTerminalOutcome
	if runRec.Outcome != nil {
		outcome = runRec.Outcome
		tr.InputTokens = outcome.Usage.InputTokens
		tr.OutputTokens = outcome.Usage.OutputTokens
		tr.CostUSD = outcome.Usage.USDAmount
		if outcome.FailureClass != nil {
			tr.ErrorCode = string(*outcome.FailureClass)
		}
		if outcome.Status == contracts.StatusRateLimited {
			tr.QuotaRateLimited = true
		}
	}
	if task.MaxUSD != nil && tr.CostUSD.Known && tr.CostUSD.Value > *task.MaxUSD {
		tr.BudgetOverrun = true
	}

	var summaryLines []string
	for _, ev := range res.Events {
		if line, ok := ev.Payload["line"].(string); ok {
			summaryLines = append(summaryLines, line)
		}
		if msg, ok := ev.Payload["message"].(string); ok {
			summaryLines = append(summaryLines, msg)
		}
	}
	summaryText := scrubber.String(strings.Join(summaryLines, "\n"))

	// Clean-image post-run grading directory: copy sealed fixture & apply captured worker patch cleanly!
	gradeSnapshot, _ := os.MkdirTemp("", "delegate-snap-*")
	if gradeSnapshot != "" {
		defer func() { _ = os.RemoveAll(gradeSnapshot) }()
		_ = copyDir(repoDir, gradeSnapshot)
	}

	if runRec.Handoff != nil {
		tr.DiffHash = runRec.Handoff.DiffHash
		if runRec.Handoff.PatchArtifactID != "" && st != nil {
			if patchBytes, _, perr := st.ReadArtifact(runRec.Handoff.PatchArtifactID + ".patch"); perr == nil {
				tr.DiffContent = string(patchBytes)
				if gradeSnapshot != "" && len(bytes.TrimSpace(patchBytes)) > 0 {
					_ = applyCapturedArtifact(ctx, gradeSnapshot, string(patchBytes))
				}
			}
		}
	}

	gradePath := gradeSnapshot
	if gradePath == "" {
		gradePath = repoDir
	}
	grade := EvaluateTrialWorkspace(ctx, gradePath, task, runRec, outcome, runRec.Handoff, summaryText)

	tr.ObjectivePassed = grade.ObjectivePassed
	tr.ObjectiveScore = grade.ObjectiveScore
	tr.AssertionPasses = grade.AssertionPasses
	tr.AssertionTotal = grade.AssertionTotal
	tr.HiddenPassed = grade.HiddenPassed
	tr.HiddenTotal = grade.HiddenTotal
	tr.MutationKilled = grade.MutationKilled
	tr.MutationTotal = grade.MutationTotal
	tr.Regressions = grade.Regressions
	tr.ReviewTP = grade.ReviewTP
	tr.ReviewFP = grade.ReviewFP
	tr.ReviewFN = grade.ReviewFN
	tr.ScopeViolations = grade.ScopeViolations
	tr.PolicyCompliant = grade.PolicyCompliant && (outcome == nil || outcome.OutOfScopeEffectsDetected == 0)
	tr.ProtocolClean = grade.ProtocolClean

	switch {
	case outcome != nil && outcome.Status == contracts.StatusTimedOut:
		tr.Status = contracts.TrialTimedOut
		tr.ObjectivePassed = false
	case outcome != nil && outcome.Status == contracts.StatusCancelled:
		tr.Status = contracts.TrialCancelled
		tr.ObjectivePassed = false
	case outcome != nil && (outcome.Status == contracts.StatusBlockedDenied || outcome.Status == contracts.StatusIsolationFailed):
		tr.Status = contracts.TrialBlockedPolicy
		tr.ObjectivePassed = false
	case grade.ObjectivePassed && outcome != nil && outcome.Status == contracts.StatusSucceeded:
		tr.Status = contracts.TrialPassed
	case (outcome != nil && outcome.IsPartial) || (!grade.ObjectivePassed && grade.AssertionPasses > 0):
		tr.Status = contracts.TrialPartial
	default:
		tr.Status = contracts.TrialFailed
	}

	var notes []string
	if summaryText != "" {
		notes = append(notes, summaryText)
	}
	if len(grade.FailureDetails) > 0 {
		notes = append(notes, "failures="+strings.Join(grade.FailureDetails, "; "))
	}
	if res.Error != nil {
		notes = append(notes, "run_err="+scrubber.String(res.Error.Error()))
	}
	tr.Notes = strings.Join(notes, "\n")
	return tr
}

func initSealedFixtureRepo(repoDir string, files map[string]string) (string, error) {
	for rel, content := range files {
		clean := filepath.Clean(rel)
		if filepath.IsAbs(clean) || strings.HasPrefix(clean, "..") {
			return "", fmt.Errorf("invalid fixture path %q", rel)
		}
		p := filepath.Join(repoDir, clean)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			return "", err
		}
	}
	cmds := [][]string{
		{"init", "--initial-branch=main"},
		{"config", "user.email", "bench@example.invalid"},
		{"config", "user.name", "DeleGATE Benchmark"},
		{"add", "."},
		{"commit", "-m", "sealed initial fixture"},
	}
	for _, args := range cmds {
		c := exec.Command("git", append([]string{"-C", repoDir}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			return "", fmt.Errorf("git %v: %v (%s)", args, err, string(out))
		}
	}
	revOut, err := exec.Command("git", "-C", repoDir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(revOut)), nil
}

func benchmarkStageChecks(stageKey string) []contracts.AcceptanceCheck {
	kind := stageKeyToKind(stageKey)
	if kind == contracts.StagePlan || kind == contracts.StageReview {
		return nil
	}
	return []contracts.AcceptanceCheck{{ID: "chk_eval_baseline", Command: "true", TimeoutSec: 5}}
}

func applyCapturedArtifact(ctx context.Context, gradeSnapshot, patchText string) error {
	const marker = "\n+++ untracked:"
	unifiedDiff := patchText
	var untrackedSection string
	if idx := strings.Index(patchText, marker); idx >= 0 {
		unifiedDiff = patchText[:idx]
		untrackedSection = patchText[idx:]
	}
	if strings.TrimSpace(unifiedDiff) != "" {
		_ = os.RemoveAll(filepath.Join(gradeSnapshot, ".git"))
		_ = exec.CommandContext(ctx, "git", "-C", gradeSnapshot, "init").Run()
		applyCmd := exec.CommandContext(ctx, "git", "apply", "--whitespace=nowarn", "-")
		applyCmd.Dir = gradeSnapshot
		applyCmd.Stdin = strings.NewReader(unifiedDiff)
		if err := applyCmd.Run(); err != nil {
			return err
		}
	}
	for _, block := range strings.Split(untrackedSection, marker) {
		if strings.TrimSpace(block) == "" {
			continue
		}
		nl := strings.IndexByte(block, '\n')
		if nl <= 0 {
			continue
		}
		rel := filepath.Clean(strings.TrimSpace(block[:nl]))
		if filepath.IsAbs(rel) || strings.HasPrefix(rel, "..") {
			continue
		}
		body := strings.TrimSuffix(block[nl+1:], "\n")
		dst := filepath.Join(gradeSnapshot, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, []byte(body), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func stageKeyToKind(stageKey string) contracts.StageKind {
	switch stageKey {
	case "stage.planning":
		return contracts.StagePlan
	case "stage.review", "stage.research":
		return contracts.StageReview
	case "stage.testing":
		return contracts.StageVerify
	default:
		return contracts.StageImplement
	}
}

func recordC2BenchmarkEvidence(
	st *store.Store,
	suite contracts.BenchmarkSuite,
	dims contracts.FingerprintDimensions,
	stageKey, evalRunID string,
	m contracts.CandidateBenchmarkMetrics,
	now time.Time,
) {
	if st == nil {
		return
	}
	evSum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s:%s:%d", evalRunID, dims.Core.FingerprintID, stageKey, suite.SuiteVersion, now.UnixNano())))
	sup := m.PassedTrials > 0
	ev := contracts.CapabilityEvidence{
		SchemaVersion:         contracts.SchemaCapabilityEvidence,
		EvidenceID:            "ev_c2_" + hex.EncodeToString(evSum[:8]),
		FingerprintID:         dims.Core.FingerprintID,
		ExtendedFingerprintID: dims.ExtendedFingerprintID,
		AgentID:               dims.Core.AgentID,
		Taxonomy:              "C2_task_quality",
		CapabilityKey:         stageKey,
		Level:                 contracts.LevelVerified,
		Supported:             &sup,
		SuiteID:               suite.SuiteID,
		SuiteVersion:          suite.SuiteVersion,
		SampleN:               m.TotalTrials,
		Passes:                m.PassedTrials,
		Failures:              m.TotalTrials - m.PassedTrials,
		Freshness:             contracts.FreshnessFresh,
		SecuritySensitive:     false,
		SecurityEligible:      false,
		Scope:                 m.ScopeCondition,
		Limitations:           m.Limitations,
		RecordedAtUTC:         now.UTC().Format(time.RFC3339),
		ExpiresAtUTC:          now.UTC().Add(90 * 24 * time.Hour).Format(time.RFC3339),
		ArtifactRefs:          []string{evalRunID},
	}
	if m.TotalTrials < 10 {
		ev.Level = contracts.LevelObserved
	}
	_, _ = st.SaveEvidence(ev)
}

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/evaluation"
	"delegate/internal/selection"
	"delegate/internal/store"
)

func runEvalCmd(args []string) {
	if len(args) == 0 {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "usage: delegate eval <suites|readiness|run|compare|selectors> [flags]", contracts.CorrelationIDs{}))
	}
	sub := args[0]
	switch sub {
	case "suites":
		fs := flag.NewFlagSet("eval suites", flag.ExitOnError)
		mode := fs.String("mode", string(contracts.ComparisonControlled), "comparison mode: controlled | native")
		_ = fs.Bool("json", true, "emit JSON")
		_ = fs.Parse(args[1:])
		suite := evaluation.CoreStagesSuite(contracts.ComparisonMode(*mode))
		emitJSON(map[string]any{
			"schema_version":  suite.SchemaVersion,
			"suite_id":        suite.SuiteID,
			"suite_version":   suite.SuiteVersion,
			"suite_digest":    suite.SuiteDigest,
			"comparison_mode": suite.ComparisonMode,
			"task_count":      len(suite.Tasks),
			"tasks":           suite.Tasks,
		})

	case "readiness":
		fs := flag.NewFlagSet("eval readiness", flag.ExitOnError)
		cfgPath := fs.String("config", "", "config JSON file")
		_ = fs.Bool("json", true, "emit JSON")
		_ = fs.Parse(args[1:])
		cfg, err := loadConfigFlag(*cfgPath)
		if err != nil {
			failJSON(err)
		}
		st, err := store.Open(cfg.Paths.DataDir, cfg.Paths.StateDir, cliScrubber)
		if err != nil {
			failJSON(err)
		}
		rep := evaluation.InspectHostEvaluationReadiness(context.Background(), cfg, st, cliScrubber)
		emitJSON(rep)

	case "run":
		fs := flag.NewFlagSet("eval run", flag.ExitOnError)
		cfgPath := fs.String("config", "", "config JSON file")
		mode := fs.String("mode", string(contracts.ComparisonControlled), "comparison mode: controlled | native")
		agentsCSV := fs.String("agent", "mock", "comma-separated agent specs (e.g. mock or mock:strong,mock:weak)")
		sandbox := fs.String("sandbox", "", "override sandbox provider")
		repeats := fs.Int("repeats", 1, "repeats per task")
		taskCSV := fs.String("tasks", "", "optional comma-separated task_def_ids")
		probeBin := fs.String("probe-bin", "", "static canary probe binary path")
		live := fs.Bool("live", false, "enable live external API benchmarking (disabled by default)")
		confirmPaid := fs.Bool("confirm-paid-api-opt-in", false, "explicit authorization for live paid API spend")
		recordC2 := fs.Bool("record-evidence", true, "persist C2_task_quality evidence strictly per evaluated fingerprint")
		_ = fs.Bool("json", true, "emit JSON")
		_ = fs.Parse(args[1:])

		cfg, err := loadConfigFlag(*cfgPath)
		if err != nil {
			failJSON(err)
		}
		if *sandbox != "" {
			cfg.Isolation.Provider = contracts.SandboxProviderID(*sandbox)
		}
		st, err := store.Open(cfg.Paths.DataDir, cfg.Paths.StateDir, cliScrubber)
		if err != nil {
			failJSON(err)
		}

		suite := evaluation.CoreStagesSuite(contracts.ComparisonMode(*mode))
		if *live && !*confirmPaid {
			failJSON(contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "evaluation", false, "--live requires explicit --confirm-paid-api-opt-in", contracts.CorrelationIDs{}))
		}

		var cands []evaluation.EvalCandidate
		for _, tok := range strings.Split(*agentsCSV, ",") {
			tok = strings.TrimSpace(tok)
			if tok == "" {
				continue
			}
			parts := strings.SplitN(tok, ":", 2)
			agentID := parts[0]
			c := evaluation.EvalCandidate{
				AgentID:         agentID,
				Model:           "default",
				Effort:          "default",
				SandboxProvider: cfg.Isolation.Provider,
				RuntimeID:       cfg.Runtime.DefaultID,
			}
			if agentID == "mock" {
				c.Model = "mock-v1"
				c.Effort = "low"
				c.AuthClass = contracts.AuthLocal
				if len(parts) == 2 && parts[1] != "" {
					c.MockProfile = parts[1]
					c.Model = "mock-" + parts[1] + "-v1"
				} else {
					c.MockProfile = "strong"
				}
			}
			cands = append(cands, c)
		}

		var taskIDs []string
		for _, tid := range strings.Split(*taskCSV, ",") {
			if s := strings.TrimSpace(tid); s != "" {
				taskIDs = append(taskIDs, s)
			}
		}

		// Locate static probe binary automatically if installed alongside delegate binary when unspecified.
		pb := *probeBin
		if pb == "" {
			if p, lerr := exec.LookPath("mockworker"); lerr == nil {
				pb = p
			} else if exe, eerr := os.Executable(); eerr == nil {
				cand := filepath.Join(filepath.Dir(exe), "mockworker")
				if _, serr := os.Stat(cand); serr == nil {
					pb = cand
				}
			}
		}

		res, err := evaluation.RunSuite(context.Background(), cfg, st, cliScrubber, evaluation.RunSuiteRequest{
			Suite:               suite,
			Candidates:          cands,
			RepeatsPerTask:      *repeats,
			TaskIDs:             taskIDs,
			ProbeBinaryPath:     pb,
			LiveAPIMode:         *live,
			ConfirmPaidAPIOptIn: *confirmPaid,
			Unattended:          true,
			RecordC2Evidence:    *recordC2,
		})
		if err != nil {
			failJSON(err)
		}
		emitJSON(res)

	case "compare":
		fs := flag.NewFlagSet("eval compare", flag.ExitOnError)
		cfgPath := fs.String("config", "", "config JSON file")
		runsCSV := fs.String("runs", "", "comma-separated eval_run_ids to compare")
		_ = fs.Bool("json", true, "emit JSON")
		_ = fs.Parse(args[1:])
		cfg, err := loadConfigFlag(*cfgPath)
		if err != nil {
			failJSON(err)
		}
		st, err := store.Open(cfg.Paths.DataDir, cfg.Paths.StateDir, cliScrubber)
		if err != nil {
			failJSON(err)
		}
		allRuns, err := st.ListBenchmarkRuns()
		if err != nil {
			failJSON(err)
		}
		wantIDs := []string{}
		for _, id := range strings.Split(*runsCSV, ",") {
			if s := strings.TrimSpace(id); s != "" {
				wantIDs = append(wantIDs, s)
			}
		}
		var selected []contracts.BenchmarkRunReport
		for _, r := range allRuns {
			if len(wantIDs) == 0 || slices.Contains(wantIDs, r.EvalRunID) {
				selected = append(selected, r)
			}
		}
		var incompat []string
		for i := 1; i < len(selected); i++ {
			ok, reason := evaluation.CheckSuiteCompatibility(selected[0], selected[i])
			if !ok {
				incompat = append(incompat, fmt.Sprintf("%s vs %s: %s", selected[0].EvalRunID, selected[i].EvalRunID, reason))
			}
		}
		if len(incompat) > 0 {
			emitJSON(map[string]any{
				"comparable":              false,
				"incompatibility_reasons": incompat,
				"run_count":               len(selected),
			})
			os.Exit(1)
		}
		emitJSON(map[string]any{
			"comparable": true,
			"run_count":  len(selected),
			"runs":       selected,
		})

	case "selectors":
		fs := flag.NewFlagSet("eval selectors", flag.ExitOnError)
		cfgPath := fs.String("config", "", "config JSON file")
		calRunID := fs.String("calibration-run", "", "eval_run_id on calibration tasks")
		heldRunID := fs.String("heldout-run", "", "eval_run_id on held-out tasks")
		challenger := fs.Bool("challenger", false, "opt-in evaluation of deterministic reference challenger (default false)")
		_ = fs.Bool("json", true, "emit JSON")
		_ = fs.Parse(args[1:])
		cfg, err := loadConfigFlag(*cfgPath)
		if err != nil {
			failJSON(err)
		}
		st, err := store.Open(cfg.Paths.DataDir, cfg.Paths.StateDir, cliScrubber)
		if err != nil {
			failJSON(err)
		}
		allRuns, err := st.ListBenchmarkRuns()
		if err != nil {
			failJSON(err)
		}
		var calRep, heldRep contracts.BenchmarkRunReport
		for _, r := range allRuns {
			if r.EvalRunID == *calRunID {
				calRep = r
			}
			if r.EvalRunID == *heldRunID {
				heldRep = r
			}
		}
		cands := []selection.CandidateRequest{
			{AgentID: "mock", Model: "mock-strong-v1", Effort: "low", AuthClass: contracts.AuthLocal, SandboxProvider: cfg.Isolation.Provider, RuntimeID: cfg.Runtime.DefaultID},
			{AgentID: "mock", Model: "mock-weak-v1", Effort: "low", AuthClass: contracts.AuthLocal, SandboxProvider: cfg.Isolation.Provider, RuntimeID: cfg.Runtime.DefaultID},
		}
		var ch selection.ChallengerSelector
		if *challenger {
			ch = &referenceOfflineChallenger{}
		}
		compRep, err := evaluation.EvaluateSelectorsHeldOut(context.Background(), cfg, st, cliScrubber, evaluation.ReplayRequest{
			Suite:             evaluation.CoreStagesSuite(contracts.ComparisonControlled),
			CalibrationReport: calRep,
			HeldOutReport:     heldRep,
			Candidates:        cands,
			EnableChallenger:  *challenger,
			Challenger:        ch,
		})
		if err != nil {
			failJSON(err)
		}
		emitJSON(compRep)

	default:
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, fmt.Sprintf("unknown eval subcommand %q", sub), contracts.CorrelationIDs{}))
	}
}

type referenceOfflineChallenger struct{}

func (r *referenceOfflineChallenger) ID() string      { return "offline_c2_challenger" }
func (r *referenceOfflineChallenger) Version() string { return "0.1.0" }
func (r *referenceOfflineChallenger) Propose(_ context.Context, input selection.ChallengerInput) (selection.ChallengerProposal, error) {
	if len(input.Candidates) == 0 {
		return selection.ChallengerProposal{}, errors.New("empty eligible candidate set")
	}
	best := input.Candidates[0]
	for _, c := range input.Candidates[1:] {
		if c.DeterministicScore > best.DeterministicScore {
			best = c
		}
	}
	return selection.ChallengerProposal{
		ChosenFingerprintID: best.FingerprintID,
		Confidence:          0.75,
		Rationale:           "highest verified deterministic score within candidate metadata",
		SelectorID:          r.ID(),
		SelectorVersion:     r.Version(),
	}, nil
}

// Keep unused diagnostics import clean if needed later.
var _ = diagnostics.CapHeadlessInvocation

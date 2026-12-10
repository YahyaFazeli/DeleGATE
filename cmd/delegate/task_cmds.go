package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"delegate/internal/contracts"
	"delegate/internal/handoff"
	"delegate/internal/orchestrator"
	"delegate/internal/selection"
	"delegate/internal/store"
	"delegate/internal/workspace"
)

func runTaskCmd(args []string) {
	if len(args) == 0 {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false,
			"usage: delegate task <run|template|status|inspect|cancel|retry|approve|reject> [flags]", contracts.CorrelationIDs{}))
	}
	switch args[0] {
	case "run", "submit":
		runTaskExecCmd(args[1:])
	case "template":
		runTaskTemplateCmd(args[1:])
	case "status":
		runTaskStatusCmd(args[1:])
	case "inspect", "diff":
		runTaskInspectCmd(args[1:])
	case "cancel":
		runTaskCancelCmd(args[1:])
	case "retry":
		runTaskRetryCmd(args[1:])
	case "approve":
		runTaskResolveCmd(args[1:], true)
	case "reject":
		runTaskResolveCmd(args[1:], false)
	default:
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false,
			fmt.Sprintf("unknown task subcommand %q", args[0]), contracts.CorrelationIDs{}))
	}
}

func runTaskTemplateCmd(args []string) {
	fs := flag.NewFlagSet("task template", flag.ExitOnError)
	templateName := fs.String("template", string(contracts.StrategyImplementReview), "single|split|implement_review|parallel_competitive|adversarial|adjudicated")
	repoPath := fs.String("repo", ".", "target git repository path")
	repoID := fs.String("repo-id", "", "repo_root_id")
	baseRev := fs.String("base-rev", "", "40-hex base commit SHA (auto-detected from HEAD if omitted)")
	objective := fs.String("objective", "", "task objective")
	tier := fs.String("tier", string(contracts.TierT1WorkspaceWrite), "T0_READ_ONLY|T1_WORKSPACE_WRITE|T2_WORKSPACE_NET|T3_ELEVATED")
	globs := fs.String("globs", "**", "comma-separated allowed write globs")
	pinAgent := fs.String("pin-agent", "", "optional pinned_agent_id")
	pinModel := fs.String("pin-model", "", "optional pinned_model")
	pinEffort := fs.String("pin-effort", "", "optional pinned_effort")
	checkCmd := fs.String("check-cmd", "true", "objective acceptance check command")
	parallelN := fs.Int("parallel-workers", 2, "worker count for parallel_competitive")
	maxWallSec := fs.Int("max-wall-sec", 900, "task wall timeout budget")
	maxWorkers := fs.Int("max-workers", 4, "max concurrent workers for task")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	if *objective == "" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "--objective is required", contracts.CorrelationIDs{}))
	}
	absRepo, _ := filepath.Abs(*repoPath)
	rev := *baseRev
	if rev == "" {
		rev = detectHeadSHA(absRepo)
	}
	var pins *contracts.ManualPinOverride
	if *pinAgent != "" || *pinModel != "" || *pinEffort != "" {
		pins = &contracts.ManualPinOverride{
			SchemaVersion: contracts.SchemaManualPinOverride,
			Scope:         "task",
			PinnedAgentID: *pinAgent,
			PinnedModel:   *pinModel,
			PinnedEffort:  *pinEffort,
		}
	}
	var splitSubs []contracts.SubtaskSpec
	if contracts.Strategy(*templateName) == contracts.StrategySplit {
		for i, g := range splitCSV(*globs) {
			splitSubs = append(splitSubs, contracts.SubtaskSpec{
				SubtaskID:         fmt.Sprintf("sub_%d", i+1),
				AllowedWriteGlobs: []string{g},
				ReadGlobs:         []string{"**"},
			})
		}
	}
	spec, err := orchestrator.BuildTaskFromTemplate(orchestrator.TemplateRequest{
		Template:         contracts.Strategy(*templateName),
		RepoPath:         absRepo,
		RepoRootID:       *repoID,
		BaseRev:          rev,
		Objective:        *objective,
		RequestedTier:    contracts.PermissionTier(*tier),
		WriteGlobs:       splitCSV(*globs),
		SplitSubtasks:    splitSubs,
		AcceptanceChecks: []contracts.AcceptanceCheck{{ID: "cli_check", Command: *checkCmd, TimeoutSec: 60}},
		ParallelWorkers:  *parallelN,
		Pins:             pins,
		Budget:           &contracts.BudgetSpec{MaxWallSec: *maxWallSec, MaxWorkers: *maxWorkers},
	})
	if err != nil {
		failJSON(err)
	}
	emitJSON(spec)
}

func runTaskExecCmd(args []string) {
	fs := flag.NewFlagSet("task run", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	taskPath := fs.String("task", "", "TaskSpec JSON path")
	repoPath := fs.String("repo", ".", "target git repo path")
	templateName := fs.String("template", string(contracts.StrategySingle), "template if --task omitted")
	objective := fs.String("objective", "", "objective if --task omitted")
	tier := fs.String("tier", string(contracts.TierT1WorkspaceWrite), "requested tier if --task omitted")
	globs := fs.String("globs", "**", "comma-separated write globs if --task omitted")
	pinAgent := fs.String("pin-agent", "", "optional pinned agent ID")
	candidatesCSV := fs.String("candidates", "", "comma-separated candidate agent IDs")
	preferredOrder := fs.String("preferred-order", "", "comma-separated fallback preference order")
	agentBin := fs.String("agent-bin", "", "override agent executable path")
	probeBin := fs.String("probe-bin", "", "static canary probe binary path")
	sandbox := fs.String("sandbox", "", "isolation provider override")
	runtimeID := fs.String("runtime", "", "runtime adapter override")
	unattended := fs.Bool("unattended", true, "unattended execution mode")
	allowUnverifiedMock := fs.Bool("allow-unverified-mock", false, "allow unverified mock only when --unattended=false")
	allowSupervisedDev := fs.Bool("allow-supervised-unisolated-dev", false, "explicit non-unattended local dev override")
	backoffSec := fs.Int("quota-backoff-sec", 10, "max seconds to wait on saturated QuotaPool")
	format := fs.String("format", "json", "json|human")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	if *unattended && *allowUnverifiedMock {
		failJSON(contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "policy", false, "--allow-unverified-mock is forbidden when --unattended=true", contracts.CorrelationIDs{}))
	}
	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	absRepo, err := filepath.Abs(*repoPath)
	if err != nil {
		absRepo = *repoPath
	}
	if err := applyRepoNarrowing(&cfg, absRepo); err != nil {
		failJSON(err)
	}

	var task *contracts.TaskSpec
	if *taskPath != "" {
		f, oerr := os.Open(*taskPath)
		if oerr != nil {
			failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, fmt.Sprintf("open task file: %v", oerr), contracts.CorrelationIDs{}))
		}
		defer func() { _ = f.Close() }()
		task, err = contracts.DecodeStrictTaskSpec(f)
		if err != nil {
			failJSON(err)
		}
	} else {
		if *objective == "" {
			failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "either --task or --objective is required", contracts.CorrelationIDs{}))
		}
		var pins *contracts.ManualPinOverride
		if *pinAgent != "" {
			pins = &contracts.ManualPinOverride{SchemaVersion: contracts.SchemaManualPinOverride, Scope: "task", PinnedAgentID: *pinAgent}
		}
		sp, terr := orchestrator.BuildTaskFromTemplate(orchestrator.TemplateRequest{
			Template:      contracts.Strategy(*templateName),
			RepoPath:      absRepo,
			BaseRev:       detectHeadSHA(absRepo),
			Objective:     *objective,
			RequestedTier: contracts.PermissionTier(*tier),
			WriteGlobs:    splitCSV(*globs),
			Pins:          pins,
		})
		if terr != nil {
			failJSON(terr)
		}
		task = &sp
	}

	cands := buildCandidateReqs(*candidatesCSV, *pinAgent, *agentBin, *sandbox, *runtimeID)
	st, err := store.Open(cfg.Paths.DataDir, task.RepoRootID, cliScrubber)
	if err != nil {
		failJSON(err)
	}
	wp := workspace.New(cfg.Paths.StateDir)
	orch := orchestrator.New(cfg, st, wp, cliScrubber)

	rec, runErr := orch.ExecuteTask(context.Background(), orchestrator.TaskRunOptions{
		Task:                         *task,
		RepoPath:                     absRepo,
		Candidates:                   cands,
		PreferredOrder:               splitCSV(*preferredOrder),
		ProbeBinaryPath:              *probeBin,
		Unattended:                   *unattended,
		AllowUnverifiedMock:          *allowUnverifiedMock,
		AllowSupervisedUnisolatedDev: *allowSupervisedDev,
		QuotaBackoffTimeout:          time.Duration(*backoffSec) * time.Second,
	})
	approvals, _ := st.ListApprovals(rec.TaskID)
	if *format == "human" {
		printHumanTask(rec, approvals)
	} else {
		emitJSON(map[string]any{"task": rec, "approvals": approvals, "error": errString(runErr)})
	}
	if runErr != nil {
		os.Exit(1)
	}
}

func runTaskStatusCmd(args []string) {
	fs := flag.NewFlagSet("task status", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	repoID := fs.String("repo-id", "", "repo_root_id")
	taskID := fs.String("task-id", "", "optional filter task_id")
	format := fs.String("format", "json", "json|human")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	if *repoID == "" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "--repo-id is required", contracts.CorrelationIDs{}))
	}
	st, err := store.Open(cfg.Paths.DataDir, *repoID, cliScrubber)
	if err != nil {
		failJSON(err)
	}
	recTasks, lostRuns, _ := st.RecoverInterruptedTasks()

	if *taskID != "" {
		rec, ok, gerr := st.GetTask(*taskID)
		if gerr != nil || !ok {
			failJSON(contracts.NewContractError(contracts.ErrCodeNotFound, "cli", false, "unknown task_id "+*taskID, contracts.CorrelationIDs{TaskID: *taskID}))
		}
		approvals, _ := st.ListApprovals(*taskID)
		runs, _ := st.ListRunsByTask(*taskID)
		if *format == "human" {
			printHumanTask(rec, approvals)
			return
		}
		emitJSON(map[string]any{
			"task":                 rec,
			"approvals":            approvals,
			"worker_runs":          runs,
			"recovered_lost_runs":  len(lostRuns),
			"recovered_lost_tasks": len(recTasks),
		})
		return
	}

	all, err := st.ListTasks()
	if err != nil {
		failJSON(err)
	}
	if *format == "human" {
		for _, t := range all {
			approvals, _ := st.ListApprovals(t.TaskID)
			printHumanTask(t, approvals)
		}
		return
	}
	emitJSON(map[string]any{
		"tasks":                all,
		"recovered_lost_runs":  len(lostRuns),
		"recovered_lost_tasks": len(recTasks),
	})
}

func runTaskInspectCmd(args []string) {
	fs := flag.NewFlagSet("task inspect", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	repoID := fs.String("repo-id", "", "repo_root_id")
	taskID := fs.String("task-id", "", "task_id")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	if *repoID == "" || *taskID == "" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "--repo-id and --task-id are required", contracts.CorrelationIDs{}))
	}
	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, *repoID, cliScrubber)
	if err != nil {
		failJSON(err)
	}
	rec, ok, err := st.GetTask(*taskID)
	if err != nil || !ok {
		failJSON(contracts.NewContractError(contracts.ErrCodeNotFound, "cli", false, "task not found", contracts.CorrelationIDs{TaskID: *taskID}))
	}
	patches := map[string]string{}
	logs := map[string]string{}
	for _, sid := range rec.StageOrder {
		stg := rec.Stages[sid]
		for _, h := range stg.Handoffs {
			if h.PatchArtifactID != "" {
				if pb, _, rerr := st.ReadArtifact(h.PatchArtifactID + ".patch"); rerr == nil {
					patches[h.PatchArtifactID] = string(pb)
				}
			}
		}
		for _, wid := range stg.WorkerIDs {
			if lb, _, lerr := st.ReadArtifact("stdout_" + wid + ".log"); lerr == nil {
				logs[wid] = string(lb)
			}
		}
	}
	approvals, _ := st.ListApprovals(*taskID)
	emitJSON(map[string]any{
		"task":      rec,
		"approvals": approvals,
		"patches":   patches,
		"logs":      logs,
	})
}

func runTaskCancelCmd(args []string) {
	fs := flag.NewFlagSet("task cancel", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	repoID := fs.String("repo-id", "", "repo_root_id")
	taskID := fs.String("task-id", "", "task_id")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	if *repoID == "" || *taskID == "" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "--repo-id and --task-id are required", contracts.CorrelationIDs{}))
	}
	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, *repoID, cliScrubber)
	if err != nil {
		failJSON(err)
	}
	wp := workspace.New(cfg.Paths.StateDir)
	orch := orchestrator.New(cfg, st, wp, cliScrubber)
	rec, err := orch.CancelTask(context.Background(), *taskID)
	if err != nil {
		failJSON(err)
	}
	emitJSON(map[string]any{"task": rec, "cancelled": true})
}

func runTaskRetryCmd(args []string) {
	fs := flag.NewFlagSet("task retry", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	repoID := fs.String("repo-id", "", "repo_root_id")
	repoPath := fs.String("repo", "", "target repo path override")
	taskID := fs.String("task-id", "", "task_id")
	forceAll := fs.Bool("force", false, "re-run even verified stages")
	unattended := fs.Bool("unattended", true, "unattended execution mode")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	if *repoID == "" || *taskID == "" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "--repo-id and --task-id are required", contracts.CorrelationIDs{}))
	}
	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, *repoID, cliScrubber)
	if err != nil {
		failJSON(err)
	}
	wp := workspace.New(cfg.Paths.StateDir)
	orch := orchestrator.New(cfg, st, wp, cliScrubber)
	rec, err := orch.RetryTask(context.Background(), orchestrator.TaskRunOptions{
		RepoPath:      *repoPath,
		ForceRerunAll: *forceAll,
		Unattended:    *unattended,
	}, *taskID)
	emitJSON(map[string]any{"task": rec, "error": errString(err)})
	if err != nil {
		os.Exit(1)
	}
}

func runTaskResolveCmd(args []string, approve bool) {
	name := "task reject"
	if approve {
		name = "task approve"
	}
	fs := flag.NewFlagSet(name, flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	repoID := fs.String("repo-id", "", "repo_root_id")
	taskID := fs.String("task-id", "", "task_id")
	approvalID := fs.String("approval-id", "", "approval_id (defaults to task's pending approval)")
	diffHash := fs.String("diff-hash", "", "expected diff_hash bound to handoff")
	resolvedBy := fs.String("by", "human_cli", "human_cli|human_tty")
	workerID := fs.String("worker-id", "", "optional chosen worker_id for parallel_competitive")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	if *repoID == "" || *taskID == "" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "--repo-id and --task-id are required", contracts.CorrelationIDs{}))
	}
	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, *repoID, cliScrubber)
	if err != nil {
		failJSON(err)
	}
	taskRec, ok, err := st.GetTask(*taskID)
	if err != nil || !ok {
		failJSON(contracts.NewContractError(contracts.ErrCodeNotFound, "cli", false, "task not found", contracts.CorrelationIDs{TaskID: *taskID}))
	}
	aid := *approvalID
	if aid == "" && len(taskRec.ApprovalIDs) > 0 {
		aid = taskRec.ApprovalIDs[len(taskRec.ApprovalIDs)-1]
	}
	if aid == "" {
		failJSON(contracts.NewContractError(contracts.ErrCodeNotFound, "cli", false, "no pending approval_id found on task", contracts.CorrelationIDs{TaskID: *taskID}))
	}
	apr, updatedTask, rerr := handoff.ResolveIntegrationApproval(st, cliScrubber, taskRec, aid, *diffHash, approve, *resolvedBy, *workerID)
	if rerr != nil {
		failJSON(rerr)
	}
	emitJSON(map[string]any{"approval": apr, "task": updatedTask})
}

func runSelectCmd(args []string) {
	fs := flag.NewFlagSet("select", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	tier := fs.String("tier", string(contracts.TierT1WorkspaceWrite), "requested tier")
	pinAgent := fs.String("pin-agent", "", "optional pinned agent ID")
	candidatesCSV := fs.String("candidates", "", "comma-separated candidate agent IDs")
	sandbox := fs.String("sandbox", "", "isolation provider override")
	unattended := fs.Bool("unattended", true, "unattended mode")
	format := fs.String("format", "json", "json|human")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, "global", cliScrubber)
	if err != nil {
		failJSON(err)
	}
	var pins *contracts.ManualPinOverride
	if *pinAgent != "" {
		pins = &contracts.ManualPinOverride{SchemaVersion: contracts.SchemaManualPinOverride, Scope: "task", PinnedAgentID: *pinAgent}
	}
	fakeTask := contracts.TaskSpec{
		SchemaVersion: contracts.SchemaTaskSpec,
		TaskID:        "sel_preview",
		Strategy:      contracts.StrategySingle,
		RequestedTier: contracts.PermissionTier(*tier),
		Pins:          pins,
		Budget:        &contracts.BudgetSpec{MaxWallSec: cfg.Timeouts.WallTimeoutSec, MaxWorkers: cfg.Worker.MaxConcurrent},
		Stages: []contracts.TaskStageSpec{
			{StageID: "stg_preview", StageKind: contracts.StageImplement, DependsOn: []string{}, Instructions: "preview"},
		},
	}
	cands := buildCandidateReqs(*candidatesCSV, *pinAgent, "", *sandbox, "")
	res := selection.Select(context.Background(), cfg, st, cliScrubber, selection.SelectRequest{
		Task:       fakeTask,
		Stage:      fakeTask.Stages[0],
		Candidates: cands,
		Unattended: *unattended,
	})
	if *format == "human" {
		fmt.Printf("Selector=%s Basis=%s Chosen=%v\n", res.Explanation.SelectorUsed, res.Explanation.EvidenceBasis, res.Explanation.Chosen)
		for _, a := range res.Assessments {
			fmt.Printf("  - %-10s eligible=%-5t reason=%-28s %s\n", a.Candidate.AgentID, a.Eligible, a.ReasonCode, a.Detail)
		}
		if res.Error != nil {
			os.Exit(1)
		}
		return
	}
	emitJSON(map[string]any{
		"assessments":     res.Assessments,
		"explanation":     res.Explanation,
		"policy_decision": res.PolicyResult,
		"error":           errString(res.Error),
	})
	if res.Error != nil {
		os.Exit(1)
	}
}

func runQuotaCmd(args []string) {
	if len(args) > 0 && args[0] == "status" {
		args = args[1:]
	}
	fs := flag.NewFlagSet("quota status", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, "global", cliScrubber)
	if err != nil {
		failJSON(err)
	}
	leases, cooldowns, err := st.ListActiveQuotaLeases()
	if err != nil {
		failJSON(err)
	}
	emitJSON(map[string]any{
		"schema_version":  "delegate.quota_status.v1",
		"active_leases":   leases,
		"active_count":    len(leases),
		"pool_cooldowns":  cooldowns,
		"oauth_cap":       cfg.Quota.OAuthMaxConcurrent,
		"api_key_cap":     cfg.Quota.APIKeyMaxConcurrent,
		"cooldown_config": cfg.Quota.CooldownSeconds,
	})
}

func buildCandidateReqs(csv, pinAgent, agentBin, sandbox, runtimeID string) []selection.CandidateRequest {
	ids := splitCSV(csv)
	if len(ids) == 0 && pinAgent != "" {
		ids = []string{pinAgent}
	}
	var out []selection.CandidateRequest
	for _, id := range ids {
		out = append(out, selection.CandidateRequest{
			AgentID:             id,
			AgentBinaryOverride: agentBin,
			SandboxProvider:     contracts.SandboxProviderID(sandbox),
			RuntimeID:           contracts.RuntimeID(runtimeID),
		})
	}
	return out
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var out []string
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func detectHeadSHA(repoPath string) string {
	cmd := exec.Command("git", "-C", repoPath, "-c", "safe.directory=*", "rev-parse", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func printHumanTask(t contracts.TaskRecord, approvals []contracts.ApprovalRequest) {
	fmt.Printf("Task %s | Status=%s | Strategy=%s | Tier=%s | Workers=%d | WallMS=%d\n",
		t.TaskID, t.Status, t.Spec.Strategy, t.Spec.RequestedTier, t.Totals.WorkersLaunched, t.Totals.WallDurationMS)
	if t.BlockedReason != "" {
		fmt.Printf("  Blocked/Note: %s\n", t.BlockedReason)
	}
	if t.IntegrationBranch != "" {
		fmt.Printf("  IntegrationBranch: %s\n", t.IntegrationBranch)
	}
	for _, sid := range t.StageOrder {
		stg := t.Stages[sid]
		fmt.Printf("  Stage %-16s [%s] status=%-24s agent=%s model=%s effort=%s workers=%v\n",
			sid, stg.StageKind, stg.Status, stg.SelectedAgentID, stg.SelectedModel, stg.SelectedEffort, stg.WorkerIDs)
		for _, h := range stg.Handoffs {
			fmt.Printf("    Handoff %s diff=%s scope=%t partial=%t paths=%v checks=%v\n",
				h.HandoffID, truncateStr(h.DiffHash, 22), h.ScopeCompliant, h.IsPartial, h.TouchedPaths, h.ObjectiveChecks)
		}
		for _, op := range stg.ReviewOpinions {
			fmt.Printf("    ReviewOpinion %s (%s) untrusted_advisory=%t approved=%t\n",
				op.ReviewID, op.AgentID, op.UntrustedAdvisory, op.ApprovedByReviewer)
		}
	}
	for _, a := range approvals {
		dh := ""
		if a.DiffHash != nil {
			dh = *a.DiffHash
		}
		fmt.Printf("  Approval %s resolution=%s diff_hash=%s expires=%s\n",
			a.ApprovalID, a.Resolution, dh, a.ExpiresAt)
	}
}

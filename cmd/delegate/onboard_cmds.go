package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"

	"delegate/internal/contracts"
	"delegate/internal/onboarding"
	"delegate/internal/store"
)

func runOnboardCmd(args []string) {
	if len(args) == 0 {
		failJSON(fmt.Errorf("usage: delegate onboard <run|diff|list|approve|drift> [flags]"))
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "run":
		runOnboardRunCmd(rest)
	case "diff":
		runOnboardDiffCmd(rest)
	case "list":
		runOnboardListCmd(rest)
	case "approve":
		runOnboardApproveCmd(rest)
	case "drift":
		runOnboardDriftCmd(rest)
	default:
		failJSON(fmt.Errorf("unknown onboard subcommand %q (expected run|diff|list|approve|drift)", sub))
	}
}

func runOnboardRunCmd(args []string) {
	fs := flag.NewFlagSet("onboard run", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	agentID := fs.String("agent", "mock", "target agent_id")
	binPath := fs.String("binary", "", "optional binary override path")
	sandbox := fs.String("sandbox", string(contracts.SandboxBwrapOffline), "sandbox provider")
	model := fs.String("model", "", "requested model")
	effort := fs.String("effort", "", "requested effort")
	trials := fs.Int("trials", 3, "diagnostic smoke trials per check")
	withBench := fs.Bool("with-benchmark", false, "run Phase 6 calibration benchmark suite")
	mockBench := fs.String("mock-bench-profile", "strong", "mock benchmark profile (mock only)")
	allowLive := fs.Bool("allow-live-api", false, "opt-in live provider API calls (default false)")
	format := fs.String("format", "json", "json|human")
	jsonFlag := fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)
	if !*jsonFlag {
		*format = "human"
	}

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, "global", cliScrubber)
	if err != nil {
		failJSON(err)
	}
	rep, err := onboarding.RunOnboarding(context.Background(), cfg, st, cliScrubber, onboarding.OnboardOptions{
		AgentID:          *agentID,
		BinaryOverride:   *binPath,
		SandboxProvider:  contracts.SandboxProviderID(*sandbox),
		RequestedModel:   *model,
		RequestedEffort:  *effort,
		Trials:           *trials,
		AllowLiveAPI:     *allowLive,
		WithBenchmark:    *withBench,
		MockBenchProfile: *mockBench,
	})
	if err != nil {
		failJSON(err)
	}
	if *format == "human" {
		fmt.Print(onboarding.FormatOnboardingMarkdown(rep))
		return
	}
	emitJSON(rep)
}

func runOnboardDiffCmd(args []string) {
	fs := flag.NewFlagSet("onboard diff", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	agentID := fs.String("agent", "", "agent_id")
	_ = fs.Parse(args)

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, "global", cliScrubber)
	if err != nil {
		failJSON(err)
	}
	reps, err := st.ListOnboardingReports(*agentID)
	if err != nil {
		failJSON(err)
	}
	if len(reps) == 0 {
		failJSON(fmt.Errorf("no onboarding reports found for agent %q", *agentID))
	}
	var prev *contracts.OnboardingReport
	curr := reps[len(reps)-1]
	if len(reps) >= 2 {
		p := reps[len(reps)-2]
		prev = &p
	}
	emitJSON(onboarding.DiffOnboardingReports(prev, curr))
}

func runOnboardListCmd(args []string) {
	fs := flag.NewFlagSet("onboard list", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	agentID := fs.String("agent", "", "agent_id filter")
	_ = fs.Parse(args)

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, "global", cliScrubber)
	if err != nil {
		failJSON(err)
	}
	reps, err := st.ListOnboardingReports(*agentID)
	if err != nil {
		failJSON(err)
	}
	acts, err := st.ListActivations(*agentID)
	if err != nil {
		failJSON(err)
	}
	emitJSON(map[string]any{
		"schema_version":     "delegate.onboarding_list.v1",
		"report_count":       len(reps),
		"reports":            reps,
		"activation_count":   len(acts),
		"activation_records": acts,
	})
}

func runOnboardApproveCmd(args []string) {
	fs := flag.NewFlagSet("onboard approve", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	agentID := fs.String("agent", "", "agent_id")
	fpID := fs.String("fingerprint", "", "fingerprint_id")
	skillPropID := fs.String("proposal", "", "skill_proposal_id")
	adapterPropID := fs.String("adapter-proposal", "", "adapter_proposal_id")
	action := fs.String("action", string(contracts.ActionActivateSkill), "activate_adapter|enable_dispatch|allow_network|change_permission_profile|activate_skill")
	tier := fs.String("tier", "", "optional requested tier")
	allowNet := fs.Bool("allow-network", false, "network allowance review")
	decision := fs.String("decision", "approve", "approve|reject")
	approveBy := fs.String("approve-by", "", "explicit human reviewer identity (e.g. human_tty)")
	rationale := fs.String("rationale", "", "review rationale")
	_ = fs.Parse(args)

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, "global", cliScrubber)
	if err != nil {
		failJSON(err)
	}
	rec, err := onboarding.ReviewAndRecordActivation(st, onboarding.ActivationRequest{
		AgentID:           *agentID,
		FingerprintID:     *fpID,
		SkillProposalID:   *skillPropID,
		AdapterProposalID: *adapterPropID,
		Action:            contracts.ActivationAction(*action),
		RequestedTier:     contracts.PermissionTier(*tier),
		AllowNetwork:      *allowNet,
		Approve:           strings.EqualFold(*decision, "approve"),
		ReviewedBy:        *approveBy,
		Rationale:         *rationale,
	})
	if err != nil {
		failJSON(err)
	}
	emitJSON(rec)
}

func runOnboardDriftCmd(args []string) {
	fs := flag.NewFlagSet("onboard drift", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	agentID := fs.String("agent", "mock", "agent_id")
	binPath := fs.String("binary", "", "optional binary override path")
	sandbox := fs.String("sandbox", string(contracts.SandboxBwrapOffline), "sandbox provider")
	model := fs.String("model", "", "requested model")
	effort := fs.String("effort", "", "requested effort")
	autoReDiag := fs.Bool("auto-rediagnose", false, "run targeted re-diagnostics on affected checks")
	allowLive := fs.Bool("allow-live-api", false, "opt-in live API calls (default false)")
	_ = fs.Parse(args)

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	st, err := store.Open(cfg.Paths.DataDir, "global", cliScrubber)
	if err != nil {
		failJSON(err)
	}
	watch, err := onboarding.MonitorDriftAndReDiagnose(context.Background(), cfg, st, cliScrubber, onboarding.DriftMonitorOptions{
		AgentID:         *agentID,
		BinaryOverride:  *binPath,
		SandboxProvider: contracts.SandboxProviderID(*sandbox),
		RequestedModel:  *model,
		RequestedEffort: *effort,
		AutoReDiagnose:  *autoReDiag,
		AllowLiveAPI:    *allowLive,
	})
	if err != nil {
		failJSON(err)
	}
	emitJSON(watch)
}

func runLearnCmd(args []string) {
	if len(args) > 0 && args[0] == "report" {
		args = args[1:]
	}
	fs := flag.NewFlagSet("learn report", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	repoPath := fs.String("repo", ".", "target repository root for run history lookup")
	minExplore := fs.Float64("exploration-min", 0.15, "minimum exploration ratio safeguard")
	format := fs.String("format", "json", "json|human")
	jsonFlag := fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)
	if !*jsonFlag {
		*format = "human"
	}

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	if abs, aErr := os.Getwd(); aErr == nil && *repoPath == "." {
		*repoPath = abs
	}
	st, err := store.Open(cfg.Paths.DataDir, *repoPath, cliScrubber)
	if err != nil {
		failJSON(err)
	}
	rep, err := onboarding.BuildHistoryReport(st, onboarding.HistoryOptions{
		MinExplorationRatio: *minExplore,
	})
	if err != nil {
		failJSON(err)
	}
	if *format == "human" {
		fmt.Print(onboarding.FormatHistoryMarkdown(rep))
		return
	}
	emitJSON(rep)
}

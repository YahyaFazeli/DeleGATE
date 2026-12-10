// Command delegate is DeleGATE's Phase 3 deterministic CLI host implementing D-06 structured JSON output.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/isolation"
	"delegate/internal/orchestrator"
	"delegate/internal/redact"
	"delegate/internal/store"
	"delegate/internal/workspace"
)

const cliVersion = "0.7.0-phase7"

var cliScrubber = redact.NewScrubber()

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	sub := os.Args[1]
	switch sub {
	case "version":
		emitJSON(map[string]any{"version": cliVersion, "phase": 7, "stack": "go"})
	case "config":
		runConfigCmd(os.Args[2:])
	case "discover":
		runDiscoverCmd(os.Args[2:])
	case "agents":
		runAgentsCmd(os.Args[2:])
	case "diag":
		runDiagCmd(os.Args[2:])
	case "profile":
		runProfileCmd(os.Args[2:])
	case "evidence":
		runEvidenceCmd(os.Args[2:])
	case "eval":
		runEvalCmd(os.Args[2:])
	case "onboard":
		runOnboardCmd(os.Args[2:])
	case "learn":
		runLearnCmd(os.Args[2:])
	case "select":
		runSelectCmd(os.Args[2:])
	case "quota":
		runQuotaCmd(os.Args[2:])
	case "task":
		runTaskCmd(os.Args[2:])
	case "run":
		runWorkerCmd(os.Args[2:])
	case "status":
		runStatusCmd(os.Args[2:])
	case "audit":
		runAuditCmd(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage: delegate <version|config|discover|agents|diag|profile|evidence|eval|onboard|learn|select|quota|task|run|status|audit> [flags]")
}

func loadConfigFlag(cfgPath string) (config.Config, error) {
	if cfgPath == "" {
		cfg := config.Default()
		return cfg, cfg.Validate()
	}
	return config.LoadFile(cfgPath)
}

func applyRepoNarrowing(cfg *config.Config, repoPath string) error {
	repoCfgPath := filepath.Join(repoPath, ".delegate", "config.json")
	info, err := os.Lstat(repoCfgPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "config", false, "repo .delegate/config.json must be a regular non-symlink file", contracts.CorrelationIDs{})
	}
	data, err := os.ReadFile(repoCfgPath)
	if err != nil {
		return err
	}
	return cfg.MergeRepoNarrowing(data)
}

func runConfigCmd(args []string) {
	if len(args) == 0 || args[0] != "validate" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "usage: delegate config validate --config <path>", contracts.CorrelationIDs{}))
	}
	fs := flag.NewFlagSet("config validate", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	_ = fs.String("json", "", "JSON output flag compatibility")
	_ = fs.Parse(args[1:])
	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	emitJSON(map[string]any{"valid": true, "schema_version": cfg.SchemaVersion, "default_tier": cfg.DefaultTier, "max_allowed_tier": cfg.MaxAllowedTier})
}

func runDiscoverCmd(args []string) {
	fs := flag.NewFlagSet("discover", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)
	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	ctx := context.Background()
	agents := agent.DiscoverInstalled(ctx, cfg.AgentBinaries)
	bwrapErr := isolation.NewBubblewrapProvider().Available(ctx)
	dkNonRoot := isolation.NewDockerProviderWithPreference(contracts.SandboxOCINonRoot)
	dkNonRootErr := dkNonRoot.Available(ctx)
	dkRootless := isolation.NewDockerProviderWithPreference(contracts.SandboxOCIRootless)
	dkRootlessErr := dkRootless.Available(ctx)
	posture, _ := dkNonRoot.InspectDaemonPosture(ctx)
	emitJSON(map[string]any{
		"agents": agents,
		"isolation_probes": map[string]any{
			"bwrap_none":            map[string]any{"available": bwrapErr == nil, "error": errString(bwrapErr)},
			"oci_nonroot_container": map[string]any{"available": dkNonRootErr == nil, "daemon_rootless": posture.DaemonRootless, "workload_non_root_uid": posture.WorkloadNonRootUID, "error": errString(dkNonRootErr)},
			"oci_rootless":          map[string]any{"available": dkRootlessErr == nil, "daemon_rootless": posture.DaemonRootless, "error": errString(dkRootlessErr)},
		},
	})
}

func runWorkerCmd(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	taskPath := fs.String("task", "", "TaskSpec JSON path")
	repoPath := fs.String("repo", ".", "target git repo path")
	agentID := fs.String("agent", "mock", "agent_id")
	agentBin := fs.String("agent-bin", "", "override agent executable path")
	probeBin := fs.String("probe-bin", "", "static canary probe binary path")
	runtimeID := fs.String("runtime", string(contracts.RuntimeDirectSubprocess), "runtime adapter ID")
	sandbox := fs.String("sandbox", string(contracts.SandboxBwrapOffline), "isolation provider ID")
	unattended := fs.Bool("unattended", true, "unattended execution mode")
	allowUnverifiedMock := fs.Bool("allow-unverified-mock", false, "allow unverified mock only when --unattended=false")
	allowSupervisedDev := fs.Bool("allow-supervised-unisolated-dev", false, "explicit non-unattended local dev override only")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)

	if *taskPath == "" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "--task is required", contracts.CorrelationIDs{}))
	}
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

	f, err := os.Open(*taskPath)
	if err != nil {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, fmt.Sprintf("open task file: %v", err), contracts.CorrelationIDs{}))
	}
	defer func() { _ = f.Close() }()
	task, err := contracts.DecodeStrictTaskSpec(f)
	if err != nil {
		failJSON(err)
	}

	st, err := store.Open(cfg.Paths.DataDir, task.RepoRootID, cliScrubber)
	if err != nil {
		failJSON(err)
	}
	wp := workspace.New(cfg.Paths.StateDir)
	orch := orchestrator.New(cfg, st, wp, cliScrubber)

	// Look up verified C1 tiers strictly from the Phase 4 capability registry for the exact fingerprint.
	var verifiedTiers []contracts.PermissionTier
	if dims, ferr := diagnostics.BuildFingerprintDimensions(context.Background(), diagnostics.TargetSpec{
		AgentID:             *agentID,
		AgentBinaryOverride: *agentBin,
		SandboxProvider:     contracts.SandboxProviderID(*sandbox),
		RuntimeID:           contracts.RuntimeID(*runtimeID),
	}, cfg, cliScrubber); ferr == nil {
		if prof, ok, perr := st.GetProfile(dims.Core.FingerprintID); perr == nil && ok && !prof.QuarantinedSafety {
			// Verify profile matches current fingerprint and has zero expired/quarantined blockers.
			evs, _ := st.ListEvidence(*agentID, dims.Core.FingerprintID, "", false)
			if len(evs) > 0 {
				adp, _ := agent.Resolve(*agentID)
				runs, _ := st.ListDiagnosticRuns(*agentID, dims.Core.FingerprintID)
				if freshProf, berr := diagnostics.BuildProfile(dims, adp, evs, runs, profTimeNow()); berr == nil && freshProf.UnattendedEligible {
					verifiedTiers = freshProf.VerifiedUnattendedTiers
				}
			}
		}
	}

	res, err := orch.ExecuteSingleWorker(context.Background(), orchestrator.RunOptions{
		Task:                         *task,
		RepoPath:                     absRepo,
		AgentID:                      *agentID,
		RuntimeID:                    contracts.RuntimeID(*runtimeID),
		SandboxProvider:              contracts.SandboxProviderID(*sandbox),
		AgentBinaryOverride:          *agentBin,
		ProbeBinaryPath:              *probeBin,
		VerifiedTiers:                verifiedTiers,
		Unattended:                   *unattended,
		AllowUnverifiedMock:          *allowUnverifiedMock,
		AllowSupervisedUnisolatedDev: *allowSupervisedDev,
	})
	emitJSON(map[string]any{
		"run_record": res.RunRecord,
		"events":     res.Events,
		"error":      errString(err),
	})
	if err != nil {
		os.Exit(1)
	}
}

func runStatusCmd(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	repoID := fs.String("repo-id", "", "repo_root_id")
	taskID := fs.String("task-id", "", "optional filter task_id")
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
	lost, _ := st.RecoverLostRuns(nil)
	runs, err := st.ListRunsByTask(*taskID)
	if err != nil {
		failJSON(err)
	}
	emitJSON(map[string]any{"runs": runs, "recovered_lost_count": len(lost)})
}

func runAuditCmd(args []string) {
	if len(args) == 0 || args[0] != "purge" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "usage: delegate audit purge --repo-id <id> --record <id> --category <cat>", contracts.CorrelationIDs{}))
	}
	fs := flag.NewFlagSet("audit purge", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	repoID := fs.String("repo-id", "", "repo_root_id")
	recordID := fs.String("record", "", "record/artifact ID to purge")
	category := fs.String("category", string(contracts.PurgeSecretPurge), "secret-purge|user-request|retention-expiry")
	_ = fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args[1:])

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	if *repoID == "" || *recordID == "" {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "--repo-id and --record are required", contracts.CorrelationIDs{}))
	}
	st, err := store.Open(cfg.Paths.DataDir, *repoID, cliScrubber)
	if err != nil {
		failJSON(err)
	}
	tomb, err := st.PurgeRecord(*recordID, contracts.PurgeCategory(*category), contracts.ActorUserCLI, "policy.q15.v1")
	if err != nil {
		failJSON(err)
	}
	resp := map[string]any{"tombstone": tomb}
	if tomb.Category == contracts.PurgeSecretPurge {
		resp["advisory"] = "Rotate the exposed credential externally with the issuing provider."
	}
	emitJSON(resp)
}

func emitJSON(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(cliScrubber.String(string(b)))
}

func failJSON(err error) {
	var ce *contracts.ContractError
	if errors.As(err, &ce) {
		scrubbed := *ce
		scrubbed.Message = cliScrubber.String(ce.Message)
		emitJSON(&scrubbed)
	} else {
		emitJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, cliScrubber.String(err.Error()), contracts.CorrelationIDs{}))
	}
	os.Exit(1)
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return cliScrubber.String(err.Error())
}

package main

import (
	"context"
	"flag"
	"fmt"
	"slices"
	"strings"
	"time"

	"delegate/internal/agent"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/store"
)

func profTimeNow() time.Time {
	return time.Now().UTC()
}

func runAgentsCmd(args []string) {
	if len(args) > 0 && args[0] == "list" {
		args = args[1:]
	}
	fs := flag.NewFlagSet("agents list", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	format := fs.String("format", "json", "output format: json|human")
	jsonFlag := fs.Bool("json", true, "emit JSON")
	_ = fs.Parse(args)
	if !*jsonFlag {
		*format = "human"
	}

	cfg, err := loadConfigFlag(*cfgPath)
	if err != nil {
		failJSON(err)
	}
	ctx := context.Background()
	discovered := agent.DiscoverInstalled(ctx, cfg.AgentBinaries)
	st, err := store.Open(cfg.Paths.DataDir, "global", cliScrubber)
	if err != nil {
		failJSON(err)
	}
	profiles, _ := st.ListProfiles("")

	type agentView struct {
		agent.DiscoveredAgent
		RecordedProfiles       int                        `json:"recorded_profiles"`
		VerifiedUnattendedTier []contracts.PermissionTier `json:"verified_unattended_tiers"`
		QuarantinedSafety      bool                       `json:"quarantined_safety"`
		LatestFingerprintID    string                     `json:"latest_fingerprint_id,omitempty"`
		ProfileStatusSummary   map[string]int             `json:"profile_status_summary,omitempty"`
	}

	profByAgent := map[string][]contracts.CapabilityProfile{}
	for _, p := range profiles {
		profByAgent[p.Fingerprint.AgentID] = append(profByAgent[p.Fingerprint.AgentID], p)
	}

	out := make([]agentView, 0, len(discovered)+1)
	seen := map[string]bool{}
	for _, d := range discovered {
		id := d.AgentID
		if id == "mockworker" {
			id = "mock"
			d.AgentID = "mock"
		}
		seen[id] = true
		view := agentView{DiscoveredAgent: d, VerifiedUnattendedTier: []contracts.PermissionTier{}}
		if plist := profByAgent[id]; len(plist) > 0 {
			latest := plist[len(plist)-1]
			view.RecordedProfiles = len(plist)
			view.VerifiedUnattendedTier = latest.VerifiedUnattendedTiers
			view.QuarantinedSafety = latest.QuarantinedSafety
			view.LatestFingerprintID = latest.FingerprintID
			view.ProfileStatusSummary = latest.StatusSummary
			view.UnattendedOK = latest.UnattendedEligible && !latest.QuarantinedSafety
		}
		out = append(out, view)
	}
	for id, plist := range profByAgent {
		if seen[id] || len(plist) == 0 {
			continue
		}
		latest := plist[len(plist)-1]
		out = append(out, agentView{
			DiscoveredAgent: agent.DiscoveredAgent{
				AgentID:       id,
				Installed:     false,
				Version:       latest.Fingerprint.AgentVersion,
				BinaryDigest:  latest.Fingerprint.BinaryDigest,
				EvidenceLevel: "Observed",
				UnattendedOK:  latest.UnattendedEligible && !latest.QuarantinedSafety,
			},
			RecordedProfiles:       len(plist),
			VerifiedUnattendedTier: latest.VerifiedUnattendedTiers,
			QuarantinedSafety:      latest.QuarantinedSafety,
			LatestFingerprintID:    latest.FingerprintID,
			ProfileStatusSummary:   latest.StatusSummary,
		})
	}

	if *format == "human" {
		fmt.Printf("%-12s %-9s %-18s %-12s %-28s %s\n", "AGENT", "INSTALLED", "VERSION", "UNATTENDED", "TIERS", "SUMMARY")
		for _, a := range out {
			tierStrs := make([]string, 0, len(a.VerifiedUnattendedTier))
			for _, t := range a.VerifiedUnattendedTier {
				tierStrs = append(tierStrs, string(t))
			}
			tiersFmt := "[" + strings.Join(tierStrs, ",") + "]"
			fmt.Printf("%-12s %-9t %-18s %-12t %-28s %v\n",
				a.AgentID, a.Installed, truncateStr(a.Version, 16), a.UnattendedOK, tiersFmt, a.ProfileStatusSummary)
		}
		return
	}
	emitJSON(map[string]any{"schema_version": "delegate.agents_list.v1", "agents": out})
}

func runDiagCmd(args []string) {
	if len(args) == 0 {
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, "usage: delegate diag <run|drift> [flags]", contracts.CorrelationIDs{}))
	}
	switch args[0] {
	case "run":
		runDiagExecCmd(args[1:])
	case "drift":
		runDiagDriftCmd(args[1:])
	default:
		failJSON(contracts.NewContractError(contracts.ErrCodeInvalidInput, "cli", false, fmt.Sprintf("unknown diag subcommand %q", args[0]), contracts.CorrelationIDs{}))
	}
}

func runDiagExecCmd(args []string) {
	fs := flag.NewFlagSet("diag run", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	agentID := fs.String("agent", "mock", "agent_id")
	agentBin := fs.String("agent-bin", "", "override agent executable path")
	mockBin := fs.String("mock-bin", "", "static mockworker binary path")
	sandbox := fs.String("sandbox", "", "isolation provider override (default from config)")
	runtimeID := fs.String("runtime", "", "runtime adapter override (default from config)")
	model := fs.String("model", "default", "requested model")
	effort := fs.String("effort", "default", "requested effort")
	trials := fs.Int("trials", 3, "trials per check")
	checks := fs.String("checks", "", "comma-separated check IDs or capability keys")
	allowLive := fs.Bool("allow-live-api", false, "explicit opt-in for external paid API calls (default false)")
	format := fs.String("format", "json", "output format: json|human")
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
	eng := diagnostics.NewEngine(cfg, st, cliScrubber)
	var filter []string
	if *checks != "" {
		filter = strings.Split(*checks, ",")
	}
	spec := diagnostics.TargetSpec{
		AgentID:             *agentID,
		AgentBinaryOverride: *agentBin,
		RequestedModel:      *model,
		RequestedEffort:     *effort,
		SandboxProvider:     contracts.SandboxProviderID(*sandbox),
		RuntimeID:           contracts.RuntimeID(*runtimeID),
	}
	if spec.AgentID == "mock" && *mockBin != "" && spec.AgentBinaryOverride == "" {
		spec.AgentBinaryOverride = *mockBin
	}
	summary, err := eng.RunDiagnostics(context.Background(), diagnostics.DiagRunOptions{
		Target:           spec,
		Trials:           *trials,
		CheckFilter:      filter,
		MockWorkerBinary: *mockBin,
		AllowLiveAPI:     *allowLive,
	})
	if err != nil {
		failJSON(err)
	}
	if *format == "human" {
		printHumanProfile(summary.Profile)
		return
	}
	emitJSON(summary)
}

func runDiagDriftCmd(args []string) {
	fs := flag.NewFlagSet("diag drift", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	agentID := fs.String("agent", "mock", "agent_id")
	agentBin := fs.String("agent-bin", "", "override agent executable path")
	sandbox := fs.String("sandbox", "", "isolation provider")
	runtimeID := fs.String("runtime", "", "runtime adapter")
	model := fs.String("model", "default", "requested model")
	effort := fs.String("effort", "default", "requested effort")
	apply := fs.Bool("apply", false, "persist STALE/EXPIRED invalidation updates on drift")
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
	eng := diagnostics.NewEngine(cfg, st, cliScrubber)
	currDims, err := eng.BuildTargetDimensions(context.Background(), diagnostics.TargetSpec{
		AgentID:             *agentID,
		AgentBinaryOverride: *agentBin,
		RequestedModel:      *model,
		RequestedEffort:     *effort,
		SandboxProvider:     contracts.SandboxProviderID(*sandbox),
		RuntimeID:           contracts.RuntimeID(*runtimeID),
	})
	if err != nil {
		failJSON(err)
	}
	profiles, err := st.ListProfiles(*agentID)
	if err != nil {
		failJSON(err)
	}
	if len(profiles) == 0 {
		emitJSON(map[string]any{
			"agent_id":               *agentID,
			"current_fingerprint_id": currDims.Core.FingerprintID,
			"has_recorded_baseline":  false,
			"message":                "No baseline profile stored; all capabilities currently UNKNOWN.",
		})
		return
	}

	reports := make([]diagnostics.DriftReport, 0, len(profiles))
	for _, p := range profiles {
		var rep diagnostics.DriftReport
		if *apply {
			rep, err = diagnostics.ReconcileDriftAndExpiry(st, p.Dimensions, currDims, time.Now().UTC())
			if err != nil {
				failJSON(err)
			}
		} else {
			rep = diagnostics.DiffFingerprints(p.Dimensions, currDims)
		}
		reports = append(reports, rep)
	}
	emitJSON(map[string]any{
		"schema_version":         "delegate.drift_check.v1",
		"agent_id":               *agentID,
		"current_fingerprint_id": currDims.Core.FingerprintID,
		"current_extended_fp_id": currDims.ExtendedFingerprintID,
		"applied_invalidation":   *apply,
		"drift_reports":          reports,
	})
}

func runProfileCmd(args []string) {
	if len(args) > 0 && args[0] == "show" {
		args = args[1:]
	}
	fs := flag.NewFlagSet("profile show", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	agentID := fs.String("agent", "", "agent_id filter")
	fpID := fs.String("fingerprint", "", "fingerprint_id filter")
	staleOnly := fs.Bool("stale-only", false, "show only expired/stale capabilities")
	unknownOnly := fs.Bool("unknown-only", false, "show only untested/unknown capabilities")
	format := fs.String("format", "json", "output format: json|human")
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
	profiles, err := st.ListProfiles(*agentID)
	if err != nil {
		failJSON(err)
	}

	var matched []contracts.CapabilityProfile
	now := time.Now().UTC()
	for _, p := range profiles {
		if *fpID != "" && p.FingerprintID != *fpID {
			continue
		}
		// Re-project dynamically from current evidence & current timestamp so TTL expiry shows immediately!
		evs, _ := st.ListEvidence(p.Fingerprint.AgentID, p.FingerprintID, "", false)
		runs, _ := st.ListDiagnosticRuns(p.Fingerprint.AgentID, p.FingerprintID)
		adp, _ := agent.Resolve(p.Fingerprint.AgentID)
		liveProf, bErr := diagnostics.BuildProfile(p.Dimensions, adp, evs, runs, now)
		if bErr == nil {
			liveProf.HistoryRevision = p.HistoryRevision
			if *staleOnly || *unknownOnly {
				filtered := map[string]contracts.CapabilityCell{}
				for k, c := range liveProf.Operational {
					if *staleOnly && c.HumanState == contracts.HumanEvidenceExpired {
						filtered[k] = c
					}
					if *unknownOnly && c.HumanState == contracts.HumanNotTested {
						filtered[k] = c
					}
				}
				liveProf.Operational = filtered
			}
			matched = append(matched, liveProf)
		}
	}

	if *format == "human" {
		for _, p := range matched {
			printHumanProfile(p)
		}
		return
	}
	emitJSON(map[string]any{"schema_version": "delegate.profile_list.v1", "count": len(matched), "profiles": matched})
}

func runEvidenceCmd(args []string) {
	if len(args) > 0 && args[0] == "list" {
		args = args[1:]
	}
	fs := flag.NewFlagSet("evidence list", flag.ExitOnError)
	cfgPath := fs.String("config", "", "config JSON file")
	agentID := fs.String("agent", "", "agent_id")
	fpID := fs.String("fingerprint", "", "fingerprint_id")
	capKey := fs.String("capability", "", "capability_key")
	includeHistory := fs.Bool("include-history", false, "include superseded historical records")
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
	evs, err := st.ListEvidence(*agentID, *fpID, *capKey, *includeHistory)
	if err != nil {
		failJSON(err)
	}
	emitJSON(map[string]any{"schema_version": "delegate.evidence_list.v1", "count": len(evs), "evidence": evs})
}

func printHumanProfile(p contracts.CapabilityProfile) {
	fmt.Printf("Profile %s | Agent=%s (%s) | Sandbox=%s | Runtime=%s\n",
		p.ProfileID, p.Fingerprint.AgentID, p.Fingerprint.AgentVersion, p.Fingerprint.SandboxProvider, p.Fingerprint.RuntimeID)
	fmt.Printf("Fingerprint=%s | UnattendedEligible=%t | Quarantined=%t | Tiers=%v\n",
		p.FingerprintID, p.UnattendedEligible, p.QuarantinedSafety, p.VerifiedUnattendedTiers)
	fmt.Printf("%-32s %-18s %-12s %-12s %s\n", "CAPABILITY", "HUMAN_STATE", "LEVEL", "SEC_OK", "SCOPE / REASON")
	keys := make([]string, 0, len(p.Operational))
	for k := range p.Operational {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		c := p.Operational[k]
		reason := c.Scope
		if c.InvalidatedReason != nil && *c.InvalidatedReason != "" {
			reason = *c.InvalidatedReason
		} else if c.ContradictionNote != "" {
			reason = c.ContradictionNote
		}
		fmt.Printf("%-32s %-18s %-12s %-12t %s\n", k, c.HumanState, c.Level, c.SecurityEligible, truncateStr(reason, 60))
	}
}

func truncateStr(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

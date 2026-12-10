package evaluation

import (
	"context"
	"os"
	"os/user"
	"path/filepath"
	"strings"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/diagnostics"
	"delegate/internal/isolation"
	"delegate/internal/redact"
	"delegate/internal/store"
)

// RealAgentReadiness summarizes non-destructive real-agent evaluation prerequisites (Workstream B).
type RealAgentReadiness struct {
	AgentID                 string                     `json:"agent_id"`
	Installed               bool                       `json:"installed"`
	BinaryPath              string                     `json:"binary_path,omitempty"`
	Version                 string                     `json:"version"`
	BinaryDigest            string                     `json:"binary_digest"`
	AuthStateForCurrentUser string                     `json:"auth_state_for_current_user"` // "not_detected" | "present_unverified" | "not_applicable"
	ProfileStatus           string                     `json:"profile_status"`              // "UNKNOWN" | "VERIFIED_OFFLINE" | ...
	TaskQualityStatus       string                     `json:"task_quality_status"`         // ALWAYS "UNKNOWN" until real live runs execute
	LiveEvalEligible        bool                       `json:"live_eval_eligible"`
	BlockingPrerequisites   []string                   `json:"blocking_prerequisites"`
	Remediation             string                     `json:"remediation"`
	VerifiedTiers           []contracts.PermissionTier `json:"verified_unattended_tiers"`
}

// HostReadinessReport reports non-root host and real-agent evaluation readiness without network calls or secret copying.
type HostReadinessReport struct {
	SchemaVersion           string               `json:"schema_version"`
	CurrentUser             string               `json:"current_user"`
	UID                     int                  `json:"uid"`
	BwrapOfflineAvailable   bool                 `json:"bwrap_none_available"`
	BwrapError              string               `json:"bwrap_error,omitempty"`
	DockerAvailable         bool                 `json:"docker_available"`
	DockerDaemonRootless    bool                 `json:"docker_daemon_rootless"`
	DockerError             string               `json:"docker_error,omitempty"`
	ConnectedT2EgressReady  bool                 `json:"connected_t2_egress_ready"`
	MissingEgressTools      []string             `json:"missing_egress_tools"`
	PaidLiveAPIOptInDefault bool                 `json:"paid_live_api_opt_in_default"` // always false
	Agents                  []RealAgentReadiness `json:"agents"`
}

// InspectHostEvaluationReadiness inspects non-root isolation, egress, and agent binary/auth readiness
// WITHOUT reading secrets, WITHOUT copying root credentials, and WITHOUT making any network/API calls.
func InspectHostEvaluationReadiness(ctx context.Context, cfg config.Config, st *store.Store, scrubber *redact.Scrubber) HostReadinessReport {
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	curUser := "unknown"
	if u, err := user.Current(); err == nil {
		curUser = u.Username
	}
	homeDir, _ := os.UserHomeDir()

	bwrapErr := isolation.NewBubblewrapProvider().Available(ctx)
	dk := isolation.NewDockerProviderWithPreference(contracts.SandboxOCINonRoot)
	dkErr := dk.Available(ctx)
	posture, _ := dk.InspectDaemonPosture(ctx)

	var missingNet []string
	for _, netTool := range []string{"slirp4netns", "pasta"} {
		if d := agent.DiscoverSingle(ctx, netTool, ""); !d.Installed {
			missingNet = append(missingNet, netTool)
		}
	}

	rep := HostReadinessReport{
		SchemaVersion:           "delegate.eval_readiness.v1",
		CurrentUser:             curUser,
		UID:                     os.Getuid(),
		BwrapOfflineAvailable:   bwrapErr == nil,
		DockerAvailable:         dkErr == nil,
		DockerDaemonRootless:    posture.DaemonRootless,
		ConnectedT2EgressReady:  len(missingNet) == 0,
		MissingEgressTools:      missingNet,
		PaidLiveAPIOptInDefault: false,
	}
	if bwrapErr != nil {
		rep.BwrapError = bwrapErr.Error()
	}
	if dkErr != nil {
		rep.DockerError = dkErr.Error()
	}

	targetAgents := []string{"mock", "codex", "claude", "agy", "copilot", "opencode"}
	discovered := agent.DiscoverInstalled(ctx, cfg.AgentBinaries)
	discMap := map[string]agent.DiscoveredAgent{}
	for _, d := range discovered {
		discMap[d.AgentID] = d
	}

	for _, id := range targetAgents {
		d := discMap[id]
		if id == "mock" && !d.Installed {
			d = discMap["mockworker"]
		}
		item := RealAgentReadiness{
			AgentID:           id,
			Installed:         d.Installed,
			BinaryPath:        d.BinaryPath,
			Version:           d.Version,
			BinaryDigest:      d.BinaryDigest,
			TaskQualityStatus: string(contracts.ProfileUnknown),
			VerifiedTiers:     []contracts.PermissionTier{},
		}

		if id == "mock" {
			item.AuthStateForCurrentUser = "not_applicable"
			item.ProfileStatus = string(contracts.ProfileUnknown)
			if !d.Installed {
				item.BlockingPrerequisites = append(item.BlockingPrerequisites, "mockworker binary missing from PATH or ./bin/mockworker")
				item.Remediation = "Build cmd/mockworker and run `delegate diag run --agent mock`."
			} else if !rep.BwrapOfflineAvailable {
				item.BlockingPrerequisites = append(item.BlockingPrerequisites, "bwrap_none isolation unavailable for current user")
			}
			if st != nil && d.Installed {
				if prof, ok := lookupAnyVerifiedProfile(ctx, cfg, st, scrubber, id); ok {
					item.VerifiedTiers = prof.VerifiedUnattendedTiers
					item.ProfileStatus = "VERIFIED_OFFLINE"
					item.LiveEvalEligible = true
				} else {
					item.BlockingPrerequisites = append(item.BlockingPrerequisites, "Run offline C1/C3 diagnostics for mock under bwrap_none")
					item.Remediation = "Run `delegate diag run --agent mock --sandbox bwrap_none`."
				}
			}
			rep.Agents = append(rep.Agents, item)
			continue
		}

		// Real external agents: NEVER infer readiness from mock or read actual secret values.
		item.ProfileStatus = string(contracts.ProfileUnknown)
		if !d.Installed {
			item.AuthStateForCurrentUser = "not_detected"
			item.BlockingPrerequisites = append(item.BlockingPrerequisites, "binary not found in PATH for current user")
		} else {
			item.AuthStateForCurrentUser = checkSafeNonSecretAuthPresence(id, homeDir)
			if item.AuthStateForCurrentUser == "not_detected" {
				item.BlockingPrerequisites = append(item.BlockingPrerequisites, "no credentials or provider config detected in user-owned directory")
			}
		}
		if !rep.ConnectedT2EgressReady {
			item.BlockingPrerequisites = append(item.BlockingPrerequisites, "connected model-API egress proxy unavailable (missing slirp4netns/pasta; zero-trust offline bwrap_none drops outbound network)")
		}
		if st != nil && d.Installed {
			if prof, ok := lookupAnyVerifiedProfile(ctx, cfg, st, scrubber, id); ok {
				item.VerifiedTiers = prof.VerifiedUnattendedTiers
				item.ProfileStatus = "C1_VERIFIED_REAL_AGENT"
			} else {
				item.BlockingPrerequisites = append(item.BlockingPrerequisites, "C1 operational and boundary diagnostics not yet verified against live model protocol")
			}
		}
		item.BlockingPrerequisites = append(item.BlockingPrerequisites, "paid live API benchmarking disabled by default (requires explicit opt-in)")
		item.Remediation = buildAgentRemediation(id, item.Installed, item.AuthStateForCurrentUser, rep.MissingEgressTools)
		rep.Agents = append(rep.Agents, item)
	}
	return rep
}

// checkSafeNonSecretAuthPresence checks ONLY file existence / directory non-empty status in current user's HOME;
// it NEVER reads token bytes, hashes, or fragments, and NEVER accesses /root or other users' directories.
func checkSafeNonSecretAuthPresence(agentID, homeDir string) string {
	if homeDir == "" {
		return "not_detected"
	}
	var candidatePaths []string
	switch agentID {
	case "codex":
		candidatePaths = []string{filepath.Join(homeDir, ".codex", "auth.json")}
	case "copilot":
		candidatePaths = []string{filepath.Join(homeDir, ".copilot", "config.json"), filepath.Join(homeDir, ".copilot", "hosts.json")}
	case "opencode":
		candidatePaths = []string{filepath.Join(homeDir, ".local", "share", "opencode", "auth.json"), filepath.Join(homeDir, ".config", "opencode", "opencode.json")}
	case "claude":
		candidatePaths = []string{filepath.Join(homeDir, ".claude.json"), filepath.Join(homeDir, ".claude", ".credentials.json")}
	case "agy":
		candidatePaths = []string{filepath.Join(homeDir, ".gemini", "settings.json")}
	}
	for _, p := range candidatePaths {
		if info, err := os.Stat(p); err == nil && info.Size() > 0 {
			return "present_unverified"
		}
	}
	return "not_detected"
}

func lookupAnyVerifiedProfile(ctx context.Context, cfg config.Config, st *store.Store, scrubber *redact.Scrubber, agentID string) (contracts.CapabilityProfile, bool) {
	if st == nil {
		return contracts.CapabilityProfile{}, false
	}
	adp, err := agent.Resolve(agentID)
	if err != nil {
		return contracts.CapabilityProfile{}, false
	}
	for _, model := range []string{"default", "mock-v1"} {
		for _, effort := range []string{"default", "low"} {
			dims, derr := diagnostics.BuildFingerprintDimensions(ctx, diagnostics.TargetSpec{
				AgentID:         agentID,
				RequestedModel:  model,
				RequestedEffort: effort,
				SandboxProvider: cfg.Isolation.Provider,
				RuntimeID:       cfg.Runtime.DefaultID,
			}, cfg, scrubber)
			if derr != nil {
				continue
			}
			evs, _ := st.ListEvidence(agentID, dims.Core.FingerprintID, "", false)
			if len(evs) == 0 {
				continue
			}
			runs, _ := st.ListDiagnosticRuns(agentID, dims.Core.FingerprintID)
			prof, perr := diagnostics.BuildProfile(dims, adp, evs, runs, timeNowUTC())
			if perr == nil && prof.UnattendedEligible {
				return prof, true
			}
		}
	}
	return contracts.CapabilityProfile{}, false
}

func buildAgentRemediation(agentID string, installed bool, authState string, missingNet []string) string {
	var steps []string
	if !installed {
		steps = append(steps, "Install "+agentID+" for unprivileged user without weakening host permissions")
	}
	if authState == "not_detected" {
		steps = append(steps, "Authenticate "+agentID+" as current non-root user or configure host API proxy credentials (never copy root credentials)")
	}
	if len(missingNet) > 0 {
		steps = append(steps, "Install "+strings.Join(missingNet, "/")+" or provision Unix-socket model_api_proxy for T2 egress")
	}
	steps = append(steps, "Run C1/C3 diagnostics, then invoke `delegate eval run --live=true --confirm-paid-api-opt-in` explicitly")
	return strings.Join(steps, "; ")
}

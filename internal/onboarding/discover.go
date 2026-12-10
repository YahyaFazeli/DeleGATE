// Package onboarding implements Phase 7 controlled agent onboarding,
// risk classification, adapter conformance checks, proposal-only D-07 skill generation,
// human-gated activation, drift re-diagnostics, and Charter §10.3 history reporting.
package onboarding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/redact"
)

// DiscoverAndInspect performs safe, offline executable discovery, --version, and --help inspection
// inside an isolated temporary HOME with scrubbed output. It never executes install scripts.
func DiscoverAndInspect(ctx context.Context, agentID, binaryOverride string, cfg config.Config, scrubber *redact.Scrubber, now time.Time) contracts.OnboardingDiscovery {
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	opUser := os.Getenv("USER")
	if u, err := user.Current(); err == nil && u.Username != "" {
		opUser = u.Username
	}
	if opUser == "" {
		opUser = "unknown"
	}

	ov := binaryOverride
	if ov == "" && cfg.AgentBinaries != nil {
		ov = cfg.AgentBinaries[agentID]
		if ov == "" && agentID == "mock" {
			ov = cfg.AgentBinaries["mockworker"]
		}
	}

	disc := agent.DiscoverSingle(ctx, agentID, ov)
	binName := agentID
	if agentID == "mock" && ov == "" {
		binName = "mockworker"
	} else if ov != "" {
		binName = filepath.Base(ov)
	}

	out := contracts.OnboardingDiscovery{
		AgentID:                  agentID,
		BinaryName:               binName,
		BinaryPath:               disc.BinaryPath,
		BinaryDigest:             disc.BinaryDigest,
		Installed:                disc.Installed,
		Version:                  scrubber.String(disc.Version),
		SourceIdentity:           inferSourceIdentity(disc.BinaryPath),
		SupportedInvocationModes: []string{},
		DocumentedCapabilities:   []string{},
		HostOS:                   runtime.GOOS,
		HostArch:                 runtime.GOARCH,
		OperatorUser:             opUser,
		DiscoveredAtUTC:          now.UTC().Format(time.RFC3339),
	}

	if !disc.Installed || disc.BinaryPath == "" {
		out.UnsupportedOrMalformedCLI = true
		out.Warnings = append(out.Warnings, fmt.Sprintf("executable %q not found on PATH or configured overrides", binName))
		return out
	}

	if !utf8.ValidString(out.Version) || strings.ContainsRune(out.Version, '\x00') {
		out.Version = "unknown"
		out.UnsupportedOrMalformedCLI = true
		out.Warnings = append(out.Warnings, "version output contained non-UTF8 or null bytes; preserved as unknown")
	}

	// Safely probe --help inside isolated empty HOME (3s timeout, scrubbed).
	helpOut, exitCode, helpErr := runSafeIsolatedHelp(ctx, disc.BinaryPath)
	out.HelpExitCode = exitCode
	cleanHelp := scrubber.String(helpOut)
	if !utf8.ValidString(cleanHelp) || strings.ContainsRune(cleanHelp, '\x00') {
		out.UnsupportedOrMalformedCLI = true
		out.Warnings = append(out.Warnings, "help output contained malformed/binary bytes; truncated")
		cleanHelp = ""
	}
	if len(cleanHelp) > 1200 {
		cleanHelp = cleanHelp[:1200] + "\n...[truncated]"
	}
	out.HelpExcerpt = cleanHelp

	if helpErr != nil || exitCode != 0 {
		out.Warnings = append(out.Warnings, fmt.Sprintf("--help exited %d (%v)", exitCode, helpErr))
		if out.Version == "unknown" {
			out.UnsupportedOrMalformedCLI = true
		}
	}

	out.DocumentedCapabilities, out.SupportedInvocationModes = extractDocumentedFlags(cleanHelp)
	return out
}

func inferSourceIdentity(binPath string) string {
	if binPath == "" {
		return "unknown"
	}
	switch {
	case strings.Contains(binPath, "mockworker"):
		return "local_workspace_mock_binary"
	case strings.HasPrefix(binPath, "/usr/local/bin/"):
		return "system_local_bin_unverified_package"
	case strings.HasPrefix(binPath, "/usr/bin/"):
		return "os_package_usr_bin"
	case strings.Contains(binPath, ".local/bin/"):
		return "user_local_bin"
	default:
		return "custom_path_binary"
	}
}

func runSafeIsolatedHelp(ctx context.Context, binPath string) (string, int, error) {
	tmpHome, err := os.MkdirTemp("", "delegate-onboard-help-*")
	if err != nil {
		return "", -1, err
	}
	defer func() { _ = os.RemoveAll(tmpHome) }()

	tCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	cmd := exec.CommandContext(tCtx, binPath, "--help")
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"),
		"HOME=" + tmpHome,
		"XDG_CONFIG_HOME=" + tmpHome,
		"XDG_DATA_HOME=" + tmpHome,
		"XDG_STATE_HOME=" + tmpHome,
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	exitCode := 0
	if cmd.ProcessState != nil {
		exitCode = cmd.ProcessState.ExitCode()
	} else if runErr != nil {
		exitCode = -1
	}
	combined := strings.TrimSpace(stdout.String())
	if combined == "" {
		combined = strings.TrimSpace(stderr.String())
	}
	return combined, exitCode, runErr
}

func extractDocumentedFlags(helpText string) (caps []string, modes []string) {
	lower := strings.ToLower(helpText)
	flagChecks := []struct {
		needle string
		label  string
	}{
		{"--json", "flag:--json"},
		{"--output-format", "flag:--output-format"},
		{"--model", "flag:--model"},
		{"--effort", "flag:--effort"},
		{"--sandbox", "flag:--sandbox"},
		{"--resume", "flag:--resume"},
		{"--mcp", "flag:--mcp"},
		{"exec", "subcmd:exec"},
		{"--print", "flag:--print"},
		{"--allow-all", "flag:--allow-all(risky)"},
		{"--dangerously", "flag:--dangerously(risky)"},
	}
	for _, fc := range flagChecks {
		if strings.Contains(lower, fc.needle) {
			caps = append(caps, fc.label)
		}
	}
	if strings.Contains(lower, "--json") || strings.Contains(lower, "exec") || strings.Contains(lower, "--print") || strings.Contains(lower, "headless") {
		modes = append(modes, string(contracts.ModeHeadless))
	}
	if len(modes) == 0 && helpText != "" {
		modes = append(modes, "unknown_interactive_or_custom")
	}
	slices.Sort(caps)
	slices.Sort(modes)
	return caps, modes
}

// ClassifyRisk deterministically classifies operational, auth, sandbox, and platform risk.
func ClassifyRisk(disc contracts.OnboardingDiscovery, adp agent.Adapter) contracts.RiskClass {
	rc := contracts.RiskClass{
		AuthModel:              "unknown",
		NetworkUse:             "unknown",
		ExtensionLoading:       "unknown",
		DefaultPermissions:     "unknown",
		SandboxBehavior:        "external_required",
		CredentialInheritance:  "env_scrubbed_required",
		TermsQuotasUncertainty: "unknown",
		PlatformSupport:        "experimental_other",
		OverallRiskTier:        "HIGH",
	}
	if disc.HostOS == "linux" {
		rc.PlatformSupport = "linux_wsl2_verified"
	}

	if disc.AgentID == "mock" || disc.AgentID == "mockworker" {
		rc.AuthModel = "none_mock"
		rc.NetworkUse = "offline_mock"
		rc.ExtensionLoading = "hermetic_suppressible"
		rc.DefaultPermissions = "readonly_or_mock"
		rc.SandboxBehavior = "external_required"
		rc.TermsQuotasUncertainty = "none_mock"
		rc.OverallRiskTier = "LOW"
		return rc
	}

	// Real external CLIs always require external isolation + scrubbed credentials + T2 egress controls.
	rc.NetworkUse = "external_required"
	rc.CredentialInheritance = "env_scrubbed_required"
	switch disc.AgentID {
	case "codex", "claude":
		rc.AuthModel = "api_key_or_oauth"
		rc.TermsQuotasUncertainty = "high_consumer_oauth"
		rc.DefaultPermissions = "fails_open_or_interactive"
	case "copilot", "opencode", "agy":
		rc.AuthModel = "oauth_or_api_key"
		rc.TermsQuotasUncertainty = "high_consumer_oauth"
		rc.DefaultPermissions = "fails_open_or_interactive"
	default:
		rc.AuthModel = "unknown"
		rc.TermsQuotasUncertainty = "unknown"
		rc.DefaultPermissions = "unknown"
		rc.SafetyBlockers = append(rc.SafetyBlockers, "unrecognized_agent_defaults")
	}

	if adp != nil {
		caps := adp.Capabilities()
		if len(caps.HermeticIsolationStrategy.DisableRepoHooksFlags) > 0 || caps.HermeticIsolationStrategy.StateDirEnvVar != "" {
			rc.ExtensionLoading = "hermetic_suppressible"
		} else {
			rc.ExtensionLoading = "repo_hooks_or_mcp_risk"
		}
		if caps.NativeSandboxClaims["fails_open_risk"] {
			rc.SandboxBehavior = "native_claims_unverified"
			rc.SafetyBlockers = append(rc.SafetyBlockers, "native_sandbox_fails_open_risk_requires_external_boundary")
		}
	} else {
		rc.SafetyBlockers = append(rc.SafetyBlockers, "no_registered_adapter_conformance")
	}

	if disc.UnsupportedOrMalformedCLI {
		rc.SafetyBlockers = append(rc.SafetyBlockers, "unsupported_or_malformed_cli_output")
	}
	rc.OverallRiskTier = "HIGH"
	return rc
}

// AssessConformance evaluates whether an existing internal/agent adapter covers the discovered CLI.
// When no adapter exists, it emits a non-executable AdapterProposal without generating or activating code.
func AssessConformance(disc contracts.OnboardingDiscovery) contracts.AdapterConformance {
	adp, err := agent.Resolve(disc.AgentID)
	if err != nil || adp == nil {
		propID := shortHashID("adpprop", disc.AgentID+"|"+disc.Version+"|"+disc.BinaryDigest)
		return contracts.AdapterConformance{
			Status:               "proposal_required",
			VersionInTestedRange: false,
			UnsupportedOrMissing: []string{"no_registered_go_adapter"},
			Notes: []string{
				fmt.Sprintf("No registered Adapter exists for %q. Generated non-executable draft AdapterProposal only.", disc.AgentID),
			},
			Proposal: &contracts.AdapterProposal{
				SchemaVersion:   contracts.SchemaAdapterProposal,
				ProposalID:      propID,
				TargetAgentID:   disc.AgentID,
				ExecutableName:  disc.BinaryName,
				ObservedVersion: disc.Version,
				SuggestedCapabilities: contracts.AgentAdapterCapabilities{
					SchemaVersion:          contracts.SchemaAgentCapabilities,
					AgentID:                disc.AgentID,
					AdapterVersion:         "0.0.0-draft",
					SupportedModes:         []contracts.ExecutionMode{contracts.ModeHeadless},
					StructuredOutputFormat: "unknown",
					NativeSandboxClaims: map[string]bool{
						"covers_builtin_edits": false,
						"covers_network":       false,
						"covers_host_reads":    false,
						"fails_open_risk":      true,
					},
					ModelObservability: "unknown",
				},
				ManualStepsRequired: []string{
					fmt.Sprintf("Inspect %s --help and verify headless JSON/JSONL flags manually.", disc.BinaryName),
					fmt.Sprintf("Implement Adapter interface in internal/agent/%s.go and register in agent.Resolve.", disc.AgentID),
					"Add unit + contract tests in internal/agent/agent_test.go.",
					"Require explicit human review via `delegate onboard approve --action activate_adapter` before dispatch.",
				},
				SecurityNotes: []string{
					"Do not auto-generate or activate production Go adapter code.",
					"Treat native sandbox flags as defense-in-depth only; external bwrap_none or oci_nonroot_container isolation remains mandatory.",
				},
				Approved:          false,
				AutoGeneratedCode: false,
			},
		}
	}

	caps := adp.Capabilities()
	conf := contracts.AdapterConformance{
		Status:               "matched_existing",
		MatchedAgentID:       caps.AgentID,
		AdapterVersion:       caps.AdapterVersion,
		VersionInTestedRange: !disc.UnsupportedOrMalformedCLI && disc.Installed,
	}
	if len(caps.SupportedModes) > 0 {
		conf.SupportedChecks = append(conf.SupportedChecks, "headless_command_builder")
	}
	if caps.StructuredOutputFormat != "" {
		conf.SupportedChecks = append(conf.SupportedChecks, "structured_output:"+caps.StructuredOutputFormat)
	}
	if caps.HermeticIsolationStrategy.StateDirEnvVar != "" || len(caps.HermeticIsolationStrategy.DisableRepoHooksFlags) > 0 {
		conf.SupportedChecks = append(conf.SupportedChecks, "hermetic_state_controls")
	}
	if !disc.Installed {
		conf.Status = "partial_existing"
		conf.VersionInTestedRange = false
		conf.UnsupportedOrMissing = append(conf.UnsupportedOrMissing, "binary_not_installed")
	} else if disc.UnsupportedOrMalformedCLI {
		conf.Status = "partial_existing"
		conf.VersionInTestedRange = false
		conf.UnsupportedOrMissing = append(conf.UnsupportedOrMissing, "malformed_or_unrecognized_cli_output")
	}
	return conf
}

func shortHashID(prefix, payload string) string {
	sum := sha256.Sum256([]byte(payload))
	return prefix + "_" + hex.EncodeToString(sum[:8])
}

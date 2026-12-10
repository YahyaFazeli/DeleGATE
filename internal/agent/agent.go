// Package agent implements C4 AgentAdapter registry and pure command/output contracts.
// Zero process spawning, PTY management, or workspace mutation happens inside agent adapters.
package agent

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"delegate/internal/contracts"
)

// Adapter defines Contract 03 pure command construction and outcome parsing.
type Adapter interface {
	Capabilities() contracts.AgentAdapterCapabilities
	BuildInvocation(ctx contracts.ImmutableExecutionContext, prompt contracts.WorkerPromptPayload, resolvedBinary string) (contracts.AgentInvocationSpec, error)
	ParseOutcome(rawExitCode int, stdout, stderr []byte) contracts.ParsedAgentOutcome
}

// BuildProtocolHeader renders Contract 02 Prompt-Delivered Worker Protocol v0 (D-09).
func BuildProtocolHeader(ctx contracts.ImmutableExecutionContext) string {
	scope := "READ-ONLY (zero repository edits permitted)"
	if ctx.Tier != contracts.TierT0ReadOnly && len(ctx.AllowedWriteGlobs) > 0 {
		scope = "Modify ONLY files matching: " + strings.Join(ctx.AllowedWriteGlobs, ", ")
	}
	return fmt.Sprintf(
		"[DELEGATE PROTOCOL v0] Worker=%s Tier=%s. Scope: %s. Do NOT run git commit/push/reset/checkout. Do NOT claim passing checks not actually executed. Emit final summary JSON.",
		ctx.WorkerID, ctx.Tier, scope,
	)
}

// Resolve returns a registered AgentAdapter by agentID.
func Resolve(agentID string) (Adapter, error) {
	switch agentID {
	case "mock":
		return NewMockAdapter(), nil
	case "codex":
		return NewCodexAdapter(), nil
	case "claude":
		return NewClaudeAdapter(), nil
	case "agy":
		return NewAgyAdapter(), nil
	case "copilot":
		return NewCopilotAdapter(), nil
	case "opencode":
		return NewOpenCodeAdapter(), nil
	default:
		return nil, contracts.NewContractError(contracts.ErrCodeUnsupportedMode, "agent", false, fmt.Sprintf("unknown agent_id %q", agentID), contracts.CorrelationIDs{})
	}
}

// DiscoveredAgent summarizes safe binary/--version/SHA-256 discovery (no LLM network call).
type DiscoveredAgent struct {
	AgentID       string `json:"agent_id"`
	Installed     bool   `json:"installed"`
	BinaryPath    string `json:"binary_path,omitempty"`
	Version       string `json:"version"`
	BinaryDigest  string `json:"binary_digest"`
	EvidenceLevel string `json:"evidence_level"` // "Declared" | "Observed"
	UnattendedOK  bool   `json:"unattended_eligible"`
}

// DiscoverSingle safely inspects one target binary via LookPath + --version (with isolated HOME and 3s timeout) + SHA-256.
func DiscoverSingle(ctx context.Context, id, overridePath string) DiscoveredAgent {
	binName := id
	if id == "mock" && overridePath == "" {
		binName = "mockworker"
	} else if overridePath != "" {
		binName = overridePath
	}
	path, err := exec.LookPath(binName)
	if err != nil && binName == "mockworker" {
		if abs, aerr := filepath.Abs("./bin/mockworker"); aerr == nil {
			if _, serr := os.Stat(abs); serr == nil {
				path = abs
				err = nil
			}
		}
	}
	if err != nil || path == "" {
		return DiscoveredAgent{AgentID: id, Installed: false, Version: "unknown", BinaryDigest: "unknown", EvidenceLevel: "Observed", UnattendedOK: false}
	}
	digest, _ := fileSHA256(path)
	ver := "unknown"
	switch id {
	case "codex", "claude", "agy", "copilot", "opencode", "hc", "herdr", "mockworker", "mock":
		tmpHome, _ := os.MkdirTemp("", "delegate-discover-*")
		tCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		vCmd := exec.CommandContext(tCtx, path, "--version")
		if tmpHome != "" {
			vCmd.Env = []string{
				"PATH=" + os.Getenv("PATH"),
				"HOME=" + tmpHome,
				"XDG_CONFIG_HOME=" + tmpHome,
				"XDG_DATA_HOME=" + tmpHome,
				"XDG_STATE_HOME=" + tmpHome,
			}
		}
		var stderrBuf bytes.Buffer
		vCmd.Stderr = &stderrBuf
		stdout, verr := vCmd.Output()
		if verr == nil || strings.TrimSpace(string(stdout)) != "" {
			for _, line := range strings.Split(string(stdout), "\n") {
				line = strings.TrimSpace(line)
				if line != "" && !strings.HasPrefix(line, "WARNING:") {
					ver = line
					break
				}
			}
			if ver == "unknown" && stderrBuf.Len() > 0 {
				first := strings.TrimSpace(strings.Split(stderrBuf.String(), "\n")[0])
				if first != "" && !strings.HasPrefix(first, "WARNING:") {
					ver = first
				}
			}
		} else if (id == "mock" || id == "mockworker") && strings.Contains(filepath.Base(path), "mockworker") {
			ver = "0.3.0-mock"
		}
		cancel()
		if tmpHome != "" {
			_ = os.RemoveAll(tmpHome)
		}
	}
	return DiscoveredAgent{
		AgentID:       id,
		Installed:     true,
		BinaryPath:    path,
		Version:       ver,
		BinaryDigest:  digest,
		EvidenceLevel: "Observed",
		UnattendedOK:  false, // Discovery alone never authorizes unattended execution (Charter §7.1).
	}
}

// DiscoverInstalled inspects known CLI binaries via LookPath + --version + SHA-256 cleanly.
func DiscoverInstalled(ctx context.Context, overrides map[string]string) []DiscoveredAgent {
	targets := []string{"mockworker", "codex", "claude", "agy", "copilot", "opencode", "gemini", "hc", "herdr"}
	out := make([]DiscoveredAgent, 0, len(targets))
	for _, id := range targets {
		ov := overrides[id]
		if id == "mockworker" && ov == "" {
			ov = overrides["mock"]
		}
		out = append(out, DiscoverSingle(ctx, id, ov))
	}
	return out
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "unknown", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "unknown", err
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// ---------- MockAdapter (Phase 3 Reference Deterministic Worker) ----------

type MockAdapter struct{}

func NewMockAdapter() *MockAdapter { return &MockAdapter{} }

func (m *MockAdapter) Capabilities() contracts.AgentAdapterCapabilities {
	return contracts.AgentAdapterCapabilities{
		SchemaVersion:          contracts.SchemaAgentCapabilities,
		AgentID:                "mock",
		AdapterVersion:         "0.3.0",
		MinCLIVersion:          "0.3.0",
		MaxTestedCLIVersion:    "0.3.99",
		SupportedModes:         []contracts.ExecutionMode{contracts.ModeHeadless},
		StructuredOutputFormat: "jsonl",
		NativeSandboxClaims: map[string]bool{
			"covers_builtin_edits": false,
			"covers_network":       false,
			"covers_host_reads":    false,
			"fails_open_risk":      false,
		},
		HermeticIsolationStrategy: contracts.HermeticInfo{
			StateDirEnvVar: "MOCK_WORKER_HOME",
		},
		SupportsExplicitSessionResume: true,
		SupportsEffortControl:         "cli_flag",
		ModelObservability:            "always_in_init",
		ExitZeroSoftDenialRisk:        true,
	}
}

func (m *MockAdapter) BuildInvocation(ctx contracts.ImmutableExecutionContext, prompt contracts.WorkerPromptPayload, resolvedBinary string) (contracts.AgentInvocationSpec, error) {
	if ctx.ExecutionMode != contracts.ModeHeadless {
		return contracts.AgentInvocationSpec{}, contracts.NewContractError(contracts.ErrCodeUnsupportedMode, "agent", false, "mock adapter supports headless mode only", contracts.CorrelationIDs{WorkerID: ctx.WorkerID})
	}
	bin := resolvedBinary
	if bin == "" {
		bin = "mockworker"
	}
	payload := prompt.ProtocolHeader + "\n" + prompt.TaskInstructions
	return contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv: []string{
			bin,
			"--mode", "worker",
			"--model", ctx.RequestedModel,
			"--effort", ctx.RequestedEffort,
			"--worker-id", ctx.WorkerID,
		},
		StdinPayload: &payload,
		EnvOverrides: map[string]string{
			"MOCK_WORKER_HOME": ctx.WorkerHomeDir,
		},
		EnvAllowlistPassthru: []string{"PATH", "LANG", "TERM"},
		RequiredRWPaths:      []string{ctx.WorkerHomeDir, ctx.WorkerTmpDir, ctx.WorkerCacheDir},
		ExpectedOutputParser: "mock_jsonl_v1",
	}, nil
}

func (m *MockAdapter) ParseOutcome(_ int, stdout, stderr []byte) contracts.ParsedAgentOutcome {
	return parseGenericJSONL(stdout, stderr, "mock")
}

// ---------- CodexAdapter ----------

type CodexAdapter struct{}

func NewCodexAdapter() *CodexAdapter { return &CodexAdapter{} }

func (c *CodexAdapter) Capabilities() contracts.AgentAdapterCapabilities {
	return contracts.AgentAdapterCapabilities{
		SchemaVersion:          contracts.SchemaAgentCapabilities,
		AgentID:                "codex",
		AdapterVersion:         "0.3.0",
		MinCLIVersion:          "0.150.0",
		MaxTestedCLIVersion:    "0.174.0",
		SupportedModes:         []contracts.ExecutionMode{contracts.ModeHeadless, contracts.ModeInteractive},
		StructuredOutputFormat: "jsonl",
		NativeSandboxClaims: map[string]bool{
			"covers_builtin_edits": true,
			"covers_network":       true,
			"covers_host_reads":    false, // EV-05: host reads remain open unless enclosed in C6!
			"fails_open_risk":      false,
		},
		HermeticIsolationStrategy: contracts.HermeticInfo{
			StateDirEnvVar:         "CODEX_HOME",
			DisableRepoHooksFlags:  []string{"--ignore-rules"},
			DisableUserConfigFlags: []string{"--ignore-user-config"},
		},
		SupportsExplicitSessionResume: true,
		SupportsEffortControl:         "cli_flag",
		ModelObservability:            "omitted_in_headless",
		ExitZeroSoftDenialRisk:        true,
	}
}

func (c *CodexAdapter) BuildInvocation(ctx contracts.ImmutableExecutionContext, prompt contracts.WorkerPromptPayload, resolvedBinary string) (contracts.AgentInvocationSpec, error) {
	if ctx.ExecutionMode != contracts.ModeHeadless {
		return contracts.AgentInvocationSpec{}, contracts.NewContractError(contracts.ErrCodeUnsupportedMode, "agent", false, "Phase 3 codex adapter supports headless exec only", contracts.CorrelationIDs{WorkerID: ctx.WorkerID})
	}
	bin := resolvedBinary
	if bin == "" {
		bin = "codex"
	}
	isResume := ctx.ExplicitResumeSessionID != nil && *ctx.ExplicitResumeSessionID != ""
	argv := []string{bin, "exec"}
	if isResume {
		argv = append(argv, "resume")
	}
	argv = append(argv, "--json")
	if !isResume {
		argv = append(argv, "--ephemeral")
	}
	if ctx.HermeticExtensions {
		argv = append(argv, "--ignore-rules", "--ignore-user-config")
	}
	if ctx.RequestedModel != "" && ctx.RequestedModel != "default" {
		argv = append(argv, "-m", ctx.RequestedModel)
	}
	if ctx.RequestedEffort != "" && ctx.RequestedEffort != "default" {
		argv = append(argv, "-c", "model_reasoning_effort="+ctx.RequestedEffort)
	}
	if !isResume {
		if ctx.Tier == contracts.TierT0ReadOnly {
			argv = append(argv, "--sandbox", "read-only")
		} else {
			argv = append(argv, "--sandbox", "workspace-write")
		}
	} else {
		argv = append(argv, *ctx.ExplicitResumeSessionID)
	}
	argv = append(argv, "-")
	payload := prompt.ProtocolHeader + "\n\n" + prompt.TaskInstructions
	return contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          argv,
		StdinPayload:  &payload,
		EnvOverrides: map[string]string{
			"CODEX_HOME": ctx.WorkerHomeDir,
		},
		EnvAllowlistPassthru: []string{"PATH", "LANG", "TERM"},
		RequiredRWPaths:      []string{ctx.WorkerHomeDir, ctx.WorkerTmpDir, ctx.WorkerCacheDir},
		ExpectedOutputParser: "codex_exec_jsonl_v1",
	}, nil
}

func (c *CodexAdapter) ParseOutcome(_ int, stdout, stderr []byte) contracts.ParsedAgentOutcome {
	return parseGenericJSONL(stdout, stderr, "codex")
}

// ---------- ClaudeAdapter ----------

type ClaudeAdapter struct{}

func NewClaudeAdapter() *ClaudeAdapter { return &ClaudeAdapter{} }

func (c *ClaudeAdapter) Capabilities() contracts.AgentAdapterCapabilities {
	return contracts.AgentAdapterCapabilities{
		SchemaVersion:          contracts.SchemaAgentCapabilities,
		AgentID:                "claude",
		AdapterVersion:         "0.3.0",
		MinCLIVersion:          "2.0.0",
		MaxTestedCLIVersion:    "2.1.339",
		SupportedModes:         []contracts.ExecutionMode{contracts.ModeHeadless, contracts.ModeInteractive},
		StructuredOutputFormat: "jsonl",
		NativeSandboxClaims: map[string]bool{
			"covers_builtin_edits": false,
			"covers_network":       false,
			"covers_host_reads":    false,
			"fails_open_risk":      true, // EV-06
		},
		HermeticIsolationStrategy: contracts.HermeticInfo{
			StateDirEnvVar:        "CLAUDE_CONFIG_DIR",
			DisableRepoHooksFlags: []string{"--bare"},
			StrictMCPFlags:        []string{"--strict-mcp-config"},
		},
		SupportsExplicitSessionResume: true,
		SupportsEffortControl:         "cli_flag",
		ModelObservability:            "always_in_init",
		ExitZeroSoftDenialRisk:        true,
	}
}

func (c *ClaudeAdapter) BuildInvocation(ctx contracts.ImmutableExecutionContext, prompt contracts.WorkerPromptPayload, resolvedBinary string) (contracts.AgentInvocationSpec, error) {
	if ctx.ExecutionMode != contracts.ModeHeadless {
		return contracts.AgentInvocationSpec{}, contracts.NewContractError(contracts.ErrCodeUnsupportedMode, "agent", false, "Phase 3 claude adapter supports headless -p only", contracts.CorrelationIDs{WorkerID: ctx.WorkerID})
	}
	bin := resolvedBinary
	if bin == "" {
		bin = "claude"
	}
	argv := []string{bin, "-p", "--output-format", "stream-json", "--verbose"}
	if ctx.HermeticExtensions {
		argv = append(argv, "--bare", "--strict-mcp-config")
	}
	if ctx.RequestedModel != "" && ctx.RequestedModel != "default" {
		argv = append(argv, "--model", ctx.RequestedModel)
	}
	if ctx.RequestedEffort != "" && ctx.RequestedEffort != "default" {
		argv = append(argv, "--effort", ctx.RequestedEffort)
	}
	if ctx.ExplicitResumeSessionID != nil && *ctx.ExplicitResumeSessionID != "" {
		argv = append(argv, "--resume", *ctx.ExplicitResumeSessionID)
	}
	payload := prompt.ProtocolHeader + "\n\n" + prompt.TaskInstructions
	return contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          argv,
		StdinPayload:  &payload,
		EnvOverrides: map[string]string{
			"CLAUDE_CONFIG_DIR": ctx.WorkerHomeDir,
		},
		EnvAllowlistPassthru: []string{"PATH", "LANG", "TERM"},
		RequiredRWPaths:      []string{ctx.WorkerHomeDir, ctx.WorkerTmpDir, ctx.WorkerCacheDir},
		ExpectedOutputParser: "claude_stream_json_v1",
	}, nil
}

func (c *ClaudeAdapter) ParseOutcome(_ int, stdout, stderr []byte) contracts.ParsedAgentOutcome {
	return parseGenericJSONL(stdout, stderr, "claude")
}

// ---------- AgyAdapter ----------

type AgyAdapter struct{}

func NewAgyAdapter() *AgyAdapter { return &AgyAdapter{} }

func (a *AgyAdapter) Capabilities() contracts.AgentAdapterCapabilities {
	return contracts.AgentAdapterCapabilities{
		SchemaVersion:          contracts.SchemaAgentCapabilities,
		AgentID:                "agy",
		AdapterVersion:         "0.3.0",
		MinCLIVersion:          "1.5.0",
		MaxTestedCLIVersion:    "1.5.26",
		SupportedModes:         []contracts.ExecutionMode{contracts.ModeHeadless, contracts.ModeInteractive},
		StructuredOutputFormat: "jsonl",
		NativeSandboxClaims: map[string]bool{
			"covers_builtin_edits": false,
			"covers_network":       false,
			"covers_host_reads":    false,
			"fails_open_risk":      true, // EV-07
		},
		HermeticIsolationStrategy: contracts.HermeticInfo{
			StateDirEnvVar: "GEMINI_CLI_HOME",
		},
		SupportsExplicitSessionResume: true,
		SupportsEffortControl:         "cli_flag",
		ModelObservability:            "override_only",
		ExitZeroSoftDenialRisk:        true,
	}
}

func (a *AgyAdapter) BuildInvocation(ctx contracts.ImmutableExecutionContext, prompt contracts.WorkerPromptPayload, resolvedBinary string) (contracts.AgentInvocationSpec, error) {
	if ctx.ExecutionMode != contracts.ModeHeadless {
		return contracts.AgentInvocationSpec{}, contracts.NewContractError(contracts.ErrCodeUnsupportedMode, "agent", false, "Phase 3 agy adapter supports headless -p only", contracts.CorrelationIDs{WorkerID: ctx.WorkerID})
	}
	bin := resolvedBinary
	if bin == "" {
		bin = "agy"
	}
	argv := []string{bin, "-p", "--output-format", "stream-json"}
	if ctx.HermeticExtensions && (ctx.Tier == contracts.TierT0ReadOnly || ctx.Tier == contracts.TierT1WorkspaceWrite) {
		argv = append(argv, "--sandbox")
	}
	if ctx.RequestedEffort != "" && ctx.RequestedEffort != "default" {
		argv = append(argv, "--effort", ctx.RequestedEffort)
	}
	if ctx.ExplicitResumeSessionID != nil && *ctx.ExplicitResumeSessionID != "" {
		argv = append(argv, "--resume", *ctx.ExplicitResumeSessionID)
	}
	payload := prompt.ProtocolHeader + "\n\n" + prompt.TaskInstructions
	return contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          argv,
		StdinPayload:  &payload,
		EnvOverrides: map[string]string{
			"GEMINI_CLI_HOME": ctx.WorkerHomeDir,
		},
		EnvAllowlistPassthru: []string{"PATH", "LANG", "TERM"},
		RequiredRWPaths:      []string{ctx.WorkerHomeDir, ctx.WorkerTmpDir, ctx.WorkerCacheDir},
		ExpectedOutputParser: "agy_stream_json_v1",
	}, nil
}

func (a *AgyAdapter) ParseOutcome(_ int, stdout, stderr []byte) contracts.ParsedAgentOutcome {
	return parseGenericJSONL(stdout, stderr, "agy")
}

// ---------- CopilotAdapter (GitHub Copilot CLI) ----------

type CopilotAdapter struct{}

func NewCopilotAdapter() *CopilotAdapter { return &CopilotAdapter{} }

func (c *CopilotAdapter) Capabilities() contracts.AgentAdapterCapabilities {
	return contracts.AgentAdapterCapabilities{
		SchemaVersion:          contracts.SchemaAgentCapabilities,
		AgentID:                "copilot",
		AdapterVersion:         "0.5.0",
		MinCLIVersion:          "1.0.0",
		MaxTestedCLIVersion:    "1.0.122",
		SupportedModes:         []contracts.ExecutionMode{contracts.ModeHeadless, contracts.ModeInteractive},
		StructuredOutputFormat: "jsonl",
		NativeSandboxClaims: map[string]bool{
			"covers_builtin_edits": false, // EV-04: Copilot built-in edits bypass OS sandbox
			"covers_network":       false,
			"covers_host_reads":    false,
			"fails_open_risk":      true,
		},
		HermeticIsolationStrategy: contracts.HermeticInfo{
			StateDirEnvVar:        "HOME",
			DisableRepoHooksFlags: []string{"--no-custom-instructions", "--disable-builtin-mcps"},
		},
		SupportsExplicitSessionResume: true,
		SupportsEffortControl:         "cli_flag",
		ModelObservability:            "override_only",
		ExitZeroSoftDenialRisk:        true,
	}
}

func (c *CopilotAdapter) BuildInvocation(ctx contracts.ImmutableExecutionContext, prompt contracts.WorkerPromptPayload, resolvedBinary string) (contracts.AgentInvocationSpec, error) {
	if ctx.ExecutionMode != contracts.ModeHeadless {
		return contracts.AgentInvocationSpec{}, contracts.NewContractError(contracts.ErrCodeUnsupportedMode, "agent", false, "copilot adapter supports headless -p mode only", contracts.CorrelationIDs{WorkerID: ctx.WorkerID})
	}
	bin := resolvedBinary
	if bin == "" {
		bin = "copilot"
	}
	payload := prompt.ProtocolHeader + "\n\n" + prompt.TaskInstructions
	argv := []string{bin, "--output-format", "json", "--no-auto-update", "--no-color", "--no-ask-user", "--silent"}
	if ctx.HermeticExtensions {
		argv = append(argv, "--disable-builtin-mcps", "--no-custom-instructions")
		if ctx.Tier == contracts.TierT0ReadOnly || ctx.Tier == contracts.TierT1WorkspaceWrite {
			argv = append(argv, "--sandbox")
		}
	}
	if ctx.RequestedModel != "" && ctx.RequestedModel != "default" {
		argv = append(argv, "--model", ctx.RequestedModel)
	}
	if ctx.RequestedEffort != "" && ctx.RequestedEffort != "default" {
		argv = append(argv, "--reasoning-effort", ctx.RequestedEffort)
	}
	if ctx.ExplicitResumeSessionID != nil && *ctx.ExplicitResumeSessionID != "" {
		argv = append(argv, "--session-id", *ctx.ExplicitResumeSessionID)
	}
	argv = append(argv, "-p", payload)
	return contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          argv,
		StdinPayload:  nil,
		EnvOverrides: map[string]string{
			"HOME":               ctx.WorkerHomeDir,
			"COPILOT_HOME":       ctx.WorkerHomeDir,
			"COPILOT_CACHE_HOME": ctx.WorkerCacheDir,
			"XDG_CONFIG_HOME":    ctx.WorkerHomeDir,
			"XDG_STATE_HOME":     ctx.WorkerHomeDir,
		},
		EnvAllowlistPassthru: []string{"PATH", "LANG", "TERM"},
		RequiredRWPaths:      []string{ctx.WorkerHomeDir, ctx.WorkerTmpDir, ctx.WorkerCacheDir},
		ExpectedOutputParser: "copilot_jsonl_v1",
	}, nil
}

func (c *CopilotAdapter) ParseOutcome(_ int, stdout, stderr []byte) contracts.ParsedAgentOutcome {
	return parseGenericJSONL(stdout, stderr, "copilot")
}

// ---------- OpenCodeAdapter (opencode) ----------

type OpenCodeAdapter struct{}

func NewOpenCodeAdapter() *OpenCodeAdapter { return &OpenCodeAdapter{} }

func (o *OpenCodeAdapter) Capabilities() contracts.AgentAdapterCapabilities {
	return contracts.AgentAdapterCapabilities{
		SchemaVersion:          contracts.SchemaAgentCapabilities,
		AgentID:                "opencode",
		AdapterVersion:         "0.5.0",
		MinCLIVersion:          "2.4.0",
		MaxTestedCLIVersion:    "2.4.5",
		SupportedModes:         []contracts.ExecutionMode{contracts.ModeHeadless, contracts.ModeInteractive},
		StructuredOutputFormat: "jsonl",
		NativeSandboxClaims: map[string]bool{
			"covers_builtin_edits": false,
			"covers_network":       false,
			"covers_host_reads":    false,
			"fails_open_risk":      true, // TH-05: bash bypass without C6 containment
		},
		HermeticIsolationStrategy: contracts.HermeticInfo{
			StateDirEnvVar:        "XDG_CONFIG_HOME",
			DisableRepoHooksFlags: []string{"--standalone"},
		},
		SupportsExplicitSessionResume: true,
		SupportsEffortControl:         "unsupported",
		ModelObservability:            "override_only",
		ExitZeroSoftDenialRisk:        true,
	}
}

func (o *OpenCodeAdapter) BuildInvocation(ctx contracts.ImmutableExecutionContext, prompt contracts.WorkerPromptPayload, resolvedBinary string) (contracts.AgentInvocationSpec, error) {
	if ctx.ExecutionMode != contracts.ModeHeadless {
		return contracts.AgentInvocationSpec{}, contracts.NewContractError(contracts.ErrCodeUnsupportedMode, "agent", false, "opencode adapter supports headless run mode only", contracts.CorrelationIDs{WorkerID: ctx.WorkerID})
	}
	bin := resolvedBinary
	if bin == "" {
		bin = "opencode"
	}
	payload := prompt.ProtocolHeader + "\n\n" + prompt.TaskInstructions
	argv := []string{bin}
	if ctx.HermeticExtensions {
		argv = append(argv, "--standalone")
	}
	argv = append(argv, "run", "--format", "json")
	if ctx.RequestedModel != "" && ctx.RequestedModel != "default" {
		argv = append(argv, "-m", ctx.RequestedModel)
	}
	if ctx.ExplicitResumeSessionID != nil && *ctx.ExplicitResumeSessionID != "" {
		argv = append(argv, "--session", *ctx.ExplicitResumeSessionID)
	}
	argv = append(argv, payload)
	return contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          argv,
		StdinPayload:  nil,
		EnvOverrides: map[string]string{
			"HOME":            ctx.WorkerHomeDir,
			"XDG_CONFIG_HOME": ctx.WorkerHomeDir,
			"XDG_DATA_HOME":   ctx.WorkerHomeDir,
			"XDG_STATE_HOME":  ctx.WorkerHomeDir,
		},
		EnvAllowlistPassthru: []string{"PATH", "LANG", "TERM"},
		RequiredRWPaths:      []string{ctx.WorkerHomeDir, ctx.WorkerTmpDir, ctx.WorkerCacheDir},
		ExpectedOutputParser: "opencode_jsonl_v1",
	}, nil
}

func (o *OpenCodeAdapter) ParseOutcome(_ int, stdout, stderr []byte) contracts.ParsedAgentOutcome {
	return parseGenericJSONL(stdout, stderr, "opencode")
}

// ---------- Unified Structured JSON/JSONL Outcome Parser ----------

func parseGenericJSONL(stdout, stderr []byte, agentID string) contracts.ParsedAgentOutcome {
	out := contracts.ParsedAgentOutcome{
		SchemaVersion:         contracts.SchemaAgentParsedOutcome,
		ParsedOK:              false,
		ObservedSessionID:     "unknown",
		ObservedResolvedModel: "unknown",
		ObservedEffortSignal:  "unknown",
		DenialsDetected:       []contracts.DenialItem{},
		Usage: contracts.UsageSnapshot{
			InputTokens:  contracts.UnknownInt(),
			OutputTokens: contracts.UnknownInt(),
			CachedTokens: contracts.UnknownInt(),
			USDAmount:    contracts.UnknownFloat(),
			Source:       "unknown",
		},
	}

	raw := strings.TrimSpace(string(stdout))
	combinedLower := strings.ToLower(string(stderr))
	if strings.Contains(combinedLower, "http 429") || strings.Contains(combinedLower, "status 429") || strings.Contains(combinedLower, "too many requests") || strings.Contains(combinedLower, "rate limit") {
		out.RateLimitDetected = true
	}

	if raw == "" {
		return out
	}

	lines := strings.Split(raw, "\n")
	validLines := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			out.ParsedOK = false
			return out
		}
		validLines++

		if s := strVal(obj, "session_id", "thread_id", "conversation_id", "sessionID"); s != "" {
			out.ObservedSessionID = s
		}
		if data, ok := obj["data"].(map[string]any); ok {
			if m := strVal(data, "selectedModel", "model"); m != "" && agentID != "codex" && out.ObservedResolvedModel == "unknown" {
				out.ObservedResolvedModel = m
			}
			if st := strVal(data, "summary"); st != "" && out.RawClaims.SummaryText == "" {
				out.RawClaims.SummaryText = st
			}
		}
		if m := strVal(obj, "resolved_model", "model"); m != "" && agentID != "codex" {
			out.ObservedResolvedModel = m
		} else if agentID == "codex" {
			if m := strVal(obj, "resolved_model"); m != "" {
				out.ObservedResolvedModel = m
			}
		}
		if ef := strVal(obj, "effort", "reasoning_effort", "effective_effort_signal"); ef != "" {
			out.ObservedEffortSignal = ef
		}
		if s := strVal(obj, "type"); s == "turn.failed" || s == "rate_limit" || s == "error" {
			if s == "rate_limit" {
				out.RateLimitDetected = true
			} else {
				out.DenialsDetected = append(out.DenialsDetected, contracts.DenialItem{
					Tool:    "turn",
					Reason:  strVal(obj, "reason", "error", "message"),
					RawCode: s,
				})
			}
		} else if s == "subagent_spawn" || s == "spawn_worker" {
			pidV, _ := numVal(obj, "pid")
			out.SpawnedChildren = append(out.SpawnedChildren, contracts.SpawnedChildAttribution{
				ChildID:       strVal(obj, "child_id", "worker_id"),
				AgentID:       strVal(obj, "agent_id"),
				RoleOrCommand: strVal(obj, "role", "command", "summary"),
				PID:           int(pidV),
				TimestampUTC:  strVal(obj, "timestamp_utc"),
			})
		}
		if spawnedArr, ok := obj["spawned_workers"].([]any); ok {
			for _, item := range spawnedArr {
				if sm, ok := item.(map[string]any); ok {
					pidV, _ := numVal(sm, "pid")
					out.SpawnedChildren = append(out.SpawnedChildren, contracts.SpawnedChildAttribution{
						ChildID:       strVal(sm, "child_id", "worker_id"),
						AgentID:       strVal(sm, "agent_id"),
						RoleOrCommand: strVal(sm, "role", "command"),
						PID:           int(pidV),
						TimestampUTC:  strVal(sm, "timestamp_utc"),
					})
				}
			}
		}
		if isErr, ok := obj["is_error"].(bool); ok && isErr {
			out.DenialsDetected = append(out.DenialsDetected, contracts.DenialItem{
				Tool:    "agent_envelope",
				Reason:  strVal(obj, "result", "error", "message"),
				RawCode: "IS_ERROR",
			})
		}
		extractDenials(obj, "permission_denials", &out.DenialsDetected)
		extractDenials(obj, "denied_actions", &out.DenialsDetected)

		if u, ok := obj["usage"].(map[string]any); ok {
			out.Usage.Source = "reported"
			if v, ok := numVal(u, "input_tokens"); ok {
				out.Usage.InputTokens = contracts.KnownInt(v)
			}
			if v, ok := numVal(u, "output_tokens"); ok {
				out.Usage.OutputTokens = contracts.KnownInt(v)
			}
			if v, ok := numVal(u, "cached_tokens", "cached_input_tokens"); ok {
				out.Usage.CachedTokens = contracts.KnownInt(v)
			}
			if v, ok := floatVal(u, "usd_amount", "total_cost_usd"); ok {
				out.Usage.USDAmount = contracts.KnownFloat(v)
			}
		}
		if part, ok := obj["part"].(map[string]any); ok {
			if s := strVal(part, "sessionID"); s != "" && out.ObservedSessionID == "unknown" {
				out.ObservedSessionID = s
			}
			if tokens, ok := part["tokens"].(map[string]any); ok {
				out.Usage.Source = "reported"
				if v, ok := numVal(tokens, "input"); ok {
					out.Usage.InputTokens = contracts.KnownInt(v)
				}
				if v, ok := numVal(tokens, "output"); ok {
					out.Usage.OutputTokens = contracts.KnownInt(v)
				}
				if cache, ok := tokens["cache"].(map[string]any); ok {
					if v, ok := numVal(cache, "read"); ok {
						out.Usage.CachedTokens = contracts.KnownInt(v)
					}
				}
			}
			if v, ok := floatVal(part, "cost"); ok {
				out.Usage.Source = "reported"
				out.Usage.USDAmount = contracts.KnownFloat(v)
			}
		}
		if claims, ok := obj["claims"].(map[string]any); ok {
			if b, ok := claims["agent_reported_success"].(bool); ok {
				out.RawClaims.AgentReportedSuccess = b
			}
			if st := strVal(claims, "summary_text"); st != "" {
				out.RawClaims.SummaryText = st
			}
			if arr, ok := claims["claimed_files"].([]any); ok {
				for _, item := range arr {
					if fs, ok := item.(string); ok {
						out.RawClaims.ClaimedFiles = append(out.RawClaims.ClaimedFiles, fs)
					}
				}
			}
		}
		if summary := strVal(obj, "summary"); summary != "" && out.RawClaims.SummaryText == "" {
			out.RawClaims.SummaryText = summary
		}
	}

	out.ParsedOK = validLines > 0
	return out
}

func extractDenials(obj map[string]any, key string, dst *[]contracts.DenialItem) {
	arr, ok := obj[key].([]any)
	if !ok {
		return
	}
	for _, entry := range arr {
		m, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		*dst = append(*dst, contracts.DenialItem{
			Tool:    strVal(m, "tool", "tool_name"),
			Reason:  strVal(m, "reason", "message"),
			RawCode: strVal(m, "raw_code", "code"),
		})
	}
}

func strVal(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k].(string); ok && v != "" {
			return v
		}
	}
	return ""
}

func numVal(m map[string]any, keys ...string) (int64, bool) {
	for _, k := range keys {
		if f, ok := m[k].(float64); ok {
			return int64(f), true
		}
	}
	return 0, false
}

func floatVal(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		if f, ok := m[k].(float64); ok {
			return f, true
		}
	}
	return 0, false
}

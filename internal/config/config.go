// Package config loads, validates, and enforces safe-by-default DeleGATE host configurations.
// Untrusted repository configs may only narrow permissions or budgets, never widen them.
package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"delegate/internal/contracts"
)

// Config defines authoritative host-side DeleGATE configuration.
type Config struct {
	SchemaVersion  string                   `json:"schema_version"`
	DefaultTier    contracts.PermissionTier `json:"default_tier"`
	MaxAllowedTier contracts.PermissionTier `json:"max_allowed_tier"`
	Runtime        RuntimeConfig            `json:"runtime"`
	Isolation      IsolationConfig          `json:"isolation"`
	Worker         WorkerConfig             `json:"worker"`
	Timeouts       contracts.TimeoutPolicy  `json:"timeouts"`
	Quota          QuotaConfig              `json:"quota"`
	Paths          PathsConfig              `json:"paths"`
	Retention      RetentionConfig          `json:"retention"`
	EnvAllowlist   []string                 `json:"env_allowlist"`
	AgentBinaries  map[string]string        `json:"agent_binaries,omitempty"`
	Selector       SelectorConfig           `json:"selector"`
}

// SelectorConfig governs selection baselines and default-off optional decision models (ADR-006 / Phase 6).
type SelectorConfig struct {
	Mode                  string `json:"mode"`                    // "manual" | "rule_based_v1" (default) | "opt_in_challenger"
	EnableModelSelector   bool   `json:"enable_model_selector"`   // MUST default to false
	ChallengerID          string `json:"challenger_id,omitempty"` // explicit ID when opt-in enabled
	AllowExternalSelector bool   `json:"allow_external_selector"` // MUST default to false
	ChallengerTimeoutMS   int    `json:"challenger_timeout_ms"`
	ColdStartPolicy       string `json:"cold_start_policy"` // "configured_order_low_effort_first" | "ask_user"
}

type RuntimeConfig struct {
	DefaultID   contracts.RuntimeID `json:"default_id"`
	HerdrBinary string              `json:"herdr_binary,omitempty"`
	MaxSyncSec  int                 `json:"max_sync_sec"`
}

type IsolationConfig struct {
	Provider            contracts.SandboxProviderID `json:"provider"`
	FailClosed          *bool                       `json:"fail_closed"`
	ContainerImage      string                      `json:"container_image"`
	CPULimit            string                      `json:"cpu_limit"`
	MemoryLimit         string                      `json:"memory_limit"`
	PIDsLimit           int                         `json:"pids_limit"`
	AllowedNetworkModes []contracts.NetworkMode     `json:"allowed_network_modes"`
}

type WorkerConfig struct {
	HermeticExtensions *bool    `json:"hermetic_extensions"`
	SpawningAllowed    *bool    `json:"spawning_allowed"`
	MaxConcurrent      int      `json:"max_concurrent"`
	ExcludedSecrets    []string `json:"excluded_secrets"`
	MaxOutputBytes     int      `json:"max_output_bytes"`
}

type QuotaConfig struct {
	OAuthMaxConcurrent  int `json:"oauth_max_concurrent"`
	APIKeyMaxConcurrent int `json:"api_key_max_concurrent"`
	CooldownSeconds     int `json:"cooldown_seconds"`
}

type PathsConfig struct {
	DataDir  string `json:"data_dir"`
	StateDir string `json:"state_dir"`
}

type RetentionConfig struct {
	RawTranscriptsDays   int `json:"raw_transcripts_days"`
	PartialWorktreesDays int `json:"partial_worktrees_days"`
}

// RepoNarrowingConfig represents optional read-only repo `.delegate/config.json` overrides.
// Policy-widening fields (e.g., relaxing isolation or tier) are structurally absent/rejected.
type RepoNarrowingConfig struct {
	MaxTier            *contracts.PermissionTier `json:"max_tier,omitempty"`
	MaxWallTimeoutSec  *int                      `json:"max_wall_timeout_sec,omitempty"`
	MaxConcurrent      *int                      `json:"max_concurrent,omitempty"`
	ExtraExcludedGlobs []string                  `json:"extra_excluded_secrets,omitempty"`
}

const SchemaConfig = "delegate.config.v1"

// Default returns the restrictive baseline configuration mandated by Charter §12 & Reliability §7.
func Default() Config {
	failClosed := true
	hermetic := true
	spawning := false

	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			dataHome = filepath.Join(home, ".local", "share")
		} else {
			dataHome = "/tmp"
		}
	}
	stateHome := os.Getenv("XDG_STATE_HOME")
	if stateHome == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			stateHome = filepath.Join(home, ".local", "state")
		} else {
			stateHome = "/tmp"
		}
	}

	return Config{
		SchemaVersion:  SchemaConfig,
		DefaultTier:    contracts.TierT0ReadOnly,
		MaxAllowedTier: contracts.TierT1WorkspaceWrite,
		Runtime: RuntimeConfig{
			DefaultID:   contracts.RuntimeDirectSubprocess,
			HerdrBinary: "hc",
			MaxSyncSec:  600,
		},
		Isolation: IsolationConfig{
			Provider:            contracts.SandboxBwrapOffline,
			FailClosed:          &failClosed,
			ContainerImage:      "redis:7.2-alpine",
			CPULimit:            "1.0",
			MemoryLimit:         "512m",
			PIDsLimit:           64,
			AllowedNetworkModes: []contracts.NetworkMode{contracts.NetworkNone},
		},
		Worker: WorkerConfig{
			HermeticExtensions: &hermetic,
			SpawningAllowed:    &spawning,
			MaxConcurrent:      4,
			ExcludedSecrets:    []string{".env*", "**/.env*", "**/*.pem", "**/*.key"},
			MaxOutputBytes:     2 << 20,
		},
		Timeouts: contracts.TimeoutPolicy{
			IdleTimeoutSec: 180,
			WallTimeoutSec: 900,
			GraceKillSec:   5,
		},
		Quota: QuotaConfig{
			OAuthMaxConcurrent:  2,
			APIKeyMaxConcurrent: 4,
			CooldownSeconds:     30,
		},
		Paths: PathsConfig{
			DataDir:  filepath.Join(dataHome, "delegate"),
			StateDir: filepath.Join(stateHome, "delegate"),
		},
		Retention: RetentionConfig{
			RawTranscriptsDays:   90,
			PartialWorktreesDays: 7,
		},
		EnvAllowlist: []string{"PATH", "LANG", "LC_ALL", "TERM"},
		Selector: SelectorConfig{
			Mode:                  "rule_based_v1",
			EnableModelSelector:   false,
			AllowExternalSelector: false,
			ChallengerTimeoutMS:   250,
			ColdStartPolicy:       "configured_order_low_effort_first",
		},
	}
}

var configAllowedKeys = []string{
	"schema_version", "default_tier", "max_allowed_tier", "runtime",
	"isolation", "worker", "timeouts", "quota", "paths", "retention",
	"env_allowlist", "agent_binaries", "selector",
}

// LoadFile reads a JSON config file strictly and merges missing safe defaults prior to fail-closed validation.
func LoadFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, fmt.Sprintf("read config %q: %v", path, err), contracts.CorrelationIDs{})
	}
	parsed, err := contracts.DecodeStrictJSON[Config](bytes.NewReader(data), configAllowedKeys, "agent_binaries")
	if err != nil {
		return Config{}, contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, err.Error(), contracts.CorrelationIDs{})
	}
	base := Default()
	if parsed.SchemaVersion != "" {
		base.SchemaVersion = parsed.SchemaVersion
	}
	if parsed.DefaultTier != "" {
		base.DefaultTier = parsed.DefaultTier
	}
	if parsed.MaxAllowedTier != "" {
		base.MaxAllowedTier = parsed.MaxAllowedTier
	}
	if parsed.Runtime.DefaultID != "" {
		base.Runtime.DefaultID = parsed.Runtime.DefaultID
	}
	if parsed.Runtime.HerdrBinary != "" {
		base.Runtime.HerdrBinary = parsed.Runtime.HerdrBinary
	}
	if parsed.Runtime.MaxSyncSec != 0 {
		base.Runtime.MaxSyncSec = parsed.Runtime.MaxSyncSec
	}
	if parsed.Isolation.Provider != "" {
		base.Isolation.Provider = parsed.Isolation.Provider
	}
	if parsed.Isolation.FailClosed != nil {
		base.Isolation.FailClosed = parsed.Isolation.FailClosed
	}
	if parsed.Isolation.ContainerImage != "" {
		base.Isolation.ContainerImage = parsed.Isolation.ContainerImage
	}
	if parsed.Isolation.CPULimit != "" {
		base.Isolation.CPULimit = parsed.Isolation.CPULimit
	}
	if parsed.Isolation.MemoryLimit != "" {
		base.Isolation.MemoryLimit = parsed.Isolation.MemoryLimit
	}
	if parsed.Isolation.PIDsLimit != 0 {
		base.Isolation.PIDsLimit = parsed.Isolation.PIDsLimit
	}
	if parsed.Isolation.AllowedNetworkModes != nil {
		base.Isolation.AllowedNetworkModes = parsed.Isolation.AllowedNetworkModes
	}
	if parsed.Worker.HermeticExtensions != nil {
		base.Worker.HermeticExtensions = parsed.Worker.HermeticExtensions
	}
	if parsed.Worker.SpawningAllowed != nil {
		base.Worker.SpawningAllowed = parsed.Worker.SpawningAllowed
	}
	if parsed.Worker.MaxConcurrent != 0 {
		base.Worker.MaxConcurrent = parsed.Worker.MaxConcurrent
	}
	for _, pat := range parsed.Worker.ExcludedSecrets {
		if !slices.Contains(base.Worker.ExcludedSecrets, pat) {
			base.Worker.ExcludedSecrets = append(base.Worker.ExcludedSecrets, pat)
		}
	}
	if parsed.Worker.MaxOutputBytes != 0 {
		base.Worker.MaxOutputBytes = parsed.Worker.MaxOutputBytes
	}
	if parsed.Timeouts.IdleTimeoutSec != 0 {
		base.Timeouts.IdleTimeoutSec = parsed.Timeouts.IdleTimeoutSec
	}
	if parsed.Timeouts.WallTimeoutSec != 0 {
		base.Timeouts.WallTimeoutSec = parsed.Timeouts.WallTimeoutSec
	}
	if parsed.Timeouts.GraceKillSec != 0 {
		base.Timeouts.GraceKillSec = parsed.Timeouts.GraceKillSec
	}
	if parsed.Quota.OAuthMaxConcurrent != 0 {
		base.Quota.OAuthMaxConcurrent = parsed.Quota.OAuthMaxConcurrent
	}
	if parsed.Quota.APIKeyMaxConcurrent != 0 {
		base.Quota.APIKeyMaxConcurrent = parsed.Quota.APIKeyMaxConcurrent
	}
	if parsed.Quota.CooldownSeconds != 0 {
		base.Quota.CooldownSeconds = parsed.Quota.CooldownSeconds
	}
	if parsed.Paths.DataDir != "" {
		base.Paths.DataDir = parsed.Paths.DataDir
	}
	if parsed.Paths.StateDir != "" {
		base.Paths.StateDir = parsed.Paths.StateDir
	}
	if parsed.Retention.RawTranscriptsDays != 0 {
		base.Retention.RawTranscriptsDays = parsed.Retention.RawTranscriptsDays
	}
	if parsed.Retention.PartialWorktreesDays != 0 {
		base.Retention.PartialWorktreesDays = parsed.Retention.PartialWorktreesDays
	}
	if parsed.EnvAllowlist != nil {
		base.EnvAllowlist = parsed.EnvAllowlist
	}
	if parsed.AgentBinaries != nil {
		base.AgentBinaries = parsed.AgentBinaries
	}
	if parsed.Selector.Mode != "" {
		base.Selector.Mode = parsed.Selector.Mode
	}
	if parsed.Selector.EnableModelSelector {
		base.Selector.EnableModelSelector = true
	}
	if parsed.Selector.ChallengerID != "" {
		base.Selector.ChallengerID = parsed.Selector.ChallengerID
	}
	if parsed.Selector.AllowExternalSelector {
		base.Selector.AllowExternalSelector = true
	}
	if parsed.Selector.ChallengerTimeoutMS != 0 {
		base.Selector.ChallengerTimeoutMS = parsed.Selector.ChallengerTimeoutMS
	}
	if parsed.Selector.ColdStartPolicy != "" {
		base.Selector.ColdStartPolicy = parsed.Selector.ColdStartPolicy
	}
	if err := base.Validate(); err != nil {
		return Config{}, err
	}
	return base, nil
}

// Validate enforces fail-closed security constraints and bounded resource defaults.
func (c *Config) Validate() error {
	if c.SchemaVersion != SchemaConfig {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, fmt.Sprintf("invalid config schema_version %q", c.SchemaVersion), contracts.CorrelationIDs{})
	}
	if contracts.TierRank(c.DefaultTier) < 0 || contracts.TierRank(c.MaxAllowedTier) < 0 {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "invalid default_tier or max_allowed_tier", contracts.CorrelationIDs{})
	}
	if contracts.TierRank(c.DefaultTier) > contracts.TierRank(c.MaxAllowedTier) {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "default_tier cannot exceed max_allowed_tier", contracts.CorrelationIDs{})
	}
	if c.Runtime.DefaultID != contracts.RuntimeDirectSubprocess && c.Runtime.DefaultID != contracts.RuntimeHerdrCore {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, fmt.Sprintf("unsupported default runtime_id %q", c.Runtime.DefaultID), contracts.CorrelationIDs{})
	}
	if c.Isolation.FailClosed == nil || !*c.Isolation.FailClosed {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "isolation.fail_closed must be true", contracts.CorrelationIDs{})
	}
	switch c.Isolation.Provider {
	case contracts.SandboxBwrapOffline, contracts.SandboxOCIRootless, contracts.SandboxOCINonRoot, contracts.SandboxAuto, contracts.SandboxBwrapSlirp4Netns:
	case contracts.SandboxNoneSupervised:
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "unattended config cannot default isolation.provider to none_supervised", contracts.CorrelationIDs{})
	default:
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, fmt.Sprintf("invalid isolation.provider %q", c.Isolation.Provider), contracts.CorrelationIDs{})
	}
	if len(c.Isolation.AllowedNetworkModes) == 0 {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "allowed_network_modes cannot be empty", contracts.CorrelationIDs{})
	}
	for _, nm := range c.Isolation.AllowedNetworkModes {
		switch nm {
		case contracts.NetworkNone, contracts.NetworkModelAPIProxy, contracts.NetworkAllowlistProxy:
		default:
			return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, fmt.Sprintf("invalid network mode %q", nm), contracts.CorrelationIDs{})
		}
	}
	if c.Worker.HermeticExtensions == nil || !*c.Worker.HermeticExtensions {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "worker.hermetic_extensions must default true", contracts.CorrelationIDs{})
	}
	if c.Worker.SpawningAllowed == nil || *c.Worker.SpawningAllowed {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "worker.spawning_allowed must default false", contracts.CorrelationIDs{})
	}
	if c.Worker.MaxConcurrent < 1 || c.Worker.MaxConcurrent > 32 {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "worker.max_concurrent must be 1..32", contracts.CorrelationIDs{})
	}
	if c.Worker.MaxOutputBytes < 4096 {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "worker.max_output_bytes must be >= 4096", contracts.CorrelationIDs{})
	}
	if c.Timeouts.IdleTimeoutSec <= 0 || c.Timeouts.WallTimeoutSec <= 0 || c.Timeouts.GraceKillSec <= 0 {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "timeouts must all be > 0", contracts.CorrelationIDs{})
	}
	if c.Quota.OAuthMaxConcurrent <= 0 || c.Quota.APIKeyMaxConcurrent <= 0 {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "quota max_concurrent values must be > 0", contracts.CorrelationIDs{})
	}
	if c.Paths.DataDir == "" || c.Paths.StateDir == "" {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "paths.data_dir and paths.state_dir must be non-empty", contracts.CorrelationIDs{})
	}
	if c.Retention.RawTranscriptsDays <= 0 || c.Retention.PartialWorktreesDays <= 0 {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "retention days must be > 0", contracts.CorrelationIDs{})
	}
	// Reject sensitive env keys from ever entering default env_allowlist.
	for _, k := range c.EnvAllowlist {
		if IsForbiddenEnvVar(k) {
			return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, fmt.Sprintf("credential env var %q forbidden in default env_allowlist", k), contracts.CorrelationIDs{})
		}
	}
	switch c.Selector.Mode {
	case "", "manual", "rule_based_v1", "opt_in_challenger":
	default:
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, fmt.Sprintf("invalid selector.mode %q", c.Selector.Mode), contracts.CorrelationIDs{})
	}
	if c.Selector.Mode == "opt_in_challenger" && !c.Selector.EnableModelSelector {
		return contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "config", false, "selector.mode=opt_in_challenger requires selector.enable_model_selector=true", contracts.CorrelationIDs{})
	}
	if c.Selector.ChallengerTimeoutMS < 0 {
		return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "selector.challenger_timeout_ms cannot be negative", contracts.CorrelationIDs{})
	}
	return nil
}

// MergeRepoNarrowing applies an optional repo `.delegate/config.json`, refusing any widening attempt.
func (c *Config) MergeRepoNarrowing(data []byte) error {
	allowed := []string{"max_tier", "max_wall_timeout_sec", "max_concurrent", "extra_excluded_secrets"}
	repoCfg, err := contracts.DecodeStrictJSON[RepoNarrowingConfig](bytes.NewReader(data), allowed)
	if err != nil {
		return contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "config", false, fmt.Sprintf("repo .delegate/config.json rejected: %v", err), contracts.CorrelationIDs{})
	}
	if repoCfg.MaxTier != nil {
		if contracts.TierRank(*repoCfg.MaxTier) < 0 {
			return contracts.NewContractError(contracts.ErrCodeConfigInvalid, "config", false, "invalid repo max_tier", contracts.CorrelationIDs{})
		}
		if contracts.TierRank(*repoCfg.MaxTier) > contracts.TierRank(c.MaxAllowedTier) {
			return contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "config", false, "repo config cannot widen max_allowed_tier", contracts.CorrelationIDs{})
		}
		c.MaxAllowedTier = *repoCfg.MaxTier
		if contracts.TierRank(c.DefaultTier) > contracts.TierRank(c.MaxAllowedTier) {
			c.DefaultTier = c.MaxAllowedTier
		}
	}
	if repoCfg.MaxWallTimeoutSec != nil {
		if *repoCfg.MaxWallTimeoutSec <= 0 || *repoCfg.MaxWallTimeoutSec > c.Timeouts.WallTimeoutSec {
			return contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "config", false, "repo config cannot widen wall_timeout_sec", contracts.CorrelationIDs{})
		}
		c.Timeouts.WallTimeoutSec = *repoCfg.MaxWallTimeoutSec
	}
	if repoCfg.MaxConcurrent != nil {
		if *repoCfg.MaxConcurrent <= 0 || *repoCfg.MaxConcurrent > c.Worker.MaxConcurrent {
			return contracts.NewContractError(contracts.ErrCodePolicyWideningDenied, "config", false, "repo config cannot widen worker.max_concurrent", contracts.CorrelationIDs{})
		}
		c.Worker.MaxConcurrent = *repoCfg.MaxConcurrent
	}
	for _, pat := range repoCfg.ExtraExcludedGlobs {
		if !slices.Contains(c.Worker.ExcludedSecrets, pat) {
			c.Worker.ExcludedSecrets = append(c.Worker.ExcludedSecrets, pat)
		}
	}
	return c.Validate()
}

// IsForbiddenEnvVar reports whether an env variable name may carry ambient host credentials
// or hijack shell/dynamic-linker/git execution inside an isolated worker.
func IsForbiddenEnvVar(name string) bool {
	up := strings.ToUpper(strings.TrimSpace(name))
	denied := []string{
		"ANTHROPIC_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN", "OPENAI_API_KEY",
		"GEMINI_API_KEY", "GOOGLE_API_KEY", "GITHUB_TOKEN", "GH_TOKEN",
		"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN",
		"SSH_AUTH_SOCK", "DOCKER_HOST", "KUBECONFIG", "NETRC",
		"LD_PRELOAD", "LD_LIBRARY_PATH", "DYLD_INSERT_LIBRARIES",
		"BASH_ENV", "ENV", "GIT_SSH_COMMAND", "GIT_ASKPASS", "SSH_ASKPASS",
		"PYTHONPATH", "NODE_OPTIONS", "SSL_CERT_FILE", "REQUESTS_CA_BUNDLE",
		"X_API_KEY", "COOKIE", "AUTH_HEADER",
	}
	if slices.Contains(denied, up) {
		return true
	}
	for _, suffix := range []string{"_API_KEY", "_SECRET", "_TOKEN", "_PASSWORD", "_PASS", "_CREDENTIAL", "_CREDENTIALS", "_PRIVATE_KEY"} {
		if strings.HasSuffix(up, suffix) {
			return true
		}
	}
	return false
}

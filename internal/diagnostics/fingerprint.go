package diagnostics

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"delegate/internal/agent"
	"delegate/internal/config"
	"delegate/internal/contracts"
	"delegate/internal/isolation"
	"delegate/internal/policy"
	"delegate/internal/redact"
)

var (
	secretHeaderOrHashRe = regexp.MustCompile(`(?i)(\$2[aby]\$[0-9]{2}\$|\$argon2|\$pbkdf2|sha256_pw:|password=|passwd=|secret=|token=|api_key=)`)
)

// TargetSpec defines non-secret configuration parameters used to construct a canonical fingerprint.
type TargetSpec struct {
	AgentID              string
	AgentBinaryOverride  string
	AgentVersionOverride string
	BinaryDigestOverride string
	RequestedModel       string
	ResolvedModel        string
	RequestedEffort      string
	EffectiveEffort      string
	ExecutionMode        contracts.ExecutionMode
	SandboxProvider      contracts.SandboxProviderID
	RuntimeID            contracts.RuntimeID
	RuntimeVersion       string
	ExtensionMetadata    []contracts.ExtensionIdentity
	WorkspaceStrategy    string
	AuthClass            contracts.AuthClass
	ProviderAccountClass string
	OSKernelOverride     string
	CLIOptionsExtra      []string
}

// BuildFingerprintDimensions constructs a canonical 14-field ConfigurationFingerprint v1 plus
// extended safe configuration metadata, performing offline binary discovery only when paths exist
// and strictly failing closed if any secret material appears in any dimension.
func BuildFingerprintDimensions(ctx context.Context, spec TargetSpec, cfg config.Config, scrubber *redact.Scrubber) (contracts.FingerprintDimensions, error) {
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	agentID := spec.AgentID
	if agentID == "" {
		agentID = "mock"
	}
	mode := spec.ExecutionMode
	if mode == "" {
		mode = contracts.ModeHeadless
	}
	rtID := spec.RuntimeID
	if rtID == "" {
		rtID = cfg.Runtime.DefaultID
	}
	sbID := spec.SandboxProvider
	if sbID == "" {
		sbID = cfg.Isolation.Provider
	}
	wsStrat := spec.WorkspaceStrategy
	if wsStrat == "" {
		wsStrat = "git_worktree_rw"
		if cfg.DefaultTier == contracts.TierT0ReadOnly {
			wsStrat = "git_worktree_ro"
		}
	}
	authClass := spec.AuthClass
	if authClass == "" {
		authClass = contracts.AuthLocal
	}
	acctClass := spec.ProviderAccountClass
	if acctClass == "" {
		acctClass = "local_none"
	}
	reqModel := spec.RequestedModel
	if reqModel == "" {
		reqModel = "default"
	}
	resModel := spec.ResolvedModel
	if resModel == "" {
		resModel = "unknown"
	}
	reqEffort := spec.RequestedEffort
	if reqEffort == "" {
		reqEffort = "default"
	}
	effEffort := spec.EffectiveEffort
	if effEffort == "" {
		effEffort = "unknown"
	}

	// Resolve effective OCI posture honestly if Docker-based provider selected.
	dockerPosture := ""
	if sbID == contracts.SandboxOCINonRoot || sbID == contracts.SandboxOCIRootless || sbID == contracts.SandboxAuto {
		if prov, perr := isolation.NewProvider(sbID); perr == nil {
			sbID = prov.ProviderID()
			if dp, ok := prov.(*isolation.DockerProvider); ok {
				if pInfo, err := dp.InspectDaemonPosture(ctx); err == nil {
					if sbID == contracts.SandboxAuto {
						sbID = pInfo.EffectiveProvider
					}
					dockerPosture = fmt.Sprintf("docker_daemon_rootless=%t", pInfo.DaemonRootless)
				}
			}
		}
	}

	// Discover executable version and digest safely using isolated temp HOME.
	binPath := spec.AgentBinaryOverride
	if binPath == "" {
		if cfgPath, ok := cfg.AgentBinaries[agentID]; ok && cfgPath != "" {
			binPath = cfgPath
		}
	}
	agentVer := spec.AgentVersionOverride
	binDigest := spec.BinaryDigestOverride
	if agentVer == "" || binDigest == "" {
		resolvedVer, resolvedDigest := inspectBinarySafely(ctx, agentID, binPath)
		if agentVer == "" {
			agentVer = resolvedVer
		}
		if binDigest == "" {
			binDigest = resolvedDigest
		}
	}

	// Build safe OS & security prerequisites summary.
	osKernel := spec.OSKernelOverride
	if osKernel == "" {
		osKernel = normalizedOSKernel()
	}
	secPrereqs := probeOSSecurityPrereqs(ctx, dockerPosture)

	// Build runtime version safely.
	rtVer := spec.RuntimeVersion
	if rtVer == "" {
		rtVer = inspectRuntimeVersion(ctx, rtID, cfg.Runtime.HerdrBinary)
	}

	// Extension inventory hash (hermetic => "empty").
	extMeta := append([]contracts.ExtensionIdentity(nil), spec.ExtensionMetadata...)
	slices.SortFunc(extMeta, func(a, b contracts.ExtensionIdentity) int {
		if c := strings.Compare(a.Kind, b.Kind); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	extHash := "empty"
	if len(extMeta) > 0 {
		rawExt, _ := json.Marshal(extMeta)
		sum := sha256.Sum256(rawExt)
		extHash = "sha256:" + hex.EncodeToString(sum[:])
	}

	// CLI options hash over non-secret mode/hermetic/extra options (model/effort kept orthogonal in Core fields).
	cliOpts := buildCanonicalCLIOptions(agentID, mode, cfg.Worker.HermeticExtensions != nil && *cfg.Worker.HermeticExtensions, spec.CLIOptionsExtra)
	cliOptSum := sha256.Sum256([]byte(cliOpts))
	cliOptDigest := "sha256:" + hex.EncodeToString(cliOptSum[:])

	// Isolation profile hash + image ID.
	containerImg := "none"
	if sbID == contracts.SandboxOCINonRoot || sbID == contracts.SandboxOCIRootless {
		containerImg = cfg.Isolation.ContainerImage
		if containerImg == "" {
			containerImg = "redis:7.2-alpine"
		}
	}
	isoProfPayload, _ := json.Marshal(map[string]any{
		"provider":              sbID,
		"fail_closed":           cfg.Isolation.FailClosed != nil && *cfg.Isolation.FailClosed,
		"container_image":       containerImg,
		"cpu_limit":             cfg.Isolation.CPULimit,
		"memory_limit":          cfg.Isolation.MemoryLimit,
		"pids_limit":            cfg.Isolation.PIDsLimit,
		"allowed_network_modes": cfg.Isolation.AllowedNetworkModes,
	})
	isoSum := sha256.Sum256(isoProfPayload)
	isoProfHash := "sha256:" + hex.EncodeToString(isoSum[:])

	dims := contracts.FingerprintDimensions{
		SchemaVersion: contracts.SchemaFingerprintDimensions,
		Core: contracts.ConfigurationFingerprint{
			AgentID:               agentID,
			AgentVersion:          agentVer,
			BinaryDigest:          binDigest,
			RequestedModel:        reqModel,
			ResolvedModel:         resModel,
			RequestedEffort:       reqEffort,
			EffectiveEffortSignal: effEffort,
			ExecutionMode:         mode,
			PermissionProfileHash: policy.PolicyDigest(cfg),
			SandboxProvider:       sbID,
			RuntimeID:             rtID,
			OSKernel:              osKernel,
			ExtensionSetHash:      extHash,
			AuthClass:             authClass,
		},
		CLIOptionsDigest:     cliOptDigest,
		RuntimeVersion:       rtVer,
		IsolationProfileHash: isoProfHash,
		ContainerImageID:     containerImg,
		OSSecurityPrereqs:    secPrereqs,
		ExtensionMetadata:    extMeta,
		WorkspaceStrategy:    wsStrat,
		ProviderAccountClass: acctClass,
	}

	if _, err := ComputeExtendedFingerprint(&dims, scrubber); err != nil {
		return contracts.FingerprintDimensions{}, err
	}
	return dims, nil
}

// ComputeExtendedFingerprint validates zero secret material across all dimensions and deterministically
// computes both the Contract 08 14-field fingerprint_id and the extended_fingerprint_id.
func ComputeExtendedFingerprint(dims *contracts.FingerprintDimensions, scrubber *redact.Scrubber) (string, error) {
	if dims == nil {
		return "", contracts.NewContractError(contracts.ErrCodeInvalidInput, "fingerprint", false, "FingerprintDimensions is nil", contracts.CorrelationIDs{})
	}
	if scrubber == nil {
		scrubber = redact.NewScrubber()
	}
	if err := AssertNoSecretsInFingerprint(*dims, scrubber); err != nil {
		return "", err
	}
	dims.SchemaVersion = contracts.SchemaFingerprintDimensions
	coreID := dims.Core.ComputeID()
	if dims.CLIOptionsDigest == "" {
		dims.CLIOptionsDigest = "unknown"
	}
	if dims.RuntimeVersion == "" {
		dims.RuntimeVersion = "unknown"
	}
	if dims.IsolationProfileHash == "" {
		dims.IsolationProfileHash = "unknown"
	}
	if dims.ContainerImageID == "" {
		dims.ContainerImageID = "none"
	}
	if dims.OSSecurityPrereqs == "" {
		dims.OSSecurityPrereqs = "unknown"
	}
	if dims.WorkspaceStrategy == "" {
		dims.WorkspaceStrategy = "unknown"
	}
	if dims.ProviderAccountClass == "" {
		dims.ProviderAccountClass = "unknown"
	}

	extBytes, err := json.Marshal(dims.ExtensionMetadata)
	if err != nil {
		return "", err
	}
	// Canonical sorted JSON string over core fingerprint + extended safe metadata only.
	type kv struct{ K, V string }
	fields := []kv{
		{"cli_options_digest", dims.CLIOptionsDigest},
		{"container_image_id", dims.ContainerImageID},
		{"core_fingerprint_id", coreID},
		{"extension_metadata", string(extBytes)},
		{"isolation_profile_hash", dims.IsolationProfileHash},
		{"os_security_prereqs", dims.OSSecurityPrereqs},
		{"provider_account_class", dims.ProviderAccountClass},
		{"runtime_version", dims.RuntimeVersion},
		{"workspace_strategy", dims.WorkspaceStrategy},
	}
	slices.SortFunc(fields, func(a, b kv) int { return strings.Compare(a.K, b.K) })
	var b strings.Builder
	b.WriteByte('{')
	for i, item := range fields {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(item.K)
		vb, _ := json.Marshal(item.V)
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	sum := sha256.Sum256([]byte(b.String()))
	dims.ExtendedFingerprintID = "sha256:" + hex.EncodeToString(sum[:])
	return dims.ExtendedFingerprintID, nil
}

// AssertNoSecretsInFingerprint enforces strict non-disclosure: fails closed if any credential,
// token, password-derived hash, or secret-bearing key appears in any fingerprint dimension.
func AssertNoSecretsInFingerprint(dims contracts.FingerprintDimensions, scrubber *redact.Scrubber) error {
	checkField := func(name, val string) error {
		if val == "" {
			return nil
		}
		if config.IsForbiddenEnvVar(name) || config.IsForbiddenEnvVar(val) {
			return contracts.NewContractError(contracts.ErrCodeSecretPolicyViolation, "fingerprint", false, fmt.Sprintf("forbidden credential identifier detected in fingerprint field %q", name), contracts.CorrelationIDs{})
		}
		if scrubber != nil && scrubber.ContainsSecret(val) {
			return contracts.NewContractError(contracts.ErrCodeSecretPolicyViolation, "fingerprint", false, fmt.Sprintf("secret material rejected in fingerprint field %q", name), contracts.CorrelationIDs{})
		}
		if secretHeaderOrHashRe.MatchString(val) {
			return contracts.NewContractError(contracts.ErrCodeSecretPolicyViolation, "fingerprint", false, fmt.Sprintf("credential/password-derived marker rejected in fingerprint field %q", name), contracts.CorrelationIDs{})
		}
		return nil
	}

	checks := []struct{ k, v string }{
		{"agent_id", dims.Core.AgentID},
		{"agent_version", dims.Core.AgentVersion},
		{"binary_digest", dims.Core.BinaryDigest},
		{"requested_model", dims.Core.RequestedModel},
		{"resolved_model", dims.Core.ResolvedModel},
		{"requested_effort", dims.Core.RequestedEffort},
		{"effective_effort_signal", dims.Core.EffectiveEffortSignal},
		{"execution_mode", string(dims.Core.ExecutionMode)},
		{"permission_profile_hash", dims.Core.PermissionProfileHash},
		{"sandbox_provider", string(dims.Core.SandboxProvider)},
		{"runtime_id", string(dims.Core.RuntimeID)},
		{"os_kernel", dims.Core.OSKernel},
		{"extension_set_hash", dims.Core.ExtensionSetHash},
		{"auth_class", string(dims.Core.AuthClass)},
		{"cli_options_digest", dims.CLIOptionsDigest},
		{"runtime_version", dims.RuntimeVersion},
		{"isolation_profile_hash", dims.IsolationProfileHash},
		{"container_image_id", dims.ContainerImageID},
		{"os_security_prereqs", dims.OSSecurityPrereqs},
		{"workspace_strategy", dims.WorkspaceStrategy},
		{"provider_account_class", dims.ProviderAccountClass},
	}
	for _, c := range checks {
		if err := checkField(c.k, c.v); err != nil {
			return err
		}
	}
	for _, ext := range dims.ExtensionMetadata {
		if err := checkField("extension.id", ext.ID); err != nil {
			return err
		}
		if err := checkField("extension.version", ext.Version); err != nil {
			return err
		}
		if err := checkField("extension.digest", ext.Digest); err != nil {
			return err
		}
	}
	return nil
}

func buildCanonicalCLIOptions(agentID string, mode contracts.ExecutionMode, hermetic bool, extra []string) string {
	opts := []string{
		"agent=" + agentID,
		"mode=" + string(mode),
		fmt.Sprintf("hermetic=%t", hermetic),
	}
	opts = append(opts, extra...)
	slices.Sort(opts)
	return strings.Join(opts, "|")
}

func inspectBinarySafely(ctx context.Context, agentID, overridePath string) (string, string) {
	d := agent.DiscoverSingle(ctx, agentID, overridePath)
	return d.Version, d.BinaryDigest
}

func normalizedOSKernel() string {
	osTag := runtime.GOOS
	arch := runtime.GOARCH
	rel := "unknown"
	if b, err := os.ReadFile("/proc/sys/kernel/osrelease"); err == nil {
		rel = strings.TrimSpace(string(b))
		if strings.Contains(strings.ToLower(rel), "wsl2") || strings.Contains(strings.ToLower(rel), "microsoft") {
			osTag = "linux-wsl2"
		}
		if idx := strings.IndexByte(rel, '-'); idx > 0 {
			rel = rel[:idx]
		}
	}
	return osTag + "/" + arch + "/" + rel
}

func probeOSSecurityPrereqs(ctx context.Context, dockerPosture string) string {
	var parts []string
	tCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := isolation.NewBubblewrapProvider().Available(tCtx); err == nil {
		parts = append(parts, "bwrap_userns=ok")
	} else {
		parts = append(parts, "bwrap_userns=blocked")
	}
	if _, err := exec.LookPath("slirp4netns"); err == nil {
		parts = append(parts, "slirp4netns=present")
	} else {
		parts = append(parts, "slirp4netns=absent")
	}
	if dockerPosture != "" {
		parts = append(parts, dockerPosture)
	}
	if _, err := os.Stat("/sys/fs/cgroup/cgroup.controllers"); err == nil {
		parts = append(parts, "cgroup=v2")
	}
	return strings.Join(parts, ",")
}

func inspectRuntimeVersion(ctx context.Context, rtID contracts.RuntimeID, herdrBin string) string {
	switch rtID {
	case contracts.RuntimeDirectSubprocess:
		return runtime.Version() + "-stdlib"
	case contracts.RuntimeHerdrCore:
		if herdrBin == "" {
			herdrBin = "hc"
		}
		p, err := exec.LookPath(herdrBin)
		if err != nil {
			return "unknown"
		}
		tCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		cmd := exec.CommandContext(tCtx, p, "--version")
		cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin"}
		if out, err := cmd.CombinedOutput(); err == nil {
			return strings.TrimSpace(strings.Split(string(out), "\n")[0])
		}
		return "unknown"
	default:
		return "unknown"
	}
}

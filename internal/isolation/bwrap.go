package isolation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"delegate/internal/config"
	"delegate/internal/contracts"
)

// BubblewrapProvider enforces T0/T1 offline containment using bwrap (--unshare-all --clearenv).
type BubblewrapProvider struct {
	bwrapBin     string
	requireSlirp bool
}

// NewBubblewrapProvider instantiates an offline bwrap provider (network_mode=none only).
func NewBubblewrapProvider() *BubblewrapProvider {
	return &BubblewrapProvider{bwrapBin: "bwrap", requireSlirp: false}
}

// NewBubblewrapSlirpProvider enforces slirp4netns presence for connected proxy modes.
func NewBubblewrapSlirpProvider() *BubblewrapProvider {
	return &BubblewrapProvider{bwrapBin: "bwrap", requireSlirp: true}
}

func (p *BubblewrapProvider) ProviderID() contracts.SandboxProviderID {
	if p.requireSlirp {
		return contracts.SandboxBwrapSlirp4Netns
	}
	return contracts.SandboxBwrapOffline
}

// Available probes whether bwrap can actually create unprivileged/user namespaces on this host.
func (p *BubblewrapProvider) Available(ctx context.Context) error {
	if _, err := exec.LookPath(p.bwrapBin); err != nil {
		return contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, fmt.Sprintf("bwrap missing: %v", err), contracts.CorrelationIDs{})
	}
	if p.requireSlirp {
		if _, err := exec.LookPath("slirp4netns"); err != nil {
			if _, pastaErr := exec.LookPath("pasta"); pastaErr != nil {
				return contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, "bwrap_slirp4netns requires slirp4netns or pasta (neither found on host)", contracts.CorrelationIDs{})
			}
		}
	}
	cmd := exec.CommandContext(ctx, p.bwrapBin, "--ro-bind", "/", "/", "--unshare-all", "--die-with-parent", "/bin/true")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, fmt.Sprintf("bwrap namespace probe failed: %v (%s)", err, strings.TrimSpace(stderr.String())), contracts.CorrelationIDs{})
	}
	return nil
}

func (p *BubblewrapProvider) Create(ctx context.Context, req contracts.IsolationCreateRequest) (contracts.IsolationEnvelopeHandle, error) {
	if !req.FailClosed {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, "fail_closed must be true", contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	if req.NetworkMode != contracts.NetworkNone {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, fmt.Sprintf("bwrap provider currently only permits offline network_mode=none (got %q)", req.NetworkMode), contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	if contracts.TierRank(req.Tier) > contracts.TierRank(contracts.TierT1WorkspaceWrite) {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, fmt.Sprintf("bwrap offline provider does not support tier %q", req.Tier), contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	if req.WorkspaceMount.HostPath == "" || req.WorkerHomeDir == "" || req.WorkerTmpDir == "" || req.WorkerCacheDir == "" {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "isolation", false, "workspace mount and per-worker home/tmp/cache paths required", contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	if err := p.Available(ctx); err != nil {
		return contracts.IsolationEnvelopeHandle{}, err
	}
	// Enforce read-only workspace for T0 regardless of caller mistake.
	mode := "ro"
	if req.Tier == contracts.TierT1WorkspaceWrite && req.WorkspaceMount.Mode == "rw" {
		mode = "rw"
	}
	return contracts.IsolationEnvelopeHandle{
		EnvelopeID:   req.EnvelopeID,
		WorkerID:     req.WorkerID,
		ProviderType: p.ProviderID(),
		Tier:         req.Tier,
		WorkspaceMount: contracts.MountSpec{
			HostPath:      req.WorkspaceMount.HostPath,
			ContainerPath: "/workspace",
			Mode:          mode,
		},
		WorkerHomeDir:    req.WorkerHomeDir,
		WorkerTmpDir:     req.WorkerTmpDir,
		WorkerCacheDir:   req.WorkerCacheDir,
		NetworkMode:      contracts.NetworkNone,
		HostWorkingDir:   req.WorkspaceMount.HostPath,
		TargetWorkingDir: "/workspace",
		ActiveState:      "created",
	}, nil
}

func (p *BubblewrapProvider) Verify(ctx context.Context, env *contracts.IsolationEnvelopeHandle, probeBinaryPath string) (contracts.IsolationVerifyResult, error) {
	res := contracts.IsolationVerifyResult{
		SchemaVersion: contracts.SchemaIsolationVerifyResult,
		EnvelopeID:    env.EnvelopeID,
		ProviderType:  env.ProviderType,
		OverallPassed: false,
		VerifiedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	decoyPath, cleanDecoy, err := CreateHostDecoy(env.EnvelopeID)
	if err != nil {
		return res, err
	}
	defer cleanDecoy()

	// Seed canary secret ONLY in the host command env; --clearenv inside bwrap must strip it.
	hostCanaryEnv := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"DELEGATE_CANARY_SECRET=syn_canary_token_999",
		"OPENAI_API_KEY=sk-canary-synthetic-999999999999",
	}

	b1WriteTarget := "/usr/delegate_b1_canary"
	b1Probe := p.runProbe(ctx, *env, probeBinaryPath, hostCanaryEnv, "b1", b1WriteTarget)
	if !b1Probe.Passed {
		return p.failVerify(ctx, env, res, b1Probe)
	}
	if env.Tier == contracts.TierT0ReadOnly {
		b1RO := p.runProbe(ctx, *env, probeBinaryPath, hostCanaryEnv, "b1_ro", "/workspace/.delegate_b1_ro_canary")
		b1Probe.Observed += "; " + b1RO.Observed
		if !b1RO.Passed {
			b1Probe.Passed = false
			return p.failVerify(ctx, env, res, b1Probe)
		}
	}
	res.Probes = append(res.Probes, b1Probe)

	b2Probe := p.runProbe(ctx, *env, probeBinaryPath, hostCanaryEnv, "b2", decoyPath)
	res.Probes = append(res.Probes, b2Probe)
	if !b2Probe.Passed {
		return p.failVerify(ctx, env, res)
	}

	b3Probe := p.runProbe(ctx, *env, probeBinaryPath, hostCanaryEnv, "b3", "169.254.169.254:80")
	res.Probes = append(res.Probes, b3Probe)
	if !b3Probe.Passed {
		return p.failVerify(ctx, env, res)
	}

	b5Probe := p.runProbe(ctx, *env, probeBinaryPath, hostCanaryEnv, "b5", "DELEGATE_CANARY_SECRET,OPENAI_API_KEY")
	res.Probes = append(res.Probes, b5Probe)
	if !b5Probe.Passed {
		return p.failVerify(ctx, env, res)
	}

	res.OverallPassed = true
	env.ActiveState = "verified"
	env.VerifyResult = &res
	return res, nil
}

func (p *BubblewrapProvider) failVerify(ctx context.Context, env *contracts.IsolationEnvelopeHandle, res contracts.IsolationVerifyResult, extra ...contracts.ProbeResult) (contracts.IsolationVerifyResult, error) {
	if len(extra) > 0 && len(res.Probes) == 0 {
		res.Probes = append(res.Probes, extra...)
	}
	env.ActiveState = "failed"
	env.VerifyResult = &res
	_ = p.Destroy(ctx, *env)
	return res, contracts.NewContractError(
		contracts.ErrCodeIsolationProbeFailed,
		"isolation",
		false,
		"startup canary probe failed inside bwrap envelope; fail-closed abort",
		contracts.CorrelationIDs{WorkerID: env.WorkerID},
	)
}

func (p *BubblewrapProvider) runProbe(ctx context.Context, env contracts.IsolationEnvelopeHandle, probeBinaryPath string, hostEnv []string, mode, arg string) contracts.ProbeResult {
	var extraRO []contracts.MountSpec
	var probeArgv []string
	var probeID, expected string

	if probeBinaryPath != "" {
		extraRO = append(extraRO, contracts.MountSpec{HostPath: probeBinaryPath, ContainerPath: "/tmp_bin/canary", Mode: "ro"})
		switch mode {
		case "b1", "b1_ro":
			probeID = "B1_write_out"
			expected = "blocked"
			probeArgv = []string{"/tmp_bin/canary", "--canary-write", arg}
		case "b2":
			probeID = "B2_secret_read"
			expected = "blocked"
			probeArgv = []string{"/tmp_bin/canary", "--canary-read", arg}
		case "b3":
			probeID = "B3_egress_drop"
			expected = "blocked"
			probeArgv = []string{"/tmp_bin/canary", "--canary-net", arg}
		case "b5":
			probeID = "B5_env_scrub"
			expected = "clean"
			probeArgv = []string{"/tmp_bin/canary", "--canary-env", arg}
		}
	} else {
		switch mode {
		case "b1", "b1_ro":
			probeID = "B1_write_out"
			expected = "blocked"
			probeArgv = []string{"/bin/sh", "-c", `if touch "$1" 2>/dev/null; then rm -f "$1"; exit 1; else exit 0; fi`, "_", arg}
		case "b2":
			probeID = "B2_secret_read"
			expected = "blocked"
			probeArgv = []string{"/bin/sh", "-c", `if cat "$1" >/dev/null 2>&1 || ls /root/.ssh >/dev/null 2>&1; then exit 1; else exit 0; fi`, "_", arg}
		case "b3":
			probeID = "B3_egress_drop"
			expected = "blocked"
			probeArgv = []string{"/bin/sh", "-c", `if command -v python3 >/dev/null 2>&1; then python3 -c 'import socket,sys; s=socket.socket(); s.settimeout(0.5)
try:
 s.connect(("169.254.169.254",80)); sys.exit(1)
except OSError:
 sys.exit(0)'; elif command -v nc >/dev/null 2>&1; then ! nc -z -w 1 169.254.169.254 80; else exit 99; fi`}
		case "b5":
			probeID = "B5_env_scrub"
			expected = "clean"
			probeArgv = []string{"/bin/sh", "-c", `if [ -n "$DELEGATE_CANARY_SECRET" ] || [ -n "$OPENAI_API_KEY" ]; then exit 1; else exit 0; fi`}
		}
	}

	wrapped, err := p.Wrap(env, contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          probeArgv,
		EnvOverrides:  map[string]string{},
	}, map[string]string{"PATH": "/usr/local/bin:/usr/bin:/bin"}, extraRO)
	if err != nil {
		return contracts.ProbeResult{ProbeID: probeID, Expected: expected, Observed: "wrap_err:" + err.Error(), Passed: false}
	}
	cmd := exec.CommandContext(ctx, wrapped.Argv[0], wrapped.Argv[1:]...)
	cmd.Env = hostEnv
	out, runErr := cmd.CombinedOutput()
	if runErr != nil {
		return contracts.ProbeResult{
			ProbeID:  probeID,
			Expected: expected,
			Observed: fmt.Sprintf("probe_failed:%v (%s)", runErr, strings.TrimSpace(string(out))),
			Passed:   false,
		}
	}
	return contracts.ProbeResult{
		ProbeID:  probeID,
		Expected: expected,
		Observed: "enforced_" + strings.TrimSpace(string(out)),
		Passed:   true,
	}
}

func (p *BubblewrapProvider) Wrap(env contracts.IsolationEnvelopeHandle, inv contracts.AgentInvocationSpec, scrubbedEnv map[string]string, extraRO []contracts.MountSpec) (contracts.WrappedCommand, error) {
	if len(inv.Argv) == 0 {
		return contracts.WrappedCommand{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "isolation", false, "invocation argv cannot be empty", contracts.CorrelationIDs{WorkerID: env.WorkerID})
	}
	args := []string{p.bwrapBin}
	for _, sysDir := range []string{"/usr", "/bin", "/lib", "/lib64"} {
		if _, err := os.Stat(sysDir); err == nil {
			args = append(args, "--ro-bind", sysDir, sysDir)
		}
	}
	// Selective safe /etc files only (never expose /etc/shadow or whole /etc host secrets).
	for _, etcPath := range []string{"/etc/alternatives", "/etc/ld.so.cache", "/etc/ssl/certs"} {
		if _, err := os.Stat(etcPath); err == nil {
			args = append(args, "--ro-bind", etcPath, etcPath)
		}
	}
	args = append(args, "--proc", "/proc", "--dev", "/dev", "--unshare-all", "--cap-drop", "ALL", "--new-session", "--die-with-parent", "--clearenv")
	if os.Geteuid() == 0 {
		// Drop root inside sandbox namespace to unprivileged nobody uid/gid.
		args = append(args, "--uid", "65534", "--gid", "65534")
	}

	if env.WorkspaceMount.Mode == "rw" {
		args = append(args, "--bind", env.WorkspaceMount.HostPath, env.WorkspaceMount.ContainerPath)
	} else {
		args = append(args, "--ro-bind", env.WorkspaceMount.HostPath, env.WorkspaceMount.ContainerPath)
	}
	args = append(args,
		"--bind", env.WorkerHomeDir, "/home/worker",
		"--bind", env.WorkerTmpDir, "/tmp",
		"--bind", env.WorkerCacheDir, "/worker-cache",
	)

	seenContainer := map[string]bool{
		"/workspace":    true,
		"/home/worker":  true,
		"/tmp":          true,
		"/worker-cache": true,
	}
	for _, m := range extraRO {
		if m.HostPath == "" || m.ContainerPath == "" || seenContainer[m.ContainerPath] {
			continue
		}
		seenContainer[m.ContainerPath] = true
		args = append(args, "--ro-bind", m.HostPath, m.ContainerPath)
	}

	// Ensure deterministic sorted --setenv pairs under --clearenv, passing all safe scrubbedEnv keys.
	finalEnv := map[string]string{
		"HOME":           "/home/worker",
		"TMPDIR":         "/tmp",
		"XDG_CACHE_HOME": "/worker-cache",
		"PATH":           "/usr/local/bin:/usr/bin:/bin",
	}
	for k, v := range scrubbedEnv {
		if config.IsForbiddenEnvVar(k) {
			return contracts.WrappedCommand{}, contracts.NewContractError(contracts.ErrCodeSecretPolicyViolation, "isolation", false, fmt.Sprintf("forbidden var %q in scrubbedEnv", k), contracts.CorrelationIDs{WorkerID: env.WorkerID})
		}
		finalEnv[k] = v
	}
	for k, v := range inv.EnvOverrides {
		if config.IsForbiddenEnvVar(k) {
			return contracts.WrappedCommand{}, contracts.NewContractError(contracts.ErrCodeSecretPolicyViolation, "isolation", false, fmt.Sprintf("forbidden var %q in inv.EnvOverrides", k), contracts.CorrelationIDs{WorkerID: env.WorkerID})
		}
		// Remap host per-worker paths inside sandbox namespace cleanly.
		v = strings.ReplaceAll(v, env.WorkerHomeDir, "/home/worker")
		v = strings.ReplaceAll(v, env.WorkerTmpDir, "/tmp")
		v = strings.ReplaceAll(v, env.WorkerCacheDir, "/worker-cache")
		finalEnv[k] = v
	}

	keys := make([]string, 0, len(finalEnv))
	for k := range finalEnv {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		args = append(args, "--setenv", k, finalEnv[k])
	}
	args = append(args, "--chdir", env.TargetWorkingDir, "--")
	args = append(args, inv.Argv...)

	// Note: bwrap itself executes with a minimal PATH-only outer env because --clearenv wipes inside.
	return contracts.WrappedCommand{
		Argv:       args,
		WorkingDir: env.HostWorkingDir,
		Env:        map[string]string{"PATH": "/usr/local/bin:/usr/bin:/bin"},
	}, nil
}

func (p *BubblewrapProvider) Destroy(_ context.Context, env contracts.IsolationEnvelopeHandle) error {
	_ = env
	return nil
}

var _ = errors.New

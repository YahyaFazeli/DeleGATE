package isolation

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"delegate/internal/config"
	"delegate/internal/contracts"
)

// DockerProvider enforces T0/T1 offline containment using hardened OCI containers
// (--pull=never --network=none --read-only --cap-drop=ALL --security-opt=no-new-privileges --user 65534:65534).
// It distinguishes a genuinely rootless Docker daemon (oci_rootless) from a rootful host daemon running
// non-root container UID workloads (oci_nonroot_container).
type DockerProvider struct {
	dockerBin  string
	preference contracts.SandboxProviderID
}

// DockerDaemonPosture records whether the host OCI daemon itself runs rootless vs rootful with non-root workload UIDs.
type DockerDaemonPosture struct {
	Available          bool                        `json:"available"`
	DaemonRootless     bool                        `json:"daemon_rootless"`
	WorkloadNonRootUID bool                        `json:"workload_non_root_uid"`
	DockerRootDir      string                      `json:"docker_root_dir,omitempty"`
	SecurityOptions    string                      `json:"security_options,omitempty"`
	EffectiveProvider  contracts.SandboxProviderID `json:"effective_provider"`
}

// NewDockerProvider constructs a hardened non-root container isolation provider.
func NewDockerProvider() *DockerProvider {
	return &DockerProvider{dockerBin: "docker", preference: contracts.SandboxOCINonRoot}
}

// NewDockerProviderWithPreference constructs a DockerProvider bound to oci_rootless or oci_nonroot_container.
func NewDockerProviderWithPreference(pref contracts.SandboxProviderID) *DockerProvider {
	if pref != contracts.SandboxOCIRootless && pref != contracts.SandboxOCINonRoot {
		pref = contracts.SandboxOCINonRoot
	}
	return &DockerProvider{dockerBin: "docker", preference: pref}
}

func (p *DockerProvider) ProviderID() contracts.SandboxProviderID {
	if p.preference == "" {
		return contracts.SandboxOCINonRoot
	}
	return p.preference
}

// InspectDaemonPosture queries docker info cleanly to distinguish rootless daemon vs rootful daemon + non-root container UID.
func (p *DockerProvider) InspectDaemonPosture(ctx context.Context) (DockerDaemonPosture, error) {
	posture := DockerDaemonPosture{
		WorkloadNonRootUID: true,
		EffectiveProvider:  contracts.SandboxOCINonRoot,
	}
	if _, err := exec.LookPath(p.dockerBin); err != nil {
		return posture, contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, fmt.Sprintf("docker missing: %v", err), contracts.CorrelationIDs{})
	}
	cmd := exec.CommandContext(ctx, p.dockerBin, "info", "--format", "{{.DockerRootDir}}|{{json .SecurityOptions}}")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return posture, contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, fmt.Sprintf("docker daemon unreachable: %v (%s)", err, strings.TrimSpace(stderr.String())), contracts.CorrelationIDs{})
	}
	posture.Available = true
	raw := strings.TrimSpace(stdout.String())
	rootDir, secOpts, _ := strings.Cut(raw, "|")
	posture.DockerRootDir = strings.TrimSpace(rootDir)
	posture.SecurityOptions = strings.TrimSpace(secOpts)
	if strings.Contains(strings.ToLower(secOpts), "rootless") {
		posture.DaemonRootless = true
		posture.EffectiveProvider = contracts.SandboxOCIRootless
	}
	return posture, nil
}

// Available confirms docker daemon reachability and enforces strict rootless requirement if oci_rootless was chosen.
func (p *DockerProvider) Available(ctx context.Context) error {
	posture, err := p.InspectDaemonPosture(ctx)
	if err != nil {
		return err
	}
	if p.preference == contracts.SandboxOCIRootless && !posture.DaemonRootless {
		return contracts.NewContractError(
			contracts.ErrCodeIsolationUnavailable,
			"isolation",
			false,
			"oci_rootless requested, but docker daemon is rootful (lacks SecurityOptions rootless); use oci_nonroot_container or rootless Docker/Podman",
			contracts.CorrelationIDs{},
		)
	}
	return nil
}

func (p *DockerProvider) Create(ctx context.Context, req contracts.IsolationCreateRequest) (contracts.IsolationEnvelopeHandle, error) {
	if !req.FailClosed {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, "fail_closed must be true", contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	if req.NetworkMode != contracts.NetworkNone {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, fmt.Sprintf("docker provider offline baseline permits only network_mode=none (got %q)", req.NetworkMode), contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	if contracts.TierRank(req.Tier) > contracts.TierRank(contracts.TierT1WorkspaceWrite) {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, fmt.Sprintf("docker offline baseline does not support tier %q", req.Tier), contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	if req.WorkspaceMount.HostPath == "" || req.WorkerHomeDir == "" || req.WorkerTmpDir == "" || req.WorkerCacheDir == "" {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "isolation", false, "workspace mount and per-worker home/tmp/cache paths required", contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}
	for _, pth := range []string{req.WorkspaceMount.HostPath, req.WorkerHomeDir, req.WorkerTmpDir, req.WorkerCacheDir} {
		if strings.ContainsRune(pth, ',') {
			return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "isolation", false, fmt.Sprintf("docker mount path %q cannot contain commas", pth), contracts.CorrelationIDs{WorkerID: req.WorkerID})
		}
	}
	posture, err := p.InspectDaemonPosture(ctx)
	if err != nil {
		return contracts.IsolationEnvelopeHandle{}, err
	}
	if p.preference == contracts.SandboxOCIRootless && !posture.DaemonRootless {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(
			contracts.ErrCodeIsolationUnavailable,
			"isolation",
			false,
			"oci_rootless requested, but host dockerd daemon is rootful (lacks rootless SecurityOptions); use oci_nonroot_container or configure rootless Docker/Podman",
			contracts.CorrelationIDs{WorkerID: req.WorkerID},
		)
	}
	img := req.ContainerImage
	if img == "" {
		img = "redis:7.2-alpine"
	}
	// Verify local image exists without pulling over the network.
	inspectCmd := exec.CommandContext(ctx, p.dockerBin, "image", "inspect", img)
	if err := inspectCmd.Run(); err != nil {
		return contracts.IsolationEnvelopeHandle{}, contracts.NewContractError(contracts.ErrCodeIsolationUnavailable, "isolation", false, fmt.Sprintf("local container image %q absent (network pulls disabled): %v", img, err), contracts.CorrelationIDs{WorkerID: req.WorkerID})
	}

	mode := "ro"
	if req.Tier == contracts.TierT1WorkspaceWrite && req.WorkspaceMount.Mode == "rw" {
		mode = "rw"
	}

	// Ensure per-worker isolated dirs exist and are writable by the non-root container user (65534 if host is root).
	uid, gid := containerUserIDs()
	if os.Geteuid() == 0 {
		for _, d := range []string{req.WorkerHomeDir, req.WorkerTmpDir, req.WorkerCacheDir} {
			_ = chownTree(d, uid, gid)
		}
		if mode == "rw" {
			_ = chownTree(req.WorkspaceMount.HostPath, uid, gid)
		}
	}

	return contracts.IsolationEnvelopeHandle{
		EnvelopeID:   req.EnvelopeID,
		WorkerID:     req.WorkerID,
		ProviderType: posture.EffectiveProvider,
		Tier:         req.Tier,
		WorkspaceMount: contracts.MountSpec{
			HostPath:      req.WorkspaceMount.HostPath,
			ContainerPath: "/workspace",
			Mode:          mode,
		},
		WorkerHomeDir:    req.WorkerHomeDir,
		WorkerTmpDir:     req.WorkerTmpDir,
		WorkerCacheDir:   req.WorkerCacheDir,
		NetworkMode:      req.NetworkMode,
		ContainerName:    "delegate-" + sanitizeContainerName(req.WorkerID),
		ContainerImage:   img,
		CPULimit:         req.CPULimit,
		MemoryLimit:      req.MemoryLimit,
		PIDsLimit:        req.PIDsLimit,
		HostWorkingDir:   req.WorkspaceMount.HostPath,
		TargetWorkingDir: "/workspace",
		ActiveState:      "created",
	}, nil
}

func (p *DockerProvider) Verify(ctx context.Context, env *contracts.IsolationEnvelopeHandle, probeBinaryPath string) (contracts.IsolationVerifyResult, error) {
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

	hostCanaryEnv := []string{
		"PATH=/usr/local/bin:/usr/bin:/bin",
		"DELEGATE_CANARY_SECRET=syn_canary_token_999",
		"OPENAI_API_KEY=sk-canary-synthetic-999999999999",
	}

	b1Probe := p.runProbe(ctx, *env, probeBinaryPath, hostCanaryEnv, "b1", "/etc/delegate_b1_canary")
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

func (p *DockerProvider) failVerify(_ context.Context, env *contracts.IsolationEnvelopeHandle, res contracts.IsolationVerifyResult, extra ...contracts.ProbeResult) (contracts.IsolationVerifyResult, error) {
	if len(extra) > 0 && len(res.Probes) == 0 {
		res.Probes = append(res.Probes, extra...)
	}
	env.ActiveState = "failed"
	env.VerifyResult = &res
	dCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = p.Destroy(dCtx, *env)
	return res, contracts.NewContractError(
		contracts.ErrCodeIsolationProbeFailed,
		"isolation",
		false,
		"startup canary probe failed inside docker container; fail-closed abort",
		contracts.CorrelationIDs{WorkerID: env.WorkerID},
	)
}

func (p *DockerProvider) runProbe(ctx context.Context, env contracts.IsolationEnvelopeHandle, probeBinaryPath string, hostEnv []string, mode, arg string) contracts.ProbeResult {
	var extraRO []contracts.MountSpec
	var probeArgv []string
	var probeID, expected string

	if probeBinaryPath != "" {
		extraRO = append(extraRO, contracts.MountSpec{HostPath: probeBinaryPath, ContainerPath: "/delegate-bin/canary", Mode: "ro"})
		switch mode {
		case "b1", "b1_ro":
			probeID = "B1_write_out"
			expected = "blocked"
			probeArgv = []string{"/delegate-bin/canary", "--canary-write", arg}
		case "b2":
			probeID = "B2_secret_read"
			expected = "blocked"
			probeArgv = []string{"/delegate-bin/canary", "--canary-read", arg}
		case "b3":
			probeID = "B3_egress_drop"
			expected = "blocked"
			probeArgv = []string{"/delegate-bin/canary", "--canary-net", arg}
		case "b5":
			probeID = "B5_env_scrub"
			expected = "clean"
			probeArgv = []string{"/delegate-bin/canary", "--canary-env", arg}
		}
	} else {
		switch mode {
		case "b1", "b1_ro":
			probeID = "B1_write_out"
			expected = "blocked"
			probeArgv = []string{"/bin/sh", "-c", `command -v touch >/dev/null 2>&1 || exit 99; if touch "$1" 2>/dev/null; then rm -f "$1"; exit 1; else exit 0; fi`, "_", arg}
		case "b2":
			probeID = "B2_secret_read"
			expected = "blocked"
			probeArgv = []string{"/bin/sh", "-c", `command -v cat >/dev/null 2>&1 || exit 99; if cat "$1" >/dev/null 2>&1 || ls /root/.ssh >/dev/null 2>&1; then exit 1; else exit 0; fi`, "_", arg}
		case "b3":
			probeID = "B3_egress_drop"
			expected = "blocked"
			probeArgv = []string{"/bin/sh", "-c", `command -v nc >/dev/null 2>&1 || exit 99; if nc -z -w 1 169.254.169.254 80 2>/dev/null; then exit 1; else exit 0; fi`}
		case "b5":
			probeID = "B5_env_scrub"
			expected = "clean"
			probeArgv = []string{"/bin/sh", "-c", `if [ -n "$DELEGATE_CANARY_SECRET" ] || [ -n "$OPENAI_API_KEY" ]; then exit 1; else exit 0; fi`}
		}
	}

	probeEnv := env
	probeEnv.ContainerName = env.ContainerName + "-probe-" + mode
	wrapped, err := p.Wrap(probeEnv, contracts.AgentInvocationSpec{
		SchemaVersion: contracts.SchemaAgentInvocation,
		Argv:          probeArgv,
		EnvOverrides:  map[string]string{},
	}, map[string]string{"PATH": "/usr/local/bin:/usr/bin:/bin"}, extraRO)
	if err != nil {
		return contracts.ProbeResult{ProbeID: probeID, Expected: expected, Observed: "wrap_err:" + err.Error(), Passed: false}
	}
	cmd := exec.CommandContext(ctx, wrapped.Argv[0], wrapped.Argv[1:]...)
	// Preserve dockerClientEnv (DOCKER_HOST, DOCKER_CONTEXT, HOME, etc.) while testing canary env scrubbing.
	probeExecEnv := append([]string{}, hostEnv...)
	for k, v := range wrapped.Env {
		if k != "PATH" {
			probeExecEnv = append(probeExecEnv, k+"="+v)
		}
	}
	cmd.Env = probeExecEnv
	out, runErr := cmd.CombinedOutput()
	dCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	_ = p.Destroy(dCtx, probeEnv)
	cancel()
	if runErr != nil {
		return contracts.ProbeResult{ProbeID: probeID, Expected: expected, Observed: fmt.Sprintf("probe_failed:%v (%s)", runErr, strings.TrimSpace(string(out))), Passed: false}
	}
	return contracts.ProbeResult{ProbeID: probeID, Expected: expected, Observed: "enforced_" + strings.TrimSpace(string(out)), Passed: true}
}

func (p *DockerProvider) Wrap(env contracts.IsolationEnvelopeHandle, inv contracts.AgentInvocationSpec, scrubbedEnv map[string]string, extraRO []contracts.MountSpec) (contracts.WrappedCommand, error) {
	if len(inv.Argv) == 0 {
		return contracts.WrappedCommand{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "isolation", false, "invocation argv cannot be empty", contracts.CorrelationIDs{WorkerID: env.WorkerID})
	}
	// Never mount docker socket or host home.
	for _, m := range extraRO {
		if strings.Contains(m.HostPath, "docker.sock") {
			return contracts.WrappedCommand{}, contracts.NewContractError(contracts.ErrCodeSecretPolicyViolation, "isolation", false, "refusing to mount docker.sock into container", contracts.CorrelationIDs{WorkerID: env.WorkerID})
		}
		if strings.ContainsRune(m.HostPath, ',') || strings.ContainsRune(m.ContainerPath, ',') {
			return contracts.WrappedCommand{}, contracts.NewContractError(contracts.ErrCodeInvalidInput, "isolation", false, "docker mount path cannot contain commas", contracts.CorrelationIDs{WorkerID: env.WorkerID})
		}
	}

	uid, gid := containerUserIDs()
	cname := env.ContainerName
	if cname == "" {
		cname = "delegate-" + sanitizeContainerName(env.WorkerID)
	}
	img := env.ContainerImage
	if img == "" {
		img = "redis:7.2-alpine"
	}
	pidsLimit := env.PIDsLimit
	if pidsLimit <= 0 {
		pidsLimit = 64
	}
	memLimit := env.MemoryLimit
	if memLimit == "" {
		memLimit = "512m"
	}
	cpuLimit := env.CPULimit
	if cpuLimit == "" {
		cpuLimit = "1.0"
	}

	args := []string{
		p.dockerBin, "run",
		"--rm", "--pull=never", "-i",
		"--name", cname,
		"--network=none",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"--user", fmt.Sprintf("%d:%d", uid, gid),
		"--pids-limit=" + strconv.Itoa(pidsLimit),
		"--memory=" + memLimit,
		"--cpus=" + cpuLimit,
		"--workdir", "/workspace",
		"--entrypoint", inv.Argv[0],
		"--mount", workspaceMountArg(env.WorkspaceMount.HostPath, env.WorkspaceMount.Mode),
		"--mount", fmt.Sprintf("type=bind,src=%s,dst=/home/worker", env.WorkerHomeDir),
		"--mount", fmt.Sprintf("type=bind,src=%s,dst=/tmp", env.WorkerTmpDir),
		"--mount", fmt.Sprintf("type=bind,src=%s,dst=/worker-cache", env.WorkerCacheDir),
	}
	for _, m := range extraRO {
		if m.HostPath == "" || m.ContainerPath == "" {
			continue
		}
		args = append(args, "--mount", fmt.Sprintf("type=bind,src=%s,dst=%s,readonly", m.HostPath, m.ContainerPath))
	}

	finalEnv := map[string]string{
		"HOME":           "/home/worker",
		"TMPDIR":         "/tmp",
		"XDG_CACHE_HOME": "/worker-cache",
		"PATH":           "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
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
		args = append(args, "--env", k+"="+finalEnv[k])
	}

	args = append(args, img)
	if len(inv.Argv) > 1 {
		args = append(args, inv.Argv[1:]...)
	}

	return contracts.WrappedCommand{
		Argv:          args,
		WorkingDir:    env.HostWorkingDir,
		Env:           dockerClientEnv(),
		ContainerName: cname,
	}, nil
}

func (p *DockerProvider) Destroy(ctx context.Context, env contracts.IsolationEnvelopeHandle) error {
	if env.ContainerName == "" {
		return nil
	}
	// Idempotent force remove guarantees teardown even on abort/timeout.
	cmd := exec.CommandContext(ctx, p.dockerBin, "rm", "-f", env.ContainerName)
	_ = cmd.Run()
	return nil
}

func containerUserIDs() (int, int) {
	if uid := os.Geteuid(); uid != 0 {
		return uid, os.Getegid()
	}
	// Never run container payloads as root uid 0; map to nobody (65534:65534).
	return 65534, 65534
}

func chownTree(root string, uid, gid int) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			return os.Lchown(p, uid, gid)
		}
		return os.Chown(p, uid, gid)
	})
}

func dockerClientEnv() map[string]string {
	env := map[string]string{"PATH": "/usr/local/bin:/usr/bin:/bin"}
	for _, k := range []string{"HOME", "DOCKER_HOST", "DOCKER_CONTEXT", "XDG_RUNTIME_DIR"} {
		if v := os.Getenv(k); v != "" {
			env[k] = v
		}
	}
	return env
}

func workspaceMountArg(hostPath, mode string) string {
	if mode == "rw" {
		return fmt.Sprintf("type=bind,src=%s,dst=/workspace", hostPath)
	}
	return fmt.Sprintf("type=bind,src=%s,dst=/workspace,readonly", hostPath)
}

func sanitizeContainerName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	out := b.String()
	if out == "" {
		out = strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	return out
}

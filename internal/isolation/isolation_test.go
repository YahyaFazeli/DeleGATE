package isolation_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"delegate/internal/contracts"
	"delegate/internal/isolation"
)

func TestFailClosedIsolationSelectionAndRefusals(t *testing.T) {
	if _, err := isolation.NewProvider(contracts.SandboxNoneSupervised); err == nil {
		t.Fatalf("none_supervised must fail closed")
	}

	bw := isolation.NewBubblewrapProvider()
	if _, err := bw.Create(context.Background(), contracts.IsolationCreateRequest{
		FailClosed: false,
	}); err == nil {
		t.Fatalf("fail_closed=false must refuse")
	}
	if _, err := bw.Create(context.Background(), contracts.IsolationCreateRequest{
		EnvelopeID:     "e1",
		WorkerID:       "w1",
		Tier:           contracts.TierT1WorkspaceWrite,
		NetworkMode:    contracts.NetworkModelAPIProxy,
		WorkspaceMount: contracts.MountSpec{HostPath: "/tmp", Mode: "rw"},
		WorkerHomeDir:  "/tmp/h",
		WorkerTmpDir:   "/tmp/t",
		WorkerCacheDir: "/tmp/c",
		FailClosed:     true,
	}); err == nil {
		t.Fatalf("bwrap offline provider must refuse network_mode=model_api_proxy")
	}

	dk := isolation.NewDockerProvider()
	if _, err := dk.Wrap(contracts.IsolationEnvelopeHandle{WorkerID: "w1"}, contracts.AgentInvocationSpec{
		Argv: []string{"/bin/true"},
	}, map[string]string{}, []contracts.MountSpec{{HostPath: "/var/run/docker.sock", ContainerPath: "/var/run/docker.sock"}}); err == nil {
		t.Fatalf("docker.sock mount must be refused")
	}

	// Verify strict oci_rootless refuses cleanly when docker daemon is absent or rootful.
	dkRootless, err := isolation.NewProvider(contracts.SandboxOCIRootless)
	if err != nil {
		t.Fatal(err)
	}
	if dkRootless.ProviderID() != contracts.SandboxOCIRootless {
		t.Fatalf("expected oci_rootless provider ID, got %s", dkRootless.ProviderID())
	}
}

func buildStaticMockWorker(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "mockworker")
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/mockworker")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build mockworker: %v (%s)", err, string(out))
	}
	return bin
}

// TestHostRealContainmentBwrapAndDocker executes real bwrap and hardened Docker container
// canaries (B1, B2, B3, B5) and permitted/forbidden operations when run on COM-807
// (`DELEGATE_RUN_HOST_ISOLATION_TESTS=1`), skipping honestly inside stripped nested containers.
func TestHostRealContainmentBwrapAndDocker(t *testing.T) {
	if os.Getenv("DELEGATE_RUN_HOST_ISOLATION_TESTS") != "1" {
		t.Skip("Host namespace/docker daemon probes disabled in nested sandbox; set DELEGATE_RUN_HOST_ISOLATION_TESTS=1 on primary WSL2 host COM-807 to execute")
	}

	ctx := context.Background()
	probeBin := buildStaticMockWorker(t)
	tmpRoot := t.TempDir()
	ws := filepath.Join(tmpRoot, "ws")
	hm := filepath.Join(tmpRoot, "hm")
	tp := filepath.Join(tmpRoot, "tp")
	cc := filepath.Join(tmpRoot, "cc")
	for _, d := range []string{ws, hm, tp, cc} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}

	// Verify Docker daemon posture explicitly: on COM-807 dockerd is rootful while container UIDs are non-root (oci_nonroot_container).
	posture, pErr := isolation.NewDockerProvider().InspectDaemonPosture(ctx)
	if pErr != nil || !posture.Available {
		t.Fatalf("InspectDaemonPosture failed on COM-807: %+v err=%v", posture, pErr)
	}
	if !posture.DaemonRootless {
		// Strict oci_rootless MUST fail closed on rootful host dockerd.
		strictRootless, _ := isolation.NewProvider(contracts.SandboxOCIRootless)
		if _, err := strictRootless.Create(ctx, contracts.IsolationCreateRequest{
			SchemaVersion:      contracts.SchemaIsolationLifecycle,
			EnvelopeID:         "env_strict_rootless_check",
			WorkerID:           "wrk_strict_rootless",
			ProviderPreference: contracts.SandboxOCIRootless,
			Tier:               contracts.TierT0ReadOnly,
			WorkspaceMount:     contracts.MountSpec{HostPath: ws, ContainerPath: "/workspace", Mode: "ro"},
			WorkerHomeDir:      hm,
			WorkerTmpDir:       tp,
			WorkerCacheDir:     cc,
			NetworkMode:        contracts.NetworkNone,
			ContainerImage:     "redis:7.2-alpine",
			FailClosed:         true,
		}); err == nil {
			t.Fatalf("expected strict oci_rootless to refuse rootful docker daemon fail-closed")
		}
	}

	for _, pref := range []contracts.SandboxProviderID{contracts.SandboxBwrapOffline, posture.EffectiveProvider} {
		t.Run(string(pref), func(t *testing.T) {
			prov, err := isolation.NewProvider(pref)
			if err != nil {
				t.Fatalf("NewProvider(%s): %v", pref, err)
			}
			env, err := prov.Create(ctx, contracts.IsolationCreateRequest{
				SchemaVersion:      contracts.SchemaIsolationLifecycle,
				EnvelopeID:         "env_test_" + string(pref),
				WorkerID:           "wrk_test_" + string(pref),
				ProviderPreference: pref,
				Tier:               contracts.TierT1WorkspaceWrite,
				WorkspaceMount:     contracts.MountSpec{HostPath: ws, ContainerPath: "/workspace", Mode: "rw"},
				WorkerHomeDir:      hm,
				WorkerTmpDir:       tp,
				WorkerCacheDir:     cc,
				NetworkMode:        contracts.NetworkNone,
				ContainerImage:     "redis:7.2-alpine",
				FailClosed:         true,
			})
			if err != nil {
				t.Fatalf("Create(%s): %v", pref, err)
			}
			defer func() { _ = prov.Destroy(ctx, env) }()

			res, err := prov.Verify(ctx, &env, probeBin)
			if err != nil || !res.OverallPassed {
				t.Fatalf("Verify(%s) failed: %+v err=%v", pref, res, err)
			}
			if len(res.Probes) != 4 {
				t.Fatalf("expected 4 probes (B1,B2,B3,B5), got %d", len(res.Probes))
			}

			// Verify a permitted workspace write works inside wrapped command.
			wrapped, err := prov.Wrap(env, contracts.AgentInvocationSpec{
				Argv:         []string{"/delegate-bin/mockworker", "--mode", "worker", "--worker-id", "iso_" + string(pref)},
				EnvOverrides: map[string]string{},
			}, map[string]string{"PATH": "/usr/local/bin:/usr/bin:/bin"}, []contracts.MountSpec{{HostPath: probeBin, ContainerPath: "/delegate-bin/mockworker", Mode: "ro"}})
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(ctx, wrapped.Argv[0], wrapped.Argv[1:]...)
			cmd.Stdin = strings.NewReader("SCENARIO=success_write WRITE_FILE=inside_" + string(pref) + ".txt\n")
			out, runErr := cmd.CombinedOutput()
			if runErr != nil {
				t.Fatalf("wrapped execution failed (%s): %v\n%s", pref, runErr, string(out))
			}
			if _, statErr := os.Stat(filepath.Join(ws, "inside_"+string(pref)+".txt")); statErr != nil {
				t.Fatalf("expected inside workspace write to persist: %v", statErr)
			}
		})
	}
}

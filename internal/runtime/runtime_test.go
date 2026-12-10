package runtime_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"delegate/internal/contracts"
	"delegate/internal/runtime"
)

func TestDirectSubprocessStreamingTimeoutAndPGIDReaping(t *testing.T) {
	ds := runtime.NewDirectSubprocess(32 * 1024)
	if ds.Capabilities().RuntimeID != contracts.RuntimeDirectSubprocess {
		t.Fatalf("unexpected capability runtime_id")
	}

	// Normal execution capturing both stdout/stderr cleanly & verifying closed env.
	stdin := "hello stdin"
	proc, err := ds.Spawn(context.Background(), contracts.RuntimeSpawnRequest{
		SchemaVersion:         contracts.SchemaRuntimeSpawn,
		WorkerID:              "w_ok",
		AttemptIdempotencyKey: "k_ok",
		Mode:                  "headless",
		WrappedArgv:           []string{"/bin/sh", "-c", "cat; echo ERR_LINE >&2; env"},
		ScrubbedEnv:           map[string]string{"PATH": "/usr/bin:/bin", "CLEAN_VAR": "1"},
		StdinBytes:            &stdin,
		TimeoutPolicy:         contracts.TimeoutPolicy{IdleTimeoutSec: 5, WallTimeoutSec: 5, GraceKillSec: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	var outLines, errLines []string
	for ev := range proc.Events() {
		switch ev.Stream {
		case "stdout":
			outLines = append(outLines, ev.ChunkText)
		case "stderr":
			errLines = append(errLines, ev.ChunkText)
		}
	}
	reap, err := proc.Wait(context.Background())
	if err != nil || reap.RawExitCode == nil || *reap.RawExitCode != 0 || reap.SurvivingDescendants != 0 {
		t.Fatalf("unexpected reap: %+v err=%v", reap, err)
	}
	joinedOut := strings.Join(outLines, "\n")
	if !strings.Contains(joinedOut, "CLEAN_VAR=1") || len(errLines) == 0 {
		t.Fatalf("expected stdout & stderr captured, got out=%q err=%v", joinedOut, errLines)
	}
	if err := ds.SendInput(proc, []byte("x")); err == nil {
		t.Fatalf("expected SendInput refusal in headless mode")
	}

	// Process tree spawn + cancellation leaves 0 surviving descendants in PGID.
	childMarker := filepath.Join(t.TempDir(), "child_alive")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	procHang, err := ds.Spawn(ctx, contracts.RuntimeSpawnRequest{
		SchemaVersion:         contracts.SchemaRuntimeSpawn,
		WorkerID:              "w_hang",
		AttemptIdempotencyKey: "k_hang",
		Mode:                  "headless",
		WrappedArgv:           []string{"/bin/sh", "-c", "sleep 30 & echo STARTED; touch " + childMarker + "; wait"},
		ScrubbedEnv:           map[string]string{"PATH": "/usr/bin:/bin"},
		TimeoutPolicy:         contracts.TimeoutPolicy{IdleTimeoutSec: 10, WallTimeoutSec: 10, GraceKillSec: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	ev := <-procHang.Events()
	if ev.ChunkText != "STARTED" {
		t.Fatalf("expected STARTED, got %+v", ev)
	}
	reapCancel, rErr := ds.CancelAndReap(context.Background(), procHang, contracts.RuntimeCancelRequest{
		SchemaVersion: contracts.SchemaRuntimeCancel,
		WorkerID:      "w_hang",
		Reason:        "cancelled",
		GraceKillSec:  1,
	})
	if rErr != nil || reapCancel.ExitReason != "cancelled" || reapCancel.SurvivingDescendants != 0 {
		t.Fatalf("expected clean PGID reap with 0 survivors, got %+v err=%v", reapCancel, rErr)
	}

	// Idle timeout test (produces no output -> reaped within idle_timeout_sec=1).
	procIdle, err := ds.Spawn(context.Background(), contracts.RuntimeSpawnRequest{
		SchemaVersion:         contracts.SchemaRuntimeSpawn,
		WorkerID:              "w_idle",
		AttemptIdempotencyKey: "k_idle",
		Mode:                  "headless",
		WrappedArgv:           []string{"/bin/sleep", "10"},
		ScrubbedEnv:           map[string]string{"PATH": "/usr/bin:/bin"},
		TimeoutPolicy:         contracts.TimeoutPolicy{IdleTimeoutSec: 1, WallTimeoutSec: 10, GraceKillSec: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	for range procIdle.Events() {
	}
	reapIdle, _ := procIdle.Wait(context.Background())
	if reapIdle.ExitReason != "idle_timeout" || reapIdle.SurvivingDescendants != 0 {
		t.Fatalf("expected idle_timeout & 0 survivors, got %+v", reapIdle)
	}
}

func TestHerdrCoreAdapterContractParity(t *testing.T) {
	// Missing hc binary returns E_RUNTIME_UNAVAILABLE cleanly.
	missing := runtime.NewHerdrCoreAdapter("nonexistent-hc-binary-xyz", 600)
	if _, err := missing.Spawn(context.Background(), contracts.RuntimeSpawnRequest{
		WorkerID:    "w_h0",
		WrappedArgv: []string{"/bin/true"},
	}); err == nil {
		t.Fatalf("expected E_RUNTIME_UNAVAILABLE when hc binary missing")
	}

	// Fake disposable hc script proving Contract 04 lifecycle without daemon coupling.
	binDir := t.TempDir()
	hcFake := filepath.Join(binDir, "hc")
	script := `#!/bin/sh
sub="$1"
case "$sub" in
  run) echo '{"id":"pane_syn_1"}';;
  wait) sleep 0.05; echo '{"exit_code":0}';;
  read) echo '{"type":"init","resolved_model":"mock"}';;
  kill) echo '{"killed":true}';;
  rm) echo '{"removed":true}';;
esac
`
	if err := os.WriteFile(hcFake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	hc := runtime.NewHerdrCoreAdapter(hcFake, 600)
	if !hc.Capabilities().SupportsOSC7501 || hc.Capabilities().MaxSyncSec != 600 {
		t.Fatalf("unexpected hc capabilities: %+v", hc.Capabilities())
	}
	proc, err := hc.Spawn(context.Background(), contracts.RuntimeSpawnRequest{
		SchemaVersion:         contracts.SchemaRuntimeSpawn,
		WorkerID:              "w_hc",
		AttemptIdempotencyKey: "k_hc",
		Mode:                  "headless",
		WrappedArgv:           []string{"mockworker", "--mode", "worker"},
		TimeoutPolicy:         contracts.TimeoutPolicy{IdleTimeoutSec: 5, WallTimeoutSec: 5, GraceKillSec: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	var gotOut string
	for ev := range proc.Events() {
		gotOut += ev.ChunkText
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	reap, err := proc.Wait(ctx)
	if err != nil || reap.ExitReason != "exited" || reap.RawExitCode == nil || *reap.RawExitCode != 0 {
		t.Fatalf("unexpected HerdrCore reap: %+v err=%v", reap, err)
	}
	if !strings.Contains(gotOut, "resolved_model") {
		t.Fatalf("expected hc read output captured, got %q", gotOut)
	}
}

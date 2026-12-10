package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIVersionDiscoverAndPhase5WorkflowSmoke(t *testing.T) {
	tmp := t.TempDir()
	bin := filepath.Join(tmp, "delegate")
	mockBin := filepath.Join(tmp, "mockworker")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build delegate cli: %v (%s)", err, string(out))
	}
	if out, err := exec.Command("go", "build", "-o", mockBin, "../mockworker").CombinedOutput(); err != nil {
		t.Fatalf("build mockworker: %v (%s)", err, string(out))
	}
	xdgData := filepath.Join(tmp, "data")
	xdgState := filepath.Join(tmp, "state")
	cliEnv := append(os.Environ(), "XDG_DATA_HOME="+xdgData, "XDG_STATE_HOME="+xdgState)

	verCmd := exec.Command(bin, "version")
	verCmd.Env = cliEnv
	verOut, err := verCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(verOut), "0.7.0-phase7") {
		t.Fatalf("unexpected version output: err=%v out=%s", err, string(verOut))
	}

	evalSuitesCmd := exec.Command(bin, "eval", "suites", "--json")
	evalSuitesCmd.Env = cliEnv
	evalOut, err := evalSuitesCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(evalOut), "delegate.core.stages.v1") {
		t.Fatalf("unexpected eval suites output: err=%v out=%s", err, string(evalOut))
	}

	evalReadCmd := exec.Command(bin, "eval", "readiness", "--json")
	evalReadCmd.Env = cliEnv
	readOut, err := evalReadCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(readOut), "delegate.eval_readiness.v1") {
		t.Fatalf("unexpected eval readiness output: err=%v out=%s", err, string(readOut))
	}

	discCmd := exec.Command(bin, "discover", "--json")
	discCmd.Env = cliEnv
	discOut, err := discCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(discOut), "oci_nonroot_container") || !strings.Contains(string(discOut), "daemon_rootless") {
		t.Fatalf("expected discover output, got err=%v out=%s", err, string(discOut))
	}

	agCmd := exec.Command(bin, "agents", "list", "--json")
	agCmd.Env = cliEnv
	agentsOut, err := agCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(agentsOut), "delegate.agents_list.v1") {
		t.Fatalf("unexpected agents list output: err=%v out=%s", err, string(agentsOut))
	}

	// Create disposable target git repo and generate a template TaskSpec via CLI.
	repo := filepath.Join(tmp, "repo")
	_ = os.MkdirAll(repo, 0o755)
	gitRun := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", repo}, args...)...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, string(out))
		}
	}
	gitRun("init")
	gitRun("config", "user.email", "syn@example.invalid")
	gitRun("config", "user.name", "Synthetic")
	_ = os.WriteFile(filepath.Join(repo, "README.md"), []byte("# sample\n"), 0o644)
	gitRun("add", ".")
	gitRun("commit", "-m", "init")

	tmplCmd := exec.Command(bin, "task", "template",
		"--template", "implement_review",
		"--repo", repo,
		"--repo-id", "repo_cli_smoke",
		"--objective", "SCENARIO=success_write WRITE_FILE=pkg/out.txt",
		"--globs", "pkg/*.txt",
		"--pin-agent", "mock",
		"--pin-model", "mock-v1",
		"--check-cmd", "test -f pkg/out.txt")
	tmplCmd.Env = cliEnv
	tmplOut, err := tmplCmd.CombinedOutput()
	if err != nil {
		t.Fatalf("task template failed: err=%v out=%s", err, string(tmplOut))
	}
	var specCheck map[string]any
	if err := json.Unmarshal(tmplOut, &specCheck); err != nil {
		t.Fatalf("invalid template json: %v\n%s", err, string(tmplOut))
	}

	// Select CLI rejects unverified mock cleanly in unattended mode when diagnostics haven't run.
	selCmd := exec.Command(bin, "select", "--tier", "T1_WORKSPACE_WRITE", "--pin-agent", "mock", "--unattended=true")
	selCmd.Env = cliEnv
	selOut, _ := selCmd.CombinedOutput()
	if !strings.Contains(string(selOut), "EMPTY_CANDIDATE_POOL") {
		t.Fatalf("expected unattended select without verified diagnostics to fail closed: %s", string(selOut))
	}

	// Quota CLI returns JSON cleanly.
	qCmd := exec.Command(bin, "quota", "status")
	qCmd.Env = cliEnv
	qOut, err := qCmd.CombinedOutput()
	if err != nil || !strings.Contains(string(qOut), "delegate.quota_status.v1") {
		t.Fatalf("unexpected quota output: err=%v out=%s", err, string(qOut))
	}

	_ = mockBin
}

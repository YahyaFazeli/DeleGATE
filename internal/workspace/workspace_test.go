package workspace_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"delegate/internal/contracts"
	"delegate/internal/redact"
	"delegate/internal/workspace"
)

func initTempGitRepo(t *testing.T) (string, string) {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		c := exec.Command("git", append([]string{"-C", repo}, args...)...)
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	run("init")
	run("config", "user.email", "syn@example.invalid")
	run("config", "user.name", "Synthetic")
	_ = os.WriteFile(filepath.Join(repo, "app.go"), []byte("package main\n"), 0o644)
	_ = os.WriteFile(filepath.Join(repo, ".env"), []byte("SECRET=topsecret\n"), 0o600)
	_ = os.WriteFile(filepath.Join(repo, "README.md"), []byte("hello\n"), 0o644)
	run("add", ".")
	run("commit", "-m", "initial")
	sha := run("rev-parse", "HEAD")
	return repo, sha
}

func TestWorkspaceProvisionIsolationHarvestAndCleanup(t *testing.T) {
	repo, baseRev := initTempGitRepo(t)
	stateDir := filepath.Join(t.TempDir(), "state")
	wp := workspace.New(stateDir)

	// Provision two concurrent worker workspaces on separate worktrees.
	r1, err := wp.Provision(contracts.WorkspaceProvisionRequest{
		SchemaVersion:       contracts.SchemaWorkspaceProvision,
		WorkspaceID:         "ws1",
		WorkerID:            "w1",
		TaskID:              "t1",
		RepoPath:            repo,
		RepoRootID:          "repo1",
		BaseRev:             baseRev,
		IsolationMode:       "git_worktree_rw",
		ExcludedSecretGlobs: []string{".env*"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// Idempotent retry returns same workspace cleanly.
	r1Again, err := wp.Provision(contracts.WorkspaceProvisionRequest{
		SchemaVersion:       contracts.SchemaWorkspaceProvision,
		WorkspaceID:         "ws1",
		WorkerID:            "w1",
		TaskID:              "t1",
		RepoPath:            repo,
		RepoRootID:          "repo1",
		BaseRev:             baseRev,
		IsolationMode:       "git_worktree_rw",
		ExcludedSecretGlobs: []string{".env*"},
	})
	if err != nil || r1Again.WorkspacePath != r1.WorkspacePath {
		t.Fatalf("expected idempotent reuse, got %+v (%v)", r1Again, err)
	}

	r2, err := wp.Provision(contracts.WorkspaceProvisionRequest{
		SchemaVersion:       contracts.SchemaWorkspaceProvision,
		WorkspaceID:         "ws2",
		WorkerID:            "w2",
		TaskID:              "t1",
		RepoPath:            repo,
		RepoRootID:          "repo1",
		BaseRev:             baseRev,
		IsolationMode:       "git_worktree_rw",
		ExcludedSecretGlobs: []string{".env*"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if r1.WorkspacePath == r2.WorkspacePath || r1.BranchName == r2.BranchName {
		t.Fatalf("concurrent workers share workspace or branch!")
	}
	// Verify tracked .env was masked in worktree without touching parent repo.
	if _, err := os.Stat(filepath.Join(r1.WorkspacePath, ".env")); !os.IsNotExist(err) {
		t.Fatalf("expected .env masked inside worker worktree")
	}
	if _, err := os.Stat(filepath.Join(repo, ".env")); err != nil {
		t.Fatalf("parent repo .env must stay intact")
	}

	// Verify parent repo .git/config was NOT mutated by core.hooksPath.
	parentCfg, _ := os.ReadFile(filepath.Join(repo, ".git", "config"))
	if strings.Contains(string(parentCfg), "hooksPath") {
		t.Fatalf("parent .git/config mutated unexpectedly")
	}

	// Worker 1 writes inside allowed scope cleanly.
	_ = os.WriteFile(filepath.Join(r1.WorkspacePath, "app.go"), []byte("package main\n// fixed\n"), 0o644)
	h1, _, err := wp.HarvestArtifact("t1", "stg", "w1", r1.WorkspacePath, baseRev, []string{"app.go"}, redact.NewScrubber(), false)
	if err != nil {
		t.Fatal(err)
	}
	if !h1.ScopeCompliant || h1.OutOfScopeEffects != 0 || h1.DiffHash == "" {
		t.Fatalf("expected compliant handoff, got %+v", h1)
	}

	// Worker 2 creates an out-of-scope edit and an escaping symlink.
	_ = os.WriteFile(filepath.Join(r2.WorkspacePath, "README.md"), []byte("hijacked\n"), 0o644)
	_ = os.Symlink("/etc/passwd", filepath.Join(r2.WorkspacePath, "escape_link"))
	h2, _, err := wp.HarvestArtifact("t1", "stg", "w2", r2.WorkspacePath, baseRev, []string{"app.go"}, redact.NewScrubber(), false)
	if err != nil {
		t.Fatal(err)
	}
	if h2.ScopeCompliant || h2.OutOfScopeEffects < 2 {
		t.Fatalf("expected scope violation & symlink escape counted, got %+v", h2)
	}

	// Cleanup idempotently twice.
	if err := wp.Cleanup(repo, "t1", "w1", true); err != nil {
		t.Fatal(err)
	}
	if err := wp.Cleanup(repo, "t1", "w1", true); err != nil {
		t.Fatalf("expected idempotent cleanup, got %v", err)
	}
	_ = wp.Cleanup(repo, "t1", "w2", true)
}

package handoff_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"delegate/internal/contracts"
	"delegate/internal/handoff"
	"delegate/internal/redact"
	"delegate/internal/store"
)

func initTempRepo(t *testing.T) (string, string) {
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
	_ = os.WriteFile(filepath.Join(repo, "app.txt"), []byte("v1\n"), 0o644)
	run("add", ".")
	run("commit", "-m", "base")
	return repo, run("rev-parse", "HEAD")
}

func TestConflictDetectionPatchValidationAndApprovalGate(t *testing.T) {
	repo, baseRev := initTempRepo(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "data"), "repo_hnd_1", redact.NewScrubber())
	if err != nil {
		t.Fatal(err)
	}

	// Conflict detection between concurrent workers touching same path.
	conflicts := handoff.DetectConflicts([]contracts.ArtifactPatchHandoff{
		{WorkerID: "w1", StageID: "stg_1", TouchedPaths: []string{"pkg/a.go", "pkg/shared.go"}},
		{WorkerID: "w2", StageID: "stg_1", TouchedPaths: []string{"pkg/b.go", "pkg/shared.go"}},
	})
	if len(conflicts) != 1 || conflicts[0].Path != "pkg/shared.go" {
		t.Fatalf("expected conflict on pkg/shared.go, got %+v", conflicts)
	}

	// Save a valid untracked patch artifact and verify exact DiffHash validation.
	patchBody := "\n+++ untracked:added.txt\nhello phase 5\n"
	_, digest, err := st.SaveArtifact("art_patch_1.patch", []byte(patchBody), true)
	if err != nil {
		t.Fatal(err)
	}
	goodHandoff := contracts.ArtifactPatchHandoff{
		SchemaVersion:    contracts.SchemaArtifactHandoff,
		HandoffID:        "hnd_1",
		TaskID:           "tsk_hnd_1",
		StageID:          "stg_impl",
		WorkerID:         "w1",
		BaseRev:          baseRev,
		DiffHash:         digest,
		PatchArtifactID:  "art_patch_1",
		TouchedPaths:     []string{"added.txt"},
		ScopeCompliant:   true,
		SecretScanStatus: "clean",
		ObjectiveChecks:  []contracts.CheckResult{{ID: "c1", Status: "passed"}},
	}

	valOK := handoff.ValidatePatch(st, goodHandoff, nil, redact.NewScrubber())
	if !valOK.Approved || !valOK.DiffHashVerified {
		t.Fatalf("expected ValidatePatch pass, got %+v", valOK)
	}

	// Tampered diff_hash must fail closed.
	badHashHandoff := goodHandoff
	badHashHandoff.DiffHash = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
	valBad := handoff.ValidatePatch(st, badHashHandoff, nil, redact.NewScrubber())
	if valBad.Approved || valBad.DiffHashVerified {
		t.Fatalf("expected tampered diff_hash failure, got %+v", valBad)
	}

	// Blind review context wraps diff strictly in UNTRUSTED_DIFF tags.
	pkt := handoff.FormatUntrustedReviewContext(st, []contracts.ArtifactPatchHandoff{goodHandoff}, 42)
	if !strings.Contains(pkt, "<UNTRUSTED_DIFF") || !strings.Contains(pkt, digest) {
		t.Fatalf("expected UNTRUSTED_DIFF framing in review packet:\n%s", pkt)
	}

	// Persist task + pending approval request.
	taskRec := contracts.TaskRecord{
		SchemaVersion:   contracts.SchemaTaskRecord,
		TaskID:          "tsk_hnd_1",
		ClientRequestID: "req-hnd-001",
		RepoPath:        repo,
		RepoRootID:      "repo_hnd_1",
		BaseRev:         baseRev,
		Status:          contracts.TaskHandoffPending,
		StageOrder:      []string{"stg_impl"},
		Stages: map[string]contracts.StageRecord{
			"stg_impl": {
				StageID:   "stg_impl",
				StageKind: contracts.StageImplement,
				Status:    contracts.StageVerifiedPass,
				WorkerIDs: []string{"w1"},
				Handoffs:  []contracts.ArtifactPatchHandoff{goodHandoff},
			},
		},
		CreatedAtUTC: time.Now().UTC().Format(time.RFC3339),
	}
	if _, _, err := st.SubmitTask(taskRec); err != nil {
		t.Fatal(err)
	}
	apr, err := handoff.CreateIntegrationApproval(st, taskRec.TaskID, "w1", digest, "Apply added.txt", time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	// Reject forged worker/llm_session approval & wrong diff_hash.
	if _, _, err := handoff.ResolveIntegrationApproval(st, redact.NewScrubber(), taskRec, apr.ApprovalID, digest, true, "llm_session", ""); err == nil {
		t.Fatalf("expected non-human approval rejection")
	}
	if _, _, err := handoff.ResolveIntegrationApproval(st, redact.NewScrubber(), taskRec, apr.ApprovalID, "sha256:wrong", true, "human_cli", ""); err == nil {
		t.Fatalf("expected diff_hash mismatch rejection")
	}

	// Explicit human approval applies cleanly to isolated staging branch delegate/integrated/tsk_hnd_1!
	resolvedApr, completedTask, err := handoff.ResolveIntegrationApproval(st, redact.NewScrubber(), taskRec, apr.ApprovalID, digest, true, "human_cli", "")
	if err != nil || resolvedApr.Resolution != "approved" || completedTask.Status != contracts.TaskCompleted {
		t.Fatalf("expected successful integration approval, err=%v status=%s", err, completedTask.Status)
	}
	if completedTask.IntegrationBranch != "delegate/integrated/tsk_hnd_1" {
		t.Fatalf("unexpected integration branch: %s", completedTask.IntegrationBranch)
	}
	showOut, err := exec.Command("git", "-C", repo, "show", completedTask.IntegrationBranch+":added.txt").Output()
	if err != nil || strings.TrimSpace(string(showOut)) != "hello phase 5" {
		t.Fatalf("expected integrated file on staging branch, err=%v out=%q", err, string(showOut))
	}
	// Caller working tree remains untouched at baseRev.
	if _, err := os.Stat(filepath.Join(repo, "added.txt")); err == nil {
		t.Fatalf("user checked-out working tree should remain clean until user merges staging branch")
	}
}

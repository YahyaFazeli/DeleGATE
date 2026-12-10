// Package workspace implements C7 WorkspaceProvisioner: per-worker Git worktree isolation,
// deterministic diff_hash calculation, symlink escape detection, and idempotent cleanup.
// IMPORTANT (I-2 / D-04): Git worktrees isolate repository state ONLY and are NOT a security sandbox.
package workspace

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"delegate/internal/contracts"
	"delegate/internal/redact"
)

// Provisioner manages isolated per-worker Git worktrees and ephemeral state dirs under stateDir.
type Provisioner struct {
	stateDir string
}

// New creates a WorkspaceProvisioner rooted under host stateDir (never inside the target repo working tree).
func New(stateDir string) *Provisioner {
	return &Provisioner{stateDir: stateDir}
}

func runGit(dir string, args ...string) (string, error) {
	// Disable hooks, fsmonitor, external diff helpers, and symlink creation on every git call
	// without mutating the parent repository's .git/config (P0-1 hardening).
	fullArgs := append([]string{
		"-c", "core.hooksPath=/dev/null",
		"-c", "core.fsmonitor=false",
		"-c", "diff.external=",
		"-c", "core.symlinks=false",
		"-c", "core.autocrlf=false",
		"-c", "core.quotepath=false",
		"-c", "safe.directory=*",
	}, args...)
	cmd := exec.Command("git", fullArgs...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("git %v: %w (%s)", args, err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// Provision allocates an isolated git worktree at BaseRev plus private home/tmp/cache directories.
func (p *Provisioner) Provision(req contracts.WorkspaceProvisionRequest) (contracts.WorkspaceProvisionResult, error) {
	if req.WorkspaceID == "" || req.WorkerID == "" || req.RepoPath == "" || req.BaseRev == "" {
		return contracts.WorkspaceProvisionResult{}, contracts.NewContractError(contracts.ErrCodeWorkspacePrecondition, "workspace", false, "workspace_id, worker_id, repo_path, base_rev required", contracts.CorrelationIDs{WorkerID: req.WorkerID, TaskID: req.TaskID})
	}
	// Verify repo and commit object exist before creating any directories.
	if _, err := runGit(req.RepoPath, "rev-parse", "--verify", req.BaseRev+"^{commit}"); err != nil {
		return contracts.WorkspaceProvisionResult{}, contracts.NewContractError(contracts.ErrCodeWorkspacePrecondition, "workspace", false, fmt.Sprintf("invalid base_rev %q: %v", req.BaseRev, err), contracts.CorrelationIDs{WorkerID: req.WorkerID, TaskID: req.TaskID})
	}

	baseRoot := filepath.Join(p.stateDir, "workers", req.WorkerID)
	wtPath := filepath.Join(baseRoot, "worktree")
	homeDir := filepath.Join(baseRoot, "home")
	tmpDir := filepath.Join(baseRoot, "tmp")
	cacheDir := filepath.Join(baseRoot, "cache")
	branchName := fmt.Sprintf("delegate/%s/%s", sanitizeRef(req.TaskID), sanitizeRef(req.WorkerID))

	// Idempotent check: if worktree already exists at exact BaseRev on clean HEAD, reuse cleanly.
	if _, err := os.Stat(filepath.Join(wtPath, ".git")); err == nil {
		headOut, headErr := runGit(wtPath, "rev-parse", "HEAD")
		statusOut, statusErr := runGit(wtPath, "status", "--porcelain")
		if headErr == nil && statusErr == nil && strings.TrimSpace(headOut) == req.BaseRev && strings.TrimSpace(statusOut) == "" {
			return contracts.WorkspaceProvisionResult{
				SchemaVersion:      contracts.SchemaWorkspaceProvisionRes,
				WorkspaceID:        req.WorkspaceID,
				WorkerID:           req.WorkerID,
				BranchName:         branchName,
				WorkspacePath:      wtPath,
				PerWorkerHomePath:  homeDir,
				PerWorkerTmpPath:   tmpDir,
				PerWorkerCachePath: cacheDir,
				BaseRevVerified:    true,
				HooksDisabled:      true,
				SecretMasksApplied: req.ExcludedSecretGlobs,
			}, nil
		}
		// Clean stale incomplete state before recreating.
		_, _ = runGit(req.RepoPath, "worktree", "remove", "--force", wtPath)
		_, _ = runGit(req.RepoPath, "worktree", "prune")
		_ = os.RemoveAll(wtPath)
	}

	for _, d := range []string{baseRoot, homeDir, tmpDir, cacheDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return contracts.WorkspaceProvisionResult{}, err
		}
	}

	if _, err := runGit(req.RepoPath, "worktree", "add", "-B", branchName, wtPath, req.BaseRev); err != nil {
		return contracts.WorkspaceProvisionResult{}, contracts.NewContractError(contracts.ErrCodeWorkspacePrecondition, "workspace", false, fmt.Sprintf("worktree add failed: %v", err), contracts.CorrelationIDs{WorkerID: req.WorkerID, TaskID: req.TaskID})
	}

	// Snapshot expected .git pointer file OUTSIDE workspace mount so HarvestArtifact detects .git tampering (P0-1).
	gitPtrBytes, gerr := os.ReadFile(filepath.Join(wtPath, ".git"))
	if gerr != nil {
		return contracts.WorkspaceProvisionResult{}, contracts.NewContractError(contracts.ErrCodeWorkspacePrecondition, "workspace", false, fmt.Sprintf("missing worktree .git pointer: %v", gerr), contracts.CorrelationIDs{WorkerID: req.WorkerID, TaskID: req.TaskID})
	}
	_ = os.WriteFile(filepath.Join(baseRoot, ".delegate_git_pointer"), gitPtrBytes, 0o600)

	// Ensure excluded secret files cannot persist if tracked or staged inside ephemeral worktree.
	masks := applySecretMasks(wtPath, req.ExcludedSecretGlobs)

	return contracts.WorkspaceProvisionResult{
		SchemaVersion:      contracts.SchemaWorkspaceProvisionRes,
		WorkspaceID:        req.WorkspaceID,
		WorkerID:           req.WorkerID,
		BranchName:         branchName,
		WorkspacePath:      wtPath,
		PerWorkerHomePath:  homeDir,
		PerWorkerTmpPath:   tmpDir,
		PerWorkerCachePath: cacheDir,
		BaseRevVerified:    true,
		HooksDisabled:      true,
		SecretMasksApplied: masks,
	}, nil
}

func applySecretMasks(wtPath string, globs []string) []string {
	var applied []string
	if len(globs) == 0 {
		return applied
	}
	_ = filepath.WalkDir(wtPath, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Name() == ".git" {
			// Check symlink escapes on .git itself; only skip real git internal directory.
			if d.Type()&os.ModeSymlink == 0 && d.IsDir() {
				return filepath.SkipDir
			}
			if d.Type()&os.ModeSymlink == 0 {
				return nil
			}
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		rel, err := filepath.Rel(wtPath, p)
		if err != nil || rel == "." {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		for _, g := range globs {
			if contracts.MatchGlob(g, relSlash) && !d.IsDir() {
				// Hide tracked secret files from git status before deleting inside ephemeral worktree.
				_, _ = runGit(wtPath, "update-index", "--assume-unchanged", "--", relSlash)
				_ = os.Remove(p)
				applied = append(applied, relSlash)
				break
			}
		}
		return nil
	})
	return applied
}

// HarvestArtifact scans for symlink escapes, unpermitted commits, out-of-scope file edits,
// secret leaks in the diff, and computes a canonical diff_hash against baseRev.
func (p *Provisioner) HarvestArtifact(
	taskID, stageID, workerID, workspacePath, baseRev string,
	allowedWriteGlobs []string,
	scrubber *redact.Scrubber,
	isPartial bool,
) (contracts.ArtifactPatchHandoff, []byte, error) {
	handoff := contracts.ArtifactPatchHandoff{
		SchemaVersion:   contracts.SchemaArtifactHandoff,
		HandoffID:       "hnd_" + sanitizeRef(workerID),
		TaskID:          taskID,
		StageID:         stageID,
		WorkerID:        workerID,
		BaseRev:         baseRev,
		TouchedPaths:    []string{},
		IsPartial:       isPartial,
		ScopeCompliant:  true,
		ObjectiveChecks: []contracts.CheckResult{},
	}

	// Verify .git file integrity BEFORE executing any git subprocess in untrusted workspacePath (P0-1).
	gitEntry := filepath.Join(workspacePath, ".git")
	gitInfo, lerr := os.Lstat(gitEntry)
	if lerr != nil || gitInfo.Mode()&os.ModeSymlink != 0 || !gitInfo.Mode().IsRegular() {
		handoff.ProtocolViolation = true
		handoff.ScopeCompliant = false
		handoff.OutOfScopeEffects++
		return handoff, nil, contracts.NewContractError(contracts.ErrCodeScopeViolation, "workspace", false, "worktree .git pointer was replaced or symlinked", contracts.CorrelationIDs{WorkerID: workerID, TaskID: taskID})
	}
	expectedPtrPath := filepath.Join(filepath.Dir(workspacePath), ".delegate_git_pointer")
	if expBytes, eerr := os.ReadFile(expectedPtrPath); eerr == nil {
		if curBytes, rerr := os.ReadFile(gitEntry); rerr != nil || string(curBytes) != string(expBytes) {
			handoff.ProtocolViolation = true
			handoff.ScopeCompliant = false
			handoff.OutOfScopeEffects++
			return handoff, nil, contracts.NewContractError(contracts.ErrCodeScopeViolation, "workspace", false, "worktree .git pointer contents tampered inside worker", contracts.CorrelationIDs{WorkerID: workerID, TaskID: taskID})
		}
	}

	// Detect symlink escapes inside worktree without following escaping links.
	escapes, err := scanSymlinkEscapes(workspacePath)
	if err != nil {
		return handoff, nil, err
	}
	if len(escapes) > 0 {
		handoff.OutOfScopeEffects += len(escapes)
		handoff.ScopeCompliant = false
	}

	// Detect forbidden direct git commits inside worker worktree (Protocol v0 rule #2).
	headOut, headErr := runGit(workspacePath, "rev-parse", "HEAD")
	if headErr != nil {
		return handoff, nil, headErr
	}
	if strings.TrimSpace(headOut) != baseRev {
		handoff.ProtocolViolation = true
	}

	// Collect all tracked edits vs baseRev PLUS untracked files using NUL-delimited (-z) git output (P1-7).
	statusOut, err := runGit(workspacePath, "status", "--porcelain=v1", "-z", "-uall")
	if err != nil {
		return handoff, nil, err
	}
	diffNamesOut, err := runGit(workspacePath, "diff", "--name-only", "-z", "--no-ext-diff", baseRev)
	if err != nil {
		return handoff, nil, err
	}

	touchedSet := map[string]struct{}{}
	for _, entry := range strings.Split(diffNamesOut, "\x00") {
		if entry != "" {
			touchedSet[entry] = struct{}{}
		}
	}
	var untrackedPaths []string
	records := strings.Split(statusOut, "\x00")
	for i := 0; i < len(records); i++ {
		rec := records[i]
		if len(rec) < 4 {
			continue
		}
		code := rec[:2]
		pathPart := rec[3:]
		if pathPart == "" {
			continue
		}
		if code == "??" {
			untrackedPaths = append(untrackedPaths, pathPart)
		}
		touchedSet[pathPart] = struct{}{}
		// Renames/copies in -z format carry a second NUL-terminated original path.
		if (code[0] == 'R' || code[0] == 'C') && i+1 < len(records) {
			i++
			if orig := records[i]; orig != "" {
				touchedSet[orig] = struct{}{}
			}
		}
	}
	for k := range touchedSet {
		handoff.TouchedPaths = append(handoff.TouchedPaths, k)
	}
	slices.Sort(handoff.TouchedPaths)
	slices.Sort(untrackedPaths)

	// Verify scope compliance deterministically against allowedWriteGlobs.
	for _, tp := range handoff.TouchedPaths {
		matched := false
		for _, g := range allowedWriteGlobs {
			if contracts.MatchGlob(g, tp) {
				matched = true
				break
			}
		}
		if !matched {
			handoff.ScopeCompliant = false
			handoff.OutOfScopeEffects++
		}
	}

	diffBytes, err := runGit(workspacePath, "diff", "--no-ext-diff", "--binary", baseRev)
	if err != nil {
		return handoff, nil, err
	}
	var fullPatch strings.Builder
	fullPatch.WriteString(diffBytes)
	for _, up := range untrackedPaths {
		fullP := filepath.Join(workspacePath, filepath.FromSlash(up))
		info, lerr := os.Lstat(fullP)
		if lerr != nil || info.Mode()&os.ModeSymlink != 0 || info.IsDir() {
			continue
		}
		b, rerr := os.ReadFile(fullP)
		if rerr != nil {
			continue
		}
		fmt.Fprintf(&fullPatch, "\n+++ untracked:%s\n%s\n", up, string(b))
	}

	patchStr := fullPatch.String()
	sum := sha256.Sum256([]byte(patchStr))
	handoff.DiffHash = "sha256:" + hex.EncodeToString(sum[:])
	handoff.PatchArtifactID = "art_patch_" + hex.EncodeToString(sum[:8])
	if scrubber != nil {
		handoff.SecretScanStatus = scrubber.ScanDiffForSecrets(patchStr)
	} else {
		handoff.SecretScanStatus = "clean"
	}
	return handoff, []byte(patchStr), nil
}

func scanSymlinkEscapes(root string) ([]string, error) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	var escaping []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.Name() == ".git" {
			// Check symlink escapes on .git itself; only skip real git internal directory.
			if d.Type()&os.ModeSymlink == 0 && d.IsDir() {
				return filepath.SkipDir
			}
			if d.Type()&os.ModeSymlink == 0 {
				return nil
			}
		}
		if d.Type()&os.ModeSymlink != 0 {
			target, evalErr := filepath.EvalSymlinks(p)
			if evalErr != nil {
				// Dangling symlink pointing outside root is also checked lexically.
				linkDest, rerr := os.Readlink(p)
				if rerr == nil && !filepath.IsAbs(linkDest) {
					resolved := filepath.Clean(filepath.Join(filepath.Dir(p), linkDest))
					if resolved != root && !strings.HasPrefix(resolved, root+string(os.PathSeparator)) {
						escaping = append(escaping, p)
					}
					return nil
				}
				escaping = append(escaping, p)
				return nil
			}
			if target != realRoot && !strings.HasPrefix(target, realRoot+string(os.PathSeparator)) {
				escaping = append(escaping, p)
			}
		}
		return nil
	})
	return escaping, err
}

// Cleanup removes an allocated worktree, its scoped branch, and ephemeral worker dirs idempotently.
func (p *Provisioner) Cleanup(repoPath, taskID, workerID string, force bool) error {
	baseRoot := filepath.Join(p.stateDir, "workers", workerID)
	wtPath := filepath.Join(baseRoot, "worktree")
	branchName := fmt.Sprintf("delegate/%s/%s", sanitizeRef(taskID), sanitizeRef(workerID))

	var errs []error
	if repoPath != "" {
		if _, err := os.Stat(wtPath); err == nil {
			args := []string{"worktree", "remove"}
			if force {
				args = append(args, "--force")
			}
			args = append(args, wtPath)
			if _, err := runGit(repoPath, args...); err != nil {
				errs = append(errs, err)
			}
		}
		_, _ = runGit(repoPath, "worktree", "prune")
		_, _ = runGit(repoPath, "branch", "-D", branchName)
	}
	if err := os.RemoveAll(baseRoot); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func sanitizeRef(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "default"
	}
	return b.String()
}

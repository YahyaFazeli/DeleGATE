# Contract 05: Workspace Provision/Cleanup & Artifact/Patch Handoff

- **`schema_version`:** `"delegate.workspace_provision.v1"`, `"delegate.workspace_cleanup.v1"`, `"delegate.artifact_handoff.v1"`
- **Owners:** `WorkspaceProvisioner (C7)` & `Artifact & Patch Manager (C10)` (`I-2`: repository isolation only, never execution sandboxing)

---

## 1. Specification: `WorkspaceProvisionRequest / Result v1` & Cleanup

### `WorkspaceProvisionRequest v1` Fields
| Field | Req? | Type | Description |
|---|---|---|---|
| `schema_version` | Req | `string` | `"delegate.workspace_provision.v1"` |
| `workspace_id` | Req | `string (ULID)` | Unique per `worker_id` |
| `worker_id` | Req | `string (ULID)` | Owning worker |
| `repo_root_id` | Req | `string` | Target repository ID |
| `base_rev` | Req | `string (40-hex)` | Starting commit SHA |
| `isolation_mode` | Req | `enum` | `"git_worktree_rw"` \| `"git_worktree_ro"` \| `"full_clone_rw"` |
| `disable_repo_git_hooks` | Req | `bool` | **Must default `true`** (`core.hooksPath=/dev/null`, `TH-04`) |
| `excluded_secret_globs` | Req | `array<string>` | Default `[".env*", "**/*.pem", "**/*.key"]` masked from worker copy/mount |
| `hydrate_include_manifest` | Opt | `string \| null` | Explicit allowlisted `.worktreeinclude` path if permitted by policy (`V-05`) |

### `WorkspaceProvisionResult v1` & `WorkspaceCleanupRequest v1`
- **`Result` Required:** `workspace_id`, `branch_name` (`delegate/<task_id>/<worker_id>`), `workspace_path`, `per_worker_tmp_path`, `per_worker_cache_path`, `base_rev_verified`, `hooks_disabled: true`, `secret_masks_applied[]`.
- **`Cleanup` Required:** `workspace_id`, `preserve_partial_patch` (`bool`), `force_worktree_prune` (`bool`).

---

## 2. Specification: `ArtifactPatchHandoff v1` (`EV-15` `diff_hash`-Bound)

Constructed **deterministically** by `C7`/`C10` post-reap before `C12` objective verification or review:

### Required Fields
| Field | Type | Constraints |
|---|---|---|
| `schema_version` | `string` | `"delegate.artifact_handoff.v1"` |
| `handoff_id` | `string (ULID)` | Unique handoff identifier |
| `task_id` / `stage_id` / `worker_id` | `string` | Full correlation |
| `base_rev` | `string (40-hex)` | Verified equal to `TaskSpec.base_rev` |
| `diff_hash` | `string (sha256:...)` | SHA-256 over canonical `git diff base_rev` + untracked file blobs (binds review & approval `EV-15`) |
| `patch_artifact_id` | `string` | Content-addressed artifact ref in `C10` |
| `touched_paths` | `array<string>` | Actual paths modified/created/deleted computed directly by `git` (never agent self-report) |
| `scope_compliant` | `bool` | Deterministic check: every `path ∈ touched_paths` matches `allowed_write_globs` |
| `secret_scan_status` | `enum` | `"clean"` \| `"flagged_blocked"` \| `"skipped_policy"` (`Q-15`) |
| `is_partial` | `bool` | `true` if captured from timeout/cancel/lost worker (`AC-7`) |
| `objective_checks` | `array<CheckResult>` | Authoritative `build`/`test`/`lint` statuses run by `C12` (`not_run` \| `passed` \| `failed`) |

### Optional Fields
- `approval_id` (`string | null`), `target_integration_branch` (`string | null`), `reviewer_adjudication_id` (`string | null`).

---

## 3. Validation, Error Behavior & Untrusted Boundary

- **Fail-Closed Conditions:**
  - `base_rev` missing or dirty worktree creation collision -> `E_WORKSPACE_PRECONDITION`.
  - Worker committed directly (`HEAD != base_rev`) -> `C7` detects unpermitted git mutation (`protocol_violation` warning, diffs from `base_rev` regardless, never auto-pushes).
  - `scope_compliant == false` -> blocks stage promotion deterministically (`E_SCOPE_VIOLATION`, `AC-4`).
  - `diff_hash` mismatch at review/integration time -> `E_DIFF_HASH_MISMATCH` (`TH-07`).
- **Idempotency:** Retrying `provision(workspace_id)` for an already-created clean `workspace_id` returns the existing `WorkspaceProvisionResult` or cleans stale incomplete state before recreation.
- **Never Trust From Agent:** `touched_paths` and `agent_reported_success` reported by an agent are **ignored** for handoff; only `C7` `git diff` output and `C12` objective checks govern promotion.

---

## 4. Synthetic Example (`ArtifactPatchHandoff v1`)

```json
{
  "schema_version": "delegate.artifact_handoff.v1",
  "handoff_id": "01JH1B9H000000000000000001",
  "task_id": "01JH1A2B3C4D5E6F7G8H9J0K1L",
  "stage_id": "stg_impl",
  "worker_id": "01JH1A3W000000000000000001",
  "base_rev": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
  "diff_hash": "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
  "patch_artifact_id": "art_patch_01JH1B9P00001",
  "touched_paths": ["pkg/store/bucket.go", "pkg/store/bucket_test.go"],
  "scope_compliant": true,
  "secret_scan_status": "clean",
  "is_partial": false,
  "objective_checks": [
    { "id": "unit_tests", "status": "passed", "exit_code": 0, "duration_ms": 1840 }
  ],
  "approval_id": null,
  "target_integration_branch": null
}
```

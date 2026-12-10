# Contract 02: Worker Start Request & Immutable Execution Context

- **`schema_version`:** `"delegate.worker_start_request.v1"` / `"delegate.execution_context.v1"`
- **Direction:** `Orchestrator Service (C2)` -> `Workspace (C7)` / `Isolation (C6)` / `AgentAdapter (C4)` / `Runtime (C5)`

---

## 1. Specification: `WorkerStartRequest v1`

Constructed strictly **after** `C3 PolicyService` commits an `ALLOW` `PolicyDecision` and `C13` grants a `QuotaPool` lease.

### Required Fields
| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | `"delegate.worker_start_request.v1"` |
| `attempt_idempotency_key` | `string` | `sha256(task_id + stage_id + subtask_id + attempt_seq + fingerprint_id + base_rev)` |
| `execution_context` | `ImmutableExecutionContext` | Frozen configuration snapshot (see §2) |
| `prompt_payload` | `WorkerPromptPayload` | Rendered task prompt + **Prompt-Delivered Worker Protocol v0 (`D-09`)** |
| `timeout_policy` | `TimeoutPolicy` | `{idle_timeout_sec, wall_timeout_sec, grace_kill_sec}` |
| `quota_lease_id` | `string` | Active `QuotaPool` lease token from `C13` |
| `policy_decision_id` | `string` | Authorizing `PolicyDecision` ID from `C3` |

---

## 2. Specification: `ImmutableExecutionContext v1`

Frozen at dispatch time and hashed into `RunRecord`; zero component downstream may mutate these fields.

### Required Fields
| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | `"delegate.execution_context.v1"` |
| `task_id` | `string (ULID)` | Parent task identity |
| `stage_id` | `string` | Parent stage identity |
| `subtask_id` | `string` | Target subtask (`"default"` if single) |
| `attempt_id` | `string` | Monotonic attempt ID |
| `worker_id` | `string (ULID)` | 1:1 unique DeleGATE worker identity |
| `base_rev` | `string (40-hex)` | Immutable starting Git commit |
| `fingerprint_id` | `string` | Target `ConfigurationFingerprint` SHA-256 |
| `requested_agent_id` | `string` | e.g., `"codex"`, `"agy"`, `"claude"` |
| `requested_model` | `string` | Model string or `"default"` |
| `requested_effort` | `string` | `"low"` \| `"medium"` \| `"high"` \| `"default"` |
| `execution_mode` | `enum` | `"headless"` \| `"interactive"` |
| `runtime_id` | `enum` | `"direct_subprocess"` \| `"herdr_core"` |
| `tier` | `enum` | `T0_READ_ONLY` \| `T1_WORKSPACE_WRITE` \| `T2_WORKSPACE_NET` \| `T3_ELEVATED` |
| `workspace_path` | `string` | Isolated per-worker worktree/repo mount path |
| `worker_home_dir` | `string` | Isolated per-worker config home (`CODEX_HOME`, `CLAUDE_CONFIG_DIR`, etc.) |
| `worker_tmp_dir` | `string` | Policy-designated writable temp dir (`TMPDIR`) |
| `worker_cache_dir` | `string` | Policy-designated writable cache dir (`XDG_CACHE_HOME`) |
| `allowed_write_globs` | `array<string>` | `[]` for T0; scoped globs for T1/T2 |
| `hermetic_extensions` | `bool` | `true` for unattended T0/T1 |
| `spawning_allowed` | `bool` | `false` by default |

### Optional Fields
| Field | Type | Default |
|---|---|---|
| `explicit_resume_session_id` | `string \| null` | `null` (must be explicit vendor ID if resuming; `--last` banned) |
| `proxy_socket_path` | `string \| null` | Host egress/credential proxy socket path |
| `output_schema_json` | `object \| null` | JSON Schema injected for worker result envelope |

---

## 3. Prompt-Delivered Worker Protocol v0 (`D-09`)

Clean-room synthesis of `amElnagdy/delegate-skills` (`delegate-relay.result.v1`) & `adversarial-peers`:
Injected into `prompt_payload.protocol_header` so workers behave consistently **without modifying user home agent configs**:
1. **Scope rule:** Only modify files matching `allowed_write_globs` (or zero writes if `T0_READ_ONLY`).
2. **Git rule:** **Never** run `git commit`, `git push`, `git reset`, `git checkout`, or mutate hooks/remotes; DeleGATE harvests the worktree diff atomically.
3. **Truthfulness rule:** Do not report tests as passing unless actually executed cleanly inside the envelope; DeleGATE independently verifies via `C12`.
4. **Structured result block:** Emit final JSON matching `WorkerProtocolResult v0` (`summary`, `files_modified[]`, `commands_run[]`, `unresolved_risks[]`). *(Note: parsed as untrusted claims only!)*

---

## 4. Validation, Error Behavior & Idempotency

- Missing `policy_decision_id` or expired `quota_lease_id` throws `E_UNBOUND_DISPATCH` immediately before `C7`/`C6` resource allocation.
- Re-sending the same `attempt_idempotency_key` returns `E_DUPLICATE_DISPATCH` while an active worker exists.
- **Never Trust From Agent:** Agents cannot alter `tier`, `workspace_path`, `base_rev`, or `allowed_write_globs` via any output JSON or environment mutation.

---

## 5. Synthetic Example (`WorkerStartRequest v1`)

```json
{
  "schema_version": "delegate.worker_start_request.v1",
  "attempt_idempotency_key": "sha256:4a7d1ed414474e4033ac29ccb8653d9b4a7d1ed414474e4033ac29ccb8653d9b",
  "policy_decision_id": "pol_01JH1A2P0000000000000001",
  "quota_lease_id": "qlease_01JH1A2Q0000000000000001",
  "timeout_policy": {
    "idle_timeout_sec": 180,
    "wall_timeout_sec": 600,
    "grace_kill_sec": 5
  },
  "execution_context": {
    "schema_version": "delegate.execution_context.v1",
    "task_id": "01JH1A2B3C4D5E6F7G8H9J0K1L",
    "stage_id": "stg_impl",
    "subtask_id": "sub_store",
    "attempt_id": "att_0001",
    "worker_id": "01JH1A3W000000000000000001",
    "base_rev": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
    "fingerprint_id": "fp_sha256_synthetic_codex_01740_t1",
    "requested_agent_id": "codex",
    "requested_model": "gpt-synthetic-codex",
    "requested_effort": "medium",
    "execution_mode": "headless",
    "runtime_id": "direct_subprocess",
    "tier": "T1_WORKSPACE_WRITE",
    "workspace_path": "/work/wt_01JH1A3W000000000000000001",
    "worker_home_dir": "/run/delegate/w_01/home",
    "worker_tmp_dir": "/run/delegate/w_01/tmp",
    "worker_cache_dir": "/run/delegate/w_01/cache",
    "allowed_write_globs": ["pkg/store/*.go"],
    "hermetic_extensions": true,
    "spawning_allowed": false,
    "explicit_resume_session_id": null,
    "proxy_socket_path": "/run/delegate/w_01/egress.sock",
    "output_schema_json": null
  },
  "prompt_payload": {
    "protocol_header": "[DELEGATE PROTOCOL v0] Modify only pkg/store/*.go. Do NOT git commit/push. Emit final summary JSON.",
    "task_instructions": "Fix off-by-one pagination offset calculation in pkg/store/bucket.go and add unit tests."
  }
}
```

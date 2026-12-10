# Contract 04: Runtime Adapter Spawn / Stream / Timeout / Cancel / Reap

- **`schema_version`:** `"delegate.runtime_spawn.v1"`, `"delegate.runtime_stream.v1"`, `"delegate.runtime_reap.v1"`
- **Owner:** `RuntimeAdapter & Process Supervisor (C5)` (`DirectSubprocess` & `HerdrCoreAdapter` — zero agent-CLI awareness `I-1`)

---

## 1. Operations & Interface Signatures

A `RuntimeAdapter` implements five deterministic lifecycle operations:
1. `capabilities() -> RuntimeCapabilities` (`supports_pty`, `supports_osc7501`, `supports_attach`, `max_sync_sec`)
2. `spawn(RuntimeSpawnRequest) -> RuntimeHandle`
3. `stream_events(RuntimeHandle) -> Iterator<RuntimeStreamEvent>`
4. `send_input(RuntimeHandle, bytes)` (valid only in supervised/interactive `SUSPENDED_APPROVAL` resume)
5. `cancel_and_reap(RuntimeCancelRequest) -> RuntimeReapResult`

---

## 2. Specification: `RuntimeSpawnRequest v1` & `RuntimeReapResult v1`

### `RuntimeSpawnRequest v1` Required Fields
| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | `"delegate.runtime_spawn.v1"` |
| `worker_id` | `string (ULID)` | DeleGATE correlation ID |
| `attempt_idempotency_key` | `string` | Prevents double-spawn on retry |
| `mode` | `enum` | `"headless"` \| `"interactive_pty"` |
| `wrapped_argv` | `array<string>` | Final executable command produced by **`C6 IsolationProvider.wrap(AgentInvocationSpec)`** |
| `working_dir` | `string` | Inside envelope |
| `scrubbed_env` | `map<string, string>` | Closed explicit environment (`env -i` baseline) |
| `stdin_bytes` | `string \| null` | Closed cleanly on EOF after write in `headless` mode |
| `timeout_policy` | `TimeoutPolicy` | `{idle_timeout_sec, wall_timeout_sec, grace_kill_sec}` |
| `herdr_opts` | `object \| null` | Optional label/pane metadata used **only** by `HerdrCoreAdapter` |

### `RuntimeStreamEvent v1` Fields
- Required: `schema_version`, `worker_id`, `seq`, `timestamp_utc`, `stream` (`"stdout"` \| `"stderr"` \| `"osc7501"` \| `"runtime_liveness"`), `chunk_text` (or `osc_state ∈ {"idle", "running", "needs_input", "blocked"}`).

### `RuntimeReapResult v1` Required Fields
| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | `"delegate.runtime_reap.v1"` |
| `worker_id` | `string` | Correlation ID |
| `runtime_id` | `string` | `"direct_subprocess"` \| `"herdr_core"` |
| `os_identity` | `object` | `{pid, pgid, cgroup_id, container_id, pane_id, host_boot_id}` |
| `exit_reason` | `enum` | `"exited"` \| `"idle_timeout"` \| `"wall_timeout"` \| `"cancelled"` \| `"runtime_lost"` |
| `raw_exit_code` | `int \| null` | POSIX exit code if `"exited"`, else `null` |
| `surviving_descendants` | `int` | Verified `0` after `PGID`/cgroup sweep (`> 0` triggers `E_ORPHAN_PROCESS_SURVIVED` security alert) |
| `duration_ms` | `int` | Monotonic elapsed runtime ms |

---

## 3. Validation, Error Behavior & Herdr Parity (`AC-6`, `A-03`)

- **Timeout Ceiling Guard (`EV-11`):** Because `herdr-core` `hc exec` caps synchronous waits at `600s`, `HerdrCoreAdapter` MUST automatically map tasks with `wall_timeout_sec > 600` (or all background dispatches) to `hc run --bg` + `hc wait`/event streaming (`V-04`), or reject upfront cleanly if unsupported (`E_RUNTIME_TIMEOUT_CAP`).
- **Config-Dir Fault Isolation (`EV-09`):** If `HerdrCoreAdapter` cannot access its daemon socket or writable config dir, it emits `E_RUNTIME_UNAVAILABLE` rather than mutating global user config.
- **Process-Group Cleanup Invariant:** Cancelling or timing out a worker MUST attempt `SIGTERM` to the entire process group / container followed after `grace_kill_sec` by `SIGKILL`, returning `surviving_descendants == 0`.
- **Never Trust From Runtime/Agent:** `osc7501` states (`needs_input`, `idle`) are **liveness hints only**, never proof of policy compliance or task success.

---

## 4. Synthetic Examples (`DirectSubprocess` Spawn & Reap)

```json
{
  "schema_version": "delegate.runtime_spawn.v1",
  "worker_id": "01JH1A3W000000000000000001",
  "attempt_idempotency_key": "sha256:4a7d1ed414474e4033ac29ccb8653d9b4a7d1ed414474e4033ac29ccb8653d9b",
  "mode": "headless",
  "wrapped_argv": [
    "docker", "run", "--rm", "-i", "--network=none", "--read-only",
    "--mount", "type=bind,src=/work/wt_01,dst=/workspace",
    "delegate-worker-base:v1",
    "codex", "exec", "--json", "--ephemeral", "-"
  ],
  "working_dir": "/workspace",
  "scrubbed_env": {
    "PATH": "/usr/local/bin:/usr/bin:/bin",
    "CODEX_HOME": "/home/worker/.codex",
    "TMPDIR": "/tmp/worker"
  },
  "stdin_bytes": "[DELEGATE PROTOCOL v0] ...",
  "timeout_policy": {
    "idle_timeout_sec": 180,
    "wall_timeout_sec": 600,
    "grace_kill_sec": 5
  },
  "herdr_opts": null
}
```

```json
{
  "schema_version": "delegate.runtime_reap.v1",
  "worker_id": "01JH1A3W000000000000000001",
  "runtime_id": "direct_subprocess",
  "os_identity": {
    "pid": 48210,
    "pgid": 48210,
    "cgroup_id": "/user.slice/delegate-w_01.scope",
    "container_id": "syn9f8e7d6c5b4a",
    "pane_id": null,
    "host_boot_id": "boot_syn_11223344"
  },
  "exit_reason": "exited",
  "raw_exit_code": 0,
  "surviving_descendants": 0,
  "duration_ms": 43812
}
```

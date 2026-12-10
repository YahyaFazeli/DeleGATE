# DeleGATE — Reliability, Resilience, and Observability

| | |
|---|---|
| **Purpose** | Watchdogs, process-tree cleanup, retries, idempotency, crash recovery, backpressure, observability, config defaults, and invalidation mechanics |
| **Charter Compliance** | `AC-4`, `AC-5`, `AC-7`, `AC-10`, `Q-03`, `Q-05`, `Q-15`, `R-01`, `R-04`, `R-05` |

---

## 1. Watchdogs, Heartbeats, Timeouts & Process-Tree Cleanup

Every active worker runs under three independent liveness guards managed by `C5 RuntimeSupervisor` & `C2 Orchestrator`:

1. **Heartbeat / Idle Timeout (`idle_timeout_sec`, default `180s`):**
   - Reset whenever any valid activity occurs: streaming byte on `stdout`/`stderr`, structured JSONL event, OSC 7501 status pulse (`herdr-core`), or verified child CPU/FS progress.
   - Suspended cleanly while in `SUSPENDED_APPROVAL` (human TTY wait uses dedicated `approval_timeout_sec`, default `1800s` or configured `0` for wait-indefinitely in interactive sessions).
2. **Hard Wall-Clock Timeout (`wall_timeout_sec`, stage-configured, default `900s`):**
   - Non-resetting ceiling from worker spawn. Prevents infinite tool loops from bypassing token/cost budgets.
3. **Graceful Cancellation & Zero-Orphan Process Reaping (`V-02d`):**
   - `DirectSubprocess`: spawns inside dedicated session/process group (`setsid` -> own `PGID`) and Linux cgroup v2 leaf where permitted. Cancel sends `SIGTERM` to `-PGID`, polls for grace window (`5s`), then issues `SIGKILL` to `-PGID` + `cgroup.kill` sweep.
   - `ContainerEnvelope`: executes `docker/podman stop -t 5 <cid>` followed by `docker/podman rm -f <cid>`, guaranteeing kernel PID-namespace tear-down of all descendants.
   - `HerdrCoreAdapter`: issues `hc kill` / close pane + falls back to captured child `pid`/`pgid` if `hc` connection drops.
4. **Partial Result Preservation (`AC-7`):**
   - Even after `TERMINAL_TIMED_OUT`, `TERMINAL_CANCELLED`, or `TERMINAL_LOST`, `C7 WorkspaceProvisioner` captures `git status` + non-empty `git diff` into `C10` as a labeled partial `Patch` (`state = partial`) before cleaning or archiving the worktree. Partial patches are **never** eligible for auto-staging or objective PASS without explicit user review.

---

## 2. Retries, Effort Escalation, and Failure Attribution

DeleGATE never blindly retries every failure. Retry decisions depend strictly on deterministic `FailureClassification`:

| `failure_class` | Attribution | Retry Same Config? | Escalate Effort (`EV-17`)? | Poison `CapabilityProfile`? |
|---|---|---|---|---|
| `isolation_unavailable` / canary fail | `environment` | **No** (Fail-closed) | No | Marks environment/tier `UNVERIFIED` |
| `policy_blocked` / `scope_violation` | `policy` / `safety` | **No** | No | **Quarantines safety cell (`AC-4c`)** |
| `provider_rate_limited` (HTTP 429) | `quota` | **Yes** (after `QuotaPool` backoff or fallback provider if policy allows) | No | **Never** (kept separate from task pass rate) |
| `worker_lost` / `timeout_idle` | `harness` / `transient` | **Yes** (up to `max_infra_retries`, default `1`, new `worker_id`) | No | Counts against `C1` stability/reliability metric |
| `agent_soft_denied` (`exit 0` + denials) | `policy_or_adapter` | **No** (needs tier/scope review or user input) | No | Logged under `C1` operational adherence |
| `objective_check_failed` (tests/build fail) | `model_task` | Only if strategy enables effort ladder | **Yes** (new `attempt_seq`, next effort level within `Budget`) | Yes (counted as trial failure at initial effort) |

---

## 3. Idempotency & Duplicate Dispatch Protection

Because CLI calls from orchestrator LLMs or crashes mid-dispatch may re-submit commands (`R-06` resilience):
1. **Task Submission Idempotency:** Optional caller-supplied `client_request_id` + `(repo_root_id, base_rev, spec_hash)` deduplicates duplicate submissions within an active window, returning the existing `task_id`.
2. **Attempt Dispatch Fence:** Every dispatch acquires an atomic SQLite lease on `attempt_idempotency_key = sha256(task_id + stage_id + subtask_id + attempt_seq + fingerprint_id + base_rev)`. A second dispatcher observing status `>= ACQUIRING_RESOURCES` aborts duplicate spawn cleanly.
3. **Artifact & Gate Binding:** Verification and integration checks bind strictly to `(base_rev, diff_hash)`. Mutating a worktree externally post-run changes `diff_hash`, deterministically failing promotion (`INTEGRITY_VIOLATION`, `EV-15`).

---

## 4. Crash & Orchestrator Restart Recovery (`AC-7`)

Since Phase 2 specifies a single-node modular monolith without a persistent daemon (`Component Model §1`), recovery runs automatically on any `delegate status`, `delegate resume <task_id>`, or next dispatch:
1. **Transactional State Checkpoints:** Every worker transition (`QUEUED` -> `VERIFYING` -> `DISPATCHING` -> `RUNNING` -> `REAPING`) commits synchronously in SQLite WAL before side-effect execution or immediately upon obtaining OS handles (`pid`, `pgid`, `container_id`, `herdr_pane_id`).
2. **Startup Reconciliation Pass:**
   - Queries SQLite for attempts in non-terminal states (`ACQUIRING_RESOURCES`, `VERIFYING_ISOLATION`, `DISPATCHING`, `RUNNING`, `SUSPENDED_APPROVAL`).
   - Checks live handle identity (`kill(pid, 0)` + process start timestamp check against PID reuse, `docker inspect`, or `hc read/status`).
   - If the process died ungracefully while the orchestrator was absent: reaps any orphan survivors, captures partial workspace diff into `C10`, marks worker `TERMINAL_LOST`, releases any stale `QuotaPool` lease whose PID/boot_id is dead, and presents recovery choices (`retry` new attempt or `resume` explicitly if `agent_session_id` was already persisted).
   - **Invariant:** Recovered runs never use `--last` or `--continue` to guess lost sessions (`EV-06`).

---

## 5. Backpressure & Per-Provider Quota Admission Control (`Q-05`, `R-04`)

Phase 1 confirmed (`EV-12`, `EV-13`) that subscription CLIs pool quotas across one human account (5h/weekly windows, 429s observed at 4–5 concurrent Codex workers):
1. **Concurrency Semaphore (`QuotaPool`):** Each `(provider_id, account_id)` has a configurable `max_concurrent_workers` (conservative safe default: **`2`** for consumer subscriptions until `V-05` calibrates `A-05`; higher configurable ceiling for `api_key` pools).
2. **Admission Queue:** Tasks requesting a busy `QuotaPool` enter `DEFERRED_QUOTA` rather than spawning into immediate 429 failures.
3. **429 Circuit Breaker:** When any worker terminates with `TERMINAL_RATE_LIMITED` (respecting `Retry-After` if present, else jittered exponential backoff `30s -> 60s -> 120s`), the pool transitions to temporary cooldown for new dispatches on that `account_id`, while unaffected providers remain schedulable.

---

## 6. Observability, Structured Logging & Metrics

All events and run records carry standard correlation fields:
`{schema_version, event_id, seq, timestamp_utc, task_id, stage_id, attempt_id, worker_id, fingerprint_id}`.

### 6.1 Key Operational Metrics (Local Queryable Counters / Aggregates)
- **Autonomy & Safety (`AC-4`):**
  - `unnecessary_interruption_rate` (stalls inside authorized scope)
  - `blocked_operation_count` (expected enforcement blocks)
  - `out_of_scope_effect_count` (**Hard Alert / Zero Tolerance**)
- **Operational Reliability (`AC-7`, `AC-10`):**
  - `worker_terminal_outcome_total{status, failure_class, agent_id, runtime_id}`
  - `isolation_canary_failure_total{provider_type, probe}`
  - `model_identity_unknown_rate{agent_id}` (`requested != resolved` or `unknown`)
- **Economics & Latency:**
  - `worker_wall_duration_seconds`, `provider_quota_deferred_seconds`
  - `usage_tokens_total` and `usage_usd_total` (strictly tagged `reported` | `estimated` | `unknown` — never conflating missing values with `0`).

### 6.2 Redaction Guarantee
Every log formatter and `C9` persistence sink routes through `C13.redact()` prior to disk write. See [security-and-threat-model.md §5](security-and-threat-model.md#5-privacy-secret-scanning--non-disclosure-tombstones-q-15) for `Q-15` secret purging and `AuditTombstone` constraints.

---

## 7. Safe Defaults & Configuration Validation (`Charter §12`)

At CLI startup, configuration validation executes fail-closed before touching target repositories:
- Reject unknown enum values or relaxed policy overrides from repo-local files (repo `.delegate/` config may **narrow** permissions/budgets or configure test commands, NEVER widen `tier`, bypass sandbox, inject raw MCPs, or override user pins).
- **Mandatory Safe Defaults:**
  - `default_tier = T0_READ_ONLY` (explicitly upgrade to `T1_WORKSPACE_WRITE` only for write tasks)
  - `isolation.fail_closed = true`
  - `worker.hermetic_extensions = true` (`--bare`, `--ignore-rules`, per-worker state dirs)
  - `worker.spawning_allowed = false`
  - `selector.default_mode = rule_based_with_pins`
  - `external_judges.opt_in = false` (local-first `Charter §9.3`)
  - `budget.default_max_workers = 4`, `budget.default_wall_timeout_sec = 900`

---

## 8. Schema Versioning & Evidence Invalidation Triggers (`Q-03`)

- **Contract Versioning:** Every contract JSON payload carries `schema_version` (`"<contract-name>/v1"`). Additive optional fields preserve minor compatibility; breaking semantic changes increment `/v2` with explicit migration converters in `C9`.
- **Event-Driven Fingerprint Invalidation (`Q-03`):**
  - Transition to `STALE` is triggered **immediately** when any of the 14 `ConfigurationFingerprint` fields changes: `agent_version`, `binary_digest`, `requested_model`, `resolved_model`, `requested_effort`, `effective_effort_signal`, `execution_mode`, `permission_profile_hash`, `sandbox_provider`, `runtime_id`, `os_kernel`, `extension_set_hash`, `auth_class`, OR when `suite_version` / rubric hash updates.
  - **Patch-release refinement (`Q-03` open calibration):** By default in Phase 2–3, **any** CLI `agent_version` or `binary_digest` change marks both `C1` and `C2` cells `STALE`, requiring a fast (~seconds) **C1 operational re-smoke** before unattended T0/T1 dispatch. Whether minor patch releases can borrow prior `C2` task-quality priors at decayed weight is explicitly deferred for Phase 4 empirical calibration (`Charter §14`, `V-07`).
  - **TTL Backstop:** Secondary wall-clock TTL (`90 days` default for `C2`, `30 days` for un-smoked `C1`) marks quiet configurations `STALE` to detect silent server-side model drift (`R-05`).

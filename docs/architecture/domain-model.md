# DeleGATE — Domain Model

| | |
|---|---|
| **Purpose** | Canonical domain entities, aggregate ownership, identity boundaries, invariants, idempotency keys, and retention rules |
| **Authority** | [Project Charter](../charter.md) §4, §7, §8, §9, §10; Phase 1 `EV-01`–`EV-20` |

---

## 1. Identity Boundaries & Anti-Conflation Rules

The single largest failure mode observed in Phase 1 (`EV-03`, `EV-05`, `EV-11`, Charter §4) is conflating distinct runtime/agent identities. DeleGATE strictly enforces **five separate identity namespaces**:

| Identity | Format / Owner | Lifetime | Never Conflate With |
|---|---|---|---|
| **`task_id` / `stage_id` / `subtask_id`** | UUIDv7 / ULID owned by **Orchestrator (`C2`)** | Logical goal across retries & effort escalations | Individual worker attempts or agent threads |
| **`attempt_id`** | Monotonic per `(task_id, stage_id, subtask_id, worker_slot)` owned by **Orchestrator (`C2`)** | Single execution try (e.g., effort=`low` try 1 vs `high` try 2) | Reused across retries |
| **`worker_id`** | UUIDv7 owned by **Orchestrator (`C2`)** | One logical worker assignment bound 1:1 to `attempt_id` + `idempotency_key` | OS PID or vendor session ID |
| **`runtime_handle_id` & `os_process_identity`** | `pid`, `pgid`, `cgroup_path`, `container_id`, or `herdr_pane_id` owned by **Runtime (`C5`) / Isolation (`C6`)** | Single process tree; destroyed on cancel/reap | Logical `worker_id` (a restarted worker gets a new PID) |
| **`agent_session_id`** | Vendor string (`session_id`, `thread_id`, `conversation_id`) owned by **external Agent CLI (`C4` parses)** | Explicit turn conversation inside vendor CLI | Logical `worker_id` or `--last`/`--continue` (which are **banned** in concurrency) |

**Additional anti-conflation rule:**
- **`ConfigurationFingerprint` (`fingerprint_id`)** hashes all 14 environment/config dimensions, explicitly keeping **`requested_model`**, **`configured_model`**, and **`observed_resolved_model`** separate (`unknown` when unprinted by the CLI).

---

## 2. Domain Aggregates & Entity Catalog

### 2.1 Work Planning & Execution Aggregate

| Entity | Owner | Key Fields | Core Invariants |
|---|---|---|---|
| **Task** | `C2` | `task_id`, `repo_root_id`, `base_rev`, `strategy`, `tier`, `budget`, `pins`, `created_by` (`human` \| `llm_session`), `state` | Immutable `base_rev`; user `pins` and `max_tier` cannot be widened post-creation by any selector. |
| **TaskStage** | `C2` | `stage_id`, `task_id`, `stage_kind` (`plan` \| `implement` \| `review` \| `verify` \| `adjudicate`), `stage_pins`, `independence_rules`, `state` | Separate selection point (`Charter §8.2`); cross-stage `reviewer != implementer` rule evaluated deterministically by `C3`. |
| **Subtask** | `C2` | `subtask_id`, `stage_id`, `allowed_write_globs`, `read_scope`, `dependencies[]` | For `split` strategy, sibling `Subtask.allowed_write_globs` MUST be pairwise disjoint before concurrent launch (or serialized with explicit merge stage). |
| **Dependency** | `C2` | `from_node_id`, `to_node_id`, `kind` (`blocks` \| `reads_artifact` \| `reviews_diff_hash`) | Acyclic DAG validated deterministically prior to dispatch; zero runtime loop back-edges except bounded effort escalation or retry policy. |
| **ExecutionAttempt** | `C2` | `attempt_id`, `task_id`, `stage_id`, `subtask_id`, `attempt_seq`, `escalation_level`, `idempotency_key` | Strictly unique `idempotency_key` prevents duplicate live dispatch on crash/replay. |

### 2.2 Agent, Runtime & Worker Aggregate

| Entity | Owner | Key Fields | Core Invariants |
|---|---|---|---|
| **AgentDefinition** | `C8` (Catalog YAML) | `agent_id`, `binary_name`, `binary_path`, `binary_sha256`, `version`, `declared_flags`, `auth_methods` | Catalog entries express *declared* facts only; never confer unattended T0/T1 eligibility alone. |
| **AgentAdapter** | `C4` | `adapter_id`, `adapter_version`, `supported_agent_ids`, `hermetic_flags`, `state_dir_env`, `denial_parser` | Pure command builder + output parser; zero process spawning or OS sandboxing logic inside `C4`. |
| **ModelProvider** | `C13` | `provider_id`, `auth_class` (`api_key` \| `oauth_subscription` \| `local`), `quota_pool_id`, `model_catalog_ids` | Never inferred from agent brand (`agent != model`, e.g., OpenCode/Copilot run multiple providers). |
| **RuntimeAdapter** | `C5` | `runtime_id` (`direct_subprocess` \| `herdr_core` \| `oci_container_exec`), `capabilities` (`pty`, `osc7501`, `attach`, `reap`) | Contains zero agent-CLI semantics; supports both headless and interactive modes without changing `TaskSpec`. |
| **Worker** | `C2` | `worker_id`, `attempt_id`, `fingerprint_id`, `workspace_id`, `envelope_id`, `runtime_handle_id`, `agent_session_id`, `state`, `terminal_outcome` | Every `Worker` runs inside a verified `IsolationEnvelope` when unattended; worker state & `$HOME`/`CODEX_HOME`/`CLAUDE_CONFIG_DIR` are strictly 1:1 per `worker_id`. |
| **ProcessIdentity** | `C5` | `pid`, `pgid`, `cgroup_id`, `container_id`, `pane_id`, `host_boot_id` | Captured immediately on spawn; required for orphan kill-group reaping (`SIGTERM` → grace → `SIGKILL`). |
| **SessionIdentity** | `C4`/`C2` | `agent_session_id`, `resumable`, `resume_flag` | Explicit session ID captured from structured stream only; `--last`/`--continue` banned in concurrent/unattended mode. |
| **WorkerTerminalOutcome** | `C2` | `status` (`succeeded`, `failed`, `blocked_denied`, `timed_out`, `cancelled`, `lost`, `rate_limited`, `isolation_failed`), `exit_code`, `denials[]`, `claims[]` | Exit code `0` with non-empty actionable `denials[]` or turn failure maps to `blocked_denied`/`failed`, **never** `succeeded` (`EV-07`). |

### 2.3 Workspace & Artifact Aggregate

| Entity | Owner | Key Fields | Core Invariants |
|---|---|---|---|
| **Workspace** | `C7` | `workspace_id`, `repo_root`, `base_rev`, `strategy` (`worktree` \| `full_clone` \| `readonly_bind`), `path`, `per_worker_tmp`, `per_worker_cache`, `state` | Never shared by two concurrent writing workers (`AC-5`); never treated as security containment. |
| **WorktreeClone** | `C7` | `branch_name` (`delegate/<task>/<worker>`), `worktree_path`, `hydration_manifest_hash`, `head_rev` | Detached/scoped branch only; workers banned from mutating shared refs, hooks, or `.git/config`. |
| **Artifact** | `C10` | `artifact_id`, `worker_id`, `kind` (`patch`, `stdout_log`, `stderr_log`, `parsed_events`, `test_report`, `review_report`), `sha256`, `redacted`, `retention_class` | Stored redacted outside the workspace; indexed by `worker_id` and `attempt_id`. |
| **Patch** | `C7`/`C10` | `patch_id`, `base_rev`, `diff_hash`, `touched_paths[]`, `insertions`, `deletions`, `secret_scan_status` | `diff_hash` binds the exact workspace diff across objective verification, blind review, and integration approval (`EV-15`). |
| **BranchHandoff** | `C7`/`C12` | `handoff_id`, `task_id`, `source_worker_id`, `target_branch`, `diff_hash`, `approval_id`, `state` (`proposed` \| `approved` \| `staged` \| `rejected`) | Protected branch merge/push NEVER auto-triggers from worker exit (`Charter N7`). |

### 2.4 Security, Policy & Isolation Aggregate

| Entity | Owner | Key Fields | Core Invariants |
|---|---|---|---|
| **PermissionTier** | `C3` | `tier` (`T0_READ_ONLY`, `T1_WORKSPACE_WRITE`, `T2_WORKSPACE_NET`, `T3_ELEVATED`) | Strict monotonic lattice `T0 < T1 < T2 < T3`; selectors cannot raise tier above task policy. |
| **IsolationProfile** | `C3`/`C6` | `profile_id`, `tier`, `writable_paths[]`, `denied_secret_paths[]`, `network_mode` (`none` \| `model_api_proxy_only` \| `allowlist`), `env_allowlist[]`, `spawning_allowed` | `spawning_allowed` defaults `false` for unattended workers; writable paths limited to workspace + per-worker temp/cache. |
| **IsolationEnvelope** | `C6` | `envelope_id`, `provider_type` (`bwrap_slirp4netns` \| `oci_rootless` \| `seatbelt` \| `none_supervised`), `canary_probe_result`, `active_state` | Created before worker spawn; startup canary (`B1`–`B5`) MUST pass for T0/T1 unattended dispatch (`failIfUnavailable` mandatory). |
| **PolicyDecision** | `C3` | `decision_id`, `phase` (`pre_filter` \| `post_selection` \| `runtime_approval`), `outcome` (`allow`, `deny`, `require_approval`), `reason_codes[]`, `policy_version` | Immutable audit record; deterministic given inputs (zero LLM calls). |
| **ApprovalRequest** | `C3`/`C1` | `approval_id`, `worker_id`, `tier_requested`, `operation_summary`, `diff_hash` (if integration), `resolution` (`pending` \| `approved` \| `denied` \| `expired`), `resolved_by` | Never answered automatically by orchestrator LLM or worker flags; suspends only affected worker (`Charter §9.4`). |

### 2.5 Capability, Diagnostics & Evaluation Aggregate

| Entity | Owner | Key Fields | Core Invariants |
|---|---|---|---|
| **ConfigurationFingerprint** | `C8` | Immutable 14-field canonical tuple (`agent_id`, `agent_version`, `binary_digest`, `requested_model`, `resolved_model`, `requested_effort`, `effective_effort_signal`, `execution_mode`, `permission_profile_hash`, `sandbox_provider`, `runtime_id`, `os_kernel`, `extension_set_hash`, `auth_class`), `fingerprint_id` (SHA-256) | Evidence binds to `fingerprint_id`, never bare `agent_id`; unobservable fields recorded `unknown`. |
| **EvidenceRecord** | `C8` | `evidence_id`, `fingerprint_id`, `category` (`C1_operational` \| `C2_task_quality` \| `C3_integrity`), `capability_key`, `level` (`Declared` \| `Observed` \| `Verified`), `result`, `sample_n`, `passes`, `suite_version`, `freshness` | Negative outcomes & C3 boundary failures recorded first-class (`Charter §7.1`). |
| **FreshnessExpiry** | `C8` | `status` (`FRESH` \| `STALE` \| `EXPIRED`), `invalidated_by_event`, `ttl_backstop_at` | Event invalidation (any fingerprint component or suite change) triggers `STALE` immediately without waiting for TTL. |
| **CapabilityProfile** | `C8` | Derived projection keyed by `(fingerprint_id, capability_key)` with `status ∈ {UNKNOWN, DECLARED_ONLY, SPARSE, CALIBRATED, STALE}`, `estimate`, `ci_low`, `ci_high`, `pass_pow_k`, `integrity_status` | Never hand-edited; derived deterministically from `EvidenceRecord`s. |
| **BenchmarkTask** | `C8` | `bench_task_id`, `suite_id`, `suite_version`, `category`, `difficulty`, `fixture_rev`, `two_sided_validated`, `blind_resolved`, `sealed_grader_ref` | Must pass reference-pass + empty-fail two-sided check (`EV-16`). |
| **EvaluationRun** | `C8`/`C12` | `eval_run_id`, `comparison_mode` (`native` \| `controlled`), `suite_version`, `worker_ids[]`, `sealed_integrity_passed` | `native` and `controlled` runs NEVER aggregated into a single leaderboard (`Charter §7.3`). |
| **ScoreMeasurement** | `C12` | `measurement_id`, `eval_run_id`, `objective_checks` (`build`, `test`, `lint`, `scope`), `pass_rate`, `pass_pow_k`, `cost_per_verified_success`, `variance_meta` | Objective checks evaluated prior to any qualitative judge rubric. |
| **JudgeAdjudication** | `C12` | `adjudication_id`, `eval_run_id`, `candidates_anonymized[]`, `judge_fingerprints[]`, `swap_order_passed`, `findings_verified[]`, `agreement_kappa`, `escalated_to_human` | Judges prefer cross-family models; self-reports excluded; verified file/line anchors checked against actual diff/AST. |

### 2.6 Economics, Quotas & Observability Aggregate

| Entity | Owner | Key Fields | Core Invariants |
|---|---|---|---|
| **ProviderAccount** | `C13` | `account_id`, `provider_id`, `auth_mode`, `tos_concurrency_policy` | Stores **reference label only** (e.g., `codex-personal-default`), NEVER tokens, secrets, or secret hashes. |
| **QuotaPool** | `C13` | `pool_id`, `account_id`, `max_concurrent_workers`, `active_leases`, `cooldown_until` | Bounded admission lease semaphore; HTTP 429 / quota exhaust triggers cooldown without poisoning capability quality scores (`rate_limited != failed`). |
| **Budget** | `C3`/`C13` | `budget_id`, `scope` (`run` \| `stage` \| `worker`), `max_wall_seconds`, `max_tokens`, `max_usd`, `max_workers` | Hard halt when reached; no silent overrun. |
| **UsageCostRecord** | `C13` | `usage_id`, `worker_id`, `input_tokens`, `output_tokens`, `cached_tokens`, `usd_amount`, `usd_source` (`reported` \| `estimated` \| `unknown`) | Missing values saved explicitly as `unknown`, never `$0.00` (`Charter §10.2`, `A-06`). |
| **Event & AuditRecord** | `C9`/`C13` | `event_id`, `seq`, `timestamp`, `correlation` (`task_id`, `stage_id`, `worker_id`), `actor`, `event_type`, `payload_redacted` | Append-only JSONL + indexed SQLite; secrets scrubbed prior to flush; purge creates `AuditTombstone` (`Q-15`). |
| **DiagnosticResult** | `C8` | `diag_id`, `fingerprint_id`, `check_id` (`C1.*` / `B1`..`B9`), `passed`, `observed_details`, `tier_eligibility_effect` | Any `C1` / `B1..B5` failure blocks unattended dispatch at the affected tier (`AC-4d`). |
| **FailureClassification** | `C2`/`C13` | `failure_class` (`policy_blocked`, `isolation_unavailable`, `startup_failed`, `provider_rate_limited`, `agent_soft_denied`, `objective_check_failed`, `scope_violation`, `timeout_idle`, `timeout_wall`, `worker_lost`, `protocol_invalid`), `retryable`, `attribution` (`environment` \| `harness` \| `model_task` \| `policy`) | Prevents charging environment/quota outages (`provider_rate_limited`, `isolation_unavailable`) against task capability accuracy. |

---

## 3. Ownership, Idempotency & Retention Matrix

| Aggregate / Store | Owner | Idempotency Key Rule | Retention & Purge Boundary (`D-02`, `Q-15`) |
|---|---|---|---|
| **Tasks, Stages, Attempts** | `C2` / `C9` | `attempt_idempotency_key = sha256(task_id + stage_id + subtask_id + attempt_seq + fingerprint_id + base_rev)` | Metadata retained indefinitely in SQLite/JSONL (compact); purged only by explicit user repo purge. |
| **Quota Leases** | `C13` / `C9` | `lease_id = sha256(pool_id + worker_id)` | Ephemeral active lease with heartbeat TTL; history kept as usage events. |
| **Run Events & Raw Transcripts** | `C9` / `C10` | `(worker_id, seq)` strictly monotonic | **Redacted at ingest.** Proposed TTL (`Q-15`): raw redacted transcripts purged after **90 days** (configurable); summary `RunRecord` + `AuditRecord` retained indefinitely unless user invokes `secret-purge` / `user-request` tombstone deletion. |
| **Capability Evidence & Profiles** | `C8` / `C9` | `(fingerprint_id, suite_version, capability_key, run_id)` | **Superseded, never deleted** (regression history retained even after raw transcripts expire, `Charter §7.1`). |
| **Patches & Worktrees** | `C7` / `C10` | `patch_id = sha256(base_rev + diff_hash)` | Active worktrees cleaned immediately on reject/merge or retention window (default 7 days on preserved partial state). |
| **Audit Tombstones** | `C13` / `C9` | `tombstone_id` (ULID) | Immutable; contains ONLY `(tombstone_id, removed_record_id, category ∈ {retention-expiry, user-request, secret-purge}, timestamp, actor, policy_ref)`. **Zero secret fragments, hashes, paths, or labels (`Charter §10.2`).** |

---

## 4. Entity Relationship Overview

```mermaid
erDiagram
    TASK ||--|{ TASK_STAGE : contains
    TASK_STAGE ||--|{ SUBTASK : decomposes_into
    SUBTASK ||--o{ EXECUTION_ATTEMPT : spawns
    EXECUTION_ATTEMPT ||--|| WORKER : binds_1_to_1
    WORKER ||--|| WORKSPACE : owns_isolated
    WORKER ||--|| ISOLATION_ENVELOPE : runs_inside
    WORKER }o--|| CONFIGURATION_FINGERPRINT : runs_with
    WORKER ||--o| AGENT_SESSION : tracks_explicit_id
    WORKER ||--o{ ARTIFACT : emits
    WORKER ||--o| PATCH : produces
    PATCH }o--o| BRANCH_HANDOFF : proposes
    CONFIGURATION_FINGERPRINT ||--o{ EVIDENCE_RECORD : proves
    EVIDENCE_RECORD }o--|| DIAGNOSTIC_RESULT : derived_from
    CONFIGURATION_FINGERPRINT ||--o{ CAPABILITY_PROFILE : aggregates_into
    POLICY_DECISION }o--|| EXECUTION_ATTEMPT : gates
    APPROVAL_REQUEST }o--o| WORKER : suspends
    QUOTA_POOL ||--o{ EXECUTION_ATTEMPT : throttles
```

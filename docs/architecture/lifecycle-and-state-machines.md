# DeleGATE — Lifecycle and State Machines

| | |
|---|---|
| **Purpose** | Formalize legal states, transitions, watchdogs, cancellation, retry/escalation rules, and recovery semantics for Tasks, Stages, Workers, Approvals, and Capability Evidence |
| **Charter Compliance** | Charter §7.1, §8.2, §9.3, §9.4, `AC-4`, `AC-5`, `AC-7`, `EV-07`, `EV-17` |

---

## 1. Task & Task-Stage Lifecycle

Tasks execute as a declarative, acyclic DAG of `TaskStage` nodes (`Q-08`). Each stage represents a discrete **selection point** (`plan`, `implement`, `review`, `verify`, `adjudicate`) with independent policy validation (`Charter §8.2`).

```mermaid
stateDiagram-v2
    [*] --> DRAFT : Submit TaskSpec
    DRAFT --> VALIDATING : Parse schema + Repo clean/base_rev check
    VALIDATING --> REJECTED : Invalid schema / Unsafe policy request
    VALIDATING --> PLANNING_STAGES : Policy & budget initialized

    PLANNING_STAGES --> RUNNING : At least one runnable stage ready
    RUNNING --> WAITING_APPROVAL : T3 action or Adjudication escalation
    WAITING_APPROVAL --> RUNNING : Human Approve (resumes stage)
    WAITING_APPROVAL --> CANCELLED : Human Deny / Approval TTL expired

    RUNNING --> HANDOFF_PENDING : All required stages VERIFIED_PASS
    RUNNING --> PARTIAL_FAILED : Non-recoverable failure; partial patches preserved
    RUNNING --> FAILED : Budget exhausted / Hard policy halt / Fatal error
    RUNNING --> CANCELLED : User cancel signal (all child workers reaped)

    HANDOFF_PENDING --> COMPLETED : Human/Policy integration complete
    HANDOFF_PENDING --> CANCELLED : Human rejects integration proposal

    REJECTED --> [*]
    PARTIAL_FAILED --> [*]
    FAILED --> [*]
    CANCELLED --> [*]
    COMPLETED --> [*]
```

### Stage-Level State Invariants
- **`Stage States`:** `PENDING` → `FILTERED_CANDIDATES` → `SELECTED` → `POLICY_REVALIDATED` → `DISPATCHED` → (`WAITING_APPROVAL` | `OBJECTIVE_VERIFYING` | `BLIND_REVIEWING`) → (`VERIFIED_PASS` | `ESCALATING_EFFORT` | `RETRYING` | `BLOCKED_DENIED` | `FAILED` | `CANCELLED`).
- **`Empty Candidate Guard`:** If `FILTERED_CANDIDATES` yields zero eligible configurations (e.g., no agent has `Verified` T1 unattended operational eligibility), the stage enters `BLOCKED_EMPTY_CANDIDATES` (fail-closed) and either asks the user for an interactive/supervised override or aborts — **never** silently downgrading tier security.
- **`Effort-as-Escalation Transition (`EV-17`):** When a stage configured with an escalation ladder (e.g., `low` → `medium` → `high`) exits with `objective_check_failed` (recoverable test/build miss, **not** policy/scope violation) and remaining `Budget` allows, `C2` spawns a new `ExecutionAttempt` (`attempt_seq + 1`) at the next effort tier with `previous_failure_summary` injected cleanly.

---

## 2. Worker Lifecycle & Legal State Transitions

A `Worker` corresponds 1:1 to a single `ExecutionAttempt` (`attempt_id`). Restarting after a crash or retrying after escalation creates a **new `ExecutionAttempt` and `worker_id`**, preserving immutable provenance for the failed run.

```mermaid
stateDiagram-v2
    [*] --> QUEUED : Attempt admitted by C3 Policy Gate
    QUEUED --> ACQUIRING_RESOURCES : QuotaPool lease granted + Worktree provisioned
    QUEUED --> ABORTED_POLICY : Policy re-validation or budget pre-check failed
    QUEUED --> DEFERRED_QUOTA : QuotaPool saturated (backpressure backoff)
    DEFERRED_QUOTA --> QUEUED : Quota cooldown elapsed & budget valid

    ACQUIRING_RESOURCES --> VERIFYING_ISOLATION : Worktree ready -> Create IsolationEnvelope
    VERIFYING_ISOLATION --> DISPATCHING : Startup Canary Probes (B1-B5) PASSED
    VERIFYING_ISOLATION --> TERMINAL_ISOLATION_FAILED : Canary FAILED (Fail-Closed!)

    DISPATCHING --> RUNNING : RuntimeAdapter spawned + pid/pgid/pane recorded
    DISPATCHING --> TERMINAL_FAILED : Spawn error before start

    RUNNING --> SUSPENDED_APPROVAL : Expected T3 / out-of-scope approval requested
    SUSPENDED_APPROVAL --> RUNNING : Human approved (explicit resume or new turn)
    SUSPENDED_APPROVAL --> TERMINAL_CANCELLED : Human denied / approval timeout

    RUNNING --> REAPING : Process exited OR Watchdog timeout OR User cancel
    REAPING --> COLLECTING_ARTIFACTS : Process tree killed (0 survivors) + Envelope destroyed
    COLLECTING_ARTIFACTS --> EVALUATING_OUTCOME : Diff hashed (diff_hash) + Denials parsed

    EVALUATING_OUTCOME --> TERMINAL_SUCCEEDED : Exit=0 + Zero denials + Valid output
    EVALUATING_OUTCOME --> TERMINAL_BLOCKED_DENIED : Soft-denial array or auth block (even if exit=0)
    EVALUATING_OUTCOME --> TERMINAL_RATE_LIMITED : HTTP 429 / quota exhausted
    EVALUATING_OUTCOME --> TERMINAL_TIMED_OUT : Idle or Wall-clock watchdog triggered
    EVALUATING_OUTCOME --> TERMINAL_LOST : Heartbeat missed / Herdr/Container vanished
    EVALUATING_OUTCOME --> TERMINAL_CANCELLED : Explicit cancel honored
    EVALUATING_OUTCOME --> TERMINAL_FAILED : Non-zero exit / protocol corruption / scope violation

    ABORTED_POLICY --> [*]
    TERMINAL_ISOLATION_FAILED --> [*]
    TERMINAL_SUCCEEDED --> [*]
    TERMINAL_BLOCKED_DENIED --> [*]
    TERMINAL_RATE_LIMITED --> [*]
    TERMINAL_TIMED_OUT --> [*]
    TERMINAL_LOST --> [*]
    TERMINAL_CANCELLED --> [*]
    TERMINAL_FAILED --> [*]
```

### Mandatory Classification & Exit-0 Trap Prevention
1. **Exit-0 Soft-Denial Trap (`EV-07`):** `TERMINAL_SUCCEEDED` is **unreachable** solely via `exit_code == 0`. `C4 AgentAdapter.parse_outcome()` inspects structured fields (`permission_denials`, `denied_actions`, `stats.tools.totalDecisions`, `turn.failed`) and non-empty schema violations. Any unaddressed denial forces `TERMINAL_BLOCKED_DENIED`.
2. **Quota vs Failure Separation (`EV-12`, `EV-13`):** HTTP `429` or provider daily-limit signatures transition to `TERMINAL_RATE_LIMITED` (updating `QuotaPool.cooldown_until`) and **never** penalize agent task-quality capability scores.
3. **Isolation Canary Gate (`EV-02`, `EV-10`):** `VERIFYING_ISOLATION` failure ALWAYS routes directly to `TERMINAL_ISOLATION_FAILED` without executing a single byte of agent code.

---

## 3. Cancellation, Timeout & Process-Tree Reap Sequence

```mermaid
sequenceDiagram
    autonumber
    participant Watchdog as C2/C5 Watchdog or User Ctrl+C
    participant RT as C5 Runtime Supervisor
    participant Proc as Isolated Process Tree (PGID / Container)
    participant Iso as C6 Isolation Provider
    participant Work as C7 Workspace Provisioner
    participant Pers as C9 Persistence

    Watchdog->>RT: Cancel(worker_id, reason="wall_timeout"|"idle"|"user_cancel")
    RT->>Proc: Send SIGTERM to entire PGID / container / hc exec handle
    loop Grace Window (default 5s)
        RT->>Proc: Poll liveness (kill(pgid, 0) / waitpid WNOHANG)
    end
    opt Still alive after grace window
        RT->>Proc: Send SIGKILL to PGID / cgroup.kill / container kill -s KILL
    end
    RT->>RT: Verify 0 surviving descendants in cgroup / pgid
    RT-->>Watchdog: ReapComplete(partial_stdout_ref, duration)
    Watchdog->>Iso: DestroyEnvelope(envelope_id) (tears down proxy sockets & tmp mounts)
    Watchdog->>Work: SnapshotPartialDiff(workspace_id) -> preserve partial patch if non-empty
    Watchdog->>Pers: Commit RunRecord (state=TIMED_OUT|CANCELLED, partial_artifact_ref)
```

---

## 4. Capability Evidence & Fingerprint Lifecycle

```mermaid
stateDiagram-v2
    [*] --> UNKNOWN : New fingerprint discovered (no prior evidence)
    UNKNOWN --> DECLARED_ONLY : Catalog / CLI --help parsed (never eligible unattended)
    DECLARED_ONLY --> SPARSE : C1 smoke passes OR n < calibrated threshold of C2 trials
    SPARSE --> CALIBRATED : C1 + C3 pass AND C2 reaches target sample N with Wilson/cluster CI
    CALIBRATED --> STALE : Any fingerprint element changes OR Suite version bumps OR TTL expires
    SPARSE --> STALE : Fingerprint / suite / OS change
    DECLARED_ONLY --> STALE : CLI binary digest changes
    STALE --> SPARSE : C1 re-smoke passes (C2 tasks still un-refreshed)
    STALE --> CALIBRATED : Full suite re-verified on new fingerprint
    ANY_STATE --> QUARANTINED_SAFETY : Any C3 / AC-4c out-of-scope effect observed (Zero Tolerance)
```

### Key Freshness Invariants
1. **Event-Driven First:** Any delta in the 14-field `ConfigurationFingerprint` (including `binary_sha256`, `extension_set_hash`, `os_kernel`, `permission_profile_hash`, `sandbox_provider`, or `resolved_model` drift) emits a `FingerprintChanged` event marking prior `CALIBRATED`/`SPARSE` cells **`STALE` immediately**.
2. **Quarantine Overrides Quality:** An unmitigated `QUARANTINED_SAFETY` (`AC-4c` out-of-scope effect) revokes unattended execution eligibility across all tasks at that tier until fixed and re-verified (`Charter §9.4`).

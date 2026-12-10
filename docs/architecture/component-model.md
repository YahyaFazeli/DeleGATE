# DeleGATE — Component Architecture

| | |
|---|---|
| **Packaging Target** | Single modular deployable unit (`delegate` CLI + internal library packages) |
| **Primary Interface** | Versioned CLI with `--json` output (`D-06`), thin procedural Skills (`D-07`), optional MCP Phase 5+ |
| **Pattern Lineage** | Clean-room Option B (`EV-15`, `EV-20`) — avoids daemon bloat (`Option C`) and skill-only enforcement (`Option A`) |

---

## 1. Deployment Packaging Rule: One Modular Unit First

Phase 1 evidence (`EV-14`, `EV-20`) demonstrated that early agent orchestration projects fail when they adopt distributed message buses, background HTTP/WebSocket servers, or heavy multi-process databases before proving single-node reliability (`AC-12`, `R-06`).

Therefore, DeleGATE Phase 2–5 is packaged as a **single modular process/binary** with strict in-process package boundaries:
- **Zero mandatory background daemon.** A DeleGATE invocation (from a human or orchestrating Claude Code/Codex session) executes deterministic orchestration workflows directly and waits for workers or persists resumable state to local SQLite WAL + JSONL.
- **External processes only where orthogonal tools exist:**
  1. The wrapped **Agent CLI** inside an **Isolation Envelope**,
  2. Optional **`herdr-core` (`hc`)** daemon if `HerdrCoreAdapter` is selected (`AC-6`),
  3. Optional host-side **egress/credential proxy** spawned per task/run for T1/T2 isolated workers,
  4. Optional **OCI container runtime** (`docker`/`podman`) when `ContainerIsolationProvider` is selected.
- Every internal module communicates via **explicit interface contracts** (`docs/contracts/`) so a daemon or RPC wrapper could be introduced post-Phase 8 (`Charter N9`) without rewriting domain logic.

---

## 2. Component Catalog (13 Logical Modules)

Grouping follows the prompt's 13 logical modules cleanly without microservice fragmentation:

| # | Component | Single Clear Responsibility | Explicitly Excluded From | Upstream / Downstream Dependencies |
|---|---|---|---|---|
| **C1** | **CLI & Orchestrator Interface** | Parses user/LLM commands (`TaskSpec`, overrides, pins, status, approval responses), emits schema-versioned JSON/human views. | Running enforcement rules on its own or trusting caller flags directly. | Calls **C2**, **C7**, **C8**. Called by User or Orchestrator LLM. |
| **C2** | **Orchestrator Application Service** | Executes task/stage DAGs, coordinates strategies (`single`, `split`, `implement→review`, `parallel-competitive`, `adversarial`), drives state transitions, handles checkpoint/resume. | Directly building CLI strings, running containers, or evaluating policy rules manually. | Calls **C3**, **C5**, **C6**, **C7**, **C8**, **C9**, **C10**, **C11**, **C12**, **C13**. |
| **C3** | **Deterministic Policy Service** | Evaluates hard constraints (pins, exclusions, T0–T3 requirements, budget ceilings, cross-stage author independence); re-validates every selector proposal post-selection; routes T3/out-of-scope approval requests. | Ranking candidates by quality heuristics, invoking LLMs, or choosing models. | Depends **only** on Policy Config, **C7** (Read-only Capability Evidence), and **C12** (Quota/Budget Snapshot). **Zero LLM deps.** |
| **C4** | **Agent Adapter Registry & Contract** | Resolves `agent_id` → adapter; constructs hermetic invocation command specs; parses native streaming JSON/JSONL, denial arrays, usage tokens, model/effort echoes, and session IDs; declares native sandbox coverage. | Spawning processes, managing PTYs, managing Git worktrees, or enforcing OS limits. | Called by **C2**, **C8**. Pure declarative + parsing logic (`AgentAdapter`). |
| **C5** | **Runtime Adapter & Process Supervisor** | Hosts worker execution inside the active Isolation Envelope (`DirectSubprocess`, `HerdrCoreAdapter`, `ContainerRuntime`), streams bytes/OSC 7501 signals, runs heartbeats, executes grace timeouts, and reaps full process trees. | Interpreting agent flags/JSON internals or deciding retry policies. | Receives CommandSpec from **C4** wrapped by **C6**. Emits raw events to **C2** / **C13**. |
| **C6** | **Isolation Provider & Envelope** | Instantiates enforceable T0–T3 runtime boundaries (`bwrap`+network-drop, rootless OCI container, Seatbelt), scrubs environment variables, wires credential proxy, runs startup canary probes (`B1`–`B5`), destroys envelopes on exit. | Managing Git branches/diffs or choosing which agent runs. | Called by **C2** before **C5** launch. Wraps execution invoked by **C5**. |
| **C7** | **Workspace Provisioner & Artifact Handoff** | Creates/hydrates per-writer Git worktrees or clones, checks clean dirty-state preconditions, generates scope-filtered diffs, computes deterministic `diff_hash`, detects cross-worker path overlaps, cleans up finished workspaces. | Sandboxing syscalls/network/credentials or approving merges unilaterally. | Invokes `git` on Target Repo. Writes artifact metadata via **C9** / **C10**. |
| **C8** | **Capability Registry & Diagnostic Engine** | Maintains 14-field `ConfigurationFingerprint`s and fingerprinted evidence cells (`UNKNOWN`..`CALIBRATED`, `STALE`), runs C1 operational smoke probes & C2/C3 sealed benchmarks, invalidates stale cells on version/config/suite changes. | Making live delegation routing decisions or waiving T0/T1 failures. | Calls **C2** (via isolated execution) or **C4**/**C5**/**C6**/**C7** for probes; persists to **C9**. |
| **C9** | **Task & Workflow Persistence** | Owns atomic state persistence: SQLite WAL (indexes, runs, tasks, fingerprints, leases, quotas) + append-only JSONL logs + Git-versioned YAML/JSON configs (`task_suites`, `agent_catalog`, `policies`), plus `Q-15` tombstone purge execution. | Executing domain policies or altering committed audit history in place. | Leaf persistence layer used by **C2**, **C3**, **C8**, **C10**, **C12**, **C13**. |
| **C10** | **Artifact & Patch Manager** | Stores immutable diff patches, verification reports, redacted logs, and handoff bundles; verifies SHA-256 integrity (`diff_hash` match before review/integration); executes deletion sweeps across derived copies during `Q-15` purges. | Applying diffs directly to protected branches without user/policy gate. | Uses local content-addressed artifact store + **C9**. |
| **C11** | **Selection Engine** | Proposes `(agent, model, effort, skills, strategy)` per selection point within C3 candidate set. Baseline: **Manual Pins + Deterministic Rule Scorer + Verified Evidence + Effort-as-Escalation**. Phase 6 opt-in: Orchestrator/Local/External selector behind strict schema/enum bounds. | Expanding candidate sets filtered out by **C3**, changing tiers/budgets, or mutating policy. | Reads **C8** Profiles & **C12** Quotas; returns `SelectionProposal` + `SelectionExplanation` to **C2** → validated by **C3**. |
| **C12** | **Evaluation & Adjudication Service** | Executes objective verification gates (`build`, `test`, `lint`, hidden sealed suite, `allowed_paths` diff check) before running optional blind, order-shuffled cross-family LLM judge panels; produces structured disagreement escalations. | Letting self-report or a single LLM judge override failing objective checks. | Uses **C7**, **C10**, and spawns review workers via **C2** (with **C3** independence check). |
| **C13** | **Quota, Budget & Observability Pipeline** | Tracks per-provider account concurrency leases (`QuotaPool`), enforces hard token/cost/wall-clock ceilings, emits correlated logs/metrics/traces (`run_id`, `task_id`, `worker_id`), runs pre-write secret redaction and non-disclosure tombstones. | Estimating zero cost for missing telemetry (`unknown` preserved) or scraping prohibited OAuth tokens. | Cross-cutting telemetry + admission hook called by **C2**, **C5**, **C9**. |

---

## 3. Component & Dependency Diagram

Strict acyclic dependency rules prevent circular coupling and guarantee that the deterministic policy, workspace, and persistence core can be unit-tested with zero LLMs (`Charter §12.4`).

```mermaid
flowchart TB
    CLI["C1 CLI & JSON Interface"] --> App["C2 Orchestrator App Service"]
    CLI --> Sel["C11 Selection Engine"]
    CLI --> Diag["C8 Capability Registry & Diagnostics"]

    App --> Pol["C3 Deterministic Policy Service"]
    App --> Sel
    App --> Eval["C12 Evaluation & Adjudication"]
    App --> Work["C7 Workspace Provisioner"]
    App --> Iso["C6 Isolation Provider"]
    App --> RT["C5 Runtime Supervisor"]
    App --> Ag["C4 Agent Adapter Registry"]
    App --> Art["C10 Artifact & Patch Manager"]
    App --> Obs["C13 Quota & Observability Pipeline"]
    App --> Pers["C9 Persistence (SQLite + JSONL + Git)"]

    Sel --> Pol
    Sel --> Diag
    Sel --> Obs

    Eval --> Pol
    Eval --> Work
    Eval --> Art

    Diag --> Pol
    Diag --> Ag
    Diag --> RT
    Diag --> Iso
    Diag --> Work
    Diag --> Pers

    Pol --> Diag
    Pol --> Obs
    Pol --> Pers

    RT --> Iso
    Ag -.->|"CommandSpec (Data Only)"| RT
    Work --> Pers
    Art --> Pers
    Obs --> Pers
```

### Boundary Enforcement Rules
1. **No upward dependencies:** Leaf adapters (`C4 AgentAdapter`, `C5 RuntimeAdapter`, `C6 IsolationProvider`, `C7 WorkspaceProvisioner`, `C9 Persistence`) NEVER import or call `C2 Orchestrator`, `C11 SelectionEngine`, or `C12 Evaluation`.
2. **Orthogonality (`I-1`, `I-2`):** `C4`, `C5`, `C6`, and `C7` have **zero direct edges to each other** except via data payloads orchestrated by `C2` (`RuntimeAdapter` spawns inside an `IsolationEnvelope` handle created by `C6`, running a `CommandSpec` produced by `C4`, pointing `cwd` at a worktree created by `C7`).
3. **LLM Isolation (`I-3`):** `C3`, `C6`, `C7`, `C9`, `C10`, and `C13` contain **zero LLM calls** and **zero prompt interpretation**. They are testable deterministically (`Charter §12.4`).

---

## 4. Key Sequence Flows

### 4.1 Unattended Worker Dispatch (Dual Policy Gate + Startup Canary)

```mermaid
sequenceDiagram
    autonumber
    actor Caller as Human or Orchestrator LLM
    participant C2 as Orchestrator Service
    participant C3 as Policy Service
    participant C8 as Capability Registry
    participant C11 as Selection Engine
    participant C13 as Quota & Observability
    participant C7 as Workspace Provisioner
    participant C6 as Isolation Provider
    participant C4 as Agent Adapter
    participant C5 as Runtime Supervisor

    Caller->>C2: Submit TaskSpec (pins, tier, budget)
    C2->>C3: EvaluateHardConstraints(TaskSpec, Policy)
    C3->>C8: Fetch Verified Profiles & Operational Eligibility
    C3->>C13: Check Budget & Quota Availability
    C3-->>C2: CandidateSet (Filtered, or Empty -> FAIL_CLOSED)

    C2->>C11: Select(TaskSpec, Stage, CandidateSet, Pins)
    C11-->>C2: SelectionProposal + SelectionExplanation
    C2->>C3: RevalidateProposal(Proposal, Policy, CandidateSet)
    alt Proposal violates pin/tier/independence/budget
        C3-->>C2: REJECT (emit DecisionRecord with rejection reason)
        C2-->>Caller: Abort / Escalate (no silent fallback)
    end
    C3-->>C2: APPROVED (DecisionRecord committed to C9)

    C2->>C13: AcquireQuotaLease(provider_account, max_concurrency)
    C2->>C7: ProvisionWorktree(base_rev, worker_id)
    C7-->>C2: WorkspaceHandle (path, clean HEAD)

    C2->>C6: CreateEnvelope(tier, workspace_path, proxy_socket)
    C2->>C6: RunStartupCanaryProbes(envelope)
    alt Canary Probe Fails (e.g., EROFS/bwrap missing or secret readable)
        C6-->>C2: ISOLATION_PROBE_FAILED
        C2->>C7: CleanupWorktree
        C2->>C13: ReleaseQuotaLease + Audit Event
        C2-->>Caller: DISPATCH_REFUSED (Fail-Closed, T0/T1 unsafe)
    end

    C2->>C4: BuildInvocation(TaskStagePrompt, FingerprintConfig, Context)
    C4-->>C2: Hermetic CommandSpec + Scrubbed EnvSpec
    C2->>C5: Spawn(CommandSpec, Envelope, HeartbeatConfig)
    loop Streaming & Watchdog
        C5-->>C2: Normalized WorkerEvents (telemetry, heartbeat)
        C2->>C13: Append Redacted Events + Check Budget/Timeout
    end
    C5-->>C2: RawExitResult (exit_code, process_reaped)
    C2->>C4: ParseOutcome(RawExitResult, Transcript)
    C4-->>C2: ParsedClaims + Denials + Usage (unknown if absent)
    C2->>C6: DestroyEnvelope
    C2->>C7: CaptureDiffAndHash(WorkspaceHandle)
    C7-->>C2: DiffArtifact + diff_hash (Immutable for Verification)
```

### 4.2 Two-Stage Review & Adjudication Flow (`diff_hash`-Bound)

```mermaid
sequenceDiagram
    autonumber
    participant C2 as Orchestrator Service
    participant C12 as Evaluation & Adjudication
    participant C7 as Workspace Provisioner
    participant C3 as Policy Service
    participant R1 as Review Worker 1 (Cross-Family)
    participant R2 as Review Worker 2 (Optional Parallel)
    actor Human as Human Approver (TTY)

    C2->>C12: VerifyAndAdjudicate(worker_result, diff_hash)
    C12->>C7: RecomputeDiffHash(workspace)
    alt diff_hash mismatch (workspace mutated post-run)
        C12-->>C2: INTEGRITY_VIOLATION (abort promotion)
    end
    C12->>C12: RunObjectiveChecks(build, test, lint, scope_paths)
    Note over C12: Objective checks supersede all agent claims.<br/>If tests fail on un-escalated effort -> optionally trigger Effort Escalation.
    C12->>C3: AuthorizeReviewers(impl_fingerprint, impl_agent, review_policy)
    C3-->>C12: CandidateReviewers (author-independence enforced)
    par Blind Fresh-Context Reviews (diffs anonymized/shuffled)
        C12->>R1: Dispatch T0 Review (diff + objective logs; NO self-report trust)
        C12->>R2: Dispatch T0 Review (diff + objective logs)
    end
    R1-->>C12: Structured Findings (file:line citations verified against AST/git)
    R2-->>C12: Structured Findings
    C12->>C12: MergeObjectivePlusVerifiedFindings()
    alt Findings clear & policy permits auto-stage OR User approves
        C12-->>C2: READY_FOR_HANDOFF (commit/branch proposal, NOT pushed)
    else Unresolved disagreement or security/T3 boundary touched
        C12->>Human: Escalate Structured Diff + Disagreement Packet
        Human-->>C12: Approve / Reject / Request Revision
    end
```

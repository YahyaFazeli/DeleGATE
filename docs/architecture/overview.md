# DeleGATE — Architecture Overview (Phase 2)

| | |
|---|---|
| **Status** | Phase 2 Architecture Baseline (`ADR-001`–`ADR-007` Ratified by Product Owner `2026-12-09`) |
| **Authoritative Inputs** | [Project Charter](../charter.md), [Decision Register](../decision-register.md), [Phase 1 Final Synthesis](../research/phase-1/synthesis/phase-1-final-synthesis.md) |
| **Evidence Baseline** | [Phase 1 Evidence & Gap Register](../research/phase-1/synthesis/phase-1-evidence-and-gap-register.md) (`EV-01`–`EV-20`, `GAP-01`–`GAP-08`) |
| **Scope Compliance** | Architecture and contract specification only. Zero production application code implemented in Phase 2. |

---

## 1. Purpose and Architectural Style

DeleGATE is a **local-first, capability-driven AI coding-agent orchestration system** built around a **Hybrid Deterministic Core** (`Option B` from Phase 1 synthesis `EV-20`, supporting [Decision Register](../decision-register.md) `D-03`).

Its defining architectural rule derives directly from [Project Charter](../charter.md) §1.3 and §5.2:

> **Facts live in a registry, procedures live in skills, enforcement lives in deterministic code, and judgment is pluggable and always overridable by the user.**

Rather than embedding orchestration safety, policy checks, or capability claims inside LLM prompts (`Option A`, rejected due to `EV-02`/`EV-15`) or standing up a heavy always-on daemon platform (`Option C`, rejected due to Charter N9, `R-06`, and `EV-14`), DeleGATE packages a **single modular deployable unit** (CLI + deterministic core library) invoked by humans, shell scripts, or semi-trusted orchestrating LLM sessions (initially Claude Code, without any permanent vendor lock-in).

---

## 2. Non-Negotiable Architectural Invariants

Every component and contract in Phase 2 preserves these 12 Charter and Phase 1 invariants:

| # | Invariant | Charter / Phase 1 Traceability |
|---|---|---|
| **I-1** | **Agent adapter != Runtime adapter** — CLI invocation, flags, and output parsing never couple to process hosting (`DirectSubprocess` vs `HerdrCoreAdapter`). | Charter §5.2, §6, `AC-6`, `R-09` |
| **I-2** | **Workspace provisioner != Execution isolation envelope** — Git worktrees isolate repository history only; OS/container sandboxing enforces filesystem, network, process, and credential containment. | Charter §9.2, `D-04`, `EV-03` |
| **I-3** | **Deterministic policy enforcement cannot be overridden by any LLM or worker** — Selectors and orchestrator LLMs are proposal-only and re-validated post-selection. | Charter §5.2, §8.3, `D-03`, `AC-8` |
| **I-4** | **Fingerprinted, sourced, time-bounded capability registry** — Evidence attaches to a 14-field `ConfigurationFingerprint` and transitions immediately to `STALE` on relevant changes. | Charter §7.1, `Q-03`, `EV-16` |
| **I-5** | **Strict epistemic discipline (`UNKNOWN != false != true`)** — Missing evidence is never imputed as zero failure or proven competence; declared claims never authorize unattended tier eligibility. | Charter §7.1, §8.5, `AC-2` |
| **I-6** | **Explicit distinction among requested, configured, and observed model/effort** — Silent downgrades or omitted fields record `unknown`, never fabricated defaults. | Charter §10.2, `Q-04`, `R-05`, `EV-05`/`EV-07` |
| **I-7** | **User pins and manual override always win** — Users can pin any dimension at task or stage scope, or disable automated selection entirely, without losing policy safety. | Charter §8.2, G9, `AC-8` |
| **I-8** | **Dynamic task-stage selection** — No fixed brand-to-role bindings (`implementer`, `reviewer`, `adjudicator`); cross-stage independence rules are enforced as deterministic predicates. | Charter G4, §8.1, `EV-15` |
| **I-9** | **Untrusted worker output and repository content** — Worker stdout, diffs, repo hooks, `.mcp.json`, and skills are treated as hostile until verified or stripped (`--bare`, `--ignore-rules`). | Charter §5.3, `R-07`, `EV-06` |
| **I-10** | **Bounded autonomy, per-worker state isolation, and crash recoverability** — Every worker receives an isolated worktree/home dir, quota admission token, watchdogs, process-group reaping, and idempotency keys. | Charter §9.3, `AC-5`, `AC-7`, `EV-09` |
| **I-11** | **Fail-closed T0/T1 dispatch** — Unattended T0/T1 execution requires an active, startup-probed `IsolationProvider`; unavailable enforcement forces dispatch refusal (or explicit supervised-only downgrade). | Charter §9.2, `Q-16`, `AC-4`, `EV-02`, `EV-10` |
| **I-12** | **Portable core abstractions without false OS equivalence** — Core contracts separate capabilities by OS primitive so Linux/WSL2 containers/`bwrap`, macOS Seatbelt, and supervised fallback remain honest (`Q-09`). | Charter §6, `A-08`, `Q-09` |

---

## 3. System Context Diagram

```mermaid
flowchart LR
    User["Human Developer<br/>(Authoritative Principal)"]
    OrchLLM["Orchestrator LLM Session<br/>(e.g., Claude Code — Semi-Trusted Client)"]

    subgraph CoreHost["DeleGATE Modular Core Host (Single Local Deployable Unit)"]
        CLI["CLI / Structured JSON Surface (D-06)"]
        Core["DeleGATE Deterministic Core<br/>(Orchestrator App, Policy, Selection,<br/>Lifecycle, Verification, Records)"]
    end

    subgraph ExecutionPlanes["Orthogonal Execution Planes"]
        Work["Workspace Provisioner<br/>(Git Worktrees / Diffs)"]
        Iso["Isolation Provider<br/>(Container / Verified OS Sandbox + Canary)"]
        RT["Runtime Adapter<br/>(DirectSubprocess | HerdrCore / hc)"]
        AG["Agent Adapter<br/>(codex | claude | agy | copilot | opencode)"]
    end

    subgraph ExternalSystems["Local Store & External Providers"]
        Store[("Local Store (D-02)<br/>Git YAML/JSON + SQLite WAL + JSONL")]
        HostEnv["Target Git Repo & Toolchains"]
        Herdr["External Herdr Daemon (Optional)<br/>hc OpenRPC / OSC 7501"]
        CredProxy["Host Credential Proxy &<br/>Provider Quotas / APIs"]
    end

    User -->|"Pins, Policies, Overrides,<br/>T3 Approvals (TTY)"| CLI
    OrchLLM -->|"Proposes TaskSpec / Strategy<br/>(CLI JSON)"| CLI
    CLI --> Core
    Core <-->|"Reads Fingerprints/Profiles;<br/>Writes Append-Only Records"| Store
    Core -->|"Provision / Diff / diff_hash"| Work
    Core -->|"Policy Tier & Budget Gate"| Iso
    Core -->|"Spawn / Stream / Cancel / Reap"| RT
    Core -->|"Build Hermetic Invocation /<br/>Parse Denials"| AG
    Work <-->|"Isolated Branches / Worktrees"| HostEnv
    RT -->|"Runs Inside Envelope"| Iso
    RT -.->|"Optional Pane Hosting"| Herdr
    AG -->|"Executed Command Spec"| RT
    Iso <-->|"Injects Scoped Auth Only"| CredProxy
```

---

## 4. Document Map (Phase 2 Suite)

| Document | Focus |
|---|---|
| [overview.md](overview.md) | This document: architectural style, invariants, system context, navigation. |
| [component-model.md](component-model.md) | Modular monolith breakdown, 13 logical components, strict dependency DAG, end-to-end sequences. |
| [domain-model.md](domain-model.md) | Entity ownership, identity boundaries (`task_id` / `attempt_id` / `worker_id` / `process_id` / `session_id`), invariants, retention. |
| [lifecycle-and-state-machines.md](lifecycle-and-state-machines.md) | Legal state transitions for Tasks, Stages, Workers, Approvals, and Diagnostic/Evidence freshness. |
| [security-and-threat-model.md](security-and-threat-model.md) | Trust boundaries, 8 threat classes, controls vs detection, `Q-16` fail-closed isolation, `Q-15` non-disclosure purge. |
| [reliability-and-observability.md](reliability-and-observability.md) | Watchdogs, process-group reaping, crash recovery, quota backpressure, redaction, metrics, schema compatibility. |
| [deployment-and-platform-model.md](deployment-and-platform-model.md) | Modular deployment unit, Linux/WSL2 baseline, `Q-07` local state placement, `Q-09`/`A-08` portability matrix. |
| [decisions/](decisions/README.md) | Consequential ADRs (`ADR-001`–`ADR-007`), rejected alternatives, and Decision Register sync proposal. |
| [contracts/](../contracts/README.md) | Language-neutral versioned contracts (`v1`) with required/optional fields, validation, errors, idempotency, and synthetic examples. |
| [phase-2-exit-assessment.md](phase-2-exit-assessment.md) | Phase 2 gate verification, unresolved user choices, blocker mapping (`C1`–`C3`), risks, and Phase 3 sequence. |

---

## 5. Summary of Phase 2 Unresolved User Choices (At a Glance)

Phase 2 deliberately preserves the following decisions as **Proposed** or **Open** for Product-Owner ratification rather than deciding silently (detailed in [decisions/README.md](decisions/README.md) and [phase-2-exit-assessment.md](phase-2-exit-assessment.md)):

1. **`D-08` Implementation language stack** (`Go` single binary vs `Python 3.12+` typed CLI vs `Rust`).
2. **`Q-05` / `A-05` Provider ToS & quota risk posture** (API-key default for unattended concurrency vs capped subscription concurrency).
3. **`Q-09` / `A-08` v1 OS support commitment** (Linux/WSL2-only v1 vs macOS/Windows parity).
4. **`Q-07` Project state location** (`$XDG_STATE_HOME` / `~/.local/share/delegate` default vs `.delegate/` gitignored inside target repo).
5. **`Q-13` Orchestrator session topology** (Separate session default vs optional in-session CLI invocation).
6. **`Q-14` Integration approval default** (Always human TTY approval vs configurable policy auto-stage).
7. **`Q-15` Default record retention TTL** (e.g., 90-day raw transcripts / indefinite redacted audit summaries).
8. **`Q-16` Default primary-host `IsolationProvider` backend** (Pending `V-01`/`V-02` probe on PO's primary WSL2 host: `bwrap`+`slirp4netns` vs rootless container).
9. **`A-07` Primary-host Herdr skill provenance** (Confirm existing Herdr skills are user-managed).

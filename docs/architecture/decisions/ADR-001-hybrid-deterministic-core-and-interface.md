# ADR-001: Hybrid Deterministic Core & CLI-First Interface

| | |
|---|---|
| **Status** | **Accepted** (Ratified by Product Owner `2026-12-09`; reconciled from `Proposed`) |
| **Maps To** | `D-03`, `D-06`, `Q-13`, `R-06`, `R-09` |
| **Phase 1 Evidence** | `EV-14`, `EV-15`, `EV-20` |

---

## Context

DeleGATE must orchestrate multiple coding agents (Claude Code, Codex CLI, Antigravity CLI, Copilot CLI, OpenCode) from either a human developer or an orchestrating LLM session (`Charter §2.1`). Phase 1 revealed two clear traps: pure skill-driven orchestration fails on safety and reproducibility (`EV-15`, *"Prose can't enforce; code can"*), while heavy always-on daemon platforms suffer extreme maintenance churn and premature complexity (`EV-14`, `R-06`). Furthermore, exposing DeleGATE initially via MCP adds unnecessary permission/config surface compared to a plain CLI (`D-06`).

## Decision (Proposed)

1. **Option B — Hybrid Deterministic Core (`D-03`):**
   - Implement DeleGATE's core (policy gate, selection pipeline, capability registry, workspace provisioner, isolation provider orchestration, quota guard, verification, and audit records) as a **single modular binary/package** containing **zero LLM calls** in enforcement, persistence, or isolation layers.
   - Treat orchestrating LLM sessions (e.g., Claude Code) as **semi-trusted clients** issuing proposals that pass through identical validation as human commands.
2. **CLI-First Interface with Structured JSON (`D-06`):**
   - Expose all operations via versioned `delegate <subcommand> --json` commands.
   - Defer optional thin MCP server wrappers to Phase 5+ once core CLI contracts stabilize (`R-06`).
3. **Session Topology (`Q-13`):**
   - Permit launching DeleGATE CLI from either an active interactive agent session or a separate terminal/script; however, **every delegated worker always executes in a separate fresh-context process, separate worktree (for writes), and separate `IsolationEnvelope`** so orchestrator and worker context never share mutable state.

## Alternatives Considered

- **Option A: Skill-First Orchestration + Ad-Hoc Shell Scripts (Rejected):** Cannot guarantee hermetic flag injection, budget cutoffs, `diff_hash` verification, or crash recovery when an LLM ignores skill text (`Charter §5.2`, `AC-4`).
- **Option C: Daemon-First Server Platform (`cao-server` / `Gas Town`) (Rejected):** Introduces always-on daemon lifecycle, port/CSRF/DNS-rebinding surface, and multi-process state complexity forbidden before proving single-node value (`Charter N9`, `AC-12`).
- **MCP-Only Core Interface (Rejected for v1):** Codex removed `codex mcp-server`, MCP adds an extra permission surface across agents, and CLI invocation works uniformly across all 6 primary agents and bash users.

## Consequences & Risks

- **Positive:** Entire deterministic core can be unit/integration tested in CI with zero LLM keys (`Charter §12.4`). Zero daemon overhead when idle.
- **Negative / Risk:** Orchestrator LLMs shell out to `delegate ... --json` instead of native MCP tool schemas (mitigated in Phase 5 via a thin procedural delegation skill `D-07` and optional MCP shim).
- **Revisit Trigger:** Multi-user remote execution post-Phase 8 (`Charter N9`), or persistent cross-task daemon needs uncovered in Phase 5 dogfooding.

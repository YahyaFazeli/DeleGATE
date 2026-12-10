# ADR-002: Orthogonal 4-Plane Execution Architecture & Fail-Closed Isolation

| | |
|---|---|
| **Status** | **Accepted** (Ratified by Product Owner `2026-12-09`; offline `bwrap` & `docker` isolation verified on `COM-807`, `slirp4netns`/`pasta` absent so live proxy egress remains bounded/fail-closed) |
| **Maps To** | `D-01`, `D-04`, `Q-02`, `Q-16`, `A-03`, `AC-4`, `AC-6`, `R-02`, `R-09` |
| **Phase 1 Evidence** | `EV-02`, `EV-03`, `EV-04`–`EV-11` (`bwrap` EPERM in nested container `EV-10`) |

---

## Context

Phase 1 confirmed (`EV-02`, `EV-03`) that:
1. No surveyed coding agent natively enforces full T0/T1 isolation (FS outside workspace, host credential reads, egress, background processes, repo hooks/MCP).
2. Git worktrees isolate Git objects/refs only.
3. `herdr`/`hc` is explicitly not a sandbox (`EV-11`) and has 3 separate non-shared surfaces (`herdr 0.9.5`, `hc 0.1.23`, App).
4. On this nested Linux sandbox container, `bwrap 0.11.1` failed (`Operation not permitted` creating user namespaces, `EV-10`), whereas `docker 29.10.1` is installed.

## Decision (Proposed)

Separate execution cleanly into **four orthogonal contracts**:
1. **`AgentAdapter` (`C4`)**: Pure flag assembly, hermetic isolation env/flag mapping (`--bare`, `--ignore-rules`), session ID extraction, structured output & soft-denial parsing (`EV-07`), and native sandbox declarations.
2. **`RuntimeAdapter` (`C5`)**: Pure process/session hosting (`DirectSubprocess` headless default + `HerdrCoreAdapter` for durable/interactive panes, proving `AC-6` without leaking `herdr` types into Core). Supports both headless (`D-01` unattended default) and interactive modes.
3. **`IsolationProvider` (`C6`)**: Owns enforceable T0–T3 containment (`create` -> **`verify` startup canary `B1`–`B5`** -> `execute` -> `destroy`). Refuses unattended T0/T1 dispatch fail-closed on any canary failure.
   - **Backend selection for WSL2 (`Q-16` — Pending `V-01`/`V-02`):** Support both **`ContainerIsolationProvider`** (rootless OCI Docker/Podman `--network=none --read-only` + egress proxy socket) and **`BubblewrapIsolationProvider`** (`bwrap` + `slirp4netns` proxy). **Provisionally recommend `ContainerIsolationProvider` as the universal fail-closed unattended default if `bwrap` userns stays blocked or fragile under WSL2 kernels (`V-01`), switching to `bwrap` for low-latency T0/T1 only where `V-01`/`V-02` passes.**
4. **`WorkspaceProvisioner` (`C7`)**: Dedicated Git worktree/branch per writing worker, clean-state check, `.git/hooks` neutralized (`core.hooksPath=/dev/null`), diff & `diff_hash` computation.

## Alternatives Considered

- **Combined Agent+Runtime Wrapper Scripts (Rejected):** Couples CLI flag churn (`R-01`) to process/Herdr management (`R-09`), breaking `AC-6`.
- **Rely on Agent-Native Sandboxes + Worktrees (Rejected):** Fails Charter §9.2 & `AC-4c` (`EV-02`: Copilot built-in edits bypass OS sandbox; Codex opens host reads; `agy --sandbox` can silently no-op; OpenCode has no sandbox).
- **Treat Herdr as Both Runtime & Isolation Layer (Rejected):** Explicitly contradicted by `herdr-core/security.md` (`EV-11`).

## Consequences & Risks

- **Positive:** Adding a new agent needs only an `AgentAdapter`; swapping `bwrap` <-> OCI container needs zero changes to agents or strategies; `bwrap` container incompatibility is cleanly quarantined behind `IsolationProvider`.
- **Negative / Risk:** Running agents inside OCI containers adds container image setup & ~0.5–2s startup overhead (to be benchmarked in `V-01`), and requires passing CLI binary/node/auth mounts cleanly.
- **Revisit Trigger:** Completion of `V-01`, `V-02`, and `V-04` on the Product Owner's primary WSL2 host.

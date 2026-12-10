# DeleGATE — Architecture Decision Records & Register Sync Proposal

| | |
|---|---|
| **Authoritative Register** | [docs/decision-register.md](../../decision-register.md) (Reconciled `2026-12-09` following PO ratification of `ADR-001`–`ADR-007`) |
| **Status Discipline** | Every ADR ratified by Product Owner on `2026-12-09` is now marked **`Accepted`**; unresolved Phase 4/5/6 empirical calibrations remain clearly separated from governance approval. |
| **Related Baseline** | [Phase 1 Decision Register Proposal](../../research/phase-1/synthesis/phase-1-decision-register-proposal.md) |

---

## 1. ADR Index

| ADR ID | Decision Title | Mapped Register IDs | Current Status | Depends On / Next Action |
|---|---|---|---|---|
| **[ADR-001](ADR-001-hybrid-deterministic-core-and-interface.md)** | Hybrid Deterministic Core & CLI-First Interface | `D-03`, `D-06`, `Q-13`, `R-06` | **Accepted** (PO ratified `2026-12-09`) | Active Phase 3 baseline (`Option B`, CLI JSON) |
| **[ADR-002](ADR-002-orthogonal-agent-runtime-isolation-workspace-planes.md)** | Four-Plane Execution Separation (`Agent × Runtime × Isolation × Workspace`) & Fail-Closed T0/T1 | `D-01`, `D-04`, `AC-4`, `AC-6`, `Q-16`, `A-03` | **Accepted** (PO ratified `2026-12-09`) | Offline `bwrap` & `docker` verified on `COM-807`; `slirp4netns`/`pasta` absent (egress proxy fails closed) |
| **[ADR-003](ADR-003-technology-stack.md)** | Core Implementation Technology Stack (`Go` vs `Python 3.12+` vs `Rust`) | `D-08`, `Q-09`, `A-08` | **Accepted** (PO ratified `2026-12-09`: **Go >= 1.24**) | Host `go1.26.8 linux/amd64` verified |
| **[ADR-004](ADR-004-hybrid-storage-privacy-and-tombstones.md)** | Hybrid Local Storage, Project State Placement & Non-Disclosure Tombstones | `D-02`, `Q-07`, `Q-15`, `R-08` | **Accepted** (PO ratified `2026-12-09`) | `$XDG` placement + `90d` TTL + `AuditTombstone v1`; offline Phase 3 uses zero-dep JSONL/locked store matching `D-02` |
| **[ADR-005](ADR-005-capability-fingerprints-invalidation-and-thresholds.md)** | 14-Field Fingerprints, Event-Driven Invalidation & Epistemic Verification States | `Q-03`, `Q-04`, `Q-11`, `R-01`, `R-05` | **Accepted** (PO ratified `2026-12-09`) | Schema/invalidation active; `Q-11` variance & `V-07` numeric calibration scheduled in Phase 4 |
| **[ADR-006](ADR-006-selection-pipeline-and-worker-protocol.md)** | Dual-Gated Rules Selection, Effort-as-Escalation, Thin Skills & Prompt Protocol | `D-05`, `D-07`, `D-09`, `Q-06`, `Q-08`, `R-10` | **Accepted** (PO ratified `2026-12-09`) | Worker Protocol v0 & deterministic rules active; Phase 6 challengers deferred (`V-08`) |
| **[ADR-007](ADR-007-provider-quota-admission-and-hermetic-defaults.md)** | Per-Provider Quota Admission Guard, Outcome Separation & Hermetic Defaults | `Q-05`, `A-05`, `R-04`, `R-07` | **Accepted** (PO ratified `2026-12-09`) | Safe `max=2` consumer quota & hermetic defaults active; paid live concurrency benchmark (`V-05`) opt-in |

---

## 2. Explicit Record of Rejected Approaches

The following approaches appeared in Phase 1 external reports or ecosystem projects and are **explicitly rejected** in Phase 2:

| Rejected Approach | Source / Reference | Reason Rejected (Charter / Phase 1 Evidence) |
|---|---|---|
| **Skill-Only Orchestration (`Option A`)** | Track B `cli-agent-skills`, `skill-codex`; Track A `grok.md` style prompt control | Violates Charter §5.2 & `AC-4`. Prose cannot enforce tier isolation, hermetic flags, budget halts, or secret scrubbing (`claude-delegate-skill` v1→v2 lesson, `EV-15`). |
| **Daemon-First Platform / Microservices / Dolt (`Option C`)** | `Gas Town`, `overstory`, `CAO server`, `Vibe Kanban` | Premature distributed-systems complexity, daemon CVE attack surface, high churn/maintenance graveyard (`EV-14`), violates Charter N9 & §12.3. |
| **Git Worktrees as Security Containment** | Misconception flagged in Track B `claude.md` / `zed.md` | Worktrees isolate Git index/working files only (`EV-03`). Workers can still read `~/.ssh`, write `$HOME`, call external network, and spawn surviving daemons. |
| **Permission Bypass Flags Without External Sandbox** | `--dangerously-skip-permissions`, `--yolo`, `--allow-all` naked execution | Violates Charter §9.1 #3 & §9.2 (`TH-05`). Banned unless enclosed inside a startup-canary-verified `IsolationProvider`. |
| **Probabilistic Self-Approval / `--last` Session Resume** | `--assisted-approval`, `--approve-for-me`, `--continue`/`--last` | Probabilistic classifiers are detection/convenience, not enforcement; `--last` causes cross-worker session hijacking under concurrency (`EV-06`). |
| **Public Leaderboards & Default Learned/External Routers** | SWE-bench Verified (`59.4%` flawed), RouteLLM, SubQ Snap default | Disqualified by `EV-16` & `EV-19` (`LLMRouterBench` 400K zero lift, SubQ ZDR docs conflict, data egress risk `Charter §8.3`). |
| **Direct Adoption of AGPL / Unlicensed / Archived Repos** | `claude-squad` (AGPL-3.0), `cli-agent-skills` (`license: null`), `AutoGen`/`Daytona`/`overstory` | Incompatible with Apache-2.0 or dead maintenance (`EV-14`, `R-13`). Patterns only via clean-room design (`Charter §11`). |

---

## 3. Reconciled Register Sync Status (`2026-12-09`)

Following explicit Product Owner ratification of `ADR-001` through `ADR-007` on `2026-12-09`, `docs/decision-register.md` has been synchronized for all ADR-governed entries (`D-01`–`D-09`, `Q-03`, `Q-05`, `Q-07`, `Q-08`, `Q-09`, `Q-11`, `Q-13`, `Q-15`, `Q-16`):

| Register ID | Synchronized Status (`2026-12-09`) | Rationale / Traceability |
|---|---|---|
| **`D-01`** | **Accepted** (`DirectSubprocess` headless default; `Herdr` interactive/optional) | `ADR-002` ratified `2026-12-09`. |
| **`D-02`** | **Accepted** (Hybrid storage: JSON/YAML catalogs + SQLite WAL / Phase 3 locked local store + append-only `JSONL`) | `ADR-004` ratified `2026-12-09`. Zero-dependency offline store provides atomic `flock` leases + JSONL export compatible with future SQLite migration. |
| **`D-03`** | **Accepted** (`Option B`: Hybrid Deterministic Core; LLM orchestrator proposal-only) | `ADR-001` ratified `2026-12-09`. |
| **`D-04`** | **Accepted** (Worktree per writer + fail-closed `IsolationProvider`) | `ADR-002` ratified `2026-12-09`. |
| **`D-05`** | **Accepted** (Pins + Rules + Verified Evidence + Effort-as-Escalation; Phase 6 challengers opt-in after `V-08`) | `ADR-006` ratified `2026-12-09`. |
| **`D-06`** | **Accepted** (`CLI + Structured JSON` primary interface; thin Skills; optional MCP Phase 5+) | `ADR-001` ratified `2026-12-09`. |
| **`D-07`** | **Accepted** (Thin procedural Skills querying registry CLI; zero static capability facts) | `ADR-006` ratified `2026-12-09`. |
| **`D-08`** | **Accepted** (**`Go >= 1.24`** Primary Recommendation; host `Go 1.26.8`) | `ADR-003` ratified `2026-12-09`. |
| **`D-09`** | **Accepted** (Prompt-delivered `Worker Protocol v0` by default; optional Skills P5+) | `ADR-006` ratified `2026-12-09`. |
| **`Q-03` / `Q-11`** | **Accepted Mechanism (`Phase 4` calibrates numerics)** | `ADR-005` ratified `2026-12-09`; patch equivalence & variance `V-07` deferred to Phase 4. |
| **`Q-05` / `A-05`** | **Accepted Safe Baseline** (`max=2` consumer OAuth concurrency; API-key / proxy path for higher unattended concurrency) | `ADR-007` ratified `2026-12-09`; live provider load test `V-05` remains opt-in. |
| **`Q-07` / `Q-15`** | **Accepted** (`$XDG_DATA_HOME/delegate` + `$XDG_STATE_HOME/delegate`; `90d` transcripts; non-disclosure `AuditTombstone v1`) | `ADR-004` ratified `2026-12-09`. |
| **`Q-08` / `Q-13`** | **Accepted** (`TaskSpec v1` finite DAG; in-session or standalone CLI with isolated workers) | `ADR-006` & `ADR-001` ratified `2026-12-09`. |
| **`Q-09` / `A-08`** | **Accepted Linux/WSL2 v1 Baseline** (macOS experimental; native non-WSL2 Windows out of unattended v1 scope) | `ADR-003` + Deployment Model §3 ratified `2026-12-09`. |
| **`Q-14`** | **Open (Owner Phase 5; default human TTY approval)** | Preserved until Phase 5; `ApprovalRequest v1` enforces human approval by default. |
| **`Q-16`** | **Accepted Fail-Closed Multi-Backend Strategy** (`ContainerIsolationProvider` + `BubblewrapIsolationProvider`) | `ADR-002` + `Contract 06`; both `bwrap` and `docker` `--network=none` offline containment verified on `COM-807`, while `slirp4netns`/`pasta` absence leaves connected network proxies unavailable (`E_ISOLATION_UNAVAILABLE`). |
| **`A-07`** | **Open / Conservatively Enforced** (Herdr skills assumed user-managed; DeleGATE never mutates user agent config) | Enforced by `hermetic_extensions = true` & Charter §12.7. |

### Candidate New Register Entries (Preserved from Phase 1 Proposal, Awaiting PO Numbering)
1. **Execution Isolation Provider Contract (`IsolationProvider`)** — codified in `ADR-002` & `Contract 06`.
2. **Provider-Level Quota & Concurrency Guard (`QuotaPool`)** — codified in `ADR-007` & `Contract 09`.
3. **Hermetic & Non-Recursion Unattended Defaults** — codified in `ADR-007` & `Contract 03`.

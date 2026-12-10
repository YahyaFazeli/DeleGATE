# DeleGATE Decision Register

| | |
|---|---|
| **Status** | Living document, reviewed at every phase gate |
| **Governs** | Proposed defaults, assumptions, open questions, risks |
| **Charter** | [charter.md](charter.md) (takes precedence on conflict) |

Entries are referenced from the charter by ID. Every entry names the phase in which it should be resolved or reviewed. When a decision is made, its status changes to **Accepted** (or **Rejected**) along with the evidence and date. Entries are not deleted.

Status values: **Proposed** (recommended default, not yet validated) · **Open** (no recommendation yet) · **Accepted** · **Rejected** · **Superseded**.

---

## 1. Decisions with alternatives

### D-01 Worker execution mode
- **Status:** Accepted (`2026-12-09`, via [ADR-002](architecture/decisions/ADR-002-orthogonal-agent-runtime-isolation-workspace-planes.md)) · **Resolve in:** Phase 1 (evidence), Phase 2 (decision)
- **Alternatives:**
  - *Interactive TUI in terminal panes* (current Herdr experiment). Observable and allows intervention, but output is harder to parse, readiness and completion detection is heuristic, and approval prompts can block.
  - *Headless, non-interactive invocation* with structured output. Parseable, scriptable, and reproducible, but less observable, and not every agent may support it fully.
  - *Both, chosen per task.*
- **Recommendation:** support both behind the agent and runtime adapter boundary. Default to headless for diagnostics and unattended runs, and to interactive panes for supervised work.
- **Validating evidence:** per-agent headless support, output structure, and permission behavior (Phase 1). Startup and completion reliability in both modes (Phase 3 smoke runs).

### D-02 Registry and record storage
- **Status:** Accepted (`2026-12-09`, via [ADR-004](architecture/decisions/ADR-004-hybrid-storage-privacy-and-tombstones.md); offline Phase 3 uses locked JSON state + append-only JSONL preserving SQLite WAL export/migration path) · **Resolve in:** Phase 2
- **Alternatives:** human-readable files in git (YAML/JSON/JSONL), an embedded database, or a hybrid.
- **Recommendation:** hybrid. Curated, slowly changing artifacts (agent catalog, task suites, policies) as versioned files. High-volume append-only records in a local store whose format is chosen in Phase 2, with export to an open format.
- **Trade-offs:** files are diff-able and reviewable but scale and query poorly. Databases query well but are opaque in review.
- **Validating evidence:** expected record volume and query needs from the Phase 2 contract examples.

### D-03 Orchestrator architecture
- **Status:** Accepted (`2026-12-09`, via [ADR-001](architecture/decisions/ADR-001-hybrid-deterministic-core-and-interface.md): Option B Hybrid Deterministic Core) · **Resolve in:** Phase 2
- **Alternatives:**
  - *LLM-session orchestrator only* (skills plus ad hoc shell, like the current experiment). Fastest to start, but enforcement and records depend on LLM compliance.
  - *Deterministic program only.* Robust, but loses flexible planning and adjudication.
  - *Hybrid:* a deterministic core (enforcement, lifecycle, workspace, records) exposed through an interface, with an LLM orchestrator session as one client.
- **Recommendation:** hybrid. It is required by charter §5.2 (proposals vs. enforcement).
- **Validating evidence:** Phase 3 shows that the core enforces policy with no LLM in the loop.

### D-04 Repository isolation mechanism
- **Status:** Accepted (`2026-12-09`, via [ADR-002](architecture/decisions/ADR-002-orthogonal-agent-runtime-isolation-workspace-planes.md), with mandatory execution-sandbox pairing) · **Resolve in:** Phase 2
- **Alternatives:** git worktrees, full clones, containers or VMs, or a combination.
- **Recommendation:** a worktree or branch per writing worker by default, always paired with an execution sandbox that enforces the tier (charter §9.2). Containers are one option for T2/T3 or for agents with insufficient native enforcement. No sandbox technology is chosen yet (Q-02, Q-16).
- **Caveat:** worktrees isolate *repository state* only. They do not provide filesystem isolation outside the repository, network isolation, process isolation, or credential isolation. Tests and builds commonly write to caches, temp directories, and user-level locations (charter §9.3). Those effects must be prevented by enforceable execution-sandbox controls and policy-designated per-worker locations, not by the worktree. Detection supplements but does not replace enforcement (charter §9.2).
- **Validating evidence:** Phase 1 sandbox survey. Phase 3 scope-violation tests and checks for out-of-workspace side effects.

### D-05 Default selection mode
- **Status:** Accepted (`2026-12-09`, via [ADR-006](architecture/decisions/ADR-006-selection-pipeline-and-worker-protocol.md): Pins + deterministic rules over verified evidence + effort-as-escalation; Phase 6 challengers opt-in) · **Resolve in:** Phase 2 (initial), Phase 6 (review)
- **Alternatives:** manual only; rule-based over evidence; orchestrator-LLM; lightweight model; external router.
- **Recommendation:** rule-based over verified evidence with manual override. The orchestrator LLM may propose alternatives within policy. Model-based and external selectors are opt-in. Selection is possible per task or per stage, with user pins (charter §8.2).
- **Cold start:** with missing or weak evidence, selectors follow charter §8.5. The default cold-start policy (configured preference order vs. asking the user vs. bounded exploration) is decided together with this entry.
- **Validating evidence:** Phase 6 selector comparison on recorded tasks.

### D-06 Interface exposed to orchestrators and humans
- **Status:** Accepted (`2026-12-09`, via [ADR-001](architecture/decisions/ADR-001-hybrid-deterministic-core-and-interface.md): CLI + structured `--json` primary; optional thin Skills / Phase 5+ MCP) · **Resolve in:** Phase 2
- **Alternatives:** CLI, MCP server, library API, or several of these.
- **Considerations:** a CLI is universal across agents and humans. MCP gives structured tool access but is itself a permission surface, and support differs between agents. A library suits only a single host language.
- **Validating evidence:** Phase 1 survey of which interfaces each candidate orchestrator agent can use reliably.

### D-07 Generating skills from the registry
- **Status:** Accepted (`2026-12-09`, via [ADR-006](architecture/decisions/ADR-006-selection-pipeline-and-worker-protocol.md): thin procedural skills querying registry CLI) · **Resolve in:** Phase 2 (approach), Phase 5 (implementation)
- **Alternatives:** hand-written skills; skills fully generated from the registry; thin hand-written procedural skills with generated or queried fact sections.
- **Recommendation:** thin hand-written procedures that query the registry at use time or include generated sections. No hand-copied capability facts.
- **Validating evidence:** whether agents reliably follow skills that defer facts to a query (Phase 5).

### D-08 Technology stack
- **Status:** Accepted (`2026-12-09`, via [ADR-003](architecture/decisions/ADR-003-technology-stack.md) Primary Recommendation: **Go >= 1.24**; verified host toolchain `Go 1.26.8`) · **Resolve in:** Phase 2
- **Selection criteria:** process and terminal control on Linux, macOS, and WSL; ease of contribution; distribution (single binary vs. package manager); schema and validation tooling; testability of the deterministic core; minimal dependency footprint.
- **Deliberately not decided in Phase 0.**

### D-09 Delivering the worker protocol
- **Status:** Accepted (`2026-12-09`, via [ADR-006](architecture/decisions/ADR-006-selection-pipeline-and-worker-protocol.md): prompt-delivered `Worker Protocol v0` by default) · **Resolve in:** Phase 2
- **Alternatives:** install a DeleGATE skill into each agent's configuration, or deliver the worker protocol (result format, scope rules, reporting) inside each task prompt.
- **Recommendation:** prompt-delivered by default. It is portable, versioned per run, and needs no mutation of user agent configuration. Installed skills are an optional optimization.
- **Validating evidence:** protocol adherence rates in Phase 3 smoke runs.

---

## 2. Assumptions

Each assumption is something the charter currently relies on but has not verified.

| ID | Assumption | Verify in | If false |
|---|---|---|---|
| A-01 | At least three of the listed agents can run non-interactively with configurable permission modes. | Phase 1 | Fewer agents usable unattended; rely on interactive mode plus external sandboxing. |
| A-02 | Agents expose model selection and, for some, an effort or reasoning control through CLI flags or config. | Phase 1 | Fingerprints are coarser; selection limited to agent level for those agents. |
| A-03 | Herdr's control surface (create pane, send input, read output, detect state) is scriptable enough for a runtime adapter. | Phase 1 | Herdr becomes an observation layer only; execution happens via a subprocess runtime. |
| A-04 | Git worktrees are acceptable for isolating concurrent writers in target repositories. | Phase 1–2 | Use full clones or containers, at higher cost. |
| A-05 | The user's existing subscriptions and quotas permit a meaningful volume of diagnostic runs. | Phase 1 (estimate), Phase 4 (actual) | Reduce suite size, increase reuse of production-run evidence, lower verification thresholds and label them. |
| A-06 | Usage and cost data is at least partially available from some agents. | Phase 1 | Record `unknown`; rely on time and outcome metrics. |
| A-07 | The Herdr skill currently installed in some agents is user-managed environment state, not a DeleGATE artifact. | Phase 1 | Clarify ownership before Phase 3 modifies any agent configuration. |
| A-08 | The initial user is a single developer on Linux/WSL2; team and multi-OS use come later. | Product owner | Revisit portability priorities and N9. |

---

## 3. Open questions

| ID | Question | Owner phase |
|---|---|---|
| Q-01 | For each listed agent: headless support, structured output, permission and sandbox modes, model and effort controls, MCP and skill support, session resume, usage reporting? | 1 |
| Q-02 | Which permission and sandbox guarantees does each agent enforce natively, and which require an external boundary? | 1 |
| Q-03 | Which fingerprint changes invalidate evidence (any version change, minor or major only, model change only)? How should stale evidence be weighted? | **Accepted baseline (2026-12-09, `ADR-005`)**: any 14-field fingerprint or `suite_version` change marks cells `STALE`; patch decay calibrated in Phase 4 (`V-07`) |
| Q-04 | How do we detect the actual model used when agents report only aliases or nothing? | **Accepted baseline (`ADR-005`, `Contract 03`)**: record requested/configured/observed separately, emit `"unknown"` explicitly when omitted; live validation `V-03` pending |
| Q-05 | What are the terms-of-service and rate-limit implications of automated or parallel use of each agent, especially subscription-based ones? | **Accepted baseline (`2026-12-09`, `ADR-007`)**: `max_concurrent_workers=2` safe default on consumer OAuth pools, API-key opt-in for higher concurrency, `TERMINAL_RATE_LIMITED` separated; paid fleet tests require opt-in |
| Q-06 | Which decision-model candidates (for example, SubQ decision models, Claude Haiku, local models) are viable, at what cost, latency, and data-sharing profile? | **Deferred to Phase 6 (`ADR-006`, `V-08`)** |
| Q-07 | Where should per-project state live (inside the target repo, the user's home directory, or configurable), and what may be committed to target repos? | **Accepted (`2026-12-09`, `ADR-004`)**: `$XDG_DATA_HOME/delegate` & `$XDG_STATE_HOME/delegate`; optional `.delegate/` read-only narrowed policies only |
| Q-08 | What is the minimum viable task-spec format that is expressive enough for split strategies and stage-level selections and pins (charter §8.2) without becoming a workflow language? | **Accepted (`2026-12-09`, `ADR-006`, `Contract 01`)**: declarative finite acyclic `TaskSpec v1` DAG |
| Q-09 | Is native macOS and Windows support required for the first public release, or is Linux/WSL sufficient? | **Accepted Linux/WSL2 v1 target (`2026-12-09`, `ADR-003` + Deployment Model §3)**; macOS experimental; non-WSL2 Windows out of unattended v1 scope |
| Q-10 | Which task categories matter most to the product owner's real workflows, to prioritize Phase 4 suites? | Product owner, by Phase 4 |
| Q-11 | What numeric thresholds define "verified" (trials, pass rate) and reproducibility tolerance, given budget constraints? | **Formula accepted (`2026-12-09`, `ADR-005`)**: `C1 = 3/3` + `B1-B5`; numeric `C2` thresholds calibrated in Phase 4 (`V-07`) |
| Q-12 | Which reference projects contain ideas worth adopting, and are any candidates for direct reuse after license and security review? | Resolved in Phase 1 synthesis (`clean-room` stance preserved) |
| Q-13 | Should the orchestrator be able to run inside the same agent session the user is interacting with, or always as a separate session? | **Accepted (`2026-12-09`, `ADR-001`)**: allow standalone or in-session CLI launch; workers ALWAYS run in separate isolated processes/worktrees/envelopes |
| Q-14 | What integration approval model is preferred: always human, policy-based auto-merge into a staging branch, or configurable? | Product owner, by Phase 5 (default: human TTY approval via `ApprovalRequest v1`) |
| Q-15 | **Record privacy and retention:** what are the default retention periods and deletion procedures for transcripts, diagnostic artifacts, and other records? How are accidentally captured secrets found and removed from records, transcripts, and derived artifacts (and how does the user rotate them)? How is append-only integrity reconciled with privacy deletion (for example, tombstone records, separating immutable metadata from deletable content, or per-record encryption with key deletion)? Whatever the mechanism, tombstones and other retained metadata must meet the non-disclosure constraints in charter §10.2: no removed values, fragments, hashes, or revealing context. Removal must also reach copies in derived artifacts and indexes. | **Accepted (`2026-12-09`, `ADR-004`)**: redact at ingest; `90d` raw transcript TTL; `7d` orphaned worktree cleanup; `AuditTombstone v1` with strict non-disclosure fields |
| Q-16 | For each agent and runtime, which enforceable controls will **prevent** unauthorized out-of-workspace operations (writes to caches, temp, and user-level locations; background processes; ports; network; credential reads)? Which detection and monitoring controls will confirm that enforcement held? Which per-worker locations may policy designate as writable? Configurations that can only detect violations are classified as supervised-only or as a lower verified tier (charter §9.2). Informed by Phase 1 findings on Q-02. No technology is prescribed. | **Accepted (`2026-12-09`, `ADR-002`, `Contract 06`)**: `bwrap` (`--unshare-all`) and hardened Docker (`--network=none --read-only`) offline isolation verified on `COM-807`; connected proxy (`T2` / remote `model_api_proxy`) remains fail-closed until `slirp4netns`/`pasta` or Unix-socket host proxy is provisioned |

---

## 4. Risks

Likelihood (L) and impact (I) are rated H/M/L.

| ID | Risk | L | I | Mitigation | Review |
|---|---|---|---|---|---|
| R-01 | **CLI volatility:** flags, output formats, and behavior change between releases, breaking adapters and invalidating evidence. | H | H | Thin adapters; version-aware fingerprints; automated smoke suite after upgrades; staleness marking. | Every phase |
| R-02 | **Unattended execution infeasible** for some agents under bounded permissions. | M | H | Phase 1 feasibility matrix; external sandboxing; per-tier capability gaps recorded; exclude agents at tiers they cannot support. | 1, 3 |
| R-03 | **Evaluation cost and low statistical power:** too few trials to distinguish configurations. | H | M | Tiered suites; cheap operational checks first; report uncertainty honestly; reuse production-run evidence as *observed*. | 4 |
| R-04 | **Terms-of-service or rate-limit conflicts** with automated or parallel use. | M | H | Review terms in Phase 1; respect limits; configurable concurrency; never circumvent provider controls. | 1 |
| R-05 | **Opaque model identity** weakens fingerprints and comparisons. | H | M | Record requested vs. resolved; mark `unknown`; probe where legitimately possible. | 1, 3 |
| R-06 | **Scope creep:** building platform breadth before proving value. | H | H | Phase gates; vertical-slice principle; usefulness criterion AC-12; defer learning and automation until evidence exists. | Every gate |
| R-07 | **Prompt injection** via repository content or worker output steering the orchestrator. | M | H | Untrusted-output handling; deterministic enforcement independent of LLM compliance; adversarial tests. | 2, 3, 6 |
| R-08 | **Secret leakage** via worker environments, transcripts, or records. | M | H | Environment minimization; redaction; secret-file scope exclusion; local-only records; governed secret purge and retention (Q-15). | 2, 3 |
| R-09 | **Herdr coupling** leaking into core abstractions. | M | M | Second runtime in Phase 3 (AC-6); runtime-adapter contract reviewed in Phase 2. | 2, 3 |
| R-10 | **LLM-judge bias** distorting adjudication and evidence. | H | M | Objective signals first; blind and shuffled comparisons; cross-family judges; agreement tracking. | 6 |
| R-11 | **Feedback-loop lock-in:** history-based routing stops exploring alternatives. | M | M | Exploration budget; staged learning; periodic re-evaluation. | 7 |
| R-12 | **Benchmark contamination:** public tasks in training data inflate results. | M | M | Private or novel fixtures; hidden tests; seeded defects. | 4 |
| R-13 | **Licensing and provenance issues** from studying or reusing reference projects. | L | H | Clean-room default; license review and approval before any reuse; attribution. | 1, 8 |
| R-14 | **Maintenance burden** of many adapters for fast-moving agents in a small project. | H | M | Adapter contract kept minimal; onboarding automation; community extension model; prioritize agents by evidence of value. | 7, 8 |

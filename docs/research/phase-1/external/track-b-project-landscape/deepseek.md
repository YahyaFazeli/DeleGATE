# DeleGATE Phase 1 — External Research Track B: Existing Project & Architecture Landscape

**Report ID:** `agent-01`
**Intended location:** `docs/research/phase-1/external/track-b-project-landscape/agent-01.md`
**Status:** Complete report returned inline. The research environment did not expose the DeleGATE repository, so the file could not be saved at the stated path. The Markdown below is the deliverable and can be committed verbatim.

---

## 1. Executive Summary

The ecosystem around multi-agent coding delegation is **broad, young, and highly fragmented**. It is possible to identify several distinct architectural families, but almost no project currently combines all of DeleGATE's intended capabilities in a provider-neutral, evidence-governed, evaluable form.

Three observations stand out:

1. **CLI-level delegation is real and already usable.** Projects such as `taherfarg/claude-delegate-skill`, `billythekidz/cli-agent-skills`, `wywwzjj/adversarial-peers`, and `skills-directory/skill-codex` demonstrate that coding agents can be invoked headlessly across provider boundaries today, with timeouts, sandbox modes, and review loops. These are mostly **skill-shaped wrappers**, not orchestration platforms, but they contain reusable ideas about brief writing, fresh-context review, and evidence-gated completion.

2. **Runtime and workspace isolation are converging on Git worktrees, but for repository isolation, not execution sandboxing.** Projects such as `generalaction/emdash`, `swarmgit`, `sdd-parallel`, `gitagent`, and `opencode-worktree` use Git worktrees to prevent workers from overwriting each other's changes. This solves a real coordination problem but does **not** replace container or OS-level sandboxing. Several projects layer Docker on top for environment-sensitive work.

3. **No inspected project offers a production-grade, provider-neutral evaluation and adjudication layer.** Adversarial review exists as a pattern (`adversarial-peers`, `review-sidecar`, `ADRA`), and some projects implement risk-tiered gates (`claude-delegate-skill`), but evaluation is usually either **LLM-as-judge without evidence binding** or **deterministic checks without cross-model adjudication**. DeleGATE's strongest differentiator is likely to be the **separation of orchestration, execution, policy, evidence, and adjudication**, with a capability registry that is not hard-wired to a single agent or model family.

The most reusable architectural ideas are: **adapter-based agent invocation**, **worktree-per-worker isolation**, **risk-tiered evidence gates tied to a diff hash**, **fresh-context adversarial review**, **deterministic pre-scheduling of parallel work**, and **socket/CLI-based runtime control**. The most dangerous anti-patterns are: **implicit trust in worker output**, **sandbox-as-afterthought**, **skill sprawl without a capability registry**, **LLM-only adjudication without deterministic grounding**, and **over-coupling to one vendor's plugin or session model**.

---

## 2. Research Methodology

### 2.1 Scope and constraints

This investigation was conducted independently. No candidate project was installed, cloned, or executed. No DeleGATE code was modified. Evidence was gathered from public GitHub repositories, raw documentation files, package registries, and official documentation sites. Where source code could be inspected through raw files or rendered repository pages, it was inspected. Where only search-result snippets were available, that limitation is stated.

### 2.2 Search strategy

Searches were performed across GitHub, PyPI, npm, official documentation sites, and technical articles. The following query families were used:

- Known reference repositories by name.
- "multi-agent coding orchestration", "cross-CLI agent delegation", "adversarial review agent", "git worktree agent isolation".
- "MCP delegation", "Agent2Agent protocol", "capability registry agent skills".
- "evidence-based agent evaluation", "agent-as-a-judge", "policy engine agent permissions".
- "Herdr runtime socket API", "agent adapter runtime pattern".

### 2.3 Inclusion and classification criteria

Projects were included if they addressed at least one of the research areas (delegation, runtime, workspace isolation, skills/protocols, evaluation, or policy). Each project was classified as:

- **Full orchestration platform** — manages tasks, workers, lifecycle, and integration.
- **Runtime/workspace layer** — provides execution, terminal, or isolation primitives.
- **Skill or plugin collection** — provides procedural instructions or wrappers, not a full platform.
- **Evaluation/review component** — focuses on adjudication or evidence.
- **Conceptual/demo** — demonstrates a pattern without production maturity.

Maintenance status was assessed from repository activity, release cadence, documentation depth, and issue/PR presence. Star counts were not used as a proxy for quality.

### 2.4 Limitations

- Several projects are very new (2025–2026). Maturity claims are therefore provisional.
- Some repositories were only accessible through rendered README pages, not full source trees. Where implementation details could not be verified, this is noted.
- The Herdr ecosystem is partially documented through third-party field guides (`awesome-herdr`) rather than the official repository alone; this is flagged as a secondary source.
- No empirical benchmarking of candidate projects was performed. Evaluation claims in this report are architectural, not performance-based.

---

## 3. Existing Project Landscape

The landscape can be divided into five architectural families. Table 1 summarises the most relevant projects.

| Project | Family | Primary contribution | License | Maturity signal |
|---|---|---|---|---|
| `taherfarg/claude-delegate-skill` | Skill + engine | Risk-tiered evidence gates, cross-model review, git worktrees | Not verified in snippet | Active, documented, Python stdlib engine |
| `billythekidz/cli-agent-skills` | Skill collection | Portable direct CLI delegation, supervisor with retained processes | Not verified | Active, tests, cross-platform |
| `skills-directory/skill-codex` | Skill/plugin | Claude→Codex delegation, model and sandbox selection | Not verified | Active, plugin marketplace |
| `wywwzjj/adversarial-peers` | Skill/plugin | Peer-agent adversarial review, design sparring, multi-turn collaboration | Not verified | Active, multi-agent plugin support |
| `herdrdev/herdr` | Runtime | Persistent terminal runtime, socket API, agent-native pane control | Not verified in snippet | Active, v0.4.0, multi-agent support |
| `generalaction/emdash` | Orchestration/UI | Provider-agnostic parallel agents, worktree-per-task, Docker option | Not verified | Active, YC W26, 10+ CLIs |
| `swarmgit` | Orchestration | LLM-driven task splitting, worktree branches, merge strategies | Not verified | Active, PyPI package |
| `sdd-parallel` | Scheduler/isolator | Deterministic wave scheduling, AST-aware blast-radius guards | MIT (reported) | Active, PyPI package, documented architecture |
| `gitagent` | Workspace manager | Shared worktree, per-file locks, MCP-first, audit log | Not verified | Active, PyPI package |
| `review-sidecar` | Review component | Adversarial diff review as external reviewer, reporting-only | Not verified | Recent, documented pattern |
| `ADRA` | Review component | Deterministic-first adversarial critic with evidence and human escalation | Not verified | Active, PyPI and GitHub |
| `agt-team` | Orchestration bridge | Unified interface for multiple CLIs, sessions, DAG workflows, artifacts | Not verified | Active, PyPI package |
| `codeg` | Workspace/UI | Session aggregation, multi-agent collaboration, Rust server + web UI | Apache-2.0 (reported) | Active, Docker/server options |
| `swe-forge` | Pipeline framework | LangGraph-based multi-agent software development with quality gates | Not verified | Active, PyPI package |
| `agent-as-a-judge` | Evaluation framework | Agentic evaluator for code generation, DevAI benchmark | Research license (not verified) | Research code, ICML 2025 |

**Table 1.** Landscape overview. "Not verified" means the license or maturity claim was not confirmed from the primary repository during this investigation.

A second tier of relevant but less central projects includes `opencode-worktree`, `worktree` Go package for subagent isolation, `agentic-team`, `openswarm`, `kubeswarm`, `agenter`, and `agentpolicy`. These are referenced where they contribute a specific pattern.

---

## 4. Detailed Analysis of the Most Relevant Projects

### 4.1 `taherfarg/claude-delegate-skill`

**What problem it solves.** It turns Claude Code into an orchestrator that delegates coding to Codex CLI and review/research to Gemini via Antigravity CLI, using existing subscriptions rather than API keys.

**How it solves it.** A stdlib Python engine called `delegate` runs workers and reviewers with timeouts, scans for secrets, and refuses to mark a task done until required checks pass on the **current diff hash**. Completion requirements are risk-tiered:

- **Low risk** (docs, CSS, images): every project gate passes.
- **Medium risk**: gates pass plus a clean review from a model that did not write the code.
- **High risk** (auth, migrations, SQL, billing, CI, dependency manifests): gates pass, **both** reviewers clean, and a human `delegate approve` in a real terminal.

Claude cannot approve on the user's behalf; approval requires an interactive console and refuses piped input. Workers run in independent git worktrees, and review is performed by "goldfish reviewers" with fresh context that never see the chat.

**Genuinely reusable ideas.**
- **Risk-tiered completion criteria** derived from the files a task touches, not from a global policy.
- **Evidence tied to a content hash** (`diff_hash`), so a one-line edit invalidates all prior checks.
- **Fresh-context reviewer** as a distinct role from the implementer.
- **Human approval as a non-delegable capability** enforced by an interactive terminal requirement.
- **Stdlib-only engine** to reduce supply-chain risk.

**Limitations.**
- Claude Code is the mandatory orchestrator; there is no evidence of a provider-neutral orchestration API.
- The review model set is small (Codex, Gemini/Antigravity) and provider-bound.
- "Goldfish reviewers" are still LLM judges; the engine does not appear to use deterministic adjudication beyond project gates.
- The engine is a Python CLI called by a skill, not a long-running orchestration service.

**What would need to change to fit DeleGATE.** The risk-tier and diff-hash evidence model could be retained almost unchanged. The Claude-specific orchestration would need to be replaced by an adapter layer. The reviewer role would need to become a first-class participant in an adjudication protocol, not a skill-invoked subprocess. The human approval mechanism is directly reusable as a policy pattern.

**Direct code reuse.** The engine is small and stdlib-only, which makes it a candidate for **pattern-level reuse** after license review. It is not a full orchestration platform and should not be adopted as DeleGATE's core.

---

### 4.2 `billythekidz/cli-agent-skills`

**What problem it solves.** It provides portable Agent Skills for delegating bounded tasks directly to local Claude Code, Codex CLI, and Antigravity CLI processes, without requiring a central server or MCP handoff.

**How it solves it.** Each skill wraps a CLI invocation (`claude`, `codex exec`, `agy`) and an `orchestrator-cli` skill coordinates GitHub Issues or offline Markdown records with CAO-inspired `assign`/`handoff` semantics, preferring headless workers. A lightweight supervisor can retain a worker process and send multiple prompts into the same process, capturing native session state and JSONL logs. The test suite runs without provider credentials, which is a meaningful maturity signal.

**Genuinely reusable ideas.**
- **Direct CLI invocation as the lowest-common-denominator adapter.** No SDK required.
- **Retained-process supervisor** with session capture, so multiple turns can share a worker without restart.
- **Assign/handoff semantics** as a minimal task contract.
- **Credential-free contract tests** for adapter onboarding.

**Limitations.**
- The orchestrator is still a skill inside a host agent; it is not a standalone delegation service.
- The "CAO-inspired" semantics are not a formal protocol and may not survive multi-worker concurrency.
- Workspace isolation is not a primary focus; the supervisor is process-level, not repository-level.
- Platform support relies on tmux or `pywinpty` for PTY backends, which adds operational complexity.

**What would need to change to fit DeleGATE.** The direct-CLI adapter pattern is directly applicable. The supervisor's retained-process model is useful for interactive workers but would need to be complemented by worktree isolation and a formal task/result contract. The assign/handoff vocabulary is a candidate input to DeleGATE's task protocol but should not be treated as a complete protocol.

**Direct code reuse.** The adapter wrappers and supervisor are small enough to study for pattern extraction. Direct reuse would require license verification and a security review of subprocess handling.

---

### 4.3 `skills-directory/skill-codex`

**What problem it solves.** It enables Claude Code to invoke the Codex CLI for analysis, refactoring, and editing, with explicit model selection, reasoning effort, and sandbox mode.

**How it solves it.** The skill runs `codex exec` with a selected model, reasoning effort, and sandbox mode (default `read-only` for analysis). It suppresses thinking-token stderr to avoid context bloat and provides a skip-flag permission gate. Installation is via a Claude Code plugin marketplace or standalone skill copy.

**Genuinely reusable ideas.**
- **Explicit sandbox mode selection per delegation** (read-only vs write-capable), rather than implicit permissions.
- **Model and reasoning-effort selection as task parameters**, not hard-coded defaults.
- **Context hygiene** by suppressing verbose stderr and summarising output.

**Limitations.**
- It is a one-directional Claude→Codex bridge, not a general multi-agent orchestrator.
- No review/adjudication layer; output is summarised by the host agent.
- Depends on Codex CLI semantics and version-specific model names, which is brittle.
- Plugin installation couples it to Claude Code's plugin model.

**What would need to change to fit DeleGATE.** The sandbox-mode and model-selection parameters are useful inputs to an agent adapter contract. The skill should be decomposed into (a) a capability descriptor and (b) a procedural wrapper, so that DeleGATE can query capabilities without loading the whole skill.

**Direct code reuse.** Low. The value is in the parameterization pattern, not the code.

---

### 4.4 `wywwzjj/adversarial-peers`

**What problem it solves.** It provides peer-agent skills for adversarial code review, design sparring, debugging, and delegated implementation across Codex, Claude Code, and Antigravity.

**How it solves it.** Each plugin (`codex-peer`, `cc-peer`, `agy-peer`) wraps a CLI invocation (`codex exec --json`, `claude -p`, `agy --print`) and exposes the same workflows across agents. Workflows include adversarial/steerable review, standard review, design analysis, and debug investigation. The user chooses the agent explicitly, and explicit user overrides take precedence. Installation supports Codex plugins, Claude Code plugins, and the open Agent Skills CLI.

**Genuinely reusable ideas.**
- **Role-based peer selection** (reviewer, sparring partner, debugger) rather than fixed agent identity.
- **Cross-agent workflow parity**: the same workflow can be executed by any peer, which is a step toward provider neutrality.
- **Explicit user override** as a first-class control.
- **Streaming JSON output** (`--json`, `stream-json`) for structured worker communication.

**Limitations.**
- The "adversarial" dimension is prompt-driven, not evidence-adjudicated. There is no deterministic conflict resolution.
- No workspace isolation model is documented; concurrent writes could collide.
- Plugin installation and CLI version compatibility are fragile (`verified on v0.145.0`, `v1.5.9/v1.5.10`, etc.).
- The orchestrator remains a host agent, not an independent process.

**What would need to change to fit DeleGATE.** The peer-role abstraction and cross-agent workflow parity are directly relevant to DeleGATE's dynamic role assignment. The adversarial prompt patterns can inform a reviewer protocol, but DeleGATE would need to add evidence binding and adjudication. The plugin-installation model is not suitable as a core dependency.

**Direct code reuse.** The wrapper scripts are small and could be adapted, but the project is primarily a skill collection. Direct code reuse should follow license and supply-chain review.

---

### 4.5 `herdrdev/herdr`

**What problem it solves.** Herdr is a persistent, agent-native terminal workspace and runtime for coding agents. It keeps terminals alive after disconnect, restores layouts, and lets agents drive other agents through a CLI and socket API.

**How it solves it.** A background server owns terminals and pane state. Agents can spawn panes, send prompts or commands, inspect state, and wait until another agent is genuinely blocked. Status is exposed as `working`, `blocked`, or `idle`. The runtime supports Claude Code, Codex, Cursor, OpenCode, Grok, and others without wrapping them; it owns their terminals. A local socket API provides request/response control and event subscription, while the CLI is the recommended automation surface.

**Genuinely reusable ideas.**
- **Runtime owns terminals, agent adapter owns invocation.** This is a clean separation of concerns.
- **Blocked/idle/working state** as a first-class worker lifecycle signal.
- **Agent-to-agent socket control** for coordination without shared memory.
- **Detach/reattach and remote machine support** for long-running work.
- **Plugins for panes and workflows.**

**Limitations.**
- Herdr is a **terminal runtime**, not a delegation policy engine. It does not provide task contracts, evidence stores, or adjudication.
- The socket API is local and not designed as a cross-machine agent protocol, though remote machines are supported.
- Session restoration after a server restart does not preserve original processes; it resumes supported agent sessions.
- The ecosystem is young; third-party field guides are not a substitute for official architectural documentation.

**What would need to change to fit DeleGATE.** Herdr is a strong candidate for the **runtime adapter layer** if DeleGATE wants persistent, observable workers. DeleGATE would still need to own task contracts, capability registry, policy enforcement, and evidence. The socket API could be wrapped behind a DeleGATE runtime adapter, keeping Herdr optional.

**Direct code reuse.** Not recommended as a core dependency. Herdr is a Rust binary and a full runtime; DeleGATE should integrate through its CLI/socket API rather than embedding it.

---

### 4.6 `generalaction/emdash`

**What problem it solves.** Emdash lets developers run multiple coding agents in parallel, each in its own Git worktree, either locally or over SSH. It supports 10+ CLI agents and can run a PR in its own Docker container.

**How it solves it.** Each agent runs as a task in its own worktree. The UI allows side-by-side diff review. Docker is available when the environment matters. It is provider-agnostic and local-first.

**Genuinely reusable ideas.**
- **Worktree-per-task** as the default isolation unit.
- **Provider-agnostic CLI support** through a common task abstraction.
- **Docker as an optional execution sandbox** separate from repository isolation.
- **Side-by-side diff review** as a human-in-the-loop integration pattern.

**Limitations.**
- Emdash is a desktop/UI-centric "Agentic Development Environment", not a headless orchestration API.
- It does not document an evidence model, adjudication protocol, or capability registry.
- Docker integration is optional and environment-focused, not a default security boundary.
- The orchestration logic is likely UI-driven, which limits programmatic composability.

**What would need to change to fit DeleGATE.** The worktree+Docker separation is directly applicable. Emdash's task model could inform a workspace adapter contract, but DeleGATE should not depend on a desktop UI for orchestration.

**Direct code reuse.** Low to moderate. The worktree management logic is a pattern to study, but Emdash is a full application, not a library.

---

### 4.7 `sdd-parallel`

**What problem it solves.** It prevents "merge-bombs" and verifier quota burn when running parallel coding agents by deterministically pre-scheduling tasks into safe waves and isolating workers in git worktrees with blast-radius guards.

**How it solves it.** It parses the repository's AST and symbol graph, computes task write-sets, groups provably safe tasks into parallel waves, and provisions isolated worktrees. It emits `.parallel-lock.json` guards so workers **physically cannot write outside their assigned blast radius**. High-fan-in modules are isolated into single-track barrier waves. Merges happen behind quality gates. The scheduler runs before any LLM tokens are spent, which is a notable efficiency property.

**Genuinely reusable ideas.**
- **Deterministic pre-scheduling** of parallel work based on AST and write-sets, not LLM intuition.
- **Blast-radius manifests** that constrain what a worker may modify.
- **Wave-based synchronization** with quality-gate barriers.
- **Separation of scheduling from LLM runtime** — the scheduler is deterministic and fast.
- **Fixed track slots** to avoid UI/worktree clutter.

**Limitations.**
- It assumes a structured backlog (Spec Kit / BMAD / GSD / OpenSpec / Beads) and is less useful for ad-hoc delegation.
- The AST analysis is language- and toolchain-dependent; polyglot repositories may be harder.
- It is a scheduler and isolator, not a full delegation platform. It does not provide agent selection, review, or adjudication.
- The "hardware-enforced" lock claim should be independently verified; it may rely on OS-level permissions and hook enforcement rather than a kernel sandbox.

**What would need to change to fit DeleGATE.** The wave scheduler and blast-radius manifest are strong candidates for DeleGATE's parallel execution layer. They complement, rather than replace, agent selection and evidence-based review. DeleGATE would need to generalise the scheduler beyond a single backlog format.

**Direct code reuse.** The scheduler is a candidate for **architectural inspiration**; direct reuse would require license and security review, especially because it executes hooks and manages worktrees.

---

### 4.8 `gitagent`

**What problem it solves.** It is an agent workspace manager over Git that isolates, reviews, and consolidates multi-agent changes into a single commit per feature, directly on `main`.

**How it solves it.** It wraps `git worktree` so a superagent can spawn isolated subagents per feature. Each feature gets its own directory with session, agents, proposals, integration worktree, and locks. The audit log is global and spans all features. It supports a shared worktree mode with per-file locks, semantic intents, and partial snapshots.

**Genuinely reusable ideas.**
- **Per-feature workspace with session, proposals, and locks.**
- **Global audit log** across features.
- **Per-file locking** as a finer-grained alternative to full worktree isolation.
- **Semantic intents and partial snapshots** for incremental integration.
- **MCP-first interface** for agent tooling.

**Limitations.**
- The shared-worktree mode intentionally trades isolation for coordination, which reintroduces collision risk.
- It is a workspace manager, not an agent orchestrator; it does not select agents or evaluate results.
- The "pheromone edit tracking" concept is novel but needs empirical validation.
- MCP-first design may not fit environments where MCP is unavailable or undesirable.

**What would need to change to fit DeleGATE.** The audit log and per-feature workspace lifecycle are useful. DeleGATE should prefer worktree-per-worker by default and treat shared-worktree + file locks as an advanced mode only when the task decomposition is provably disjoint.

**Direct code reuse.** Moderate for the worktree wrapper; the MCP interface would need an adapter.

---

### 4.9 `review-sidecar` and `ADRA`

**What problem they solve.** Both address the need for an **external, adversarial reviewer** that is not the implementer and does not share its context.

**How they solve it.**
- `review-sidecar` provides an adversarial diff review as an external reviewer, reporting-only. It includes checks such as matching a fresh receipt's repository/PR ID, head SHA, base name, and tip to the intended GitHub PR. It explicitly tests implementation, not behavior, and flags weak tests.
- `ADRA` is a "deterministic-first" adversarial validation engine. It reviews PRs, runs refutation experiments, and escalates to humans when nothing deterministic backs the verdict. Every finding carries its evidence.

**Genuinely reusable ideas.**
- **Reviewer must be a different model/context from the implementer.**
- **Evidence-bound findings**: every finding carries its evidence, and deterministic checks ground the verdict.
- **Reporting-only mode** to prevent the reviewer from silently rewriting the code.
- **Human escalation when deterministic evidence is insufficient.**
- **Refutation rather than approval** as the reviewer's objective.

**Limitations.**
- `review-sidecar` is a pattern/skill, not a full adjudication system; it does not handle conflicting reviewers.
- `ADRA` is heavier and its "offline with no API key" claim suggests a deterministic floor that may not generalise to all task types.
- Neither project appears to provide a multi-reviewer adjudication protocol with explicit disagreement resolution.

**What would need to change to fit DeleGATE.** DeleGATE should adopt **evidence-bound review findings** and **reporting-only reviewer roles**, and add a separate adjudication layer that can resolve disagreements between reviewers. `ADRA`'s deterministic-first philosophy is a useful counterweight to LLM-only judging.

**Direct code reuse.** Pattern-level reuse is valuable; direct code reuse requires license and dependency review.

---

### 4.10 `agent-as-a-judge` (research)

**What problem it solves.** It evaluates coding agents using agentic evaluators, moving beyond static benchmarks. The DevAI benchmark contains 55 realistic code generation tasks with 365 hierarchical solution requirements.

**How it solves it.** An agentic judge inspects intermediate steps and provides feedback across the task-solving process, rather than judging only the final output. It is a natural extension of LLM-as-judge with agentic features.

**Genuinely reusable ideas.**
- **Hierarchical solution requirements** as an evaluation rubric.
- **Process-aware evaluation**, not just output evaluation.
- **Agentic judge** as a role that can inspect evidence and intermediate artifacts.

**Limitations.**
- It is research code, not a production adjudication system.
- Agentic judges can inherit model biases and may be unreliable without deterministic grounding.
- The benchmark is code-generation-specific; DeleGATE would need to generalise to review, refactoring, and integration tasks.

**What would need to change to fit DeleGATE.** The hierarchical requirements model is useful for evidence stores. DeleGATE should combine agentic judges with deterministic checks and explicit disagreement handling.

**Direct code reuse.** Research-license constraints and the benchmark-specific nature make direct reuse unlikely. The evaluation rubric design is the reusable part.

---

## 5. Delegation and Worker Communication Patterns

### 5.1 Invocation patterns

Four invocation patterns recur across the landscape:

1. **Direct CLI subprocess** (`claude -p`, `codex exec`, `agy --print`). This is the simplest and most portable pattern. It is used by `cli-agent-skills`, `skill-codex`, `adversarial-peers`, and `claude-delegate-skill`. It requires the worker CLI to be installed, authenticated, and version-compatible.
2. **Retained-process supervisor**. `cli-agent-skills` keeps a worker process alive and sends multiple prompts into the same process, capturing session state and JSONL logs. This reduces startup overhead and supports multi-turn interaction but complicates lifecycle management.
3. **Runtime-mediated terminal control**. Herdr owns terminals and lets agents spawn panes, send prompts, and wait for state changes through a socket API. This provides observability and detach/reattach but adds a runtime dependency.
4. **HTTP/MCP service invocation**. Some orchestration frameworks expose agents as MCP tools or HTTP services, e.g. `okto-nexus` with a 35-tool MCP surface and per-agent API keys. This is more enterprise-oriented but introduces network and authentication complexity.

### 5.2 Communication contracts

Most projects use **structured CLI output** (`--json`, `stream-json`, `--output-format stream-json`) rather than a formal message protocol. The emerging standards are:

- **MCP** for tool/resource access, with JSON-RPC 2.0 and typed capability schemas.
- **A2A (Agent2Agent)** for agent-to-agent task handoff, with **Agent Cards** served at `/.well-known/agent.json` declaring name, URL, version, skills, and input/output formats. A2A is explicitly designed as a "black box" handoff: the requesting agent gets the output while the worker's internal logic and data remain encapsulated.

A2A is the closest existing protocol to DeleGATE's delegation needs. However, it does **not** define evidence, adjudication, or risk-tiered completion. DeleGATE could adopt A2A-style Agent Cards as a **capability descriptor** and MCP-style typed schemas for tool contracts, while defining its own task/result and evidence envelopes.

### 5.3 Task and result envelopes

No inspected project defines a complete, provider-neutral task/result envelope. The closest patterns are:

- `claude-delegate-skill`'s **brief → work → verify → review → triage → done** loop, with a `diff_hash` binding evidence to the current code.
- `cli-agent-skills`' **assign/handoff** semantics, which are minimal but not formalised.
- `sdd-parallel`'s **write-set and blast-radius manifest**, which constrain what a task may modify.
- `gitagent`'s **feature directory** containing session, agents, proposals, integration worktree, and locks.

DeleGATE should define a task envelope with at least: task ID, role, required capabilities, workspace mode, write-set, acceptance criteria, evidence requirements, risk tier, and human-approval requirement. The result envelope should include: status, diff reference, evidence references, reviewer findings, and adjudication verdict.

---

## 6. Review, Adjudication, and Result Integration Patterns

### 6.1 Review patterns

The dominant review pattern is **fresh-context cross-model review**. `claude-delegate-skill` uses "goldfish reviewers" that never see the chat history. `adversarial-peers` provides adversarial and standard review workflows across agents. `review-sidecar` and `ADRA` formalise the reviewer as an external, reporting-only role with evidence-bound findings.

**Peer evaluation** exists in `adversarial-peers` (design sparring, multi-turn collaboration) and in research settings (`Agent-as-a-Judge`). However, **multi-reviewer adjudication** — where conflicting reviews are resolved by a separate mechanism — is largely absent. `claude-delegate-skill` handles conflict by requiring both reviewers to be clean for high-risk changes, which is a **veto-based** rather than adjudicative model.

### 6.2 Result integration patterns

The landscape offers five integration strategies:

1. **Worktree-per-worker with sequential merge.** Used by `swarmgit`, `emdash`, and `opencode-worktree`. The orchestrator merges each worker's branch or diff sequentially.
2. **Patch-based integration.** `review-sidecar` works on diffs and PRs; `claude-delegate-skill` binds evidence to a diff hash. Patches are portable and auditable.
3. **Shared worktree with file locks.** `gitagent` supports this mode, trading isolation for coordination. It is riskier but useful for tightly coupled changes.
4. **Docker/container-per-task.** `emdash` can run a PR in its own Docker container when the environment matters. This is execution sandboxing, not just repository isolation.
5. **Full clone / branch-per-worker.** Used by some Antigravity-style swarm implementations (`branch` mode). It is heavier than worktrees but provides stronger isolation.

**Critical distinction:** Git worktrees isolate **repository state**, not **execution**. Two worktrees on the same machine still share the same user, network, filesystem outside the repository, and process namespace. A worker can still read secrets, make network calls, or consume CPU. Containerisation or OS-level sandboxing is required for execution isolation. Several projects conflate the two, which is a **security-relevant architectural error** that DeleGATE should explicitly avoid.

---

## 7. Runtime and Workspace Management Patterns

### 7.1 Responsibility separation

A useful decomposition emerges from the landscape:

| Layer | Responsibility | Exemplars |
|---|---|---|
| **Orchestrator** | Task decomposition, agent selection, scheduling, adjudication | `sdd-parallel`, `swarmgit`, `emdash` |
| **Agent adapter** | Translating a task into a specific CLI invocation and parsing structured output | `cli-agent-skills`, `skill-codex`, `adversarial-peers`, `agenter` |
| **Runtime** | Process/terminal lifecycle, session persistence, state observation | `herdr`, `cli-agent-skills` supervisor |
| **Workspace** | Repository isolation, branch/worktree management, merge | `gitagent`, `opencode-worktree`, `worktree` Go package |
| **Policy** | Permission decisions, sandbox mode, human approval, secrets | `claude-delegate-skill`, `agentpolicy`, `lynx-agent` |
| **Evidence** | Recording checks, diffs, findings, and verdicts | `claude-delegate-skill`, `ADRA`, `gitagent` audit log |

This separation is **not consistently implemented**. Many projects collapse adapter + runtime + workspace into a single skill or CLI. DeleGATE's architectural opportunity is to keep these layers independent and composable.

### 7.2 Worker lifecycle management

The lifecycle states observed are:

- **spawned / running / blocked / idle / completed / failed / timed out**.
- `herdr` explicitly exposes `working`, `blocked`, and `idle`, and can wait until an agent is genuinely blocked.
- `claude-delegate-skill` enforces timeouts and never treats a timed-out check as passed.
- `cli-agent-skills` supervisor retains a process and captures session state, which introduces a distinction between **process liveness** and **task completion**.

DeleGATE should define a state machine that distinguishes **worker process state**, **task state**, and **evidence state**. Conflating them is a common source of false "done" signals.

### 7.3 Concurrency control

Concurrency is managed at three levels:

1. **Scheduling-level**: `sdd-parallel` groups safe tasks into waves using AST analysis.
2. **Workspace-level**: worktrees prevent checkout collisions; file locks prevent write collisions.
3. **Runtime-level**: process/PTY management and socket-based state observation.

No inspected project provides a **global concurrency controller** that considers provider rate limits, model quotas, and human approval latency together. This is a gap DeleGATE could address with a policy-aware scheduler.

---

## 8. Skills, Protocols, and Onboarding Patterns

### 8.1 Skill formats

Two skill formats dominate:

- **Agent Skills format** (`SKILL.md` with YAML front matter), used by `cli-agent-skills`, `skill-codex`, and `adversarial-peers`. It is portable across agents that read the open format.
- **Claude Code plugins** with a marketplace, used by `skill-codex` and `adversarial-peers`.

A skill typically contains **procedural instructions** (how to invoke a CLI, which flags to use, how to handle output) and sometimes **capability metadata** (description, when to use). Very few skills separate capability facts from procedure. This creates a maintenance problem: when a CLI changes, the procedural instructions and the capability claims drift apart.

### 8.2 Capability registries

Capability registry projects are emerging but immature:

- A Go `registry` package provides skill registration and semantic capability discovery, allowing agents to find skills by need rather than name.
- `@agentcaps/registry` turns `SKILL.md` sources into a governed catalog with approved, pinned, reviewable capabilities.
- AWS Agent Registry (preview) offers runtime discovery of agents and tools through Bedrock AgentCore.
- `agentregistry` (Solo.io) provides lifecycle management for agents, MCP tools, and Agent Skills.

The **A2A Agent Card** is the most standardised capability descriptor: it declares name, URL, version, skills, and input/output formats. However, Agent Cards are agent-level, not task-level, and do not encode evidence or risk capabilities.

**Recommendation for DeleGATE:** skills should contain **procedural instructions and references to a separate capability registry**, not authoritative capability facts. The capability registry should be versioned, queryable, and independent of any one skill file. This avoids skill sprawl and makes onboarding repeatable.

### 8.3 Onboarding and diagnostics

Onboarding patterns observed:

- **`delegate doctor`** in `claude-delegate-skill` performs prerequisites checks before first use.
- `cli-agent-skills` has a supervisor `doctor` command and credential-free contract tests.
- `skill-codex` checks CLI version and credentials before invocation.
- `onboard` skills provide deterministic repository onboarding with bounded discovery.

These are mostly **pre-flight checks**, not repeatable diagnostic suites. DeleGATE could define a **capability probe protocol**: a set of deterministic, low-cost probes that verify an agent adapter's version, authentication, sandbox behaviour, output schema, and timeout handling before the agent is admitted to the pool. This is a stronger onboarding contract than a `doctor` command.

---

## 9. Security and Trust-Boundary Analysis

### 9.1 Permission handling

Permission models vary widely:

- `claude-delegate-skill` uses **risk-tiered completion**, sandboxed shell execution, secret scanning, and an interactive-console requirement for high-risk approval.
- `skill-codex` defaults to `read-only` sandbox mode for analysis and allows explicit escalation.
- `agentpolicy` and `lynx-agent` implement policy engines with decisions such as `allow`, `deny`, `dry_run`, `approve_required`, and `transform`. `agentpolicy` distinguishes `SandboxMode` from tool-level access policy and warns that a soft tool policy is not an OS sandbox.
- `sdd-parallel` blocks out-of-scope writes at the hook and OS level.

The key architectural insight is that **permission is not one thing**. It includes: which tools an agent may call, which files it may write, whether it can access the network, whether it can spawn subprocesses, whether it can read secrets, and whether a human must approve. DeleGATE should model these as independent policy dimensions, not a single "sandbox mode" flag.

### 9.2 Trust boundaries

The most important trust boundaries are:

1. **Orchestrator ↔ worker.** The worker is untrusted. Its output may contain prompt injection, malicious code, or misleading claims. `review-sidecar` addresses this by making the reviewer reporting-only and independent.
2. **Worker ↔ workspace.** A worker with write access can modify files outside its task scope. Worktrees isolate repository state but not the rest of the filesystem. `sdd-parallel`'s blast-radius guards are an attempt to constrain this.
3. **Worker ↔ host.** A worker CLI runs as the user and can read environment variables, SSH keys, and cloud credentials. `cli-agent-skills` inherits the parent process environment, which means `$STRIPE_SECRET_KEY` and `$GH_TOKEN` are available to the worker unless explicitly scrubbed. This is a **major security risk** in most current tools.
4. **Skill/plugin supply chain.** Skills are installed from marketplaces and GitHub repositories. A malicious skill can execute arbitrary commands. `@agentcaps/registry` attempts to govern this by pinning and reviewing capabilities, but adoption is nascent.
5. **Cross-model trust.** Using different models for implementation and review reduces correlated failure, but does not eliminate it. All models can share training-data biases or make similar reasoning errors.

### 9.3 Security gaps observed across the landscape

- **Secret exposure**: environment inheritance is the default in many CLI wrappers. Few projects document secret scrubbing.
- **Network access**: most workers can make arbitrary network calls. No inspected project provides a default network policy.
- **Prompt injection via repository content**: a worker reading a malicious `README` or source comment can be steered. `review-sidecar`'s adversarial posture helps but does not eliminate this.
- **Trusting structured output**: JSON output from a worker is still untrusted data. Projects that parse it without schema validation are vulnerable to injection.
- **Worktree ≠ sandbox**: as noted, repository isolation is not execution isolation. Several projects present worktrees as if they were a security boundary.
- **Human approval bypass**: `claude-delegate-skill` explicitly refuses piped approval input, which is a good pattern. Other projects do not document approval mechanisms at all.

---

## 10. Analysis Through All Five Lenses

### 10.1 Lens 1 — Architecture-first

The strongest architectural separation is found in projects that distinguish **adapter**, **runtime**, and **workspace**:

- `agenter` explicitly offers a backend-agnostic SDK with separate backends for Anthropic SDK, Claude Code, Codex, OpenHands, and ACP. This is the clearest adapter abstraction observed.
- `herdr` separates runtime (terminal ownership) from agent (invocation) and exposes a socket API for control.
- `gitagent` separates workspace management from agent execution and provides an audit log.
- `sdd-parallel` separates deterministic scheduling from LLM execution.

However, **no project separates orchestration, execution, policy, and evidence as four independent concerns**. `claude-delegate-skill` has a nascent separation (engine + workers + reviewers + risk tiers), but the engine is still a CLI called by a host agent. DeleGATE's architectural thesis is therefore well-founded: there is room for a system that treats these as first-class, independently replaceable components.

**Architectural risk:** over-abstraction. A universal agent adapter that tries to normalise every CLI's semantics may become a leaky abstraction. The adapter contract should be narrow (invoke, stream, cancel, health) and let capability descriptors handle differences.

### 10.2 Lens 2 — Implementation-first

The most concrete, reusable implementations are:

- **`claude-delegate-skill`'s Python engine**: stdlib-only, small, with risk tiers and diff-hash evidence binding. It is the most complete "delegation loop" implementation observed.
- **`cli-agent-skills`' supervisor**: retained process, session capture, JSONL logs, credential-free tests. It is a good reference for adapter testing.
- **`herdr`'s socket API**: JSON request/response and event subscription, with CLI wrappers for common operations. It is a good reference for runtime control.
- **`sdd-parallel`'s scheduler**: AST-based wave grouping and blast-radius manifests. It is a good reference for deterministic parallelisation.
- **`gitagent`'s worktree lifecycle**: per-feature directories, locks, and audit log. It is a good reference for workspace management.

Installation complexity is generally low for skills (npx or plugin marketplace) and moderate for runtimes (Rust binary, socket daemon) and orchestration platforms (Python/PyPI, Docker). Platform support is strongest on macOS/Linux; Windows support often requires WSL2, `pywinpty`, or a beta runtime.

### 10.3 Lens 3 — Security-first

The security posture of the ecosystem is **immature**. Key concerns:

- **Default trust in worker output.** Most skills summarise worker output without schema validation or adversarial filtering.
- **Environment inheritance.** CLI wrappers inherit secrets by default.
- **Worktree-as-sandbox misconception.** Repository isolation is often described as if it were execution isolation.
- **Skill supply chain.** Skills are installed from marketplaces with limited governance. `@agentcaps/registry` is an exception, but it is new.
- **Approval bypass.** Only `claude-delegate-skill` documents a robust interactive approval mechanism.
- **Network policy.** Almost no project documents egress controls for workers.

DeleGATE should treat security as a **cross-cutting policy layer**, not a feature of individual skills. It should define default-deny policies for secrets, network, and writes outside the task's write-set, and require explicit escalation for high-risk operations.

### 10.4 Lens 4 — Evaluation-first

Evaluation is the weakest area in the landscape.

- **`claude-delegate-skill`** has the strongest practical evaluation model: evidence tied to `diff_hash`, risk-tiered gates, and fresh-context review. But it is still binary (clean/not clean) rather than a multi-reviewer adjudication.
- **`ADRA`** grounds review in deterministic checks and escalates when evidence is insufficient. This is a strong evaluation philosophy.
- **`Agent-as-a-Judge`** provides hierarchical requirements and process-aware evaluation, but it is research code.
- **Most orchestration platforms** (Emdash, swarmgit, agt-team) do not document an evaluation model beyond diff review or quality gates. They optimise for throughput, not evaluation fairness.

There is **no inspected project** that provides:
- A reproducible evidence store with provenance.
- Multi-reviewer disagreement resolution.
- Fair comparison across agents/models on equivalent tasks.
- Detection of biased or unreliable evaluation (e.g., reviewer collusion with implementer, or test-gaming).

This is DeleGATE's biggest opportunity. Evaluation should be designed as an **independent subsystem** with its own contracts, not as a side effect of review.

### 10.5 Lens 5 — Critical / Systems-first

**Failure modes observed:**

- **Merge bombs and silent conflicts.** Worktrees reduce checkout collisions but do not prevent semantic conflicts when changes are merged. `sdd-parallel` explicitly targets this.
- **False "done" signals.** A worker can claim success without evidence. `claude-delegate-skill` addresses this with diff-hash binding, but most projects do not.
- **Process orphaning.** Retained-process supervisors and persistent runtimes can leave orphaned workers consuming resources. `herdr` mitigates with explicit state and detach/reattach, but process cleanup is not guaranteed after a server restart.
- **Version brittleness.** CLI flags and model names change frequently. `skill-codex` and `adversarial-peers` document specific versions, which means skills break when CLIs update.
- **Overengineering.** LangGraph-based pipelines (`swe-forge`) and full workflow engines add significant complexity for tasks that could be handled by simpler scripts. The maintenance burden of a graph-based orchestrator is high.
- **Abandoned or conceptual projects.** Several repositories in the search results are demos, individual skills, or very new projects with limited activity. Star counts are not a reliable signal; some projects with large star counts (e.g., `ralph-claude-code`) were not inspected in depth and should not be assumed production-ready.

**Features that look attractive but offer little practical value for DeleGATE:**

- **LLM-driven task splitting** without deterministic validation (`swarmgit`'s approach) can produce unsafe parallelisation. `sdd-parallel`'s deterministic scheduler is a better foundation.
- **Desktop UIs** (Emdash, codeg) are useful for humans but not for headless orchestration or reproducible evaluation.
- **Shared-worktree collaboration** (`gitagent`) is attractive for tight coupling but reintroduces collision risk. It should be an advanced mode, not the default.
- **Agent marketplaces** without governance are a supply-chain risk, not a capability multiplier.

**Trade-offs and limitations:**

- **Isolation vs. coordination**: more isolation reduces collisions but makes integration harder. DeleGATE needs a policy that chooses the isolation level based on task coupling.
- **Fresh context vs. shared context**: fresh reviewers catch different bugs but lack task history. A reviewer protocol should allow controlled access to task metadata without exposing the implementer's chat.
- **Deterministic vs. LLM-driven orchestration**: deterministic scheduling is safer and cheaper, but less flexible for ambiguous tasks. DeleGATE should use deterministic scheduling where possible and reserve LLM-driven planning for genuinely ambiguous decomposition.
- **Provider neutrality vs. depth of integration**: generic CLI adapters are portable but shallow; deep integrations (e.g., SDK-level) offer richer control but increase coupling. A tiered adapter model (generic CLI + optional deep adapter) may be the right compromise.

---

## 11. Comparative Matrix

Table 2 compares the most relevant projects across DeleGATE's key architectural dimensions.

| Project | Agent adapter | Runtime | Workspace isolation | Policy/security | Evaluation/evidence | Extensibility | Provider neutrality | Overall relevance |
|---|---|---|---|---|---|---|---|---|
| `claude-delegate-skill` | CLI wrappers (Claude-led) | Python engine + worktrees | Git worktree per task | Risk tiers, secret scan, interactive approval | Diff-hash evidence, fresh review | Skill + engine | Low (Claude-centric) | **High** for evidence/risk model |
| `cli-agent-skills` | Direct CLI skills | Retained-process supervisor | Process-level, not worktree | Minimal | Contract tests, no adjudication | Skill collection | High (multi-CLI) | **High** for adapter/supervisor |
| `skill-codex` | `codex exec` wrapper | None | None | Sandbox mode selection | None | Plugin/skill | One-directional | **Medium** for sandbox parameterisation |
| `adversarial-peers` | Multi-CLI wrappers | Host-agent process | Not documented | User overrides, no sandbox | Adversarial prompt review | Plugins/skills | High (peer parity) | **High** for role-based review |
| `herdr` | Runtime-mediated | Persistent terminal server | Terminal/pane, not repo | Agent-native control, no policy engine | State observation only | Plugins, socket API | High (many CLIs) | **High** as runtime layer |
| `emdash` | CLI adapters | Desktop/SSH | Git worktree, optional Docker | Docker for environment | Diff review | UI-centric | High (10+ CLIs) | **Medium-High** for worktree+Docker |
| `swarmgit` | CLI launchers | Orchestrator process | Git worktree + branch | Merge strategies | None documented | Config-driven | High (multi-CLI) | **Medium** for worktree lifecycle |
| `sdd-parallel` | Worktree-capable CLIs | Deterministic scheduler | Git worktree + blast-radius guards | Hook/OS-level write blocking | Quality-gate barrier | Backlog-specific | High (CLI-agnostic) | **High** for deterministic scheduling |
| `gitagent` | MCP-first | Workspace manager | Shared or per-feature worktree | Per-file locks, audit log | Audit log | MCP interface | Medium | **Medium-High** for workspace/audit |
| `review-sidecar` | External reviewer | Host process | Diff/PR-based | Reporting-only | Evidence-bound findings | Skill/pattern | High (model-agnostic) | **High** for review protocol |
| `ADRA` | Deterministic + critic | Local engine | PR/diff-based | Human escalation | Deterministic-first evidence | Connectors | High | **High** for evidence-first review |
| `agt-team` | Multi-CLI bridge | Local server/daemon | Not primary | Not documented | Artifact registry | DAG workflows | High | **Medium** for unified CLI interface |
| `codeg` | Session aggregation | Rust server + web UI | Worktrees mentioned | Not documented | Session history | Desktop/Docker | High | **Low-Medium** for UI/session model |
| `swe-forge` | LangGraph pipeline | LangGraph | Not primary | Not documented | Quality gates | Graph nodes | Medium | **Low-Medium** for pipeline pattern |
| `agent-as-a-judge` | N/A | N/A | N/A | N/A | Agentic judge + rubric | Research | High | **Medium** for evaluation rubric |

**Table 2.** Comparative matrix. Ratings are qualitative and based on inspected documentation and source snippets, not empirical testing.

---

## 12. Useful Patterns for DeleGATE

The following patterns are recommended for **pattern-level adoption**, subject to separate license, security, and compatibility review before any code reuse.

### 12.1 Adapter contract with capability descriptor

Adopt a narrow adapter interface:

```
invoke(task_envelope) -> result_envelope
stream(task_id) -> event_stream
cancel(task_id) -> status
health() -> adapter_status
capabilities() -> capability_descriptor
```

The capability descriptor should be a versioned, structured document (inspired by A2A Agent Cards and `agenter`'s backend abstraction) that declares supported models, sandbox modes, output formats, maximum concurrency, and known limitations. The adapter should not embed procedural instructions; those belong in skills or workflow definitions.

### 12.2 Risk-tiered evidence gates bound to content hashes

Adopt the pattern from `claude-delegate-skill`: derive a risk tier from the files a task touches, and require different evidence for each tier. Bind every evidence item to a hash of the current diff so that any edit invalidates prior evidence. This is the single most reusable evaluation pattern in the landscape.

### 12.3 Fresh-context, reporting-only reviewers with evidence-bound findings

Adopt the reviewer role from `adversarial-peers`, `review-sidecar`, and `ADRA`: the reviewer must be a different model/context from the implementer, must not rewrite the code, and must attach evidence to every finding. Add a separate adjudication layer for conflicting reviews.

### 12.4 Deterministic pre-scheduling with blast-radius manifests

Adopt `sdd-parallel`'s approach: compute write-sets and dependency structure deterministically before spawning workers, group safe tasks into waves, and constrain each worker's writable scope. This reduces merge conflicts and prevents workers from wandering outside their task.

### 12.5 Worktree-per-worker with optional container sandbox

Use Git worktrees as the default repository isolation unit, and make container/OS sandboxing an independent, policy-controlled execution layer. Do not conflate the two. `emdash`'s worktree+Docker combination is a useful reference.

### 12.6 Runtime abstraction with state observability

If DeleGATE adopts a persistent runtime (e.g., Herdr), wrap it behind a runtime adapter that exposes worker state (`working`, `blocked`, `idle`, `failed`) and supports event subscription. The runtime should be optional; DeleGATE should also work with simple subprocess execution.

### 12.7 Policy as an independent layer

Model permissions as independent dimensions: tool access, filesystem write scope, network access, secret access, subprocess spawning, and human approval. Use a policy engine pattern (inspired by `agentpolicy` and `lynx-agent`) rather than a single sandbox flag. Default to deny for secrets and network, and require explicit escalation.

### 12.8 Capability registry separate from skills

Store capability facts in a versioned registry, and let skills reference the registry rather than duplicating claims. This avoids skill drift and makes onboarding repeatable. The registry should support semantic discovery by need, not just by name.

### 12.9 Credential-free adapter contract tests

Adopt `cli-agent-skills`' approach: test adapter contracts without provider credentials by using fixture workers and version/help smoke checks. This makes onboarding cheaper and safer.

### 12.10 Audit log as a first-class artifact

Adopt `gitagent`'s global audit log pattern, but extend it to include task envelopes, evidence references, reviewer findings, adjudication verdicts, and policy decisions. The audit log should be append-only and content-addressed where possible.

---

## 13. Patterns That Should Probably Be Avoided

### 13.1 Treating worktrees as a security sandbox

Git worktrees isolate repository state, not execution. A worker in its own worktree can still read `~/.ssh`, call the network, and consume host resources. Presenting worktrees as a security boundary is misleading and dangerous. Several projects implicitly do this. DeleGATE should explicitly separate **repository isolation** from **execution sandboxing**.

### 13.2 Implicit environment inheritance

CLI wrappers that inherit the parent process environment expose secrets to workers by default. DeleGATE should use an explicit allow-list for environment variables and scrub secrets unless the task's policy explicitly requires them.

### 13.3 LLM-only adjudication without deterministic grounding

Using an LLM judge to resolve conflicting LLM outputs creates a closed loop of potentially correlated errors. `ADRA`'s deterministic-first philosophy is a corrective. DeleGATE should require deterministic evidence where possible and treat LLM adjudication as a last resort with explicit uncertainty.

### 13.4 Skill sprawl without a capability registry

Installing dozens of skills that each embed capability claims and procedural instructions leads to drift, duplication, and supply-chain risk. Skills should be thin procedural wrappers over a governed capability registry.

### 13.5 Over-coupling to a single vendor's plugin model

Claude Code plugins and Codex plugins are convenient, but they tie the delegation system to one host agent's installation and session model. DeleGATE should treat plugin installation as an optional packaging mechanism, not an architectural dependency.

### 13.6 LLM-driven task splitting without validation

Using an LLM to split a task into parallel subtasks without deterministic dependency analysis can produce unsafe parallelism and semantic merge conflicts. Deterministic pre-scheduling should be preferred where the repository structure permits it.

### 13.7 Desktop-UI-centric orchestration

Desktop applications such as Emdash and codeg are useful for humans, but they are poor foundations for headless, reproducible, CI-compatible orchestration. DeleGATE should remain CLI-first and API-first.

### 13.8 Assuming star count equals production readiness

Several high-star repositories are demos or individual skills. `ralph-claude-code`, for example, has a large star count but was not verified as a production orchestration system. Maturity should be assessed from tests, release cadence, documentation, and issue activity, not popularity.

---

## 14. Architectural Options and Trade-offs

### 14.1 Orchestration location

| Option | Advantages | Disadvantages |
|---|---|---|
| **Host-agent-as-orchestrator** (Claude Code skill) | Low friction, reuses existing agent session | Tied to host agent, hard to run headless, limited concurrency control |
| **Standalone CLI orchestrator** | Provider-neutral, scriptable, CI-friendly | Must manage sessions, auth, and state explicitly |
| **Long-running orchestration server** | Supports concurrency, remote workers, dashboards | Operational complexity, new attack surface |
| **Hybrid: CLI-first + optional server** | Best of both; local-first with scaling path | Requires a clean interface between CLI and server |

**Assessment:** A CLI-first orchestrator with an optional server mode is the most aligned with DeleGATE's extensibility and local-first goals. It avoids the host-agent coupling of skill-based systems while keeping operational complexity low.

### 14.2 Agent integration depth

| Option | Advantages | Disadvantages |
|---|---|---|
| **Generic CLI adapter** | Portable, low coupling, works with any CLI | Limited control over output and lifecycle |
| **Provider SDK adapter** | Richer control, structured streaming | Vendor lock-in, version churn |
| **Runtime-mediated (Herdr-style)** | Observability, persistence, agent-to-agent control | Runtime dependency, additional layer |
| **Tiered adapters** (generic CLI + optional deep) | Balanced | More code to maintain |

**Assessment:** A tiered adapter model is the best compromise. The generic CLI adapter should be the baseline; deep adapters should be optional and capability-declared.

### 14.3 Workspace isolation strategy

| Option | Advantages | Disadvantages |
|---|---|---|
| **Worktree per worker** | Fast, low disk overhead, Git-native | Shared host environment; not a sandbox |
| **Full clone per worker** | Stronger repository isolation | Heavy, slow, storage-intensive |
| **Container per worker** | Strong execution isolation | Slower startup, environment management |
| **Shared worktree + file locks** | Tight coordination | Collision risk; not suitable for independent work |
| **Worktree + optional container** | Balanced isolation and speed | Requires policy to choose mode |

**Assessment:** Worktree-per-worker as the default, with container sandboxing as a policy-selected execution mode for untrusted or environment-sensitive tasks. Shared-worktree mode should be opt-in and restricted to provably disjoint write-sets.

### 14.4 Evaluation architecture

| Option | Advantages | Disadvantages |
|---|---|---|
| **Deterministic checks only** | Reproducible, cheap, unbiased | Limited to checkable properties |
| **LLM-as-judge only** | Flexible, handles subjective quality | Biased, correlated with implementer, hard to audit |
| **Deterministic + LLM review + adjudication** | Balanced, evidence-grounded | More complex, requires adjudication protocol |
| **Multi-reviewer ensemble with disagreement resolution** | Robust against single-reviewer bias | Expensive, needs fair resolution rules |

**Assessment:** DeleGATE should implement **deterministic evidence first**, **independent LLM review second**, and **adjudication as a separate, auditable step**. The adjudicator should have access to evidence but not to the implementer's hidden reasoning, and should produce a reasoned verdict rather than a bare score.

### 14.5 State and evidence storage

| Option | Advantages | Disadvantages |
|---|---|---|
| **Filesystem + JSONL** | Simple, portable, inspectable | No query language, concurrency issues |
| **SQLite** | Queryable, transactional, local-first | Schema management, concurrent writes |
| **Content-addressed store + index** | Tamper-evident, deduplicated | More complex, tooling required |
| **Git-based evidence** | Natural diff binding, auditable | Not ideal for large binaries or logs |

**Assessment:** A hybrid of **content-addressed artifacts** (for diffs, logs, findings) and **SQLite or JSONL index** (for queries and lifecycle state) is likely the best fit. Evidence should be bound to diff hashes, as in `claude-delegate-skill`.

---

## 15. Open Questions Requiring Direct Validation

1. **Adapter contract sufficiency.** Can a single narrow adapter contract cover the invocation, streaming, cancellation, and health semantics of Claude Code, Codex, Antigravity, OpenCode, and Aider without leaking provider-specific behaviour? This requires a prototype adapter for at least three CLIs and a conformance test suite.

2. **Evidence hash stability.** Does `diff_hash`-based evidence binding remain stable across rebases, cherry-picks, and partial file changes? The semantics of "current code" need precise definition.

3. **Reviewer independence.** How independent are "fresh-context" reviewers in practice? Do different model families produce genuinely uncorrelated findings, or do they converge on the same missed bugs? This requires an empirical study with seeded defects.

4. **Adjudication reliability.** Can a deterministic adjudicator resolve conflicting reviewer findings without an LLM tie-breaker? If an LLM is required, how can its bias be measured and bounded?

5. **Worktree + container interaction.** What is the operational cost of running each worker in a container that mounts a worktree? Does this preserve Git performance and credential isolation?

6. **Secret scrubbing completeness.** Which environment variables, files, and network endpoints must be blocked to prevent credential leakage from a coding worker? A threat model and red-team exercise are needed.

7. **Capability registry schema.** What is the minimal schema for a capability descriptor that is expressive enough for agent selection but stable enough to avoid frequent churn? Candidate fields: agent name, version, supported models, sandbox modes, output formats, max concurrency, known limitations, health-check command.

8. **Skill vs. registry boundary.** Do skills need to embed any capability facts at all, or can they be purely procedural and reference the registry? If purely procedural, how does an agent discover a skill without the registry?

9. **Concurrency and rate limits.** How should DeleGATE schedule work across multiple providers with different rate limits and quotas? No inspected project provides a global controller, so this is an open design problem.

10. **Evaluation fairness.** How can DeleGATE prevent a reviewer from being biased toward a particular model family, coding style, or test framework? This requires a fairness protocol and possibly reviewer rotation.

11. **Herdr as optional runtime.** What is the actual integration cost of wrapping Herdr's socket API behind a DeleGATE runtime adapter? Is the API stable enough to depend on, or does it change frequently?

12. **A2A compatibility.** Can DeleGATE's task/result envelopes be made A2A-compatible without inheriting A2A's assumptions about agent cards and HTTP transport? A compatibility layer may be feasible, but it needs validation.

---

## 16. Sources and References

### Primary repositories and documentation

1. `taherfarg/claude-delegate-skill` — https://github.com/taherfarg/claude-delegate-skill
2. `billythekidz/cli-agent-skills` — https://github.com/billythekidz/cli-agent-skills
3. `skills-directory/skill-codex` — https://github.com/skills-directory/skill-codex
4. `wywwzjj/adversarial-peers` — https://github.com/wywwzjj/adversarial-peers
5. `herdrdev/herdr` — https://github.com/ogulcancelik/herdr
6. Herdr Socket API documentation — https://herdr.dev/docs/socket-api/
7. `generalaction/emdash` — search-result repository summary
8. `swarmgit` — PyPI package documentation
9. `sdd-parallel` — PyPI package documentation
10. `gitagent` — PyPI package documentation
11. `review-sidecar` — repository documentation
12. `ADRA` — PyPI and GitHub documentation
13. `agt-team` — PyPI package documentation
14. `codeg` — GitHub AGENTS.md and deployment documentation
15. `swe-forge` — PyPI package documentation
16. `agent-as-a-judge` — ICML 2025 poster and proceedings
17. `agenter` — PyPI package documentation
18. `agentpolicy` / `lynx-agent` — Go/PyPI package documentation
19. `@agentcaps/registry` — npm package documentation
20. Go `registry` package — skill registration and discovery
21. `sdd-parallel` architecture discussion — Google AI Developers Forum
22. `worktree` Go package for subagent isolation — pkg.go.dev
23. `opencode-worktree` — pkg.go.dev

### Protocol and standards references

24. Google A2A protocol announcement — https://developers.googleblog.com/en/announcing-the-agent2agent-protocol-a2a/
25. "How A2A is Building a World of Collaborative Agents" — Google Developers Blog
26. MCP specification discussion — Microsoft Learn and related documentation
27. MCP-AX hierarchical tool namespace delegation (IETF draft) — https://www.ietf.org/

### Secondary and contextual sources

28. `awesome-herdr` ecosystem guide — https://github.com/yigitkonur/awesome-herdr
29. "AI Agent Orchestrators & Dispatchers — Part 2" — repository research document
30. MultiAgentBench (ACL 2025) — multi-agent evaluation benchmark
31. DevAI benchmark — agentic code generation evaluation

### Limitations of sources

- Some repository pages were accessed through rendered GitHub pages rather than raw source clones. Implementation details such as exact license text, internal module boundaries, and test coverage were not always verifiable.
- PyPI and npm package documentation may lag behind the repository source. Version-specific claims should be re-verified against the repository at the time of any adoption decision.
- Star counts and "YC W26" claims were treated as contextual signals, not maturity evidence.
- No candidate project was executed or benchmarked. All performance and reliability statements are architectural inferences.

---

**End of report.** This document is intended to be independently verifiable and challengeable. Researchers comparing Track B findings should pay particular attention to Sections 6, 9, 10, and 14, where the evidence is thinnest and the architectural disagreements are most likely.
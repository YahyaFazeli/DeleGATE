# DeleGATE Track B — External Project Landscape

## 1. Executive Summary

The existing ecosystem already validates several DeleGATE assumptions: coding agents can be invoked as subprocesses, parallel implementation can be isolated with Git worktrees, review can be separated from implementation, and deterministic gates can prevent an LLM from declaring work complete. The strongest reusable ideas are **task contracts**, **fresh-context review**, **evidence-bound completion**, **risk-tiered approval**, **worktree isolation**, and **test-gated integration**.

No examined project provides a complete, mature implementation of DeleGATE’s full scope: dynamic role assignment, repeated equivalent implementations, cross-agent adjudication, durable capability records, evidence-based model selection, and user overrides in one extensible system. The closest systems split the problem differently: `claude-delegate-skill` focuses on evidence-gated delegation and review; `adversarial-peers` focuses on portable peer-agent invocation and session continuity; Orchestrator, `multi-agents`, Cezar, and Stoneforge focus on parallel worktree execution and integration; and Orchestragent focuses on test-first, sandboxed, cost-aware build orchestration.

The central architectural lesson is to avoid making an LLM orchestrator the system of record. DeleGATE should treat agent output as untrusted proposals, retain a deterministic execution and evidence layer, and make policy, workspace, credentials, and result adjudication explicit components.

## 2. Research Methodology

This report is based on inspection of public repository pages, README/documentation content, project descriptions surfaced through web search, and—where accessible—repository structure and implementation notes. It prioritizes projects that directly address delegation, multi-agent coding, worktree isolation, review, evaluation, runtime orchestration, skills, and security.

### Scope and selection

The starting references were:

- `taherfarg/claude-delegate-skill`
- `billythekidz/cli-agent-skills`
- `skills-directory/skill-codex`
- `wywwzjj/adversarial-peers`

Additional projects were selected when they addressed at least one major DeleGATE capability: parallel coding agents, worktree-based isolation, agent adapters, review/adjudication, test-gated integration, MCP integration, or agent onboarding.

### Evidence limitations

- Repository pages and READMEs were inspected directly for the four starting references and Orchestragent.
- For Orchestrator, `multi-agents`, Cezar, Stoneforge, and Nimbalyst, evidence is primarily from official project pages, search-result descriptions, and repository metadata; source-level inspection was not performed in this pass.
- GitHub star count, fork count, and recent-commit metadata are weak proxies for quality and were not treated as proof of maturity.
- Claims about runtime behavior, security guarantees, and benchmark results are reported as project assertions unless independently verified.
- Herdr was not directly inspectable in this research pass; therefore, no implementation-specific claim is made about its internals.

## 3. Existing Project Landscape

| Project | Type | Core contribution | Maturity signal | License | Relevance |
|---|---|---|---|---|---|
| [claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill) | Claude Code skill plus Python delegation engine | Cross-CLI workers, fresh-context review, evidence-bound completion, risk-tiered human approval | Experimental; 0 stars, 32 commits at inspection | MIT | Very high |
| [adversarial-peers](https://github.com/wywwzjj/adversarial-peers) | Portable peer-agent plugins/skills | Uniform invocation and resume contract across Codex, Claude Code, and Antigravity | Experimental; 15 stars, 30 commits at inspection | Apache-2.0 | Very high |
| [cli-agent-skills](https://github.com/billythekidz/cli-agent-skills) | Markdown skills for direct CLI delegation | Agent-specific invocation recipes and file-based task ledgers | Experimental; small repository | Not verified in this pass | High |
| [skill-codex](https://github.com/skills-directory/skill-codex) | Individual skill | Codex-specific delegation skill | Individual skill; limited landscape evidence | Not verified in this pass | Moderate |
| [Orchestrator / agent-orchestrator](https://github.com/OrchestratorInc/agent-orchestrator) | Full orchestration platform | Planner, parallel workers, isolated worktrees/branches, review and CI feedback routing | Active product-like platform; Apache-2.0 | Apache-2.0 | High |
| [multi-agents](https://github.com/BichengWang/multi-agents) | Multi-agent team harness | Parallel workers in worktrees, planner/integrator/reviewer roles, cost/result measurement | Experimental research-style harness | Not verified in this pass | High |
| [Orchestragent / orch](https://github.com/Orchestragent/orchestragent) | Test-gated orchestration runtime | Frozen tests, sandboxed execution, gated merges, auditability, MCP interface | Early but unusually complete; 15 commits, 1 star at inspection | Apache-2.0 | Very high |
| [Cezar](https://github.com/open-mercato/cezar) | Orchestrator / agent development environment | Many concurrent agents, worktree tasks, queues, Markdown skills, YAML workflows | Active open-source project; 1.2k stars in search metadata | Not verified in this pass | High |
| [Stoneforge](https://stoneforge.ai/) | Multi-agent orchestration platform | Worktree isolation, dependency-aware dispatch, automatic merge, dashboard | Commercial/product-oriented; open-source claim | Not verified in this pass | Moderate |
| [Nimbalyst](https://nimbalyst.com/features/agent-orchestration/) | Visual agent workspace | Parallel sessions, worktrees/branches, kanban tracking, workflow chaining | Product documentation; implementation details not inspected | Not verified in this pass | Moderate |
| Herdr | Agent execution / management environment | Likely execution and agent-management layer for DeleGATE’s initial workflow | Not inspected in this pass | Not verified | High, but evidence-limited |

## 4. Detailed Analysis of the Most Relevant Projects

### 4.1 claude-delegate-skill

**Repository:** https://github.com/taherfarg/claude-delegate-skill  
**License:** MIT.  
**Status:** Experimental. The repository showed 0 stars, 0 forks, and 32 commits at inspection; this does not establish low quality, but it does indicate a young, low-adoption project. [page:1]

#### Problem and approach

`claude-delegate-skill` turns Claude Code into a lead agent that delegates implementation to Codex CLI and research/review to Antigravity/Gemini CLI. Its central idea is that the lead retains context and makes final decisions, while worker models receive bounded briefs and fresh-context reviewers assess the resulting diff without seeing the lead’s conversation. [page:1]

The project is more than a prompt because it includes a standard-library Python CLI. That engine runs workers and reviewers with timeouts, scans output for secrets, records evidence, and refuses completion until required checks pass against the current diff. [page:1]

#### Delegation workflow

The documented lifecycle is:

```text
delegate task new -> work -> verify -> review -> triage -> (fix -> verify -> review) -> done
```

Tasks record a baseline, uncommitted edits, and an explicit file scope. The engine supports worktree execution, verification gates, parallel fresh-context review, finding triage, status/resume, and human approval. [page:1]

#### Evidence and completion model

The project binds checks to a hash of the current diff. If the diff changes, prior checks become stale and cannot count as passing. This is a strong pattern: “done” becomes an evidence-backed state rather than an agent’s textual claim. [page:1]

Its risk model is particularly relevant:

| Risk tier | Trigger examples | Required completion evidence |
|---|---|---|
| Low | Docs, text, CSS, images | All project gates pass |
| Medium | Most code changes | Gates pass; clean review from a model that did not write the code; contested findings resolved |
| High | Auth, migrations, SQL, billing, CI, dependency manifests, test/lint config, delegation configuration | Gates pass; both reviewers clean; explicit interactive human approval |

A missing, stale, failed, or timed-out check never counts as passed. The `approve` command requires an interactive console and rejects piped input and Windows `NUL`, reducing trivial bypass of the human gate. [page:1]

#### Security model

Security controls include worker timeouts, secret scanning, scoped task definitions, worktree isolation, and a human approval gate for high-risk changes. However, the project’s security posture still depends heavily on the underlying CLIs, their configured permissions, and the host environment. [page:1]

#### Reusable ideas

- **Brief-based delegation:** separate the task brief, allowed files, constraints, and verification command from agent identity.
- **Fresh-context review:** reviewers should not inherit the implementer’s reasoning or conversational bias.
- **Diff-hash evidence:** invalidate evidence when the artifact changes.
- **Risk-tiered policy:** make the required evidence proportionate to blast radius.
- **Human-only approval command:** enforce approval outside the agent-controlled data path.
- **Doctor command:** validate agent availability, authentication, Git, Python, and configuration before a run.
- **Triage records:** distinguish `fix`, `contest`, and repeated findings rather than treating every review comment as an instruction.

#### Limitations

- It is tightly coupled to Claude Code as the lead and to particular CLI products as workers/reviewers.
- It has minimal public adoption signals and should be treated as an implementation reference, not a production dependency.
- Its “three-model team” is a fixed role topology, not a general dynamic role-assignment system.
- It does not appear to solve repeated equivalent implementations, comparative adjudication, durable capability learning, or broad agent onboarding.

#### Fit for DeleGATE

Direct code reuse is **not recommended without separate license, security, and compatibility review**, despite the MIT license. The valuable takeaway is its control architecture: deterministic engine, task contracts, evidence store, review protocol, risk policy, and human approval boundary.

### 4.2 adversarial-peers

**Repository:** https://github.com/wywwzjj/adversarial-peers  
**License:** Apache-2.0.  
**Status:** Experimental; 15 stars, 30 commits, and no forks at inspection. [page:2]

#### Problem and approach

`adversarial-peers` provides peer-agent skills for Codex, Claude Code, and Antigravity. It standardizes how a host agent invokes another CLI agent for adversarial review, design discussion, debugging, and delegated implementation. [page:2]

Each plugin wraps one agent CLI:

| Plugin | Agent | CLI |
|---|---|---|
| `codex-peer` | Codex | `codex exec` |
| `cc-peer` | Claude Code | `claude -p` |
| `agy-peer` | Antigravity / Gemini | `agy --print` |

#### Adapter pattern

The project’s most transferable contribution is a **uniform peer-call contract**. Every wrapper returns an answer, a session ID, and a details directory; failures return nonzero status and preserve logs. This makes agent-specific process behavior less visible to the caller. [page:2]

It also implements session resume selectors per agent:

- Codex: `resume <SESSION_ID>`
- Claude Code: `--resume <SESSION_ID>`
- Antigravity: `--conversation <SESSION_ID>`

The project explicitly warns against `--last` or `--continue` selectors because they may select another concurrent session. That is an important concurrency lesson: session identity must be explicit, captured, and validated. [page:2]

#### Review and delegation

The project supports adversarial review, standard review, design analysis, debugging, and delegated implementation. Review and investigation requests return findings without modifying files; implementation requests authorize edits and verification. The caller remains responsible for assessing the result and reporting material uncertainty. [page:2]

#### Security model

The wrappers deliberately add **no model, effort, sandbox, or tool restrictions**. Agents require network access and access to local state directories such as `~/.codex`, `~/.claude`, and `~/.gemini`. Security therefore depends on the host’s normal permission flow and user configuration. [page:2]

This is useful as a warning: a portable invocation wrapper is not a security boundary. DeleGATE should separate adapter portability from policy enforcement and sandboxing.

#### Reusable ideas

- A stable `answer / session_id / details` result envelope.
- Per-agent adapter wrappers that hide CLI-specific invocation and resume syntax.
- Explicit session IDs rather than “most recent session” selectors.
- Separate review-only and implementation-authorized request modes.
- Details directories containing full stdout, stderr, and diagnostics.
- Regression tests that use fake CLIs to validate wrapper contracts without model calls.

#### Limitations

- It is a peer-invocation layer, not a full orchestration runtime.
- It does not provide worktree lifecycle management, merge integration, evidence-gated completion, or result adjudication.
- Its wrappers intentionally delegate security to the host, which is appropriate for portability but insufficient for DeleGATE’s trust model.
- Session persistence and CLI output formats create version-compatibility risk.

#### Fit for DeleGATE

The adapter contract and session-handling discipline are highly reusable as **design ideas**. Direct reuse would require reviewing the Python wrappers, their dependency assumptions, error handling, and compatibility with DeleGATE’s execution model.

### 4.3 cli-agent-skills

**Repository:** https://github.com/billythekidz/cli-agent-skills  
**License:** Not verified in this pass.  
**Status:** Experimental; a small skills repository rather than an orchestration platform. [web:16]

#### Problem and approach

`cli-agent-skills` provides portable Markdown skills for delegating bounded tasks directly to local Claude Code, Codex CLI, and Antigravity CLI processes. It explicitly avoids requiring `cao-server` or CAO MCP handoff tools. [web:16]

Its `orchestrator-cli` skill coordinates GitHub Issues or offline Markdown records and direct CLI workers, using CAO-inspired assign/handoff semantics while preferring headless workers. [web:16]

#### Task contract pattern

The agent-specific skills instruct the parent to give each child a complete, single-task prompt containing:

- Workspace
- Expected outcome
- Allowed files
- Constraints
- Verification command
- Instruction to inspect first when the task is ambiguous or risky

This is a concise but effective task-contract template. [web:19][web:20][web:26]

#### File-based coordination

The `orchestrator-cli` reference establishes ownership boundaries:

- The supervisor owns `INDEX.md`, including plan, task ledger, mode, and append-only events.
- Parallel workers must not edit the supervisor-owned index.
- A worker owns only its `tasks/TASK-<number>.md` and matching handoff file.
- Bugs receive separate files and are linked from relevant tasks. [web:21]

This is a practical local-first coordination pattern: shared state is partitioned by ownership, and event history is append-only.

#### Reusable ideas

- **Single-task briefs:** prevent vague delegation and scope creep.
- **Allowed-files field:** make intended write scope explicit.
- **Verification command:** make success testable before delegation begins.
- **File ownership model:** prevent concurrent workers from mutating shared coordination state.
- **Append-only event log:** preserve an auditable history without requiring a database.
- **Markdown-first local workflow:** useful for a low-dependency DeleGATE MVP.

#### Limitations

- Markdown and file conventions are easy to corrupt when many agents run concurrently unless ownership and atomic-write rules are strict.
- The approach does not inherently provide process isolation, sandboxing, secret protection, or reliable concurrency control.
- Skill text is procedural instruction, not a machine-verifiable capability registry.
- It is not clear from the available evidence how conflicts, retries, timeouts, and integration failures are handled at scale.

#### Fit for DeleGATE

The task-brief schema and ownership-partitioned file layout are directly relevant. DeleGATE should likely retain a structured task contract, but store machine-readable state separately from human-readable briefs and reports.

### 4.4 skill-codex

**Repository:** https://github.com/skills-directory/skill-codex  
**License and implementation details:** Not directly inspected in this pass.  
**Status:** Individual skill rather than a full orchestration platform.

#### Assessment

This project is relevant mainly as an example of agent-specific skill packaging: a Codex-oriented skill that can be discovered and invoked by a host agent. It should not be treated as evidence for a complete delegation architecture.

The broader `cli-agent-skills` repository shows the likely value of such skills: a skill can encode the correct CLI invocation, prompt format, permission mode, output expectations, and resume behavior for one agent. [web:16][web:19]

#### Reusable ideas

- Keep agent-specific invocation knowledge in an adapter or skill.
- Do not require every orchestrator to know every CLI’s flags and output format.
- Treat a skill as a versioned integration surface, not as the source of truth for capabilities.

#### Limitations

- A skill alone cannot enforce permissions, isolate workspaces, validate output, or prevent prompt injection.
- Skill discovery and installation vary by host and version.
- Skill content can become stale as CLI interfaces change.

#### Fit for DeleGATE

DeleGATE should support skills as **procedural integration packages**, while maintaining a separate structured capability and health record. A skill should reference or produce evidence; it should not be the sole authority for whether an agent is suitable for a task.

### 4.5 Orchestrator / agent-orchestrator

**Project site:** https://orchestrator.inc/  
**Repository:** https://github.com/OrchestratorInc/agent-orchestrator  
**License:** Apache-2.0.  
**Status:** Product-like open-source platform; claims support for 38 coding agents. [web:4][web:11]

#### Problem and approach

Orchestrator is designed to run a fleet of coding agents in parallel while keeping branches, reviews, and CI failures manageable. An orchestrator agent plans work and spawns worker agents, each in an isolated Git worktree and branch. [web:4][web:11]

It supports agents including Claude Code, OpenAI Codex, Cursor, OpenCode, Aider, Goose, GitHub Copilot, and Gemini CLI, with per-project agent selection. [web:4]

#### Workflow

The documented flow is:

1. A user describes the desired outcome.
2. The orchestrator plans the work.
3. It starts one worker per piece of work in its own worktree.
4. It returns to the user when human attention is needed.
5. CI failures, review comments, and merge conflicts are routed back to the agent that owns the affected PR. [web:11]

#### Reusable ideas

- **Worktree-plus-branch isolation:** each worker receives an independent working directory and branch.
- **Ownership-based feedback routing:** failures return to the worker that owns the change, rather than being broadcast to every agent.
- **Human interruption points:** the system pauses for decisions rather than attempting full autonomy.
- **Broad agent abstraction:** a project-level agent choice can be separated from the orchestration engine.
- **CI as an external evidence source:** CI failures become structured feedback for a specific worker.

#### Limitations

- Worktree isolation prevents filesystem collisions but does not by itself prevent semantic conflicts, incompatible interfaces, or merge failures.
- The platform’s breadth of agent support may create a large adapter-maintenance surface.
- The orchestrator-agent-led planning model can inherit LLM planning errors; it needs deterministic task validation and integration gates.
- Source-level architecture was not inspected in this pass, so component boundaries and extensibility cannot be independently confirmed.

#### Fit for DeleGATE

Orchestrator is a strong reference for the **runtime and integration** portion of DeleGATE. Its worktree/branch model and feedback-routing concept are likely more valuable than its complete platform architecture.

### 4.6 multi-agents

**Repository:** https://github.com/BichengWang/multi-agents  
**License:** Not verified in this pass.  
**Status:** Experimental research-style harness. [web:5]

#### Problem and approach

`multi-agents` runs teams of coding agents—Claude Code, Codex, and other CLIs—in isolated Git worktrees and measures whether the team outperforms a solo agent on cost and results. [web:5]

It includes several workflow modes:

- `best`: parallel workers, each in its own worktree, potentially using different CLIs and models, with an optional judge.
- `plan`: a planner splits work into independent subtasks; workers solve them in parallel worktrees; an integrator merges patches and resolves conflicts; a reviewer and iteration rounds are supported. [web:5]

#### Reusable ideas

- **Best-of-N execution:** run equivalent tasks concurrently and select or judge among results.
- **Heterogeneous workers:** allow different CLIs and models to compete on the same task.
- **Planner / worker / integrator / reviewer separation:** distinct responsibilities rather than one agent doing everything.
- **Cost-and-result measurement:** evaluate whether multi-agent execution improves outcomes relative to a solo baseline.
- **Patch-based integration:** workers produce changes that an integrator merges, rather than all writing directly to one branch.

#### Limitations

- The `best` mode requires a trustworthy judge; otherwise it may select plausible-looking but incorrect output.
- Parallel equivalent work can waste cost when tasks are easy or deterministic checks already resolve quality.
- Integrator conflict resolution can become a hidden single point of failure.
- The project’s evaluation methodology and implementation details were not inspected in this pass.

#### Fit for DeleGATE

This is one of the closest conceptual matches to DeleGATE’s parallel-equivalent-task and adjudication requirements. DeleGATE should retain the idea of multiple candidate implementations, but make the judge’s evidence, rubric, test results, and conflict-handling policy explicit rather than relying on a single LLM judgment.

### 4.7 Orchestragent / orch

**Repository:** https://github.com/Orchestragent/orchestragent  
**License:** Apache-2.0.  
**Status:** Early but unusually complete; 15 commits and 1 star at inspection. [page:6]

#### Problem and approach

Orchestragent, or `orch`, is a test-gated build orchestration runtime. A planner decomposes a specification, a test designer creates frozen tests before implementation, builders implement tasks in parallel worktrees, and tasks merge only when their frozen tests pass in an OS sandbox. [page:6]

Its core principle is “correct by construction, not by hope”: implementation is accepted only when independently specified tests pass. [page:6]

#### Architecture

The repository identifies these major areas:

- `orch_run.py`: planner, test design, scheduler, failure ladder
- `orch_thin.py` and `orch_plan.py`: boundary plans, linting, frozen test shards
- `orch_build.py`, `orch_context.py`, `orch_index.py`: builder context and code index
- `platform.py` and `live_workspace.py`: sandboxed test execution
- `orch_watch*.py`: live views
- `orch_mcp.py`: MCP server
- `byok.py`: OpenAI-compatible providers
- `orch_models.py`: roles
- `orch_cli.py`: CLI [page:6]

#### Role and model flexibility

`orch` separates roles from providers. The same architectural role—planner, test designer, builder, or reviewer—can be served by a CLI subscription or an API key. It supports Claude Code, Codex, Cursor, DeepSeek, OpenAI-compatible endpoints, OpenRouter, Ollama, and vLLM. [page:6]

This is directly relevant to DeleGATE’s requirement that roles be assigned based on task needs rather than fixed agent identity.

#### Evaluation model

The project uses hidden acceptance tests that models do not see, cold provider caches, and identical inputs across configurations. It publishes full data and logs for its benchmark runs. [page:6]

Its published results also demonstrate an important limitation: the orchestration approach was cheapest in the reported cases, but was not always the most reliable; on one NetworkX case, `orch` reached 8/8 in 6 of 18 runs across configurations, while a native high-efficiency agent passed all runs. [page:6]

#### Security model

Models return JSON; `orch` alone writes files and runs commands. Generated tests execute in an OS sandbox with no network. Keys remain on the local machine, and the project states that they are not logged. It does not impose its own spending cap; provider limits apply. [page:6]

#### Reusable ideas

- **Test-before-implementation:** freeze acceptance criteria before code exists.
- **Task boundaries and owned files:** make integration assumptions explicit.
- **Sandboxed test execution:** separate code generation from execution authority.
- **Failure ladder:** retry with failure context, sample candidates, escalate to a stronger repair model, then replan.
- **Run auditability:** record every model call, token use, cache hit, cost, and state transition.
- **MCP as an external control surface:** let a host agent submit work without becoming the runtime.
- **Role-to-provider mapping:** separate what a role does from which model or CLI fulfills it.

#### Limitations

- The frozen-test approach works best when requirements can be expressed as decisive, testable behavior; exploratory, design-heavy, or poorly specified work is harder.
- It adds substantial infrastructure: planning, test generation, sandboxing, scheduling, merging, observability, and recovery.
- Its own benchmark evidence shows that orchestration does not automatically beat a strong single agent.
- The project is very young; its long-term maintenance and API stability are unproven.

#### Fit for DeleGATE

`orch` is arguably the strongest architectural reference for DeleGATE’s **evaluation and integration** layers. DeleGATE should not necessarily copy its full test-first pipeline, but should adopt its separation of planner, builder, verifier, sandbox, merge gate, evidence store, and role-to-provider mapping.

### 4.8 Cezar

**Repository:** https://github.com/open-mercato/cezar  
**License:** Not verified in this pass.  
**Status:** Active open-source orchestrator/agent development environment; search metadata reports 1.2k stars. [web:10][web:13]

#### Problem and approach

Cezar is a control center for running Claude Code, Codex, OpenCode, and other coding agents locally or on a server. It emphasizes many concurrent agents, queued work, worktree isolation, skills, and multi-step workflows. [web:10]

#### Reusable ideas

- Every task receives its own Git worktree.
- Extra tasks wait in a queue rather than being launched without concurrency control.
- Skills are Markdown files; workflows are short YAML files.
- Agents can delegate independent child tasks, each in its own worktree, and receive reports in the parent session. [web:10]

#### Limitations

- The available evidence does not establish the depth of its permission model, result validation, or adjudication system.
- A queue plus worktrees solves resource contention and file collisions, but not task dependency correctness or merge quality.
- YAML workflows can become opaque if they encode too much orchestration logic without typed contracts and observability.

#### Fit for DeleGATE

Cezar is useful as evidence that worktree-per-task, queueing, mixed-agent steps, and nested delegation are practical patterns. DeleGATE should treat these as runtime capabilities, not as its core differentiator.

### 4.9 Stoneforge and Nimbalyst

**Stoneforge:** https://stoneforge.ai/  
**Nimbalyst:** https://nimbalyst.com/features/agent-orchestration/

Both projects reinforce the same runtime pattern: parallel agents receive isolated worktrees, tasks are dispatched with dependencies, and results are merged or reviewed through a workflow. Stoneforge additionally emphasizes automatic merge and a real-time dashboard; Nimbalyst emphasizes visual tracking, parallel sessions, branches/worktrees, and chained workflows. [web:12][web:7]

Neither was source-inspected in this pass. They are therefore useful as market and pattern evidence, not as verified implementation references.

## 5. Delegation and Worker Communication Patterns

### 5.1 Direct CLI subprocess delegation

Most examined systems invoke coding agents as local CLI processes. `adversarial-peers` uses `codex exec`, `claude -p`, and `agy --print`; `cli-agent-skills` similarly delegates directly to local CLI processes. [page:2][web:16]

This pattern is simple, local-first, and compatible with subscription-based tools, but it creates operational variability: authentication, output formats, permission flags, streaming behavior, and resume semantics differ by agent.

### 5.2 Brief-based task contracts

The strongest shared pattern is a structured brief containing workspace, objective, constraints, allowed files, expected output, and verification command. `cli-agent-skills` makes this explicit across its Claude, Codex, and Antigravity skills. [web:19][web:20][web:26]

For DeleGATE, a task contract should be a first-class artifact, not merely prompt text.

### 5.3 Fresh-context review

`claude-delegate-skill` uses “goldfish reviewers”: reviewers receive no chat history and assess the current change independently. This reduces context contamination and makes review more adversarial. [page:1]

DeleGATE should preserve this principle: an evaluator should receive the task, diff, tests, logs, and policy context, but not automatically inherit the implementer’s rationale.

### 5.4 Session identity and resumption

`adversarial-peers` captures and validates explicit session IDs, preserves full logs in a details directory, and warns against ambiguous “continue last” selectors. [page:2]

DeleGATE should treat a worker session as a durable resource with an ID, adapter type, model/configuration, workspace, status, logs, and expiry policy.

### 5.5 Event and state ownership

`cli-agent-skills` assigns the supervisor ownership of an index and append-only event log, while workers own only their task and handoff files. [web:21]

This is a useful starting point, but DeleGATE should use atomic writes, schema validation, and a deterministic state store if multiple workers or orchestrators may run concurrently.

## 6. Review, Adjudication, and Result Integration Patterns

### 6.1 Independent review

Independent review appears in several forms:

- Fresh-context reviewer models in `claude-delegate-skill`. [page:1]
- Adversarial peer review in `adversarial-peers`. [page:2]
- Reviewer roles in `multi-agents` and Orchestrator. [web:5][web:11]
- Optional reviewer checks in `orch`. [page:6]

The key distinction is between **review as advice** and **review as a gate**. DeleGATE should support both, but only deterministic checks and explicitly authorized human decisions should be able to finalize high-risk changes.

### 6.2 Evidence-bound completion

`claude-delegate-skill` ties every required check to the current diff hash. A changed diff invalidates prior evidence. [page:1]

This is one of the most valuable patterns found. DeleGATE should store evidence with the exact artifact revision, command, exit status, duration, environment fingerprint where feasible, and expiration rule.

### 6.3 Test-gated integration

`orch` freezes tests before implementation, runs them in a network-disabled sandbox, and merges only passing work onto a run branch. It also applies a failure ladder: retry with failure context, sample candidates, stronger repair, then replan. [page:6]

This pattern makes integration evidence stronger than a reviewer’s opinion. However, it requires high-quality specifications and can fail when tests encode the wrong behavior.

### 6.4 Best-of-N and judging

`multi-agents` explicitly supports parallel equivalent workers and an optional judge. [web:5]

DeleGATE should distinguish:

- **Candidate generation:** multiple implementations of the same task.
- **Deterministic screening:** tests, lint, type checks, build, security scans.
- **Comparative evaluation:** rubric-based review across candidates.
- **Adjudication:** resolution of conflicting evidence or reviewer disagreement.
- **Human override:** final authority for risky or ambiguous decisions.

A judge should never be the sole source of truth for security-sensitive or high-blast-radius work.

### 6.5 Conflict resolution

Orchestrator routes merge conflicts and review comments back to the owning agent. [web:11] `multi-agents` uses an integrator to resolve conflicts and apply one fix pass when checks fail. [web:5]

The safer pattern is to treat integration as a separate, evidence-producing workflow: detect conflict, identify semantic overlap, request a targeted repair, rerun gates, and only then merge.

## 7. Runtime and Workspace Management Patterns

### 7.1 Git worktrees

Git worktrees are the dominant isolation mechanism across Orchestrator, `multi-agents`, `orch`, Cezar, Stoneforge, and Claude Code’s own multi-agent orchestration model. [web:4][web:5][page:6][web:10][web:12][web:8]

A worktree gives each worker an independent checkout and branch while sharing the underlying Git object database. It prevents straightforward file overwrite collisions but does not prevent semantic conflicts or unsafe commands. [web:8]

### 7.2 Branch-per-worker

Orchestrator combines worktrees with separate branches. [web:11] This makes review, CI, rollback, and merge ownership clearer than uncommitted worktree changes alone.

### 7.3 Queueing and concurrency control

Cezar queues extra tasks and gives each task a worktree, implying a deliberate concurrency boundary. [web:10] DeleGATE should make concurrency limits explicit per agent, repository, host, model provider, and sandbox.

### 7.4 OS sandboxing

`orch` runs generated tests in an OS sandbox with no network: bubblewrap plus seccomp on Linux and Seatbelt on macOS. [page:6]

This is materially stronger than Git worktree isolation. A worktree protects repository state; a sandbox protects the host, credentials, network, and filesystem.

### 7.5 Recovery and auditability

`orch` records model calls, token use, cache hits, cost, and state changes, enabling resumed, audited, traced, and live-observed runs. [page:6]

DeleGATE should make run recovery and auditability core requirements, not optional observability features.

## 8. Skills, Protocols, and Onboarding Patterns

### 8.1 Skills as procedural packages

`adversarial-peers` and `cli-agent-skills` use Markdown `SKILL.md` files plus wrapper scripts. The skill defines invocation and resume workflow, while the script implements the actual adapter behavior. [page:2][web:16]

This separation is useful: human-readable procedure and executable integration logic should not be conflated.

### 8.2 Capability facts versus procedures

The evidence suggests a three-part separation:

| Artifact | Appropriate contents | Should not contain |
|---|---|---|
| Capability registry | Supported task types, interfaces, models, resource needs, health, limitations, version constraints | Prompt prose or workflow logic |
| Skill | Invocation procedure, prompt templates, examples, diagnostics | Durable performance claims or security policy |
| Policy | Permissions, risk tiers, approval rules, network and secret rules | Agent-specific CLI details |

`claude-delegate-skill` places some policy in `delegate.toml`, including gates, risk paths, secret allowances, worktree setup, and timeouts. [page:1] That is a good starting point, but DeleGATE should keep policy separate from agent skills.

### 8.3 Onboarding and diagnostics

`claude-delegate-skill` provides `delegate doctor` to check Codex login, `agy` model, Git, and Python. [page:1] `orch` provides `orch doctor` to check models, keys, and sandbox readiness. [page:6]

DeleGATE should make onboarding a repeatable diagnostic workflow:

1. Discover or declare an agent adapter.
2. Validate binary, version, authentication, and required configuration.
3. Run a harmless capability probe.
4. Record observed capabilities and limitations.
5. Run a bounded reference task in an isolated workspace.
6. Record evidence, cost, latency, failure modes, and policy compliance.
7. Assign an initial trust level, subject to periodic revalidation.

### 8.4 MCP integration

`orch` exposes an MCP server with tools including `orch_start`, `orch_wait`, `orch_status`, `orch_report`, `orch_cost`, `orch_cancel`, and `orch_doctor`. It supports integration with Claude Code, Codex, Gemini CLI, Cursor, VS Code, Windsurf, opencode, and Claude Desktop. [page:6]

MCP is a strong integration boundary for DeleGATE, but it should be viewed as one transport/interface option—not as the orchestration engine or security boundary.

## 9. Security and Trust-Boundary Analysis

### 9.1 Core boundary

The essential boundary is:

```text
LLM agent -> untrusted proposal
deterministic runtime -> validation, execution, policy, evidence
human / policy engine -> high-risk authorization
```

Agent text must not directly determine whether work is complete, safe, approved, or merged.

### 9.2 Workspace isolation is not sandboxing

Git worktrees prevent workers from overwriting one another’s checked-out files. They do not prevent a worker from reading secrets, accessing the network, modifying files outside the worktree, or executing dangerous commands. [web:8][page:6]

DeleGATE must distinguish:

- **Repository isolation:** worktree/branch separation.
- **Execution isolation:** OS sandbox, restricted filesystem, restricted network, non-root execution.
- **Credential isolation:** scoped tokens, secret redaction, no secret exposure in prompts or logs.
- **Policy isolation:** permission decisions made outside the agent’s text channel.

### 9.3 Prompt injection

Worker output, repository content, issue text, test output, web content, and review findings can all carry instructions. A reviewer that receives untrusted content may be manipulated into approving malicious work.

Mitigations include:

- Treat all agent output as untrusted data.
- Separate finding content from verdict fields.
- Require deterministic evidence for acceptance.
- Restrict reviewer authority for high-risk paths.
- Use allowlisted commands and explicit file scopes.
- Log prompts, outputs, tool calls, and approvals for audit.
- Avoid passing raw untrusted content into privileged commands.

### 9.4 Secret handling

`claude-delegate-skill` scans for secrets and allows explicit exceptions. [page:1] `orch` states that keys remain on the local machine and are not logged. [page:6]

DeleGATE should prevent secrets from entering prompts, logs, diffs, test fixtures, or agent-visible environment variables. Secret detection is useful but insufficient; prevention and redaction must occur before exposure.

### 9.5 Supply-chain risk

Skills, plugins, marketplace installations, and wrapper scripts are executable trust boundaries. `adversarial-peers` itself documents plugin marketplace installation and update flows. [page:2]

DeleGATE should pin versions, verify provenance where possible, review third-party skills before use, isolate their execution, and treat skill updates as configuration changes requiring validation.

## 10. Analysis Through All Five Lenses

### Lens 1 — Architecture-first

The healthiest pattern separates:

- **Orchestrator:** task decomposition, role assignment, scheduling, escalation, and user interaction.
- **Agent adapter:** CLI/API invocation, authentication assumptions, output normalization, session handling.
- **Runtime:** process lifecycle, workspaces, queues, concurrency, timeouts, recovery.
- **Execution layer:** commands, tests, builds, linting, sandboxing, artifact production.
- **Policy layer:** permissions, risk classification, approval, network and secret rules.
- **Evidence store:** immutable or append-only records of inputs, outputs, checks, decisions, and costs.

`claude-delegate-skill` demonstrates a compact version of this separation; `orch` demonstrates a more complete version with planning, testing, sandboxing, merging, audit, and MCP. [page:1][page:6]

DeleGATE should avoid placing all of these responsibilities in one agent prompt or one monolithic service.

### Lens 2 — Implementation-first

Practical implementations favor:

- Python or shell wrappers around agent CLIs.
- JSON or structured output where available.
- Markdown for human-readable briefs and reports.
- TOML/YAML for configuration.
- Git worktrees for parallel work.
- Local files or event logs for coordination.
- MCP for host integration.
- CLI commands for status, verification, approval, and reporting.

`claude-delegate-skill` uses a standard-library Python engine and `delegate.toml`; `adversarial-peers` uses Python wrappers and JSON-oriented CLI interfaces; `orch` uses Python, Git, sandboxing, MCP, and provider adapters. [page:1][page:2][page:6]

For DeleGATE, a CLI-first local architecture is likely the lowest-risk starting point, provided state and evidence are structured rather than embedded solely in Markdown.

### Lens 3 — Security-first

The strongest security ideas are:

- Human-only approval for high-risk work. [page:1]
- Secret scanning and configured exceptions. [page:1]
- Network-disabled sandboxing for generated tests. [page:6]
- Explicit task scope and allowed files. [web:19][web:20][web:26]
- Explicit session IDs rather than ambiguous continuation selectors. [page:2]
- Separation of model output from file-writing and command execution. [page:6]

The weakest pattern is a portable wrapper that intentionally adds no sandbox or tool restrictions. It is useful for interoperability but must not be mistaken for a security control. [page:2]

### Lens 4 — Evaluation-first

The strongest evaluation patterns are:

- Fresh-context independent review. [page:1]
- Evidence tied to a specific diff revision. [page:1]
- Frozen acceptance tests created before implementation. [page:6]
- Hidden tests, cold caches, and identical inputs across configurations. [page:6]
- Cost, token, cache, latency, and outcome recording. [page:6]
- Comparative multi-agent execution with an explicit judge. [web:5]

DeleGATE should measure not only whether a candidate passes, but also cost, latency, revision count, gate failures, reviewer disagreement, human override frequency, and long-term reliability.

### Lens 5 — Critical / Systems-first

The main failure modes are:

- **False completion:** an agent claims success without valid evidence.
- **Reviewer bias:** a reviewer shares context or incentives with the implementer.
- **Merge fragility:** parallel worktrees still produce incompatible semantic changes.
- **Test overfitting:** agents optimize tests rather than user intent.
- **Specification ambiguity:** frozen tests can encode the wrong requirement.
- **Adapter drift:** CLI flags, output formats, authentication, and session behavior change.
- **Cost runaway:** parallel equivalent work multiplies token and compute use.
- **Coordination corruption:** concurrent writes to shared Markdown or state files.
- **False security confidence:** worktree isolation mistaken for sandboxing.
- **Overengineering:** building a distributed workflow engine before demonstrating value on local tasks.

`orch`’s own benchmark data illustrates the last point: multi-agent orchestration can reduce cost but may reduce reliability in some settings. [page:6]

## 11. Comparative Matrix

| Dimension | claude-delegate-skill | adversarial-peers | cli-agent-skills | Orchestrator | multi-agents | orch |
|---|---|---|---|---|---|---|
| Primary focus | Evidence-gated delegation | Portable peer invocation | Direct CLI delegation skills | Parallel agent fleet | Parallel teams and judging | Test-gated builds |
| Agent abstraction | Claude lead; Codex/Gemini workers | Per-agent plugins | Per-agent skills | Broad multi-agent support | Multiple CLIs/models | Roles mapped to providers |
| Parallel work | Yes, worktrees | Not central | Possible via orchestration skill | Yes | Yes | Yes |
| Workspace isolation | Git worktrees | Not central | Task/file ownership | Worktree + branch | Worktree | Worktree |
| Execution sandbox | Worker sandbox claimed; details not independently verified | No added sandbox | Not established | Not verified in this pass | Not verified in this pass | OS sandbox, no network for tests |
| Independent review | Fresh-context reviewers | Adversarial peers | Not central | Reviewer agent / review comments | Reviewer role | Optional reviewer |
| Deterministic gates | Yes | No | Verification command | CI / review feedback | Checks implied | Frozen tests and merge gate |
| Human approval | Explicit high-risk approval | Caller assesses result | Not established | Human interruption points | Not established | Human review of result branch |
| Evidence store | Diff-hash-bound checks | Details directories | Markdown ledger/events | Platform-managed workflow | Cost/result measurement | Full run/event/cost records |
| Adjudication | Triage fix/contest | Review findings | Not established | Feedback routing | Judge | Failure ladder |
| MCP | Not central | Not central | Explicitly avoids MCP dependency | Not verified in this pass | Not verified in this pass | Yes |
| License | MIT | Apache-2.0 | Not verified | Apache-2.0 | Not verified | Apache-2.0 |
| Best DeleGATE lesson | Evidence and approval | Adapter contract | Task contracts | Fleet operations | Best-of-N | Test-first integration |

## 12. Useful Patterns for DeleGATE

### 12.1 Adopt as architectural principles

- **Task contracts:** every delegation includes objective, scope, constraints, allowed files, acceptance criteria, verification command, timeout, and output schema.
- **Role abstraction:** define planner, implementer, reviewer, verifier, integrator, and adjudicator as roles, then map roles to agents/models at runtime.
- **Agent adapters:** isolate CLI/API differences behind a stable interface.
- **Explicit session IDs:** never rely on “last session” semantics.
- **Worktree-plus-branch execution:** use for parallel implementation.
- **Deterministic gates:** tests, type checks, builds, lint, security scans, and policy checks are evidence, not suggestions.
- **Diff-bound evidence:** invalidate evidence when the underlying artifact changes.
- **Fresh-context review:** prevent reviewers from inheriting implementer context.
- **Risk-tiered approval:** require stronger evidence and human authorization for high-impact paths.
- **Append-only evidence:** preserve the full decision trail.
- **Capability diagnostics:** validate agents before assigning production work.
- **Cost and outcome telemetry:** measure value, not merely activity.

### 12.2 Recommended component boundary

```text
User / host agent
        |
        v
DeleGATE Orchestrator
        |
        +--> Policy Engine
        +--> Task Store / State Machine
        +--> Agent Registry / Capability Store
        +--> Agent Adapters
        |         |
        |         +--> Claude / Codex / Gemini / local models
        |
        +--> Runtime Manager
        |         |
        |         +--> Worktrees / branches / queues / processes
        |
        +--> Execution Layer
        |         |
        |         +--> Tests / lint / build / sandbox
        |
        +--> Evidence Store
        |
        +--> Review / Adjudication Service
        |
        +--> Integration Service
```

The orchestrator may be LLM-assisted, but task state transitions, permission checks, evidence validation, and merge decisions should be deterministic wherever possible.

## 13. Patterns That Should Probably Be Avoided

- **Treating a skill as a security boundary.** Skills can guide behavior but cannot reliably enforce isolation, permissions, or output validation.
- **Letting an agent mark its own work done.** Completion must require externally collected evidence.
- **Using a single LLM judge as final authority.** It should be one input among tests, static analysis, runtime evidence, and policy.
- **Assuming worktrees provide sandboxing.** They do not.
- **Using ambiguous session selectors.** `--last` or `--continue` can attach to the wrong concurrent session. [page:2]
- **Building a fixed three-agent hierarchy.** It may be a useful default workflow but should not be the core architecture.
- **Storing all coordination state in shared Markdown.** It is convenient for humans but fragile under concurrent writes.
- **Optimizing prematurely for many agents or distributed execution.** Local-first, observable, resumable execution is likely more valuable initially.
- **Copying an entire platform architecture.** Orchestrator, Cezar, and `orch` solve overlapping but different problems; wholesale adoption would import assumptions DeleGATE does not need.
- **Measuring only pass/fail.** Cost, latency, review quality, override rate, and failure recovery matter.

## 14. Architectural Options and Trade-offs

| Option | Benefit | Cost / risk | DeleGATE implication |
|---|---|---|---|
| Prompt-only delegation | Very low complexity | Weak enforcement, poor auditability | Use only for exploration, never as the control plane |
| Markdown skill + CLI wrappers | Simple, portable, local-first | Limited policy and concurrency guarantees | Good early integration layer |
| Python delegation engine | Deterministic gates, evidence, timeouts | More code and maintenance | Strong core-runtime candidate |
| Worktree orchestrator | Practical parallel coding | Merge and semantic conflicts remain | Use for worker isolation |
| OS-sandboxed execution | Stronger containment | Platform-specific setup and operational burden | Required for untrusted code/test execution |
| Test-first orchestration | Strong acceptance evidence | Requires good specs and more infrastructure | Use selectively for suitable tasks |
| MCP-controlled runtime | Integrates with many hosts | Another interface and security surface | Useful optional interface |
| Full platform adoption | Fast feature coverage | Dependency lock-in and architectural mismatch | Avoid as DeleGATE’s foundation |
| Hybrid local-first system | Control, auditability, extensibility | Requires deliberate contracts | Best fit for DeleGATE’s stated goals |

## 15. Open Questions Requiring Direct Validation

1. **Herdr’s actual architecture:** What process, session, workspace, permission, logging, and recovery primitives does it expose? This cannot be responsibly assessed without direct inspection.
2. **Agent output reliability:** Which agents can return structured JSON reliably, and which require output parsing or wrapper validation?
3. **Worktree lifecycle cost:** How expensive and failure-prone is worktree creation, dependency installation, cleanup, and branch retention across representative repositories?
4. **Sandbox portability:** Can DeleGATE support Linux, macOS, and containerized execution without making sandbox setup a user-facing blocker?
5. **Review effectiveness:** Does fresh-context review materially improve defect detection compared with same-context review, and under what task types?
6. **Best-of-N economics:** At what task difficulty and cost threshold do multiple candidate implementations outperform one well-specified attempt?
7. **Judge calibration:** Can adjudication decisions be made reproducible with rubrics, test evidence, and blind review?
8. **Capability learning:** What historical signals legitimately predict future task performance without causing premature winner lock-in?
9. **Skill version compatibility:** How should DeleGATE handle breaking changes in agent CLIs, MCP interfaces, and third-party skills?
10. **Human override UX:** What override actions are safe to expose directly, and which should require a fresh evidence check?

## 16. Sources and References

- `claude-delegate-skill`: https://github.com/taherfarg/claude-delegate-skill [page:1]
- `adversarial-peers`: https://github.com/wywwzjj/adversarial-peers [page:2]
- `cli-agent-skills`: https://github.com/billythekidz/cli-agent-skills [web:16]
- `skill-codex`: https://github.com/skills-directory/skill-codex
- Orchestrator: https://orchestrator.inc/ and https://github.com/OrchestratorInc/agent-orchestrator [web:4][web:11]
- `multi-agents`: https://github.com/BichengWang/multi-agents [web:5]
- Orchestragent / `orch`: https://github.com/Orchestragent/orchestragent [page:6]
- Cezar: https://github.com/open-mercato/cezar [web:10]
- Stoneforge: https://stoneforge.ai/ [web:12]
- Nimbalyst: https://nimbalyst.com/features/agent-orchestration/ [web:7]
- Claude Code multi-agent orchestration analysis: https://y-agent.github.io/inside-claude-code/07-multi-agent-orchestration.html [web:8]

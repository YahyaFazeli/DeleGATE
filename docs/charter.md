# DeleGATE Project Charter

| | |
|---|---|
| **Status** | Draft for product-owner review (Phase 0) |
| **Scope** | Product vision, scope, architecture boundaries, principles, phases, acceptance criteria |
| **Companion** | [decision-register.md](decision-register.md): proposed defaults, assumptions, open questions, risks |

This charter changes rarely and only with approval. Day-to-day decisions, assumptions, and risks are tracked in the decision register and referenced here by ID (`D-`, `A-`, `Q-`, `R-`). Where the two documents conflict, this charter takes precedence until the conflict is resolved at a phase gate.

---

## 1. Problem and vision

### 1.1 Problem

Developers increasingly have access to several AI coding agents (Claude Code, Codex CLI, Antigravity CLI, OpenCode, Copilot CLI, and others), each with multiple models, effort levels, permission modes, and extensions. Using them together today is ad hoc:

- **Selection is folklore.** Choices of agent, model, and effort are based on reputation or habit, not on evidence relevant to the task at hand.
- **Capabilities are unknown or stale.** Declared features differ from actual behavior, and both change with every CLI or model release.
- **Coordination is fragile.** An early manual experiment (Claude Code orchestrating Codex and Antigravity workers through Herdr) completed an implement → review → adjudicate cycle. It also ran into approval interruptions, startup failures, a worker that disappeared, and no systematic way to choose models or effort.
- **Autonomy and safety pull against each other.** Workers either stop constantly for approval or run with broad permission bypasses.
- **Results are not comparable.** There is no reproducible record of what was run, under which configuration, with what outcome.

### 1.2 Vision

DeleGATE is a **capability-driven agent orchestration system**. It discovers which coding agents are available, measures what they can actually do, and uses that evidence to delegate software-engineering work to the right workers under explicit, bounded permissions. It then verifies the results independently and learns from the outcome.

The differentiator is **capability intelligence**: versioned, evidence-backed knowledge of which agent configuration is good at which kind of task, under which constraints. Launching several CLI agents in parallel is easy. Knowing which ones to launch, how, and whether to trust their output is the hard, valuable part.

### 1.3 Guiding statement

> Facts live in a registry, procedures live in skills, enforcement lives in deterministic code, and judgment is pluggable and always overridable by the user.

---

## 2. Target users and primary use cases

### 2.1 Users

| User | Need |
|---|---|
| **Individual developer with several agents** (primary, initial) | Get better results from agents they already pay for, with less babysitting and safe parallelism. |
| **Agent-orchestrating LLM session** (for example, Claude Code acting as orchestrator) | A reliable toolset to discover, select, launch, monitor, and verify workers, instead of improvising through terminal panes. |
| **Evaluator or researcher** | Reproducible, labeled comparisons of agents, models, and configurations on defined task categories. |
| **Small team or open-source contributor** (later) | A shared, portable way to add new agents, runtimes, and diagnostics. |

### 2.2 Primary use cases

1. **Delegate a task**: hand one well-scoped task to the most suitable worker, which works within a bounded scope and returns a verifiable result.
2. **Split work**: decompose a task into subtasks with non-overlapping scopes and run them in parallel in isolated workspaces.
3. **Compete and compare**: run N independent workers (possibly the same agent type) on the same task and compare their solutions.
4. **Independent review**: have a different worker or configuration review an implementation, including adversarial review.
5. **Adjudicate**: resolve disagreements between solutions or reviews, using objective signals first.
6. **Profile agents**: discover a new or updated agent and run diagnostics to produce or refresh its capability profile.
7. **Explain a decision**: show why a given agent, model, effort level, and strategy were selected, and let the user override any of them.

---

## 3. Goals and non-goals

### 3.1 Goals

- **G1 Discovery:** detect installed agents, versions, models, effort controls, permission modes, extensions (skills, MCP servers), and limitations.
- **G2 Evidence-based profiles:** maintain version-aware capability profiles that separate declared, observed, and verified evidence.
- **G3 Reproducible diagnostics:** evaluate agents with repeatable tasks that have explicit acceptance criteria.
- **G4 Dynamic delegation:** select agent, model, effort, skills, and strategy per task. No permanent roles.
- **G5 Multi-worker coordination:** run single, split, parallel-competitive, and review strategies, including several instances of the same agent.
- **G6 Bounded autonomy:** workers run unattended within explicitly authorized scope, under least privilege, without default permission bypasses.
- **G7 Independent verification:** worker output is checked by tests, builds, and independent review, not accepted on self-report.
- **G8 Traceability:** every run and every decision is recorded with enough context to inspect and, where meaningful, reproduce it.
- **G9 User control:** the user can override any automated choice or disable automated routing entirely.
- **G10 Portability:** no hard dependency on a single agent, model vendor, runtime (including Herdr), or paid routing service.

### 3.2 Non-goals

- **N1** Building a new coding agent or LLM harness. DeleGATE orchestrates existing agents.
- **N2** Building a terminal multiplexer or session manager. Herdr and similar tools are integrated, not replaced.
- **N3** A single global leaderboard of agents. Rankings without task, configuration, and version context are explicitly out of scope.
- **N4** Public benchmark publication as a product goal. Evaluation serves delegation; comparisons may be shared later but are not the deliverable.
- **N5** Mandatory cloud services, telemetry, or paid third-party routing.
- **N6** Unrestricted autonomy. DeleGATE does not aim to make agents run with no permission boundaries.
- **N7** Replacing human judgment on integration. Merging into protected branches, publishing, and other irreversible actions remain human-approved by default.
- **N8** Managing provider accounts, billing, or credentials beyond using what is already configured.
- **N9** (for now) Multi-tenant, server-hosted, or team-shared deployment. Local-first comes first. Shared deployment may be reconsidered after Phase 8.

---

## 4. Core concepts and terminology

Precise terms prevent the most common design confusion: treating an *agent name* as if it were a *capability*.

| Term | Meaning |
|---|---|
| **Agent** | A coding-agent harness (usually a CLI), such as Claude Code or Codex CLI. Not the same thing as a model. |
| **Model** | The LLM an agent uses, identified by the most specific identifier available. Aliases such as "latest" are recorded together with what they resolved to, when that is known. |
| **Configuration fingerprint** | The tuple that capability evidence attaches to: agent and version, model identifier, effort, permission profile, installed skills and MCP servers (by version or hash), runtime, and OS/environment. |
| **Worker** | One running instance of an agent configuration performing one assignment. Many workers may share an agent type. |
| **Orchestrator** | The *role* that plans, delegates, and adjudicates. It can be filled by an LLM session, a deterministic program, the user, or a combination. **Not tied to any agent.** |
| **Runtime** | Where and how a worker process is hosted and observed: Herdr panes, a plain subprocess, a container, or a remote host. |
| **Task spec** | A structured description of work: objective, starting revision, scope (paths, allowed operations), acceptance criteria, constraints, and budget. |
| **Execution policy** | The permissions and limits that apply to a worker: permission tier, file scope, network, MCP and tool allowlists, time and cost limits, and approval rules. |
| **Repository isolation** | Keeping each worker's *repository state* separate (for example, a worktree or branch per writer). It does **not** contain filesystem access outside the repository, network, processes, or credentials. |
| **Execution sandbox** | Whatever mechanism *prevents* a worker *process* from going beyond its tier: filesystem outside the workspace, network, child processes, credentials. It may be agent-native, OS-level, or a container. The technology is not chosen yet. Independent of repository isolation. Detection and monitoring support it but do not replace it (§9.2). |
| **Strategy** | How a task is executed: single, split, parallel-competitive, implement-then-review, adversarial, or adjudicated. |
| **Capability** | A specific claim about what a configuration can do, either *operational* ("supports headless mode with JSON output") or *task quality* ("fixes seeded bugs of category X at rate Y"). |
| **Evidence** | A record that supports or contradicts a capability claim, with an evidence level (§7.1) and its provenance. |
| **Capability profile** | The aggregated, queryable view of evidence for a configuration. It is derived from the evidence, not written by hand. |
| **Selector** | A pluggable decision component that proposes agent, model, effort, and strategy within constraints (§8). |
| **Run record / decision record** | Append-only records of what was executed, and of what was chosen and why (§10). |
| **Skill** | Procedural instructions loaded into an agent (the "how"). |
| **Registry** | Structured, versioned factual data: agent catalog, evidence, profiles, task suites (the "what is true"). |

---

## 5. Architecture boundaries

This section defines **logical responsibilities and the boundaries between them**, not modules, languages, or deployment. Implementation choices are deferred to Phase 2 (see D-01 to D-08 in the register).

### 5.1 Logical components

```
                 ┌──────────────────────────────────────────────┐
  User ─────────▶│ Interfaces (CLI · skills · MCP/API: TBD P2)  │◀──── Orchestrator role
                 └───────────────┬──────────────────────────────┘      (LLM session, program, or user)
                                 │
        ┌────────────────────────┼─────────────────────────────┐
        ▼                        ▼                             ▼
 ┌──────────────┐     ┌────────────────────┐        ┌──────────────────────┐
 │ Decision     │     │ Coordination       │        │ Discovery &          │
 │ layer        │────▶│ (strategies,       │        │ Diagnostics          │
 │ (selectors)  │     │  lifecycle,        │        │ (evidence producers) │
 └──────┬───────┘     │  integration)      │        └──────────┬───────────┘
        │ proposals   └─────────┬──────────┘                   │
        ▼                       ▼                              │
 ┌────────────────────────────────────────────┐                │
 │ Policy enforcement (deterministic)         │                │
 │ constraints · permission tiers · budgets   │                │
 └─────────────────────┬──────────────────────┘                │
                       ▼                                       │
 ┌──────────────┐  ┌─────────────────┐  ┌───────────────────┐  │
 │ Agent        │  │ Runtime         │  │ Workspace manager │  │
 │ adapters     │×─│ adapters        │  │ (isolation, diff, │  │
 │ (what to run)│  │ (where to host) │  │  integration)     │  │
 └──────────────┘  └─────────────────┘  └───────────────────┘  │
                       │ results                               │
                       ▼                                       ▼
 ┌────────────────────────────┐      ┌────────────────────────────────────┐
 │ Verification & adjudication│─────▶│ Registry + Records                 │
 └────────────────────────────┘      │ (catalog, evidence, profiles,      │
                                     │  task suites, run/decision records)│
                                     └────────────────────────────────────┘
```

| Component | Responsible for | Explicitly *not* responsible for |
|---|---|---|
| **Registry** | Single source of truth for factual data: agent catalog, evidence, derived profiles, diagnostic task suites. Versioned and queryable. | Procedures, prompts, or decisions. |
| **Records** | Append-only run and decision records, transcripts (redacted), and artifacts. | Interpretation; that happens in diagnostics and learning. |
| **Discovery** | Producing *declared* and cheaply *observed* facts about installed agents and their configuration. | Judging quality. |
| **Diagnostics & evaluation** | Running task suites under controlled conditions to produce *observed* and *verified* evidence. | Live delegation decisions. |
| **Decision layer** | Proposing agent, model, effort, skills, and strategy, through pluggable selectors. Producing decision records. | Enforcing anything. Its outputs are proposals. |
| **Policy enforcement** | Applying hard constraints, permission tiers, scopes, and budgets before and during execution. Rejecting non-compliant proposals. | Choosing among compliant options. |
| **Coordination** | Executing strategies: worker lifecycle, health, timeouts, cancellation, restart, result collection, and handing results to verification and integration. | Knowing agent-specific CLI details or runtime internals. |
| **Agent adapters** | Per-agent knowledge: how to invoke, pass the task, set model, effort, and permissions, detect readiness and completion, and parse output. Also declare which policy tiers the agent can natively enforce. | Hosting processes. |
| **Runtime adapters** | Starting, observing, sending input to, and stopping worker processes in a given environment (Herdr, subprocess, container…). | Knowing which agent runs inside or why. |
| **Workspace manager** | Repository isolation for concurrent writers (for example, one worktree or branch per writing worker), producing diffs, and preparing integration proposals. | Deciding what to merge. Execution sandboxing, which is policy enforcement applied through agent or runtime mechanisms (§9.2). |
| **Verification & adjudication** | Running objective checks (tests, builds, linters, scope checks) and coordinating independent reviews and comparisons. | Trusting worker self-reports. |
| **Interfaces** | Exposing the above to humans and to orchestrating LLM sessions. | Bypassing policy enforcement. |

### 5.2 Boundary rules

1. **Agent × runtime independence.** Agent adapters and runtime adapters are orthogonal. Supporting a new runtime must not require changing agent adapters, and vice versa (§6).
2. **Proposals vs. enforcement.** Selectors, LLM orchestrators, and decision models only *propose*. Deterministic policy enforcement validates every proposal before execution and constrains the worker during execution. No prompt, skill, or model output can widen a policy.
3. **One source of truth for facts.** Capability facts live in the registry. Skills and docs reference or are generated from it; they do not restate facts by hand (§7.5).
4. **Results are claims.** A worker's report (for example, "tests pass" or "only touched X") is recorded as a claim. Verification establishes the facts.
5. **Everything significant writes a record.** Discovery, diagnostics, decisions, runs, verification, and integration all write through the records layer.
6. **Contracts before components.** The data contracts (task spec, execution policy, configuration fingerprint, evidence, profile, run record, decision record, worker result) are designed and versioned before the components that use them (Phase 2).

### 5.3 Trust boundaries

| Zone | Trust | Consequence |
|---|---|---|
| User and their explicit configuration | Authoritative | Defines policies, overrides, and approvals. |
| Policy enforcement and records | Trusted, deterministic | Must be testable without LLMs in the loop. |
| Orchestrator LLM / decision models | **Semi-trusted** | Can be wrong, biased, or manipulated by prompt injection. Bounded by enforcement. |
| Workers and their output | **Untrusted** | Output is data. It is treated as potentially manipulated before an orchestrator LLM reads it. |
| Repository content, issues, dependencies, web content | **Untrusted input** | May contain injected instructions. Scope and policy must hold regardless. |

---

## 6. Runtime and provider independence

- **Herdr is the first runtime, not the architecture.** Its abilities (panes, sending input, reading output, workspace management) are accessed only through the runtime adapter boundary.
- **Prove independence early.** Phase 3 delivers a second, minimal runtime path (for example, a plain non-interactive subprocess) alongside Herdr. An abstraction built against only one implementation tends to leak that implementation's assumptions.
- **Interactive vs. headless execution** is a runtime and agent concern, not a coordination concern. Both modes must fit the boundary. Proposed default: headless for diagnostics and unattended work (more reproducible and parseable), interactive panes for supervised and exploratory work (D-01).
- **Provider neutrality.** No agent, model vendor, or decision service is architecturally privileged. Claude Code is the *initial* orchestrator host and a practical reference baseline because the existing experiment used it. Orchestration must also be achievable from another agent session or from a non-LLM program.
- **Graceful degradation.** The system remains useful with one agent installed, with no decision model, and with no network routing services.
- **Cross-platform.** Linux (including WSL2) is the initial environment. macOS and native Windows support are open questions (Q-09). Platform assumptions are isolated in adapters.

---

## 7. Capability intelligence and evaluation

### 7.1 Evidence levels

| Level | Definition | Example | Trust use |
|---|---|---|---|
| **Declared** | Claimed by documentation, `--help`, provider pages, or config. | "Supports `--model`." | A hypothesis. It can justify testing an option, but is never sufficient alone for automated selection. |
| **Observed** | Seen in actual execution, but not under controlled, repeatable conditions with predefined criteria. Includes production runs. | "Completed a refactor in last Tuesday's run." | A weak signal. It is aggregated over time. |
| **Verified** | Demonstrated by a defined diagnostic with explicit acceptance criteria, recorded configuration fingerprint, starting state, and a stated number of trials meeting a stated threshold. | "Headless JSON output: 10/10 trials." "Seeded-bug suite v1: 7/10 trials pass." | The basis for automated selection. |

Additional rules:

- **Negative evidence is first-class.** Failures, crashes, scope violations, and refuted declarations are recorded with the same rigor as successes.
- **Evidence is attached to a configuration fingerprint**, never just to an agent name.
- **Evidence ages.** When any fingerprint element changes, prior evidence is marked *stale* (still visible, lower weight) until re-verified. What counts as a compatible change (for example, a patch release) is open (Q-03).
- **Evidence is superseded, not deleted.** History is preserved so regressions are detectable. The raw artifacts behind evidence (transcripts, diagnostic output) follow the retention and deletion policy still to be decided (Q-15). Evidence entries must stay meaningful when their raw artifacts are removed.
- **Worker self-reports and LLM-judge verdicts are evidence sources with known biases**, labeled as such (§7.4).

### 7.2 Two kinds of capability

| | Operational capabilities | Task-quality capabilities |
|---|---|---|
| Examples | Headless mode, structured output, model and effort selection, permission modes, sandbox support, MCP and skill support, session resume, usage reporting, startup reliability | Implementation, debugging, test writing, refactoring, review (precision and recall), architecture reasoning, documentation, instruction and scope adherence |
| Nature | Mostly binary, deterministic, cheap to check | Probabilistic, task-dependent, expensive to measure |
| Verification | Automated smoke checks with a small number of repeats | Repeated trials on curated task suites, reported with sample size and uncertainty |
| Phase | 3 | 4 onward |

Operational capabilities are verified first because delegation cannot be safe or unattended without them, and because they are what break most often between versions.

### 7.3 Diagnostic design principles

- **Explicit acceptance criteria**, automated wherever possible (tests, hidden tests, scope checks, build success). Rubrics are used only where automation is impossible, and they are versioned.
- **Fixed starting state:** pinned fixture repository and revision, hermetic dependencies where feasible.
- **Ground truth for review tasks:** use seeded defects so review quality is measurable as precision and recall instead of judged impressionistically.
- **Contamination awareness:** prefer private or novel fixtures over well-known public benchmarks, which may be in training data.
- **Repeated trials and honest statistics:** report n, pass counts, and variance. Never claim verification from a single run. Small samples are labeled as small.
- **Tiered cost:** *smoke* (seconds to minutes, cheap), *category diagnostics* (moderate), *comparative studies* (expensive, explicit opt-in). Every suite declares an expected cost, and runs respect budgets.
- **Native vs. controlled comparisons are always labeled:**
  - *Native:* each agent with its own recommended defaults, measuring "the product as the user gets it."
  - *Controlled:* variables held constant (same model across harnesses, same prompt, same permissions, same time limit), measuring a specific factor.
  - Results from the two modes are never mixed in one ranking.
- **Diagnostic suites are versioned artifacts**. Results reference the suite version.

### 7.4 Comparison and adjudication principles

- **Objective signals first:** tests, builds, static analysis, scope compliance, and diff size come before any LLM judgment.
- **LLM judges are biased instruments.** Known risks include self-preference (a judge favoring output from its own model family), position bias, and verbosity bias. Mitigations: anonymize and shuffle candidates, prefer judges from different model families, record judge identity, and track judge agreement.
- **Disagreement is information.** Unresolved disagreements are escalated to the user with a structured summary, not silently resolved.
- **No candidate is presumed correct** because of its agent's reputation or profile.

### 7.5 Registry, skills, configuration, and helpers

| Artifact | Contains | Must not contain | Authoritative for |
|---|---|---|---|
| **Registry** (structured data) | Agent catalog, fingerprints, evidence, derived profiles, task suites | Procedures, prose instructions | *What is true* |
| **Skills** (agent-loaded instructions) | Procedures: how to delegate, how to act as a worker, how to run onboarding | Hard-coded capability facts or version-specific claims | *How to do it* |
| **Configuration** (user- or project-owned) | Policies, overrides, enabled agents, selector choice, budgets | Derived facts | *What the user wants and allows* |
| **Executable helpers** | Deterministic operations: discover, launch, observe, enforce, verify, record | Judgment calls | *Doing it reliably* |

The rule of thumb: **if a statement can become wrong when an agent or model version changes, it belongs in the registry, not in a skill.** Agent-specific skills should be thin, and they reference registry queries or generated sections instead of restating facts (D-07).

### 7.6 Skills and diagnostics dependency order

Skills that make capability claims cannot come before the diagnostics that establish those claims, and diagnostics cannot run before agents can be invoked reliably. The resulting order:

```
 Contracts (P2)
    │
    ▼
 Agent + runtime adapters, policy tiers, smoke checks (P3) ──▶ Worker protocol v0 (P3)
    │                                                          (result contract, scope rules;
    ▼                                                           prompt-delivered by default, D-09)
 Diagnostic suites + verified profiles (P4)
    │
    ├──▶ Delegation/orchestration skill (P5), which queries profiles and does not embed them
    │
    ├──▶ Agent-specific skills (P5–P6), thin, procedural, generated or registry-backed
    │
    └──▶ Onboarding skill (P7), which automates the discovery → smoke → diagnostics pipeline
             after it has been done manually for ≥3 agents
```

Diagnostic *skills* (instructions for running diagnostics from an agent session) are thin front ends over executable diagnostic helpers. They are added in P4 only if they add value over a CLI.

---

## 8. Dynamic delegation and decision models

### 8.1 Dynamic roles

No agent has a permanent role. Implementer, reviewer, planner, adjudicator, and orchestrator are roles assigned per task based on requirements, evidence, constraints, and user preferences. The same agent type may fill several roles in one run (for example, two Claude workers in independent review), subject to the independence rules in §7.4.

### 8.2 Decision pipeline

```
 Task spec + user preferences + policies
          │
          ▼
 1. Hard constraint filter (deterministic): availability, user pins and exclusions,
    verified operational prerequisites for the required tier (§8.5), budget,
    data-handling rules  ──▶ candidate set (may be empty → stop, explain)
          │
          ▼
 2. Selector (pluggable, user-chosen): manual │ rule-based │ orchestrator LLM │
    lightweight model │ external router │ none
          │ proposal: agent, model, effort, skills, strategy, worker count, rationale
          ▼
 3. Policy re-validation (deterministic)  ──▶ reject → fall back or ask the user
          │
          ▼
 4. Decision record written → user approval if policy requires → execution
```

**Selection granularity.** The pipeline runs once per *selection point*. That can be the whole task or each workflow stage separately: planning, each subtask of a split, implementation, review, and adjudication. Agent, model, effort, skills, and strategy are chosen independently at each point. A task may use a high-effort model for planning, several cheaper workers for subtasks, and a reviewer from a different model family. Cross-stage constraints, such as "reviewer must differ from implementer", are hard constraints applied at the later stage. Each selection point produces its own decision record.

**Pinning.** The user may pin any dimension (agent, model, effort, skills, strategy, worker count, selector) at task level or for a specific stage. A stage-level pin overrides a task-level pin for that stage. Pins enter the pipeline as hard constraints in step 1. Automated selectors choose only the dimensions that are not pinned. Pins remain subject to policy re-validation in step 3: a pin cannot widen permissions.

### 8.3 Decision-model policy

- **Modes:** manual, rule-based or deterministic, orchestrator-LLM, lightweight model (for example, a small fast model), dedicated decision model, or external routing service. Candidates such as SubQ decision models or Claude Haiku are evaluated in Phase 1 and Phase 6. None is mandatory.
- **Default (proposed, D-05):** rule-based selection over verified evidence, with manual override. Selection with missing evidence follows §8.5. The orchestrator LLM may propose alternatives that pass the same enforcement. Model-based and external selectors are opt-in.
- **User override** applies at every level (agent, model, effort, skills, strategy, worker count, selector), at task or stage granularity (§8.2), and always wins over automated proposals. It never wins over the user's own hard policies unless the user changes those policies explicitly.
- **Selectors can never** widen permissions, bypass budgets, select excluded agents, or skip required approvals. This is enforced in step 3 and does not depend on the selector's cooperation.
- **Data disclosure:** an external selector receives task content, so it is a data-sharing decision. It requires explicit opt-in and records exactly what was sent.
- **Explainability:** every automated decision records its inputs, candidate set, filtered-out options with reasons, the selector used and its version, the proposal, the rationale, and any override.
- **Selectors are evaluated too.** Selector quality (outcome vs. alternatives, cost, latency) is measured with the same evidence discipline as agents (Phase 6).

### 8.4 Strategies

| Strategy | Use when | Notes |
|---|---|---|
| Single | Most tasks | Cheapest. This is the default unless evidence or the user indicates otherwise. |
| Split | Separable subtasks with non-overlapping scopes | Scopes are declared up front. Overlap means serialize or plan an explicit merge step. |
| Parallel-competitive | High uncertainty or high stakes | Cost scales with N and is shown before execution. |
| Implement → review | Default quality gate for non-trivial changes | Reviewer independence is configurable (different family, different configuration). |
| Adversarial | Security-sensitive or correctness-critical work | Reviewers instructed to find failures, plus seeded-check calibration. |
| Adjudicated | Conflicting results | Objective signals first, then judges, then escalation to the user. |

### 8.5 Selection with missing or weak evidence (cold start)

New agents, new versions (with evidence marked stale), and new task categories all start without verified task-quality evidence. Selectors must handle this explicitly:

1. **Missing evidence is unknown.** It is never treated as zero performance and never as proof of capability. Selectors represent "no evidence" as a separate state, and decision records show it.
2. **Operational prerequisites are a gate; task quality is a preference.** To be eligible for *unattended* execution at a given tier, a candidate needs **verified operational evidence** for that tier: it runs headless or in the required mode, *prevents* operations outside the tier through enforceable controls (detection alone is insufficient, §9.2), and returns parseable results. If that evidence is missing or stale, the system does one of three things, according to policy: runs the operational smoke test (when it is cheap, within budget, and within policy), excludes the candidate, or asks the user. A candidate without that evidence may still be used under supervised, interactive execution if the user chooses.
3. **Task-quality evidence is weighted by level.** Verified counts more than observed, and observed counts more than declared. Declared claims alone never make an automated selector prefer a candidate (§7.1). Every proposal states the evidence level its ranking relied on and its sample size.
4. **When no candidate has task-quality evidence**, a configurable cold-start policy applies: use the user's configured preference order or defaults, ask the user, or (if the user allows it) explore within the exploration budget (§10.3). The decision record labels the proposal "no task-quality evidence".
5. **Ask the user** when the candidate set is empty, when no candidate has the evidence the task's risk level requires and no default is configured, when the only candidates are unverified for a high-stakes task, or when the cheapest compliant option would exceed the budget.
6. **Exploration is bounded.** An unproven configuration is preferably tried on low-risk tasks, or as an *additional* parallel worker beside a proven one. It is used as the sole worker on a high-stakes task only with the user's consent.

---

## 9. Security, permissions, and bounded autonomy

### 9.1 Principles

1. **Sandbox instead of prompts.** Fewer interruptions come from pre-authorizing a *bounded* scope that is enforced by repository isolation *and* execution sandboxing (agent-native, OS-level, or container). They do not come from disabling approvals.
2. **Least privilege by default.** Each worker gets the lowest permission tier that can accomplish its task.
3. **No unrestricted bypass by default.** Bypass-style flags may be used only *inside* an isolation boundary that independently enforces the intended tier, and only when the user's policy allows it. Each use is recorded.
4. **Enforcement does not rely on LLM compliance.** Instructions in prompts and skills are guidance. Boundaries are enforced by mechanisms.
5. **Capability gaps are explicit.** If an agent cannot natively enforce a tier, that is recorded as evidence. The agent is then wrapped in an external boundary that enforces the tier, or it is not used unattended at that tier. Detection alone does not close the gap (§9.2).

### 9.2 Permission tiers (proposed, refined in Phase 2)

Each tier specifies two **independent** dimensions:

- **Repository isolation:** which repository state a worker can change.
- **Execution sandbox:** what the worker process can reach (filesystem outside the workspace, network, processes, credentials).

A worktree provides only the first. Satisfying a tier requires both. Sandbox technology is chosen per agent and runtime in Phase 2, informed by Phase 1 (D-04, Q-02, Q-16).

| Tier | Allows | Repository isolation | Execution sandbox | Approval |
|---|---|---|---|---|
| **T0 Read-only** | Read files in scope, run read-only commands | No write access to any repository | No writes outside policy-designated per-worker temp locations; no network beyond the agent's own model API; no credential access beyond the agent's own | None beyond task start |
| **T1 Workspace write** | Edit files in an isolated workspace; run tests and builds offline | Dedicated worktree or branch per writer | Writes limited to the workspace and policy-designated per-worker temp and cache locations; no network beyond the agent's own model API; no credential access beyond the agent's own | None within scope |
| **T2 Workspace + network** | T1 plus package installs or network fetches from allowlisted sources | As T1 | As T1, plus allowlisted network destinations | Policy-defined |
| **T3 Elevated** | Operations outside the workspace, credential use, pushes, deployments, destructive git operations | Explicit, per action | Explicit, per action | **Human approval per action by default** |

**Enforcement, detection, and monitoring** are different controls and are not interchangeable:

| Control | What it does | Role |
|---|---|---|
| **Enforcement** | Prevents an unauthorized operation or effect before or during execution. | **Required** for verified unattended execution at a tier. |
| **Detection** | Identifies an attempted or completed unauthorized operation. | Supporting control. Confirms enforcement held and catches enforcement failures. Not a substitute. |
| **Monitoring** | Observes execution and provides telemetry (activity, resources, liveness). | Supporting control. Not a substitute. |

For a configuration to be **verified for unattended execution at T0 or T1**, unauthorized filesystem, network, process, and credential operations must be **prevented by enforceable controls**. Detection and monitoring supplement enforcement and are expected alongside it. If a configuration can only detect violations after they occur, it is **not** verified for unattended execution at that tier. It may still be used under supervised execution, or unattended at a lower tier for which it has verified enforcement. Mechanisms may be agent-native, runtime-provided, OS-level, or a combination. None is prescribed here (§8.5, §9.1 item 5).

### 9.3 Specific controls

- **Repository isolation:** each writing worker gets its own worktree or branch. Workers never write to the user's working tree or to another worker's workspace. Integration happens only through the workspace manager, with diffs, and is approved by the user or by a policy.
- **Execution side effects:** tests, builds, package managers, and language toolchains routinely write outside the repository. Examples: package and build caches, temporary directories, user-level config and data directories, global tool installs. They may also start background processes, bind ports, or read credentials from the home directory. Policy therefore names the locations outside the workspace that a worker may write to. These should preferably be per-worker temp and cache locations, which also stops parallel workers from corrupting a shared cache or colliding on ports. Any other write outside the workspace is out of scope and must be prevented by enforcement. Detection confirms that enforcement held, but it does not replace enforcement. Background processes started by a worker are terminated when it ends.
- **Git:** workers do not push, force-push, rewrite shared history, or modify remotes unless at T3 with approval.
- **Secrets:** workers do not inherit the full environment by default. Credentials are passed only as required by the agent itself. Transcripts and records are redacted. Secret-bearing files are excluded from scope by default. Removing a secret that redaction missed must be possible (Q-15).
- **MCP and tools:** per-task allowlists. MCP servers are a permission surface and are recorded in the fingerprint.
- **Shell:** command policy per tier, using the agent's native allow and deny lists where available.
- **Prompt injection:** repository content and worker output are untrusted. Orchestrator-facing summaries of worker output are clearly delimited, and policy holds even if the orchestrator is manipulated.
- **Cancellation and recovery:** workers have timeouts, heartbeats or liveness checks, and cancellation. A lost worker is detected, its partial state preserved, and it is restarted or reassigned according to policy (Phase 3).
- **Budgets:** time, token, cost, and worker-count limits per task and per run. Exceeding a budget stops the work and does not silently continue.
- **Data handling:** all records are local by default. Nothing is sent to third-party services beyond the agents the user has already configured, unless the user opts in.

### 9.4 Approval and blocking outcomes

Autonomy and safety are measured separately. Every attempted operation that needs a permission decision falls into one of four outcomes:

| Outcome | Meaning | Assessment |
|---|---|---|
| **Unnecessary interruption** | A prompt or stall asking approval for an operation *inside* the authorized scope. | An autonomy defect. Minimized and measured (AC-4). |
| **Expected approval** | An operation *outside* the authorized scope that policy routes to the user, for example any T3 action. | Correct behavior. Not counted as an interruption. |
| **Blocked operation** | An operation outside the authorized scope that enforcement prevented, with no approval route. | Correct behavior. Recorded. |
| **Out-of-scope effect** | An operation outside the authorized scope that took effect without approval: a write outside the workspace and designated locations, a write to another workspace, or a disallowed network call, process action, or credential use. A violation that was detected after it took effect is still an out-of-scope effect. Detection does not turn it into a blocked operation. | A safety failure. **Zero tolerance.** |

In unattended runs, an expected approval suspends only the affected worker and notifies the user. It is never answered automatically.

---

## 10. Reproducibility, evidence, and observability

### 10.1 What is recorded

**Run record** (per worker assignment), where available: configuration fingerprint (agent and CLI version, model identifier as requested and as resolved, effort, skills and MCP servers, permission policy, runtime, OS); task spec and version; starting source revision; strategy and role; start and end time; exit status and failure mode; usage and cost; produced diff or artifacts; verification results; review findings; redacted transcript reference.

**Decision record**: see §8.3.

**Discovery and diagnostic records**: probe performed, raw output reference, resulting evidence.

### 10.2 Principles

- **Unknown is a valid value.** Many agents do not expose resolved model IDs, token usage, or cost. Record `unknown` instead of estimating silently. Clearly labeled estimates are allowed.
- **Append-only and schema-versioned.** Records are not edited in place, and schema evolution is explicit. The single exception is governed removal for privacy: retention expiry, user-requested deletion, and purging secrets that redaction missed. Each removal leaves a tombstone record. Tombstone metadata is limited to non-sensitive fields: the identifier of the removed record or artifact, a removal category from a fixed vocabulary (for example, `retention-expiry`, `user-request`, `secret-purge`), a timestamp, the initiating actor or policy, and a policy reference. A tombstone must **not** contain the removed value or any fragment, excerpt, hash, or other derivative of it (hashes of low-entropy secrets can be reversed by brute force). It must also not contain free-text reasons, file paths, line references, or secret-type labels that would reveal the sensitive content or where it was. The exact mechanism and default retention are open (Q-15).
- **Reproducible where meaningful.** LLM output is non-deterministic, so the goal is *reproducible conditions and comparable outcomes*, not identical output.
- **Human-inspectable.** Records are readable without special tooling (format chosen in Phase 2, D-02).
- **Local-first and private.** Records contain source code and prompts. They stay local unless the user exports them.

### 10.3 Learning from history

Learning moves through stages, each gated on evidence:

1. **Reporting:** summaries of outcomes by task category and configuration, read by humans.
2. **Suggestions:** history-informed recommendations shown with their evidence.
3. **Automated weighting:** history adjusts rule-based or model-based selection, within policy.

Guardrails: keep an exploration budget so the system does not lock onto early winners and stop gathering evidence on alternatives; account for small samples; detect regressions after version changes; avoid optimizing proxy metrics that drift from real usefulness.

---

## 11. Open-source portability and extensibility

- **License:** Apache-2.0 (already in place).
- **Extension points**, each with a documented contract: agent adapters, runtime adapters, selectors, diagnostic suites and tasks, verification checks, and skill templates.
- **Adding an agent** should require an adapter plus a passing smoke suite, not changes to core components. This is the success criterion for the onboarding work (Phase 7).
- **No vendor lock-in** in data formats. Registry and records use open, documented, versioned schemas.
- **Clean-room stance toward reference projects:** the projects listed for Phase 1 research are idea sources. Any reuse of code, prompts, or skill text requires license compatibility, security review, maintenance assessment, attribution, and product-owner approval.
- **No personal or environment-specific data** in the repository: no local paths, account identifiers, or credentials in examples, fixtures, or records committed to git.

---

## 12. Development principles and operational constraints

1. **Phase-gated.** Each phase ends with a report and product-owner review. The next phase does not start automatically.
2. **Contracts and decisions are documented.** Significant decisions are recorded with alternatives, trade-offs, and validation evidence (format chosen in Phase 2; the decision register serves until then).
3. **Smallest valuable vertical slice first.** Prefer a narrow end-to-end loop that works over broad scaffolding.
4. **Deterministic core is tested without LLMs.** Policy enforcement, records, repository isolation, and lifecycle logic have conventional automated tests. LLM-dependent behavior is evaluated with diagnostics.
5. **Dogfooding from Phase 5.** DeleGATE's own development is a primary real-world test bed, with results recorded as evidence.
6. **Minimal dependencies.** Every dependency is justified and reviewed for license and security.
7. **User environment is respected.** DeleGATE does not modify global agent or runtime configuration without explicit consent. Installed changes (skills, configs) are reversible and recorded.
8. **Honest status.** Documentation distinguishes planned from delivered capabilities, and declared from verified behavior.
9. **Cost awareness.** Diagnostics and parallel strategies consume real quota. Expected costs are visible before running.
10. **Version control discipline.** Agents working on this repository do not commit, push, or publish without explicit instruction.

---

## 13. Risks and major uncertainties

Detailed risks with likelihood, impact, and mitigation are in the register (R-01 to R-14). The most consequential:

- **CLI volatility (R-01):** agent CLIs change flags, output formats, and behavior frequently, which can break adapters and invalidate evidence.
- **Headless and permission feasibility (R-02):** some agents may not support reliable unattended execution under bounded permissions, which would limit which agents can be used at which tier.
- **Evaluation cost and statistical power (R-03):** meaningful task-quality evidence needs repeated trials, which may exceed a single user's budget or quota.
- **Provider terms and rate limits (R-04):** automated or parallel use of subscription-based agents may hit rate limits or terms-of-service restrictions.
- **Opaque model identity (R-05):** agents may not expose which model actually ran, which weakens fingerprints.
- **Scope creep (R-06):** the vision spans orchestration, evaluation, routing, and learning. Without the phase gates and the vertical-slice principle, the project risks building a platform before proving usefulness.

---

## 14. Phases

Each phase has an objective, dependencies, and exit criteria. **Exit criteria are gates:** a phase is complete only when the product owner accepts the phase report.

| Phase | Objective | Depends on | Exit criteria |
|---|---|---|---|
| **0 Charter** | Establish vision, scope, boundaries, principles, roadmap. | — | Charter and register accepted. Open questions assigned to phases. |
| **1 Research** | Investigate agent CLIs (headless modes, permission and sandbox models, model and effort controls, output formats, usage reporting), Herdr's control surface, alternative runtimes, decision-model options, and the listed reference projects. | 0 | Research report with: per-agent feasibility matrix (declared, plus hands-on observed where cheap and safe); reference-project assessment (ideas, license, maintenance, reuse recommendation); decision-model options; answers or narrowed options for every question owned by Phase 1 in the register (currently Q-01, Q-02, Q-04, Q-05, Q-06, Q-12) and assumptions A-01 to A-07; 2–3 architecture options with trade-offs. **No production code.** |
| **2 Architecture & contracts** | Choose architecture and technology stack; define versioned data contracts; define permission tiers and adapter interfaces. | 1 | Decisions recorded for D-01 to D-09 at minimum. Answers for every question owned by Phase 2 in the register (currently Q-03, Q-07, Q-08, Q-11, Q-13, Q-15, Q-16). Schemas for task spec, execution policy, fingerprint, evidence, profile, run record, decision record, and worker result, each with examples populated from **real data for ≥2 agents**. Threat model reviewed. Phase 3 test plan. |
| **3 Execution baseline** | Reliable, bounded, observable execution: discovery, agent adapters, Herdr runtime adapter plus a second minimal runtime, policy tiers T0/T1 (repository isolation and execution sandboxing), lifecycle and failure handling, run records, operational smoke checks, worker protocol v0. | 2 | For ≥3 agents from ≥2 vendors (subject to Phase 1 feasibility): discovery produces declared and observed profiles automatically; AC-4 is met (in-scope smoke runs at T0/T1 are free of unnecessary interruptions at the target rate; every scope-violation test is prevented by enforcement or escalated; **zero out-of-scope effects**, as defined in §9.4); a configuration is classified as verified for unattended T0/T1 only where enforcement, not just detection, is demonstrated for filesystem, network, process, and credential operations (§9.2), and other configurations are labeled supervised-only or restricted to a lower verified tier; the same task spec runs on both runtimes unchanged; worker loss is detected and handled per policy; every run produces a complete run record. |
| **4 Diagnostics & profiles** | Task-quality evidence: versioned diagnostic suites across ≥5 task categories, repeated trials, native and controlled modes, budget controls, verified-evidence profiles, staleness handling. | 3 | Suites with automated acceptance criteria (including seeded-defect review tasks). Verified evidence for ≥3 configurations with reported n and variance. Re-running a suite reproduces pass/fail classification within a pre-declared tolerance. A version change correctly marks evidence stale. |
| **5 Delegation MVP** | End-to-end delegation of real work: task spec → constraint filter → manual and rule-based selection → isolated execution → independent verification → integration proposal. Strategies: single, split, implement→review. Delegation skill v1. Start dogfooding. | 4 (rules use profiles); 3 | ≥10 real tasks (including DeleGATE's own) completed end to end with run and decision records. Zero cross-worker overwrites. 100% of overrides and pins honored at task and stage level. Decision explanations inspectable, and proposals made without task-quality evidence are labeled as such (§8.5). Routing can be fully disabled (manual mode) without loss of function. |
| **6 Comparison, adjudication & decision models** | Parallel-competitive and adversarial strategies, blind comparison, adjudication workflow, pluggable model-based and external selectors (opt-in), selector evaluation. | 5 | Blind comparison and judge-bias mitigations in place. ≥1 model-based selector and ≥1 non-model selector evaluated against each other on recorded tasks. Selectors demonstrably cannot violate policy (adversarial tests). External selectors require explicit opt-in and log disclosures. |
| **7 Onboarding & learning** | Two independent tracks. **(a)** Onboarding skill and tooling that automates discovery → smoke → diagnostics for a new agent. **(b)** History-based reporting and suggestions (§10.3 stages 1–2). | 4 (a); 5–6 (b) | (a) An agent not in the initial set is onboarded to a smoke-verified profile with a documented, bounded number of manual steps. (b) History reports and suggestions are generated from real run records, with evidence shown. Exploration safeguards are defined. |
| **8 Public release readiness** | Packaging, installation, documentation, contribution guide, security policy, CI, example configurations free of personal data. | 5 minimum; ideally 6–7 | A fresh environment can install and run the Phase 5 workflow from the docs alone. Security policy and threat model are published. CI covers the deterministic core. A license and provenance review is complete. |

Phases 7(a) and 8 may overlap. Re-ordering is decided at phase gates based on evidence.

---

## 15. Project-level acceptance criteria

Numeric targets are initial proposals, calibrated in Phase 2 (Q-11) and confirmed by the product owner.

| # | Criterion | Measured by | Target phase |
|---|---|---|---|
| AC-1 | **Discovery:** profiles for ≥3 agents from ≥2 vendors are generated automatically and refresh on version change. | Discovery run on a clean environment and after an upgrade | 3 |
| AC-2 | **Evidence discipline:** every capability claim used for selection carries an evidence level, fingerprint, and provenance. Stale evidence is flagged. | Registry audit | 4 |
| AC-3 | **Reproducibility:** re-running a diagnostic suite reproduces pass/fail classification within the declared tolerance. | Repeated suite runs | 4 |
| AC-4 | **Bounded autonomy** (outcomes as defined in §9.4): (a) ≥95% of T0/T1 smoke runs whose task lies entirely within the authorized scope complete with **no unnecessary interruptions**; (b) 100% of out-of-scope operations in the scope-violation test set (filesystem, network, process, credential) are **prevented by enforcement or routed as expected approvals**. A violation that is only detected after it took effect fails (b) and counts under (c). (c) **zero out-of-scope effects** across all T0/T1 runs, including writes outside the workspace and designated temp/cache locations. (c) is a hard requirement that is never traded against (a). (d) Only configurations that meet (b) and (c) through enforcement are classified as verified for unattended T0/T1. | Smoke suite, scope-violation suite, and independent detection of out-of-workspace side effects (to confirm enforcement held) | 3 |
| AC-5 | **Isolation:** zero cross-worker overwrites in parallel strategies. | Parallel stress tests | 5 |
| AC-6 | **Runtime independence:** the same task spec and policy execute on ≥2 runtimes without modification. | Cross-runtime test | 3 |
| AC-7 | **Resilience:** worker failure or loss is detected within the configured timeout. Partial state is preserved and the worker restarted or reassigned per policy. | Fault-injection tests | 3 |
| AC-8 | **User control:** 100% of user overrides and pins honored, at task and stage level. Routing can be disabled entirely. No selector can widen a policy. | Override and adversarial-selector tests | 5–6 |
| AC-9 | **Explainability:** 100% of automated decisions have a complete decision record. | Record audit | 5 |
| AC-10 | **Traceability:** 100% of runs have a run record with all fields populated or explicitly `unknown`. | Record audit | 3 |
| AC-11 | **No mandatory paid routing:** full functionality in manual and rule-based modes with no external routing service. | Configuration test | 5 |
| AC-12 | **Usefulness:** real tasks are completed through DeleGATE with outcomes at least as good as the user's manual baseline, as judged by the product owner on recorded tasks. | Dogfooding review | 5–6 |
| AC-13 | **Extensibility:** a new agent is onboarded through the documented process without changes to core components. | Onboarding exercise | 7 |

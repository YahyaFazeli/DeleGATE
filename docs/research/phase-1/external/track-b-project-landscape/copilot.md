# Deep Research: Existing Projects & Architecture for DeleGATE

**Track:** B — Project landscape  
**Research date:** 2026-12-07  
**Scope:** Public project metadata, repositories, READMEs, and linked official documentation available during this research.  
**Status caveat:** Findings are a dated snapshot, not an endorsement or adoption recommendation. No candidate was installed or run.

## 1. Executive Summary

The ecosystem does not present one obvious, complete model for DeleGATE. Instead, relevant capabilities are spread across different categories:

1. **Delegation skills and wrappers** demonstrate low-cost ways to invoke existing coding-agent CLIs, pass bounded prompts, preserve session identifiers, and return inspectable results. Examples include [claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill), [cli-agent-skills](https://github.com/billythekidz/cli-agent-skills), [skill-codex](https://github.com/skills-directory/skill-codex), and [adversarial-peers](https://github.com/wywwzjj/adversarial-peers). These are useful workflow references, not general orchestration platforms.

2. **Runtime and workspace tools** solve process persistence, terminal management, backend selection, and execution isolation. [Herdr](https://github.com/herdrdev/herdr) is an agent-aware terminal runtime; [OpenHands Agent Canvas](https://github.com/OpenHands/OpenHands) presents a broader, self-hostable control center with multiple agent backends. Neither should be conflated with an independent evaluation or adjudication system.

3. **Agent frameworks and workflow engines** offer reusable concepts for task state, message passing, event-driven execution, checkpoints, and workflow composition. [LangGraph](https://github.com/langchain-ai/langgraph), [CrewAI](https://github.com/crewAIInc/crewAI), and [Microsoft Agent Framework](https://github.com/microsoft/agent-framework) are examples. They generally target application developers building agentic applications, not specifically provider-agnostic coding-agent fleet management with evidence-based acceptance.

4. **Software-engineering agents and benchmarks** contribute evaluation and reproducibility practices. [SWE-agent](https://github.com/SWE-agent/SWE-agent) focuses on issue-to-patch task execution; [SWE-bench](https://www.swebench.com/) provides benchmark tasks and evaluation infrastructure. Their evaluation framing is valuable, but benchmark success is not a substitute for project-specific gates, security review, or deployment readiness.

The strongest cross-project architectural lesson is to keep **task policy and evidence** distinct from **agent invocation and runtime management**. DeleGATE could model an agent invocation behind a narrow adapter contract while keeping task state, permissions, workspace allocation, validation, review independence, and final acceptance under deterministic control. This need not require adopting any one framework.

The most promising patterns to investigate further are:

- Bounded task briefs and explicit worker permissions.
- Independent, fresh-context review with findings tied to an exact diff or snapshot.
- Deterministic validation gates whose results become stale when the candidate changes.
- A state machine with resumable, inspectable transitions.
- Adapter interfaces around provider CLIs and execution backends.
- Per-task evidence records that separate “ran,” “passed,” “unavailable,” and “not run.”
- Human approval for elevated-risk changes.

The most important cautions are:

- A Git worktree isolates working trees, **not processes or secrets**.
- A wrapper that launches a CLI does not necessarily constrain that CLI’s effective permissions.
- Independent model opinions are not independent if reviewers share the implementation context, prompt framing, or the same failure mode.
- Popularity, passing unit tests, or polished demos do not establish production-grade security or evaluation quality.
- Capability records inferred from a few successful runs can overfit and unfairly lock out new agents.
- External skills and plugin packages are executable supply-chain inputs, not merely documentation.

## 2. Research Methodology

### Sources and inspection

The research began with the four supplied references and expanded to public agent frameworks, runtime tools, and evaluation projects. Repository metadata and source README contents were checked for several candidates, with direct repository links included throughout. Official documentation links are used where available.

Primary repositories inspected at README level include:

- [taherfarg/claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill)
- [billythekidz/cli-agent-skills](https://github.com/billythekidz/cli-agent-skills)
- [skills-directory/skill-codex](https://github.com/skills-directory/skill-codex)
- [wywwzjj/adversarial-peers](https://github.com/wywwzjj/adversarial-peers)
- [herdrdev/herdr](https://github.com/herdrdev/herdr)
- [OpenHands/OpenHands](https://github.com/OpenHands/OpenHands)
- [microsoft/autogen](https://github.com/microsoft/autogen)
- [langchain-ai/langgraph](https://github.com/langchain-ai/langgraph)
- [crewAIInc/crewAI](https://github.com/crewAIInc/crewAI)
- [SWE-agent/SWE-agent](https://github.com/SWE-agent/SWE-agent)
- [FoundationAgents/MetaGPT](https://github.com/FoundationAgents/MetaGPT)
- [microsoft/agent-framework](https://github.com/microsoft/agent-framework)

The supplied `skills-directory/skill-codex` reference is a specific Claude Code plugin for invoking Codex, not a general searchable skill directory. The broad description of a directory or standard should not be inferred from that repository.

### Limits and confidence

This report is not a code audit, security assessment, license opinion, or hands-on comparison. No candidate was installed, run, or tested. “Architecture” claims about a project are based on its public repository and documentation; where implementation details were not inspected, that limitation is stated. Repository activity dates and license metadata are point-in-time indicators, not guarantees of future maintenance or license coverage for every component.

Search-result summaries can be inaccurate or stale. For example, the current AutoGen README explicitly says the repository is archived and directs new users to Microsoft Agent Framework; that first-party status statement takes precedence over generic search summaries or recent metadata timestamps. See [AutoGen README](https://github.com/microsoft/autogen#readme).

## 3. Existing Project Landscape

### Category 1: Delegation and peer-review skills

These projects make existing CLIs callable from another agent. Their key asset is operational workflow knowledge: which CLI command to invoke, how to pass prompts, how to capture output, and how to resume sessions. They do not automatically provide a reliable scheduler, permission boundary, or evidence-based acceptance model.

- [claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill): Claude-led workflow with Codex and Antigravity/Gemini workers and reviewers, a Python CLI engine, worktrees, gates, risk tiers, and task evidence. Repository metadata reported MIT licensing and a recent push on 2026-11-27. The project is narrowly centered on its specified provider mix.
- [cli-agent-skills](https://github.com/billythekidz/cli-agent-skills): portable skills for direct CLI delegation and an orchestrator workflow using Markdown records or GitHub Issues. Repository metadata reported no declared license and a push on 2026-07-31; confirm license before considering reuse. README documents broad opt-in tests and unusually explicit permission-bypass defaults.
- [skill-codex](https://github.com/skills-directory/skill-codex): a Claude Code plugin/skill for invoking Codex CLI, including model, reasoning, and sandbox selection. Repository metadata reported MIT licensing and a push on 2026-10-21. It is not a general orchestration runtime.
- [adversarial-peers](https://github.com/wywwzjj/adversarial-peers): agent-specific plugins and wrapper scripts for Codex, Claude Code, and Antigravity, supporting review, design analysis, debugging, collaboration, and delegated implementation. Repository metadata reported Apache-2.0 licensing and a push on 2026-11-18. Its README documents retained session identifiers and diagnostic output directories. It explicitly warns that its wrappers do not add sandbox or tool restrictions.

### Category 2: Agent runtimes and control centers

- [Herdr](https://github.com/herdrdev/herdr): Rust-based agent-aware terminal/workspace runtime. Its README describes persistent terminals, multiple local or remote machines, agent state visibility, CLI/socket control, plugins, and support for running existing agent CLIs without replacing them. Repository metadata reported Apache-2.0 and a push on 2026-12-05. It is a runtime/workspace layer, not a substitute for task adjudication. Source inspected here was primarily README-level; verify the current API, authorization model, and process persistence semantics directly before relying on them.
- [OpenHands Agent Canvas](https://github.com/OpenHands/OpenHands): a self-hostable control center and automation system with an Agent Server, multiple backends, and support for external coding agents, including ACP-compatible agents. The README describes local, Docker, VM, and remote backends and gives explicit warnings about unsandboxed filesystem access and workspace mounts. Repository metadata reported MIT licensing and active development on 2026-12-07. The repository spans several components and repositories, so the control center is not a small dependency to embed.
- [OpenHands software-agent-sdk](https://github.com/OpenHands/software-agent-sdk): the separate SDK/Agent Server repository identified by the OpenHands project as owning agent, tool, workspace, event, and conversation APIs. Relevant when examining execution interfaces; not separately inspected in depth for this report.

### Category 3: Agent/workflow frameworks

- [LangGraph](https://github.com/langchain-ai/langgraph): graph/state-machine-oriented agent workflow framework. Repository metadata reported MIT licensing and current activity. Its durable workflow, branching, and checkpointing concepts are relevant; adopting it would also introduce its programming model and ecosystem.
- [CrewAI](https://github.com/crewAIInc/crewAI): role/task-oriented agent orchestration framework. Repository metadata reported MIT licensing and current activity. Its role and task abstractions are worth comparing, but role-play metaphors should not be confused with enforceable permissions or actual capability evidence.
- [Microsoft Agent Framework](https://github.com/microsoft/agent-framework): Microsoft’s active successor direction to AutoGen, with Python and .NET support and agent/workflow orchestration. Repository metadata reported MIT licensing and an active push on 2026-12-06. It is a broad SDK, not a drop-in CLI delegation system.
- [AutoGen](https://github.com/microsoft/autogen): layered framework with Core, AgentChat, extensions, Studio, and benchmarking components. The current README states the project is archived and no longer maintained by Microsoft, and directs new users to Microsoft Agent Framework. The README says code is MIT while documentation is CC BY 4.0; repository-level license metadata alone is insufficient to determine code licensing. Treat as a historical architecture reference unless maintenance and support needs are separately addressed.
- [MetaGPT](https://github.com/FoundationAgents/MetaGPT): hierarchical, role/task-oriented multi-agent framework presented as a simulated software company. Repository metadata reported MIT licensing, but last push shown in the snapshot was 2026-01-21. This makes its activity look less recent than several comparators; confirm current maintenance and issue response before relying on it. Its software-team metaphor is not evidence that an agent’s assigned role is a security boundary.

### Category 4: Coding agents and evaluation

- [SWE-agent](https://github.com/SWE-agent/SWE-agent): issue-driven coding-agent research project. Repository metadata reported MIT licensing and a push on 2026-11-23. It is useful for studying controlled software-engineering actions, repeatable task setup, and evaluation loops, but its problem framing is not equivalent to orchestrating multiple heterogeneous CLIs.
- [SWE-bench](https://www.swebench.com/): benchmark and task corpus for evaluating issue-resolution agents. It illustrates the value of repeatable tasks and machine-checkable outcomes. Benchmark performance does not establish safety, quality on a particular repository, or review independence.
- [ModelPeer](https://github.com/makedirectory/ModelPeer): adjacent cross-model peer-review tool surfaced during discovery. It was not investigated at source level here; treat its claims as leads for follow-up, not established findings.

## 4. Detailed Analysis of the Most Relevant Projects

### 4.1 `taherfarg/claude-delegate-skill`

**Problem and approach.** A Claude Code-led workflow delegates implementation and review to Codex CLI and Antigravity CLI. README documents a Python standard-library engine, worktree support, task commands, project gates, timeouts, risk-based review requirements, and a task state progression such as `new → work → verify → review → triage → done`.

**Evidence and review.** It describes findings and verification attached to a `diff_hash`, so changes invalidate prior evidence. Its risk table differentiates low-, medium-, and high-risk work, and high-risk work requires human approval. The repository also documents real-CLI findings that escaped mocked tests, a useful reminder that provider integration behavior must be tested separately from unit-level wrapper behavior.

**Reusable ideas.** Deterministic task transitions; explicit `not_run`/`unavailable` states; evidence tied to a candidate snapshot; fresh-context reviewers; risk-tiered gates; bounded timeouts; and metrics that avoid storing code are worth studying.

**Limitations and adaptation.** It is a single workflow, Python CLI, and provider mix—not proof of a generic adapter architecture. Provider-specific authentication, CLI flags, and semantics must not leak into DeleGATE’s core contracts. Its own self-reported test and bug counts are project claims, not independently reproduced results.

**Security and reuse.** The README describes timeouts, secret scanning, sandboxing for a worker, and human approval. These features need source-level review to establish enforcement strength and bypass paths. MIT was reported in repository metadata. Direct code reuse is not recommended without a separate license, security, and compatibility review.

Sources: [repository](https://github.com/taherfarg/claude-delegate-skill), [README](https://github.com/taherfarg/claude-delegate-skill/blob/main/README.md), [design documents](https://github.com/taherfarg/claude-delegate-skill/tree/main/docs).

### 4.2 `billythekidz/cli-agent-skills`

**Problem and approach.** Portable skill instructions and direct CLI wrappers let a host agent delegate bounded tasks to Claude Code, Codex CLI, and Antigravity. An `orchestrator-cli` workflow coordinates Markdown records or GitHub Issues without requiring a separate CAO server.

**Implementation clues.** README documents tests without provider credentials, opt-in live CLI tests, process/session probes, transport tests, and Windows/macOS/Linux considerations. It records substantial provider-specific operational detail, including session resumption and cases where a CLI’s headless mode cannot accept a later prompt in the same process.

**Reusable ideas.** Separate provider wrappers, offline task records, fixture workers, explicit real-provider tests, preserving native session identifiers, and distinguishing one-shot execution from retained interactive processes.

**Limitations and adaptation.** A skill is primarily an instruction and invocation mechanism. It is not by itself a policy-enforcement layer. The README explicitly states that default direct delegation uses dangerous permission-bypass flags and requires a trusted workspace. Repository metadata showed `license: null`; do not infer that the repository is unlicensed or that it is safe to reuse—inspect its actual license files and terms.

**Reuse.** Reuse concepts and test strategy first. Direct reuse requires checking declared license, transitive scripts, CLI flags, and host-agent assumptions.

Sources: [repository](https://github.com/billythekidz/cli-agent-skills), [README](https://github.com/billythekidz/cli-agent-skills/blob/main/README.md).

### 4.3 `skills-directory/skill-codex`

**Problem and approach.** A Claude Code plugin invokes `codex exec` and can resume Codex sessions. Its documented example defaults analysis to read-only sandboxing and passes model and reasoning settings.

**Reusable ideas.** Explicitly make read-only analysis the default; expose model and sandbox choices; preserve the distinction between analysis and edits; document how output is summarized back to the orchestrator.

**Limitations and adaptation.** It is Codex-specific, Claude-hosted, and a skill/plugin rather than an independent scheduler. The repository README describes calling commands but does not establish robust process management, evidence storage, or independent acceptance. MIT was reported in repository metadata.

**Reuse.** Mostly a reference for plugin packaging and user-facing invocation, not a core component.

Sources: [repository](https://github.com/skills-directory/skill-codex), [README](https://github.com/skills-directory/skill-codex/blob/main/README.md).

### 4.4 `wywwzjj/adversarial-peers`

**Problem and approach.** Provider-specific peer skills use native CLIs for review, design challenge, debugging, and implementation. README shows Python wrappers per provider, a common responsibility expressed through different plugin manifests, per-call detail directories, output/session capture, and explicit session resume selectors.

**Reusable ideas.** Treat peer review as a separate task type; name the risk/design choice to challenge; capture raw output and stderr for audit; avoid “most recent” session selectors under concurrency; use shared wrapper contract tests and provider-specific tests.

**Limitations and security.** The README explicitly says wrappers add no model, sandbox, or tool restrictions and agents need local state and network access. Therefore, “review-only” is a prompt/workflow promise unless the invoked CLI is separately configured to enforce read-only behavior. Peer independence is also partial: reviewers can share the same repository state, prompt framing, model family, or blind spots. Apache-2.0 was reported in repository metadata.

**Reuse.** Good source for workflow and wrapper-test ideas. Direct code reuse needs review of wrapper behavior, plugin manifests, CLI versions, and permission handling.

Sources: [repository](https://github.com/wywwzjj/adversarial-peers), [README](https://github.com/wywwzjj/adversarial-peers/blob/main/README.md).

### 4.5 Herdr

**Problem and approach.** Herdr provides persistent terminal sessions and an agent-aware workspace. Its repository describes a Rust binary, background server, panes, status visibility, local/remote machines, CLI/socket API, and plugins. It runs existing agents rather than replacing their reasoning/runtime.

**Reusable ideas.** Long-lived process supervision, explicit worker lifecycle status, reattachment after client disconnect, transport abstraction, and a clean separation between terminal ownership and agent-provider behavior.

**Limitations.** Terminal persistence and pane status are not proof of process health, task completion, workspace isolation, or successful verification. An agent that is idle or blocked still requires task-level interpretation. Socket/API authentication and authorization, remote machine trust, secret propagation, and process cleanup require direct validation.

**Adaptation and reuse.** Herdr may be a useful optional execution backend or operational integration target, but coupling DeleGATE’s task model to a terminal multiplexer would narrow portability. Apache-2.0 was reported in metadata. No source-level API or security audit was performed here.

Sources: [repository](https://github.com/herdrdev/herdr), [official documentation](https://herdr.dev/docs/), [supported agents](https://herdr.dev/docs/supported-agents/).

### 4.6 OpenHands Agent Canvas / Agent Server

**Problem and approach.** Agent Canvas provides a self-hosted control center for coding agents and automations. Its README identifies the Agent Server as the execution API and separates Canvas, SDK/server, TypeScript client, and automation repositories. It supports local and remote backends and external agent CLIs.

**Reusable ideas.** Backend interface separation; explicit repository/component ownership; agent-server API distinct from UI; conversation-scoped Docker runtimes; testing matrices for agent/backend combinations; and visible security warnings for unsandboxed local mode.

**Limitations and security.** This is a broader product platform with multiple services, repositories, dependencies, and operational needs. The README warns that unsandboxed execution can give an agent full filesystem access. Docker workspace mounts expose the mounted project tree to the agent; containerization does not automatically make secrets safe or prevent all host/container risks. Canvas itself and automation services may remain outside the per-conversation sandbox.

**Reuse.** Study its boundaries and backend model. Direct dependency would require assessing its operational footprint, server/API contracts, state model, and security configuration. Repository metadata reported MIT for the Canvas repository.

Sources: [Canvas repository](https://github.com/OpenHands/OpenHands), [architecture](https://github.com/OpenHands/OpenHands/blob/main/docs/architecture.md), [self-hosting guide](https://github.com/OpenHands/OpenHands/blob/main/docs/SELF_HOSTING.md), [ACP agent setup](https://github.com/OpenHands/OpenHands/blob/main/docs/ACP_AGENTS.md), [SDK](https://github.com/OpenHands/software-agent-sdk).

### 4.7 Workflow frameworks: LangGraph, CrewAI, Microsoft Agent Framework, AutoGen, MetaGPT

These systems are best compared as workflow/application frameworks, not as coding-CLI supervisors.

- **LangGraph:** useful reference for explicit state, conditional transitions, branching, and checkpointed workflows. Its graph model can make control flow inspectable, but excessive graph modeling can turn a small workflow into a maintenance burden. Sources: [repository](https://github.com/langchain-ai/langgraph), [documentation](https://docs.langchain.com/oss/python/langgraph/).
- **CrewAI:** provides role/task/team abstractions and orchestration. Useful for comparing task decomposition and role configuration, but role descriptions should not be treated as permission controls, capability measurements, or evidence of independent review. Sources: [repository](https://github.com/crewAIInc/crewAI), [documentation](https://docs.crewai.com/).
- **Microsoft Agent Framework:** active successor direction from Microsoft, with Python/.NET support. Useful if DeleGATE needs an SDK framework rather than thin CLI adapters; evaluate dependency cost, provider support, state persistence, and compatibility before adoption. Sources: [repository](https://github.com/microsoft/agent-framework), [documentation](https://learn.microsoft.com/en-us/agent-framework/).
- **AutoGen:** its README reports an event-driven Core, higher-level AgentChat, extensions, Studio, and benchmark tools. It is archived according to the current README; use for historical study, not as a presumed maintained dependency. README distinguishes MIT code from CC BY 4.0 documentation. Sources: [repository and status](https://github.com/microsoft/autogen), [migration direction](https://learn.microsoft.com/en-us/agent-framework/migration-guide/from-autogen/).
- **MetaGPT:** hierarchical agents model a software team. The project can inform role/task decomposition experiments, but a simulated organization can impose process overhead and create the illusion of checks that are not deterministic. Its less recent push in the metadata snapshot warrants a maintenance check. Sources: [repository](https://github.com/FoundationAgents/MetaGPT), [paper](https://arxiv.org/abs/2308.00352).

### 4.8 SWE-agent and SWE-bench

SWE-agent demonstrates task-oriented coding-agent execution against repository issues, while SWE-bench supplies repeatable issues and test-based evaluation. The transferable lesson is not “benchmark score equals quality”; it is that comparisons need fixed task inputs, controlled environments, explicit outcomes, and reproducible evaluation.

Important gaps for DeleGATE include user-specific acceptance criteria, permissions, secrets, side effects, adversarial review, and long-term agent capability calibration. Benchmark datasets may also become contaminated or cease to represent real-world task distributions.

Sources: [SWE-agent](https://github.com/SWE-agent/SWE-agent), [SWE-bench](https://www.swebench.com/), [SWE-bench repository](https://github.com/SWE-bench/SWE-bench).

## 5. Delegation and Worker Communication Patterns

### Patterns observed

1. **Prompt handoff via CLI.** The host agent invokes a local CLI with a prompt, flags, and working directory. Simple and interoperable, but output parsing, process lifecycle, error semantics, and permission behavior vary by provider. Seen in the delegation and peer-skill repositories.

2. **Native session resume.** Capture provider-native conversation/session identifiers and explicitly resume them. Useful for long tasks, but identifiers must be correlated to DeleGATE task/attempt IDs; “last session” selectors are unsafe with concurrent workers.

3. **Persistent process with streaming transport.** A long-running process accepts multiple turns through JSONL, app-server, or PTY. Better for latency and interactive continuation, but harder to supervise, cancel, bound, and recover than one-shot calls. Test each CLI’s exact behavior and version.

4. **Runtime-mediated messaging.** Herdr-like socket/CLI controls can spawn panes and coordinate terminal workers. This can improve operator visibility but creates a runtime-specific protocol and still needs an independent task contract.

5. **Application-level agent messages/events.** Frameworks such as AutoGen and LangGraph model typed events or state transitions. Stronger for structured workflows; introduces framework and model-client coupling if adopted wholesale.

### Suggested neutral task contract

A task record should distinguish at least:

- Task/attempt ID, parent task, objective, and acceptance criteria.
- Exact input snapshot and workspace/repository revision.
- Agent adapter and runtime identity/version.
- Requested role as a *task mode*, not a capability claim.
- Allowed file scope, tools, network, secrets, and approval mode.
- Time, token/cost, and concurrency budgets.
- Expected output schema and evidence requirements.
- Cancellation and retry semantics.
- Worker result status: succeeded, failed, timed out, cancelled, unavailable, or incomplete.
- References to logs, artifacts, session IDs, and validation evidence.

Treat worker text as untrusted data. Parse structured results with schema validation, retain raw output separately, and never let a worker’s claim that “tests passed” replace deterministic gate execution.

## 6. Review, Adjudication, and Result Integration Patterns

### Independent review

Fresh context can reduce anchoring but does not establish independence. Stronger independence means the reviewer receives a stable candidate snapshot and review scope, is not shown the implementer’s self-justification or prior reviewer findings, and has no edit authority unless separately requested. Even then, shared model training, provider, tools, repository context, and prompt bias remain.

Ask reviewers for actionable findings with locations, severity, rationale, and a falsifiable verification suggestion. Preserve disagreement rather than averaging model opinions into a false consensus.

### Adjudication

A deterministic or human-controlled adjudicator can:

1. Validate worker output schema and candidate revision.
2. Run project gates on the exact candidate snapshot.
3. Deduplicate findings while retaining provenance.
4. Require triage decisions: fix, accept with rationale, reject as unsupported, or defer.
5. Escalate by risk and policy; do not let an agent waive its own failed gate.
6. Invalidate stale evidence when candidate content changes.
7. Record the final human/system decision and reasons.

The `diff_hash` and risk-tier approach described by `claude-delegate-skill` is a useful idea, but the hash scope, untracked files, generated artifacts, submodules, environment, and gate configuration must be precisely defined.

### Integration choices

- **Patch or commit per worker:** enables clear provenance and review; conflicts still need resolution.
- **Branch/worktree per worker:** practical for independent implementations; requires orchestration for setup, cleanup, and merge.
- **Shared staging branch:** simple for sequential work but unsuitable for concurrent uncoordinated edits.
- **Human-approved integration:** safer for high-risk changes but can bottleneck.
- **Automated staging integration:** efficient only when gates, rollback, and ownership boundaries are reliable.

Do not merge based on textual agreement among agents. Acceptance should depend on candidate state, deterministic checks, review evidence, and policy.

## 7. Runtime and Workspace Management Patterns

| Strategy | Helps with | Does not guarantee | Main trade-off |
|---|---|---|---|
| Separate Git branches/worktrees | Parallel source edits, branch-based review | Process isolation, secret isolation, filesystem containment | Fast and lightweight, shared repository metadata/disk |
| Separate full clones | Working-tree and repository-file separation | Host/process/network isolation | More disk and setup, simpler ownership |
| Containers | Filesystem/process boundary when configured | Protection against all kernel/runtime flaws, safe mounts, secret handling | Operational complexity and image maintenance |
| VMs | Stronger environment separation | Correct policy, safe credentials, immunity from vulnerabilities | Highest resource and management cost |
| Shared checkout/branch | Minimal setup | Conflict avoidance, independent review, isolation | High overwrite and coordination risk |
| Patch-only output | Limits worker write surface if enforced | Correctness or safe patch application | Integration and context limitations |

A worktree is a Git collaboration primitive, not a security sandbox. Containers/VMs only help when mounts, credentials, capabilities, user IDs, network, and runtime configuration are constrained. A read-only reviewer should be enforced by the CLI/runtime and filesystem, not merely by a prompt.

Lifecycle management should cover startup health, heartbeat or output inactivity, timeout, cancellation, process-tree termination, artifact collection, workspace cleanup, and recovery after orchestrator restart. Terminal state indicators such as “idle” or “blocked” are useful signals, not proof of success.

## 8. Skills, Protocols, and Onboarding Patterns

### Skills

A skill package can contain procedural instructions, examples, scripts, and metadata. It is a distribution mechanism, not a trusted capability registry. Skill installation and update paths create supply-chain risk: inspect code, pin versions/commits, test in isolation, record provenance, and avoid unattended installation from arbitrary repositories.

The [Agent Skills specification](https://agentskills.io/specification) describes a portable `SKILL.md` format and progressive disclosure. Evaluate real support across target clients; “portable” format does not mean identical behavior or security semantics across hosts.

Recommended separation:

- **Capability registry:** observed facts, tested versions, supported modes, limitations, and confidence.
- **Skill/procedure:** how an adapter or agent should be invoked and what output is expected.
- **Policy:** permissions, risk rules, network, secrets, workspace access, and approval requirements.
- **Evidence store:** actual diagnostic and task outcomes with timestamps and environment details.

Do not embed mutable performance rankings or self-reported capability claims as trusted facts in a skill.

### MCP and A2A

[MCP](https://modelcontextprotocol.io/specification/2025-11-25) standardizes model/tool-server interactions and capability discovery; it does not by itself provide secure execution or agent-to-agent adjudication. A server may execute commands or expose sensitive data, so server trust, auth, scopes, transport, and user consent matter. MCP is potentially useful for DeleGATE tools or registry queries, but a native CLI adapter may be simpler for local coding agents.

[Google’s A2A protocol](https://google.github.io/A2A/) targets agent-to-agent communication and task delegation. Its value depends on whether DeleGATE needs remote, independently hosted agents. For local CLIs, a simpler versioned JSON/JSONL contract may have lower complexity. Protocol choice should follow actual interoperability requirements rather than standards enthusiasm.

### Onboarding and diagnostics

A repeatable onboarding flow could probe, without making code changes:

1. Binary presence/version and supported invocation modes.
2. Authentication status without printing credentials.
3. Read-only prompt and structured-output fidelity.
4. Session creation/resumption behavior.
5. Timeout, cancellation, and process cleanup.
6. Workspace path and symlink handling.
7. Permission/sandbox behavior using a disposable fixture.
8. Network and MCP/plugin configuration exposure.
9. Platform-specific output encoding and PTY behavior.
10. A record of tested version, date, OS, adapter version, and limitations.

Diagnostics must be safe by default: disposable workspaces, synthetic data, no secrets, no unexpected provider usage without consent, and explicit separation of offline tests from live quota-consuming probes.

## 9. Security and Trust-Boundary Analysis

### Threat surfaces

- **Prompt injection:** repository files, issue text, docs, dependencies, and tool output can contain instructions. Worker prompts should explicitly treat these as data; policy must remain outside model control.
- **Untrusted worker output:** model-generated commands, patches, “approval” claims, and test summaries are not authoritative. Validate against schemas and rerun checks.
- **Privilege escalation:** permission-bypass CLI flags can grant broad filesystem or command access. A wrapper cannot claim least privilege when it launches a full-access CLI.
- **Workspace escape:** worktrees share host-level access; symlinks, absolute paths, Git metadata, sibling worktrees, and mounted parent directories can defeat assumed boundaries.
- **Secrets:** provider credentials often live in user home directories or environment variables. Do not mount/copy broad home state into workers; use scoped, short-lived credentials where available.
- **Network access:** model CLIs, MCP servers, package managers, tests, and malicious code can exfiltrate data. Define network egress policy and log exceptions.
- **External skills/plugins:** scripts are executable code; plugin marketplaces and “curl | shell” installers need provenance, pinning, and review.
- **Evidence tampering/staleness:** a gate result must bind to the exact candidate, test command/config, runtime, and relevant environment. Re-run after edits.
- **Cross-worker interference:** shared resources, ports, caches, Git state, and test databases can contaminate results.

### Defense-in-depth principles

1. Orchestrator policy is deterministic and cannot be changed by worker prompts.
2. Default to read-only for reviewers; grant edits only to assigned implementation attempts.
3. Use isolated workspaces and least-privilege execution; separate Git isolation from sandboxing in the threat model.
4. Minimize secret exposure; do not copy broad agent state between providers or workers.
5. Require explicit human authorization for dangerous permissions, external side effects, and high-risk integration.
6. Pin adapter and skill versions; retain provenance and hashes.
7. Record command, exit code, logs, environment metadata, and candidate hash for evidence.
8. Test sandbox boundaries and cancellation behavior, not just happy-path task completion.

## 10. Analysis Through All Five Lenses

### Lens 1 — Architecture-first

The most maintainable shape is a small deterministic core with versioned contracts for task, attempt, result, evidence, and policy. Agent adapters translate those contracts into provider-specific commands/protocols; runtime adapters manage process/workspace lifecycles; validation runs independently of the model. Evidence is a first-class record, not a summary paragraph. Avoid coupling policy to skills, terminal UI, or one framework’s agent abstraction.

### Lens 2 — Implementation-first

The inspected skill projects reveal concrete CLI realities: provider-native flags differ; session resume identifiers differ; one-shot and streaming modes are not interchangeable; PTY behavior may be platform-specific; stderr and output need durable capture. Use fixture CLIs for deterministic tests and opt-in live tests for provider behavior. Explicitly document version-tested support. A small adapter may be easier to maintain than embedding a full multi-agent framework.

### Lens 3 — Security-first

The largest gap between marketing and enforcement is often permission control. “Reviewer,” “sandboxed,” and “isolated” are not meaningful without checking runtime flags, mounted paths, inherited credentials, network permissions, and child processes. Worktrees protect against accidental file collisions, not a malicious or compromised worker. Skill and MCP installation are supply-chain boundaries. Human approval should be enforced outside model-generated text.

### Lens 4 — Evaluation-first

Fair evaluation requires equivalent task scope, repository revision, time/cost limits, model settings where possible, and test environments. Record unavailable/quota errors rather than silently excluding failed attempts. Separate first-pass performance from retry/rescue results. Measure correctness, regressions, review precision, severity calibration, cost, latency, and human intervention. Avoid tuning an agent selection policy on a tiny biased sample; preserve exploration and uncertainty.

### Lens 5 — Critical / Systems-first

Parallelism can increase cost, rate-limit failures, merge conflicts, and nondeterminism faster than it increases throughput. More reviewers can increase noise and correlated false confidence. Persistent sessions can leak context across tasks. Multi-agent “teams” may be overbuilt compared to independent workers plus deterministic tests. Sophisticated protocols are not valuable unless they solve real remote interoperability needs. Maintenance burden arises from CLI churn, platform support, adapter tests, workspace cleanup, policy updates, and schema evolution.

## 11. Comparative Matrix

| Project | Category | License/status snapshot | Main contribution | Notable limitation for DeleGATE |
|---|---|---|---|---|
| [claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill) | Delegation workflow/skill + CLI | MIT; recent push 2026-11-27 | State machine, risk tiers, hash-bound gates/reviews | Provider-specific; claims not independently tested |
| [cli-agent-skills](https://github.com/billythekidz/cli-agent-skills) | Portable skills/wrappers | No license in repository metadata; push 2026-07-31 | Cross-CLI invocation, session and transport diagnostics | Permission-bypass defaults; verify license; skill is not enforcement |
| [skill-codex](https://github.com/skills-directory/skill-codex) | Claude plugin for Codex | MIT; push 2026-10-21 | Invocation flags, read-only analysis default | Single host/provider integration |
| [adversarial-peers](https://github.com/wywwzjj/adversarial-peers) | Peer-review plugins/wrappers | Apache-2.0; push 2026-11-18 | Fresh peer workflows, session IDs, logs, tests | Wrappers add no sandbox restrictions |
| [Herdr](https://github.com/herdrdev/herdr) | Terminal/runtime | Apache-2.0; active snapshot | Persistent agent-aware workspaces and lifecycle UI | Not task adjudication; security/API need validation |
| [OpenHands Agent Canvas](https://github.com/OpenHands/OpenHands) | Control center/backend orchestration | MIT; active snapshot | Backend abstraction, self-hosting, runtime choices | Broad platform footprint; mount/sandbox configuration critical |
| [LangGraph](https://github.com/langchain-ai/langgraph) | Workflow framework | MIT; active snapshot | Stateful graph execution/checkpointing | Framework complexity and ecosystem coupling |
| [CrewAI](https://github.com/crewAIInc/crewAI) | Role/task framework | MIT; active snapshot | Team/task decomposition abstractions | Role semantics do not enforce permissions or capability |
| [Microsoft Agent Framework](https://github.com/microsoft/agent-framework) | Agent/workflow SDK | MIT; active snapshot | Current Microsoft framework direction | Broad SDK; not a local CLI supervisor |
| [AutoGen](https://github.com/microsoft/autogen) | Agent framework | Archived per README; code MIT/docs CC BY 4.0 | Layered event-driven design and benchmark tooling | No ongoing Microsoft maintenance/security fixes |
| [MetaGPT](https://github.com/FoundationAgents/MetaGPT) | Hierarchical agent framework | MIT; less recent push in snapshot | Role/task software-team model | Opinionated workflow; verify maintenance and practical value |
| [SWE-agent](https://github.com/SWE-agent/SWE-agent) | Coding agent/research | MIT; active snapshot | Issue-to-patch execution and evaluation | Narrow task framing; not heterogeneous orchestration |

## 12. Useful Patterns for DeleGATE

1. **Define stable, provider-neutral contracts.** Keep task intent, permissions, result schema, and evidence independent of CLI-specific arguments.
2. **Separate four responsibilities:** orchestrator/state machine; agent adapter; runtime/workspace adapter; deterministic policy/evaluation layer.
3. **Make attempts immutable records.** Preserve provider, model/settings, adapter version, repository revision, workspace, prompts, result, and logs.
4. **Use explicit status vocabulary.** Distinguish pass/fail from unavailable, not run, timed out, cancelled, and invalidated.
5. **Bind evidence to the exact candidate.** Record source snapshot, gate definitions, commands, exit codes, and environment; invalidate on relevant changes.
6. **Offer independent implementation and review as policies.** Independence should be measurable/configurable, not inferred from different role labels.
7. **Make concurrency opt-in and bounded.** Per-provider concurrency, total cost/time, process cleanup, and rate-limit handling are core operations.
8. **Separate skill instructions from capabilities.** Registry facts should include tested versions and evidence; skills should describe procedure and compatibility.
9. **Use risk-based human gates.** High-impact changes, broad permissions, external side effects, and uncertain evaluations require explicit approval.
10. **Support more than one runtime path.** A local process adapter can be the baseline; optional Herdr/container/remote backends can be added behind a runtime contract.
11. **Maintain an exploration path.** Compare new agents using controlled, representative tasks; do not freeze early winners based on small samples.
12. **Test adapters at three levels:** contract tests with fixtures, platform integration tests, and clearly opt-in authenticated live tests.

## 13. Patterns That Should Probably Be Avoided

- Treating a prompt or skill saying “read-only” as a security control.
- Launching workers with permission bypass by default without a clearly scoped, isolated workspace and explicit consent.
- Sharing one mutable checkout among concurrent writers.
- Equating a worktree with a sandbox.
- Allowing the implementing agent to be the sole reviewer or approver.
- Accepting “tests passed” without independently running gates and preserving output.
- Treating a model’s confidence or a reviewer vote count as calibrated truth.
- Selecting agents solely by historical win rate without uncertainty, recency, task-type stratification, and exploration.
- Persisting prompts/results without retention and secret-redaction policy.
- Adopting a large workflow framework before requirements demonstrate that its state, persistence, or distribution capabilities are needed.
- Building a custom distributed agent protocol before confirming a real cross-machine interoperability use case.
- Installing remote skills/plugins automatically or using unpinned shell installers without review.
- Using one giant role catalog as a proxy for dynamic role selection.
- Automatically retrying failed providers in ways that obscure quota, authentication, or security failures.
- Treating stars, activity timestamps, or a successful demo as a substitute for maintenance, security, and reproducibility review.

## 14. Architectural Options and Trade-offs

### Option A — Thin local orchestrator

A deterministic CLI/state store invokes provider CLIs through adapters, with per-attempt workspaces and local gates.

- **Pros:** Small footprint, inspectable, easy to prototype, minimal framework lock-in.
- **Cons:** DeleGATE owns process supervision, retries, persistence, policy, and platform-specific CLI behavior.
- **Fit:** Strong initial architecture if local execution is the main target.

### Option B — Workflow framework as core

Implement task flows using a framework such as LangGraph or Microsoft Agent Framework.

- **Pros:** Existing state/workflow primitives, integrations, and potentially checkpointing.
- **Cons:** Additional dependency/API churn, framework concepts may dominate domain model, security still remains DeleGATE’s responsibility.
- **Fit:** Consider if durable branching workflows and framework integrations are established requirements.

### Option C — Runtime-centric execution

Delegate process and workspace lifecycle to Herdr or OpenHands-style backends while DeleGATE owns policy and evidence.

- **Pros:** Reuse persistence, remote backends, terminal/process UX, or container execution.
- **Cons:** Runtime-specific APIs, broader deployment surface, coupling and trust boundaries.
- **Fit:** Good as optional adapters; not necessary to make the policy core depend on one runtime.

### Option D — Skills-first orchestration

A host agent uses skills to invoke workers and coordinate tasks.

- **Pros:** Fast onboarding, human-readable workflow, fits existing coding-agent environments.
- **Cons:** Control flow can be prompt-dependent; policy and enforcement are difficult to guarantee; auditability may vary by host.
- **Fit:** Useful as an interface or convenience layer, not sole source of truth for security/evaluation.

### Likely hybrid

A defensible direction to validate is a small stateful orchestrator with versioned task/result contracts, provider adapters, swappable runtimes, and a deterministic evidence/policy engine. Skills and MCP can expose procedures/tools without becoming the authority for capability, permission, or acceptance. Begin with local execution and explicit seams rather than committing to distributed services prematurely.

## 15. Open Questions Requiring Direct Validation

1. Which agent CLIs must be supported initially, and what stable machine-readable invocation modes do they expose?
2. Can each target CLI enforce true read-only, file-scope, network, and approval restrictions?
3. What is the intended trust model for repository content, third-party skills, MCP servers, and worker-generated commands?
4. Is Herdr an optional operator/runtime integration, or a required execution layer? What API stability and authorization guarantees are needed?
5. What is the minimum useful workspace isolation on each supported OS? Are containers/VMs available and acceptable?
6. How should secrets and provider-native authentication be made available without exposing broad home directories?
7. Which gates are mandatory, configurable, risk-based, or human-approved? Who may change gate policy?
8. What exactly is hashed to identify a candidate: tracked diff, untracked files, submodules, config, generated files, and dependency state?
9. How are concurrent attempts made comparable when providers differ in model, sampling, tool access, and context?
10. What statistical evidence is sufficient to update capability scores without early lock-in or survivorship bias?
11. How should disagreement between tests, reviewers, and human judgement be represented?
12. What are retention, redaction, and export policies for prompts, logs, source snippets, and provider session IDs?
13. Which live integration tests may incur cost or modify provider-side history, and how is consent expressed?
14. What versioning and compatibility policy applies to adapters, capabilities, skills, task contracts, and persisted records?
15. How will DeleGATE detect stuck, blocked, crashed, quota-limited, or falsely “done” workers across process and remote runtimes?

## 16. Sources and References

### Supplied projects

- [taherfarg/claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill)
- [billythekidz/cli-agent-skills](https://github.com/billythekidz/cli-agent-skills)
- [skills-directory/skill-codex](https://github.com/skills-directory/skill-codex)
- [wywwzjj/adversarial-peers](https://github.com/wywwzjj/adversarial-peers)

### Runtimes and coding-agent platforms

- [Herdr repository](https://github.com/herdrdev/herdr)
- [Herdr documentation](https://herdr.dev/docs/)
- [OpenHands Agent Canvas](https://github.com/OpenHands/OpenHands)
- [OpenHands architecture documentation](https://github.com/OpenHands/OpenHands/blob/main/docs/architecture.md)
- [OpenHands self-hosting guide](https://github.com/OpenHands/OpenHands/blob/main/docs/SELF_HOSTING.md)
- [OpenHands Agent SDK](https://github.com/OpenHands/software-agent-sdk)

### Frameworks and protocols

- [LangGraph repository](https://github.com/langchain-ai/langgraph)
- [LangGraph documentation](https://docs.langchain.com/oss/python/langgraph/)
- [CrewAI repository](https://github.com/crewAIInc/crewAI)
- [CrewAI documentation](https://docs.crewai.com/)
- [Microsoft Agent Framework repository](https://github.com/microsoft/agent-framework)
- [Microsoft Agent Framework documentation](https://learn.microsoft.com/en-us/agent-framework/)
- [AutoGen repository and archived-status notice](https://github.com/microsoft/autogen)
- [AutoGen migration guide](https://learn.microsoft.com/en-us/agent-framework/migration-guide/from-autogen/)
- [Agent Skills specification](https://agentskills.io/specification)
- [Model Context Protocol specification](https://modelcontextprotocol.io/specification/2025-11-25)
- [Agent2Agent protocol](https://google.github.io/A2A/)

### Evaluation and adjacent projects

- [SWE-agent repository](https://github.com/SWE-agent/SWE-agent)
- [SWE-bench website](https://www.swebench.com/)
- [SWE-bench repository](https://github.com/SWE-bench/SWE-bench)
- [MetaGPT repository](https://github.com/FoundationAgents/MetaGPT)
- [MetaGPT paper](https://arxiv.org/abs/2308.00352)
- [ModelPeer repository](https://github.com/makedirectory/ModelPeer)
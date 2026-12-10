# **DeleGATE — Phase 1 External Project Landscape Research**

**Research track:** Track B — Existing Projects & Architecture\
**Researcher:** Agent 01\
**Report:** `agent-01.md`\
**Research date:** 7 December 2026\
**Research type:** Independent architectural and technical investigation

## **Research boundary**

This investigation treats DeleGATE as an independent system rather than an extension of Claude Code, Herdr, or any particular orchestration framework.

The central architectural question is:

**How can a system coordinate heterogeneous coding agents, obtain independently verifiable results, evaluate their capabilities, and integrate their work safely without becoming dependent on a particular model provider or execution environment?**

An important distinction guides the research:

- An agent is a reasoning and task-execution capability.
- An adapter translates between DeleGATE's contracts and an agent's interface.
- A runtime manages processes, sessions, and execution environments.
- An orchestrator manages tasks, delegation, scheduling, and workflow state.
- A policy layer controls permissions and trust boundaries.
- An evidence layer records what happened and why a result should be trusted.

These responsibilities should not automatically be combined into one application or one agent.

## **1. Executive Summary**

### **1.1 Principal findings**

The ecosystem contains useful implementations of nearly every individual capability DeleGATE requires. However, the projects examined generally solve different subsets of the problem.

The strongest architectural references fall into six groups:

| Category                      | Projects                                               | Most useful contribution                         |
| ----------------------------- | ------------------------------------------------------ | ------------------------------------------------ |
| Direct CLI delegation         | claude-delegate-skill, cli-agent-skills, skill-codex   | Cross-provider worker invocation                 |
| Agent execution environments  | Herdr, OpenHands, Daytona                              | Process management, runtime isolation            |
| Parallel coding orchestration | Conductor Coding Harness, conduct, Microsoft Conductor | Worktrees, fan-out, structured workflows         |
| General agent frameworks      | LangGraph, CrewAI, Microsoft Agent Framework           | State machines, routing, event-driven execution  |
| Agent interoperability        | Agent Skills, MCP, A2A                                 | Capability discovery and communication contracts |
| Evaluation and benchmarking   | OpenHands Benchmarks, SWE-bench, mini-SWE-agent        | Reproducible task execution and evidence         |

The most significant finding is that **agent orchestration and agent evaluation should be treated as separate architectural concerns**.

A system that can launch ten agents and collect ten answers has not necessarily evaluated their quality.

Likewise, a system that selects the agent with the highest historical success rate risks creating a self-reinforcing selection bias. Historical evidence should inform selection without becoming a permanent ranking of agents.

### **1.2 Most valuable findings for DeleGATE**

**Finding A — Cross-provider CLI delegation is already practical.**

The supplied delegation projects demonstrate that different coding-agent CLIs can be invoked through bounded task briefs, independent execution, and structured review instructions.

This is a useful starting point for the agent-adapter abstraction. It does not require DeleGATE to embed individual provider SDKs.

**Finding B — Git worktrees are a strong default for parallel implementation.**

The Conductor Coding Harness and conduct demonstrate practical approaches to independent worker branches and subsequent integration.

However, a worktree only isolates Git working directories. It does not isolate processes, credentials, networks, shared databases, or external services.

**Finding C — Durable workflow state matters more than sophisticated agent conversations.**

LangGraph and Conductor illustrate two different ways to represent execution state and recovery.

For DeleGATE, explicit task states, event records, retry boundaries, and recoverable worker lifecycles are likely to provide more operational value than unrestricted agent-to-agent conversation.

**Finding D — A runtime should not be confused with an orchestrator.**

Herdr is particularly relevant because it manages real terminal sessions and agent visibility without requiring the coding agents to be replaced.

It is a potential execution-environment integration, not a complete delegation, evaluation, or adjudication architecture.

**Finding E — Independent review needs a formal evidence contract.**

The reviewed projects provide examples of fresh-context reviews, structured findings, test execution, and benchmark scoring.

DeleGATE should go further by distinguishing:

- Agent assertions.
- Test and build results.
- Independently reproduced findings.
- Reviewer judgments.
- Human decisions.
- Final adjudication outcomes.

**Finding F — Capability information should be separated from agent instructions.**

The Agent Skills format provides a useful mechanism for distributing procedural knowledge. It is not, by itself, a reliable source of measured agent capabilities.

A capability registry should contain measured and versioned facts; skills should describe how to use those capabilities.

### **1.3 Overall architectural position**

The strongest direction suggested by the research is a modular, provider-neutral architecture with:

1. A deterministic orchestration core.
2. Pluggable agent adapters.
3. Pluggable runtime adapters.
4. Explicit task, worker, and result contracts.
5. Independent policy enforcement.
6. Isolated execution workspaces.
7. Evidence-backed review and adjudication.
8. Versioned capability records.
9. Human approval and override mechanisms.
10. A reproducible evaluation process.

This is a synthesis of observed ecosystem patterns, not a recommendation to adopt any one framework.

## **2. Research Methodology**

### **2.1 Sources examined**

The investigation used several categories of primary sources:

- Official GitHub repositories and READMEs.
- Project documentation and architecture guides.
- Protocol specifications.
- CLI documentation.
- Runtime and sandbox documentation.
- Benchmark and evaluation repositories.
- Project maintenance and archival notices.

The initial investigation included all four mandatory starting references:

1. [claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill?utm_source=chatgpt.com)
2. [cli-agent-skills](https://github.com/billythekidz/cli-agent-skills?utm_source=chatgpt.com)
3. [skill-codex](https://github.com/skills-directory/skill-codex?utm_source=chatgpt.com)
4. [adversarial-peers](https://github.com/wywwzjj/adversarial-peers?utm_source=chatgpt.com)

Additional investigation covered Herdr, OpenHands, Conductor, conduct, LangGraph, CrewAI, AutoGen, Agent Skills, MCP, A2A, and software-engineering agent evaluation.

### **2.2 Evidence classification**

The report uses four evidence classifications:

| Classification          | Meaning                                                                                              |
| ----------------------- | ---------------------------------------------------------------------------------------------------- |
| Verified implementation | Supported by accessible repository structure, implementation documentation, or source-level evidence |
| Documented capability   | Described by official project documentation                                                          |
| Architectural inference | A conclusion drawn from the documented design, not an explicit project claim                         |
| Unverified              | Evidence insufficient to establish the claim                                                         |

A feature appearing in a README is not automatically considered production-ready.

Similarly, project popularity, stars, and promotional performance claims are not treated as proof of architectural quality.

### **2.3 Inspection limitations**

This is a remote-source investigation, not a local repository audit.

No candidate project was installed or executed. No changes were made to DeleGATE.

Some GitHub repositories expose only partial source content through the accessible research interface. In particular, the investigation of `adversarial-peers` could not establish enough implementation detail to make strong claims about its internal architecture.

The current state of a project can also change after the research date. Maintenance status should be rechecked against repository commits, releases, issue activity, and security advisories before any implementation decision.

### **2.4 Maintenance-status discipline**

The following distinctions are important:

- **Maintained:** current official development and documentation indicate ongoing support.
- **Experimental:** features are explicitly marked experimental or have limited operational guarantees.
- **Archived:** the repository or maintainers explicitly state that active maintenance has ended.
- **Reference implementation:** useful for understanding patterns, but not necessarily suitable for production.
- **Commercial service:** capabilities may depend on a vendor-managed control plane, pricing, or service availability.

## **3. Existing Project Landscape**

### **3.1 Landscape overview**

**Direct delegation and skill projects**

- [claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill?utm_source=chatgpt.com)
- [cli-agent-skills](https://github.com/billythekidz/cli-agent-skills?utm_source=chatgpt.com)
- [skill-codex](https://github.com/skills-directory/skill-codex?utm_source=chatgpt.com)
- [Agent Skills](https://github.com/agentskills/agentskills?utm_source=chatgpt.com)

**Execution and runtime projects**

- [Herdr](https://github.com/herdrdev/herdr?utm_source=chatgpt.com)
- [OpenHands](https://github.com/OpenHands/OpenHands?utm_source=chatgpt.com)
- [Daytona](https://www.daytona.com/docs?utm_source=chatgpt.com)

**Orchestration and workflow projects**

- [Conductor Coding Harness](https://github.com/conductor-oss/conductor-agents?utm_source=chatgpt.com)
- [conduct](https://github.com/ldlac/conduct?utm_source=chatgpt.com)
- [Microsoft Conductor](https://github.com/microsoft/conductor?utm_source=chatgpt.com)
- [LangGraph](https://github.com/langchain-ai/langgraph?utm_source=chatgpt.com)
- [CrewAI](https://github.com/crewAIInc/crewAI?utm_source=chatgpt.com)
- [Microsoft Agent Framework](https://github.com/microsoft/agent-framework?utm_source=chatgpt.com)

**Interoperability and protocols**

- [Model Context Protocol](https://github.com/modelcontextprotocol/modelcontextprotocol?utm_source=chatgpt.com)
- [Agent2Agent Protocol](https://github.com/a2aproject/A2A?utm_source=chatgpt.com)

**Evaluation and benchmarks**

- [OpenHands Benchmarks](https://github.com/OpenHands/benchmarks?utm_source=chatgpt.com)
- [SWE-agent](https://github.com/SWE-agent/SWE-agent?utm_source=chatgpt.com)
- [mini-SWE-agent](https://github.com/SWE-agent/mini-swe-agent?utm_source=chatgpt.com)
- [SWE-bench](https://github.com/SWE-bench/SWE-bench?utm_source=chatgpt.com)

### **3.2 Important ecosystem distinction**

These projects operate at different levels.

For example:

- A skill tells an agent how to perform a delegation procedure.
- A CLI adapter launches a specific executable.
- A terminal manager preserves interactive process sessions.
- A workflow engine controls execution order and recovery.
- An agent framework provides abstractions for reasoning agents and tools.
- A protocol standardizes communication between systems.
- A benchmark measures performance on defined tasks.

Treating these as interchangeable would create unnecessary dependencies and unclear responsibilities.

## **4. Detailed Analysis of the Most Relevant Projects**

### **4.1 claude-delegate-skill**

**Repository:** [https://github.com/taherfarg/claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill?utm_source=chatgpt.com)\
**License:** MIT\
**Classification:** Individual delegation skill\
**Maintenance evidence:** Small repository, two commits visible during inspection. Long-term maintenance is not established.

**Problem solved**

Allows Claude Code to delegate coding and research tasks to other provider CLIs without requiring API-based integrations.

**Architecture and workflow**

The documented workflow is:

1. Claude plans the work.
2. Claude prepares bounded task briefs.
3. Codex implements in independent Git worktrees.
4. Claude checks the resulting changes and runs tests.
5. Codex and Gemini independently review the changes.
6. Findings are classified by severity and tied to file locations.
7. The orchestrator decides whether to fix or contest each finding.
8. Reviews repeat, with a documented maximum of three rounds.

The project uses Codex CLI and Antigravity CLI as workers. It deliberately separates implementation from subsequent review.

Its safety instructions include workspace-write execution for Codex, read-only research mode for Antigravity, avoiding sandbox-bypass flags, limiting briefs and diffs, and treating worker output as untrusted.

Source: [README and SKILL.md](https://github.com/taherfarg/claude-delegate-skill?utm_source=chatgpt.com).

**Reusable ideas**

- Fresh-context reviewers.
- Bounded task briefs.
- Separate implementation and review stages.
- Explicit finding severity.
- File-and-line evidence.
- Fix-or-contest adjudication.
- A finite review loop.
- Worktree isolation for concurrent workers.

**Limitations**

The workflow is controlled primarily by natural-language instructions in a skill. It does not establish a provider-neutral orchestration protocol, durable workflow database, independently validated capability registry, or comprehensive execution audit system.

The final adjudication is still dependent on the orchestrating agent.

The three-review-round limit is a workflow policy, not evidence that three rounds are sufficient for every task.

**Changes needed for DeleGATE**

The delegation instructions would need to become explicit task contracts, with machine-readable status, worker identity, workspace identity, permissions, timeouts, results, and evidence references.

The review loop should also distinguish a reviewer's finding from the independently established truth of that finding.

**Direct code reuse assessment:** Low-to-moderate potential. The workflow concepts are useful. Any reuse of scripts or skill content requires a separate source and license inspection.

### **4.2 cli-agent-skills**

**Repository:** [https://github.com/billythekidz/cli-agent-skills](https://github.com/billythekidz/cli-agent-skills?utm_source=chatgpt.com)\
**License:** Not conclusively established from the inspected repository landing-page evidence.\
**Classification:** Portable CLI delegation skills.

**Problem solved**

Provides reusable skills that allow different agent hosts to invoke local coding-agent CLIs directly.

**Architecture**

The repository documents four skills:

- `claude-cli`
- `codex-cli`
- `antigravity-cli`
- `orchestrator-cli`

The orchestrator skill uses GitHub Issues or local Markdown records to coordinate task assignment and handoff.

It explicitly avoids requiring a CAO server or CAO MCP handoff tools.

The repository contains a `skills/` directory and a `tests/` directory, which is an important distinction from simple prompt-only examples.

Installation uses the Agent Skills CLI:

```
npx skills add billythekidz/cli-agent-skills \
  --skill claude-cli \
  --skill codex-cli \
  --skill antigravity-cli \
  --skill orchestrator-cli
```

Source: [https://github.com/billythekidz/cli-agent-skills](https://github.com/billythekidz/cli-agent-skills?utm_source=chatgpt.com)

**Reusable ideas**

- Direct invocation instead of mandatory middleware.
- Separate skills for different worker executables.
- Shared orchestration procedures.
- Offline task records.
- Portable skill distribution.
- Tests for skill behavior.

**Limitations**

Skills still inherit the limitations of their host agents and shell environments.

A skill is not a process supervisor. It does not automatically provide reliable termination, crash recovery, concurrency accounting, execution isolation, or transactional result integration.

Using GitHub Issues as coordination records also introduces an external service dependency.

**Changes needed for DeleGATE**

The direct CLI invocation approach is useful as an adapter implementation strategy. The orchestration semantics should be owned by DeleGATE rather than duplicated inside individual skills.

**Direct code reuse assessment:** Worth examining the skill structure and tests, but not necessary to adopt the repository itself.

### **4.3 skill-codex**

**Repository:** [https://github.com/skills-directory/skill-codex](https://github.com/skills-directory/skill-codex?utm_source=chatgpt.com)\
**License:** Repository advertises an open-source license; verify the exact license file and any bundled third-party material before reuse.\
**Classification:** Provider-specific integration skill.

**Problem solved**

Enables Claude Code to invoke Codex CLI for code analysis, refactoring, and editing.

The repository includes:

- A plugin manifest.
- A skill implementation.
- A plugin marketplace configuration.
- Documentation for invocation and session resumption.

Source: [https://github.com/skills-directory/skill-codex](https://github.com/skills-directory/skill-codex?utm_source=chatgpt.com)

**Reusable ideas**

- Provider-specific CLI wrappers.
- Session continuation.
- Agent-host plugin packaging.
- Separation between the host's instructions and the worker's execution interface.

**Limitations**

The abstraction is intentionally Codex-specific.

It does not independently solve multi-agent scheduling, capability comparison, conflict adjudication, or workspace lifecycle management.

**Changes needed for DeleGATE**

A Codex adapter could implement equivalent operations behind a common interface, but the interface must not assume that all agents support the same session semantics.

**Direct code reuse assessment:** Potentially useful for studying provider-specific invocation and resume handling. Low value as a foundation for the overall architecture.

### **4.4 adversarial-peers**

**Repository:** [https://github.com/wywwzjj/adversarial-peers](https://github.com/wywwzjj/adversarial-peers?utm_source=chatgpt.com)\
**License:** Apache-2.0\
**Classification:** Multi-provider peer-agent plugin collection\
**Repository evidence:** 30 commits and a visible test directory at inspection.

Strong review-workflow reference

**Problem solved**

Provides peer coding agents for adversarial review, design discussion, debugging, and delegated implementation.

The repository contains three agent-specific plugins:

| Plugin       | Agent       | Invocation    |
| ------------ | ----------- | ------------- |
| `codex-peer` | Codex       | `codex exec`  |
| `cc-peer`    | Claude Code | `claude -p`   |
| `agy-peer`   | Antigravity | `agy --print` |

Source: [README](https://github.com/wywwzjj/adversarial-peers?utm_source=chatgpt.com).

**Architecture**

Rather than creating one unified agent implementation, the project packages similar responsibilities for different agent CLIs.

The user chooses the agent and workflow according to task requirements.

Documented workflows include:

- Adversarial review.
- Standard code review.
- Design analysis.
- Debugging investigations.
- Delegated implementation.

It also documents explicit user overrides and model selection behavior for some agent workflows.

**Reusable ideas**

1. Multiple independent reviewer implementations.
2. Provider-specific execution wrappers.
3. User-controlled agent selection.
4. Adversarial review rather than agreement-seeking collaboration.
5. Common responsibilities across different agent implementations.
6. Separate workflows for review, design, debugging, and implementation.

The important idea is that an agent can challenge another agent's reasoning without requiring a centralized multi-agent conversation.

**Limitations**

The repository is a plugin collection rather than a durable workflow platform.

Its common responsibilities do not establish that the agents produce semantically equivalent outputs or that one agent's findings are independently correct.

A reviewer may also share the same underlying model family, training biases, or assumptions as the implementation agent.

**Changes needed for DeleGATE**

A common peer-review contract should be independent of the plugin's internal instructions.

Findings should include:

- Finding ID.
- Target artifact and revision.
- Severity.
- Claim.
- Evidence.
- Reproduction procedure.
- Confidence.
- Whether the reviewer independently reproduced the issue.

Adjudication should not rely exclusively on a majority vote among agents.

**Direct code reuse assessment:** Moderate value for investigating plugin organization and cross-provider peer workflows. Apache-2.0 makes further code inspection legally more straightforward, but security and compatibility review remain necessary.

### **4.5 Herdr**

**Repository:** [https://github.com/herdrdev/herdr](https://github.com/herdrdev/herdr?utm_source=chatgpt.com)\
**License:** Apache-2.0\
**Classification:** Local and remote terminal/runtime management tool.

Highly relevant to execution architecture

**Problem solved**

Manages multiple coding-agent sessions in real terminal environments.

Herdr does not attempt to replace the coding agents. It owns their terminal sessions and provides session management, agent state visibility, and automation interfaces.

**Architecture**

The repository describes a Rust-based terminal application with a background server.

Its responsibilities include:

- Workspace and tab management.
- Terminal pane lifecycle.
- Agent process visibility.
- Working, blocked, and idle state reporting.
- Session persistence and layout restoration.
- Remote machine connections.
- Agent integrations.
- Plugin extensions.

Source: [https://github.com/herdrdev/herdr](https://github.com/herdrdev/herdr?utm_source=chatgpt.com)

**Important technical detail: Socket API**

Herdr exposes a local socket API using newline-delimited JSON.

The protocol supports request-response operations and event subscriptions.

The documented CLI and socket interfaces allow:

- Creating workspaces.
- Creating and splitting panes.
- Running commands.
- Reading pane output.
- Prompting agents.
- Waiting for agent state changes.
- Inspecting process information.
- Creating and removing worktrees.
- Subscribing to session events.

Source: [https://github.com/herdrdev/herdr/blob/master/docs/next/website/src/content/docs/socket-api.mdx](https://github.com/herdrdev/herdr/blob/master/docs/next/website/src/content/docs/socket-api.mdx?utm_source=chatgpt.com)

This is a valuable example of separating a human-oriented terminal interface from a machine-oriented control interface.

**Session recovery qualification**

Herdr distinguishes between restoring session layout and surviving process execution.

After a machine or server restart, the layout can be restored and supported sessions may be resumed, but original operating-system processes do not survive a machine restart.

This distinction is important when evaluating process durability.

**Reusable ideas**

- Terminal sessions as managed resources.
- Structured local control API.
- Agent-state reporting.
- Event subscriptions.
- CLI wrappers for simple automation.
- A machine-readable schema.
- Remote execution locations.
- Runtime independence from the coding-agent implementation.

**Limitations**

Herdr's agent-state indicators should not be confused with authoritative task completion.

A pane reported as idle does not prove that the assigned task succeeded.

Likewise, a process being alive does not establish progress.

The tool does not independently validate implementation quality or adjudicate competing patches.

**Changes needed for DeleGATE**

Herdr could be evaluated as an optional runtime adapter.

DeleGATE would still need to own task state, deadlines, result contracts, capability records, and review outcomes.

**Direct code reuse assessment:** Low for embedding its complete runtime; potentially high for studying its control API and state model. An external integration may be preferable to a source-code dependency.

### **4.6 Conductor Coding Harness**

**Repository:** [https://github.com/conductor-oss/conductor-agents](https://github.com/conductor-oss/conductor-agents?utm_source=chatgpt.com)\
**Documentation:** [https://conductor-oss.github.io/conductor-agents/coding-harness/](https://conductor-oss.github.io/conductor-agents/coding-harness/?utm_source=chatgpt.com)\
**Classification:** Durable coding-agent workflow implementation.

One of the strongest architecture references

**Problem solved**

Runs multi-stage software engineering workflows involving planning, parallel implementation, review, revision, and publication.

**Architecture**

The coding harness builds on a durable workflow engine.

Its documented workflow includes:

- Issue-to-pull-request processing.
- Design-document generation.
- Parallel coding.
- Review.
- Revision.
- Git operations.
- Human approval gates.

Supported coding backends include Claude, Codex, and Gemini.

Source: [https://github.com/conductor-oss/conductor-agents/blob/main/coding-harness/README.md](https://github.com/conductor-oss/conductor-agents/blob/main/coding-harness/README.md?utm_source=chatgpt.com)

**Parallel execution**

The `code_parallel` workflow is especially interesting.

It uses a planning stage to produce independently executable subtasks, then validates the decomposition before starting workers.

The documentation describes:

1. Generating structured specifications and tasks.
2. Parsing task definitions.
3. Validating unique task IDs.
4. Validating exclusive file ownership.
5. Creating a worktree per independent subtask.
6. Executing coding agents in parallel.
7. Committing worker changes.
8. Merging and aggregating results.

This addresses a common weakness in naïve multi-agent coding: parallelizing a task before establishing whether its subtasks are actually independent.

An important limitation is also documented: plan validation does not itself discover or run tests. Testing must be included through separate workflow tasks.

**Reusable ideas**

- Plan validation before fan-out.
- Explicit file ownership.
- Dynamic parallel execution.
- Worktree-per-worker.
- Durable retries.
- Human gates.
- Aggregated execution metadata.
- Separating plan validation from implementation validation.

**Limitations**

The workflow requires a substantial supporting environment, including the Conductor CLI, Java, Python, Node.js, and provider-specific authentication.

Its workflow engine is an additional architectural dependency.

The system's sophisticated workflow may be unnecessary for small local delegation tasks.

**Changes needed for DeleGATE**

The most reusable contribution is the workflow decomposition and ownership validation, not necessarily the complete execution framework.

A lightweight task dependency graph and deterministic workspace allocator could provide the same architectural benefits.

**Direct code reuse assessment:** Strong reference for implementation patterns. Full adoption should be evaluated separately against runtime complexity and DeleGATE's intended deployment model.

### **4.7 conduct**

**Repository:** [https://github.com/ldlac/conduct](https://github.com/ldlac/conduct?utm_source=chatgpt.com)\
**Classification:** Local terminal-based multi-agent orchestrator.

**Problem solved**

Runs multiple coding agents against the same starting repository while preserving independent working directories.

**Architecture**

The project documents the following approach:

1. Create a Git worktree.
2. Create a dedicated branch.
3. Spawn a coding-agent process in that worktree.
4. Stream its output.
5. Display the diff.
6. Allow the user to select and merge a result.

Its worktrees are created outside the main checkout, under a user-level worktree directory.

Source: [https://github.com/ldlac/conduct](https://github.com/ldlac/conduct?utm_source=chatgpt.com)

**Reusable ideas**

- One worker, one worktree.
- Separate branches for competing implementations.
- Diff-first result inspection.
- Explicit merge selection.
- Human control over integration.

**Limitations**

The model is primarily oriented toward competing independent implementations.

It does not provide a complete evidence-based adjudication process or an extensive capability-management system.

A user selecting a diff does not necessarily mean the selected result has passed an independent technical review.

**Direct code reuse assessment:** Useful reference for a lightweight local orchestration experience. Not a complete architecture.

### **4.8 Microsoft Conductor**

**Repository:** [https://github.com/microsoft/conductor](https://github.com/microsoft/conductor?utm_source=chatgpt.com)\
**License:** MIT\
**Classification:** Declarative multi-agent CLI workflow engine.

**Problem solved**

Makes multi-agent workflows repeatable and version-controlled through YAML definitions.

**Architecture**

The project documents:

- YAML-defined workflows.
- Provider-specific agents.
- Conditional routing.
- Parallel groups.
- Dynamic `for_each` execution.
- Reusable sub-workflows.
- Shell script steps.
- MCP tool steps.
- Structured output.
- Human dialog.
- Explicit terminal success and failure states.

An important design decision is that routing can be deterministic.

The workflow uses templates and expression evaluation rather than requiring an LLM to decide every orchestration transition.

Source: [https://github.com/microsoft/conductor](https://github.com/microsoft/conductor?utm_source=chatgpt.com)

**Reusable ideas**

- Declarative workflow definitions.
- Deterministic routing.
- Structured execution context.
- Explicit terminal states.
- Separation of LLM execution from ordinary script execution.
- Composable sub-workflows.
- MCP calls without an unnecessary LLM round trip.

**Limitations**

The project is a workflow framework with its own abstractions and provider integrations.

It should not be assumed that its agent interface is automatically compatible with every local CLI agent.

**Direct code reuse assessment:** Good reference for declarative orchestration and deterministic control flow. MIT licensing is favorable, subject to normal dependency and security checks.

### **4.9 LangGraph**

**Repository:** [https://github.com/langchain-ai/langgraph](https://github.com/langchain-ai/langgraph?utm_source=chatgpt.com)\
**Documentation:** [https://docs.langchain.com/oss/python/langgraph/overview](https://docs.langchain.com/oss/python/langgraph/overview?utm_source=chatgpt.com)

**Classification:** General-purpose stateful agent orchestration framework.

**Problem solved**

Provides explicit graph-based orchestration for agents, tools, state, and workflow transitions.

**Architecture**

A graph consists of:

- State.
- Nodes.
- Edges.

Nodes execute operations and return state updates. Edges define fixed or conditional routing.

The graph supports dynamic fan-out, interrupts, checkpointing, and state recovery.

Its persistence model distinguishes short-term thread checkpoints from longer-lived stores.

Sources:

- [https://langchain-ai.github.io/langgraph/concepts/persistence/](https://langchain-ai.github.io/langgraph/concepts/persistence/?utm_source=chatgpt.com)
- [https://langchain-ai.github.io/langgraph/how-tos/multi-agent-network/](https://langchain-ai.github.io/langgraph/how-tos/multi-agent-network/?utm_source=chatgpt.com)

**Reusable ideas**

- Explicit workflow state.
- Checkpointed execution.
- Human interruption and resumption.
- Dynamic worker dispatch.
- Conditional routing.
- Idempotency at retry boundaries.

An especially important operational detail: resuming an interrupted node may execute the node again from its beginning. Side effects before an interruption must therefore be designed to tolerate re-execution.

**Limitations**

A general graph framework does not automatically provide secure execution of arbitrary local coding-agent CLIs.

DeleGATE would still need process adapters, workspace isolation, permission management, and evidence contracts.

**Direct code reuse assessment:** High value as an architectural reference. Adopting the framework should depend on whether DeleGATE actually needs its graph and persistence abstractions.

### **4.10 CrewAI**

**Repository:** [https://github.com/crewAIInc/crewAI](https://github.com/crewAIInc/crewAI?utm_source=chatgpt.com)\
**Classification:** Open-source multi-agent framework with commercial control-plane offerings.

**Problem solved**

Coordinates specialized agents through collaborative teams and event-driven workflows.

**Architecture**

Two major abstractions are particularly relevant:

- **Crews:** role-oriented agent collaboration.
- **Flows:** deterministic workflow orchestration with state, routing, and event-driven execution.

The project supports structured outputs, tools, memory, checkpointing, human input, and MCP/A2A integrations.

Source: [https://github.com/crewAIInc/crewAI](https://github.com/crewAIInc/crewAI?utm_source=chatgpt.com)

**Reusable ideas**

- Separate autonomous collaboration from deterministic orchestration.
- Role descriptions.
- Task dependencies.
- Structured outputs.
- Event-driven execution.
- Human input as a workflow operation.

**Limitations**

Role-oriented agent descriptions can become overly prescriptive.

A role such as "senior security engineer" does not prove that the underlying agent has security-review competence.

The distinction between assigned role and measured capability is particularly important for DeleGATE.

Commercial control-plane capabilities should also be distinguished from functionality available in the open-source framework.

**Direct code reuse assessment:** Useful architectural reference. Avoid importing role semantics as a substitute for measured capabilities.

### **4.11 OpenHands**

**Repository:** [https://github.com/OpenHands/OpenHands](https://github.com/OpenHands/OpenHands?utm_source=chatgpt.com)\
**Runtime documentation:** [https://github.com/OpenHands/docs/blob/main/openhands/usage/architecture/runtime.mdx](https://github.com/OpenHands/docs/blob/main/openhands/usage/architecture/runtime.mdx?utm_source=chatgpt.com)\
**Classification:** Software-agent platform with pluggable execution environments.

**Problem solved**

Provides a framework for autonomous software engineering agents, with execution environments separated from agent reasoning.

**Architecture**

The documented runtime uses a client-server architecture.

The backend provisions an execution environment containing tools such as:

- Bash.
- Browser.
- Jupyter.
- Action execution facilities.

The agent communicates with the execution environment through structured actions and observations.

Source: [https://github.com/OpenHands/docs/blob/main/openhands/usage/architecture/runtime.mdx](https://github.com/OpenHands/docs/blob/main/openhands/usage/architecture/runtime.mdx?utm_source=chatgpt.com)

The OpenHands project also demonstrates multiple execution environments and warns against running an agent server directly on a machine without appropriate sandboxing.

Source: [https://github.com/OpenHands/OpenHands](https://github.com/OpenHands/OpenHands?utm_source=chatgpt.com)

**Reusable ideas**

- Agent/runtime separation.
- Action-observation contracts.
- Container-based execution.
- Custom runtime environments.
- Reproducible execution images.
- Remote execution.

**Limitations**

OpenHands is a comparatively complete software-agent platform. It is not simply a neutral process launcher for arbitrary third-party CLIs.

Its SDK and execution abstractions may impose unnecessary complexity if DeleGATE only needs to coordinate existing coding agents.

**Direct code reuse assessment:** Strong reference for runtime boundaries and execution contracts; limited rationale for wholesale adoption.

### **4.12 Microsoft AutoGen and Agent Framework**

**AutoGen repository:** [https://github.com/microsoft/autogen](https://github.com/microsoft/autogen?utm_source=chatgpt.com)\
**Successor:** [https://github.com/microsoft/agent-framework](https://github.com/microsoft/agent-framework?utm_source=chatgpt.com)

AutoGen archived

AutoGen is important historically because it established a layered approach to multi-agent communication.

Its architecture distinguished:

- Core messaging and runtime.
- Higher-level conversational agents.
- Extensions for model clients and tools.

It also included multi-agent group conversations and human participation.

However, the repository explicitly states that AutoGen is archived and no longer maintained by Microsoft. New projects are directed toward Microsoft Agent Framework.

Source: [https://github.com/microsoft/autogen](https://github.com/microsoft/autogen?utm_source=chatgpt.com)

**Reusable ideas**

- Layered architecture.
- Event-driven message passing.
- Separation of core runtime and higher-level agent abstractions.
- Human participation.
- Extension-based model integrations.

**Critical lesson**

An established framework can become a maintenance liability even when its conceptual architecture remains useful.

DeleGATE should avoid tightly coupling its internal task model to an individual framework's API.

Microsoft Agent Framework should be evaluated separately rather than treating AutoGen and its successor as interchangeable implementations.

### **4.13 mini-SWE-agent and SWE-agent**

**Repositories:**

- [https://github.com/SWE-agent/mini-swe-agent](https://github.com/SWE-agent/mini-swe-agent?utm_source=chatgpt.com)
- [https://github.com/SWE-agent/SWE-agent](https://github.com/SWE-agent/SWE-agent?utm_source=chatgpt.com)

**Classification:** Research-oriented software-engineering agent implementations.

The original SWE-agent demonstrates autonomous issue resolution through a defined agent-environment interface.

The newer mini-SWE-agent deliberately simplifies the implementation and is presented as a minimal software-engineering agent.

The SWE-agent repository explicitly directs new users toward mini-SWE-agent, noting that the newer project supersedes the older implementation.

Source: [https://github.com/SWE-agent/SWE-agent](https://github.com/SWE-agent/SWE-agent?utm_source=chatgpt.com)

**Reusable ideas**

- Minimal agent interfaces.
- Explicit environment interactions.
- Repeatable software issue tasks.
- Benchmark-driven evaluation.
- Reduced abstraction complexity.

**Limitations**

These projects primarily demonstrate agent execution and evaluation, not multi-provider delegation and adjudication.

**Direct code reuse assessment:** Better as evaluation and agent-interface references than as orchestration foundations.

### **4.14 Daytona**

**Documentation:** [https://www.daytona.com/docs](https://www.daytona.com/docs?utm_source=chatgpt.com)\
**Classification:** Commercial execution infrastructure.

Daytona provides isolated environments for running AI-generated code.

Its documented interfaces include:

- CLI.
- API.
- Python SDK.
- TypeScript SDK.
- Sandbox lifecycle operations.

The current documentation distinguishes container environments and VM-based isolation options.

Source: [https://www.daytona.io/docs/en/sandboxes/](https://www.daytona.io/docs/en/sandboxes/?utm_source=chatgpt.com)

**Reusable ideas**

- Runtime as a separately provisioned resource.
- Programmatic lifecycle control.
- Dedicated filesystem and compute.
- Remote execution.
- Reproducible environment images.
- Explicit resource allocation.

**Limitations**

Commercial sandbox infrastructure introduces vendor availability, pricing, network dependency, and account-security considerations.

The word *sandbox* must not be interpreted as a complete security guarantee without examining configuration, isolation level, network policy, secret access, and host integration.

**Direct code reuse assessment:** Study the runtime contract and isolation model. A commercial service should remain an optional backend, not an architectural prerequisite.

## **5. Delegation and Worker Communication Patterns**

### **5.1 Pattern A — Orchestrator-to-CLI delegation**

The simplest observed approach is:

```
Orchestrator
    |
    +----> Agent CLI A
    |
    +----> Agent CLI B
    |
    +----> Agent CLI C
```

The orchestrator launches a command, supplies a task brief, collects the result, and decides what happens next.

This pattern appears in the supplied delegation skills and adversarial-peers.

Advantages:

- Simple implementation.
- Minimal integration requirements.
- Works with existing authenticated CLI installations.
- Provider-neutral at the orchestration level.
- Easy to inspect and debug.

Disadvantages:

- Different CLIs have different invocation semantics.
- Output formats may differ.
- Session recovery is provider-specific.
- Interactive approval can block automation.
- Process termination and timeout behavior require explicit handling.

**Assessment:** Strong baseline for an extensible local system.

### **5.2 Pattern B — Agent-to-agent communication**

In this approach, agents can directly message other agents.

Herdr supports this through its control interface, while agent frameworks such as AutoGen support conversational message passing.

```
             Orchestrator
                  |
          +-------+-------+
          |               |
       Agent A <------> Agent B
          |               |
          +-------+-------+
                  |
                Agent C
```

Advantages:

- Direct collaboration.
- Peer-to-peer questioning.
- Potentially useful for iterative design discussions.

Disadvantages:

- Harder to reproduce.
- Difficult to control conversation length.
- More complicated trust boundaries.
- Unclear responsibility for final decisions.
- Increased token and coordination overhead.

**Assessment:** Useful as an optional collaboration mechanism, but not a requirement for the core execution architecture.

### **5.3 Pattern C — Structured workflow delegation**

The workflow engine controls each transition.

```
Task
  |
  v
Plan
  |
  v
Validate decomposition
  |
  v
Fan out workers
  |
  v
Collect results
  |
  v
Independent review
  |
  v
Adjudication
  |
  v
Integration
```

Conductor, Microsoft Conductor, and LangGraph provide useful examples.

Advantages:

- Explicit execution state.
- Better recovery.
- Observable transitions.
- Controlled concurrency.
- Repeatable workflows.

Disadvantages:

- More initial engineering.
- Workflow versioning complexity.
- Additional persistence requirements.
- Risk of excessive abstraction.

**Assessment:** The strongest foundation for deterministic orchestration.

### **5.4 Recommended communication hierarchy**

The research suggests three separate communication channels:

| Channel                  | Purpose                                    |
| ------------------------ | ------------------------------------------ |
| Orchestrator-to-worker   | Task assignment and lifecycle control      |
| Worker-to-worker         | Optional collaboration and peer discussion |
| Worker-to-evidence-store | Result artifacts and supporting evidence   |

The third channel is particularly important.

Agent conversations should not become the only record of why a decision was made.

## **6. Review, Adjudication, and Result Integration Patterns**

### **6.1 Independent implementation**

Multiple workers receive equivalent task specifications and implement independently.

```
              Same task specification
                       |
             +---------+---------+
             |         |         |
          Worker A  Worker B  Worker C
             |         |         |
           Patch A   Patch B   Patch C
```

This is useful for:

- Comparing alternative implementations.
- Measuring model and agent reliability.
- Exploring architectural alternatives.
- Detecting implementation-specific failures.

However, equivalent prompts do not guarantee equivalent working conditions.

Fair comparisons must control:

- Base commit.
- Dependency versions.
- Environment.
- Tool permissions.
- Test access.
- Context supplied.
- Time budget.
- Model configuration.
- Task difficulty.

### **6.2 Independent review**

The reviewer should receive the artifact and its relevant specification, not merely the implementer's self-assessment.

A useful review record includes:

```
review:
  target_revision: "<commit-or-artifact-id>"
  reviewer_id: "<agent-instance-id>"
  findings:
    - id: "F-001"
      severity: "major"
      claim: "Potential race condition"
      location: "src/queue.py:84"
      evidence: "..."
      reproduction: "..."
      confidence: 0.87
      status: "unresolved"
```

This is a proposed contract, not an existing project's exact schema.

### **6.3 Adversarial review**

The adversarial-peers approach suggests asking reviewers to challenge specific assumptions rather than simply assess general code quality.

For example:

- Identify concurrency races.
- Challenge failure recovery.
- Find missing rollback behavior.
- Identify security boundary violations.
- Search for incorrect assumptions in an API contract.

This can produce better findings than asking every reviewer to perform an identical generic review.

However, adversarial prompting should not become artificial disagreement. A reviewer should be allowed to conclude that no material issue exists.

### **6.4 Result adjudication**

Three approaches are worth distinguishing.

**Majority voting**

Multiple agents vote on which result is best.

Advantage: simple.

Problem: correlated agents can reproduce the same mistake. A majority is not equivalent to independent verification.

**Reviewer-led adjudication**

A separate agent reviews competing implementations and their evidence.

Advantage: considers technical detail.

Problem: reviewer bias and model limitations remain.

**Evidence-led adjudication**

The decision is based on test results, reproducible findings, artifact quality, and policy requirements, with an agent or human interpreting unresolved issues.

This is the strongest conceptual model.

It separates evidence collection from decision-making.

### **6.5 Recommended result lifecycle**

```
CREATED
   |
ASSIGNED
   |
RUNNING
   |
RESULT_SUBMITTED
   |
VALIDATION
   |
REVIEW
   |
ADJUDICATION
   |
INTEGRATION_READY
   |
INTEGRATED
```

Failure, cancellation, timeout, and human-intervention states should be explicit alternatives rather than inferred from missing worker output.

### **6.6 Patch integration**

The safest integration pattern is:

1. Preserve each worker's original branch.
2. Capture its final commit or patch.
3. Validate the patch against the expected base.
4. Run automated tests.
5. Review overlapping file changes.
6. Merge selected results into a staging branch.
7. Re-run relevant tests after integration.
8. Require approval before changing the protected target branch.

A worker should never have unrestricted authority to publish its own result directly to the primary branch.

## **7. Runtime and Workspace Management Patterns**

### **7.1 Runtime responsibilities**

A runtime should own execution mechanics, not task interpretation.

Its responsibilities include:

- Process creation.
- Process termination.
- Standard input/output.
- Session management.
- Working-directory assignment.
- Environment-variable handling.
- Resource limits.
- Execution timeouts.
- Exit-code reporting.
- Log collection.
- Execution isolation.
- Runtime health.

The orchestrator should own:

- Task assignment.
- Worker selection.
- Scheduling.
- Dependencies.
- Retry decisions.
- Result acceptance.
- Adjudication.
- Workflow completion.

### **7.2 Workspace isolation strategies**

| Strategy               | Advantages                        | Disadvantages                                      | Suitable use                      |
| ---------------------- | --------------------------------- | -------------------------------------------------- | --------------------------------- |
| Shared checkout        | Minimal setup                     | High collision risk                                | Read-only research                |
| Separate Git worktrees | Cheap, branch-based isolation     | Shared repository internals and external resources | Local parallel coding             |
| Full clones            | Stronger Git-directory separation | Storage and setup overhead                         | Independent experiments           |
| Containers             | Environment and process isolation | Requires container management                      | Untrusted execution               |
| VM/microVM             | Stronger execution isolation      | Higher resource overhead                           | High-risk tasks                   |
| Patch-only output      | No shared editing                 | Requires patch application and conflict handling   | Review and controlled integration |

### **7.3 Worktree-specific risks**

Git worktrees are not security sandboxes.

They do not automatically isolate:

- Network connections.
- Environment variables.
- Credentials.
- Host processes.
- Shared external services.
- Docker daemon access.
- Global package installations.
- System-level configuration.

A worker with shell access can still affect resources outside its worktree.

Therefore:

**Repository isolation and execution isolation must be independent controls.**

### **7.4 File ownership**

The Conductor Coding Harness provides a particularly useful idea: validate that parallel subtasks have unique IDs and exclusive file ownership before fan-out.

This should be treated as a planning invariant.

However, exclusive file ownership does not eliminate all conflicts. Workers may modify:

- Shared interfaces.
- Dependency manifests.
- Configuration files.
- Generated code.
- Database schemas.
- Public API contracts.

A dependency-aware plan should distinguish file ownership from semantic compatibility.

### **7.5 Runtime abstraction**

A possible conceptual interface:

```
RuntimeAdapter
  create_execution()
  start_process()
  send_input()
  read_output()
  inspect_process()
  subscribe_events()
  terminate_process()
  collect_artifacts()
  destroy_execution()
```

Candidate implementations could include:

- Local subprocess runtime.
- Herdr runtime integration.
- Container runtime.
- Remote sandbox runtime.

The exact interface should be validated against actual agent behavior before implementation.

## **8. Skills, Protocols, and Onboarding Patterns**

### **8.1 Agent Skills**

**Specification:** [https://agentskills.io/](https://agentskills.io/?utm_source=chatgpt.com)\
**Repository:** [https://github.com/agentskills/agentskills](https://github.com/agentskills/agentskills?utm_source=chatgpt.com)

Agent Skills defines a lightweight, open format for distributing reusable agent knowledge.

A skill is a directory containing a `SKILL.md` file and optionally:

- Scripts.
- Reference documents.
- Assets.
- Templates.

The specification is valuable because it separates reusable procedural instructions from the agent's general prompt.

**Useful for DeleGATE:**

- Delegation procedures.
- Worker onboarding instructions.
- Review instructions.
- Runtime usage instructions.
- Troubleshooting procedures.

**Not sufficient for:**

- Reliable capability measurement.
- Runtime compatibility verification.
- Security authorization.
- Historical performance measurement.

A skill saying an agent is capable of debugging a database does not establish that capability.

### **8.2 MCP**

**Specification:** [https://github.com/modelcontextprotocol/modelcontextprotocol](https://github.com/modelcontextprotocol/modelcontextprotocol?utm_source=chatgpt.com)

MCP standardizes interactions between AI applications and external tools or resources.

Its architectural relevance lies in tool interoperability rather than direct agent scheduling.

Potential uses include:

- Exposing DeleGATE task information.
- Providing controlled evidence retrieval.
- Making execution status accessible.
- Integrating external diagnostic tools.
- Allowing supported agents to interact with DeleGATE.

MCP should not be treated as a replacement for internal workflow state or a secure execution sandbox.

Security requirements include authentication, authorization, token handling, and resource isolation.

Source: [https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/authorization/security-considerations.mdx](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/authorization/security-considerations.mdx?utm_source=chatgpt.com)

### **8.3 A2A**

**Specification:** [https://github.com/a2aproject/A2A](https://github.com/a2aproject/A2A?utm_source=chatgpt.com)\
**License:** Apache-2.0

A2A provides an open protocol for communication between otherwise opaque agentic applications.

Its task lifecycle distinguishes:

- Stateless messages.
- Stateful tasks.
- Progress updates.
- Input-required states.
- Authentication-required states.
- Completed, failed, rejected, and cancelled states.

It also uses task and context identifiers to relate interactions.

Source: [https://github.com/a2aproject/A2A/blob/main/docs/topics/life-of-a-task.md](https://github.com/a2aproject/A2A/blob/main/docs/topics/life-of-a-task.md?utm_source=chatgpt.com)

**Potential DeleGATE application**

A2A may be useful for connecting remote agents that cannot be invoked through local CLI processes.

However, most local coding-agent CLIs do not automatically become A2A-compatible merely because A2A exists.

An adapter or gateway would still be required.

### **8.4 Capability registry versus skills**

This distinction is fundamental.

| Information                | Appropriate location        |
| -------------------------- | --------------------------- |
| Agent identity             | Registry                    |
| Provider and model         | Registry                    |
| Supported CLI version      | Registry                    |
| Supported execution modes  | Registry                    |
| Verified task capabilities | Capability registry         |
| Diagnostic history         | Evidence store              |
| Performance measurements   | Evaluation records          |
| Invocation instructions    | Agent adapter               |
| Procedural expertise       | Skill                       |
| Security permissions       | Policy system               |
| Human overrides            | Orchestration configuration |

### **8.5 Suggested onboarding procedure**

A repeatable onboarding process could have the following stages:

1. Discover the installed executable.
2. Record version and provider.
3. Verify authentication without exposing credentials.
4. Inspect supported invocation modes.
5. Identify supported output formats.
6. Determine whether sessions can be resumed.
7. Test permission and sandbox behavior.
8. Run read-only diagnostics.
9. Run a bounded implementation test.
10. Run an independent review test.
11. Record failures and limitations.
12. Publish a versioned capability profile.

The resulting profile should distinguish between:

- Declared capability.
- Observed capability.
- Independently validated capability.
- Unknown capability.

This prevents onboarding from becoming an exercise in trusting agent self-description.

## **9. Security and Trust-Boundary Analysis**

### **9.1 Principal trust boundaries**

DeleGATE should distinguish at least six trust zones:

```
Human / Administrator
        |
        v
Orchestration and Policy
        |
        +------ Agent Adapter
        |             |
        |             v
        |         Agent Process
        |             |
        |             v
        |         Runtime
        |             |
        |             v
        |         Workspace
        |
        +------ Evidence Store
        |
        +------ Integration Gate
```

Each boundary requires explicit authorization.

### **9.2 Prompt injection**

Worker output must be treated as untrusted input.

A worker may return content containing instructions that attempt to:

- Override system policy.
- Request secrets.
- Modify permissions.
- Execute unrelated commands.
- Change task ownership.
- Trigger external network activity.

A reviewer must not interpret a worker's output as authoritative instructions.

### **9.3 Permission model**

A useful permissions model separates:

| Permission | Example                      |
| ---------- | ---------------------------- |
| Read       | Inspect source code          |
| Write      | Modify assigned files        |
| Execute    | Run tests                    |
| Network    | Access external endpoints    |
| Secrets    | Read specific credentials    |
| Integrate  | Merge an approved patch      |
| Publish    | Create a remote pull request |

Permissions should be granted per execution, not inherited indiscriminately from the orchestrator.

### **9.4 Secret handling**

Important controls:

- Avoid including secrets in task briefs.
- Avoid passing the entire host environment to workers.
- Use narrowly scoped credentials.
- Redact sensitive output.
- Avoid storing raw authentication data in logs.
- Separate reviewer credentials from implementation credentials.
- Audit network access.

### **9.5 Execution sandboxing**

A practical security hierarchy:

1. Restricted subprocess.
2. Dedicated user account.
3. Container with restricted capabilities.
4. VM or microVM isolation.
5. Remote disposable execution environment.

The required level depends on the worker's trust level and task.

No single isolation mechanism is universally sufficient.

### **9.6 Supply-chain risk**

Skills, plugins, scripts, MCP servers, and runtime integrations all introduce executable or instruction-bearing dependencies.

A skill may contain shell scripts. A plugin may invoke external commands. An MCP server may have access to filesystem or network resources.

Before reuse, inspect:

- License.
- Dependency tree.
- Installation scripts.
- Network destinations.
- Credential access.
- Shell invocation.
- Update mechanism.
- Release provenance.
- Vulnerability history.

Avoid automatically installing skills from unreviewed repositories.

### **9.7 Evidence integrity**

Execution logs and agent-submitted findings should be distinguishable.

A useful evidence record includes:

- Execution ID.
- Worker ID.
- Task ID.
- Workspace ID.
- Base commit.
- Result commit.
- Timestamp.
- Command executed.
- Exit status.
- Artifact checksum.
- Environment version.
- Evidence origin.

This helps establish whether a test result belongs to the actual submitted artifact.

### **9.8 MCP-specific security**

MCP integrations require particular care with authorization and token boundaries.

The official security considerations document emphasizes audience validation and preventing token passthrough.

Source: [https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/authorization/security-considerations.mdx](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/authorization/security-considerations.mdx?utm_source=chatgpt.com)

A DeleGATE MCP interface should expose only the operations a particular client is authorized to perform.

## **10. Analysis Through All Five Lenses**

### **10.1 Lens 1 — Architecture-first**

The strongest architectural pattern is separation of concerns.

A useful conceptual decomposition:

| Component           | Responsibility                             |
| ------------------- | ------------------------------------------ |
| Task manager        | Task definitions and dependencies          |
| Orchestrator        | Scheduling and workflow state              |
| Agent adapter       | Provider-specific invocation               |
| Runtime adapter     | Process and environment lifecycle          |
| Policy engine       | Authorization and permission enforcement   |
| Workspace manager   | Repository and filesystem isolation        |
| Evaluator           | Test execution and quality measurements    |
| Reviewer            | Independent technical inspection           |
| Adjudicator         | Resolve conflicting results                |
| Evidence store      | Preserve execution and evaluation evidence |
| Capability registry | Store validated agent profiles             |

This decomposition prevents a particular agent from becoming responsible for its own permissions, verification, and final acceptance.

**Architectural conclusion:** Prefer narrow contracts between independently replaceable components.

### **10.2 Lens 2 — Implementation-first**

The examined projects suggest several practical implementation techniques.

| Technique                      | Source                   |
| ------------------------------ | ------------------------ |
| CLI invocation                 | cli-agent-skills         |
| Fresh-context reviewers        | claude-delegate-skill    |
| Adversarial peer workflows     | adversarial-peers        |
| Local socket API               | Herdr                    |
| JSON/YAML workflow definitions | Microsoft Conductor      |
| Worktree fan-out               | Conductor Coding Harness |
| Process visibility             | Herdr                    |
| Checkpointed graph state       | LangGraph                |
| Sandboxed runtime              | OpenHands, Daytona       |
| Standardized skills            | Agent Skills             |
| Structured agent lifecycle     | A2A                      |

A pragmatic implementation should begin with the smallest number of abstractions that can support these requirements.

A large distributed system is not necessary simply because several agents execute concurrently on one machine.

### **10.3 Lens 3 — Security-first**

The most dangerous architectural mistake would be allowing the orchestrator to grant broad host access to every worker.

The research consistently supports:

- Restricted execution.
- Explicit permissions.
- Independent workspace allocation.
- Untrusted output handling.
- Controlled integration.
- Credential separation.

A further concern is that the reviewer may be just as privileged as the implementation agent.

Reviewers should generally receive read-only access to the artifact unless they have an explicitly authorized repair task.

### **10.4 Lens 4 — Evaluation-first**

Evaluation should distinguish at least four dimensions:

1. Correctness.
2. Reliability.
3. Efficiency.
4. Security.

A task can be completed correctly while still having unacceptable security properties.

Likewise, an agent can produce a high-quality patch but fail to follow the required workspace boundaries.

**Fair comparison requirements**

- Same base commit.
- Same task specification.
- Equivalent resource budgets.
- Equivalent access to test information.
- Consistent runtime configuration.
- Documented model and CLI versions.
- Repeated trials where randomness matters.
- Independent artifact validation.

### **10.5 Lens 5 — Critical / Systems-first**

Several attractive ideas require skepticism.

**More agents do not necessarily mean better results.**

Parallel workers increase resource consumption and coordination costs.

**More reviewers do not necessarily mean more independent opinions.**

Reviewers can share biases and failure modes.

**A sophisticated agent framework does not automatically improve execution reliability.**

Reliability often comes from deterministic process management and explicit state.

**A skill library is not a capability database.**

Procedural instructions and measured performance are different data.

**A successful benchmark does not establish general competence.**

Performance depends on the task distribution and evaluation conditions.

**A worktree is not a security boundary.**

Execution isolation requires additional controls.

**A durable workflow engine can introduce unnecessary operational burden.**

For a local-first tool, a transactional local state store may be sufficient initially.

The architecture should grow in response to demonstrated requirements, not anticipated theoretical complexity.

## **11. Comparative Matrix**

The following matrix compares the projects by their documented purpose and architectural relevance. It is not a production-readiness certification.

| Project               | Delegation        | Parallelism        | Isolation          | Review              | Durable state          | Extensibility      |
| --------------------- | ----------------- | ------------------ | ------------------ | ------------------- | ---------------------- | ------------------ |
| claude-delegate-skill | Strong            | Yes                | Worktrees          | Strong              | Limited                | Skill-based        |
| cli-agent-skills      | Strong            | Possible           | Runtime-dependent  | Limited             | External records       | Skill-based        |
| skill-codex           | Strong            | Not central        | Runtime-dependent  | Limited             | Session support        | Provider-specific  |
| adversarial-peers     | Strong            | Workflow-dependent | Runtime-dependent  | Strong              | Limited                | Plugin-based       |
| Herdr                 | Process-level     | Strong             | Workspaces/panes   | Not its purpose     | Session-oriented       | CLI/socket/plugins |
| Conductor Harness     | Strong            | Strong             | Worktrees          | Strong              | Durable workflow       | Worker profiles    |
| conduct               | Strong            | Strong             | Worktrees          | Diff inspection     | Local session-oriented | CLI-oriented       |
| Microsoft Conductor   | Strong            | Strong             | Backend-dependent  | Workflow-defined    | Workflow state         | YAML/MCP           |
| LangGraph             | Strong            | Strong             | External runtime   | Workflow-defined    | Checkpointing          | Graph/nodes        |
| CrewAI                | Strong            | Supported          | External runtime   | Workflow-defined    | Flow state             | Python-native      |
| OpenHands             | Agent-level       | Runtime-dependent  | Sandboxed runtimes | Tool/workflow-based | Platform-dependent     | SDK/runtime        |
| AutoGen               | Strong            | Supported          | External runtime   | Conversation-based  | Runtime-dependent      | Layered APIs       |
| Agent Skills          | Instruction-level | Not applicable     | Not applicable     | Not applicable      | Not applicable         | Open format        |
| MCP                   | Tool-level        | Client-dependent   | Not provided       | Not provided        | Not provided           | Protocol           |
| A2A                   | Agent-level       | Task-dependent     | Not provided       | Not provided        | Task lifecycle         | Protocol           |
| Daytona               | Runtime-level     | Supported          | Containers/VMs     | Not its purpose     | Sandbox lifecycle      | SDK/API            |

### **11.1 Relative architectural value**

| Project               | Architecture | Implementation | Security                      | Evaluation |
| --------------------- | ------------ | -------------- | ----------------------------- | ---------- |
| claude-delegate-skill | Medium       | Medium         | Medium                        | Medium     |
| adversarial-peers     | Medium       | Medium         | Medium                        | Medium     |
| Herdr                 | High         | High           | Medium                        | Low        |
| Conductor Harness     | High         | High           | Medium                        | High       |
| Microsoft Conductor   | High         | High           | Requires deployment review    | Medium     |
| LangGraph             | High         | High           | Requires application controls | Medium     |
| OpenHands             | High         | High           | High relevance                | High       |
| mini-SWE-agent        | Medium       | High           | Runtime-dependent             | High       |
| Agent Skills          | Medium       | High           | Supply-chain relevant         | Low        |
| MCP                   | High         | High           | High relevance                | Low        |
| A2A                   | High         | Medium         | High relevance                | Low        |

These qualitative assessments are research judgments, not independently measured scores.

### **11.2 License and maturity observations**

| Project               | License evidence                                             | Status observation                  |
| --------------------- | ------------------------------------------------------------ | ----------------------------------- |
| claude-delegate-skill | MIT                                                          | Small experimental skill            |
| cli-agent-skills      | Requires verification                                        | Portable skill collection           |
| skill-codex           | Requires exact file verification                             | Provider-specific plugin            |
| adversarial-peers     | Apache-2.0                                                   | Small active-looking plugin project |
| Herdr                 | Apache-2.0                                                   | Documented evolving product         |
| Microsoft Conductor   | MIT                                                          | Open-source CLI                     |
| Conductor Harness     | Verify individual repository and dependency licenses         | Evolving workflow implementation    |
| conduct               | Verify repository license                                    | Small local tool                    |
| LangGraph             | MIT                                                          | Maintained framework                |
| CrewAI                | MIT                                                          | Framework plus commercial offerings |
| OpenHands             | MIT for principal repository; inspect component dependencies | Evolving platform                   |
| AutoGen               | Multiple licenses; repository archived                       | Archived                            |
| mini-SWE-agent        | MIT                                                          | Active successor project            |
| Agent Skills          | Apache-2.0                                                   | Open specification                  |
| A2A                   | Apache-2.0                                                   | Open protocol                       |
| Daytona               | Commercial service and SDK terms require separate review     | Commercial infrastructure           |

No license assessment here should substitute for a complete dependency and source-code audit.

## **12. Useful Patterns for DeleGATE**

The following patterns have the strongest justification from the research.

### **12.1 Provider-neutral agent adapters**

An agent adapter should translate between DeleGATE's task contract and a particular agent's invocation interface.

Conceptually:

```
AgentAdapter
  identify()
  inspect_capabilities()
  validate_configuration()
  prepare_request()
  execute()
  resume()
  cancel()
  normalize_result()
  report_diagnostics()
```

Not every provider will support every operation.

Unsupported functionality should be explicitly reported rather than silently simulated.

### **12.2 Multiple instances of the same agent**

Agent identity should distinguish the provider, model, configuration, and execution instance.

For example:

```
Agent Definition
  |
  +-- Claude configuration A
  |      +-- Instance 001
  |      +-- Instance 002
  |
  +-- Codex configuration B
         +-- Instance 003
         +-- Instance 004
```

This is important because comparing providers alone does not capture model configuration or instance-level variability.

### **12.3 Dynamic role assignment**

Roles should describe the task being performed, not permanent agent identities.

Examples:

- Implementer.
- Security reviewer.
- Test author.
- Debugging investigator.
- Architecture challenger.
- Integration reviewer.

Selection should consider measured capabilities, task requirements, permissions, availability, and cost.

An agent can perform different roles in different executions.

### **12.4 Separate selection from evaluation**

The system should not use the same unverified historical score both to select workers and to establish that they are successful.

A useful conceptual separation is:

```
Selection Policy
       |
       v
Selected Workers
       |
       v
Execution
       |
       v
Independent Evaluation
       |
       v
Validated Evidence
       |
       v
Capability History
```

Historical evidence should influence future selection while preserving exploration opportunities.

### **12.5 Evidence-backed capability profiles**

A capability profile should include:

```
agent:
  id: "codex-local"
  provider: "openai"
  model: "<configured-model>"
  cli_version: "<version>"

capabilities:
  implementation:
    status: "validated"
    evidence_count: 12

  debugging:
    status: "partially-validated"
    evidence_count: 4

  security_review:
    status: "unknown"
    evidence_count: 0

diagnostics:
  last_successful_run: "<timestamp>"
  last_failed_run: "<timestamp>"
```

This is an illustrative schema, not a claim about a project's existing format.

The important property is that unknown capabilities remain unknown.

### **12.6 Separate workflow execution from quality acceptance**

A worker completing its process should not automatically mean that its result is accepted.

These events should be separate:

- Process completed.
- Result submitted.
- Artifact captured.
- Tests executed.
- Review completed.
- Result adjudicated.
- Integration approved.

### **12.7 Versioned evidence**

Every evaluation should be associated with:

- Agent version.
- Model configuration.
- Runtime version.
- Task definition.
- Workspace image.
- Test suite version.
- Evaluation procedure.
- Artifact revision.

Otherwise, historical performance comparisons become unreliable.

### **12.8 User overrides**

The architecture should support explicit human decisions without corrupting automated capability measurements.

For example:

- Force a particular agent.
- Exclude an agent.
- Require an additional reviewer.
- Approve a disputed finding.
- Select a non-highest-ranked implementation.
- Override automatic integration.

A user override should be recorded as an override, not misrepresented as an evaluation result.

## **13. Patterns That Should Probably Be Avoided**

### **13.1 One permanent orchestrator agent**

Using one agent to plan, implement, review, evaluate, and adjudicate creates excessive concentration of authority.

It also creates a shared context and confirmation-bias problem.

### **13.2 Unrestricted agent conversations**

Unbounded agent-to-agent messaging can consume resources without producing measurable progress.

Prefer task-oriented communication with explicit objectives, deadlines, and output contracts.

### **13.3 Majority voting without independent evidence**

Three agents agreeing on a defect does not prove that the defect exists.

Require reproduction or supporting evidence where practical.

### **13.4 Static agent rankings**

A permanent ranking will become stale as models, configurations, tools, and tasks change.

It also risks selection bias: frequently selected agents generate more evidence, which makes them appear more established.

### **13.5 Treating agent self-reports as capability facts**

An agent claiming to have successfully completed a task is not independent proof of success.

### **13.6 Treating skills as plugins with unrestricted execution authority**

Skills should not automatically receive access to credentials, unrestricted shell commands, or privileged runtime operations.

### **13.7 Assuming Git worktrees provide security**

Worktrees isolate Git working directories, not the operating system.

### **13.8 LLM-driven orchestration for every transition**

Using a model to decide whether a known process completed, whether a timeout expired, or whether a required artifact exists introduces unnecessary uncertainty.

These decisions are better handled deterministically.

### **13.9 Premature distributed architecture**

A message broker, remote control plane, distributed database, and multiple microservices are not justified simply because multiple workers execute in parallel.

A local-first system can provide useful concurrency and durability without becoming a distributed platform.

### **13.10 Excessive abstraction around every CLI**

Not all providers need a fully generalized conversational protocol.

A small, well-defined adapter for a command-line process may be sufficient.

## **14. Architectural Options and Trade-offs**

Four broad architectural approaches emerge from the research.

### **Option A — Local CLI-first orchestration**

Lowest initial complexity

```
             DeleGATE CLI
                  |
             Orchestrator
                  |
          +-------+-------+
          |       |       |
        Claude  Codex   Gemini
          |       |       |
          +-------+-------+
                  |
             Git worktrees
```

**Advantages**

- Simple.
- Low infrastructure burden.
- Compatible with existing authenticated CLI tools.
- Easy to inspect.
- Good for local development.

**Disadvantages**

- Process lifecycle complexity.
- Provider-specific session handling.
- Limited remote execution.
- Requires careful local security controls.

**Best fit:** Initial local-first experimentation.

### **Option B — Runtime-independent orchestration**

```
                 DeleGATE
                    |
                Orchestrator
                    |
              Runtime Adapter
                    |
           +--------+--------+
           |        |        |
         Local    Herdr   Remote VM
           |        |        |
         Agents   Agents   Agents
```

**Advantages**

- More extensible.
- Clear runtime boundaries.
- Supports multiple execution environments.
- Allows optional external runtime integrations.

**Disadvantages**

- More adapter contracts.
- Additional operational complexity.
- Harder lifecycle consistency.
- Runtime feature differences.

**Best fit:** A system that must support both local and remote execution.

### **Option C — Workflow-engine-backed orchestration**

```
                 DeleGATE
                    |
              Workflow Engine
                    |
          +---------+---------+
          |         |         |
         Plan     Execute    Review
          |         |         |
          +---------+---------+
                    |
               Evidence Store
```

**Advantages**

- Durable state.
- Explicit transitions.
- Retry and recovery.
- Workflow observability.
- More reproducible execution.

**Disadvantages**

- Framework dependency.
- Workflow versioning.
- Persistence complexity.
- Potentially excessive for simple tasks.

**Best fit:** Long-running and recoverable execution workflows.

### **Option D — Hybrid deterministic orchestration**

```
                   DeleGATE
                      |
            Deterministic Core
                      |
       +--------------+--------------+
       |              |              |
   Capability      Scheduling      Policy
    Registry        Engine         Engine
       |              |              |
       +--------------+--------------+
                      |
                Agent Adapters
                      |
                Runtime Adapters
                      |
                Isolated Workers
                      |
                Evidence Collection
                      |
               Review / Adjudication
                      |
               Controlled Integration
```

**Advantages**

- Provider-neutral.
- Explicit control boundaries.
- Flexible runtime integrations.
- Evidence-oriented evaluation.
- Deterministic lifecycle management.
- Supports user overrides.

**Disadvantages**

- Requires deliberate contract design.
- More components than a single CLI skill.
- Capability measurement is difficult.
- Needs careful testing of integration boundaries.

**Architectural assessment:** This is the most promising conceptual direction, provided the initial implementation remains small.

It combines the most useful ideas from the examined projects without requiring their complete frameworks.

## **15. Open Questions Requiring Direct Validation**

The following questions should remain open rather than being answered by architectural assumption.

### **15.1 Agent compatibility**

1. Which agent CLIs provide stable headless execution?
2. Which support structured JSON or streaming output?
3. Which can resume sessions reliably?
4. Which expose permission controls programmatically?
5. Which distinguish normal completion from user-input-required states?
6. Which support multiple simultaneous instances?
7. How do CLI version changes affect adapter compatibility?

### **15.2 Herdr integration**

1. Can Herdr's socket API support all required execution lifecycle operations?
2. Which agent-state reports are authoritative versus heuristic?
3. How does the runtime behave when a pane exits unexpectedly?
4. What is the behavior of event subscriptions during reconnects?
5. How should DeleGATE correlate its task IDs with Herdr workspace, pane, and agent identifiers?
6. Is direct CLI orchestration sufficient without Herdr?

### **15.3 Workspace management**

1. When are worktrees sufficient?
2. Which tasks require containers?
3. How should shared dependencies be handled?
4. How are concurrent changes to manifests and shared interfaces coordinated?
5. What happens when two workers require different dependency versions?
6. Should every implementation run use a clean checkout?

### **15.4 Evaluation**

1. How should independent implementation quality be measured?
2. Which tests are sufficient for automated acceptance?
3. How should hidden tests be used?
4. How should reviewers be selected to minimize correlated failures?
5. How should false-positive review findings be measured?
6. How should repeated runs influence capability confidence?
7. How can historical performance be compared fairly when models change?

### **15.5 Adjudication**

1. Which decisions can be automated safely?
2. Which require human intervention?
3. How should conflicting security findings be handled?
4. How should the system distinguish a justified disagreement from a reviewer error?
5. How should unresolved issues affect integration approval?

### **15.6 Capability learning**

1. How quickly should old evidence lose relevance?
2. Should evidence be separated by task difficulty?
3. Should model versions have independent profiles?
4. How should a new agent receive exploration opportunities?
5. How should user overrides affect selection history?
6. How should diagnostic failures affect future eligibility?

### **15.7 Security**

1. What is the minimum acceptable execution isolation?
2. Can workers access host credentials?
3. What network restrictions are necessary?
4. How should MCP servers be authorized?
5. Can review agents be made genuinely read-only?
6. How should untrusted generated scripts be inspected?
7. How should evidence logs be protected against modification?

### **15.8 Operational complexity**

1. Is a local database sufficient for durable workflow state?
2. Is an external workflow engine justified?
3. Is remote execution a first-phase requirement?
4. Does Herdr provide enough terminal management?
5. Which functions must remain usable without network access?

## **16. Sources and References**

The following list prioritizes primary project repositories and official documentation.

### **A. Delegation and peer-agent projects**

1. [claude-delegate-skill — Repository](https://github.com/taherfarg/claude-delegate-skill?utm_source=chatgpt.com)
2. [cli-agent-skills — Repository](https://github.com/billythekidz/cli-agent-skills?utm_source=chatgpt.com)
3. [skill-codex — Repository](https://github.com/skills-directory/skill-codex?utm_source=chatgpt.com)
4. [adversarial-peers — Repository](https://github.com/wywwzjj/adversarial-peers?utm_source=chatgpt.com)

### **B. Runtime and execution**

5. [Herdr — Repository](https://github.com/herdrdev/herdr?utm_source=chatgpt.com)
6. [Herdr — Socket API](https://github.com/herdrdev/herdr/blob/master/docs/next/website/src/content/docs/socket-api.mdx?utm_source=chatgpt.com)
7. [Herdr — Agent integrations](https://github.com/herdrdev/herdr/blob/master/docs/next/website/src/content/docs/agents.mdx?utm_source=chatgpt.com)
8. [OpenHands — Repository](https://github.com/OpenHands/OpenHands?utm_source=chatgpt.com)
9. [OpenHands — Runtime architecture](https://github.com/OpenHands/docs/blob/main/openhands/usage/architecture/runtime.mdx?utm_source=chatgpt.com)
10. [Daytona — Documentation](https://www.daytona.com/docs?utm_source=chatgpt.com)
11. [Daytona — Sandbox documentation](https://www.daytona.io/docs/en/sandboxes/?utm_source=chatgpt.com)

### **C. Workflow and orchestration**

12. [Conductor Coding Harness](https://github.com/conductor-oss/conductor-agents?utm_source=chatgpt.com)
13. [Conductor Coding Harness — Documentation](https://conductor-oss.github.io/conductor-agents/coding-harness/?utm_source=chatgpt.com)
14. [conduct — Repository](https://github.com/ldlac/conduct?utm_source=chatgpt.com)
15. [Microsoft Conductor — Repository](https://github.com/microsoft/conductor?utm_source=chatgpt.com)
16. [LangGraph — Repository](https://github.com/langchain-ai/langgraph?utm_source=chatgpt.com)
17. [LangGraph — Persistence](https://langchain-ai.github.io/langgraph/concepts/persistence/?utm_source=chatgpt.com)
18. [LangGraph — Multi-agent networks](https://langchain-ai.github.io/langgraph/how-tos/multi-agent-network/?utm_source=chatgpt.com)
19. [CrewAI — Repository](https://github.com/crewAIInc/crewAI?utm_source=chatgpt.com)
20. [Microsoft AutoGen — Archived repository](https://github.com/microsoft/autogen?utm_source=chatgpt.com)
21. [Microsoft Agent Framework](https://github.com/microsoft/agent-framework?utm_source=chatgpt.com)

### **D. Coding agents and evaluation**

22. [SWE-agent](https://github.com/SWE-agent/SWE-agent?utm_source=chatgpt.com)
23. [mini-SWE-agent](https://github.com/SWE-agent/mini-swe-agent?utm_source=chatgpt.com)
24. [SWE-bench](https://github.com/SWE-bench/SWE-bench?utm_source=chatgpt.com)
25. [OpenHands Benchmarks](https://github.com/OpenHands/benchmarks?utm_source=chatgpt.com)

### **E. Skills and interoperability**

26. [Agent Skills — Specification](https://agentskills.io/?utm_source=chatgpt.com)
27. [Agent Skills — Repository](https://github.com/agentskills/agentskills?utm_source=chatgpt.com)
28. [MCP — Specification and repository](https://github.com/modelcontextprotocol/modelcontextprotocol?utm_source=chatgpt.com)
29. [MCP — Authorization security considerations](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/authorization/security-considerations.mdx?utm_source=chatgpt.com)
30. [A2A — Repository](https://github.com/a2aproject/A2A?utm_source=chatgpt.com)
31. [A2A — Task lifecycle](https://github.com/a2aproject/A2A/blob/main/docs/topics/life-of-a-task.md?utm_source=chatgpt.com)

### **F. Provider-specific execution documentation**

32. [Claude Code — Subagents](https://claude.com/resources/articles/subagents-in-claude-code?utm_source=chatgpt.com)
33. [Claude Code — Agent teams](https://code.claude.com/docs/en/agent-teams?utm_source=chatgpt.com)
34. [Codex — Non-interactive execution](https://learn.chatgpt.com/docs/non-interactive-mode?utm_source=chatgpt.com)
35. [Codex — Developer commands](https://learn.chatgpt.com/docs/developer-commands?surface=cli\&utm_source=chatgpt.com)

## **Final Research Assessment**

The ecosystem does not reveal a single project that should be treated as the definitive architecture for DeleGATE.

Instead, it reveals several independently useful engineering patterns:

- Direct CLI delegation from lightweight skills.
- Structured peer review from adversarial agent plugins.
- Process and terminal lifecycle management from Herdr.
- Validated parallel task decomposition from Conductor.
- Declarative deterministic orchestration from Microsoft Conductor.
- Durable execution and checkpointing from LangGraph.
- Agent/runtime separation from OpenHands.
- Isolation from container and VM-based sandbox systems.
- Capability instruction distribution from Agent Skills.
- Interoperability through MCP and A2A.
- Reproducible evaluation from SWE-bench and OpenHands Benchmarks.

The most important architectural principle is to avoid conflating **agent identity, assigned role, execution environment, observed capability, and result quality**.

These are separate concepts and should have separate representations.

DeleGATE's long-term differentiation is unlikely to come from simply launching more coding agents. It is more likely to come from establishing reliable, reproducible evidence about which agent performed which task, under which conditions, with what permissions, and with what independently validated outcome.

**Scope closure:** This report covers external research only. No Phase 2 work, implementation, repository modification, candidate installation, or code adoption has been performed.

## **Delivery status**

Repository file not saved

The project repository is not mounted or accessible in this research environment. Therefore, I have not claimed to save the report to:

`docs/research/phase-1/external/track-b-project-landscape/agent-01.md`

The complete Markdown report is provided above, with direct source URLs and explicit research limitations. It can be placed at the requested path when the DeleGATE repository is available.

**Research scope is closed at Phase 1.** No implementation or Phase 2 activity has been started.
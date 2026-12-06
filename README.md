# DeleGATE

**Discover. Evaluate. Leverage. Execute.**

> The right agent. The right task. The best outcome.

DeleGATE is an emerging, capability-driven platform for coordinating AI coding agents. It aims to help developers discover available agents, evaluate what they can reliably do, select the best fit for each task, and coordinate their work under explicit quality and permission boundaries.

The goal is not simply to run multiple agents in parallel. It is to make agent delegation measurable, repeatable, extensible, and grounded in evidence rather than assumptions about which model or tool is universally best.

## Why DeleGATE?

AI coding agents differ in their strengths, tools, interaction models, reliability, and execution constraints. A fixed assignment such as “Agent A implements” and “Agent B reviews” can overlook those differences.

DeleGATE is intended to build and maintain an evidence-based picture of each agent's capabilities, then use that information to make task-level delegation decisions. Multiple agents may work on the same task when comparison is useful, or on separate tasks when parallel execution offers a clear benefit.

## Design principles

- **Capability-driven delegation:** choose agents based on task requirements and observed performance, not hard-coded role assignments.
- **Evidence over assumptions:** distinguish vendor- or tool-declared capabilities from results demonstrated by repeatable diagnostics.
- **Task-specific evaluation:** compare agents on relevant task categories; do not treat one benchmark as proof of universal model superiority.
- **Bounded autonomy:** give workers enough permission to complete their assigned work while keeping access limited to an explicit scope.
- **Isolated execution:** prefer separate worktrees or equivalent isolation for concurrent changes.
- **Independent verification:** use tests, build results, diff inspection, and independent reviews as quality gates.
- **Traceability:** retain execution context and outcomes so that decisions can be inspected and repeated.
- **Extensibility:** support different agent CLIs, models, skills, and execution backends without coupling the core delegation logic to one vendor.

## Planned capabilities

The following capabilities describe the project direction; they should not be read as claims that they are already implemented.

### 1. Agent discovery and onboarding

- Discover installed agent CLIs, versions, supported models, launch options, and interaction mechanisms.
- Record each agent's tools, permissions, constraints, and known limitations.
- Generate or update an agent-specific Skill that explains how the orchestrator should use that agent.
- Re-run onboarding when an agent, model, CLI version, or configuration changes.

### 2. Diagnostics and capability profiles

- Run repeatable tasks across areas such as implementation, code understanding, architecture, debugging, testing, refactoring, code review, and research.
- Compare results against a reference baseline, initially including Claude Code.
- Keep native-configuration evaluations separate from controlled comparisons.
- Record the repository snapshot, task prompt, agent/model version, configuration, permissions, tools, and validation results for each run.
- Maintain versioned capability profiles based on observed evidence.

### 3. Task-level delegation and orchestration

- Classify task requirements and identify suitable agents using capability profiles.
- Support parallel workers, including multiple instances of the same CLI.
- Allow agents to compete on the same task when an independent comparison is valuable.
- Coordinate implementation, review, testing, and adjudication without permanently assigning one role to one agent.
- Prevent uncontrolled delegation loops by keeping worker spawning under explicit orchestrator control.

### 4. Quality, safety, and execution controls

- Define bounded permission profiles for read-only analysis, workspace changes, and explicitly approved elevated operations.
- Isolate concurrent worker changes and inspect the resulting diffs before integration.
- Run relevant tests and quality checks before accepting a result.
- Keep production credentials and unrelated sensitive resources outside worker environments wherever possible.
- Capture run receipts with decisions, changes, test outcomes, and available cost or timing information.

## Conceptual architecture

The initial architecture is expected to separate responsibilities into replaceable components:

| Component | Responsibility |
|---|---|
| **Orchestrator** | Understand the task, plan work, delegate, coordinate, and adjudicate results. |
| **Agent adapters** | Launch and communicate with agent CLIs through their supported interfaces. |
| **Agent Skills** | Document each agent's CLI usage, strengths, constraints, permissions, and interaction patterns. |
| **Capability registry** | Store versioned, evidence-based agent and model profiles. |
| **Diagnostics and onboarding** | Discover agents, run evaluations, and create or refresh their profiles and Skills. |
| **Quality gates** | Validate changes through tests, builds, diff review, and independent verification. |
| **Execution backend** | Provide workspaces, panes, sessions, and isolated execution. Herdr is an initial candidate adapter, not a required core dependency. |

The procedural knowledge for delegation should remain separate from the capability data used to make decisions. This allows the orchestration workflow to evolve without embedding benchmark results or agent-specific assumptions in a single Skill.

## Initial scope

The first iteration is focused on a small, practical set of coding agents:

- **Claude Code** as the initial orchestrator and reference baseline.
- **OpenAI Codex CLI** as an independently selectable worker.
- **Google Antigravity CLI** as an independently selectable worker.
- **Herdr** as a potential execution and session-management adapter.

These are initial integration targets, not permanent role assignments. Additional agent CLIs and execution backends can be added as the adapter and onboarding design matures.

## Project status

**Early-stage design and experimentation.** The architecture, interfaces, diagnostics, and implementation plan are still being developed. Names, commands, configuration formats, and component boundaries may change.

The project will prioritize a working, verifiable delegation loop before expanding into a large agent catalog or advanced automation.

## Development direction

1. Research agent CLIs, execution backends, existing delegation systems, and relevant Skills.
2. Define the core concepts: agent identity, model/configuration profile, capability evidence, task specification, run receipt, and permission scope.
3. Build onboarding and diagnostics for the initial agents.
4. Implement a minimal orchestrated workflow with isolated workers and independent validation.
5. Add evidence-based task selection, parallel comparison, and additional adapters.

## Guiding idea

**DeleGATE should decide which agent is suitable for a task based on evidence, coordinate the work safely, and verify the outcome—not assume that any single agent is best at everything.**

## Contributing

Contribution guidelines, development setup, architecture records, and issue templates will be added as the implementation takes shape. Until then, proposals and focused feedback on the project direction are welcome.

## License

License: **To be decided.** No license is granted until a license is added to this repository.

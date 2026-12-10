**Deep Research Report: Existing Projects & Architecture for DeleGATE**  
**Track B – Project Landscape**  
**Researcher: Independent senior software architect analysis**  
**Date context: December 2026**

**Note on delivery**: The research environment provides no access to a DeleGATE project repository or writable `docs/` path matching the requested location. The complete Markdown report is therefore returned here in full for independent verification, comparison, and challenge by other researchers. All claims are grounded in publicly inspectable repositories, documentation, and secondary sources as of the research window; direct source inspection was limited to what web-accessible content and GitHub surfaces permitted. No projects were installed or executed.

---

### 1. Executive Summary

The ecosystem around multi-agent coding delegation in late 2026 is dominated by lightweight **skill-based delegation patterns** (especially Claude Code / Codex skill ecosystems), **terminal runtime managers** (Herdr, Claude Squad), and a smaller set of fuller platforms (OpenHands Agent Canvas). There is no single mature, production-ready open system that fully matches DeleGATE’s intended combination of dynamic role assignment, parallel equivalent-task execution, independent implementation + adversarial review, evidence-based adjudication, capability registries, and provider-agnostic extensibility.

The most reusable ideas come from:
- **Orchestrator-as-reviewer / worker-as-implementer** loops with structured result contracts and human (or lead-agent) commit ownership (delegate-skills family).
- **Git worktree + branch-per-worker isolation** (Claude Squad, OpenHands, various skills).
- **Persistent terminal runtimes with agent-state detection and automation APIs** (Herdr).
- **Adversarial / multi-persona / multi-model review skills** that treat worker output as untrusted evidence.
- The emerging open **Agent Skills (SKILL.md)** standard for portable onboarding and procedural knowledge.

Direct code reuse of any single project is generally low-value and high-risk (license, security surface, coupling to one CLI or model family). Architectural patterns and contracts are far more transferable. Many attractive-looking multi-agent frameworks (CrewAI, LangGraph, MetaGPT-style role systems) add significant complexity with limited payoff for bounded software-engineering task delegation.

Key gaps relative to DeleGATE goals: systematic capability registries and diagnostic onboarding, fair comparison of multiple equivalent implementations, learning from historical evidence without early lock-in, strong policy/permission layers that are not CLI-specific, and clear separation of orchestration, execution, evaluation, and evidence stores.

---

### 2. Research Methodology

- Started from the four supplied seed references and expanded via GitHub search, web search, package registries (npm skills ecosystem), technical articles, and curated “awesome” lists of agent orchestrators and coding harnesses.
- Prioritized projects that perform actual coding-agent delegation, cross-CLI invocation, parallel workers, independent review, or workspace isolation over pure conversational multi-agent frameworks.
- Inspected README, SKILL.md, architecture descriptions, and (where surface-accessible) implementation notes for major candidates. Full source trees were not cloned or executed (per constraints).
- Cross-checked maintenance signals (recent commits, stars as weak signal only, license clarity, dependency claims).
- Applied all five mandatory analytical lenses to every significant project and to the landscape as a whole.
- Distinguished skill plugins, experimental demos, terminal runtimes, and fuller platforms.
- Contradictory or incomplete evidence is noted rather than resolved.

Primary discovery vectors: GitHub repositories matching delegation/skills/orchestrator patterns, Herdr documentation, OpenHands docs and blogs, skills marketplaces, and secondary analyses of parallel coding-agent tools.

---

### 3. Existing Project Landscape

**Categories observed**:

- **Delegation skills / plugins** (dominant practical pattern): amElnagdy/delegate-skills and forks/variants, billythekidz/cli-agent-skills, taherfarg/claude-delegate-skill, TuYv/claude-delegate, GChavez0210/Claude-Delegate, oubakiou/delegate-skills, various one-off Claude↔Codex bridges. These typically turn one coding agent into an orchestrator that writes a brief, launches another CLI process (or subagent), captures structured output + diff, and requires the orchestrator/human to review and land the change.
- **Adversarial / independent review skills**: contrueCT/adversarial-code-review, j-wang/adversarial-review-skill, ngpestelos/adversarial-review, ekreloff/adversarial-reviewer, elliot-rosen/adversarial-review, c0decave/peers, and several others. Focus on fresh-context or multi-model critique treating implementer output as untrusted.
- **Terminal / runtime managers**: Herdr (herdr.dev / herdr.ink) – background server owning real PTYs, agent status detection (working/blocked/idle/done), CLI + socket API for automation, multi-machine. Claude Squad (smtg-ai/claude-squad) – TUI over tmux + git worktrees for parallel agents.
- **Fuller coding-agent platforms**: OpenHands (Agent Canvas + Software Agent SDK) – parallel agents, git worktrees, Agent Client Protocol (ACP) for external agents, automations, sandboxed execution. Others (Orca, Emdash, various Kanban-style) appear in secondary lists but show varying maturity.
- **General multi-agent frameworks**: CrewAI, LangGraph, MetaGPT, Microsoft Agent Framework successors, Open Multi-Agent, etc. Strong on role graphs and state but usually not specialized for coding-agent CLI delegation or workspace isolation.
- **Skills infrastructure**: Open Agent Skills standard (SKILL.md), skills CLI / npx skills, multiple marketplaces and discovery tools.

Activity is high in the Claude Code / Codex skill ecosystem (2025–2026). Many repositories are small, individual, or experimental; a minority show sustained multi-contributor maintenance. Licenses are predominantly MIT or Apache-2.0 where stated; some are AGPL (Claude Squad).

---

### 4. Detailed Analysis of the Most Relevant Projects

**4.1 amElnagdy/delegate-skills (and closely related npm “delegate-skills” packages)**  
- **Problem solved**: Orchestrator agent (Claude Code, Codex, etc.) delegates a bounded coding task to a separate implementer CLI, receives a structured result + diff, reviews it, and lands the commit itself.  
- **How**: Skills (`*-delegate`, `delegate-setup`) + Node relay scripts (stdlib only claimed). Brief → headless/CLI launch with permission flags → `result.json` contract (`delegate-relay.result.v1`) → orchestrator reviews. Supports many implementers (Codex, Claude, OpenCode, Gemini/Antigravity, Cursor, Grok, Copilot, etc.). Fleet/lane configuration for routing work types. Read-only modes, resume, worktree hints in some paths.  
- **Reusable ideas**: Clear separation of implementer vs. reviewer ownership of the commit; structured result contract; lane-based dynamic selection; explicit brief that carries no orchestrator history.  
- **Limitations**: Tightly coupled to the skills ecosystem and specific CLIs; security surface of launching external agents; limited built-in adjudication beyond “review the diff”; maturity varies by implementer skill.  
- **Fit for DeleGATE**: Excellent pattern source for the delegation loop and contracts. Direct code reuse low priority (license + dependency review required).  
- **Sources**: https://github.com/amElnagdy/delegate-skills, npm delegate-skills pages, related skill directories.

**4.2 billythekidz/cli-agent-skills**  
- Portable direct CLI delegation skills for Claude Code / Codex / Antigravity without heavier server components. Similar brief → CLI → result pattern.  
- Reusable as a lighter-weight confirmation of the same architectural style. Lower maturity signal than the amElnagdy family in available surfaces.

**4.3 taherfarg/claude-delegate-skill and related Claude-orchestrates-Codex/Gemini skills**  
- Claude as orchestrator, other CLIs as workers/reviewers; some include Python engines for timeouts, secret scanning, risk-tiered gates, evidence.  
- Reinforces evidence-based gates and multi-model fan-out. Individual/experimental character.

**4.4 Herdr**  
- **Problem solved**: Persistent, multi-agent terminal runtime. Agents keep running when the client detaches; status is detected; humans and agents can drive panes via CLI/socket.  
- **How**: Background server owns PTYs; clients attach; detection manifests for 20+ agent CLIs; agent lifecycle commands; multi-machine via SSH. Apache-2.0.  
- **Reusable ideas**: Clean separation of runtime from orchestration logic; agent-state observation; automation API that agents themselves can use; long-running worker support.  
- **Limitations**: Not a task orchestrator or review system; no built-in worktree/repo isolation or result adjudication; agents inside panes can still affect each other if not carefully sandboxed.  
- **Fit**: Strong candidate for the “runtime adapter / process & session management” layer. Not a full DeleGATE substitute.  
- **Sources**: https://herdr.dev, https://herdr.ink, agent-automation and agents docs.

**4.5 Claude Squad (smtg-ai/claude-squad)**  
- TUI managing multiple agent CLIs in tmux sessions + git worktrees. Diff review, background completion, yolo mode. AGPL-3.0.  
- Reusable: concrete, battle-tested worktree-per-worker pattern + simple human review loop.  
- Limitations: Orchestration is largely human-driven; limited automated adjudication or capability model.

**4.6 OpenHands (Agent Canvas + Software Agent SDK)**  
- Parallel agents, git worktrees, ACP for external agents, automations, sandboxed execution, enterprise control-plane elements. MIT core.  
- Reusable: parallel delegation primitives, worktree isolation, protocol for plugging external agents, observability patterns.  
- Limitations: Heavier platform; still evolving; evaluation/adjudication not the primary focus of the public surfaces examined.

**4.7 Adversarial review skills family**  
- Multiple independent implementations that force fresh-context, multi-persona, or multi-model critique; require evidence-backed findings; some verify claims against the code.  
- Highly relevant to DeleGATE’s independent review and adjudication goals. Patterns for treating worker output as untrusted are mature at the skill level.

**4.8 Broader frameworks (CrewAI, LangGraph, MetaGPT, etc.)**  
- Useful for role graphs, state machines, and durable workflows, but generally lack coding-specific workspace isolation, CLI agent adapters, and evidence-centric evaluation. High risk of over-engineering if adopted wholesale.

---

### 5. Delegation and Worker Communication Patterns

Dominant pattern (skills ecosystem):
1. Orchestrator writes a self-contained brief (no chat history leakage).
2. Launches worker via CLI / headless mode / subagent with constrained permissions and optional worktree.
3. Worker produces code + optional structured report.
4. Relay or orchestrator captures exit status, touched files, final message, session ID.
5. Orchestrator (or human) reviews diff against acceptance criteria / project gates and decides to land or reject.

Variations: fleet/lane routing, model-tier escalation on failure, multi-worker fan-out for review, peer messaging in experimental Claude agent teams.

Communication is mostly one-shot or request-reply via files/stdout/JSON rather than rich ongoing dialogue. Structured contracts (result.json schemas) appear repeatedly and are high-value for DeleGATE.

---

### 6. Review, Adjudication, and Result Integration Patterns

- **Reviewer owns the commit**: Strong convention in delegate-skills. Prevents workers from becoming the source of truth.
- **Adversarial / independent review**: Fresh-context subagents, multi-model panels, hostile personas (saboteur, security auditor, new-hire), evidence-required findings. Some skills verify reviewer claims against the actual code.
- **Integration**: Mostly human or lead-agent merge after diff review. Automated staging branches or patch application appear less frequently. Parallel equivalent tasks + adjudication of conflicts is rare outside research demos.
- **Evaluation**: Little systematic benchmarking of agent performance inside the delegation tools themselves; external harnesses and SWE-bench-style suites exist but are not deeply integrated.

---

### 7. Runtime and Workspace Management Patterns

- **Git worktrees / branch-per-worker**: Widely used (Claude Squad, OpenHands, some skills). Provides repository-level isolation without full clones.
- **Full clones or containerized workspaces**: Less common for interactive coding agents; more for sandboxed or cloud runs.
- **Shared read-only + isolated outputs**: Occasional.
- **Herdr-style PTY ownership**: Orthogonal and complementary – keeps long-running agents alive and observable.
- Limits of repo isolation: does not replace execution sandboxing, network controls, or secret handling. Agents can still escape via tools if permissions are loose.

---

### 8. Skills, Protocols, and Onboarding Patterns

- **Open Agent Skills (SKILL.md)** standard is the practical interoperability layer. Skills contain procedural instructions + optional scripts; progressive disclosure (metadata first) is common.
- Capability facts vs. procedures: Most skills mix both. Separate capability registries are rare.
- Onboarding: `npx skills add`, gh skill, marketplace discovery. Repeatable but mostly manual or description-driven.
- MCP and plugin systems exist but are not the dominant pattern for coding-agent delegation in the examined projects.
- Diagnostic procedures and versioning of skills are ad-hoc.

---

### 9. Security and Trust-Boundary Analysis

- **Permission models**: CLI-specific flags (acceptEdits, sandbox modes, --read-only, yolo). Inconsistent across implementers.
- **Trust boundaries**: Worker output must be treated as untrusted (prompt injection via code comments, malicious diffs, exfiltration). Adversarial review skills explicitly address this.
- **Isolation**: Worktrees help with file conflicts; containers / sandboxes for stronger isolation. Herdr’s local socket is user-only, but agents inside can still interact.
- **Secrets / network / supply chain**: Skills that launch external CLIs inherit their credential and network surfaces. Stdlib-only relays reduce one risk vector. Skill installation itself is a supply-chain concern.
- **Risk of adoption**: High for any skill that executes arbitrary code or broadens tool permissions. Policy enforcement layers are underdeveloped relative to the power of the agents.

---

### 10. Analysis Through All Five Lenses

**Architecture-first**: Best patterns separate orchestrator (judgment + review), worker (implementation), runtime (process lifetime), and evidence store. Skills ecosystems are extensible via the open standard but couple heavily to host agent permission models. Full platforms risk becoming monoliths.

**Implementation-first**: Skills + relay scripts are low-ceremony and immediately useful. Herdr and Claude Squad have concrete, inspectable implementations for runtime and isolation. Many GitHub projects are thin wrappers; maturity is uneven. Installation via npx skills is simple; operational complexity rises with multi-agent fleets and sandboxes.

**Security-first**: Current practice relies on host CLI sandboxes + human review. Prompt-injection and untrusted-output risks are acknowledged in adversarial skills but not systematically mitigated in most delegation tools. Capability-based or policy engines are missing.

**Evaluation-first**: Weakest area. Independent review exists; systematic, fair, evidence-based comparison of multiple implementations and long-term learning from outcomes do not. Diagnostic workflows are mostly ad-hoc.

**Critical / Systems-first**: Over-engineering risk is high if general multi-agent frameworks are imported. Hidden complexity appears in permission flag matrices across CLIs, worktree lifecycle, and result parsing. Many “multi-agent” demos are single-orchestrator + sequential workers. Abandoned or low-maintenance skills are common. Attractive features (rich peer chat, complex role graphs) often add cost without improving coding-task outcomes.

---

### 11. Comparative Matrix (selected projects)

| Project / Family              | Type          | Isolation          | Review/Adjudication | Runtime Persistence | Extensibility | Maturity Signal | Primary Reuse Value |
|-------------------------------|---------------|--------------------|---------------------|---------------------|---------------|-----------------|---------------------|
| amElnagdy/delegate-skills    | Skills       | Worktree/CLI flags | Orchestrator + gates | Per-CLI            | High (lanes) | Active         | Contracts, loop    |
| Herdr                        | Runtime      | None (PTY)        | None               | Excellent          | CLI/API      | Active         | Runtime layer      |
| Claude Squad                 | TUI manager  | Git worktrees     | Human diff review  | tmux               | Profiles     | Active         | Worktree pattern   |
| OpenHands Agent Canvas       | Platform     | Worktrees + sandboxes | Partial         | Strong             | ACP/plugins  | Active         | Parallel + protocol|
| Adversarial review skills    | Skills       | Read-only         | Strong multi-model | N/A                | Medium       | Variable       | Evaluation patterns|
| CrewAI / LangGraph           | Frameworks   | App-level         | Custom             | Durable state      | High         | Mature         | State/roles (careful)|

---

### 12. Useful Patterns for DeleGATE

- Orchestrator writes self-contained brief; worker has no prior context.
- Structured result contract (status, artifacts, evidence, session ID).
- Reviewer (human or designated agent) owns the final commit / merge decision.
- Git worktree (or equivalent) per concurrent worker.
- Fresh-context or multi-model adversarial review treating output as evidence.
- Runtime adapter that can observe and control long-running agent processes (Herdr-style).
- Lane / capability-based routing rather than hard-coded agent identities.
- Open skill format for procedural onboarding and diagnostics.
- Explicit permission surface and read-only modes for workers.

---

### 13. Patterns That Should Probably Be Avoided

- Tight coupling to a single host agent or model family as the only orchestrator.
- Allowing workers to commit or push.
- Complex peer-to-peer dialogue among workers for simple bounded tasks (token cost, coordination failures).
- Importing heavy general multi-agent frameworks without a clear coding-specific payoff.
- Treating skill installation as trusted by default.
- Permanent early winner lock-in without evidence-based re-evaluation.
- Over-reliance on star counts or README claims without implementation inspection.

---

### 14. Architectural Options and Trade-offs

1. **Skills-first, lightweight**: Build DeleGATE primarily as skills + contracts + a thin deterministic layer. Fast to iterate, high portability, limited built-in concurrency and evaluation.  
2. **Runtime + skills hybrid**: Use Herdr (or equivalent) for process management + skills for delegation/review. Good separation; still needs evaluation and capability layers.  
3. **Platform-inspired**: Borrow OpenHands-style parallel workers + ACP + worktrees, but keep DeleGATE’s evaluation and policy core independent. Higher implementation cost, better scalability.  
4. **Full custom**: Orchestrator + adapters + evidence store + policy engine from scratch. Maximum independence, highest effort.

Trade-off axis: speed of useful prototype vs. long-term maintainability and provider independence. Skills + clear contracts appear to be the highest-leverage starting point.

---

### 15. Open Questions Requiring Direct Validation

- Concrete behavior and edge cases of the `delegate-relay.result.v1` contract and worktree handling under concurrent runs (requires local execution).
- How reliably Herdr’s agent-state detection works across the full set of supported CLIs and under sandbox wrappers.
- Real-world failure rates of adversarial review skills (false positives/negatives, cost).
- License compatibility and supply-chain risk of the most popular skills packages.
- Whether any project maintains a durable, queryable evidence store of past task outcomes usable for capability learning.
- Practical limits of git worktree scaling (disk, git performance, merge complexity) for the intended concurrency levels.
- Existence of non-public or commercial systems that already solve fair multi-implementation adjudication (beyond the open landscape).

---

### 16. Sources and References

Primary repositories and documentation (non-exhaustive):
- https://github.com/amElnagdy/delegate-skills
- https://github.com/billythekidz/cli-agent-skills
- https://github.com/taherfarg/claude-delegate-skill (and skill directory mirrors)
- https://github.com/smtg-ai/claude-squad
- https://herdr.dev and https://herdr.ink (docs, agent automation)
- https://openhands.dev and related SDK / Agent Canvas documentation
- Multiple adversarial review skill repositories (contrueCT, j-wang, ngpestelos, etc.)
- Open Agent Skills standard and skills CLI / marketplaces
- Secondary surveys: awesome-agent-orchestrators lists, OpenHands blogs, technical analyses of parallel coding agents (2025–2026)

All findings are offered for independent verification. Contradictory evidence or newer activity after the research window should be weighted accordingly. No recommendation is made for direct adoption of any project without separate license, security, and architectural review.
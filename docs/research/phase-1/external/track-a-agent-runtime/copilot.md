# Deep Research: Agent & Runtime Ecosystem for DeleGATE

**Research date:** 2026-12-07  
**Repository access:** No DeleGATE repository was provided or available in this session. This report is returned here; it was **not** saved to `docs/research/phase-1/external/track-a-agent-runtime/agent-01.md`.  
**Scope note:** This is a desk-research assessment, not a set of executed experiments. CLI flags and product behavior can change quickly. Claims marked “documented” refer to the cited primary documentation or source repository; they are not claims that I tested the software on a machine.

## 1. Executive Summary

A flexible delegation system is technically plausible, but there is no single interface shared by the candidate agents for starting work, managing permissions, resuming sessions, collecting structured results, or enforcing a security boundary. The strongest general design implication is to treat **agent integration** and **execution runtime** as separate concerns:

- An **agent adapter** should translate a stable orchestration contract into a provider’s CLI, API, or SDK, and normalize its lifecycle, input, output, and session behavior.
- A **runtime adapter** should control operating-system processes, terminals, workspaces, isolation, timeouts, cancellation, and cleanup.
- An agent’s permission prompts, workspace modes, or built-in sandbox should not be assumed to provide complete containment. Enforce filesystem, network, process, and credential boundaries outside the agent where the threat model requires them.

The most promising initial validation set is **Claude Code, OpenAI Codex CLI, Gemini CLI, and OpenCode**. They have documented CLI workflows or public source that can be investigated for unattended execution. **GitHub Copilot CLI** merits validation as an additional ecosystem candidate, but its exact automation and permission contract should be checked against its current documentation and version. **Google Antigravity** should be treated as an unresolved candidate, not equated with Gemini CLI: the supplied project context refers to an “Antigravity CLI,” but this research did not establish a stable, officially documented external CLI contract for it.

**Herdr / Herdr Core / Herdr App** cannot be assessed as named products without a canonical project URL or uniquely identifiable source repository. Their roles in DeleGATE experiments are useful context, but do not establish which process, session, or security guarantees those products provide.

Across the candidates, the distinction between *unattended invocation* and *safe unattended execution* is critical. Headless flags can suppress interaction or allow operations, but that does not make an execution environment safe. A defensible unattended setup needs independently enforced boundaries, controlled credentials and network access, bounded resource use, and observable process cleanup.

## 2. Research Methodology and Source Quality

### Method and limitations

Research was performed on 2026-12-07 using a web search and known primary-source documentation and repositories. The available search result was not consistently reliable: it included secondary-source claims and apparent inconsistencies, including a claim that OpenCode lacked official documentation despite the existence of its public project documentation. Accordingly:

1. **Official documentation and repositories** are treated as the best available evidence for intended, documented interfaces.
2. **Search-result summaries and third-party material** are not treated as sufficient evidence for exact flags or security semantics.
3. No candidate was installed, invoked, or tested. There are no experimentally verified claims in this report.
4. Product names, model availability, subscription eligibility, rate limits, and CLI flags can change. They should be checked against the exact release and account configuration used in a validation run.
5. Where a claim could not be established from the available evidence, it is marked **unknown / verify** rather than inferred.

“Accessed” dates below refer to the research date, 2026-12-07. Documentation pages often do not display a stable publication or update date; that is noted rather than invented.

### Evidence labels

- **Documented:** Described in the official documentation or official source repository. This does not mean independently tested.
- **Observed:** Reproducibly tested in a stated environment. **None** of the claims below are marked observed because no experiments were run.
- **Inferred:** A cautious implication from documented behavior, not an explicit vendor guarantee.
- **Unknown:** Not established by the available source material or version-specific documentation.

### Principal primary sources

| Candidate / subject | Primary source |
|---|---|
| Claude Code CLI reference | [Claude Code CLI reference](https://code.claude.com/docs/en/cli-reference) |
| Claude Code settings and permissions | [Claude Code documentation](https://code.claude.com/docs/en/overview), [Settings](https://code.claude.com/docs/en/settings), [Permissions](https://code.claude.com/docs/en/permissions), [Sandboxing](https://code.claude.com/docs/en/sandboxing) |
| Anthropic Agent SDK | [Claude Agent SDK documentation](https://docs.anthropic.com/en/docs/claude-code/sdk) |
| OpenAI Codex CLI | [OpenAI Codex repository](https://github.com/openai/codex), [Codex CLI documentation in the repository](https://github.com/openai/codex/tree/main/docs) |
| Gemini CLI | [Gemini CLI repository](https://github.com/google-gemini/gemini-cli), [Gemini CLI documentation](https://google-gemini.github.io/gemini-cli/) |
| GitHub Copilot CLI | [GitHub Copilot CLI documentation](https://docs.github.com/en/copilot/concepts/agents/about-copilot-cli), [GitHub CLI Copilot repository](https://github.com/github/copilot-cli) |
| OpenCode | [OpenCode documentation](https://opencode.ai/docs/), [OpenCode repository](https://github.com/anomalyco/opencode) |
| Google Antigravity | [Google Antigravity](https://antigravity.google/) |
| tmux | [tmux manual](https://man.openbsd.org/tmux) |
| Docker security | [Docker security](https://docs.docker.com/engine/security/) |
| Linux namespaces | [Linux namespaces manual](https://man7.org/linux/man-pages/man7/namespaces.7.html) |
| Linux seccomp | [seccomp manual](https://man7.org/linux/man-pages/man2/seccomp.2.html) |

Some project documentation sites and repository paths may change. The URLs above were accessed 2026-12-07; a page-specific “last updated” date was not available for every source.

## 3. Agent and Model Capability Matrix

This matrix separates presence of a documented feature from practical suitability. “Headless” means an invocation mode designed to run without the normal interactive terminal flow; it does **not** imply safe isolation or stable machine-readable output.

| Candidate | Models and selection | Headless / structured output | Sessions and concurrency | Extensibility | Current assessment |
|---|---|---|---|---|---|
| Claude Code | Model selection is documented in CLI reference; the model catalog and aliases are provider-controlled and can change. Exact effective model should be recorded per run where exposed. | `claude -p` is documented for non-interactive use. CLI reference documents output-format options, including JSON-oriented modes. Confirm flags against installed version. | Continuation and resume workflows are documented. Independent processes are feasible, but concurrency limits, session isolation, and account-level throttling need testing. | Skills, hooks, MCP, plugins, and SDK integrations are documented features; exact availability depends on version and configuration. | Strong candidate for a CLI adapter; do not make it the required orchestrator. |
| OpenAI Codex CLI | Model selection and configuration are documented in the official repository/docs. Model names and reasoning options are version- and account-dependent; capture the resolved model/config. | `codex exec` is the documented non-interactive entry point. JSON/event output and final-message output are described in the CLI docs; verify exact schema and stability for the pinned release. | CLI supports session workflows, but exact resume syntax and persistence behavior should be pinned to the current docs/release. Multiple processes are possible; provider concurrency and workspace collisions remain concerns. | Configuration and MCP/tool integrations are documented in the project. | Strong candidate for unattended feasibility testing, especially with its explicit execution-policy controls. |
| Gemini CLI | Model selection is documented; available model IDs and account eligibility can vary. Use the actual resolved model rather than a configured alias as evidence. | Headless/prompt invocation and machine-readable output modes are described in Gemini CLI docs. Confirm the exact output modes and schema for the target release. | Interactive session features exist; whether a given session can be resumed in exactly the same way through a non-interactive adapter must be verified. Parallel independent processes need testing. | Extensions, tools, MCP, and project configuration are documented in the open-source CLI. | Strong candidate with public source and a CLI; verify automation semantics and safety boundaries. |
| GitHub Copilot CLI | Model selection is product/version/account dependent; do not assume arbitrary model selection or stable identity. Confirm whether the selected model is exposed in run metadata. | Copilot CLI supports command-line agent use, but exact headless invocation, approval behavior, and structured result contract should be checked in current docs. Do not rely on text output as a stable protocol. | Session and continuation behavior should be checked against the current CLI release. Multiple instances are technically possible but quota, context, and workspace interactions need testing. | GitHub-hosted and local tools/integrations are product-dependent; verify the current documented interface. | Candidate worth validating, with additional emphasis on output parsing and permissions. |
| OpenCode | Provider/model selection is documented; the project integrates with multiple provider/model backends. Availability depends on provider credentials and the current provider catalog. | `opencode run` and machine-readable output are documented by the project. Verify schema/version and whether output is complete under cancellation or tool failure. | Session workflows and continuation are documented in the CLI/API surface. Concurrency is possible at process level but shared state, project databases, and worktrees need testing. | Open source; documents agents, tools, MCP, plugins, providers, and configuration. | Strong extensibility candidate; adapter must account for its own API and provider abstraction. |
| Google Antigravity | No stable model-selection CLI contract established in this research. It must not be conflated with Gemini CLI. | A supported external, headless CLI invocation contract was not established. | External session lifecycle, multi-instance support, and automation contract unknown. | Product-specific integrations may exist; external extensibility for DeleGATE remains unknown. | Do not depend on it until the exact product, public interface, and automation terms are verified. |
| Herdr / Herdr Core / Herdr App | Not assessed: canonical repository/source not identified. | Not assessed. | User context indicates use for creating/managing workers; no independently verified lifecycle guarantees. | Unknown. | Require canonical URLs and version information before capability claims. |

### Candidate-specific findings

#### Claude Code

- **Known:** Official CLI documentation covers prompt/non-interactive operation, model configuration, output formats, session continuation/resumption, and permission-related flags. Official documentation also describes settings, permissions, sandboxing, and an Agent SDK. [CLI reference](https://code.claude.com/docs/en/cli-reference), [permissions](https://code.claude.com/docs/en/permissions), [sandboxing](https://code.claude.com/docs/en/sandboxing), accessed 2026-12-07.
- **Unknown:** Whether every interactive feature is available in headless mode; the stability of all JSON event fields; the actual model behind aliases or account-dependent routing; exact account quota and concurrency behavior.
- **Must verify:** Run JSON and stream modes with normal completion, tool errors, interruption, and timeout. Confirm which session identifiers can be persisted and resumed. Test permission settings and sandbox behavior on supported Linux/WSL2 configurations.
- **Possible unattended disqualifier:** If the desired workflow requires broad permission bypass, exposes credentials to the agent’s shell or filesystem, or depends on interactive escalation that cannot be safely mediated.

#### OpenAI Codex CLI

- **Known:** The official repository documents a CLI and `exec` workflow, model/configuration controls, execution sandbox and approval settings, and machine-readable output options. [Repository and docs](https://github.com/openai/codex), accessed 2026-12-07.
- **Unknown:** Release-specific exact syntax, platform differences in the sandbox implementation, model identity in all account modes, and the behavior of session resume after crashes or workspace changes.
- **Must verify:** Test read-only, workspace-write, and less restrictive modes in a disposable environment. Verify network reachability, file boundaries, subprocess behavior, approvals, JSON event completeness, and process cleanup.
- **Possible unattended disqualifier:** If the execution mode needed for useful work is broader than an external sandbox can safely contain, or if approval suppression is required without compensating isolation.

#### Gemini CLI

- **Known:** It is an official open-source CLI with documentation for model invocation, prompt-based use, configuration, tools, and extension mechanisms. [Repository](https://github.com/google-gemini/gemini-cli), [documentation](https://google-gemini.github.io/gemini-cli/), accessed 2026-12-07.
- **Unknown:** Whether its current session behavior and structured output form a stable external orchestration protocol; model availability by account and region; whether any built-in sandbox covers all relevant OS resources.
- **Must verify:** Run headless calls with tools disabled and enabled; inspect output and exit statuses across failures; test sandbox configuration in the exact Linux/WSL2 host.
- **Possible unattended disqualifier:** If the automation path depends on interactive confirmation or if agent-level restrictions are mistaken for host-enforced isolation.

#### GitHub Copilot CLI

- **Known:** GitHub provides official product documentation and a public repository for the CLI. [Docs](https://docs.github.com/en/copilot/concepts/agents/about-copilot-cli), [repository](https://github.com/github/copilot-cli), accessed 2026-12-07.
- **Unknown:** Exact currently supported unattended interface, output schema, session semantics, model selection/identity, and all permission-policy behaviors. Product evolution means older examples may not match the release under test.
- **Must verify:** Record version; test invocation, auth expiry, tool grants/denials, exit codes, output under interruption, and model metadata availability.
- **Possible unattended disqualifier:** If authorization cannot be bounded to required capabilities, or a stable machine-readable contract and model identity cannot be obtained.

#### OpenCode

- **Known:** OpenCode has public documentation and source; it offers CLI operation, provider/model configuration, tools, MCP, agents, and extensibility. [Docs](https://opencode.ai/docs/), [repository](https://github.com/anomalyco/opencode), accessed 2026-12-07.
- **Unknown:** The degree to which model/provider metadata is authoritative across backends; compatibility and output stability across rapid releases; behavior when multiple processes share state.
- **Must verify:** Pin a release, capture effective provider/model settings, test JSON/event output and cancellation, and isolate per-worker state/workspaces.
- **Possible unattended disqualifier:** If the provider integration requires credentials or permissions that cannot be isolated per worker, or if its own permission controls are treated as a security boundary.

#### Google Antigravity

- **Known:** The project context reports practical use of an “Antigravity CLI.” Google has an Antigravity product site. [Google Antigravity](https://antigravity.google/), accessed 2026-12-07.
- **Unknown:** Whether the referenced CLI is official, which package/repository it corresponds to, whether automation is supported, its command syntax, security semantics, and model identity.
- **Must verify:** Obtain exact executable name, version, official documentation/repository, auth flow, invocation contract, and terms governing automation.
- **Possible unattended disqualifier:** No public, stable, officially supported unattended interface or no way to constrain and observe tool execution.

## 4. Permission and Security Capability Matrix

**Important:** An agent’s permission mode is not synonymous with a security sandbox. A prompt policy may decide whether the agent asks before using a tool; it does not necessarily prevent a compromised process, an unmediated subprocess, or a tool from accessing host resources.

| Candidate | Agent-level controls known from primary docs | Host-enforced boundary established by agent docs? | What remains to test or enforce externally |
|---|---|---|---|
| Claude Code | Permission modes, tool allow/deny configuration, and documented sandboxing. Semantics depend on setting and platform. | Some sandbox functionality is documented; do not treat it as complete containment. | Validate actual filesystem, network, child-process, credential, and symlink behavior. External sandbox needed for stronger guarantees. |
| Codex CLI | Explicit sandbox and approval configuration are documented in the official project. | A sandbox is a meaningful feature, but its scope and platform implementation still require validation. | Test filesystem escapes, network, process spawning, host sockets, credentials, and approval behavior. |
| Gemini CLI | Tool and approval controls and sandbox-related configuration are described in project docs. | The CLI’s controls alone do not establish complete OS containment. | Verify which operations are blocked versus prompted or merely logged; add external isolation when needed. |
| Copilot CLI | Product documentation describes tool execution and user authorization flows; exact current semantics need version-specific verification. | Not established by this research as a complete host sandbox. | Independently constrain filesystem/network/process and investigate auth token exposure. |
| OpenCode | Permission configuration and tool-level policies are documented. | No full host isolation guarantee established by the agent project. | Use an external runtime boundary; validate tools, plugins, provider calls, and credentials. |
| Antigravity CLI | Unknown. | Unknown. | Do not permit unattended execution until contract and boundaries are verified. |

### Security distinctions that matter

1. **Read-only agent policy vs read-only filesystem:** The agent may be told not to edit or may be denied a built-in edit tool, while shell commands or plugins could still write. A read-only filesystem mount or equivalent host policy is stronger.
2. **Workspace-scoped write vs workspace-contained process:** Restricting writes through an agent API does not necessarily constrain subprocesses, symlinks, mounted paths, inherited file descriptors, or host sockets.
3. **Network denial vs tool-level network policy:** A model/tool policy that declines network use does not prevent arbitrary child processes from opening network connections. Apply network controls at the runtime or host layer if required.
4. **Approval configuration vs approval enforcement:** “Never ask” or a broad pre-authorization can make automation possible, but it transfers risk. A prompt or approval setting does not constrain the effect of an allowed command.
5. **Credential exposure:** API keys, OAuth caches, Git credentials, SSH agents, cloud credentials, and environment variables may be visible to child processes depending on launch environment. Use least privilege, per-worker credentials where possible, and avoid mounting broad home directories into untrusted work.
6. **Worktrees are not sandboxes:** A Git worktree separates working-tree changes; it does not isolate processes, network, credentials, or arbitrary filesystem access.

### Security-first validation baseline

Before any unattended evaluation, use disposable workspaces and test whether a worker can:

- Read files outside its workspace.
- Write outside its workspace, including through symlinks.
- Access environment variables, credential files, SSH-agent sockets, Docker sockets, and cloud metadata.
- Spawn arbitrary child processes and keep them alive.
- Reach the network, localhost services, and host-network services.
- Continue running after orchestrator cancellation.
- Modify shared repository state or another worker’s files.
- Exfiltrate task contents through an allowed tool or network path.

Use operating-system or container controls to enforce the boundary appropriate to the task. Docker/containerization can improve isolation, but container configuration, mounted host paths, privileged mode, network mode, runtime sockets, and secrets determine the actual boundary. Linux namespaces and seccomp are building blocks, not guarantees by themselves. See [Docker security](https://docs.docker.com/engine/security/), [namespaces](https://man7.org/linux/man-pages/man7/namespaces.7.html), and [seccomp](https://man7.org/linux/man-pages/man2/seccomp.2.html).

## 5. Runtime and Orchestration Comparison

| Runtime approach | Lifecycle / I/O | Isolation | Strengths | Limitations and failure modes |
|---|---|---|---|---|
| Direct subprocess | Spawn, capture stdout/stderr, send stdin, monitor exit, signal/kill. | None by default; inherits host environment and permissions unless configured. | Simplest headless path; straightforward exit codes, logs, timeout handling. | Interactive TTY behavior can be difficult; children may outlive parent; output buffering; signal/process-tree cleanup; no isolation by itself. |
| PTY / terminal multiplexer (e.g. tmux) | Persistent interactive terminal sessions; send keys, capture pane output. | None by default. | Useful for interactive-only agents, debugging, preserving terminals. | Text scraping is fragile; prompt detection is ambiguous; session can look alive while hung; terminal multiplexing does not sandbox. |
| Container runtime | Process and filesystem namespace, mounts, resource limits, optional network controls. | Depends on configuration and host/runtime security. | Reproducible execution; per-worker filesystem; external boundary. | Setup complexity, image supply chain, kernel sharing, credential/mount leaks, networking, resource contention, platform variance. |
| VM / microVM | Separate guest OS boundary with virtualized resources. | Typically stronger boundary than ordinary process/container isolation, subject to configuration. | Stronger isolation for hostile or untrusted code; repeatable images. | Greater startup/resource cost; operational complexity; device/network integration; slower iteration. |
| Herdr / Herdr Core / Herdr App | Unknown without canonical source. User context indicates worker management. | Unknown; must not infer from orchestration role. | Could provide useful agent lifecycle abstractions if verified. | Hidden behavior, unclear process ownership, session recovery, cleanup, and policy guarantees until code/docs are identified. |
| Agent-native SDK/API | SDK may own agent loop, tool orchestration, event stream, and session IDs. | Usually not a host security boundary. | Better structured events and cancellation than terminal scraping; can expose richer metadata. | Vendor coupling; SDK/runtime version dependencies; may not match CLI capabilities or user configuration. |

### Runtime and agent responsibilities can be separated

A stable design can expose a runtime contract such as:

- `create_workspace`, `start_process`, `send_input`, `read_events`, `wait`, `cancel`, `collect_artifacts`, `destroy`.
- Launch metadata: executable, arguments, working directory, environment allowlist, resource limits, network policy, filesystem mounts, timeout, and TTY requirement.
- Result metadata: PID/job ID, exit code, termination reason, timestamps, logs, artifacts, and cleanup status.

An agent adapter can expose:

- `prepare_invocation`, `build_command`, `parse_event`, `extract_result`, `resume_session`, `classify_failure`.
- Agent identity/version, model selection, permissions, output mode, tool configuration, and session handling.

Do not force all agents into a single “prompt in, final text out” interface. Some require interactive terminals; others support structured streams. The common contract should include capability declarations and explicit unsupported states.

### Herdr assessment

The supplied context identifies Herdr, Herdr Core, and Herdr App but provides no URLs, package identifiers, or version. The name is not enough to distinguish a particular repository or product from similarly named projects. Thus:

- **Known from project context:** Herdr has been used to create/manage workers, including Codex CLI and Antigravity CLI.
- **Unknown:** Whether it owns subprocesses or delegates lifecycle; how it captures output; whether it supports PTYs, headless workers, cancellation, timeouts, workspace isolation, and failure detection; whether its app/core components are open source or stable.
- **Required before evaluation:** Canonical URLs, release/version, deployment model, and documentation/source for lifecycle and security guarantees.

## 6. Practical Integration Feasibility

| Combination | Feasibility based on current evidence | Integration concerns |
|---|---|---|
| Direct subprocess + Claude Code `-p` | High for basic non-interactive task dispatch. | Pin CLI version; capture documented JSON/stream formats; record session/model/config; do not use bypass-permissions as a substitute for sandboxing. |
| Direct subprocess + Codex `exec` | High for scripted execution; official CLI is designed for exec-style use. | Confirm exact sandbox/approval flags and output schema for selected release; test resume and cancellation; enforce external isolation. |
| Direct subprocess + Gemini CLI | Medium-high for basic prompt-driven use. | Verify headless output schema, approval modes, session persistence, and which execution controls are host-enforced. |
| Direct subprocess + Copilot CLI | Medium pending verification of stable headless contract. | Validate exact invocation/auth, tool consent and unattended behavior, structured output, model visibility, and subscription access. |
| Direct subprocess + OpenCode `run` | High for CLI automation; strong extensibility potential. | Pin version/provider; normalize provider-specific model metadata; isolate local state and per-worker workspaces. |
| PTY + any interactive-first agent | Medium. | Terminal scraping, prompt state, TTY dimensions, ANSI output, input echo, and failure detection create adapter complexity. Use only when no stable headless interface is available. |
| Container + any of above | High as an external runtime pattern, not an agent-specific feature. | Container is only as restrictive as its mounts, privileges, network, secrets, and runtime configuration. |
| Herdr + agent CLIs | Unknown pending identification. | Need source/docs for worker launch, input/output, cleanup, concurrency, and security. |
| Antigravity CLI + runtime | Unknown. | Need evidence that the CLI is official and externally automatable, plus its auth and security semantics. |

### Command and argument handling

The exact documented commands must be taken from the version-specific official docs at implementation time. The following are **entry-point patterns**, not a guarantee of complete or current argument lists:

- **Claude Code:** `claude -p ...` is documented for non-interactive prompting; CLI reference covers output, model, and session-related options.
- **Codex CLI:** `codex exec ...` is documented for non-interactive execution; official CLI docs cover model/configuration, output, approval, and sandbox options.
- **Gemini CLI:** supports prompt-driven CLI usage; exact automation and output arguments must be checked in current Gemini CLI docs.
- **GitHub Copilot CLI:** current official docs should be used to establish the exact unattended syntax and tool authorization flags; this research does not assert a complete command line.
- **OpenCode:** `opencode run ...` is a documented run pattern; CLI docs define model/provider and output behavior.
- **Antigravity:** no verified command pattern established.
- **Herdr:** no verified command pattern established.

For reproducible integration, persist the exact executable version and argument vector, but redact secrets. Also record current directory, sanitized environment fingerprint, config-file fingerprints, selected output mode, runtime identity, and termination status.

### Failure detection and recovery

A robust adapter should not infer task completion from “the terminal stopped printing.” Use multiple signals:

- Process exit and exit code.
- Structured final event or final-result field, if documented.
- Explicit timeout and cancellation reason.
- Session ID and resumability, when available.
- Tool-call errors and permission denials.
- Runtime health and child-process tree state.
- Workspace/artifact inspection as a secondary check, not a substitute for agent-reported status.

Retrying a failed task is not automatically safe: the first process may have partially modified files or still be running. Use idempotent workspaces, process-group cleanup, and explicit retry policy.

## 7. Capability Registry and Evidence Model Recommendations

A capability registry should record **claims with provenance**, not merely boolean flags. Separate agent declarations from measured behavior.

### Suggested profile fields

| Category | Example fields |
|---|---|
| Identity | Agent name, adapter ID, executable path, version, release date, source URL, binary/package digest where feasible. |
| Model | Requested model ID, resolved/reported model ID, provider, model version/date if exposed, alias status, confidence and source. |
| Reasoning settings | Requested effort/variant, effective setting if exposed, source of evidence. |
| Invocation | CLI/API/SDK, command template version, headless/interactive, TTY requirement, input/output protocol. |
| Sessions | Supports new session, continuation, resume by ID, persistence location, session expiry, evidence version. |
| Permissions | Tool allow/deny policy, approval mode, filesystem access policy, network policy, external sandbox, exact configuration fingerprint. |
| Runtime | Process/container/VM, OS/kernel, architecture, runtime version, image fingerprint, resource limits. |
| Extensions | Skills, MCP servers, plugins, hooks, tools, versions, configuration hashes. |
| Task evidence | Task category, test suite, sample count, outcome metrics, known limitations, evaluator version. |
| Freshness | Test date, last verified release, expiry policy, staleness reason, revalidation trigger. |

### Evidence levels

1. **Declared:** Vendor documentation or repository states the feature exists.
2. **Operationally verified:** A smoke test proves the invocation works under a specific pinned configuration.
3. **Security verified:** Tests demonstrate specific boundaries hold in a defined environment. This is narrower than a general “secure” label.
4. **Task-quality measured:** Repeated, controlled tasks establish performance for a defined task distribution. Report sample size and uncertainty.
5. **Observed in production:** Real-world success/failure telemetry, with privacy and data-retention controls.

Profiles should never collapse these levels. For example, “supports workspace write” could be documented; “cannot write outside workspace” requires a separate security test; “good at tests” requires repeated quality evaluation.

### Fingerprints and staleness

Fingerprint the agent version, model identifier, relevant configuration, permission policy, extension set, runtime, OS, and test harness. Revalidate on:

- CLI or model version change.
- Permission or sandbox configuration change.
- Provider/backend change.
- Extension/plugin/MCP change.
- Runtime image/kernel change.
- Material output or schema changes.
- Evidence expiry for a security-sensitive capability.

Keep procedural instructions (how to smoke-test, diagnose, pin versions, or recover sessions) in **skills/runbooks**. Keep observed, versioned capability facts and evidence in a **registry**. A skill should explain how to produce evidence; it should not be the only storage for evidence.

## 8. Analysis Through All Five Lenses

### Lens 1 — Architecture-first

- Use separate agent and runtime adapters. Do not encode “Claude is orchestrator” or “Codex is worker” into the core contract.
- Represent lifecycle capabilities explicitly: headless, TTY, session-resume, structured output, cancellation, and tool configuration.
- Allow multiple instances of one agent and multiple agent types. Each worker needs distinct workspace, process identity, logs, and configuration.
- Keep provider-specific details in adapters. Stable interfaces should not erase real differences; represent unsupported capabilities rather than simulating them.
- Make the capability registry evidence-bearing and versioned, not a static list of vendor features.

### Lens 2 — Implementation-first

- Headless CLI execution is feasible for several candidates, but each requires a version-pinned adapter and dedicated integration tests.
- Structured output is preferable to terminal scraping, but still needs schema/version checks and malformed/truncated-output handling.
- Interactive-only integrations require PTY management, terminal state detection, and robust cancellation. A multiplexer is a terminal tool, not a process or security abstraction by itself.
- External process orchestration must account for child processes, signals, timeouts, buffering, process groups, and leaked workers.
- Session resume is agent-specific and may not map cleanly to a generic task retry. Preserve session IDs as optional metadata.

### Lens 3 — Security-first

- Agent permission settings and runtime isolation are different layers. Enforce security boundaries outside the agent when the task’s risk warrants it.
- Treat inherited environment variables, home directories, sockets, and credential helpers as sensitive resources.
- Concurrent workers can interfere through shared worktrees, caches, Git metadata, ports, and local services. Isolation should include filesystem and process considerations.
- Do not eliminate approval prompts merely to make orchestration convenient. If unattended operation is necessary, make the allowed scope explicit and enforce it externally.
- Model-provider access and local tool execution have separate trust boundaries: an agent may send source/context to a remote provider while also executing local commands.

### Lens 4 — Evaluation-first

- Test functionality in a pinned environment; do not infer support from documentation alone.
- Use separate tests for invocation, model identity, output parsing, session resumption, permissions, isolation, cancellation, and quality.
- Report evidence sample size and configuration. A single successful task proves only that one configuration completed one task.
- Use negative tests for isolation and cancellation. A passing feature test does not prove that disallowed actions are prevented.
- Expire evidence and retest after model, agent, runtime, or plugin updates.

### Lens 5 — Critical / Systems-first

- Provider quotas and service availability can make nominal concurrency infeasible. Test burst behavior, throttling, backoff, and account-level contention.
- Multiple identical agents do not necessarily yield independent judgments: they may share model, instructions, tools, context, or backend behavior.
- Concurrent edits can cause conflicts and contaminate evaluations. Use isolated worktrees or copies and explicit adjudication.
- CLI flags and output schemas are maintenance liabilities. Pin versions and detect drift.
- Cost visibility may be incomplete for subscription-based or bundled access. Do not promise per-task accounting unless the provider exposes data that supports it.
- A responsive terminal is not proof of progress; output silence is not proof of a hang. Use timeouts, heartbeats where available, and process-state inspection.

## 9. Important Findings and Contradictions

1. **Headless support does not imply safe unattended support.** An invocation flag only establishes a way to run without normal interaction; it does not establish a security boundary.
2. **Model selection is not the same as model identity.** Aliases, provider routing, account eligibility, and product changes can make the effective model uncertain. Record requested and reported identity separately.
3. **Session behavior is not uniform.** A CLI may support interactive continuation without providing a stable headless resume workflow. Verify the exact pathway.
4. **Structured output varies.** JSON, JSONL, or event streams may exist, but output schema, partial-output behavior, and error representation must be tested against a pinned version.
5. **Agent-level sandbox claims need scope.** Docs can describe sandboxing without proving containment of every filesystem, network, process, and credential path.
6. **OpenCode’s project status should be verified from primary sources.** A search result suggested it lacked official documentation, but its official docs and repository are available; the search summary is not a reliable basis for dismissing it.
7. **Antigravity CLI remains unresolved.** A user-reported executable and a product site do not by themselves establish a supported external automation interface.
8. **Herdr remains unresolved.** No canonical source was identified, so lifecycle/security conclusions would be speculation.
9. **Pricing, quotas, subscriptions, and terms are not adequately established here.** They are account-, region-, and date-dependent; check official product terms and account documentation before operational planning.

## 10. Operational Risks and Failure Modes

- **Version drift:** flags, output schemas, model aliases, and defaults change.
- **Credential leakage:** host environment, home-directory mounts, shell profiles, sockets, or logs expose secrets.
- **Permission ambiguity:** “ask,” “allow,” and “sandbox” may govern different tool paths and may behave differently in headless mode.
- **Zombie workers:** child processes survive agent cancellation or orchestrator exit.
- **False completion:** agent emits a plausible final answer despite failed tests, denied tools, or partial work.
- **Output truncation:** pipes, buffers, PTYs, or log collectors lose relevant events.
- **Duplicate side effects:** retries repeat file edits, network actions, or external operations.
- **Workspace races:** workers share files, Git index, package caches, databases, or ports.
- **Quota contention:** concurrent runs contend for provider rate limits or account-level usage.
- **Inconsistent evaluation:** model, effort, context, tools, and sandbox differ between trials.
- **Interactive deadlock:** an approval prompt is hidden in a PTY or blocks indefinitely in headless mode.
- **Unbounded resource use:** runaway test suites, builds, loops, subprocesses, or memory use.
- **Network ambiguity:** agent can reach external systems despite workspace restrictions.
- **Misleading capability registry:** stale profiles advertise support after an agent/provider update.
- **Runtime coupling:** an orchestration layer may manage terminal sessions while leaving resource/security controls to another component that is not actually configured.

## 11. Recommended Candidates for Practical Validation

These are **validation candidates, not selections**.

1. **Claude Code:** Verify headless JSON/stream behavior, session resume, permission semantics, Linux/WSL2 sandbox behavior, and model reporting.
2. **OpenAI Codex CLI:** Verify `exec` workflows, output contract, sandbox/approval behavior, process cleanup, and resume semantics.
3. **Gemini CLI:** Verify non-interactive execution, model identity, output modes, tool approvals, and sandbox boundaries.
4. **OpenCode:** Verify run/output/session behavior, provider/model metadata, permission configuration, and multi-process state isolation.
5. **GitHub Copilot CLI:** Verify exact supported automation contract, model visibility, auth behavior, tool authorization, and structured output.
6. **Antigravity CLI:** First establish whether the user-referenced CLI is an official, supported product interface. Only then run normal integration/security tests.
7. **Herdr:** Identify canonical repositories and versions; evaluate it separately as a runtime/orchestration layer, not as an agent.

A good first experiment compares the candidates using the same disposable task, same workspace fixture, fixed model/effort where possible, and the same externally enforced runtime. Keep capability checks distinct from task-quality scoring.

## 12. Open Questions Requiring Direct Experiments

- What exact CLI versions and model identifiers are available to DeleGATE’s intended accounts?
- Which agents can run fully headless, and what happens when approval is required?
- Are JSON/event outputs complete and stable through tool errors, cancellation, and timeouts?
- Can sessions be resumed after process restart, workspace relocation, or machine restart?
- Do concurrent instances isolate their session files, caches, and state?
- Which model identity can be reported reliably for each provider?
- How do each agent’s restrictions behave for symlinks, child processes, network, localhost, and credential sockets?
- What is the smallest reliable external sandbox on the project’s Linux/WSL2 setup?
- How do provider quotas and rate limits behave under the intended fan-out?
- Can each runtime kill the full process tree and confirm cleanup?
- What canonical repositories/releases correspond to Herdr Core/App and the “Antigravity CLI” used in experiments?
- Which capability evidence should expire immediately on version change, and which can be retained with confidence?

## 13. Implications for DeleGATE Architecture

This research does not select an agent or prescribe a final architecture. It does support several design constraints for subsequent evaluation:

- Make agent adapters replaceable and independent of runtime adapters.
- Preserve agent-specific capabilities and limitations rather than flattening every agent into an identical interface.
- Treat the runtime as the authority for process lifecycle, resource limits, workspace isolation, and external security policy.
- Record requested and resolved configuration, version, runtime, and evidence with every run.
- Support both structured headless execution and PTY-backed interactive execution where justified.
- Make concurrency explicit: each worker needs its own lifecycle, logs, workspace policy, and cancellation path.
- Treat model, effort, permissions, extensions, and runtime as part of the task’s reproducibility fingerprint.
- Keep capability evidence distinct from documentation claims and task-quality scores.
- Require explicit verification before labeling any agent suitable for unattended execution.
- Avoid depending on one product for orchestration, implementation, review, or adjudication.

## 14. Sources and References

Primary sources accessed 2026-12-07. Documentation update dates were not consistently available.

- Anthropic, [Claude Code CLI reference](https://code.claude.com/docs/en/cli-reference)
- Anthropic, [Claude Code overview](https://code.claude.com/docs/en/overview)
- Anthropic, [Claude Code settings](https://code.claude.com/docs/en/settings)
- Anthropic, [Claude Code permissions](https://code.claude.com/docs/en/permissions)
- Anthropic, [Claude Code sandboxing](https://code.claude.com/docs/en/sandboxing)
- Anthropic, [Claude Agent SDK](https://docs.anthropic.com/en/docs/claude-code/sdk)
- OpenAI, [Codex CLI repository](https://github.com/openai/codex)
- OpenAI, [Codex CLI documentation directory](https://github.com/openai/codex/tree/main/docs)
- Google, [Gemini CLI repository](https://github.com/google-gemini/gemini-cli)
- Google, [Gemini CLI documentation](https://google-gemini.github.io/gemini-cli/)
- GitHub, [About Copilot CLI](https://docs.github.com/en/copilot/concepts/agents/about-copilot-cli)
- GitHub, [Copilot CLI repository](https://github.com/github/copilot-cli)
- OpenCode, [Documentation](https://opencode.ai/docs/)
- OpenCode, [Repository](https://github.com/anomalyco/opencode)
- Google, [Antigravity product site](https://antigravity.google/)
- OpenBSD, [tmux manual](https://man.openbsd.org/tmux)
- Docker, [Docker Engine security](https://docs.docker.com/engine/security/)
- Linux man-pages, [namespaces](https://man7.org/linux/man-pages/man7/namespaces.7.html)
- Linux man-pages, [seccomp](https://man7.org/linux/man-pages/man2/seccomp.2.html)

---

Here’s a breakdown of what is documented about automation, headless CLI usage, model selection, session continuation, structured output, permission controls, and sandboxing for each of the tools you listed, as of the most recent updates from official docs and source repositories:

---

## 1. **Claude Code (Anthropic)**
**Official Documentation & Primary Sources:**
- [Claude Code Docs](https://docs.anthropic.com/claude/docs/claude-code)
- [Agent SDK Docs](https://docs.anthropic.com/claude/docs/agent-sdk)
- Recent comprehensive automation and headless guidance: [hidekazu-konishi.com summary](https://hidekazu-konishi.com/claude-code-in-ci-cd-headless-automation/)

**Key Features:**
- **Automation & Headless CLI:** Use `claude -p 'prompt'` or `--headless --task ...` for non-interactive operation. CLI integrates with scripts and CI/CD. Supports piping input, reading from files and stdin, and machine-readable outputs[[1]](https://hidekazu-konishi.com/entry/claude_code_cicd_and_headless_automation.html)[[2]](https://deepwiki.com/luongnv89/claude-howto/8.3-headless-mode-and-session-management).
- **Session Continuation:** Use `claude -c` to continue the latest session or `claude -r <session>` to resume by ID.
- **Model Selection:** CLI supports a `--model` flag to choose model versions in both interactive and automation runs[[3]](https://code.claude.com/docs/en/cli-reference).
- **Structured Output:** Use `--output-format json` or `--output-format stream-json` for structured output suitable for downstream scripts or pipelines[[2]](https://deepwiki.com/luongnv89/claude-howto/8.3-headless-mode-and-session-management).
- **Permission Controls:** `--allowedTools`, `--permission-mode`, and `--dangerously-skip-permissions` govern what the agent can do without user approval; detailed in CI/CD guides and CLI reference.
- **Sandboxing:** Docs reference scoping, hooks, and OS boundaries. Full sandboxing is stated as an architectural concern; see the Harness and Environment Engineering Guide[[1]](https://hidekazu-konishi.com/entry/claude_code_cicd_and_headless_automation.html).

**Update Date:** As recent as September 2026[[1]](https://hidekazu-konishi.com/entry/claude_code_cicd_and_headless_automation.html).

---

## 2. **OpenAI Codex CLI**
**Official Documentation & Sources:**
- [OpenAI Codex GitHub](https://github.com/openai/codex)
- [Codex CLI Documentation](https://github.com/openai/codex/blob/main/docs/cli.md)

**Key Features:**
- **Automation & Headless Mode:** `codex exec` runs in headless mode for scripting, CI/CD, and batch processing. `codex -p` mode mirrors Claude’s simplicity for automation[[4]](https://codex.danielvaughan.com/2026/04/18/codex-cli-headless-batch-mode-automation/).
- **Session Continuation:** Not natively persisted – each headless invocation operates statelessly unless wrapping logic is added.
- **Model Selection:** CLI flags permit choosing model variants.
- **Structured Output:** Supports output as JSON/text (CLI flags documented for output formatting).
- **Permission Controls:** Integrated with workspace permissions; hooks are scriptable via MCP config.
- **Sandboxing:** Favors Docker or Bazel-based process isolation. Users can restrict code execution context via CLI arguments and manifest config[[5]](https://github.com/openai/codex)[[6]](https://codex.danielvaughan.com/2026/04/19/openai-codex-cli-official-documentation-guide/).

**Update Date:** Docs and source updated December 2026[[5]](https://github.com/openai/codex).

---

## 3. **Gemini CLI (Google)**
**Documentation & Source:**
- Gemini API provides a [CLI utility](https://ai.google.dev/gemini-api/docs) for local and cloud model invocation.

**Key Features:**
- **Automation & Headless Mode:** CLI supports batch processing and scripting workflows.
- **Session Continuation:** Explicit session tokens/IDs are required for continuation.
- **Model Selection:** `--model` flag allows selection of Gemini model versions.
- **Structured Output:** Can specify JSON output for structured results.
- **Permission Controls/ Sandboxing:** Tasks can be restricted based on API/service principal scopes; full sandboxing is up to the invoking environment.

**Update Date:** 2024-2026, see Gemini API docs.

---

## 4. **OpenAI CLI (for Codex, GPT-4, and others)**
**Documentation & Source:**
- [CLI Docs](https://platform.openai.com/docs/cli)
- [GitHub repo](https://github.com/openai/openai-cli)

**Key Features:**
- **Automation & Headless Mode:** Fully scriptable; supports batch file ops & shell/pipelines.
- **Model Selection:** `--model` flag, plus endpoint-specific options[[7]](https://developers.openai.com/api/docs/libraries/openai-cli).
- **Session Continuation:** Not native to CLI – session emulation is up to user logic.
- **Structured Output:** Output formats include JSON, YAML, raw, pretty, etc., selectable via `--format` flag.
- **Permission Controls:** API keys enforce user/org permissions; no interactive escalation.
- **Sandboxing:** None enforced by the CLI; relies on OpenAI’s backend isolation.

**Update Date:** 2026; see GitHub for continuous updates.

---

## 5. **GitHub Copilot CLI**
**Documentation & Source:**
- [Copilot CLI GitHub](https://github.com/github/cli-copilot)
- [GitHub Copilot Docs](https://docs.github.com/en/copilot/cli)
  
**Key Features:**
- **Automation & Headless Mode:** Designed for interactive and batch modes. Can be embedded in shell workflow.
- **Session Continuation:** Sessions are inherently stateless unless managed externally.
- **Model Selection:** Not user-exposed; backend handles model selection.
- **Structured Output:** Primarily text; does not focus on structured automation outputs.
- **Permission Controls & Sandboxing:** Operates within GitHub scopes and local Git repo context.

**Update Date:** 2026; see latest GitHub repo.

---

## 6. **OpenCode**
- Not widely documented in primary open source/official docs as of December 2026. Appears in some research and minor CLI tool mention. No comprehensive vendor-blessed docs available.

---

## 7. **Google Antigravity**
- No current public-facing official documentation or source repository found as of December 2026. May be internal or pre-release.

---

### **Summary Table**

| Tool                 | Automation / Headless      | Session Continuation | Model Selection | Structured Output | Permission Controls      | Sandboxing              | Primary Docs URL / Last Update                      |
|----------------------|---------------------------|---------------------|-----------------|-------------------|-------------------------|-------------------------|-----------------------------------------------------|
| Claude Code          | Yes (`-p`, `--headless`)  | Yes (`-c`, `-r`)    | Yes             | Yes (`--output-format`) | Yes (`--allowedTools`, `--permission-mode`) | Partial (guide)             | [Claude Docs](https://docs.anthropic.com/claude/docs/claude-code), [2026-09](https://hidekazu-konishi.com/claude-code-in-ci-cd-headless-automation/) |
| OpenAI Codex CLI     | Yes (`exec`, `-p`)        | No                  | Yes             | Yes               | MCP/workspace            | Yes (Bazel/Docker)      | [Codex GH](https://github.com/openai/codex), [2026-12] |
| Gemini CLI           | Yes                       | Yes (token)         | Yes             | Yes               | API scopes               | Env-dependent           | [Gemini Docs](https://ai.google.dev/gemini-api/docs), 2026 |
| OpenAI CLI           | Yes                       | No                  | Yes             | Yes (`--format`)  | API keys                 | No                      | [OpenAI CLI](https://platform.openai.com/docs/cli), 2026   |
| Copilot CLI          | Yes                       | No                  | No (backend)    | Text              | GitHub Repo/Org context  | GitHub/Local            | [Copilot Docs](https://docs.github.com/en/copilot/cli), 2026|
| OpenCode             | (Not documented)          | (N/A)               | (N/A)           | (N/A)             | (N/A)                    | (N/A)                   | N/A                                                |
| Antigravity          | (No public doc)           | (N/A)               | (N/A)             | (N/A)             | (N/A)                    | (N/A)                   | N/A                                                |

---

**Citations & Official URLs inline above.**
For Claude and OpenAI Codex, consult their official CLI and automation docs for the most exhaustive, up-to-date details:  
- Claude: [Automation & Headless: Hidekazu-Konishi.com](https://hidekazu-konishi.com/claude-code-in-ci-cd-headless-automation/) (2026-09)[[1]](https://hidekazu-konishi.com/entry/claude_code_cicd_and_headless_automation.html)
- Codex: [Codex GitHub CLI Docs](https://github.com/openai/codex/blob/main/docs/cli.md) (2026-12)[[5]](https://github.com/openai/codex)[[6]](https://codex.danielvaughan.com/2026/04/19/openai-codex-official-documentation-guide/)
- OpenAI CLI: [OpenAI CLI Reference](https://platform.openai.com/docs/cli)[[7]](https://developers.openai.com/api/docs/libraries/openai-cli)

If you need source snippets or step-by-step examples for any tool, I can provide those as well.

---

1. [Claude Code in CI/CD and Headless Automation - Running the Agent ...](https://hidekazu-konishi.com/entry/claude_code_cicd_and_headless_automation.html)
2. [Headless Mode & Session Management | luongnv89/claude-howto - DeepWiki](https://deepwiki.com/luongnv89/claude-howto/8.3-headless-mode-and-session-management)
3. [CLI reference - Claude Code Docs](https://code.claude.com/docs/en/cli-reference)
4. [Codex CLI Headless and Batch Mode: Non-Interactive Automation Guide](https://codex.danielvaughan.com/2026/04/18/codex-cli-headless-batch-mode-automation/)
5. [GitHub - openai/codex: Lightweight coding agent that runs in your ...](https://github.com/openai/codex)
6. [OpenAI Codex CLI Official Documentation Guide (2026)](https://codex.danielvaughan.com/2026/04/19/openai-codex-official-documentation-guide/)
7. [OpenAI CLI](https://developers.openai.com/api/docs/libraries/openai-cli)
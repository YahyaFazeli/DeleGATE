# DeleGATE — Track A: Agent & Runtime Ecosystem

**File:** `docs/research/phase-1/external/track-a-agent-runtime/agent-01.md`  
**Research date / access date:** 2026-12-07  
**Status:** External research; no DeleGATE repository access, implementation, installation, or configuration performed.

> **Temporal note.** Agent CLIs and their model catalogs, flags, policies, and quotas change rapidly. This report records the public documentation and source material retrieved on 2026-12-07. Documentation pages without a visible publication date are marked “undated; accessed 2026-12-07”. A CLI's current `--help`, version output, effective configuration, and live provider response must be rechecked at validation time.

---

## 1. Executive Summary

### 1.1 Main findings

1. **Agent adapters and runtime adapters should be separate concerns.** Coding agents own model interaction, agent tools, conversation semantics, and agent-specific permission decisions. A runtime owns process creation, PTY/stdin/stdout, cancellation, timeouts, resource isolation, filesystem mounts, network policy, and lifecycle observation. Herdr Core is an example of a terminal/process runtime, not a replacement for the coding agent it hosts.
2. **Headless interfaces are now available across several major candidates, but they are not equivalent.** Codex `exec`, Gemini CLI `-p`, Antigravity `agy -p`, OpenCode `run`, and Copilot CLI programmatic invocation provide non-TUI paths. Their output envelopes, session semantics, permission handling, and exit-code meanings differ materially.
3. **Antigravity CLI currently documents an unusually complete automation surface.** It describes JSON and streaming JSON output, schema-constrained output, usage statistics, conversation IDs, resumption, stream input, effort/model/agent selection, and a headless permission policy. A critical trap: a permission request denied because no human is available can be soft-denied while the process still exits successfully. A zero exit code alone is therefore not a sufficient success signal.
4. **Codex CLI has a strong script/CI interface and explicit sandbox modes.** `codex exec --json` emits JSONL events; `--output-schema` and `--output-last-message` support downstream integration; `exec resume` and `exec fork` support session continuation and branching. `read-only`, `workspace-write`, and `danger-full-access` are materially different. `--yolo` explicitly bypasses approvals and sandboxing and should not be used as a substitute for an external security boundary.
5. **Gemini CLI and GitHub Copilot CLI expose useful machine-readable workflows, but unattended permission behavior requires careful interpretation.** Gemini CLI documents JSON/stream-JSON, session resumption, sandboxing, and quota tiers. Copilot documents allow/deny tool controls, assisted approval, and sandbox options; its `--allow-all`/`--yolo` is a broad grant rather than a narrowly scoped automation policy.
6. **OpenCode is a multi-provider candidate with a practical automation command.** `opencode run --format json`, explicit model/provider IDs, session continuation, session export, and configurable tool permissions are documented. Its shell tool still executes with the host user's filesystem, process, and network authority unless an external sandbox constrains it.
7. **Claude Code remains an important candidate, but it should not be assumed to be a required orchestrator.** It has CLI automation, session, model/effort, permission, hooks, MCP, and sandbox capabilities. The exact CLI reference and policy semantics must be pinned to the installed release and validated. Interactive behavior must not be extrapolated to print/headless mode.
8. **Herdr Core is primarily a persistent terminal runtime.** Its value is detach/reattach, multi-pane worker management, agent-to-agent prompting, and a CLI/socket interface. It does not by itself provide container-grade filesystem/network isolation or normalize the internal semantics of each hosted agent.
9. **tmux and direct subprocesses remain credible baseline runtimes.** Direct subprocess execution gives the orchestrator the cleanest control over argv, environment, streams, exit status, signals, and timeouts for headless agents. tmux is useful for interactive PTYs and operator takeover, but terminal scraping is less reliable than structured CLI output or a protocol.
10. **Containers are an execution boundary, not a complete security guarantee.** A carefully configured container can provide separate namespaces, read-only root filesystem, restricted mounts, dropped capabilities, and network isolation. Mounting the host Docker socket or broad host directories can undo those protections. Rootless Docker reduces daemon privilege but does not make an unsafe mount safe.
11. **Capability profiles must be evidence-backed and configuration-scoped.** “Supports JSON output” is a documented feature; “reliably produces parseable JSON in CI” is an operational observation; “writes production-quality backend code” is a task-quality claim requiring repeated benchmark evidence. These must not be collapsed into one boolean.
12. **No candidate should be approved for unattended execution based solely on its own permission mode.** Use an external OS/container/VM boundary, least-privilege credentials, isolated workspaces, explicit network policy, and orchestrator-side deadlines and process supervision.

### 1.2 Candidate posture (not a winner selection)

| Candidate | Integration posture | Main strengths | Main concerns / validation blockers |
|---|---|---|---|
| Claude Code | High potential; validate pinned release | Mature coding workflow, subagents/hooks/MCP, permissions and sandbox features | Headless output/session semantics and effective policy must be tested per version |
| OpenAI Codex CLI | High | `exec`, JSONL, schema output, resume/fork, explicit sandbox modes | Model/effort and auth entitlements vary; sandbox semantics are OS/version-dependent |
| Gemini CLI | High | Headless JSON/stream-JSON, session resume, model catalog, sandbox | Quotas vary by auth path; YOLO and plan-mode transitions need explicit policy tests |
| Antigravity CLI | High, subject to release validation | Rich headless protocol, usage metadata, schema output, stream input, effort/model/agent flags | Soft-denied actions may coexist with success exit; cached auth; terminal sandbox dependency for auto mode |
| OpenCode | High | Multi-provider, `run`, JSON output, session APIs/exports, granular tool permissions | Host-authority shell; provider/model catalog and config precedence; `auto` permissions need testing |
| GitHub Copilot CLI | Medium–high | Programmatic mode, tool allow/deny, assisted approval, URL/path controls | GitHub plan/org policy and BYOK differences; broad allow flags; quota accounting is provider-specific |
| Aider | Medium | Scriptable CLI, broad model/provider support, git-centric editing, architect/editor mode | Less of a general agent runtime; session/event protocol and permission isolation are limited |
| Goose | Medium | Extensible agent with CLI/headless usage and MCP/tool integrations | Validate exact current automation/session and security surface before relying on it |
| ACP-compatible agents | Potentially high | Protocol abstraction for session lifecycle and updates | Support is agent-specific; ACP does not automatically standardize sandboxing or quality |

### 1.3 Central implication

DeleGATE should treat the agent as a replaceable capability endpoint and the runtime as an independently replaceable execution substrate. It should preserve native agent capabilities rather than forcing every agent into the lowest common denominator, while providing a normalized outer lifecycle and evidence record.

---

## 2. Research Methodology and Source Quality

### 2.1 Method

Research used current web access on 2026-12-07. Priority was given to official vendor documentation, official repositories, source schemas, and protocol/runtime documentation. Community comparisons were not used to substantiate security or CLI behavior.

Every important statement below is classified as:

- **Documented:** Explicitly described in official documentation or source.
- **Source-confirmed:** Visible in official source code, schema, or protocol definition.
- **Observed/reported:** Maintainer or third-party report; not independently reproduced here.
- **Inferred:** Reasonable integration implication, but not a vendor guarantee.
- **Unknown:** Public material retrieved did not establish the behavior.

This was a documentation investigation, not a live execution benchmark. No agent CLI was installed or run, no authentication was attempted, and no sandbox escape tests were performed. Thus, command examples are documentation-derived, not execution-verified in this environment.

### 2.2 Source-quality caveats

- Official documentation can be updated in place without preserving historical semantics. Store retrieval date, release version, and ideally a content hash.
- Source repository `main` branches are mutable. A reproducible evaluation must pin a release tag or commit.
- Marketing pages establish product intent, not security guarantees.
- A CLI may have different capabilities in interactive, headless, CI, and streaming modes.
- Provider quotas and subscription entitlements are account-, region-, organization-, and time-dependent. Treat published quota tables as snapshots, not contractual availability.
- Third-party comparisons are useful for discovering candidates but not for selecting a coding agent without reproducing the benchmark.

### 2.3 High-value primary sources consulted

| Subject | Primary source | What it establishes | Publication/update |
|---|---|---|---|
| Codex CLI | [Codex CLI command-line reference](https://learn.chatgpt.com/docs/cli/reference) | `exec`, JSONL, schema output, resume/fork, sandbox flags | Undated; accessed 2026-12-07 |
| Codex implementation | [Codex CLI shared options](https://github.com/openai/codex/blob/main/codex-rs/utils/cli/src/shared_options.rs), [config schema](https://github.com/openai/codex/blob/main/codex-rs/core/config.schema.json) | Actual CLI flags and approval/sandbox configuration schema | Mutable `main`; accessed 2026-12-07 |
| Gemini CLI | [Headless mode](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/headless.md), [session management](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/session-management.md) | JSON/stream JSON, exit codes, sessions and retention | Mutable `main`; accessed 2026-12-07 |
| Gemini quotas | [Quota and pricing](https://github.com/google-gemini/gemini-cli/blob/main/docs/resources/quota-and-pricing.md) | Authentication-dependent request quotas | Mutable `main`; accessed 2026-12-07 |
| Antigravity | [Headless mode](https://antigravity.google/docs/cli/headless/), [CLI reference](https://antigravity.google/docs/cli/reference/) | Invocation, JSON, streaming, session, usage, permission behavior | Undated; accessed 2026-12-07 |
| OpenCode | [CLI commands](https://opencode.ai/docs/cli/commands/), [models](https://opencode.ai/docs/models/), [permissions](https://opencode.ai/docs/permissions) | Run command, session handling, provider/model selection, permissions | Undated; accessed 2026-12-07 |
| Copilot CLI | [Programmatic reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference), [tool permissions](https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/allowing-tools) | Headless invocation, approval modes, allow/deny controls | Undated; accessed 2026-12-07 |
| Herdr Core | [herdr-core repository](https://github.com/herdrdev/herdr-core), [Herdr Core overview](https://herdr.dev/core/) | Persistent terminal runtime, platform support, CLI role | Repository mutable; accessed 2026-12-07 |
| Herdr | [Herdr repository](https://github.com/herdrdev/herdr) | Pane lifecycle, agent-native interactions, remote machines, session restoration claims | Repository mutable; accessed 2026-12-07 |
| tmux | [tmux manual](https://man7.org/linux/man-pages/man1/tmux.1.html) | Control mode, pane output, input injection, lifecycle primitives | Man page crawled 2026; accessed 2026-12-07 |
| Docker | [docker run reference](https://docs.docker.com/reference/cli/docker/container/run/), [rootless mode](https://docs.docker.com/engine/security/rootless/) | Container flags, read-only rootfs, namespaces and rootless mode | Undated; accessed 2026-12-07 |
| ACP | [ACP initialization protocol](https://github.com/agentclientprotocol/agent-client-protocol/blob/main/docs/protocol/v2/initialization.mdx) | Negotiated agent/session capabilities | Mutable `main`; accessed 2026-12-07 |
| MCP security | [MCP authorization security considerations](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/authorization/security-considerations.mdx) | Token audience binding, token handling, confused deputy | Specification dated 2026-07-28; accessed 2026-12-07 |

---

## 3. Agent and Model Capability Matrix

### 3.1 Summary matrix

Legend: **Yes** = documented support; **Partial** = available with limitations or version/configuration dependency; **Unknown** = not established by the sources reviewed. “Model identity” means the CLI can report or select an identity; it does not guarantee that the provider never aliases, routes, or updates a model behind a stable label.

| Agent | Model selection / identity | Effort control | Headless invocation | Structured output | Session continuation | Concurrent instances | Usage reporting |
|---|---|---|---|---|---|---|---|
| Claude Code | Yes; exact model flags/catalog release-dependent | Yes, effort controls documented | Yes (`-p` / print mode) | JSON output formats documented; schema support release-dependent | Yes; session IDs/resume options | Yes at process level; provider concurrency limits apply | `/cost` and usage surfaces; machine API details need validation |
| Codex CLI | Yes, config/profile/model selection | Yes, reasoning effort config/flags | Yes (`codex exec`) | JSONL events; final schema/output file | Yes (`exec resume`, `fork`) | Yes, separate processes/threads | Token/event data; billing/plan quota not equivalent to CLI usage |
| Gemini CLI | Yes, model config/catalog | Model-dependent controls; exact effort flags vary | Yes (`gemini -p`) | JSON and stream-JSON | Yes (`--resume`) | Yes, separate processes | Headless stats include token/latency; auth quotas separate |
| Antigravity CLI | Yes (`--model`, `/model`) | Yes (`--effort`) | Yes (`agy -p`) | JSON, stream-JSON, JSON Schema | Yes (`--continue`, `--conversation`) | Yes, separate processes; shared account limits | Token usage and duration in result |
| OpenCode | Yes (`provider/model`, `opencode models`) | Provider/model dependent; not a universal effort control established here | Yes (`opencode run`) | JSON/NDJSON format | Yes (`--continue`, `--session`) | Yes, separate sessions/processes | Provider/model usage visibility varies |
| Copilot CLI | Yes, model options depend on current release and plan/BYOK | Not established as uniform | Yes, `-p`/programmatic | Output modes and SDK interfaces; exact event schema validate | Session/history behavior exists; external continuation contract validate | Yes, separate processes; account throttles apply | Provider/account dependent; do not infer billing from local output |
| Aider | Yes (`--model`, editor model) | Model-specific/provider-specific | Yes (`--message`/`-m`) | Text/logging; no universal event protocol established | Chat history options; validate exact unattended resume contract | Yes, independent processes | Model/token/cost reporting available in some modes |
| Goose | Provider/model configurable | Provider-dependent | CLI/headless usage exists; pin exact docs/version | Output protocol must be validated | Session support exists; exact CLI semantics validate | Yes, independent processes | Provider-dependent |

### 3.2 Candidate details

#### Claude Code

**Known**
- Claude Code supports terminal-based coding workflows, print/headless invocation, configurable models and effort levels, permission modes, hooks, MCP, and subagents.
- Official Claude material describes effort selection through `--effort`, `/effort`, settings (`effortLevel`), and `CLAUDE_CODE_EFFORT_LEVEL`; levels depend on model/release. [Effort-level guide](https://academy.claude.com/tutorials/choosing-the-right-effort-level-in-claude-code), accessed 2026-12-07.
- Security documentation describes manual/read-only starting behavior, accept-edits behavior, sandboxed Bash, and the difference between workspace path prompts and OS-level sandboxing. [Security guide](https://code.claude.com/docs/en/security), accessed 2026-12-07.
- Claude Code is a reasonable interactive worker and orchestrator candidate, but not a required system dependency.

**Unknown / not established in this retrieval**
- Exact current flag matrix for JSON output, session resume, model identity reporting, and usage export in the installed release.
- Whether every interactive tool, hook, subagent, MCP server, and permission flow behaves identically in print mode.
- Exact quota and cost reporting available to an external process across subscription and API authentication.

**Must experimentally verify**
- `claude --version`, `claude --help`, and `claude -p` output contract on the pinned version.
- Stable machine-readable event parsing, session ID extraction, resume/fork semantics, exit codes, cancellation, and partial-result behavior.
- Whether a configured sandbox actually blocks writes/network/process operations outside the intended scope on the target Linux/WSL2 host.
- Model and effort requested versus model/effort actually used, including fallback behavior.

**Unattended disqualifiers**
- Any required tool action that blocks for a human and has no safe bounded policy.
- A permission mode that silently grants broad host authority.
- No reliable completion signal or inability to distinguish a complete task from a denied tool call.
- Credentials inherited by the process that are broader than the worker's task needs.

**Integration view:** medium-to-high feasibility, conditional on release-pinned protocol and sandbox validation. Keep Claude Code behind an adapter; do not encode Claude-specific subagent semantics into the core task model.

#### OpenAI Codex CLI

**Known**
- `codex exec` is documented for scripted and CI runs. `--json` emits newline-delimited JSON events; `--output-schema` constrains the final response; `--output-last-message` writes the final message to a file.
- `codex exec resume [SESSION_ID]` resumes an execution session; `codex exec fork <SESSION_ID>` creates a branch/fork. `--worktree` creates a managed Git worktree for supported new/forked local runs.
- Sandbox choices include `read-only`, `workspace-write`, and `danger-full-access`. `--dangerously-bypass-approvals-and-sandbox` / `--yolo` bypasses both approval prompts and sandboxing. The command reference explicitly marks this as dangerous. [CLI reference](https://learn.chatgpt.com/docs/cli/reference), accessed 2026-12-07.
- The source CLI options define `--approve-for-me` as automatic approval review using on-request approvals and workspace-write sandbox; it conflicts with explicit sandbox and yolo flags. [Source](https://github.com/openai/codex/blob/main/codex-rs/utils/cli/src/shared_options.rs), accessed 2026-12-07.
- Config schema includes approval policy and reasoning effort fields. [Config schema](https://github.com/openai/codex/blob/main/codex-rs/core/config.schema.json), accessed 2026-12-07.

**Unknown**
- Exact model availability and reasoning-effort levels for each account and provider at execution time.
- Subscription quotas, concurrent request caps, and billing attribution across ChatGPT-authenticated and API/provider configurations.
- Whether every platform build provides equivalent OS sandbox enforcement. Source notes describe platform-dependent sandbox behavior; do not assume parity.

**Must experimentally verify**
- Parse JSONL events across normal completion, tool denial, rate limit, crash, SIGTERM, and network loss.
- Verify that final status, process exit code, and final assistant message agree.
- Test `read-only` and `workspace-write` using adversarial probes for writes outside the workspace, symlink traversal, network egress, child processes, and credential reads.
- Test `exec resume`, `fork`, and worktree behavior with concurrent workers and conflicting branch operations.

**Unattended disqualifiers**
- Any invocation using `--yolo` without a separately enforced sandbox.
- Sandbox unavailable or degraded on the target host.
- Model fallback or provider switching not captured in run metadata.
- Session resume selecting an unintended thread due to implicit `--last`/cwd selection.

**Integration view:** high feasibility. Its CLI surface is among the clearest for external orchestration, but the outer runtime must still own hard isolation.

#### Google Gemini CLI

**Known**
- Headless mode is activated with `-p`/`--prompt` or non-TTY execution. `--output-format json` returns response and statistics; `stream-json` emits events including initialization/session metadata, messages, tool use/results, errors, and final result. [Headless reference](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/headless.md), accessed 2026-12-07.
- Exit codes documented include success, general error/API failure, input error, and turn-limit exceeded.
- Sessions can be resumed by latest, index, or UUID with `--resume`; default retention is 30 days and configurable. [Session management](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/session-management.md), accessed 2026-12-07.
- Configuration documents `--sandbox` and `--yolo`; YOLO auto-approves all tool calls. [Configuration reference](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/configuration.md), accessed 2026-12-07.
- Authentication paths include Google account, Gemini API key, and Vertex AI. [Authentication](https://github.com/google-gemini/gemini-cli/blob/main/docs/get-started/authentication.mdx), accessed 2026-12-07.
- Quota depends on authentication. The current published table lists different daily request ceilings for individual Google login, Google AI subscriptions, API-key free/paid tiers, and Vertex AI; per-minute limits and demand conditions also apply. [Quota/pricing](https://github.com/google-gemini/gemini-cli/blob/main/docs/resources/quota-and-pricing.md), accessed 2026-12-07.

**Unknown**
- Stable reasoning-effort semantics across all model families.
- Exact model identity when Google routes a generic/default model label.
- Whether sandbox behavior is equivalent across Linux, macOS, Windows, and WSL2.

**Must experimentally verify**
- `--model` selection and reported effective model in JSON events.
- Tool policy under default, sandbox, plan, and YOLO modes.
- Session retention and resume under concurrent invocations.
- Quota exhaustion, retry/backoff, and rate-limit event shapes.

**Unattended disqualifiers**
- Using YOLO without external isolation.
- Reliance on a Google account interactive login that expires or requires browser reauthentication during CI.
- Daily quota exhaustion without a predictable fallback policy.

**Integration view:** high feasibility for headless work and useful evaluation telemetry; isolate provider auth and quota accounting from the agent adapter.

#### Google Antigravity CLI

**Known**
- `agy -p` runs one non-interactive prompt and exits. Output can be text, one JSON envelope, or streaming JSON. The JSON result includes `conversation_id`, `status`, response, duration, turn count, and usage including input/output/thinking/cache/total tokens.
- `--json-schema` can enforce structured output and expose `structured_output`.
- `--continue` or `--conversation <id>` resumes a conversation. `--input-format stream-json` plus `--output-format stream-json` supports a long-lived process receiving multiple turns over stdin.
- CLI flags include `--model`, `--effort`, `--agent`, `--mode`, `--sandbox`, `--print-timeout`, and permission bypass. [Headless documentation](https://antigravity.google/docs/cli/headless/), accessed 2026-12-07.
- `agy models`, `/model`, and settings support model discovery/selection; the model label is saved in settings and can fall back to default with a warning if no longer available. [CLI reference](https://antigravity.google/docs/cli/reference/), [settings](https://antigravity.google/docs/cli-settings/), accessed 2026-12-07.
- In headless mode, unapproved actions can be soft-denied; the run may continue and exit 0 while emitting a notice to stderr. This is a material integration hazard.
- `auto` mode availability is version/platform/account dependent and requires terminal sandbox; it is unavailable for some business/enterprise account classes. [CLI reference](https://antigravity.google/docs/cli/reference/), accessed 2026-12-07.

**Unknown**
- Whether all reported usage is billable usage and how it maps to subscription entitlements.
- Stability guarantees for event names and schema across CLI releases.
- Full security properties and escape resistance of the terminal sandbox.

**Must experimentally verify**
- Parse `status`, `error`, exit code, stderr permission notices, and final event together.
- Pin `--mode` in CI; never rely on defaults that can change by version.
- Confirm the actual model and effort used, including unavailable-model fallback.
- Exercise `--print-timeout`, cancellation, malformed stream input, and session continuation.

**Unattended disqualifiers**
- Treating exit code 0 as proof that all requested tool actions completed.
- `--dangerously-skip-permissions` without external isolation.
- Headless mode with an interactive-only auth setup or expired cached credentials.
- `auto` mode unavailable on the target OS/account.

**Integration view:** high technical feasibility and excellent telemetry surface, with a specific need for denial-aware completion adjudication.

#### OpenCode

**Known**
- `opencode run "<prompt>"` runs without opening the full-screen TUI. `--format json` provides NDJSON-style output; `--model provider/model`, `--agent`, `--continue`, `--session`, and `--auto` are documented. Session list/export/import/delete commands are also documented. [CLI commands](https://opencode.ai/docs/cli/commands/), accessed 2026-12-07.
- Model catalog is built from models.dev, provider integrations, and local configuration; `opencode models` lists available models. The chosen model is scoped to the session, while provider availability and credentials are project-specific. [Models](https://opencode.ai/docs/models/), accessed 2026-12-07.
- Permission rules can be configured by tool, including read, edit, bash, task/subagent, skill, webfetch, websearch, and external directory. [Permissions](https://opencode.ai/docs/permissions), accessed 2026-12-07.
- The shell tool has the host user's filesystem, process, and network authority unless constrained externally; path pattern scanning is not a substitute for OS enforcement.

**Unknown**
- Universal reasoning-effort control across provider/model combinations.
- Consistency of usage reporting and billing data across providers.
- Whether permission rules cover every path a compound shell command or child process can touch.

**Must experimentally verify**
- JSON event stability and process exit behavior.
- Per-tool allow/deny rules with shell command composition, symlinks, absolute paths, and child processes.
- Provider/model identity and model fallback behavior.
- Session export sanitization and secrets in transcript/tool results.

**Unattended disqualifiers**
- `--auto` combined with host authority and no external sandbox.
- Provider credentials stored in a workspace or exposed to child processes.
- No robust way to detect partial completion or tool denials.

**Integration view:** high feasibility, particularly for model/provider flexibility. External isolation remains mandatory for untrusted code.

#### GitHub Copilot CLI

**Known**
- Copilot CLI supports programmatic invocation and is available across Copilot plans subject to organizational policy. Authentication can use GitHub OAuth/device flow, BYOK, or supported Microsoft Entra scenarios; BYOK alone does not provide all GitHub-hosted features. [Authentication](https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/authenticate-copilot-cli), accessed 2026-12-07.
- `--available-tools` limits the tools visible to the model; `--excluded-tools` removes tools; `--allow-tool` and `--deny-tool` govern tool approvals. Deny rules take precedence. [Tool permissions](https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/allowing-tools), accessed 2026-12-07.
- In unattended use, `--assisted-approval` is a middle ground: eligible requests can be reviewed automatically; requests still requiring a human are denied and the reason returned to the model. `--allow-all-tools` grants broad tool permissions. `--allow-all`/`--yolo` additionally grants all paths and URLs. [Programmatic reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference), accessed 2026-12-07.
- CLI auto-update can be pinned/disabled using documented configuration to avoid an unreviewed CLI change in automation.

**Unknown**
- Complete cross-provider model identity and effort reporting.
- Exact session resumption protocol and machine-readable event stability for all current CLI releases.
- Cost attribution where Copilot plan allowances and BYOK are mixed.

**Must experimentally verify**
- Org policy enforcement in a managed account.
- Tool allow/deny precedence and path/URL restrictions.
- Headless output schema, failure codes, rate-limit response, and auth renewal.
- Whether assisted approval can deny safely without returning a misleading success.

**Unattended disqualifiers**
- `--allow-all` in a host environment.
- Organization policy can silently change tool availability.
- No stable API/event contract for lifecycle or model usage required by the orchestrator.

**Integration view:** medium-to-high feasibility; strong permission vocabulary, but account policy and feature availability need preflight discovery.

#### Aider

**Known**
- Aider is a terminal pair-programming tool with model selection and provider integration. Architect mode sends the task to an architect model and then an editor model, explicitly trading additional requests/cost for a specialized plan-to-edit workflow. [Modes](https://aider.chat/docs/usage/modes.html), accessed 2026-12-07.
- It can be used non-interactively through message/CLI options and integrates with Git-centric workflows.

**Unknown**
- A stable structured event protocol equivalent to the richer JSONL interfaces above.
- Robust external session lifecycle API and cancellation semantics.
- Fine-grained enforceable permission controls for filesystem, process, and network.

**Must experimentally verify**
- Exact headless command behavior, output capture, and exit codes for the pinned release.
- Model/provider reporting and token/cost metadata.
- Whether repository map, Git integration, and auto-commit options create concurrency hazards.
- Safety under a read-only mount and isolated shell runtime.

**Unattended disqualifiers**
- Dependence on interactive prompts or output scraping for completion.
- Unbounded shell authority without external sandbox.
- Git mutations shared with other agents.

**Integration view:** useful as a specialist coding candidate; less compelling as the sole universal automation contract.

#### Goose

**Known**
- Goose is an extensible coding/agent assistant with CLI and MCP/tool integrations; official repository and documentation describe automation-oriented use.
- Provider and model configuration are not intrinsically tied to one foundation model.

**Unknown**
- Exact current headless invocation, event schema, session resume, and usage fields were not sufficiently established by the primary-source retrieval for this report.
- Whether its permission model can enforce workspace, network, and command restrictions without a sandbox.

**Must experimentally verify**
- Current CLI reference and release-specific flags.
- Structured output, exit codes, session lifecycle, auth refresh, and parallel-run behavior.
- MCP server isolation and credential propagation.

**Unattended disqualifiers**
- Missing stable automation contract or unclear completion semantics.
- Tool access is broader than external runtime policy.

**Integration view:** keep on the candidate list; do not promote to production automation until protocol and isolation evidence are available.

### 3.3 Model identity and reasoning effort

A robust system must distinguish at least four values:

1. **Requested model ID** — what DeleGATE asked the CLI to use.
2. **CLI-resolved model ID** — what the CLI says it selected.
3. **Provider-reported effective model** — what the service reports, if exposed.
4. **Observed model behavior** — not identity; quality tests cannot prove the exact weights.

Likewise, effort is not a universal scale. A `high` value in one CLI may not mean the same thing as `high` in another; some providers expose reasoning tokens, others expose a heuristic effort setting, and some do not expose effort at all. Store the native value and its namespace, not only a normalized ordinal.

---

## 4. Permission and Security Capability Matrix

### 4.1 Agent-side controls

| Agent | Read-only / edit control | Command control | Network control | Approval / unattended behavior | Security interpretation |
|---|---|---|---|---|---|
| Claude Code | Manual mode begins read-only; accept-edits approves certain edits | Permission rules; sandboxed Bash | Sandbox can isolate network depending on configuration | Manual prompts; auto modes differ | Path boundary is partly approval policy; approved shell commands can exceed path scope unless OS sandbox active |
| Codex | `read-only`, `workspace-write`, `danger-full-access` | Approval policy and command sandbox | Read-only blocks network in documented implementation; exact platform validation needed | `--approve-for-me` review; `--yolo` bypasses both | Strongest explicit built-in sandbox vocabulary in this set, but external isolation still prudent |
| Gemini CLI | Tool permissions and sandbox mode | Tool approval / YOLO | Sandbox dependent | Non-interactive mode follows policy; YOLO approves all tools | Must verify sandbox implementation and OS behavior |
| Antigravity | Permission rules for file writes and commands | Allow rules for command patterns; skip-permissions bypass | Terminal sandbox; policy may control tools | Headless soft-denies unapproved actions | Exit 0 can coexist with denied actions; no prompt does not mean action succeeded |
| OpenCode | `read`, `edit`, `external_directory` rules | `bash` tool rules | `webfetch`/`websearch` tool permissions; shell itself has host network | `prompt` or `autoaccept` | Agent policy is not a host security boundary |
| Copilot | Tool and path allow/deny | `--available-tools`, `--allow-tool`, `--deny-tool` | URL allow/deny | Assisted approval or broad allow flags | Fine-grained model tool exposure helps, but shell execution still needs sandbox |
| Aider | Git/file editing model | Tool/shell controls limited relative to general agent frameworks | No universal hard network policy | CLI automation possible | External runtime must enforce all meaningful isolation |
| Goose | Tool/MCP permission configuration varies | Tool-based | MCP/provider dependent | Must validate | Treat as untrusted until verified |

### 4.2 What each layer actually controls

| Control | What it can enforce | What it does not prove |
|---|---|---|
| Prompt instructions / system prompt | Model intent and preferred behavior | No prevention of filesystem, network, process, or credential access |
| Agent tool allow/deny | Prevents use of excluded agent tools when enforcement is correct | Does not constrain arbitrary child processes or code launched by an allowed shell tool |
| Workspace path policy | Can gate agent-mediated file tools outside a path | Does not necessarily constrain shell commands, symlinks, subprocesses, or direct OS APIs |
| Git worktree | Isolates a working tree and makes parallel branches manageable | Does not isolate OS user, credentials, network, processes, or shared services |
| PTY / tmux / Herdr pane | Controls terminal interaction and captures terminal output | No filesystem/network/process isolation |
| Container namespaces + mount policy | Can isolate filesystem, process, user, and network views | Misconfigured mounts, privileged mode, host socket, kernel vulnerabilities, and shared credentials remain risks |
| VM / microVM | Stronger kernel and host separation than ordinary process isolation | Still requires network, identity, secret, and resource controls |
| Provider-side policy | Can limit account/model access and enforce organization restrictions | Does not isolate the local machine or prevent local credential theft |

### 4.3 Security conclusions

- **Read-only must be tested as a property, not inferred from a mode name.** Run probes that attempt writes through agent file tools, shell commands, symlinks, temporary paths, Git metadata, and subprocesses. Verify rejection at the OS boundary.
- **Workspace-scoped write is not workspace-scoped execution.** A shell command can read `$HOME`, inspect environment variables, launch subprocesses, connect to the network, or use credentials unless separately constrained.
- **Network denial is particularly important.** A coding agent can exfiltrate source or credentials through HTTP, DNS, package managers, Git remotes, or an MCP server. An agent's “web tool disabled” setting does not imply host network isolation.
- **Credentials must not be ambient.** A process inherits environment variables and may access user credential stores, SSH agents, cloud CLI tokens, Docker sockets, Git credential helpers, and mounted home directories. Use short-lived, per-worker credentials and explicit environment allowlists.
- **Approval reduction is not the security objective.** Bounded unattended execution should use narrow allow rules plus external sandboxing. Blanket approval modes merely remove friction; they do not reduce authority.
- **Concurrent agents create shared-state risks.** Shared worktrees, shared package caches, common `.git` directories, local databases, dev servers, browser profiles, and credentials can cause cross-worker interference or disclosure. Use one workspace and identity boundary per worker unless the shared resource is intentionally coordinated.

### 4.4 Recommended external boundary for validation

For untrusted or autonomous workers, a Linux container or VM should be configured with:
- Non-root UID/GID; rootless runtime where feasible.
- Read-only root filesystem.
- Explicit writable mount only for that worker's workspace and temporary scratch.
- No host home directory, SSH agent, Docker socket, or broad credential mounts.
- Drop Linux capabilities; no privileged mode.
- PID and resource limits; CPU/memory/disk quotas.
- Network disabled by default, or allowlisted egress through a controlled proxy.
- Separate ephemeral credentials per worker and task.
- Explicit process tree cancellation and cleanup.
- Audit logs for filesystem, process, network, and tool activity where feasible.

Docker documents `--read-only`, mounts, network, PID, security options, and capability controls. [Docker run reference](https://docs.docker.com/reference/cli/docker/container/run/), accessed 2026-12-07. Rootless Docker runs daemon and containers in a user namespace and reduces daemon privilege, but has compatibility and networking constraints. [Rootless mode](https://docs.docker.com/engine/security/rootless/), accessed 2026-12-07.

---

## 5. Runtime and Orchestration Comparison

### 5.1 Runtime matrix

| Runtime | Process lifecycle | Interactive PTY | Headless output | Parallel workers | Isolation | Best fit |
|---|---|---|---|---|---|---|
| Direct subprocess | Excellent: PID, exit code, signals, pipes, timeout | Possible with PTY library; not native in basic pipes | Excellent | Excellent | None by itself | Default for agents with reliable headless mode |
| tmux | Persistent sessions/panes; detach/attach | Excellent | Possible, but terminal-oriented | Excellent | None | Interactive operator control and legacy CLIs |
| Herdr Core | Persistent terminal process management; detach/reattach | Excellent | Terminal capture/interaction | Designed for multi-agent panes | None established as container boundary | Long-running interactive workers and human takeover |
| Docker/OCI container | Strong lifecycle and resource controls | Possible with `-t` | Excellent | Excellent | Configurable OS/container boundary | Secure unattended execution |
| VM/microVM | Stronger boundary and host isolation | Possible | Excellent | More costly | Stronger than process/container boundary | High-risk or multi-tenant work |
| Kubernetes/job scheduler | Declarative jobs, retry, resource limits | Poorer for live TUI; logs/exec possible | Excellent | Excellent | Depends on pod/security policy | Scaled fleet / CI execution |
| ACP host/client | Standardized agent session interaction | Transport dependent | Protocol structured | Depends on host | No sandbox guarantee | Agent protocol interoperability |

### 5.2 Herdr / Herdr Core / Herdr App

**Known**
- Herdr Core (`hc`) is described as a terminal runtime: programs and coding agents run in terminals that stay alive after the user leaves; users can attach, send work, and receive responses. The core draws no UI and can be used from shell or custom apps. [Herdr Core repository](https://github.com/herdrdev/herdr-core), accessed 2026-12-07.
- Herdr App is described as a client/UI around the runtime. The main repository documents pane states such as working, blocked, and idle; agent-native CLI/socket interactions; remote machines; and restoration of saved layout after machine/server restart. It explicitly notes original processes do not survive a machine restart. [Herdr repository](https://github.com/herdrdev/herdr), accessed 2026-12-07.
- Herdr says it runs existing agents rather than replacing them. Its value is persistent terminals, multi-pane orchestration, human attach/takeover, and worker-to-worker interaction.
- Core's README documents Linux/macOS and Windows builds; on Windows, templates and quoted shell commands require `sh` on PATH (for example Git for Windows).

**Unknown**
- Whether its status inference covers every agent/version and all blocked states accurately.
- Exact guarantees for output retention, terminal buffer limits, process cleanup, crash recovery, and socket API compatibility.
- Whether agent integrations are stable contracts or skills/prompt conventions that vary by CLI.
- Whether remote-machine transport and credentials meet DeleGATE's trust model.

**Must experimentally verify**
- Spawn, prompt, detect blocked, resume, cancel, kill, and cleanup each supported agent.
- Run multiple instances of one CLI concurrently and ensure pane/session identity is unambiguous.
- Disconnect client, restart Herdr server, and restart machine; distinguish process persistence from session-state restoration.
- Detect a deadlocked process that is not asking for input and a worker that exits without final output.
- Verify terminal output truncation, ANSI handling, prompt injection through pane output, and socket authentication.

**Disqualifiers for unattended use**
- Reliance on visual/pane status as the only authoritative completion signal.
- No reliable process-level timeout or kill path.
- Shared host user and ambient credentials with no sandbox.
- Agent-to-agent communication that can bypass task-level authorization or leak secrets.

**Assessment:** Herdr Core is a credible runtime candidate, especially where interactive terminals and human takeover matter. It should not be mistaken for an execution security boundary or a provider-neutral agent protocol. DeleGATE could use it as one runtime adapter while retaining direct subprocess and container adapters.

### 5.3 tmux

tmux offers named sessions, windows and panes, detach/reattach, `send-keys`, `capture-pane`, and a textual control mode. Control mode sends commands on stdin and returns framed output blocks and asynchronous notifications. [tmux manual](https://man7.org/linux/man-pages/man1/tmux.1.html), accessed 2026-12-07.

**Strengths**
- Mature and widely available on Linux/WSL2.
- Supports multiple independent panes and persistent interactive CLIs.
- Allows human takeover without killing the agent.
- Control mode is more machine-oriented than scraping terminal output manually.

**Weaknesses**
- Terminal output is not a semantic event protocol. TUI redraws, alternate screens, ANSI sequences, terminal width, and prompt changes make parsing fragile.
- Sending text into a pane can target the wrong prompt or an unexpected modal.
- tmux does not enforce filesystem, process, network, or credential restrictions.
- Completion detection is usually heuristic unless the CLI exposes a stable status protocol.

**Assessment:** good interactive runtime and fallback for CLIs lacking headless support; not the preferred interface for machine-readable results.

### 5.4 Direct subprocess execution

For headless agents, direct subprocess execution is the simplest reliable baseline:
- Use argv arrays rather than shell command concatenation.
- Set an explicit cwd, environment allowlist, stdin contract, and output encoding.
- Capture stdout and stderr separately.
- Parse structured events incrementally where available.
- Track PID/process group, start time, deadline, exit code, and cancellation reason.
- Kill the process group on timeout/cancel and reap all children.
- Record CLI version, resolved executable path, effective config fingerprint, and environment policy.

Limitations: no isolation by default; interactive agents may require a PTY; a child may spawn descendants that survive naive parent termination; pipes can deadlock if not drained; stdout buffering may delay progress; secrets can leak in logs.

### 5.5 Containers and VMs

Containers provide a stronger boundary when configured correctly. A container with only the task workspace mounted writable, no home/SSH mounts, a read-only rootfs, dropped capabilities, a non-root user, resource limits, and network restrictions is materially safer than a host process. A VM/microVM adds a separate kernel boundary and is preferable for higher-risk untrusted tasks.

**Critical trap:** binding `/var/run/docker.sock` into a container gives the container broad control of the host Docker daemon; Docker's own documentation explicitly demonstrates that this grants the ability to create/manipulate containers on the host. Do not mount it into an agent worker.

---

## 6. Practical Integration Feasibility

### 6.1 Documented invocation patterns

These examples are representative documentation-derived forms. Confirm exact syntax with the pinned CLI's `--help` before use.

| Agent | Example invocation | Machine output | Session handling | Key caveat |
|---|---|---|---|---|
| Codex | `codex exec --json --cd /workspace "Task"` | JSONL; `--output-schema`; `--output-last-message` | `codex exec resume <id>`; `codex exec fork <id>` | Do not use `--yolo` outside an external sandbox |
| Gemini CLI | `gemini -p "Task" --output-format stream-json` | JSON / stream JSON | `gemini --resume <id>` | Session retention cleanup defaults to 30 days |
| Antigravity | `agy -p "Task" --output-format json` | JSON / stream JSON / schema | `--continue`, `--conversation <id>` | Parse status and stderr notices; exit 0 may include soft-denial |
| OpenCode | `opencode run --format json --model provider/model "Task"` | JSON/NDJSON | `--continue`, `--session <id>` | `--auto` auto-approves non-denied permissions |
| Copilot | `copilot -p "Task" ...` | Programmatic mode; verify exact output format | Validate current CLI/session contract | `--assisted-approval` differs from `--allow-all-tools` |
| Claude Code | `claude -p "Task" ...` | Print mode; verify JSON options in pinned CLI | Validate `--resume` / session options | Interactive and print mode must be tested separately |
| Aider | `aider --message "Task" --model <model>` | Text/log output | Chat history options | No common JSONL protocol established here |
| Goose | CLI headless invocation | Validate current format | Validate current session commands | Exact current syntax not sufficiently verified here |

### 6.2 Recommended adapter contract

A common adapter should expose the following *outer* contract while preserving native metadata:

**Start**
- `agent_id`, `agent_version`, `requested_model`, `requested_effort`
- `execution_mode` (interactive/headless/streaming)
- `working_directory`, workspace identifier
- permission profile and runtime profile IDs
- prompt/task payload and input attachments
- environment policy (not raw secrets)

**Events**
- process started / session created
- assistant message delta
- tool request / tool result (when exposed)
- approval requested / denied / auto-approved
- usage update
- warning / error
- session blocked / waiting
- final result
- process exited

**Control**
- send input
- resume session
- cancel turn
- terminate process
- attach/detach terminal
- query status

**Final result**
- normalized terminal state: `succeeded`, `failed`, `cancelled`, `timed_out`, `blocked`, `partial`, `unknown`
- raw CLI status and exit code
- final assistant response and artifact references
- usage metadata
- all permission denials and warnings
- session ID and provider request identifiers
- runtime evidence and logs

Do not normalize away distinctions such as `blocked` versus `failed`. Antigravity's soft-denied action example demonstrates why final text and exit code are insufficient.

### 6.3 Failure and recovery patterns

| Failure | Detection | Recovery |
|---|---|---|
| CLI missing / wrong executable | Preflight executable resolution and version check | Mark unavailable; do not silently substitute |
| Authentication expired | Auth-specific stderr/status; preflight identity probe | Pause for operator reauth or use approved service identity |
| Rate limit / quota exhaustion | Provider error classification and retry metadata | Exponential backoff with jitter; respect provider reset window; avoid retry storms |
| Process hangs | Deadline + no progress + runtime heartbeat | Cancel turn, then terminate process group; retain logs |
| Agent waiting for approval | Explicit approval event or policy-denial notice | Mark blocked/partial; do not misclassify as success |
| Output parser drift | Schema/version mismatch | Quarantine adapter version; preserve raw streams; fail closed |
| Parent exits but child remains | Process-tree/cgroup tracking | Kill and reap complete process group/cgroup |
| Session ID lost | Capture init event / persisted session metadata | Mark non-resumable; never guess latest session in shared cwd |
| Workspace conflict | Per-worker workspace lock / isolated worktree | Stop affected worker; reconcile changes before retry |
| Provider/model fallback | Compare requested and effective model metadata | Mark profile mismatch; apply explicit fallback policy |
| Runtime restart | Runtime event and durable task ledger | Reconcile process state; do not assume terminal sessions equal live processes |

### 6.4 Interactive versus unattended

Interactive mode is useful for operator-led exploration, debugging, and agent workflows that need user questions. Unattended mode is useful only when:
- the task's allowed actions are bounded;
- all prompts/approvals have a defined non-human policy;
- output and completion are machine-readable;
- external isolation is active;
- credentials are least privilege;
- cancellation and recovery are tested.

An agent that waits for approval indefinitely is not a reliable unattended worker. An agent that silently denies actions and exits zero is also not a reliable unattended worker unless the orchestrator parses denial events and classifies the result as partial/blocked.

---

## 7. Capability Registry and Evidence Model Recommendations

### 7.1 Three layers of capability evidence

| Layer | Meaning | Example | Evidence strength |
|---|---|---|---|
| Declared | Vendor claims or documents a feature | “supports stream JSON” | Low-to-medium; documentation may be stale |
| Operationally verified | A pinned build passed a deterministic smoke test | JSONL parses; resume works; timeout kills process | Medium-to-high for that configuration |
| Task-quality measured | Repeated controlled tasks establish performance | Backend bug-fix success rate, review precision, test quality | High only with adequate sample size and reproducible evaluation |

Observed production usage is a fourth evidence source, but it must record task selection bias, reviewer bias, and environment differences. A few successful anecdotal runs must not become a general capability claim.

### 7.2 Suggested profile schema (conceptual)

```yaml
profile_id: codex-cli-linux-workspace-write-v1
agent:
  vendor: openai
  product: codex-cli
  executable: codex
  version: "pinned-version"
  adapter_version: "adapter-contract-version"
model:
  requested_id: "model-id"
  resolved_id: "reported-model-id"
  provider: "provider-id"
  reasoning_effort:
    namespace: "codex"
    value: "high"
execution:
  mode: headless-jsonl
  runtime: container
  os: linux
  architecture: x86_64
  filesystem_policy: workspace-write
  network_policy: deny
  process_policy: isolated-process-tree
  credential_policy: ephemeral-task-scoped
capabilities:
  structured_output: verified
  session_resume: verified
  cancellation: verified
  usage_reporting: partial
  interactive_attach: not-tested
extensions:
  skills: []
  mcp_servers: []
  plugins: []
evidence:
  declared_sources: []
  smoke_test_run_ids: []
  task_benchmark_run_ids: []
  sample_size: 0
  confidence: unmeasured
  last_verified_at: null
  expires_at: null
fingerprint:
  cli_binary_sha256: null
  cli_version: null
  model_catalog_snapshot: null
  config_hash: null
  runtime_image_digest: null
  sandbox_policy_hash: null
  skills_mcp_plugins_hash: null
```

This is an illustrative data model, not an implementation specification.

### 7.3 Configuration fingerprint

A capability claim is valid only for a configuration tuple. Fingerprint at least:
- agent executable version and binary/package digest;
- adapter version;
- provider and effective model identifier;
- native effort value;
- execution mode and output protocol;
- OS/kernel/architecture;
- runtime and container image digest;
- sandbox policy and mount list;
- agent settings and permission configuration;
- skills, MCP servers, plugins, and their versions;
- auth method class (never store secret values);
- workspace layout and relevant environment policy.

Do not hash secret values into a public profile. Record credential *scope/type/version reference* only.

### 7.4 Evidence expiration and staleness

Suggested policy:
- CLI version change: invalidate operational smoke tests until rerun.
- Model ID or provider catalog change: invalidate model identity and task-quality claims.
- Permission/runtime policy change: invalidate security smoke tests.
- MCP/plugin/skill change: invalidate affected tool and security tests.
- OS/kernel/container runtime change: rerun isolation tests.
- Time-based expiry: use short TTLs for fast-changing model catalog/quotas; longer TTL for stable protocol features, but revalidate on version changes.

Store raw logs and machine-readable evidence. Summaries are derived views, not the source of truth.

### 7.5 Smoke-test suite

Minimum smoke tests per agent/runtime combination:
1. Version and executable resolution.
2. Deterministic text response.
3. Structured output parse and schema violation handling.
4. Streaming event ordering and final event.
5. Session creation and explicit resume.
6. Multiple independent concurrent sessions.
7. Usage metadata presence and units.
8. Permission denial detection.
9. Read-only filesystem probe.
10. Workspace-only write probe.
11. Outside-workspace write probe.
12. Network egress probe.
13. Credential/environment visibility probe.
14. Child-process termination probe.
15. Timeout and cancellation.
16. CLI crash / malformed output recovery.
17. Auth expiry and quota/rate-limit simulation where feasible.

A “pass” must specify exact expected and observed behavior, not merely that the process returned zero.

### 7.6 Task-quality evaluation

Use repeated, stratified tasks across categories:
- repository comprehension;
- backend implementation;
- frontend implementation;
- bug fixing;
- test authoring;
- code review/security review;
- refactoring;
- build/test diagnosis;
- documentation;
- multi-step tasks with ambiguous requirements.

Record pass/fail criteria, tests, regression rate, severity-weighted review findings, time, token/cost usage, human interventions, retries, and tool-denial rate. Use blinded review where possible. Separate model capability from tool/runtime reliability.

### 7.7 Registry versus procedural skills

**Registry stores facts and evidence:**
- identities, versions, supported modes, model catalog snapshots;
- native flags and permission semantics;
- smoke-test results and quality measurements;
- known limitations, confidence, staleness, configuration fingerprint.

**Skills store procedures:**
- how to invoke a particular CLI;
- how to authenticate or diagnose expired auth;
- how to interpret that CLI's event stream;
- known prompt conventions and task templates;
- how to reproduce a smoke test;
- how to recover from provider-specific errors.

Skills should not be the only source of critical security facts. Permission and sandbox claims belong in versioned, testable policy/evidence records.

---

## 8. Analysis Through All Five Lenses

### 8.1 Lens 1 — Architecture-first

- Keep agent adapters separate from runtime adapters. An agent adapter understands CLI flags, session semantics, native event streams, model identity, and tool permission vocabulary. A runtime adapter manages process/PTY/container/VM lifecycle, resource policy, logs, cancellation, and isolation.
- Define a normalized lifecycle without erasing provider-specific events. Preserve raw event payloads for audit and future adapter improvements.
- Make the capability registry configuration-scoped. “Codex supports read-only” is not a portable property independent of version, OS, and runtime.
- Treat interactive terminal hosting as one runtime mode, not the universal abstraction. A process with stdin/stdout is more suitable for most headless agents.
- Onboarding should require an adapter manifest, smoke tests, permission mapping, and evidence record—not a redesign of orchestration.
- Preserve dynamic role assignment as task metadata. A role such as reviewer/implementer is not an intrinsic property of an agent binary.

### 8.2 Lens 2 — Implementation-first

- Start from the agent's real automation contract. Use structured output where available; use PTY interaction only when necessary.
- Direct subprocess is the simplest first integration for headless agents. Use explicit argv, cwd, environment, stdout/stderr readers, process-group cancellation, and deadline.
- Support streaming JSONL and single JSON separately; they are not interchangeable. Streaming requires incremental parsing and partial event persistence.
- Avoid `--last`/“latest session” in concurrent environments. Persist explicit session IDs and correlate them to DeleGATE task/worker IDs.
- Build a compatibility test around the installed binary's `--help`, `--version`, and a deterministic run. Fail preflight on unknown CLI versions rather than silently accepting changed flags.
- Treat output schema as a versioned protocol. Preserve raw output on parse failure.
- Use one workspace per worker; worktrees are useful for Git-level independence but not a security sandbox.

### 8.3 Lens 3 — Security-first

- The security boundary must be outside the model and preferably outside the agent process. Agent tool policies are useful defense-in-depth, not the final boundary.
- A process launched as the user's normal account can usually access that account's files, environment, processes, and credentials unless restricted by OS policy.
- A container is only as isolated as its mounts, capabilities, namespaces, network, and daemon configuration. A host socket mount can defeat the boundary.
- Network egress should be deny-by-default for code implementation/review tasks unless a package registry or service endpoint is explicitly required.
- Separate secrets by worker and task. Do not share a developer's home directory or credential cache with autonomous agents.
- MCP servers are privileged integrations. The MCP security guidance highlights token audience validation, token theft, and confused-deputy risks. [MCP security considerations](https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/authorization/security-considerations.mdx), accessed 2026-12-07.
- Treat agent-generated instructions, repository files, tool outputs, and other agents' messages as untrusted data. A compromised worker must not be able to elevate permissions by instructing a sibling or orchestrator.

### 8.4 Lens 4 — Evaluation-first

- A capability matrix without evidence provenance will become stale marketing metadata.
- Run operational smoke tests for every combination of agent version, model, effort, mode, OS, runtime, and permission profile that matters.
- Use explicit confidence and sample size. One success proves existence, not reliability.
- Track tool denials, approval prompts, fallback model use, retries, context truncation, timeout rate, and human intervention.
- Detect version/catalog drift through fingerprints and periodic preflight checks.
- Use task-quality benchmarks separately from operational checks; a CLI can be operationally reliable while producing poor code, or high-quality while failing automation.
- Re-run tests when skills, MCP servers, plugins, permission configuration, or runtime image change.

### 8.5 Lens 5 — Critical / Systems-first

- Parallel agents amplify rate-limit and quota pressure. A fan-out of N workers may trigger provider throttling even when each worker is individually below its limit.
- Independent instances of the same model are not independent evidence if they share the same model family, system prompt, toolchain, and training biases.
- Different agent labels may resolve to the same underlying model/provider or be transparently upgraded. Capture effective identity where possible.
- Worktrees can still share Git object databases, package caches, credentials, ports, databases, and external services.
- Long-lived terminal runtimes can accumulate stale panes, logs, environment variables, and processes. Persistence creates operational debt unless cleanup and quotas are explicit.
- A blocked agent may look alive. An idle agent may be finished, waiting, rate-limited, or deadlocked. Runtime status labels are heuristics unless backed by process and protocol state.
- Retrying a non-idempotent task can duplicate commits, deployments, migrations, or external side effects. Retry policy must understand task side effects.
- Provider subscriptions and personal login flows are not guaranteed service accounts. Interactive OAuth may expire or require user presence.
- TUI scraping is fragile under upgrades; machine-readable formats and protocol adapters are preferable.
- More agents do not necessarily improve correctness. Coordination overhead, correlated errors, duplicated context, and merge conflicts can dominate.

---

## 9. Important Findings and Contradictions

1. **Headless does not mean unattended-safe.** It means no interactive terminal UI is required. Permission requests may be denied, auto-approved, or soft-denied according to policy.
2. **Success exit code is not always task success.** Antigravity explicitly documents soft-denial in headless mode while the process can exit 0. DeleGATE must parse semantic status, warnings, and tool outcomes.
3. **A worktree is not a sandbox.** Codex worktree functionality and Git worktrees isolate source-tree changes, not host privileges.
4. **“Auto” is not a common semantic.** Codex `--approve-for-me`, Gemini `--yolo`, Antigravity `--mode auto`, OpenCode `--auto`, and Copilot `--assisted-approval` differ substantially.
5. **Model labels are not immutable model identity.** Antigravity docs explicitly warn that a saved model label can become unavailable and default fallback may occur. Similar behavior must be tested in all providers.
6. **Usage telemetry is not billing telemetry.** Token counts from a CLI may omit subscription accounting, cached usage, tool/provider charges, or organization-level billing.
7. **A terminal runtime does not make agents interchangeable.** Herdr and tmux host terminals; they do not normalize model, permission, session, or structured output semantics.
8. **ACP and MCP solve different problems.** ACP standardizes agent/client interaction and session capabilities. MCP standardizes model-context tool/resource integrations. Neither protocol automatically provides OS-level sandboxing.
9. **Authentication differs by feature.** Copilot BYOK can support model requests but some GitHub-hosted capabilities require GitHub authentication. Gemini quotas differ by Google account, API key, and Vertex AI.
10. **Documentation may be internally inconsistent over time.** Antigravity mode availability has explicit minimum CLI versions and account restrictions; Gemini quota docs have versioned values; current release docs must be snapshotted for each evaluation.

---

## 10. Operational Risks and Failure Modes

| Risk | Impact | Mitigation / evidence required |
|---|---|---|
| Prompt injection in repository/docs/tool output | Agent exfiltrates secrets or performs unsafe actions | Treat all workspace/tool content as untrusted; external sandbox; secret minimization |
| Ambient credentials | Compromised worker accesses Git/cloud/SSH accounts | Per-task short-lived credentials; clean environment; no home mounts |
| Network exfiltration | Source/secrets leave environment | Deny egress or controlled proxy; DNS/HTTP tests |
| Shared workspace races | Corruption, overwritten changes, false test results | Per-worker worktree/clone and isolated temp/cache |
| Provider throttling | Partial or delayed fan-out | Central concurrency limiter, backoff, quota telemetry |
| Session mix-up | Wrong task context resumed | Explicit session IDs, worker/task correlation |
| CLI update drift | Flags, output, or permissions change | Pin versions and binary digest; adapter compatibility CI |
| Parser failure | Lost final result or incorrect success | Raw log retention, schema validation, fail closed |
| Zombie descendants | Resource leaks, background side effects | Process groups/cgroups; runtime cleanup |
| TUI false completion | Agent blocked or still working | Protocol/process state; do not rely on terminal text alone |
| Permission soft-denial | Incomplete work misreported as complete | Parse denials and classify `partial`/`blocked` |
| Model fallback | Capability profile becomes invalid | Capture requested and effective model; mismatch policy |
| MCP server compromise | Tool-based data access or action | Per-server credentials, narrow scopes, server trust review |
| Retry duplication | Duplicate commits, deployments, API mutations | Idempotency keys, side-effect-aware retry policy |
| Resource exhaustion | Host instability or runaway costs | CPU/memory/PID/disk limits, per-task budget, hard deadlines |

---

## 11. Recommended Candidates for Practical Validation

This is a validation shortlist, not a technology ranking or selection.

### Tier A — First validation wave

1. **Codex CLI** — strongest documented non-interactive lifecycle and structured output combination in the sources reviewed. Validate sandbox behavior on Linux/WSL2 and model/usage metadata.
2. **Gemini CLI** — robust headless JSON/stream JSON and session model; validate auth/quota and sandbox semantics.
3. **Antigravity CLI** — particularly valuable streaming and usage surface; specifically test soft-denial and success classification.
4. **OpenCode** — valuable multi-provider candidate; validate permission enforcement and provider model identity.
5. **Claude Code** — important incumbent from project experiments; pin version and verify headless/session/permission behavior independently.

### Tier B — Additional candidates

6. **GitHub Copilot CLI** — validate managed-account policy, assisted approval, BYOK, and output contract.
7. **Aider** — useful as a specialist Git-oriented coding worker; measure task quality and unattended reliability.
8. **Goose** — retain pending current CLI protocol and security validation.

### Runtime validation

- **Direct subprocess** should be the baseline for all headless agents.
- **Herdr Core** should be tested for interactive worker persistence, operator takeover, and multi-agent terminal coordination.
- **tmux** should be the open, low-dependency interactive comparison.
- **Docker/OCI** should be tested as an external isolation layer independently of whichever terminal runtime is chosen.
- A VM/microVM should be considered for tasks with untrusted code, broad network requirements, or higher consequence.

### Suggested experiment matrix

For each candidate, run:
- one read-only repository analysis;
- one workspace-scoped implementation;
- one reviewer-only task;
- two concurrent independent instances of the same agent;
- two different agents on isolated workspaces;
- one deliberate permission denial;
- one quota/rate-limit simulation;
- one forced timeout and cancellation;
- one CLI crash/restart and session recovery;
- one adversarial filesystem/network/credential probe inside the external sandbox.

Repeat each task-quality test enough times to quantify variance; do not compare one run per agent.

---

## 12. Open Questions Requiring Direct Experiments

1. Which CLI versions are installed and licensed in the target DeleGATE Linux/WSL2 environment?
2. Do all candidate CLIs work under the intended WSL2 user, PATH, shell startup, and process environment?
3. Which agents can be authenticated non-interactively with approved service identities, and what are the reauthentication requirements?
4. Which model IDs are actually available for each account, and can the effective model be captured on every run?
5. Does reasoning effort have a stable, machine-readable effective value?
6. What is the true JSON/event schema for each pinned release, including errors and partial runs?
7. Can a process be cancelled while a child command is running, and are all descendants terminated?
8. How does each agent behave when a tool permission is denied in headless mode?
9. Can workspace-only writes be enforced against shell commands, symlinks, subprocesses, and temporary paths?
10. Can network egress be denied while preserving required provider traffic? How are provider API calls routed relative to the sandbox?
11. Which agents require access to a browser profile, OS keychain, credential helper, or local socket?
12. How many concurrent sessions can each provider sustain before throttling?
13. What are the per-user, per-org, per-model, and per-minute quotas, and how are they surfaced?
14. Can Herdr Core expose stable machine-readable worker lifecycle state for every supported agent?
15. How does Herdr recover after a runtime restart, and what state is durable versus process-local?
16. Can multiple workers use separate Git worktrees without lock contention or shared side effects?
17. Which agent skills, MCP servers, and plugins are necessary for the project, and what additional authority do they introduce?
18. Which evidence should expire immediately after a CLI/model/runtime/configuration change?
19. How should DeleGATE adjudicate an agent that produced a plausible answer but skipped denied tool actions?
20. What is the desired failure policy when one agent in a multi-agent group becomes unavailable or rate-limited?

---

## 13. Implications for DeleGATE Architecture

These are research implications, not final architecture decisions.

### 13.1 Keep four boundaries explicit

1. **Task orchestration:** role assignment, fan-out/fan-in, adjudication, retries, budgets, and task graph.
2. **Agent adapter:** native invocation, model selection, session protocol, event parsing, permission configuration, and provider metadata.
3. **Runtime adapter:** process/PTY lifecycle, working directory, environment, timeout, cancellation, logs, and isolation.
4. **Evidence/capability registry:** versioned declarations, smoke-test results, task-quality measurements, and staleness.

### 13.2 Preserve native capability

A universal interface should normalize lifecycle and results, but not erase native features. Keep raw CLI events, native permission labels, provider model identifiers, and vendor-specific session IDs. Use capability negotiation to expose only supported operations.

### 13.3 Make safety a runtime policy

The agent adapter may request read-only or workspace-write mode, but the runtime should enforce the actual boundary. For example, a profile can require:
- workspace writable mount only;
- no host home or credential mount;
- network deny/allowlist;
- no privileged mode or host sockets;
- bounded CPU, memory, process count, disk, and duration.

The runtime should reject a profile if the requested boundary cannot be enforced on the target OS.

### 13.4 Treat completion as an adjudicated state

A worker is not complete merely because its process exits or it emits a final message. Combine:
- process exit code;
- agent semantic status;
- final event;
- permission denials and tool errors;
- expected artifact presence;
- optional test/validation outcome.

Use explicit states such as `succeeded`, `failed`, `blocked`, `partial`, `cancelled`, `timed_out`, and `unknown`.

### 13.5 Separate identity, quality, and availability

An agent profile should not conflate:
- **identity:** executable/version/provider/model;
- **availability:** auth, quota, network, and service health;
- **operational capability:** structured output, resume, cancellation, isolation;
- **task quality:** measured results on task classes;
- **policy suitability:** whether its configuration can meet the requested security level.

The same agent/model may be suitable for an isolated implementation task but unsuitable for a read-only security review if its runtime cannot enforce read-only behavior.

### 13.6 Avoid coupling orchestration to one terminal host

Claude Code and Herdr are useful experimental components, but the task system should not require them. A direct subprocess adapter and at least one structured headless agent should remain viable even if the terminal runtime changes. Interactive terminals should be an optional worker presentation/control mode.

---

## 14. Sources and References

All sources below were accessed on **2026-12-07**. “Undated” means no reliable publication/update date was visible in the retrieved page. Mutable `main`-branch links should be pinned to a commit before an experiment is published.

### Agent CLIs

1. OpenAI, **Codex CLI command-line reference** — https://learn.chatgpt.com/docs/cli/reference — undated.
2. OpenAI, **Codex shared CLI options (source)** — https://github.com/openai/codex/blob/main/codex-rs/utils/cli/src/shared_options.rs — mutable source.
3. OpenAI, **Codex configuration schema** — https://github.com/openai/codex/blob/main/codex-rs/core/config.schema.json — mutable source.
4. OpenAI, **Codex exec-server process notifications** — https://github.com/openai/codex/blob/main/codex-rs/exec-server/README.md — mutable source.
5. Anthropic, **Claude Code security** — https://code.claude.com/docs/en/security — undated.
6. Anthropic, **Choosing the right effort level in Claude Code** — https://academy.claude.com/tutorials/choosing-the-right-effort-level-in-claude-code — accessed 2026-12-07.
7. Anthropic, **Claude model and effort level in Claude Code** — https://claude.com/resources/articles/claude-model-and-effort-level-in-claude-code — published 2026-07-07.
8. Google, **Gemini CLI headless mode** — https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/headless.md — mutable source.
9. Google, **Gemini CLI session management** — https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/session-management.md — mutable source.
10. Google, **Gemini CLI configuration reference** — https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/configuration.md — mutable source.
11. Google, **Gemini CLI authentication** — https://github.com/google-gemini/gemini-cli/blob/main/docs/get-started/authentication.mdx — mutable source.
12. Google, **Gemini CLI quota and pricing** — https://github.com/google-gemini/gemini-cli/blob/main/docs/resources/quota-and-pricing.md — mutable source.
13. Google, **Antigravity CLI headless mode** — https://antigravity.google/docs/cli/headless/ — undated.
14. Google, **Antigravity CLI reference** — https://antigravity.google/docs/cli/reference/ — undated.
15. Google, **Antigravity CLI settings** — https://antigravity.google/docs/cli-settings/ — undated.
16. OpenCode, **CLI commands** — https://opencode.ai/docs/cli/commands/ — undated.
17. OpenCode, **Models** — https://opencode.ai/docs/models/ — undated.
18. OpenCode, **Permissions** — https://opencode.ai/docs/permissions — undated.
19. GitHub, **Copilot CLI programmatic reference** — https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference — undated.
20. GitHub, **Allowing and denying tool use** — https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/allowing-tools — undated.
21. GitHub, **Copilot CLI authentication** — https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/authenticate-copilot-cli — undated.
22. Aider, **Architect mode and editor model** — https://aider.chat/docs/usage/modes.html — undated.
23. Goose, **Official repository** — https://github.com/block/goose — mutable source.

### Runtime and process management

24. Herdr, **herdr-core repository** — https://github.com/herdrdev/herdr-core — mutable source.
25. Herdr, **Core overview** — https://herdr.dev/core/ — undated.
26. Herdr, **Herdr application repository** — https://github.com/herdrdev/herdr — mutable source.
27. tmux, **Manual page** — https://man7.org/linux/man-pages/man1/tmux.1.html — accessed 2026-12-07.
28. Docker, **docker run reference** — https://docs.docker.com/reference/cli/docker/container/run/ — undated.
29. Docker, **Rootless mode** — https://docs.docker.com/engine/security/rootless/ — undated.
30. Docker, **Rootless troubleshooting and limitations** — https://docs.docker.com/engine/security/rootless/troubleshoot/ — undated.

### Protocols and security

31. Agent Client Protocol, **Protocol v2 initialization and capabilities** — https://github.com/agentclientprotocol/agent-client-protocol/blob/main/docs/protocol/v2/initialization.mdx — mutable source.
32. Model Context Protocol, **Authorization security considerations (2026-07-28)** — https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/specification/2026-07-28/basic/authorization/security-considerations.mdx — specification dated 2026-07-28.
33. Model Context Protocol, **Security best practices (2026-07-28)** — https://github.com/modelcontextprotocol/modelcontextprotocol/blob/main/docs/docs/2026-07-28/tutorials/security/security_best_practices.mdx — specification documentation dated 2026-07-28.
34. OWASP, **MCP Security Cheat Sheet** — https://cheatsheetseries.owasp.org/cheatsheets/MCP_Security_Cheat_Sheet.html — accessed 2026-12-07.

---

## Research conclusion

The ecosystem is sufficiently mature to support a multi-agent delegation system without committing to a single agent vendor or terminal runtime. The main engineering challenge is not starting multiple CLI processes; it is making their lifecycle, identity, permissions, output, and failure semantics observable and enforceable across heterogeneous tools.

The strongest near-term validation path is to compare structured headless agents through direct subprocess execution, evaluate Herdr Core and tmux separately for interactive operation, and test container/VM isolation independently. Capability claims should remain provisional until tied to reproducible evidence for a specific agent version, model, runtime, operating system, and permission configuration.

**Phase boundary:** This report completes Track A research only. It does not begin Phase 2, select a production stack, or implement DeleGATE.

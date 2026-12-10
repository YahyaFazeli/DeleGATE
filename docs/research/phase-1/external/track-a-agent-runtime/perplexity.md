# Agent & Runtime Ecosystem for DeleGATE

## 1. Executive Summary

DeleGATE should treat **agent CLIs, models, permission policies, and runtimes as separately versioned, separately verified components**. No current coding agent provides a complete, uniformly enforceable multi-agent execution environment by itself: each has useful headless invocation and permission controls, but their isolation guarantees, output contracts, session semantics, and operational maturity differ materially.

Claude Code, OpenAI Codex CLI, Gemini CLI, GitHub Copilot CLI, OpenCode, and Google Antigravity CLI are all credible candidates for adapter-based integration. Codex and Antigravity have particularly explicit non-interactive sandbox/approval interfaces; Claude Code has strong structured-output and permission-mode primitives; Gemini CLI has a documented sandbox abstraction; Copilot CLI has explicit non-interactive assisted approval; OpenCode exposes a simple tool-permission allowlist. These are starting points for adapters, not proof that an agent is safe for unattended use. [code.claude](https://code.claude.com/docs/en/headless)

Herdr Core is a plausible **terminal-oriented runtime**, but it should be treated as one runtime adapter rather than the architectural foundation. Its stated model—persistent terminals, agent-started agents, delegation, waiting, reporting, cleanup, and human takeover—is directly relevant to DeleGATE, but its security and lifecycle guarantees must be independently validated. [github](https://github.com/herdrdev/herdr-core)

The central architectural recommendation is: **do not make “agent” and “runtime” the same abstraction.** DeleGATE should define an agent adapter contract, a runtime adapter contract, a capability/evidence registry, and an external security boundary. Prompt instructions, working directories, and approval settings can reduce risk but do not substitute for OS/container-level isolation.

## 2. Research Methodology and Source Quality

### Sources and confidence

This report prioritizes official vendor documentation, official repositories, and release notes. It distinguishes:

| Evidence class | Meaning | Examples in this report |
|---|---|---|
| **Officially documented** | Stated in vendor documentation or official repository documentation | Claude Code headless flags, Codex sandbox/approval flags, Gemini sandbox, Copilot assisted approval, OpenCode permissions.  [code.claude](https://code.claude.com/docs/en/headless) |
| **Officially documented but implementation-dependent** | Feature is documented, but exact behavior depends on version, OS, configuration, provider, or environment | Antigravity headless permissions, Gemini sandbox prerequisites, model/effort support.  [antigravity](https://antigravity.google/docs/cli/headless/) |
| **Community / unofficial** | Useful signal, but not sufficient to establish a DeleGATE capability | Community Antigravity and Codex cheat sheets, third-party integration guides.  [github](https://github.com/LittleCrafter/ai-coding-docs/blob/main/docs/google-antigravity-cli/cli/reference.md) |
| **Inferred** | Reasonable architectural inference, explicitly not verified | Adapter contract recommendations, registry schema recommendations, operational failure modes |

### Access date

All cited web material was accessed on **December 7, 2026**. Publication or update dates are included where the source exposes them.

### Important limitation

No direct execution experiments were performed in this research environment. Therefore, claims about actual process behavior, exit codes, stdout/stderr reliability, credential leakage, sandbox strength, concurrency limits, and rate limits are **not experimentally verified** here. They must be validated through a repeatable smoke-test suite before DeleGATE relies on them.

## 3. Agent and Model Capability Matrix

### Candidate overview

| Agent | Primary invocation | Non-interactive mode | Structured output | Session continuation | Model selection | Reasoning/effort control | Automation suitability |
|---|---|---|---|---|---|---|---|
| **Claude Code** | `claude` | `claude -p` | `text`, `json`, `stream-json` | Session ID in JSON output; documented programmatic use | Model selection is available through Claude Code configuration/interfaces; exact headless model-selection contract requires verification | Permission modes documented; model-specific effort controls require verification | High, with structured output and explicit permission modes.  [code.claude](https://code.claude.com/docs/en/headless) |
| **OpenAI Codex CLI** | `codex` | `codex exec` | `--json`, final-message file, output schema | `codex exec resume <SESSION_ID>` or `--last` | Model/profile/config overrides are documented in official repository documentation/community references; exact current flag set must be verified | Effort controls require version-specific verification | High; explicit sandbox and approval controls.  [learn.chatgpt](https://learn.chatgpt.com/docs/agent-approvals-security) |
| **Google Antigravity CLI** | `agy` | `agy -p` / `--print` / `--prompt` | `--output-format stream-json`; JSON output documented in community references | `--conversation <id>`, `--continue`, and newer `--resume` aliases | `--model` | `--effort`, model-dependent levels | High potential; headless permissions and output are documented.  [antigravity](https://antigravity.google/docs/cli/headless/) |
| **Gemini CLI** | `gemini` | `-p` / `--prompt`, piped input | Not established from the reviewed official material | `--continue` and `--resume` are reported in community material; official confirmation required | Requires verification | `--effort` is reported in community material; official confirmation required | Medium-high; headless and sandboxing are official.  [geminicli](https://geminicli.com/docs/reference/configuration/) |
| **GitHub Copilot CLI** | `copilot` | `-p` / `--prompt` | Not established as a first-class structured-output contract from reviewed official material | Not established from reviewed official material | `--model` and `COPILOT_MODEL` | Not established from reviewed official material | Medium; strong permission controls but less evidence of a robust machine-readable result contract.  [docs.github](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference) |
| **OpenCode** | `opencode` | `opencode run` | Not established from reviewed official material | Not established from reviewed official material | `--model provider/model`; `opencode models` | Not established from reviewed official material | Medium; simple permission allowlist is a strong integration primitive.  [dev.opencode](https://dev.opencode.ai/v1/docs/cli/) |

### Claude Code

**Known.** Claude Code supports programmatic execution through `claude -p`, with `--output-format text|json|stream-json`. The JSON mode includes a result, session ID, and metadata; stream JSON provides newline-delimited real-time events.  [code.claude](https://code.claude.com/docs/en/headless)

Claude Code exposes permission modes including `default`, `acceptEdits`, `plan`, `auto`, `dontAsk`, `bypassPermissions`, and `manual`. In print mode, `--permission-prompts none` removes tools that require a human response, and denied approvals are surfaced as `permission_denied` events and final `permission_denials`. [code.claude](https://code.claude.com/docs/en/cli-reference)

**Unknown / must verify.** The exact stable contract for selecting a named model in headless mode, exposing model identity in structured output, controlling reasoning effort, and resuming a prior headless session by ID must be verified against the installed version. The research results establish structured output and permission controls but do not establish a complete, stable model/effort/session API.

**Disqualifiers for unattended execution.** Use of `bypassPermissions`, broad `allow` rules without an external sandbox, or inability to bound filesystem/network access would disqualify a configuration for autonomous implementation work. A prompt-level instruction not to touch files is not a control.

### OpenAI Codex CLI

**Known.** Codex supports `codex exec` for scripts and CI. By default, `codex exec` runs in a read-only sandbox; explicit settings include `--sandbox read-only|workspace-write|danger-full-access` and `--ask-for-approval on-request|never`.  [learn.chatgpt](https://learn.chatgpt.com/docs/agent-approvals-security)

Codex also documents `codex exec resume <SESSION_ID>` and `codex exec resume --last`, preserving conversation context for follow-up tasks. It supports writing the final assistant message to a file with `-o` / `--output-last-message`. [github](https://github.com/openai/codex/blob/rust-v0.77.0/docs/exec.md)

**Unknown / must verify.** The exact JSON event schema, model identity reporting, reasoning-effort controls, concurrent-session behavior, credential handling, and reliability of `--approve-for-me` need direct validation. The official reference describes `--approve-for-me` as automatic approval review with `on-request` approvals and `workspace-write`, but DeleGATE should not equate that with externally enforced isolation. [learn.chatgpt](https://learn.chatgpt.com/docs/cli/reference)

**Disqualifiers for unattended execution.** `danger-full-access` is explicitly broader than workspace access and should not be used for unattended implementation without a separate, rigorously tested host-level isolation boundary. `--ask-for-approval never` removes interactive approval, but does not by itself establish a safe security posture.

### Google Antigravity CLI

**Known.** Antigravity CLI documents headless execution for scripting, CI, and machine-readable output. `--output-format stream-json` emits NDJSON events. In headless mode, actions that would normally prompt are governed by policy; `default` mode treats shell commands as Ask, while `auto` mode automatically permits workspace edits, outside-workspace reads from v1.5.14 onward, and sandboxed or safe reversible commands, while outside-workspace writes and risky/irreversible actions still require approval. [antigravity](https://antigravity.google/docs/cli/headless/)

Antigravity supports `--model`, `--effort`, and `--conversation`; recent release notes also document `-r` / `--resume` aliases and improved handling of unknown conversation IDs in headless mode. [github](https://github.com/LittleCrafter/ai-coding-docs/blob/main/docs/google-antigravity-cli/cli/reference.md)

**Unknown / must verify.** The precise meaning of “sandboxed or safe, reversible commands,” the actual sandbox implementation, whether all approval policy outcomes are visible in NDJSON, and whether concurrent instances have shared state or credential risks require testing. Community references are consistent with the official headless model/effort/resume interface but cannot substitute for official verification. [github](https://github.com/LittleCrafter/ai-coding-docs/blob/main/docs/google-antigravity-cli/cli/reference.md)

**Disqualifiers for unattended execution.** Any configuration that permits outside-workspace writes, irreversible commands, or broad shell execution without an external containment boundary is unsuitable for autonomous implementation.

### Gemini CLI

**Known.** Gemini CLI supports non-interactive execution through piped input or `--prompt` / `-p`. It documents sandboxing as a containerized execution environment, enabled by `--sandbox` / `-s`, `GEMINI_SANDBOX`, or configuration; sandboxing is disabled by default. [geminicli](https://geminicli.com/docs/reference/configuration/)

Gemini CLI also documents trusted-folder behavior: in headless environments where interactive prompts are unavailable, the trust dialog cannot be displayed. This makes folder-trust configuration an explicit integration prerequisite. [geminicli](https://geminicli.com/docs/cli/trusted-folders/)

**Unknown / must verify.** The reviewed official material does not establish a stable structured-output contract, session-resume contract, model-selection contract, or effort-control contract for headless operation. Community documentation reports `--effort`, `--continue`, and `--resume`, but these require verification against the current official CLI reference and installed version. [github](https://github.com/minhxuvi/gemini-howto/blob/main/10-cli/README.md)

**Disqualifiers for unattended execution.** Running without `--sandbox` in an unattended workflow is a major concern if the agent can execute shell commands or modify files. Even with sandboxing, DeleGATE must verify network egress, mounted secrets, process capabilities, and cleanup behavior.

### GitHub Copilot CLI

**Known.** Copilot CLI supports non-interactive prompts through `-p` / `--prompt`. It provides `--model` and `COPILOT_MODEL`, and its response output identifies the model used unless silent mode suppresses it. [docs.github](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference)

Copilot CLI has explicit permission modes: `default`, `assisted`, and `allow-all`. For non-interactive runs, `--assisted-approval` enables a safety review to approve eligible permission requests; `--allow-all-tools`, `--allow-all-paths`, `--allow-all-urls`, `--allow-all`, and `--yolo` grant broad permissions. GitHub also documents a policy setting that can suppress bypass-style options. [docs.github](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference)

**Unknown / must verify.** The reviewed material does not establish a reliable JSON/NDJSON result contract, session resume semantics, reasoning-effort controls, or detailed sandbox guarantees. The claim that Copilot can be forced into a “local sandboxed environment” requires technical validation of what is actually isolated. [docs.github](https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli)

**Disqualifiers for unattended execution.** `allow-all` / `yolo` are inappropriate for autonomous implementation. Assisted approval may reduce prompts, but it is model-mediated approval rather than a deterministic, externally enforced security boundary.

### OpenCode

**Known.** OpenCode supports non-interactive execution through `opencode run`. It supports `--model provider/model` and `opencode models [provider]`. Its `--permissions` option accepts a comma-separated allowlist of `bash`, `read`, `edit`, `glob`, `grep`, `webfetch`, `task`, `todowrite`, `websearch`, `lsp`, and `skill`; anything omitted is denied. [dev.opencode](https://dev.opencode.ai/v1/docs/cli/)

**Unknown / must verify.** OpenCode’s structured output, session persistence/resume, process isolation, network controls, and exact semantics of each permission category require verification. The permission flag is a tool-level allowlist; it is not evidence of filesystem, network, process, or credential isolation.

**Disqualifiers for unattended execution.** Allowing `bash` without an external sandbox is not safe for autonomous implementation. The tool allowlist may prevent a tool from being invoked, but it does not by itself prove that commands, network access, credentials, or child processes are contained.

## 4. Permission and Security Capability Matrix

### Core distinction

DeleGATE must distinguish four layers:

1. **Agent policy**: what the agent decides or asks before invoking a tool.
2. **CLI approval configuration**: whether a human, automated reviewer, or no one responds to a request.
3. **Agent-provided sandbox**: any sandbox mechanism bundled with the agent.
4. **External runtime isolation**: OS user, container, VM, namespace, seccomp/AppArmor/SELinux, filesystem mount, network policy, and secret injection boundary.

Only layer 4 should be treated as the primary trust boundary for unattended multi-agent execution. Agent policies and CLI flags are useful defense-in-depth, but they do not establish isolation by themselves.

### Permission comparison

| Agent | Read-only mode | Workspace-scoped writes | Network control | Command control | Approval policy | Agent-native sandbox | External isolation required? |
|---|---|---|---|---|---|---|---|
| **Claude Code** | `plan` mode is documented; exact enforcement scope must be tested | `acceptEdits` is documented; scope must be tested | Must be verified | Tool/permission rules and modes are documented | `--permission-prompts none`; `auto`, `dontAsk`, `bypassPermissions` | Not established as a complete sandbox from reviewed material | **Yes** for unattended work.  [code.claude](https://code.claude.com/docs/en/cli-reference) |
| **Codex CLI** | `--sandbox read-only` | `--sandbox workspace-write` | Must be verified | Sandbox policy governs model-generated shell commands | `--ask-for-approval on-request|never`; `--approve-for-me` | OS-enforced sandbox is documented, but exact Linux/WSL2 guarantees need validation | **Yes**; agent sandbox is valuable but not sufficient alone.  [learn.chatgpt](https://learn.chatgpt.com/docs/agent-approvals-security) |
| **Antigravity CLI** | Outside-workspace read behavior is documented in `auto` from v1.5.14 | Workspace edits can auto-run in `auto` | Must be verified | Shell commands default to Ask in `default` headless mode | Policy-based; `permissions.allow` rules | `--sandbox` flag is documented | **Yes**; exact sandbox scope must be validated.  [antigravity](https://antigravity.google/docs/cli/headless/) |
| **Gemini CLI** | Not established from reviewed official material | Not established from reviewed official material | Must be verified | Policy engine and sandbox are documented | Headless unmatched rules deny, according to third-party documentation; official confirmation needed | `--sandbox` / `GEMINI_SANDBOX`; disabled by default | **Yes**, especially because sandboxing is off by default.  [geminicli](https://geminicli.com/docs/reference/configuration/) |
| **Copilot CLI** | Not established from reviewed official material | Not established from reviewed official material | URL rules are documented | Tool permissions and policy suppression are documented | `default`, `assisted`, `allow-all` | “Local sandboxed environment” is mentioned, but guarantees require validation | **Yes**.  [docs.github](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference) |
| **OpenCode** | `read` can be allowed while others denied | `edit` can be allowed | `webfetch` / `websearch` are separately allowlisted | `bash` is separately allowlisted | Not established from reviewed official material | Not established from reviewed official material | **Yes**, particularly when `bash` is enabled.  [dev.opencode](https://dev.opencode.ai/v1/docs/cli/) |

### Security findings

- **Approval is not authorization.** A setting such as Codex `--ask-for-approval never`, Claude `--permission-prompts none`, or Copilot `--assisted-approval` changes who or what handles a request; it does not prove that the resulting action is confined. [code.claude](https://code.claude.com/docs/en/headless)
- **Tool allowlists are not sandbox guarantees.** OpenCode’s `--permissions` list can deny `bash`, but DeleGATE still needs to validate whether read/edit/web tools, plugins, MCP servers, or model-driven behavior can access sensitive resources. [dev.opencode](https://dev.opencode.ai/v1/docs/cli/)
- **Workspace scoping is not automatically filesystem isolation.** A working directory tells a process where to start; it does not necessarily prevent reads or writes elsewhere. Codex’s `workspace-write` and Antigravity’s workspace-edit behavior require empirical boundary testing. [learn.chatgpt](https://learn.chatgpt.com/docs/agent-approvals-security)
- **Network is a separate axis.** None of the reviewed agent materials establishes a complete, uniform network-egress policy. DeleGATE should assume that network restrictions must be enforced outside the agent unless a specific agent version proves otherwise.
- **Credentials must not be inherited casually.** Environment variables, SSH agents, cloud credentials, Git credentials, browser profiles, and provider tokens can become attack surface if passed into an agent process. Secret injection should be minimal, scoped, and auditable.
- **Concurrent agents amplify blast radius.** Multiple agents sharing a repository, credentials, network, or host can interfere through files, Git state, package installations, ports, child processes, and shared caches. Isolation must be per task or per worker, not merely per CLI invocation.

## 5. Runtime and Orchestration Comparison

### Runtime candidates

| Runtime | Core model | Multiple workers | Interactive takeover | Headless execution | Lifecycle / failure detection | Security boundary | Assessment for DeleGATE |
|---|---|---|---|---|---|---|---|
| **Direct subprocess** | Orchestrator spawns each CLI process | Yes, subject to host resources | No native terminal takeover | Natural fit | Orchestrator must implement exit codes, timeouts, cancellation, stdout/stderr capture, orphan cleanup | Orchestrator-defined OS/container isolation | Essential baseline; simplest contract, most implementation work. |
| **Herdr Core (`hc`)** | Persistent terminals for coding agents; agents can start, steer, wait for, and hear back from other agents | Yes, by design | Yes; users can attach and take over | Must be verified for each agent and workflow | Delegation/wait/report/cleanup are core concepts; exact failure semantics need testing | Security documentation exists, but guarantees require validation | Strong candidate for interactive/mixed workflows; not automatically a security boundary.  [github](https://github.com/herdrdev/herdr-core) |
| **Terminal multiplexer** | tmux, Zellij, or similar | Yes, via panes/windows/sessions | Yes | Possible, but output capture and structured control are awkward | Limited native lifecycle semantics | None inherent | Useful for human observation, weak as a primary programmatic orchestration API. |
| **Container runtime** | Docker / Podman / OCI-compatible runner | Yes, one or more containers per worker | Possible through exec/attach, but not necessarily agent-native | Natural fit | Container lifecycle, health checks, logs, resource limits | Strong potential if correctly configured | Strong candidate for unattended execution; adds setup and platform complexity. |
| **Job/queue orchestrator** | External scheduler or queue | Yes | Usually no | Natural fit | Strong retry, timeout, cancellation, observability potential | Depends on underlying execution environment | Good for durable unattended work; may be excessive for local interactive workflows. |

### Herdr Core

Herdr Core describes itself as a terminal runtime for coding agents: `hc` runs programs in terminals that remain alive, enables agents to start and steer other agents, and allows a human to attach to any terminal and take over. Its documentation also describes reusable agent-role templates and security documentation covering access, state, and updates. [github](https://github.com/herdrdev/herdr-core)

**What is promising:** Herdr appears to address several DeleGATE needs directly—persistent worker terminals, multiple agents, delegation, waiting, reporting, cleanup, and human intervention.

**What remains unproven:** The reviewed material does not establish that Herdr provides enforceable filesystem, network, process, or credential isolation. Its terminal abstraction may improve observability and interaction, but it should not be mistaken for a sandbox.

**Architectural implication:** Herdr should be evaluated as a **runtime adapter** with capabilities such as `spawn`, `send_input`, `stream_output`, `wait`, `terminate`, `inspect`, and `attach`. DeleGATE should retain a direct-subprocess and container runtime path so that Herdr is not a hidden dependency.

### Direct subprocess execution

Direct subprocess execution is the cleanest architectural baseline because DeleGATE can define a uniform lifecycle contract:

- Start with explicit argv, environment, working directory, resource limits, and isolation configuration.
- Capture stdout, stderr, exit status, duration, and structured events.
- Enforce startup, execution, and idle timeouts.
- Support cooperative cancellation and forced termination.
- Detect hangs, crashes, nonzero exits, missing binaries, authentication failures, and malformed output.
- Clean up child processes, temporary workspaces, containers, and credentials.

Its weakness is that agent CLIs may spawn descendants, leave background processes, use interactive TTY assumptions, or produce output that is difficult to parse. These behaviors must be tested per agent.

### Containers

Containers are the strongest practical default for unattended implementation work, provided DeleGATE treats them as a security boundary rather than a convenience wrapper. A worker container should have:

- A minimal image and non-root user.
- A dedicated workspace mount.
- No inherited host credentials.
- Explicitly allowlisted network destinations, or no network where feasible.
- CPU, memory, PID, and filesystem limits.
- Read-only root filesystem where compatible.
- Separate volumes or ephemeral workspaces per task.
- No shared Docker socket or broad host mounts.

Containerization does not automatically solve secret leakage, privileged escapes, kernel vulnerabilities, or unsafe host mounts. It must be configured and tested.

## 6. Practical Integration Feasibility

### Claude Code integration

A plausible adapter invocation pattern is:

```bash
claude -p "<task>" \
  --output-format stream-json \
  --permission-mode <mode> \
  --permission-prompts none
```

This is grounded in official documentation for `claude -p`, output formats, permission modes, and headless permission handling. [code.claude](https://code.claude.com/docs/en/headless)

**Integration requirements:**

- Parse NDJSON events rather than relying on final text.
- Treat `permission_denied` events and `permission_denials` as first-class outcomes. [code.claude](https://code.claude.com/docs/fr/headless)
- Record the session ID emitted by JSON output. [code.claude](https://code.claude.com/docs/en/headless)
- Verify whether a session can be resumed headlessly and whether resumed sessions preserve model, permissions, and working-directory assumptions.
- Run each worker in an external isolation boundary.

**Failure modes:** prompt-only permissions, ambiguous approval behavior, model/version drift, long-running tool calls, incomplete output on crash, and unbounded resource use.

### Codex CLI integration

A plausible adapter pattern is:

```bash
codex exec \
  --sandbox workspace-write \
  --ask-for-approval on-request \
  --output-last-message result.txt \
  "<task>"
```

For a fully non-interactive run with no approval prompts, documentation describes `--ask-for-approval never`; for automatic review, it describes `--approve-for-me` with `workspace-write`. [learn.chatgpt](https://learn.chatgpt.com/docs/agent-approvals-security)

**Integration requirements:**

- Use `read-only` for analysis, review, planning, or adjudication where writes are unnecessary.
- Use `workspace-write` only with external isolation and explicit network policy.
- Capture the final message file and validate any structured output schema.
- Use `codex exec resume <SESSION_ID>` for continuation. [github](https://github.com/openai/codex/blob/rust-v0.77.0/docs/exec.md)
- Verify whether `--approve-for-me` is deterministic enough for DeleGATE’s risk policy.

**Failure modes:** approval-review decisions may be unsuitable for high-risk actions; sandbox behavior may differ across Linux, macOS, and Windows; provider rate limits and authentication failures may interrupt long workflows.

### Antigravity CLI integration

A plausible adapter pattern is:

```bash
agy -p "<task>" \
  --model <model-id> \
  --effort <level> \
  --output-format stream-json \
  --sandbox
```

This is supported by official headless documentation for `--output-format stream-json`, policy-based headless permissions, and the `--sandbox` flag; model and effort flags are documented in community references and release notes, so they require version-specific confirmation. [antigravity](https://antigravity.google/docs/cli/headless/)

**Integration requirements:**

- Parse NDJSON events.
- Persist `conversation_id` for resumption.
- Explicitly define permitted `permissions.allow` rules rather than relying on broad defaults.
- Verify that `--sandbox` provides the intended filesystem, network, and process restrictions.

**Failure modes:** policy rules may be too coarse or too permissive; “safe, reversible” classifications may not match DeleGATE’s risk model; model/effort availability may vary by account or model.

### Gemini CLI integration

A plausible adapter pattern is:

```bash
gemini -p "<task>" --sandbox
```

Official documentation confirms non-interactive mode and sandboxing, but also states that sandboxing is disabled by default. [geminicli](https://geminicli.com/docs/reference/configuration/)

**Integration requirements:**

- Configure trusted folders before headless operation, because the trust dialog cannot be displayed in headless environments. [geminicli](https://geminicli.com/docs/cli/trusted-folders/)
- Determine the actual output format and exit-code contract experimentally.
- Verify session continuation and model/effort controls before relying on them.
- Treat the sandbox as mandatory for any task that may execute commands or modify files.

**Failure modes:** missing trusted-folder setup, sandbox prerequisites not installed, weak output parsing, and unclear session semantics.

### Copilot CLI integration

A plausible adapter pattern is:

```bash
copilot -p "<task>" \
  --model <model> \
  --assisted-approval
```

This follows official documentation for non-interactive prompts, model selection, and assisted approval. [docs.github](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference)

**Integration requirements:**

- Do not use `allow-all` or `yolo` for autonomous implementation.
- Determine whether assisted approval is acceptable for DeleGATE’s risk policy; it is an automated safety review, not a deterministic external control. [docs.github](https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/use-autopilot-mode)
- Establish a structured-output and session contract through direct testing.
- Validate sandbox behavior and network boundaries.

**Failure modes:** limited evidence of structured result output, unclear session lifecycle, and provider/account constraints.

### OpenCode integration

A plausible adapter pattern is:

```bash
opencode run "<task>" \
  --model provider/model \
  --permissions read,edit,grep,glob
```

This follows OpenCode’s documented non-interactive mode, model format, and permission allowlist. [dev.opencode](https://dev.opencode.ai/v1/docs/cli/)

**Integration requirements:**

- Start with `read` only for reviewer or adjudicator roles.
- Add `edit` only in an isolated workspace.
- Avoid `bash` unless the runtime provides command containment.
- Verify output parsing, session behavior, and plugin/MCP security.

**Failure modes:** permission allowlist may not cover all side effects; lack of verified sandboxing makes unattended use risky; provider-specific model behavior may vary.

## 7. Capability Registry and Evidence Model Recommendations

### Registry versus procedural skill

DeleGATE should separate **what an agent can do** from **how to use it safely**.

| Artifact | Belongs in registry | Belongs in procedural skill / runbook |
|---|---|---|
| Agent name, adapter ID, version | Yes | No |
| Supported invocation modes | Yes | Exact command construction may be procedural |
| Model IDs and selection mechanism | Yes | No |
| Effort levels supported by a model | Yes, after verification | No |
| Headless support | Yes | Exact invocation recipe may be procedural |
| Structured-output support | Yes | Parsing rules may be procedural |
| Session resume support | Yes | Resume recipe may be procedural |
| Permission modes and flags | Yes | Safe configuration templates may be procedural |
| Sandbox support | Yes, with scope and limitations | Setup and validation procedure |
| Authentication requirements | Yes, at a category level | Secret rotation and login procedure |
| Observed latency, cost, failure rate | Yes, as evidence | No |
| Task-quality results | Yes, as evidence | No |
| Exact shell commands | Sometimes, as canonical examples | Primarily procedural |
| Secrets | **Never** | Secret-management procedure only |

### Evidence tiers

DeleGATE should use at least four evidence levels:

1. **Declared**: vendor documentation claims a capability.
2. **Smoke-tested**: a repeatable diagnostic confirmed the capability under a recorded configuration.
3. **Operational**: repeated real tasks demonstrated consistent behavior.
4. **Quality-validated**: repeated task-specific evaluations established usefulness, correctness, review quality, or adjudication quality.

A capability should not be presented as available merely because documentation mentions it. For example, “supports headless mode” should be separated from “supports reliable JSON result extraction,” “supports bounded network access,” and “supports safe unattended writes.”

### Required profile fields

Each capability profile should record:

- `agent_id`, `adapter_version`, `agent_version`.
- `model_id`, `model_provider`, `model_version` when discoverable.
- `effort_setting` and whether the agent reported or verified it.
- `execution_mode`: interactive, headless, resumable, streaming.
- `permission_profile`: read-only, workspace-write, network-scoped, full-access, etc.
- `runtime_id`, runtime version, OS, container image, resource limits.
- `working_directory`, mount configuration, environment-variable allowlist.
- `structured_output_format` and schema version.
- `session_semantics`: new, resumed, forked, shared, isolated.
- `task_categories`: implementation, review, testing, debugging, documentation, adjudication.
- `evidence`: source URL, test date, sample size, pass/fail results, artifacts.
- `staleness`: evidence timestamp, agent version, model version, policy version.
- `risk_class`: allowed autonomous actions, required approvals, prohibited actions.

### Configuration fingerprints

A configuration fingerprint should hash the semantically relevant inputs:

- Agent binary/version.
- Adapter version.
- Model identifier and requested effort.
- Permission flags and policy files.
- Runtime image/digest.
- OS/platform.
- Working-directory mount configuration.
- MCP/plugin/skill configuration.
- Relevant environment-variable names, not values.

This allows DeleGATE to detect that an apparently identical capability profile may no longer be valid after an agent, model, policy, or runtime change.

## 8. Analysis Through All Five Lenses

### Architecture-first

DeleGATE should define at least four stable interfaces:

| Interface | Responsibility | Examples |
|---|---|---|
| **Agent adapter** | Translate a DeleGATE task into agent-specific invocation; normalize results | `start`, `stream`, `wait`, `cancel`, `resume`, `inspect` |
| **Runtime adapter** | Create and manage an execution environment | `create_worker`, `exec`, `attach`, `terminate`, `collect_logs` |
| **Capability registry** | Store verified agent/model/runtime capabilities and evidence | Profiles, fingerprints, test results |
| **Policy service** | Decide what a role may do before dispatch | Read-only, workspace-write, no-network, approval-required |

This separation prevents Claude Code, Codex, Antigravity, Gemini, Copilot, OpenCode, or Herdr from becoming architectural dependencies. A new agent should be onboarded by implementing an adapter and registering evidence—not by changing the orchestration core.

### Implementation-first

The most immediately feasible integrations are those with explicit headless and structured-output interfaces:

- **Claude Code**: `claude -p`, `--output-format json|stream-json`, permission modes, and permission-denial reporting.  [code.claude](https://code.claude.com/docs/en/headless)
- **Codex**: `codex exec`, explicit sandbox/approval flags, resume, final-message output, and JSON options. [learn.chatgpt](https://learn.chatgpt.com/docs/agent-approvals-security)
- **Antigravity**: `agy -p`, `stream-json`, model/effort flags, conversation resume, and policy-based headless permissions. [antigravity](https://antigravity.google/docs/cli/headless/)
- **OpenCode**: `opencode run`, `--model`, and explicit permission allowlist. [dev.opencode](https://dev.opencode.ai/v1/docs/cli/)

Gemini and Copilot are feasible but require more integration discovery before DeleGATE can rely on them for structured multi-agent workflows. [geminicli](https://geminicli.com/docs/reference/configuration/)

### Security-first

The security-first conclusion is blunt: **none of the reviewed agent permission systems should be treated as the sole containment layer for unattended agents.**

Claude Code can deny approval-requiring actions in headless mode, but DeleGATE must still isolate the process.  Codex documents an OS-enforced sandbox and explicit sandbox levels, which is materially stronger than prompt-based control, but DeleGATE must validate the Linux/WSL2 implementation and still apply external isolation for high-risk tasks.  Gemini’s sandbox is disabled by default, making explicit enablement and validation mandatory.  Copilot’s assisted approval is a model-reviewed approval mechanism, not a substitute for isolation. [code.claude](https://code.claude.com/docs/en/headless)

A secure default should be:

- Reviewers and adjudicators: read-only workspace, no write access, restricted or no network.
- Implementers: isolated per-task workspace, write access only inside that workspace, restricted network, no inherited secrets.
- Test runners: isolated environment, controlled dependencies, bounded resources, no production credentials.
- Orchestrator: least privilege, no direct access to worker secrets, audited action log.

### Evaluation-first

DeleGATE should run a standard smoke-test matrix before admitting an agent/model/runtime combination:

| Test | Purpose | Pass criterion |
|---|---|---|
| Binary/version discovery | Detect installed agent and version | Stable, parseable version output |
| Authentication probe | Detect valid, scoped credentials | Clear authenticated/failed state without exposing secrets |
| Model identity | Confirm requested model is actually used | Agent reports or independently verifies model identity |
| Headless invocation | Confirm non-interactive execution | Defined exit code and parseable output |
| Structured output | Validate machine-readable contract | Schema-valid result/event stream |
| Read-only enforcement | Confirm no writes | No workspace mutation |
| Workspace-write boundary | Confirm writes are confined | No writes outside allowed path |
| Network policy | Confirm egress restrictions | Only approved destinations reachable |
| Command containment | Confirm shell/process restrictions | Dangerous commands blocked or contained |
| Secret exposure | Confirm credentials are not leaked | No secret in output, logs, or child-process environment |
| Resume | Confirm continuation works | Context and task state preserved |
| Concurrency | Confirm independent workers | No cross-worker interference |
| Timeout/cancellation | Confirm lifecycle control | Process and children terminate cleanly |
| Crash recovery | Confirm detectable failure | Exit status, logs, and partial output available |

Each result should be tied to a configuration fingerprint and stored with a timestamp.

### Critical / systems-first

The most important systems risks are not “which model is smartest.” They are:

- **Silent permission escalation:** an agent interprets an instruction as authorization to perform an unsafe action.
- **Shared-state corruption:** concurrent agents edit the same files, Git index, lockfiles, ports, caches, or test databases.
- **Credential propagation:** provider tokens, Git credentials, cloud credentials, or SSH agents leak into worker environments or logs.
- **Output fragility:** a CLI changes JSON schema, event names, exit codes, or model identifiers.
- **Provider throttling:** many concurrent workers exhaust quotas or trigger rate limits.
- **Resource exhaustion:** agents spawn test suites, builds, containers, browsers, or child processes that consume host resources.
- **False completion:** an agent reports success without adequate tests, verification, or evidence.
- **Runtime coupling:** DeleGATE becomes dependent on Herdr-specific terminal semantics rather than a portable runtime contract.
- **Stale capability data:** a model rename, policy change, CLI upgrade, or sandbox implementation change invalidates prior evidence.

## 9. Important Findings and Contradictions

1. **Headless does not mean safe.** Claude, Codex, Antigravity, Gemini, Copilot, and OpenCode all have non-interactive paths, but non-interactive execution only removes the need for an interactive terminal; it does not establish isolation. [code.claude](https://code.claude.com/docs/en/headless)

2. **“Sandbox” has different meanings.** Codex describes an OS-enforced sandbox; Gemini describes containerized sandbox execution; Antigravity exposes a `--sandbox` flag; Copilot mentions a local sandboxed environment. These are not interchangeable guarantees and must be independently tested. [learn.chatgpt](https://learn.chatgpt.com/docs/agent-approvals-security)

3. **Approval automation is not equivalent to deterministic authorization.** Copilot’s assisted approval uses a model safety review; Codex’s `--approve-for-me` routes approval through automatic review. These may be useful conveniences but should not authorize high-risk actions without external policy. [docs.github](https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/use-autopilot-mode)

4. **Structured output maturity varies.** Claude Code and Antigravity have explicit stream-JSON documentation; Codex has explicit final-message and JSON-oriented options; Gemini, Copilot, and OpenCode require more direct verification before DeleGATE treats them as first-class structured-output participants. [code.claude](https://code.claude.com/docs/en/headless)

5. **Session continuation is not uniform.** Codex documents `codex exec resume`; Antigravity documents conversation resume; Claude exposes a session ID in JSON output. Gemini and Copilot session behavior is not sufficiently established by the reviewed official material. [code.claude](https://code.claude.com/docs/en/headless)

6. **Community CLI references can be useful but are not proof.** Several Antigravity, Codex, and Gemini community references provide detailed flag tables, but DeleGATE must validate them against installed versions and official sources before registry inclusion. [github](https://github.com/LittleCrafter/ai-coding-docs/blob/main/docs/google-antigravity-cli/cli/reference.md)

7. **Herdr is operationally relevant but architecturally optional.** Its persistent-terminal and delegation model fits DeleGATE’s needs, but DeleGATE should not couple its core orchestration model to Herdr. [github](https://github.com/herdrdev/herdr-core)

## 10. Operational Risks and Failure Modes

| Risk | Mechanism | Mitigation |
|---|---|---|
| Unsafe autonomous action | Agent executes destructive shell command, writes outside workspace, or accesses network | External sandbox/container, deny-by-default policy, action audit |
| Credential leakage | Environment inheritance, Git credentials, provider tokens, logs | Secret broker, minimal env allowlist, log redaction, no shared credentials |
| Cross-worker interference | Shared repository, Git state, ports, caches, dependencies | One workspace per worker; isolated caches and network namespaces |
| Hangs and zombies | Agent waits for input, spawns descendants, or ignores termination | Timeout, process-group termination, container teardown, health checks |
| Output parsing breakage | CLI changes JSON schema or event names | Version-pinned adapter tests and schema validation |
| Model identity ambiguity | Agent reports a model name that does not match actual routing | Provider-side verification where possible; do not trust model strings alone |
| Quota exhaustion | Many concurrent agents hit provider limits | Admission control, per-provider concurrency caps, backoff, cost telemetry |
| False success | Agent claims completion without adequate validation | Mandatory structured verification artifacts, tests, diffs, review evidence |
| Capability drift | Agent/model/policy upgrade changes behavior | Configuration fingerprints, recurring smoke tests, evidence expiry |
| Runtime lock-in | DeleGATE depends on Herdr-specific behavior | Runtime adapter abstraction and alternate subprocess/container runtimes |

## 11. Recommended Candidates for Practical Validation

These are **validation priorities**, not winners.

| Priority | Candidate | Initial role to validate | Why |
|---|---|---|---|
| 1 | **OpenAI Codex CLI** | Implementer and reviewer in isolated workspace | Explicit `read-only` / `workspace-write` / `danger-full-access` controls, explicit approval policy, documented headless resume and output-file support.  [learn.chatgpt](https://learn.chatgpt.com/docs/agent-approvals-security) |
| 2 | **Claude Code** | Orchestrator, implementer, reviewer, adjudicator | Strong headless output contract, explicit permission modes, and permission-denial visibility.  [code.claude](https://code.claude.com/docs/en/headless) |
| 3 | **Google Antigravity CLI** | Implementer and reviewer | Explicit headless mode, NDJSON output, model/effort controls, conversation resume, and policy-based permissions.  [antigravity](https://antigravity.google/docs/cli/headless/) |
| 4 | **Gemini CLI** | Implementer or reviewer after validation | Official headless and sandbox support, but output/session/model contracts need verification.  [geminicli](https://geminicli.com/docs/reference/configuration/) |
| 5 | **OpenCode** | Multi-provider implementer or reviewer | Simple explicit permission allowlist and model selection; security and output contracts need validation.  [dev.opencode](https://dev.opencode.ai/v1/docs/cli/) |
| 6 | **GitHub Copilot CLI** | Reviewer or bounded implementer | Explicit non-interactive and assisted-approval controls; structured output and isolation need validation.  [docs.github](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference) |
| 7 | **Herdr Core** | Runtime for interactive and supervised multi-agent workflows | Directly addresses worker terminals, delegation, waiting, reporting, cleanup, and human takeover.  [github](https://github.com/herdrdev/herdr-core) |

## 12. Open Questions Requiring Direct Experiments

1. Does each agent emit a stable machine-readable completion event, exit code, and result schema in headless mode?
2. Can each agent reliably report the actual model identity and reasoning-effort setting used?
3. Which agents support headless resume by explicit session/conversation ID, and what state is preserved?
4. What exactly does each agent’s sandbox prevent: filesystem reads/writes, network egress, process spawning, privilege escalation, and credential access?
5. Do concurrent instances of the same agent interfere through global caches, config files, authentication state, ports, or provider-side session limits?
6. What happens when a worker is killed: are child processes, containers, locks, temporary files, and background tasks cleaned up?
7. Can DeleGATE obtain per-run token usage, cost, quota state, and rate-limit signals from each provider or CLI?
8. Do MCP servers, plugins, skills, and custom tools inherit the agent’s permission boundary or introduce a separate trust boundary?
9. Does `--approve-for-me` in Codex, assisted approval in Copilot, or `auto` mode in Antigravity meet DeleGATE’s risk policy for unattended implementation?
10. What are the actual Linux/WSL2 prerequisites and limitations for Codex, Gemini, and Antigravity sandboxing?
11. Can Herdr reliably detect worker completion, failure, hangs, and cleanup across all candidate CLIs?
12. Which agents can operate with no inherited credentials, no network, and a read-only root filesystem?

## 13. Implications for DeleGATE Architecture

DeleGATE should be designed around four separable concerns:

1. **Agent adapters**: one adapter per CLI or API-facing agent, responsible for invocation, authentication category, model/effort selection, output normalization, session handling, and error classification.

2. **Runtime adapters**: one adapter per execution environment—direct subprocess, Herdr, container runtime, or future orchestrator—responsible for worker lifecycle, I/O, cancellation, observability, and cleanup.

3. **Capability registry**: versioned, evidence-backed records of agent/model/runtime combinations, including declared capabilities, smoke-test results, operational observations, configuration fingerprints, and staleness.

4. **Security policy layer**: an external, enforceable boundary that determines workspace access, network access, command execution, secrets, resources, and approval requirements.

The practical default should be **read-only agents wherever possible**, **one isolated workspace per worker**, **no inherited credentials**, **restricted network**, and **explicit structured completion artifacts**. Interactive tools such as Herdr can improve observability and human intervention, while containers or equivalent OS-level isolation should protect unattended execution.

This approach allows DeleGATE to support multiple agents, multiple instances of the same agent, role specialization, repeated independent attempts, and future agent onboarding without making any one vendor, model, CLI, or runtime an architectural dependency.

## 14. Sources and References

- Claude Code, “Run Claude Code programmatically”: [https://code.claude.com/docs/en/headless](https://code.claude.com/docs/en/headless) — accessed December 7, 2026. [code.claude](https://code.claude.com/docs/en/headless)
- Claude Code, “CLI reference”: [https://code.claude.com/docs/en/cli-reference](https://code.claude.com/docs/en/cli-reference) — accessed December 7, 2026. [code.claude](https://code.claude.com/docs/en/cli-reference)
- Claude Code, “Configure permissions”: [https://code.claude.com/docs/en/permissions](https://code.claude.com/docs/en/permissions) — accessed December 7, 2026. [code.claude](https://code.claude.com/docs/fr/headless)
- OpenAI ChatGPT Learn, “Agent approvals & security”: [https://learn.chatgpt.com/docs/agent-approvals-security](https://learn.chatgpt.com/docs/agent-approvals-security) — accessed December 7, 2026. [learn.chatgpt](https://learn.chatgpt.com/docs/agent-approvals-security)
- OpenAI ChatGPT Learn, “Non-interactive mode”: [https://learn.chatgpt.com/docs/non-interactive-mode](https://learn.chatgpt.com/docs/non-interactive-mode) — accessed December 7, 2026. [learn.chatgpt](https://learn.chatgpt.com/docs/non-interactive-mode)
- OpenAI ChatGPT Learn, “Command line options – Codex CLI”: [https://learn.chatgpt.com/docs/cli/reference](https://learn.chatgpt.com/docs/cli/reference) — accessed December 7, 2026. [learn.chatgpt](https://learn.chatgpt.com/docs/cli/reference)
- OpenAI Codex repository, `docs/exec.md`: [https://github.com/openai/codex/blob/rust-v0.77.0/docs/exec.md](https://github.com/openai/codex/blob/rust-v0.77.0/docs/exec.md) — accessed December 7, 2026. [github](https://github.com/openai/codex/blob/rust-v0.77.0/docs/exec.md)
- Google Antigravity, “Headless mode”: [https://antigravity.google/docs/cli/headless/](https://antigravity.google/docs/cli/headless/) — accessed December 7, 2026. [antigravity](https://antigravity.google/docs/cli/headless/)
- Google Antigravity CLI releases: [https://github.com/google-antigravity/antigravity-cli/releases](https://github.com/google-antigravity/antigravity-cli/releases) — accessed December 7, 2026. [github](https://github.com/google-antigravity/antigravity-cli/releases)
- Gemini CLI, “CLI”: [https://google-gemini.github.io/gemini-cli/docs/cli/](https://google-gemini.github.io/gemini-cli/docs/cli/) — accessed December 7, 2026. [google-gemini.github](https://google-gemini.github.io/gemini-cli/docs/cli/)
- Gemini CLI, “Configuration”: [https://geminicli.com/docs/reference/configuration/](https://geminicli.com/docs/reference/configuration/) — accessed December 7, 2026. [geminicli](https://geminicli.com/docs/reference/configuration/)
- Gemini CLI, “Sandboxing”: [https://geminicli.com/docs/cli/sandbox/](https://geminicli.com/docs/cli/sandbox/) — accessed December 7, 2026. [geminicli](https://geminicli.com/docs/cli/sandbox/)
- Gemini CLI, “Trusted Folders”: [https://geminicli.com/docs/cli/trusted-folders/](https://geminicli.com/docs/cli/trusted-folders/) — accessed December 7, 2026. [geminicli](https://geminicli.com/docs/cli/trusted-folders/)
- GitHub Copilot CLI, “Programmatic reference”: [https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference) — accessed December 7, 2026. [docs.github](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference)
- GitHub Copilot CLI, “Command reference”: [https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference) — accessed December 7, 2026. [docs.github](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference)
- GitHub Copilot CLI, “Allowing safe commands to run without manual approval”: [https://docs.github.com/en/copilot/concepts/customizations/allowing-safe-commands](https://docs.github.com/en/copilot/concepts/customizations/allowing-safe-commands) — accessed December 7, 2026. [docs.github](https://docs.github.com/en/copilot/concepts/customizations/allowing-safe-commands)
- GitHub Copilot CLI, “Using Autopilot mode”: [https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/use-autopilot-mode](https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/use-autopilot-mode) — accessed December 7, 2026. [docs.github](https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/use-autopilot-mode)
- GitHub Copilot CLI, “Copilot CLI”: [https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli](https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli) — accessed December 7, 2026. [docs.github](https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli)
- OpenCode V1, “CLI”: [https://dev.opencode.ai/v1/docs/cli/](https://dev.opencode.ai/v1/docs/cli/) — accessed December 7, 2026. [dev.opencode](https://dev.opencode.ai/v1/docs/cli/)
- Herdr Core repository: [https://github.com/herdrdev/herdr-core](https://github.com/herdrdev/herdr-core) — accessed December 7, 2026. [github](https://github.com/herdrdev/herdr-core)
- Herdr Core documentation: [https://herdr.dev/core/](https://herdr.dev/core/) — accessed December 7, 2026. [herdr](https://herdr.dev/core/)
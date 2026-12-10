**Author:** Independent Senior Researcher  
**Research Date:** 2026-12-07 (all sources accessed on this date unless otherwise noted)  
**Assignment:** Track A — Agent & Runtime Ecosystem for DeleGATE  
**Status:** External research report. No repository modifications, no installations, no production code.

---

# 1. Executive Summary

This report investigates the agent and runtime ecosystem relevant to DeleGATE’s goal of flexible multi-agent delegation. The central finding is that **no single agent or runtime currently provides all the properties DeleGATE requires**—concurrent independent instances, reliable headless non-interactive execution, enforceable permission boundaries, structured machine-readable output, session resumption, and extensibility—without significant trade-offs. The ecosystem is heterogeneous, rapidly changing, and several candidates exhibit security-sensitive behaviour in headless mode that is either undocumented or actively hazardous.

**Key findings:**

- **Headless execution is widely available but semantically inconsistent.** Claude Code, Codex CLI, Antigravity CLI, OpenCode, Copilot CLI, and Gemini CLI all offer non-interactive invocation, but the precise meaning of “headless,” “auto-approve,” and “sandbox” differs materially across products. Several agents default to permissive behaviour in headless mode when a human is absent.
- **Permission enforcement is layered but not equivalent.** Claude Code and Antigravity have built-in OS-level sandboxes (Bash sandbox and terminal sandbox, respectively) that can enforce filesystem and network boundaries. Codex uses an OS-enforced sandbox plus approval policy. OpenCode, by contrast, appears to rely on OS-level sandboxing supplied by the host rather than providing its own confinement mechanism. Copilot’s allowlist has a documented bypass. Gemini CLI has a history of severe headless trust-model vulnerabilities (CVSS 10.0) related to workspace trust and allowlist bypasses.
- **Runtime and agent responsibilities can be separated, but not perfectly.** Herdr demonstrates a clean conceptual separation between terminal layout, pane control, and agent lifecycle awareness. However, its agent-state detection depends on screen manifests or lifecycle hooks whose reliability varies by agent. Direct subprocess execution and container-based runtimes offer stronger isolation but require the orchestrator to reimplement agent-specific session and output handling.
- **Capability discovery is immature.** Most agents do not expose a reliable, machine-readable manifest of their own capabilities, permission semantics, or model identity. Capability profiles will therefore require a combination of declared metadata, smoke tests, and repeated diagnostics, with explicit evidence-level tracking.
- **No candidate is disqualified outright, but several require strict external containment.** Gemini CLI and OpenCode should not be used for unattended execution on a shared host without an external sandbox. Copilot CLI’s allowlist should not be treated as a containment boundary. Antigravity CLI has terms-of-service constraints on third-party automation that must be resolved before production use.

**Overall recommendation:** DeleGATE should adopt a **two-layer architecture**: (1) an **agent adapter layer** that normalises invocation, output parsing, session management, and capability reporting for each CLI, and (2) a **runtime adapter layer** that provides enforceable isolation (container, microVM, or OS sandbox) independent of the agent’s own controls. Claude Code, Codex CLI, and Antigravity CLI are the strongest candidates for initial validation, but none should be assumed to be the permanent orchestrator or worker. Herdr is a useful interactive orchestration prototype but is not sufficient as a security boundary.

---

# 2. Research Methodology and Source Quality

## 2.1 Source hierarchy

This report follows the priority order specified in the assignment:

1. **Official documentation** (e.g., Claude Code docs, OpenAI Codex docs, Antigravity docs, GitHub Copilot docs, Gemini CLI docs, Herdr docs).
2. **Official source repositories and release notes** (GitHub repositories, changelogs, package registries).
3. **Maintainer discussions and issue trackers** (GitHub issues, pull requests, security advisories).
4. **Reproducible technical experiments** (published test results, adapter conformance reports).
5. **Credible independent technical analysis** (security research, comparative studies).
6. **Community discussions** (labelled as anecdotal where used).

## 2.2 Evidence labelling

Every capability claim in this report is labelled as one of:

- **[Documented]** — explicitly stated in official documentation.
- **[Observed]** — reported from a reproducible test or adapter conformance run, with date and version.
- **[Inferred]** — logically deduced from documented behaviour but not directly stated.
- **[Unverified]** — could not be confirmed from primary sources.
- **[Contradicted]** — documentation and observed behaviour disagree.

## 2.3 Limitations

- No direct experiments were performed in this research environment. All observed behaviour is drawn from published adapter tests, security research, and maintainer reports.
- Version-specific behaviour is noted where available. The ecosystem changes rapidly; findings may be stale within weeks.
- Terms-of-service and licensing claims are sourced where possible but are not legal advice.

---

# 3. Agent and Model Capability Matrix

## 3.1 Overview

The following agents were investigated: Claude Code, OpenAI Codex CLI, Google Antigravity CLI (`agy`), OpenCode, GitHub Copilot CLI, and Gemini CLI. Other agents discovered during research (Cursor Agent CLI, Amp, Pi, Qwen Code, Droid, Kimi Code CLI, etc.) are noted where relevant but not exhaustively profiled.

## 3.2 Headless invocation and output formats

| Capability | Claude Code | Codex CLI | Antigravity CLI (`agy`) | OpenCode | Copilot CLI | Gemini CLI |
|---|---|---|---|---|---|---|
| **Headless flag** | `-p` **[Documented]** | `exec` subcommand **[Documented]** | `-p` (print mode) **[Documented]** | `run` subcommand **[Documented]** | `-p` **[Documented]** | Non-interactive via `--approval-mode` + output flags **[Documented]** |
| **Structured output** | `--output-format json` / `stream-json`; `--json-schema` for schema-constrained output **[Documented]** | `--json` (NDJSON); `--output-schema` for schema-constrained output **[Documented]** | `--output-format json` / `stream-json`; `--json-schema` for structured output **[Documented]** | `--format json` **[Documented]** | `--output-format=json` (JSONL) **[Documented]** | `--raw-output` required for headless; structured output less mature **[Documented/Inferred]** |
| **Session resume** | `--resume <id>` / `-r` **[Documented]** | `codex exec resume <id>` **[Documented]** | `--conversation <id>` or `--continue` / `-c` **[Documented]** | `-s <id>` (session flag) **[Documented]** | `--resume` **[Documented]** | Session resumption less clearly documented; community reports suggest limited support **[Unverified]** |
| **Model selection** | `--model` **[Documented]** | `--model` / `-m` **[Documented]** | `--model`; models include tier suffixes (e.g., `gemini-4-neon-high`) **[Documented]** | `--model` as `provider/model` with optional `#variant` **[Documented]** | `--model` **[Documented]** | `--model` **[Documented]** |
| **Reasoning effort / thinking control** | `--effort` (low/med/high/max) **[Documented]** | `-c model_reasoning_effort=` **[Documented]** | `thought_level` config option (low/medium/high/xhigh) **[Documented]** | `reasoningEffort` in config **[Documented]** | `--effort` / `--reasoning-effort` **[Documented]** | Less explicit; model-dependent **[Inferred]** |
| **Concurrent independent instances** | Yes, via separate processes/worktrees **[Documented/Inferred]** | Yes, via separate `exec` invocations **[Documented/Inferred]** | Yes; ACP supports multiple sessions in one process, and multiple processes are possible **[Documented]** | Yes, via separate `run` invocations **[Inferred]** | Yes, via separate `-p` invocations **[Inferred]** | Yes, via separate processes **[Inferred]** |

**Critical observation:** The existence of a headless flag does not guarantee that headless mode preserves the same permission semantics as interactive mode. Antigravity CLI explicitly soft-denies unapproved tools in headless mode rather than blocking indefinitely. Codex CLI’s default approval policy in a headless runtime must be set to `never` to avoid blocking forever. Gemini CLI’s headless trust model has historically failed open rather than closed.

## 3.3 Model identity and determinism

| Agent | Model identity reliability | Notes |
|---|---|---|
| **Claude Code** | Model is selected via `--model`; the exact model may be aliased or routed. **[Inferred]** The CLI does not appear to expose a machine-readable “model actually used” field in all output formats. **[Unverified]** | Model discovery via stream-JSON `initialize` control request returns `models[].value`. |
| **Codex CLI** | `--model` selects the model; `codex debug models` lists visible model slugs. The actual model used for a turn may not be directly reported in all output modes. **[Inferred]** | Config override via `-c model="<name>"` is accepted in both `exec` and app-server modes. |
| **Antigravity CLI** | `agy models` lists available models; ACP `session/new` returns `models.availableModels` with tier suffixes and `currentModelId`. This is a relatively strong model-identity surface. **[Documented]** | Model identity is reported at session creation, but post-hoc verification of the model used for a specific turn may require parsing events. **[Inferred]** |
| **OpenCode** | `opencode models` lists models; `--model` accepts `provider/model` with optional `#variant`. The model identity is explicit in the invocation. **[Documented]** | Variants work in agents, commands, and `--model`. |
| **Copilot CLI** | `--model` selects the model; `models.list` is available via headless JSON-RPC. Model identity reporting in output may be limited. **[Inferred]** | Copilot uses an auto-router in some configurations, which can obscure the actual model used. |
| **Gemini CLI** | Model selection is available, but the hardcoded “Software Engineer” persona and internal policy engine can complicate deterministic behaviour. **[Observed]** | Model identity reporting is not a strong surface. **[Unverified]** |

**Implication for DeleGATE:** Reliable model identity cannot be assumed from the invocation flag alone. Capability profiles should record the **requested model** and, where possible, the **observed model** from structured output, with an explicit evidence level.

---

# 4. Permission and Security Capability Matrix

## 4.1 Permission models and enforcement

| Agent | Permission modes / presets | Enforceable filesystem boundary | Network control | Command restrictions | Approval handling in headless | External sandbox required? |
|---|---|---|---|---|---|---|
| **Claude Code** | `manual`, `auto`, `plan`, `bypassPermissions`; Bash sandbox with filesystem and network isolation | **Yes** — Bash sandbox enforces filesystem isolation; can be disabled but not from project settings | **Yes** — network domain allowlist in Bash sandbox | Allow/deny rules; some operations never auto-approved even in bypass mode | `--dangerously-skip-permissions` bypasses approvals; auto mode uses a classifier | Recommended for defence-in-depth; not strictly required if sandbox is configured |
| **Codex CLI** | `read-only`, `workspace-write`, `danger-full-access`; approval policies `on-request`, `never`, `untrusted` (retired) | **Yes** — OS-enforced sandbox confines writes to workspace and `/tmp`; `writable_roots` can widen | **Yes** — network off by default; can be enabled | Approval policy controls commands; sandbox scopes blast radius | `never` + writable sandbox mode is the orchestrated equivalent of `--full-auto` | Recommended; sandbox is strong but not a full credential boundary |
| **Antigravity CLI (`agy`)** | `default`, `accept-edits`, `auto`, `plan`; Turbo / YOLO mode | **Yes** — terminal sandbox uses OS-level container boundary (namespaces on Linux, Seatbelt on macOS, AppContainer on Windows) | **Yes** — network access limited to approved domains | Command allow/deny rules; soft-deny in headless mode | `--dangerously-skip-permissions` disables sandbox and approvals | Recommended; sandbox is strong but terms-of-service constraints apply |
| **OpenCode** | `tools` and `permission` config; no built-in OS sandbox reported | **No** — relies on OS-level sandbox supplied by host; “opencode has no OS sandbox” | **No built-in network control**; depends on host sandbox | Command-name deny-list via `permission.bash` (a floor, not a boundary) | Auto in `run` mode; `--dangerously-skip-permissions` available | **Yes** — external sandbox is mandatory for untrusted or unattended use |
| **Copilot CLI** | Manual approval, granular allow/deny, full auto-approval | **No built-in OS sandbox**; filesystem access depends on process privileges | No built-in network control | Allowlist (`--allow-tool`) and denylist (`--deny-tool`); deny takes precedence but has known bypasses | `--allow-all-tools` skips prompts; dangerous outside containers | **Yes** — allowlist is one layer, not a containment boundary |
| **Gemini CLI** | `default`, `auto_edit`, `plan`, `yolo`; `--sandbox` flag | **Partial** — sandbox mode available but historically brittle; headless defaults can be permissive | Sandbox-dependent; not consistently enforced | Approval modes and policies; allowlist bypasses have been reported (CVSS 10.0) | `--approval-mode yolo` auto-approves everything; headless requires `--raw-output` and often `--yolo` | **Yes** — external sandbox is strongly recommended given security history |

## 4.2 Security-relevant findings

**Claude Code:** The Bash sandbox is a genuine enforcement layer, but it can be disabled via `sandbox.filesystem.disabled` in managed or user settings. When filesystem isolation is off, sandboxed commands can write to shell startup files, `$PATH` executables, or `~/.claude/settings.json` and escalate their own access on the next run. This is a **self-escalation risk** if filesystem isolation is disabled. DeleGATE should treat filesystem isolation as mandatory for unattended Claude Code workers.

**Codex CLI:** The OS-enforced sandbox confines writes to the workspace and `/tmp` by default. `danger-full-access` disables the sandbox entirely and should only be used inside an external container. The approval policy `never` is necessary for headless execution to avoid blocking on approval requests. The combination of `never` + `workspace-write` is the closest orchestrated equivalent to `--full-auto`.

**Antigravity CLI:** The terminal sandbox is default-on and isolates shell commands at the OS level. Sensitive paths such as `~/.ssh`, `.env`, and `~/.git-credentials` are blocked by default. However, Turbo / YOLO mode disables both the sandbox and approvals. Headless mode soft-denies unapproved tools rather than blocking, which means a run can continue with reduced capability rather than failing explicitly. This is **operationally convenient but potentially misleading**: a worker may appear to succeed while silently skipping required actions.

**OpenCode:** There is no built-in OS sandbox. The project’s own security posture appears to assume an external sandbox is the real guard. For DeleGATE, OpenCode should **not** be used for unattended execution without a container or microVM boundary. Its `permission.bash` deny-list is described as “a floor, not a filesystem boundary”.

**Copilot CLI:** The allowlist can be bypassed via environment-variable injection (e.g., `env curl ... | env sh`), because `env` is auto-approved and the validator treats `curl` and `sh` as arguments rather than commands. GitHub closed this as a “known issue”. The allowlist should be treated as **one layer of defence-in-depth**, not a containment boundary. Copilot CLI is therefore **unsuitable for unattended execution on a shared host** without an external sandbox.

**Gemini CLI:** A CVSS 10.0 vulnerability in headless CI mode allowed pre-sandbox host-level code execution via a malicious `.gemini/.env` file, because workspace trust was not enforced when no interactive terminal was present. A separate issue involved allowlist bypasses where generic entries such as `run_shell_command` acted as wildcards. These have been patched, but the pattern indicates that **headless trust models in Gemini CLI have historically failed open**. External sandboxing is mandatory for any serious use.

---

# 5. Runtime and Orchestration Comparison

## 5.1 Herdr

Herdr is an open-source terminal multiplexer and runtime designed for running multiple coding agents concurrently. It keeps agents in real terminal panes with persistent sessions, exposes agent-aware states (`working`, `blocked`, `done`, `idle`), and allows scripts or other agents to control workers via a socket API.

**Strengths:**

- Clean conceptual separation between **layout**, **pane**, and **agent** primitives.
- Agent lifecycle awareness: `agent start`, `agent prompt`, `agent wait`, `agent send-keys`.
- Supports a wide range of agent kinds, including Claude, Codex, Gemini, Copilot, OpenCode, Antigravity, and others.
- Persistent sessions and detach/reattach, similar to tmux.

**Limitations:**

- Agent state detection relies on **screen manifests** or **lifecycle hooks**. For agents without complete lifecycle hooks (including Claude Code, Codex, Copilot CLI, and Antigravity CLI), Herdr uses screen scraping, which may miss permission approval results or interrupt transitions.
- Herdr is **not a security boundary**. It manages processes but does not provide filesystem, network, or credential isolation. An agent running under Herdr has the same OS privileges as the Herdr process.
- Automation is designed primarily for interactive orchestration, not for enforced unattended execution. The `agent prompt` and `agent wait` primitives are useful, but they do not enforce permission policies.

**Assessment:** Herdr is valuable as a **prototype orchestration layer** and for interactive multi-agent workflows. It demonstrates that agent and runtime responsibilities can be separated conceptually. However, DeleGATE should not rely on Herdr as the sole runtime for unattended execution. A container or microVM layer is still required for enforceable isolation.

## 5.2 Direct subprocess execution

Direct subprocess execution (e.g., spawning `claude -p`, `codex exec`, `agy -p`, `opencode run`, `copilot -p`) offers maximum control and minimal overhead. The orchestrator can manage process lifecycle, capture stdout/stderr, enforce timeouts, and parse structured output.

**Strengths:**

- Full control over working directory, environment variables, and process signals.
- Easy integration with structured output formats (`--output-format json`, `--json`, etc.).
- No additional runtime dependency beyond the OS.

**Limitations:**

- **No isolation.** The agent inherits the orchestrator’s filesystem, network, and credentials. This is acceptable only in a disposable container or VM.
- Session management must be implemented by the orchestrator (capturing session IDs, resuming with the correct flags).
- Lost or unresponsive workers must be detected via timeouts and heartbeat mechanisms; there is no built-in supervision.
- Concurrent instances must be managed carefully to avoid workspace conflicts (e.g., separate worktrees or directories).

**Assessment:** Direct subprocess execution is the **simplest integration pattern** and should be the baseline for DeleGATE’s agent adapter layer. It must be paired with a container or microVM runtime for any untrusted or unattended execution.

## 5.3 Container-based execution

Container-based execution (Docker, Podman, microVMs such as Firecracker, E2B, Daytona, etc.) provides the strongest available isolation for coding agents. Docker Sandboxes, for example, run agents in microVMs with hypervisor, network, Docker Engine, workspace, and credential isolation layers.

**Strengths:**

- **Enforceable filesystem, network, and credential boundaries** independent of the agent’s own controls.
- Ephemeral environments: each task can get a fresh container, eliminating cross-task contamination.
- Network policy enforcement (deny-by-default egress, domain allowlists) at the container level.
- Credential isolation: real API keys can be held on the host and injected via a proxy, so they never enter the sandbox.

**Limitations:**

- Higher operational complexity: image management, volume mounts, network policies, and resource limits.
- Interactive terminal control is harder; agents that expect a TTY may need a PTY bridge.
- Some agents have authentication flows that are awkward in containers (e.g., browser-based OAuth). Copilot CLI defaults to device-code flow in headless environments, which helps.
- Performance overhead (though microVMs are lighter than full VMs).

**Assessment:** Container-based execution is **mandatory** for any agent that lacks a robust built-in sandbox (OpenCode, Copilot CLI, Gemini CLI in untrusted contexts) and **strongly recommended** for all agents as a defence-in-depth layer. DeleGATE’s runtime adapter layer should abstract over Docker, Podman, and microVM backends so that the agent adapter does not need to know which runtime is in use.

## 5.4 Runtime comparison table

| Runtime | Process lifecycle | Multiple workers | Interactive control | Headless | Completion detection | Isolation | Cross-platform | Suitability for DeleGATE |
|---|---|---|---|---|---|---|---|---|
| **Herdr** | Strong (persistent panes) | Strong | Strong (native terminal) | Moderate (screen scraping) | Agent state via hooks/manifests | **None** (process-level only) | Linux, macOS (Windows unclear) | Prototype / interactive orchestration |
| **Direct subprocess** | Orchestrator-managed | Manual | Via PTY if needed | Strong | stdout/stderr + exit codes | **None** (inherits host) | Yes | Baseline adapter; requires external sandbox |
| **Docker / Podman** | Container-managed | Strong | Via `docker exec` / PTY | Strong | Exit codes + logs | **Strong** (namespaces, cgroups, network policy) | Yes (Linux primary; Docker Desktop for others) | Recommended runtime layer |
| **MicroVM (Firecracker, E2B, etc.)** | VM-managed | Strong | Via API / PTY | Strong | API events | **Very strong** (hypervisor) | Cloud / Linux | Strong for high-security unattended execution |
| **tmux / screen** | Process-level | Manual | Strong | Weak | Manual polling | **None** | Yes | Not recommended as primary runtime |

---

# 6. Practical Integration Feasibility

## 6.1 Claude Code

**Invocation:** `claude -p "<prompt>" --output-format json --model <model> --effort <level>`.

**Session management:** Capture `session_id` from JSON output, resume with `claude -p "..." --resume <session_id>`.

**Permission configuration:** Use `--permission-mode` with `auto` or `manual` plus Bash sandbox. For unattended execution, `--permission-mode auto` with sandbox enabled is safer than `--dangerously-skip-permissions`. The sandbox provides filesystem and network isolation.

**Structured output:** `--output-format json` returns a single object with result, session ID, and metadata. `--json-schema` can constrain the output to a schema.

**Limitations:** Model identity may not be explicitly reported in all output formats. The `--dangerously-skip-permissions` flag disables all approvals and should only be used inside an isolated container. Auto mode uses a classifier, which may not be perfectly reliable for security-critical decisions.

**Integration complexity:** Low to moderate. The CLI is well-documented and designed for headless automation. The main challenge is ensuring that the sandbox configuration is correct and that the orchestrator does not accidentally inherit host credentials.

## 6.2 Codex CLI

**Invocation:** `codex exec --json --sandbox workspace-write -c approval_policy="never" --model <model> --cd <path> -- <prompt>`.

**Session management:** `codex exec resume <session_id> --json -- <prompt>`. The session ID is a UUID stored in `~/.codex/sessions/...`; it may need to be extracted from the JSONL output or the filesystem.

**Permission configuration:** `workspace-write` sandbox + `never` approval is the orchestrated-run equivalent of `--full-auto`. `read-only` is available for review or planning tasks.

**Structured output:** `--json` emits NDJSON events; `--output-schema` can constrain output to a JSON Schema.

**Limitations:** The approval policy must be set correctly for headless mode, otherwise the process blocks indefinitely. `codex exec` is per-turn; session resumption requires capturing the session ID. `danger-full-access` should only be used inside an external sandbox.

**Integration complexity:** Moderate. The CLI is designed for automation, but the configuration surface (TOML config, approval policy, sandbox mode) requires careful handling. The per-turn `exec` model is straightforward for an orchestrator to manage.

## 6.3 Antigravity CLI (`agy`)

**Invocation:** `agy -p "<prompt>" --output-format json --model <model> --sandbox`.

**Session management:** Capture `conversation_id` from JSON output; resume with `agy --conversation <id>`. `--continue` resumes the most recent conversation.

**Permission configuration:** Use `--sandbox` to enable the terminal sandbox. Avoid `--dangerously-skip-permissions` unless inside an external sandbox. Headless mode soft-denies unapproved tools, so the orchestrator should inspect the output for denials.

**Structured output:** `--output-format json` returns a single JSON object with `conversation_id` and `structured_output`. `--json-schema` can constrain output.

**Limitations:** Terms-of-service constraints on third-party automation: Google’s Antigravity Terms, section 6, prohibits “using third party software, tools, or services to access the Service” and may result in account suspension. This is a **serious constraint** for DeleGATE and must be resolved with Google or avoided for production use. The CLI also has no native abort mechanism in some adapter reports.

**Integration complexity:** Moderate to high. The CLI is technically capable, but the terms-of-service risk and the soft-deny behaviour in headless mode require careful handling. It is a strong technical candidate but a **high-risk production candidate**.

## 6.4 OpenCode

**Invocation:** `opencode run --format json --model <provider/model> --agent <agent> "<prompt>"`.

**Session management:** `-s <id>` for session resume.

**Permission configuration:** No built-in OS sandbox; must be run inside a container or microVM. The `permission` config and `OPENCODE_PERMISSION` environment variable provide command-level restrictions, but these are not a containment boundary.

**Structured output:** `--format json` returns JSON; the schema and reliability are less well-documented than Claude Code or Codex.

**Limitations:** The absence of a built-in sandbox is the primary disqualifier for unattended execution without external containment. The model selection mechanism is flexible (`provider/model#variant`) but requires the orchestrator to know the provider and model names.

**Integration complexity:** Low from a CLI perspective, but high from a security perspective. OpenCode is suitable only inside a container.

## 6.5 Copilot CLI

**Invocation:** `copilot -p "<prompt>" --allow-tool 'shell(npm test)' --deny-tool 'shell(git push)' --output-format=json`.

**Session management:** `--resume` is available.

**Permission configuration:** The allowlist is granular but bypassable. `--allow-all-tools` should only be used inside a container. The deny list takes precedence over the allow list, but the `env` bypass is a known limitation.

**Structured output:** `--output-format=json` (JSONL) is available.

**Limitations:** The allowlist is not a containment boundary. Copilot CLI is **not suitable for unattended execution on a shared host** without an external sandbox. The authentication flow in headless environments defaults to device code, which is manageable but requires a PAT with Copilot Requests.

**Integration complexity:** Low. The CLI is designed for scripting, but the security limitations are significant.

## 6.6 Gemini CLI

**Invocation:** Headless mode requires `--approval-mode` (e.g., `auto_edit` or `yolo`) and `--raw-output` for stable output.

**Session management:** Less clearly documented than other agents. Community reports suggest limited session resumption support【Unverified】.

**Permission configuration:** `--sandbox` is available, but the headless trust model has historically failed open. The `--approval-mode yolo` flag auto-approves everything and is dangerous outside a container.

**Structured output:** Structured output is possible but less mature than Claude Code or Codex. The hardcoded “Software Engineer” persona can interfere with non-coding tasks.

**Limitations:** The CVSS 10.0 vulnerability and allowlist bypasses make Gemini CLI **unsuitable for unattended execution without an external sandbox**. The CLI is optimised for interactive developer usage, not programmatic control.

**Integration complexity:** Moderate to high due to security concerns and less mature automation surfaces.

---

# 7. Capability Registry and Evidence Model Recommendations

## 7.1 What belongs in a registry vs. a skill

A **capability registry** should contain **stable, machine-readable metadata** about each agent–model–runtime combination. A **procedural skill** should contain the **know-how** for invoking, parsing, and handling the agent in a specific context.

**Registry fields:**

- **Agent identity:** name, CLI version, vendor.
- **Model identity:** requested model selector, observed model identifier (where available), model family.
- **Effort setting:** reasoning effort / thinking level.
- **Execution mode:** headless / interactive / ACP; approval policy; sandbox mode.
- **Permission configuration:** exact flags used, whether sandbox is enabled, whether approvals are disabled.
- **Runtime:** direct subprocess / Herdr / Docker / microVM; OS; container image digest.
- **Capabilities:** structured output format, session resume support, concurrent instance support, tool restrictions, MCP/plugin support.
- **Evidence quality:** declared / smoke-tested / diagnostically validated / production-observed.
- **Configuration fingerprint:** hash of the exact flags, config files, and environment variables used.
- **Evidence expiration:** timestamp and staleness policy.

**Skill content:**

- Exact command lines and argument ordering.
- How to parse the output format (including edge cases and error handling).
- How to handle session resumption (which ID to capture, where to store it).
- How to detect failures (exit codes, error events, soft-deny signals).
- How to configure the sandbox for the specific agent.
- Known limitations and workarounds.

## 7.2 Evidence levels

Following the model observed in the ecosystem:

| Level | Definition | Example |
|---|---|---|
| **Declared** | Documented by the vendor, not independently verified. | “Claude Code supports `--output-format json`.” |
| **Smoke-tested** | A minimal invocation has been run successfully, with output captured. | “`claude -p "reply PONG" --output-format json` returned a valid JSON object with `session_id`.” |
| **Diagnostically validated** | A repeated, scripted test that exercises the capability and checks the result. | “Session resume was tested across three turns; the third turn correctly referenced content from the first.” |
| **Production-observed** | Evidence from real DeleGATE tasks, with success/failure metrics. | “Codex CLI completed 87% of implementation tasks over 30 runs, with 3 timeouts and 1 sandbox denial.” |

## 7.3 Configuration fingerprints

A configuration fingerprint should be a hash of:

- CLI version (from `--version` or equivalent).
- Exact flags and their values.
- Relevant environment variables (names only, not values, to avoid leaking secrets).
- Config file paths and their content hashes.
- Runtime image digest (for containerised execution).
- OS and kernel version.

This allows DeleGATE to detect when a capability profile was established under a different configuration and to invalidate stale evidence.

## 7.4 Model identity verification

Because model identity is not always reliably reported, the registry should distinguish:

- **Requested model:** the selector passed on the command line.
- **Reported model:** the model identifier in structured output (if available).
- **Inferred model:** deduced from behaviour, version strings, or account tier (lowest confidence).

Evidence should be tagged with the identity level. A profile that only has “requested model” evidence should not be used for tasks where model identity is critical.

---

# 8. Analysis Through All Five Lenses

## 8.1 Lens 1 — Architecture-first

**Separation of agent and runtime adapters.** The ecosystem supports a clean separation: agent adapters handle CLI invocation, output parsing, session management, and permission configuration; runtime adapters handle isolation, process lifecycle, and resource management. Herdr’s primitive model (layout / pane / agent) is a useful conceptual reference, but DeleGATE should go further by treating the runtime as an independent, pluggable layer.

**Stable interfaces.** The agent adapter interface should be narrow: `invoke(prompt, config) → result`, `resume(session_id, prompt) → result`, `capabilities() → manifest`, `smoke_test() → evidence`. The runtime adapter interface should be: `start_worker(image, mounts, network_policy) → handle`, `stop_worker(handle)`, `exec(handle, command)`, `logs(handle)`.

**Extensibility.** New agents can be onboarded by implementing the adapter interface. The registry should be data-driven so that capability profiles can be added without changing code.

**Avoiding vendor coupling.** No agent should be hard-coded as the orchestrator. Claude Code is a strong candidate for initial experiments, but the architecture should allow Codex, Antigravity, or a non-agent orchestrator (e.g., a Python service) to take that role.

## 8.2 Lens 2 — Implementation-first

**Exact CLI behaviour.** The CLI surfaces are documented well enough to build adapters, but several quirks require attention:

- Claude Code: `--resume` works with `-p`; the session ID must be captured from JSON output.
- Codex CLI: `codex exec` is per-turn; approval policy must be `never` for headless.
- Antigravity: `--conversation` resumes by ID; `--continue` resumes the most recent conversation.
- OpenCode: `run` subcommand with `--format json`; no OS sandbox.
- Copilot: `-p` with `--allow-tool` / `--deny-tool`; allowlist bypass known.

**Process and session management.** Direct subprocess execution is the simplest pattern. The orchestrator must capture session IDs, enforce timeouts, and handle lost workers. Container-based execution adds complexity but provides essential isolation.

**Implementation complexity.** Claude Code and Codex CLI are the easiest to integrate because of their mature headless modes and structured output. Antigravity is technically capable but has terms-of-service risk. OpenCode is simple to invoke but requires an external sandbox. Copilot and Gemini require careful security handling.

## 8.3 Lens 3 — Security-first

**Enforceable boundaries.** Only Claude Code (Bash sandbox), Codex CLI (OS sandbox), and Antigravity (terminal sandbox) provide built-in enforceable boundaries. OpenCode, Copilot CLI, and Gemini CLI do not provide a reliable containment boundary and must be externally sandboxed.

**Credential exposure.** All agents inherit credentials from their environment unless the runtime isolates them. Container-based runtimes with credential proxies (e.g., Docker Sandboxes, Foundry Sandbox) are the strongest option.

**Concurrent agents.** Concurrent agents sharing a workspace can interfere with each other’s changes. Worktree-per-agent or container-per-agent isolation is necessary. Codex CLI’s `writable_roots` can widen the sandbox, but this also widens the blast radius if the agent misbehaves.

**Unsolvable through prompts.** No prompt or skill can enforce a filesystem or network boundary. Only an external sandbox or a built-in OS-level sandbox can do that. DeleGATE should never rely on prompt instructions for security.

## 8.4 Lens 4 — Evaluation-first

**Capability verification.** A capability should not be considered “supported” until it has at least a smoke test and, ideally, a diagnostic test. For example, “session resume” should be tested across three turns, not just by checking that the `--resume` flag exists.

**Configuration fingerprints.** Every evidence record should include a fingerprint of the CLI version, flags, and runtime image. This allows DeleGATE to detect when a model or CLI update invalidates existing evidence.

**Avoiding unsupported claims.** The registry should use the evidence levels defined in §7.2. A capability profile with only “declared” evidence should be treated as a hypothesis, not a fact.

**Detecting model changes.** Where possible, the orchestrator should capture the reported model identity from structured output. If the reported model differs from the requested model, the evidence should be flagged.

## 8.5 Lens 5 — Critical / Systems-first

**Hidden dependencies.** Headless modes often depend on undocumented internal state:

- Claude Code’s auto mode uses a classifier model whose behaviour is not fully specified.
- Codex CLI’s approval policy interacts with the sandbox in non-obvious ways; `never` + `read-only` would let the agent run but silently fail every write.
- Antigravity’s headless mode soft-denies unapproved tools, which can cause silent partial execution.
- Gemini CLI’s headless trust model has historically failed open.

**Failure modes.** The most dangerous failure mode is **silent partial execution**: the agent appears to succeed but has skipped critical actions because a tool was denied or a permission prompt was auto-rejected. DeleGATE must inspect structured output for denial events, not just exit codes.

**Rate limits and provider restrictions.** Concurrent instances of the same agent may hit provider rate limits. Claude Code, Codex, and Copilot all have subscription-based quotas; the orchestrator should monitor usage and back off. Antigravity’s terms-of-service explicitly restrict third-party automation, which is a **provider-level restriction** that cannot be solved technically.

**Maintenance burden.** Each agent CLI changes frequently. Adapters will need regular updates. The registry should track CLI versions and invalidate evidence when versions change.

**Unsuitable-in-practice cases.** An agent that is technically capable may be unsuitable because of:

- Terms-of-service restrictions (Antigravity).
- Security vulnerabilities in headless mode (Gemini CLI).
- Lack of a containment boundary (OpenCode, Copilot CLI).
- Unreliable session resumption (Gemini CLI, possibly OpenCode).

---

# 9. Important Findings and Contradictions

## 9.1 Findings

1. **Headless ≠ safe.** Several agents default to permissive or fail-open behaviour in headless mode. The absence of a human at the TTY changes the security semantics, and not all agents handle this gracefully.
2. **Built-in sandboxes are valuable but not sufficient.** Claude Code’s Bash sandbox and Antigravity’s terminal sandbox are strong layers, but they can be disabled or bypassed. They should be complemented by an external runtime boundary.
3. **Allowlists are not containment boundaries.** Copilot’s allowlist bypass and Gemini’s allowlist wildcard issue demonstrate that command-level filtering is not a substitute for OS-level isolation.
4. **Session management is heterogeneous.** Each agent has a different session ID format and resume mechanism. The adapter layer must normalise this.
5. **Herdr is a useful orchestration prototype but not a security runtime.** It demonstrates the separation of concerns but does not provide isolation.
6. **Capability discovery requires active testing.** Vendor documentation is a starting point, but smoke tests and diagnostic tests are necessary to establish operational capabilities.

## 9.2 Contradictions and tensions

| Tension | Detail | Implication |
|---|---|---|
| **Antigravity capability vs. terms of service** | Technically strong headless CLI with sandbox and structured output, but ToS restricts third-party automation. | Cannot be used in production without legal resolution; high-risk for DeleGATE. |
| **Codex sandbox strength vs. configuration complexity** | OS-enforced sandbox is strong, but approval policy and sandbox mode must be correctly paired. | Misconfiguration can cause silent failures or excessive permissions. |
| **Claude Code auto mode vs. security** | Auto mode reduces prompt fatigue but relies on a classifier that may not be perfectly reliable. | For security-critical tasks, manual mode + sandbox may be safer, at the cost of interactivity. |
| **Herdr automation vs. state reliability** | Herdr can automate agents, but state detection for several agents relies on screen scraping. | Automation may miss permission denials or interrupt transitions. |
| **OpenCode simplicity vs. security** | Easy to invoke but no built-in sandbox. | Requires external containment; not suitable for bare-metal unattended execution. |

---

# 10. Operational Risks and Failure Modes

| Risk | Affected agents | Severity | Mitigation |
|---|---|---|---|
| **Silent partial execution** (tool soft-denied, agent continues) | Antigravity (headless soft-deny), Copilot (allowlist bypass) | High | Inspect structured output for denial events; treat missing expected actions as failure. |
| **Approval blocking** (headless process hangs waiting for approval) | Codex CLI if approval policy not `never`; Claude Code in manual mode | High | Set approval policy explicitly; use timeouts and heartbeat detection. |
| **Credential leakage** | All agents if run outside a sandbox | Critical | Use container with credential proxy; never expose host credentials to the agent. |
| **Cross-agent workspace interference** | Concurrent agents sharing a workspace | Medium | Worktree-per-agent or container-per-agent isolation. |
| **Rate limit exhaustion** | Multiple concurrent instances of the same provider | Medium | Usage monitoring; backoff; provider-specific quotas. |
| **CLI version drift** | All agents | Medium | Pin versions; fingerprint configurations; invalidate evidence on version change. |
| **Terms-of-service violation** | Antigravity | High | Legal review; avoid for production until resolved. |
| **Security vulnerability in headless trust model** | Gemini CLI (historical), OpenCode (no sandbox) | Critical | External sandbox mandatory. |
| **Lost/unresponsive worker** | Direct subprocess, Herdr | Medium | Timeouts, heartbeats, process supervision. |
| **Model identity ambiguity** | Claude Code, Copilot (auto-router) | Low–Medium | Capture reported model where possible; treat requested model as primary evidence. |

---

# 11. Recommended Candidates for Practical Validation

## 11.1 Primary candidates

| Candidate | Rationale | What to validate |
|---|---|---|
| **Claude Code** | Mature headless mode, structured output, session resume, built-in Bash sandbox. | Headless invocation with `--output-format json`; sandbox configuration; session resume across three turns; model identity reporting. |
| **Codex CLI** | Strong OS-level sandbox, per-turn `exec` model, structured output with schema support. | `codex exec` with `never` approval + `workspace-write`; session resume; `--output-schema`; behaviour under concurrent instances. |
| **Antigravity CLI** | Strong sandbox, ACP protocol, structured output, model tier reporting. | Headless `-p` mode; soft-deny behaviour; session resume; **terms-of-service review** before any production use. |

## 11.2 Secondary candidates (with external sandbox)

| Candidate | Rationale | What to validate |
|---|---|---|
| **OpenCode** | Simple CLI, flexible model selection, but no built-in sandbox. | Behaviour inside a Docker container; output parsing reliability; session resume. |
| **Copilot CLI** | Granular allowlist, headless mode, but allowlist bypass known. | Behaviour inside a container; whether deny rules can be strengthened; authentication in headless environments. |

## 11.3 Not recommended for initial validation

| Candidate | Reason |
|---|---|
| **Gemini CLI** | History of severe headless trust-model vulnerabilities; less mature automation surfaces. Not suitable for unattended execution without extensive external sandboxing and auditing. |
| **Herdr as sole runtime** | Useful for interactive orchestration, but not a security boundary. Can be used as a prototype layer alongside a container runtime. |

---

# 12. Open Questions Requiring Direct Experiments

1. **Does Claude Code’s auto mode classifier consistently deny dangerous operations in headless mode?** A controlled test with a known-dangerous command (e.g., `rm -rf /tmp/test`) should be run to observe whether the classifier blocks it.
2. **What is the exact behaviour of Antigravity CLI when a tool is soft-denied?** Does it exit with a non-zero code, emit a structured denial event, or silently continue? A test with a shell command that requires approval should be run.
3. **Can Codex CLI’s `workspace-write` sandbox be escaped via writable `$PATH` or shell startup files?** A test that attempts to modify a file outside the workspace through a shell startup file should be run.
4. **How reliable is session resumption across all agents after a process restart?** A three-turn test with a process restart between turns should be run for each agent.
5. **Does OpenCode’s `permission` config actually prevent command execution in practice, or is it merely advisory?** A test with a denied command should be run inside a container to observe whether the command is blocked or merely logged.
6. **What is the exact authentication flow for Copilot CLI in a headless container?** A test with a fine-grained PAT should be run to confirm that `COPILOT_GITHUB_TOKEN` works without browser interaction.
7. **Can Herdr reliably detect completion and failure for Claude Code and Codex CLI?** A test with a known failing task should be run to observe whether Herdr reports `blocked` or `done` correctly.
8. **Does Gemini CLI’s `--sandbox` flag actually enforce network isolation in headless mode?** A test that attempts to reach an unapproved domain should be run inside a container to observe whether the connection is blocked.

---

# 13. Implications for DeleGATE Architecture

## 13.1 Two-layer adapter architecture

DeleGATE should adopt a **two-layer architecture**:

1. **Agent adapter layer:** Normalises invocation, output parsing, session management, and capability reporting for each agent. The adapter interface should be narrow and stable.
2. **Runtime adapter layer:** Provides enforceable isolation (container, microVM, or OS sandbox) independent of the agent’s own controls. The runtime adapter should abstract over Docker, Podman, and microVM backends.

This separation ensures that agents can be onboarded without redesigning the runtime, and runtimes can be swapped without changing agent adapters.

## 13.2 Mandatory external sandbox for untrusted agents

No agent should be run in unattended mode on a shared host without an external sandbox. Even agents with built-in sandboxes (Claude Code, Codex, Antigravity) should be run inside a container or microVM for defence-in-depth. Agents without built-in sandboxes (OpenCode, Copilot CLI, Gemini CLI) **must** be externally sandboxed.

## 13.3 Capability registry with evidence levels

The registry should be data-driven and should track evidence levels (declared → smoke-tested → diagnostically validated → production-observed). Configuration fingerprints should be used to detect staleness. Model identity should be recorded at the highest level of confidence available.

## 13.4 Orchestrator neutrality

Claude Code should not be the permanent orchestrator. The orchestrator should be a separate service (e.g., a Python or Go process) that uses the agent adapter layer to invoke workers. This allows the orchestrator to be tested independently and avoids coupling the system to any single agent’s session model.

## 13.5 Structured output as the contract

The orchestrator should rely on structured output (JSON, NDJSON) rather than human-readable text. This is essential for reliable completion detection, failure detection, and denial detection. Where an agent’s structured output is unreliable, the adapter should add a post-processing layer.

## 13.6 Terms-of-service review

Antigravity CLI’s terms-of-service restriction on third-party automation must be resolved before it is used in production. This is a **blocking issue** for Antigravity, regardless of its technical capabilities.

---

# 14. Sources and References

| # | Source | URL | Date | Type |
|---|---|---|---|---|
| 1 | Claude Code — 配置沙箱化的 Bash 工具 | `https://code.claude.com/docs/zh-CN/sandboxing` | 2026-11-21 | Official docs |
| 2 | Claude Code — 选择权限模式 | `https://code.claude.com/docs/zh-CN/permission-modes` | 2026-12-03 | Official docs |
| 3 | Claude Code — Choose a permission mode | `https://code.claude.com/docs/en/permission-modes` | 2026-12-05 | Official docs |
| 4 | Claude Code headless reference (community mirror) | `https://github.com/modu-ai/moai-adk/.../claude-code-headless-official.md` | 2026-01-06 | Community reference (cross-checked with official docs) |
| 5 | Claude Code headless examples | `https://institute.sfeir.com/.../headless-mode` | 2026-02-20 | Technical analysis |
| 6 | OpenAI Codex — Agent approvals & security | `https://learn.chatgpt.com/docs/llms-full.txt` | Current | Official docs |
| 7 | Codex CLI provider adapter (approval policy and sandbox) | `https://pkg.go.dev/github.com/hollis-labs/go-providers/provider@v0.45.0` | 2026-10-02 | Adapter conformance report |
| 8 | Codex CLI session resume conformance | `https://github.com/cpuchip/loom/blob/.../codex.go` | 2026-07-21 | Adapter conformance report |
| 9 | Codex CLI structured output (`--output-schema`) | `https://developer-doc.qiniu.com/.../codex` | 2026-11-06 | Technical documentation |
| 10 | Antigravity CLI — ACP / headless protocol test | `https://github.com/op7418/codepilot/blob/.../antigravity-acp-poc/README.md` | 2026-12-03 | Reproducible experiment |
| 11 | Antigravity — Terminal sandbox | `https://antigravity.google/docs/sandbox/` | Current | Official docs |
| 12 | Antigravity — Headless mode | `https://antigravity.google/docs/cli/conversations` (referenced) | Current | Official docs |
| 13 | Antigravity — Terms of service discussion | `https://github.com/.../Google's agents: Gemini CLI and Antigravity` | 2026-12-04 | Community analysis (sourced to ToS) |
| 14 | OpenCode CLI primitive | `https://raw.githubusercontent.com/.../opencode-cli` | 2026-10-14 | Adapter specification |
| 15 | OpenCode sandbox limitations | `https://raw.githubusercontent.com/.../HIVE_CLAUDE_DANGEROUSLY_BYPASS...` | 2026-09-08 | Security analysis |
| 16 | OpenCode parameter comparison | `https://raw.githubusercontent.com/ScottRBK/agent-shell/.../agent_parameter_comparison.md` | 2026-08-05 | Adapter conformance report |
| 17 | Copilot CLI — Agentic workflows | `https://github.com/agentpatterns-ai/website/.../copilot-cli-agentic-workflows.md` | 2026-06-10 | Technical analysis |
| 18 | Copilot CLI — GitHub Blog | `https://github.blog/ai-and-ml/github-copilot/power-agentic-workflows-in-your-terminal-with-github-copilot-cli/` | 2026-01-26 | Official blog |
| 19 | Copilot CLI — Authentication | `https://docs.github.com/.../authenticating-github-copilot-cli` | Current | Official docs |
| 20 | Gemini CLI — Headless wrapper (security analysis) | `https://pypi.org/project/gemini-cli-headless/4.0.2/` | 2026-04-14 | Technical analysis |
| 21 | Gemini CLI — CVSS 10.0 vulnerability | `https://labs.cloudsecurityalliance.org/.../gemini-cli-cvss-10` | 2026-05-06 | Security research |
| 22 | Gemini CLI — Cheatsheet | `https://devhints.io/gemini-cli` | 2026-12-02 | Community reference |
| 23 | Herdr — Agents | `https://herdr.chefgroep.nl/docs/agents/` | 2026-09-07 | Official docs |
| 24 | Herdr — Agent automation | `https://herdr.chefgroep.nl/docs/agent-automation/` | 2026-09-07 | Official docs |
| 25 | Herdr — Thoughtworks Technology Radar | `https://www.thoughtworks.com/radar/tools/herdr` | 2026-11-04 | Independent analysis |
| 26 | Docker Sandboxes — Security model | `https://docs.docker.com/.../security-model` | 2026-11-03 | Official docs |
| 27 | Docker Sandboxes — Isolation layers | `https://docs.docker.com/.../isolation-layers` | 2026-11-16 | Official docs |
| 28 | Agent host verification — evidence levels | `https://github.com/.../agent-host-verification` | 2026-12-06 | Governance framework |
| 29 | Harness Engineering — source-code study of coding agents | `https://arxiv.org/...` | 2026-07-15 | Academic paper |

---

**End of report.**
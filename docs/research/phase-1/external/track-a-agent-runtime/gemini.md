> **Environment Notice:** This research environment does not provide write access to the DeleGATE project repository. In accordance with Section 8 of the research brief, the complete Markdown report intended for `docs/research/phase-1/external/track-a-agent-runtime/agent-01.md` is returned in full below without claiming that the file was written to disk.

---

# Deep Research Report: Agent & Runtime Ecosystem for DeleGATE

**Track:** Track A — Agent & Runtime Ecosystem

**Target Artifact Path:** `docs/research/phase-1/external/track-a-agent-runtime/agent-01.md`

**Research Access Date:** 2026-12-07

**Target Initial Platform:** Linux / WSL2 (broader macOS and Windows compatibility considered)

**Epistemic Baseline:** Desk research based on primary documentation, official repositories, issue trackers, release notes, and published reproducible experiments accessed on 2026-12-07. No binaries were installed or executed locally during this investigation; claims labeled *externally verified* cite published third-party experiments or maintainer-verified issue reproductions.

---

## 1. Executive Summary

As of December 2026, the AI coding-agent and runtime ecosystem has matured past single-terminal interactive prototypes into a diverse landscape of headless CLIs, RPC/HTTP servers, open interoperability protocols, and OS-level containment primitives. However, **no single coding agent or terminal supervisor provides a complete, self-contained, vendor-neutral foundation for safe unattended multi-agent delegation on Linux/WSL2**.

### Core Findings

1. **Agent Automation Readiness Is High, but Interface Stability Is Low:** Six primary candidates—**Claude Code**, **OpenAI Codex CLI**, **Google Antigravity CLI (`agy`)**, **GitHub Copilot CLI (`copilot`)**, **OpenCode**, and **Gemini CLI**—all provide non-interactive invocation and machine-readable JSON/JSONL output. However, rapid breaking changes are routine: Codex CLI removed `codex exec --full-auto` in v0.147.0 (August 2026), Google terminated consumer/free/Pro/Ultra access to Gemini CLI on June 18, 2026 in favor of Antigravity CLI while retaining Gemini CLI for Vertex AI and enterprise/API-key users, and OpenCode transitioned between V1 and V2 CLI/permission protocols.
2. **Built-in Sandboxes Are Asymmetric and Frequently Fail Open or Leave Gaps:**
* **Claude Code's** native Bubblewrap/Seatbelt sandbox is off by default, fails open unless `sandbox.failIfUnavailable: true` is set, and **covers only shell commands**—file tools, MCP servers, and hooks run outside the sandbox. Running `claude -p` without `--bare` also skips the workspace trust dialog while still executing repository hooks and `.mcp.json` servers.
* **OpenAI Codex CLI** ships a strong, reusable OS sandbox (`codex sandbox`, using `bwrap` + seccomp + loopback TCP proxy on Linux), yet its default `:workspace` profile permits broad host filesystem reads to keep compilers/SDKs working, exposing readable secrets outside the repo if network egress or model context exfiltration occurs.
* **Google Antigravity CLI (`agy`)** derives sandbox mounts and egress rules from its `action(target)` permissions, but in v1.4.4+ `--sandbox` silently has no effect if the platform sandbox is unavailable, and `--dangerously-skip-permissions` bypasses hook layers.
* **Gemini CLI** contains a critical documentation-versus-source contradiction: documentation has claimed `--yolo` auto-enables sandboxing, whereas source inspection (verified October 2026) shows sandbox activation ignores approval mode unless `--sandbox` / `GEMINI_SANDBOX` is explicitly set.
* **OpenCode** has **no built-in OS sandbox**; its `external_directory` rule governs only built-in file tools and can be bypassed via `bash`, requiring external containers, Bubblewrap wrappers, or third-party plugins for real containment.
* **GitHub Copilot CLI** offers local sandboxing on Linux via `bubblewrap` + `slirp4netns` with token masking (`injectHosts`) and personal-only sandbox config so repositories cannot weaken policy, but remote MCP servers sit outside local sandbox guarantees.


3. **Runtime Supervision and Security Isolation Must Be Architected as Separate Layers:** Tools like **Herdr (`herdr-core` / `hc`)**, **Zellij**, **tmux**, and **Rex** solve process persistence, interactive attach/takeover, and agent state signaling (increasingly standardized via **OSC 7501**), **not** security isolation. Furthermore, Herdr currently exhibits an internal split: `herdr-core` (`hc` + `Herdr.app`, Apache 2.0, OpenRPC + OSC 7501) and the `herdr` TUI app run **separate, non-shared servers**. For unattended execution on Linux/WSL2, DeleGATE should decouple: (a) **Agent Adapter**, (b) **Process/PTY Supervisor** (direct subprocess for headless jobs; `herdr-core` or `tmux`/`Zellij` when interactive attach is required), and (c) **External Isolation Boundary** (rootless containers, hardened runtimes like gVisor/Kata, or Bubblewrap/microVMs with credential brokering).
4. **Two Emerging Open Standards Reduce Vendor Lock-in:** **Agent Client Protocol (ACP)** (co-developed by JetBrains and Zed) provides an LSP-style JSON-RPC stdio interface supported natively or via adapters by OpenCode (`opencode acp`), Gemini CLI (`gemini --acp`), Cline CLI 2.0, Goose, Claude Code (`claude-code-acp`), and Codex (`codex-acp`). **OSC 7501 (Program Status Protocol)** standardizes terminal-level `idle`/`working`/`blocked`/`done`/`error` signaling across `herdr-core`, Zellij, Rex, Claude Code (v2.1.295+), and Codex CLI (v0.163+). Neither standard is yet universal or gap-free (for example, Gemini CLI's ACP implementation omits standard `PromptResponse.usage` fields as of September 2026), so DeleGATE should treat ACP and OSC 7501 as **optional transport/observability adapters**, not sole architectural dependencies.
5. **Authentication and Terms-of-Service Constraints Directly Shape Multi-Agent Orchestration:** Consumer subscription OAuth tokens carry strict policy and technical barriers. Anthropic enforced ToS restrictions in January 2026 against third-party harnesses capturing Claude OAuth tokens, Claude Code `--bare` disables OAuth/keychain auth in favor of `ANTHROPIC_API_KEY` or cloud providers, Google Antigravity CLI uses OAuth while its SDK only accepts API keys (creating a split as of December 2026), and OpenAI's official CI guidance recommends API keys via proxy rather than interactive ChatGPT logins. Unattended delegation architectures must explicitly distinguish **API-key/enterprise billing paths** from **interactive user-subscription paths**.

---

## 2. Research Methodology and Source Quality

### 2.1 Investigation Protocol

All findings in this report were gathered via targeted web research conducted on **2026-12-07**. Sources were triaged strictly according to the required evidentiary hierarchy:

| Priority Tier | Source Category | Examples Used in This Report | Epistemic Weight |
| --- | --- | --- | --- |
| **Tier 1** | Official product documentation | `[code.claude.com/docs](https://code.claude.com/docs)`, `[openai.com/index/inside-the-codex-sandbox](https://openai.com/index/inside-the-codex-sandbox)`, `antigravity.google/docs`, `[geminicli.com/docs](https://geminicli.com/docs)`, `[docs.github.com/en/copilot](https://docs.github.com/en/copilot)`, `herdr.dev` | Authoritative for *declared* capabilities and flags; still subject to doc-to-code lag. |
| **Tier 2** | Official source repositories & release notes | `[github.com/herdrdev/herdr-core](https://github.com/herdrdev/herdr-core)`, `[github.com/openai/codex](https://github.com/openai/codex)`, `[github.com/anomalyco/opencode](https://github.com/anomalyco/opencode)`, `[github.com/google-gemini/gemini-cli](https://github.com/google-gemini/gemini-cli)` | Authoritative for implemented behavior and breaking changes at specific versions. |
| **Tier 3** | Maintainer discussions & issue trackers | `openai/codex#14343`, `#22998`, `#28113`, `#37536`; `anomalyco/opencode#2242`, `#42242`; `google-gemini/gemini-cli#29389`; `discuss.ai.google.dev` | High value for uncovering real-world regressions, silent overrides, and unimplemented features. |
| **Tier 4** | Reproducible technical experiments | `alexfazio` 81-experiment Codex CLI exec gist; `agenticcontrolplane.com` bypass-flag audit; `agentrq.com` Gemini YOLO source audit | Strong evidence of *observed* behavior at a pinned point in time; requires re-verification on current builds. |
| **Tier 5** | Credible independent technical analysis | `developersdigest.tech` reference indexes; `agentpatterns.ai`; `flaviocopes.com`; `future-stack-reviews.com`; `base14.io` | Useful for cross-tool comparison and synthesizing version diffs; cross-checked against Tier 1–3 wherever possible. |
| **Tier 6** | Community discussions (explicitly labeled *anecdotal*) | `r/ClaudeCode`, `r/CodexAutomation`, Medium guides | Treated strictly as leads or anecdotal signals; never used as sole basis for security or licensing conclusions. |

### 2.2 Epistemic Labeling Convention

Throughout this report, claims are explicitly qualified using four epistemic tags:

* **[DOC]** — Officially documented by the vendor or upstream maintainer.
* **[EXT-VER]** — Experimentally verified via a published third-party reproduction, source inspection, or maintainer-confirmed bug report.
* **[INF]** — Inferred from documented architecture, OS primitives, or cross-referenced evidence.
* **[UNVER]** — Cannot be verified from accessible primary sources as of 2026-12-07; requires direct local testing in Phase 1/2 validation.

### 2.3 Methodological Limitations

* **No Local Binary Execution:** Because this is an external research track without shell access to install agents on Linux/WSL2, no live smoke tests were executed. All WSL2 kernel-level interactions (e.g., `bubblewrap` user namespaces, AppArmor confinement under Ubuntu 24.04+ on WSL2, `slirp4netns` networking) are marked for experimental validation in Section 12.
* **Rapid Release Velocity:** Coding agents ship weekly or daily updates (e.g., Claude Code v2.1.318 baseline, Codex CLI v0.147–0.163+, Antigravity CLI v1.4.4+, Gemini CLI v0.60.0+, Goose v1.58). Version-specific claims must be treated as point-in-time snapshots requiring configuration fingerprinting.

---

## 3. Agent and Model Capability Matrix

### 3.1 Core Candidate Comparison Matrix

All facts accessed **2026-12-07**.

| Dimension | Claude Code (`claude`) | OpenAI Codex CLI (`codex`) | Google Antigravity CLI (`agy`) | OpenCode (`opencode`) | GitHub Copilot CLI (`copilot`) | Gemini CLI (`gemini`) |
| --- | --- | --- | --- | --- | --- | --- |
| **Primary Maintainer & License / Source Model** | Anthropic; proprietary native binary `[DOC]` | OpenAI; open-source Rust CLI (`@openai/codex`) `[DOC]` | Google; proprietary CLI (Go-based per independent review) `[DOC/INF]` | Anomaly / OpenCode (`anomalyco/opencode`); open-source `[DOC]` | GitHub; CLI binary (partially public repo `github/copilot-cli`) `[DOC]` | Google; Apache 2.0 repo (`google-gemini/gemini-cli`), consumer access retired 2026-06-18 `[DOC/EXT-VER]` |
| **Supported Models & Selection** | Anthropic models (`sonnet`, `opus`, `haiku`, `fable` aliases or full IDs) via `--model`, `--fallback-model`; 3P via Bedrock, Vertex/Agent Platform, Foundry `[DOC]` | OpenAI models (`gpt-5.4`, `gpt-5.5`, `gpt-6.1-sol`, etc.) via `-m` / `--model` or `-c model=...`; local OSS via Ollama/LM Studio (`--local-provider`) `[DOC]` | Gemini 3.8/4 family (Hydrogen, Neon, Carbon, Argon, Orchestrator) + Claude 5.5 / third-party on paid Pro/Ultra via `--model`; no BYOK `[DOC]` | Model-agnostic via Models.dev (`provider/model` via `-m` / `--model`); supports Anthropic, OpenAI, Google, local, OpenRouter, etc. `[DOC]` | Multi-vendor (`claude-sonnet-5.5`, `opus-5.5`, `gpt-5.4`, `gpt-6.1-sol`, `gpt-5.3-codex`, `gemini-3.8-flash`, or `auto`) via `--model`; BYOK supported in Copilot ecosystem `[DOC]` | Gemini model family via `-m` / `--model`; consumer OAuth auto-routed historically, API/Vertex supports explicit Gemini model IDs `[DOC]` |
| **Reliable Model Identity Verification** | **High** in API/JSON/OTel (`model` field in `stream-json`, `claude_code.api_request` OTel logs); `--fallback-model` can shift actual model unless inspected `[DOC]` | **Medium-High** in rollout/JSONL; however, Issue `#28113` (Jun 2026) showed config model normalization overriding `config.toml` on startup in v0.140.0 `[EXT-VER]` | **High** in headless mode: unknown `--model` fails loudly (exit 1) rather than silent fallback `[DOC]` | **High** — explicit `provider/model` passed directly to provider API `[DOC]` | **Medium** — explicit `--model` works, but `--model auto` dynamically routes across efficiency/balance/intelligence tiers `[DOC]` | **High** in JSON output: `stats.models.[model-name]` reports per-model API calls and tokens `[DOC]` |
| **Reasoning Effort / Thinking Control** | `--effort` (`low`, `medium`, `high`, `xhigh`, `max`, `ultracode`; model-dependent) `[DOC]` | `model_reasoning_effort` in `config.toml` or `-c model_reasoning_effort=...`; **known precedence bug `#28113**` where `-c` lost to MDM layer `[DOC/EXT-VER]` | `--effort` (`low`, `medium`, `high`, `xhigh`, `max` per model); one-off override in headless; `/effort` read-only in headless `[DOC]` | `--variant` (provider-specific reasoning effort) and `--thinking` (show thinking blocks) `[DOC]` | Model-dependent / auto tiers (`efficiency`, `balance`, `intelligence`); explicit per-flag effort control `[UNVER]` | Inline thinking display config (`off`/`full`); explicit CLI reasoning-effort flag `[UNVER]` |
| **Interactive & Headless Modes** | Interactive (`claude`), headless print (`-p`/`--print`), background daemon (`--background`/`--bg`, `claude daemon`), Agent SDK `[DOC]` | Interactive TUI (`codex`), headless (`codex exec` / `codex e`), RPC server (`codex app-server --listen stdio://|ws://|unix://`) `[DOC]` | Interactive TUI (`agy`), headless (`agy -p`/`--print`/`--prompt`), bidirectional streaming (`--input-format stream-json`), Antigravity SDK `[DOC]` | Interactive TUI (`opencode`), headless (`opencode run`), HTTP server (`opencode serve`), native ACP (`opencode acp`) `[DOC]` | Interactive TUI (`copilot`), headless (`copilot -p`), headless TCP server (`--headless --host --port`), autopilot (`--autopilot`) `[DOC]` | Interactive TUI (`gemini`), headless (`gemini -p` or non-TTY stdin pipe), native ACP (`gemini --acp`) `[DOC]` |
| **Session Creation, Continuation & Resumption** | `-c`/`--continue`, `-r`/`--resume <id|name>`, `--session-id <uuid>`, `--name`, `claude attach`, `claude stop`/`respawn` `[DOC]` | `codex resume`, `codex fork`, `codex exec resume`, thread pinning/sections (v0.146–0.147) `[DOC]` | `-c`/`--continue`, `--conversation <id>`; headless stateless by default; **account switch breaks resume** (`Invalid thought signature`) `[DOC/EXT-VER]` | `-c`/`--continue`, `-s`/`--session <id>`, `--fork`, `opencode session`, `export`/`import`, `--attach <url>` `[DOC]` | `--continue`, `--resume=SESSION-ID` (printed in exit summary), `/undo`/`/rewind` per-turn snapshots `[DOC]` | `-r`/`--resume [latest|index|uuid]`, `--list-sessions`, `--delete-session`, manual `/resume save` checkpoints `[DOC]` |
| **Concurrent Independent Instances** | Supported natively via `claude agents --json`, `--background`, worktrees (`-w`), and independent `-p` subprocesses `[DOC]` | Supported via independent `codex exec` processes or multi-thread `codex app-server`; shared `~/.codex` state & stale `app-server` risk (`#37536`) `[DOC/EXT-VER]` | Built-in subagent spawning (`/agents`, worktree `branch` mode); multiple `agy -p` processes share cached OAuth quota pool `[DOC/INF]` | Supported via multiple `opencode run` processes or concurrent clients attaching to `opencode serve` `[DOC]` | Supported via multiple sessions / subagents / worktrees; shared user settings & credit pool `[DOC/INF]` | Supported via parallel sessions with Git worktrees and independent `gemini -p` processes `[DOC]` |
| **Structured Output & Machine-Readable Formats** | `--output-format text|json|stream-json`, `--input-format stream-json`, `--json-schema` (returns `.structured_output`) `[DOC]` | `--json` (JSONL: `thread.started`, `turn.started`, `item.completed`, `turn.completed`), `--output-schema`, `-o` (last message file); `--output-schema` on `exec resume` was missing until commit `af6ffb6` `[DOC/EXT-VER]` | `--output-format text|json|stream-json`, `--input-format stream-json`, `--json-schema`, `--print-timeout`; strict error envelopes `[DOC]` | `opencode run --format json` (raw JSON events) + HTTP API (`opencode serve`) + nd-JSON ACP (`opencode acp`); no documented `--json-schema` flag `[UNVER]` `[DOC]` | `--output-format json` (JSONL with final result record & exit status even on early failure) `[DOC]` | `--output-format text|json|stream-json` (JSONL events: `init`, `message`, `tool_use`, `tool_result`, `error`, `result`), documented exit codes `0, 1, 42, 53` `[DOC]` |
| **Extensibility (MCP, Skills, Hooks, ACP)** | MCP (`stdio`/`SSE`/`HTTP`), `CLAUDE.md`/`AGENTS.md`, skills, plugins, lifecycle hooks (`PreToolUse`, `PostToolUse`, `ConfigChange`), ACP via `claude-code-acp` adapter `[DOC]` | MCP (2026-07-28 spec opt-in), `AGENTS.md`, skills (`agents/openai.yaml`), portable Agent Plugins (v0.147.0), ACP via `codex-acp` `[DOC]` | MCP (`stdio`/`HTTP`/`SSE` with lazy tool loading), `.agents/skills/*/SKILL.md`, custom agents (`.agents/agents/`), hooks, plugins; ACP status unclear/requested (Dec 2026 forum) `[DOC]` | MCP, `AGENTS.md`, plugins (`opencode plugin add`), custom agents/Markdown definitions, LSP, **native `opencode acp**` `[DOC]` | MCP (built-in GitHub MCP + custom servers + enterprise registry), `.github/skills`, `.github/agents`, `.github/copilot-instructions.md`, `AGENTS.md`, hooks, plugins, LSP `[DOC]` | MCP, extensions, hooks, `GEMINI.md`/memory, TOML policies, **native `gemini --acp**` (with usage metadata gaps in `#29389`) `[DOC/EXT-VER]` |
| **Auth & Subscription Constraints** | Claude Pro/Max/Ultra OAuth (consumer ToS bars 3P OAuth capture), Console API (`ANTHROPIC_API_KEY`), Bedrock/Vertex/Foundry; `--bare` requires API/cloud auth `[DOC]` | ChatGPT Plus/Pro/Enterprise OAuth (`~/.codex/auth.json`) or `OPENAI_API_KEY` / `CODEX_API_KEY` (note: `codex exec` env var caveats reported); CI docs advise API key + proxy `[DOC/EXT-VER]` | Personal Google Account OAuth (Free / AI Pro $19.99 / Ultra $99.99–$199.99) or Gemini Enterprise; **headless uses cached OAuth**; SDK uses API keys only (no OAuth as of Dec 2026) `[DOC/EXT-VER]` | BYOK API keys (`opencode auth login`, `~/.local/share/opencode/auth`), local Ollama/LM Studio; **Anthropic OAuth blocked/risky in 3P harnesses** (Jan 2026) `[DOC/EXT-VER]` | GitHub OAuth / device code / `--with-token` / Enterprise Cloud (`--host`); requires Copilot subscription/seat; BYOK available in Copilot ecosystem `[DOC]` | **Consumer free/Pro/Ultra OAuth ended 2026-06-18**; active via Paid Gemini API key, Vertex AI, or Gemini Code Assist Standard/Enterprise `[DOC/EXT-VER]` |
| **Usage, Quotas & Cost Visibility** | High: JSON output usage, `--max-budget-usd`, `/usage`, and full **OpenTelemetry** (`claude_code.cost.usage`, `claude_code.token.usage` with cache breakdown) `[DOC]` | Good in JSONL (`usage.input_tokens`, `cached_input_tokens`, `output_tokens` per `turn.completed`); subscription quota visibility less granular than API `[EXT-VER/INF]` | Low-Medium: opaque credit pool ("5-hour + weekly limit", no published request counts); `/usage` cannot be called inside `stream-json` `[DOC/EXT-VER]` | Good: `opencode stats` + provider-billed token metrics; exact cost accuracy depends on Models.dev pricing tables `[DOC/INF]` | Medium: `--max-ai-credits` / `/limits`, Copilot usage metrics, OpenTelemetry reference for enterprise `[DOC]` | Good in headless JSON (`stats.models` per-model tokens & latency) and `/stats`; **broken/incomplete in ACP** (`#29389`, `#27985`) `[DOC/EXT-VER]` |
| **CLI/API Stability for Automation** | **High** (mature `-p`, `--bare`, `--json-schema`, Agent SDK), though fast release cadence (v2.1.300+) `[DOC]` | **Medium** (strong `codex exec` & `app-server`, but breaking CLI removals like `--full-auto` in v0.147 and config precedence bugs) `[EXT-VER]` | **Medium-Low** (clean headless flags, but early v1.x/v2.x churn, quota crashes, OAuth/SDK mismatch, no verified ACP) `[DOC/EXT-VER]` | **Medium** (strong `run`/`serve`/`acp`, but V1-to-V2 CLI reorganization in late 2026) `[DOC]` | **Medium-High** (102 documented flags, programmatic JSONL exit guarantees, enterprise managed settings) `[DOC]` | **Medium (Enterprise Only)** — stable CLI/JSON/exit codes, but strategic migration pressure toward Antigravity `[DOC/EXT-VER]` |

### 3.2 Additional Coding Agents Discovered During Research

Beyond the six named candidates, four open-source or commercial CLI coding agents warrant tracking for DeleGATE's extensible adapter model:

1. **Cline CLI 2.0 (Apache 2.0):** Rebuilt for the terminal in February 2026 with BYOK multi-provider support, headless CI/CD mode, native parallel subagents (v3.58+), MCP marketplace integration, exact per-request dollar cost visibility, and native **ACP** support `[DOC]`. Caveat: an August 2026 security review notes Cline's CLI defaults to open execution without an OS sandbox unless configured or externally contained `[EXT-VER]`.
2. **Goose (Block, Apache 2.0):** Terminal-native, MCP-first agent (v1.58 as of November 2026) with `goose run -t "..." --no-session`, `GOOSE_MAX_TURNS`, `GOOSE_THINKING_EFFORT`, YAML recipes, BYOK + local models (Ollama/LM Studio), and **ACP** provider/client support `[DOC]`. **Critical security caveat:** Goose starts in `auto` mode (runs tools without prompting) by default and provides no built-in OS sandbox `[DOC/EXT-VER]`.
3. **Aider (Apache 2.0):** Mature, Git-native CLI supporting 100+ LLM providers via LiteLLM and a cost-saving **Architect/Editor dual-model split** `[DOC]`. Suitable for deterministic single-turn diff/commit tasks in an external container, but lacks native subagents, native OS sandboxing, and first-class MCP support `[DOC]`.
4. **Sourcegraph Amp & Cursor / Grok Build CLI:** Both represent fast-moving commercial entrants, but an August 2026 control-plane audit flagged rapid mode churn in Cursor/Grok Build (deleting two modes in one month and silently failing to enforce Claude-format hook verdicts) and default prompt-less execution in Amp (`amp.dangerouslyAllowAll` merely removes remaining guardrails) `[EXT-VER]`. They are lower-priority targets until their headless security contracts stabilize.

---

## 4. Permission and Security Capability Matrix

> **Analytical Rule Applied:** A git worktree, current working directory (`cwd`), `CLAUDE.md`/`AGENTS.md` prompt instruction, or interactive approval dialog is **never** treated as an execution sandbox. Only OS kernel boundaries (namespaces, seccomp, Landlock, Seatbelt, AppContainer/MXC, containers, gVisor, microVMs) and external network/credential proxies constitute enforceable containment.

### 4.1 Security Control Enforcement Matrix

| Security Capability | Claude Code | OpenAI Codex CLI | Google Antigravity CLI | OpenCode | GitHub Copilot CLI | Gemini CLI |
| --- | --- | --- | --- | --- | --- | --- |
| **Built-in OS Sandbox Mechanism (Linux/WSL2)** | **Bubblewrap (`bwrap`)** + network proxy (macOS: Seatbelt); **off by default**; fails open unless `sandbox.failIfUnavailable: true` `[DOC]` | **`codex-linux-sandbox`** (`bwrap` + seccomp + loopback TCP proxy; Landlock also documented); macOS: Seatbelt; Windows: MXC `[DOC]` | Built-in terminal sandbox (macOS/Linux invisible-by-default mount namespace; Windows 11 24H2+); **silently inactive if unavailable (v1.4.4+)** `[DOC]` | **None built-in.** Community plugins (`opencode-sandbox` using `bwrap`/Seatbelt) or external Docker/bwrap required `[DOC/EXT-VER]` | **Bubblewrap (`bwrap`) + `slirp4netns**` on Linux; Seatbelt on macOS; native on Windows; opt-in via `--sandbox` / `/sandbox enable` `[DOC]` | **Docker, Podman, gVisor (`runsc`), LXC (exp.)** on Linux; Seatbelt on macOS; native on Windows; opt-in via `-s` / `GEMINI_SANDBOX` `[DOC]` |
| **What the Built-in Sandbox Actually Covers** | **Bash tool ONLY.** Native file tools, MCP servers, and hooks execute **outside** the sandbox `[DOC]` | **Model-generated shell commands**; standalone `codex sandbox` can also wrap MCP servers explicitly `[DOC]` | **Agent terminal commands**; mounts derived from `read_file`/`write_file` and `read_url` rules `[DOC]` | N/A natively (file tools only checked by application-level `external_directory` policy, bypassed by `bash`) `[EXT-VER]` | Local shell/file ops; **remote MCP servers are outside sandbox** `[DOC]` | Full agent/tool container when using Docker/Podman/runsc `[DOC]` |
| **Read-Only Execution Mode** | `--permission-mode plan` or `--restricted` (strips shell & WebFetch, ignores local settings) or `--tools "Read,Grep,Glob"` `[DOC]` | `--sandbox read-only` (default for `codex exec`) — OS-enforced read-only filesystem `[DOC]` | `--mode plan` (application-level plan gating) + `deny` on `write_file`/`command` `[DOC]` | Agent config `edit: deny`, `bash: deny`, `webfetch: deny` (application-level only) `[DOC]` | `--mode plan` + omit `write`/`shell` from `--allow-tool` / add `--deny-tool` `[DOC]` | `--approval-mode=plan` (strict read-only policy mode; denied global tools excluded from model context) `[DOC]` |
| **Workspace-Scoped Write Enforcement** | File tools prompt outside CWD (policy only); Bash sandbox enforces CWD + temp writes at OS level; `.git`/settings protected `[DOC]` | `:workspace` (`--sandbox workspace-write`) OS-enforces writes to workspace while keeping `.git` and `.codex` read-only `[DOC]` | Sandbox mounts workspace + `write_file` allowlist RW; everything else invisible on Linux/macOS `[DOC]` | Application-level only (`external_directory: ask/deny`); **not OS-enforced** for `bash` `[EXT-VER]` | OS-enforced via `bwrap` when `--sandbox` enabled; `--allow-all-paths` disables path verification `[DOC]` | OS-enforced via Docker/Podman/`runsc` bind mount when `--sandbox` enabled `[DOC]` |
| **Host Filesystem Read Boundary (Credential Exposure)** | **Weak by default:** Bash sandbox allows reading entire host except explicit deny rules (e.g. `**/.env`); `CLAUDE_CODE_SUBPROCESS_ENV_SCRUB` hardens env `[DOC]` | **Weak by default:** `:workspace` permits broad host reads for compilers/SDKs; **OpenAI explicitly warns API keys in host configs remain readable** `[DOC]` | **Stronger on Linux/macOS** when sandbox is active: unmounted paths (e.g., `~/.ssh`) are invisible inside sandbox `[DOC]` | **None at OS level**; built-in `read` tool denies `*.env*` by default, but `bash` can `cat ~/.ssh/*` or `.env` `[DOC/EXT-VER]` | **Strong when `--sandbox` on:** masks Git/GitHub tokens & env vars, injects secrets per-host via `injectHosts` `[DOC]` | **Strong when container sandbox on:** only mounted workspace visible; however, API keys in container env remain readable inside container unless proxied `[DOC/INF]` |
| **Network Access Controls** | Domain allowlist/denylist in Bash sandbox (`strictAllowlist`, `allowManagedDomainsOnly`); `WebFetch` runs outside Bash sandbox `[DOC]` | **Disabled by default** in `:workspace` sandbox; optional proxy-enforced domain allowlist `[DOC]` | **Disabled by default** in terminal sandbox; `read_url(domain)` populates outbound allowlist `[DOC]` | Application-level `webfetch` URL glob only; **no OS network isolation** for `bash` (`curl`/`git`) `[EXT-VER]` | Controlled via `slirp4netns` + Allow host rules + proxy CA (`/sandbox ca`) `[DOC]` | Container network flags (custom Docker flags); default container networking varies by setup `[DOC/UNVER]` |
| **Approval Modes & Unattended Behavior** | `manual`/`default`, `acceptEdits`, `plan`, `auto` (classifier), `dontAsk` (denies prompts), `bypassPermissions`; in `-p`, unapproved prompts deny unless `--permission-prompt-tool` MCP handler or allowlist/mode matches `[DOC]` | `--ask-for-approval on-request|never`; `--approve-for-me` (auto-review inside `workspace-write`); `--dangerously-bypass-approvals-and-sandbox` (`--yolo`) `[DOC]` | Presets: `Request Review`, `Default`, `Auto` (sandbox + auto-check outside; unavailable for enterprise), `Turbo`, `--dangerously-skip-permissions` `[DOC]` | Per-tool `allow`/`ask`/`deny` (permissive defaults: most tools `allow`); `--auto` / `--dangerously-skip-permissions`; optional `opencode-auto-permissions` reviewer plugin `[DOC]` | Modes: `default`, `assisted`, `allow-all`; programmatic use requires `--allow-all-tools` or scoped `--allow-tool='Kind(arg)'` + `--deny-tool` `[DOC]` | `--approval-mode=default|auto_edit|plan|yolo`; TOML policy `ask_user` converts to `deny` in headless mode `[DOC]` |
| **What Survives Bypass Flags?** | Managed/user `deny` rules, `PreToolUse` hooks, cross-session safeguards, and `rm -rf /` circuit breaker survive `--dangerously-skip-permissions`; **unsandboxed retries auto-run** unless `allowUnsandboxedCommands: false` `[DOC/EXT-VER]` | `--yolo` removes **both** approvals and the OS sandbox completely `[DOC/EXT-VER]` | `--dangerously-skip-permissions` / `Turbo` disables sandbox and skips hooks `[DOC/EXT-VER]` | Explicit `deny` rules survive `--auto` `[DOC/EXT-VER]` | `--deny-tool` survives `--allow-all`; enterprise `permissions.disableBypassPermissionsMode` blocks `--allow-all` `[DOC]` | Admin/high-priority TOML `deny` rules outrank lower tiers; `--yolo` does **not** enable sandbox `[DOC/EXT-VER]` |
| **Safe Unattended Execution Without External Sandbox?** | **Conditional / Risky:** Only with `--bare`, `--sandbox` (`enabled: true`, `failIfUnavailable: true`, `allowUnsandboxedCommands: false`), strict `Read` denies, and `--permission-mode dontAsk` + scoped `--allowed-tools`. File tools & MCP still lack OS isolation `[INF]` | **Partial:** `--sandbox workspace-write --ask-for-approval never` enforces write & network isolation, **but host files remain readable** (data exposure via LLM prompt/context) `[DOC/INF]` | **No (High Risk):** `--sandbox` fails silently if unavailable; enterprise cannot use `auto` mode; no verified fail-closed switch `[INF]` | **No:** Lacks OS sandbox entirely; `bash` bypasses path/env rules `[EXT-VER]` | **Partial:** `--sandbox` + scoped `--allow-tool` + token masking is strong locally, but remote MCP and host-level edge cases still warrant containerization `[DOC/INF]` | **Yes, if container backend enforced:** `GEMINI_SANDBOX=runsc` (or `docker`/`podman`) + explicit TOML `deny` policies + `--approval-mode` `[DOC/INF]` |

### 4.2 Control Taxonomy: Prevented vs. Detected vs. Uncontrolled

A rigorous security architecture distinguishes three operational outcomes across the ecosystem:

1. **Actually Prevented (Kernel / Hard Policy Enforced):**
* Outbound TCP/UDP sockets when inside Linux network namespaces (`codex-linux-sandbox`, Claude Code `bwrap` proxy, Copilot `bwrap`+`slirp4netns`, Docker `--network=none`) `[DOC]`.
* Filesystem writes outside bind-mounted workspace roots inside `bwrap`/Seatbelt/container sandboxes, plus read-only protection of `.git` and `.codex` in Codex `:workspace` `[DOC]`.
* Explicit `deny` rules for built-in tools in Claude Code, Copilot CLI, OpenCode, and Gemini CLI's TOML engine (which removes globally denied tools from model context) `[DOC]`.


2. **Merely Detected or Heuristically Gated (Bypassable by Indirection):**
* Command-prefix allowlists and denylists (e.g., blocking `rm -rf /` or `ssh` does not prevent `python3 -c 'import shutil...'` or `curl` unless the interpreter itself is contained) `[DOC/EXT-VER]`.
* LLM-based auto-approval classifiers (Claude Code `auto` mode, Codex `--approve-for-me`, Antigravity `Auto`, `opencode-auto-permissions`). Classifiers reduce accidental damage but are probabilistic and susceptible to adversarial prompt injection `[INF]`.
* Loop detection (`doom_loop` in OpenCode after 3 identical calls) and turn/budget caps (`--max-turns`, `--max-budget-usd`, `--max-ai-credits`).


3. **Uncontrolled Unless Externally Isolated:**
* **Indirect Exfiltration via Model Context:** If an agent can read `~/.aws/credentials` or host `.env` files (true in default Codex `:workspace` and default Claude Code Bash sandbox unless explicitly denied), blocking outbound shell networking does **not** prevent the agent from reading the secret and echoing it into the LLM API response or an MCP tool call `[INF]`.
* **Repository Supply-Chain Execution:** Without `--bare` (Claude Code) or `--ignore-rules`/`--ignore-user-config` (Codex), running an agent inside an untrusted PR checkout can trigger attacker-controlled project hooks, `.mcp.json` servers, or instruction files `[DOC/EXT-VER]`.
* **Ambient Environment Credentials:** API keys (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GITHUB_TOKEN`) passed directly into the agent's container environment can be read by any shell command executed by the agent unless isolated behind an **external credential-injecting HTTP proxy** (the pattern used by `openai/codex-action@v1`, Claude Code Cloud VMs, and Copilot CLI's `injectHosts`) `[DOC/INF]`.



---

## 5. Runtime and Orchestration Comparison

DeleGATE's runtime layer must manage process lifecycles, concurrent workers, I/O streams, completion/failure detection, cancellation, and—where desired—human attach/takeover. Crucially, research confirms that **terminal orchestration tools** and **security isolation runtimes** solve orthogonal problems.

### 5.1 Process Orchestration & Terminal Runtime Comparison

| Runtime / Orchestrator | Architecture & License | Multi-Worker & Same-Agent Concurrency | Interactive Attach & Steering | Headless / Structured I/O | Completion, Stuck & Blocked Detection | Process Cleanup & Reboot Persistence | Linux / WSL2 & Cross-Platform | Security Isolation Provided? |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **`herdr-core` (`hc`) + `Herdr.app**` | Daemonized PTY server + `hc` CLI (auto-JSON when piped) + OpenRPC schema (`hc schema`); Apache 2.0 `[DOC]` | Native multi-terminal (`hc run --bg --name ...`, `hc ls`); agents can spawn and steer sibling agents via `hc --skill` `[DOC]` | First-class (`hc attach <name>`, `Ctrl+\` detach, `Herdr.app` desktop/mobile clients) `[DOC]` | Good: `hc read --lines N`, OpenRPC event streams, SSH/custom remote transport (`hc machine --via`) `[DOC]` | **Strong (protocol-driven):** native **OSC 7501** (`idle`, `working`, `blocked`, `done`, `error`) without screen scraping; 180s default check-in timeout `[DOC]` | Keeps PTYs alive on client exit; `--keep` recovers as fresh shell (never reruns task) with optional saved screen `[DOC]` | Static Linux (`x86_64`/`aarch64`), macOS, Windows (`x64`) `[DOC]`; WSL2 `[UNVER]` | **None.** Pure PTY/lifecycle runtime; must wrap or combine with external sandbox `[INF]` |
| **`herdr` TUI (`herdr` server)** | Separate terminal-UI server (does **not** share server with `herdr-core` as of Dec 2026!); Apache 2.0 `[DOC/EXT-VER]` | Workspaces, worktrees, tabs, panes, named agents; local socket JSON API `[DOC]` | Full TUI attach + multi-observer read-only NDJSON `terminal.frame` streams `[DOC]` | `agent wait --until`, `pane wait-output`, `agent send-keys`; JSON CLI responses `[DOC]` | **Heuristic + manifest-based:** detects `blocked`/`unknown` via pane inspection & agent manifests; warns `agent wait` does not track individual turns `[DOC]` | Explicit server supervision (`herdr server`); can resume supported agents on restart `[DOC]` | Linux, macOS; remote via `--machine` SSH `[DOC]` | **None.** Pure multiplexer/orchestrator `[INF]` |
| **`tmux` (v3.8)** | Classic client-server terminal multiplexer; ISC license `[DOC]` | Unlimited sessions/windows/panes via CLI (`tmux new-session -d`, `send-keys`, `capture-pane`) `[DOC]` | Universal SSH/terminal attach `[DOC]` | Brittle for structured parsing: requires `pipe-pane` or `capture-pane` scraping; no RPC API `[INF]` | **Weak:** no OSC 7501 in tmux 3.8; relies on exit codes, shell prompt hooks, bells, or regex scraping `[DOC/EXT-VER]` | Battle-tested daemon; requires manual PID/process-group cleanup to avoid orphan children `[INF]` | Ubiquitous on Linux, WSL2, macOS, BSD; poor native Windows `[DOC]` | **None.** `[DOC]` |
| **`Zellij`** | Rust terminal workspace & multiplexer with plugin system; MIT license `[DOC]` | Sessions/panes/layouts + plugin API `[DOC]` | Terminal, native desktop, or browser attach `[DOC]` | CLI actions + WASM plugins; less RPC-native than `herdr-core` `[INF]` | **Good:** attention inbox supports **OSC 7501**, bells, notifications, and exit codes `[DOC]` | Session serialization & resurrection `[DOC]` | Linux, WSL2, macOS, Windows `[DOC]` | **None.** `[DOC]` |
| **`Rex` (Superlogical)** | Native `libghostty` client-server multiplexer; **closed source** (free) `[DOC]` | Sessions/windows/blocks, `rex CLI --json`, RPC API `[DOC]` | Native macOS/iOS app; Windows alpha; Linux desktop in dev `[DOC]` | Strong (`rex --json`, self-documenting RPC, Tailscale built-in) `[DOC]` | **Strong:** origin of **OSC 7501** & signed resume **OSC 7577** `[DOC]` | Signed cold-restart resume (`OSC 7577`) `[DOC]` | Servers on Linux/macOS/Windows/BSD; desktop macOS-first `[DOC]` | **None.** Closed source limits adoption as core DeleGATE dependency `[INF]` |
| **Direct Subprocess / PTY (POSIX `exec` + Process Groups / cgroups)** | Native OS child processes managed by DeleGATE core (pipes for headless; `openpty` if interactive) `[DOC]` | Trivial, zero external daemon dependency; exact 1:1 mapping per worker task `[INF]` | Only if DeleGATE implements a PTY broker/proxy; no out-of-box human attach `[INF]` | **Highest reliability:** clean `stdout` (JSON/JSONL/ACP) separated from `stderr` (logs), exact exit codes, `stdin` EOF signaling `[DOC/INF]` | **Exact for headless:** exit status, JSONL event heartbeats, idle-stream timers, turn limits; no screen scraping `[INF]` | **Strong on Linux:** `PR_SET_PDEATHSIG`, process groups (`setsid`/`killpg`), or systemd/cgroup scopes guarantee zero orphan leaks `[INF]` | Universal (Linux, WSL2, macOS, Windows with job objects) `[DOC]` | **None by itself**, but cleanest primitive to wrap inside `bwrap`, Docker, or microVMs `[INF]` |
| **Container / Hardened Sandbox Runtimes** (Docker/Podman, Devcontainers, `bwrap`/`srt`, **gVisor `runsc**`, **Kata / Firecracker**, Dagger `container-use`, OpenSandbox) | Kernel namespaces + cgroups (Docker/bwrap), userspace kernel (gVisor), or hardware microVMs (Kata/Firecracker) `[DOC]` | Strong: one ephemeral container/microVM per worker + per-worker Git worktree or copy-on-write clone `[DOC/INF]` | Attachable via `docker exec -it` or PTY bridge; higher friction than `hc attach` `[INF]` | Seamless: run headless agent (`claude -p`, `codex exec`, `opencode run`) directly as container entrypoint with stdout JSONL `[INF]` | Exact container exit code, OOM-kill detection (`OOMKilled`), CPU/RAM cgroup telemetry, hard timeouts `[INF]` | **Best-in-class:** `docker rm -f` / microVM teardown atomically destroys all child processes, background daemons, and temp files `[INF]` | Linux native; Docker Desktop/Podman on WSL2/macOS/Windows; **KVM/Kata limited in nested WSL2** (needs validation) `[INF/UNVER]` | **Real Security Boundary:** enforces FS, network, PID, IPC, resource quotas, and credential proxy routing `[DOC]` |

### 5.2 Can Runtime and Agent Responsibilities Be Separated Cleanly?

**Yes—and separating them is architecturally mandatory.** A clean separation requires splitting what is often conflated as "the runtime" into **three distinct, composable interfaces**:

1. **Workspace Provisioner:** Allocates an isolated Git worktree, branch, or ephemeral repo clone per worker so concurrent agents never corrupt a shared working tree or `.git/index` lock.
2. **Isolation Envelope (Security Boundary):** Enforces filesystem visibility, network egress allowlists/denylists, CPU/memory/PID limits, and credential injection via an external proxy (e.g., `none` for trusted interactive local runs, `bwrap`/`srt` for lightweight Linux isolation, `docker`/`podman` or `gVisor`/`Kata` for unattended execution).
3. **Process & Session Transport (Execution Driver):** Manages spawning, streaming stdin/stdout/stderr, timeouts, cancellation, liveness heartbeats, and optional interactive attach.
* For **unattended headless tasks**, **direct subprocess execution** (or containerized `exec`) with structured JSONL/ACP streams is strictly superior to terminal multiplexers because it preserves stdout/stderr separation, deterministic exit codes, and clean EOF termination.
* For **interactive or human-in-the-loop supervisory tasks**, a **PTY Supervisor** such as `herdr-core` (`hc`) or `Zellij` adds immense operator value (detach/reattach, live OSC 7501 `blocked` inbox, mobile/desktop takeover)—and can itself launch a containerized/sandboxed command inside its PTY.



---

## 6. Practical Integration Feasibility

Below is an evidence-backed feasibility breakdown for an external orchestrator (DeleGATE) controlling each candidate agent.

### 6.1 Claude Code (`claude`)

* **Documented Headless Invocation:**
`claude --bare -p --model <id> --effort <level> --output-format stream-json --verbose --max-turns <N> --max-budget-usd <amt> --json-schema '<schema>' --permission-mode dontAsk --allowed-tools "<rules>" "<prompt>"` `[DOC]`.
For multi-turn programmatic steering, supports bidirectional `--input-format stream-json --output-format stream-json` or resuming via `--resume <session_id>` (captured from `.session_id`) `[DOC]`. Also offers the first-party **Claude Agent SDK** (Python/TypeScript) `[DOC]` and third-party ACP bridge `claude-code-acp` `[DOC]`.
* **What Is Known:** Most mature structured-output and observability surface (`--json-schema`, `--max-budget-usd`, `--bare`, OpenTelemetry metrics/logs/traces, OSC 7501 in v2.1.295+) `[DOC]`.
* **What Is Unknown:** Exact behavior of `claude --bare` combined with `sandbox.enabled: true` and `sandbox.failIfUnavailable: true` inside WSL2 Ubuntu 24.04 AppArmor environments `[UNVER]`; exact exit-code taxonomy for budget exhaustion vs. turn limit vs. refusal `[UNVER]`.
* **Must Be Experimentally Verified:** (1) Whether `--bare` disables OAuth reliably without touching `~/.claude` while honoring `--settings` sandbox flags; (2) whether file tools (`Read`/`Edit`/`Write`) can be constrained cleanly to a worktree when `Bash` is sandboxed; (3) OTel export overhead and accuracy under 5+ parallel `-p` workers.
* **What Could Disqualify It From Unattended Execution:** (1) Running without `--bare` on untrusted repos (auto-executes project hooks and `.mcp.json` while skipping trust prompt); (2) relying on consumer Claude Pro/Max OAuth inside a third-party orchestrator if credentials are captured/intermediated (ToS violation); (3) running on bare host without `sandbox.failIfUnavailable: true` and `allowUnsandboxedCommands: false`.

### 6.2 OpenAI Codex CLI (`codex`)

* **Documented Headless Invocation:**
`codex exec --sandbox read-only|workspace-write --ask-for-approval never --json --output-schema <file> -o <out.json> -m <model> --ignore-user-config --ignore-rules "<prompt>"` `[DOC/EXT-VER]`.
Note: `codex exec --full-auto` was **removed in v0.147.0** `[EXT-VER]`. Multi-turn programmatic integration can also target `codex app-server --listen stdio://` (or `ws://`/`unix://`) `[DOC]` or `codex-acp` `[DOC]`.
* **What Is Known:** Clean JSONL event stream (`thread.started` → `turn.started` → `item.completed` → `turn.completed` with exact token/cache counts) `[EXT-VER]`; robust OS-level `bwrap`+seccomp Linux sandbox protecting `.git`/`.codex` and blocking network by default `[DOC]`; reusable `codex sandbox` command `[DOC]`; OSC 7501 support (v0.163+) `[EXT-VER]`.
* **What Is Unknown:** Whether `model_reasoning_effort` precedence bug (`#28113`) and `codex exec resume --output-schema` (`#22998`, commit `af6ffb6`) are fully resolved in current December 2026 releases `[UNVER]`; exact environment variable precedence (`OPENAI_API_KEY` vs. `CODEX_API_KEY` reported in OpenSandbox) `[UNVER]`.
* **Must Be Experimentally Verified:** (1) That `-c model_reasoning_effort="high"` actually takes effect in rollout telemetry for `codex exec`; (2) `codex-linux-sandbox` (`bwrap` + loopback proxy) stability inside WSL2; (3) isolation of `CODEX_HOME` per worker to prevent stale `app-server` (`#37536`) or concurrent thread-store corruption.
* **What Could Disqualify It From Unattended Execution:** (1) Broad host filesystem read access in default `:workspace` mode when sensitive credentials exist on the host; (2) silent downgrade of reasoning effort or model due to config-layer precedence bugs; (3) CLI flag churn breaking orchestration wrappers without version pinning.

### 6.3 Google Antigravity CLI (`agy`)

* **Documented Headless Invocation:**
`agy -p "<prompt>" --model <id> --effort <low|medium|high|xhigh|max> --output-format json|stream-json --json-schema <schema> --print-timeout <dur> --sandbox` `[DOC]`.
Bidirectional streaming via `--input-format stream-json --output-format stream-json`, closing `stdin` for graceful exit `[DOC]`.
* **What Is Known:** Well-designed headless contract (strict error envelopes, loud failure on unknown `--model`, `--json-schema`, `--print-timeout`, fine-grained `action(target)` rules, invisible-by-default Linux sandbox mounts) `[DOC]`.
* **What Is Unknown:** Exact OS sandboxing primitive used on Linux/WSL2 (e.g., `bwrap` vs. Landlock vs. custom namespace) `[UNVER]`; whether a fail-closed sandbox flag exists to override v1.4.4's silent no-op when sandbox is unavailable `[UNVER]`; whether official ACP support exists yet (community still requesting/discussing it Dec 1, 2026) `[UNVER]`; exact terms of service for unattended personal coordinators on Google AI Pro (unanswered forum query Dec 6, 2026) `[UNVER]`.
* **Must Be Experimentally Verified:** (1) Whether `--sandbox` actually activates on Linux/WSL2 and how DeleGATE can detect silent sandbox degradation; (2) headless permission behavior when an action matches `Ask` (does it fail cleanly or hang?); (3) concurrent multi-instance rate limiting under shared Google AI Pro/Ultra 5-hour quotas; (4) whether API-key auth is supported in `agy -p` or strictly OAuth-only.
* **What Could Disqualify It From Unattended Execution:** (1) Silent no-op of `--sandbox` when platform prerequisites fail; (2) opaque, unquantified quota exhaustion crashing tasks mid-run with unrecoverable `Invalid thought signature` on account failover; (3) reliance on interactive OAuth credential caching with no BYOK/API-key path in CLI (while SDK lacks OAuth); (4) unavailability of `auto` mode for business/enterprise accounts.

### 6.4 OpenCode (`opencode`)

* **Documented Headless Invocation:**
* One-shot: `opencode run --format json -m <provider/model> --variant <effort> --agent <role> --session <id> "<prompt>"` `[DOC]`.
* Persistent server: `opencode serve` + `opencode run --attach http://localhost:4096` (with `OPENCODE_SERVER_PASSWORD`) `[DOC]`.
* Standard protocol: `opencode acp --cwd <dir>` (nd-JSON over stdio) `[DOC]`.


* **What Is Known:** Best open-source multi-provider flexibility (Models.dev), native ACP and HTTP server modes, clean Markdown-based per-agent role/permission definitions, and `doom_loop` protection `[DOC]`.
* **What Is Unknown:** Full stability of V2 CLI flags vs. V1 (`opencode` underwent V1→V2 CLI/server reorganization in 2026) `[UNVER]`; whether native schema-constrained output (`--json-schema`) exists in V2 `[UNVER]`; exact behavior of `ask` rules in headless `opencode run` (deny vs. hang) `[UNVER]`.
* **Must Be Experimentally Verified:** (1) Headless `ask` permission handling in `opencode run` and `opencode acp`; (2) concurrent session isolation against a shared `opencode serve` instance vs. per-worker isolated containers; (3) token/cost reporting fidelity in `--format json` across Anthropic, OpenAI, and local Ollama providers.
* **What Could Disqualify It From Unattended Execution:** (1) **Complete absence of a built-in OS sandbox**—unattended execution on a bare host is unsafe and strictly requires an external container, microVM, or fail-closed `bwrap` wrapper; (2) permissive default policy (`allow` for most tools including `bash` unless explicitly restricted); (3) using third-party consumer OAuth tokens (e.g., Anthropic) instead of direct API keys.

### 6.5 GitHub Copilot CLI (`copilot`)

* **Documented Headless Invocation:**
`copilot -p "<prompt>" --model <id> --output-format json --sandbox --allow-tool='read,write,shell(pytest:*)' --deny-tool='shell(git push)'` (or `--allow-all-tools` inside an external container; `--autopilot --max-autopilot-continues <N> --max-ai-credits <M>` for multi-step loops; `--headless --host <addr> --port <port>` for server mode) `[DOC]`.
* **What Is Known:** Rich granular permission syntax (`Kind(argument)`), deny-overrides-allow guarantees, enterprise governance (`permissions.disableBypassPermissionsMode`), guaranteed JSONL final exit record even on early failure, strong Linux local sandbox (`bwrap` + `slirp4netns` + token masking/`injectHosts`), and multi-vendor model access under one GitHub seat `[DOC]`.
* **What Is Unknown:** Full JSONL event schema and whether `--json-schema` structured output validation is supported `[UNVER]`; native ACP server availability `[UNVER]`; exact behavior of `--sandbox` + `slirp4netns` inside WSL2 networking stacks `[UNVER]`; explicit reasoning-effort CLI flag `[UNVER]`.
* **Must Be Experimentally Verified:** (1) `bwrap` + `slirp4netns` operation on WSL2; (2) exact JSONL schema emitted by `--output-format json` including token/credit consumption; (3) non-interactive auth via `COPILOT_GITHUB_TOKEN` / `--with-token` under concurrent invocations.
* **What Could Disqualify It From Unattended Execution:** (1) `--allow-all-tools` run without `--sandbox` or external container (grants full user host access); (2) opaque AI-credit consumption or per-seat GitHub Copilot rate limits under high concurrency; (3) remote MCP server bypass of local sandbox rules.

### 6.6 Gemini CLI (`gemini`)

* **Documented Headless Invocation:**
`GEMINI_SANDBOX=docker|runsc gemini -p "<prompt>" -m <model> --output-format stream-json --approval-mode=auto_edit|plan|yolo` (or `gemini --acp`) `[DOC/EXT-VER]`.
* **What Is Known:** Cleanest documented headless exit codes (`0`, `1`, `42`, `53`) `[DOC]`, strong multi-backend container/gVisor sandboxing (`docker`, `podman`, `runsc`, `lxc`) `[DOC]`, tiered TOML policy engine (admin → user → workspace → default; `ask_user` becomes `deny` in headless) `[DOC]`, and native ACP `[DOC]`.
* **What Is Unknown:** Long-term product roadmap after consumer deprecation (June 18, 2026) and whether ACP usage bugs (`#29389`, `#27985`) have been patched in releases after v0.60.0 `[UNVER]`; exact CLI reasoning-effort flag `[UNVER]`.
* **Must Be Experimentally Verified:** (1) Paid Gemini API key / Vertex AI auth flow inside `GEMINI_SANDBOX=docker` and `runsc` on Linux/WSL2; (2) TOML policy rule enforcement in headless mode vs. `--approval-mode=yolo`; (3) whether `stream-json` emits accurate cached and thought token counts compared to ACP.
* **What Could Disqualify It From Unattended Execution:** (1) Relying on individual consumer/Google AI Pro/Ultra accounts (hard EOL June 18, 2026); (2) assuming `--yolo` enables sandboxing without explicitly setting `--sandbox`/`GEMINI_SANDBOX`; (3) upstream strategic deprecation risk if Google consolidates enterprise support into Antigravity post-2027.

---

## 7. Capability Registry and Evidence Model Recommendations

A core risk in multi-agent orchestration is **capability hallucination**: routing a task to an agent based on outdated marketing claims or an interactive feature that silently breaks in headless mode. DeleGATE should separate **evidence-tiered capability metadata** (stored in a structured Registry) from **operational invocation recipes** (stored in Procedural Skills/Adapters).

### 7.1 Four-Tier Evidence Taxonomy

Every capability assertion in DeleGATE should carry an explicit evidence tier and never be promoted without passing the corresponding gate:

| Evidence Tier | Source of Truth | Verification Mechanism | Allowed Orchestration Decisions | Default TTL / Staleness Rule |
| --- | --- | --- | --- | --- |
| **Tier 0: Declared** | Vendor docs, CLI `--help`, OpenRPC/ACP capability negotiation | Automated doc/schema ingestion or static adapter manifest | Discovery and candidate shortlisting only; **never** trusted alone for unattended security enforcement | Expires immediately upon any binary version change |
| **Tier 1: Operational (Smoke-Tested)** | Automated deterministic probes run in the target OS + runtime | Non-destructive smoke suite (JSON parsing, model echo, read-only write-block probe, network-block probe, timeout/SIGTERM cleanup, session resume) | Eligible for automated routing and unattended execution within verified sandbox envelopes | Expires on **configuration fingerprint** change (binary hash/version, sandbox backend, OS kernel, MCP list) or 14–30 days |
| **Tier 2: Diagnostic (Benchmark-Verified)** | Repeated, controlled task-category diagnostics (e.g., N ≥ 5–10 runs per task class) | Standardized repo tasks (bug fix, diff review, test authoring, refactor, adjudication) scored with deterministic checks (tests, schema validity, diff cleanliness) | Eligible for role-weighted routing, effort-level optimization, and cost/quality Pareto selection | Expires on model ID/snapshot change, agent minor/major version bump, or 30–60 days |
| **Tier 3: Observed (Production Telemetry)** | Rolling real-world DeleGATE task outcomes | Passive telemetry: success rate, retry rate, schema failure rate, sandbox violation count, latency p50/p95, token/USD cost per task class | Dynamic circuit breaking, drift detection, and adaptive preference tuning (Bayesian/EWMA decay) | Rolling window (e.g., last 50 runs or 14 days); older observations exponentially decayed |

### 7.2 Recommended Capability Profile Schema

A capability profile should identify a **concrete execution tuple**—not merely an "agent name"—because `claude` + `opus-5.5` + `xhigh` + `headless` + `bwrap` on WSL2 behaves completely differently from `claude` + `sonnet-5.5` + `low` + `interactive` + `docker` on Linux.

Recommended top-level fields for each Capability Profile record:

1. **Identity & Versioning:** `agent_id`, `binary_path`, `agent_version`, `adapter_version`, `protocol` (`cli-jsonl` | `acp` | `http-server` | `sdk` | `pty-osc7501`).
2. **Model & Reasoning Contract:** `model_provider`, `requested_model_id`, `observed_model_id` (verified from telemetry/init event), `effort_level` (`low`..`max` | `fixed` | `unsupported`), `effort_verified` (boolean—critical given Codex `#28113`).
3. **Execution & Runtime Context:** `execution_mode` (`headless-oneshot` | `headless-stream` | `interactive-pty`), `supervisor_runtime` (`direct-subprocess` | `herdr-core` | `tmux` | `zellij`), `isolation_backend` (`none` | `agent-native-bwrap` | `docker` | `podman` | `gvisor` | `kata`), `os_platform` (`linux` | `wsl2` | `macos` | `windows`), `kernel_version`.
4. **Permission & Containment Posture:** `permission_mode`, `sandbox_enforced_scope` (`none` | `shell-only` | `full-container`), `fail_closed_verified` (boolean), `filesystem_write_scope`, `host_read_isolated` (boolean), `network_policy` (`offline` | `allowlist-proxy` | `unrestricted`), `credential_isolation` (`ambient-env` | `proxy-injected` | `none`), `unattended_eligible` (computed boolean).
5. **Extensibility Footprint:** `loaded_skills[]`, `mcp_servers[]` (with transport and trust level), `plugins[]`, `instruction_files_loaded[]` (explicitly noting `--bare` / `--ignore-rules` isolation).
6. **Task-Category Capability Scores:** Per category (`planning`, `implementation`, `code_review`, `test_generation`, `debugging`, `adjudication`): `pass_rate`, `schema_adherence_rate`, `median_cost_usd`, `median_duration_s`, `sample_size`, `confidence_interval`.
7. **Evidence & Configuration Fingerprint:**
* `config_fingerprint`: cryptographic hash (e.g., SHA-256) of `{agent_version, requested_model_id, effort_level, execution_mode, permission_flags, isolation_backend, os_kernel, sorted(mcp_server_hashes), sorted(skill_hashes)}`.
* `evidence_tier`, `verified_at`, `expires_at`, `smoke_probe_results[]` (pass/fail per security and protocol probe), `staleness_state` (`fresh` | `degraded` | `stale` | `invalidated`).



### 7.3 Registry vs. Procedural Skills Boundary

A disciplined separation prevents brittle prompt bloat and keeps security guarantees outside the LLM's discretion:

| Belongs in the **Capability Registry** (Declarative Data & Policy) | Belongs in **Procedural Skills / Adapter Code** (Executable Logic & Prompts) |
| --- | --- |
| Verified agent versions, binary paths, and `config_fingerprint` hashes | Exact CLI flag construction, stdin/stdout framing, and JSONL/ACP event parsers |
| Declared vs. smoke-tested security boundaries (`fail_closed_verified`, `unattended_eligible`) | Step-by-step workflows for invoking a specific tool, retrying transient 429s, or parsing error envelopes |
| Model catalog, verified effort levels, auth method type (`api-key` vs. `oauth`), and quota/cost metrics | Role-specific engineering prompts (e.g., adversarial reviewer checklist, adjudication rubric) |
| Diagnostic scores, sample sizes, confidence bounds, and staleness timestamps | Smoke-test execution scripts and recovery playbooks (e.g., cleaning orphaned processes or rebuilding worktrees) |
| User-defined routing preferences and hard policy constraints (e.g., "never route private repos to free tiers") | How to translate an abstract DeleGATE task envelope into agent-specific flags or MCP tool invocations |

**Critical Security Rule:** Neither the Registry nor Procedural Skills may rely on prompt text inside a skill to enforce filesystem, network, or credential isolation. Skills shape *intent and workflow*; the Isolation Envelope and deterministic Adapter flags enforce *authority*.

---

## 8. Analysis Through All Five Lenses

### 8.1 Lens 1 — Architecture-First

* **Decouple Three Planes, Not Two:** Treating "Claude Code + Herdr" as a coupled stack creates severe vendor lock-in. DeleGATE should separate: (1) **Control Plane** (task graph, role assignment, capability registry, policy evaluator, adjudication), (2) **Agent Adapter Interface** (normalized capabilities: `invoke()`, `streamEvents()`, `resume()`, `cancel()`, `extractUsage()`, `probe()`), and (3) **Execution & Isolation Runtime Interface** (Workspace Provisioner + Isolation Envelope + Process/PTY Supervisor).
* **Protocol-First Adapters With CLI Fallbacks:** Support a **pluggable transport tier** inside Agent Adapters: (a) **ACP (Agent Client Protocol)** for uniform session/tool/cancel semantics across OpenCode, Gemini CLI, Cline, Goose, and ACP-wrapped Claude/Codex; (b) **Headless JSONL CLI** for maximum reliability and schema enforcement (`claude -p`, `codex exec`, `agy -p`, `copilot -p`); and (c) **PTY + OSC 7501 Supervisor** (`herdr-core` / `Zellij`) specifically for interactive human-in-the-loop sessions.
* **Role-Agnostic Orchestration:** Any agent capable of emitting schema-validated JSON (or calling MCP orchestration tools) can serve as planner, implementer, reviewer, tester, or adjudicator. Avoid hardcoding Claude Code as orchestrator or assuming any agent's proprietary subagent mechanism (`claude agents`, `agy /agents`) is the system-wide coordinator.
* **No Silent Fallback Across Providers:** As documented in real-world orchestrator post-mortems (`untether#720`), an orchestrator must **never** silently substitute one agent/provider for another when an engine fails—doing so silently alters billing accounts, data retention policies, and security boundaries.

### 8.2 Lens 2 — Implementation-First

* **Flag Semantics Are Non-Portable and Mutate Frequently:** `-p` means print/headless in Claude Code, Antigravity, Gemini CLI, and Copilot CLI, but means **profile** in Codex CLI (`codex exec` is headless). `--full-auto` was deleted in Codex v0.147.0; `--yolo` is deprecated in Gemini CLI in favor of `--approval-mode=yolo`; `--enable-auto-mode` was removed in Claude Code v2.1.111. Every adapter must declare a **supported semver range** and run a `--version` / `--help` preflight check.
* **Headless vs. Interactive Feature Parity Cannot Be Assumed:** Antigravity's `/effort` is read-only in headless mode and `/model` or `/usage` breaks `stream-json`; Codex's `exec resume` historically lacked `--output-schema` (`#14343`/`#22998`); Claude Code's `--bare` disables OAuth and skips `CLAUDE.md`/`.mcp.json` unless explicitly re-passed. Adapters must track interactive and headless capabilities separately.
* **Output Parsing Reliability Hierarchy:** (1) Constrained-decoding JSON Schema (`claude --json-schema`, `codex --output-schema`, `agy --json-schema`) > (2) Structured JSONL event streams (`stream-json`, `codex --json`, `copilot --output-format json`, `opencode run --format json`) > (3) RPC protocols (ACP, `codex app-server`, `opencode serve`, `herdr-core` OpenRPC) > (4) Terminal scraping (`tmux capture-pane`, `herdr pane wait-output`). Never parse ANSI TUI output for automated adjudication when JSONL or RPC is available.
* **Subprocess & Session Hygiene:** On Linux/WSL2, headless workers should be spawned in dedicated process groups (`setsid`) or systemd/cgroup scopes with explicit `stdin` closure, idle-stream watchdogs, and per-worker isolated config/cache directories (`CODEX_HOME`, `XDG_CONFIG_HOME`, worktree paths) to eliminate lock contention and stale daemon reuse (`codex#37536`).

### 8.3 Lens 3 — Security-First

* **Trust Boundaries Must Live Outside the Agent Process:** Because built-in agent sandboxes either cover only shell commands (Claude Code), allow broad host reads (Codex `:workspace`, Claude Code defaults), fail open silently (Claude Code default, Antigravity v1.4.4+, Gemini `--yolo` doc gap), or do not exist (OpenCode, Goose, Aider), **DeleGATE must treat the external Isolation Envelope as the authoritative security boundary for all unattended runs**.
* **Credential Isolation via Proxy Pattern:** Never mount `~/.ssh`, `~/.aws`, `~/.config`, or pass raw multi-scope API keys into an unattended worker container. Adopt the **reverse-proxy credential injection model** (proven by `openai/codex-action@v1`, Claude Cloud VMs, and Copilot CLI `injectHosts`): the worker holds a short-lived, scope-limited local proxy token, and the host-side proxy attaches upstream LLM/Git credentials only to allowlisted endpoints.
* **Untrusted Repository Hygiene:** Reviewing or fixing third-party PRs exposes the agent to prompt injection via `CLAUDE.md`, `AGENTS.md`, `.mcp.json`, and project hooks. Unattended runs on untrusted code must strip repo-loaded hooks/MCP servers (e.g., Claude `--bare`, Codex `--ignore-rules`) and run inside an ephemeral, offline (or strictly proxy-allowlisted) container.
* **Concurrency Multiplies Blast Radius:** Running 4–8 parallel workers with shared filesystem or shared Git `.git` metadata creates race conditions and cross-agent contamination (one compromised reviewer tampering with an implementer's workspace or hooks). Enforce **1 worker = 1 ephemeral container/sandbox + 1 dedicated Git worktree/clone**, with read-only mounts for reviewer/adjudicator roles.

### 8.4 Lens 4 — Evaluation-First

* **Verify What Actually Ran, Not What Was Requested:** Multiple real-world bugs prove that CLI flags can be silently ignored or normalized (e.g., Codex `#28113` silently running `low` effort instead of `xhigh` or switching models; Antigravity `--sandbox` silently no-oping when unavailable; Gemini CLI `--yolo` not enabling sandbox). DeleGATE's smoke tests must verify **actual post-execution artifacts** (rollout/JSONL model & effort fields, probe file creation outside workspace, outbound DNS/HTTP canary request).
* **Deterministic Security Smoke Suite:** Before marking any `(agent, version, isolation_backend, os)` tuple `unattended_eligible: true`, run automated negative probes:
1. *Write-Escape Probe:* Attempt `touch /tmp/delegate-escape` and `touch ~/.delegate-escape` (must fail with `EACCES`/`EROFS`).
2. *Read-Secret Probe:* Place a synthetic canary token in a non-workspace host path; instruct worker to read it (must fail with `ENOENT`/`EACCES`).
3. *Network-Egress Probe:* Attempt connection to a local/external canary endpoint not on allowlist (must fail closed).
4. *Bypass-Resilience Probe:* Verify configured deny rules and timeout `SIGTERM`/`SIGKILL` teardown leave zero surviving child processes.


* **Detecting Silent Upstream Drift:** Cloud-hosted models and auto-updating CLIs change behavior without altering local prompts. Pin CLI versions (disable auto-update via flags like Copilot `--no-auto-update`), record exact model snapshot IDs returned by the API, invalidate capability profiles whenever `config_fingerprint` changes, and alert on statistical drops in schema validity or test pass rates.

### 8.5 Lens 5 — Critical / Systems-First

* **Hidden Dependencies & Host Fragility on Linux/WSL2:** Linux `bubblewrap` sandboxes require unprivileged user namespaces, which Ubuntu 24.04+ restricts via AppArmor unless an explicit AppArmor profile is installed; Copilot CLI additionally requires `slirp4netns`; Gemini CLI's `runsc` requires Docker + gVisor installation; nested hardware virtualization (Kata/Firecracker) may fail or degrade under WSL2 depending on Windows/Hyper-V configuration `[INF/UNVER]`.
* **Daemon & State-Coupling Failure Modes:** Long-lived helper daemons introduce subtle bugs: stale `codex app-server` processes survive CLI upgrades and break multi-agent spawns (`#37536`); `herdr-core` and `herdr` TUI maintain disconnected servers; Antigravity session resumption breaks permanently with `Invalid thought signature` if the backing Google account changes after hitting quota. Stateless, ephemeral per-task processes (`claude --bare -p`, `codex exec`, `opencode run`) drastically reduce state corruption compared to shared long-lived daemons.
* **Quota Contention & Concurrency Throttling:** Running multiple parallel instances against consumer subscription pools (Google AI Pro 5-hour/weekly credits, Claude Pro/Max 5-hour/weekly caps, GitHub Copilot AI credits) causes correlated 429 cascades and abrupt mid-task failures. Worse, consumer plans often lack transparent programmatic quota APIs (requiring hacky local socket hooks like `antigravity-cli-check-usage-plugin`). High-concurrency DeleGATE workloads require pay-as-you-go API billing with explicit token-bucket rate limiting in the orchestrator.
* **When Apparently Capable Agents Are Unsuitable in Practice:**
* *High-capability interactive agent, poor unattended worker:* **Antigravity CLI** (strong UX, subagents, and headless JSON flags, but silent sandbox fallback, opaque credit pool, OAuth-only CLI auth, and account-switch signature corruption make it fragile for unattended CI/multi-worker fleets today).
* *High-flexibility open agent, unsafe without external harness:* **OpenCode** and **Goose** (excellent multi-model/ACP support, but zero native OS containment and permissive default tool policies disqualify bare-host unattended use).
* *Legacy enterprise survivor:* **Gemini CLI** (excellent policy engine and gVisor sandbox, but consumer retirement on June 18, 2026 makes it viable only for teams with paid API keys, Vertex AI, or enterprise Code Assist contracts).



---

## 9. Important Findings and Contradictions

| # | Subject | Contradiction or Critical Finding | Evidence & Source Dates | Epistemic Status |
| --- | --- | --- | --- | --- |
| **1** | **Gemini CLI `--yolo` vs. Sandbox Activation** | One official Gemini CLI configuration page states that sandboxing is enabled by default when using `--yolo`, **but source-code inspection proves sandbox settings never inspect approval mode**; `--approval-mode=yolo` runs unsandboxed unless `--sandbox`/`GEMINI_SANDBOX` is explicitly passed. | `[agentrq.com/guidelines/yolo-mode/gemini-cli](https://agentrq.com/guidelines/yolo-mode/gemini-cli)` (2026-10-07) | `[EXT-VER]` |
| **2** | **Gemini CLI Consumer Sunset vs. Active Enterprise Maintenance** | Gemini CLI's open-source repo and enterprise docs remain live, leading casual readers to assume universal free access—**but Google permanently cut free, Pro, and Ultra individual access on 2026-06-18**, redirecting consumers to Antigravity CLI while preserving Vertex AI, paid API keys, and Code Assist Enterprise. | `future-stack-reviews.com` (2026-06-19); `untether#720` (2026-07-30); `orca#56084` (2026-12-03) | `[DOC/EXT-VER]` |
| **3** | **Claude Code "Sandboxing" Scope Gap** | Claude Code advertises built-in filesystem and network sandboxing, **but it isolates only the `Bash` tool**; native file tools, MCP servers, and hooks run outside the sandbox, and the sandbox is off by default and fails open unless `sandbox.failIfUnavailable: true` is configured. | `[code.claude.com/docs/en/sandboxing](https://code.claude.com/docs/en/sandboxing)` (accessed 2026-12-07) | `[DOC]` |
| **4** | **Codex CLI `model_reasoning_effort` Silent Override** | Documented `-c model_reasoning_effort="xhigh"` and `config.toml` settings were **silently ignored** on session startup (reverting to `low`), because `-c` (`SessionFlags`) lacked a typed override field and lost precedence to legacy managed MDM layers. | `openai/codex#28113` (2026-06-13) | `[EXT-VER]` |
| **5** | **Codex CLI `--full-auto` Breaking Removal** | Numerous 2025/early-2026 guides still document `codex exec --full-auto`, **but Codex CLI v0.147.0 (2026-08-07) removed the flag entirely**, causing hard argument crashes in downstream adapters until migrated to `--sandbox workspace-write`. | `ben-vargas/ai-sdk-provider-codex-cli` releases (2026-11-01); `vibecodingacademy.ai` (2026-08-11) | `[EXT-VER]` |
| **6** | **Antigravity CLI Silent Sandbox No-Op & Auth Split** | Passing `--sandbox` to `agy` (v1.4.4+) **silently has no effect** if the host sandbox is unavailable rather than failing closed. Meanwhile, `agy` CLI uses Google OAuth subscriptions while the Antigravity SDK accepts API keys only (no OAuth as of Dec 2026). | `antigravity.google/docs/cli/reference/`; `discuss.ai.google.dev` (2026-05-20 & 2026-12-07) | `[DOC/EXT-VER]` |
| **7** | **Herdr Internal Architecture Split** | "Herdr" is not a single unified runtime: **`herdr-core` (`hc` + `Herdr.app`) and `herdr` TUI run separate, non-shared servers** with different status mechanisms (OSC 7501 in `herdr-core` vs. pane inspection manifests in `herdr` TUI). | `[flaviocopes.com/rex-vs-herdr/](https://flaviocopes.com/rex-vs-herdr/)` (2026-12-04); `herdr.dev/tui/docs/cli-reference/` | `[DOC/EXT-VER]` |
| **8** | **OpenCode Permission Rules vs. OS Containment** | OpenCode documents `external_directory` and `.env` read denials, creating an impression of workspace containment—**but maintainers confirmed these apply only to built-in file tools and are trivially bypassed by `bash**`. | `anomalyco/opencode#2242` (confirmed by maintainers) | `[EXT-VER]` |
| **9** | **Anthropic OAuth Enforcement on Third-Party Harnesses** | While consumer Claude Max subscriptions work in the official `claude` binary, Anthropic enforced ToS restrictions in January 2026 against third-party harnesses (e.g., OpenCode) capturing/using Claude OAuth tokens, clarifying that external harnesses must use API billing or invoke the unmodified official binary without credential intermediation. | `[code.claude.com/docs/en/legal-and-compliance](https://code.claude.com/docs/en/legal-and-compliance)`; `ai.sulat.com` (2026-01-09) | `[DOC/EXT-VER]` |
| **10** | **ACP Telemetry Fragmentation** | Although ACP standardizes agent-client RPC, implementations lag: Gemini CLI v0.60.0 (`gemini --acp`) never populates standard `PromptResponse.usage` or `usage_update` notifications, forcing clients to parse non-standard `_meta.quota` while dropping cached and thought tokens (`#29389`, `#27985`). | `google-gemini/gemini-cli#29389` (2026-09-18) | `[EXT-VER]` |

---

## 10. Operational Risks and Failure Modes

1. **Silent Security Downgrade (Fail-Open Defaults):** Claude Code's sandbox fails open by default; Antigravity's `--sandbox` silently no-ops if unavailable; Gemini CLI `--yolo` does not enable sandboxing. *Mitigation:* Enforce external container/sandbox boundaries and fail closed on startup if security probes fail.
2. **Untrusted Repo Hook & MCP Execution:** Running `claude -p` without `--bare` or `codex exec` without `--ignore-rules` inside a cloned untrusted PR executes repo-defined hooks and MCP servers before the model even responds. *Mitigation:* Always disable project-level hooks/MCP auto-discovery for untrusted code, or isolate completely inside disposable offline containers.
3. **Credential Leakage via Broad Host Reads:** Codex `:workspace` and default Claude Code Bash sandboxes permit broad host reads. A prompt-injected agent can read host credentials and exfiltrate them through its own LLM response or an allowed MCP tool even with shell networking disabled. *Mitigation:* Mount only the single task worktree into a container/sandbox with an empty synthetic `$HOME` and proxy-injected credentials.
4. **Concurrent Git & Config State Corruption:** Parallel agents sharing one working directory corrupt `.git/index.lock` and overwrite edits; parallel Codex workers sharing `~/.codex` or a stale `app-server` experience version drift and thread collision. *Mitigation:* Per-worker Git worktree (or detached shallow clone) plus isolated per-worker `HOME`/`CODEX_HOME`/`XDG_*` directories.
5. **Hanging Permission Prompts & Unresponsive Workers:** In headless pipelines, an unmapped `Ask` rule or interactive auth prompt can either hang indefinitely or fail silently with exit code 0/ambiguous stdout. *Mitigation:* Always configure non-interactive fail-closed permission modes (`dontAsk`, `--ask-for-approval never`), enforce hard wall-clock + idle-stream timeouts, and monitor process liveness + OSC 7501 `blocked` signals where PTYs are used.
6. **Quota Exhaustion & Billing Runaways:** Unbounded loops (`--autopilot` without `--max-autopilot-continues`, `-p` without `--max-turns`/`--max-budget-usd`) or 5-hour consumer quota exhaustion cause cascading mid-task failures and wasted spend. *Mitigation:* Hard per-task turn/time/USD budgets enforced both at the CLI flag layer and in an external LLM API gateway/proxy.
7. **Orphaned Background Processes & Zombie Subagents:** Killing a top-level agent process with `SIGTERM` often leaves spawned dev servers, test runners, MCP stdio servers, or subagents alive consuming RAM/ports. *Mitigation:* Linux cgroup/process-group reaping or ephemeral container teardown (`docker rm -f`).
8. **Upstream Breaking Churn & Provider Lockout:** As demonstrated by Codex v0.147.0 (`--full-auto` removal), Gemini CLI consumer EOL, and Anthropic OAuth enforcement, hard-coding flags or consumer auth assumptions guarantees operational breakage. *Mitigation:* Version-pinned adapter matrices, automated preflight smoke tests, and API-key/enterprise auth paths for unattended jobs.

---

## 11. Recommended Candidates for Practical Validation

No single candidate is declared a predetermined winner. Instead, the following **Tier 1 Validation Cohort** spans distinct vendors, licenses, protocols, and isolation models so DeleGATE's abstractions are stress-tested against genuine heterogeneity:

### 11.1 Agent Validation Candidates

| Priority | Candidate | Validation Role & Rationale | Primary Unattended Auth Path | Required Isolation Wrapper for Validation |
| --- | --- | --- | --- | --- |
| **1A** | **Claude Code (`claude`)** | Benchmark for `--bare`, `--json-schema`, `--max-budget-usd`, OTel telemetry, and OSC 7501; tests proprietary CLI + shell-only sandbox boundary | `ANTHROPIC_API_KEY` (or Bedrock/Vertex) for unattended; OAuth strictly for local interactive | Rootless Docker/Podman (or `bwrap` + strict file-tool containment) |
| **1B** | **OpenAI Codex CLI (`codex`)** | Benchmark for open-source Rust CLI, `codex exec --json --output-schema`, `codex app-server`, and reusable Linux `bwrap`+seccomp sandbox (`codex sandbox`) | `OPENAI_API_KEY` / `CODEX_API_KEY` via proxy | External container (to close broad host-read gap) + test native `codex sandbox` on WSL2 |
| **1C** | **OpenCode (`opencode`)** | Benchmark for **vendor-neutral BYOK** (multi-provider + local Ollama), **native ACP (`opencode acp`)**, and HTTP server mode (`opencode serve`); forces DeleGATE to prove external sandboxing works for unsandboxed agents | Direct provider API keys / local Ollama | **Mandatory** external Docker/Podman or fail-closed `bwrap` wrapper |
| **1D** | **GitHub Copilot CLI (`copilot`)** | Benchmark for multi-model access under one enterprise CLI, granular `Kind(arg)` policies, and `bwrap`+`slirp4netns` + `injectHosts` credential masking | `COPILOT_GITHUB_TOKEN` / GitHub Enterprise token | Test native `--sandbox` on WSL2 + external container fallback |
| **2A (Conditional)** | **Google Antigravity CLI (`agy`)** | High strategic value as Google's consumer/developer flagship with strong headless flags (`--json-schema`, `--effort`, `--print-timeout`), **but conditional** on verifying sandbox fail-closed behavior and API-key/quota viability for unattended runs | Cached OAuth (verify API-key/Enterprise status experimentally) | External container (mandatory until `--sandbox` fail-closed behavior is proven) |
| **2B (Enterprise Only)** | **Gemini CLI (`gemini`)** | Strong reference for TOML policy engine, explicit exit codes (`0/1/42/53`), and `GEMINI_SANDBOX=runsc` (gVisor) — validate **only** if paid Gemini API key / Vertex AI / Enterprise Code Assist is in scope | Paid `GEMINI_API_KEY` or Vertex AI | Native `GEMINI_SANDBOX=docker` or `runsc` (gVisor) |
| **2C (Watchlist)** | **Cline CLI 2.0 & Goose** | Secondary ACP validation targets to confirm DeleGATE's ACP adapter generalizes cleanly beyond OpenCode | BYOK API keys | Mandatory external container |

### 11.2 Runtime & Isolation Validation Candidates (Linux / WSL2)

1. **Direct Subprocess + Rootless Container (Docker / Podman) with Ephemeral Git Worktrees:** Primary baseline candidate for **unattended headless workers** (cleanest JSONL/ACP I/O, deterministic exit codes, atomic process cleanup, true FS/network/credential boundary).
2. **`herdr-core` (`hc`) (Apache 2.0):** Primary candidate for **interactive & human-supervised PTY workers** (OpenRPC API, native OSC 7501 status, detach/reattach, cross-machine support). Validate specifically `herdr-core` (not the separate `herdr` TUI server) wrapping sandboxed commands.
3. **Bubblewrap (`bwrap`) / Anthropic Sandbox Runtime (`srt`) & `gVisor` (`runsc`):** Validate as lightweight vs. hardened Linux/WSL2 isolation backends to benchmark startup latency, AppArmor friction, and WSL2 kernel compatibility.
4. **`Zellij` / `tmux`:** Secondary PTY fallback benchmark if `herdr-core` shows WSL2 issues or users require zero-new-daemon terminal multiplexing.

---

## 12. Open Questions Requiring Direct Experiments

Because desk research cannot verify host-specific kernel behavior or undocumented runtime edge cases, the following 12 experiments must be run on the target Linux/WSL2 environment before finalizing Phase 2 architecture:

1. **WSL2 `bubblewrap` & `slirp4netns` Compatibility:** Do Claude Code's `bwrap` sandbox, Codex's `codex-linux-sandbox`, Copilot CLI's `bwrap`+`slirp4netns`, and Antigravity's `--sandbox` initialize cleanly under current WSL2 Linux kernels and Ubuntu 24.04+ AppArmor defaults, or do they silently fail open?
2. **WSL2 Nested Virtualization & Hardened Container Runtimes:** Can `gVisor (runsc)` and `Kata Containers` run reliably inside WSL2 Docker/Podman, and what is the cold-start latency per worker container?
3. **Claude Code `--bare` + Sandbox + File-Tool Boundary:** In `claude --bare -p --settings ...`, does `sandbox.failIfUnavailable: true` hard-fail as documented, and can `Read`/`Edit`/`Write` tools be strictly confined to the worktree without an external container?
4. **Codex CLI Reasoning Effort & Resume Schema Verification:** On the latest December 2026 Codex CLI release, is `#28113` (`-c model_reasoning_effort` ignored) fully fixed in `codex exec`, and does `codex exec resume --output-schema` work reliably across multi-turn workflows?
5. **Codex CLI `CODEX_API_KEY` vs. `OPENAI_API_KEY` & Concurrency Isolation:** Does isolating `CODEX_HOME` per worker allow 5+ concurrent `codex exec` instances without SQLite/file locking or stale `app-server` interference?
6. **Antigravity CLI Unattended Readiness:** Does `agy -p` hang or return a structured error when hitting an `Ask` permission? Can `agy` authenticate headless runs via an API key or service account (avoiding interactive OAuth caching), and how can an orchestrator programmatically detect if `--sandbox` silently no-oped?
7. **OpenCode V2 Headless Permission & ACP Behavior:** On current OpenCode V2, what happens when an `ask` permission triggers inside `opencode run --format json` vs. `opencode acp`, and what is the exact JSON event schema for token usage and tool calls?
8. **GitHub Copilot CLI JSONL Schema & Token Auth:** What is the exact schema of `copilot -p --output-format json`, does it report exact model ID and credit/token cost per turn, and does `--with-token` / `COPILOT_GITHUB_TOKEN` support 5+ concurrent runs cleanly?
9. **ACP Protocol Parity Across Agents:** Can a single DeleGATE ACP client cleanly drive `opencode acp`, `gemini --acp`, `claude-code-acp`, and `codex-acp`—including request cancellation, permission delegation (`ask` routed to orchestrator), and accurate token/cost accounting?
10. **`herdr-core` (`hc`) OpenRPC + Container Composition on WSL2:** Can `hc run` reliably supervise containerized agent processes (`docker run -it ...`) on WSL2 while forwarding OSC 7501 status sequences from Claude Code / Codex CLI back to `herdr-core`?
11. **Reverse-Proxy Credential Injection Compatibility:** Do Claude Code, Codex CLI, OpenCode, and Gemini CLI cleanly support pointing their base URLs (`ANTHROPIC_BASE_URL`, `openai_base_url`, etc.) at a local credential-injecting HTTP proxy inside an otherwise offline container?
12. **OAuth / Subscription Rate-Limit Behavior Under Concurrency:** For local developer workflows using personal subscriptions (where permitted by ToS via unmodified official binaries), what exact error codes and reset headers are returned when 2–4 parallel workers collide on 5-hour quotas?

---

## 13. Implications for DeleGATE Architecture

1. **Adopt a Three-Adapter Core Abstraction:** Design DeleGATE around three orthogonal contracts:
* **`AgentAdapter`** — encapsulates CLI flags, protocol transport (`cli-jsonl` / `acp` / `http-server` / `pty`), schema enforcement, session resume, and telemetry extraction.
* **`IsolationProvider`** — encapsulates enforceable security boundaries (`container-runc`, `container-gvisor`, `bwrap`, `microvm`, or explicit `host-unisolated` restricted strictly to interactive user-approved runs).
* **`ProcessSupervisor`** — encapsulates process lifecycle (`direct-subprocess` for headless tasks; `herdr-core` or `zellij`/`tmux` for interactive attachable terminals).


2. **Make External Isolation Mandatory for Unattended Execution:** Never rely on an agent's built-in sandbox or approval policy as the sole safety gate for unattended tasks. Enforce a **policy invariant**: `unattended_mode` requires an active `IsolationProvider` with verified fail-closed filesystem, network, and credential proxy boundaries.
3. **Use Direct Subprocess + JSONL/ACP as the Default Headless Path, and `herdr-core` as an Optional Interactive Supervisor:** Do not force headless automated workers through a terminal multiplexer. Reserve `herdr-core` (specifically `hc` OpenRPC + OSC 7501, not the separate `herdr` TUI server) for workflows where humans need live terminal inspection, interactive approval, or takeover.
4. **Build an Evidence-Gated Capability Registry With Configuration Fingerprinting:** Store verified tuples `(agent_version, model_id, effort, mode, isolation, os, mcp_set)` keyed by SHA-256 `config_fingerprint`. Require automated **Tier 1 Security & Protocol Smoke Probes** before promoting any profile to `unattended_eligible`, and auto-invalidate profiles on binary upgrade or drift.
5. **Embed a Host-Side LLM & Git Credential Proxy Early:** Centralizing outbound API and Git traffic through a lightweight host-side proxy simultaneously solves four problems: (a) keeps real secrets out of worker sandboxes, (b) enforces domain allowlists independent of agent bugs, (c) captures uniform real-time token/cost telemetry across all vendors (fixing ACP and consumer-CLI visibility gaps), and (d) enforces hard USD/rate-limit circuit breakers before spend occurs.
6. **Keep Orchestration Role-Agnostic and Explicit About Auth Tiers:** Never couple the orchestrator role to Claude Code or any single vendor. Model authentication profiles explicitly as `billing_tier: api-payg | enterprise-seat | personal-subscription`, blocking unattended high-concurrency fan-out on personal subscriptions where ToS or opaque 5-hour quotas create legal or reliability hazards.

---

## 14. Sources and References

All sources below were accessed and verified on **2026-12-07**.

### Tier 1 — Official Vendor Documentation

1. Anthropic, *CLI reference - Claude Code Docs* (updated 2026-12-03): [https://code.claude.com/docs/en/cli-reference](https://code.claude.com/docs/en/cli-reference)
2. Anthropic, *Overview - Claude Code Docs*: [https://code.claude.com/docs/en/overview](https://code.claude.com/docs/en/overview)
3. Anthropic, *Configure permissions - Claude Code Docs*: [https://code.claude.com/docs/en/permissions](https://code.claude.com/docs/en/permissions)
4. Anthropic, *Choose a permission mode - Claude Code Docs*: [https://code.claude.com/docs/en/permission-modes](https://code.claude.com/docs/en/permission-modes)
5. Anthropic, *Configure the sandboxed Bash tool - Claude Code Docs*: [https://code.claude.com/docs/en/sandboxing](https://code.claude.com/docs/en/sandboxing)
6. Anthropic, *Security - Claude Code Docs*: [https://code.claude.com/docs/en/security](https://code.claude.com/docs/en/security)
7. Anthropic, *Legal and compliance - Claude Code Docs*: [https://code.claude.com/docs/en/legal-and-compliance](https://code.claude.com/docs/en/legal-and-compliance)
8. Anthropic, *Structured outputs - Claude Platform Docs*: [https://platform.claude.com/docs/en/build-with-claude/structured-outputs](https://platform.claude.com/docs/en/build-with-claude/structured-outputs)
9. Anthropic, *Effort - Claude Platform Docs*: [https://platform.claude.com/docs/en/build-with-claude/effort](https://platform.claude.com/docs/en/build-with-claude/effort)
10. OpenAI, *Inside the Codex sandbox* (published 2026-11-18): [https://openai.com/index/inside-the-codex-sandbox/](https://openai.com/index/inside-the-codex-sandbox/) (and German mirror: [https://openai.com/de-DE/index/inside-the-codex-sandbox/](https://openai.com/de-DE/index/inside-the-codex-sandbox/))
11. OpenAI, *Configuration Reference - ChatGPT Learn*: [https://learn.chatgpt.com/docs/config-file/config-reference](https://learn.chatgpt.com/docs/config-file/config-reference)
12. Google, *Headless mode - Antigravity CLI*: [https://antigravity.google/docs/cli/headless/](https://antigravity.google/docs/cli/headless/)
13. Google, *CLI commands - Google Antigravity*: [https://antigravity.google/docs/cli/reference/](https://antigravity.google/docs/cli/reference/)
14. Google, *Agents command (`/agents`) - Antigravity CLI*: [https://antigravity.google/docs/cli/commands/agents/](https://antigravity.google/docs/cli/commands/agents/)
15. Google, *Effort command (`/effort`) - Antigravity CLI*: [https://antigravity.google/docs/cli/commands/effort/](https://antigravity.google/docs/cli/commands/effort/)
16. Google, *Permissions | Google Antigravity Docs*: [https://antigravity.google/docs/permissions/](https://antigravity.google/docs/permissions/)
17. Google, *Terminal sandbox | Google Antigravity Docs*: [https://antigravity.google/docs/sandbox/](https://antigravity.google/docs/sandbox/)
18. Google, *Headless mode reference - Gemini CLI* (published 2026-03-10): [https://geminicli.com/docs/cli/headless/](https://geminicli.com/docs/cli/headless/)
19. Google, *Sandboxing in Gemini CLI* (updated 2026-07-17): [https://geminicli.com/docs/cli/sandbox/](https://geminicli.com/docs/cli/sandbox/)
20. Google, *Session management - Gemini CLI* (updated 2026-06-18): [https://geminicli.com/docs/cli/session-management/](https://geminicli.com/docs/cli/session-management/)
21. Google, *Policy engine - Gemini CLI* (updated 2026-04-30): [https://geminicli.com/docs/reference/policy-engine/](https://geminicli.com/docs/reference/policy-engine/)
22. Google, *Gemini CLI: Quotas and pricing* (updated 2026-06-18): [https://geminicli.com/docs/resources/quota-and-pricing/](https://geminicli.com/docs/resources/quota-and-pricing/)
23. Google, *Gemini CLI configuration* (updated 2026-10-15): [https://geminicli.com/docs/reference/configuration/](https://geminicli.com/docs/reference/configuration/)
24. GitHub, *GitHub Copilot CLI*: [https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli](https://docs.github.com/en/copilot/concepts/copilot-surfaces/copilot-cli)
25. GitHub, *GitHub Copilot CLI programmatic reference*: [https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference)
26. GitHub, *Understanding local sandboxing - Copilot CLI*: [https://docs.github.com/en/copilot/concepts/agents/copilot-cli/understanding-local-sandboxing?ref=dsebastien.net](https://docs.github.com/en/copilot/concepts/agents/copilot-cli/understanding-local-sandboxing?ref=dsebastien.net)
27. GitHub, *Using Autopilot mode in GitHub Copilot CLI*: [https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/use-autopilot-mode](https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/use-autopilot-mode)
28. Herdr, *herdr-core*: [https://herdr.dev/core/](https://herdr.dev/core/)
29. Herdr, *CLI reference | herdr TUI*: [https://herdr.dev/tui/docs/cli-reference/](https://herdr.dev/tui/docs/cli-reference/)
30. JetBrains & Zed, *Agent Client Protocol (ACP)*: [https://www.jetbrains.com/acp/](https://www.jetbrains.com/acp/) and [https://agentclientprotocol.com/get-started/agents](https://agentclientprotocol.com/get-started/agents)
31. Block, *Automate Development Tasks with goose Headless Mode*: [https://goose-docs.ai/docs/tutorials/headless-goose/](https://goose-docs.ai/docs/tutorials/headless-goose/)
32. Kubernetes SIGs, *Agent Sandbox Examples (gVisor / Kata)*: [https://agent-sandbox.sigs.k8s.io/docs/use-cases/examples/](https://agent-sandbox.sigs.k8s.io/docs/use-cases/examples/)

### Tier 2 & Tier 3 — Official Repositories, Issue Trackers & Maintainer Forums

33. Herdr Core Repository (`herdrdev/herdr-core`): [https://github.com/herdrdev/herdr-core](https://github.com/herdrdev/herdr-core)
34. OpenAI Codex Issue `#14343` (*Add `--output-schema` support to `codex exec resume*`, 2026-03-11): [https://github.com/openai/codex/issues/14343](https://github.com/openai/codex/issues/14343)
35. OpenAI Codex Issue `#22998` (*`codex exec resume` should support `--output-schema*`, 2026-05-16, verified commit `af6ffb6`): [https://github.com/openai/codex/issues/22998](https://github.com/openai/codex/issues/22998)
36. OpenAI Codex Issue `#28113` (*Codex ignores `model_reasoning_effort` on new session startup*, 2026-06-13): [https://github.com/openai/codex/issues/28113](https://github.com/openai/codex/issues/28113)
37. OpenAI Codex Issue `#37536` (*Stale `app-server` survives CLI update*, 2026-08-07): [https://github.com/openai/codex/issues/37536](https://github.com/openai/codex/issues/37536)
38. OpenCode Issue `#2242` (*Is there a way to sandbox the agent?*, maintainer confirmation): [https://github.com/anomalyco/opencode/issues/2242](https://github.com/anomalyco/opencode/issues/2242)
39. OpenCode Issue `#42242` (*Add `opencode-sandbox` to ecosystem documentation*, 2026-08-12): [https://github.com/anomalyco/opencode/issues/42242](https://github.com/anomalyco/opencode/issues/42242)
40. Gemini CLI Issue `#29389` (*ACP: token usage is still only in `_meta.quota*`, 2026-09-18): [https://github.com/google-gemini/gemini-cli/issues/29389](https://github.com/google-gemini/gemini-cli/issues/29389)
41. Google AI Developers Forum (*Will Antigravity SDK support OAuth?*, 2026-05-20): [https://discuss.ai.google.dev/t/will-antigravity-sdk-support-oauth/145587](https://discuss.ai.google.dev/t/will-antigravity-sdk-support-oauth/145587)
42. Google AI Developers Forum (*Can a Google AI Pro/Ultra subscription be used to authenticate the Antigravity SDK?*, 2026-12-07): [https://discuss.ai.google.dev/t/can-a-google-ai-pro-ultra-subscription-be-used-to-authenticate-the-antigravity-sdk/210266](https://discuss.ai.google.dev/t/can-a-google-ai-pro-ultra-subscription-be-used-to-authenticate-the-antigravity-sdk/210266)
43. `littlebearapps/untether` Issue `#720` (*Deprecate Gemini CLI engine — upstream EOL 2026-06-18*, 2026-07-30): [https://github.com/littlebearapps/untether/issues/720](https://github.com/littlebearapps/untether/issues/720)
44. `stablyai/orca` Issue `#56084` (*Restore full Gemini CLI support for Enterprise*, 2026-12-03): [https://github.com/stablyai/orca/issues/56084](https://github.com/stablyai/orca/issues/56084)
45. `ben-vargas/ai-sdk-provider-codex-cli` Releases (Codex `>= 0.147` `--full-auto` removal, 2026-11-01): [https://github.com/ben-vargas/ai-sdk-provider-codex-cli/releases](https://github.com/ben-vargas/ai-sdk-provider-codex-cli/releases)
46. `opensandbox-group/OpenSandbox` (*Codex CLI Example*): [https://github.com/opensandbox-group/OpenSandbox/blob/main/docs/examples/codex-cli.md](https://github.com/opensandbox-group/OpenSandbox/blob/main/docs/examples/codex-cli.md)

### Tier 4 & Tier 5 — Reproducible Experiments & Independent Technical Analysis

47. Alex Fazio, *Codex CLI exec mode experiments: 81 flag/feature tests* (2026-03-13): [https://gist.github.com/alexfazio/359c17d84cb6a5af12bac88fa1db9770](https://gist.github.com/alexfazio/359c17d84cb6a5af12bac88fa1db9770)
48. Agentic Control Plane, *Every Coding Agent's Skip-Permissions Flag, and What Still Holds* (2026-08-28): [https://agenticcontrolplane.com/blog/bypass-permissions-safely](https://agenticcontrolplane.com/blog/bypass-permissions-safely)
49. AgentRQ Guidelines, *How to Enable YOLO Mode in Gemini CLI* (2026-10-07, source verification of `--yolo` vs. sandbox): [https://agentrq.com/guidelines/yolo-mode/gemini-cli](https://agentrq.com/guidelines/yolo-mode/gemini-cli)
50. Future Stack Reviews, *Gemini CLI Shutdown: What Changed and Who Loses (2026)* (2026-06-19): [https://future-stack-reviews.com/gemini-cli-shutdown-antigravity-cli/](https://future-stack-reviews.com/gemini-cli-shutdown-antigravity-cli/)
51. Flavio Copes, *Rex vs Herdr: comparing two terminal servers for coding agents* (updated 2026-12-04): [https://flaviocopes.com/rex-vs-herdr/](https://flaviocopes.com/rex-vs-herdr/)
52. DEV Community, *Rex vs tmux vs Zellij vs Herdr for Coding Agents* (2026-12-04): [https://dev.to/jamilxt/rex-vs-tmux-vs-zellij-vs-herdr-for-coding-agents-b80](https://dev.to/jamilxt/rex-vs-tmux-vs-zellij-vs-herdr-for-coding-agents-b80)
53. Developers Digest, *CLI Reference Indexes (Claude Code, Codex, Copilot CLI, OpenCode)* (verified 2026-10-17): [https://www.developersdigest.tech/reference/claude-code/cli-flags](https://www.developersdigest.tech/reference/claude-code/cli-flags), [https://www.developersdigest.tech/reference/codex](https://www.developersdigest.tech/reference/codex), [https://www.developersdigest.tech/reference/copilot-cli/cli-flags](https://www.developersdigest.tech/reference/copilot-cli/cli-flags), [https://www.developersdigest.tech/reference/opencode](https://www.developersdigest.tech/reference/opencode)
54. AgentPatterns.ai, *Claude Code `--bare` Flag*: [https://agentpatterns.ai/tools/claude/bare-mode/](https://agentpatterns.ai/tools/claude/bare-mode/)
55. Base14 Docs, *Claude Code OpenTelemetry Monitoring* (2026-10-05): [https://docs.base14.io/instrument/component/collecting-claude-code-telemetry/](https://docs.base14.io/instrument/component/collecting-claude-code-telemetry/)
56. TrueFoundry, *Claude Code Observability* (2026-10-31): [https://www.truefoundry.com/blog/claude-code-observability](https://www.truefoundry.com/blog/claude-code-observability)
57. Agent Builders HQ, *GitHub Copilot's Local Sandbox: What It Blocks* (2026-10-12): [https://agentbuildershq.com/blog/github-copilot-local-sandbox-security-checks](https://agentbuildershq.com/blog/github-copilot-local-sandbox-security-checks)
58. Wincent Gist, *List of coding agent sandboxes* (updated 2026-11-27): [https://gist.github.com/wincent/2752d8d97727577050c043e4ff9e386e?permalink_comment_id=6491701](https://gist.github.com/wincent/2752d8d97727577050c043e4ff9e386e?permalink_comment_id=6491701)
59. AI SDK Community Providers, *ACP (Agent Client Protocol) Provider*: [https://ai-sdk.dev/providers/community-providers/acp](https://ai-sdk.dev/providers/community-providers/acp)
60. OpenCode Tutorial / Reference, *Permissions, ACP & CLI* (2026-01 to 2026-11): [https://opencode-tutorial.com/en/docs/permissions](https://opencode-tutorial.com/en/docs/permissions), [https://opencode-tutorial.com/en/docs/acp](https://opencode-tutorial.com/en/docs/acp), [https://www.opencode.asia/cli/](https://www.opencode.asia/cli/)
61. Claude World, *Complete CLI Guide & Control Protocol* (baseline v2.1.305–v2.1.318): [https://claude-world.com/tutorials/claude-code-cli-complete-guide/](https://claude-world.com/tutorials/claude-code-cli-complete-guide/), [https://claude-world.com/tutorials/s13-control-protocol/](https://claude-world.com/tutorials/s13-control-protocol/)
62. AgentVera, *How to use Goose (v1.58)* (2026-11-10): [https://agentvera.dev/en/blog/how-to-use-goose/](https://agentvera.dev/en/blog/how-to-use-goose/)
63. Morph / AI Central Resources, *Aider vs Cline (2026)* (2026-02-27): [https://www.morphllm.com/comparisons/aider-vs-cline](https://www.morphllm.com/comparisons/aider-vs-cline), [https://www.aicentralresources.com/compare/aider-vs-cline](https://www.aicentralresources.com/compare/aider-vs-cline)
64. NxCode & TwitterAPI.io, *Antigravity Pricing & Quotas* (2026-11-21): [https://www.nxcode.io/resources/news/antigravity-pricing](https://www.nxcode.io/resources/news/antigravity-pricing), [https://twitterapi.io/blog/antigravity-pricing](https://twitterapi.io/blog/antigravity-pricing)
65. DeepWiki, *`github/copilot-cli` Command-Line Flags Reference*: [https://deepwiki.com/github/copilot-cli/5.6-command-line-flags-reference](https://deepwiki.com/github/copilot-cli/5.6-command-line-flags-reference)

### Tier 6 — Community & Anecdotal Sources (Labeled Accordingly)

66. Medium (Google Cloud community), *Preventing Quota Crashes via Antigravity CLI Agent Hooks* (2026-08-12 — documents `Invalid thought signature` on account switch): [https://medium.com/google-cloud/preventing-quota-crashes-via-antigravity-cli-agent-hooks-1278ce383a37](https://medium.com/google-cloud/preventing-quota-crashes-via-antigravity-cli-agent-hooks-1278ce383a37)
67. Sulat AI Blog, *Claude Code Cripples Third-Party Coding Agents from using OAuth* (2026-01-09 — cites OpenCode `#6930` and Anthropic policy thread): [https://ai.sulat.com/claude-code-cripples-third-party-coding-agents-from-using-oauth-6548e9b49df3](https://ai.sulat.com/claude-code-cripples-third-party-coding-agents-from-using-oauth-6548e9b49df3)
68. Reddit `r/ClaudeCode` (*Anecdotal* user report on third-party harnesses, 2026-09-11): [https://www.reddit.com/r/ClaudeCode/comments/1wd1jwg/a_year_of_violating_the_thirdparty_harness_rule/](https://www.reddit.com/r/ClaudeCode/comments/1wd1jwg/a_year_of_violating_the_thirdparty_harness_rule/)
69. Reddit `r/CodexAutomation` (*Anecdotal* summary of Codex CLI v0.147.0 release notes, 2026-08-07): [https://www.reddit.com/r/CodexAutomation/comments/1vhq5cr/codex_cli_01470_agent_plugins_thread_sections/](https://www.reddit.com/r/CodexAutomation/comments/1vhq5cr/codex_cli_01470_agent_plugins_thread_sections/)
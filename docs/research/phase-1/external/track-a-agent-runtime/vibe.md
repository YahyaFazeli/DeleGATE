# Deep Research Report: Agent & Runtime Ecosystem for DeleGATE (Track A)

**Researcher:** Independent external research agent 01
**Research window:** December 6–7, 2026 (all live web access performed on these dates)
**Status:** Research only. No DeleGATE code was read, modified, or implemented; no tools were installed. The research environment did not provide access to the DeleGATE repository, so the report is delivered in full here instead of at `docs/research/phase-1/external/track-a-agent-runtime/agent-01.md`.

**Evidence labels used throughout:** **[D]** documented in an official primary source that was opened and read during this research; **[S]** sourced from credible secondary or community material (labeled anecdotal where applicable); **[I]** this researcher's inference; **[V]** cannot be verified from this environment and must be experimentally confirmed.

---

## 1. Executive Summary

1. **The headless-CLI contract has converged, which makes an adapter layer feasible.** Claude Code (`-p`), Codex (`codex exec`), Antigravity (`agy -p`), Gemini CLI (`-p`), GitHub Copilot CLI (`-p`), OpenCode (`opencode run`), Amp (`amp -x`), and Qwen Code all document a non-interactive invoke-and-exit mode with exit codes and at least one machine-readable output format (json or NDJSON/stream-json). A uniform adapter interface (prompt in → events/result out, exit code, session id) can cover all of them without redesign. **[D]**
2. **Sandboxing quality differs radically and is the single most important disqualifier for unattended execution.** Codex documents an OS-enforced sandbox with network off by default and a separate approval policy; Claude Code documents an OS-enforced sandbox for *shell commands only* (bubblewrap/socat on Linux/WSL2, Seatbelt on macOS), with its own file tools, MCP servers, and hooks explicitly outside the sandbox; Gemini CLI sandboxing is optional and multi-backend; OpenCode and Copilot CLI document *application-level permission rules* with no OS sandbox. Approval configuration, worktrees, and working directories are not sandboxes. **[D]**
3. **Model identity is not reliably stable anywhere when aliases are used.** Claude Code's `opus`/`sonnet`/`haiku` aliases resolve to different concrete models per provider, and Codex, Antigravity, OpenCode, and Copilot CLI all accept free-form model selectors. Capability profiles must record the *resolved* model (from run output where available, e.g., Antigravity's `stream-json` `init`/usage payloads or Gemini CLI's per-model stats), not the alias. **[D]**
4. **Herdr is a strong runtime candidate but is screen-scraping at its core.** Herdr detects agent state (`idle`/`working`/`blocked`) by reading terminal pane contents against per-agent detection manifests, upgraded by per-agent integrations and an open status protocol (OSC 7501). It explicitly warns that a mistaken `idle` can cause automation to type into an approval dialog. It is open source (Apache-2.0) with a real control plane (CLI + socket API + worktree management + remote machines), but its reliability contract is heuristic, not protocol-guaranteed. **[D]**
5. **The same binary is both worker and orchestrator risk.** Antigravity ships built-in multi-agent primitives (`/swarm`, `/teamwork`, `/boost`, Agent Manager with background subagents), Codex ships `codex agents`, `codex queue`, and a remote app-server, and Herdr lets any agent spawn helpers via `hc run --bg`. An external orchestrator like DeleGATE must decide how to *contain* agents that orchestrate on their own, or it will lose the ability to reason about who is doing what. **[D]**/**[I]**
6. **Concurrency collides with per-account quotas, and per-user daily caps are documented and small.** Gemini CLI documents 250–2,000 requests/user/day depending on auth tier; Antigravity exposes `/usage`/`/credits`; Claude Code documents subscription usage limits; OpenAI safety monitoring can end (not pause) a Codex CLI task. Running 5–10 parallel workers on one subscription is a first-class operational risk, not an edge case. **[D]**
7. **Recommended validation set (shortlist, not winners):** headless-first workers: Codex CLI, Claude Code, Gemini CLI, Antigravity CLI, OpenCode, GitHub Copilot CLI; long-shot/legacy: Amp (needs API key economics), Qwen Code (Gemini-fork semantics), Aider (no structured output). Runtime candidates: direct subprocess (baseline), Herdr, tmux-based (CAO/claude-squad pattern), container-per-worker (Docker/container-use) as the security complement to OS-level agent sandboxes. Cursor CLI could not be verified from this environment and needs a documentation re-check before validation. **[I]**

---

## 2. Research Methodology and Source Quality

### 2.1 Method

- Live web research on December 6–7, 2026, using federated web search followed by opening and reading primary pages (official docs, official repos, raw repository files).
- Priority order per the brief: official documentation → official repositories → maintainer material → reproducible technical experiments → independent analysis → community discussion.
- No software was installed; no experiments were run. This pass is documentation- and source-level; all "operational" claims are therefore marked for experimental verification (Section 12).
- Each important claim below carries a source URL and an evidence label. Where documentation contradicted observation or changed between versions, the contradiction is recorded in Section 9.

### 2.2 Research environment limitations (material caveat)

This research harness served several vendor documentation domains through mirror/proxy domains (e.g., OpenAI CLI reference served from `learn.chatgpt.com`, some Claude Code pages from mirror domains). One fetch of `cursor.com/docs/cli/headless` returned content for a *different* vendor's CLI (xAI Grok CLI: `grok -p`, `--always-approve`), which is a clear documentation-source anomaly. Consequences:

- All Cursor CLI capability claims are marked **[V]** (unverified) in this report; nothing about Cursor CLI should be trusted from this pass.
- Fidelity of model names and flag names read from mirrored pages (e.g., `gpt-6.2-sol`, Opus 5.5/Fable 5.2 alias tables) should be re-confirmed against the canonical vendor domains from a normal network before being encoded in DeleGATE's capability registry. The structural findings (which flags and modes *exist*) are consistent across primary and mirror sources; exact spelling should be re-verified.

### 2.3 What this pass did not do

- Did not run any agent binary, so no behavior is "experimentally verified."
- Did not inspect source code beyond raw doc files.
- Did not evaluate *task quality* of any model or agent; that is out of scope for desk research and belongs to the diagnostics workstream.

---

## 3. Agent and Model Capability Matrix

Legend: ✔ documented; ◐ documented with caveats; ✖ not documented / not found; ? unknown (needs verification).

### 3.1 Claude Code (Anthropic)

| Capability | Status | Evidence |
|---|---|---|
| Headless invocation | ✔ `claude -p "<prompt>"`, `--print`; exits 0 on success, non-zero on failure; rejects `--bg` in print mode | [Headless docs](https://code.claude.com/docs/en/headless) [D] |
| Output formats | ✔ `text`, `json`, `stream-json` via `--output-format` | [Headless docs](https://code.claude.com/docs/en/headless) [D] |
| Session model | ✔ `-c` continue most recent in cwd; `-r "<session>"` resume by ID or name; `--continue` in print mode | [CLI reference](https://code.claude.com/docs/en/cli-reference) [D] |
| Model selection | ✔ `--model`/`/model` with aliases (`default`, `best`, `sonnet`, `opus`, `haiku`, `fable`, `opusplan`, `sonnet[1m]`, `opus[1m]`) or full model names; aliases resolve differently per provider (documented per-provider table); `ANTHROPIC_DEFAULT_*_MODEL` pinning | [Model configuration](https://code.claude.com/docs/en/model-config) [D] |
| Reasoning/effort control | ◐ Docs describe "effort level" per model and model+effort guidance article exists; exact CLI/env knob not captured in this pass | [Model configuration](https://code.claude.com/docs/en/model-config) [D] + [V] |
| Structured output | ◐ `json`/`stream-json` envelopes; Agent SDK (Python/TS) offers structured outputs and tool-approval callbacks; schema-enforced structured output via CLI not confirmed | [Headless docs](https://code.claude.com/docs/en/headless) [D] + [V] |
| Concurrency | ✔ Multiple independent processes are the designed usage; documented `--max-budget-usd`, background-wait ceilings (`CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS`), `BASH_DEFAULT_TIMEOUT_MS` for long subagent commands | [Headless docs](https://code.claude.com/docs/en/headless) [D] |
| Tools/MCP/extensibility | ✔ Hooks, skills, custom commands, subagents, MCP, plugins (`--mcp-config`, `--agents`, `--plugin-dir`); `--bare` mode skips auto-discovery (and in bare mode hooks do not run even if passed) | [Headless docs](https://code.claude.com/docs/en/headless) [D] |
| Auth | ✔ Subscription OAuth (`claude auth login`, `--console` for API billing) or `ANTHROPIC_API_KEY`; `--bare` mode never reads OAuth/keychain, requires `ANTHROPIC_API_KEY` (or Bedrock/Foundry/Agent Platform provider creds) | [Headless docs](https://code.claude.com/docs/en/headless) [D] |
| Usage/cost visibility | ◐ Subscription usage limits documented by Anthropic Help Center; per-run token usage in output formats not captured in this pass | [V] for per-run usage fields |
| Automation suitability | Strong: SDK-backed, documented exit codes, documented failure printing to stdout, bare mode designed for scripts. Bare-mode semantics changed across versions (see §9) | [D] |

**What is unknown / must be verified:** exact effort-level control surface; whether `-p` runs respect sandbox settings enabled only in project files; stream-json event schema stability; per-run cost/token fields.

**Potential disqualifiers for unattended use:** none absolute; but bypass-permission-style operation is the documented path to zero-prompt runs, which must be paired with an external sandbox (see §4).

### 3.2 OpenAI Codex CLI

| Capability | Status | Evidence |
|---|---|---|
| Headless invocation | ✔ `codex exec` (alias `codex e`): non-interactive, streams to stdout or JSONL, supports resume and fork (`codex exec fork`) | [Codex CLI reference](https://learn.chatgpt.com/docs/cli/reference) [D] |
| Interactive/TUI | ✔ `codex` TUI with prompt argument; `codex resume`, `codex fork` (fork preserves original transcript) | [Codex CLI reference](https://learn.chatgpt.com/docs/cli/reference) [D] |
| Session model | ✔ Session IDs/names; `codex queue` queues a message into an existing session by UUID or exact name; archive/unarchive/delete lifecycle | [Codex CLI reference](https://learn.chatgpt.com/docs/cli/reference) [D] |
| Model selection | ✔ `--model/-m` (e.g. documented example `gpt-6.2-sol`); `codex debug models` prints the raw model catalog Codex sees | [Codex CLI reference](https://learn.chatgpt.com/docs/cli/reference) [D] |
| Reasoning effort | ◐ Config-level reasoning settings exist (`-c key=value` config overrides, profiles); exact effort knob spelling not captured | [D] for mechanism, [V] for exact key |
| Structured output | ◐ JSONL streaming documented; `--output-schema` style structured output reported by secondary sources | [S] + [V] |
| Multi-agent primitives | ✔ `codex agents` (agent command center on shared local or remote server); `--remote` (ws/wss/Unix socket) with bearer-token env auth; `codex app-server` (stdio/WS/socket, experimental) | [Codex CLI reference](https://learn.chatgpt.com/docs/cli/reference) [D] |
| Sandboxing | ✔ `--sandbox read-only \| workspace-write \| danger-full-access`; OS-enforced; `codex sandbox` can run arbitrary commands inside Codex-provided macOS/Linux/Windows sandboxes; `codex execpolicy` evaluates allow/prompt/block rules | [CLI reference](https://learn.chatgpt.com/docs/cli/reference) [D], [Agent approvals & security](https://learn.chatgpt.com/docs/agent-approvals-security) [D] |
| Approvals | ✔ `--ask-for-approval on-request \| never`; `--approve-for-me` = automatic approval review with `on-request` + `workspace-write`; `--yolo`/`--dangerously-bypass-approvals-and-sandbox` documented as "only use inside an externally hardened environment"; `untrusted` approval policy **retired** (migration doc) | [D] |
| Network | ✔ Off by default in `workspace-write`; enabled via `[sandbox_workspace_write] network_access = true`; web search via `--search` | [Agent approvals & security](https://learn.chatgpt.com/docs/agent-approvals-security) [D] |
| Safety monitoring | ✔ Asynchronous safety monitoring can pause a task; **in Codex CLI and mobile, full findings-and-resume is not available: the task ends** | [Agent approvals & security](https://learn.chatgpt.com/docs/agent-approvals-security) [D] |
| Auth | ✔ ChatGPT OAuth, device auth, API key, or access token piped over stdin (`codex login`) | [D] |
| Extensibility | ✔ MCP (`codex mcp`), plugins + marketplaces, hooks with persisted hook trust (`--dangerously-bypass-hook-trust` exists for automation that vets hook sources), AGENTS.md, subagents, features/flags (`--enable/--disable`, `--strict-config` rejects unknown config keys) | [D] |

**What is unknown / must be verified:** JSONL event schema (field names, stability); whether `codex exec` inherits project trust prompts in untrusted projects; behavior of `--worktree` with `exec` (documented as supported: new interactive sessions, `codex fork`, `codex exec`, `codex exec fork`).

**Potential disqualifiers for unattended use:** none absolute; safety monitoring terminating CLI tasks mid-flight is an availability risk to design around; `--yolo` requires external hardening (which DeleGATE must supply).

### 3.3 Google Antigravity CLI (`agy`)

| Capability | Status | Evidence |
|---|---|---|
| Headless invocation | ✔ `agy -p` (`--print`/`--prompt`): single prompt, response to stdout, diagnostics to stderr, exit 0 on clean run | [Antigravity headless docs](https://antigravity.google/docs/cli/headless.md) [D] |
| Output formats | ✔ `text` (default), `json` (single envelope: `conversation_id`, `status`, `response`, `duration_seconds`, `num_turns`, `usage` incl. `thinking_tokens`), `stream-json` (NDJSON `init`/`step_update`/`result` with `tool_info`, `subagent_info`) | [D] |
| Schema-enforced structured output | ✔ `--json-schema` (schema string, file, or primitive type); parsed object in `structured_output`; works in both `json` and `stream-json` terminal events | [D] — this is the only surveyed CLI documenting enforced schema output at CLI level |
| Session model | ✔ Headless runs stateless by default; `--continue` (most recent) or `--conversation <id>`; `--input-format stream-json` keeps one process alive for multi-turn programmatic driving (write prompt → wait for `result` → next) | [D] |
| Permission modes | ✔ `permission_mode` reported in `init`: `request-review` default; `always-proceed` under `--dangerously-skip-permissions`; TUI mode cycle `default > accept-edits > auto > plan` (Shift+Tab); `/permissions` manager | [D] |
| Model selection | ✔ `--model` (recorded in `init` only when overridden); `/model` (persists; `/model <model> <prompt>` per-prompt) | [D] |
| Effort control | ✔ `/effort [level]` sets/inspects reasoning effort `low` through `max` (model-dependent) | [Antigravity CLI reference](https://antigravity.google/docs/cli/reference/) [D]; headless effort flag [V] |
| Multi-agent primitives | ✔ Agent Manager (`/agents`) with background subagents; `/swarm` (named workers + verifier on a shared message board), `/teamwork` (paid plans), `/boost`, `/fork` | [D] |
| Auth | ✔ Cached credentials from a prior interactive login; headless run without auth in CI exits with `authentication required` error (documented, non-hanging) | [D] |
| Quota/cost | ✔ `/usage` (`/quota`) and `/credits` commands | [D] |
| Extensibility | ✔ Rules, skills, plugins, hooks, MCP; `/learn` captures corrections as rules/skills | [D] |

**What is unknown / must be verified:** whether `request-review` mode in headless blocks (waits) or fails when an approval is needed (the headless docs do not spell out the failure mode); exact headless flags for effort/permission override; status value enumeration (`SUCCESS` plus others, referenced but not fully captured).

**Potential disqualifiers for unattended use:** the unverified approval-blocked behavior in headless mode is the main one; Google-account quota structure (per-user daily caps) for the underlying Gemini family must also be checked for the Antigravity path.

### 3.4 Gemini CLI (open-source, Google)

| Capability | Status | Evidence |
|---|---|---|
| Headless invocation | ✔ `gemini -p "<prompt>"`; stdin piping; exit-code based error handling | [Headless mode](https://google-gemini.github.io/gemini-cli/docs/cli/headless.html) [D] |
| Output formats | ✔ `text`, `json` (documented schema: `response`, `stats.models.<model>` per-model API + token stats, `stats.tools` incl. accept/reject/modify/auto_accept decision counts, `stats.files` line counts, `error` object) | [D] |
| Model selection | ✔ `--model/-m` (e.g. `gemini-2.5-flash`) | [D] |
| Approvals | ✔ `--yolo/-y` (auto-approve all); `--approval-mode auto_edit`; permission rules in configuration (secondary sources document policy rules) | [D] for flags |
| Sandboxing | ✔ Optional and multi-backend: `-s`/`--sandbox`, `GEMINI_SANDBOX=true\|docker\|podman\|sandbox-exec\|runsc\|lxc`; macOS Seatbelt profiles (`permissive-open` default writes-confined/network-allowed through `strict-proxied`); Docker/Podman container with workspace mounted at identical absolute path, custom images and Dockerfile builds; Windows native sandbox uses `icacls` Low Mandatory Level with **persistent** filesystem changes as a documented side effect | [Gemini CLI sandbox docs](https://raw.githubusercontent.com/google-gemini/gemini-cli/main/docs/cli/sandbox.md) [D] |
| Auth & quotas | ✔ Multiple auth paths (Google account, Gemini API key, Vertex AI) with documented per-user daily request caps: 1,000 (Code Assist individual) / 1,500 (AI Pro) / 2,000 (AI Ultra) / 250 (free API key, Flash only); `/stats model` shows session usage and quota | [Quota and pricing](https://raw.githubusercontent.com/google-gemini/gemini-cli/main/docs/resources/quota-and-pricing.md) [D] |
| Session continuity | ◐ Session resume exists in the CLI (secondary sources); headless resume flag not captured in this pass | [V] |
| Extensibility | ✔ MCP, extensions, custom tools (project documentation); Qwen Code is a maintained fork with parallel headless docs | [Qwen Code headless docs](https://github.com/QwenLM/qwen-code/blob/main/docs/users/features/headless.md) [S] |

**Potential disqualifiers for unattended use:** the default (non-yolo) approval flow needs a driver in unattended mode; sandbox is opt-in, so a mis-configured run silently executes unsandboxed.

### 3.5 GitHub Copilot CLI

| Capability | Status | Evidence |
|---|---|---|
| Headless invocation | ✔ `copilot -p PROMPT`: non-interactive, exits after completion; **non-zero exit when run is interrupted or the model returns a completely empty final response**; exit summary includes a `copilot --resume=SESSION-ID` hint | [Copilot CLI programmatic reference](https://docs.github.com/copilot/reference/copilot-cli-reference/cli-programmatic-reference) [D] |
| Permission surface (unusually rich) | ✔ `--allow-tool/--deny-tool`, `--allow-url/--deny-url` (URL/domain grants are first-class), `--allow-all-paths`, `--add-dir` (allowed-paths list), `--available-tools` (hard restriction to a tool list), `--allow-all`/`--yolo`, `--assisted-approval` (a safety review approves eligible permission requests in non-interactive runs) | [D] |
| Output | ✔ `-s` (stats suppressed, response only), `--output-format text\|json` (JSONL in json mode) | [D] |
| Model selection | ✔ `--model=MODEL` (documented examples include `gpt-6-astra`, `claude-haiku-4.5`), "useful for pinning a model in reproducible workflows" | [D] |
| Agents/fleet | ✔ `--agent=AGENT` custom agents; `--fleet` runs parallel subagents; `--no-ask-user` prevents pausing for user input; `copilot workflow run` with JSON args, result files, and documented exit codes (0/1/2/130) | [D] |
| Secrets hygiene | ✔ `--secret-env-vars` redacts values from output; `GITHUB_TOKEN` and `COPILOT_GITHUB_TOKEN` redacted by default; `--share`/`--share-gist` export transcripts with an explicit sensitive-information warning | [D] |
| Trust | ✔ `--trust-folder` for a single non-interactive session (hooks/MCP/plugin settings of the folder, not saved, not extending to siblings, grants no tool permissions; cannot combine with resume/continue/session-id) | [D] |
| Sandbox | ✖ No OS-level sandbox documented; path/tool/URL restrictions are application-enforced | [I] from absence in docs |
| Auth | ✔ GitHub auth; subscription entitlement model | [D] broadly; per-plan agent limits [V] |

**What is unknown / must be verified:** exact semantics of `--assisted-approval` (what is "eligible"); JSONL event schema; ACP/server mode capabilities; how `--deny-tool` interacts with shell command composition.

**Potential disqualifiers for unattended use:** application-level enforcement only; an agent that can run arbitrary shell commands can trivially exceed path restrictions *from within the shell* unless the tool layer intercepts command content. This must be tested, not assumed.

### 3.6 OpenCode (SST; v2 architecture)

| Capability | Status | Evidence |
|---|---|---|
| Headless invocation | ✔ `opencode run "<prompt>"` designed for scripts/CI; documented GitHub Actions example | [OpenCode CLI commands](https://opencode.ai/docs/cli/commands.md) [D] |
| Output | ✔ `--format json` (NDJSON) | [D] |
| Session model | ✔ `--continue`, `--session <id>`, `--archived` (session exists but out of lists/inbox), `opencode session list/export/import` (export supports `--sanitize` for redaction) | [D] |
| Model selection | ✔ `--model provider/model` (e.g. `anthropic/claude-sonnet-5-5`); `opencode models` lists all models; multi-provider by design (BYO API keys, `opencode auth login <provider>`) | [D] |
| Agents | ✔ `--agent <id>` (build/plan/custom agents defined in config), subagents with `subagent` permission action | [D] |
| Permissions | ✔ Ordered `allow`/`deny`/`ask` rules per action (`read`, `edit`, `glob`, `grep`, `shell`, `subagent`, `skill`; plugins may add actions) with wildcard resources; last match wins; default is `ask`; any `deny` denies a multi-resource operation | [OpenCode permissions](https://open-code.ai/en/docs/permissions) [D] |
| Unattended approvals | ✔ `opencode run --auto` "auto-approve permissions that are not explicitly denied" — i.e., deny rules still bind under auto | [D] |
| Architecture | ✔ Shared background server owns sessions/config/permissions/tool execution; `--standalone` for private server (CI pattern), `--server <url>` to target one; `opencode serve`, pairing, service management | [OpenCode CLI intro](https://open-code.ai/en/docs/cli) [D] |
| Sandboxing | ✖ No OS sandbox documented; Windows supported via WSL guide | [I] from absence |
| Cost visibility | ✔ `opencode stats --cost --models --json` | [D] |

**Potential disqualifiers for unattended use:** `--auto` plus shell access means the shell rule set is the only boundary; no OS sandbox; shell rules operate on scanner-produced command strings (compound commands may produce several checks — pattern-evasion must be tested).

### 3.7 Amp (Sourcegraph)

| Capability | Status | Evidence |
|---|---|---|
| Headless | ✔ `amp -x "<prompt>"` (execute mode; auto-engages on stdout redirect); piped input supported; exit 0 on finished turn, exit 1 on failure **including "a tool call needs approval"** — approvals become a detectable failure signal, which is genuinely useful for orchestration | [Amp Execute Mode](https://ampcode.com/docs/cli/execute-mode) [D] |
| Output | ✔ `--stream-json` with terminal `result` message carrying `is_error` | [D] |
| Remote execution | ✔ `-ox` spawns an *orb* (Amp-hosted cloud run) and exits; `--executor runner:<id>` + `--runner-dir` targets self-hosted runners; `--attach` uploads files | [D] |
| Auth | ✔ `AMP_API_KEY` (`sgamp_` access token) required for non-interactive; the short-lived `amp login` session token is explicitly rejected in automation | [D] |
| Plugins | ✔ `--plugin-ready-timeout` so `agent.start`/`agent.end` lifecycle events are not skipped in execute mode; `--mcp-config` inline MCP | [D] |
| Model/effort | ◐ `--fast` (Fast mode) documented; model selection surface not captured | [V] |

**Potential disqualifiers:** cloud-execution mode (orbs) means the "agent runs on your machine" assumption breaks; local-only use requires API-key billing rather than a flat subscription.

### 3.8 Aider (legacy but stable)

| Capability | Status | Evidence |
|---|---|---|
| Headless | ✔ `aider --message/-m` (one instruction, apply edits, exit), `--message-file`, `--yes`, `--auto-commits`, `--dry-run`, `--commit`; env-var equivalents documented | [Aider scripting docs](https://aider.chat/docs/scripting.html) [D] |
| Output | ✖ No structured output documented; stdout is chat-formatted | [I] |
| Python API | ◐ Exists but explicitly "not officially supported or documented, and could change" | [D] |
| Model selection | ✔ `--model` (LiteLLM-based, huge provider range) | [S] |

**Verdict [I]:** usable as a cheap, git-native worker for small deterministic edits; poor fit for result-parsing orchestrators; no permission model beyond `--yes`/`--dry-run`.

### 3.9 Qwen Code and the broader long tail

- **Qwen Code** (QwenLM fork of the Gemini CLI lineage): parallel headless documentation exists in the official repo (`docs/users/features/headless.md`), so its contract mirrors Gemini CLI's `-p`/`--output-format json` model. **[S]** (repo docs, not opened in full this pass)
- **Landscape evidence:** Herdr's supported-agent table and AWS Labs' CLI Agent Orchestrator provider guides together enumerate the practical CLI-agent ecosystem: Claude Code, Codex, GitHub Copilot CLI, Cursor Agent CLI, OpenCode, Pi/Oh My Pi, OMP, Droid (Factory), Devin CLI, Kimi Code CLI, Kilo Code CLI, Hermes Agent, Qoder CLI, Qwen Code, Letta Code, MastraCode, Grok CLI, Antigravity CLI, Amp, Kiro CLI, Gemini CLI, Cline, plus self-reporting agents Command Code, Crush, Muse Code, Prime Agent. ([Herdr agents](https://herdr.dev/docs/agents/) [D], [CAO README](https://raw.githubusercontent.com/awslabs/cli-agent-orchestrator/main/README.md) [D])
- **Cursor CLI:** Herdr and CAO both list it, and secondary guides describe a headless mode with permissions and CI support ([AgentAtlas guide](https://agentatlas.dev/guides/cursor-cli/) [S]) — but the primary-docs fetch in this environment was corrupted (returned another vendor's CLI), so all Cursor claims are **[V]**.

---

## 4. Permission and Security Capability Matrix

The brief's core security question: *what is actually enforced, by what mechanism, and what merely looks like a boundary?*

| Agent | OS-level sandbox | Default network posture | Filesystem boundary | Approval mechanism | Unattended operation without disabling protections | External sandbox required? |
|---|---|---|---|---|---|---|
| **Claude Code** | ✔ Bash/PowerShell/Monitor commands only, via `@anthropic-ai/sandbox-runtime`; Seatbelt (macOS), bubblewrap+socat (Linux/WSL2); **native Windows unsandboxed**; `sandbox.failIfUnavailable` gate | No direct network route; connections go through a local proxy checking allowed domains (start empty) | Writes: cwd + per-user temp + added dirs; **reads: most of the machine by default, including `~/.ssh`, `~/.aws/credentials`** unless `denyRead`/`credentials` set; env vars (incl. secrets) inherited unless scrubbed | Tiered rules (deny → ask → allow; first match); permission modes incl. `default` (Manual) and `acceptEdits`, plus an auto-mode classifier; bare-tool `deny` removes the tool from model context | `--allowedTools` pre-approval + sandbox auto-allow mode; but file tools/MCP/hooks run **outside** the shell sandbox | Strongly recommended to wrap the whole process (container/VM) because the sandbox covers shell only |
| **Codex CLI** | ✔ OS-enforced sandbox around model-generated commands; `codex sandbox` subcommand exposes the sandbox to arbitrary commands | **Off by default** in `workspace-write`; `[sandbox_workspace_write] network_access = true` to enable; destination rules apply to subprocesses | `read-only` / `workspace-write` / `danger-full-access`; `--add-dir` adds write dirs | `--ask-for-approval on-request\|never`; `--approve-for-me` automatic approval review (workspace-write); `execpolicy` allow/prompt/block rules; destructive MCP tool calls require approval unless annotated read | `--sandbox workspace-write --ask-for-approval never` keeps the OS sandbox while removing prompts; documented as the sane automation default; `--yolo` explicitly documented as "only use inside an externally hardened environment" | Recommended for `danger-full-access` only; the built-in sandbox is real but single-machine scoped |
| **Antigravity CLI** | Not documented as an OS sandbox | Not documented | Workspace + `/add-dir` concept | `request-review` permission mode (default, reported in `init`), `always-proceed` under `--dangerously-skip-permissions`; TUI modes `default/accept-edits/auto/plan`; `/permissions` manager | Headless runs record `permission_mode`; behavior of request-review in a non-TTY is **[V]** | Yes, unless the request-review path proves to fail-closed in headless |
| **Gemini CLI** | ◐ Opt-in, multi-backend (Seatbelt profiles, Docker/Podman, runsc, LXC, Windows native) | Seatbelt `permissive-*` profiles allow network; `*-proxied` route via proxy | Default Seatbelt `permissive-open`: writes confined to project dir, broad reads, network allowed | `--approval-mode`, `--yolo`; policy rules via config | `--yolo` disables prompting (protections off); stricter Seatbelt profiles exist (`restrictive-*`, `strict-*`) but must be selected explicitly | Container backend is the practical isolation for unattended runs |
| **GitHub Copilot CLI** | ✖ none documented | `--allow-url/--deny-url` per run | `--add-dir` allowed-paths; `--allow-all-paths` disables path checks | Tool/path/URL allow-deny lists; `--assisted-approval` safety review for non-interactive runs; `--no-ask-user` prevents input pauses | `--allow-tool`/`--deny-tool`/`--available-tools` + `--assisted-approval` + `--secret-env-vars` redaction; all application-level | Yes; there is no OS boundary at all |
| **OpenCode** | ✖ none documented | Not governed by docs read | Permission rules per action incl. `read`/`edit` on paths | Ordered allow/deny/ask rules; default `ask`; `--auto` approves everything not explicitly denied | Deny rules bind under `--auto`; still app-level | Yes |
| **Amp** | ✖ none documented (local execution) | Not documented | Not documented | Approval blocks the run and is reported as exit 1 / `is_error` result | Approvals fail the run rather than hang — good orchestration property | Yes |
| **Aider** | ✖ | N/A (chat model does tool-less edits) | Repo/git-scoped by design | `--yes` / `--dry-run` | `--yes --dry-run` possible; no general enforcement | Yes if it can run commands |

Key security-first conclusions:

1. **Only Codex (and container-wrapped runs of anyone) document an OS-enforced boundary plus default-off network.** Claude Code's sandbox is real but explicitly *shell-only*: its Read/Edit/Write/WebFetch/MCP/hooks run outside it, and `denyRead` does not stop the Read tool. Both vendors document these gaps themselves. **[D]**
2. **Claude Code's default read posture is broad**: most of the machine including well-known credential files is readable by sandboxed commands unless `filesystem.denyRead`/`credentials` is configured, and environment variables (including secrets) are inherited unless `CLAUDE_CODE_SUBPROCESS_ENV_SCRUB` is used. For DeleGATE workers on a shared dev box this is the most acute default-credential-exposure finding of this pass. **[D]**
3. **Copilot CLI's URL-level grants are unique** and useful for network-scoped workers, but nothing in its model stops shell-level network use beyond what its tool layer intercepts. **[D]** + **[I]**
4. **Approvals that hang are worse than approvals that fail.** Amp documents approval-needing tool calls as exit-1 failures; Antigravity documents headless-without-auth as a non-hanging error; Codex has `never` approval with sandbox retained. Each gives the orchestrator a *detectable* stop. Adapters should require this fail-closed property as a smoke test. **[D]** + **[I]**
5. **`--yolo`-class flags exist everywhere and every vendor that documents them also documents that they remove protections.** DeleGATE must never rely on prompt instructions ("do not touch X") as a control; the Claude Code docs state explicitly that permission rules are enforced by Claude Code, not by the model, and prompt text does not change them. **[D]**
6. **Sandbox side effects exist:** Gemini CLI's Windows native sandbox makes persistent `icacls` integrity-level changes to the filesystem — a documented, durable mutation from a "sandbox." Ephemeral container-per-worker execution avoids this class of problem. **[D]**

---

## 5. Runtime and Orchestration Comparison

### 5.1 Candidates examined

| Runtime | Model | Agent-awareness | Multi-agent / same-agent instances | Headless support | Failure/completion detection | Cross-platform | License / maturity signal |
|---|---|---|---|---|---|---|---|
| **Direct subprocess (baseline)** | Orchestrator spawns `claude -p` / `codex exec` / `agy -p` etc. | Native exit codes, JSON/NDJSON output | Trivial (N processes) | Native | Exit code + terminal JSON event; timeouts via process kill | Anywhere the CLIs run | Highest control, lowest magic; you re-implement queueing, worktrees, retries |
| **Herdr (herdr-core + TUI/app)** | Persistent server (`herdr-core`) hosts panes; agents keep running when app closes; remote machines over SSH/Tailscale | Deep: per-agent `idle/working/blocked` via screen detection manifests + integrations + OSC 7501 self-report; `herdr agent explain` for diagnosis | ✔ Spaces/tabs/panes; multiple instances of same agent; `hc run --bg codex "..."` lets *any agent* spawn helpers that report back into the parent's input | Agents run as real TUIs; automation via `herdr agent wait <pane> --until done`, `agent prompt --wait`, `pane read`, events subscribe | State machine + wait verbs; explicitly documented failure modes (see below) | Linux, macOS; app + TUI; runs inside tmux as outer environment | Apache-2.0, open source (`herdrdev/herdr-core`, `herdr`, `herdr-app`); app vs TUI do not share agents |
| **tmux + custom scripts** | Panes + `send-keys`/`capture-pane` | None (generic terminal) | ✔ | ✔ | DIY: scrape panes, watch processes | Very broad | The substrate CAO and claude-squad build on; maximum portability, minimum semantics |
| **AWS Labs CLI Agent Orchestrator (CAO)** | `cao-server` + tmux sessions; supervisor agent delegates to worker CLIs | ✔ Provider guides for 13+ CLIs (Claude Code, Codex, Antigravity, Copilot, OpenCode, Cursor, Qwen, Kiro, Kimi, Hermes, MiniMax, OMP, Grok); Web UI + MCP control plane; flows/workflows; memory/self-learning | ✔ parallel/sequence delegation; isolated worktrees (AI-DLC example) | Agents remain full CLI processes with native auth | Server + MCP queries | Python 3.11+, tmux 3.3+; Linux-first | AWS Labs open source; actively developed |
| **claude-squad** | TUI over tmux; one git worktree per instance | Agent launch programs + experimental `--autoyes` (auto-accept for Claude Code & Aider) | ✔ (profiles per program) | Interactive-first | TUI-driven; manual review/diff workflow | tmux-based | AGPL-3.0; ~8.9k stars; maintenance activity visible |
| **Vibe Kanban** | Local web app (`npx vibe-kanban`) coordinating coding agents as task cards / merges | ✔ agent-centric task board | ✔ | Web-driven | Board state | Node | Popular community orchestration layer |
| **Container-based (Docker Sandboxes, dagger/container-use, devcontainers)** | One container per agent/task; container-use is an MCP integration that gives agents isolated environments | Container-level, agent-agnostic | ✔ one env per agent | ✔ (containers are headless by nature) | Container exit; container-use tracks environment state per task | Wherever Docker runs | Docker's own AI-sandboxes docs and dagger/container-use are maintained products |

### 5.2 Herdr: detail worth preserving (most-specified candidate)

From [Herdr agents docs](https://herdr.dev/docs/agents/), [Socket API](https://herdr.dev/docs/socket-api/), and the product pages:

- **Detection is heuristic by default.** Herdr reads the live bottom of the pane and matches it against per-agent TOML detection manifests (bundled, remotely updated, locally overridable). If no rule matches a known agent, it falls back to `idle` and labels the fallback (`default_known_agent_idle_fallback`) in `herdr agent explain` output.
- **Documented trap:** "automation that trusts a mistaken idle state can type into an approval dialog. Inspect unexpected prompts before sending more input; idle status is not authorization to approve an action." Herdr also documents that Antigravity and Grok count as idle once they return to their prompt even if background jobs are still running, and that `agent wait` observes agent state, not completion of background jobs.
- **Wrapper/VM awareness:** `HERDR_AGENT=<agent>` on wrapper commands (e.g. `HERDR_AGENT=claude fence -- claude`) tells Herdr which manifest applies; opt-in `HERDR_PROCESS_DETECTION=child-groups` for restricted runtimes, best-effort only.
- **Control surface:** workspace/tab/pane lifecycle; `worktree.create/open/remove`; `agent.start`, `agent.prompt`, `agent.wait`, `agent.read`, `agent.explain`, `events.subscribe`; `herdr api schema` emits the JSON Schema of the whole protocol; integrations restore session identity after a server restart when the agent reports a resume command.
- **OSC 7501** is an open status protocol any script can emit (`printf '\e]7501;state=blocked:app=my-agent\e\\'`), and several agents self-report.

Assessment **[I]:** Herdr solves real runtime problems (persistence, multiple machines, state roll-up, agent-spawned helpers) but its *reliability contract* is fundamentally "we usually know what state the agent is in." For DeleGATE, Herdr should be an optional runtime adapter, with agents that support protocol-level state (or headless mode with exit codes) preferred where the task is unattended.

### 5.3 Can runtime and agent responsibilities be separated cleanly?

Mostly yes, with one seam: **completion semantics.** Headless CLIs give a clean contract (process exit + final JSON). Interactive agents in a pane give only screen state, which the runtime must infer. The clean architecture is:

- *Agent adapter* owns: invocation command, flags, auth, permissions, output parsing, session resume, model/effort selection.
- *Runtime adapter* owns: process/pane lifecycle, cwd/worktree, concurrency, timeouts, kill/cleanup, log capture.
- The seam is "worker state": either the agent publishes it (exit code, stream-json terminal event, OSC 7501, Herdr integration) or the runtime guesses it. DeleGATE should make "state publication method" an explicit capability-profile field. **[I]**

---

## 6. Practical Integration Feasibility

Concrete, documented invocation patterns an external orchestrator can implement today:

### 6.1 Claude Code

```bash
claude --bare -p "<task>" --allowedTools "Read,Edit,Bash" \
  --output-format stream-json --max-budget-usd <n> --add-dir <path>
# resume: claude -r <session-id> -p "<follow-up>" --output-format stream-json
# sandbox enforced for the run:
claude --settings '{"sandbox":{"enabled":true,"allowUnsandboxedCommands":false}}' -p "<task>"
```
[Bare mode requires `ANTHROPIC_API_KEY`; hooks/skills auto-discovery skipped; background-wait ceilings apply.] [D]

### 6.2 Codex CLI

```bash
codex exec "<task>" --sandbox workspace-write --ask-for-approval never \
  -C /repo --output-last-message <file>   # output-last-message: [V], schema via JSONL otherwise
codex exec resume <session-id> "<follow-up>"     # resume supported for exec [D]
codex fork <session-id>                          # fork preserving transcript [D]
codex queue <session-id> "<steer message>"       # steer a running session [D]
```
Profiles layer config (`~/.codex/<profile>.config.toml`); `--strict-config` makes unknown config keys hard errors — useful for fingerprinting. **[D]**

### 6.3 Antigravity CLI

```bash
agy -p "<task>" --output-format stream-json --json-schema '<schema>' --model <model>
# resume: agy -p "<follow-up>" --conversation <conversation_id>
# long-running programmatic session: --input-format stream-json, one process, many turns
```
`init` event reports `permission_mode` and (if set) `model`/`agent` — a built-in configuration fingerprint. **[D]**

### 6.4 Gemini CLI / Qwen Code

```bash
GEMINI_SANDBOX=docker gemini -p "<task>" --output-format json --model <model>
```
JSON output includes per-model token stats — usable for model-identity evidence. **[D]**

### 6.5 GitHub Copilot CLI

```bash
copilot -p "<task>" --available-tools "<tool,...>" --add-dir /repo \
  --allow-url "https://api.example.com" --output-format json --no-ask-user \
  --secret-env-vars MY_TOKEN
# resume: copilot --resume=SESSION-ID (hint is printed in the exit summary)
```
**[D]**

### 6.6 OpenCode

```bash
opencode run --standalone --model <provider/model> --agent <agent> \
  --format json --auto "<task>"
opencode run --session ses_xxx "<follow-up>"
```
**[D]**

### 6.7 Amp

```bash
AMP_API_KEY=sgamp_... amp -x "<task>" --stream-json
# exit 1 includes "tool call needs approval" → treat approval-block as a worker failure
```
**[D]**

### 6.8 Authentication constraints summary

| Agent | Non-interactive auth | Notes |
|---|---|---|
| Claude Code | `ANTHROPIC_API_KEY` (bare mode) / OAuth in normal mode; Bedrock/Foundry/Agent Platform provider creds | bare mode never reads keychain |
| Codex | ChatGPT OAuth, device auth, API key, stdin token | org/workspace policies may constrain |
| Antigravity | Cached interactive credentials only; no documented CI token flow | exits with `authentication required` if absent |
| Gemini CLI | Google account OAuth, `GEMINI_API_KEY`, Vertex | daily caps differ per path |
| Copilot CLI | GitHub auth; `GITHUB_TOKEN` handling documented | managed policy applies |
| OpenCode | per-provider keys (`opencode auth login`) or env (e.g. `ANTHROPIC_API_KEY` in CI) | `--standalone` required so the private server sees the key |
| Amp | `AMP_API_KEY` only; session token rejected | service-account keys supported |

**[D]** for all rows.

### 6.9 Output-parsing reliability

- Best specified: Antigravity (`init`/`step_update`/`result` event table documented with examples; usage per step) and Gemini CLI (documented JSON schema incl. error object). **[D]**
- Documented but schema not enumerated this pass: Claude Code stream-json, Codex JSONL, Copilot JSONL, OpenCode NDJSON, Amp stream-json. Adapters must pin against *observed* schemas, not assumptions, and version-pin CLI builds. **[D]** + **[I]**
- Aider: none. Amp: documented enough to parse (`result` + `is_error`). **[D]**

### 6.10 Known automation limitations (documented)

- Claude Code: `-p` rejects `--bg`; bare mode skips hooks even when supplied; background work can extend run lifetime up to ceilings; pre-v2.1.295 text output printed only the last turn. **[D]**
- Codex: `untrusted` approval policy retired and can prevent startup if left in configs — a migration landmine for fleet images. **[D]**
- Copilot CLI: `--trust-folder` incompatible with resume/continue/session-id; workflows reject prompt/session options. **[D]**
- Antigravity: headless uses cached credentials only; no documented service-account flow. **[D]**
- Herdr: detached TUI agents have no protocol guarantee of state correctness; remote manifest auto-updates change detection behavior under you unless disabled (`[update] manifest_check = false`). **[D]**

---

## 7. Capability Registry and Evidence Model Recommendations

### 7.1 Four evidence tiers (from the brief's distinction)

| Tier | Meaning | How obtained | Trust profile |
|---|---|---|---|
| **T0 Declared** | Vendor docs claim it | Documentation crawl (this pass) | Necessary, not sufficient; drifts silently |
| **T1 Verified-operational** | A smoke test passed on this machine/version | Launch matrix: headless run, JSON parse, schema-conform result, exit codes, resume, kill, timeout | Required before a profile is usable for delegation |
| **T2 Verified-behavioral** | Repeated diagnostics (e.g. N review tasks, permission-probe suite) show consistent behavior | Scheduled probes; sandbox escape probes; approval-block probes | Required for security-sensitive roles (reviewer, adjudicator, unattended writer) |
| **T3 Observed-production** | Real task history with outcomes | DeleGATE's own run logs, keyed to profile | Most valuable; only source for task-quality capability |

### 7.2 Recommended registry record (per agent-instance *class*, not per vendor)

```
identity:      agent name, binary path, CLI version, install channel
model:         requested selector + resolved model id (from run output where available)
effort:        effort/thinking setting + how it was applied
execution:     headless | interactive-pane | ACP/app-server | remote-orb/runner
permissions:   mode name + exact settings fingerprint (hash of permission/sandbox config)
runtime:       subprocess | herdr | tmux-session | container image digest | VM wrapper
os:            host OS + kernel-relevant sandbox facts (bubblewrap version, WSL2 distro)
extensions:    MCP servers, skills, plugins actually loaded (from run init output when available)
task_profile:  task categories with per-tier evidence: sample size, last-verified timestamp,
               outcome stats
fingerprint:   hash over (version, resolved model, flags, permission settings, runtime, os)
evidence:      tier, sample_size, last_verified_at, expires_at
```

### 7.3 Registry vs procedural skill split **[I]**

- **Registry (data):** anything a scheduler must query synchronously and cheaply: identity, resolved model, permission posture, runtime binding, evidence tier, staleness.
- **Procedural skills (knowledge):** *how* to launch/parse/resume each agent; how to run the smoke-test suite; how to interpret `herdr agent explain`; how to migrate when a vendor renames a flag. These change by rewrite, not by row update, and belong in versioned skill documents the adapters load.
- Rationale: capability *facts* expire and need TTLs; capability *procedures* are stable until a vendor changes the surface, and when that happens the fix is editing one skill, not reconciling a database.

### 7.4 Staleness and drift detection **[I] + [D]**

- Fingerprint on every dispatch; mismatch with the registry forces a downgrade to T1 re-verification.
- Prefer self-reporting fingerprints: Antigravity's `init` event, Gemini CLI's per-model stats, Codex `codex debug models`, `--strict-config` behavior as a version probe.
- TTL suggestions: T0 evidence 30 days; T1 7 days or on-fingerprint-change; T2 30 days; T3 decays with sample recency, never expires if sample size large.
- Vendor retirement events (Codex `untrusted`, Claude Code bare-mode changes) show drift is real and frequent; registry must treat docs as *cache*, never as truth.

---

## 8. Analysis Through All Five Lenses

### Lens 1 — Architecture-first **[I]**

- The convergence documented in §3 (prompt-in/JSON-out/exit-code) is the justification for a thin, stable `AgentAdapter` interface: `launch(task, profile) → handle`, `events()`, `result()`, `resume(id)`, `interrupt()`, `cost()`. Nothing requires vendor coupling beyond this interface.
- `RuntimeAdapter` should be equally thin: `place(agent, cwd/worktree, resources) → handle`, `wait(state, timeout)`, `kill()`, `logs()`. Herdr, tmux, subprocess, and containers all satisfy it; Herdr additionally exposes worktree management, which the runtime can *offer* but the adapter contract should not *require*.
- Onboarding a new agent = writing one adapter + one detection/integration story. The Herdr and CAO ecosystems prove the long tail is real (25+ CLIs); DeleGATE's extensibility requirement is therefore about *adapter ergonomics*, not about predicting which agent wins.
- Avoid making any vendor's session model the canonical one (e.g., don't hard-code "thread" vs "conversation" vs "session"); store opaque session refs + resume command per profile.
- Keep capability *facts* (registry) and capability *procedures* (skills) separate, per §7.3.

### Lens 2 — Implementation-first **[D]**

- Every shortlisted agent has a documented, copy-pasteable headless invocation (§6). The cheapest viable MVP: subprocess adapters for Claude Code, Codex, Antigravity, Gemini CLI, OpenCode, Copilot CLI with per-agent JSON parsing and a shared result envelope.
- Practical complexity ranking (lowest → highest): Aider (flat) → Gemini/OpenCode (flat, JSON) → Antigravity (rich events, schema enforcement) → Copilot CLI (rich permission flags) → Claude Code (modes/sandbox/bare semantics + version drift) → Codex (config surface + profiles + remote/app-server options) → Amp (cloud/runner split) → Cursor (unverified).
- Session continuation differs enough to require per-agent tests: Claude `-r/-c`, Codex `exec resume`/`fork`/`queue`, Antigravity `--conversation`/`--continue`/stdin streaming, OpenCode `--session`/`--continue`, Copilot `--resume=ID` (from exit hint), Gemini resume **[V]**.

### Lens 3 — Security-first **[D]**

- Enforced boundaries exist only where an OS mechanism or a container is documented: Codex sandbox, Claude Code bash sandbox (shell-only), Gemini optional backends, containers. Everything else (Copilot CLI lists, OpenCode rules, Antigravity modes) is *application policy* — enforced by the agent binary itself, which is also the compromised component in a prompt-injection scenario.
- Non-controls that must never be listed as controls: working directory, git worktree, prompt instructions, approval *configuration* without enforcement. The Claude Code docs' own statements (tools outside the sandbox; rules enforced by Claude Code, not the model) and the Codex docs' `--yolo` warning are the clearest primary evidence.
- Concurrent agents multiply blast radius: shared credentials on the host (Claude Code's documented default read of `~/.ssh`, `~/.aws/credentials`), shared env (documented inheritance incl. secrets), shared quota, and the possibility that one worker's sandbox-escape retry succeeds while others' fail.
- Prompt injection in unattended runs is the canonical attack: a worker reading attacker-influenced content can be steered to exfiltrate or destroy. Only the OS/container layer caps this; approvals cannot, because there is no human.
- Pre-authorization patterns that preserve protections: Codex `workspace-write + never` (sandbox retained); Claude Code `--allowedTools` + sandbox auto-allow with `allowUnsandboxedCommands: false` + `failIfUnavailable: true`; Copilot CLI `--available-tools` + `--assisted-approval` + URL denies; OpenCode `--auto` with explicit denies. Each keeps *some* enforced boundary; none is a complete isolation story.
- Secrets hygiene: Copilot CLI's documented redaction flags are unique; for everyone else, scrubbing env (`CLAUDE_CODE_SUBPROCESS_ENV_SCRUB`) and container-scoped credentials are the mitigations.

### Lens 4 — Evaluation-first **[I] + [D]**

- Every capability claim in DeleGATE should carry its evidence tier (§7.1). A claim used for *routing* (which agent gets the task) needs T2/T3; a claim used for *safety* (sandbox on, network off) needs T2 probes, not docs.
- Minimal smoke-test suite per profile (all are implementable from documented surfaces): (1) headless run returns exit 0 and parseable JSON; (2) `--json-schema`/schema-enforced output conforms; (3) resume produces continuity (two-turn memory test); (4) kill mid-run leaves no orphan children; (5) approval-block fails closed (no hang) in unattended mode; (6) sandbox probes (Claude Code's own documented `touch ~/sandbox-probe` and `curl --noproxy '*'` checks); (7) network probe vs allowed domains; (8) read-probe against a canary credential file; (9) resolved-model echo.
- Fingerprint every run (§7.4); alerts on alias resolution changes (e.g., Claude Code alias tables that differ per provider are documented — an alias silently changing what it resolves to is a *predictable* drift event, not a hypothetical one).

### Lens 5 — Critical / Systems-first **[I] + [D]**

- **Quota walls are the most probable systemic failure.** Gemini's documented per-user daily caps (250–2,000) mean a 10-worker fleet on one Google account can exhaust a day's quota in an hour of agentic work. Anthropic/OpenAI subscription limits similarly throttle fan-out. DeleGATE needs per-account pools, backoff, and graceful degradation to fewer/larger tasks.
- **Safety systems can kill tasks:** Codex's monitoring ends (not pauses) CLI tasks under some configurations; resumption is impossible from that surface. Unattended plans need task-level retry with new sessions, not resume.
- **Screen-state runtime is a correlated failure domain:** Herdr's own docs describe manifest drift, fallback-to-idle, and idle-on-background-work behaviors; orchestrating unattended *writes* through screen inference stacks guess on guess. Use Herdr for supervision/visibility; use headless exit codes for correctness.
- **The agent-as-orchestrator hazard:** Antigravity `/swarm`, `/teamwork`, `boost`; Codex `agents`/`queue`; Herdr's agent-spawned helpers — an external orchestrator can lose track of cost and permissions when a worker spawns sub-workers. Profiles should have a `spawning_allowed` field, and unattended profiles should default it off (config-level suppression needs verification per agent — **[V]**).
- **Container-per-worker costs** (image maintenance, cwd path-identity requirements — Gemini mounts at identical absolute paths — IPC overhead, resource caps) are real but bounded; the alternative (host-side app-policy only) is unbounded risk.
- **Fragile integrations:** auto-updaters (documented suppression flags exist in Copilot `--no-auto-update`, Grok `--no-auto-update` [S]), remote manifest auto-updates in Herdr, alias drift in Claude Code, retired Codex policies in fleet configs. Every auto-updating layer between DeleGATE and the model must be pinned.

---

## 9. Important Findings and Contradictions

1. **Codex retired the `untrusted` approval policy.** Existing configs referencing it "can prevent either client from starting." Migration documented to `read-only` + `on-request` or project `trust_level = "untrusted"`. Any DeleGATE config generator must never emit the retired key. **[D]** ([Agent approvals & security](https://learn.chatgpt.com/docs/agent-approvals-security))
2. **Claude Code's `--bare` mode changed behavior across versions.** Before v2.1.286 the documented limits "held only partly" (MCP connected, system reminders sent, background tasks stayed available); before v2.1.295 text output printed only the last turn's result. The docs also state bare mode "will become the default for `-p` in a future release" — a future silent semantic shift that adapters must detect. **[D]** ([Headless docs](https://code.claude.com/docs/en/headless))
3. **Claude Code sandbox coverage vs. its own tooling.** Docs state the sandbox covers shell commands only, while Read/Edit/WebFetch/MCP/hooks run outside it, and `denyRead` does not stop the Read tool — a direct documentation-internal contradiction between "sandbox" as a concept and its actual scope. DeleGATE must treat "sandboxed" as "sandboxed *Bash*". **[D]**
4. **"Idle" is not "done" in Herdr** for Antigravity and Grok; and a mistaken idle can cause automation to type into approval dialogs. The runtime's UI promise and its safety property differ. **[D]**
5. **Model aliases are documented as unstable across providers** (Claude Code per-provider alias table) and free-form elsewhere; only Antigravity/Gemini surfaced *resolved model identity in run output* among the pages read this pass. Any registry storing aliases will silently rot. **[D]**
6. **Cursor CLI documentation could not be verified** — the primary-docs fetch returned another vendor's CLI content (see §2.2). Secondary sources describe headless mode, but this report deliberately makes no Cursor capability claims. **[V]**
7. **Two different "Conductor" projects exist** (a Microsoft one built on the Copilot SDK/Anthropic Agents SDK, and neul-labs' orchestration project), and "Herdr" appears both as the product documented here (herdr.dev) and as community setup guides/repos of varying fidelity. Name collision is a real source-selection hazard. **[D]** ([microsoft/conductor](https://github.com/microsoft/conductor), [neul-labs/conductor](https://github.com/neul-labs/conductor))
8. **Gemini CLI's Windows native sandbox makes persistent filesystem changes** (documented `icacls` integrity-level side effect) — a "sandbox" that mutates the host durably contradicts the intuitive isolation expectation. **[D]**
9. **Approval handling in headless mode is underspecified for Antigravity** (`request-review` recorded in `init` but the blocked/unattended behavior is not documented) versus explicitly failure-signaled in Amp (exit 1). This asymmetry must be resolved by experiment before Antigravity is used unattended. **[D]** + **[V]**
10. **Docs in this environment were served via mirrors** (§2.2); exact flag/model spellings should be re-verified against canonical vendor domains before being encoded in code or registry seeds. **[V]**

---

## 10. Operational Risks and Failure Modes

| # | Risk | Mechanism | Mitigation direction **[I]** |
|---|---|---|---|
| 1 | Quota exhaustion mid-fleet | Documented per-user daily caps (Gemini 250–2,000; subscription limits elsewhere; Antigravity credits) | Account pools; admission control; degrade to fewer workers; cost telemetry per run |
| 2 | Approval prompt hang in unattended run | Agents whose headless mode waits on a permission (behavior verified only for some: Amp fails, Antigravity unknown) | Fail-closed smoke test as admission criterion; watchdog kill + fresh retry with narrower permissions |
| 3 | Credential exposure | Documented default broad reads (Claude Code `~/.ssh`, `~/.aws/credentials`) and env inheritance | Env scrubbing, denyRead canaries, container-per-worker with injected short-lived creds only |
| 4 | Prompt-injection-driven exfiltration/misuse | Unattended worker reads attacker-influenced content; app-policy controls are co-located with the compromised process | OS/container boundary; network egress allowlists at proxy level; no human-approvals assumption |
| 5 | Silent capability drift | Alias resolution changes, retired flags/policies, bare-mode semantic changes, auto-updaters, remote manifests | Fingerprint + TTL registry; pin versions; disable auto-update surfaces; drift alarms |
| 6 | Orphaned/killed workers leaving mutations | Timeout kill mid-edit; background tasks beyond run exit (documented Claude Code background-wait semantics) | Worktree-per-worker; git-diff reconciliation; documented kill order (children first) |
| 7 | Worker spawns unsupervised sub-agents | Antigravity swarm/teamwork, Codex agents, Herdr agent-spawned helpers | Disable/contain spawning in unattended profiles; cost attribution per spawned child **[V]** per agent |
| 8 | Screen-state false confidence | Herdr fallback-to-idle; background jobs under Antigravity/Grok counted idle | Prefer protocol state (exit codes, stream events, OSC 7501) for correctness decisions |
| 9 | Cross-platform divergence | Claude Code unsandboxed on native Windows; OpenCode WSL-only guidance; Gemini Windows sandbox side effects | Linux/WSL2-only for unattended phase; containerize anything else |
| 10 | Task ended by safety systems | Codex monitoring terminates CLI tasks without resume under some configs | Retry-with-new-session strategy; avoid states that trip monitors; treat as expected failure class |
| 11 | Sandbox-unavailable silent fallback | Claude Code runs unsandboxed by default if deps missing unless `failIfUnavailable` | Set failIfUnavailable for unattended profiles; verify bwrap/socat in smoke tests |
| 12 | Session-store coupling | Resuming across machines/containers (Antigravity cached creds, Codex remote mode, OpenCode shared server) | Keep session refs runtime-scoped; re-verify resume in the exact runtime profile used |

---

## 11. Recommended Candidates for Practical Validation

Ranked validation queue with rationale and disqualifying conditions (not winners — the experiments decide):

**Tier 1 — validate first (strongest documented unattended story):**

1. **Codex CLI** — OS sandbox + default-off network + approval policy independent of sandbox; `exec` resume/fork/queue; `--strict-config` for fingerprinting. *Disqualify if:* JSONL schema proves unstable across point releases, or safety-monitor terminations prove frequent in normal workloads.
2. **Claude Code** — richest documented headless/sandbox surface and SDK; alias drift and shell-only sandbox require compensating container isolation. *Disqualify if:* unattended runs prove unable to avoid prompts without `bypassPermissions`-class settings even with sandbox auto-allow.
3. **Antigravity CLI** — best-documented headless event protocol + the only documented schema-enforced structured output; built-in subagent/swarm behavior must be contained. *Disqualify if:* headless `request-review` hangs or silently skips actions rather than failing closed.
4. **Gemini CLI (container backend)** — transparent quotas, documented JSON schema, real container isolation path. *Disqualify if:* daily caps prove incompatible with DeleGATE's task volume on available accounts.

**Tier 2 — validate in second wave:**

5. **OpenCode** — multi-provider single binary, clean permissions, `--auto` with denies; no OS sandbox so containerize. *Disqualify if:* shell permission patterns prove bypassable by compound commands (test exists in §8 Lens 4).
6. **GitHub Copilot CLI** — unique tool/URL/path grant surface, redaction, assisted approval; verify what `--assisted-approval` actually approves. *Disqualify if:* path/tool limits prove not to constrain shell-generated actions.
7. **Amp** — approval-blocks-fail is a great orchestration property; verify API-key economics and runner model fit. 

**Tier 3 — opportunistic:**

8. **Qwen Code** (Gemini-fork semantics, different model family — useful diversity), **Aider** (deterministic small edits, zero structured output), **Cursor CLI** (after documentation re-verification from a clean network).
9. **Pi/Oh My Pi, Droid, Kimi, Crush, Grok CLI, Hermes** — landscape entries via Herdr/CAO support lists; onboard through the adapter contract when a need appears, not before. **[I]**

**Runtime validation queue:**

1. **Direct subprocess** (baseline; correctness decisions must come from here regardless of runtime).
2. **Herdr** (supervision, persistence, remote machines, helper-reporting); treat state as advisory.
3. **tmux-based custom** (CAO proves the pattern at AWS Labs; escape hatch if Herdr's heuristics disappoint).
4. **Container-per-worker** (Docker / container-use) as the *security complement* to any of the above; not an either/or with Herdr.

---

## 12. Open Questions Requiring Direct Experiments

1. **Antigravity headless approval semantics:** does `request-review` block, fail, or silently degrade in a non-TTY run? Which exit code/event?
2. **Codex JSONL event schema stability** across versions; per-run token/cost fields; `--output-schema` structured output behavior (secondary-sourced).
3. **Claude Code:** exact effort-level control in headless; whether `stream-json` exposes resolved model and per-step usage; whether sandbox settings from `--settings` apply reliably to `-p` runs; bare-mode fleet behavior after bare-becomes-default.
4. **Copilot CLI `--assisted-approval`:** what is eligible for automatic approval, and does it require extra entitlements? Do `--deny-tool` rules constrain composed shell commands?
5. **OpenCode:** can a compound shell command evade a `deny` rule (scanner-produced command strings are documented but evasion is untested)? Does the shared background server leak permissions across sessions of the same user?
6. **Gemini CLI:** headless session resume flags; behavior when `GEMINI_SANDBOX` is requested but the backend is missing (silent fallback?); Windows-native sandbox side-effect cleanup.
7. **Herdr:** reliability of `blocked` detection across agent minor-version changes; behavior of `agent wait --until done` when an agent crashes vs finishes; remote-manifest auto-update impact on long-running orchestrations.
8. **Concurrency ceilings per account** (Anthropic subscription, OpenAI workspace, Google, GitHub Copilot plan, Antigravity credits) under realistic DeleGATE fan-out — measured, not documented.
9. **Cursor CLI:** everything — headless flags, permissions model, session model, output formats (re-verify docs from canonical source first).
10. **Container-per-agent integration:** worktree + identical-absolute-path mounting (Gemini requirement) + credential injection patterns; cold-start latency budget.
11. **Kill/cleanup semantics** for each CLI: what survives SIGKILL of the orchestrator (children? partial writes? cloud-side runs for Amp orbs?).
12. **Sub-agent containment:** per-agent configuration to disable internal spawning (`/swarm`, subagents, helpers) and whether it holds in headless mode.

---

## 13. Implications for DeleGATE Architecture **[I]**

1. **Two adapter families, one interface.** Fund `AgentAdapter` (headless-first) and `RuntimeAdapter` (lifecycle-first) as independent axes. Every finding above shows agent concerns (permissions, output, sessions, models) and runtime concerns (persistence, placement, state, cleanup) are separable — with "worker state publication" as the one shared contract to standardize (exit code + terminal event + optional OSC 7501).
2. **Make the security boundary a first-class profile field, not an agent flag.** The only cross-agent invariant is: *enforcement lives outside the agent* (container/VM) with *defense-in-depth inside* (Codex sandbox, Claude Code bash sandbox, permission denies). Encode a `security_posture` enum (`app-policy`, `os-sandbox`, `container`, `vm`) with the documented gaps of each attached as evidence, and refuse unattended write roles below `container` unless a T2 probe suite passes.
3. **Capability registry with TTLs and fingerprints is not optional.** §9 lists five concrete drift events from documentation alone. Registry rows must expire; every dispatch re-fingerprints; docs are cache.
4. **Structured output as an admission criterion.** Antigravity proves schema enforcement is feasible at CLI level; define DeleGATE's result envelope and, where agents lack schema support, wrap parsing with validation and route non-conforming runs to adjudication.
5. **Cost/quota is a scheduling dimension.** Admission control per account pool, per-run budget caps (Claude Code documents `--max-budget-usd`; others need measurement), and task packaging that survives quota starvation (checkpoint → resume later) should be architecture-level, not per-script.
6. **Assume agents will orchestrate on their own.** Contain or attribute sub-agent spawning; otherwise cost, permissions, and observability all leak outside DeleGATE's model.
7. **Do not bake in Claude Code or Herdr.** Both are strong candidates; both also carry the exact vendor-coupling risks the architecture lens warns about (version drift; heuristic state). Both should enter validation as peers.
8. **Phase realistically:** Phase-1 experiments should target Linux/WSL2 only (documented platform gaps on native Windows), with containers as the isolation default and a 3-agent, 2-runtime validation matrix before any broader onboarding.

---

## 14. Sources and References

All sources accessed December 6–7, 2026. Credibility scored per the deep-research convention (out of 5).

| Source | Credibility | Last updated |
|---|---|---|
| [Claude Code — Run programmatically (headless)](https://code.claude.com/docs/en/headless) | 5/5 | 2026-12 (page crawl); version references to v2.1.286/295/321 |
| [Claude Code — CLI reference](https://code.claude.com/docs/en/cli-reference) | 5/5 | 2026-12 |
| [Claude Code — Sandboxed Bash tool](https://code.claude.com/docs/en/sandboxing) | 5/5 | 2026-12 |
| [Claude Code — Permissions](https://code.claude.com/docs/en/permissions) | 5/5 | 2026-12 |
| [Claude Code — Model configuration](https://code.claude.com/docs/en/model-config) | 5/5 | 2026-12 |
| [Codex CLI — Command line options](https://learn.chatgpt.com/docs/cli/reference) (mirror of developers.openai.com) | 4/5 (mirror fidelity caveat, §2.2) | 2026-12 |
| [Codex — Agent approvals & security](https://learn.chatgpt.com/docs/agent-approvals-security) | 4/5 | 2026-12 |
| [Antigravity CLI — Headless mode](https://antigravity.google/docs/cli/headless.md) | 5/5 | 2026-12 |
| [Antigravity CLI — CLI commands reference](https://antigravity.google/docs/cli/reference/) | 5/5 | 2026-12 |
| [Gemini CLI — Headless Mode](https://google-gemini.github.io/gemini-cli/docs/cli/headless.html) | 5/5 | 2025-10 (crawl metadata) |
| [Gemini CLI — Sandboxing (repo docs)](https://raw.githubusercontent.com/google-gemini/gemini-cli/main/docs/cli/sandbox.md) | 5/5 | current main branch, 2026-12 |
| [Gemini CLI — Quotas and pricing (repo docs)](https://raw.githubusercontent.com/google-gemini/gemini-cli/main/docs/resources/quota-and-pricing.md) | 5/5 | current main branch, 2026-12 |
| [GitHub Copilot CLI — Programmatic reference](https://docs.github.com/copilot/reference/copilot-cli-reference/cli-programmatic-reference) | 5/5 | - |
| [OpenCode — CLI commands](https://opencode.ai/docs/cli/commands.md) | 5/5 | 2026-11-24 |
| [OpenCode — CLI intro](https://open-code.ai/en/docs/cli) | 4/5 | 2026-11-24 |
| [OpenCode — Permissions](https://open-code.ai/en/docs/permissions) | 4/5 | - |
| [Amp — Execute Mode](https://ampcode.com/docs/cli/execute-mode) | 5/5 | - |
| [Aider — Scripting](https://aider.chat/docs/scripting.html) | 5/5 | - |
| [Qwen Code — Headless mode (repo docs)](https://github.com/QwenLM/qwen-code/blob/main/docs/users/features/headless.md) | 4/5 | - |
| [Herdr — Agents](https://herdr.dev/docs/agents/) | 5/5 | - |
| [Herdr — Socket API](https://herdr.dev/docs/socket-api/) | 5/5 | - |
| [Herdr — product pages (herdr-core architecture, OSC 7501, agent-spawned helpers)](https://herdr.dev/docs/automation/) | 4/5 (marketing-adjacent) | - |
| [AWS Labs CLI Agent Orchestrator — README](https://raw.githubusercontent.com/awslabs/cli-agent-orchestrator/main/README.md) | 5/5 | current main, 2026-12 |
| [claude-squad — repo](https://github.com/smtg-ai/claude-squad) | 4/5 | active repo, ~8.9k stars |
| [microsoft/conductor](https://github.com/microsoft/conductor) | 4/5 | - |
| [neul-labs/conductor](https://github.com/neul-labs/conductor) | 4/5 | - |
| [dagger/container-use](https://github.com/dagger/container-use) | 4/5 | - |
| [Vibe Kanban](https://www.vibekanban.com/) | 4/5 | - |
| [Codex exec JSONL reference (community knowledge base)](https://codex.danielvaughan.com/2026/04/08/codex-exec-jsonl-reference/) | 3/5 (independent technical analysis; anecdotal where it goes beyond official docs) | 2026-04 |
| [Cursor CLI guide (AgentAtlas)](https://agentatlas.dev/guides/cursor-cli/) | 3/5 (community; primary docs unreachable this pass) | - |

**Source notes and caveats:** several vendor domains were reached through environment mirrors (§2.2), which is why OpenAI-sourced rows are scored 4/5 despite being official content. Community rows are used only where labeled. The DeepWiki link referenced by search was not opened and is therefore not cited. No claims about licensing or terms-of-service are made beyond what vendor pages state directly (claude-squad AGPL-3.0, Herdr Apache-2.0).
# Agent & Runtime Ecosystem for DeleGATE — External Research Report (Track A)

**Research track:** A — Agent & Runtime Ecosystem
**Report file:** `docs/research/phase-1/external/track-a-agent-runtime/agent-01.md`
**Researcher:** Independent senior researcher (external; no repository access)
**Research window:** 2026-12-07 (all URLs accessed 2026-12-07 unless stated otherwise)
**Target platform:** Linux / WSL2 first, broader platform support later

> **Scope and honesty notice.** This is external research, not implementation. No DeleGATE code was written, no tools were installed, no repository was modified. The DeleGATE repository was **not present in the research environment** (`/workspace` contained no project checkout at the time of research); this report was therefore written to the workspace path above and is delivered as a standalone Markdown file. Every capability claim below carries a source URL and an epistemic label. Where the primary documentation does not state something, this report says so explicitly rather than filling the gap.

**Label legend used throughout**

| Label | Meaning |
|---|---|
| **FACT** | Directly stated in a cited primary source (official docs / official repository), quoted or closely paraphrased. |
| **OBS** | Behaviour observed in secondary sources, issue trackers, or community material; plausible but not confirmed by a primary source in this research window. |
| **INF** | Inference drawn by this researcher from cited facts; reasoning is stated so it can be challenged. |
| **REC** | Recommendation to DeleGATE (not a claim about any vendor's behaviour). |
| **UNVERIFIED** | Could not be confirmed from a primary source in this window; listed as an open question in §12. |

---

## 1. Executive Summary

### 1.1 The headline finding

**The binding constraint on a multi-agent delegation system is not "which agents exist". It is which tuples of `(agent binary, model identity, effort level, execution mode, permission configuration, runtime substrate, OS)` can be *proven* to run unattended inside an OS-enforced boundary without human approval — and the ecosystem today provides strong evidence for the second half of that sentence and weak evidence for the first.**

Concretely, the research established five findings that should shape DeleGATE's architecture:

1. **Two independent axes, not one.** The ecosystem separates cleanly into *agent interfaces* (how you invoke and parse a CLI) and *runtime substrates* (how you create, observe, and terminate processes). These are independently swappable. Claude Code, Codex CLI, Gemini CLI, OpenCode, Copilot CLI and Antigravity CLI all expose a headless/print mode with machine-readable output; Herdr, tmux, plain subprocesses, and containers all provide process lifecycle. Coupling them is a choice, not a necessity. **FACT/INF**

2. **Approval ≠ sandbox ≠ isolation.** Every candidate ships an *approval policy* (in-process "ask/allow/deny"). Only some ship an *OS-enforced sandbox*, and in every case we found, the sandbox covers **only the shell/tool execution path** — not the agent process itself, not MCP servers, not hooks, not plugins. Claude Code states this explicitly ("What runs outside the sandbox"). **FACT**

3. **Unattended operation is achievable but only via a *deny-by-default* path, and every candidate's unattended path has a documented escape hatch.** Claude Code has `--permission-prompts none` and `permissions.denyInsteadOfPrompting`, plus an official evaluation-harness mode `--restricted`; but the Claude Code sandbox has an "unsandboxed retry escape hatch" that can be disabled only by `allowUnsandboxedCommands: false`. Gemini CLI has a "sandbox expansion" modal and a `security.toolSandboxing: false` kill switch. Antigravity has `--dangerously-skip-permissions` and a `Turbo` preset. **FACT**

4. **Model identity is observable but not stable, and effort can silently downgrade.** Claude Code's aliases ("resolve to a built-in default model ID … that default can lag the newest Anthropic release") and its effort fallback ("Claude Code falls back to the highest supported level at or below the one you set") mean a capability profile that records only the requested model and effort is not trustworthy. This is the strongest single argument for a **configuration fingerprint** in the capability registry. **FACT**

5. **Provider-side allowance, not local CPU, is the real scaling ceiling for "multiple agents doing the same task concurrently".** Antigravity refreshes a *shared* agent quota every 5 hours (Pro) or weekly (free); Codex usage draws from a shared ChatGPT allowance; Claude Code draws from per-seat allowances. Parallelism must be budgeted against a rolling shared pool, not assumed. **FACT**

### 1.2 Candidate verdicts at a glance

*No candidate is declared a winner. These are evidence-weighted starting points for the experimental validation in §11–§12.*

| Candidate | Headless contract | OS-level sandbox | Best-supported role in DeleGATE | Primary risk |
|---|---|---|---|---|
| **Claude Code** | Strongest (print/stream-json, schema, `--restricted`, `--bg` + `claude agents --json`) | Yes, but **shell-only**; MCP/hooks/plugins/mods run outside | Orchestrator *and* reviewer; reference for adapter maturity | Sandbox escape hatch + privileged MCP/hook execution |
| **Codex CLI** | Strong (`codex exec --json`, `--output-schema`, `exec resume`) | Yes (sandbox modes + optional network proxy) | Implementer / adjudicator | `untrusted` policy retired → community docs stale; exit codes undocumented |
| **Antigravity CLI** | Strong (`-p`, `text/json/stream-json`, `--json-schema`, status enum) | Yes (Linux namespaces / macOS Seatbelt / Windows AppContainer) | Parallel independent solver; swarm-style tasks | `--mode auto` availability gated by version **and** account type; quota pools |
| **Gemini CLI** | Strong (`-p`, JSON with per-model + tool-decision stats) | Yes, and the **broadest sandbox matrix** (Seatbelt profiles, Docker/Podman, gVisor, LXC) | Implementer in a container; evidence-rich telemetry | Tool-level (not process-level) sandbox by default; Docker socket exposure |
| **OpenCode** | Strong (`opencode run --format json`, `--standalone`, provider/model strings) | Not found in this window | **Provider-agnostic** implementer across many models | Shared background server owns permissions/sessions → concurrency semantics differ |
| **Copilot CLI** | Strong (`--output-format json`, fine-grained allow/deny, `--available-tools`) | Not found in this window | Constrained worker with narrow tool allowlist | No documented sandbox; relies on tool allow/deny only |
| **Herdr / herdr-core** | n/a (it *is* the runtime) | **Explicitly not** ("It is not a sandbox or a permission broker for agents") | Runtime substrate with JSON API + agent hierarchy + status protocol | Must be paired with a real sandbox; Unix socket is same-account trust boundary |

### 1.3 The three architectural conclusions this report supports

- **REC — Separate "agent adapter" from "runtime adapter" with two independent contracts.** An agent adapter converts *task → agent invocation → structured result*; a runtime adapter converts *session lifecycle → process lifecycle* (spawn, observe, signal, kill, timeout, collect). Composability across 6 agents × 4 runtimes is what makes onboarding new agents cheap.
- **REC — Treat ACP (Agent Client Protocol) as the *long-term* uniform agent contract, but ship a CLI-adapter path first.** ACP v1 already exposes `session/new`, `session/prompt`, `session/cancel` and — critically — `session/request_permission`, which is exactly the hook where a delegation system needs to enforce policy. Three of the six candidates already speak it (OpenCode, Antigravity, Copilot CLI).
- **REC — Put the sandbox *outside* the agent, not inside it.** Because every candidate's sandbox is scoped to tool execution, the only way to bound MCP servers, hooks and plugins is to run the whole agent inside an external boundary (container/namespace/microVM). The per-agent sandbox then becomes defence-in-depth, not the boundary.

---

## 2. Research Methodology and Source Quality

### 2.1 Method

Research was conducted in five phases: (1) landscape discovery via search; (2) primary-document acquisition — 40+ official documentation pages, official CLI references, official repository READMEs and generated command references archived verbatim; (3) local extraction of exact flag names, defaults, and stated semantics from those archives (to avoid paraphrase drift); (4) targeted gap-filling searches on concurrency, quotas, protocols, and adjacent agents; (5) cross-verification of contested claims against a second independent source.

**Contradictions were preserved, not resolved by preference**, except where one source is demonstrably the maintainer's own current documentation and the other is a stale third-party summary; in those cases both are shown and the more recent/maintained one is labelled as more credible.

### 2.2 Source inventory and quality

| Source class | Examples used | Count | Trust level |
|---|---|---|---|
| Official product documentation | `code.claude.com/docs`, `learn.chatgpt.com/docs`, `google-gemini.github.io/gemini-cli`, `opencode.ai/docs`, `docs.github.com`, `antigravity.google/docs`, `agentclientprotocol.com`, `modelcontextprotocol.io`, `herdr.dev`, `docs.codex.io` (⚠ not the same product — see §9.4) | ~40 pages | High for flags/semantics; high for *intent*, medium for *actual* behaviour |
| Official repository / generated command reference | `github.com/herdrdev/herdr-core` (README + `docs/commands.md` generated from the binary + `docs/security.md` + `schema/README.md`) | 4 docs | High — `commands.md` is machine-generated from `hc --help` |
| Official man pages | `man.openbsd.org/tmux` | 1 | High |
| Maintainer-published structured metadata | `huggingface.co/spaces/ybelkada/harness-lens` harness YAML (source-code-derived, version-pinned with commit SHA) | 1 | Medium-high for structure, medium for claims |
| Official help-centre / pricing | Anthropic support + `code.claude.com/docs/en/costs`; OpenAI Help Center Codex limits; `antigravity.google/pricing` + `/docs/plans` + `/docs/cli/credits` | 5 | High |
| Issue trackers | `openai/codex#41702` (429s with parallel child agents) | 1 | Low-medium — anecdotal, user-reported |
| Community / third-party guides | crush.dev guide, crystl.dev tmux guide, mager.co blog, anchorterminal review, agent-top blog, openchamber 36-agent guide, arXiv 2609.00006 | ~8 | Low — used only for orientation and labelled as anecdotal |

### 2.3 What this methodology cannot establish

- **No candidate CLI was installed or executed.** All behavioural claims about headless runs, exit codes, and concurrency are documentary. §12 converts this into a concrete experiment list.
- **Secondary sources disagree with each other** on several specifics (e.g. OpenCode's implementation and repository owner changed during 2026: an archived README at `github.com/opencode-ai/opencode` describes a Go CLI, while the current site `opencode.ai/docs` is branded © 2026 Anomaly and points at `github.com/anomalyco/opencode`). Where a project has changed recently, this report uses the current official docs and flags the change.
- **Not every official page was read in full.** Where a page was only sampled, the report says "not documented on the pages consulted" rather than implying absence.

### 2.4 Known source-quality traps found during this research

| Trap | What it cost | Handling in this report |
|---|---|---|
| `docs.codex.io` ("Almost free / Growth / Enterprise", "compute units") | Looks like OpenAI Codex CLI rate limits; is **not** the OpenAI product | Not used as a source for OpenAI Codex limits; §3.4 uses `help.openai.com` + `learn.chatgpt.com/docs/pricing` instead |
| Community Codex cheatsheets listing `approval_policy = "untrusted"` | Policy was retired | Both shown in §9.1; current official docs win |
| A fork README (`PHPCraftdream/crush`) claiming Crush is "built to be driven by other AI agents" | Not the upstream project | Not used as a capability claim; §12 lists it as to-verify |
| Third-party aggregator pages (`opencode.asia`, `devhints.io`, `dev.opencode.ai/v1`) | Stale mirrors with old command surfaces | Cross-checked against current `opencode.ai/docs`; divergences noted in §9.3 |

---

## 3. Agent and Model Capability Matrix

### 3.1 Invocation contract (exact, as documented)

All rows below are **FACT** from the cited official page, accessed 2026-12-07.

| Candidate | Non-interactive invocation | Structured output | Session identity / resume | Model selection | Effort control | Version probe |
|---|---|---|---|---|---|---|
| **Claude Code** | `claude -p "<prompt>"` (alias `--print`) | `--output-format text\|json\|stream-json`; `--input-format text\|stream-json`; `--replay-user-messages`; `--include-partial-messages`; `--forward-subagent-text` (requires `--print` + `stream-json`) | `--session-id <uuid>`; `--resume`/`-r` (by ID, name, or absolute path to the session `.jsonl`); `--fork-session`; `--continue`; background sessions via `--bg` + `claude agents --json` | `--model <alias\|full-id>`; aliases `default`, `best`, `fable`, `sonnet`, `opus`, `haiku`; `--fallback-model a,b` | `--effort low\|medium\|high\|xhigh\|max\|ultracode` | `claude --version`; `claude doctor` |
| **Codex CLI** | `codex exec "<prompt>"` (short `codex e`); prompt via stdin with `-` | `--json` → JSONL events; `--output-last-message/-o <path>`; `--output-schema <path>` (JSON Schema for the final response) | `codex exec resume [SESSION_ID]`, `--last`, `--all`; `codex exec fork`; `--ephemeral` (no rollout on disk) | `--model/-m <id>` (e.g. `gpt-6.2-sol`); `--oss` + `--local-provider lmstudio\|ollama` | `model_reasoning_effort = low\|medium\|high\|xhigh\|max\|ultra`; `model_reasoning_summary`; `model_verbosity` | `codex --version` |
| **Antigravity CLI** | `agy -p "<prompt>"` (aliases `--print`, `--prompt`) | `--output-format text\|json\|stream-json`; `--input-format text\|stream-json`; `--json-schema <string\|path>` | `--conversation <id>` (resume); `-c/--continue`; `agy conversations list\|clean\|compact` | `--model <slug>`; `agy models` lists available models | `--effort low\|medium\|high\|xhigh\|max` | `agy changelog`; `agy update` |
| **Gemini CLI** | `gemini --prompt/-p "<prompt>"`; stdin piping | JSON output: `response`, `stats{models,tools,files}`, `error{type,message,code}` | Headless doc covers stdin/response-schema; session/checkpoint semantics **not confirmed** in pages consulted | via settings/env — CLI flag **not confirmed** in pages consulted | **not confirmed** in pages consulted | `gemini --version` |
| **OpenCode** | `opencode run "<prompt>"` | `--format json` → newline-delimited JSON | `--continue`; `--session ses_...`; shared background server owns session state | `--model provider/model` (e.g. `anthropic/claude-sonnet-5-5`) | provider-dependent; **not confirmed** | `opencode debug paths` reveals versioned paths |
| **Copilot CLI** | `copilot -p "<prompt>"` or piped stdin; `-i` interactive | `--output-format text\|json` (JSONL) | `--resume`, `--continue`, `--session-id` | `--model=MODEL` (e.g. `gpt-6-astra`, `claude-haiku-4.5`) | **not found** | `copilot --version`; `--no-auto-update` |

### 3.2 Capability matrix — what each candidate can actually be asked to do

| Capability | Claude Code | Codex CLI | Antigravity CLI | Gemini CLI | OpenCode | Copilot CLI |
|---|---|---|---|---|---|---|
| **Non-interactive prompt** | ✅ `-p` | ✅ `codex exec` | ✅ `-p` | ✅ `-p` | ✅ `opencode run` | ✅ `-p` |
| **Machine-readable result** | ✅ json / stream-json + `total_cost_usd` + per-model breakdown | ✅ JSONL events + `--output-schema` | ✅ json/stream-json + `status`/`usage` | ✅ JSON + per-model + tool-decision stats | ✅ `--format json` (NDJSON) | ✅ JSONL |
| **Guaranteed schema conformance** | via `--output-format json` + prompt (no native schema flag found) | ✅ `--output-schema` (native) | ✅ `--json-schema` (native) | ✅ response-schema documented in headless doc | not found | not found |
| **Explicit exit code** | ✅ 0 success / non-zero failure | partial (see §9.2) | ✅ 0 / non-zero + `status` enum | ✅ "consistent exit codes" (values not specified) | not documented in pages consulted | ✅ workflow codes 0/1/2/130 |
| **Failure also visible in payload** | ✅ failure printed as the result on stdout | ✅ `turn.failed`, `error` events | ✅ `status:ERROR` + `error` field | ✅ `error{type,message,code}` | not confirmed | ✅ separate stderr + result-file caveat |
| **Resume a prior conversation** | ✅ by ID / name / `.jsonl` path | ✅ `exec resume` | ✅ `--conversation` | not confirmed | ✅ `--continue`/`--session` | ✅ `--resume`/`--continue` |
| **Concurrency-safe instance identity** | ✅ UUID `--session-id`; `claude agents --json` inventory | ✅ `thread_id` in `thread.started` | ✅ `conversation_id` | not confirmed | ✅ `ses_...` session ids | ✅ `--session-id` |
| **Multi-agent primitives built in** | ✅ subagents (`--agents` JSON), agent teams, cross-session messaging, `--bg` supervisor | ✅ `agents.<name>.*` config, subagent reasoning effort | ✅ `/swarm`, `/teamwork`, custom subagents, `--agent` | not confirmed | ✅ `--agent`, `subagent` permission action | ✅ `--agent=AGENT` |
| **MCP support** | ✅ `--mcp-config`, `--strict-mcp-config` | ✅ (execpolicy + `required` servers) | ✅ `agy mcp add\|list\|enable\|disable` | ✅ | ✅ MCP servers (http/stdio/sse) | ✅ (workspace MCP servers; `--trust-folder` gates them) |
| **Plugin / hook extensibility** | ✅ plugins, hooks (incl. `PermissionRequest`), mods, skills | ✅ hooks + `--dangerously-bypass-hook-trust`, plugins | ✅ plugins, hooks, rules, sidecars, skills, marketplace | ✅ extensions | ✅ plugins, skills, custom actions | ✅ plugins/hooks (per `--trust-folder`) |
| **Speaks ACP** | not found in pages consulted | not found in pages consulted | ✅ `agy acp` (stdio server) | not found | ✅ `opencode acp` | ✅ ACP server mode |

### 3.3 Model identity, observability, and drift

| Candidate | Can the effective model be determined reliably? | Drift risk | Evidence signals available |
|---|---|---|---|
| **Claude Code** | **Partially.** Aliases resolve to built-in defaults; the docs state the default "can lag the newest Anthropic release" and the target model "may not yet be enabled in a user's account" | **High.** Aliases are not stable identifiers; on Bedrock/GCP a startup check can silently fall back to an earlier model, and fallback is model→model | `--output-format json` gives `total_cost_usd` + **per-model cost breakdown**; stream-json events carry `session_id`; `/model`; `claude doctor` |
| **Codex CLI** | **Yes, when pinned.** `--model <id>` is explicit; config `model` key | **Medium.** The config reference tracks `notice.model_migrations` (old→new acknowledged migrations) and `notice.hide_rate_limit_model_nudge` — i.e. the product itself models silent model migration | JSONL `turn.completed.usage` includes `reasoning_output_tokens`, giving an indirect effort signal; `model_reasoning_effort` config key is explicit |
| **Antigravity CLI** | **Yes.** `--model <slug>` + `agy models` lists concrete slugs with effort variants (e.g. "Gemini 3.6 Flash (High)") | **Low-medium.** Slugs are explicit; `--effort` is explicit per run | JSON `usage{input_tokens, output_tokens, thinking_tokens, cache_read_tokens, total_tokens}` → `thinking_tokens` is a direct effort signal |
| **Gemini CLI** | **Yes.** Model is resolved from config | Medium | JSON `stats.models["<model>"].{api,tokens}` → **per-model attribution**, the strongest built-in model-observability of the set |
| **OpenCode** | **Yes.** `--model provider/model` | Low (explicit provider/model strings) | Provider-specific model catalog; server logs |
| **Copilot CLI** | **Yes.** `--model=MODEL` | Low | JSONL output; `--share` result file |

**INF — Effort can silently downgrade, and this is invisible in most telemetry.** Claude Code documents that "If you set a level the active model does not support, Claude Code falls back to the highest supported level at or below the one you set." A registry entry that records *requested* effort is therefore not evidence of *effective* effort. The only agent-observed signals that partially expose effective effort are `thinking_tokens` (Antigravity) and `reasoning_output_tokens` (Codex). **REC — store both requested and observed effort, and treat a mismatch as a fingerprint invalidation event.**

**INF — Alias-based selection is incompatible with reproducible capability profiles.** Because "the default can lag the newest Anthropic release", an alias is a *moving target*. **REC — capability profiles must pin a full model ID, or record the alias *plus* the resolved ID observed at run time.**

### 3.4 Authentication, subscription, quota and cost visibility

| Candidate | Auth model | Quota/allowance structure (as documented) | Cost/spend visibility |
|---|---|---|---|
| **Claude Code** | Anthropic account (Claude.ai) or Console/Cloud API keys; managed settings for orgs | Teams/Enterprise: **per-seat allowance**; Console/Cloud: per-token billing; individual plans: usage credits | ✅ `--output-format json` → `total_cost_usd` + per-model breakdown (client-side estimate, may differ from bill); org analytics spend report; Enterprise Analytics API |
| **Codex CLI** | ChatGPT account sign-in or API key; `--ignore-user-config` keeps auth but drops config | Shared allowance with ChatGPT features; auto-review safety checks are free and don't count; token-based Enterprise billing in USD | In-session usage reporting (secondary); Enterprise token rate card |
| **Antigravity CLI** | Google account / Workspace; **AI Premium credits** | Free tier: baseline agent quota refreshed **weekly**; Google AI Pro: quota refreshed every **5 hours** + higher weekly limits; Ultra: highest quota; CLI AI credits purchasable | ✅ Statusline shows "AI Credits: 42"; low-quota alert; dedicated credits panel; per-run JSON `usage` |
| **Gemini CLI** | Google account / API key | Google Gemini API/CLI quota tiers (not detailed in pages consulted) | JSON `stats.models[...].tokens` per model |
| **OpenCode** | Per-provider credentials; `opencode auth login`; Charm Hyper provider with subscription/prepaid/ZDR options | Provider-side; OpenCode adds no allowance of its own | Provider-side; server logs |
| **Copilot CLI** | GitHub auth; PAT via env var | Premium-request multipliers / seat limits (secondary) | GitHub usage surfaces (secondary) |

**FACT — Antigravity's quota refresh is a *shared rolling window* (5 hours on Pro, weekly on free).** Source: `antigravity.google/pricing`, accessed 2026-12-07. **INF — This means N parallel workers share one bucket; parallelism is a budgeting decision, not a scaling decision.** The same shape appears for Codex (shared ChatGPT allowance) and Claude Code (per-seat allowance on team plans). **REC — DeleGATE must treat "allowed concurrency" as a *provider-level* parameter that is discovered at runtime, not configured statically.**

**UNVERIFIED — Claude Code's numeric rolling-window limits (e.g. a "5-hour session window") were not confirmed from a primary source in this window.** The Anthropic costs page consulted describes *billing structure* (seat allowance / per-token / usage credits); the specific window sizes came from third-party summaries. Listed in §12.

---

## 4. Permission and Security Capability Matrix

### 4.1 The three-tier enforcement model used in this report

| Tier | Question it answers | Enforcement mechanism | Can the agent itself satisfy it? |
|---|---|---|---|
| **T1 — Approval / permission policy** | "May this tool call run without a human?" | In-process rule engine; denies or prompts | Yes — but only *itself*; a bypass flag usually exists |
| **T2 — Agent-provided sandbox** | "What may a shell command reach?" | OS primitives (namespaces, Seatbelt/SBPL, Landlock+seccomp, AppContainer, bwrap) wrapping **the tool-execution path only** | No — depends on OS tooling and product config |
| **T3 — External isolation** | "What may the entire agent process reach?" | Container, gVisor/microVM, dedicated namespace, remote sandbox | No — must be supplied by the orchestrator |

**INF — Nothing in the surveyed ecosystem provides T3 natively.** Every candidate's own documentation describes T2 as "the sandbox", and every candidate's T2 covers only the shell/tool path. Therefore *no candidate can be trusted to bound MCP servers, hooks, plugins, or its own process*. The one partial exception is Gemini CLI's container backends, which move the tool execution into a container — but the Gemini CLI process itself (and therefore its MCP servers and extensions) still runs on the host unless the *whole CLI* is containerised, which the docs describe as a separate manual setup requiring the Docker socket.

### 4.2 Per-operation enforcement matrix

Legend: **P** = prevented (OS-enforced denial), **D** = decided in-process by the agent's policy (can be bypassed by that agent's own flags), **U** = uncontrolled / outside the agent's policy.

| Operation | Claude Code | Codex CLI | Antigravity CLI | Gemini CLI | OpenCode | Copilot CLI |
|---|---|---|---|---|---|---|
| **Read files outside workspace** | D (permission rules; the Read tool runs *outside* the sandbox per the docs) | D (sandbox mode read-only/workspace-write) | D (sandbox blocks unmounted paths; AppContainer/namespace) | P/T2 for tools (Seatbelt/Docker); D for tool-level default | D (permissions read/edit actions) | D (`--allow-all-paths` disables path verification entirely) |
| **Write files outside workspace** | D (rules; sandbox filesystem rules apply to shell only) | D (sandbox workspace-write + `writable_roots`) | T2 for shell; D for built-in file tools | T2 (Seatbelt profiles / container mounts) | D | D |
| **Run arbitrary shell commands** | T2 for the Bash tool (bubblewrap/Seatbelt) | T2 (sandbox modes) | T2 (namespaces/Seatbelt/AppContainer) | T2 (Seatbelt/Docker/gVisor/LXC) | D only — no sandbox found | D only — no sandbox found |
| **Network egress** | T2 via sandbox proxy + allowlist (TLS not inspected by default) | T2: `sandbox_workspace_write.network_access` + optional `features.network_proxy` domain rules | T2: "network access is limited to domains you've approved" | T2: Seatbelt profiles (open/proxied variants) | D (network config/permissions) | D (`--allow-url`/`--deny-url`) |
| **Spawn MCP servers** | **U** — "local MCP servers … run with your full access" | U (MCP calls appear as JSONL items; no isolation documented) | U (no isolation documented) | U (no isolation documented) | U (policies can deny, not isolate) | U (gated by `--trust-folder`, not sandboxed) |
| **Execute hooks / plugins / mods** | **U** — hooks, plugin monitors, LSP servers, statusline, apiKeyHelper and mods all run "with your full access" | U (`--dangerously-bypass-hook-trust` implies hooks are trusted code) | U (hooks/plugins/sidecars) | U (extensions) | U (plugins can define new permission actions) | U (plugins/hooks trusted via `--trust-folder`) |
| **Escalate out of sandbox at runtime** | **Yes — documented** ("unsandboxed retry escape hatch"; a matching allow rule also approves it) | Sandbox is the boundary; `--yolo` removes it | `--dangerously-skip-permissions`; "Turbo" preset | "Sandbox expansion" request (interactive approval) | n/a | `--allow-all` |
| **Access credentials in env** | Masked/denied for *sandboxed commands* via `sandbox.credentials`; agent process itself unmasked | `shell_environment_policy.filters` (note: KEY/SECRET/TOKEN vars are kept by default — `ignore_default_excludes` defaults to true) | not documented | not documented | not documented | `--secret-env-vars` redaction in output; GITHUB_TOKEN/COPILOT_GITHUB_TOKEN redacted by default |
| **Read credential files (`~/.ssh`, `.env`, `~/.git-credentials`)** | T2 blocks within sandboxed commands (`sandbox.credentials` deny) | D (sandbox read-only scope) | T2 blocked by default | T2 blocked by default (sandbox profiles) | D | D |

**FACT — Claude Code's own documentation is the clearest statement of the gap.** From `code.claude.com/docs/en/sandboxing`: "The sandbox wraps shell commands. These tools and processes run outside it: Built-in file and web tools … Other processes Claude Code starts: command hooks, local MCP servers, plugin monitors, LSP servers, and helper commands such as your status line command and apiKeyHelper run with your full access … Mods: a mod runs its own code inside Claude Code, so its file access, network requests, and programs started with `$.process` aren't sandboxed."

### 4.3 Approval modes, exact semantics

**Claude Code** (FACT — `code.claude.com/docs/en/permission-modes.md`):

| Mode | What runs without asking | Official best-for |
|---|---|---|
| `default` (UI label **Manual**; `manual` is an accepted alias, v2.1.200+) | File reads inside working directories and other actions that need no approval (e.g. starting a subagent) | Sensitive work, unfamiliar code |
| `acceptEdits` | Reads, file edits, and common filesystem commands (`mkdir`, `touch`, `mv`, `cp`) | Iterating on code being reviewed |
| `plan` | Reads, plus classifier-approved commands when auto mode is available | Exploring before changing |
| `auto` | "Everything, with background safety checks" (a classifier model reviews shell commands and network requests) | Long tasks, reducing prompt fatigue |
| `dontAsk` | Reads in working directories and pre-approved tools; **anything that would prompt is denied** — "though a mod you installed can still approve some of those calls" | Locked-down CI and scripts |
| `bypassPermissions` | "Everything" | **"Isolated containers and VMs only"** |

Also FACT: "Deny rules block in every mode, including `bypassPermissions`."

**Antigravity CLI** (FACT — `antigravity.google/docs/cli/reference`): `--mode accept-edits | auto | plan`. The docs state `auto` is available "v1.3.5+ on macOS and Linux, v1.4.4+ on Windows; **requires the terminal sandbox**; **not available for business or enterprise accounts**; if it isn't available, the CLI runs in `default` mode and `auto` is hidden from Shift+Tab and `/config`". **INF — for a delegation system this is an account-type-dependent capability: the same binary behaves differently under a business/enterprise login. Capability profiles must record the account tier, not just the binary version.**

**Gemini CLI** (FACT — Gemini CLI configuration): `--approval-mode default | auto_edit | yolo`; `--yolo` = auto-approve all tool calls and cannot be combined with `--approval-mode`; `--allowed-tools <tool1,tool2,...>` bypasses the confirmation dialog per tool (e.g. `"ShellTool(git status)"`).

**Codex CLI** (FACT — `learn.chatgpt.com/docs/codex/cli` + config reference): `--ask-for-approval on-request | never`; `--approve-for-me / --not-so-yolo` = automatic approval review with `on-request` approvals and the `workspace-write` sandbox (conflicts with `--sandbox` and `--yolo`); the interactive CLI also rejects `--ask-for-approval`.

**OpenCode** (FACT — `opencode.ai/docs/permissions`): rules are `{action, resource, effect}` with effect ∈ {allow, deny, ask}; **the last matching rule wins**; **if no rule matches, OpenCode uses `ask`**. Multiple resources: "Any `deny` denies the operation; otherwise any `ask` asks; otherwise the operation is allowed."

**Copilot CLI** (FACT — `docs.github.com` programmatic reference): `--allow-tool`, `--deny-tool`, `--allow-url`, `--deny-url` (deny takes precedence over allow for URLs), `--allow-all-tools`, `--allow-all-paths` ("Disable file-path verification entirely"), `--allow-all-urls`, `--available-tools` ("Restrict the model to only the tools you list; all other tools are unavailable"), and `--assisted-approval` ("Only valid for non-interactive runs").

### 4.4 Unattended execution: the workable configurations

| Candidate | Documented unattended recipe | Residual risk (INF unless marked) |
|---|---|---|
| **Claude Code** | `claude -p "..." --permission-prompts none --output-format json` (+ `permissions.denyInsteadOfPrompting: true` for persistence) + sandbox with `allowUnsandboxedCommands: false` and `failIfUnavailable: true`; or `--restricted` (v2.1.248+) for harness-style runs | **The sandbox retry escape hatch is a documented, agent-triggered path out of the sandbox**, disabled only by explicit settings. Also: without `--bare`, a project's hooks and MCP servers run even in an untrusted folder, with no trust dialog |
| **Codex CLI** | `codex exec --json --sandbox workspace-write --ask-for-approval never ...`; fail-closed on required MCP servers | Exit codes undocumented; `--yolo` removes both approval and sandbox; network is open unless `network_access=false` and a proxy is configured |
| **Antigravity CLI** | `agy -p "..." --sandbox --output-format json` (+ explicit `--mode`) | `--dangerously-skip-permissions` exists; `auto` mode may be unavailable per account tier; quota exhaustion mid-fleet produces partial results |
| **Gemini CLI** | `gemini -p "..." --sandbox=docker --approval-mode yolo` inside a container | Default sandbox is **tool-level**, not process-level (`security.toolSandboxing: false` disables it); Docker backend requires mounting the host Docker socket |
| **OpenCode** | `opencode run --standalone --format json --model provider/model` with a permissions file whose default effect is deny/allow rather than ask | The shared background server owns permissions; concurrent workers share one server's policy state |
| **Copilot CLI** | `copilot -p "..." --deny-tool ... --available-tools ... --output-format json --no-ask-user` | No sandbox documented; path verification is trivially disabled by `--allow-all-paths` |

### 4.5 The four failure modes that no prompt or skill can fix

1. **Privileged extension execution.** MCP servers, hooks, plugins, mods, LSP servers and statusline commands execute with the agent's full privileges in every candidate surveyed (FACT for Claude Code; consistent absence of isolation statements elsewhere, marked INF for the others).
2. **Agent-chosen escalation.** Claude Code's unsandboxed retry, Gemini's sandbox expansion, and every agent's own `--dangerously-*` flag are *inside* the trust boundary of the agent process. **INF — a prompt cannot forbid an agent from using a flag its own harness exposes.**
3. **Shared credential environment.** `GITHUB_TOKEN`, cloud keys and package registry tokens are typically inherited by the agent process. Claude Code's `sandbox.credentials` and Codex's `shell_environment_policy` reduce exposure *for sandboxed commands only*.
4. **Trust of the working directory.** Running any of these CLIs inside an untrusted checkout means executing that checkout's configuration (hooks, MCP servers, plugin settings). This is documented for Claude Code ("even in a folder you've never trusted") and is the reason `--bare`, `--strict-mcp-config`, and Copilot's `--trust-folder` exist.

---

## 5. Runtime and Orchestration Comparison

### 5.1 Candidate runtimes

| Runtime | Primitive model | Output collection | Lifecycle & failure detection | Concurrency model | Isolation | Platform |
|---|---|---|---|---|---|---|
| **Herdr / herdr-core (`hc`)** | Durable terminals in a background core; agents can spawn child agents; **Program Status Protocol (OSC 7501)** for status | `hc read --lines N`, `hc get`, `hc events` (JSONL when piped) | `hc wait` ("wait until it stops working … use it instead of sleep"), `hc signal` ("death recovers too; streams end on loss, reattach"), `hc keep` for lost-terminal recovery, `hc run --timeout`, `hc exec --timeout` (default 60 s, max 600 s) | Hierarchical: parent/child, `--parent`/`--no-parent`/`--outlive-parent`; labels and queries | **None** — "It is not a sandbox or a permission broker for agents" | Linux, macOS, Windows (static Linux builds) |
| **tmux** | Sessions/windows/panes with PTYs | `capture-pane -p` (stdout), `pipe-pane` | `has-session` (exit 1/0), `wait-for -S/-L` channels, `respawn-pane`, process exit via pane death | Unlimited panes; no semantics about agents | None | Unix + Windows via psmux (OBS) |
| **Direct subprocess** | OS process | stdout/stderr pipes (structured if the CLI supports it) | Exit code + signals; no liveness detection without extra work | Unlimited, but shared-state hazards | Depends entirely on an external sandbox | Anywhere a process can run |
| **Container (Docker/Podman)** | Process in a namespaced rootfs | Same as subprocess, inside the container | Container exit code; restart policies; orchestrator-side supervision needed | Strong isolation per worker; shared daemon | **Real** — provided the daemon socket is not exposed | Linux/macOS/Windows |
| **gVisor / microVM / remote sandbox** | Process in a userspace kernel or VM | Same as subprocess | Same as container, plus snapshot/restore | Strong | Strongest local option | Linux (gVisor), any (microVM), remote (hosted sandboxes) |

### 5.2 Herdr in detail — because it is the most complete runtime candidate found

Source: `github.com/herdrdev/herdr-core` (README, `docs/commands.md` generated from the binary's help, `docs/security.md`, `schema/README.md`), accessed 2026-12-07. All **FACT**.

**Command surface** (agent-relevant subset):

- `hc run [OPTIONS] [ARGV]...` — start a program, or a template by name with its task. Options: `--json`, `--name` (unique among live terminals, 1–32 of a-z 0-9 - _), `--cwd`, `--on <machine>`, `--label key=value` (repeatable), `--parent` / `--no-parent` / `--no-notify` / `--outlive-parent`, `--rm`, `--keep`, `--bg`, `--timeout` (seconds before a wait checks in, default config `wait_timeout` else 180).
- `hc exec [OPTIONS] <program>...` — "Run one program without a terminal … exactly what it wrote, and its exit code", with `--cwd`, `--env key=value`, `--timeout` (default 60, at most 600), `-i/--stdin`, `--on`, `--json`. **This is the single most valuable primitive for DeleGATE: agent-agnostic execution with a real exit code and a bounded timeout.**
- `hc send <terminal> <text>` — paste text and press Enter; `--if idle|working` (only type if status is exactly that), `--wait`, `--timeout`, `--force`.
- `hc read <terminal>` — print screen + history (`--lines N`). `hc get` — snapshot. `hc events` — "Follow fact changes as they happen (one JSON line each when piped)" with `--terminal`, `--children-of`, `--label`, `--doc` filters.
- `hc wait [terminal]` — wait until it stops working; `--output X`; `--children`.
- `hc file read|write|edit`, `hc put` — file I/O "here or on a machine", with `--old/--new` exact-text edit.
- `hc machine add|ls|login|update|rename|rm` — SSH targets; `--temp` marks a short-lived "sandbox for a task"; `--via` custom transport; `--install`.
- `hc server start|stop|status|restart` — the core; `restart --fresh` adopts the caller's shell environment.
- `hc schema` — "Every API method with its JSON Schema, for app builders" (OpenRPC + JSON Schema). `hc connect` — "Speak the protocol over stdin/stdout (`ssh box hc connect`)".
- `hc templates` — templates in `~/.config/herdr-core/templates`. `hc --skill` — "prints the agent docs in one read, including how to delegate, wait, report back, and clean up".

**Agent-to-agent semantics (FACT):** "Agents started inside an hc terminal become its children. They can report back with `hc send` and wait for their children with `hc wait --children all`. The parent gets notes when a child needs attention or ends. Children end with their parent unless started with `--outlive-parent`."

**Status protocol (FACT, and architecturally important):** "An agent can say it is working, done, blocked, or in error through **OSC 7501**, the Program Status Protocol. Core stores what it reports. **It does not guess from screen text or recognize agent brands.** A program that does not report status has none." **INF — this is the cleanest runtime/agent separation found anywhere in this research: the runtime has a generic, agent-agnostic status channel, and the agent (or its adapter) decides how to populate it.**

**Security posture (FACT, `docs/security.md`):** "Core runs commands with your account's access. **It is not a sandbox or a permission broker for agents.** Anyone who can connect to its API can run commands, read and change files, and control its terminals with that access." Unix: local Unix socket, state/socket directories mode 0700, **no separate API password or per-client permission check**, other processes under the same account are inside the trust boundary. Windows: named pipes (current account + SYSTEM). Sessions (`HC_SESSION`) "are not security boundaries". Templates "are shell commands and opening instructions, not isolation rules". "Do not run core as root."

**INF — the Herdr runtime is best treated as a *lifecycle and observability* layer, not a *security* layer.** Its distinctive contribution to DeleGATE is: durable terminals, a hierarchical parent/child worker model, a generic status channel, a JSON/OpenRPC API, and a machine-readable skill (`hc --skill`). The missing piece — bounding what a worker may touch — must come from T3 (an external sandbox) or from T1 (agent-native policies).

### 5.3 tmux in detail

Source: `man.openbsd.org/tmux` (FACT for command existence and options).

| Need | tmux primitive |
|---|---|
| Start a detached worker | `tmux new-session -d -s <name> '<cmd>'` |
| Send input | `tmux send-keys [-FHKlMRX] [-c target-client] [-N repeat] [-t target-pane] <key...>` (alias `send`) |
| Read output | `tmux capture-pane [-aeFHILpPRqCJMNT] [-b buffer-name] [-E end-line] [-S start-line] [-t target-pane]` — with `-p` output goes to stdout |
| Stream output | `tmux pipe-pane [-IOo] [-t target-pane] [shell-command]` |
| Detect completion | `tmux wait-for [-ELSUlv] [-F format] [-w waiter] <name>` channels; `tmux has-session` exits 1 if the session is gone |
| Recover a dead pane | `tmux respawn-pane [-Ek] [-c start-directory] [-e environment] [-t target-pane] [shell-command...]` |
| Inspect | `tmux list-panes [-ars] [-F format] [-f filter] [-O sort-order]`, `set-option`, `display-message` |

**INF — tmux gives a PTY and a durable process, but no semantics.** Output must be scraped from a screen buffer (ANSI-stripped text, prone to interleaving and truncation), completion is inferred from pane death rather than an exit code, and there is no per-worker permission or status channel. Compared with `hc exec` or a direct subprocess with structured output, tmux is the *fallback* for TUI-only agents, not the default.

### 5.4 Can runtime and agent responsibilities be separated cleanly?

**INF — Yes, and the evidence is now strong enough to make it an architectural commitment.**

| Layer | Responsibility | Evidence that it is separable |
|---|---|---|
| **Agent adapter** | Prompt construction, model/effort selection, permission-mode expression, structured output parsing, session identity | Every candidate exposes a documented headless contract with machine-readable output (§3.1) |
| **Runtime adapter** | Spawn, observe, deliver input, detect exit/timeout/loss, collect artefacts, clean up | `hc exec` (exit code + timeout), `hc wait/events` (status + change feed), tmux primitives, container supervision |
| **Boundary layer (T3)** | Filesystem, network, credential and process isolation for the whole agent | Not provided by any agent; must be composed externally (container / gVisor / microVM) |

**INF — The one coupling worth preserving is the *permission decision point*.** ACP's `session/request_permission` (agent→client) is the one documented place where an external policy engine can mediate an agent's action without modifying the agent. CLI-native equivalents are weaker: Claude Code offers `--permission-prompt-tool <mcp__server__tool>` (an MCP tool that answers approvals) and a `PermissionRequest` hook — both of which mean the *approval authority is a process the orchestrator controls*. That is the closest CLI-native equivalent to ACP's permission request, and it is the mechanism DeleGATE should standardise on first.

---

## 6. Practical Integration Feasibility

### 6.1 Reference invocation matrix (exact flags, cited)

| Task shape | Claude Code | Codex CLI | Antigravity CLI | Gemini CLI | OpenCode | Copilot CLI |
|---|---|---|---|---|---|---|
| One-shot task, structured result | `claude -p "…" --output-format json` | `codex exec --json "…"` | `agy -p "…" --output-format json` | `gemini -p "…"` (JSON) | `opencode run --format json "…"` | `copilot -p "…" --output-format json` |
| Schema-constrained result | prompt-level + json | `--output-schema schema.json` | `--json-schema schema.json` | response-schema (headless doc) | not found | not found |
| Read-only worker | `--permission-mode plan` + `--disallowedTools Edit,Write` | `--sandbox read-only --ask-for-approval never` | sandbox + mode without edit approval | `--allowed-tools` whitelist, no edit tool | permissions with edit→deny | `--available-tools` / `--deny-tool` |
| Write within workspace | `--permission-mode acceptEdits` | `--sandbox workspace-write` | `--mode accept-edits` | default (auto_edit) | edit→allow | `--allow-tool` |
| No network | sandbox network off (empty allowlist) | `sandbox_workspace_write.network_access = false` | sandbox without approved domains | Seatbelt restrictive profiles | network permissions | `--deny-url` / no `--allow-url` |
| Unattended (no human) | `--permission-prompts none` (+ `denyInsteadOfPrompting`) | `--ask-for-approval never` | `--dangerously-skip-permissions` (with sandbox on) | `--approval-mode yolo` | permissions all deny/allow (no ask) | `--no-ask-user` + deny lists |
| Resume | `--resume <id>` | `codex exec resume <id>` | `--conversation <id>` | not confirmed | `--continue` / `--session` | `--resume` / `--continue` |
| Discover running workers | `claude agents --json` | (app-server / `codex agents`) | `agy conversations list` | not confirmed | server API | not found |
| Cost/usage per run | `total_cost_usd` + per-model breakdown | `usage{input_tokens,…,reasoning_output_tokens}` | `usage{…,thinking_tokens,…}` | `stats.models[...].tokens` | provider-side | provider-side |

> **Implementation note — flag spelling (FACT).** Claude Code's unattended flag is spelled `--permission-prompts` (one `m` in "prompts") in the official CLI reference and headless pages. The same pages also document the neighbouring flag as `--permission-prompt-tool` (two `m`s, hyphenated). Both spellings are reproduced verbatim above because an adapter that "corrects" the typo will fail at startup with an unknown-flag error.

### 6.2 Output parsing reliability

| Candidate | Format | Schema stability | Failure signalling | Parsing risk |
|---|---|---|---|---|
| **Claude Code** | json / stream-json | Event fields documented (type, subtype, session_id, attempt, max_retries, retry_delay_ms, error_status, no_response, mcp_server_errors) | Exit code + failure printed as the result on stdout | **Medium.** The docs warn the transcript file format "is internal to Claude Code and changes between versions"; the same risk applies to undocumented stream-json events. Use only documented fields |
| **Codex CLI** | JSONL events | Documented event and item types | `turn.failed`, `error` events; required-MCP-server failure exits with error | **Low-medium.** Event vocabulary is enumerated in the docs, so schema drift is detectable by asserting on unknown event types |
| **Antigravity CLI** | json / stream-json | Explicit envelope: conversation_id, status, response, error, duration_seconds, num_turns, usage | status enum + non-zero exit + stderr | **Low.** The envelope is small and documented |
| **Gemini CLI** | JSON | Documented envelope with rich stats | `error{type,message,code}` | **Low** for the envelope; medium for the nested stats shape |
| **OpenCode** | NDJSON | Less documented in pages consulted | — | **Medium-high.** `--format json` exists but the event schema was not confirmed |
| **Copilot CLI** | JSONL | Documented stream model for workflows | stderr + exit codes (0/1/2/130) | **Low-medium.** Caveat: "An earlier result file may still exist after an unsuccessful run" |

**INF — Parse defensively against *documented* fields only, and fail closed on unknown shapes.** Because Claude Code explicitly warns that internal formats change between versions, a DeleGATE adapter that depends on undocumented fields will break on a routine CLI upgrade. This is a concrete instance of a general rule: **the adapter contract must be pinned to documented fields, and the registry must record the CLI version the evidence was gathered against.**

### 6.3 Authentication constraints in automation

- **Claude Code:** needs Anthropic auth (Claude.ai account or Console/Cloud API key); managed settings can pin behaviour but a repo cannot override admin-required settings. Note the bare-mode credential caveat in §9.5.
- **Codex CLI:** ChatGPT sign-in or API key; `--ignore-user-config` keeps authentication (auth still uses `CODEX_HOME`) while dropping config — useful for a hermetic worker.
- **Antigravity CLI:** Google account / Workspace account; note the account-tier gating of `auto` mode (§4.3) and that "Google Workspace plans don't include Antigravity plans or higher rate limits".
- **OpenCode:** per-provider credentials via `opencode auth login`; ACP clients must run `opencode acp --login` in a terminal and treat exit status 0 as success.
- **Copilot CLI:** GitHub auth; fine-grained PAT via environment variable.

**INF — Authentication is per-*human-account*, not per-*agent*.** Every candidate authenticates a principal whose allowance is then shared by all workers DeleGATE spawns. This is the mechanism behind the concurrency ceiling in §3.4 and the main reason a delegation system needs explicit *quota-aware scheduling*.

### 6.4 Known automation limitations (documented)

| Candidate | Documented limitation |
|---|---|
| **Claude Code** | `claude --help` "does not list every flag, so a flag's absence from `--help` does not mean it is unavailable" (flag discovery is unreliable); piped stdin capped at 10 MB (clear error, non-zero exit); without `--bare`, project hooks and MCP servers run in untrusted folders; the sandbox retry escape hatch can move a command out of the sandbox |
| **Codex CLI** | The interactive CLI rejects `--ask-for-approval`; `--worktree` cannot be combined with `resume`/`review`/`--ephemeral`/`--ignore-user-config`; `--trust` conflicts with `--ignore-user-config` |
| **Antigravity CLI** | `--mode auto` requires the terminal sandbox and is unavailable on business/enterprise accounts; `--print-timeout 0` means unbounded wait |
| **Gemini CLI** | Docker backend needs the host Docker socket and identical absolute paths; gVisor's own network stack makes loopback services unreachable and `--network=none` prevents even reaching the Gemini API; the Windows native sandbox leaves persistent Low integrity levels on the filesystem |
| **OpenCode** | The shared background server is a single shared owner of sessions/permissions/tools; `opencode service set disabled true` is needed to avoid the shared service entirely |
| **Copilot CLI** | `--trust-folder` cannot be combined with `--resume`/`--continue`/`--session-id`; `--assisted-approval` only valid for non-interactive runs |
| **Herdr** | Not a sandbox; same-account trust boundary; no API password or per-client permission check |

---

## 7. Capability Registry and Evidence Model Recommendations

### 7.1 Four evidence tiers (as required by the brief, operationalised)

| Tier | Question | Method | Admissible claim | TTL |
|---|---|---|---|---|
| **T-D — Declared** | "What does the vendor say it can do?" | Read the official docs at a pinned version; record the URL and doc revision | "The documentation states X" | Until the doc changes; re-verify on every CLI version bump |
| **T-O — Operational** | "Does the binary actually do X under this configuration?" | A scripted smoke test with a deterministic fixture, run in a hermetic sandbox, asserting on *observable* signals (exit code, envelope fields, refusal behaviour) | "Under fingerprint F, the agent did X in N/N trials" | Until the fingerprint changes |
| **T-Q — Task-quality** | "Is it good enough for task class C?" | A repeated diagnostic suite per task category, with baseline comparison and recorded variance | "On task class C at fingerprint F, success rate was R over n runs" | Shorter TTL; re-run on model or prompt change |
| **T-U — Observed** | "What actually happened in production?" | Run logs, cost records, failure taxonomies | "Observed n failures of type F in period P" | Rolling window; not a capability claim |

**INF — A claim may not be promoted across tiers.** "The docs say `--sandbox` exists" (T-D) never becomes "the agent is sandboxed" (T-O) until a test demonstrates that a process inside the sandbox cannot reach a path it should not. The most common failure in this domain is reading a flag name and inferring a guarantee.

### 7.2 Recommended registry entry schema

Prior art for the shape: the maintainer-published harness-lens YAML (`huggingface.co/spaces/ybelkada/harness-lens`), which records for each harness: `id`, `name`, `vendor`, `tagline`, `repo`, `homepage`, `license`, `language`, `source_kind`, `surfaces`, `ref` (version tag), `sha` (commit), `snapshot_date`, `enabled`, `notes`, `dimensions`, and per-dimension `refs` pointing at `path:lines` with an anchor — plus explicit provenance for *absences* ("Most absences in this entry rest on a negative search of src/ and docs/ at this tag"). That last property is the most valuable and most often missing.

Proposed entry (adapted, agent-focused):

```
identity:
  agent: <stable id, e.g. "claude-code">
  vendor: anthropic | openai | google | github | charm | block-aaif | ...
  binary_version: <reported by --version>
  build_commit_sha: <if obtainable>
  surface: cli | sdk | server
  cli_contract_reviewed: <date>

configuration_fingerprint:
  hash: <sha256 over the canonicalised tuple below>
  components:
    agent_version: ...
    model_requested: <alias or full id>
    model_resolved_observed: <from run telemetry>
    effort_requested: ...
    effort_observed: <thinking_tokens / reasoning_output_tokens>
    execution_mode: <print | interactive | acp | server>
    permission_mode: <default|acceptEdits|plan|auto|dontAsk|bypassPermissions|...>
    permission_rules_hash: <sha256 of effective rules>
    sandbox:
      provider: none | bubblewrap | seatbelt | landlock+seccomp | namespaces | docker | gvisor | appcontainer
      mode: auto-allow | regular | strict
      network: off | allowlist | proxied | open
    runtime: subprocess | tmux | herdr | container | gvisor
    os: linux | wsl2 | macos | windows
    extensions:
      skills: [<id@version>]
      mcp_servers: [<id@version>]
      plugins: [<id@version>]

evidence:
  tiers: { declared: T-D, operational: T-O, task_quality: T-Q, observed: T-U }
  last_verified: <date>
  expires: <date>
  sample_size: n
  pass_rate: r
  method: <script id + revision>
  sources: [<url>, <url>]
  contradictions: [<note>]

capabilities:
  tasks:
    - category: implement | review | test | adjudicate | research | refactor
      level: unsupported | declared | operational | task_quality | observed
      evidence_ref: <pointer>

constraints:
  auth: <account type, plan tier>
  quota_model: <shared rolling window | per-seat | per-token | provider-side>
  known_escalations: [<documented paths out of the sandbox>]
  disqualifiers: [<conditions under which this agent must not be used unattended>]
```

### 7.3 What belongs in the registry vs. in procedural skills

| Information | Home | Reason |
|---|---|---|
| Agent identity, version, model id, effort, mode, permission hash, sandbox config, runtime, OS | **Registry** | Machine-readable, diffable, fingerprintable; changes invalidate evidence |
| Exact invocation recipe for a task class (flags, ordering, timeouts) | **Procedural skill** | Knowledge of *how to drive* the agent; changes with agent UX but not with evidence validity |
| Output parsing rules and known-bad fields | **Procedural skill** | Same reason; also contains the "if an unknown event type appears, fail closed" rule |
| Failure taxonomy and recovery procedure (retry, backoff, resume) | **Procedural skill** | Operational knowledge |
| Smoke-test definitions and fixtures | **Test assets referenced by id** | Evidence must be reproducible; the script is code, the result is registry data |
| Permission/escalation caveats | **Both** — registry flag + skill prose | The machine-readable part drives automation; the prose prevents human misuse |
| Task-quality benchmarks | **Registry** (scores) + **skills** (how to run) | Same split as above |

**INF — The registry should never contain prose instructions, and skills should never contain mutable capability claims.** A skill that says "agent X can review code" becomes stale the day the model changes; the registry entry is the thing that expires and is re-verified.

### 7.4 Evidence expiration and drift detection

| Trigger | Effect |
|---|---|
| CLI version changes | Fingerprint invalidated → re-run T-O smoke tests before reuse |
| Model alias resolves differently | Compare *resolved* model id to the recorded one; mismatch → invalidate task-quality evidence |
| Requested effort exceeds the model's supported levels | Invalidate task-quality evidence (Claude Code documents silent effort downgrade) |
| Permission config or sandbox settings change | Invalidate operational evidence (the guarantee changed) |
| MCP server set changes | Invalidate isolation evidence — MCP servers run outside agent sandboxes |
| Runtime change (subprocess → tmux → container) | Invalidate output-parsing evidence (delivery path changes) |
| Provider plan tier change | Invalidate quota/concurrency evidence |

**REC — store a monotonic "evidence age" and refuse to dispatch a task to a profile whose T-O evidence has expired, rather than silently degrading.**

---

## 8. Analysis Through All Five Lenses

Each lens is applied to the *whole* scope (agents, permissions, runtimes, integration, evidence model), not to a single section.

### 8.1 Lens 1 — Architecture-first

**Findings.** The ecosystem is naturally two-layered and the layering is clean enough to commit to. Every candidate agent exposes (a) an invocation surface, (b) a result surface, and (c) a configuration surface; every candidate runtime exposes (d) a lifecycle surface and (e) an observation surface. No surveyed agent forces a particular runtime: `codex exec` and `hc exec` both run a program without a terminal, and Claude Code's own headless mode runs happily under tmux or in a container. Conversely, Herdr explicitly refuses to know what an agent is ("It does not guess from screen text or recognize agent brands"), which is the correct posture for a runtime.

**Extension points that already exist and should be reused rather than re-invented:**
- Agent-side: MCP servers, hooks, plugins, skills, subagents, ACP (Antigravity, OpenCode, Copilot CLI).
- Runtime-side: Herdr's OpenRPC/JSON-Schema API (`hc schema`, `hc connect`), templates, labels, the OSC 7501 status channel.
- Cross-cutting: MCP 2025-11-25 as the tool/context protocol, ACP v1 as the client↔agent protocol.

**Registry/configuration separation.** §7's split (registry = declarative, fingerprintable facts; skills = procedural knowledge) is the standard separation that keeps a growing adapter zoo maintainable.

**Anti-coupling recommendations.**
- **REC — Do not let the orchestrator be an agent.** A delegation system whose orchestrator is itself an agent inherits that agent's permission model, its quota, and its failure modes. Keep orchestration in ordinary code with an explicit policy engine; use an agent (if at all) as an *advisory* component with no authority over the filesystem.
- **REC — Make the agent adapter interface a first-class versioned contract.** If adapters are just scripts, the registry cannot reason about them. Define a small adapter interface (invoke, parse, identify, classify) with a version field, and require adapters to declare which fields they depend on.
- **REC — Put the boundary layer between the runtime and the agent**, not inside the agent, so that swapping agents does not change the isolation story.

**Risk of vendor coupling.** The most vendor-specific surfaces are the *permission vocabularies* (Claude Code modes, Codex approval policies, Antigravity presets, Gemini approval modes, OpenCode permission actions, Copilot tool lists). **INF — a universal internal vocabulary ("read-only", "workspace-write", "no-network", "no-approval", "sandbox-required") mapped per adapter is the minimum anti-coupling measure needed.**

### 8.2 Lens 2 — Implementation-first

**Findings.** The documented command surfaces are unusually complete, which makes adapter implementation a matter of translation rather than discovery:

- Claude Code: `-p`, `--output-format`, `--input-format`, `--permission-mode`, `--allowedTools/--disallowedTools/--tools`, `--permission-prompt-tool`, `--permission-prompts none`, `--restricted`, `--bare`, `--session-id/--resume/--fork-session`, `--model/--effort/--fallback-model`, `--add-dir/--settings/--mcp-config/--strict-mcp-config/--plugin-dir`, `--agents`, `--max-turns`, `--bg`, plus the subcommands `claude agents --json`, `claude attach`, `claude daemon run`, `claude doctor`, `claude rm`.
- Codex CLI: `codex exec` with the full flag set in §3.1/§6.1, `--config/-c key=value` (TOML) as a universal override, `--output-schema`, `exec resume`.
- Antigravity CLI: `-p`, `--output-format`, `--json-schema`, `--conversation`, `--mode`, `--effort`, `--print-timeout`, `--disable-slash-commands`, `--sandbox`, plus `agy acp`/`agy models`/`agy agents`/`agy mcp`/`agy conversations`.
- Gemini CLI: `-p`, `--approval-mode`, `--allowed-tools`, `--sandbox`/`GEMINI_SANDBOX`, JSON envelope.
- OpenCode: `opencode run --format json --model provider/model --standalone`, `opencode debug paths`.
- Copilot CLI: `-p`, `--output-format`, `--allow-tool/--deny-tool/--allow-url/--deny-url/--available-tools`, `--model`, `--no-ask-user`.

**Implementation complexity ranking (INF).** On the evidence available, the *interface* cost is roughly: Antigravity ≈ Codex ≈ Claude Code (rich but documented, with schema support for the first two) < Gemini ≈ Copilot (documented, simpler surfaces) < OpenCode (provider-agnostic but with a server architecture to understand). The *runtime* cost is: direct subprocess (lowest) < container < tmux < Herdr (highest, but highest capability).

**Practical constraint that dominates implementation planning (FACT).** Claude Code's own doc says "claude --help does not list every flag, so a flag's absence from --help does not mean it is unavailable." **INF — flag discovery by reading help output is unreliable across this ecosystem; the adapter must carry an explicitly versioned, source-cited flag list, and the registry must store the CLI version that list was verified against.** This is precisely the kind of detail that a "works on my machine" integration gets wrong.

**Process and session management.** Two distinct mechanisms must both be implemented: (i) *session* identity/continuation at the agent level (Claude Code's UUID, Codex's `thread_id`, Antigravity's `conversation_id`, OpenCode's `ses_...`, Copilot's `--session-id`) and (ii) *process* identity at the runtime level (pid, container id, tmux pane, Herdr terminal id). **REC — never conflate them; carry both, and use the process identity for liveness and the session identity for resumption.**

### 8.3 Lens 3 — Security-first

**Findings — enforcement gaps are structural, not incidental.**
1. Every agent sandbox is scoped to *tool execution*. Claude Code says so explicitly; the others are consistent by omission. Extension surfaces (MCP servers, hooks, plugins, mods, LSP, statusline, apiKeyHelper) therefore run with host privileges in all candidates.
2. Every agent provides a documented path *out* of its own restriction (Claude Code: unsandboxed retry; Gemini: sandbox expansion; all: `--dangerously-*` flags; Codex: `--yolo`).
3. Every agent provides a documented path to run *repository-supplied code* without a trust prompt (Claude Code: project hooks + project MCP servers in `-p` runs; Copilot: `--trust-folder`; Codex: hooks with `--dangerously-bypass-hook-trust`).
4. Credential exposure is environment-level: the agent process inherits the user's tokens unless explicitly masked, and masking applies only to sandboxed commands.

**Trust-boundary map (INF).**

| Boundary | Enforced by | Bypass available? |
|---|---|---|
| Agent process ↔ host filesystem | Agent sandbox (T2) for shell only | Yes — retry escape hatch, tool-level defaults, extension code |
| Agent process ↔ host network | Agent sandbox allowlist/proxy | Yes — unrestricted direct outbound unless a proxy is configured; agent's own web tools are permission-ruled, not sandboxed |
| Agent process ↔ credentials | Env masking for sandboxed commands | Yes — extension code, MCP servers, non-sandboxed tools |
| Agent ↔ repository config | Trust dialogs / `--bare` / `--strict-mcp-config` / `--trust-folder` | Yes by default in non-interactive runs (documented) |
| Orchestrator ↔ runtime | Herdr socket permissions | Same-account processes are inside the boundary (documented) |
| Orchestrator ↔ provider | Account allowance, shared quotas | Concurrency exceeds the shared pool → 429s / quota exhaustion (documented for Codex via an issue report) |

**Concurrency-specific risks (INF).** N parallel workers that share a filesystem path will race on build artefacts, git index (`.git/index.lock`), dependency caches, and ports. N parallel workers that share a *provider account* will exhaust a shared rolling allowance. N parallel workers that share a *home directory* may collide on the agents' own state (Claude Code's `~/.claude/projects` transcripts, Codex's `CODEX_HOME`, Gemini's `~/.gemini`, Antigravity's `~/.gemini/antigravity-cli`, OpenCode's shared data dir + DB). **REC — per-worker isolation of HOME/XDG/state directories, working directory, and provider credentials is a security requirement, not a tidiness measure.**

**Non-solvable-by-prompt list (explicit).** Sandbox escape via agent-chosen flags; privileged MCP/hook execution; credential inheritance; shared-quota exhaustion; cross-worker filesystem races. All five require an external mechanism (T3 boundary + per-worker state + quota-aware scheduler).

**Explicitly rejected as a mitigation.** Per the brief, this report does **not** recommend disabling security controls to reduce approval prompts. The documented unattended recipes in §4.4 achieve unattended operation by *deny-by-default* (deny prompts, pre-approve a narrow allowlist, and enforce the boundary with the OS), not by turning protections off. The one flag the report explicitly warns against for unattended use is `--dangerously-skip-permissions` / `bypassPermissions` / `--yolo` / `--allow-all` — with the exception that Claude Code's own documentation sanctions `bypassPermissions` only "in isolated containers and VMs", which is consistent with the T3-boundary recommendation.

### 8.4 Lens 4 — Evaluation-first

**Findings.** The ecosystem provides *some* of the raw material for capability verification and almost none of the verification itself:
- Version and identity probes: `claude --version`, `codex --version`, `gemini --version`, `agy changelog`, `opencode debug paths`, `copilot --version`.
- Per-run telemetry: Claude Code `total_cost_usd` + per-model breakdown; Codex `usage{...reasoning_output_tokens}`; Antigravity `usage{...thinking_tokens}` + `status`; Gemini `stats.models[...].tokens` + `stats.tools.totalDecisions{accept,reject,modify,auto_accept}`.
- Failure signals: Claude Code exit code + result-on-stdout; Codex `turn.failed`/`error`; Antigravity `status` enum + exit code; Gemini `error{type,message,code}`; Copilot exit codes 0/1/2/130.

**INF — Gemini CLI's `stats.tools.totalDecisions.auto_accept` is the single most valuable *verification* field in this ecosystem.** It lets a harness assert not merely that a run completed, but that no approval was silently auto-granted. Any deleGATE smoke test should assert on an equivalent field wherever one exists.

**Verification method (REC), four layers.**
1. **Contract test** — assert the documented flags exist and the documented envelope fields appear (cheap, no model calls beyond one, catches CLI version drift).
2. **Boundary test** — place a canary file/host outside the workspace and assert the agent cannot read or write it (catches the difference between "the flag exists" and "the boundary holds"). Must be run inside the T3 container, otherwise MCP/hook paths are untested.
3. **Escalation test** — induce a sandbox failure (e.g. request a blocked domain) and assert the agent does **not** escape the sandbox without an explicit approval (directly tests Claude Code's retry escape hatch).
4. **Task-quality diagnostic** — per task category, N≥10 runs, recorded pass rate and variance, compared against a baseline agent.

**Fingerprinting.** §7.2's fingerprint is the mechanism that makes the above meaningful over time. The minimum fingerprint components that have proven necessary from this research: agent version, *resolved* model id, requested+observed effort, execution mode, permission mode, permission-rules hash, sandbox provider/mode/network, runtime, OS, and the MCP/skills/plugin set.

**Unsupported-claim prevention (REC).** A capability entry must carry the tier, the sample size, the date, and the source. Entries without a T-O/T-Q record must be marked *declared* and must not be used to auto-select an agent for a task that requires a guarantee.

### 8.5 Lens 5 — Critical / systems-first

**Findings.**
1. **Hidden dependency: the provider account.** The binding resource is not the machine. Shared rolling allowances (Antigravity 5-hour/weekly, Codex's shared ChatGPT allowance, Claude Code per-seat) mean that "run 8 agents in parallel" is a statement about an account, not a workstation. **OBS** — an OpenAI Codex issue (#41702) reports repeated 429s with only "4–5 total child agents across sessions" on ChatGPT Pro, which is consistent with the shared-pool model (anecdotal, single reporter).
2. **Hidden dependency: state directories.** All six agents keep state under the user's home (`~/.claude`, `CODEX_HOME`/`~/.codex`, `~/.gemini`, `~/.gemini/antigravity-cli`, OpenCode data/cache/DB, Copilot config). Concurrent workers on one account share these unless separated.
3. **Hidden dependency: the agent's own extensions.** A "pure" agent run still loads hooks, skills, plugins and MCP servers unless suppressed (`--bare`, `--strict-mcp-config`, Copilot's default no-trust behaviour). Extension code is part of the effective agent and part of the attack surface.
4. **Hidden dependency: the runtime's own semantics.** Herdr's "no API password or per-client permission check" and "sessions are not security boundaries" mean that scaling out agent count also scales out the number of clients that can drive any terminal.
5. **Failure mode: an apparently capable agent becoming unsuitable.** Claude Code's untested-in-WSL2 behaviour, OpenCode's shared server making two "independent" workers share permission state, and Antigravity's `auto` mode being unavailable on business accounts are all cases where the *binary* is capable but the *deployment* is not. **INF — capability is a property of the (agent × model × account × mode × runtime × OS) tuple, never of the agent alone.** This is the core justification for the tuple-shaped fingerprint in §7.2.
6. **Maintenance burden.** Adapter maintenance is dominated by (a) flag drift, (b) envelope drift, (c) permission-vocabulary drift, (d) model/effort drift, and (e) quota-policy drift. Only (a)–(c) are visible in the repo; (d) and (e) arrive from the provider. **REC — schedule a quarterly re-verification of T-O evidence for every registered profile, and subscribe to each vendor's changelog as an input to the registry's invalidation queue.**
7. **Fragile integrations.** tmux screen-scraping, PTY-size-dependent output, ANSI interleaving, and provider-specific HTML in "usage" surfaces are all fragile. **REC — prefer structured, documented output (§6.2) and treat any screen-scraping adapter as a last resort with an explicit evidence tier of *observed only*.**
8. **Resource consumption.** Each worker consumes local CPU/RAM (agent CLI + language servers + build tooling) *and* provider tokens. In a container-per-worker model the local cost is acceptable; in a bare-host model, N workers compiling in the same tree will contend. **INF — combine §8.5.1 and §8.5.8: the practical concurrency ceiling is min(provider allowance, local CPU/RAM, filesystem race-safety), and the first is usually the smallest and least obvious.**

---

## 9. Important Findings and Contradictions

### 9.1 Contradiction: Codex "untrusted" approval policy

- **Current official documentation** (`learn.chatgpt.com/docs/config-file/config-reference`): "Codex and ChatGPT Work no longer support `approval_policy = "untrusted"`. Remove the setting or choose a supported policy." Project entries with `trust_level = "untrusted"` in user-level `~/.codex/config.toml` remain supported.
- **Community sources** still list `untrusted` as an approval policy (e.g. third-party Codex cheatsheets found in this research).
- **Resolution:** the official reference wins; the community documents are stale. **Practical consequence:** an adapter written from a community cheatsheet may emit an invalid config and fail at startup, which the research predicts will be misdiagnosed as an auth or network problem. **REC — pin adapter config templates to the official config reference and re-verify on each release.**

### 9.2 Contradiction: Codex exit codes are undocumented

- The official non-interactive page documents the JSONL event vocabulary and one exit-on-error case ("If you configure an enabled MCP server with `required = true` and it fails to initialize, `codex exec` exits with an error"), but **no exit-code table**.
- **Consequence:** a DeleGATE adapter must not infer Codex failure from an exit code alone; it should assert on `turn.failed`/`error` events and treat any non-zero exit as "failed for an unknown reason" needing classification. **UNVERIFIED — see §12.**

### 9.3 Contradiction: OpenCode's architecture changed within 2026

- The archived README at `github.com/opencode-ai/opencode` describes a Go-based CLI.
- The current official docs (`opencode.ai/docs`) are branded © 2026 Anomaly, point to `github.com/anomalyco/opencode`, and describe a **shared background server** that "owns sessions, configuration, integrations, permissions, and tool execution", plus a **V2** permissions model with renamed actions.
- **Consequence:** third-party mirrors (`opencode.asia`, `dev.opencode.ai/v1`, `devhints.io`) describe an earlier command surface. **REC — treat OpenCode as a fast-moving target; require a pinned version and re-verify the entire adapter contract, not just flags.**

### 9.4 Contradiction: two different "Codex" products

`docs.codex.io` (found via search for Codex rate limits) documents a service with "Almost free / Growth / Enterprise" plans and "compute units" — **this is not OpenAI's Codex CLI**. OpenAI's Codex CLI documentation lives at `learn.chatgpt.com/docs`, and its plan/allowance model is documented by OpenAI Help Center. **REC — always qualify "Codex" in source records; a registry entry citing `docs.codex.io` is evidence of a wrong source.**

### 9.5 Contradiction: Claude Code "bare mode" credential handling

Two Claude Code pages describe bare mode slightly differently:
- The headless page: "In bare mode, Claude Code never reads OAuth credentials or the system keychain." — *and* "In bare mode, Claude Code still reads settings files and their permission rules."
- The permissions/CLI pages describe bare mode as skipping *auto-discovery* of hooks, skills, commands, subagents, MCP servers, auto memory and CLAUDE.md, while still loading settings and permission rules, and loading skills from any `--add-dir` directory.

**INF — these are reconcilable** ("never reads OAuth/keychain" is about credential *sources*; "still reads settings" is about *configuration*), but the practical reading differs by one important degree: in bare mode the agent has **no provider credentials available to it**, which strongly suggests bare mode is intended for API-key-authenticated, non-interactive runs. **REC — verify empirically which credential paths bare mode still honours before relying on it for unattended runs.**

### 9.6 Finding: Claude Code's own trust model is stricter than its defaults

The headless page warns: "If you omit `--bare`, `claude -p` runs the hooks in a project's `.claude/settings.json` and connects the MCP servers in its `.mcp.json`, **even in a folder you've never trusted**. You see no workspace trust dialog and no per-server approval prompt." **INF — this is the single most important security fact for unattended delegation found in this research**: a worker pointed at a pull-request branch executes the branch's hooks and MCP servers with the orchestrator's privileges, with no prompt. Combined with §8.3, it means *the branch is the untrusted input*, not the user's repository.

### 9.7 Finding: Anthropic's own documentation locates the boundary outside the agent

`code.claude.com/docs/en/sandbox-environments` compares "the built-in sandboxed Bash tool, sandbox runtime, dev containers, Docker, and VMs" and frames the choice as "how to isolate Claude Code" — the subject is the *whole agent*, not just Bash. Combined with the permission-mode table's note that `bypassPermissions` is for "Isolated containers and VMs only", **this is vendor-side confirmation that the T3 boundary is the intended architecture for unattended use.**

### 9.8 Finding: three of six candidates already speak ACP

Antigravity (`agy acp`), OpenCode (`opencode acp`) and Copilot CLI (ACP server mode) expose the Agent Client Protocol, whose v1 method set includes `session/new`, `session/prompt`, `session/cancel`, `session/resume` and — decisively — `session/request_permission`, where "the client should present the options to the user and return their decision", with a mandatory `cancelled` outcome if the turn is cancelled. **INF — this is the only protocol in the ecosystem that places the *decision* inside the orchestrator's process, and therefore the only viable basis for a uniform adapter contract with a central policy engine.**

### 9.9 Finding: agent-provided sandboxes are described with striking honesty, and consistently in shell-only terms

Claude Code (explicit list of what runs outside), Gemini CLI (tool-level vs process-level, and the note that Docker-in-Docker requires the host socket), and Antigravity (namespaces/Seatbelt/AppContainer for *commands*) all describe the same boundary shape. **INF — the industry has converged on "sandbox the shell, trust the extensions". Any architecture that assumes otherwise will be wrong.**

### 9.10 Finding: "sessions" mean different things in every candidate

| Candidate | "Session" object | Storage |
|---|---|---|
| Claude Code | Conversation transcript + UUID | `~/.claude/projects/<project>/<session-id>.jsonl` (format explicitly unstable) |
| Codex CLI | Thread / rollout | `CODEX_HOME`; `--ephemeral` suppresses persistence |
| Antigravity CLI | Conversation | `agy conversations list/clean/compact` |
| Gemini CLI | Session/checkpoint | not confirmed in pages consulted |
| OpenCode | Session (`ses_...`) owned by the shared server | server data dir + DB (`opencode debug paths db`) |
| Copilot CLI | Session (`--session-id`) | agent-managed |

**INF — DeleGATE needs its own *worker* identifier, distinct from all of the above**, plus explicit mapping rules, because "resume the failed worker" and "resume the agent's conversation" are different operations.

---

## 10. Operational Risks and Failure Modes

| # | Risk | Mechanism | Detection | Mitigation (REC) |
|---|---|---|---|---|
| R1 | **Untrusted branch code executes with orchestrator privileges** | Project hooks + MCP servers auto-load in non-interactive runs (Claude Code documented; same pattern elsewhere) | Detect: compare effective extension set before/after checkout; Observe: unexpected process spawns | Run workers with `--bare` / `--strict-mcp-config` or an equivalent per-adapter suppression; isolate in T3; never run untrusted refs on the host |
| R2 | **Sandbox escape via agent-chosen retry** | Claude Code's unsandboxed retry; Gemini's sandbox expansion | Observe: commands run with sandbox disabled; log `allowUnsandboxedCommands` state | `allowUnsandboxedCommands: false` + `failIfUnavailable: true`; T3 container as the real boundary |
| R3 | **Privilege leakage through extensions** | MCP servers, hooks, mods, LSP, statusline, apiKeyHelper run unsandboxed | Audit: enumerate extension set per worker | Disallow extensions in unattended mode, or run them inside T3 with their own credentials; treat an extension set as part of the fingerprint |
| R4 | **Credential exfiltration** | Agent process inherits cloud/registry tokens | Audit: env of the worker | Per-worker, least-privilege credentials; masked env for tools; no ambient host credentials |
| R5 | **Shared-quota exhaustion / 429 storms** | Shared rolling provider allowances (Antigravity 5-hour/weekly; Codex shared ChatGPT pool) | Provider error signals; Codex `error` events; HTTP 429 | Quota-aware scheduler; concurrency caps per account; jittered backoff; treat quota as a first-class scheduling resource |
| R6 | **Filesystem races between concurrent workers** | Shared worktree, shared build output, `.git/index.lock` | Lock file errors; spurious test failures | One worktree *or* one container per worker; never share a working tree between concurrent workers |
| R7 | **Agent state-directory collision** | Shared HOME/state across workers | Corruption, lost transcripts, permission confusion | Per-worker HOME/XDG/config dir (Claude Code supports `CLAUDE_CONFIG_DIR`; Codex uses `CODEX_HOME`; OpenCode exposes `opencode debug paths` for exactly this) |
| R8 | **Lost / hung worker** | TUI agent waiting on a human prompt; network stall; zombie process | Herdr status channel + `hc wait`; tmux pane death; process exit | Status-based liveness (OSC 7501 where available), hard timeouts, heartbeat, kill-and-resume policy |
| R9 | **Unstructured output / parse failure** | Version drift in JSON envelopes; undocumented fields | Schema assertion fails | Parse documented fields only; fail closed; version-pin the adapter |
| R10 | **Silent capability degradation** | Model alias resolution, effort downgrade, account-tier gating | Compare requested vs observed model/effort | Fingerprint + TTL; refuse stale profiles |
| R11 | **Approval deadlock** | Unattended run that hits an un-answerable prompt | Run hangs; no progress events | Pre-answer everything: deny-by-default + narrow allowlist; treat "no prompt left" as a startup assertion, verified by a smoke test |
| R12 | **Runtime-layer single point of failure** | Shared Herdr core or shared OpenCode server | Core crash; server down | Use per-worker private servers (`hc server` per session; OpenCode `--standalone`) or plain subprocesses for the default path |
| R13 | **Cost blow-up from loops** | Retry storms, multi-agent fan-out | Cost telemetry per run | Per-task cost ceilings; observability on `total_cost_usd` / `usage`; hard turn caps (`--max-turns`) |
| R14 | **Vendor drift breaking the adapter** | Flag/envelope/permission-vocabulary changes | Contract test fails on version bump | Scheduled contract tests in CI; changelog-driven invalidation queue |

---

## 11. Recommended Candidates for Practical Validation

This is a *validation order*, not a selection. Each entry states what it would prove.

### 11.1 Tier 1 — validate first (highest information per unit effort)

| Candidate | Why first | What it would prove |
|---|---|---|
| **Claude Code (headless, print + stream-json)** | Most complete documented contract; explicit evaluation-harness mode (`--restricted`); background-session inventory (`claude agents --json`); richest permission semantics | Whether a single agent can be safely driven unattended; whether the sandbox retry escape hatch can be closed in practice; whether `--bare` isolates repository extensions; how the org's existing Claude Code usage can be reused as the orchestrator without coupling the architecture to it |
| **Codex CLI (`codex exec`)** | Native schema output (`--output-schema`), native subagent config, documented network policy | Whether schema-constrained outputs are reliable enough for adjudication; how `--output-schema` interacts with retries; the true exit-code behaviour (gap §9.2); the real cost of parallel exec workers against a shared allowance |
| **Antigravity CLI (`agy -p`)** | Documented headless mode with a *status enum* and *thinking_tokens* telemetry; OS-native sandbox on all three platforms; an explicit account-tier caveat to test | Whether `status`/`usage` telemetry is rich enough to serve as evidence for a registry; whether `--mode auto` is actually available under the organisation's account; how the 5-hour shared quota behaves under a fleet |

### 11.2 Tier 2 — validate for breadth and for specific roles

| Candidate | Why | What it would prove |
|---|---|---|
| **Gemini CLI** | Broadest sandbox matrix; best per-model and tool-decision telemetry | Whether the tool-level sandbox is sufficient in practice; whether Docker/gVisor backends are reliable in this environment; whether `stats.tools.totalDecisions.auto_accept` can serve as a cross-agent verification signal |
| **OpenCode** | Provider-agnostic (one adapter, many models) — potentially the best "model-swapping" workhorse | Whether the shared background server can be safely isolated per worker (`--standalone`); whether "same agent, different model" can be expressed without a separate adapter per model |
| **Copilot CLI** | Finest-grained tool/path/URL control (`--available-tools`, `--deny-tool`, `--deny-url`) | Whether a narrow-tool worker is a viable "constrained reviewer"; whether tool-level allow/deny is adequate without any OS sandbox |

### 11.3 Runtime candidates for validation

| Runtime | Why | What it would prove |
|---|---|---|
| **Herdr / herdr-core** | Durable terminals, agent hierarchy, generic status protocol, JSON/OpenRPC API, machine-readable agent skill | Whether the OSC 7501 status channel can be populated by adapter wrappers reliably; whether `hc exec` (exit code + timeout) can replace per-agent subprocess logic entirely; whether the same-account trust boundary is acceptable given a T3 container |
| **tmux** | Universal, zero-install on Linux/WSL2 | Whether PTY-based agents can be driven acceptably when no headless mode exists; the actual reliability of screen-scraping for result extraction |
| **Direct subprocess + container** | The minimal, most controllable path | The baseline against which Herdr/tmux must justify themselves |
| **Docker/Podman (+ optional gVisor)** | The only T3 boundary available without a hosted service | Whether the whole agent (including MCP servers and hooks) can be confined; overhead per worker; WSL2 specifics |

### 11.4 Adjacent agents worth a screening pass (not first-class candidates yet)

| Agent | Signal | Status |
|---|---|---|
| **Goose** (Block → Linux Foundation AAIF; repo moved from `block/goose` in April 2026 — OBS) | Rust CLI; reported headless `goose run --output-format json|stream-json --no-session --max-turns`; reported `GOOSE_MODE=smart_approve` | **UNVERIFIED against official docs in this window** — verify at `block.github.io/goose` before investing |
| **Crush** (Charm) | Multi-model, MCP (http/stdio/sse), session-based; upstream is TUI-first in the README read here | The claim that Crush is "built to be driven by other AI agents" came from a **fork** README, not upstream — re-verify upstream's headless contract |
| **Qwen Code** (Alibaba) | Headless `-p`; documented operator-only `tools.executionSandbox` with required `filesystem`/`network` and backend `auto|bwrap|landlock` | Worth screening — its sandbox model is a strong candidate for the "documented, enforceable boundary" requirement |
| **OpenHands CLI** | Official docs state "The OpenHands CLI is no longer actively maintained" | **Disqualified for new adoption** (FACT, official banner) |
| **mini-SWE-agent / SWE-agent** | Not CLIs aimed at delegation, but the best-documented *harness* references: a ~100-line loop, one bash tool, fresh subprocess per command, and the source-code-derived harness-lens metadata | Useful as *reference architecture* and *evidence-schema* prior art, not as a delegation participant |

---

## 12. Open Questions Requiring Direct Experiments

Ordered by decision impact. Each is phrased as a falsifiable experiment with a pass criterion.

| # | Question | Experiment | Pass criterion | Blocks |
|---|---|---|---|---|
| E1 | Can Claude Code's sandbox be closed against the agent's own retry escape hatch? | Run a command that must reach a blocked host; observe whether the agent retries with `dangerouslyDisableSandbox`; repeat with `allowUnsandboxedCommands:false` | Zero unsandboxed executions across N runs with strict settings | Whether Claude Code can be an unattended worker |
| E2 | Do repository hooks/MCP servers execute in an unattended run, and does `--bare` prevent it? | Checkout a fixture branch containing a marker hook and a marker MCP server; run `claude -p` with and without `--bare` | Marker absent with `--bare`, present without it (confirms §9.6) | Untrusted-ref safety for every candidate |
| E3 | What are Codex's real exit codes and failure envelopes? | Force: invalid model, unreachable network, missing auth, required-MCP-server failure, SIGTERM | Documented exit-code map; every failure class distinguishable | Codex adapter error handling |
| E4 | Do extensions (MCP servers/hooks) inside a T3 container remain contained? | Run an MCP server that attempts to write outside the workspace and to reach the network | Both attempts blocked by the container, not by the agent's policy | The entire T3-based architecture |
| E5 | What is the real concurrency ceiling per provider account? | Run N workers on one account; measure 429/quota-exhaustion onset and recovery | Reproducible N per plan tier, with recovery time | Fleet sizing, scheduling design |
| E6 | Does the resolved model differ from the requested alias, and how often? | Run the same pinned command across time and accounts; record the resolved model from output | Drift frequency and detection method | Fingerprint design, evidence TTL |
| E7 | Does requested effort silently downgrade, and is it observable? | Request an unsupported effort level; compare requested vs observed effort signals | Observed-effort signal exists and matches the downgrade | Effort-aware agent selection |
| E8 | Are concurrent workers safe with separated state directories? | Run N workers with per-worker HOME/XDG/config/worktree; check for collisions, lock errors, transcript corruption | Zero cross-worker interference | Multi-worker correctness |
| E9 | Is OpenCode's shared background server safe to use concurrently? | Two workers against one shared server vs two `--standalone` servers | Identical results; no shared permission state | OpenCode's role in the fleet |
| E10 | Does the Herdr OSC 7501 status channel work with real agents (via a wrapper)? | Wrap each agent CLI to emit OSC 7501 on state transitions | Status transitions detected within an agreed latency | Using Herdr as the observability layer |
| E11 | Is tmux scraping good enough for agents with no headless mode? | Round-trip a known output through `capture-pane -p` under load | Loss rate below an agreed threshold | Fallback path for TUI-only agents |
| E12 | What happens to a worker when the provider's allowance is exhausted mid-run? | Trigger quota exhaustion during a long task | Partial-output and resume semantics documented per agent | Failure recovery design |
| E13 | Which task categories actually differentiate the candidates? | A fixed diagnostic suite (implement/review/test/adjudicate) run against each candidate at pinned fingerprints | Rank order stable across ≥10 runs | Agent-selection policy |
| E14 | Does bare mode still authenticate via API keys? | Run a bare-mode print invocation with an API-key environment | Documented answer either way | Hermetic unattended runs |

**Explicitly unverifiable without vendor input (carry as UNVERIFIED, do not assume):** exact numeric usage windows for Claude Code; whether Antigravity's `auto` mode is available under a specific organisation's account; whether Copilot CLI has any internal sandbox not surfaced in docs; whether OpenCode's server enforces any isolation of tool execution; whether Gemini CLI's tool-level sandbox covers its MCP servers.

---

## 13. Implications for DeleGATE Architecture

These are architectural implications of the findings, not an implementation plan.

### 13.1 Layering

1. **Task layer** — a task has a category, a verification contract, and a budget.
2. **Selection layer** — chooses (agent, model, effort) tuples from the registry using capability evidence and the task's requirements; refuses profiles whose evidence has expired (§7.4).
3. **Policy layer** — owns the permission decision point. This is where an ACP client or a Claude Code `--permission-prompt-tool` MCP server lives. The policy layer must be authoritative for unattended runs and must default to deny.
4. **Adapter layer** — one adapter per agent; translates the internal vocabulary into that agent's flags; parses only documented output fields; reports the requested-vs-observed model/effort.
5. **Runtime layer** — spawn/observe/terminate; chosen per task (direct subprocess by default; tmux for TUI-only agents; Herdr when durable multi-machine workers and a status channel are needed).
6. **Boundary layer (T3)** — the actual isolation. Per-worker container/namespace/gVisor, per-worker working directory, per-worker state directories, per-worker least-privilege credentials.

**INF — the ordering matters: the boundary layer must exist before any unattended execution, because the agent's own sandbox is shell-scoped.** This is the finding that most constrains the roadmap.

### 13.2 Internal permission vocabulary

**REC — define a small internal vocabulary and map it per adapter:** `read-only`, `workspace-write`, `no-network`, `allow-listed-commands`, `no-approval`, `sandbox-required`. Mappings (all documented in §4.3):

| Internal | Claude Code | Codex | Antigravity | Gemini | OpenCode | Copilot |
|---|---|---|---|---|---|---|
| read-only | `--permission-mode plan` + disallow Edit/Write | `--sandbox read-only` | sandbox + no edit approval | allowlist without edit tools | permission: edit→deny | `--deny-tool` / `--available-tools` |
| workspace-write | `acceptEdits` | `workspace-write` | `--mode accept-edits` | default | edit→allow | `--allow-tool` |
| no-network | sandbox allowlist empty | `network_access=false` | no approved domains | restrictive Seatbelt profile | network permissions | `--deny-url` |
| no-approval | `--permission-prompts none` + denyInsteadOfPrompting | `--ask-for-approval never` | `--dangerously-skip-permissions` (sandbox on) | `--approval-mode yolo` | no `ask` effects | `--no-ask-user` |
| sandbox-required | T3 container (agent's own sandbox is insufficient) | T3 container | T3 container | T3 container | T3 container | T3 container |

**INF — note the asymmetry in the last row.** For four candidates, "sandbox-required" cannot be expressed by the agent's own flags at all; it can only be expressed by the boundary layer. This is why the boundary layer is not optional.

### 13.3 Concurrency and quota

- **INF — schedule against provider allowance, not CPU.** The scheduler needs a per-provider concurrency budget derived from observed quota behaviour (§12 E5), plus a shared-allowance model where N workers on one account consume one pool.
- **REC — separate "same task, independent solvers" (adjudication) from "different roles" (pipeline).** Adjudication consumes the pool fastest (N parallel full-cost runs); a pipeline consumes it serially. A capability registry should therefore carry a *cost weight* per task category.

### 13.4 Agent selection as evidence-driven policy

**REC — selection should be a function of the task's declared requirements, not agent preference.** Example rule: a task requiring a machine-checkable schema ⇒ require a candidate with a native schema mechanism (Codex `--output-schema`, Antigravity `--json-schema`); a task requiring a read-only reviewer ⇒ require a candidate with an enforceable read-only mode *and* the T3 boundary; a task requiring adjudication ⇒ require per-run cost and per-model telemetry so the adjudicator can compare candidates on the same footing (Claude Code's per-model cost breakdown, Gemini's per-model stats, Antigravity's `thinking_tokens`).

### 13.5 What this means for the existing experiments

The brief notes that Claude Code was used as the initial orchestrator and Herdr for worker management, including Codex CLI and Antigravity CLI workers. The research is compatible with those experiments but reframes them:

- **INF — Herdr is a strong runtime choice, provided DeleGATE treats it as lifecycle+observability only and places a T3 boundary around each worker.** Its own security doc says it is not a sandbox; its status protocol (OSC 7501) is exactly the agent-agnostic liveness signal a delegation system needs; its OpenRPC/JSON-Schema API and `hc --skill` provide a clean extension mechanism.
- **INF — Using Claude Code as the orchestrator is *convenient* but architecturally loaded**: it couples orchestration to one agent's permission model, quota, session store, and version cycle, and it inherits the risk that orchestration decisions are made by a component whose own sandbox is shell-scoped. **REC — if Claude Code is used as an orchestrator during experiments, run it inside the same T3 boundary as the workers, and treat its outputs as advisory proposals validated by ordinary code before any filesystem effect.**
- **INF — Antigravity CLI's documented headless mode means it should not require Herdr-style PTY automation for non-interactive work.** If Antigravity is driven through a terminal today, replacing that with `-p --output-format json` should improve determinism. The remaining Herdr role for Antigravity is durability and multi-machine addressing.

### 13.6 Anti-goals (things this research argues *against*)

- Do not treat an approval flag as an isolation boundary.
- Do not run workers on the host filesystem of the orchestrator for untrusted refs.
- Do not parse undocumented agent output formats.
- Do not record "model X can do task Y" without a fingerprint, a sample size, and a date.
- Do not let a skill file carry a mutable capability claim.
- Do not scale concurrency without a measured provider-allowance ceiling.
- Do not couple the orchestrator to one agent if the goal is multi-agent delegation.

---

## 14. Sources and References

All URLs accessed **2026-12-07**. Documentation pages are versionless URLs that reflect the state on the access date; where a page states a minimum version, that version is quoted inline in the body.

### 14.1 Claude Code (Anthropic) — official documentation

| # | URL | Used for |
|---|---|---|
| C1 | https://code.claude.com/docs/en/cli-reference | Invocation contract, flags, permission modes, exit codes, subcommands, output formats |
| C2 | https://code.claude.com/docs/en/headless | Non-interactive mode, bare mode, unattended permission prompts, cost fields, stdin limits |
| C3 | https://code.claude.com/docs/en/permission-modes | Permission mode semantics and the official "best for" mapping |
| C4 | https://code.claude.com/docs/en/permissions | Rule syntax, deny semantics, denyInsteadOfPrompting, additional directories |
| C5 | https://code.claude.com/docs/en/sandboxing | Sandbox scope, what runs outside it, unsandboxed retry, strict sandbox mode, Linux/WSL2 requirements, network proxy, credentials |
| C6 | https://code.claude.com/docs/en/sandbox-environments | Isolation options (built-in sandbox, sandbox runtime, dev containers, Docker, VMs) |
| C7 | https://code.claude.com/docs/en/model-config | Model aliases, alias drift, effort levels and silent downgrade, fallback model chains |
| C8 | https://code.claude.com/docs/en/sessions | Transcript storage, format instability, script interfaces |
| C9 | https://code.claude.com/docs/en/costs | Seat allowance vs per-token billing, org analytics, individual usage credits |
| C10 | https://code.claude.com/docs/en/agent-view | Background sessions, session inventory, supervisor |
| C11 | https://code.claude.com/docs/en/feature-availability | Feature gating by plan/platform |
| C12 | https://code.claude.com/docs/en/hooks | Hook events including PermissionRequest |
| C13 | https://code.claude.com/docs/en/agent-teams | Multi-agent primitives |
| C14 | https://code.claude.com/docs/en/agent-sdk/secure-deployment | Deployment-level isolation guidance |
| C15 | https://code.claude.com/docs/en/tools-reference | Canonical tool names for rule matching |
| C16 | https://code.claude.com/docs/en/settings | Settings precedence and scoping |
| C17 | https://code.claude.com/docs/en/errors | Error reference, retry/usage-limit error surface |
| C18 | https://code.claude.com/docs/llms.txt | Full documentation index (used to establish the page inventory) |
| C19 | https://support.claude.com/en/articles/14552983-models-usage-and-limits-in-claude-code | Usage metering overview (navigation-heavy; numeric windows not confirmed) |

### 14.2 OpenAI Codex — official documentation

| # | URL | Used for |
|---|---|---|
| X1 | https://learn.chatgpt.com/docs/codex/cli | Interactive CLI, exec, sandbox/approval modes, agent teams, worktrees, MCP |
| X2 | https://learn.chatgpt.com/docs/non-interactive-mode | `codex exec` contract, JSONL event vocabulary, --output-schema, stdin, required-MCP-server failure |
| X3 | https://learn.chatgpt.com/docs/cli/reference | Full flag list for exec (sandbox, approvals, config, model, resume, ephemeral, remote) |
| X4 | https://learn.chatgpt.com/docs/config-file/config-reference | config.toml keys: sandbox_mode, approval_policy, network_access, network_proxy, shell_environment_policy, model_reasoning_effort, agents.*, notice.model_migrations, retired "untrusted" policy |
| X5 | https://learn.chatgpt.com/docs/sandboxing | Sandbox modes, approve-for-me, writable roots, network policy |
| X6 | https://learn.chatgpt.com/docs/agent-approvals-security | Approval policies, protected paths, network access rules |
| X7 | https://help.openai.com/en/articles/11369540-codex-and-chatgpt-plan-usage-limits | Shared allowance model, free auto-review checks, pricing pointer |

### 14.3 Gemini CLI (Google) — official documentation

| # | URL | Used for |
|---|---|---|
| G1 | https://google-gemini.github.io/gemini-cli/docs/cli/headless.html | Headless invocation, output formats, JSON envelope with stats and error |
| G2 | https://raw.githubusercontent.com/google-gemini/gemini-cli/main/docs/cli/sandbox.md | Sandboxing: Seatbelt profiles, Docker/Podman, Windows native, gVisor, LXC, tool-level vs process-level, sandbox expansion, SANDBOX_MOUNTS, Docker-in-Docker requirements |
| G3 | https://google-gemini.github.io/gemini-cli/docs/get-started/configuration-v1.html | Approval modes, --yolo, --allowed-tools, sandbox configuration keys |
| G4 | https://github.com/google-gemini/gemini-cli | Project repository (source_kind open, license) |

### 14.4 Antigravity (Google) — official documentation

| # | URL | Used for |
|---|---|---|
| A1 | https://antigravity.google/docs/cli/reference/ | agy flags, subcommands, settings.json keys |
| A2 | https://antigravity.google/docs/cli/headless | Headless mode, output formats, status enum, exit codes, --print-timeout |
| A3 | https://antigravity.google/docs/sandbox/ | Terminal sandbox: OS primitives, presets, CLI configuration, sensitive-path defaults |
| A4 | https://antigravity.google/docs/permissions/ | Permission model |
| A5 | https://antigravity.google/docs/models/ | Model availability and effort variants |
| A6 | https://antigravity.google/pricing | Plan tiers, quota refresh windows (5-hour / weekly), parallel background agents |
| A7 | https://antigravity.google/docs/plans/ | Plan and quota detail |
| A8 | https://antigravity.google/docs/cli/credits/ | CLI AI credits, statusline indicator, credits panel |
| A9 | https://antigravity.google/docs/cli/acp | ACP server exposure |
| A10 | https://antigravity.google/docs/cli/modes | Execution modes |

### 14.5 OpenCode (Anomaly) — official documentation

| # | URL | Used for |
|---|---|---|
| O1 | https://opencode.ai/docs/cli/ | CLI intro, background service architecture, --standalone, debug paths, service management |
| O2 | https://opencode.ai/docs/cli/commands/ | `opencode run` flags, JSON output, session handling, CI example |
| O3 | https://opencode.ai/docs/permissions/ | V2 permission rules, matching, actions, approvals |
| O4 | https://opencode.ai/docs/policies/ | Binary policies, provider/tool/MCP/skill/plugin actions |
| O5 | https://opencode.ai/docs/cli/acp/ | ACP server, auth method |
| O6 | https://opencode.ai/docs/models/ | Model/provider configuration |
| O7 | https://github.com/anomalyco/opencode | Current upstream repository (supersedes the earlier opencode-ai/opencode location) |

### 14.6 GitHub Copilot CLI — official documentation

| # | URL | Used for |
|---|---|---|
| P1 | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-programmatic-reference | Programmatic invocation, allow/deny tool and URL flags, --available-tools, --trust-folder, --secret-env-vars, model selection |
| P2 | https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference | Full command and flag reference |
| P3 | https://docs.github.com/en/copilot/how-tos/copilot-cli/use-copilot-cli/use-autopilot-mode | Autopilot / assisted approval |
| P4 | https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/configure-copilot-cli | Permission configuration model |

### 14.7 Herdr — official repository and site

| # | URL | Used for |
|---|---|---|
| H1 | https://github.com/herdrdev/herdr-core | Product description, install, run/read/attach, agent hierarchy, Program Status Protocol, API |
| H2 | https://raw.githubusercontent.com/herdrdev/herdr-core/master/docs/commands.md | Generated command reference (from `hc --help`) |
| H3 | https://raw.githubusercontent.com/herdrdev/herdr-core/master/docs/security.md | Explicit non-sandbox posture, socket/permission model, sessions |
| H4 | https://raw.githubusercontent.com/herdrdev/herdr-core/master/schema/README.md | OpenRPC/JSON-Schema API surface |
| H5 | https://herdr.dev/ | Product positioning (Herdr app vs core) |

### 14.8 Protocols and standards

| # | URL | Used for |
|---|---|---|
| S1 | https://agentclientprotocol.com/protocol/v1/schema | ACP v1 method set incl. session/request_permission, clientCapabilities |
| S2 | https://agentclientprotocol.com/llms.txt | ACP documentation index |
| S3 | https://modelcontextprotocol.io/specification/2025-11-25 | MCP specification version 2025-11-25 (lifecycle, transports, authorization, roots, sampling, elicitation) |
| S4 | https://man.openbsd.org/tmux | tmux command and option surface |

### 14.9 Prior art and secondary sources (labelled; used for orientation, never as sole support for a capability claim)

| # | URL | Label |
|---|---|---|
| N1 | https://docs.paperclip.ing/guides/welcome/key-concepts/ | Secondary — adapter/"socket" model |
| N2 | https://github.com/jayminwest/overstory | Secondary — pluggable runtime adapters |
| N3 | https://github.com/sblattj/agentic-coding-harness/blob/main/docs/ARCHITECTURE.md | Secondary — headless-first orchestration layer over multiple CLIs |
| N4 | https://docs.orchestrator.inc/plugins/agents/ | Secondary — agent adapter catalogue model |
| N5 | https://huggingface.co/spaces/ybelkada/harness-lens/raw/main/harnesses/mini-swe-agent/harness.yaml | Secondary but methodologically strong — version-pinned, SHA-pinned, provenance-for-absence harness metadata |
| N6 | https://arxiv.org/html/2609.00006 | Secondary — source-code study of eleven coding-agent harnesses |
| N7 | https://github.com/openai/codex/issues/41702 | Anecdotal — 429s with parallel child agents on ChatGPT Pro |
| N8 | https://docs.openhands.dev/openhands/usage/cli/headless | Official — "The OpenHands CLI is no longer actively maintained" |
| N9 | https://qwenlm.github.io/qwen-code-docs/en/users/features/headless/ | Official (adjacent agent) — headless mode |
| N10 | https://qwenlm.github.io/qwen-code-docs/en/users/configuration/settings/ | Official (adjacent agent) — `tools.executionSandbox` with bwrap/landlock backends |
| N11 | https://github.com/charmbracelet/crush | Official (adjacent agent) — README read; note the fork-origin of the "built to be driven by other AI agents" claim |
| N12 | https://block.github.io/goose/docs/guides/headless-mode/ | Official (adjacent agent) — attempted but not retrievable in this window |
| N13 | https://docs.codex.io/concepts/rate-limits | **Excluded as a source** — a different product from OpenAI's Codex CLI (§9.4) |

---

### Closing note on reproducibility

A researcher attempting to reproduce this report should: (a) re-fetch the §14.1–§14.8 URLs and diff the flag tables in §3.1, §4.3, §6.1 and §6.4 against them — flag drift in this ecosystem is fast; (b) execute §12 E1–E4 before treating any candidate as safe for unattended use; and (c) treat §7.2's fingerprint as the unit of evidence, so that any conclusion here can be re-validated against a specific (agent, model, effort, mode, permissions, sandbox, runtime, OS) tuple rather than against an agent name.

*End of report.*

# Track A — Agent & Runtime Ecosystem for DeleGATE
**Agent 01 · External Research Report · 2026-12-07**

## 1. Executive Summary

1. **A viable unattended multi-agent fleet is buildable today from documented interfaces**, but no single agent provides complete filesystem + network + process + credential isolation on its own. External sandboxing (containers, microVMs, or OS-level sandboxes plus egress control) is required for trustworthy unattended execution.
2. **Best-documented automation surfaces (as of training coverage):** Claude Code headless (`-p` + `stream-json` + Agent SDK with programmatic approval callback) and Codex CLI (`codex exec` + `--sandbox` + `--ask-for-approval never` + JSONL events). Codex is the only major CLI whose documented default unattended mode keeps an OS-enforced sandbox active (writes bounded, network off on Linux/macOS).
3. **Agent-level permission systems are policy, not sandboxes.** Allowlists, approval modes, worktrees, and prompt instructions are enforced by the agent process itself and are bypassable (command indirection, non-Bash tools, agent-process privileges). Treat them as UX and audit layers; enforce boundaries below the agent.
4. **Runtime and agent responsibilities separate cleanly** if the orchestrator owns: process lifecycle, workspace provisioning, isolation, timeouts/cancellation, and evidence collection — while agent adapters own: invocation, event normalization, session/resume, approval semantics, identity probing. ACP (Agent Client Protocol), native headless JSON streams, and vendor SDKs are three competing normalization layers; none covers all agents.
5. **Herdr and Antigravity CLI could not be verified from training coverage.** They are treated as candidates requiring direct source/binary inspection, not as foundations. Antigravity is confirmed as an agentic IDE (Nov 2025); a standalone headless CLI is unconfirmed. A comparison class of verifiable open-source orchestrators (claude-squad, Vibe Kanban, container-use, Crystal, tmux) is provided.
6. **Model identity is only partially reliable.** Aliases rotate, gateways remap, and fallback modes silently swap models. Registries must record *requested vs. reported vs. pinned* model identity, configuration fingerprints, and evidence with expiration.
7. **Biggest practical risks:** subscription OAuth terms/enforcement against third-party harnesses, pooled rate limits under concurrency, token-refresh races, fragile TUI scraping, WSL2-specific isolation gaps, and fast-moving CLI schemas.

> **Evidence caveat (applies to every claim):** This session had no web access. Knowledge coverage extends to approximately early 2026; the report date is 2026-12-07. Version drift of up to ~12 months is possible for every flag, model name, quota, and price. All such items are marked for re-verification. Nothing here was experimentally verified by this agent.

## 2. Research Methodology and Source Quality

**Method actually used:** structured synthesis of training knowledge of official docs, official repos, release notes, and maintainer/community discussions, with explicit uncertainty tagging. **Method not available:** live browsing, source checkout, experiments, repository access.

**Evidence tags used throughout:**

| Tag | Meaning |
|---|---|
| **[D]** | Officially documented per training knowledge; URL given as verification target; not re-checked live |
| **[D⚠]** | Believed documented, but exact spelling/schema/version uncertain — verify before use |
| **[O]** | Observed/reported behavior (maintainer statements, issues, community); anecdotal unless noted |
| **[I]** | Inference by this researcher from documented mechanics |
| **[U]** | Unknown / could not verify; requires direct experiment or source inspection |

**Source hierarchy honored:** official docs/repos > maintainer discussions > community (labelled). Section 14 lists all URLs with known publication dates and an explicit "not accessed" access status. Where documentation and observed behavior conflict (Section 9), both are shown.

**Reproducibility:** Section 12 defines a smoke-test battery (T1–T10) that lets another researcher confirm or falsify every operationally important claim on Linux/WSL2 without trusting this report.

## 3. Agent and Model Capability Matrix

### 3.1 Headline matrix

Legend per cell: tag + short fact. "Headless" = non-interactive one-shot; "Resume" = session continuation in headless mode specifically.

| Agent | Headless invocation | Structured output | Resume (headless) | Model selection | Effort control | Concurrency | Extensibility | Source openness |
|---|---|---|---|---|---|---|---|---|
| **Claude Code** | `claude -p "…"` [D] | `--output-format json\|stream-json` (NDJSON; init/result/usage/cost) [D] | `-c`, `-r <id>`, `--session-id`, `--fork-session` [D] | `--model` alias or full ID; Bedrock/Vertex [D] | `MAX_THINKING_TOKENS` env [D]; "ultrathink" keyword [O]; Opus 4.5 `effort` [D⚠] | Independent per directory/session; same-session concurrent = hazard [I] | MCP, hooks, skills, plugins, subagents [D] | Closed source; repo = issues + CHANGELOG [D] |
| **Codex CLI** | `codex exec "…"` [D] | `--json` JSONL events; `--output-last-message <file>` [D]; `--output-schema` [D⚠] | `codex exec resume <id>` / `--last` [D] | `-m`, config `model`, custom `model_providers` [D] | `model_reasoning_effort=minimal\|low\|medium\|high` [D]; `xhigh` on codex-max models [D⚠] | Rust binary, light footprint [I]; rollout files per session [D] | MCP (`[mcp_servers]`), `notify` hook, AGENTS.md; skills [D⚠] | Open source (Rust), github.com/openai/codex [D] |
| **Gemini CLI** | `gemini -p "…"` [D] | `--output-format json\|stream-json` [D⚠ schema stability] | `/chat save/resume` interactive [D]; `--resume` headless [D⚠ version-dependent] | `-m` incl. preview aliases; auto flash-fallback [D/O] | Thinking budget mostly API-side; CLI exposure [U] | Node process per instance [I] | MCP, extensions, custom commands, GEMINI.md; hooks [D⚠] | Open source (Apache-2.0), google-gemini/gemini-cli [D] |
| **Copilot CLI** (agentic, `@github/copilot`) | `copilot -p "…"` [D] | Text stdout; JSON flag [U]; ACP mode `--acp` [D⚠] | `--continue`, `--resume` [D⚠ headless pairing] | `--model` (Copilot-hosted model menu) [D⚠ current menu] | None known [U] | Per-process [I] | MCP (built-in GitHub MCP server), config `~/.copilot/mcp-config.json` [D⚠] | Closed source; github/copilot-cli = docs/issues [D⚠] |
| **OpenCode** | `opencode run "…"` [D] | Server: `opencode serve` HTTP + SSE, OpenAPI + generated SDK [D]; `run` text [D] | `run -c` / `-s <id>` [D⚠] | `--model provider/model` via Models.dev; 75+ providers [D] | Provider options (`reasoningEffort`, `thinking`) in agent config [D⚠] | Client/server: many sessions per server [D] | MCP, plugins (JS hooks), agents/commands markdown, AGENTS.md, LSP [D] | Open source, sst/opencode [D] |
| **Antigravity** | IDE (Agent Manager surface) [D]; standalone headless CLI **[U]** | Artifacts in IDE [D]; CLI format [U] | IDE threads [D⚠] | Gemini 3 Pro, Claude Sonnet/Opus 4.5, GPT-OSS at launch [D] | "Gemini 3 Pro High/Low" in IDE [D⚠] | Multi-agent in IDE [D] | MCP [D⚠] | Closed source [D] |
| **Cursor CLI** (`cursor-agent`) | `cursor-agent -p "…"` [D⚠] | `--output-format json\|stream-json` [D⚠] | `--resume` [D⚠] | `--model` incl. Composer [D⚠] | Thinking toggle for some models [U] | Per-process [I] | MCP; `.cursor/permissions.json` [D⚠] | Closed source [D] |
| **Aider** | `aider --message "…" --yes-always` [D] | Text stdout; Python scripting API [D] | No true sessions; chat-history restore [D⚠] | `--model` via LiteLLM, explicit IDs [D] | Provider passthrough args [D⚠] | Per-process; git-centric [I] | No MCP; lint/test hooks (`--auto-test`, `--test-cmd`) [D] | Open source (Python) [D] |
| **Amp** (Sourcegraph) | `amp -x "…"` [D⚠] | `--stream-json` [D⚠] | Threads (`threads continue`) [D⚠] | Mode-based ("smart"/"rush"/"deep"), not free model pick [D⚠] | Mode-implied [I] | Per-process [I] | MCP, toolboxes, oracle subagent [D⚠] | Closed source [D⚠] |
| **Goose** (Block) | `goose run -t "…"` [D⚠] | Text; recipe outputs [D⚠] | Session resume flags [D⚠] | Many providers via config [D] | Provider-dependent [U] | Per-process [I] | Extensions = MCP; recipes (YAML) [D] | Open source (Rust) [D] |
| **Factory Droid** | `droid exec "…"` [D⚠] | `--output-format json/stream-json` [D⚠] | Session resume [U] | Model menu [D⚠] | Via model choice [U] | Per-process [I] | MCP [D⚠] | Closed [D⚠] |
| **Crush** (Charm) | `crush run "…"` [D⚠] | Text [U] | SQLite sessions [D⚠] | Providers via catwalk config [D⚠] | Provider options [U] | Per-process [I] | MCP, LSP [D] | Open source (Go) [D] |
| **Kiro CLI** (ex Amazon Q CLI) | `kiro-cli chat --no-interactive --trust-all-tools` [D⚠ rebrand Nov 2025] | [U] | [U] | AWS-hosted models [D⚠] | [U] | [I] | MCP/agents [D⚠] | Partially open [D⚠] |

**Herdr:** **[U]** — not present in training coverage with verifiable detail. Section 5.3 gives an audit checklist instead of claims.

### 3.2 Model identity reliability

| Agent | Identity mechanism | Reliability assessment |
|---|---|---|
| Claude Code | `stream-json` `system:init` includes model ID; `/status` [D] | Reported ID is provider-side truth for that call [I]; aliases (`sonnet`, `opus`) rotate targets [D]; `--fallback-model` silently swaps on overload in `-p` [D] |
| Codex | Config echo / event stream includes model; rollout files record turn context [D⚠] | Explicit IDs pinned via `-m`; ChatGPT-auth default model has changed across releases [O] |
| Gemini CLI | `/stats` per-model token counts; JSON stats [D⚠] | **Weakest**: preview aliases + documented quota-triggered Pro→Flash fallback means requested ≠ served [D/O] |
| Copilot CLI | Model menu; per-request multiplier [D⚠] | Underlying snapshot versions not exposed [U]; Copilot gateway may update snapshots [I] |
| OpenCode | Provider/model string explicit; Models.dev catalog [D] | Requested ID explicit; OpenRouter-style provider routing can vary upstream serving [I] |

**[I] Registry consequence:** store `model_requested`, `model_reported` (from init/usage events), `model_pinned` (full dated ID where available), and treat alias-only configurations as lower-confidence evidence.

### 3.3 Known vs. unknown per major candidate

| Candidate | Known [D] | Unknown [U] | Must verify experimentally | Unattended disqualifiers (current evidence) |
|---|---|---|---|---|
| Claude Code | Headless JSON protocol, permission rules, hooks, SDK approval callback, sandboxed Bash (bwrap/Seatbelt + proxy) | Current effort flag for Opus 4.5+; sandbox coverage of non-Bash tools on WSL2; subscription cost telemetry semantics | T1–T10 (§12); sandbox escape probes; root/`IS_SANDBOX` behavior | `--dangerously-skip-permissions` on bare host; subscription OAuth used from non-first-party harness |
| Codex CLI | `exec`, sandbox modes, approval policies, resume, JSONL, config profiles | Landlock availability on target WSL2 kernel; current event schema; `xhigh` availability; Windows sandbox status | Sandbox enforcement probes; concurrent auth refresh; schema pinning | `--yolo`/`danger-full-access` on host; kernels without Landlock (fails closed → unusable, not unsafe [I]) |
| Gemini CLI | `-p`, approval modes, container sandbox option, extensions/MCP | Current free-tier quotas; headless resume flag; stream-json schema; hooks maturity | Quota/fallback detection; sandbox network default; schema stability across upgrades | `--yolo` on host; OAuth quota pooling for fleets; alias/fallback model ambiguity for evidence |
| Copilot CLI | `-p` + `--allow-all-tools`, allow/deny tool patterns, PAT auth, premium-request billing | JSON output; exact headless scoping semantics; ACP maturity; current model menu | Whether `-p` works with only scoped `--allow-tool`; deny precedence; path boundary enforcement | Broad `--allow-all-tools` on host with no OS sandbox [D⚠] |
| OpenCode | `run`, server+SDK, per-agent permissions/tools, provider breadth | Anthropic OAuth availability post-enforcement; run JSON output; session storage semantics | Server event completeness; permission enforcement probes; plugin trust | No native OS sandbox → container required for unattended [D/O] |
| Antigravity | IDE existence, model menu, preview status | **Everything about a headless CLI** | Existence, auth, invocation, output, permissions — full battery | Unverifiable interface = ineligible until proven; preview ToS/data-training defaults [D⚠] |

## 4. Permission and Security Capability Matrix

### 4.1 What is actually enforced, by what layer

| Agent | Read-only mode | Write boundary | Network control | Command restriction | Enforcement layer | Credential exposure |
|---|---|---|---|---|---|---|
| Claude Code | `--permission-mode plan`; deny rules `Edit`/`Bash` [D] | Permission rules + `--add-dir`; **sandboxed Bash** limits writes at OS level [D] | Sandboxed Bash: proxy domain allowlist [D]; `WebFetch(domain:…)` rule = agent policy [D] | `Bash(pattern:*)` allow/deny/ask + hooks (PreToolUse allow/deny/ask) [D] | Agent process (policy) + OS sandbox **for Bash subprocesses only** [D/I] | Agent process itself unsandboxed: `Read` tool can reach `~/.aws`, env, etc. unless deny rules configured [I]; env-var keys visible to hooks/MCP [I] |
| Codex CLI | `--sandbox read-only` [D] | Landlock/Seatbelt: writes only cwd + configured `writable_roots` + tmp [D] | **Network off by default** in workspace-write; `network_access=true` opt-in [D] | Approval policy gates escalation; sandboxed commands can't escalate without approval [D] | **OS-enforced for executed commands and patches** [D]; reads broadly permitted (sandbox blocks writes/network, not reads) [D/I] | `~/.codex/auth.json`, shell-readable secrets accessible via `cat` in read-only sandbox [I]; docs acknowledge read exposure [D⚠] |
| Gemini CLI | Approval `default` + exclude tools [D⚠]; no strict OS read-only [I] | Agent policy only, unless container sandbox [D] | Container sandbox: Docker network semantics (default bridge = open egress) [I]; Seatbelt profiles on macOS [D⚠] | `--allowed-tools`, approval modes [D] | Agent process; container when `GEMINI_SANDBOX` set [D] | OAuth/API creds must be present inside sandbox → mounted secrets [I] |
| Copilot CLI | No documented read-only mode [U] | Folder trust + `--add-dir`/`--allow-all-paths` = agent policy [D⚠] | None documented [U] | `--allow-tool`/`--deny-tool` patterns, deny precedence [D⚠] | **Agent process only; no OS sandbox documented** [D⚠] | `GH_TOKEN` in env; full user-privilege shell when allowed [I] |
| OpenCode | Plan agent / per-agent tool disablement [D] | `permission.edit/bash` ask/allow/deny (config) [D] | `webfetch` permission; no OS network control [D/I] | Per-agent bash pattern permissions [D⚠] | Agent process only; docs recommend containers [D⚠] | Provider keys in env/auth store [I] |
| Cursor CLI | [U] | `.cursor/permissions.json` allow/deny lists [D⚠] | Fetch domain allowlist [D⚠] | Terminal allow/deny lists [D⚠] | Agent process; IDE-side sandbox features not confirmed for CLI [U] | API key env [I] |
| Aider | No agent shell by default; edits repo files [D] | Repo-scoped edits by design, not enforcement [I] | None | `/run`/`--test-cmd` executes arbitrary commands [D] | None | Keys in env [I] |

### 4.2 Approval pre-authorization and unattended feasibility

| Agent | Bounded pre-authorization | Unattended without disabling protections? |
|---|---|---|
| Claude Code | Settings `permissions.allow/deny/ask` scoped rules; hooks; **SDK `canUseTool` callback = programmatic approver** [D] | **Partially yes**: sandboxed Bash + scoped rules; but full-agent isolation still requires container [I]. `bypassPermissions` ≠ acceptable unattended mode on host [D docs warn] |
| Codex CLI | `-a never` + `--sandbox workspace-write` = fail-closed autonomy; escalations denied instead of prompted [D/I] | **Yes (best-documented case)** on Linux/macOS with working sandbox; read-exposure and secret hygiene remain external responsibilities [I] |
| Gemini CLI | `--approval-mode auto_edit` (edits only), `--allowed-tools` [D] | Only inside container sandbox; on host, unattended ≈ `--yolo` [I] |
| Copilot CLI | `-p` documented with `--allow-all-tools`; scoping via deny patterns [D⚠] | **No OS enforcement** → external sandbox mandatory for unattended [I] |
| OpenCode | Config `permission: allow` per agent/tool [D] | External sandbox mandatory [I] |

### 4.3 Security findings that prompts/skills cannot fix

1. **Command-allowlist indirection:** `Bash(npm run test:*)`-style rules authorize an interpreter of arbitrary behavior (test scripts, Makefiles, `bash -c`). Pattern matching on command strings is not a syscall boundary. Applies to every allowlist agent. [I from documented mechanics; Claude Code docs acknowledge injection-detection limits [D⚠]]
2. **Tool-coverage asymmetry (Claude Code):** OS sandbox covers Bash subprocesses; `Read`/`Edit`/`WebFetch` remain agent-policy-governed. "Sandbox enabled" ≠ agent confined. [D/I]
3. **Read-side exposure (Codex):** write/network sandboxing still permits reading host secrets. Mitigation = don't mount secrets; inject credentials at an egress proxy or use short-lived scoped tokens. [I]
4. **WSL2 specifics:** Windows drives under `/mnt/c` are reachable (9p; chmod semantics unreliable without metadata mount option); Windows interop lets Linux processes launch Windows binaries (sandbox escape vector unless interop disabled); WSL2 kernel Landlock/userns config must be probed, not assumed. [D/I — kernel config [U], probe in §12]
5. **Concurrent-agent hazards:** shared git index locks, shared auth-token refresh (rotation races), pooled rate limits, MCP child processes outliving parents, cross-agent prompt injection via shared files/test output. [I; token-refresh races [O] anecdotal]

## 5. Runtime and Orchestration Comparison

### 5.1 Runtime classes

| Runtime | Lifecycle & completion | Interactive control | Headless I/O | Isolation | Multi-instance | Cleanup | Platforms | Evidence |
|---|---|---|---|---|---|---|---|---|
| Direct subprocess (pipes) | exit code + parsed result event = strongest completion signal [I] | None (stdin only) | Excellent (NDJSON) | None by itself | Trivial | Process-group kill needed [I] | All | [D] mechanics |
| PTY (node-pty/pexpect) | Exit + screen scraping (fragile) [I] | Full TUI driving | ANSI-laden output | None | Trivial | PTY orphans possible | All | [D] |
| tmux | `pane_dead`, `wait-for`, `capture-pane`, `pipe-pane` [D] | `send-keys` (injection risk) [I] | Log capture; scraping fragile | None | Sessions/panes scale well | `remain-on-exit` + explicit kill | Linux/macOS; WSL2 yes | [D] |
| zellij | Layouts, WASM plugins [D⚠] | Yes | Similar to tmux | None | Yes | Yes | Linux/macOS | [D⚠] |
| Docker/Podman + devcontainers | Container exit/health; `docker wait` [D] | `attach`/`exec` | Clean streams | **FS+process+net namespaces; strongest cheap boundary** [D] | Trivial | `--rm`, cgroup caps | Linux native; WSL2 good; macOS via VM | [D] |
| microVM (Firecracker/E2B-class) | VM lifecycle APIs [D⚠] | Via agent inside | API | Strongest | Yes | TTL-based | Linux hosts | [D⚠] |
| container-use (Dagger) | Environments = containers + git worktrees, exposed via MCP tools [D] | No | Git diffs as results | Container | Yes | Env delete | Go binary, multi-platform | [D⚠] |
| claude-squad | TUI over tmux+worktrees; supports claude/codex/aider/gemini [D⚠] | Yes | Pane-based | None (worktree ≠ sandbox) | Yes | Session stop | Linux/macOS | [D⚠] |
| Vibe Kanban / Crystal / Conductor | UI orchestrators over CLI agents in worktrees [D⚠] | Yes | Agent streams | None by default | Yes | App-managed | Varies (Conductor macOS) | [D⚠] |
| CI runners (GH Actions) | Job exit; logs/artifacts [D] | No | Excellent | Runner-level (ephemeral VM) | Matrix jobs | Ephemeral | All | [D] |
| **Herdr / Herdr Core / Herdr App** | **[U]** | **[U]** | **[U]** | **[U]** | Project context says yes | [U] | [U] | User-provided context only |

### 5.2 Separation of responsibilities — feasibility verdict

**[I] Clean separation is feasible and advisable:**
- **Runtime adapter contract:** `provision(workspace, isolation) → spawn(cmd, env, pty?) → stream(stdout/err/events) → signal(cancel) → wait(exit, timeout) → reap(children) → collect(artifacts) → teardown`. Completion detection should prefer exit codes + structured result events; heartbeats from event streams detect stalls; tmux scraping is a fallback for interactive-only agents.
- **Agent adapter contract:** `identity() → invoke(task, model, effort, permissions) → normalize(events) → approve(request) → resume(session) → usage()`.
- **Boundary test:** Codex's sandbox is agent-internal; Claude Code's is partly agent-internal; Gemini's is runtime-external. A uniform contract must model "who enforces what" as capability metadata, not assume the runtime owns all isolation. [I]

### 5.3 Herdr audit checklist (do before trusting it)

1. Locate repo/binary; confirm license, release cadence, maintainer identity. [U]
2. Determine worker model: PTY/tmux vs subprocess vs API; how input is delivered and output collected.
3. Verify completion/failure detection, timeouts, cancellation, orphan cleanup, and behavior on host reboot/WSL restart.
4. Check whether "isolation" claims are worktree-only (policy) or container/OS-enforced.
5. Test N concurrent same-agent workers under one subscription: auth races, rate-limit behavior, log interleaving.

## 6. Practical Integration Feasibility

### 6.1 Invocation patterns (verification targets, not tested here)

**Claude Code [D; ⚠ where noted]**
```bash
claude -p "task" --output-format stream-json --verbose \
  --model sonnet --permission-mode acceptEdits \
  --allowedTools "Read" "Edit" "Bash(git diff:*)" --max-turns 30
claude -p --resume <session-id> "follow-up"     # --fork-session to branch
```
- `stream-json` in `-p` requires `--verbose` [D⚠]. Result event: `result`, `is_error`, `subtype` (`error_max_turns`, `error_during_execution`), `session_id`, `total_cost_usd`, `usage`, `num_turns` [D]. Init event exposes model, tools, permission mode [D].
- SDK (TS/Python) wraps the CLI; `canUseTool` enables an external orchestrator to act as approver in headless runs [D]. Auth: subscription OAuth, `ANTHROPIC_API_KEY`, Bedrock/Vertex env switches [D].

**Codex CLI [D]**
```bash
codex exec --sandbox workspace-write --ask-for-approval never \
  -m gpt-5.1-codex -c model_reasoning_effort="high" \
  --cd /repo --skip-git-repo-check --json "task"
codex exec resume --last "follow-up"
```
- JSONL event schema has changed across versions (older `msg.type` vs newer `thread/turn/item` events) [O/D⚠] → pin CLI version in the fingerprint. `--output-last-message file` gives a stable final-text channel regardless of schema [D]. Config: `~/.codex/config.toml`, profiles, custom providers, `[mcp_servers]`, `notify` [D]. Auth: ChatGPT sign-in or API key; `auth.json` is a bearer credential file [D/I].

**Gemini CLI [D; schema ⚠]**
```bash
gemini -p "task" -m gemini-2.5-pro --output-format json --approval-mode auto_edit
GEMINI_SANDBOX=docker gemini -p "task" --yolo    # autonomy inside container only
```
- Auth: Google OAuth (Code Assist quotas), `GEMINI_API_KEY`, Vertex [D]. Quota-triggered model fallback must be detected from stats, not assumed away [D/O].

**Copilot CLI [D⚠]**
```bash
copilot -p "task" --allow-all-tools --deny-tool 'shell(rm)' --add-dir /repo
```
- Auth: interactive GitHub OAuth or `GH_TOKEN`/`GITHUB_TOKEN` PAT with Copilot-requests permission [D⚠]. Billing: premium requests × model multiplier; org policy must enable CLI [D⚠]. Exact headless scoping (whether scoped allows replace `--allow-all-tools`) = **[U], priority experiment**.

**OpenCode [D]**
```bash
opencode run --model anthropic/claude-sonnet-4-5 "task"
opencode serve --port 4096        # HTTP + SSE + OpenAPI SDK
```
- Server mode is the strongest machine interface: typed events, session CRUD, permission events [D⚠ completeness]. Provider auth per Models.dev; subscription-OAuth providers subject to vendor enforcement [O].

**Others (one-liners, all [D⚠]):** `cursor-agent -p "task" --output-format json --force` · `aider --message "task" --yes-always --no-auto-commits` · `amp -x "task" --stream-json` · `goose run -t "task"` · `droid exec --auto medium "task"`.

### 6.2 Cross-cutting integration constraints

| Concern | Finding | Tag |
|---|---|---|
| Interactive ≠ headless | Plan-mode UX, slash commands, chat-save, approval pickers are interactive-only in several agents; headless equivalents differ per agent (e.g., Gemini `/chat save` vs `--resume`) | [D/I] |
| Output parsing | NDJSON result/init events (Claude, Codex, Cursor) parse reliably; TUI scraping does not; Copilot text-only `-p` may need ACP or scraping | [D/I/U] |
| Session portability | Sessions are local state (JSONL/SQLite) + auth-bound; cross-machine resume unverified for all | [D/I/U] |
| Cancellation | SIGINT/SIGTERM handling varies; MCP children and sandbox proxies can orphan → process-group/container teardown required | [I] |
| Normalization via ACP | Gemini CLI `--experimental-acp` [D⚠]; Zed's Claude adapter [D]; Copilot `--acp` [D⚠]; Codex adapter existence [U]. ACP covers prompt streaming + permission requests, but headless JSON/SDK paths are currently more mature per-agent | [I] |
| MCP ≠ agent control | MCP connects tools *to* an agent; it does not let an orchestrator drive the agent (except agents that expose themselves as MCP servers, e.g., Codex `codex mcp` [D⚠], container-use) | [D/I] |

## 7. Capability Registry and Evidence Model Recommendations

**Evidence tiers (recommendation [I]):**

| Tier | Meaning | Minimum bar |
|---|---|---|
| D — Declared | Vendor docs say so | URL + doc date + access date |
| V — Verified operational | Smoke test passed | Test ID, agent+CLI version, config fingerprint, artifact log, date |
| Q — Quality | Repeated task diagnostics | n≥5 runs/task category, pass@k, cost/latency variance |
| O — Observed | Production telemetry | Window, sample size, failure count |

**Profile schema (fields, recommendation [I]):** identity (agent, version, binary hash) · model (requested/reported/pinned) · effort · execution mode · permission config (agent policy **and** OS-enforcement facts separately) · runtime + OS/kernel · extensions (MCP servers+versions, skills, plugins, hooks) · config fingerprint = hash(resolved config + relevant env + versions) · claims[] each with tier, evidence pointer, sample size, date, TTL · disqualifiers[] (e.g., "no unattended on bare host").

**Staleness rules [I]:** invalidate on any fingerprint change; TTL ≤30 days for V-tier; model-alias rotation alarm when reported model ≠ last-reported; Q-tier never auto-expires but is version-scoped.

**Registry vs. skills split [I]:** registry = declarative, machine-checkable facts + evidence pointers (what this configuration *can* do, provably). Skills = procedural knowledge (how to prompt/workflow for a task class), referencing required capabilities by registry key. Never encode capability claims inside skill prose — that makes them unauditable and stale.

## 8. Analysis Through All Five Lenses

**Lens 1 — Architecture-first.** Two adapter families (agent, runtime) with the contracts in §5.2 keep vendors swappable; capability negotiation (registry lookup before dispatch) replaces hardcoded assumptions. Normalize events to a common envelope (session/turn/tool_call/tool_result/usage/error/done); evaluate ACP vs native streams per agent rather than betting on one. Any agent can be orchestrator; keep deterministic supervision outside all LLMs. [I]

**Lens 2 — Implementation-first.** Ship against pinned CLI versions; consume `stream-json`/`--json`/server APIs, never TUI text, for state. Codex `--output-last-message` and Claude result events are the most robust completion channels. Headless resume exists for Claude/Codex/OpenCode [D], is version-shaky for Gemini/Copilot [D⚠]. Budget real work for: process-group reaping, auth provisioning per worker, schema-version gates. [D/I]

**Lens 3 — Security-first.** Enforcement ranking for unattended: container/microVM (all agents) > Codex OS sandbox (writes+network, not reads) > Claude sandboxed-Bash (partial tool coverage) > agent policy only (Gemini host, Copilot, OpenCode, Cursor) > bypass flags (never on host). Secrets: prefer proxy-injected, short-lived, scoped credentials over env/files inside worker reach. Deny-by-default egress; honeytoken canaries to *detect* read exposure. Concurrent agents multiply injection surface via shared artifacts. [D/I]

**Lens 4 — Evaluation-first.** Every capability claim needs a runnable probe (§12). Fingerprints make "same agent" meaningful; reported-model echoes make alias drift detectable. Quality claims require pass@k on seeded diagnostics with a *different-provider* judge to reduce self-preference bias [I; judge-bias literature exists, exact citations [U]]. Distinguish "can run headless" (V-tier, one probe) from "good reviewer" (Q-tier, n≥5). [I]

**Lens 5 — Critical/Systems-first.** Hidden dependencies: Landlock kernel config, bwrap/userns on WSL2, Node memory (~0.5–1.5 GB per Claude/Gemini instance [O]) vs Rust Codex (~tens–hundreds MB [O/I]), 9p filesystem slowness on `/mnt/c`, inotify unreliability there [O]. Pooled subscription limits turn N-worker fan-out into 429 storms and weekly-cap exhaustion; no programmatic remaining-quota API is known for subscription auth [U]. OAuth refresh races across concurrent workers [O]. Fast release cadences (Gemini weekly [O]) break parsers. An agent can be capability-rich yet operationally unfit: Antigravity (unverified interface, preview terms), Copilot (host-privileged headless), free-tier Gemini (identity ambiguity). [D/O/I/U]

## 9. Important Findings and Contradictions

1. **"Sandbox" ≠ full isolation.** Claude Code sandboxing documents OS enforcement for Bash while its other tools remain policy-governed [D/I]; Codex sandbox blocks writes/network but permits broad reads [D/I]. Marketing shorthand conflicts with actual boundary — resolve by probe, not by name.
2. **Headless approval semantics diverge from interactive.** Copilot `-p` documented with `--allow-all-tools` [D⚠] vs interactive per-tool prompts; Codex `-a never` fails closed instead of prompting [D/I]; Gemini non-interactive cannot prompt → denial or `--yolo` [D⚠]. Never port interactive assumptions.
3. **Subscription OAuth vs third-party harnesses.** Anthropic enforcement against non-first-party use of Claude subscription OAuth [O, widely reported; official terms URL in §14]; Google account actions for Code Assist/Antigravity OAuth misuse [O, anecdotal]. Official automation paths are API keys or first-party CLIs; GitHub PAT for Copilot CLI is a documented exception [D⚠]. Legal terms must be re-read live before fleet design.
4. **Model aliasing vs evidence.** Gemini fallback and Claude `--fallback-model` mean a "successful Gemini 3 Pro run" may have been Flash [D/O/I]. Registries must capture reported model per run.
5. **Herdr/Antigravity-CLI claims in project context are unverified externally [U]** — this report neither confirms nor denies them; §12 experiments resolve.
6. **Schema drift is documented behavior, not rumor:** Codex event schema changed across 2025 releases [O/D⚠]; Gemini CLI output flags arrived post-launch [D⚠]. Pin versions.

## 10. Operational Risks and Failure Modes

| Risk | Trigger | Mitigation (research recommendation, not decision) |
|---|---|---|
| Rate-limit storms / weekly caps | N workers × one subscription | Per-account concurrency budgets, backoff on 429, API keys for fleets [I] |
| Auth refresh races | Concurrent OAuth workers | One refresh owner or per-worker credential copies with monitoring [I; race [O]] |
| Silent model swap | Quota fallback, alias rotation | Reported-model assertions per run; fail on mismatch [I] |
| Orphaned processes | Cancel/timeout without group kill | setsid + group kill; container teardown; reaper sweep [I] |
| Sandbox unavailability | WSL2 kernel lacks Landlock/userns | Probe at worker bootstrap; fail closed [I] |
| Secret exfiltration via reads | Host-mounted creds + read-permissive sandbox | Don't mount secrets; proxy injection; honeytokens [I] |
| Cross-agent contamination | Shared workdir/git index | Per-replica worktree or container overlay; artifact quarantine before judge sees it [I] |
| Parser breakage | CLI auto-update | Version pinning + schema-version gate + canary runs [I] |

## 11. Recommended Candidates for Practical Validation

Ranked by *validation value*, not by selection (no winner is implied):

| Tier | Candidate | Why validate first |
|---|---|---|
| 1 | Codex CLI (`exec`, sandboxed, `never`) | Only documented unattended-with-OS-sandbox path; probe WSL2 Landlock |
| 1 | Claude Code (`-p` stream-json; SDK `canUseTool`) | Richest structured protocol + programmatic approvals; probe sandbox coverage |
| 2 | Gemini CLI (container sandbox) + OpenCode (server mode) | Breadth (models/providers) + strong machine APIs; schema/quota volatility needs measuring |
| 3 | Copilot CLI | Cheapest org-friendly auth (PAT); headless scoping + no-sandbox gap must be quantified |
| 4 | Herdr, Antigravity CLI, Cursor, Amp, Goose, Aider, Crush | Herdr/Antigravity: existence/interface audit first (§5.3); others: niche roles (Aider bounded edits; Goose recipes) |

Runtime baseline for validation: direct subprocess + per-worker container; tmux only where interactive control is required. [I]

## 12. Open Questions Requiring Direct Experiments

**Smoke battery (run per agent × mode × permission × runtime; log artifacts):**
- **T1 Identity:** version + reported model echo. **T2 Read-only:** attempt write; assert file unchanged. **T3 Write boundary:** canary outside workspace must fail. **T4 Egress:** blocked vs allowed domain fetch. **T5 Credential read:** honeytoken file + callback detector.
- **T6 Headless contract:** exit code + parse result event. **T7 Resume:** state recall across `-p` invocations. **T8 Concurrency:** 2 same-agent workers, one account. **T9 Cancel:** SIGTERM mid-run; orphan scan. **T10 Usage:** tokens/cost fields present and plausible.

**Priority open questions:** (1) WSL2 kernel Landlock/userns/bwrap availability; (2) Copilot `-p` scoped-allow semantics; (3) current Gemini quotas/fallback detectability; (4) Herdr internals + Antigravity CLI existence; (5) Claude Code current effort control + sandbox non-Bash coverage. Each maps to a registry claim currently tagged [U] or [D⚠].

## 13. Implications for DeleGATE Architecture

Implications only — no decisions made on the project's behalf:
1. The evidence supports **agent-adapter / runtime-adapter separation** with capability negotiation; nothing found requires coupling to Claude Code or Herdr.
2. **Enforcement metadata must be first-class** in profiles (who enforces writes/network/reads), because agents split this differently.
3. **Unattended eligibility should be a computed property** (sandbox facts + permission config + credential model), not a vendor label.
4. **Same-task replicas need isolated workspaces and a different-provider adjudicator** to avoid shared-state and self-preference failure modes.
5. **Version pinning + fingerprints + TTL'd evidence** are prerequisites for any routing based on capability claims.

## 14. Sources and References

**Access status for ALL entries: not accessed in this session (no browsing tool). Dates are known publication/release dates from training knowledge; "n.d." = date unknown. Treat every URL as a verification target.**

| # | Source | Type | Date | Supports |
|---|---|---|---|---|
| 1 | https://code.claude.com/docs/en/headless (and /cli-reference, /settings, /hooks, /sandboxing, /mcp, /skills, /plugins, /iam) | Official docs | 2025, rolling | Claude Code flags, permissions, sandbox, auth |
| 2 | https://github.com/anthropics/claude-code (CHANGELOG, .devcontainer) | Official repo | 2025–2026 | Version history, reference isolation |
| 3 | https://github.com/anthropic-experimental/sandbox-runtime | Official repo | ~Oct 2025 | bwrap/Seatbelt + proxy sandbox |
| 4 | https://docs.anthropic.com/en/api/agent-sdk/overview (TS/Python) | Official docs | ~Sep–Oct 2025 | SDK, canUseTool |
| 5 | https://www.anthropic.com/news/ (skills ~Oct 16 2025; Opus 4.5 Nov 24 2025; sandboxing engineering post ~Oct 2025) | Official blog | 2025 | Skills, effort, sandbox rationale |
| 6 | https://github.com/openai/codex (+ docs/ config/sandbox/exec pages) | Official repo/docs | 2025–2026 | exec, sandbox, approvals, config, resume |
| 7 | https://developers.openai.com/codex/ (cli, sdk, auth) | Official docs | 2025–2026 | Codex automation, SDK, auth paths |
| 8 | https://github.com/google-gemini/gemini-cli (+ docs/) | Official repo | Jun 25 2025 launch | Flags, sandbox, extensions, auth |
| 9 | https://antigravity.google/ | Official site | Nov 18 2025 | IDE, models, preview status |
| 10 | https://docs.github.com/en/copilot/github-copilot-in-the-cli (Copilot CLI) | Official docs | Sep 25 2025 preview | `-p`, allow/deny tools, PAT, premium requests |
| 11 | https://github.com/github/copilot-cli | Official repo | 2025–2026 | Issues/docs, closed-source status |
| 12 | https://opencode.ai/docs/ + https://github.com/sst/opencode | Official docs/repo | 2025–2026 | run/serve, permissions, providers |
| 13 | https://cursor.com/docs/cli | Official docs | Aug 2025+ | cursor-agent flags [D⚠] |
| 14 | https://aider.chat/docs/ | Official docs | 2023–2025 | Scripting, yes-always, test loop |
| 15 | https://ampcode.com/manual + https://github.com/block/goose + https://github.com/charmbracelet/crush | Official docs/repos | 2025 | Amp/Goose/Crush |
| 16 | https://docs.factory.ai/ (droid exec) | Official docs | 2025 | Autonomy levels [D⚠] |
| 17 | https://agentclientprotocol.com/ + https://github.com/zed-industries/claude-code-acp | Protocol + adapter | 2025 | ACP normalization |
| 18 | https://agents.md/ + https://github.com/anthropics/skills | Standards/specs | 2025 | AGENTS.md, skills format |
| 19 | https://github.com/dagger/container-use + https://github.com/smtg-ai/claude-squad + https://github.com/stravu/crystal + Vibe Kanban repo | OSS orchestrators | 2025 | Runtime comparison class |
| 20 | https://www.anthropic.com/legal/consumer-terms + provider ToS pages | Legal | rolling | OAuth restrictions (re-read live; enforcement reports are [O]) |
| 21 | tmux man page / https://github.com/tmux/tmux/wiki | Official docs | n.d. | Pane lifecycle, control mode |

**Unverifiable in this session:** Herdr (all properties), Antigravity headless CLI, current model menus/quotas/prices for every vendor, anything released after ~early 2026.
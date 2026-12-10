# Track A — Agent & Runtime Ecosystem for DeleGATE (agent-01)

Access date for all sources: **2026-12-07**. Language: English. The repository was not accessible, so this file was **not** saved to `docs/research/phase-1/external/track-a-agent-runtime/agent-01.md`; copy it there manually.

Evidence labels used throughout: **[DOC]** officially documented (vendor docs/repo/blog); **[OFFICIAL-FORUM]** statement by a vendor staff member on a vendor forum (weaker than docs); **[ISSUE]** user-reported bug in an official tracker (observed by a third party, not reproduced by me); **[3P]** independent write-up; **[INF]** my inference; **[UNVERIFIED]** not confirmed in this research. No software was installed and no experiment was run; nothing here is "experimentally verified" by me.

---

## 1. Executive Summary

1. **Every candidate except possibly Herdr-as-a-whole offers a documented non-interactive mode** with JSON output: Claude Code (`claude -p`), Codex (`codex exec`), Antigravity (`agy -p`), Copilot CLI (`copilot -p`), OpenCode (`opencode run`), Gemini CLI (`gemini -p`). Structured-output quality varies: Claude Code, Codex, and Antigravity document envelopes/schemas; Copilot and OpenCode are thinner (Copilot JSONL; OpenCode "raw JSON events" without a documented schema on the CLI page).
2. **Headless permission behavior differs and is the central hazard.** Claude Code `-p`, Codex `exec`, and Antigravity `-p` default to *deny/read-only* rather than hang on prompts; Antigravity exits **0** even when actions were denied (it reports them in `denied_actions`), so exit code alone is not a success signal. "Unattended" therefore usually means either a narrow allow-list or a bypass flag.
3. **Only some agents ship an OS-level sandbox.** Codex (`sandbox_mode`) and Claude Code (Bash sandbox: Seatbelt/bubblewrap) enforce filesystem/network limits on spawned commands. Copilot CLI and OpenCode expose *permission* (approval/allow-list) controls; I found no documentation of an OS-level sandbox for them [UNVERIFIED — absence of evidence]. Antigravity documents a `--sandbox` flag, but a changelog line cited in an issue shows it had propagation bugs in print mode. Treat anything that is not OS-enforced as *policy, not isolation*.
4. **Claude Code's own sandbox falls back to unsandboxed execution by default** if bubblewrap/socat is missing (`sandbox.failIfUnavailable` is opt-in) — a silent-downgrade risk directly relevant to WSL2/Ubuntu 24.04, where AppArmor can block bubblewrap's user namespaces.
5. **Gemini CLI is a moving target**: Google announced (2026-05-19) that Antigravity CLI replaces it; as of 2026-06-18 it stopped serving personal/free/AI Pro/Ultra accounts, remaining usable with paid API keys. It should be a *legacy/API-key-only* candidate, not a default.
6. **Antigravity CLI headless has open reliability issues** (non-TTY output dropped or hanging; reported mostly on Windows) and browser-OAuth first login. Terms: a Google staff reply on the forum says spawning the official CLI locally in headless mode for single-user workflows is permitted and uses subscription quota. That is a forum statement, not the ToS text.
7. **Herdr** is an AGPL-3.0 terminal multiplexer for agents with a socket API/CLI (`workspace create`, `pane run`, `pane read`, `wait agent-status`). Agent state detection is *heuristic* (foreground process name + screen-text patterns, polled), except where an official integration reports semantic state. It is a **runtime** (process/terminal host), not a permission boundary. Its AGPL licence needs legal review before embedding.
8. **Runtime and agent responsibilities can be separated**, but only if the adapter contract separates three things that vendors blur: *process hosting*, *permission/sandbox enforcement*, and *result extraction*. A direct-subprocess runtime (JSON modes) is the most reliable path; a terminal-multiplexer runtime is best for interactive/TUI agents and human observability.
9. **No capability claim in a registry should be trusted without version+config fingerprints**, since flags are being deprecated quickly (`--full-auto`, `--yolo`, `--allowed-tools`, `approval_policy = "untrusted"` all appear removed or deprecated in the sources).

---

## 2. Research Methodology and Source Quality

Method: web search (standard mode) and reading of search-returned excerpts for each candidate; ~11 searches. I did **not** fetch full pages in most cases, so several details come from search excerpts, which may be truncated or translated. Primary sources preferred; secondary sources labelled.

| Source quality | Examples used |
|---|---|
| Official docs | code.claude.com (headless, sandboxing, sandbox-environments); developers.openai.com (noninteractive, sandboxing, agent-approvals-security); antigravity.google/docs/cli/headless; docs.github.com Copilot CLI programmatic reference; opencode.ai/docs/cli; Google Developers Blog 2026-05-19 |
| Official repos/trackers | github.com herdr READMEs (several forks/mirrors appeared; **the canonical repo was not confirmed — the README owner is probably `ogulcancelik/herdr`**, which appears in one install snippet [INF]); google-antigravity/antigravity-cli issues #76, #318; google-gemini/gemini-cli README |
| Vendor forum | discuss.ai.google.dev threads on external orchestration and ToS (staff replies) |
| Independent | The New Stack 2026-06-20 (Gemini vs Antigravity); DEV Community articles (headless modes; Claude Code headless); E2B docs; NVIDIA AI Workbench sandbox guide; third-party wrappers (codex-delegate, antigravity-plugin-cc) |

Limitations: (a) search excerpts are partial; (b) several docs pages were returned in other languages; (c) many claims have no publication date visible in the excerpt (stated as "undated"); (d) pages change fast — all CLI behavior must be re-checked with `--help` and version output before use; (e) no cost/quota numbers were collected — **unknown**.

---

## 3. Agent and Model Capability Matrix

"?" = not established in this research.

| Capability | Claude Code | Codex CLI | Antigravity CLI (`agy`) | OpenCode | Copilot CLI | Gemini CLI |
|---|---|---|---|---|---|---|
| Headless command | `claude -p "…"` [DOC] | `codex exec "…"` [DOC] | `agy -p "…"` [DOC] | `opencode run "…"` [DOC] | `copilot -p "…"` [DOC] | `gemini -p "…"` [DOC via 3P] |
| Structured output | `--output-format text/json/stream-json`; `--json-schema` for validated output [DOC] | `--json` (JSONL events), `--output-schema`, `-o <file>` for final message [DOC] | `--output-format json/stream-json`, `--json-schema` [DOC] | `--format json` (raw JSON events; schema not documented on CLI page [3P]) | `--output-format json` → JSONL; `-s` for response only [3P+DOC] | `--output-format json/stream-json` [3P] |
| Model selection | `--model` [? not re-verified here] | `--model` (wrapper docs show passthrough [3P]) | `--model` (shown in init payload when set) [DOC] | `--model provider/model`; `opencode models` lists [DOC] | `--model`, `COPILOT_MODEL` [DOC] | ? |
| Model identity reliably reported | JSON result includes per-model cost breakdown [DOC] | ? | `init` payload records model only when set explicitly [DOC] — so default model is **not** reported | ? | Model shown in response output unless `-s` [DOC] | ? |
| Reasoning effort | ? | ? | ? | `--variant` (provider-specific reasoning effort) [DOC] | ? | ? |
| Resume/continue | `--resume <id>`, `session_id` in JSON [DOC] | `codex exec resume --last/<id>` [3P] | `--conversation` [DOC] | `--continue`, `--session <id>`, `--attach` to a running server [DOC] | `--continue/--resume` exist generally; combination with `-p` undocumented [3P] | `--resume latest` [3P] |
| Concurrency | Independent processes; session files shared under config dir [INF] | same [INF] | same; shared cached credentials [INF] | Optional shared `opencode serve` backend; `--port` for per-run server [DOC] | ? | ? |
| Cost visibility | `total_cost_usd` + `--max-budget-usd` [DOC/3P] | ? | token usage in result event [DOC via E2B] | `opencode stats --cost` [DOC] | ? | `stats` in JSON [3P] |
| MCP/skills/plugins | MCP, hooks, skills, plugins; `--bare` skips them [DOC] | MCP (a `required` server can fail the run) [3P] | Skills, hooks, subagents, plugins [DOC blog] | MCP, custom agents, skills [DOC] | MCP servers, custom agents (`--agent`) [DOC] | Extensions, policy engine [3P] |
| Auth | Subscription login or `ANTHROPIC_API_KEY`; `--bare` ignores OAuth/keychain, API key only [DOC] | ChatGPT login or API key; `CODEX_API_KEY` only in `exec` [DOC] | Cached credentials from prior interactive login; browser OAuth first run; `GEMINI_API_KEY` possible via settings [DOC/3P] | Many providers via `opencode auth login` [DOC] | GitHub Copilot plan; org policy must enable CLI [DOC] | Paid API keys only for the retired consumer tiers [DOC blog] |
| Stability | Active; flags evolving (`--bare` planned as `-p` default) [DOC/3P] | Flags deprecated/removed (`--full-auto`, `untrusted`) [DOC] | Young (v1.0.x); open headless bugs [ISSUE] | Active; JSON event schema undocumented [3P] | ? | Superseded for consumers [DOC] |

Model identity as a *verifiable* fact is the weakest column across the board: no source established a guaranteed, machine-readable "model actually served" field for every agent. [INF: registries must treat reported model identity as a claim and cross-check via per-run output metadata where available.]

---

## 4. Permission and Security Capability Matrix

| Aspect | Claude Code | Codex CLI | Antigravity | OpenCode | Copilot CLI |
|---|---|---|---|---|---|
| Read-only mode | `--permission-mode` values incl. plan/default; headless default is Manual (v2.1.302+) with denial of unapproved calls [3P citing docs] | `read-only` sandbox, **default for `exec`** [DOC] | `permission_mode` default `request-review`; unapproved tools denied in headless [DOC] | Per-agent allow-list (`opencode agent create --permissions`, omitted = denied) [DOC] | Tool allow/deny rules; read is its own tool kind [DOC] |
| Workspace-scoped write | Bash sandbox: write to cwd, temp, `--add-dir` dirs [DOC] | `workspace-write`; extra `writable_roots` [DOC] | ? (`--sandbox` flag exists; behavior in print mode had a fix noted [ISSUE]) | ? | `--add-dir`; `write(path)` filters [DOC] — **path allow-list, not an OS jail** |
| Network control | Sandbox proxy with domain approval/allow-list [DOC] | Off by default in `workspace-write`; opt-in; optional domain policy via network proxy feature [DOC] | ? | ? | `url(...)` allow filters [DOC] — tool-level only |
| Command restrictions | `--allowedTools "Bash(npm install)"` patterns; deny rules [DOC] | Approval policy + sandbox; rules [DOC] | tool-level review/denial [DOC] | permission config [DOC] | `shell(git:*)` filters; `--deny-tool` [DOC] |
| OS-enforced boundary | Yes for Bash/PowerShell/Monitor subprocesses (Seatbelt / bubblewrap+socat) [DOC] | Yes for spawned commands [DOC] | Unclear [UNVERIFIED] | Not documented [UNVERIFIED] | Not documented [UNVERIFIED] |
| Pre-authorize bounded scope | allow-lists, `dontAsk` mode [3P] | sandbox + `on-request`/auto-review [DOC] | none beyond all-or-nothing flag found | `--auto` approves everything *not explicitly denied* [DOC] | granular `--allow-tool` [DOC] |
| Full bypass flag | `--dangerously-skip-permissions` [DOC] | `--dangerously-bypass-approvals-and-sandbox`; `danger-full-access` [DOC/3P] | `--dangerously-skip-permissions` [DOC] | `--auto` (deny rules still apply) [DOC] | `--allow-all`/`--yolo`/`COPILOT_ALLOW_ALL` [DOC] |
| Secrets handling | env passes to subprocesses unless configured [INF] | ? | ? | `auth export` writes secrets in plaintext JSON [DOC] | `GITHUB_TOKEN`/`COPILOT_GITHUB_*` values redacted by default [DOC] |

Key security facts and cautions:

- **Permission rules ≠ sandbox.** Claude Code's permission deny rules apply to built-in tools; the NVIDIA guide (citing the same model) notes `Read(./.env)` blocks the Read tool while `cat .env` in Bash is only stopped by the OS sandbox [3P]. [INF] Same distinction applies to Copilot/OpenCode allow-lists.
- **Silent sandbox downgrade**: Claude Code runs commands unsandboxed if the sandbox cannot start unless `sandbox.failIfUnavailable` is set [DOC]. Orchestrators must assert sandbox liveness before dispatch.
- **Escape hatches**: Claude Code can retry a command outside the sandbox unless `allowUnsandboxedCommands` is false [DOC via NVIDIA example].
- **Docs themselves say** the bypass flag is only safe inside an isolation boundary (container/VM/firewalled runtime); an `@anthropic-ai/sandbox-runtime` wrapper exists for wrapping the whole process [DOC]. Codex docs similarly restrict `danger-full-access` to isolated CI/container [DOC].
- **Not controlled by any agent-level setting I found**: credentials in the user's home directory (SSH keys, cloud CLIs) outside configured deny paths, host processes visible to agents, CPU/memory limits, and cross-worker interference through a shared worktree. [INF] These need an external layer (container/VM/user separation, per-worker worktrees, egress firewall).
- Concurrent agents sharing the same account and config dir can contend on session/credential files [INF — verify].

**What can disqualify unattended use**: no enforceable boundary *and* a requirement to bypass approvals (Copilot/OpenCode unless an external sandbox is used); silent sandbox fallback; exit-0-on-denial semantics (Antigravity); hangs in non-TTY (Antigravity issues); browser-only auth on a headless host.

---

## 5. Runtime and Orchestration Comparison

| Runtime | What it gives | Known limits | Evidence |
|---|---|---|---|
| **Direct subprocess** (spawn `claude -p`, `codex exec`, `agy -p`, etc.) | Exit status, stdout/stderr, JSON/JSONL, session IDs, easy timeouts and kill | No TUI-only agents; no human view; non-TTY bugs (Antigravity); each CLI's own hang behavior | [DOC] per agent |
| **Herdr** (single Rust binary, server + client, AGPL-3.0) | Workspaces/tabs/panes; persistent server surviving detach; real PTY per agent; CLI/socket API: `workspace create --cwd`, `pane split`, `pane run`, `pane read --source recent --lines N`, `wait agent-status --status done`; `herdr agent attach`; remote mode over SSH | Agent state is inferred from foreground process + screen heuristics polled roughly every 300–500 ms for the base detection, richer state only via official integrations (pi, claude, codex, opencode, etc.); Gemini CLI and Cline listed as "detected but not fully tested"; README says agent-side reporting is still evolving; **no sandbox, resource limit, or permission enforcement documented**; AGPL-3.0 with commercial licence offer | [DOC] README excerpts (mirrors; canonical repo unconfirmed) |
| **Herdr Core / Herdr App** | Separate "herdr-core" server for scripts/other machines; `hc run --bg --name X codex "…"` and `hc send` to steer; inbox across machines | Documented in a **third-party blog** (flaviocopes.com), not primary docs [3P]; maturity unknown | [3P] |
| **tmux / zellij** | Mature multiplexing, scripting (`send-keys`, `capture-pane`) | No agent awareness; completion detection must be built; [INF] screen scraping fragility | [INF/general knowledge, not re-sourced] |
| **Containers/VMs** (Docker, devcontainer, E2B-style sandboxes) | The only layer in my sources that provides real credential/network/process isolation; docs for Claude Code and Codex both point to it for unattended bypass modes | Setup/maintenance cost; auth passthrough; nested bubblewrap needs `enableWeakerNestedSandbox` in unprivileged containers | [DOC] |
| **OpenCode server** (`serve`, `run --attach`, `acp`) | Agent-native HTTP API and ACP server; avoids MCP cold start | Security of exposed server needs care (auth via basic-auth variables, CORS flags exist) | [DOC] |
| Wrappers (codex-delegate, antigravity-plugin-cc) | Examples of orchestration patterns (read-only default, last-message capture, anti-recursion rule) | Community, small, unaudited | [3P] |

Process lifecycle observations: Claude Code documents SIGTERM handling (marks running command as killed; leaves pending permission prompt unanswered) [DOC]. Timeout/cancel semantics for the other agents were **not established**.

Separation question: **Yes, cleanly separable at the contract level** (see §13), with the caveat that *completion detection differs*: JSON/subprocess runtimes get it from process exit plus result event; terminal runtimes get it from heuristics or integration hooks. [INF]

---

## 6. Practical Integration Feasibility

Commands below are those appearing in the sources. Anything not shown was not verified.

**Claude Code** — `claude -p "<task>" --output-format json --allowedTools "Read,Grep,Glob" --max-turns N` ; `--permission-mode dontAsk|acceptEdits`; `--max-budget-usd`; `--resume <session_id>`; `--bare` (skip hooks/skills/plugins/MCP/CLAUDE.md; API-key auth only); `--json-schema`. Failures inside the run (e.g. missing auth) are printed as the result on stdout [DOC]. Stdin piping capped at 10 MB [3P citing docs]. Subscription vs bare-mode auth conflict: bare mode will not use subscription login [DOC] — matters because many users run on subscriptions.

**Codex** — `codex exec --sandbox workspace-write --json "<task>"`; `-o file`; `--output-schema schema.json`; `CODEX_API_KEY` inline; defaults to read-only [DOC]. `codex exec resume --last|<id>` [3P]. Network is off in workspace-write unless enabled [DOC]. Exit-code semantics sparse: only one failure exit is named (a required MCP server failing to start) so parse events [3P].

**Antigravity** — `agy -p "<task>" --output-format json|stream-json [--json-schema …] [--model …] [--conversation …]`; headless runs cannot ask for approval so permission-requiring tools are denied, exit code 0, reported in `denied_actions`; `--dangerously-skip-permissions` for auto-approve [DOC via E2B + headless doc]. First login is interactive; unauthenticated headless runs exit with an `authentication required` error rather than hanging [DOC]. Known problems: `agy -p` hanging or printing nothing when stdout is not a TTY (issues #76, #318, Windows-focused, versions around 1.0.6) [ISSUE]; I could not confirm whether they are fixed in the current version. The docs also describe an `agy auth login` path via the forum staff reply [OFFICIAL-FORUM].

**OpenCode** — `opencode run --model provider/model --agent build --format json --dir <path> --variant <effort> --auto "<task>"`; `--continue`, `--session <id>`, `--archived` (hide automation sessions), `--attach <url>` to a `serve` instance [DOC]. Exit-code behavior of `run` is undocumented on the CLI page [3P].

**Copilot CLI** — `copilot -p "<task>" --model <m> --allow-tool='shell(git:*)' --deny-tool=… --add-dir <d> -s`; `--agent <custom>`; env `COPILOT_MODEL`, `COPILOT_ALLOW_ALL`, `COPILOT_HOME`; `--share-gist` (publishes transcript; treat as data leak risk) [DOC]. Exit codes for `-p` and `-p` + resume behavior are undocumented [3P].

**Gemini CLI** — `gemini -p "…" --output-format json`; `--approval-mode default|auto_edit|yolo|plan`; policy engine rules can be limited to non-interactive mode; exit codes 0/1/42/53 [3P citing docs]. A June 2026 test reported that non-interactive Gemini CLI could not run shell commands or write files in that setup [3P — one test, version 0.47.0]. [INF] Because of that and the consumer shutdown, use only if API-key-based and verified.

Authentication/ToS: Google staff replied on the forum that locally spawning the official unmodified `agy` in headless structured mode for single-user workflows is permitted and consumes the account's normal quotas [OFFICIAL-FORUM; not ToS text]. **No sources collected for Anthropic, OpenAI, GitHub, or OpenCode-provider terms regarding orchestration of subscription logins** — unknown; must be checked before building anything that automates subscription accounts at scale.

---

## 7. Capability Registry and Evidence Model Recommendations

Recommendation (proposal, not fact): separate three artifacts.

1. **Registry (data)** — facts that can be machine-checked and expire: agent id/binary, version, model id and how it was set, effort setting, execution mode, permission config hash, runtime, OS, enabled MCP/skills/plugins, credential type.
2. **Evidence ledger (append-only)** — each record: capability tested, test id, outcome, sample size, date, configuration fingerprint, who/what ran it, raw artifact pointer.
3. **Procedural skills (instructions)** — *how* to invoke/review/triage; contain no capability claims, only references to registry entries and required evidence tier.

Evidence tiers: **T0 declared** (docs; carries URL+date), **T1 smoke-verified** (does the invocation return parseable result, resume, deny correctly), **T2 task-quality** (repeated diagnostics per task category; sample size and variance), **T3 field-observed** (production outcomes). A capability is only "usable for unattended X" when the matching tier is satisfied and fresh.

Configuration fingerprint (hash of): agent binary version; resolved model string reported by the run (not requested); effort/variant; permission/sandbox flags + resolved config files; enabled extension list; runtime id; OS/kernel; auth mode. Any change → capabilities become "stale" until a smoke test re-passes. Expiry: time-based (e.g. docs-derived claims) *and* event-based (version bump, model alias change). Because model identity was not reliably exposed by every CLI (§3), record "requested" and "observed" separately and flag `observed = unknown`.

What belongs where: permission semantics, flag spellings, exit-code behavior, known bugs → registry/evidence. Role prompts, review checklists, escalation rules → skills. Security boundaries → configuration enforced outside prompts.

---

## 8. Analysis Through All Five Lenses

**Lens 1 — Architecture-first.** Define two interfaces: `AgentAdapter` (build command line, parse result, resume, report model/usage/denials, declare required permissions) and `RuntimeAdapter` (spawn, feed input, stream output, detect completion, cancel, cleanup, isolation level declared). Keep a third `IsolationProfile` independent of both, because vendors' own sandboxes are inconsistent. Avoid coupling to Herdr pane IDs or Claude-specific session semantics in the core. Adding an agent should be a registry entry + adapter + smoke-test suite.

**Lens 2 — Implementation-first.** The most concrete path is JSON-mode subprocess for Claude Code, Codex, Antigravity (with TTY caveat; consider running under a pty if non-TTY issues persist [INF]), OpenCode, Copilot. Complexity concentrates in: parsing three different event formats, normalizing "result", detecting denial-without-failure, and managing session IDs. Herdr adds value when interactive TUI control or human takeover is required.

**Lens 3 — Security-first.** Only Codex and Claude Code document OS-level enforcement; both docs concede it is reduced-risk, not elimination, and that bypass flags require external isolation. Security gaps unsolvable by prompts/skills: credential files, host network egress, cross-worker file interference, silent sandbox fallback. Concurrent agents multiply blast radius; shared worktrees are not a boundary. A container/VM per worker with egress filtering is the only evidenced defense in depth.

**Lens 4 — Evaluation-first.** Smoke tests per agent: (a) trivial prompt returns parseable output; (b) reported model equals requested; (c) write outside allowed path fails; (d) network egress to a canary host fails; (e) permission-needed tool is denied and *surfaced* (Antigravity exit-0 case); (f) resume works and retains context; (g) kill mid-run leaves no orphan processes; (h) behavior in non-TTY. Re-run on any fingerprint change. Quality claims need repeated task diagnostics — nothing here supports any quality ranking, and I make none.

**Lens 5 — Critical/Systems-first.** Hidden dependencies: bubblewrap/socat and AppArmor on Ubuntu 24.04/WSL2; browser OAuth on headless hosts; shared credentials and rate limits across parallel workers; provider deprecations (Gemini CLI shutdown shows the horizon is months). Fragile: screen-heuristic state detection; undocumented JSON event schemas (OpenCode); young CLIs (Antigravity). Operational cost: N concurrent agents = N× quota burn and resource usage; quotas/limits for each plan were not collected — unknown. An "apparently capable" agent can be unsuitable if it needs interactive login, cannot be sandboxed, or reports success while denying actions.

---

## 9. Important Findings and Contradictions

- **Gemini CLI**: official README says it was replaced for unpaid/Google One users on 2026-06-18 while still available through paid API keys; one independent test says its non-interactive mode lacked write/shell. DEV article treats it as still viable "if your account still runs it". No contradiction in facts — different account types — but documentation of its headless behavior in my sources is second-hand.
- **Codex flags**: Codex docs describe `--full-auto` as deprecated (still accepted with a warning), while a third-party article says it is no longer supported, and a wrapper doc refers to `--approve-for-me`. Treat `--approve-for-me` as [3P-only] until verified in `--help`.
- **Claude Code default permissions in `-p`**: one third-party article says Manual mode from v2.1.302; another says a run with no mode "can be auto". Unreconciled → **must be tested on the exact version**.
- **Antigravity**: docs say unauthenticated headless runs fail fast; issues report hangs/empty output in non-TTY. Possibly different versions/conditions; unresolved.
- **Herdr integrations list**: different README mirrors list differing supported-agent sets and integration lists (older mirrors show fewer). Indicates fast change and the possibility that some excerpts are stale. Canonical source needs confirming.
- **Herdr "agents can orchestrate"** appears in a comparison table as symbols without readable values in the excerpt — **cannot be verified**.

---

## 10. Operational Risks and Failure Modes

| Risk | Where | Mitigation direction |
|---|---|---|
| Silent unsandboxed execution | Claude Code default fallback | `failIfUnavailable`, startup assertion, canary test |
| Success exit code with denied actions | Antigravity | Parse `denied_actions`; treat non-empty as failure/partial |
| Hang or empty stdout in non-TTY | Antigravity (issues) | Timeouts, pty wrapper, output-length check |
| Bypass flag used to avoid prompts | all | Allow only inside container/VM; never bypass on host |
| Credential exposure via home dir / env | all | Per-worker user or container, minimal env, deny-read paths |
| Quota exhaustion/rate limits with parallel workers | all subscriptions | Concurrency caps; per-provider budget; (limits unknown) |
| Session file/credential contention between concurrent instances | all | Separate config homes (`COPILOT_HOME` exists; others unverified) |
| Heuristic state misdetection | Herdr built-in detection | Prefer official integrations; independent completion signal (result file/event) |
| Orphan processes after cancel | any runtime | Process-group kill and cleanup tests |
| Deprecated flags removed | Codex, Gemini, Claude | Version pinning + smoke tests |
| Transcript leakage | Copilot `--share-gist`, OpenCode session export | Disable/deny in automation |
| Licence | Herdr AGPL-3.0 | Legal review before embedding/distributing |

---

## 11. Recommended Candidates for Practical Validation

No winner is implied; this is a validation order driven by evidence of automation fitness.

1. **Codex `exec` in subprocess runtime** — documented read-only default, explicit sandbox modes, JSONL and schema output, resume.
2. **Claude Code `-p` in subprocess runtime**, with sandbox required and asserted — documented JSON/stream-json, cost fields, allow-lists, signals.
3. **Antigravity `agy -p`** — validate under both TTY and non-TTY, on Linux/WSL2 (existing evidence is mostly Windows); validate denial reporting and `--sandbox`.
4. **OpenCode `run`/`serve`** — model/provider flexibility and server API make it a strong extensibility test; validate event schema and permission model.
5. **Copilot CLI `-p`** — validate granular allow/deny and whether any OS enforcement exists.
6. **Herdr as runtime** — validate socket API, completion detection, kill/cleanup, multi-instance, and licence implications.
7. **Gemini CLI** — only via paid API key; low priority.
8. **Container runtime wrapper** around any of the above — validate as the isolation layer.

---

## 12. Open Questions Requiring Direct Experiments

1. Exact `claude -p` default permission mode per version; does headless honour sandbox settings and fail closed?
2. Can each agent report the *actually served* model/effort? Where is reasoning effort set for Claude Code, Codex, Antigravity, Copilot (not established here)?
3. Does Antigravity `--sandbox` enforce filesystem/network limits in print mode on Linux? Are issues #76/#318 resolved?
4. Do Copilot CLI and OpenCode have any OS-level isolation? What do `--auto` and `--allow-all-paths` actually permit?
5. Concurrent instances: are sessions, caches, or credentials shared and corrupted? Are per-instance config homes possible for each agent?
6. Timeout/cancel semantics and orphan handling per agent and per runtime (Herdr included).
7. Herdr: reliability of `wait agent-status`, behavior when an agent hangs or the pane dies, canonical repo/release/licence status, and which official integrations are mature.
8. Rate limits/quotas and cost reporting for each subscription plan under parallel use.
9. Terms-of-service for automating each vendor's subscription-authenticated CLI (only Google forum staff statements collected).
10. Network/credential isolation actually achieved in WSL2 (bubblewrap under AppArmor, container nesting).

---

## 13. Implications for DeleGATE Architecture

*(Inferences, framed as inputs to a decision, not decisions.)*

- Make **adapters contract-first**: every agent adapter must declare supported modes, result format, resume, effort control, denial reporting, and enforceable boundaries; unknown values are first-class ("unknown" ≠ "no").
- Treat **isolation as a separate dimension** from agent and runtime; an adapter may declare *required isolation*, a runtime or container declares *provided isolation*, and dispatch is refused on mismatch. This is the only way to avoid depending on the uneven vendor sandboxes.
- **Never infer completion from process exit alone**: success = exit status AND parsed result AND zero unaddressed denials AND (where available) diff/test evidence.
- Support **two runtime kinds** behind one interface — headless subprocess and terminal-hosted — because some agents/modes are TUI-only and humans need takeover.
- Keep **model/effort as per-run parameters** recorded as requested + observed; link to fingerprints in the registry.
- Do not rely on Claude Code as orchestrator or Herdr as runtime; both appear in the evidence as viable but with distinct caveats (silent sandbox fallback; heuristic detection and AGPL).
- Plan for **churn**: pin versions, re-run smoke tests on upgrade, expect flag deprecations.

---

## 14. Sources and References (accessed 2026-12-07; dates shown where visible)

Claude Code
- https://code.claude.com/docs/en/headless — undated; non-interactive mode, `--output-format`, `--json-schema`, bare mode, signals
- https://code.claude.com/docs/en/sandboxing — undated; sandbox behaviour, fallback, bubblewrap/socat
- https://code.claude.com/docs/en/sandbox-environments — undated; isolation options, `@anthropic-ai/sandbox-runtime`
- https://docs.nvidia.com/ai-workbench/quickstart/quickstart-claude-sandbox.md — third-party config example, permission-vs-sandbox note
- https://dev.to/aobaworks/claude-code-headless-mode-flags-auth-and-cost-2026-di2 — 3P, 2026

Codex
- https://developers.openai.com/codex/noninteractive.md — non-interactive mode, defaults, JSONL
- https://developers.openai.com/codex/concepts/sandboxing.md — sandbox modes and approval policies
- https://developers.openai.com/ja-JP/docs/agent-approvals-security and /fr-FR/… — network defaults, removed `untrusted` policy
- https://github.com/letya999/codex-delegate — 3P wrapper
- https://docs.rs/crate/codex-wrapper/0.2.0/source/src/types.rs — 3P wrapper source

Antigravity / Gemini
- https://antigravity.google/docs/cli/headless.md — headless reference
- https://docs.e2b.dev/agents/antigravity-cli — 3P integration doc (denied_actions, exit code behaviour)
- https://github.com/google-antigravity/antigravity-cli/issues/76 and /issues/318 — non-TTY bugs
- https://discuss.ai.google.dev/t/is-external-orchestration-of-antigravity-cli-headless-mode-supported-with-account-based-usage/183051 and …/is-orchestrating-the-official-antigravity-cli-from-a-local-multi-agent-coding-application-allowed/181088.md — staff statements
- https://developers.googleblog.com/an-important-update-transitioning-gemini-cli-to-antigravity-cli/ — 2026-05-19
- https://thenewstack.io/gemini-cli-antigravity-replacement/ — 2026-06-20
- https://raw.githubusercontent.com/google-gemini/gemini-cli/363a13119a57354f469732577518b9d6b319d1d6/README.md
- https://github.com/MarcosNahuel/antigravity-plugin-cc — 3P

OpenCode
- https://opencode.ai/docs/cli/commands.md, https://opencode.ai/docs/uk/cli, https://opencode.ai/en/docs/cli, https://docs.opencode.ai/docs/cli/

Copilot CLI
- https://docs.github.com/en/enterprise-cloud@latest/copilot/reference/copilot-cli-reference/cli-programmatic-reference
- https://docs.github.com/en/enterprise-cloud@latest/copilot/concepts/copilot-surfaces/copilot-cli

Cross-agent
- https://dev.to/gabrielanhaia/headless-mode-in-5-agents-claude-p-codex-exec-gemini-p-copilot-p-opencode-run-4816 — 3P comparison

Herdr
- https://github.com/alfredosdpiii/herdr, https://github.com/Suor/herdr, https://github.com/maxjendrall/herdr, https://github.com/fullerzz/herdr, https://github.com/naaive/herdr, https://github.com/SuperCodeAgents/herdr-terminal — README mirrors/forks; canonical repo unconfirmed
- https://flaviocopes.com/herdr/ — 3P, herdr-core `hc` commands

**Not covered / gaps:** Cursor CLI, Cline, Aider, Amp, Droid, Kiro and other agents appeared in Herdr's supported list but were not researched; zellij/tmux scripting, Docker-specific tooling, and quota/pricing data were not sourced here.
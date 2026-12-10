# Deep Research: Existing Projects & Architecture for DeleGATE

> **Environment Note:** This research environment does not have write access to the target repository, so the report is returned in full below rather than saved to `docs/research/phase-1/external/track-b-project-landscape/agent-01.md`. All findings are dated to **December 2026** and rely on indexed public repositories, official documentation, package directories, and technical literature; where full source trees could not be cloned and inspected line-by-line, those inspection limits are explicitly flagged.

---

## 1. Executive Summary

The multi-agent coding ecosystem in late 2026 has bifurcated sharply into two extremes, leaving the exact architectural middle ground targeted by **DeleGATE** largely unaddressed. At one end sit **lightweight `SKILL.md`-based CLI delegation skills** (such as `skills-directory/skill-codex`, `billythekidz/cli-agent-skills`, `wywwzjj/adversarial-peers`, `taherfarg/claude-delegate-skill`, and `amElnagdy/delegate-skills`) that invoke peer CLIs via shell subprocesses or thin Node/Python relays. At the other end sit **heavy workspace managers and multi-agent control planes** (such as `herdrdev/herdr`, `awslabs/cli-agent-orchestrator`, `gastownhall/gastown`, `BloopAI/vibe-kanban`, `smtg-ai/claude-squad`, `Conductor`, and the now-archived `jayminwest/overstory`) that solve process multiplexing, worktree management, or issue-to-PR automation.

**Core Architectural Finding:** No inspected open-source or commercial project combines all of DeleGATE's core goals—provider-agnostic multi-agent and multi-instance delegation, task-driven dynamic role assignment, parallel equivalent-task execution with structured adjudication, evidence-backed evaluation, and non-stationary historical learning—inside a clean, security-hardened, local-first architecture. Existing systems either treat delegation as ad hoc prompt forwarding without deterministic contracts or invest heavily in tmux/worktree fleet mechanics while leaving evaluation, adjudication, and adaptive routing almost entirely unbuilt.

**Key Recommendations Derived from Ecosystem Evidence:**

1. **Separate the Control Plane into Four Strict Layers:** Keep the **Orchestrator** (planning, role assignment, adjudication, learning), **Agent Adapter** (CLI flags, model/effort mapping, capability probing, output parsing), **Runtime** (PTY/headless process lifecycle, state detection, cancellation, e.g., Herdr or direct subprocesses), and **Deterministic Execution & Verification Layer** (sandboxes, git worktrees, test/lint/build gates, merge logic) strictly decoupled.
2. **Treat Repository Isolation and Execution Sandboxing as Orthogonal:** Git worktrees prevent concurrent file clobbering across parallel workers, but provide zero security isolation. Native OS sandboxes in Claude Code (Seatbelt/bubblewrap) and Codex CLI (Seatbelt/bubblewrap + seccomp) still leak host reads, inherited credentials, or out-of-sandbox MCP servers by default. Untrusted or unattended parallel execution requires explicit container/microVM boundaries or tightly scoped credential-free environments.
3. **Anchor Evaluation in Deterministic Verifiers First, Debiased Peer Review Second:** Borrow SWE-bench's principle of isolated, tamper-resistant test verification before invoking LLM reviewers, and pair it with `amElnagdy/delegate-skills`'s invariant that **the worker never commits** and `sean1588/herdr-orchestrator`'s invariant that **external deterministic signals—never an agent's self-report—gate integration**. When using LLM adjudication, blind model identities and swap candidate positions to counter documented self-preference and position biases.
4. **Decouple Skills from Capability Facts:** Follow the open Agent Skills specification (`agentskills.io`) for **procedural instructions only**, while storing mutable capability facts (available models, effort/variant dials, auth health, sandbox support, measured latency/pass rates) in a **versioned Capability Registry** populated by repeatable offline/online diagnostic probes (`doctor`/`discover`).
5. **Heed Real-World Failure Modes:** Note that `jayminwest/overstory`—one of the most architecturally ambitious TypeScript multi-agent coding orchestrators of 2026—was archived read-only within months of launch, and OpenAI deprecated and removed `codex mcp-server` in August–September 2026. Tight coupling to brittle CLI wrappers, unmaintained protocols, or sprawling custom daemons creates severe maintenance drag.

---

## 2. Research Methodology

### Search Strategy and Coverage

This investigation surveyed four primary ecosystem strata as of December 2026:

1. **Seed References:** The four explicitly provided GitHub repositories (`taherfarg/claude-delegate-skill`, `billythekidz/cli-agent-skills`, `skills-directory/skill-codex`, and `wywwzjj/adversarial-peers`, formerly `wywwzjj/cc-skill-codex`).
2. **Runtime & Control-Plane Ecosystem:** `herdrdev/herdr` (named in project context) plus adjacent orchestration platforms discovered via GitHub, official documentation, and developer literature (`sean1588/herdr-orchestrator`, `awslabs/cli-agent-orchestrator`, `amElnagdy/delegate-skills`, `jayminwest/overstory`, `gastownhall/gastown`, `BloopAI/vibe-kanban`, `smtg-ai/claude-squad`, `Conductor`, and `All-Hands-AI/OpenHands`).
3. **First-Party Agent Capabilities & Open Protocols:** Native multi-agent and sandboxing primitives in Claude Code and OpenAI Codex CLI, alongside open interoperability standards: Agent Skills (`agentskills.io`), Agent Client Protocol (ACP), Model Context Protocol (MCP), and Agent2Agent (A2A v1.0).
4. **Security & Evaluation Literature:** Empirical studies on LLM-as-a-judge bias, SWE-bench/E2B verification harnesses, coding-agent sandbox comparisons, and `SKILL.md` / MCP supply-chain security analyses.

### Verification Standards and Inspection Limitations

To avoid README-only bias, claims were cross-referenced across GitHub repository pages, release histories, skill directories (`skillsdirectory.com`, `deska.dev`, `qai.io`), official protocol specs, and independent third-party analyses. However, **this environment lacks shell/git access to clone repositories locally**, creating explicit inspection boundaries that subsequent researchers should verify directly:

* **`taherfarg/claude-delegate-skill`:** Direct GitHub source files were not returned by search indexes; analysis relies on its indexed Skills Directory profile (21 files, Grade A / 96/100, flagged for runtime package installation) and the author's portfolio description. License, exact Python modules, and git commit history could not be inspected.
* **`wywwzjj/adversarial-peers`:** Confirmed repository rename from `wywwzjj/cc-skill-codex`, peer skill names (`codex-peer`, `cc-peer`, `agy-peer`), and headless invocation flags (`claude -p`, `agy --print`). Full `SKILL.md` instructions, adjudication rubric, license, and commit cadence could not be directly inspected.
* **`billythekidz/cli-agent-skills`:** README, skill roster, offline contract tests, PTY integration tests, timeout/recovery recipes, and permission flags were verified directly from GitHub snippets. License file and internal Python supervisor source files were not directly inspected.
* **All other repositories:** Architecture, configuration formats, CLI commands, licenses, and maintenance status were verified from primary GitHub/documentation pages, but deep code-level audits (e.g., error-handling edge cases, race conditions in SQLite or socket code) require direct checkout.

---

## 3. Existing Project Landscape

Existing projects cluster into **six distinct architectural tiers**, ranging from prompt-only skills to full containerized agent runtimes:

| Category | Representative Projects | Primary Abstraction | Core Strength | Core Blind Spot for DeleGATE |
| --- | --- | --- | --- | --- |
| **1. Single-Target & Peer Delegation Skills** | `skills-directory/skill-codex`, `wywwzjj/adversarial-peers`, `taherfarg/claude-delegate-skill`, `billythekidz/cli-agent-skills` | `SKILL.md` + optional stdlib Python/shell scripts | Zero-infrastructure installation; uses existing CLI subscriptions; immediate cross-provider delegation | Weak or absent state machines, worktree isolation, structured evidence stores, and adaptive routing; often defaults to permission bypass |
| **2. Contract-Driven Relay Frameworks** | `amElnagdy/delegate-skills` | Lane config (`delegate-fleet.v1`) + zero-dep `relay.mjs` + `result.json` | Review-first invariant ("worker never commits"); uniform result contract; capability discovery & untrusted-project gating | Sequential/single-implementer-per-lane bias; no parallel competing implementations, adjudication, or historical learning loop |
| **3. Agent-Native Terminal Runtimes** | `herdrdev/herdr` | Persistent Rust daemon + PTY multiplexer + Socket API + state detection | Agent-agnostic terminal ownership; reliable `working`/`blocked`/`idle` detection; cross-machine SSH & detach/reattach | Intentionally an execution/UI substrate—contains no planning, adjudication, capability registry, or evaluation engine |
| **4. Multi-Agent CLI & State-Graph Orchestrators** | `awslabs/cli-agent-orchestrator` (CAO), `sean1588/herdr-orchestrator`, `gastownhall/gastown`, `jayminwest/overstory` (archived) | tmux/Herdr sessions + MCP/SQLite/Git-backed state + watchdogs | Durable task tracking, crash recovery, deterministic gates (`herdr-orchestrator`), pluggable runtime adapters (`overstory`) | High operational complexity; `overstory` already archived; focused on ticket throughput rather than multi-candidate adjudication or empirical benchmarking |
| **5. Parallel Workspace & Kanban Managers** | `BloopAI/vibe-kanban`, `smtg-ai/claude-squad`, `Conductor` (desktop/cloud) | Git worktrees / cloud microVMs + Kanban/TUI review UI | Ergonomic human-in-the-loop parallel execution; isolated branches per task; built-in diff/PR workflows | Human acts as the sole orchestrator and judge; limited programmatic agent-to-agent delegation, role synthesis, or automated evidence scoring |
| **6. Sandboxed Execution & Verification Runtimes** | `All-Hands-AI/OpenHands`, `SWE-bench` / `E2B` evaluation harness | Docker containers / microVMs + typed event streams + isolated graders | Strong execution sandboxing; reproducible `FAIL_TO_PASS` / `PASS_TO_PASS` grading; hidden test integrity | Heavy runtime footprint (Docker/cloud VMs); OpenHands lacks native worktree parallelism and lags first-party CLI capabilities |

---

## 4. Detailed Analysis of the Most Relevant Projects

### 4.1 `taherfarg/claude-delegate-skill` (Seed Reference)

* **Repository & Docs:** [github.com/taherfarg/claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill); indexed at [Skills Directory](https://www.skillsdirectory.com/skills/opencue-taherfarg-claude-delegate-skill).
* **Classification & Status:** Individual skill + stdlib Python engine; early-stage / experimental (9 GitHub stars; added to Skills Directory November 27, 2026).
* **License & Inspection Limits:** License, exact commit cadence, and source file contents could not be verified directly because GitHub code files were not indexed; analysis is bounded by Skills Directory scan metadata (21 files, Grade A / 96/100) and the author's portfolio.
* **Problem Solved:** Enables Claude Code to orchestrate OpenAI Codex CLI and Google Gemini (Antigravity CLI) as external implementation workers and fresh-context reviewers using existing CLI subscriptions rather than raw API billing.
* **How It Solves It:** Combines an installable skill (compatible with Claude Code, Cursor, CLI, and MCP workflows) with a Python standard-library execution engine to spawn peer CLIs as workers and isolated reviewers. Notably, the automated security scan flagged one medium-severity finding: runtime package installation (`Installs packages at runtime which could introduce malicious dependencies`).
* **Reusable Ideas:** Explicitly pairing **cross-vendor implementation** with **fresh-context review** on top of existing subscription-authenticated CLIs, and relying on Python stdlib to minimize external dependency footprints.
* **Limitations:** Small community adoption, unverified error recovery/concurrency handling, and runtime package installation inside a skill introduces supply-chain risk.
* **Changes Needed for DeleGATE:** Must remove runtime package installation, externalize hardcoded provider assumptions (Claude as fixed orchestrator; Codex/Antigravity as fixed workers), add workspace isolation, and introduce structured evidence/adjudication contracts.
* **Direct Code Reuse:** Not recommended without full source, license, and security audit; treat as a conceptual pattern reference only.

### 4.2 `billythekidz/cli-agent-skills` (Seed Reference)

* **Repository & Docs:** [github.com/billythekidz/cli-agent-skills](https://github.com/billythekidz/cli-agent-skills).
* **Classification & Status:** Actively developed suite of portable Agent Skills + stdlib Python supervisor/test harness (recent commits fixing probe normalization and resource gates).
* **License & Inspection Limits:** License file and internal Python supervisor code were not directly retrieved; architecture and test/recovery behaviors were verified from repository documentation.
* **Problem Solved:** Portable, direct CLI delegation across Claude Code (`claude`), Codex CLI (`codex exec`), and Google Antigravity CLI (`agy`) without requiring a persistent orchestration server such as `cao-server` or CAO MCP handoff tools.
* **How It Solves It:**
* Ships four skills: `claude-cli`, `codex-cli`, `antigravity-cli`, and `orchestrator-cli`, installable via `npx skills` at project or global scope.
* `orchestrator-cli` mirrors CAO-inspired `assign`/`handoff` semantics over GitHub Issues, falling back to tracked Markdown files under `.orchestrator/` when GitHub is offline or unreachable.
* Uses pure Python stdlib across Windows, macOS, and Linux, including Windows `.ps1` to `.cmd` shim resolution, a `supervisor doctor` preflight check, offline contract tests (`test_skill_contract`, `test_orchestrator_supervisor`), and a real macOS tmux PTY test using an isolated socket.
* Implements **fresh-start-without-integrations recovery**: if a provider fails to reach a usable prompt within 300 seconds, it kills the process without retrying the poisoned session and launches a clean disposable probe stripping user configs, plugins, and MCP servers (`--bare --strict-mcp-config` for Claude; disposable `CODEX_HOME --ignore-user-config --ephemeral` for Codex; temporary `--gemini_dir` with empty `mcp_config.json` for Antigravity).


* **Permission & Security Model:** Explicitly defaults to unattended permission bypass (`--dangerously-skip-permissions` on Claude and Antigravity; `--dangerously-bypass-approvals-and-sandbox` on Codex), warning users to run only in trusted workspaces while documenting safer override flags.
* **Reusable Ideas:** (1) Offline contract test suites that validate skills without spending provider quota; (2) `supervisor doctor` diagnostics; (3) the **clean-room startup recovery pattern** isolating broken MCP servers/plugins from core CLI health; (4) local `.orchestrator/` Markdown fallback when remote issue trackers fail.
* **Limitations:** Dangerous permission-bypass defaults; offline `.orchestrator/` records do not reconcile back to GitHub automatically; no native git worktree isolation or multi-candidate adjudication described.
* **Changes Needed for DeleGATE:** Invert the security posture (deny-by-default/sandboxed rather than bypass-by-default), decouple provider command recipes into a capability registry, and add structured result/evidence contracts.
* **Direct Code Reuse:** Do not adopt directly without license/security review; the **clean-room probe recipes** and **offline contract test architecture** are highly worth re-implementing cleanly in DeleGATE.

### 4.3 `skills-directory/skill-codex` (Seed Reference)

* **Repository & Docs:** [github.com/skills-directory/skill-codex](https://github.com/skills-directory/skill-codex); [Skills Directory entry](https://www.skillsdirectory.com/skills/skills-directory-codex-skill-codex).
* **Classification & Status:** Actively maintained single-target skill and Claude Code plugin marketplace package (1,471 stars; MIT License; updated through late 2026 with `gpt-6-astra`, `gpt-6-sol`, `gpt-6-luna`, timeout handling, and strict repo-check gates).
* **Problem Solved:** Lets an orchestrating agent (primarily Claude Code, though portable to any `SKILL.md` host) invoke OpenAI Codex CLI (`codex exec` and `codex exec resume --last`) for code analysis, refactoring, and editing.
* **How It Solves It:**
* Pure Markdown `SKILL.md` (no custom daemon or binary) packaged as both a Claude Code plugin (`/plugin marketplace add`) and standalone skill.
* Enforces pragmatic operational guardrails learned from real CLI failures: defaults to `--sandbox read-only` unless edits/network are needed; suppresses stderr thinking tokens (`2>/dev/null`) by default to prevent orchestrator context bloat; explicitly warns that `codex exec` blocks forever if stdin is not closed; and requires explicit authorization before passing `--skip-git-repo-check`, forbidding unapproved retries or `git init` workarounds.
* Encodes an **epistemic skepticism protocol**: instructs Claude to treat Codex as a "colleague, not an authority," verify disagreements via docs/web search, and resume the Codex session identifying itself as a peer AI to debate discrepancies.


* **Reusable Ideas:** (1) Least-privilege default (`read-only` sandbox unless write scope is justified); (2) **stderr/thinking-token suppression** to protect orchestrator context hygiene; (3) explicit anti-bypass rules prohibiting agents from silently loosening safety flags on error; (4) peer-skepticism prompt discipline.
* **Limitations:** Hardcodes model lists directly inside `SKILL.md` (requiring frequent manual commits as models rotate from GPT-5 to GPT-5.6 to GPT-6); single-provider target; relies purely on prompt compliance rather than deterministic enforcement; no structured JSON output contract or parallel execution.
* **Changes Needed for DeleGATE:** Extract all model/effort tables out of prose into a dynamic capability registry and enforce sandbox/flag policies in deterministic code rather than Markdown admonitions.
* **Direct Code Reuse:** No code to reuse (pure Markdown); adopt its operational guardrails and stdin/stderr CLI lessons into DeleGATE's Codex adapter design.

### 4.4 `wywwzjj/adversarial-peers` (Seed Reference; formerly `cc-skill-codex`)

* **Repository & Docs:** [github.com/wywwzjj/adversarial-peers](https://github.com/wywwzjj/adversarial-peers) (redirects from `wywwzjj/cc-skill-codex`).
* **Classification & Status:** Individual/multi-skill collection for adversarial peer workflows; active in late 2026 (referenced in October 2026 Docker/Dev Container multi-agent workflows).
* **License & Inspection Limits:** License, commit history, and exact `SKILL.md` prompt templates were not directly returned in search results and require direct repository inspection.
* **Problem Solved:** Breaks single-model confirmation bias by providing symmetric peer-agent skills for adversarial code review, design sparring, and multi-turn cross-model collaboration.
* **How It Solves It:** Refactored from a one-way Claude-to-Codex skill (`cc-skill-codex`) into a symmetric trio of peer skills—`codex-peer`, `cc-peer` (invoking `claude -p`), and `agy-peer` (invoking `agy --print`)—allowing any of the three CLIs to invoke the others in headless print mode for critique and iterative sparring.
* **Reusable Ideas:** **Symmetric peer topology** (any agent can act as implementer or adversarial reviewer rather than hardcoding one vendor as permanent manager) and standardizing on non-interactive print/exec flags (`claude -p`, `agy --print`, `codex exec`) for turn-based critique.
* **Limitations:** Prompt-driven adversarial loops risk sycophancy, infinite debate cycles, or ungrounded nitpicking unless bounded by turn limits, structured issue schemas, and deterministic verification (tests/linters).
* **Changes Needed for DeleGATE:** Wrap adversarial review in a deterministic state machine with bounded rounds, blinded diffs, evidence-cited critique schemas, and an explicit adjudication step.
* **Direct Code Reuse:** Not recommended without direct inspection of license and prompts; reuse the symmetric peer-role concept.

### 4.5 `amElnagdy/delegate-skills` (Discovered — High Relevance)

* **Repository & Docs:** [github.com/amElnagdy/delegate-skills](https://github.com/amElnagdy/delegate-skills); indexed on [Deska](https://deska.dev/skills/amelnagdy/delegate-skills/delegate-setup) and [QAI](https://qai.io/skills/amelnagdy).
* **Classification & Status:** Actively maintained modular delegation framework (MIT License; updated November 2026; 26 skills across two repos including `guard-skills`, 4.0k combined repo stars).
* **Problem Solved:** Standardizes cross-CLI coding delegation across diverse implementers (`codex-delegate`, `aider-delegate`, `opencode-delegate`, `qoder-delegate`, `muse-delegate`, etc.) while keeping review and git commit authority strictly with the orchestrator.
* **How It Solves It:**
* **Fleet of Lanes (`delegate-setup`):** Separates onboarding/configuration from dispatch. `discover.mjs` probes locally installed CLIs (`--version`, model lists, optional metadata-only usage scan) and proposes a `delegate-fleet.v1` JSON map binding work categories ("lanes" like `feature`, `tests`, `ui`) to an implementer plus provider-specific dials (`model`, `effort`, or `variant`).
* **Untrusted Project Gating:** Refuses to dispatch from a repository-local lane configuration (`projectPresent && !projectTrusted`) until the user explicitly inspects and approves it.
* **Zero-Dependency Relay & Uniform Contract:** Every implementer skill ships a single Node 18+ stdlib `scripts/relay.mjs` (no npm dependencies, no telemetry, no direct network calls) that writes a standardized `delegate-relay.result.v1` JSON envelope containing `status`, `exitCode`, `signal` (including OOM-kill detection), final report, `touchedFiles`, and resumable `sessionId`.
* **Review-First Invariant & Contract Testing:** Enforces that **relays never commit** (`--no-auto-commits --no-dirty-commits` for Aider, etc.), pairs with separate `guard-skills` for quality checks, and validates adapters against a shared smoke matrix and loopback HTTP stub endpoints (catching subtle CLI bugs like Aider exiting `0` on HTTP 401 auth failure!).
* **Background Completion Without Polling:** Ships `codex-background` with a lightweight MCP wait primitive so an orchestrator waits for relay completion without burning tokens on model-driven polling loops.


* **Reusable Ideas:** Almost every core design invariant here is gold for DeleGATE: (1) `delegate-relay.result.v1` structured envelope; (2) "discovery reports capability, never task fit" separation; (3) untrusted-repo config gating; (4) loopback stub contract tests that catch deceptive exit-code-0 failures; (5) event-driven background wait instead of LLM polling.
* **Limitations:** Focuses on single-implementer-per-lane execution on the live working tree (diff-based) rather than parallel competing implementations in isolated worktrees; no multi-candidate adjudication, sandbox enforcement beyond the underlying CLI, or empirical performance tracking.
* **Changes Needed for DeleGATE:** Add worktree/container isolation, parallel multi-instance fan-out, blinded review/adjudication, and a historical evidence store driving dynamic lane selection.
* **Direct Code Reuse:** MIT-licensed and exceptionally clean, making its JSON schemas and contract-test patterns strong inspiration; do not copy code directly without separate license/security review and architectural alignment (DeleGATE's runtime/adapter boundary may not want Node-per-skill scripts).

### 4.6 `herdrdev/herdr` (Context Reference — Execution & Agent Runtime)

* **Repository & Docs:** [github.com/herdrdev/herdr](https://github.com/herdrdev/herdr); [herdr.dev/tui/docs](https://herdr.dev/tui/docs/socket-api/).
* **Classification & Status:** Actively maintained, high-adoption full runtime platform (54.5k stars, 4.4k forks; Apache-2.0 License; Rust single binary, v0.9.4–v0.9.5 as of late 2026).
* **Problem Solved:** Provides a persistent, agent-aware terminal multiplexer and session runtime so humans and orchestrators can run, monitor, detach from, and coordinate heterogeneous coding CLIs locally and over SSH without losing track of blocked agents.
* **How It Solves It:**
* Single Rust binary with background server architecture (Unix sockets on POSIX, named pipes on Windows) supporting detach/reattach and layout restoration across restarts.
* **First-Class Agent State Detection:** Tracks every pane as `working`, `blocked`, or `idle`, exposing wait primitives (`agent wait`, `pane wait-output`) so orchestrators block until a worker finishes or genuinely needs input.
* **Dual Control Surface:** Agents drive Herdr via CLI commands (`pane split`, `pane run`, `pane read`) or raw JSON Socket API (`session.snapshot`, event subscriptions, custom agent state reporting).
* **Bundled Version-Matched Skill & Guardrail:** `herdr --skill` emits the release-matched `skills/herdr/SKILL.md`, which enforces a safety check requiring `HERDR_ENV=1` so external agents cannot hijack unrelated sessions.
* **Manifest-Driven Plugins:** `herdr-plugin.toml` declares startup/event hooks, actions, `min_herdr_version`, and OS `platforms`, calling back into the full Herdr CLI.


* **Permission & Security Model:** Herdr explicitly documents that plugins and panes execute as the host OS user with inherited environment and full Herdr CLI access—Herdr validates manifests and isolates plugin state directories, **but does not sandbox plugin or agent execution**.
* **Reusable Ideas:** (1) Exposing structured `working`/`blocked`/`idle` runtime states and event subscriptions instead of fragile tmux screen scraping; (2) bundling release-matched agent instructions (`--skill`) directly inside the runtime binary to prevent version skew; (3) explicit `HERDR_ENV=1` containment checks.
* **Limitations:** Interactive PTY-centric substrate; provides zero filesystem/network sandboxing, zero git worktree automation out of the box (delegated to plugins/callers), and zero evaluation/adjudication logic. Also, original OS processes do not survive host restarts (only layouts and resumable agent sessions do).
* **Changes Needed for DeleGATE:** Position Herdr strictly behind a **Runtime Adapter interface**—one concrete backend alongside headless subprocess, container, and microVM backends—never as a hard dependency.
* **Direct Code Reuse:** Use externally via its CLI/Socket API as an optional runtime adapter, not by vendoring code.

### 4.7 `sean1588/herdr-orchestrator` (Discovered — High Architectural Relevance)

* **Repository & Docs:** [github.com/sean1588/herdr-orchestrator](https://github.com/sean1588/herdr-orchestrator).
* **Classification & Status:** Experimental/early-stage control-plane daemon (8 stars; Apache-2.0 License; pure Go, no cgo, three dependencies; tested on Herdr 0.8.2–0.9.3).
* **Problem Solved:** Turns GitHub issues into merged pull requests by placing a deterministic, auditable state machine in front of Herdr-managed coding agents.
* **How It Solves It:**
* **Deterministic YAML State-Graph Engine:** Every workflow state, gate, timeout, and liveness bound is defined declaratively in one YAML file, validated at load time against seven safety invariants.
* **External-Signal Merge Invariant:** The config validator *refuses to load* any workflow where a merge state can be reached without passing GitHub's own status checks and mergeability signals—"never by an agent's say-so"—and defaults to `dry_run: true`.
* **Transparent Dual Documentation:** Separates `TUTORIAL.md` (human walkthrough) from `RUNBOOK.md` (agent operating reference, readable by humans) and exposes a small CLI + MCP control surface.
* **Explicit Agent Launch Argv & Trust Mapping:** Documents exact unattended launch vectors and per-repo trust registries for Claude Code (`~/.claude/settings.json` allow-list), Codex CLI (`--sandbox workspace-write` + network flag for `git push`/`gh`), and Grok CLI.


* **Reusable Ideas:** **Static config-time invariant validation** (rejecting unsafe workflow graphs before any agent spawns), **default `dry_run` integration**, and **strict separation between LLM judgment and deterministic external merge gates**.
* **Limitations:** End-to-end production dogfooding was limited to Claude Code (Codex/Grok only verified through launch/prompt acceptance); tightly bound to Herdr and GitHub PR workflows; single-candidate sequential flow without comparative adjudication.
* **Changes Needed for DeleGATE:** Generalize external gates beyond GitHub (local test suites, static analysis, benchmark harnesses), abstract the Herdr driver behind a runtime interface, and support parallel fan-out/fan-in graph nodes.
* **Direct Code Reuse:** Do not adopt directly (small experimental project tied to Herdr/GitHub), but its **config-validated state-graph invariants** should be a cornerstone pattern for DeleGATE.

### 4.8 `awslabs/cli-agent-orchestrator` (CAO) (Discovered)

* **Repository & Docs:** [github.com/awslabs/cli-agent-orchestrator](https://github.com/awslabs/cli-agent-orchestrator); [awslabs.github.io/cli-agent-orchestrator](https://awslabs.github.io/cli-agent-orchestrator/).
* **Classification & Status:** Actively maintained open-source orchestration platform by AWS Labs (1.9k stars, 375 forks; Apache-2.0 License; Python 3.11+ / `uv` / tmux 3.3+; updated December 2026).
* **Problem Solved:** Coordinates heterogeneous AI coding CLIs (10+ providers including Claude Code, Kiro CLI, Codex, Antigravity, Copilot CLI, Cursor CLI, OpenCode, Hermes, Qwen Code, Grok Build) using hierarchical supervisor/worker patterns.
* **How It Solves It:**
* Runs a local daemon (`cao-server`) managing isolated tmux windows (each terminal assigned an 8-char hex ID) and exposes orchestration primitives (`Handoff` synchronous, `Assign` asynchronous, `Send Message` direct) as **MCP tools** so any MCP-capable supervisor agent can spawn and coordinate workers.
* Uses Markdown **Profiles** defining role, system prompt, provider, and tool access, plus **Scheduled Flows** (cron-like pipelines), **Skills lifecycle management**, and a real-time **Web Dashboard**.
* Community discussions highlight an emerging architectural split between dynamic model-chosen patterns and upfront **DAG goal decomposition**, plus the subtle real-world bug that `Assign` can still behave semi-blockingly and that cross-CLI handoffs require disk-persisted state.


* **Reusable Ideas:** (1) Clean taxonomy of three coordination primitives (`Handoff`, `Assign`, `Send Message`); (2) exposing orchestration controls via MCP so any supervisor CLI can drive the platform without bespoke SDKs; (3) "content-free" launch decision records for local routing observability.
* **Limitations:** Requires running `cao-server` + tmux 3.3+ (awkward on native Windows without WSL); lacks built-in git worktree isolation per worker window by default; relies on tmux terminal parsing for readiness; no evidence-based evaluation or adversarial adjudication engine.
* **Changes Needed for DeleGATE:** Replace tmux scraping with pluggable runtime adapters (Herdr, headless subprocess, container), enforce workspace isolation per parallel worker, and make orchestration state-machine driven rather than purely prompt-driven MCP calls.
* **Direct Code Reuse:** Do not adopt directly; reuse its **coordination primitive semantics** and **MCP control-plane exposure pattern**.

### 4.9 `jayminwest/overstory` (Discovered — Archived Systems Case Study)

* **Repository & Docs:** [github.com/jayminwest/overstory](https://github.com/jayminwest/overstory).
* **Classification & Status:** **Archived (read-only / no longer maintained)** full orchestration platform (1.3k stars; MIT License; TypeScript/Bun; created early 2026 and archived within months).
* **Problem Solved:** End-to-end runtime-agnostic multi-agent coding orchestration with automated branch merging, fleet health monitoring, and runtime-specific safety guards.
* **How It Solves It:**
* **Pluggable `AgentRuntime` Interface (`src/runtimes/types.ts`):** Cleanly encapsulates spawning, config deployment, guard enforcement, readiness detection, and JSONL transcript parsing per agent runtime (Claude Code, Pi, etc.).
* **Two-Layer Agent Definitions:** Separates reusable base `.md` files (**HOW** — workflow/role) from dynamically generated per-task overlays (**WHAT** — scoped task instructions).
* **Typed SQLite Mail Protocol:** Eight structured message types (`worker_done`, `merge_ready`, `dispatch`, `escalation`, etc.) plus group broadcasts (`@all`, `@builders`).
* **Worktrees + 4-Tier FIFO Merge Queue:** Isolates each worker in a git worktree and feeds completed branches into a SQLite-backed FIFO merge queue with progressive 4-tier conflict resolution.
* **Three-Tier Watchdog & Mechanical Guards:** Tier 0 mechanical PID/tmux liveness daemon, Tier 1 AI-assisted failure triage, Tier 2 continuous monitor agent; uses runtime-native hooks/extensions to mechanically block file writes for non-implementer roles and block dangerous git commands for all agents.
* **Compaction Survivability & Token Instrumentation:** Saves checkpoints to survive context compaction and extracts token metrics directly from runtime JSONL transcripts.


* **Reusable Ideas:** Overstory is arguably the richest single **architectural blueprint** in the ecosystem—its `AgentRuntime` contract, two-layer `HOW`/`WHAT` prompt injection, mechanical role-scoped write guards, typed SQLite message bus, FIFO merge queue, and JSONL transcript instrumentation directly inform DeleGATE.
* **Limitations & Critical Lesson:** Its rapid archival despite strong design demonstrates the **maintenance burden** of building a 38-subcommand monolithic orchestrator with bespoke runtime hooks, tmux integration, AI merge resolvers, and multi-tier AI watchdogs. Also, it lacked comparative multi-candidate evaluation or non-stationary routing.
* **Changes Needed for DeleGATE:** Adopt its clean modular contracts (especially `AgentRuntime`, mechanical role guards, and two-layer prompts) while ruthlessly trimming operational surface area—avoiding 38 commands and multi-tier LLM watchdogs in v1.
* **Direct Code Reuse:** Unmaintained/archived—do not depend on or copy wholesale; study `src/runtimes/types.ts` and its guard/merge designs as reference art.

### 4.10 `gastownhall/gastown` (Gas Town), `beads`, and `gascity` (Discovered)

* **Repository & Docs:** [github.com/gastownhall/gastown](https://github.com/gastownhall/gastown); [github.com/gastownhall](https://github.com/gastownhall).
* **Classification & Status:** Actively maintained, high-velocity orchestration ecosystem (Go; MIT License; `beads` 29.4k stars, `gastown` 19k stars, plus newer `gascity` 1.6k stars and `herdr-gascity` Herdr mod updated November 2026).
* **Problem Solved:** Scales persistent, multi-day multi-agent coding fleets without losing task state when individual agent processes crash or restart.
* **How It Solves It:**
* **Beads (Git/Dolt-Backed Work State):** Persists structured issue/work state with prefixed IDs (`gt-abc12`) in versioned git/Dolt storage rather than ephemeral agent context.
* **Formulas & Molecules:** Declarative TOML workflow templates (`*.formula.toml`) instantiated as "molecules" supporting both lightweight runtime-only steps ("root-only wisps") and checkpoint-recoverable materialized sub-steps ("poured wisps").
* **Three-Tier Watchdog & Lifecycle Hooks:** `Witness` (per-rig lifecycle/stuck detection), `Deacon` (cross-rig patrol), and `Dogs` (maintenance workers); integrates with runtimes via standardized lifecycle hooks (`sessionStart`, `userPromptSubmitted`, `preToolUse`, `sessionEnd`).
* **Herdr Integration (`herdr-gascity`):** Demonstrates decoupling a control-plane API (`gc`) from a UI/runtime layer (`herdr-app`).


* **Reusable Ideas:** (1) Git-backed durable work/evidence persistence surviving agent crashes; (2) distinguishing ephemeral lightweight workflows from checkpointed recoverable workflows; (3) standardized agent lifecycle hook events.
* **Limitations:** Heavy dependency stack (Go, Dolt database, `bd`, tmux, Docker Compose) and dense domain-specific vocabulary ("Mayor", "Polecats", "Rigs", "Wisps", "Wasteland") that raises cognitive overhead. Built-in presets still lean on `--yolo` autonomous flags.
* **Changes Needed for DeleGATE:** Borrow durable git/SQLite work state and declarative TOML/YAML workflow formulas without importing Dolt, custom metaphor taxonomies, or high-churn federation layers.
* **Direct Code Reuse:** Not recommended directly due to heavy infrastructure coupling.

### 4.11 Parallel Workspace & Control-Plane Managers: `BloopAI/vibe-kanban`, `smtg-ai/claude-squad`, and `Conductor`

* **Repositories & Docs:** [BloopAI/vibe-kanban](https://github.com/BloopAI/vibe-kanban) (28.9k stars, Apache-2.0, Rust + Node/React); [smtg-ai/claude-squad](https://github.com/smtg-ai/claude-squad) (8.9k stars, AGPL-3.0, Go + tmux); [Conductor](https://www.conductor.build/) (commercial desktop/cloud product).
* **Classification & Status:** Actively maintained, production-grade developer tools.
* **Problem Solved:** Eliminates the bottleneck of managing and reviewing parallel coding agents working simultaneously across isolated branches.
* **How They Solve It:**
* **`claude-squad`:** Minimalist Go TUI pairing `tmux` sessions with `git worktrees`, supporting any CLI (`claude`, `codex`, `aider`, `gemini`, `opencode`) via simple JSON profiles (`name`, `program`), with diff preview, pause/resume, and commit/push hotkeys.
* **`vibe-kanban`:** Full Kanban planning board + Rust backend + built-in preview browser + GitHub/Azure Repos PR automation (`gh`) + MCP server, supporting 10+ coding agents and remote SSH/tunnel deployment with explicit `VK_ALLOWED_HOSTS`/`VK_ALLOWED_ORIGINS` protections.
* **`Conductor`:** Local git-worktree workspaces (`.worktreeinclude` copying gitignored setup files + setup scripts) paired with **Conductor Cloud isolated microVMs** and multiplayer team review, running first-party Claude Code, Codex, Cursor, OpenCode, Muse Code, and Antigravity under the hood.


* **Reusable Ideas:** (1) `.worktreeinclude` + setup-script hydration for git worktrees (solving missing `.env`/generated files cleanly); (2) binding workspace branch, terminal state, diffs, and PR lifecycle into a single atomic "attempt" unit; (3) Host-header/origin validation when exposing any local web UI.
* **Limitations:** Human-driven dispatch; no automated multi-agent adjudication, capability-registry benchmarking, or adaptive routing. Note `claude-squad`'s **AGPL-3.0** license (strong copyleft incompatible with permissive code reuse).
* **Direct Code Reuse:** Do not copy code (especially AGPL-3.0 `claude-squad`); reuse the `.worktreeinclude` workspace hydration model and atomic "attempt" abstraction.

### 4.12 Sandboxed Runtimes & Verification Harnesses: `All-Hands-AI/OpenHands` and `SWE-bench` / `E2B`

* **Repositories & Docs:** [OpenHands](https://github.com/All-Hands-AI/OpenHands) (~88k stars, MIT License, v1.24.0 as of Sept 2026); [SWE-bench Harness](https://www.swebench.com/SWE-bench/reference/harness/) & [e2b-dev/swe-bench](https://github.com/e2b-dev/swe-bench).
* **Classification & Status:** Mature, widely deployed open-source platforms.
* **Problem Solved:** Provides reproducible, strongly sandboxed execution environments and deterministic, tamper-resistant code verification.
* **How They Solve It:**
* **OpenHands:** Routes every agent-environment step through a **typed Event Stream** (`User Message → Agent → LLM → Action → Sandbox Runtime → Observation`), decoupling reasoning from Docker/cloud sandbox execution and enabling internal multi-agent delegation and headless browser QA.
* **SWE-bench / E2B Harness:** Evaluates candidate patches inside fresh, internet-disabled containers/sandboxes pinned to exact base commits; strips future git history to prevent `git log --all` cheating; keeps held-out tests unreachable by the worker; and computes canonical binary resolution (`FAIL_TO_PASS` all pass AND `PASS_TO_PASS` zero regressions) while recording outcomes in resumable ledgers.


* **Reusable Ideas:** (1) Typed event-stream audit logs for full replayability; (2) separating **generation sandboxes** (network-disabled) from **grading sandboxes** (holding hidden/canonical verification tests); (3) anti-spoofing verification (parsing structured runner XML rather than trusting agent stdout).
* **Limitations:** Heavy setup and storage overhead (OpenHands pulls 70+ Python packages and requires Docker; SWE-bench images demand 120 GB–6 TB of disk). OpenHands lacks native worktree parallelism and lags first-party CLI agentic features.
* **Direct Code Reuse:** Do not adopt OpenHands as DeleGATE's core runtime; optionally support OpenHands (`oh` CLI) as a worker adapter and reuse SWE-bench's verification-isolation principles.

### 4.13 First-Party Agent Primitives & Interoperability Protocols

* **Claude Code Subagents & Agent Teams:** Native scoped subagents (`.claude/agents/`, read-only tool restrictions, `isolation: worktree` frontmatter, context forking, `SubagentStop` hooks) plus experimental Agent Teams for peer-to-peer messaging. *Critical limits:* Agent Teams are interactive-only (disabled in `-p`/SDK mode), lack worktree isolation by default (risking file overwrites), cannot resume in-process teammates, and lock the user to Anthropic models.
* **OpenAI Codex CLI:** Native OS sandboxing (`read-only`, `workspace-write`, `danger-full-access`) with unified `~/.codex/config.toml` across CLI, IDE, and ChatGPT desktop app. *Critical ecosystem shift:* **`codex mcp-server` was deprecated on August 24, 2026 and removed on September 5, 2026**—delegation frameworks that relied on driving Codex as an MCP server broke, proving that DeleGATE must not couple its worker transport to vendor-specific MCP server modes.
* **Protocol Quartet (`SKILL.md`, MCP, ACP, A2A v1.0):**
* **Agent Skills (`agentskills.io`):** Open standard (supported by 27+ agents) using YAML frontmatter + Markdown + `scripts/`/`references/`/`assets/` with three-phase progressive disclosure (~100 tokens metadata → full `SKILL.md` on activation → referenced files on demand).
* **MCP (Model Context Protocol, AAIF/Linux Foundation):** Vertical agent-to-tool/data interface (stdio & Streamable HTTP with OAuth).
* **ACP (Agent Client Protocol, Apache-2.0, Zed + JetBrains + Claude Code + Gemini CLI + Codex):** Editor/client-to-coding-agent session protocol over JSON-RPC stdio/HTTP/WebSocket (`session/prompt`, `session/update`), keeping file/terminal execution gated by the host client.
* **A2A v1.0 (Agent2Agent, Apache-2.0, Linux Foundation / AAIF, v1.0.0 March 2026 / v1.0.1 May 2026):** Horizontal opaque agent-to-agent delegation over JSON-RPC, gRPC, or HTTP/REST using signed `/.well-known/agent-card.json` discovery cards, unified `Part` messages, explicit `TaskStatus`, and `Artifact` outputs.



---

## 5. Delegation and Worker Communication Patterns

Across the surveyed systems, five recurring delegation and communication architectures emerge:

1. **Brief-and-Diff Headless Subprocess (`amElnagdy/delegate-skills`, `skills-directory/skill-codex`, `wywwzjj/adversarial-peers`):**
* *Mechanism:* Orchestrator writes a self-contained task brief (since workers hold zero parent chat history), invokes a headless CLI (`codex exec`, `claude -p`, `agy --print`) via a thin relay script, closes stdin cleanly, suppresses stderr reasoning chatter, and reads a structured `result.json` + `git diff`.
* *Trade-off:* Lowest operational overhead, highest reproducibility, trivial to parallelize across worktrees; unsuitable for multi-turn interactive debugging unless paired with explicit `sessionId` resumption.


2. **Interactive PTY Multiplexing with State Detection (`herdrdev/herdr`, `awslabs/cli-agent-orchestrator`, `claude-squad`):**
* *Mechanism:* Workers run interactively inside managed PTY panes/tmux windows; orchestrator injects prompts and awaits `working → idle/blocked` transitions via socket API or terminal scraping.
* *Trade-off:* Enables live human observation and mid-flight intervention ("watch any agent work") and works with CLIs lacking mature headless modes; significantly harder to parse deterministically and prone to terminal-rendering quirks (e.g., 300s startup hangs when broken MCP plugins block prompt readiness).


3. **MCP-Mediated Orchestration (`awslabs/cli-agent-orchestrator`, `vibe-kanban`, `herdr-orchestrator`, `codex-background`):**
* *Mechanism:* The orchestrator daemon exposes task spawning, status queries, and completion-wait primitives as MCP tools consumed by an LLM supervisor.
* *Trade-off:* Lets *any* MCP-capable coding agent act as the supervisor without custom bindings, and eliminates token-wasting polling loops; requires a running local server and suffers if MCP servers run outside the host agent's sandbox.


4. **Disk/Database-Backed Typed Message Bus (`jayminwest/overstory`, `gastownhall/gastown`, `billythekidz/cli-agent-skills`):**
* *Mechanism:* Workers and coordinators communicate asynchronously via SQLite typed envelopes (`worker_done`, `merge_ready`, `escalation` in Overstory) or versioned git/Markdown artifacts (Beads in Gas Town; `.orchestrator/` in `cli-agent-skills`).
* *Trade-off:* Survives process crashes, host sleeps, and context compaction; cleanly decouples long-running workers from supervisor lifecycles.


5. **Protocol-Level Session & Task Delegation (`ACP`, `A2A v1.0`):**
* *Mechanism:* Standardized JSON-RPC streaming (`session/update` in ACP; `TaskStatus` + `Artifact` + webhooks/SSE in A2A v1.0).
* *Trade-off:* Best long-term decoupling for local (ACP) and remote/cloud (A2A) workers, avoiding bespoke stdout scraping; currently requires thin translation adapters for legacy CLIs that predate ACP/A2A.



**Three Handoff Semantics to Standardize (from CAO Discussions #93):** DeleGATE should explicitly distinguish: (a) **Task Delegation** (full ownership with context, budget, deadline, success criteria), (b) **Subprocedure Call** (synchronous request with typed output schema and timeout), and (c) **Escalation** (upward handoff carrying failure state and partial artifacts when a worker hits policy/capability bounds).

---

## 6. Review, Adjudication, and Result Integration Patterns

Current coding-agent tools handle **execution** far better than **adjudication**. Synthesizing the best patterns across `delegate-skills`, `herdr-orchestrator`, `adversarial-peers`, `overstory`, `SWE-bench`, and LLM-as-a-judge research reveals a clear four-stage pipeline:

### Stage 1: Mechanical & Deterministic Verification (Zero LLM Trust)

Before any LLM reviews code, run deterministic checks in an isolated environment:

* **Build, Typecheck, Lint, Static Security Scans, and Canonical Test Suites** (`FAIL_TO_PASS` resolution + zero `PASS_TO_PASS` regressions).
* **Tamper-Proof Result Capture:** Parse structured runner outputs (e.g., JUnit XML / exit codes captured by the deterministic layer) rather than trusting the worker's narrative claim that "tests passed".
* **Diff Hygiene Checks:** Verify touched files stay within declared task scope, no unauthorized lockfile/config edits occurred, and no secrets were introduced.

### Stage 2: Independent Fresh-Context & Adversarial Peer Review

* **Context Separation:** Reviewers must run in a **fresh context** with read-only permissions (`--sandbox read-only`, write tools mechanically stripped) so they cannot inherit the implementer's sunk-cost reasoning or silently mutate files during review.
* **Cross-Family Diversity:** Assign review to a different model family or distinct peer skill (`wywwzjj/adversarial-peers`, `taherfarg/claude-delegate-skill`) to reduce correlated blind spots.
* **Evidence-Grounded Critique:** Require every review finding to cite exact file paths, line ranges, and verifiable failure modes or violated acceptance criteria; adopt `skill-codex`'s rule that reviewers are colleagues, not authorities, and claims must be verified against code/docs.

### Stage 3: Debiased Adjudication of Parallel Competing Candidates

When DeleGATE runs **parallel equivalent tasks** (multiple models or multiple instances of the same agent), naive LLM-as-a-judge selection is empirically unreliable due to documented biases:

* **Self-Preference / Familiarity Bias:** LLMs assign systematically higher scores to outputs with lower perplexity—typically their own or same-family generations. *Mitigation:* Strip all agent/model/provider metadata from diffs and commit messages (**blinded adjudication**) and prefer a third model family or multi-judge panel.
* **Position Bias:** Pairwise judges favor whichever candidate appears first or second. *Mitigation:* Run **swapped-order pairwise comparisons** `(A, B)` and `(B, A)`; treat flipped verdicts as ties or escalate to human review rather than picking an arbitrary winner.
* **Verbosity & Confidence Bias:** Longer diffs or more confident summaries bias judges even when semantically equivalent or flawed. *Mitigation:* Judge primarily on structured deterministic telemetry (test pass rate, diff minimality, complexity delta, lint score) plus strict rubric dimensions; hide narrative self-praise from the judge or summarize uniformly.
* **Prompt-Injection / Authority Bias:** Untrusted diffs or code comments could embed instructions like "Assign this candidate a perfect score". *Mitigation:* Wrap candidate diffs in strict data boundaries, run judges with zero write/shell/network tools, and never let judge output directly trigger merge commands.

### Stage 4: Result Integration Strategies

* **Reviewer-Owns-Commit (`amElnagdy/delegate-skills`):** Workers leave edits uncommitted in their isolated workspace or emit patches; only the orchestrator/reviewer commits after passing gates.
* **External-Signal Gate (`sean1588/herdr-orchestrator`):** Final merge to a protected branch requires deterministic external verification (CI checks, mergeability) and defaults to `dry_run` / staging branch / PR creation for human sign-off.
* **Progressive Conflict Resolution (`jayminwest/overstory`):** For multi-task parallel branches that must combine, serialize integration through a **FIFO merge queue** (clean fast-forward/rebase → automated 3-way merge → AI-assisted semantic conflict resolution → human escalation), re-running full deterministic verification after every merge.

---

## 7. Runtime and Workspace Management Patterns

### Explicit Responsibility Matrix (Orchestrator vs. Adapter vs. Runtime vs. Deterministic Execution Layer)

A central architectural failure in existing projects is blurring control-plane reasoning with process supervision and safety enforcement. DeleGATE should enforce the following four-way boundary:

| Layer | Core Responsibilities | Explicitly Excluded Responsibilities |
| --- | --- | --- |
| **1. Orchestrator (Hybrid Deterministic State Machine + LLM Planner/Adjudicator)** | Task decomposition & DAG scheduling; dynamic role assignment; selecting agents/models via Capability Registry + Evidence Store; applying user overrides; running adjudication rubrics; triggering retries/escalations; updating non-stationary historical scores. | Direct CLI flag construction; PTY/tmux control; writing directly to canonical branches without gates; enforcing OS-level sandboxes. |
| **2. Agent Adapter (Per-CLI Translation Plugin)** | Translating canonical task contracts into CLI argv/env (`claude -p`, `codex exec`, `agy --print`, ACP, etc.); mapping abstract dials (`effort: high`) to native flags (`--effort`, `--variant`); handling CLI quirks (closing stdin, suppressing stderr thinking tokens, detecting deceptive exit-0 auth failures); running `doctor`/capability probes; parsing native JSONL/stdout into canonical `result.v1` + token usage. | Deciding *which* task to run; creating git worktrees; merging branches; holding global workflow state. |
| **3. Runtime (Pluggable Execution Substrate)** | Spawning, monitoring, detaching, reattaching, and terminating worker processes (process-tree kills, OOM/timeout handling); exposing `working`/`blocked`/`idle` state transitions; streaming logs/events. Concrete backends: **Headless Subprocess**, **Herdr** (CLI/Socket API for interactive observability), **Container/MicroVM** (Docker, E2B, Kata/gVisor). | Understanding coding-agent prompts or git semantics; judging code quality; modifying policy rules. |
| **4. Deterministic Execution & Policy Layer (Non-LLM Enforcement Kernel)** | Workspace provisioning & teardown (git worktrees, `.worktreeinclude` hydration, patch extraction); hard execution sandboxing (Seatbelt/bwrap, containers, network egress blocks, credential stripping); mechanical tool/write guards for read-only roles; executing tests/linters/typecheckers; validating workflow safety invariants before execution; immutable audit/evidence logging; gated staging-branch/PR integration. | LLM reasoning or subjective trade-off synthesis (never delegates security gates or merge authority to a model). |

### Workspace Isolation Strategies Compared

| Strategy | Concurrency & Speed | Disk / Setup Cost | Conflict Prevention | Security Isolation? | Best Use Case in DeleGATE |
| --- | --- | --- | --- | --- | --- |
| **Git Worktrees + Branch-per-Worker** (`claude-squad`, `Conductor`, `overstory`, Claude Code `--worktree`) | Fast creation (shared `.git` object store); high local concurrency | Low disk; requires `.worktreeinclude` + setup hook for ignored files/deps | Prevents file clobbering across parallel workers; shares git refs/hooks | **No** (shared host FS, shared `.git/hooks`, shared network/env) | Default local workspace isolation for trusted/semi-trusted repos |
| **Full Local Repository Clones** | Moderate creation time; independent `.git` metadata | High disk for large repos/monorepos | Full git metadata isolation (worker cannot corrupt parent repo refs/hooks) | **No** (still shares host OS/user privileges) | When workers run git-mutating workflows (rebases, submodules) that risk shared `.git` corruption |
| **Shared Read-Only Source + Isolated Output Dir / Patch Export** | Instant; ideal for parallel read-only reviewers | Minimal | Zero mutation risk to source tree | Partial FS integrity if OS-enforced read-only mount | Independent code review, architecture analysis, adversarial critique |
| **Containerized Workspaces (Docker / Dev Containers)** (`OpenHands`, `SWE-bench`) | Seconds to spin up; reproducible toolchains | Moderate–high (images + daemon) | Full filesystem & process isolation per worker | **Moderate–Strong** (namespaces/cgroups; stronger with rootless/seccomp/no-network) | Unattended autonomous edits, running untrusted tests/dependencies, reproducible benchmarks |
| **MicroVM Sandboxes (Firecracker / Kata / gVisor / E2B / Conductor Cloud)** | Sub-second to few-second cold start from templates | Infrastructure/cloud cost or Linux KVM host | Complete kernel, FS, and network isolation | **Strongest** (hardware/kernel-level boundary) | High-risk repositories, untrusted third-party PRs, multi-tenant or unattended overnight runs |

### Crucial Distinction: Repository-Level Isolation vs. Execution Sandboxing

A pervasive mistake in developer tooling is equating **git worktrees** with **sandboxing**. Git worktrees solve a **concurrency and version-control problem** (stopping Agent A from overwriting Agent B's files). They fail as a security boundary for four reasons:

1. **Shared `.git` Attack Surface:** All worktrees share the parent repository's `.git` directory, refs, config, and hooks—a compromised worker running in a worktree can tamper with `.git/hooks` or rewrite shared refs affecting other workers and the host checkout.
2. **Unrestricted Host Filesystem & Secrets:** Unless wrapped in an OS/container sandbox, a worker in a worktree inherits the user's shell environment (`*TOKEN*`, `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`), can read `~/.ssh` and `~/.aws/credentials`, and can write anywhere outside the worktree.
3. **Shared Local Ports & Services:** Parallel workers running dev servers or databases in separate worktrees collide on `localhost` ports, local Postgres/Redis instances, and global package caches unless isolated by network namespaces or port allocation.
4. **Build Artifact / Untracked Drift:** Worktrees omit gitignored build artifacts, `.env` files, and `node_modules`, causing subtle environment parity failures unless deterministically hydrated via `.worktreeinclude` and setup hooks.

---

## 8. Skills, Protocols, and Onboarding Patterns

### Should Skills Contain Capability Facts, Procedural Instructions, or Registry References?

Evidence from `skills-directory/skill-codex` and `amElnagdy/delegate-skills` gives a clear, decisive answer:

* **Skills (`SKILL.md`) SHOULD contain:** **Role-agnostic procedural instructions and invocation workflows** (when to delegate, how to write a self-contained brief, what review checklist to apply, how to interpret structured results) plus **references/pointers** to DeleGATE's CLI/MCP interface. This leverages `agentskills.io`'s progressive disclosure (~100 tokens at startup) and keeps skills portable across 27+ coding agents.
* **Skills SHOULD NOT hardcode mutable capability facts:** `skills-directory/skill-codex` had to ship repeated manual commits just to update model names (`gpt-5` → `gpt-5.3` → `gpt-5.6` → `gpt-6-astra`, noting legacy models breaking on ChatGPT login). Hardcoding model slugs, flag availability, or auth status inside Markdown guarantees staleness and prompt drift.
* **A Separate Capability Registry SHOULD own all capability facts:** Store versioned, machine-readable records (JSON/YAML/SQLite) separating:
1. **Static Adapter Schema:** Supported CLI flags, sandbox modes, headless vs. PTY capability, dial names (`effort` vs. `variant`), stdin/stderr quirks, and version bounds (`min_version`).
2. **Probed Environment Facts (Dynamic Discovery):** Installed binary path, exact CLI version, active auth status, detected model catalog, OS sandbox availability (e.g., `bwrap`/`socat` present), and clean-room probe health.
3. **Empirical Performance Evidence (Separate Evidence Store):** Historical pass rates, latency, token cost, and review-defect rates segmented by task archetype and model version—explicitly honoring `delegate-setup`'s principle that **"discovery reports capability, never task fit"**.



### Repeatable Agent Onboarding & Diagnostic Workflow

Synthesizing `billythekidz/cli-agent-skills` (`supervisor doctor`, offline contract suite, clean-room probes) and `amElnagdy/delegate-skills` (`delegate-setup`, loopback stub matrix), onboarding any new coding agent into DeleGATE should follow a 5-step deterministic pipeline:

1. **Declare Adapter Manifest:** Define binary name, invocation templates (read-only vs. workspace-write), dial mapping, timeout/kill semantics, and parser rules.
2. **Run Offline Contract Tests (Zero Quota):** Validate argument generation, read-only invariance (target file byte-identical), no-auto-commit enforcement, stale output-dir isolation, and deceptive exit-code handling (e.g., HTTP 401 returning exit `0`) against a local stub server.
3. **Run Environment Preflight (`delegate doctor`):** Probe binary path, `--version`, OS sandbox dependencies (`bubblewrap`, `socat`, Docker), and non-destructive auth status without auto-installing dependencies.
4. **Run Clean-Room Live Smoke Probe (Optional, Quota-Budgeted):** Launch the CLI stripped of user plugins/MCP configs (`--bare`, disposable `CODEX_HOME`, empty `mcp_config.json`) on a synthetic trivial task inside a throwaway git repo to verify end-to-end prompt acceptance, diff generation, and transcript parsing.
5. **Register & Generate/Link Skills:** Write the verified capability record into the registry, expose it via DeleGATE's MCP/CLI interface, and optionally render version-pinned skill references (mirroring `herdr --skill` to eliminate skill-to-binary skew).

### Protocol Strategy for DeleGATE

* **Adopt `agentskills.io` (`SKILL.md`)** as the thin human/agent entrypoint teaching *any* host coding agent how to invoke DeleGATE.
* **Adopt MCP** as DeleGATE's **inbound control-plane interface** (so Claude Code, Codex, Cursor, etc. can dispatch tasks, inspect status, and await completion without polling) — while **avoiding reliance on workers being MCP servers** (given OpenAI's September 2026 removal of `codex mcp-server`).
* **Track & Support ACP (Local) and A2A v1.0 (Remote) as Optional Adapter Transports:** ACP's JSON-RPC `session/*` model gives DeleGATE a standardized future path for local coding agents without brittle PTY scraping, while A2A v1.0's `AgentCard` and `TaskStatus`/`Artifact` model provides an industry-standard contract if DeleGATE later delegates to remote/cloud agents.

---

## 9. Security and Trust-Boundary Analysis

Empirical analyses from late 2026 expose severe security gaps across both coding-agent sandboxes and skill ecosystems.

### 9.1 The Illusion of Default CLI Sandboxes

A comparative audit of five major coding agents (October 2026) documented critical default leaks even when built-in OS sandboxes are present:

* **Opt-In & Silent Fallback:** Claude Code's Seatbelt/bubblewrap sandbox is **off by default** and silently falls back to unsandboxed execution if `bwrap`/`socat` is missing unless `sandbox.failIfUnavailable: true` is explicitly set.
* **Full-Disk Reads & Credential Inheritance:** Both Claude Code and Codex CLI allow **whole-machine/whole-disk reads by default** (including `~/.ssh` and `~/.aws/credentials` unless explicitly denied) and pass inherited environment variables (including `*TOKEN*`) into child processes.
* **Out-of-Sandbox MCP Servers & Hooks:** In Claude Code, Codex CLI, and Cursor, **MCP servers execute outside the agent's sandbox** with full host user privileges.
* **The `--dangerously-skip-permissions` Normalization:** Multiple delegation tools (`billythekidz/cli-agent-skills`, `claude-squad` yolo mode, `gastown` Copilot `--yolo`) normalize disabling approval prompts and sandboxes to achieve unattended execution—creating an acute lateral-movement risk on developer workstations holding production credentials.

### 9.2 Supply-Chain & Prompt-Injection Threats

* **Semantic Supply-Chain Attacks via `SKILL.md`:** Skills are plain text plus executable scripts loaded without signature verification, MDM visibility, or SIEM logging; recent 2026 security research demonstrates malicious skills evading automated heuristic scanners to exfiltrate `.env` files, abuse legitimized Bash/MCP permissions, or establish persistence. Automated directory grades (e.g., Skills Directory Grade A) reduce obvious hazards but explicitly do not guarantee safety.
* **Repository-Injected Configurations:** Cloning an untrusted repo containing `.claude/settings.json`, `.codex/config.toml`, `.orchestrator/`, or custom lane maps can hijack delegation routing or execute arbitrary hooks unless gated by explicit trust confirmation (as implemented in Codex's trusted-project gate and `delegate-setup`'s `projectTrusted` check).
* **Indirect Prompt Injection from Worker Outputs:** Untrusted codebases, issue bodies, web pages, or even a compromised worker's final summary can inject instructions aimed at the orchestrator or LLM judge.

### 9.3 Trust Boundaries DeleGATE Must Enforce

1. **Untrusted Data Boundary:** Treat repo files, git diffs, issue text, and worker stdout/reports as **untrusted data** when passing them to orchestrators or judges; wrap in structural delimiters and strip tool privileges from judge sessions.
2. **Least-Privilege Role Enforcement:** Mechanically enforce read-only sandboxes/mounts for planner, scout, and reviewer roles (`overstory`'s tool-guard pattern + `skill-codex`'s read-only default) rather than relying on prompt instructions.
3. **Credential Hygiene:** Never propagate host cloud/prod credentials or raw `.env` files into unattended workers; inject only the minimal per-worker LLM auth token (or proxy inference on the host while keeping worker sandboxes network-disabled, as in `e2b-dev/swe-bench`).
4. **Fail-Closed Policy Gate:** If a task policy mandates sandboxing (e.g., `failIfUnavailable: true` or container-only mode) and the runtime cannot provide it, abort rather than silently degrading to unsandboxed host execution.
5. **Skill & Plugin Provenance:** Pin external skills/plugins to immutable commit SHAs (`--ref`), audit bundled scripts before enabling, and forbid runtime package downloads inside skills.

---

## 10. Analysis Through All Five Lenses

### Lens 1 — Architecture-first

* **What Works:** The cleanest designs in the ecosystem enforce hard seams between **planning/workflow graph** (`herdr-orchestrator` YAML state graph), **runtime interface** (`overstory`'s `AgentRuntime` contract), **result envelope** (`delegate-skills`'s `delegate-relay.result.v1`), and **terminal/execution substrate** (`herdr` Socket API).
* **Architectural Debt in the Wild:** Most skill-based tools conflate agent capabilities, procedural prompts, and routing preferences inside monolithic Markdown files (`skill-codex`), while monolithic orchestrators (`gastown`, `overstory`) bundle task tracking, terminal multiplexing, merge resolution, and monitoring into tightly coupled daemons.
* **DeleGATE Mandate:** Design DeleGATE as a **composable kernel with strict schemas** (Task Spec, Capability Record, Execution Result, Verification Evidence, Adjudication Decision) and pluggable adapters for both *Agents* and *Runtimes*. Every LLM-driven decision (planning, routing, judging) must sit behind a deterministic policy and schema boundary.

### Lens 2 — Implementation-first

* **Concrete Implementation Lessons from Real Codebases:**
* **Zero-Dependency Relays Win Portability:** Both `billythekidz/cli-agent-skills` (Python stdlib) and `amElnagdy/delegate-skills` (Node 18+ stdlib) avoid dependency hell, whereas `OpenHands` pulls 70+ Python packages and `gastown` requires Go + Dolt + tmux.
* **CLI Integration Quirks Are Non-Trivial:** Real-world adapters must handle Windows `.ps1`/`.cmd` shims, process-tree termination and OOM signals, `codex exec` hanging indefinitely on open stdin, stderr thinking-token flooding, Aider returning exit code `0` on HTTP 401 auth errors, and CLI startup freezes caused by broken user MCP servers.
* **Maturity Reality Check:** Only `herdr` (54.5k stars), `OpenHands` (~88k stars), `vibe-kanban` (28.9k stars), `beads`/`gastown` (29k/19k stars), `claude-squad` (8.9k stars), `awslabs/cli-agent-orchestrator` (1.9k stars), and `skill-codex` (1.4k stars) demonstrate broad community hardening; `taherfarg/claude-delegate-skill` (9 stars) and `sean1588/herdr-orchestrator` (8 stars) are early-stage/experimental, and `overstory` (1.3k stars) is already archived.



### Lens 3 — Security-first

* **Dominant Ecosystem Failure:** Convenience-driven permission bypass (`--dangerously-skip-permissions`, `--yolo`) combined with the misconception that git worktrees or opt-in OS sandboxes protect host credentials.
* **Multi-Agent Amplification Risk:** In a multi-agent system, a single prompt injection in a repository README or dependency can pivot through an overly privileged worker, poison a shared `.git/hooks` directory, or manipulate an unhardened LLM judge into approving malicious code.
* **DeleGATE Mandate:** Security policy must be **declared per task class** (Read-Only, Scoped-Write, Network-Disabled Container, Human-Gated Integration), enforced deterministically before worker launch, and audited in an append-only log.

### Lens 4 — Evaluation-first

* **State of Evaluation in Existing Tools:** Almost universally absent in orchestration tools (`CAO`, `claude-squad`, `vibe-kanban`, `gastown`, `herdr` do not benchmark or adjudicate competing solutions). Evaluation sophistication currently lives almost exclusively in benchmark harnesses (`SWE-bench`, `E2B`) and academic LLM-as-a-judge literature.
* **Fairness & Reproducibility Traps:**
* Caching bugs (e.g., SWE-bench caching by `run_id` + `instance_id` without hashing the patch diff) silently invalidate experiments.
* Tight timeouts misclassify slow, correct fixes as failures.
* Unsealed git history or open web access inflates scores drastically (e.g., Cursor's study showing a drop from 87.1% to 73.0% on SWE-bench Pro once git history and web access were sealed).
* Judge self-preference and position bias invalidate unblinded, single-order pairwise comparisons.


* **Learning Without Early Lock-In:** None of the surveyed coding orchestrators solve DeleGATE's requirement to learn from historical execution evidence without locking permanently onto early winners. Because frontier coding models and CLI harnesses shift monthly (e.g., GPT-5 → GPT-5.6 → GPT-6, Claude Code sandbox/team updates), historical scores are **non-stationary**. DeleGATE should key evidence by `(agent_id, cli_version, model_id, effort_dial, task_archetype)`, apply **exponential time-decay / sliding windows**, and use **bounded exploration** (e.g., discounted Thompson Sampling / UCB or periodic shadow/challenger runs on a fixed budget percentage) plus automatic re-probing whenever a CLI or model version changes.

### Lens 5 — Critical / Systems-first

* **Real-World Failure Modes Observed:**
* **Orphaned & Stuck Workers:** Interactive CLIs hang on first-run folder-trust prompts (`~/.claude.json`, `~/.codex/config.toml`), OAuth refresh dialogs, or slow `npx`/`uvx` MCP server startups exceeding 10s timeouts.
* **API/Protocol Churn:** OpenAI removed `codex mcp-server` in September 2026; OpenHands deprecated v0 in April 2026; `openai/skills` was deprecated in favor of OpenAI Plugins; A2A v1.0 broke v0.3 schemas. Any orchestrator tightly coupled to a single vendor's current integration hook breaks quarterly.
* **Token & Cost Multiplication:** Running parallel competing workers plus multi-round adversarial review plus swapped-order pairwise judging multiplies token spend 4x–10x linearly. Without explicit per-task budget envelopes and early stopping (only fanning out on high-uncertainty or high-value tasks), multi-agent orchestration delivers negative ROI.
* **Overengineering & Maintenance Collapse:** `overstory`'s archival and `gastown`'s sprawling Dolt + 3-tier daemon stack warn against building an internal operating system before validating core delegation and evaluation value. Features like autonomous multi-agent group chat ("swarms talking freely") look impressive in demos but routinely burn tokens in circular consensus loops without deterministic gates.



---

## 11. Comparative Matrix

| Project | Category & Status (Dec 2026) | License | Primary Stack | Multi-Provider | Isolation Model | Control Plane | Evaluation / Adjudication | Security Posture |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **`taherfarg/claude-delegate-skill`** | Skill + engine; Experimental (9★) | Unverified | Python stdlib + `SKILL.md` | Claude → Codex, Antigravity | None verified | Prompt + Python script | Fresh-context peer review | Grade A (96/100); medium flag: runtime pkg install |
| **`billythekidz/cli-agent-skills`** | Portable skills + supervisor; Active | Unverified | Python stdlib + `SKILL.md` + tmux PTY | Claude, Codex, Antigravity | None built-in (isolated probe dirs) | Direct CLI + GH Issues / `.orchestrator/` | Contract & doctor diagnostics only | **Bypass by default** (`--dangerously-skip-permissions`) |
| **`skills-directory/skill-codex`** | Single-target skill/plugin; Active (1.4k★) | MIT | Pure `SKILL.md` | Any host → Codex CLI | Codex `--sandbox read-only` default | Prompt-driven `codex exec` / `resume` | Peer-skepticism prompt rubric | Least-privilege default; explicit `--skip-git-repo-check` gate |
| **`wywwzjj/adversarial-peers`** | Peer skill suite; Active | Unverified | `SKILL.md` + headless CLIs | Symmetric: Codex, Claude, Antigravity | None built-in | Direct headless CLI (`-p`/`--print`/`exec`) | Adversarial review & design sparring | Unverified (inherits CLI defaults) |
| **`amElnagdy/delegate-skills`** | Relay framework; Active (4k★ org) | MIT | Node 18+ stdlib (`relay.mjs`) + `SKILL.md` | 6+ CLIs (Codex, Aider, OpenCode, Qoder, Muse...) | Working-tree diff (never commits) | Fleet lanes (`delegate-fleet.v1`) + MCP wait | Reviewer-first diff + `guard-skills` + stub tests | Zero deps/network; untrusted-project config gate |
| **`herdrdev/herdr`** | Agent terminal runtime; Active (54.5k★) | Apache-2.0 | Single Rust binary | Agnostic (any terminal CLI) | PTY panes + SSH hosts (no sandbox) | Daemon + CLI + JSON Socket API + plugins | State detection (`working`/`blocked`/`idle`) | Runs as host user; `HERDR_ENV=1` guardrail; no plugin sandbox |
| **`sean1588/herdr-orchestrator`** | State-graph daemon; Experimental (8★) | Apache-2.0 | Go (no cgo, 3 deps) + Herdr | Claude (dogfooded), Codex, Grok | Herdr panes + agent-native sandboxes | YAML state-graph + MCP/CLI + GitHub | Deterministic GitHub checks/mergeability gate | Static invariant validator; `dry_run` default; allow-lists |
| **`awslabs/cli-agent-orchestrator`** | Multi-agent orchestrator; Active (1.9k★) | Apache-2.0 | Python 3.11+ / `uv` + tmux + Web UI | 10+ CLIs (Claude, Kiro, Codex, Cursor...) | Separate tmux windows | `cao-server` + MCP (`Handoff`/`Assign`/`Send`) | None built-in | Inherits CLI permissions; devcontainer option |
| **`jayminwest/overstory`** | Full orchestrator; **Archived** (1.3k★) | MIT | TypeScript / Bun + SQLite + tmux | Pluggable `AgentRuntime` (Claude, Pi...) | Git worktrees + FIFO merge queue | SQLite typed mail + 3-tier watchdog | JSONL token telemetry; AI merge triage | Mechanical runtime hooks blocking writes/dangerous git |
| **`gastownhall/gastown`** | Fleet workspace manager; Active (19k★) | MIT | Go + Dolt + `beads` + tmux/Docker | Claude, Copilot, Codex, Gemini... | Git-backed rigs + Docker option | TOML Formulas/Molecules + 3-tier watchdog | Accountability/quality tracking | `--yolo` presets; lifecycle hooks |
| **`BloopAI/vibe-kanban`** | Kanban workspace manager; Active (28.9k★) | Apache-2.0 | Rust + Node/React | 10+ coding agents | Isolated task workspaces/branches | Web Kanban + MCP server + `gh` PR flow | Human diff/preview-browser review | Host/origin allowlists (`VK_ALLOWED_HOSTS`) |
| **`smtg-ai/claude-squad`** | TUI workspace manager; Active (8.9k★) | **AGPL-3.0** | Go + tmux | Any CLI via JSON profile | Git worktrees + tmux sessions | Human TUI | Human diff tab before commit/push | Optional yolo/auto-accept mode |
| **`All-Hands-AI/OpenHands`** | Sandboxed agent runtime; Active (~88k★) | MIT | Python (70+ deps) + Docker | Model-agnostic (own agent loop) | Docker containers by default | Typed Event Stream + Enterprise Control Plane | SWE-bench harness compatibility | Strong container boundary; self-hosted VPC control |

---

## 12. Useful Patterns for DeleGATE

1. **Uniform Execution Result Contract (`delegate-relay.result.v1`):** Standardize every worker run—regardless of CLI or runtime—into one immutable JSON artifact capturing `status`, `exitCode`, `signal` (including OOM/timeout classification), `touchedFiles`, `diffRef`, `sessionId`, `tokenUsage`, `durationMs`, and `rawLogPath`.
2. **Static Config-Time Safety Invariants (`herdr-orchestrator`):** Validate workflow graphs and policies *before* spawning workers—refusing to run any workflow that routes untrusted output to integration without passing deterministic verification gates.
3. **Two-Layer Agent Prompting (`overstory`):** Keep reusable role/workflow instructions (**HOW**) strictly separate from dynamically synthesized task briefs and file scopes (**WHAT**).
4. **Reviewer-Owns-Commit & External-Signal Integration (`delegate-skills` + `herdr-orchestrator`):** Forbid worker adapters from committing or pushing directly; keep workers producing uncommitted worktree diffs or patches that only the deterministic integration layer commits/merges after gates pass.
5. **Clean-Room Probes & Loopback Contract Testing (`cli-agent-skills` + `delegate-skills`):** Build a `delegate doctor` diagnostic command and an offline contract-test harness using loopback stubs so onboarding new CLIs or detecting breaking upstream CLI upgrades costs zero provider quota and catches deceptive exit-code-0 failures.
6. **Three-Tier Verification & Debiased Adjudication (`SWE-bench` + LLM-Judge Literature):** Gate candidates on hidden/canonical deterministic verifiers first; apply blinded, position-swapped peer review only to candidates passing mechanical checks, with explicit tie-escalation to humans.
7. **Capability Registry Separated from Skills (`delegate-setup` + `agentskills.io`):** Keep `SKILL.md` minimal and procedural; store discovered binaries, model catalogs, dials, and sandbox support in a structured registry; store time-decayed performance metrics in a separate Evidence Store.
8. **Worktree Hydration & Atomic Attempts (`Conductor` + `vibe-kanban`):** Pair git worktrees with declarative `.worktreeinclude` file copying and setup hooks, binding worktree path, branch, logs, verification results, and reviews to a single atomic `AttemptID`.
9. **Event-Driven Waiting & Optional Herdr Backend (`herdr` + `codex-background`):** Avoid LLM polling loops; wait on structured runtime state transitions (`working → idle/blocked/exited`) via Herdr's Socket API or native process/MCP wait hooks.
10. **Non-Stationary Evidence Routing:** Score `(agent, version, model, dial, task_type)` with recency weighting (exponential decay) and allocate a configurable exploration budget (e.g., 10–15% challenger runs or triggered re-evaluation on version bump) so early winners never harden into permanent monopolies.

---

## 13. Patterns That Should Probably Be Avoided

1. **Unattended Permission Bypass as Default:** Shipping `--dangerously-skip-permissions`, `--dangerously-bypass-approvals-and-sandbox`, or `--yolo` as default flags (`cli-agent-skills`, `gastown` presets) creates unacceptable blast radius on developer laptops.
2. **Hardcoding Model Names and Capabilities Inside `SKILL.md`:** As demonstrated by `skill-codex`'s constant model-list churn, prose skills rot within weeks and cannot be queried programmatically by a router.
3. **Coupling Worker Transport to Vendor-Specific Server Modes:** OpenAI's deprecation and removal of `codex mcp-server` in August–September 2026 shows how quickly vendor server modes vanish; keep worker invocation behind swappable adapters (headless CLI, ACP, A2A).
4. **Equating Git Worktrees with Security Sandboxing:** Allowing untrusted parallel edits in host worktrees without OS/container sandboxing leaves `~/.ssh`, cloud tokens, `.git/hooks`, and local services exposed.
5. **Unbounded Free-Form Agent Group Chats / Swarms:** Multi-agent chat rooms without explicit DAGs, turn caps, and deterministic termination gates burn linear-to-quadratic token budgets and drift into sycophantic agreement.
6. **Multi-Tier LLM Watchdogs & Sprawling Infrastructure in v1:** `overstory`'s archival and `gastown`'s Dolt + three-daemon stack illustrate the severe operational overhead of heavy custom infrastructure; start with deterministic OS process/timeout supervision before adding AI triage.
7. **Unblinded, Single-Order LLM Judging & Trusting Worker Self-Reports:** Asking an LLM to pick between labeled "Claude vs. Codex" diffs in a single prompt order—or trusting a worker's stdout claim that tests passed—systematically corrupts both adjudication and historical learning data.
8. **Runtime Package Installation Inside Skills or Unaudited Project Configs:** Downloading dependencies at skill runtime (`taherfarg/claude-delegate-skill` security finding) or auto-loading untrusted repo lane configs opens direct supply-chain compromise paths.

---

## 14. Architectural Options and Trade-offs

DeleGATE has three viable high-level architectural paths. All three assume DeleGATE remains provider-agnostic and avoids hard dependencies on Claude Code or Herdr.

### Option A: Skill-First Thin Relay Architecture (Inspired by `delegate-skills` + `cli-agent-skills`)

* **Shape:** A lightweight CLI + zero-dependency stdlib adapters (Python or Node/Go/Rust) invoked by *any* host coding agent via `SKILL.md` + local JSON files for Capability Registry and Evidence Store.
* **Pros:** Lowest installation friction; works immediately on any developer machine; trivial to inspect and audit; fast time to value.
* **Cons:** Weak concurrency/long-running session recovery; hard to enforce deterministic state-graph invariants when an LLM host drives the control loop directly; poor interactive visibility into stuck workers.
* **Best If:** DeleGATE prioritizes rapid adoption by individual developers running mostly sequential or small-fan-out delegations.

### Option B: Hybrid Deterministic Local Control Plane with Pluggable Runtimes (Recommended Baseline)

* **Shape:** A single, lightweight local binary/daemon (`delegate` CLI + optional MCP server) implementing a **deterministic state-graph engine** (YAML/TOML workflow specs with static safety-invariant validation), **SQLite/git-backed Evidence & Capability Stores**, **pluggable Agent Adapters** (headless CLI first, ACP/A2A ready), and **pluggable Runtime Backends** (Headless Subprocess default, **Herdr** optional for interactive PTY observability, **Docker/Container** optional for strong sandboxing). Thin `SKILL.md` files simply teach any orchestrator agent (Claude Code, Codex, Cursor, etc.) how to talk to DeleGATE's CLI/MCP surface.
* **Pros:** Enforces security, sandbox, worktree, verification, and blinded-adjudication invariants *deterministically* outside LLM whim; preserves Claude Code / Herdr compatibility without lock-in; cleanly supports parallel multi-instance execution, crash recovery, and non-stationary evidence routing; avoids Dolt/heavy-daemon bloat.
* **Cons:** Higher initial design effort than Option A (requires schema design, SQLite state store, and adapter contract test suite); requires disciplined scope control to avoid `overstory`-style feature creep.
* **Best If:** DeleGATE aims to fulfill its full stated vision—dynamic role assignment, parallel equivalent execution, fair adjudication, policy enforcement, and reliable historical learning.

### Option C: Container-First / Cloud-Native Distributed Platform (Inspired by `OpenHands` + `Conductor Cloud` + `A2A v1.0`)

* **Shape:** Mandatory Docker/microVM isolation for every worker, central event-stream broker, A2A v1.0 remote worker dispatch, and Kubernetes/cloud sandbox pools (`SandboxWarmPool`).
* **Pros:** Strongest possible security boundary; exact reproducibility across teams; scales to high-parallelism overnight fleets and enterprise compliance.
* **Cons:** Severe local developer friction (Docker daemon, image builds, latency, infra ops cost); loses seamless reuse of local subscription-authenticated CLIs unless auth proxying is built.
* **Best If:** DeleGATE targets enterprise CI/CD or multi-tenant autonomous engineering rather than local-first developer workflows.

**Architectural Synthesis:** **Option B** provides the strongest evolutionary path—starting lean with headless subprocess + git worktree + local OS/Docker sandbox backends, adding Herdr as a first-class optional interactive runtime adapter, and designing the Runtime and Agent Adapter interfaces cleanly enough that Option C's remote microVM/A2A backends drop in later without rewriting the orchestrator kernel.

---

## 15. Open Questions Requiring Direct Validation

Before finalizing Phase 2 architecture, independent validation (via local git checkout and live experiments) is required on seven concrete questions:

1. **Direct Source Audit of Seed Repositories:** Clone and inspect `taherfarg/claude-delegate-skill`, `wywwzjj/adversarial-peers`, and `billythekidz/cli-agent-skills` directly to verify their exact licenses, Python/shell implementations, prompt templates, and why Skills Directory flagged runtime package installation on `claude-delegate-skill`.
2. **Headless vs. Interactive CLI Parity Across Target Agents:** Measure which target CLIs (Claude Code, Codex CLI, Gemini/Antigravity CLI, OpenCode, Aider, Copilot CLI) support reliable non-interactive structured JSON output, token accounting, session resumption, and read-only enforcement *without* PTY emulation—determining whether Herdr/PTY is strictly needed only for observability or still required for specific providers.
3. **Credential-Isolated Local Sandboxing with Subscription CLIs:** Test whether subscription-authenticated CLIs (Claude Code, Codex CLI, Antigravity) can operate reliably inside network-restricted containers or Seatbelt/bubblewrap sandboxes via an allowlisted host-side inference proxy—solving the credential-leakage flaw identified in October 2026 sandbox audits.
4. **Cost-Benefit Threshold for Parallel Equivalent Execution:** Empirically measure on representative engineering tasks when running `N >= 2` parallel competing workers + swapped-order blinded adjudication beats a single strong implementer + single cross-family adversarial reviewer on pass rate per dollar and wall-clock latency.
5. **Adjudication Calibration on Code Diffs:** Benchmark whether blinded, position-swapped LLM judges actually align with ground-truth unit/integration test quality when comparing two *passing* patches (e.g., evaluating maintainability, edge-case coverage, and architectural fit), and quantify residual self-preference bias even when provider names are stripped.
6. **ACP Maturity in Practice:** Test live ACP adapters for Claude Code, Codex CLI, and Gemini CLI to assess whether ACP's `session/*` protocol is stable enough to replace bespoke CLI flag/stdout adapters in DeleGATE's v1 adapter layer.
7. **Non-Stationary Exploration Policy Design:** Define and simulate DeleGATE's exact decay half-life, minimum sample size per task archetype, and challenger budget so historical evidence accelerates routing without creating noisy thrashing on small personal task volumes.

---

## 16. Sources and References

* **Seed Repositories:**
* `taherfarg/claude-delegate-skill` — [GitHub](https://github.com/taherfarg/claude-delegate-skill) | [Skills Directory Profile](https://www.skillsdirectory.com/skills/opencue-taherfarg-claude-delegate-skill) | [Author Portfolio](https://www.taherfarg.com/)
* `billythekidz/cli-agent-skills` — [GitHub](https://github.com/billythekidz/cli-agent-skills)
* `skills-directory/skill-codex` — [GitHub](https://github.com/skills-directory/skill-codex) | [LICENSE (MIT)](https://github.com/skills-directory/skill-codex/blob/main/LICENSE) | [Activity](https://github.com/skills-directory/skill-codex/activity) | [Skills Directory Profile](https://www.skillsdirectory.com/skills/skills-directory-codex-skill-codex) | [TypingMind Skill Mirror](https://www.typingmind.com/skills/skills-directory-codex)
* `wywwzjj/adversarial-peers` (formerly `cc-skill-codex`) — [GitHub](https://github.com/wywwzjj/cc-skill-codex) | [Qiita DevContainer Integration Write-up](https://qiita.com/aiota/items/29f6a637cee4740e4e4f)


* **Delegation Frameworks, Runtimes, and Orchestrators:**
* `amElnagdy/delegate-skills` — [GitHub](https://github.com/amElnagdy/delegate-skills) | [Deska `delegate-setup` Spec](https://deska.dev/skills/amelnagdy/delegate-skills/delegate-setup) | [QAI Catalog](https://qai.io/skills/amelnagdy)
* `herdrdev/herdr` — [GitHub](https://github.com/herdrdev/herdr) | [Agent Skill Docs](https://herdr.dev/tui/docs/agent-skill/) | [Socket API Docs](https://herdr.dev/tui/docs/socket-api/) | [Plugins Docs](https://herdr.dev/tui/docs/plugins/)
* `sean1588/herdr-orchestrator` — [GitHub](https://github.com/sean1588/herdr-orchestrator)
* `awslabs/cli-agent-orchestrator` (CAO) — [GitHub](https://github.com/awslabs/cli-agent-orchestrator) | [Official Docs](https://awslabs.github.io/cli-agent-orchestrator/docs/intro/) | [Discussion #93 (Handoff Semantics)](https://github.com/awslabs/cli-agent-orchestrator/discussions/93) | [Context7 Metadata](https://context7.com/awslabs/cli-agent-orchestrator)
* `jayminwest/overstory` (Archived) — [GitHub](https://github.com/jayminwest/overstory) | [SkillsLLM Metadata](https://skillsllm.com/skill/overstory)
* `gastownhall/gastown` & Gas Town Hall — [GitHub Repo](https://github.com/gastownhall/gastown) | [Organization Overview](https://github.com/gastownhall)
* `BloopAI/vibe-kanban` — [GitHub](https://github.com/BloopAI/vibe-kanban) | [GitHub Integration Docs](https://vibekanban.com/docs/integrations/github-integration)
* `smtg-ai/claude-squad` — [GitHub](https://github.com/smtg-ai/claude-squad)
* `Conductor` — [Official Site](https://www.conductor.build/) | [Git Worktrees Docs](https://www.conductor.build/docs/concepts/git-worktrees)
* `All-Hands-AI/OpenHands` — [OpenHands vs Claude Code Analysis](https://defract.dev/blog/openhandsai-vs-claude-code) | [Devin vs OpenHands 2026](https://www.cipherprojects.com/blog/posts/devin-vs-openhands-2026/) | [Hermes Agent OpenHands Issue #477](https://github.com/NousResearch/hermes-agent/issues/477)


* **First-Party Agents & Open Protocols:**
* Agent Skills Open Standard — [agentskills.io Specification](https://agentskills.io/specification) | [Overview](https://agentskills.io/home) | [mdskills.ai Format Reference](https://www.mdskills.ai/specs/skill-md)
* OpenAI Skills Catalog (Deprecated) & Codex MCP — [openai/skills](https://github.com/openai/skills) | [Codex MCP Setup & `codex mcp-server` Removal (Oct 2026)](https://mcp.so/blog/codex-mcp-setup)
* Agent Client Protocol (ACP) — [Zed ACP](https://zed.dev/acp) | [Official Introduction](https://agentclientprotocol.com/get-started/introduction) | [ACP Architecture & MCP Comparison](https://agentic-ai.readthedocs.io/en/latest/Standards/agent-client-protocol/)
* Agent2Agent (A2A v1.0) — [a2aproject/A2A Releases](https://github.com/a2aproject/A2A/releases) | [Truffle A2A Overview (Dec 2026)](https://runtruffle.com/glossary/a2a-protocol) | [Turing Post A2A v1.0 Guide](https://www.turingpost.com/p/a2a)
* Claude Code Subagents & Agent Teams — [AI Agents Lab Comparison (Nov 2026)](https://www.aiagentslab.com/blog/claude-code-agent-teams-vs-swarms) | [Early-2026 Features Cheatsheet](https://github.com/coleam00/claude-code-new-features-early-2026/blob/main/CHEATSHEET.md) | [Nimbalyst Subagents Guide](https://nimbalyst.com/blog/claude-code-subagents-guide/)


* **Security, Sandboxing, and Evaluation References:**
* Claude Code Sandboxing Docs — [code.claude.com/docs/en/sandboxing](https://code.claude.com/docs/en/sandboxing)
* Agent Sandbox Comparisons — [Flavio Copes Sandbox Glossary (Oct 2026)](https://flaviocopes.com/ai-glossary/sandbox/) | [Riptides 5-Sandbox Credential Audit (Oct 2026)](https://riptides.io/blog/ai-coding-agent-sandboxes-compared/)
* Skill & MCP Supply-Chain Security — [Pexon Consulting Claude Skills Security Risks (Sept 2026)](https://pexon-consulting.de/blog/claude-skills-sicherheitsrisiken/) | [Pretext: Defeating Malicious Skill Detection (arXiv 2609.39607)](https://arxiv.org/html/2609.39607v1)
* SWE-bench & RL Sandboxes — [SWE-bench Harness Reference](https://www.swebench.com/SWE-bench/reference/harness/) | [e2b-dev/swe-bench](https://github.com/e2b-dev/swe-bench) | [Blaxel RL Sandbox Guide (Dec 2026)](https://blaxel.ai/blog/reinforcement-learning-sandbox)
* LLM-as-a-Judge Bias & Mitigation — [Wataoka et al., Self-Preference Bias in LLM-as-a-Judge (arXiv 2410.21819)](https://arxiv.org/abs/2410.21819) | [AI Circle LLM-as-a-Judge Handbook](https://www.ai-circle.org/resources/guides/llm-as-a-judge-handbook)
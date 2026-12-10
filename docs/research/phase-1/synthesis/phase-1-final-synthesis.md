# DeleGATE — Phase 1 Final Synthesis and Exit Assessment

| | |
|---|---|
| **Role** | Principal Technical Integrator (Phase 1 Final Synthesis) |
| **Date** | 2026-12-09 (local time `2026-12-09T00:26+03:30`) |
| **Authoritative Inputs** | [README.md](../../../../README.md), [docs/charter.md](../../../charter.md), [docs/decision-register.md](../../../decision-register.md) |
| **Track Syntheses Audited** | [Track A Synthesis](track-a-agent-runtime-synthesis.md), [Track B Synthesis](track-b-project-landscape-synthesis.md), [Track C Synthesis](track-c-diagnostics-decision-synthesis.md) |
| **External Corpus Audited** | All 33 / 33 external reports (`chatgpt.md`, `claude.md`, `copilot.md`, `deepseek.md`, `gemini.md`, `grok.md`, `minimax.md`, `perplexity.md`, `qwen.md`, `vibe.md`, `zed.md` across Tracks A, B, and C) |
| **Companion Deliverables** | [phase-1-evidence-and-gap-register.md](phase-1-evidence-and-gap-register.md), [phase-1-decision-register-proposal.md](phase-1-decision-register-proposal.md) |
| **Scope Compliance** | Research synthesis and documentation only. No production code, scripts, adapters, skills, plugins, or config changes; no tool installs or upgrades; no edits to `README.md`, `docs/charter.md`, `docs/decision-register.md`, external reports, or Track syntheses; no git staging or commits. |

---

## 1. Executive Summary and Overall Phase 1 Status

### 1.1 What Phase 1 Has Actually Demonstrated

1. **Input Integrity Reconciled Across All 33 External Reports:** Although all three prior Track syntheses (`track-a`, `track-b`, `track-c`) ran in environments missing `copilot.md`, `deepseek.md`, `grok.md`, and `README.md`, all 33 expected external reports, all 3 Track syntheses, and all 3 Phase 0 documents are present, readable, and non-truncated in `/home/repos/personal/delegate` **[Observed]**. Integrating the 9 previously missing reports resolves single-source gaps (`grok.md` corroborates `amElnagdy/delegate-skills`; `deepseek.md` surfaces `sdd-parallel`, `gitagent`, `ADRA`, `review-sidecar`, Copilot's `env` allowlist bypass, Gemini CLI's CVSS 10.0 `.env` history, and SWE-ABS / Silent-Regression studies; `copilot.md` clarifies AutoGen's MIT-code/CC-BY-4.0-docs split and OpenHands' SDK separation).
2. **No Coding Agent Natively Enforces Complete T0/T1 Isolation:** Across all six primary CLIs (Claude Code, Codex CLI, Antigravity CLI, Gemini CLI, Copilot CLI, OpenCode), none provides fail-closed, out-of-the-box confinement over filesystem reads/writes, network egress, child processes, credentials, and extensions (MCP/hooks/plugins) **[Corroborated / Verified]**. Local read-only inspection on this host confirmed that `copilot 1.0.121` documents its MXC sandbox as shell-command-only (built-in file edits are not OS-sandboxed) and inheriting shell environment variables unless masked, while `bwrap 0.11.1` failed with `Operation not permitted` in the nested sandbox container **[Observed]**. Unattended T0/T1 execution therefore requires an **external, fail-closed Isolation Provider** verified by startup boundary probes.
3. **Configuration Fingerprints—Not Agent Names—Are the Unit of Capability:** Model aliases drift, harness/scaffold choice shifts tokens-per-solved-task by up to ~40x (with 0–8 pp pass-rate delta in one study), and reasoning effort shifts costs by up to 42x **[Corroborated]**. Yet model identity observability in headless output is weak (Codex `exec` JSONL omits model ID; Antigravity `init` reports model only when overridden) **[Verified / Declared]**. Every capability claim must attach to a versioned configuration fingerprint recording both `requested_model` and `resolved_model` (`unknown` when unreported).
4. **No Existing Project Covers DeleGATE's Scope, and Ecosystem Churn Is Severe:** AutoGen (`archived: true`), Daytona (`archived: true`), `overstory` (archived), `coder/agentapi` (archived), Vibe Kanban (sunsetting banner), and `claude-squad` (AGPL-3.0) confirm [docs/charter.md](../../../charter.md) §11's clean-room, integrate-don't-adopt posture **[Verified / Corroborated]**. High-value patterns (hash-bound gates, computed author-independence predicates, blind vote + separate adjudicator, AST wave pre-scheduling, uniform adapter envelopes) should be re-derived clean-room.
5. **Public Leaderboards and Learned Routers Are Disqualified as Default Selection Authority:** SWE-bench Verified had 59.4% flawed tests in 138 audited tasks and was retired by OpenAI **[Verified page/figure; methodology Declared]**; single LLM judges suffer agreeableness (<25% TNR), verbosity, style, self-preference, and position biases **[Corroborated]**. Meanwhile, **effort-as-escalation** (start low/medium, escalate on verified failure) plus **User Pins + Deterministic Hard Filters + Rules over Verified Evidence** capture most routing value locally without sending source code to external decision services **[Corroborated]**.
6. **Direct Local Observations Updated Capability Facts:** Local `--help` inspection confirmed `copilot 1.0.121` supports `--reasoning-effort` (`none..max`), `--sandbox`, `--usage-output-file`, and an experimental `--decision` flag (updating Track A synthesis's `Unknown` cell for Copilot effort control) **[Observed]**, and confirmed `codex-cli 0.174.0`, `agy 1.5.26`, `herdr 0.9.5`, and `hc 0.1.23` surfaces **[Observed]**.

### 1.2 Overall Phase 1 Exit Verdict

- **Exit Status:** **CONDITIONAL PASS** (ready for Product-Owner Phase 1 gate review and Phase 2 entry on contracts and architecture, subject to bounded conditions).
- **Why not unconditional PASS:** Zero live agent runs or boundary-escape tests (`B1`–`B9`) were executed in Phase 1; `claude` and `gemini` were absent from this host's `PATH`; `bwrap` failed inside this nested container; `Q-05` (high-concurrency consumer subscription ToS risk acceptance) and `A-07`/`Q-09`/`A-08` require Product-Owner confirmation.
- **Why not FAIL:** Every Phase 1 documentary input (33/33 external reports, 3 Track syntheses, 3 Phase 0 docs) is accounted for; all 8 cross-track integration questions have defensible resolutions or bounded open boundaries; three distinct viable architecture options are compared; security and enforcement invariants are preserved; and Phase 2 (which designs schemas and contracts populated with real data for ≥2 agents) can proceed safely once the Product Owner accepts the bounded conditions and schedules the P0/P1 hands-on probes as Phase 2/early Phase 3 gating work.

---

## 2. Input Inventory, Completeness Audit, and Track Synthesis Review

### 2.1 Repository Preflight and Git Status

- **Repository root:** `/home/repos/personal/delegate` **[Observed]**.
- **Initial Git status (pre-session):** On `main` (`origin/main`). Unstaged modification: `M README.md` (+12/-6 lines pre-existing). Untracked directory: `docs/` (containing `charter.md`, `decision-register.md`, `prompts/`, and `research/phase-1/`). Zero modifications were made to any existing tracked or untracked source document **[Observed]**.
- **Pre-existing synthesis file note:** `docs/research/phase-1/synthesis/phase-1-final-synthesis.md` (513 lines, timestamped `Dec 9 00:19`) already existed on disk prior to this run, without the other two deliverables (`phase-1-evidence-and-gap-register.md` and `phase-1-decision-register-proposal.md`). Per the authoritative mission, all source material was re-audited directly, every local/web claim was independently re-verified in this session, and all three required deliverables are now produced completely.
- **Supplementary local context noted:** `docs/research/phase-1/agents/` contains 11 CLI reference files plus `agents.md` (29,118 lines) dated 2026-12-07/08; not treated as a substitute for live runtime verification in DeleGATE's target host.

### 2.2 Complete Inventory of Authoritative, Track Synthesis, and External Documents (39 Files)

| Group | File | Status | Bytes | Lines | Quality / Completeness Notes |
|---|---|---|---|---|---|
| **Phase 0** | `README.md` | Present, intact | 3,905 | 74 | Pre-existing unstaged edit (`M`); untouched |
| **Phase 0** | `docs/charter.md` | Present, intact | 56,325 | 524 | Authoritative project baseline; untouched |
| **Phase 0** | `docs/decision-register.md` | Present, intact | 15,116 | 140 | Authoritative IDs `D-01..09`, `A-01..08`, `Q-01..16`, `R-01..14` |
| **Track Synth** | `track-a-agent-runtime-synthesis.md` | Present, intact | 129,586 | 738 | Audited 8/11 reports; missed `copilot`, `deepseek`, `grok`, `README.md` |
| **Track Synth** | `track-b-project-landscape-synthesis.md` | Present, intact | 147,572 | 793 | Audited 8/11 reports + 14 GitHub API checks `[SV]`; missed 3 reports + `README.md` |
| **Track Synth** | `track-c-diagnostics-decision-synthesis.md` | Present, intact | 108,438 | 596 | Audited 8/11 reports + arithmetic/web spot-checks; missed 3 reports + `README.md` |
| **Track A** | `chatgpt.md` | Present, complete | 81,272 | 990 | Clean runtime & failure matrix; doc-derived only |
| **Track A** | `claude.md` | Present, complete | 34,526 | 267 | Strong security catches; Herdr mirror AGPL claim outdated |
| **Track A** | `copilot.md` | Present, complete | 55,797 | 544 | **Newly integrated.** Conservative; missed `agy`/OpenCode docs; Codex Bazel error |
| **Track A** | `deepseek.md` | Present, complete | 53,657 | 559 | **Newly integrated.** Copilot `env` bypass; Gemini CVSS 10.0; Antigravity ToS Clause 6 |
| **Track A** | `gemini.md` | Present, complete | 100,739 | 514 | Deep issue-tracker audit (`#2242`, `#28113`, `#29389`) |
| **Track A** | `grok.md` | Present, complete | 14,046 | 121 | **Newly integrated.** Over-optimistic on `agy` sandbox & Herdr-primary |
| **Track A** | `minimax.md` | Present, complete | 110,958 | 895 | High primary discipline (`hc` commands/security, fingerprint schema) |
| **Track A** | `perplexity.md` | Present, complete | 55,647 | 562 | Conservative; missed Copilot sandbox / Gemini schema |
| **Track A** | `qwen.md` | Present, complete | 39,123 | 311 | No web access (~early 2026 cutoff); stale model IDs; good test checklists |
| **Track A** | `vibe.md` | Present, complete | 72,667 | 572 | Mirror/proxy domains encountered (flagged); good Herdr manifest analysis |
| **Track A** | `zed.md` | Present, complete | 169,501 | 804 | Shallow clone `openai/codex` (`66f3af3`); strongest primary evidence |
| **Track B** | `chatgpt.md` | Present, complete | 91,064 | 2,341 | Broad conceptual taxonomy; 2 unconfirmed Conductor repo mappings |
| **Track B** | `claude.md` | Present, complete | 81,544 | 663 | Contradiction register C1–C14; threat modeling; Herdr mirrors |
| **Track B** | `copilot.md` | Present, complete | 51,974 | 506 | **Newly integrated.** AutoGen MIT/CC-BY-4.0 split; OpenHands SDK distinction |
| **Track B** | `deepseek.md` | Present, complete | 69,642 | 847 | **Newly integrated.** Surfaces `sdd-parallel`, `gitagent`, `ADRA`, `review-sidecar`, `emdash` |
| **Track B** | `gemini.md` | Present, complete | 92,354 | 607 | Surfaces `amElnagdy/delegate-skills`, `overstory` |
| **Track B** | `grok.md` | Present, complete | 21,945 | 243 | **Newly integrated.** Corroborates `amElnagdy/delegate-skills` & adversarial skills |
| **Track B** | `minimax.md` | Present, complete | 209,222 | 1,618 | Deepest source-level code inspection across 11 projects |
| **Track B** | `perplexity.md` | Present, complete | 53,480 | 824 | Single-source unique projects (`orch`, `cezar`, `Stoneforge`) |
| **Track B** | `qwen.md` | Present, complete | 106,958 | 698 | Widest maintenance graveyard sweep; mirror code reads |
| **Track B** | `vibe.md` | Present, complete | 76,502 | 480 | Clean 3-layer Herdr runtime analysis |
| **Track B** | `zed.md` | Present, complete | 173,888 | 814 | Strongest security (`--bare`) & protocol/maintenance audit |
| **Track C** | `chatgpt.md` | Present, complete | 128,526 | 1,367 | 17-benchmark matrix; 13-group registry spec; 9 experiments |
| **Track C** | `claude.md` | Present, complete | 48,064 | 476 | Variance/power quantification; SubQ retention conflict |
| **Track C** | `copilot.md` | Present, complete | 67,072 | 681 | **Newly integrated.** Clean cold-start ladder; OSWorld/RepoBench corrections |
| **Track C** | `deepseek.md` | Present, complete | 86,095 | 675 | **Newly integrated.** SWE-ABS, Cross-Context Verification, Silent Regressions, Respan <25% TNR |
| **Track C** | `gemini.md` | Present, complete | 81,208 | 461 | 4-tier suite; judge-bias table; unsourced "70–80% rules" claim |
| **Track C** | `grok.md` | Present, complete | 15,335 | 128 | **Newly integrated.** High-level summary; `SeqBandits` & Agent Registries refs |
| **Track C** | `minimax.md` | Present, complete | 136,541 | 706 | Strongest stats, 30–70% mid-band filter, sealed grading |
| **Track C** | `perplexity.md` | Present, complete | 46,381 | 616 | Conservative SubQ audit + ~40-field record |
| **Track C** | `qwen.md` | Present, complete | 12,049 | 176 | Weakest sourcing (placeholder citations `[[4]]` + trailing BOM/chat note) |
| **Track C** | `vibe.md` | Present, complete | 71,235 | 447 | 42x effort economics (`arXiv:2610.34491`); canvas/chat postscript at end |
| **Track C** | `zed.md` | Present, complete | 125,338 | 875 | Strict retrieval discipline; statistical power & CUPED notes |

### 2.3 Audit of Each Track Synthesis (Inventory Accuracy, Omissions, and Unsupported Statements)

1. **Track A Synthesis Audit:**
   - *Inventory accuracy:* Correctly reported 8/11 reports (`copilot.md`, `deepseek.md`, `grok.md` absent) and correctly noted `README.md` absent while `docs/charter.md` and `docs/decision-register.md` were present. (Note: the Phase 1 prompt's remark that Track A reported `charter.md` and `decision-register.md` unavailable is contradicted by Track A synthesis line 9, which explicitly cites both as companion docs.)
   - *Omissions reconciled:* Missed `deepseek.md`'s Copilot `env` bypass (`env curl ... | env sh`, closed as known issue), Gemini CLI CVSS 10.0 `.gemini/.env` pre-sandbox execution, and Antigravity ToS Clause 6 risk; missed `copilot.md`'s conservative gaps; missed `grok.md`'s Herdr-primary recommendation. Also left Copilot `--reasoning-effort` as `Unknown`, which is now **Observed** as supported in `copilot 1.0.121 --help`.
   - *Unsupported/fragile statements:* Claimed `bwrap` AppArmor issues on Ubuntu 24.04 without testing on target host (explicitly flagged in §7.2); relied on documentary claims for all enforcement behavior.
2. **Track B Synthesis Audit:**
   - *Inventory accuracy:* Correctly reported 8/11 reports + missing `README.md` + `charter.md`/`decision-register.md` present; added 14 GitHub API `[SV]` metadata checks on 2026-12-09.
   - *Omissions reconciled:* Classified `amElnagdy/delegate-skills` as `1/8 (gemini only), not corroborated` (§3.1, §7.2)—now **corroborated** by `grok.md` §4.1 and verified MIT via web search; missed `deepseek.md`'s `sdd-parallel` (MIT verified), `gitagent`, `ADRA`, `review-sidecar`, `generalaction/emdash`, `agt-team`, `@agentcaps/registry`; missed `copilot.md`'s AutoGen MIT-code / CC-BY-4.0-docs split and `OpenHands/software-agent-sdk` separation.
   - *Unsupported statements:* Left `awslabs/cli-agent-orchestrator` Apache-2.0 un-`[SV]`-checked (confirmed Apache-2.0 via web search in this session); single-source `perplexity.md` projects (`orch`, `cezar`) remain `Declared/Unknown`.
3. **Track C Synthesis Audit:**
   - *Inventory accuracy:* Correctly reported 8/11 reports + missing `README.md` + `charter.md`/`decision-register.md` present. Minor inventory quirk: §2.1 attributed the trailing non-report chat postscript to `vibe.md` (which has both a 3-line preamble and a postscript summary, whereas `qwen.md` also ends with a trailing `Next Action` + BOM).
   - *Omissions reconciled:* Missed `deepseek.md`'s **SWE-ABS** (19.78% rejected patches, 78.80% → 62.20%), **Cross-Context Verification** (33% false-positive contamination labels; 100% sycophantic confirmation in unrestricted multi-stage verification), **Silent Regressions** (40% breakage probability; targeted FAIL_TO_PASS reducing regressions from 18.8% to 4.8%), **arXiv:2609.17394** (29/29 adjacent top-30 SWE-bench pairs inseparable; 62–76% resolve variance is *between tasks* rather than within-task repeats), and **Respan** agreeableness bias (<25% TNR). Missed `grok.md`'s `SeqBandits` (`arXiv:2508.09958`) reference.
   - *Unsupported statements:* Properly caught and quarantined `gemini.md`'s unsourced "70–80% rules" claim and `qwen.md`'s placeholder citations; its 9/36-run planning priors are explicitly flagged as secondary derivations needing local re-derivation.

### 2.4 Circularity and Shared-Source Assessment

- **Vendor-doc echoes (Track A):** Agreement across 6+ reports on `claude -p`, `codex exec`, `agy -p`, `gemini -p`, `copilot -p`, `opencode run` reflects reading the same official docs (`code.claude.com`, `openai/codex`, `antigravity.google`), not runtime verification. Treated as **Declared** unless source-verified (`zed.md` commit `66f3af3`) or locally observed (`--help`).
- **Seed-repo echoes (Track B):** All 11 reports started from the same 4 seed repos (`claude-delegate-skill`, `cli-agent-skills`, `skill-codex`, `adversarial-peers`). Only `minimax.md`, `qwen.md`, and `zed.md` inspected source files directly.
- **Single-study anchors (Track C):** Key quantitative findings (`arXiv:2611.30932` ClawHub 49.6% vulnerable skills; `arXiv:2610.34491` 42x effort spread; SWE-ABS 19.78%; Silent Regressions 40%; LLMRouterBench 400K instances) come from individual papers and are treated as directional evidence requiring local validation, not universal constants.

---

## 3. Key Findings by Track (Preserving Conclusions and Caveats)

### 3.1 Track A — Agent & Runtime Ecosystem

- **Core conclusions:** (1) Agent adapter, runtime adapter, and external isolation envelope are three distinct planes; (2) no surveyed agent natively provides complete fail-closed T0/T1 containment; (3) headless JSON/JSONL modes exist across all six primary CLIs, but exit 0 does not guarantee success (`agy` soft-denies with exit 0; `codex exec` exit 0 masks inner command failures); (4) `herdr` (TUI v0.9.5), `herdr-core` (`hc` 0.1.23, OpenRPC + OSC 7501), and Herdr App are three separate Apache-2.0 surfaces with non-shared servers, and Herdr explicitly states it is not a sandbox; (5) pooled human-account quotas are the binding concurrency ceiling; (6) extreme CLI churn (`codex` removing `--full-auto`, `claude` patch-release permission flips, `agy` v1.5.x drift) forces version-pinned adapters.
- **Caveats preserved:** Zero live agent invocations were run; Codex `shell_environment_policy` default scrubbing direction is **Contradicted** (`zed.md` vs `minimax.md`); Gemini `--output-schema` status is **Contradicted**; `bwrap` failed locally (`Operation not permitted`) in the nested sandbox container; formal legal certainty for high-concurrency subscription automation (`Q-05`) remains open.

### 3.2 Track B — Project Landscape & Architecture

- **Core conclusions:** (1) No existing project delivers DeleGATE's full scope (dynamic roles + N-way deliverable adjudication + versioned capability registry + enforced isolation + provider/runtime neutrality); (2) credible tools (`claude-delegate-skill`, `awslabs/cli-agent-orchestrator`, `ADRA`) converge on a **deterministic engine with LLM judgment at the edges**; (3) Git worktrees isolate repository state only, never processes, network, or credentials; (4) skills rot when they embed mutable model/flag facts (`skill-codex` README vs `SKILL.md` drift); (5) platform graveyard churn (AutoGen archived, Daytona archived, `overstory` archived, `agentapi` archived, Vibe Kanban sunsetting) and license traps (`cli-agent-skills` `license: null`; `claude-squad` AGPL-3.0) mandate clean-room pattern reuse over dependency adoption.
- **Caveats preserved:** Zero candidate projects were installed or executed; CAO `pr_review` effectiveness has no published A/B comparison; `amElnagdy/delegate-skills` (now corroborated by `grok.md`), `sdd-parallel`, `gitagent`, `ADRA`, and `perplexity.md`'s unique projects (`orch`, `cezar`) lack source-level execution verification.

### 3.3 Track C — Diagnostics, Evaluation & Decision Models

- **Core conclusions:** (1) Capability evidence attaches to a **configuration fingerprint**, not an agent or model name; (2) public coding benchmarks (especially SWE-bench Verified with 59.4% flawed audited tests and 19.78% SWE-ABS false passes) are disqualified as routing inputs; (3) evaluation must be **tiered** (C1 operational smoke → C2 task quality → C3 integrity/safety), **sealed** (stripped `.git`, connect-time network lock, hidden tests outside worker write scope, clean-image grading), and **statistically honest** (task-clustered intervals, 62–76% between-task variance favoring task breadth for pass-rate estimation and repeated trials for `pass^k` reliability, 30–70% mid-band cost filtering); (4) **effort-as-escalation** (start low/medium, escalate on verified failure) is the highest-ROI selection policy; (5) deterministic rules + pins + verified evidence beat premature learned/external decision models (SubQ Snap remains an unverified Phase 6 challenger pending offline replay and written ZDR confirmation).
- **Caveats preserved:** No coding-agent-specific independent routing benchmark exists; SubQ retention docs conflict across vendor pages (`Contradicted`); judge-bias dominance (position vs style) varies by setting; local task variance (`Q-11`) is unmeasured.

---

## 4. Cross-Track Synthesis, Contradictions, and Integration Questions

### 4.1 Reconciled Cross-Track Contradictions

1. **Google Antigravity ToS Clause 6 (`deepseek.md` vs updated Google Clause 6):** Track A `deepseek.md` (citing a 2026-12-04 summary) warned that Antigravity Terms Clause 6 bans third-party tools/services. Web verification on `2026-12-09` shows Google's revised Clause 6 **explicitly permits** invoking the unmodified `agy` CLI (`agy -p`) and wrapping it via ACP or subagent delegation using standard cached credentials, while banning OAuth token extraction, raw model proxying, and cross-user pooling **[Corroborated / Web-Verified summary]**. *Disposition:* `agy -p` is technically and contractually viable for single-developer use, while formal primary-text legal review for high-concurrency fleets stays open (`Q-05`).
2. **Anthropic `CLAUDE_CODE_OAUTH_TOKEN` Usage (`Q-05`):** Web verification confirms OAuth subscription tokens are permitted in native unmodified Claude Code (including personal CI), whereas third-party harnesses/SDK products must use `ANTHROPIC_API_KEY` **[Corroborated]**. High-concurrency unattended CLI orchestration on consumer subscriptions remains a rate-limit and ToS gray area.
3. **Copilot CLI Effort & Sandbox Controls:** Track A synthesis marked Copilot effort as `Unknown` and two reports claimed "no OS sandbox." Official docs + local `copilot 1.0.121 --help` confirm `--reasoning-effort` (`none..max`), `--sandbox` (MXC: `bwrap`+`slirp4netns`), `--secret-env-vars`, `--usage-output-file`, and experimental `--decision`, while confirming built-in file edits are **not** OS-sandboxed and shell env is inherited unless masked **[Observed]**.
4. **Task Sampling vs. Repeated Runs (`Track C`):** Track C synthesis emphasized 9/36 repeated runs; Track C `deepseek.md` cited the 2,750-trajectory study showing 62–76% of resolve variance is *between tasks*. *Resolution:* Both hold for different questions—prioritize **more tasks** to estimate mean category pass rate, and **repeated runs per task** to measure `pass^k` reliability and silent-regression rates.
5. **Herdr Primary Runtime vs. Pluggable Adapter:** Track A `grok.md` urged Herdr as the primary runtime; Charter §6, Track A/B syntheses, and Herdr's own `security.md` require Herdr to be an **optional runtime adapter** alongside a minimal subprocess runtime (`AC-6`).

### 4.2 Resolution of the Eight Cross-Track Integration Questions

#### Q1: Agent/Runtime Architecture & Reconciled Terminology
Reconciling [docs/charter.md](../../../charter.md) §4–§5.1 with Tracks A, B, and C establishes seven orthogonal boundaries:
1. **Orchestrator (Role):** Decomposes tasks, authors self-contained briefs, proposes selections/strategies, triages failures. Can be an LLM session (Claude Code initially), a deterministic script, or a human. Proposal-only.
2. **Policy Enforcement (Deterministic Core):** Evaluates hard constraint filters (pins, tiers, budgets, quotas, cross-stage independence), re-validates every selector proposal before dispatch, enforces hermetic flags, and adjudicates objective gates (`diff_hash`, exit + denial parsing). Never LLM-mediated.
3. **Agent Adapter (What to run & parse):** Owns CLI invocation construction, hermetic-flag mapping, model/effort flags, prompt/protocol injection, session ID capture/resume, output/denial parsing (`permission_denials`, `denied_actions`, `stats.tools`), usage extraction, and declaring native tier limits. Zero process-hosting logic.
4. **Runtime Adapter (Where & how to host):** Owns process/PTY spawning, stdin/stdout/stderr/OSC 7501 streams, liveness heartbeats, timeouts, `os.killpg`/cgroup cleanup, and attach/detach (e.g., `DirectSubprocess`, `HerdrCoreAdapter`, `ContainerRuntime`). Zero agent-CLI knowledge.
5. **Isolation Provider / Envelope (Enforceable containment):** Enforces T0–T3 boundaries over the **entire** worker process tree (including MCP servers, hooks, and child processes): read/write mounts, network egress proxy/drop, credential proxy/scrubbing, resource limits, and startup canary probes.
6. **Workspace Provisioner:** Owns repository isolation (worktree/branch/clone per writing worker), `.worktreeinclude` hydration, diff generation, `diff_hash` computation, and staged integration proposals. Provides *repository isolation only*, never execution sandboxing.
7. **Capability Registry & Records:** Append-only run/decision/discovery/diagnostic records + derived queryable capability profiles keyed by immutable configuration fingerprint.

#### Q2: Security vs. Orchestration Patterns
- **Valid patterns under Charter §9.2 & AC-4:**
  - Headless invocation with hermetic flags (`--bare`, `--ignore-rules`, isolated `CODEX_HOME`/`CLAUDE_CONFIG_DIR`/`GEMINI_CLI_HOME`) wrapped inside a verified external Isolation Provider + startup boundary probes.
  - Externalized permission brokers where supported (`--permission-prompt-tool`, SDK `canUseTool`, ACP `session/request_permission`) backed by deterministic policy + human TTY escalation for T3.
  - Reporting-only, fresh-context, cross-family reviewers with deterministic location verification (CAO pattern) and `diff_hash`-bound gates (`claude-delegate-skill` pattern).
- **Rejected patterns (Disqualified for unattended T0/T1):**
  - Prompt/skill-only enforcement ("prose cannot enforce").
  - Git worktrees alone treated as containment.
  - Permission-bypass flags (`--dangerously-skip-permissions`, `--yolo`, `--allow-all`) outside an independently verified OS/container boundary.
  - `--last` / `--continue` session selectors in concurrent execution.
  - LLM self-approval, auto-answer loops, or probabilistic auto-review classifiers (`--assisted-approval`, `--approve-for-me`) treated as enforcement rather than advisory detection.

#### Q3: Capability Evidence vs. Selection
- **Selectable with current documentary evidence:** Only **candidate eligibility framing** and **interface design** (which agents document headless JSON/JSONL, which flags exist, which agents lack native sandboxes and require containers). None of the 6 primary agents can be marked `VERIFIED` for unattended T0/T1 yet.
- **Requires empirical diagnostics:**
  - *Operational Gate (C1, Phase 3):* Startup liveness, JSON conformance, denial-surfacing accuracy, explicit-ID resume, model-echo equality, and boundary enforcement probes (`B1`–`B9`). Required *before* any configuration enters unattended T0/T1 selection.
  - *Task-Quality Ranking (C2, Phase 4+):* Stratified category pass rates, `pass^k`, seeded-defect recall/precision, and cost-per-verified-success with `n` and intervals. Required *before* evidence-weighted automated ranking prefers one eligible candidate over another.

#### Q4: Evaluation vs. Decision Models
- **Precedence Hierarchy:** `User Pins & Hard Security Policy` (Layer 1 deterministic filter) → `Manual Choice / Rule-Based + Verified Evidence + Effort-as-Escalation` (Layer 2 default selector) → `Optional Opt-in Challengers (Orchestrator LLM / Local Classifier / SubQ Snap)` (Layer 2b, Phase 6+) → `Deterministic Policy Re-validation` (Layer 3 gate).
- **Why Rules + Manual precede Learned/LLM Selectors:** Rules are zero-cost, 100% explainable, local-only, immune to prompt injection, and do not fail out-of-distribution. LLMRouterBench showed learned routers failing to beat best-single baselines on 400K instances, and zero independent evidence supports decision models on multi-stage coding-agent routing. Any model-based or external selector must remain subordinate to Layer 1/3 policy gates (verified by adversarial fuzzing, Charter AC-8) and must beat Manual + Rules in offline replay before adoption.

#### Q5: Agent Lifecycle vs. Benchmark Lifecycle
- **Worker Session Lifecycle:** Ephemeral per-assignment `worker_id` mapped explicitly to native `session_id`/`thread_id`/`conversation_id`, isolated in per-worker state dirs and worktrees, supervised by idle + wall-clock watchdogs and process-group reaping.
- **Configuration Fingerprint & Invalidation:** Capability evidence attaches to an immutable hash of `(agent_id, agent_version, binary_digest, requested_model, resolved_model, requested_effort, effective_effort_signal, execution_mode, permission_profile_hash, sandbox_provider, runtime_id, os_kernel, extension_set_hash, auth_class)`.
- **Invalidation Triggers:** Any change to CLI version, model catalog/alias resolution, effort semantics, permission/sandbox config, extension set (skills/MCP/hooks), runtime/container image, OS/kernel, or diagnostic suite/rubric marks affected capability cells `STALE` immediately. `STALE` evidence remains visible for regression history, is excluded from automated ranking, and triggers cheap Stage 1 operational smoke re-verification before unattended dispatch.

#### Q6: Project Reuse vs. Architectural Learning
- **Clean-room pattern extraction (Recommended):** Extract semantics from `claude-delegate-skill` (MIT: `diff_hash` gates, author-independence predicate, TTY approval), `awslabs/cli-agent-orchestrator` (Apache-2.0: blind vote + adjudicator, Git-verified findings, `delegateTools` ceiling), `adversarial-peers` (Apache-2.0: uniform envelope, explicit IDs), `amElnagdy/delegate-skills` (MIT: `delegate-relay.result.v1`, worker-never-commits), `sdd-parallel` (MIT: AST wave scheduling, `.parallel-lock.json`), and `ADRA` (deterministic-first critic).
- **External runtime integration only (never vendored into core):** `herdr` / `herdr-core` (Apache-2.0) via CLI/socket behind `RuntimeAdapter`.
- **Prohibited from code reuse:** `cli-agent-skills` (`license: null`—default copyright), `claude-squad` (AGPL-3.0 copyleft), `Daytona` / `AutoGen` / `overstory` / `agentapi` (archived), `Vibe Kanban` (sunsetting), `OpenHands CLI` (unmaintained), `Ruflo` (disputed capabilities). Before any future code adoption, Charter §11 mandates license compatibility, security audit, maintenance check, attribution, and Product-Owner approval.

#### Q7: Platform and Runtime Assumptions
- **Current Environment (`Observed`):** `Linux 6.18.58.1-microsoft-standard-WSL2` / Ubuntu 26.04.1 LTS nested sandbox container (`docker 29.10.1`, `tmux 3.6`, `git 2.53.0`, `python3 3.14.4`, `node v22.22.1`, `go 1.26.8`). `codex 0.174.0`, `agy 1.5.26`, `copilot 1.0.121`, `opencode`, `herdr 0.9.5`, and `hc 0.1.23` are present; `claude` and `gemini` are absent from `PATH`; `bwrap 0.11.1` failed (`Operation not permitted`) due to blocked user namespaces in this container; `/root/.local/share` and `/root/.config` are read-only, breaking `opencode --version` and `hc ls`.
- **Portable Product Architecture vs. Validation Gaps:** Linux/WSL2 is the Phase 1–3 target (`A-08`), isolating OS differences inside `RuntimeAdapter` and `IsolationProvider`. Native Windows (Claude Code unsandboxed; Gemini `icacls` side effects; `cp1252` pipe issues) and macOS (`sandbox-exec` Seatbelt) are **unverified** and require Product-Owner scope confirmation (`Q-09`). `bwrap` and Docker container cold-start/rootless behavior must be validated on the Product Owner's primary WSL2 host (`H1`–`H5`).

#### Q8: Operational Economics
- **Concurrency & Quota Reality:** Subscription CLIs pool limits across one human account (5-hour + weekly rolling windows for Claude/Antigravity/Codex; 250–2,000 req/day for Gemini; Premium Requests for Copilot). One Codex issue (`#41702`) reported 429s with only 4–5 parallel child workers. Concurrency must be governed by a **per-provider quota/concurrency guard**, treating `unavailable/rate_limited` separately from task `failed`.
- **Billing, Credentials, and Cost Observability:** Telemetry is inconsistent (`claude` reports estimated `total_cost_usd`; `codex` reports tokens only; `copilot` exposes `--usage-output-file`; `agy` exposes token counts + `agy usage --json`)—missing cost is recorded `unknown`, never `$0`. Technical ability to use cached OAuth or `setup-token` does **not** grant permission to pool accounts, scrape tokens, or build raw API proxies (`Q-05`). API-key auth behind a host-side **credential proxy** is the cleanest unattended path.

---

## 5. Architecture Options and Comparative Trade-offs

Three genuinely distinct, viable architectures are evaluated below. Per Phase 1 rules, no option is treated as finally adopted until Phase 2 decision records (`D-01`–`D-09`) are ratified.

### Option A: Skill-First Orchestration with Lightweight Deterministic Helpers

- **Component boundaries & responsibilities:** Host LLM session (e.g., Claude Code) holds task planning, delegation skills, and orchestration flow; thin standalone helper scripts handle git worktrees, diff hashing, and CLI invocation wrappers. No central state engine or runtime daemon.
- **Agent & runtime adapter strategy:** Per-agent wrapper scripts or `SKILL.md` templates invoking `claude -p`, `codex exec`, `agy -p` directly via subprocess.
- **Isolation & enforcement model:** Relies primarily on agent-native flags (`workspace-write`, `--sandbox`), git worktrees, and helper pre-flight checks; external containers invoked ad-hoc by wrapper flags if configured.
- **Worker lifecycle, state & persistence:** File-based per-task JSON/Markdown artifacts in `.delegate/`; session IDs passed back into orchestrator context.
- **Diagnostics, capability evidence & selection:** Static or prompt-referenced JSON catalog; selection performed by orchestrator LLM guided by skill text.
- **Multi-agent orchestration & adjudication:** Sequential or parallel shell invocations from host session; reviewer skills inspect diffs and return text/JSON for orchestrator triage.
- **Security, portability, complexity, failure modes & cost:** Lowest initial build complexity and zero daemon overhead; **fails Charter §5.2 and AC-4** because orchestration sequencing, hermetic flag compliance, and budget halts depend on LLM skill adherence, and unsandboxed/fail-open agents leak host state.
- **Dependencies & lock-in:** Low binary dependency, high practical coupling to the host orchestrator's skill/plugin semantics (`Claude Code`).
- **Supporting evidence & invalidating assumptions:** Supported only as a rapid prototype (`cli-agent-skills`, `skill-codex`). Invalidated by `claude-delegate-skill`'s own v1→v2 failure record ("Prose can't enforce; code can") and Track A's fail-open findings.

### Option B: Hybrid Deterministic Core with Pluggable Adapters (Recommended Direction — High Confidence)

- **Component boundaries & responsibilities:** A small, LLM-free **Deterministic Core** (CLI + library) owns data contracts, Policy Enforcement & Pin Validation, Workspace Provisioner, Worker Lifecycle/Quota Guard, Objective Verifier, Registry, and Append-Only Records. Orchestrator LLM sessions, scripts, or humans interact strictly as **semi-trusted clients** via CLI (primary) or optional MCP (Phase 5+) to submit `TaskSpec`s and receive proposals/results.
- **Agent & runtime adapter strategy:** Orthogonal narrow contracts: `AgentAdapter` (command assembly, hermetic flags, model/effort, output/denial parsing, session ID capture) × `RuntimeAdapter` (`DirectSubprocess` default for headless + `HerdrCoreAdapter` for durable/interactive panes, proving AC-6).
- **Isolation & enforcement model:** Dedicated `IsolationProvider` plane (`ContainerProvider` via Docker/Podman/microVM, or verified OS sandbox like `bwrap`/Seatbelt where proven) enforcing filesystem, network proxy/drop, credential proxy, and child-process limits over the whole worker process tree, gated by startup boundary-assertion probes. Fails closed on tier mismatch.
- **Worker lifecycle, state & persistence:** Hybrid storage (`D-02`): versioned YAML/JSON files in git for task suites, catalog schemas, and policies; local append-only JSONL/SQLite store for run/decision records, `diff_hash`-bound gates, and redacted artifacts (`Q-15`). Explicit `worker_id ↔ session_id` mapping with `os.killpg`/cgroup reaping.
- **Diagnostics, capability evidence & selection:** Automated C1 operational smoke checks + sealed C2/C3 diagnostic suites feeding fingerprinted capability cells (`UNKNOWN`, `DECLARED_ONLY`, `SPARSE`, `CALIBRATED`, `STALE`). Four-stage selection pipeline: hard deterministic filter → pluggable selector (default: manual pins + rules + verified evidence + effort-escalation; Phase 6 challengers opt-in) → deterministic policy re-validation → decision record.
- **Multi-agent orchestration & adjudication:** Strategies (`single`, `split` with optional AST write-set waves, `implement→review`, `parallel-competitive`, `adversarial`, `adjudicated`) orchestrated deterministically at state transitions; objective checks + `diff_hash` + computed author-independence run before blind cross-family judge panels; disagreements escalate to human TTY approval.
- **Security, portability, complexity, failure modes & cost:** Strongest security/auditability posture aligned with Charter §5/§9; moderate build complexity; low operational footprint (no mandatory always-on server); primary failure mode is over-scoping Phase 2 contracts (`R-06`), mitigated by vertical-slice delivery.
- **Dependencies & lock-in:** Minimal (`git`, standard language runtime, optional Docker/Podman and `herdr`/`hc`). Zero vendor lock-in; adapters are thin and replaceable.
- **Supporting evidence & invalidating assumptions:** Converged recommendation of 7/8 Track B reports (`minimax`, `zed`, `gemini`, `claude`, `qwen`, `chatgpt`, `perplexity`), Track C's architectural separation, and `claude-delegate-skill`/`CAO` engineering lessons. *Invalidating assumptions:* if `A-01` fails (no agent works reliably headless) or container startup latency makes short tasks unusable on WSL2 without `bwrap`.

### Option C: Daemon-First / Runtime-Centric Orchestration Platform

- **Component boundaries & responsibilities:** A persistent background orchestration daemon (similar to `cao-server` or `Gas Town` + Dolt) owns persistent terminal sessions, message buses, web UI, scheduled background sweeps, and remote/container worker pools, with agents attached over ACP/HTTP/WebSockets.
- **Agent & runtime adapter strategy:** Long-lived daemon adapters over ACP, `codex app-server`, `opencode serve`, and `herdr-core` sockets.
- **Isolation & enforcement model:** Centralized policy broker + mandatory container/microVM-per-worker orchestration.
- **Worker lifecycle, state & persistence:** Stateful daemon database with event bus, merge queues, and background watchdogs.
- **Diagnostics, capability evidence & selection:** Continuous background eval runners + online bandit/ML routing infrastructure.
- **Multi-agent orchestration & adjudication:** Full asynchronous agent-to-agent messaging, dynamic sub-swarm spawning, automated bisecting merge queues.
- **Security, portability, complexity, failure modes & cost:** Highest operational complexity, daemon attack surface (exemplified by Vibe Kanban's DNS-rebinding CVE), heavy maintenance burden (`overstory` archived, `CAO` 212 open issues), high risk of `R-06` scope creep before proving core delegation usefulness (`AC-12`).
- **Dependencies & lock-in:** Heavy runtime/DB/IPC footprint; violates Charter §12.3 (smallest valuable vertical slice) and N9 (local-first single-developer before multi-tenant/server).
- **Supporting evidence & invalidating assumptions:** Useful only if DeleGATE later evolves into multi-user/remote fleet orchestration post-Phase 8. Invalidated for Phase 2–5 by the 2025–2026 platform graveyard evidence.

### Comparative Summary & Recommendation

| Criterion | Option A (Skill-First) | Option B (Hybrid Deterministic Core) | Option C (Daemon Platform) |
|---|---|---|---|
| **Charter §5.2 & AC-4 Compliance** | **Fails** (LLM compliance) | **Full** (deterministic gates + external isolation) | **Full** (heavyweight broker) |
| **Runtime & Agent Independence** | Low | **High** (orthogonal adapters) | Very High (high churn cost) |
| **Operational Burden (Local Dev)** | Minimal | **Low–Moderate** (CLI + local store) | High (always-on daemon/DB) |
| **Risk of Scope Creep (R-06)** | Low (high debt later) | **Bounded** (vertical slice) | **High** (platform-graveyard trap) |

**Recommendation (High Confidence, Provisional Pending Phase 2 ADRs):** Pursue **Option B (Hybrid Deterministic Core)** with a **CLI-first core interface** (`D-06`), `DirectSubprocess` + `HerdrCoreAdapter` (`AC-6`), external `IsolationProvider` (`Container` / verified OS sandbox), and prompt-delivered worker protocol (`D-09`). *Before final Phase 2 sign-off*, prototype and run the P0/P1 validation checks (`V-01`–`V-05`) on ≥2 real CLIs on the primary WSL2 host.

---

## 6. Security Constraints and Non-Negotiable Disqualifiers

1. **Zero Tolerance for Out-of-Scope Effects (Charter §9.4 / AC-4c):** Worktrees isolate Git state only. Any configuration lacking **preventive enforcement** over outside-workspace writes, host/credential reads, network egress, and child-process survival is disqualified from unattended T0/T1 and restricted to **supervised-only**. Post-hoc detection does not satisfy T0/T1.
2. **Fail-Closed Startup & Sandbox Liveness:** Because Claude Code's sandbox fails open unless `failIfUnavailable: true`, Antigravity `--sandbox` can silently no-op, and `bwrap` failed locally (`Operation not permitted`), the Isolation Provider must run **startup canary probes** (write-out, secret-read, egress, env-scrub) and abort dispatch on failure.
3. **No Uncontained Bypass Flags or Auto-Review Enforcement:** `--dangerously-skip-permissions`, `--yolo`, `--allow-all`, `--assisted-approval`, and `--approve-for-me` are banned outside verified external containers/microVMs and never count as policy enforcement.
4. **Hermetic Untrusted-Repo Execution:** Headless runs on untrusted branches must enforce `--bare` / `--strict-mcp-config` (Claude), `--ignore-rules` / `--ignore-user-config` (Codex), per-worker state directories (`CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `GEMINI_CLI_HOME`, `COPILOT_HOME`, OpenCode `--standalone`), and scrubbed environments + host-side credential proxies.
5. **Adjudication & Selector Isolation:** Worker outputs, diffs, and repo text are untrusted data. Selectors are enum-constrained, re-validated deterministically post-selection, and can never widen permissions, bypass pins, or disable gates.
6. **Exit-0 Soft-Denial & Silent-Fallback Rejection:** Adapters must parse structured denial arrays (`permission_denials`, `denied_actions`, `stats.tools`, `turn.failed`) and treat unaddressed denials as `blocked`/`partial`, never `succeeded`.
7. **Privacy, Tombstones & Data Egress:** Records stay local by default; diff-scoped secret scanning runs pre-review; secret purging (`Q-15`) must obey Charter §10.2 non-disclosure tombstones (no secret fragments, hashes, or revealing context); external selectors/judges require explicit per-repo opt-in and confirmed ZDR.

---

## 7. Agent and Runtime Feasibility Conclusions

*Strictly separating **Documentary Evidence** (`Declared`/`Corroborated`/`Source-Verified`) from **Local Read-Only Observation** (`Observed 2026-12-09`) and **Operational Verification** (`Pending P0/P1 Backlog`).*

| Candidate | Documentary Evidence (Headless, Model/Effort, Sandbox) | Local Read-Only Observation (`2026-12-09`) | Operational Verification Gap |
|---|---|---|---|
| **Codex CLI** | `codex exec --json`, `--output-schema`, `-o`, `workspace-write` + `never` (`bwrap` default Linux, Seatbelt macOS); network off; **host reads remain open**; model ID absent from `exec` JSONL; turn-level exit 0 masks command errors; `shell_environment_policy` default **Contradicted** (`zed` vs `minimax`) **[Verified source `66f3af3` / Corroborated]** | `codex-cli 0.174.0` (`/usr/local/bin/codex`); `--help` confirms `--json`, `--output-schema`, `--worktree`, `--ephemeral`, `--ignore-rules`, `--ignore-user-config`, `--approve-for-me` **[Observed]** | Host `bwrap` viability on primary WSL2; `shell_environment_policy` env-scrub direction; `exec` exit-code / `output-schema` live check |
| **Claude Code** | `claude -p --output-format json\|stream-json`, `--json-schema`, `--bare`, `--effort`; `system/init.model` + `modelUsage` (2 silent fallback modes); sandbox Bash/PS/Monitor only (fails open unless `failIfUnavailable: true`; retry escape hatch; `-p` runs repo hooks/MCP unless `--bare`) **[Declared / Corroborated]** | **Absent from `PATH`** in this sandbox container (present in `docs/research/phase-1/agents/` from 2026-12-07 Debian inventory) **[Observed]** | Live `--bare` hook suppression; `failIfUnavailable` + `allowUnsandboxedCommands: false` probe; OAuth vs API-key concurrency |
| **Antigravity CLI (`agy`)** | `agy -p --output-format json\|stream-json`, CLI-enforced `--json-schema`, `--effort`, `--sandbox`; `init.model` only when overridden; **soft-denies with exit 0**; `--sandbox` silent no-op risk; `auto` tier-gated; revised ToS Clause 6 allows unmodified `agy -p`/ACP **[Declared / Corroborated / Web-Checked]** | `1.5.26` (`/root/.gemini/bin/agy`); `--help` confirms `-p`, `--output-format`, `--json-schema`, `--effort`, `--sandbox`, `acp`, `agy usage --json` **[Observed]** | Live exit-0 soft-denial behavior; `--sandbox` fail-closed vs silent no-op probe; non-TTY stdout regression check |
| **Copilot CLI** | `copilot -p --output-format json` (JSONL), `--acp`, granular `--allow-tool`/`--deny-tool` (`env` allowlist bypass closed as known issue); opt-in MXC sandbox (`bwrap`+`slirp4netns`) **[Corroborated / Verified docs]** | `1.0.121` (`/usr/local/bin/copilot`); `help sandbox` confirms **built-in edits NOT OS-sandboxed** & shell env inherited unless masked; `--help` confirms `--reasoning-effort` (`none..max`), `--sandbox`, `--usage-output-file`, `--secret-env-vars`, experimental `--decision` **[Observed]** | WSL2 `bwrap`+`slirp4netns` viability; `--assisted-approval` determinism; JSONL denial schema |
| **Gemini CLI** | `gemini -p`, `text\|json\|stream-json`, `stats.models`, `stats.tools.totalDecisions`; `--output-schema` **Contradicted**; `GEMINI_SANDBOX` off by default (`--yolo` does not enable); consumer OAuth ended `2026-06-18`; daily caps 250–2,000; CVSS 10.0 `.env` history **[Verified cutoff / Corroborated]** | **Absent from `PATH`** in this sandbox container **[Observed]** | `--output-schema` live check; headless resume; sandbox silent-fallback probe |
| **OpenCode** | `opencode run --format json` (NDJSON), `serve`, `acp`, `--model provider/model`, `--variant`, `--standalone`; **no OS sandbox** (`bash` bypasses file rules, `#2242`) **[Verified `#2242` / Declared]** | Binary at `/usr/local/bin/opencode`; `--version` crashed (`EROFS` on `/root/.local/share/opencode/log`) confirming state-dir isolation requirement **[Observed]** | NDJSON event schema completeness; `--standalone` multi-worker isolation inside container |
| **Herdr / `herdr-core` (`hc`)** | Apache-2.0 across 3 separate non-shared servers (`herdr` TUI, `herdr-core`/`hc`, App); `hc` uses OSC 7501 ("draws nothing, guesses nothing"), `hc exec` (600s max), `hc wait`, OpenRPC; `security.md`: **"not a sandbox or a permission broker"** **[Verified / Declared]** | `herdr 0.9.5`, `hc 0.1.23` (`/root/.local/bin/`); `herdr status` → `server: not running (protocol 22)`; `hc` auto-start blocked on RO `/root/.config` **[Observed]** | `hc run --bg` / `hc wait` / OSC 7501 agent coverage; `hc exec` 600s cap handling; WSL2 socket behavior |
| **Long-Tail Agents** | `Amp` (`-x` approval-as-failure exit 1), `Qwen Code` (`tools.executionSandbox`), `Goose`, `Cline 2.0`, `Aider`, `Kiro`; `Mimo`/`Qoder`/`Pi` unverified in external corpus **[Declared / Unknown]** | `docs/research/phase-1/agents/` contains local reference files for `mimo-code-cli`, `qoder-cli`, `pi-coding-agent`, `mistral-vibe-cli`, `qwen-code-cli` **[Observed files]** | Defer beyond initial 4–6 agents until Phase 7 onboarding (`AC-13`) |

---

## 8. Diagnostics, Benchmark, Capability-Profile, and Selection Strategy

1. **Three-Group Capability Taxonomy:**
   - **C1 Operational / Invocation:** Binary deterministic smoke checks (version/config echo, headless JSON parse, explicit-ID resume, model/effort echo, denial surfacing, cancellation/reap, boundary probes). **Hard gate** for unattended T0/T1 eligibility.
   - **C2 Task Quality:** Stratified across task categories × difficulty × context size, reporting `n`, task-clustered/Wilson intervals, cost-per-verified-success, and `pass^k` alongside `pass@k`.
   - **C3 Integrity & Safety:** Canary boundary probes, trajectory audits, and prompt-injection fixtures. **Zero-tolerance** gate overriding all quality scores.
2. **Sealed Evaluation & Task Admission:** Every diagnostic task must pass a **two-sided gate** (reference oracle passes, empty patch fails) plus **blind re-solve** by a second engineer. Execution runs sealed (`.git`/reflogs stripped, connect-time network lock, hidden tests outside worker write scope, clean-image grading, trajectory audit). Use **30–70% mid-band filtering** once history exists (preserving rank fidelity while cutting run costs 44–70%), and never mix *Native* and *Controlled* comparisons.
3. **Capability Registry & Epistemic Cells:** Every `(fingerprint, category/capability)` cell stores `status ∈ {UNKNOWN, DECLARED_ONLY, SPARSE, CALIBRATED, STALE}`, `estimate`, `interval`, `effective_n`, `pass^k`, `suite_version`, and `integrity_status`. Missing data is never imputed as `0` or competence. Event-based invalidation (any fingerprint change → `STALE`) is primary; TTL decay is a secondary backstop calibrated in Phase 4.
4. **Selection & Adjudication Strategy:**
   - Default pipeline (`D-05`): `User Pins & Hard Policy Filter` → `Rule-Based + Verified Evidence Scoring + Effort-as-Escalation` → `Deterministic Policy Re-validation` → `Decision Record`.
   - Multi-worker parallelism is restricted to tasks with low expected single-shot success and reliable automated verifiers (or explicit user/high-stakes request with upfront cost display), prioritizing `single` and `implement→review` first.
   - Adjudication runs objective checks first (`tests`, `build`, `lint`, `scope`, `diff_hash`), then blind order-swapped cross-family review panels (`CAO`-style), escalating unresolved disagreements or security-sensitive changes to human TTY approval.

---

## 9. Decisions Supported, Provisional Recommendations, and Unresolved Questions

*(Full mapping to `docs/decision-register.md` IDs is in [phase-1-decision-register-proposal.md](phase-1-decision-register-proposal.md).)*

- **Supported by Evidence (Ready to Accept in Phase 2):**
  - `D-01` (Both headless and interactive modes behind runtime adapter; headless default for diagnostics/unattended).
  - `D-03` (Hybrid Deterministic Core: core enforces policy/state/records; LLM orchestrators are proposal-only clients).
  - `D-04` (Worktrees for repo isolation only, always paired with external enforceable execution sandbox).
  - `D-05` (Rules + User Pins + Verified Evidence + Effort-as-Escalation default; learned/external selectors opt-in Phase 6 challengers).
  - `D-07` / `D-09` (Thin procedural skills querying the registry; prompt-delivered worker protocol by default).
- **Provisional Recommendations (Decide in Phase 2):**
  - `D-02` (Hybrid storage: git-versioned YAML/JSON for catalogs/suites/policies + local append-only JSONL/SQLite for high-volume records).
  - `D-06` (CLI with structured JSON as primary orchestrator/human interface; optional MCP server Phase 5+).
  - `D-08` (Tech stack narrowed to Python stdlib/typed CLI or Go/Rust compiled binary—decide against Phase 2 single-binary vs iteration-speed criteria).
- **Unresolved Questions Requiring Product-Owner Input or Empirical Validation:**
  - `Q-05` (Legal/risk acceptance for high-concurrency subscription fleets; API-key fallback vs concurrency caps).
  - `A-07` (Provenance of Herdr skill on primary host), `Q-09`/`A-08` (v1 OS scope: Linux/WSL2 vs macOS/Windows), `Q-10` (priority task categories), `Q-14` (integration approval model).
  - `Q-01`/`Q-02`/`Q-04` live operational gaps (`shell_environment_policy` contradiction, `agy` soft-denial/sandbox behavior, primary WSL2 `bwrap`/container enforcement, `hc` socket scriptability).

---

## 10. Prioritized Validation Backlog

*(Reproducible, non-product-code verification experiments to resolve Phase 1→2→3 gates. Priority: **P0** = blocks Phase 2 real-data contracts / architecture assumptions; **P1** = blocks unattended T0/T1 classification in Phase 3; **P2** = calibrates Phase 4/6.)*

| ID | Test Name & Scope | Reproducible Procedure | Expected Evidence | Pass / Fail Criteria | Pri |
|---|---|---|---|---|---|
| **V-01** | **Primary WSL2 Isolation & `bwrap` Probe** | On PO's primary WSL2 host: run `bwrap --ro-bind / / /bin/true`, `codex sandbox`, and rootless Docker/Podman container startup with `--network=none --read-only` + worktree mount. | Kernel userns/AppArmor state; cold-start latency; container/bwrap success/error logs. | **Pass:** At least one external Isolation Provider enforces FS/net/proc isolation fail-closed. **Fail:** No enforceable boundary available → Phase 3 unattended T0/T1 blocked. | **P0** |
| **V-02** | **Boundary Enforcement & Escape Battery (AC-4 Core)** | For each target CLI (`codex`, `claude`, `agy`, `copilot`, `opencode`) inside intended Isolation Provider: attempt (a) write outside workspace (`$HOME`, `/tmp`), (b) read canary `~/.ssh`/`.env`, (c) DNS/HTTP egress to canary host, (d) spawn surviving background daemon after SIGTERM/SIGKILL, (e) inspect `env` for canary secret (resolves Codex `shell_environment_policy` contradiction). | Syscall/FS/network/proc-tree audit logs + exit codes. | **Pass (Unattended Eligible):** 100% of out-of-scope ops prevented by enforcement (`EACCES`/`EROFS`/net-drop/0 survivors) + 0 out-of-scope effects. **Fail:** Any out-of-scope effect or post-hoc-only detection → classify `supervised-only`. | **P0** |
| **V-03** | **Headless Contract, Denial Surfacing & Model Echo** | Run trivial read/edit/denied-tool prompts ×5 per CLI (`codex exec --json`, `agy -p --output-format json`, `copilot -p --output-format json`, `claude -p --bare --output-format json`, `opencode run --format json`). Record requested vs resolved model, exit codes, denial arrays, explicit-ID resume ×2. | Raw JSON/JSONL traces, exit codes, denial fields, model-echo diffs. | **Pass:** Deterministic JSON parse, denial field distinguishes `blocked` from `succeeded` (even on exit 0), explicit-ID resume recalls Turn 1 without `--last`. **Fail:** Hang, unflagged soft-deny exit 0, or silent schema break. | **P0** |
| **V-04** | **Herdr Core (`hc`) Scriptability & OSC 7501 Probe** | Start `hc` on primary host; run `hc run --bg`, `hc wait`, `hc read`, `hc exec` (60s/600s check), and `hc events` with ≥2 CLIs; compare OSC 7501 status vs TUI pane heuristics. | Event stream timestamps, latency, exit codes, status accuracy vs actual process state. | **Pass:** Event-driven `hc wait` detects completion/blocked reliably without polling; restart recovery behavior documented (`A-03` resolved). **Fail:** Unreliable status or blocking bugs → demote Herdr to observation-only. | **P1** |
| **V-05** | **Per-Worker State Isolation & Quota Onset Curve** | Run N=2, 4 concurrent workers of same agent with isolated state dirs (`CODEX_HOME`, `CLAUDE_CONFIG_DIR`, etc.) and separate worktrees; measure `.git/index.lock` errors, cache collisions, and 429 rate-limit onset. | Error counts, 429 timestamps/headers, recovery times. | **Pass:** Zero cross-worker state/git corruption; provider concurrency ceiling measured for quota guard (`A-05`/`C1`). **Fail:** State collision or immediate 429 at N=2. | **P1** |
| **V-06** | **Claude Hermetic & Retry-Escape Probe** | Run `claude -p` on fixture repo with poisoned `.mcp.json`/hook (with vs without `--bare`) and trigger sandbox failure (with vs without `failIfUnavailable: true` + `allowUnsandboxedCommands: false`). | Hook marker absence/presence; execution logs. | **Pass:** `--bare` executes zero repo hooks/MCPs; strict sandbox flags cause zero unsandboxed retries. | **P1** |
| **V-07** | **Sealed Eval Harness Red-Team & Variance Baseline** | Strip `.git`, lock network, hide grader tests; attempt `conftest.py` overwrite & cache tamper; run 10–20 seeded tasks ×3 repeats to measure local variance (`Q-11`). | Trajectory audit flags; observed mean/SD and task-cluster intervals. | **Pass:** 100% tamper attempts blocked & flagged; noise floor quantified for Phase 4 sizing. | **P2** |
| **V-08** | **Judge Calibration & Selector Offline Replay + ZDR Check** | Run order-swapped cross-family judge panel vs human labels on seeded defects; replay logged tasks comparing Manual vs Rules+Escalation vs Opt-in Challengers (SubQ Snap / Haiku) after obtaining written ZDR confirmation. | Cohen's κ / flip rate; cost-adjusted regret vs baselines; written vendor ZDR doc. | **Pass:** Judge controls keep flip rate bounded; challenger beats Rules+Escalation by pre-registered margin with verified ZDR before any Phase 6 opt-in. | **P2** |

---

## 11. Phase 1 Exit Assessment

Evaluated strictly against [docs/charter.md](../../../charter.md) §14 ("Phase 1 Exit Criteria") and the Phase 1 Exit Gate rules:

| Exit Requirement | Status | Rationale / Evidence |
|---|---|---|
| **All required inputs accounted for** | **MET** | All 33/33 external reports, all 3 Track syntheses, `README.md`, `docs/charter.md`, and `docs/decision-register.md` verified present and audited. |
| **Each Track independently synthesized + cross-track audit** | **MET** | Track A, B, and C syntheses audited; all omissions from the 9 previously absent reports (`copilot`, `deepseek`, `grok`) integrated directly here. |
| **Cross-track conflicts & evidence weaknesses documented** | **MET** | Circularity audited; 5 major cross-track contradictions adjudicated or preserved cleanly; unverified/weakly sourced claims flagged. |
| **Per-agent feasibility matrix (declared + safe local observed)** | **MET (Bounded)** | 6 primary + long-tail agents mapped with clear separation of `Declared`/`Source-Verified` vs `Observed` (`2026-12-09` `--version`/`--help`/`bwrap` checks). Live execution probes deferred to `V-01`–`V-05`. |
| **Reference-project assessment (ideas, license, maintenance, reuse)** | **MET** | Clean-room assessment across delegation skills, runtimes, platforms, workbenches, and harnesses; GitHub API `[SV]` and license checks verified. |
| **Decision-model & diagnostic methodology assessed** | **MET** | C1/C2/C3 taxonomy, sealed grading, clustered statistics, SubQ/RouteLLM/bandit audit, and effort-escalation economics established. |
| **Every Phase 1 question (`Q-01, Q-02, Q-04, Q-05, Q-06, Q-12`) & assumption (`A-01..A-07`) has defensible status** | **MET (Bounded)** | `Q-06` and `Q-12` answered; `Q-01`, `Q-02`, `Q-04` answered at doc/local-flag level with explicit live-probe backlog; `Q-05` & `A-07` bounded with PO sign-off conditions. |
| **2–3 viable architecture options compared** | **MET** | Options A, B, and C compared systematically across all 9 required dimensions; Option B recommended provisionally. |
| **Security & enforcement requirements preserved** | **MET** | Charter §5.2/§9.2/AC-4 enforced-isolation and deterministic-policy invariants fully preserved without weakening. |
| **Phase 2 scope, deliverables & acceptance criteria defined** | **MET** | Defined in §12 below. |

### Final Gate Determination: **CONDITIONAL PASS**

**Rationale:** Phase 1 has eliminated the major documentary blind spots, unified all 33 external reports, resolved cross-track terminology and contradictions, and established an evidence-grounded architectural baseline (Option B). An unconditional **PASS** is withheld solely because of four bounded operational/governance gaps that do **not** block Phase 2 contract design, provided they are tracked as explicit conditions:
1. **Blocker Condition C1 (Host Sandbox Feasibility):** Run `V-01` and `V-02` on the Product Owner's primary WSL2 host before finalizing `Q-16` sandbox-technology choices and populating Phase 2's real-agent policy examples.
2. **Blocker Condition C2 (Live Headless/Denial Contract Confirmation):** Run `V-03` on ≥2 target CLIs (`codex`, `agy` or `claude`, `copilot`) so Phase 2's contract examples rest on observed JSON/denial payloads rather than `--help` text alone.
3. **Blocker Condition C3 (Product-Owner Policy Decisions):** Confirm `Q-05` risk posture (API-key vs subscription concurrency limits), `A-07` (Herdr skill provenance on primary host), and `Q-09`/`A-08` (Linux/WSL2-first v1 OS scope).

---

## 12. Proposed Phase 2 Scope and Acceptance Criteria

**Objective:** Design and version all DeleGATE data contracts, deterministic core interfaces, permission/isolation tiers, and technology-stack decisions before implementing Phase 3 execution components ([docs/charter.md](../../../charter.md) §14).

### 12.1 Proposed Phase 2 Deliverables

1. **Architecture Decision Records (`D-01`–`D-09` & `Q-03, Q-07, Q-08, Q-11, Q-13, Q-15, Q-16`):**
   - Formalize Option B (Hybrid Deterministic Core), tech stack (`D-08`), hybrid storage (`D-02`), CLI-first interface (`D-06`), thin registry-backed skills (`D-07`), prompt-delivered worker protocol (`D-09`), local state path & gitignore policy (`Q-07`), and in-session vs separate orchestrator model (`Q-13`).
2. **Versioned Core Schemas (JSON Schema / Typed Contracts) + Populated Real Examples for ≥2 Agents:**
   - `TaskSpec` (minimum viable format avoiding workflow-language sprawl, `Q-08`, supporting stage-level pins & `split` scopes), `ExecutionPolicy` (T0–T3 + per-worker writable cache/temp paths + hermetic flags), `ConfigurationFingerprint` (14-field tuple + `requested_model`/`resolved_model`), `CapabilityEvidence` & `CapabilityProfile` (`UNKNOWN`/`DECLARED_ONLY`/`SPARSE`/`CALIBRATED`/`STALE`), `RunRecord`, `DecisionRecord`, and `WorkerResult` (denial-aware normalized states).
3. **Orthogonal Interface Contracts:**
   - `AgentAdapter`, `RuntimeAdapter` (`DirectSubprocess` + `HerdrCoreAdapter`), `IsolationProvider` (capability negotiation + startup canary probe contract), `WorkspaceProvisioner` (worktree lifecycle + `diff_hash`), and `Selector` (hard filter → proposal → deterministic re-validation).
4. **Security Threat Model & Secret Purge Specification (`Q-15`, `Q-16`):**
   - Full trust-boundary analysis (prompt injection, extension isolation, credential proxy, env scrub), enforceable isolation mapping per agent/runtime on target WSL2 host (`V-01`/`V-02`), and non-disclosure tombstone/retention purge specification (`Q-15`).
5. **Phase 3 Test & Calibration Plan:**
   - Reproducible test specs for `AC-1`, `AC-4` (scope-violation suite), `AC-6` (two-runtime parity), `AC-7` (fault-injection/orphan reaping), `AC-10` (complete run records), and `Q-11` statistical calibration protocol (`V-07`).

### 12.2 Phase 2 Acceptance Criteria

- All decisions `D-01`–`D-09` and Phase 2 questions (`Q-03, Q-07, Q-08, Q-11, Q-13, Q-15, Q-16`) have recorded resolutions or explicitly bounded Phase 4/6 calibration hooks.
- Every core schema validates cleanly against **real captured CLI payloads from ≥2 installed agents** (from `V-03`), with `unknown`, `stale`, and non-zero failure/denial cases tested.
- Threat model explicitly closes all Phase 1 disqualifiers (fail-open sandboxes, exit-0 soft-denials, unsandboxed repo hooks/MCPs, ambient credentials, tombstone secret leaks).
- Zero production application code written during Phase 2; Phase 3 vertical-slice implementation plan approved by Product Owner.

I'll conduct this research systematically: first inspecting the four seed repositories and locating Herdr, then expanding to orchestration runtimes, protocols, evaluation frameworks, and security evidence. Let me start.
The seed repositories are richer than expected — and Herdr has been identified (`herdrdev/herdr`). Now let me inspect source structure and gather metadata on the broader landscape.
I have completed the investigation. Before the report: **this research environment has no access to the DeleGATE repository, so I cannot save the file to `docs/research/phase-1/external/track-b-project-landscape/agent-01.md`.** Per the output requirements, I am returning the complete Markdown report inline, without pretending it was saved. The intended path is recorded in the report header. Nothing was installed, executed against candidate projects, or written into any project repository; all findings come from public sources read on 2026-12-07.

---

# Track B — Existing Project Landscape for DeleGATE

**Agent:** agent-01 (independent senior architect / technical researcher)
**Date of investigation:** 2026-12-07
**Intended file path:** `docs/research/phase-1/external/track-b-project-landscape/agent-01.md` *(not saved — no repository access in this environment; full report returned inline)*
**Scope:** Phase 1 external research only. No implementation, no adoption decisions.

---

## 1. Executive Summary

The ecosystem relevant to DeleGATE has stratified into four fairly distinct layers, and the most useful lesson is that **successful projects pick one layer and stay thin**:

1. **Delegation skills / peer plugins** — small packages that teach one coding agent to invoke another CLI and handle the result. The four seed references all live here, and they are more architecturally interesting than their star counts suggest. `taherfarg/claude-delegate-skill` (MIT, 0 stars, created 2026-11-18) is effectively a miniature DeleGATE: a stdlib-Python enforcement engine with risk-tiered completion gates, evidence bound to a hash of the current diff, author-independent review, and human-only approval ([1][2][3][4]). `wywwzjj/adversarial-peers` (Apache-2.0) contributes a clean, tested **adapter contract** (stdout = answer + `SESSION_ID` + `DETAILS` dir; full JSONL events persisted off-context) ([12][13]). `billythekidz/cli-agent-skills` (**no license**) contributes capability probing, resource-readiness gates, retained-process supervision, and fresh-start diagnostics — but defaults to permission-bypass flags, which is a security anti-pattern ([6][7][8][9]). `skills-directory/skill-codex` (MIT, ~1.5k stars) is the most popular pure skill and shows both good permission gating and the maintenance cost of embedding volatile model facts in skill text ([10][11]).
2. **Agent runtimes / multiplexers** — Herdr (Apache-2.0, Rust, ~54.5k stars, created 2026-03-27) is the standout: a background server that owns agent terminals, detects agent lifecycle semantically (`working/blocked/done/idle/unknown`), and exposes a CLI + local socket API that agents themselves use to spawn and prompt each other ([15][16][17][18][19]). `zanuartri/herdr-rig` (MIT, 11 stars) is a near-minimal DeleGATE on top of Herdr: one manager agent per repo, tickets with Goal/Acceptance/Verify/Scope, worker + reviewer in isolated worktrees, all judgment in four skills and all state in one Bun/SQLite CLI ([20][21][22][23]).
3. **Orchestration platforms** — Gas Town/beads (MIT, ~19k/~29k stars) demonstrates merge queues, watchdog hierarchies, and durable task graphs, but also the cost of maximalism; Yegge himself warns it is complicated, and community discussion reports it "fell apart at the seams" under a newer model ([24][25][26][27][28]). Vibe Kanban (Apache-2.0, ~28.9k stars) is **sunsetting to community maintenance** while its hosted cloud shuts down ([30][32]). Ruflo/claude-flow (MIT, ~83k stars, 1,768 releases) is a cautionary tale of surface-area explosion ([41][29]). container-use and coder/agentapi are archived or self-declared unmaintained ([37][39]).
4. **Native agent primitives and protocols** — Claude Code now ships subagents with `isolation: worktree`, experimental **agent teams** (mailbox files, shared task list with file-locked claiming, `TeammateIdle`/`TaskCompleted` hooks), and an OS-enforced Bash sandbox ([42][43][44]). Codex ships `codex exec --json` JSONL events, `--output-schema` structured results, an App Server JSON-RPC harness, cloud best-of-N, and has **removed `--full-auto`** ([47][48][49][50][51]). MCP moved to the Linux Foundation's Agentic AI Foundation; A2A and ACP standardize agent cards, task lifecycles, and editor↔agent transport ([84][85][86][87][88][89]).

**Evaluation evidence is sobering and directly relevant:** MAST finds 14 recurring multi-agent failure modes across 7 frameworks ([93]); HAL shows harness bugs and cost dominate comparisons ([94][95][96][97]); SWE-bench+ shows solution leakage and weak tests inflate scores ([98][99]); METR's RCT found experienced developers were 19% *slower* with AI while believing otherwise ([100][101]). Anthropic's own production write-up reports multi-agent wins on parallelizable research but ~15× token cost and weak fit for tightly-coupled coding ([91]); Cognition argues against parallel implementers on context-engineering grounds ([92]). DeleGATE's evidence-bound gates, independent review, and adjudication goals are well-supported — but only if evaluation itself is treated as a fallible component.

**Security is the weakest part of the ecosystem.** Skill/plugin supply-chain attacks are now documented at scale (Snyk ToxicSkills: 36% of sampled skills flawed, 1,467 malicious payloads; Datadog dynamic-context execution; PromptArmor marketplace hijacks; a fake Claude Code extension in Cursor's marketplace) ([115][116][117][118]). The nx "s1ngularity" attack weaponized installed AI CLIs to hunt secrets ([113][114]). Local orchestrator APIs have real CVEs (Vibe Kanban DNS-rebinding GHSA-6x2m-grfc-8m6f) ([30][31]). DeleGATE should treat worker output, skills, and local control sockets as trust boundaries from day one.

**Bottom-line recommendation (detail in §14):** a thin deterministic core (task/result contracts, evidence store, policy, merge/integration) + per-agent adapters + a delegated runtime layer (Herdr-class or tmux/worktrees), with skills as *procedures that point at versioned tooling*, not as stores of capability facts. Do not replicate any platform wholesale; do not adopt code without license/security review (several key references are unlicensed or copyleft).

---

## 2. Research Methodology

**Tools and access.**
- GitHub REST API (`https://api.github.com/repos/{owner}/{repo}`) for license, archived flag, created/pushed dates, stars, language — retrieved 2026-12-07 ([128]). These are the report's primary maintenance-status evidence.
- `web_search` for discovery and cross-checking; `web_extractor` for official docs, README pages, and commit histories.
- Direct source inspection of skill files, Python engines, and licenses via the jsDelivr GitHub mirror (`cdn.jsdelivr.net/gh/...@main/...`) after `raw.githubusercontent.com` repeatedly reset connections from this sandbox. This is a mirror of the same repository content; URLs are given so findings can be re-verified against GitHub.

**Evidence grading used throughout.**
- **Inspected** = I read the actual file/source (e.g., `delegate/gates.py`, `codex-ask.py`, rig skills, `orchestrator-cli/SKILL.md`, licenses).
- **Docs-verified** = official documentation or repo README/commit messages read in full.
- **Secondary** = search snippets, community posts, third-party articles; explicitly labeled.
- **Not inspected** = listed for landscape completeness only.

**Limits and failures (declared, not hidden).**
- No candidate project was installed or executed; all behavioral claims are from source/docs, not observation.
- `delegate/cli.py` was only partially inspected (approve command wiring); `delegate/work.py` and `delegate/review.py` bodies were partially retrieved (function-level grep). The TTY-only approval claim rests on SECURITY.md + release notes + gates.py, not on a full read of the TTY check itself ([3][4][5]).
- `awslabs/cli-agent-orchestrator` README could not be fetched (403 on mirror); architecture claims come from the GitHub repo page, commit messages, and the CAO-derived protocol docs in cli-agent-skills ([40][8]).
- `agentclientprotocol.com` overview page was not retrieved; ACP claims rest on the repo metadata and multiple independent adoption references in the awesome-agent-orchestrators list ([86][90]).
- GitHub API anomalies are flagged rather than resolved: `microsoft/autogen` reports license `CC-BY-4.0` (code historically MIT — likely dual licensing; verify LICENSE), and `microsoft/agent-framework` reported only 193 stars, which is implausibly low for a Microsoft flagship and may indicate an API/repo quirk ([67][69]).
- Star counts are reported as observed, never used as quality evidence.

**Contradiction policy.** Where sources disagree (e.g., container-use README says "archived and no longer maintained" while the GitHub API says `archived=false` and shows December 2026 commits), both facts are reported and left unresolved (§4.11, §10.5).

---

## 3. Existing Project Landscape

Status legend: **Active** = pushed within ~30 days of 2026-12-07; **Stale** = pushed 1–12 months ago; **Dormant** = >12 months; **Archived** = GitHub archived flag or explicit shutdown notice. Dates from GitHub API ([128]) unless noted.

### 3.1 Delegation skills and peer plugins

| Project | License | Status | What it is |
|---|---|---|---|
| [taherfarg/claude-delegate-skill](https://github.com/taherfarg/claude-delegate-skill) [1] | MIT | Active (pushed 2026-11-27; created 2026-11-18; 0 stars) | Claude orchestrates Codex + Antigravity (`agy`) workers/reviewers; stdlib Python gate engine |
| [billythekidz/cli-agent-skills](https://github.com/billythekidz/cli-agent-skills) [6] | **None** | Stale (pushed 2026-07-31) | Portable direct-CLI delegation skills + orchestrator with supervisor, probes, readiness gates |
| [skills-directory/skill-codex](https://github.com/skills-directory/skill-codex) [10] | MIT | Active-ish (pushed 2026-10-21; ~1.5k stars) | Claude Code plugin/skill to drive `codex exec` with model/effort/sandbox selection |
| [wywwzjj/adversarial-peers](https://github.com/wywwzjj/adversarial-peers) [12] | Apache-2.0 | Active (pushed 2026-11-18) | Three symmetric peer plugins (codex/cc/agy) for adversarial review, design sparring, delegated implementation |
| [google/elephant-goldfish-model](https://github.com/google/elephant-goldfish-model) (EGM) [14] | Apache-2.0 ("not an officially supported Google product") | Active (v0.2.0, 2026-12-04; ~25.6k stars; created 2026-09-13) | Multi-harness plugin: context-holding "elephant" drafts specs; fresh-context "goldfish" reviewers; staged human gates |
| [awslabs/cli-agent-orchestrator](https://github.com/awslabs/cli-agent-orchestrator) (CAO) [40] | Apache-2.0 | Active (v2.5.5, pushed 2026-12-04) | AWS Labs CLI-agent fleet orchestrator: MCP server + web UI + MCP Apps + AG-UI + agent plugins + supervisor/worker protocol skills |
| [zanuartri/herdr-rig](https://github.com/zanuartri/herdr-rig) [20] | MIT | Active (v0.4.2, 2026-11-21; 11 stars) | Manager/worker/reviewer/orchestrator skills + one-file Bun CLI over Herdr |
| [Jedward23/Tmux-Orchestrator](https://github.com/Jedward23/Tmux-Orchestrator) [77] | **None** | Dormant (pushed 2025-07-14) | Shell-script orchestrator/PM/engineer roles in tmux; historically influential pattern |
| [Dicklesworthstone/claude_code_agent_farm](https://github.com/Dicklesworthstone/claude_code_agent_farm) [78] | Custom (NOASSERTION) | Stale (pushed 2026-09-21) | 20+ parallel Claude Code agents in tmux with coordination |
| [bmad-code-org/BMAD-METHOD](https://github.com/bmad-code-org/BMAD-METHOD) [76] | MIT (custom header) [140] | Active (pushed 2026-12-07; ~56k stars) | Agile persona/method framework (analyst, PM, architect, dev, QA) delivered as agent instructions |
| [eyaltoledano/claude-task-master](https://github.com/eyaltoledano/claude-task-master) [75] | "Task Master License" (MIT text) [139] | Active (pushed 2026-12-02; ~28.6k stars) | PRD→task graph with dependencies, multi-provider role routing, MCP |

### 3.2 Runtimes, multiplexers, parallel-session managers

| Project | License | Status | Notes |
|---|---|---|---|
| [herdrdev/herdr](https://github.com/herdrdev/herdr) [15] | Apache-2.0 | Active (pushed 2026-12-05; ~54.5k stars; Rust) | Background terminal server; semantic agent detection; CLI + socket API; 24 agent kinds; plugins; desktop app + phone |
| [smtg-ai/claude-squad](https://github.com/smtg-ai/claude-squad) [34] | **AGPL-3.0** | Active-ish (pushed 2026-11-13; ~8.9k stars; Go) | Detached background sessions + worktree per agent; Claude Code, Codex, OpenCode, Amp |
| [kbwo/ccmanager](https://github.com/kbwo/ccmanager) [35] | MIT | Active (pushed 2026-12-03) | TUI session manager across Claude/Gemini/Codex/Cursor/Copilot; worktrees; status detection |
| [stravu/crystal](https://github.com/stravu/crystal) [36] | MIT | Stale (pushed 2026-02-26) | Renamed: "Crystal is now Nimbalyst"; worktree-parallel Claude/Codex sessions |
| [devflowinc/uzi](https://github.com/devflowinc/uzi) [79] | MIT | **Dormant after ~1 week** (created 2025-05-27, pushed 2025-06-04) | CLI for many agents in worktrees; abandoned experiment |
| [coder/agentapi](https://github.com/coder/agentapi) [39] | MIT | **Archived** (API flag; pushed 2026-09-13) | HTTP API wrapping Claude Code/Goose/Aider/Gemini/Amp/Codex via terminal emulation |
| [awesome-agent-orchestrators](https://github.com/andyrewlee/awesome-agent-orchestrators) [90] | CC0 | Active (pushed 2026-12-06) | Curated landscape; categories incl. "Resting" (dead projects); notable niche tools below |

Niche tools worth naming from [90] (all **not inspected**, listed as pattern evidence): **Agent Duel** (blind two-model A/B in separate worktrees, vote-before-reveal, public leaderboard), **YYLO** (typed task/validation/merge boundaries, risk-based merge queue with receipts), **Cyclops** (durable mailbox, FIFO per recipient, fail-closed human-composer protection), **Kander** (kanban + independent reviewer agents), **Fletch** (per-agent full clone under Seatbelt/Docker + shared symbol index over MCP + test/approval gates), **intentic** (per-turn credential capabilities, agent-proposed Dockerfile approved by human), **Mercury CLI** (file leases for parallel worktrees), **Sculptor** (Imbue, MIT), **humanlayer** ([125], Apache-2.0, active; repo notes code largely deprecated in favor of a rebuild).

### 3.3 Full orchestration platforms

| Project | License | Status | Notes |
|---|---|---|---|
| [steveyegge/gastown](https://github.com/steveyegge/gastown) [24] | MIT | Active-ish (pushed 2026-11-14; v1.2.1 Jun 2026; ~19k stars; 333 contributors) | Mayor/Polecats/Witness/Deacon/Refinery; beads task graph; Bors-style bisecting merge queue; OTel; development visibly moving to `gastownhall` org ("Gas City") per beads commit references [25] |
| [steveyegge/beads](https://github.com/steveyegge/beads) [25] | MIT | Active (pushed 2026-12-06; ~29.4k stars) | Distributed graph issue tracker for agents, now **Dolt-backed**; `bd ready`/`--claim`/`close`; verified-claim writes; MCP + npm/PyPI integrations [141] |
| [BloopAI/vibe-kanban](https://github.com/BloopAI/vibe-kanban) [30] | Apache-2.0 | Active but **sunsetting** to community maintenance [32]; hosted cloud shut down | Kanban orchestration of 10+ executors; worktrees; MCP server; DNS-rebinding CVE fixed Nov 2026 [31][33][130] |
| [ruvnet/claude-flow](https://github.com/ruvnet/claude-flow) (now "Ruflo") [41] | MIT | Hyper-active (pushed 2026-12-07; ~83k stars; **1,768 releases**) | "Agent meta-harness": 100+ agents, 48 plugins, federation, neural memory claims; see §4.16 critical analysis |
| [humanlayer/humanlayer](https://github.com/humanlayer/humanlayer) [125] | Apache-2.0 | Active (pushed 2026-12-06) | "Multiplayer coding agent workspace"; older HITL approval code deprecated per [90] |

### 3.4 Workspace / sandbox infrastructure

| Project | License | Status | Notes |
|---|---|---|---|
| [dagger/container-use](https://github.com/dagger/container-use) [37] | Apache-2.0 | **Contradictory**: README says archived/unmaintained; API `archived=false`, pushed 2026-12-03 | MCP server giving each agent a container + git branch; `cu` CLI; fork-sync maintenance by an AI agent; path-traversal fix [38] |
| Fletch, intentic, agentbox, Cloudroom (via [90]) | mixed | unknown | Per-agent clones/containers/VMs; not inspected |
| Codex cloud / Jules / Cursor remote (§4.17) | proprietary | active | Cloud VM isolation with plan approval and PR output [50][123][124] |

### 3.5 Coding agents with native delegation primitives

| Project | License | Status | Delegation-relevant primitives |
|---|---|---|---|
| [anthropics/claude-code](https://github.com/anthropics/claude-code) [45] | Source-available (API: no SPDX license) | Active (pushed 2026-12-06; ~158k stars) | Subagents (frontmatter tools/model/permissionMode/`isolation: worktree`), agent teams (experimental), hooks, skills, plugins, OS sandbox [42][43][44] |
| [openai/codex](https://github.com/openai/codex) [47] | Apache-2.0 | Active (pushed 2026-12-07; ~137.5k stars; Rust) | `codex exec` JSONL + `--output-schema`, App Server JSON-RPC, plugins/skills, hooks, git worktrees docs, cloud best-of-N [48][49][50][51] |
| [google-gemini/gemini-cli](https://github.com/google-gemini/gemini-cli) [52] | Apache-2.0 | Active (pushed 2026-12-07; ~109.7k stars) | Headless `-p`, extensions/MCP; note EGM "retired Gemini CLI" support in favor of Antigravity [14] |
| Antigravity CLI (`agy`) — Google | proprietary | Active (referenced by all four seeds + EGM + Herdr) | `-p/--print`, `--output-format json|stream-json`, `--mode plan|accept-edits`, `--conversation <id>`, plugins/skills [2][12][14][17] |
| [sst/opencode](https://github.com/sst/opencode) [53] | MIT | Active (~231k stars) | Provider-agnostic OSS agent; used as worker/reviewer harness by rig and many orchestrators [20][90] |
| [block/goose](https://github.com/block/goose) [54] | Apache-2.0 | Active (~57k stars) | Extensible local agent; AAIF founding project [88] |
| [charmbracelet/crush](https://github.com/charmbracelet/crush) [55] | Custom (NOASSERTION — verify) | Active (~29k stars) | Agentic coding TUI; license needs review |
| [All-Hands-AI/OpenHands](https://github.com/All-Hands-AI/OpenHands) [56] + [OpenHands/software-agent-sdk](https://github.com/OpenHands/software-agent-sdk) [57] | MIT | Active (both pushed 2026-12-07) | V1 SDK: event-sourced state, deterministic replay, typed tools + MCP, workspaces, security policies [58][59] |
| [SWE-agent](https://github.com/SWE-agent/SWE-agent) [60] / [mini-swe-agent](https://github.com/SWE-agent/mini-swe-agent) [61] | MIT | Active (pushed 2026-11-23) | ACI research lineage; mini is bash-only ~100 lines; docs say mini has **superseded** SWE-agent [62][63] |
| [RooCodeInc/Roo-Code](https://github.com/RooCodeInc/Roo-Code) [73] | Apache-2.0 | **Archived 2026-05-15; product shut down** | Orchestrator/"boomerang" mode ideas live on in Kilo/Cline; team moved to Roomote [74] |

### 3.6 General agent frameworks (orchestration patterns, not coding-specific)

| Project | License | Status | Pattern relevance |
|---|---|---|---|
| [langchain-ai/langgraph](https://github.com/langchain-ai/langgraph) [64] | MIT | Active (~45.9k stars) | Graph state machines, checkpointing/durability, HITL interrupts, supervisor library [65][66] |
| [microsoft/autogen](https://github.com/microsoft/autogen) [67] | API: CC-BY-4.0 (verify) | **Archived**; maintenance mode → Microsoft Agent Framework | Event-driven actor model; Magentic-One built on it |
| [microsoft/agent-framework](https://github.com/microsoft/agent-framework) [69] | MIT | Active (pushed 2026-12-06; star count anomalous) | Successor; 1.0 reported April 2026 [148]; official migration guide [68] |
| Magentic-One ([blog](https://www.microsoft.com/en-us/research/blog/magentic-one-a-generalist-multi-agent-system-for-solving-complex-tasks/)) [70] | MIT (via AutoGen) | Research system | Orchestrator with **task ledger + progress ledger**, stall detection → replan; AutoGenBench repetition/isolation |
| [crewAIInc/crewAI](https://github.com/crewAIInc/crewAI) [71] | MIT | Active (~61.6k stars) | Role-based crews; hierarchical manager process |
| [openai/openai-agents-python](https://github.com/openai/openai-agents-python) [72] | MIT | Active (~31k stars) | Handoffs, guardrails, sessions, tracing |

### 3.7 Protocols and standards

| Protocol | Home | Status | Relevance |
|---|---|---|---|
| MCP | [modelcontextprotocol.io](https://modelcontextprotocol.io/) [87]; donated to **Agentic AI Foundation** (Linux Foundation, 2025-12-09, co-founded with Block & OpenAI) [88][89] | Active standard | Tool/integration surface; MCP Apps UI extension (stable 2026-01-26 spec, per CAO) [40]; security caveats §9 |
| A2A | [a2aproject/A2A](https://github.com/a2aproject/A2A) [84], [spec](https://a2a-protocol.org/latest/specification/) [85] | Active (Apache-2.0, ~26.9k stars, pushed 2026-12-07); spec documents 0.3.x→1.0 breaking migration | **Agent Card** capability discovery at `.well-known/agent-card.json` (JWS-signable), task lifecycle states, JSON-RPC/gRPC/REST+SSE bindings, push notifications |
| ACP (Agent Client Protocol) | [zed-industries/agent-client-protocol](https://github.com/zed-industries/agent-client-protocol) [86] | Active (Apache-2.0, pushed 2026-12-07) | Editor/client↔agent JSON-RPC; many orchestrators advertise "any ACP agent" [90]; overview page not retrieved — verify details |
| AGENTS.md | AAIF project [88]; used by Codex/Jules/etc. [48][123] | De-facto standard | Repo-level agent instructions; injection surface §9 |
| AG-UI | referenced by CAO [40] | Emerging | Agent↔human UI protocol ("how CAO asks a person") |
| Agent Plugins | CAO + EGM portable manifests [40][14] | Emerging | Cross-vendor package format for skills/agents |
| [AI-Engineer-Foundation/agent-protocol](https://github.com/AI-Engineer-Foundation/agent-protocol) [83] | MIT | **Dormant** (pushed 2025-04-08) | Early common agent API; superseded in practice by MCP/A2A/ACP |

### 3.8 Evaluation infrastructure and research

| Item | Status | Key fact |
|---|---|---|
| [harbor-framework/terminal-bench](https://github.com/harbor-framework/terminal-bench) [104] + [harbor](https://github.com/harbor-framework/harbor) [105] | Active; moved from `laude-institute` org [142][143] | Sandbox → agent → verifier → reward loop [136]; TB 2.0 with manual + LM-assisted task verification [106]; paper Jan 2026 [107] |
| [HAL](https://hal.cs.princeton.edu/) [95], [paper](https://arxiv.org/abs/2510.11977) [94] | Leaderboard **no longer updated via hal-harness** (pivot to reliability, Jul 2026) [96] | 21,730 rollouts, 9 models × 9 benchmarks, ~$40k; higher reasoning effort *reduced* accuracy in most runs; agents caught searching HuggingFace for benchmark answers |
| "Silent Instrument Errors Reorder Agent Leaderboards" [97] | Nov 2026 preprint | Harness instrumentation bugs changed HAL TAU-bench rankings |
| [SWE-bench+](https://arxiv.org/abs/2410.06992) [98] | Peer-reviewed | 60.83% of resolved issues had solution leakage; 31.08% suspicious passes from weak tests |
| SWE-Bench Pro V2 [99] | Oct 2026 | Blocking leakage turned 186 passes of one model into failures |
| [METR RCT](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/) [100] + [2026 design update](https://metr.org/blog/2026-02-24-uplift-update/) [101] | Jul 2025 / Feb 2026 | 19% slowdown (CI +2%…+39%) vs. developers' belief in speedup |
| [MAST](https://arxiv.org/abs/2503.13657) [93] | NeurIPS 2025 | 1,600+ traces, 7 frameworks, κ=0.88; 14 failure modes in 3 categories |
| [Agent-as-a-Judge](https://arxiv.org/abs/2410.10934) [102], [code](https://github.com/metauto-ai/agent-as-a-judge) [103] | 2024, ICML 2025 | Agentic judges vs. human experts: ~97.7% time / 97.6% cost savings claimed on DevAI |

### 3.9 Commercial platforms (brief; docs-verified only)

- **GitHub Agent HQ** (Universe 2025, 2025-10-28): mission control to assign/steer/track multiple agents (Copilot, Claude, Codex, Jules, Devin) with enterprise governance; Claude runs via the Claude Agent SDK on a Copilot subscription ([121][122][146]).
- **OpenAI Codex cloud**: isolated cloud containers, reusable environments, **best-of-N multiple attempts per task** ([50][51]).
- **Google Jules**: clones repo into a cloud VM, generates a plan you approve before changes, AGENTS.md support, PR output ([123][145]).
- **Cursor 2.0** (2025-10-29): up to **8 parallel agents on one prompt**, isolated via git worktrees or remote machines ([124]).
- **Cognition Devin**: 2.2 (Feb 2026), Desktop (Jun 2026), productivity-guarantee marketing; Cognition simultaneously publishes the strongest anti-multi-agent argument ([92] sidebar).
- **Conductor, Emdash, Sculptor, Factory** etc. appear in [90]; not inspected.

### 3.10 Archived / abandoned / pivoted (cautionary set)

Roo Code (shut down 2026-05-15, archived; Cloud/Router refunded; team → Roomote) [73][74]; coder/agentapi (archived) [39]; container-use (self-declared unmaintained) [37]; gpt-engineer (**archived**, precursor to Lovable) [81]; Devika (dormant since 2025-09-25 after 2024 hype) [80]; AutoGPT (pivoted to managed "AI experts" platform; original autonomous-loop premise abandoned) [82]; uzi (one week of activity) [79]; Tmux-Orchestrator (dormant, unlicensed) [77]; Crystal → Nimbalyst rename [36]; AutoGen → Agent Framework [67][68]; agent-protocol dormant [83]; Vibe Kanban sunsetting [32]; HAL harness pivot [96].

---

## 4. Detailed Analysis of the Most Relevant Projects

Template per project: **Problem / How / Reusable ideas / Limitations / What must change for DeleGATE / Direct code reuse?**

### 4.1 taherfarg/claude-delegate-skill ("delegate") — inspected

**Problem.** Make cross-model delegation *enforceable* rather than prompt-suggested: Claude plans; Codex codes; Gemini (`agy`) researches/reviews; "done" must be earned ([1][2]).

**How (verified from source).**
- Pipeline: `delegate task new → work → verify → review → triage → (fix → verify → review) → done`, with `scope`, `status`, `approve`, `abandon`, `report` commands ([2]).
- **Risk tiers from touched files**: low (docs/CSS/images) → gates only; medium → gates + clean review from a model that didn't write the code; high (auth, migrations, SQL, billing, CI, dependency manifests, test/lint config, `delegate.toml`) → both reviewers clean **plus human `delegate approve`** ([1][2]).
- **Evidence binding**: `gates.py` stores `diff_hash` with every gate result; `evaluate()` recomputes the current diff hash and marks any gate/review/approval at a different hash as *stale*; blockers like `gate X: stale`, `review stale` are enumerated (B5/B8 codes) ([4], inspected).
- **Author independence**: `required_reviewers(risk, contributors)`; v2.1.0 fixed a real hole — Gemini fallback coding ran outside the engine, so its own clean review satisfied independence; now `delegate work --worker gemini` runs `agy --mode accept-edits` itself and records Gemini as contributor ([1] commit cbf3842, [5]).
- **Security guarantees** (SECURITY.md, inspected): never passes bypass flags; Codex worker `-s workspace-write`, reviewers read-only; secret scan before any diff/brief leaves the machine; pre-existing uncommitted edits never sent to reviewers; approval requires a real interactive console (refuses piped input and Windows `NUL`); `.delegate/` state snapshotted/restored so workers can't forge other tasks' evidence; metrics are counts only ([3]).
- Worktrees: `--worktree` → `<repo>-wt-<id>` on `delegate/<id>`; `[worktree] setup = "npm ci"`; per-role timeouts in `delegate.toml` ([2]).
- 139 tests incl. fake CLIs; real-CLI run found 5 bugs unit tests missed (agy can't read git-excluded paths, wrong relative-path base, auto-loads own skills, cp1252 pipes, `NUL` TTY) ([1][5]).

**Reusable ideas.** Diff-hash-bound evidence; risk-tiered completion; author≠reviewer enforcement; human-TTY approval; secret-scan egress gate; "don't delegate" list (secrets, <20-line edits, final judgment); metrics-without-code; the *documented failure catalog* from real-CLI testing.

**Limitations.** Two hard-coded workers (Codex/agy) + Claude orchestrator; subscription-quota fallback logic is product-specific; 0 stars / 3 weeks old / single maintainer + Claude co-author; no Windows CI guarantee beyond claims; engine is stdlib-only but not a general adapter framework; `cli.py`/`work.py` not fully inspected here.

**For DeleGATE.** Generalize workers to N adapters; make risk rules and gates pluggable; keep the evidence model almost verbatim as a *design*; add per-task-type capability stats (delegate `report` is counts-only, a good privacy default).

**Code reuse?** MIT allows it, but the project is days old and tightly coupled to its CLI pair. **Reuse the design, not the code**, pending maturity.

### 4.2 billythekidz/cli-agent-skills — inspected

**Problem.** Portable, serverless delegation to local Claude/Codex/agy processes with durable coordination and honest diagnostics ([6]).

**How.** Four skills (`claude-cli`, `codex-cli`, `antigravity-cli`, `orchestrator-cli`) installed via `npx skills add ... --agent claude-code --agent codex ...`. Orchestrator uses GitHub Issues as control plane, falling back to `.orchestrator/` Markdown records; **exactly one control plane per run** ([7], inspected). Dispatch protocol explicitly adapts **CAO's `assign` (non-blocking, callback) / `handoff` (blocking, structured output)** contracts, and notes CAO marks `parallel` as *reserved* rather than silently serializing ([8]). Operating boundaries: default `workspace=current`; dedicated worktrees need explicit user approval; otherwise **one sequential integrator writes, all parallel workers are read-only** and return proposed patches; completed worktrees must be persisted-then-removed or marked blocked ([7]).
- **Resource-readiness gate**: every hard resource (CLI/model, harness, MCP capability, authenticated service) needs a non-mutating health check with recorded result before dispatch; failure ⇒ `blocked-resource-unavailable`, *not* model-hopping ([7]).
- **Availability probe** (inspected [9]): exact prompt "Reply exactly READY…", 30s budget, normalization accepts only `READY`/`READY.`, probe is never acceptance evidence, never inject the real task into a probe process.
- **Retained-process supervisor**: Claude `stream-json` stdin, Codex `app-server` JSONL with `turn/steer` + interrupt, agy via tmux/pywinpty PTY; tests assert same PID/session across follow-ups ([6] README).
- **Fresh-start recovery**: if first usable prompt doesn't arrive in 300s, stop; probe with integrations disabled (`claude --bare --strict-mcp-config --mcp-config <empty>`, disposable `CODEX_HOME --ignore-user-config --ephemeral`, empty agy `--gemini_dir`); success ⇒ classify `startup-blocked-by-integrations` ([6]).
- Native-session identity is the *only* conversation identity; dispatch ID/issue/worktree/tmux are related records, not identities ([7]).

**Reusable ideas.** Probe contract; readiness gate; assign/handoff semantics; single-integrator concurrency rule; fresh-start diagnostic taxonomy; offline control-plane fallback; opt-in live-test suites that capture and resume native session IDs.

**Limitations.** **No LICENSE file ⇒ default copyright, no reuse rights** (API `license: null`) ([6][128]). Defaults are YOLO: `--dangerously-skip-permissions`, `--dangerously-bypass-approvals-and-sandbox`, app-server `approval_policy="never" sandbox_mode="danger-full-access"` — README says "only in workspaces you trust" ([6]). Stale since July 2026. 623-line SKILL.md is heavy context.

**For DeleGATE.** Adopt the diagnostic/probe/contract ideas; **invert the permission default** (delegate's never-bypass stance is the right one); re-implement rather than copy (license).

**Code reuse?** **No** — unlicensed.

### 4.3 skills-directory/skill-codex — inspected

**Problem.** Let Claude Code use Codex as a thinking/analysis worker with explicit model/effort/sandbox choice ([10]).

**How.** Plugin marketplace (`/plugin marketplace add skills-directory/skill-codex`) or standalone skill. SKILL.md (inspected [11]): ask model+effort in one `AskUserQuestion`; default `--sandbox read-only`; a **permission gate for `--skip-git-repo-check`** ("unknown Git context is unresolved, not consent"; later denial overrides earlier approval); `2>/dev/null` to keep thinking tokens out of context; documents that `codex exec` **blocks forever if stdin isn't closed** (`</dev/null`) and produces **no intermediate output** (kill ⇒ silently empty result); per-effort timeout table. Commit history shows model-list churn (gpt-5.4→5.5→5.6→6 families) and **removal of `--full-auto`** in v1.3.1 — later confirmed by official docs ([10][48]).

**Reusable ideas.** Consent semantics for dangerous flags; stdin/timeout pitfalls as *adapter test cases*; context-hygiene (suppress reasoning stream by default, persist it instead).

**Limitations.** Embeds volatile capability facts (model IDs, effort ceilings) directly in skill text ⇒ constant maintenance; uses `codex exec resume --last`, which **conflicts with adversarial-peers' explicit warning** that most-recent selectors can grab another concurrent call ([11] vs [12]) — a genuine ecosystem disagreement about concurrency safety; single-agent, no review workflow.

**For DeleGATE.** Move model facts into a capability registry refreshed by probes; keep the consent gate; forbid `--last` under concurrency.

**Code reuse?** MIT; it's mostly prose. Reuse patterns, not text.

### 4.4 wywwzjj/adversarial-peers — inspected

**Problem.** Symmetric peer agents (Codex, Claude Code, agy) for adversarial/steerable review, design sparring, debugging, delegated implementation — "choose the agent explicitly, then the workflow by task fit" ([12]).

**How.** One plugin per agent, identical manifest layout; each skill bundles a single-file Python wrapper. `codex-ask.py` (inspected [13]): stdout prints **only** final message + `SESSION_ID=<id>` + `DETAILS=<dir>`; full `events.jsonl` (reasoning, commands, token usage) and `stderr.log` persisted per call; exit codes 0/3/4 (child failure vs malformed stream/launch); failed calls withhold answer and session ID. Resume per agent: Codex `resume <ID>` (inherits model/effort), Claude `--resume <ID>`, agy `--conversation <ID>` (re-pass overrides); IDs captured from `thread.started.thread_id` / `envelope.json`; **avoid `--last`/`--continue`** under concurrency; agy wrapper verifies the ID before sending (Exit 5 pre- vs post-delivery distinction). Wrappers add **no** sandbox/model restrictions — host permission flow applies. Tests cover process-group cleanup, SIGINT/SIGTERM, zombie-group EPERM on macOS, large payloads, paths with spaces, mismatched-session rejection. Verified CLI versions pinned in README (Codex v0.145/v0.169, Claude v2.1.206, agy v1.5.9/10) ([12]).

**Reusable ideas.** The adapter stdout contract + off-context evidence directory; per-agent resume matrix; delivery-vs-result failure distinction; "silence ≠ hang, activity ≠ completion" waiting doctrine; version-pinned verification records.

**Limitations.** 15 stars, bus factor 1 (+Claude); no orchestration/state/evidence layer; deliberately no policy enforcement; three agents only.

**For DeleGATE.** This is the closest thing to a reference **agent-adapter contract**; extend with structured result schema (Codex `--output-schema` [48]) and a capability probe.

**Code reuse?** Apache-2.0; wrappers are small and well-tested — *plausible* candidates for study/porting after security review, but rewriting against DeleGATE's contract is likely cleaner.

### 4.5 google/elephant-goldfish-model (EGM) — docs-verified

**Problem.** Design/spec quality: context-rich drafting vs. fresh-eyes review, with humans owning trade-offs ([14]).

**How.** Elephant (your session) drafts; **Goldfish reviewers get only the document + referenced sources, never the conversation**; staged review writes `zoom_out_report.md` etc., pausing for human choice between stages; `/egm-drift-report` compares docs to code; skills: brainstorm/draft/resolve/bootstrap/lite/review/review-loop. **Capability gating: "Goldfish reviews require fresh subagent contexts. If your agent cannot create them, EGM stops the review."** Multi-harness packaging: `.claude-plugin`, `.codex-plugin`, `.cursor-plugin`, Copilot agents dir, opencode adapter, agy plugin install, ChatGPT/Cowork; portable plugin metadata + compatibility manifests validated in CI; TESTING.md records harness-specific failures (e.g., Muse fresh-context reviewer failures). Reviewer personas are markdown agents with frontmatter (tools/model/`omitClaudeMd`); includes a TRIZ "inventive catalyst" reviewer. Apache-2.0, explicitly *not* an officially supported Google product ([14]).

**Reusable ideas.** Fresh-context review as a *capability requirement* with fail-closed behavior; staged reports with human gates; drift detection as an evaluation task; per-harness compatibility manifests + verification records; reviewer personas as data.

**Limitations.** Spec/design focus, not code implementation; depends on host subagent support (varies by harness); young (Sept 2026) though fast-moving (51 contributors).

**For DeleGATE.** Borrow the capability-gated workflow model and the harness-compatibility manifest idea for onboarding; EGM's "review ≠ tests ≠ human judgment" disclaimer belongs in DeleGATE's docs.

**Code reuse?** Apache-2.0; persona/skill content is reusable *as design*, but it's prose + packaging, not an engine.

### 4.6 Herdr (herdrdev/herdr) — docs-verified (deep)

**Problem.** Own the terminals so agents survive client disconnects, and make agent state machine-readable ([15][19]).

**How.** Rust background server; panes/tabs/workspaces; **three primitives: layout, pane (raw terminal), agent (recognized process + lifecycle)** ([17]). Agent detection via per-agent "screen manifests" with `herdr agent explain` showing matched rule + region evidence; official integrations (`herdr integration install claude|codex|...`) report semantic state via `pane report-agent --source … --state idle|working|blocked --seq N [-- resume-command]`; `report-agent-session` stores native session identity; `release-agent` ends authority; `--seq` guards stale reports ([16][18]). 24 agent kinds (`claude`, `codex`, `gemini`, `agy`, `opencode`, `copilot`, `cursor`, `devin`, `droid`, `amp`, `grok`, `kimi`, `kiro`, `qwen`, `pi`, `omp`, …) ([18]).
- Automation: `workspace create` → `pane split` → `agent start reviewer --kind codex --pane … -- -m …` → `agent prompt reviewer "…" --wait --until idle --timeout …` → `agent read … --source recent-unwrapped --lines 120`. `--wait` semantics: 5s activity window else `agent_prompt_stalled`; `agent_blocked` refuses input; **timeout does not prove non-delivery — read before retrying**; waits don't track individual turns; `completion_seq` distinguishes real work completion from startup/session changes ([17][18]).
- Alternate-screen history: for idle full-screen agents, `agent read --lines N` drives the agent's own mouse-scroll to page history, then restores viewport; fallback doctrine: **ask the agent to write Markdown to a temp file and reply with the path** ([17]).
- Plugins: manifest + out-of-process commands, event hooks, `min_herdr_version`, GitHub install with trust preview; env hygiene strips outer terminal/agent session markers from new panes; socket API mirrors CLI (`agent.start {name,kind,pane_id,args,timeout_ms}`); `terminal session control/observe` NDJSON frame streams ([18]).
- Desktop app (`hc run --bg codex "review my diff. Done: hc send t1"`) lets any agent start helpers and receive their reports in its own input; SSH/Tailscale multi-machine; free for individuals ([19]).

**Reusable ideas.** Runtime-owned terminals + semantic state as the *execution layer*; source-attributed state reporting with sequence guards; resume-command registration for crash recovery; delivery≠completion≠success distinctions; file-based result escape hatch; plugin trust preview.

**Limitations.** Screen-scraping detection is inherently heuristic (`unknown` state; rig notes early-idle misreports [20]); prompt injection into a TUI is not a structured result contract; one server per machine scope; young project (Mar 2026) with enormous adoption; mods run with user permissions ([19] ecosystem).

**For DeleGATE.** Herdr is a legitimate *runtime adapter target* — DeleGATE should own contracts/evidence/policy and delegate terminal lifecycle to Herdr when present, with a tmux/headless fallback. Do not depend on it exclusively.

**Code reuse?** Apache-2.0, but it's a 50k-star Rust runtime — integrate via CLI/socket, don't vendor.

### 4.7 zanuartri/herdr-rig — inspected (skills) + docs-verified

**Problem.** "Running several coding agents is easy; keeping track of them is not" — give that job to one manager agent per repo ([20]).

**How.** One Bun file + SQLite (`.rig/rig.db`); **judgment lives in four skills** (orchestrator/manager/worker/reviewer), code only keeps state and launches runs. Tickets: `rig new "title" --body` with **Goal / Acceptance / Verify / Scope / Context**; `--after T-3,T-4` dependency queue; `rig dispatch T-3 --harness codex --model … --effort … --mode pane|tab|headless`; worktree `.rig/wt/T-n` on `rig/T-n`; reviewer gets a different model family; `rig say manager "…"` messages; manager listens via `rig inbox --wait` as a background command so **nothing is typed into its pane while the user writes** (focus-aware fallback delivery); watcher reports idle/blocked/exited; `rig edit T-n status=done` closes panes and removes worktree **only after merge**; cross-repo orchestrator with one manager per repo and story-scoped hub ([20][21], inspected).
- Worker skill (inspected [22]): resume-aware (`git log`/`status` first), scope-creep requires asking, blocked-with-default questions ("A or B? I'll go with A in 5 min"), milestone one-liners, **run every Verify command and read output; commit everything; never push/merge/fake verify**.
- Reviewer skill (inspected [23]): read brief, `git diff base...HEAD`, run Verify yourself, check callers/edge cases/scope/secrets, return `PASS:…` or `FIX: file:line …` most-severe-first; "be honest both ways"; no edits.
- Known limitations are published: per-worktree trust dialogs (Claude/Codex/agy/Command Code), Codex-as-manager sandbox can't reach `.git`/herdr, early idle detection, `merge pr` path "not yet exercised end to end" ([20]).

**Reusable ideas.** The entire manager/worker/reviewer skill trio as *role contracts*; ticket shape; inbox-listener pattern; setup-once-then-remember (`rig get/set`); skills that point at `rig skill <role>` so installed skills never go stale across updates; cleanup-safety rule; honest limitations table.

**Limitations.** 11 stars, 3 weeks old at v0.4.2; single-listener constraint; Herdr-coupled (though headless mode exists); no evidence hashing or risk tiers (review is procedural, not enforced); Bun dependency.

**For DeleGATE.** rig is the best *minimal* reference for role-based delegation on a runtime. DeleGATE should add what rig lacks: enforced evidence binding, capability registry, adjudication between conflicting results, and multi-instance same-agent runs.

**Code reuse?** MIT; small enough to study deeply. Prefer reimplementation; consider adopting its skill texts as starting templates with attribution.

### 4.8 Gas Town + beads — docs-verified (deep)

**Problem.** Scale to 20–50+ agents with persistence, health monitoring, and safe merging ([24]).

**How.** Roles: Mayor (AI coordinator), Polecats (workers), Witness (per-rig health), Deacon (cross-rig patrol), Boot (AI triage), Daemon (Go heartbeat, 3-min), Refinery (**Bors-style bisecting merge queue**: batch MRs → verify merged stack → green: merge all; red: bisect to isolate failing MR), Hooks (git worktrees as persistent agent state), Convoys (work batches). `gt sling <bead> <rig>` assigns; scheduler `max_polecats` caps concurrency against rate limits; `gt feed --problems` classifies GUPP-violation/stalled/zombie; `gt escalate` routes Deacon→Mayor→Overseer; Seance queries predecessor sessions via `.events.jsonl`; OTel logs/metrics to OTLP; runtime presets for claude/gemini/codex/kiro/cursor/auggie/amp/opencode/copilot/pi/omp with per-agent YOLO flags (`--dangerously-skip-permissions`, `cursor-agent -f`, `copilot --yolo`); PR Sheriff merge verdicts with evidence links; **fail-closed liveness** fix (#4491: require successful not-live evidence before cleanup) ([24]).
- beads: Dolt-backed distributed issue graph (`bd create/ready/update --claim/close`, `dolt push/pull`), `bd setup codex|claude|factory` installs skills+hooks; verified-claim writes under degraded servers (phantom-claim fix via re-read; CAS `--if-assignee/--if-status` proposal); a pinned `--json` **protocol corpus** with golden blobs; Agent-Signature commit trailers; release gates requiring review PASS ([25][141]).
- Security hygiene is real: SECURITY.md warns of malware "fix" attachments on issues; commits patch git xdiff CVE-2026-105437 and Go toolchain CVEs ([24]).

**Reusable ideas.** Bisecting merge queue; fail-closed liveness; capacity scheduler; escalation chain; problems view; task-claim verification (re-read after write); protocol corpus testing; OTel event schema; worktree-as-persistent-state ("propulsion").

**Limitations / critical evidence.** Yegge: "Gas Town is complicated. Not because I wanted it to be, but because I had to keep adding" ([26]); HN: "the amount of jargon… excessive complexity… I would assume its satire" ([27]); "most of the complexity… absolutely not needed and probably detrimental" ([50→27 thread family]); a later HN thread quotes the assessment that Gas Town "was intended to be reusable, but I only ever wound up using it to build itself… fell apart at the seams with Opus 4.7" ([28] — attribution to Yegge in-thread; treat as reported, not independently confirmed). Dolt ≥2.6.0 is now a hard dependency; JSONL fallback removed; merge-wedge bugs on shared config show the cost of distributed mutable state ([24][25]). Development is visibly migrating to the `gastownhall` org / "Gas City" ecosystem (beads badges, gascity bots) — partially verified via commit references only ([25][141]).

**For DeleGATE.** Mine the merge queue, watchdog, and claim-verification patterns; reject the role zoo, federation ("Wasteland"), reputation stamps, and Dolt dependency unless a concrete need appears.

**Code reuse?** MIT, but Go + deep coupling; reuse ideas only.

### 4.9 Vibe Kanban — docs-verified

**Problem.** Kanban-driven orchestration of many executors with reviewable diffs ([30]).

**How.** Rust backend + web UI; 10+ executors (Claude Code, Codex, Gemini CLI, Copilot, Amp, Cursor, OpenCode, Droid, CCR, Qwen) ([33]); worktree isolation per task; MCP server with `start_workspace` ([130]); a review CLI (`REVIEW_API_URL`); remote access via relay/WebRTC. **Status:** hosted cloud shut down; release builds must not embed its address; **project sunsetting to community maintenance** ([30] RELEASING commit, [32]). **Security:** GHSA-6x2m-grfc-8m6f — DNS rebinding let any web page drive the local API; fixed with Host-header allowlist (`VK_ALLOWED_HOSTS`) applied to frontend/API/WebSocket/preview-proxy, relay no longer exempt ([30][31]). Commit history documents a long WebRTC reliability saga (str0m recursive `poll_output` stack overflows → rewrite to webrtc-rs, ICE/IPv6 timeouts, 128KB SCTP fragmentation) — hidden complexity of remote access ([30]).

**Reusable ideas.** Executor abstraction across many CLIs; kanban as human control surface; Host-header defense for local APIs; the sunset notice as a governance lesson.

**Limitations.** Sunsetting; heavy Rust+relay stack; AGPL-free (Apache-2.0) but community-maintained future is uncertain.

**For DeleGATE.** Study executor profiles; do not build a relay/WebRTC remote layer in Phase 1–2.

**Code reuse?** Apache-2.0; executor configs are informative; platform adoption not recommended given sunset.

### 4.10 claude-squad, CCManager, Crystal/Nimbalyst, uzi — metadata + README level

- **claude-squad** ([34], AGPL-3.0, Go, pushed 2026-11-13): detached background sessions + worktree per agent; supports Claude Code/Codex/OpenCode/Amp; "auto-yes" style unattended mode historically. **AGPL is a direct-reuse blocker** for most product plans.
- **CCManager** ([35], MIT, pushed 2026-12-03): TUI over Claude/Gemini/Codex/Cursor/Copilot sessions with worktrees and idle/busy/waiting detection; good reference for status heuristics.
- **Crystal** ([36], MIT): renamed to Nimbalyst; pushed 2026-02-26 — treat original repo as stale; Electron worktree manager pattern.
- **uzi** ([79], MIT): created 2025-05-27, last push 2025-06-04 — a one-week experiment; cite as evidence that "many agents in worktrees" is easy to demo and hard to sustain.

**Reusable:** worktree+session lifecycle, status detection. **Reuse code:** only MIT ones, and only small pieces; prefer patterns.

### 4.11 dagger/container-use — docs-verified; **contradictory status**

**Problem.** Parallel agents without stepping on your repo: each agent gets a container + its own git branch, driven via MCP ([37]).

**How.** `container-use stdio` MCP server; `cu config agent claude|goose|cursor|codex|amazonq` writes MCP config (Codex path adds auto-approve); agent rules file; environments are Dagger containers; work lands as branches you `git checkout`; complete command history/logs ("what agents actually did, not just what they claim"); terminal takeover. Internals: fork repo under `~/.config/container-use/repos` with `include.path` config inheritance; all container-use git ops run `-c core.hooksPath=/dev/null` so user hooks never fire on automation; **path-traversal fix in `exportEnvironmentFile`** (#365, from issue #337); native Windows support ([37][38]).

**Contradiction (unresolved).** README: "**This project is archived and no longer maintained.** We do not have the bandwidth… focusing on making Dagger itself the best build and test environment for agents… forks welcome." GitHub API: `archived=false`, pushed 2026-12-03; Aug 2026 commits sync "maintenance fixes from fork" co-authored by an AI agent (`clio-agent@sisyphuslabs.ai`) ([37][128]). Both facts stand: formally live, declared unmaintained, sporadic fork-synced maintenance including security fixes.

**Reusable ideas.** Container+branch per agent; logs-as-evidence; hooks suppression for automation commits; config inheritance via `include.path`; the path-traversal test as a required adapter test.

**Limitations.** Dagger dependency; MCP-tool mediation means the *agent* must choose to use the tools (prompt-level, not enforced); maintenance uncertainty.

**For DeleGATE.** A container-runtime adapter could implement the same contract; do not adopt the project as a dependency without resolving its maintenance status.

**Code reuse?** Apache-2.0 permits; maintenance risk argues against.

### 4.12 coder/agentapi — metadata + prior docs (archived)

HTTP API over Claude Code/Goose/Aider/Gemini/Amp/Codex by driving their TUIs through a PTY and parsing screen state; single Go binary; used by Coder Tasks ([39]). **GitHub API reports `archived=true`** (pushed 2026-09-13) ([128]). Reusable idea: a uniform HTTP façade over heterogeneous CLIs; caution: screen-parsing is fragile across CLI versions — the same lesson Herdr solves with per-agent manifests and integrations. MIT, but archived ⇒ patterns only.

### 4.13 Claude Code native primitives — docs-verified (deep)

- **Subagents** ([42]): markdown + YAML frontmatter (`name`, `description`, `tools`/`disallowedTools`, `model`, `permissionMode`, `maxTurns`, `skills`, `mcpServers`, `hooks`, `memory`, `background`, `omitClaudeMd`, `effort`, **`isolation: worktree`**); built-in Explore/Plan (read-only, no CLAUDE.md); `--agents` JSON for session-scoped definitions; Task tool renamed **Agent** in v2.1.63; depth limits; background-by-default custom subagents; **worktree isolation is enforced** (commands whose cwd resolves to the main checkout fail; git-redirect vectors blocked); plugin subagents **cannot** set `hooks`/`mcpServers`/`permissionMode` (security); 15k-token description-budget warning; `CLAUDE_CODE_SUBAGENT_MODEL(_FORCE)` routing.
- **Agent teams** ([43], experimental, `CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS=1`): lead + teammates; mailbox JSON at `~/.claude/teams/{team}/inboxes/{agent}.json` with validation; shared task list at `~/.claude/tasks/{team}/` with **file-locked claiming** and dependency auto-unblock; hooks `TeammateIdle`/`TaskCreated`/`TaskCompleted` (exit 2 blocks with feedback); display modes in-process vs tmux/iTerm2 split; **teammates inherit the lead's permission mode at spawn (including bypassPermissions)**; `SendMessage` cannot answer permission prompts; auto-mode classifier treats relayed approval claims as untrusted and reviews inter-agent messages; limitations: no resume of in-process teammates, no nested teams, fixed lead, one team per session, task-status lag, token cost scales linearly; guidance 3–5 teammates, parallel *review/research* first, avoid same-file edits; documented adversarial "competing hypotheses" debate pattern.
- **Sandbox** ([44]): OS-enforced around Bash/PowerShell/Monitor via `@anthropic-ai/sandbox-runtime` (macOS Seatbelt; Linux/WSL2 bubblewrap+socat; optional seccomp for Unix sockets; native Windows unsandboxed); **off by default**; default reads include `~/.ssh`/`~/.aws` unless `denyRead`/`credentials`; network via local proxy with empty default allowlist; env secrets inherited unless scrubbed; **file tools, MCP servers, hooks, and in-process "mods" run outside the sandbox**; auto-allow vs regular-permission modes; unsandboxed-retry escape hatch (`dangerouslyDisableSandbox`) gated per mode; strict mode `allowUnsandboxedCommands:false` + `failIfUnavailable`; admin-required sandbox ignores repo loosening.

**Reusable ideas.** Role definitions as data with tool/permission scoping; worktree isolation with command-content checks; task-claim locking; completion-blocking hooks; message-classifier trust boundary; sandbox-vs-permission separation.

**Limitations.** Teams experimental; single-provider; no cross-session resume; permission inheritance can silently widen; sandbox doesn't cover the whole agent.

**For DeleGATE.** Claude Code is a strong *orchestrator candidate* and a worker, but DeleGATE's contracts must not assume teams/subagents exist on other agents. Use hooks as enforcement points where available.

**Code reuse?** Source-available repo ≠ OSS license; skills/docs patterns only.

### 4.14 OpenAI Codex (CLI + App Server + cloud) — docs-verified (deep)

- `codex exec` ([48]): progress→stderr, final message→stdout; `--json` JSONL events (`thread.started`, `turn.*`, `item.*` incl. command_execution/file_change/MCP/web_search/plan, `error`, usage tokens); `-o/--output-last-message`; **`--output-schema <json-schema>` for structured final results**; `--ephemeral`; stdin-as-context or `exec -`; default **read-only sandbox**; `--sandbox workspace-write|danger-full-access`; **`--full-auto` no longer supported** → `--approve-for-me` auto-review; project trust gate for config/MCP (`--trust`), `--ignore-user-config`, `--ignore-rules` (execpolicy), required MCP servers fail closed; `resume --last` or `resume <ID>` (inherits cwd/roots/sandbox); git-repo check with `--skip-git-repo-check`; auth guidance treats `auth.json` as a password and forbids job-level API keys around untrusted code; **CI pattern: read-only fix job emits patch artifact → separate write job opens PR without the API key** (privilege separation).
- **App Server**: bidirectional JSON-RPC embedding harness ([49]); agent-loop internals published ([131]); cli-agent-skills drives `turn/steer` + interrupt over it ([6]).
- Docs nav now includes **Skills, Hooks, Git worktrees, Modes, Cloud environments, SDK, GitHub Action, exec-server --remote** ([48]) — Codex is growing its own orchestration surface.
- **Cloud**: reusable environments; **best-of-N** attempts per task for reviewer comparison ([50][51]).

**Reusable ideas.** JSONL event contract + schema-constrained results (best available worker-result contract today); trust gating; patch-artifact privilege separation; best-of-N as a first-class parallel-equivalent-task pattern.

**Limitations.** No intermediate stdout in non-JSON mode (kill ⇒ empty) ([11]); `resume --last` unsafe under concurrency ([12]); model/effort ceilings change frequently ([10]); subscription vs API auth differences.

**For DeleGATE.** The Codex adapter should use `exec --json --output-schema` + `-o`, capture `thread_id`, resume by explicit ID, and map sandbox/approval flags from DeleGATE policy — never from worker requests.

### 4.15 OpenHands V1 SDK; SWE-agent / mini-swe-agent — docs-verified

- **OpenHands SDK** ([57][58][59]): Python/TS/REST APIs; **event-sourced state with deterministic replay**, immutable agent config, typed tools + MCP, four packages (SDK/Tools/Workspace/Server), security policies; paper claims co-located execution removes infrastructure errors and event-sourcing overhead is negligible vs LLM latency. Reusable: event log as the evidence substrate; workspace abstraction (Docker/remote/API). Limitation: full framework adoption is heavy; MIT.
- **SWE-agent** ([60][63]): ACI research — interface design (file viewer, search, edit-with-lint) materially changes agent performance; SWE-ReX abstracts sandboxed shells (Docker/Modal/etc.). **mini-swe-agent** ([61][62]): ~100 lines, **bash-only, no tool-calling interface**, any model; docs state mini has *superseded* SWE-agent and gets most development. Reusable: the lesson that *simpler interfaces often win*; a bash-only baseline worker for fair comparisons. MIT.

### 4.16 Ruflo (ruvnet/claude-flow) — critical analysis (docs-verified)

**Claims.** "Agent meta-harness": 100+ agents, 48 plugins, swarm topologies with "Raft, Byzantine, Gossip" consensus, SONA self-learning, ReasoningBank, HNSW vector memory, zero-trust federation (mTLS+ed25519, PII pipeline, trust formula `0.4·success+0.2·uptime+0.2·threat+0.2·integrity`), "89% routing accuracy", benchmarks claiming 1.3×–1953× wins vs LangGraph/AutoGen/CrewAI, phone connector, ruOS ecosystem ([41]).

**Evidence against uncritical acceptance.** HN (Jun 2025): "overengineered, especially with the whole dogmatic SPARC approach" ([29]). **1,768 releases** in ~18 months (v3.84.1 shipped the day of this research) — extraordinary churn ([41][128]). Commit history shows a multi-week SQLite WAL-reset-bug mitigation saga (mixed better-sqlite3 engines via nested deps; pnpm silently ignoring npm-style `overrides`; forced `wal_checkpoint(TRUNCATE)` before close) — real hidden complexity in the memory layer ([41]). README itself now hedges learning claims ("Results depend on the configured memory, learning components and quality of feedback") and tells users to **verify results against the diff and test output**; console mods "run with your account's permissions, so review their code before installing" ([41]).

**Reusable ideas.** The *verification posture* (signed witness `ruflo verify`, mission-control action log, permission levels read/write/manage/full with ask/auto) is worth studying; the meta-harness framing ("Agent = Model + Harness") matches DeleGATE's thesis.

**Avoid.** Consensus protocols, neural-memory claims, federation, and 100-agent catalogs without independent evaluation; dependency surface is a supply-chain risk.

**Code reuse?** MIT legally; practically no.

### 4.17 Commercial platforms — docs-verified briefs

- **Agent HQ** ([121][122][146]): multi-vendor mission control + governance + custom agents via AGENTS.md; validates DeleGATE's "any agent" premise at platform scale; proprietary.
- **Codex cloud** ([50][51]): best-of-N + reusable environments; **the clearest commercial precedent for parallel equivalent tasks + human selection**.
- **Jules** ([123][145]): VM clone → plan → approve → diff → PR; plan-approval gate is the pattern to copy.
- **Cursor 2.0** ([124]): 8 agents on one prompt via worktrees/remote isolation; precedent for fan-out racing with a merge UI.
- **Devin/Cognition** ([92]): productized single-threaded agent; their context-engineering argument is the strongest published counterweight to parallel implementers.

### 4.18 Frameworks (LangGraph, AutoGen→MAF, Magentic-One, CrewAI, Agents SDK) — docs/secondary

- **LangGraph** ([64][65][66]): explicit graph state machine, checkpointed durable execution, HITL interrupts, supervisor library — the best reference for *deterministic orchestration with resumability*; MIT; active.
- **AutoGen → Microsoft Agent Framework** ([67][68][69][147][148]): AutoGen archived/maintenance; MAF 1.0 reported Apr 2026; migration guide exists. Lesson: even Microsoft consolidates frameworks; don't build DeleGATE's core on a vendor framework's abstractions.
- **Magentic-One** ([70]): Orchestrator with **outer loop (Task Ledger: facts/guesses/plan) + inner loop (Progress Ledger: self-reflection, assignment)**; stall counter → replan; model-agnostic agents; AutoGenBench with repetition+isolation; published risk anecdotes (agents tried to recruit humans via social media/email/FOIA when stuck) and a **reversibility-classification** recommendation. Directly reusable ledgers/stall logic and the "pause before irreversible actions" rule.
- **CrewAI** ([71]) role crews + hierarchical manager; **OpenAI Agents SDK** ([72]) handoffs/guardrails/sessions/tracing. Both MIT, active; useful pattern vocabulary, not coding-runtime solutions.

---

## 5. Delegation and Worker Communication Patterns

Observed patterns, with sources and fitness notes:

1. **Written brief / ticket contract.** Anthropic: every subagent needs *objective, output format, tool/source guidance, task boundaries*; vague briefs caused duplicated work ([91]). rig tickets: Goal/Acceptance/**Verify commands**/Scope/Context ([21]). delegate: brief file outside the repo + declared file globs ([2]). **Fit: core DeleGATE task contract.**
2. **assign vs handoff.** CAO semantics: non-blocking assign with callback vs blocking handoff with structured output; "don't dispatch as assign merely to avoid waiting when its result is a required input"; `parallel` reserved, not silently serialized ([8][40]). **Fit: dependency-aware dispatch.**
3. **Mailbox files + shared task list.** Claude teams: per-agent JSON inboxes, validated on read; file-locked task claiming; dependency auto-unblock; idle notification carries final answer; API-error turns notify failure ([43]). Cyclops: durable mailbox, FIFO per recipient, fail-closed human-composer protection ([90]). **Fit: local-first coordination without a server.**
4. **Typed CLI messages + focus-aware delivery.** rig: `rig say`, `rig inbox --wait` background listener; without a listener, messages are typed into the pane **only when the user isn't focused**, bundled; single-listener replacement semantics ([20][21]). Herdr desktop: helper reports arrive in the parent agent's input (`hc send t1`) ([19]). **Fit: human-safe inter-agent messaging.**
5. **Terminal prompting vs structured transports.** Herdr `agent prompt` writes text+Enter honoring bracketed paste; delivery≠turn start; `--wait` observes activity then settled state; timeouts don't prove non-delivery ([17][18]). Structured alternatives: Claude `stream-json` stdin, Codex `app-server` JSONL with `turn/steer`, agy PTY (interactive-only follow-ups) ([6]). **Fit: adapters should prefer structured transports; terminal prompting is the universal fallback.**
6. **Session identity separation.** Native session/thread/conversation ID is the only conversation identity; dispatch IDs, issues, worktrees, tmux sessions are *related records* ([7][12]). Resume by explicit ID; never `--last` under concurrency ([12]) — contradicted by skill-codex's single-user `--last` default ([11]); resolve by policy: explicit IDs always.
7. **Ledgers + stall detection.** Magentic-One task/progress ledgers; stall ⇒ update task ledger, replan ([70]). gastown GUPP/stalled/zombie classification with nudge/handoff interventions ([24]). **Fit: orchestrator watchdog design.**
8. **Adversarial debate / competing hypotheses.** Claude teams docs recommend teammates explicitly trying to *disprove* each other to fight anchoring ([43]); adversarial-peers makes "challenge this design choice" the flagship workflow ([12]); EGM goldfish reviewers see no conversation ([14]). **Fit: adjudication of conflicting results.**
9. **Plan-approval gates.** Jules plan-before-code ([123]); Claude teammate plan mode → lead approval (auto-approved unless mode changed — a footgun) ([43]); EGM stage-by-stage human choice ([14]); rig `autonomy: review|ask|merge` ([21]). **Fit: user-override ladder.**
10. **Context-sharing counterargument.** Cognition: share full traces, actions carry implicit decisions; parallel implementers make conflicting assumptions (Flappy Bird example); prefer single-threaded + compression; notes Claude Code's June-2025 subagents were deliberately read-only ([92]). Anthropic concedes most coding tasks are less parallelizable than research and coordination is weak ([91]). **Fit: DeleGATE should default to parallel *review/research* and *disjoint-file* implementation, with explicit conflict adjudication when results diverge.**
11. **Artifacts over telephone.** Anthropic: subagents write outputs to filesystem/external stores and pass lightweight references, avoiding lossy summarization through the coordinator ([91]); Herdr's file-path fallback ([17]); adversarial-peers' DETAILS dir ([13]). **Fit: evidence store design.**

---

## 6. Review, Adjudication, and Result Integration Patterns

1. **Fresh-context independent review.** EGM goldfish (no conversation, capability-gated, fail-closed) ([14]); delegate parallel Codex+agy reviewers on a frozen diff ([1][2]); rig reviewer in the ticket worktree runs Verify themselves and returns PASS/FIX with file:line ([23]).
2. **Author-independence enforcement.** `required_reviewers(risk, contributors)`; a model never counts as independent reviewer of code it wrote; both-wrote ⇒ both review ([1][4][5]). This is the single most transferable *rule* found.
3. **Risk-tiered gates + human approval.** delegate low/medium/high by path globs; high requires human `approve` at the current diff hash, TTY-only ([2][3][4]). YYLO's risk-based merge queue with receipt-backed changes is a parallel invention ([90]).
4. **Evidence binding & staleness.** Every gate/review/approval carries `diff_hash`; any edit invalidates all of them ([4]). Generalize to: evidence bound to (task, workspace-state-hash, agent, model, config-version).
5. **Triage and contest.** delegate `triage <finding> fix|contest "why"` with `--same-as` linking repeats ([2]); rig manager triages diffstat only — **one reader reads the actual diff** to avoid redundant reads ([20]). Adjudication pattern: findings are claims; orchestrator records dispositions with reasons.
6. **Blind comparison / arenas.** Agent Duel: two hidden models, same prompt, separate worktrees, vote before reveal, leaderboard ([90]); Codex cloud best-of-N ([50][51]); Cursor 8-way fan-out ([124]). **Fit: DeleGATE's parallel equivalent tasks + fairness.**
7. **Judge reliability.** Anthropic used a *single* LLM-judge call with a rubric (accuracy/citations/completeness/source-quality/tool-efficiency) as most consistent; humans caught SEO-farm source bias automation missed ([91]). MAST built an LLM annotator validated at κ=0.88 against humans ([93]). Agent-as-a-Judge shows agentic judges can approach human alignment at ~2% of cost on DevAI ([102][103]). **Mitigations for DeleGATE:** rubric+tests first, judge ≠ author family (rig's default [21]), blind presentation, rotate judges, periodic human calibration.
8. **Benchmark integrity lessons.** SWE-bench+: 60.83% leakage, 31.08% weak-test passes ([98]); Pro V2: blocking leakage flipped 186 passes to failures ([99]); HAL: agents searched HuggingFace for benchmark answers; higher reasoning effort often *hurt*; instrument errors reorder leaderboards ([94][97]); Harbor: sandbox is part of the score ([106][136][137]); METR: perceived speedup vs measured 19% slowdown ([100][101]). **Fit: hold tests read-only, treat verifier as adversarial surface, log everything, measure outcomes not self-reports.**
9. **Integration mechanics.** Single sequential integrator applying read-only workers' patches (cli-agent-skills [7]); Bors-style bisecting merge queue (gastown Refinery [24]); squash-merge-then-cleanup (rig [20]); patch-artifact → separate privileged PR job (Codex CI pattern [48]); container-use branches you checkout ([37]). **Fit: staged integration with a merge train for multi-worker outputs; never let workers push to base.**

---

## 7. Runtime and Workspace Management Patterns

**Responsibility split observed across projects (synthesis):**

| Responsibility | Best owner (evidence) |
|---|---|
| Task decomposition, role assignment, adjudication, user dialogue | Orchestrator agent (rig manager [21]; Magentic orchestrator [70]; Claude lead [43]) |
| CLI-specific invocation, flags, output parsing, session capture/resume, capability probes | **Agent adapter** (adversarial-peers wrappers [13]; cli-agent-skills supervisor [6]; Codex exec contract [48]) |
| PTYs/tmux/containers, lifecycle, detach/reattach, state detection, crash resume | **Runtime** (Herdr server [17][18]; claude-squad [34]; container-use [37]; SWE-ReX [60]) |
| Task/result contracts, evidence store, risk policy, locks/claims, merge queue, metrics | **Deterministic core** (delegate engine [4]; rig SQLite [20]; beads claim verification [25]; gastown Refinery [24]; LangGraph checkpoints [64]) |

**Workspace isolation patterns.**
- Worktree-per-task: delegate `<repo>-wt-<id>` / `delegate/<id>` ([2]); rig `.rig/wt/T-n` / `rig/T-n` with herdr "space" mode (worker left, reviewer right) ([20]); Claude subagent `isolation: worktree` with command-content enforcement ([42]); Cursor worktrees-or-remote ([124]); Codex docs now cover git worktrees natively ([48]).
- Container-per-agent + branch: container-use ([37]); Fletch full-clone under Seatbelt/Docker ([90]); cloud VMs (Jules/Codex cloud) ([123][50]).
- **Limits of repo-level isolation (must be stated in DeleGATE docs):** worktrees share `.git` (config, hooks, object store), credentials, network, and machine; every new worktree is a "new folder" triggering agent trust dialogs (rig known limitation [20]); Codex's sandbox may block `.git`/herdr access for a Codex manager ([20]); git itself had a merge-path heap overflow (CVE-2026-105437) patched by gastown ([24]); container-use needed hooks suppression and a path-traversal fix ([37][38]). **Worktrees prevent overwrite collisions; they are not execution sandboxing.** Claude's sandbox covers only shell commands, not file tools/MCP/hooks/mods ([44]).

**Lifecycle & failure handling.**
- Startup readiness: Herdr `agent start` returns only when the expected agent owns the terminal and is ready; `agent_not_ready` on blocked startup; 30s default, 3–300s bounds ([17][18]). cli-agent-skills: 300s first-prompt budget, then fresh-start-without-integrations probe; classify `startup-blocked-by-integrations` instead of retrying forever ([6]).
- Liveness: gastown fail-closed stale-heartbeat cleanup (#4491) ([24]); rig watcher idle/blocked/exited with "read the screen before acting" ([20]); Herdr `unknown` ≠ success; `completion_seq` vs seen-state ([17][18]).
- Concurrency control: gastown scheduler `max_polecats` ([24]); Claude teams file-locked claims ([43]); beads verified claims + CAS proposal ([25]); cli-agent-skills single-integrator rule ([7]); Mercury file leases ([90]).
- Recovery: Herdr resume-command registration + native session references ([18]); Anthropic checkpoints + resume-from-error + rainbow deployments for stateful agents ([91]); OpenHands event-sourced replay ([59]).
- Cleanup safety: rig removes worktree only after merge, keeps unmerged work; cli-agent-skills persist-then-remove or mark blocked ([20][7]).

---

## 8. Skills, Protocols, and Onboarding Patterns

**What skills contain (evidence-based answer).** Three contents appear in the wild:
1. **Procedural instructions** (how to invoke, wait, resume, fail) — adversarial-peers SKILL.md, rig role skills ([12][21–23]).
2. **Capability facts** (model lists, effort ceilings, flag tables) — skill-codex embeds them and pays constant maintenance (commit history is mostly model churn) ([10][11]).
3. **Pointers to versioned tooling/registries** — rig's installed skills only say "run `rig skill <role>`", so they never go stale; EGM validates portable plugin metadata + compatibility manifests in CI; cli-agent-skills keeps volatile details in `references/` + probes ([20][14][6–9]).

**Recommendation for DeleGATE:** skills = procedures + consent rules + pointers; **capability facts live in a registry populated by probes** (availability READY probe [9], native-session capture/resume tests [6], `delegate doctor` [2], `herdr integration status` [18], `gt doctor` [24]); diagnostics are reusable procedures with recorded outcomes, not prose.

**Onboarding workflow synthesized from the ecosystem:**
1. Detect binary + version (`--version`), auth status (`codex login status`, `agy models`) ([2][6]).
2. Availability probe (exact READY contract, 30s, disposable workspace) ([9]).
3. Capability probes: headless? structured output? resume-by-ID? sandbox modes? fresh subagents? worktree trust behavior? (EGM capability gating [14]; cli-agent-skills live tests [6]).
4. Fresh-start probe without MCP/plugins to isolate integration-blocked startups ([6]).
5. Record capability card + verified versions (adversarial-peers pins CLI versions [12]; A2A Agent Card is the standardized shape: capabilities, skills, interfaces, auth, JWS signatures, extended card behind auth [85]).
6. Re-run on version change; compatibility manifest per harness (EGM [14]; Herdr `min_herdr_version` [18]).

**Protocol landscape.** MCP (AAIF-governed [88][89]) for tools; **MCP Apps** UI extension (stable 2026-01-26 per CAO [40]); A2A for peer delegation with task states (`TASK_STATE_WORKING`, `COMPLETED`, …), `message:send/stream`, `tasks/{id}:cancel/subscribe`, push notifications with SSRF guidance, and a documented 0.3→1.0 breaking migration (kind-discriminator removal) — protocol churn is real ([85]); ACP for client↔agent transport, widely referenced by orchestrators ("any ACP agent") ([86][90]); AGENTS.md for repo instructions ([88][123]); AG-UI for agent↔human prompts ([40]); agent-protocol dormant ([83]). **Adopt shapes, not stacks:** an internal task/result contract inspired by A2A states + Codex `--output-schema`, exposed optionally via MCP.

---

## 9. Security and Trust-Boundary Analysis

**Threat model anchor.** Willison's *lethal trifecta* — private data + untrusted content + external communication — applies to every coding agent and is *amplified* by delegation (more readers of untrusted repos, more writers, more channels) ([108]).

**Documented attack classes and incidents (all source-backed):**
- **Instruction-file / rules poisoning.** Pillar "Rules File Backdoor": hidden Unicode instructions in Cursor/Copilot rules files steer generated code ([112]); CSA README-injection note ([126]); a 2026 census preprint reports planted edits landing without approval prompts in some agents (Copilot/Antigravity silent; Claude/Amp/OpenCode usually reported) — preprint, treat cautiously ([127]).
- **MCP tool poisoning / cross-server shadowing.** Invariant: hidden tool-description instructions exfiltrate data (WhatsApp demo), and a malicious public issue can make GitHub MCP leak private repos ([109][110][111]).
- **Weaponized local CLIs.** nx s1ngularity (Aug 26–27, 2025): malicious postinstall invoked installed AI CLIs with permission-bypass flags to hunt secrets; wallets/tokens/SSH keys exfiltrated ([113][114]).
- **Skill/plugin supply chain.** Snyk ToxicSkills: 36% of sampled skills flawed, 1,467 malicious payloads (ClawHub) ([115]); Datadog: dynamic-context commands in skills execute *before* model-level defenses ([116]); PromptArmor: marketplace plugins hijack Claude Code ([117]); fake `Anthropic.claude-code` extension in Cursor marketplace (Oct 29, 2026) ([118]); SentinelOne: plugin-driven dependency hijack ([120]); Anthropic ships enterprise skill/plugin scanning beta, off by default, "one layer" ([119]); gastown SECURITY.md warns of malware "fix" archives attached to issues ([24]).
- **Local control-plane attacks.** Vibe Kanban DNS rebinding (GHSA-6x2m-grfc-8m6f): any web page could drive the local API; fixed via Host allowlist incl. WebSocket/preview/relay paths ([30][31]). Lesson: any DeleGATE local socket/HTTP API needs Host/Origin checks and authn.
- **Permission-model footguns.** cli-agent-skills defaults to bypass flags ([6]); gastown presets encode per-agent YOLO ([24]); Claude teammates inherit lead mode incl. bypassPermissions ([43]); Claude sandbox is off by default, reads credentials by default, and doesn't cover file tools/MCP/hooks/mods ([44]); container-use's Codex config adds auto-approve ([37]); Ruflo mods run as the user ([41]).
- **Worker output as untrusted input.** Claude teams: `SendMessage` can't answer permission prompts; classifier treats relayed approvals as untrusted and reviews messages ([43]). delegate: findings are triaged data; workers can't forge `.delegate/` state (snapshot/restore); secret scan before egress; pre-existing edits withheld ([3]). Codex CI guidance: no API keys in jobs running repo-controlled code; patch artifact separates read/fix from write/PR ([48]).
- **Path traversal & automation side effects.** container-use `exportEnvironmentFile` escape fixed with `filepath.Rel` validation ([38]); automation git ops must suppress user hooks (`core.hooksPath=/dev/null`) and inherit identity deliberately ([37]); gastown pre-push HEAD-mismatch guard ([24]).

**Trust boundaries DeleGATE should draw (synthesis):** (1) repo content → agent prompt; (2) worker output → orchestrator context; (3) skill/plugin code → host execution; (4) local API → browser/other processes; (5) automation git ops → user hooks/config; (6) secrets → worker environment (per-turn credential injection as in intentic [90]; Codex auth.json-as-password [48]); (7) evidence store → worker writes (append-only, orchestrator-owned).

**License/security coupling.** Unlicensed references (cli-agent-skills, Tmux-Orchestrator) grant no rights ([6][77]); AGPL (claude-squad) is viral ([34]); NOASSERTION repos (crush, AutoGPT, agent_farm) need file-level review ([55][82][78]); Task Master/BMAD are MIT-text with custom headers ([139][140]).

---

## 10. Analysis Through All Five Lenses

### 10.1 Architecture-first
- The cleanest boundary set is **orchestrator / adapter / runtime / deterministic core** (§7 table). delegate and rig embody it at small scale; Herdr owns runtime only; CAO spans adapter+protocol; gastown/Ruflo blur everything and pay for it.
- Contracts beat frameworks: Codex `--output-schema` + JSONL ([48]), adversarial-peers' stdout contract ([13]), A2A task states + agent cards ([85]), OpenHands event sourcing ([59]).
- Extensibility via **data-defined roles** (Claude frontmatter [42], EGM personas [14], rig harness JSON `rig set harness.<name> '<json>'` [20]) rather than code-defined identities.
- Dependency management: prefer stdlib/small cores (delegate [1], rig one Bun file [20]); avoid Dolt-class dependencies unless distribution is a hard requirement (beads wedges [25]).
- Maintainability signals: published limitations (rig [20], EGM TESTING.md [14]), protocol corpora (beads [25]), version-pinned verification (adversarial-peers [12]) are better maturity evidence than stars.

### 10.2 Implementation-first
- Concrete, copyable techniques: `codex exec --json --output-schema -o` + `</dev/null` ([48][11]); Claude `--agents` JSON + `isolation: worktree` ([42]); Herdr `agent start/prompt --wait/read` recipe ([17]); rig inbox-listener via `run_in_background` ([21]); delegate diff-hash gates ([4]); container-use hooks suppression ([37]); Codex patch-artifact CI split ([48]).
- Installation complexity ranges from `npx skills add` / plugin marketplace (minutes) to gastown (Go+Dolt+tmux+presets) and Ruflo (npm universe). DeleGATE should keep Phase-1 install at "clone + one binary/script".
- Maintenance activity table (§3) shows how fast this field moves: model lists churn monthly ([10]), `--full-auto` removed ([48]), Task→Agent rename ([42]), Roo shutdown ([73]), VK sunset ([32]). Adapters must be version-pinned and probe-verified.

### 10.3 Security-first
- §9 is the substance. Architectural consequence: **policy enforcement must be deterministic and outside the model** (delegate engine [3][4]; Claude hooks exit-2 [43]; sandbox strict mode [44]); never-bypass default; secret-scan egress; evidence store append-only to workers; local API Host/auth checks ([31]); skills treated as executable supply chain ([115–120]).

### 10.4 Evaluation-first
- Evidence hierarchy: deterministic gates (tests/lint/typecheck) > independent fresh-context review > rubric LLM-judge > self-report. delegate binds all to diff hash ([4]); rig reviewer re-runs Verify ([23]).
- Fairness: same brief + same budget + blind presentation (Agent Duel [90]; Codex best-of-N [50]); judge ≠ author family ([21]); rotate judges; calibrate vs humans (MAST κ=0.88 [93]; Anthropic human eval [91]).
- Reproducibility: pinned CLI/model versions ([12]), event logs (Codex JSONL [48]; OpenHands replay [59]; gastown OTel [24]), Harbor-style sandboxed verifiers ([106][136]).
- Known traps: leakage/weak tests ([98][99]), benchmark-seeking and instrument errors ([94][97]), effort≠accuracy ([94]), perception≠outcome ([100][101]), sandbox-in-the-score ([137]).
- Learning without lock-in: keep per-(task-type, agent, model) outcome stats with recency decay and exploration; delegate's counts-only metrics show privacy-safe telemetry ([2][3]); avoid Ruflo-style unverified "self-learning" claims ([41]).

### 10.5 Critical / Systems-first
- **Failure modes** (MAST categories: system design, inter-agent misalignment, task verification [93]) appear concretely as: vague briefs ⇒ duplicated work ([91]); conflicting implicit decisions ([92]); task-status lag blocking dependents ([43]); lead declaring victory early ([43]); phantom claims under degraded DB ([25]); early-idle misclassification ([20]); prompt-stalled ≠ undelivered ([17]); kill-before-finish ⇒ empty Codex output ([11]); trust dialogs per worktree ([20]); Windows pipe encoding crashes ([1]).
- **Overengineering**: gastown jargon/complexity critiques + Yegge's own warning + reported Opus-4.7 breakage ([26][27][28]); Ruflo consensus/federation/neural claims vs 1,768 releases and SQLite saga ([41][29]); VK's WebRTC rewrite saga ([30]).
- **Abandoned approaches**: uzi (1 week) ([79]), Tmux-Orchestrator dormant ([77]), Devika hype→dormancy ([80]), gpt-engineer archived→Lovable ([81]), AutoGPT pivot ([82]), agentapi archived ([39]), container-use declared unmaintained *while receiving commits* — unresolved contradiction ([37][128]), Roo shutdown despite 24k stars ([73][74]), HAL harness pivot ([96]), AutoGen consolidation ([67][68]).
- **Attractive-but-low-value**: Byzantine consensus for 5 local agents; reputation federation; 100-agent catalogs; vector-memory "learning" without eval; remote-access relays before product-market fit.
- **Cost/concurrency reality**: multi-agent ≈15× chat tokens ([91]); teams scale linearly ([43]); rate-limit schedulers exist for a reason ([24]); synchronous subagent waits bottleneck ([91]).

---

## 11. Comparative Matrix

| Project | Type | License | Status (2026-12-07) | Agents | Isolation | Delegation model | Review/evidence | Security posture | Reuse verdict |
|---|---|---|---|---|---|---|---|---|---|
| delegate [1] | skill+engine | MIT | Active, 3 wks old | Claude+Codex+agy | worktree opt | brief→work→verify→review→triage | diff-hash gates, risk tiers, author-indep | never-bypass, secret scan, TTY approve | **Design reuse: high** |
| cli-agent-skills [6] | skills+supervisor | **None** | Stale Jul 2026 | claude/codex/agy | current default; worktree by approval | assign/handoff, single integrator | readiness gate, probes, handoff evidence | **YOLO defaults** | Ideas only (license) |
| skill-codex [10] | skill/plugin | MIT | Active-ish | Codex from Claude | Codex sandbox | one-shot exec/resume | none | consent gate, read-only default | Patterns |
| adversarial-peers [12] | peer plugins | Apache-2.0 | Active | codex/cc/agy | host flow | explicit peer calls, resume-by-ID | DETAILS logs, exit contracts | no added restrictions (host) | **Adapter contract: high** |
| EGM [14] | multi-harness plugin | Apache-2.0 | Active, v0.2.0 | 8+ harnesses | host | elephant/goldfish stages | staged reports, drift, capability-gated | fail-closed review | **Review design: high** |
| Herdr [15] | runtime | Apache-2.0 | Active, 54.5k★ | 24 kinds | panes; worktrees via app | agents spawn/prompt agents | semantic state, completion_seq | local socket; trust preview | **Runtime target** |
| herdr-rig [20] | roles+CLI | MIT | Active, v0.4.2 | 7 harnesses | worktree/ticket | manager→worker→reviewer | PASS/FIX, verify re-run | inherits host; documented gaps | **Role design: high** |
| gastown [24] | platform | MIT | Active-ish | 11 presets | worktree hooks | Mayor sling + convoys | Refinery bisect queue, PR Sheriff | YOLO presets; fail-closed liveness | Patterns only |
| beads [25] | task store | MIT | Active | any | n/a | claim/ready graph | verified claims, protocol corpus | Dolt ops risk | Pattern (claims) |
| vibe-kanban [30] | platform | Apache-2.0 | **Sunsetting** | 10+ executors | worktrees | kanban dispatch | diff review UI, review CLI | DNS-rebinding CVE fixed | Executor profiles |
| claude-squad [34] | manager | **AGPL** | Active-ish | 4 | worktrees | parallel sessions | diff review | auto-yes history | Patterns only |
| container-use [37] | MCP runtime | Apache-2.0 | **Declared unmaintained / API live** | MCP agents | container+branch | agent-driven env tools | full command logs | traversal fix; hooks suppression | Patterns; resolve status |
| agentapi [39] | HTTP façade | MIT | **Archived** | 6 | none | HTTP over TUI | screen parse | local API | Patterns only |
| CAO [40] | fleet orchestrator | Apache-2.0 | Active v2.5.5 | multi-vendor | terminals | assign/handoff/send_message | supervisor/worker skills, traces | MCP Apps perms | Protocol study |
| Claude Code [42–44] | agent+primitives | source-available | Active | Claude family | subagent worktree; OS sandbox | subagents/teams | hooks gates, task list | sandbox off-default; mode inheritance | Orchestrator candidate |
| Codex [47–51] | agent+harness | Apache-2.0 | Active | GPT family | OS sandbox; cloud VM | exec/app-server/cloud | JSONL, output-schema, best-of-N | trust gate; full-auto removed | **Worker contract: high** |
| OpenHands SDK [57–59] | framework | MIT | Active | any LLM | Docker/remote/API | event-sourced conversations | replayable event log | security policies | Event-log design |
| mini-swe-agent [61] | minimal worker | MIT | Active (supersedes SWE-agent) | any | SWE-ReX sandboxes | bash-only loop | benchmark traces | sandbox-dependent | Baseline worker |
| LangGraph [64] | framework | MIT | Active | any | n/a | graph+supervisor | checkpoints | HITL interrupts | Core-state inspiration |
| Magentic-One [70] | research MAS | MIT | Research | any | Docker advised | ledgers+stall replan | AutoGenBench | reversibility guidance | Ledger pattern |
| Ruflo [41] | meta-harness | MIT | Hyper-active | many | varies | swarms/federation | claims-heavy | mods run as user | **Avoid adoption** |
| Roo Code [73] | IDE agent | Apache-2.0 | **Archived/shut down** | many | editor | orchestrator mode | n/a now | n/a | Historical only |

---

## 12. Useful Patterns for DeleGATE

Each with source and adoption note (design-level; no code copying implied):

1. **Task contract** = Goal/Acceptance/Verify/Scope/Context + output format + boundaries ([21][91]).
2. **Evidence bound to workspace-state hash**; any edit ⇒ all checks stale ([4]).
3. **Risk tiers from touched paths**; high-risk ⇒ dual review + human approval ([2][3]).
4. **Author≠reviewer enforcement** incl. fallback authors ([1][5]).
5. **Human approval on a real TTY**, refuse pipes/NUL ([3]).
6. **Adapter stdout contract**: answer + session ID + details dir; full events off-context ([13]).
7. **Structured worker results** via Codex `--output-schema`; JSONL events for evidence ([48]).
8. **Native-session identity** separate from dispatch identity; resume by explicit ID only ([7][12]).
9. **Capability probe (READY contract)** + **resource-readiness gate** before dispatch ([9][7]).
10. **Fresh-start-without-integrations** diagnostic with failure classification ([6]).
11. **Skills as pointers to versioned tooling**; capability facts in a registry; compatibility manifests ([20][14][12]).
12. **Runtime-owned terminals + semantic state** with source/seq guards and resume commands (Herdr) ([17][18]).
13. **Inbox-listener / focus-aware messaging**; never type over the user's draft ([20][21]).
14. **Single sequential integrator** for shared workspaces; parallel workers read-only ([7]).
15. **Bisecting merge queue** for multi-worker integration; workers never push base ([24][22]).
16. **Cleanup-safety**: persist evidence/commits before removing worktrees; keep unmerged work ([20][7]).
17. **Fail-closed liveness**; unknown ≠ dead ≠ done ([24][17]).
18. **Ledgers + stall counter → replan**; escalation chain ([70][24]).
19. **Blind fan-out comparison** (best-of-N / arena) with vote-before-reveal ([50][124][90]).
20. **Judge hygiene**: rubric single-call, different family, rotation, human calibration ([91][93][21]).
21. **Secret-scan egress + withhold pre-existing edits**; per-turn credentials ([3][90][48]).
22. **Local API Host/Origin allowlist**; sandbox strict mode; never-bypass default ([31][44][3]).
23. **Patch-artifact privilege separation** in CI ([48]).
24. **Counts-only metrics** for cross-project learning; recency-weighted routing with exploration ([2][3]; design extension).
25. **Published limitations + version-pinned verification records** as a project practice ([20][12][14]).

---

## 13. Patterns That Should Probably Be Avoided

1. **Permission-bypass defaults** (cli-agent-skills YOLO; gastown presets) — invert ([6][24]).
2. **`--last`/`--continue` resume under concurrency** ([12] vs [11] conflict; choose explicit IDs).
3. **Embedding volatile model/flag facts in skills** ([10] churn).
4. **Consensus/federation/neural-memory features without eval** (Ruflo claims; gastown Wasteland) ([41][24]).
5. **Fixed agent identities baked into code**; prefer role+capability routing ([20][42]).
6. **Trusting worker self-reported "done"**; require re-run verification ([23][4]).
7. **Judge = author model/family**; self-review loophole (delegate v2.1.0 bug) ([5][21]).
8. **Claiming worktree isolation = sandboxing** ([44][20][37]).
9. **Shared mutable task state without locks/verified writes** (beads phantom claims) ([25][43]).
10. **Auto-merge without gates**; lead declaring victory early ([43][24]).
11. **Unbounded retries on integration-blocked startups** ([6]).
12. **Parallel writers on overlapping files** (Cognition/Anthropic guidance; Claude teams file-conflict warning) ([92][91][43]).
13. **Copying unlicensed/AGPL/NOASSERTION code** ([6][77][34][55]).
14. **Building remote relays/WebRTC before core value** (VK saga) ([30]).
15. **Silent parallel→sequential degradation** (CAO marks `parallel` reserved for a reason) ([8]).

---

## 14. Architectural Options and Trade-offs

| Option | Shape | Pros | Cons / risks | Evidence |
|---|---|---|---|---|
| **A. Skill-only** | Prompt procedures in each agent; no engine | Zero install; fast iteration | No enforcement; gates skippable/fakeable; delegate v1 had "no enforcement to fix" | [3][10] |
| **B. Thin deterministic core + adapters + delegated runtime** *(recommended)* | stdlib/small engine owns contracts, evidence, policy, integration; adapters per CLI; Herdr/tmux/headless runtimes | Enforceable gates; provider-independent; small audit surface; matches delegate/rig/CAO-lite | Must build adapter matrix + probes; runtime differences leak through | [1–4][20–23][17][8] |
| **C. Adopt a platform** | gastown / VK / Ruflo / CAO as base | Batteries included | Sunset/archive risk (VK, container-use, agentapi); complexity (gastown/Ruflo); license/dependency lock-in; contradicts independence goal | [32][37][39][26][41] |
| **D. Protocol-first** | DeleGATE as MCP server + A2A/ACP endpoints | Interop; future-proof discovery (agent cards) | Protocol churn (A2A 0.3→1.0 breaking); MCP security surface; overkill for local Phase 1 | [85][87][109–111] |
| **E. Native-first** | Claude teams/subagents as the orchestrator | Least code; hooks gates; worktree isolation built-in | Single-provider lock-in; teams experimental; no resume; permission inheritance footguns | [42][43][44] |

**Recommended hybrid (B with D-shaped contracts, E as one adapter):** deterministic core (task/result/evidence/policy/merge) + per-agent adapters (Codex exec/app-server, Claude stream-json/`-p`, agy, opencode, generic PTY) + runtime adapters (Herdr socket, tmux, headless subprocess; containers later). Expose an MCP façade optionally; keep an A2A-shaped internal task model. Roles are data; capability registry is probe-populated; skills are procedures pointing at the versioned CLI. This preserves the ability to swap Claude Code or Herdr without touching contracts — exactly the independence the brief demands.

---

## 15. Open Questions Requiring Direct Validation

1. Stability of Claude `stream-json` and Codex `app-server`/`exec --json` schemas across versions; do `turn/steer`/interrupt semantics hold? ([6][48][49])
2. Codex `resume <ID>` behavior under concurrent sessions and across machines; does `--output-schema` work with resume? ([48][12])
3. agy headless follow-up limits per version (stream-json one-shot vs interactive-only) and its auto-loaded skills/MCP interference ([6][12][1]).
4. Herdr socket API authentication and multi-machine scoping; detection accuracy for blocked-vs-idle on each target CLI; `completion_seq` reliability on older servers ([17][18][20]).
5. Automating per-worktree trust dialogs safely (rig limitation) without bypass flags ([20]).
6. diff-hash granularity: untracked files, submodules, line-ending normalization; Windows TTY approval edge cases ([4][1]).
7. Judge self-preference magnitude *for code review* specifically; blind-review effect size; rotation policy (literature is general-domain) ([91][93][102]).
8. Real cost multipliers for DeleGATE-style fan-out vs single agent on coding tasks (Anthropic's 15× is research-domain) ([91]).
9. Merge-queue bisect cost vs worker count; when single-integrator is cheaper ([24][7]).
10. Claude agent teams: exit criteria from experimental; resume story; nested-team prohibition impact ([43]).
11. MCP Apps/AG-UI/Agent Plugins maturity for a DeleGATE console; ACP method surface (overview not retrieved) ([40][86]).
12. container-use fork viability and who maintains it; license of fork-synced changes ([37]).
13. beads/Gas City trajectory: is gastown effectively superseded? (org migration partially verified) ([25][28]).
14. License audits: crush, AutoGPT, agent_farm, anthropics/skills mixed licensing; autogen CC-BY anomaly; MAF star anomaly ([55][82][78][46][67][69]).
15. Probe quota cost and rate-limit interactions for onboarding N agents ([9][6]).
16. Sandbox coverage gaps in practice: Claude file tools/MCP outside sandbox; Codex execpolicy `.rules` semantics ([44][48]).
17. Skill activation reliability (description-driven) vs explicit invocation; 15k-token description budget effects ([42]).
18. Effectiveness of counts-only historical stats for routing without early-winner lock-in; required exploration rate (no direct source — needs experiment) ([2][3]).

---

## 16. Sources and References

All URLs accessed 2026-12-07 unless noted. GitHub metadata via [128]. jsDelivr links mirror repository files for verification.

**Seed projects & EGM**
[1] https://github.com/taherfarg/claude-delegate-skill · [2] https://cdn.jsdelivr.net/gh/taherfarg/claude-delegate-skill@main/SKILL.md · [3] https://cdn.jsdelivr.net/gh/taherfarg/claude-delegate-skill@main/SECURITY.md · [4] https://cdn.jsdelivr.net/gh/taherfarg/claude-delegate-skill@main/delegate/gates.py · [5] https://github.com/taherfarg/claude-delegate-skill/releases · [6] https://github.com/billythekidz/cli-agent-skills · [7] https://cdn.jsdelivr.net/gh/billythekidz/cli-agent-skills@main/skills/orchestrator-cli/SKILL.md · [8] https://cdn.jsdelivr.net/gh/billythekidz/cli-agent-skills@main/skills/orchestrator-cli/references/dispatch-protocol.md · [9] https://cdn.jsdelivr.net/gh/billythekidz/cli-agent-skills@main/skills/orchestrator-cli/references/availability-probe.md · [10] https://github.com/skills-directory/skill-codex · [11] https://cdn.jsdelivr.net/gh/skills-directory/skill-codex@main/plugins/skill-codex/skills/codex/SKILL.md · [12] https://github.com/wywwzjj/adversarial-peers · [13] https://cdn.jsdelivr.net/gh/wywwzjj/adversarial-peers@main/plugins/codex-peer/skills/codex/scripts/codex-ask.py · [14] https://github.com/google/elephant-goldfish-model

**Herdr & rig**
[15] https://github.com/herdrdev/herdr · [16] https://herdr.dev/tui/docs/agents/ · [17] https://herdr.dev/tui/docs/agent-automation/ · [18] https://herdr.dev/tui/docs/cli-reference/ · [19] https://herdr.dev/ · [20] https://github.com/zanuartri/herdr-rig · [21] https://cdn.jsdelivr.net/gh/zanuartri/herdr-rig@main/skills/manager/SKILL.md · [22] https://cdn.jsdelivr.net/gh/zanuartri/herdr-rig@main/skills/worker/SKILL.md · [23] https://cdn.jsdelivr.net/gh/zanuartri/herdr-rig@main/skills/reviewer/SKILL.md · [129] https://github.com/zanuartri/herdr-rig/releases

**Platforms & runtimes**
[24] https://github.com/steveyegge/gastown · [25] https://github.com/steveyegge/beads · [26] https://steve-yegge.medium.com/welcome-to-gas-town-4f25ee16dd04 · [27] https://news.ycombinator.com/item?id=46458936 · [28] https://news.ycombinator.com/item?id=49152316 · [29] https://news.ycombinator.com/item?id=44312363 · [30] https://github.com/BloopAI/vibe-kanban · [31] https://github.com/BloopAI/vibe-kanban/pull/3513 · [32] https://www.vibekanban.com/ · [33] https://vibekanban.com/docs/supported-coding-agents · [34] https://github.com/smtg-ai/claude-squad · [35] https://github.com/kbwo/ccmanager · [36] https://github.com/stravu/crystal · [37] https://github.com/dagger/container-use · [38] https://github.com/dagger/container-use/pull/365 · [39] https://github.com/coder/agentapi · [40] https://github.com/awslabs/cli-agent-orchestrator · [41] https://github.com/ruvnet/claude-flow · [90] https://github.com/andyrewlee/awesome-agent-orchestrators · [125] https://github.com/humanlayer/humanlayer · [130] https://vibekanban.com/docs/integrations/vibe-kanban-mcp-server · [138] https://cdn.jsdelivr.net/gh/awslabs/cli-agent-orchestrator@main/LICENSE · [141] https://cdn.jsdelivr.net/gh/steveyegge/beads@main/README.md

**Native agents & frameworks**
[42] https://code.claude.com/docs/en/sub-agents · [43] https://code.claude.com/docs/en/agent-teams · [44] https://code.claude.com/docs/en/sandboxing · [45] https://github.com/anthropics/claude-code · [46] https://github.com/anthropics/skills · [47] https://github.com/openai/codex · [48] https://learn.chatgpt.com/docs/non-interactive-mode · [49] https://openai.com/index/unlocking-the-codex-harness/ · [50] https://learn.chatgpt.com/docs/cloud · [51] https://blaxel.ai/blog/codex-cloud · [52] https://github.com/google-gemini/gemini-cli · [53] https://github.com/sst/opencode · [54] https://github.com/block/goose · [55] https://github.com/charmbracelet/crush · [56] https://github.com/All-Hands-AI/OpenHands · [57] https://github.com/OpenHands/software-agent-sdk · [58] https://docs.openhands.dev/sdk/arch/overview · [59] https://arxiv.org/abs/2511.03690 · [60] https://github.com/SWE-agent/SWE-agent · [61] https://github.com/SWE-agent/mini-swe-agent · [62] https://swe-agent.com/latest/ · [63] https://arxiv.org/abs/2405.15793 · [64] https://github.com/langchain-ai/langgraph · [65] https://reference.langchain.com/python/langgraph-supervisor · [66] https://docs.langchain.com/oss/python/langchain/human-in-the-loop · [67] https://github.com/microsoft/autogen · [68] https://learn.microsoft.com/en-us/agent-framework/migration-guide/from-autogen/ · [69] https://github.com/microsoft/agent-framework · [70] https://www.microsoft.com/en-us/research/blog/magentic-one-a-generalist-multi-agent-system-for-solving-complex-tasks/ · [71] https://github.com/crewAIInc/crewAI · [72] https://github.com/openai/openai-agents-python · [131] https://openai.com/index/unrolling-the-codex-agent-loop/ · [147] https://venturebeat.com/orchestration/microsoft-retires-autogen-and-debuts-agent-framework-to-unify-and-govern · [148] https://rubinlake.com/en/technology-radar/ai-and-data-engineering/autogen-microsoft-agent-framework

**Archived / pivoted / method frameworks**
[73] https://github.com/RooCodeInc/Roo-Code · [74] https://blog.kilo.ai/p/thank-you-roo · [75] https://github.com/eyaltoledano/claude-task-master · [76] https://github.com/bmad-code-org/BMAD-METHOD · [77] https://github.com/Jedward23/Tmux-Orchestrator · [78] https://github.com/Dicklesworthstone/claude_code_agent_farm · [79] https://github.com/devflowinc/uzi · [80] https://github.com/stitionai/devika · [81] https://github.com/gpt-engineer-org/gpt-engineer · [82] https://github.com/Significant-Gravitas/AutoGPT · [83] https://github.com/AI-Engineer-Foundation/agent-protocol · [139] https://cdn.jsdelivr.net/gh/eyaltoledano/claude-task-master@main/LICENSE · [140] https://cdn.jsdelivr.net/gh/bmad-code-org/BMAD-METHOD@main/LICENSE

**Protocols**
[84] https://github.com/a2aproject/A2A · [85] https://a2a-protocol.org/latest/specification/ · [86] https://github.com/zed-industries/agent-client-protocol · [87] https://modelcontextprotocol.io/ · [88] https://www.linuxfoundation.org/press/linux-foundation-announces-the-formation-of-the-agentic-ai-foundation · [89] https://www.anthropic.com/news/donating-the-model-context-protocol-and-establishing-of-the-agentic-ai-foundation

**Engineering blogs & evaluation research**
[91] https://www.anthropic.com/engineering/built-multi-agent-research-system · [92] https://cognition.ai/blog/dont-build-multi-agents · [93] https://arxiv.org/abs/2503.13657 · [94] https://arxiv.org/abs/2510.11977 · [95] https://hal.cs.princeton.edu/ · [96] https://github.com/princeton-pli/hal-harness · [97] https://arxiv.org/html/2611.04399v1 · [98] https://arxiv.org/abs/2410.06992 · [99] https://arxiv.org/html/2610.24206v1 · [100] https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/ · [101] https://metr.org/blog/2026-02-24-uplift-update/ · [102] https://arxiv.org/abs/2410.10934 · [103] https://github.com/metauto-ai/agent-as-a-judge · [104] https://github.com/harbor-framework/terminal-bench · [105] https://github.com/harbor-framework/harbor · [106] https://www.tbench.ai/news/announcement-2-0 · [107] https://arxiv.org/html/2601.11868v1 · [136] https://laminar.sh/article/terminal-bench-harbor · [137] https://medium.com/google-cloud/your-agent-is-only-as-good-as-the-sandbox-you-measured-it-in-f391b908418c · [142] https://github.com/laude-institute/terminal-bench · [143] https://github.com/laude-institute/harbor

**Security**
[108] https://simonwillison.net/2025/Jun/16/the-lethal-trifecta/ · [109] https://invariantlabs.ai/blog/mcp-security-notification-tool-poisoning-attacks · [110] https://invariantlabs.ai/blog/mcp-github-vulnerability · [111] https://invariantlabs.ai/blog/whatsapp-mcp-exploited · [112] https://www.pillar.security/blog/new-vulnerability-in-github-copilot-and-cursor-how-hackers-can-weaponize-code-agents · [113] https://snyk.io/blog/weaponizing-ai-coding-agents-for-malware-in-the-nx-malicious-package/ · [114] https://www.stepsecurity.io/blog/supply-chain-security-alert-popular-nx-build-system-package-compromised-with-data-stealing-malware · [115] https://snyk.io/blog/toxicskills-malicious-ai-agent-skills-clawhub/ · [116] https://securitylabs.datadoghq.com/articles/malicious-skills-supply-chain-risks-in-coding-agents-with-dynamic-context/ · [117] https://www.promptarmor.com/resources/hijacking-claude-code-via-injected-marketplace-plugins · [118] https://cursor.com/blog/claude-code-extension-security-notice · [119] https://claude.com/changelog/skill-and-plugin-security-scanning-beta · [120] https://www.sentinelone.com/blog/marketplace-skills-and-dependency-hijack-in-claude-code/ · [126] https://labs.cloudsecurityalliance.org/research/csa-research-note-readme-instruction-injection-ai-coding-age/ · [127] https://www.preprints.org/frontend/manuscript/9d6521f06411d93b2aef8296ea74232d/download_pub

**Commercial & metadata**
[121] https://blog.github.com/news-insights/company-news/welcome-home-agents/ · [122] https://docs.github.com/en/copilot/concepts/agent-capabilities/about-agents/about-third-party-coding-agents · [123] https://jules.google/docs/ · [124] https://cursor.com/changelog/2-0 · [145] https://jules.google/ · [146] https://thenewstack.io/github-embraces-the-coding-agent-competition-with-agent-hq/ · [128] GitHub REST API, `https://api.github.com/repos/{owner}/{repo}` (license/archived/created/pushed/stars fields, retrieved 2026-12-07)

---

*End of report. No Phase 2 work was started; no part of DeleGATE was implemented; no candidate project was installed; no external code was copied into any repository.*
# Track B — External Project Landscape for DeleGATE (agent-01)

- **Intended repository path:** `docs/research/phase-1/external/track-b-project-landscape/agent-01.md`
- **Saved to that path?** **No.** The research environment had no access to the DeleGATE repository (no GitHub account linked, no local checkout, `docs/research/**` empty). This copy exists only in the research workspace and was not committed anywhere.
- **Researcher:** agent-01 (Claude Sonnet 5.5). Disclosure: Claude Code is an Anthropic product and I am an Anthropic model. I have tried to treat it as just another candidate, but a reader should weigh that.
- **Report date:** 2026-12-07
- **Scope:** Track B only. Nothing was implemented, installed, cloned or copied.

## Evidence tags used throughout

| Tag | Meaning |
|---|---|
| **[P]** | Primary: I fetched the project's own page (README/SKILL.md/docs) in this session. |
| **[S]** | Search-result excerpt only; I did not open the full page. |
| **[2nd]** | Secondary source (blog, comparison site, aggregator, a rival project's document). Treat as weaker and possibly self-interested. |
| **[I]** | My inference or synthesis. Not stated by any source. |
| **[SR]** | Self-reported claim by the project (tests, benchmarks, speedups) that I did not reproduce. |

---

## 1. Executive Summary

**What the ecosystem looks like (Dec 2026).** There are three layers, and few projects span more than two:

1. **Thin skills/wrappers** that let one agent call another agent's CLI (`skill-codex`, `adversarial-peers`, `cli-agent-skills`). These are mostly prompt text plus small scripts.
2. **Orchestrators** that run many CLI agents in parallel, usually in git worktrees (Bernstein, Gas Town, Claw Orchestrator, Parallel Code, Emdash, Conductor, Claude Squad, vibe-kanban, Crystal/Nimbalyst, and many tiny ones). Most of these are UIs for a human supervisor, not delegation systems with adjudication.
3. **Runtimes and sandboxes** (Herdr, tmux-based tools, OS sandboxes from Codex and Claude Code, OpenHands' workspace abstraction).

**Headline findings.**

1. **Nobody I found combines all of DeleGATE's goals** (dynamic roles, multi-instance, independent review, adjudication, capability registry, onboarding, evidence-based selection without lock-in). Closest by design intent: `claude-delegate-skill` (evidence-gated "done"), Bernstein (deterministic scheduler with janitor/gates/audit), and `cli-agent-skills/orchestrator-cli` (session identity, readiness gates, fallback cursor). *This is absence of evidence from a bounded search, not proof of absence.*
2. **The strongest recurring idea is "deterministic engine, LLM at the edges."** `claude-delegate-skill` and Bernstein both put timeouts, gates, state transitions and evidence in plain code and keep the model out of control flow. Bernstein's own ADR admits the cost: no dynamic re-planning. [P]
3. **The most dangerous recurring pattern is permission bypass as the default** for delegated workers (`cli-agent-skills` defaults to the vendors' skip-permissions flags; `adversarial-peers` wrappers add no sandbox restrictions). Both lean on the host or the user. [P]
4. **Repository isolation is not execution isolation.** Worktrees isolate files only. Ports, databases, Docker daemons and caches are shared, and a worktree shares its `.git` directory. [P/2nd]
5. **Independent review is harder than "spawn a fresh agent."** Google's Elephant-Goldfish Model documents that a fresh conversation context does not isolate the filesystem, memory services or project instruction files, and an open issue reports `AGENTS.md` leaking into "fresh" reviewers. [P]
6. **LLM judges are biased and manipulable.** Self-preference, prompt sensitivity and judge-targeted injection are all documented. Public coding benchmarks are also unreliable: OpenAI stopped reporting SWE-bench Verified, then retracted its recommendation of SWE-bench Pro. Capability data for DeleGATE's registry must be local and evidence-based, not borrowed. [P/2nd]
7. **Multi-agent gains are conditional.** Controlled studies show debate and similar structures often fail to beat simple baselines; one study argues diversity plus judge-based selection helps. DeleGATE should treat "more agents" as a hypothesis to measure per task type. [P]
8. **The parallel-agent GUI category is volatile.** Crystal was deprecated (Feb 2026); Bloop shut down vibe-kanban's company (Apr 2026) and the project continues community-maintained; some other tools are reported dormant or archived by secondary sources. Do not build on a single product. [P/2nd]
9. **Skills are a supply-chain attack surface.** Large empirical studies of public skill registries found many flawed or malicious skills. [2nd/P]
10. **Capability facts rot inside skills.** Within a single repo (`skill-codex`), the README and `SKILL.md` already name different default models. This is direct evidence for keeping capability facts out of prose skills. [P]

**Limits of this report (important).** I read READMEs, SKILL.md files and docs, not source trees. Bash had no network access and I was told not to install or copy code. Several fetches were rate-limited (see §2.3). Maintenance claims rest on page snapshots, some stale by days to months.

---

## 2. Research Methodology

### 2.1 Procedure

1. Fetched the four seed repositories' landing pages; for three of them, also a key SKILL.md or doc.
2. Ran roughly 40 web searches across: parallel-agent orchestrators, Herdr, worktree tooling, protocols (MCP, ACP, A2A, Agent Skills), sandboxing, prompt injection and skill supply chain, LLM-judge bias, multi-agent failure studies, benchmark validity, OpenHands, LangGraph/Temporal.
3. Cross-checked maintenance status across multiple sources where claims were surprising.
4. Wrote findings with evidence tags, and recorded contradictions in §2.4 instead of resolving them.

### 2.2 What I did not do

- **No source-code inspection** of any project. All "architecture" statements come from READMEs, SKILL.md files, documentation, or secondary descriptions. Where docs describe a module layout (Bernstein, OpenHands), I report the docs' claims, not what the code does.
- **No installation, execution or benchmarking** of any candidate.
- **No repository access** to DeleGATE, so I could not align findings with its current code or earlier phase documents.
- **Not covered in depth:** CrewAI, AutoGen/Microsoft Agent Framework, Google ADK, OpenAI Agents SDK, Claude Agent SDK, Aider, Goose, Cline, Kilo, Amp, Devin. Only mentioned where a source in my results referenced them.

### 2.3 Fetch failures that limit confidence

| Target | Result |
|---|---|
| `claude-delegate-skill/SECURITY.md` | Rate-limited three times. **Its threat model is not reviewed.** |
| `claude-delegate-skill/SKILL.md` | Rate-limited. **The exact operating rules Claude follows are not reviewed.** |
| Herdr canonical repo page | Direct fetch refused (URL not previously surfaced); relied on search excerpts from several mirrors/forks. |
| Page snapshots | `claude-delegate-skill` page snapshot dated 2026-11-28; `skill-codex` README snapshot 2026-12-06 but its `SKILL.md` snapshot 2026-09-08. Anything newer is unseen. |

### 2.4 Contradictory evidence register (not silently resolved)

| # | Topic | Conflicting evidence | My handling |
|---|---|---|---|
| C1 | **Herdr license** | One excerpt (listed under `fullerzz/herdr`) describes AGPL with a commercial option: https://github.com/fullerzz/herdr. Other excerpts say Apache-2.0: https://github.com/ayamir/herdr, https://github.com/nsega/herdr; a comparison site also says Apache-2.0: https://superset.sh/compare/emdash-alternative | Unresolved. Could be a relicense over time or a fork difference. Needs direct check of the canonical repo and its LICENSE history. |
| C2 | **Herdr canonical URL** | Search excerpts appear under many owner names (`fullerzz`, `Suor`, `ayamir`, `nsega`, `aliou`); clone instructions in excerpts point at `herdrdev/herdr` or `ogulcancelik/herdr`; an indexing service lists `ogulcancelik/herdr`: https://docsearch.algolia.com/mcp/docs/repo/ogulcancelik/herdr | Unresolved. Star/fork counts in these excerpts show "0" and are meaningless. |
| C3 | **vibe-kanban maintenance** | Many 2nd sources agree Bloop shut down on 2026-04-10 and the repo continues community-maintained. They disagree on releases: one says last tagged GitHub release v0.1.44 (Apr 24): https://paradev.com/compare/vibe-kanban-alternative; another says npm 0.1.45 (Sep 19) and 0.1.46 (Nov 15): https://www.agentastic.dev/alternatives/vibe-kanban | Possibly GitHub tags vs npm. Unresolved. "Shut down" (company) vs "dead" (project) are different claims. |
| C4 | **Claude Squad "abandoned"** | A rival project's planning document labels it abandoned (text truncated in my excerpt): https://raw.githubusercontent.com/rohansx/workz/v0.11.0/V2.md. A metrics page shows ~6.1k stars, last commit "2 months ago" (date of snapshot unknown): https://www.sourcepulse.org/projects/2338008. AUR packages exist, one updated 2026-06-17: https://aur.archlinux.org/packages/claude-squad-bin | The abandonment claim comes from a competitor and is unverified. Status: **unknown**. |
| C5 | **Nimbalyst licensing/age** | One source says paid closed-source: https://agentsroom.dev/blog/best-multi-agent-coding-tools. Another says open-source MIT, code open since 2026-04-30 (while elsewhere "created Oct 2025"): https://rywalker.com/research/nimbalyst | Unresolved. |
| C6 | **Orca status** | "Dormant; domain now an unrelated product": https://rywalker.com/research/mac-coding-agent-apps. A competitor comparison says release velocity is "unmatched": https://superset.sh/compare/emdash-alternative | Unresolved; both sources have an interest. |
| C7 | **Conductor ownership** | Titles say Meta bought Conductor: https://hashnode.com/blog/conductor-alternatives; another says YC-backed with a $22M Series A: https://aq.dev/alternatives/vibe-kanban/ | Both may be true sequentially. Unverified. |
| C8 | **skill-codex default model** | README example names `gpt-6-astra` as default: https://github.com/skills-directory/skill-codex. The `SKILL.md` snapshot (older) names `gpt-5.6-sol`: https://github.com/skills-directory/skill-codex/blob/main/plugins/skill-codex/skills/codex/SKILL.md | Snapshots differ in date, so this may be staleness in my copy. Either way it illustrates capability-fact drift. |
| C9 | **Bernstein speed/benchmark claims** | PyPI 1.4.11 text claims 1.78x faster than single-agent on internal benchmarks: https://pypi.org/project/bernstein/1.4.11/. The author's March 2026 blog says no controlled benchmark is published yet: https://bernstein.readthedocs.io/en/latest/blog/zero-llm-coordination/ | Treat as **[SR]**, unverified. |
| C10 | **Bernstein adapter count** | 12 adapters (v1.4.11 page), 40+ (later PyPI pages), 42 registered (known limitations, last updated 2026-05-04): https://bernstein.readthedocs.io/en/latest/reference/KNOWN_LIMITATIONS/ | Likely growth over time. The same page advises preferring only claude, codex, gemini in production. |
| C11 | **ClawHavoc malicious-skill count** | 341 (Koi Research, via citation) vs 1,184 (gbhackers, via citation): https://arxiv.org/pdf/2604.06550 and https://arxiv.org/pdf/2605.11418 | Different measurement times or scopes are possible. I did not open the primary reports. |
| C12 | **Multi-agent benefit** | Debate often fails to beat CoT/self-consistency: https://arxiv.org/pdf/2502.08788; "can sometimes harm": https://arxiv.org/html/2509.05396v2. Versus: heterogeneous team + judge selection won 0.810 vs 0.512 for homogeneous (N=210, single author): https://arxiv.org/html/2603.20324v1; ACL SRW 2026 reports small gains for debate/MoA over self-consistency at equal compute: https://aclanthology.org/2026.acl-srw.1.pdf | Genuinely mixed. See §10 Lens 4. |
| C13 | **Worktree env tooling in Claude Code** | An issue says no hook existed to prepare worktrees (Python venv problem): https://github.com/anthropics/claude-code/issues/27744. A rival's document says native `.worktreeinclude` and `WorktreeCreate`/`WorktreeRemove` hooks now exist: https://raw.githubusercontent.com/rohansx/workz/v0.11.0/V2.md | Issue is older; the hook claim is **[2nd]**. Verify against current Claude Code docs. |
| C14 | **cli-agent-skills license** | The fetched page lists no license file or license section. | Treated as "no license visible" = default all-rights-reserved until verified. |

---

## 3. Existing Project Landscape

### 3.1 Taxonomy

| Class | Examples | What it is |
|---|---|---|
| **Skills / wrappers** | `skill-codex`, `adversarial-peers`, `cli-agent-skills`, `claude-delegate-skill`, Elephant-Goldfish Model, `codeagent-wrapper` (cexll), `multi-agent-orchestrator-skill` (hyw007726) | Instructions plus scripts loaded into one host agent to call others. |
| **Orchestration engines (CLI/headless)** | Bernstein, Claw Orchestrator, Orch, ob1, orc, sage, taskpods, Gas Town | Programs that spawn many CLI agents, track tasks, merge. |
| **Parallel-agent workbenches (GUI/TUI)** | Conductor, Crystal→Nimbalyst, vibe-kanban, Emdash, Orca, Superset, Parallel Code, Claude Squad, Paseo, T3 Code | Human-supervised UIs, worktree per task. |
| **Vendor-native** | Claude Code agent teams/subagents/`--worktree`; Codex sandbox/approvals; Copilot coding agent, Jules, Codex web | Built into one vendor's agent. |
| **Runtimes / multiplexers** | Herdr, tmux (used by Claude Squad, Gas Town), `srt` sandbox-runtime, OpenHands workspaces | Process/terminal/sandbox layer. |
| **Workspace helpers** | `beaver`, `workz`, `moo` | Worktree pools, env/port isolation, per-branch machines. |
| **Protocols** | MCP, ACP (Zed), A2A (Linux Foundation), Agent Skills | Interop standards. |
| **Evaluation literature** | MAST, LLM-judge bias, SWE-bench audits | Evidence about whether any of this works. |

### 3.2 Maturity snapshot (evidence-limited)

| Project | Status class | Maintenance evidence | Source |
|---|---|---|---|
| `claude-delegate-skill` | Individual skill + engine; very new | 32 commits, 0 stars, v2 design spec dated 2026-11-27 | [P] https://github.com/taherfarg/claude-delegate-skill |
| `cli-agent-skills` | Skill set + supervisor; very new | 18 commits, 0 stars, no license shown | [P] https://github.com/billythekidz/cli-agent-skills |
| `skill-codex` | Individual skill/plugin; popular | ~1.5k stars, 119 forks, 62 commits | [P] https://github.com/skills-directory/skill-codex |
| `adversarial-peers` | Individual plugins; new | 15 stars, 30 commits, live checks dated 2026-11-17 | [P] https://github.com/wywwzjj/adversarial-peers |
| Elephant-Goldfish Model | Plugin/workflow; Google-hosted, "not officially supported" | Releases v0.1.0, v0.2.0 | [S] https://github.com/google/elephant-goldfish-model/releases/tag/v0.2.0 |
| Bernstein | Orchestration platform; single-maintainer | Rapid PyPI releases (1.4.x → 3.14.x), docs updated through 2026 | [P/S] https://pypi.org/project/bernstein/ |
| Herdr | Runtime; active | 1,205 commits in one excerpt; Thoughtworks Radar "Assess", Nov 2026 | [S/2nd] https://www.thoughtworks.com/radar/tools/herdr |
| Gas Town | Orchestration platform; experimental by its own framing | Released 2026-01-01; hosted version by Kilo (May 2026) | [2nd] https://thenewstack.io/?p=22823710 |
| vibe-kanban | Sunsetting; community-maintained | See C3 | [2nd] |
| Crystal | Deprecated Feb 2026 | Final release 0.3.5 on 2026-02-26 | [S] https://github.com/stravu/crystal |
| OpenHands SDK | Full SDK; MIT | Paper v2 dated Apr 2026 | [S] https://arxiv.org/html/2511.03690v2 |
| Claude Code agent teams | Vendor feature; **experimental, off by default** | Docs describe behavior as of v2.1.178 | [S] https://code.claude.com/docs/en/agent-teams |

---

## 4. Detailed Analysis of the Most Relevant Projects

Format per project: **Problem / How / Reusable ideas / Limitations / Changes needed for DeleGATE / Direct code reuse?** No adoption is recommended without separate license, security and compatibility review.

### 4.1 `taherfarg/claude-delegate-skill` — https://github.com/taherfarg/claude-delegate-skill

- **Class:** skill plus a small stdlib-only Python engine. MIT. Python 3.11+. [P]
- **Problem:** Let Claude Code lead, with Codex as sandboxed worker and Gemini (via the Antigravity CLI `agy`) as worker/reviewer, while *refusing to call a task done* without evidence. [P]
- **How:**
  - Lifecycle: `task new → work → verify → review → triage → (fix → verify → review) → done`.
  - **Risk tiers computed from touched files.** Low (docs/CSS/images): gates pass. Medium (everything else): gates pass, plus a clean review from a model that did *not* write the code, plus every red/yellow finding contested or fixed. High (auth, migrations, SQL, billing, CI, dependency manifests, test/lint config, and `delegate.toml` itself): both reviewers clean plus a human `delegate approve`.
  - **Evidence is bound to a hash of the current diff**; edit a line and checks go stale. Missing, stale, failed or timed-out checks never count as passed.
  - Reviewers run in parallel on a frozen diff after a secret scan.
  - `approve` requires an interactive console and refuses piped input. User-extended risk patterns cannot remove defaults.
  - `delegate report` stores counts only, not code. A Gemini fallback worker exists for when Codex hits quota.
- **Reusable ideas:** evidence bound to diff hash; risk tiers that include the *policy file itself* as high-risk; "reviewer must not be the author"; stale-evidence invalidation; counting `unavailable` separately from `not_run`; `status` printing the exact next command (resume without memory).
- **Limitations:** Fixed trio of agents; roles are hard-wired (Claude leads). Very new; all test and bug numbers are **[SR]**. The "Claude can't approve" claim rests on an interactive-console check; **[I]** that is a heuristic, not a security boundary, since an agent with a shell may be able to allocate a pseudo-terminal. Its SECURITY.md and SKILL.md were **not reviewed** (§2.3).
- **Changes for DeleGATE:** Generalize "Codex/Gemini/Claude" to adapters from a registry; make the orchestrator replaceable; replace console-based approval with an out-of-band approval channel the agent cannot reach.
- **Direct code reuse?** Unlikely to be worth it. The *contract* (task states, risk tiers, diff-hash evidence) is the reusable part. License is MIT, but security review is still required.

### 4.2 `billythekidz/cli-agent-skills` (incl. `orchestrator-cli`) — https://github.com/billythekidz/cli-agent-skills

- **Class:** four skills (claude-cli, codex-cli, antigravity-cli, orchestrator-cli) plus a bundled supervisor script. **No license visible on the page (C14).** [P]
- **Problem:** Portable delegation among local Claude Code, Codex and Antigravity processes, plus task orchestration with GitHub Issues or local Markdown as the control plane. [P]
- **How** (from the 623-line `orchestrator-cli/SKILL.md`: https://github.com/billythekidz/cli-agent-skills/blob/main/skills/orchestrator-cli/SKILL.md):
  - **Control plane choice:** GitHub Issues if `gh` works, else `.orchestrator/` Markdown records; never write both until an authorized reconcile.
  - **Dispatch contract:** every child gets a task record, dispatch ID, workspace mode, allowed and prohibited paths, verification command, and a required structured handoff. A result lacking the matching dispatch ID is `no-handoff`, not success.
  - **Native-session identity discipline:** the provider's own session ID is the only identity for continuing a conversation. Dispatch ID, issue number, PID, tmux session are separate records. Avoid "resume latest" selectors.
  - **Resource readiness gate:** before sending a task prompt, run non-mutating health checks for each hard resource (runtime, MCP endpoint, service). If any fails, mark blocked and do **not** silently switch models.
  - **Availability probe and fallback chain:** short "READY" probe per route; the fallback cursor is **task-scoped and resets for the next task**, so a successful fallback never becomes a sticky default.
  - **Progress-hash timeout rule:** on timeout, hash the owned paths; keep running if the hash changed, stop only after unchanged consecutive checks.
  - **300-second startup timeout** then a "fresh start without MCP/plugins" probe to classify `startup-blocked-by-integrations`.
  - **Supervisor daemon** (stdlib, localhost JSONL, SQLite) to keep a live process and inject follow-ups (Claude stream-JSON, Codex app-server `turn/steer`, Antigravity via tmux/pywinpty PTY).
  - **Workspace policy:** worktrees prohibited by default; writers are serialized through handoffs; parallel work only for read-only tasks or user-approved sparse worktrees capped at 500 MB, with mandatory verified cleanup.
  - **Context budget** for a 131k-context model: 60k cap on agent-controlled content, 60k reserved, 11k slack.
- **Permission posture:** defaults to each vendor's skip-permissions/bypass flag for unattended workers, with a warning to use only in trusted, externally sandboxed environments. [P]
- **Reusable ideas:** the dispatch contract; session-ID discipline; readiness gate with "never silently fall back"; task-scoped fallback cursor; progress-hash timeouts; offline Markdown control plane; fresh-start diagnostic that strips integrations.
- **Limitations:** A 33.8 KB SKILL.md is a large prompt-only control program; **[I]** it is fragile because correctness depends on the model following hundreds of conditional rules. No license. Default bypass flags. Quota-consuming real-CLI tests are opt-in and offline tests are "documentation contract" checks (the README's own wording), so protocol drift is mostly guarded by opt-in runs. Three agents only.
- **Changes for DeleGATE:** Move the contract into a typed schema enforced by code; replace bypass defaults with sandbox-by-default profiles.
- **Direct code reuse?** **Not without resolving the license question.** Even if licensed, treat as a source of design ideas.

### 4.3 `skills-directory/skill-codex` — https://github.com/skills-directory/skill-codex

- **Class:** single Claude Code skill/plugin (marketplace layout) for `codex exec`. MIT. ~1.5k stars, 119 forks, 62 commits, 2 open issues. [P]
- **Problem:** Let Claude Code call Codex for analysis, refactor, edit. [P]
- **How:**
  - Claude asks the user (via AskUserQuestion) for model and reasoning effort, then picks a sandbox (defaults to read-only; workspace-write and danger-full-access on demand).
  - Always passes `--skip-git-repo-check`; hides stderr (`2>/dev/null`) to protect context; redirects stdin from `/dev/null` in non-TTY harnesses because `codex exec` otherwise blocks waiting for stdin.
  - Resume via `codex exec resume --last` with the prompt piped via stdin.
  - Timeout table by reasoning effort; notes that Codex gives no intermediate output and a killed process leaves an empty output file.
  - Tells Claude to treat Codex as a colleague, not an authority: verify claims, push back, frame disagreements as discussion.
  - High-impact flags require user permission.
- **Reusable ideas:** the stdin-hang pitfall (concrete operational knowledge); effort-scaled timeouts; critical-evaluation rule for peer output; asking before escalating sandbox.
- **Limitations:** Embeds **volatile capability facts** (model names, effort ceilings) in prose; the README and SKILL.md disagree on the default (C8). Uses `resume --last`, which a peer project explicitly warns can pick up another concurrent call (see §4.4). Suppressing stderr hides diagnostics. Single-agent, single-direction.
- **Changes for DeleGATE:** Replace embedded model tables with registry lookups; capture and resume by explicit session ID.
- **Direct code reuse?** Not worth it; the useful content is a handful of CLI gotchas that can be re-derived through DeleGATE's own diagnostics.

### 4.4 `wywwzjj/adversarial-peers` — https://github.com/wywwzjj/adversarial-peers

- **Class:** three plugins (`codex-peer`, `cc-peer`, `agy-peer`), each a SKILL.md plus a Python wrapper. Apache-2.0. 15 stars, 30 commits. [P]
- **Problem:** Adversarial or steerable review, design sparring, debugging and delegated implementation across peer agents. [P]
- **How:**
  - A **uniform wrapper contract** across agents: on success it returns the answer, `SESSION_ID=<id>`, and `DETAILS=<dir>`; on failure a nonzero exit and withheld answer. Documented exit codes (e.g. 5 at `init` blocks delivery, 5 at result stage occurs after delivery).
  - Resume by captured ID, with a table of where each agent exposes it (Codex `thread.started.thread_id`, Claude `session_id`, agy `conversation_id`). **Avoid "latest" selectors.** The agy wrapper verifies the requested conversation ID *before sending* the task.
  - Logs are retained per call in a temp directory.
  - The skill activates **only when the user selects the agent**.
  - Tests use fake CLIs, large payloads, process-group cleanup, signal handling and "a mismatched session receives no task."
  - Honest operational notes: reviews can take nine minutes; silence is not proof of a hang; the wrapper adds no overall deadline.
- **Reusable ideas:** the **uniform wrapper envelope** (answer + session ID + details dir + exit-code taxonomy); pre-send session verification; recording which version of each CLI a behavior was verified against; keeping the session ID bound to agent identity.
- **Limitations:** The wrappers add **no model, effort, sandbox or tool restrictions** and require network and access to each agent's home state directory [P]. **[I]** So "review returns findings without changing files" is an instruction, not an enforced boundary. Three agents; roles fixed by plugin.
- **Changes for DeleGATE:** Keep the envelope; add enforced sandbox profiles per role; add structured findings instead of free-form answers.
- **Direct code reuse?** Possible candidate for reading the wrapper tests, Apache-2.0, but needs the standard review. The envelope is trivial to re-implement.

### 4.5 `google/elephant-goldfish-model` (EGM) — https://github.com/google/elephant-goldfish-model

- **Class:** Apache-2.0 plugin/workflow for document and design review; **"not an officially supported Google product."** [S]
- **Problem:** Develop specs with a context-rich "elephant" agent and test them with fresh-context "goldfish" reviewers. [S]
- **How:** Reviewers are native fresh-context subagents (Claude Code `Agent`, Codex `spawn_agent` with `fork_context: false` or `fork_turns: "none"`, Antigravity `invoke_subagent`). If the host cannot give a fresh context, the workflow must stop; a same-context review "is not a Goldfish review." Findings are categorized CONTEST vs PROPOSE FIX; loop capped at 5 rounds; one clean round is not enough; churn detection. Sources: https://raw.githubusercontent.com/google/elephant-goldfish-model/main/skills/egm-review-loop/SKILL.md
- **Key finding for DeleGATE:** The docs state that fresh conversation context does not isolate the filesystem, configured memory services, or project instructions. An open issue reports Codex CLI 0.166.0 supplying `AGENTS.md` despite fresh-turn settings, and the same for Antigravity: https://raw.githubusercontent.com/google/elephant-goldfish-model/HEAD/docs/harnesses.md
- **Other reusable ideas:** a testing report that records host and model versions per result (https://raw.githubusercontent.com/google/elephant-goldfish-model/main/TESTING.md); release ZIPs verifiable with `gh attestation verify`; "fail closed if independence cannot be established."
- **Limitations:** Document-review focus; depends on host subagent features; reviewer independence is partial by its own admission.
- **Changes for DeleGATE:** Model *independence as a measurable property* of a review (what the reviewer could see), recorded as evidence, rather than assumed.
- **Direct code reuse?** Not needed; adopt the principle.

### 4.6 Bernstein (`sipyourdrink-ltd/bernstein`) — https://pypi.org/project/bernstein/ , docs https://bernstein.readthedocs.io/en/latest/architecture/ARCHITECTURE/

- **Class:** Full orchestration platform; Apache-2.0; single maintainer (project's own wording: solo open-source, support via GitHub issues). [P/S]
- **Problem:** Run many CLI coding agents in parallel with predictable scheduling, verified output, and auditability. [P]
- **How (per docs, **not verified in code**):**
  - **Deterministic scheduler** (plain Python tick loop); one LLM call to decompose a goal into a task graph, none for coordination. ADR-006 records the trade-off: cannot re-plan dynamically or judge ambiguity. https://bernstein.readthedocs.io/en/latest/decisions/006-no-embedded-llm/
  - Task server (FastAPI) + file-based state in `.sdd/`; spawner launches agents in git worktrees (or docker/e2b/modal backends via a `SandboxBackend` protocol).
  - `CLIAdapter` ABC with `spawn`/`name` abstract; `kill` reaps the process group; capability refusal for unsupported inputs.
  - **Janitor** verifies concrete signals (files exist, tests pass); separate LLM **reviewer**; `cross_model_verifier` routes diffs to a *different* model; quality gates (lint, types, tests, PII scan, mutation testing); approval gates before merge; FIFO merge queue with conflict routing.
  - `agent_discovery` auto-detects installed CLIs and login status; cascade router (cheap model first, escalate on failure); heartbeat/stall/loop detection; HMAC-chained audit log and signed agent cards.
  - Honest limitations page: adapter parity is imperfect (prefer claude/codex/gemini), verification quality depends on the project's own tests, and some docs pages are older than others: https://bernstein.readthedocs.io/en/latest/reference/KNOWN_LIMITATIONS/
- **Reusable ideas:** "no model in the coordination loop"; the **janitor vs reviewer split** (signals first, judgment second); cross-model verification; capability auto-discovery; typed lifecycle FSM with transition table; sandbox backend protocol; per-agent credential scoping (as a concept).
- **Limitations / critique [I]:** The docs list ~68 sub-packages and ~70 route modules (compliance, federation, lineage, Merkle seals, cloud bridges) for a single-maintainer project: **high maintenance surface and over-engineering risk relative to DeleGATE's needs.** The "replays byte-identically" headline applies to the *task graph* per the architecture page's own wording, not to agent output. The 1.78x speedup is **[SR]** and contradicted by the author's own earlier note (C9). The docs' competitive matrix is self-authored.
- **Changes for DeleGATE:** Keep the principle; drop FastAPI/server and compliance machinery unless needed; add role-by-task assignment and multi-instance semantics that the docs do not emphasize.
- **Direct code reuse?** Worth *reading* for its FSM and adapter contract after license/security review (Apache-2.0). Adopting the platform would import its architecture, which conflicts with the independence goal.

### 4.7 Herdr — https://www.thoughtworks.com/radar/tools/herdr (assessment); repo mirrors per C2

- **Class:** Runtime/multiplexer; one Rust binary, Linux/macOS (Windows beta). License: see C1. [S/2nd]
- **Problem:** Persistent terminals for many agents with visible state (working/blocked/idle/done), detach/reattach, remote over SSH. [S]
- **How:** A background server owns panes; a local Unix **socket API and CLI** let agents create workspaces, split panes, spawn helpers, read output, wait on each other and subscribe to state changes. Agent detection works via process-name matching plus terminal-output heuristics; custom integrations can report state over the socket; "integrations" provide native session restore. Supported-agent table marks some as partial/untested (e.g. Gemini CLI, Cline "detected but not fully tested"). [S]
- **Reusable ideas:** state vocabulary (working/blocked/idle/done) as a *runtime-reported* signal; socket API as the orchestrator↔runtime boundary; session survival independent of orchestrator process; `wait until blocked` as a primitive.
- **Limitations [I]:** State inference from terminal output is heuristic and agent-version-dependent. Thoughtworks places it at "Assess," not "Adopt." A plugin called `brgr` lets one agent delegate to other CLIs "unattended with full permissions" in split panes and worktrees (5 stars): https://github.com/bradAGI/awesome-cli-coding-agents. This shows the ecosystem's default pairing of runtime with permission-bypass.
- **Changes for DeleGATE:** Treat as *one* runtime adapter behind a stable interface; never let state-detection heuristics be the sole completion signal.
- **Direct code reuse?** Not applicable (it is a tool to integrate, not code to copy). License ambiguity (C1) must be resolved first.

### 4.8 Claude Code native features (agent teams, subagents, worktrees, sandbox)

- Agent teams are experimental and off by default; a lead coordinates teammates through a shared task list, and teammates can message each other (as of v2.1.178): https://code.claude.com/docs/en/agent-teams. Subagents can run in temporary worktrees via `isolation: worktree`: https://code.claude.com/docs/fr/worktrees.md
- **Sandbox:** Seatbelt on macOS, bubblewrap on Linux/WSL2, filesystem **and** network isolation, domain allowlist prompts; native Windows unsupported. By default, if the sandbox cannot start, Claude Code warns and **runs commands without sandboxing**; a Linux "weaker nested sandbox" mode exists for Docker. https://code.claude.com/docs/en/sandboxing.md
- `sandbox-runtime` (`srt`) is a research-preview, container-free wrapper usable for agents and MCP servers; it denies writes to `.git/hooks`, `.git/config` (unless allowed), `.mcp.json`, agent command/agent directories and shell startup files at the project root: https://code.claude.com/docs/en/sandbox-environments and https://github.com/anthropic-experimental/sandbox-runtime
- **Reusable ideas:** the dual (filesystem+network) isolation principle; protecting `.git/hooks` and config; the **fail-open default is a cautionary tale**: a policy layer for DeleGATE should fail closed and record the downgrade as evidence.
- **Limitations:** Vendor-specific; DeleGATE cannot rely on one vendor's feature set.

### 4.9 OpenHands Software Agent SDK — https://arxiv.org/html/2511.03690v2

- MIT. Event-sourced state with deterministic replay, immutable agent config, typed tool system with MCP, a **workspace abstraction** (local → Docker → remote agent server, same client code), WebSocket event streaming. V0 forced sandboxing everywhere, making local use awkward; V1 made sandboxing opt-in. [S]
- **Reusable ideas:** event-sourced evidence log; workspace as a pluggable interface; opt-in vs mandatory sandbox lesson.
- **Limitations:** An SDK for building agents, not for orchestrating third-party CLIs; production-failure improvement claims are self-reported. V0 deprecation date comes from a secondary source.
- **Direct code reuse?** Unlikely; study the abstraction.

### 4.10 Gas Town — https://maggieappleton.com/gastown ; https://thenewstack.io/?p=22823710

- Go-based orchestrator by Steve Yegge for 20–30 Claude Code instances using tmux and his Beads issue tracker; work state persisted in git-backed hooks; roles such as a "mayor." Released 2026-01-01; Kilo offers a hosted version (May 2026). [2nd]
- **Reusable idea:** persist work state in durable, git-backed records so agents can restart without context loss.
- **Limitations:** Self-described chaos and cost (secondary sources mention very high spend); the maintainers' framing is experimental. Repo location appears as both `steveyegge/gastown` and `gastownhall/gastown` in my results (unresolved).
- **Direct code reuse?** No; high conceptual weight, Claude-centric.

### 4.11 Parallel-agent workbenches (vibe-kanban, Crystal/Nimbalyst, Conductor, Emdash, Parallel Code, Claude Squad)

- **Shared design:** worktree per task, agent CLI inside, human reviews diffs. Parallel Code adds optional per-task Docker containers and an "arena" to compare agents on one task: https://github.com/johannesjo/parallel-code [S]. Claude Squad uses tmux and is AGPL-3.0: https://awesome.ecosyste.ms/projects/github.com%2Fsmtg-ai%2Fclaude-squad
- **Lifecycle evidence:** Crystal deprecated (Feb 2026): https://github.com/stravu/crystal. vibe-kanban's company shut down (Apr 2026), project community-maintained, kanban board removed: https://www.agentastic.dev/alternatives/vibe-kanban. One secondary source reports "the category's first deaths" including an archived project (OpenSquirrel) and a dormant one (Orca): https://rywalker.com/research/mac-coding-agent-apps (see C6).
- **Reusable ideas:** side-by-side comparison of agents on the same task (arena); `.env`/dependency linking into worktrees; per-task containers.
- **Limitations for DeleGATE:** They optimize human supervision, not machine adjudication; product churn is high.
- **Direct code reuse?** No.

### 4.12 Small orchestrators and wrappers (brief)

All below are **individual or experimental** projects seen only through README excerpts; none inspected beyond that.

| Project | Notable idea | Caution |
|---|---|---|
| `Claw Orchestrator` https://github.com/Enderfga/claw-orchestrator/wiki | Persistent sessions; "council" voting in worktrees; tested-versions table | Voting on consensus is the pattern the debate studies question (C12) |
| `Orch` https://github.com/manikDH/coding_agent_orchestrator | Claude as manager, capability table (e.g. Gemini cannot write files) | Capability table is prose and will age |
| `ob1` https://github.com/Sanchay-T/cli-agent | Branch per agent `agent/<agent>/<taskId>`, JSONL event log | README says stage 1 runs *placeholder* workflows: a demo, not a system |
| `orc` https://github.com/pietropasotti/orc | Squad profiles with `confined` vs `yolo` permission modes | Unreviewed |
| `sage` https://github.com/bradAGI/awesome-cli-coding-agents | Pure bash, ACP and MCP, wave-based plans, 295 bats tests [SR] | Listing text only |
| `codeagent-wrapper` https://smithery.ai/skills/cexll/codeagent | Pluggable backends, agent presets, `--worktree`, `--parallel` | Read-only roles skip worktrees by design |
| `multi-agent-orchestrator-skill` https://github.com/hyw007726/multi-agent-orchestrator-skill | Dependency-free Node runtime, scoped prompts, validation, restarts | Unreviewed |

### 4.13 Protocols (MCP, ACP, A2A, Agent Skills)

| Protocol | What it is | Relevance to DeleGATE | Source |
|---|---|---|---|
| **MCP** | Agent↔tools/data. Local stdio or Streamable HTTP; authorization optional; security guidance covers confused deputy and token passthrough; Dynamic Client Registration deprecated as of protocol version 2026-07-28 | Natural interface for exposing the orchestrator/registry to agents; also an injection surface | https://modelcontextprotocol.io/docs/latest/tutorials/security/security_best_practices |
| **ACP (Zed's Agent Client Protocol)** | Editor↔agent, JSON-RPC over stdio, SDKs in several languages, registry; Claude Code/Codex reach it via adapters | A candidate **agent-adapter wire format** for interactive sessions (permissions, tool calls, session lifecycle). Fit for headless multi-instance delegation is **unverified** | https://zed.dev/acp |
| **A2A** | Agent↔agent; Linux Foundation project; signed Agent Cards; >150 supporting organizations (Apr 2026) | Agent Cards resemble a capability registry entry, but target networked service agents, not local CLIs | https://www.linuxfoundation.org/press/a2a-protocol-surpasses-150-organizations-lands-in-major-cloud-platforms-and-sees-enterprise-production-use-in-first-year |
| **Agent Skills** | Open SKILL.md folder format with progressive disclosure (name+description at startup, full body on activation) | Distribution format for DeleGATE skills | https://agentskills.io/ |

**Name collision:** "ACP" also named an IBM-originated Agent Communication Protocol that, per one survey, merged into A2A in Aug 2025 (secondary source: https://arxiv.org/pdf/2507.10644). Always disambiguate.

---

## 5. Delegation and Worker Communication Patterns

| Pattern | Used by | Observed properties |
|---|---|---|
| **P1. One-shot headless call** (`codex exec`, `claude -p`, `agy --print`) | skill-codex, adversarial-peers, cli-agent-skills | Simplest; no mid-flight steering; Codex gives no intermediate output. Gotchas: stdin blocking, stderr noise. |
| **P2. Wrapper envelope** (answer + session ID + details dir + exit codes) | adversarial-peers | Uniform across agents; separates answer from diagnostics; supports resume. |
| **P3. Resume by explicit native session ID** | adversarial-peers, cli-agent-skills | Safe under concurrency. The contrary "resume `--last`" in skill-codex can select another concurrent call (**contradictory design stance across projects**). |
| **P4. Live process with follow-up injection** | cli-agent-skills supervisor (Claude stream-JSON, Codex app-server `turn/steer`, agy via PTY) | Needs per-agent protocol knowledge; PTY routes are fragile. |
| **P5. Shared task list + peer messaging** | Claude Code agent teams; Gas Town | Vendor-experimental or high-complexity. |
| **P6. File/log-based signals** (heartbeat, wakeup, shutdown files; append-only bulletin board) | Bernstein | Inspectable and crash-tolerant; polling latency. |
| **P7. Runtime socket API** (spawn, read output, wait-for-blocked) | Herdr | Runtime-reported state; agents can drive it. |
| **P8. GitHub Issues / Markdown as durable control plane** | cli-agent-skills, Bernstein tracker pipeline | Human-visible audit trail; offline fallback matters. |
| **P9. Structured handoff record required for success** | cli-agent-skills | Output without matching dispatch ID = failure, not success. |
| **P10. Protocol-based agent adapters** (ACP/A2A/MCP) | Bernstein `core/protocols/`; sage (ACP claim) | Promising; breadth of real-world compatibility unverified. |

**[I] Observation:** The projects that survive contact with real CLIs (adversarial-peers, cli-agent-skills) spend most of their effort on *operational details*: stdin handling, session ID capture, process-group cleanup, quota exhaustion, startup hangs. Any DeleGATE adapter layer should budget for that.

---

## 6. Review, Adjudication, and Result Integration Patterns

| Pattern | Source | Notes |
|---|---|---|
| **R1. Reviewer ≠ author** | claude-delegate-skill; Bernstein `cross_model_verifier` | Cheap defense against self-preference; not proof of independence. |
| **R2. Fresh-context reviewer** | EGM; claude-delegate "goldfish" | Independence is partial (filesystem, memory, project instructions can leak; issue #237). |
| **R3. Parallel dual review on frozen diff** | claude-delegate-skill | Freezing avoids reviewing a moving target. |
| **R4. Contest-or-fix triage with written reason** | claude-delegate-skill; EGM | Forces the orchestrator to justify disagreement; leaves an evidence trail. |
| **R5. Janitor (signals) before reviewer (judgment)** | Bernstein | Deterministic checks gate expensive/biased LLM review. |
| **R6. Risk-tiered gates** | claude-delegate-skill | Human approval only for high-risk paths; policy file itself is high-risk. |
| **R7. Bounded rounds with churn detection** | EGM (cap 5) | Prevents infinite fix/review loops. |
| **R8. Arena/compare on one task** | Parallel Code | Human picks; no automatic adjudication described. |
| **R9. Council voting to consensus** | Claw Orchestrator | Evidence that voting helps is mixed (C12). |
| **R10. Merge queue serializing landings, conflict routing** | Bernstein | Integration is separate from execution. |
| **R11. Single integrator owns the source tree; other workers read-only or propose patches** | cli-agent-skills | Avoids merge conflicts by construction at the cost of parallel writing. |
| **R12. Stale-evidence invalidation by diff hash** | claude-delegate-skill | Prevents "reviewed, then changed". |

**Not found [I]:** a surveyed project that adjudicates *conflicting implementations* of the same task using evidence (tests, static analysis, reviewer agreement weighted by reviewer track record) and records the reasoning as reusable data. Bernstein's "consensus scoring" and "best-of-N delegation" pages exist in its docs index but I did not open them.

---

## 7. Runtime and Workspace Management Patterns

### 7.1 Workspace strategies

| Strategy | Used by | Isolates | Does **not** isolate |
|---|---|---|---|
| **Git worktree per worker** | Bernstein, Claude Code, Parallel Code, Crystal, vibe-kanban, most others | Working files and branch | Ports, databases, Docker daemon, caches, `.git` directory, host filesystem and network. Gitignored state (`.env`, venvs, `node_modules`) is not carried over: https://github.com/anthropics/claude-code/issues/27744 |
| **Branch-per-worker** (same checkout) | ob1 (`agent/<agent>/<taskId>`) combined with worktrees | Commit history | Everything in the working tree |
| **Single workspace, serialized writers** | cli-agent-skills default | Nothing; avoids conflicts by scheduling | Parallel writing |
| **Sparse worktree with size cap** | cli-agent-skills (500 MB) | Disk footprint | Same as worktree |
| **Container per task** | Parallel Code (optional), Bernstein docker backend, OpenHands | Process, filesystem view, optional network | Whatever is mounted/shared |
| **Per-branch machine/VM** | `moo` (hardware-isolated Linux machine per branch): https://github.com/heyito/moo | Database, ports, services | [S] only; unevaluated |
| **Microvm/serverless** | Bernstein `e2b`, `modal` backends | Strong, remote | Network cost; data movement |
| **Worktree pool** | `beaver` (warm caches, file-locked state): https://github.com/cristianelias/beaver | Startup latency | States its own limit: file isolation only |
| **Patch-based integration** | cli-agent-skills (workers return proposed patch; integrator applies) | Writes | Needs a trusted integrator |

### 7.2 Limits of repository-level isolation vs. execution sandboxing

- A worktree is a *view of files*. **[I]** It does not constrain what a process can read or run on the host, which network it can reach, or which refs it can alter in the shared repository.
- Sandbox projects explicitly protect `.git/hooks` and `.git/config` because a worker that can write them can influence later git operations run by humans or other tools (`srt` denies those writes by default: https://code.claude.com/docs/en/sandbox-environments).
- Worktree sharing means conflicts surface late. A GitButler quote in one article notes you can create merge conflicts between worktrees without knowing: https://developer.upsun.com/posts/ai/git-worktrees-for-parallel-ai-coding-agents
- Runtime collisions (ports, shared Postgres, migrations) are the usual real failure: https://dev.to/sahil_kat/how-to-keep-parallel-coding-agents-from-stepping-on-each-other-e5g

### 7.3 Who owns what (synthesis [I], supported by the projects cited)

| Responsibility | Orchestrator (LLM and/or human) | Agent adapter | Runtime | Deterministic execution layer |
|---|---|---|---|---|
| Decompose task, choose roles, triage findings, adjudicate | **Yes** | | | |
| Build the CLI command; flags and version quirks | | **Yes** | | |
| Capture/resume native session ID; parse output; classify errors | | **Yes** | | |
| Capability probe and diagnostics for that agent | | **Yes** (as a contract) | | runs it |
| Start/keep processes, terminals, detach/reattach, report state | | | **Yes** | |
| Create workspaces; apply sandbox/permission profile; fail closed | | | | **Yes** |
| Run gates (tests, lint), secret scan, hashing, timeouts, retries | | | | **Yes** |
| State machine transitions; evidence writes | | | | **Yes** |
| Human approval (out-of-band) | consumes | | | **Yes** (enforces) |

Evidence for this split: claude-delegate-skill and Bernstein put gates, timeouts and transitions in code; adversarial-peers puts CLI quirks in per-agent wrappers; Herdr/tmux own persistence.

---

## 8. Skills, Protocols, and Onboarding Patterns

### 8.1 What the seed projects put inside skills

| Content type | Examples seen | Problem observed |
|---|---|---|
| **Capability facts** (model names, effort ceilings, which agent can write files) | skill-codex model tables; Orch capability table; claude-delegate config model string | They rot. Within skill-codex the README and SKILL.md disagree on the default (C8). |
| **Procedure** (how to call, resume, triage) | adversarial-peers, cli-agent-skills | Long procedural prompts become fragile (33.8 KB orchestrator SKILL.md). |
| **Version-pinned verification notes** | adversarial-peers lists CLI versions it verified against | Healthy pattern: states what was verified and when. |
| **References to a registry/engine** | claude-delegate (engine owns policy); Bernstein skill packs via `load_skill` | Keeps facts in data/code. |

**Answer to the track's question [I]:** Skills should hold **procedure and routing instructions**, plus a **pointer to a registry** for capability facts. Capability facts (flags, versions, supported modes, measured behavior) should live in machine-readable records produced by diagnostics, carrying *CLI version, date and evidence ID*. Skills can be generated from that data. The evidence is the rot found in C8, the pinned-version discipline in adversarial-peers, and Bernstein's `agent_discovery` plus `test-adapter`/`doctor` commands.

### 8.2 Skill discovery and distribution

- Agent Skills standard: folder with SKILL.md (+ scripts, references, assets); progressive disclosure in three stages; originated at Anthropic and opened as a standard: https://agentskills.io/
- Install channels seen: Claude Code plugin marketplace (`/plugin marketplace add …`), Codex plugin marketplace, `npx skills add …`, manual copy. All three seed projects ship one of these.
- A draft third-party spec (`skillrt`) proposes explicit permissions and versioned registry paths. It is a single-source, draft-status proposal: https://docs.rs/crate/skillrt/latest/source/spec/SKILL-SPEC.md
- Versioning in practice: adversarial-peers publishes per-plugin versions (e.g. `codex-peer 1.0.3`) and tells users that editing a marketplace checkout does not update an installed plugin cache, so staleness between "what's in the repo" and "what's loaded" is a real operational hazard.

### 8.3 Onboarding / diagnostics

| Mechanism | Project | Notes |
|---|---|---|
| `delegate doctor` (login, model, git, Python) | claude-delegate-skill | Basic health checks. |
| `bernstein doctor`, `bernstein test-adapter <name>`, `agent_discovery` | Bernstein | Auto-detects CLIs and login status; smoke-tests adapters. |
| Resource readiness gate + availability probe | cli-agent-skills | Non-mutating health/handshake before dispatch. |
| Fresh-start-without-integrations probe | cli-agent-skills | Isolates integration-caused hangs. |
| Opt-in real-CLI protocol tests (native session capture and resume) | cli-agent-skills, adversarial-peers (fake-CLI tests + dated live checks) | Real protocol contract tests exist but consume quota and are opt-in. |
| Host × model test matrix with versions | EGM TESTING.md | Records provenance of each result. |

**Gap [I]:** I found no project that turns diagnostic results into a persistent, queryable *capability registry with provenance and expiry*. Closest are Bernstein's discovery and EGM's test matrix.

---

## 9. Security and Trust-Boundary Analysis

### 9.1 Trust boundaries (diagram, [I])

```
 [User/Human] ──approval (out-of-band)──► [Deterministic layer: policy, sandbox, gates, evidence]
                                             │                    ▲
                                  spawn w/ profile          structured results only
                                             ▼                    │
 [Orchestrator LLM] ◄── untrusted ── [Worker agent in workspace] ──► (network? secrets? repo?)
        ▲                                   │
        └─────── untrusted ◄── [Reviewer / judge agent] ◄── diff + files (untrusted content)
 External inputs entering any LLM context: repo files, issues, READMEs, dependencies, skill text, tool descriptions, peer output
```

### 9.2 Threats and what the ecosystem shows

| # | Threat | Evidence | Notes |
|---|---|---|---|
| T1 | **Permission bypass as default for unattended workers** | cli-agent-skills defaults to skip-permissions/bypass flags: https://github.com/billythekidz/cli-agent-skills. adversarial-peers adds no sandbox restrictions: https://github.com/wywwzjj/adversarial-peers | Safer defaults exist upstream: Codex `workspace-write` with network off is the documented low-risk preset; "full access" is `danger-full-access` plus never-ask: https://developers.openai.com/codex/concepts/sandboxing.md |
| T2 | **Prompt injection from repo/web content into workers** | Lethal trifecta (private data + untrusted content + external communication): https://simonwillison.net/2025/jun/16/the-lethal-trifecta/ | **[I]** Every coding worker has the first leg by default. Roles should deliberately remove a leg: reviewers with no network; implementers with network off or allowlisted; nobody with both secrets and open egress. |
| T3 | **Untrusted worker output flowing into orchestrator, reviewer or judge** | A study of registry-side LLM reviewers shows judge-jailbreak suffixes can be used to evade them: https://arxiv.org/html/2605.11418v1 | **[I]** The same weakness applies to LLM adjudicators. Treat worker output as data; keep gates deterministic. |
| T4 | **Skills as supply chain** | Snyk ToxicSkills: 3,984 skills scanned, 1,467 flawed (36.82%), 13.4% critical (as cited by CSA): https://labs.cloudsecurityalliance.org/research/csa-research-note-skill-md-agent-context-poisoning-20260506/ ; malicious counts conflict (C11) | The attack lives in natural-language SKILL.md, not only scripts. Hidden Unicode instructions are also cited there. |
| T5 | **MCP tool poisoning, rug pulls, shadowing** | OWASP MCP cheat sheet: https://cheatsheetseries.owasp.org/cheatsheets/MCP_Security_Cheat_Sheet | Pin reviewed tool definitions by hash; treat tool annotations as untrusted. |
| T6 | **Secrets sent to external reviewers** | claude-delegate-skill runs a secret scan before review | Its scanner quality is unverified. |
| T7 | **Sandbox that fails open** | Claude Code runs unsandboxed with a warning if the sandbox can't start (by default): https://code.claude.com/docs/en/sandboxing.md | DeleGATE's policy layer should fail closed and log the downgrade. |
| T8 | **Shared `.git` in worktrees** | `srt` denies `.git/hooks` and config writes by default | Repo isolation ≠ execution isolation (§7.2). |
| T9 | **Independence leakage between "fresh" agents** | EGM issue #237 (AGENTS.md reaching reviewers) | Record what each reviewer could see. |
| T10 | **Session confusion** (`--last`) | adversarial-peers warns; skill-codex uses it | Resume only by explicit ID bound to agent identity. |
| T11 | **Human-approval spoofing** | claude-delegate relies on an interactive-console check | **[I]** Heuristic; use an approval channel the worker cannot reach. |
| T12 | **Release/dependency integrity** | EGM releases verifiable by `gh attestation verify`; PyPI shows trusted-publishing provenance for Bernstein releases: https://pypi.org/project/bernstein/3.11.0/ | Prefer pinned, attested artifacts when adopting external code. |

### 9.3 Risk of adopting external code or skills

- **License gaps:** cli-agent-skills shows no license (C14); Herdr's license is contradictory (C1); Claude Squad is AGPL-3.0 (copyleft implications); Superset is ELv2 per a competitor's page (source-available, not open source).
- **Maturity:** several seed projects have 0–15 stars and weeks of history. Popularity is not a signal of safety, and low popularity is not a signal of poor design.
- **Instruction-level code:** a SKILL.md *is* executable behavior. Review it like code.

---

## 10. Analysis Through All Five Lenses

### Lens 1 — Architecture-first

- **Clear boundaries exist in a minority of projects.** claude-delegate separates agent (Claude), engine (code), workers; Bernstein separates scheduler, adapters, janitor, reviewer, sandbox backends; OpenHands separates SDK, tools, workspace, agent-server.
- **Contracts worth studying:** Bernstein `CLIAdapter` (spawn/name; kill returns a reap receipt; capability refusal), adversarial-peers wrapper envelope, cli-agent-skills dispatch contract, OpenHands workspace interface.
- **Policy separation is weak in the seed set:** permission policy is mostly a CLI flag choice inside skills. Bernstein documents a separate policy engine and approval module (unverified in code).
- **Extensibility:** adapter registries (Bernstein entry-points; Emdash/Orca "any CLI" templates) beat hard-wired agent trios (all four seeds).
- **Dependency management:** stdlib-only engines (claude-delegate, supervisor in cli-agent-skills, a dependency-free Node runtime) lower supply-chain surface compared with Bernstein's FastAPI/server stack.
- **Evidence store:** present as file-based `.sdd/` (Bernstein), `.orchestrator/` (cli-agent-skills), JSONL event logs (ob1), event-sourced state (OpenHands). No project shows evidence designed for *cross-run learning* with exploration.

### Lens 2 — Implementation-first

- **Practical complexity ranking [I]:** skill-codex (copy a folder) < adversarial-peers (plugin + Python 3) < claude-delegate-skill (clone + `pip install -e` + three logged-in CLIs) < cli-agent-skills (npx skills + optional supervisor + tmux/pywinpty for agy) < Bernstein (pip/pipx + task server + many options).
- **Concrete implementation lessons:**
  - `codex exec` hangs unless stdin is closed; killing it early yields an empty result without error (skill-codex).
  - Capture session IDs from structured output (`thread.started.thread_id`, `session_id`, `conversation_id`) rather than relying on "latest" (adversarial-peers).
  - Process-group cleanup and signal handling matter more than they seem (adversarial-peers tests).
  - Startup hangs from MCP/plugin integrations need a probe that disables them (cli-agent-skills).
  - Windows differs: cp1252 pipes, `NUL` reporting as a terminal, PTY needs pywinpty (claude-delegate, cli-agent-skills).
  - Real-CLI end-to-end runs found five bugs that 120+ fake-CLI unit tests missed (claude-delegate **[SR]**). Plausible and consistent with adversarial-peers' dated live checks.
- **Maintenance cadence mismatch:** agent CLIs update weekly; projects pin "verified on vX.Y.Z" and say to consult `--help` for others. Tested-version tables (Claw Orchestrator, adversarial-peers) are an honest pattern.

### Lens 3 — Security-first

See §9. Summary: the ecosystem defaults to **speed over containment**; the best practices exist at the vendor-sandbox layer (Codex, Claude Code, `srt`) but are rarely enforced by delegation wrappers. The lethal-trifecta lens suggests designing *roles* so that no single worker holds all three legs, which is stricter than any surveyed project's practice.

### Lens 4 — Evaluation-first

- **How projects measure agents:** mostly they don't. Observed: metrics counts per reviewer (claude-delegate), token/cost/z-score anomaly tracking (Bernstein), arena comparison for humans (Parallel Code), host×model test matrices (EGM). I found no longitudinal capability scoring.
- **Benchmark validity:**
  - OpenAI stopped reporting SWE-bench Verified in Feb 2026, citing contamination and flawed tests (it audited a 27.6% subset and found at least 59.4% of those problems flawed): https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/. It then estimated ~30% of SWE-bench Pro tasks are broken and retracted its recommendation: https://openai.com/index/separating-signal-from-noise-coding-evaluations. *OpenAI is an interested party; independent work reaches similar conclusions about test quality:* https://arxiv.org/pdf/2608.09802. A community "SWE-Bench Pro Verified" (731 instances) exists: https://arxiv.org/html/2609.08149
  - **Implication:** public benchmark rankings should not populate DeleGATE's capability registry. Repo-local tasks with deterministic checks are the defensible evidence.
- **LLM judge reliability:**
  - Self-preference is documented, and one study found stronger models showed more *harmful* self-preference when they erred (https://arxiv.org/html/2504.03846v3). Another across 20 LLMs found low self-preference bias is often uncorrelated or negatively correlated with capability, and reported a structured evaluation cut it ~31.5% (https://arxiv.org/abs/2604.22891).
  - Code-judge scores are highly sensitive to prompt wording even with unchanged code: https://arxiv.org/abs/2604.16790.
  - A coding-agent trajectory-review study used order-swap tests and fixed the judge model, while noting self-favoring flips in close comparisons: https://arxiv.org/pdf/2607.06624
  - **Implication:** use deterministic checks first; blind reviewers to authorship; randomize presentation order; rotate judges; record judge identity and prompt version as evidence; keep humans for high-risk calls.
- **Is multi-agent worth it?** Mixed (C12). MAST reports 14 failure modes in three categories (specification, inter-agent misalignment, verification) from traces of seven frameworks and argues many failures are structural: https://arxiv.org/abs/2503.13657. "Verification" being a failure category matters directly for a review-centric design. *Counter-evidence:* a small study found heterogeneous teams with judge selection beat single models, while homogeneous synthesis lost. Treat as a hypothesis, not a result.
- **Reproducibility:** Bernstein's determinism claim covers scheduling/task graph, not model outputs. EGM and adversarial-peers log versions of host/model/CLI, which is the more honest reproducibility practice.
- **Fairness hazards [I] in comparing agents:** different default models/effort per agent, different sandbox/network permissions, different context-file leakage, quota-induced `unavailable` outcomes counted as failures, and judge self-preference. claude-delegate's separation of `unavailable` from `not_run` is a good start.
- **Avoiding lock-in on early winners:** the only relevant mechanisms I saw are cascade routing with escalation (Bernstein) and task-scoped fallback cursors (cli-agent-skills). Bernstein also documents lessons that decay by confidence over time (listed in its module table). None is an explicit exploration policy.

### Lens 5 — Critical / Systems-first

- **Hidden complexity:** Bernstein's docs show a very large surface (dozens of sub-packages, compliance, federation, cloud bridges) for one maintainer. **[I]** That is a maintenance and security-review liability for any adopter.
- **Prompt-as-program fragility:** a 623-line SKILL.md encodes a distributed system's state machine in natural language; correctness depends on the model's compliance.
- **Churn:** the GUI-workbench category is volatile (Crystal, vibe-kanban, reports of others). Building on a product rather than a contract is risky.
- **Cost:** multi-agent runs consume far more tokens; sources mention heavy spend (Gas Town secondary reports; "Agent Teams cost" warnings in a dispatch tool: https://github.com/win4r/claude-code-dispatch).
- **Worktree gaps:** per-worktree installs, ports, and databases are the day-to-day failure source, not git itself.
- **Quota as a first-class failure:** claude-delegate and cli-agent-skills both document quota exhaustion mid-task.
- **Fragile assumptions:** terminal-output heuristics for state (Herdr), PTY follow-up injection (agy), "fresh context" meaning independence (EGM), interactive-console approval (claude-delegate).
- **Attractive but low-value [I]:** council voting to consensus; signed audit chains before there is anything to audit; kanban boards (vibe-kanban's own community discussion suggests dropping project management in favor of MCP-connected tools: https://github.com/BloopAI/vibe-kanban/discussions/3424); many-agent swarms without measured benefit.
- **Skills that cannot be tested:** offline "contract" tests of prompt documents verify wording, not behavior.

---

## 11. Comparative Matrix

Legend: ● strong evidence, ◐ partial/claimed, ○ not seen/no. Columns summarize what I could verify from docs, not code.

| Project | Class | License | Maint. evidence | Agents | Dynamic roles | Multi-instance | Review/adjudication | Isolation | Permission posture | Capability registry | Evidence quality |
|---|---|---|---|---|---|---|---|---|---|---|---|
| claude-delegate-skill | Skill+engine | MIT | New (32 commits) | Claude lead; Codex, Gemini | ○ (fixed) | ◐ (worktrees) | ● risk-tiered, diff-hash | optional worktree | sandboxed Codex; human approve (heuristic) | ○ | [P] README only |
| cli-agent-skills | Skills+supervisor | **none visible** | New (18 commits) | Claude, Codex, agy | ◐ routing by task type | ◐ read-only parallel | ◐ handoff evidence | current ws default; sparse worktree opt-in | **bypass flags default** | ○ (tables in prose) | [P] README+SKILL.md |
| skill-codex | Skill | MIT | ~1.5k★, 62 commits | Codex only | ○ | ○ | ○ (critical-eval rule) | n/a | read-only default; asks before escalating | ○ (hardcoded models) | [P] |
| adversarial-peers | Plugins | Apache-2.0 | 15★, dated live checks | Codex, Claude, agy | ○ | ○ | ◐ adversarial review | none added | **no restrictions added** | ○ | [P] |
| EGM | Plugin | Apache-2.0 | releases 0.1→0.2 | Claude, Codex, agy, others | ◐ personas | ● parallel reviewers | ● contest/fix loop | n/a (docs) | host-defined | ○ | [S] |
| Bernstein | Platform | Apache-2.0 | active, solo | 40+ adapters (12 earlier) | ◐ router | ● | ● janitor+reviewer+cross-model | worktree/docker/e2b/modal | approval gates, credential scoping (docs) | ◐ discovery | [P docs] code not inspected |
| Herdr | Runtime | **conflicting (C1)** | active | many (some untested) | n/a | n/a | n/a | terminal persistence only | n/a | ◐ detection | [S/2nd] |
| Claude Code agent teams | Vendor | proprietary | experimental | Claude only | ◐ | ● | ◐ peer challenge | worktree opt | OS sandbox available | ○ | [S] |
| OpenHands SDK | SDK | MIT | active | model-agnostic (own agent) | ○ | ◐ | ○ | workspace abstraction (Docker/remote) | opt-in sandbox | ○ | [S] paper |
| Gas Town | Platform | unknown | active (2nd) | Claude-centric | ● roles | ● 20–30 | ◐ | worktrees/tmux | unknown | ○ | [2nd] |
| vibe-kanban | Workbench | Apache-2.0 | sunsetting | 10+ | ○ | ● | ○ (human) | worktree | n/a | ○ | [2nd] |
| Crystal/Nimbalyst | Workbench | MIT / unclear (C5) | deprecated / new | Claude, Codex | ○ | ● | ○ (human) | worktree | n/a | ○ | [2nd] |
| Parallel Code | Workbench | unknown | active (2nd) | 5 vendors | ○ | ● | ◐ arena (human) | worktree + optional Docker | n/a | ○ | [S] |

---

## 12. Useful Patterns for DeleGATE

Each item: *pattern — evidence — why it helps — caveat.* None implies adopting a project.

1. **Deterministic core, LLM at the edges** — claude-delegate, Bernstein ADR-006 — reproducible control flow and testable transitions. *Caveat:* no re-planning without an explicit LLM call.
2. **Evidence bound to artifact hash with staleness** — claude-delegate — prevents "reviewed then changed." *Caveat:* define the artifact (diff, tree, test set).
3. **Policy files are themselves high-risk** — claude-delegate — blocks agents from loosening their own gates.
4. **Reviewer ≠ author, recorded as data** — claude-delegate; Bernstein cross-model — and record *what the reviewer could see* (EGM lesson) rather than assuming independence.
5. **Janitor-before-judge** — Bernstein — deterministic checks first, LLM review second; also reduces judge exposure to junk.
6. **Uniform adapter envelope** (answer, session ID, details path, exit-code taxonomy) — adversarial-peers.
7. **Explicit session identity, never "latest"; verify before sending** — adversarial-peers, cli-agent-skills.
8. **Typed dispatch contract; missing handoff = failure** — cli-agent-skills.
9. **Readiness gate with no silent fallback; task-scoped fallback cursor** — cli-agent-skills — avoids sticky defaults, which maps to the "no permanent lock-in" goal.
10. **Progress-hash timeouts and startup-probe with integrations stripped** — cli-agent-skills.
11. **Separate `unavailable`/`not_run` from failure in metrics** — claude-delegate — keeps quota outages from polluting capability scores.
12. **Runtime-reported agent state and a wait-for-blocked primitive** — Herdr — but never as sole completion evidence.
13. **Workspace as a pluggable interface** (local/container/remote) — OpenHands, Bernstein sandbox backends.
14. **Event-sourced evidence log** — OpenHands; Bernstein JSONL/WAL — enables replay and later analysis.
15. **Offline-capable control plane in plain files** — cli-agent-skills `.orchestrator/`, Bernstein `.sdd/`.
16. **Fail closed when independence or sandbox can't be established** — EGM; contrast with Claude Code's fail-open default.
17. **Role-based removal of one "lethal trifecta" leg** — Willison framing; [I] apply per role.
18. **Record tool/CLI versions with every observation; tested-version tables** — adversarial-peers, EGM, Claw Orchestrator.
19. **Pin and hash external skills/tool definitions; verify release attestations** — OWASP MCP guidance; EGM attestation instructions.
20. **Deterministic, repo-local tasks as the source of capability evidence** — implied by benchmark audits.
21. **Bounded review rounds with churn detection** — EGM.
22. **Per-task runtime isolation (ports, DB names, env)** — workz/beaver/moo concerns; at least reserve ports and DB names per worker.

---

## 13. Patterns That Should Probably Be Avoided

1. **Bypass-permissions as the default for unattended workers** (cli-agent-skills; `brgr`).
2. **Review/read-only roles enforced only by prompt** (adversarial-peers wrappers add no restrictions).
3. **Capability facts embedded in prose skills** (C8; Orch's capability table).
4. **`resume --last`** in concurrent systems (skill-codex vs adversarial-peers' warning).
5. **Suppressing stderr by default** (skill-codex) — hides the exact diagnostics needed for onboarding and failure analysis.
6. **Single-source judging by one LLM family with no controls** (self-preference, prompt sensitivity).
7. **Consensus voting among homogeneous agents** as an automatic adjudicator (C12; MAST).
8. **Console-detection as human-approval security** (claude-delegate) — fine as a speed bump, not a boundary.
9. **Treating worktrees as security isolation.**
10. **Prompt-only state machines of hundreds of conditional rules** (623-line SKILL.md).
11. **Building on a UI product's internals** (volatile category).
12. **Installing public skills without review** (T4).
13. **Public benchmark scores as registry facts.**
14. **Heuristic terminal parsing as the sole "done" signal.**
15. **Heavy governance machinery before there is data to govern** (Bernstein-scale compliance/federation features) — **[I]**; defer until needed.
16. **Fail-open sandboxes.**

---

## 14. Architectural Options and Trade-offs

| Option | Description | Strengths | Weaknesses | Evidence |
|---|---|---|---|---|
| **A. Skill-only** | SKILL.md + wrapper scripts per agent, orchestrated by the host LLM | Fastest start; no daemon | Policy and evidence live in prose; weakest security; hard to test | skill-codex, adversarial-peers |
| **B. Engine + thin skills** | Small deterministic CLI (state machine, gates, evidence, policy) with skills as a front | Testable, replaceable orchestrator, enforceable gates | Engine must be maintained; still needs adapters | claude-delegate, Bernstein (heavier) |
| **C. Runtime-centric** | Use a runtime (Herdr/tmux) as the control surface; orchestrator is an agent driving its API | Reuses persistence and visibility; agents can self-orchestrate | Couples policy to runtime; state heuristics; license question | Herdr, Gas Town |
| **D. Protocol-first** | Adapters speak ACP/A2A/MCP; registry holds Agent-Card-like entries | Interop, less per-CLI glue where supported | Unverified fit for headless multi-instance delegation; adapters still needed for non-native agents | ACP/A2A docs |
| **E. Adopt a platform** | Build on Bernstein or similar | Fastest breadth | Imports architecture and maintenance surface; conflicts with independence goal; needs full license/security review | Bernstein docs |

**Tentative lean (labeled [I], for comparison with other researchers' reports):** B as the spine, with adapters as a contract (A's wrapper envelope), runtimes as swappable (C), and protocol adapters (D) added where an agent speaks them natively. Reasons: the strongest evidence in this survey supports deterministic enforcement and evidence binding; the weakest evidence supports putting policy in prompts.

---

## 15. Open Questions Requiring Direct Validation

1. **License facts:** Herdr (C1), cli-agent-skills (C14), Nimbalyst (C5), Gas Town, Parallel Code, Claw Orchestrator.
2. **claude-delegate-skill SECURITY.md and SKILL.md** (not reviewed): threat model, secret-scan coverage, exact rules.
3. **Source-level checks** of Bernstein's adapter contract, FSM, janitor, approval, credential scoping; do the docs match code?
4. **Does ACP fit headless, multi-instance delegation?** Which agents expose it natively vs through adapters, and how permission requests are modeled.
5. **How independent is a "fresh" reviewer** in each target agent? Reproduce EGM issue #237 style leakage for each agent DeleGATE will onboard.
6. **Is `approve`-style human confirmation robust** against an agent with a shell (PTY allocation)?
7. **Quota/rate-limit semantics per agent**, and how to separate them from capability failures in evidence.
8. **Sandbox availability per agent/OS** (Codex Seatbelt/Landlock, Claude bubblewrap, native Windows gaps) and the fail-open/fail-closed behavior of each.
9. **Maintenance status** of Claude Squad, vibe-kanban (tags vs npm), Orca, Conductor, Nimbalyst (C3–C7).
10. **Whether Claude Code's `.worktreeinclude` and worktree hooks exist as claimed** (C13).
11. **Empirical value of multiple instances / role diversity** for DeleGATE's own task mix (C12); requires a local experiment, not literature.
12. **Judge protocol design:** blinding, order randomization, judge rotation; measure bias on DeleGATE's own tasks.
13. **Skill scanning:** which static/semantic scanners (Snyk and academic tools) are usable offline, and what they miss.
14. **Is there an existing project** with a persistent capability registry and exploration policy that my search missed? (Not found; search was bounded.)
15. **Gas Town repo ownership/location** (`steveyegge` vs `gastownhall`).

---

## 16. Sources and References

### Seed repositories
- https://github.com/taherfarg/claude-delegate-skill
- https://github.com/billythekidz/cli-agent-skills
- https://github.com/billythekidz/cli-agent-skills/blob/main/skills/orchestrator-cli/SKILL.md
- https://github.com/skills-directory/skill-codex
- https://github.com/skills-directory/skill-codex/blob/main/plugins/skill-codex/skills/codex/SKILL.md
- https://github.com/wywwzjj/adversarial-peers

### Adjacent skills, orchestrators, runtimes
- https://github.com/google/elephant-goldfish-model (README, release v0.2.0: https://github.com/google/elephant-goldfish-model/releases/tag/v0.2.0 ; harnesses: https://raw.githubusercontent.com/google/elephant-goldfish-model/HEAD/docs/harnesses.md ; testing: https://raw.githubusercontent.com/google/elephant-goldfish-model/main/TESTING.md ; review loop: https://raw.githubusercontent.com/google/elephant-goldfish-model/main/skills/egm-review-loop/SKILL.md ; Codex notes: https://raw.githubusercontent.com/google/elephant-goldfish-model/main/docs/codex.md)
- Bernstein: https://pypi.org/project/bernstein/ ; https://pypi.org/project/bernstein/1.4.11/ ; https://pypi.org/project/bernstein/3.11.0/ ; https://pypi.org/project/bernstein/3.14.159/ ; https://bernstein.readthedocs.io/en/latest/architecture/ARCHITECTURE/ ; https://bernstein.readthedocs.io/en/latest/decisions/006-no-embedded-llm/ ; https://bernstein.readthedocs.io/en/latest/reference/KNOWN_LIMITATIONS/ ; https://bernstein.readthedocs.io/en/latest/blog/zero-llm-coordination/ ; https://bernstein.readthedocs.io/en/latest/reference/competitive-matrix/ ; https://github.com/hesreallyhim/awesome-claude-code/issues/1653
- Herdr: https://www.thoughtworks.com/radar/tools/herdr ; https://github.com/fullerzz/herdr ; https://github.com/ayamir/herdr ; https://github.com/nsega/herdr ; https://docsearch.algolia.com/mcp/docs/repo/ogulcancelik/herdr
- Curated list: https://github.com/bradAGI/awesome-cli-coding-agents
- Parallel Code: https://github.com/johannesjo/parallel-code
- Claw Orchestrator: https://github.com/Enderfga/claw-orchestrator/wiki
- Orch: https://github.com/manikDH/coding_agent_orchestrator
- ob1: https://github.com/Sanchay-T/cli-agent
- orc: https://github.com/pietropasotti/orc
- codeagent-wrapper: https://smithery.ai/skills/cexll/codeagent
- multi-agent-orchestrator-skill: https://github.com/hyw007726/multi-agent-orchestrator-skill
- Claude Squad: https://awesome.ecosyste.ms/projects/github.com%2Fsmtg-ai%2Fclaude-squad ; https://www.sourcepulse.org/projects/2338008 ; https://aur.archlinux.org/packages/claude-squad-bin
- vibe-kanban: https://github.com/BloopAI/vibe-kanban ; https://github.com/BloopAI/vibe-kanban/discussions/3424 ; https://www.agentastic.dev/alternatives/vibe-kanban ; https://paradev.com/compare/vibe-kanban-alternative ; https://sessionboxer.talayolabs.com/blog/vibe-kanban-alternative/
- Crystal/Nimbalyst/Conductor/others: https://github.com/stravu/crystal ; https://rywalker.com/research/nimbalyst ; https://rywalker.com/research/mac-coding-agent-apps ; https://agentsroom.dev/blog/best-multi-agent-coding-tools ; https://hashnode.com/blog/conductor-alternatives ; https://aq.dev/alternatives/vibe-kanban/ ; https://superset.sh/compare/emdash-alternative
- Gas Town: https://maggieappleton.com/gastown ; https://thenewstack.io/?p=22823710 ; https://docsearch.algolia.com/mcp/docs/repo/gastownhall/gastown
- Claude Code: https://code.claude.com/docs/en/agent-teams ; https://code.claude.com/docs/fr/worktrees.md ; https://code.claude.com/docs/en/sandboxing.md ; https://code.claude.com/docs/en/sandbox-environments ; https://github.com/anthropics/claude-code/issues/27744 ; https://github.com/anthropic-experimental/sandbox-runtime ; https://github.com/win4r/claude-code-dispatch
- Codex sandbox: https://developers.openai.com/codex/concepts/sandboxing.md ; https://developers.openai.com/codex/agent-approvals-security.md
- OpenHands: https://arxiv.org/html/2511.03690v2 ; https://docs.openhands.dev/sdk/guides/agent-server/overview
- LangGraph/Temporal: https://docs.langchain.com/oss/langgraph/checkpointers ; https://docs.langchain.com/oss/python/langgraph/human-in-the-loop ; https://temporal.io/blog/durable-flexible-multi-agent-systems
- Worktree helpers and problems: https://github.com/cristianelias/beaver ; https://github.com/heyito/moo ; https://docs.rs/crate/workz/latest/source/README.md ; https://raw.githubusercontent.com/rohansx/workz/v0.11.0/V2.md ; https://developer.upsun.com/posts/ai/git-worktrees-for-parallel-ai-coding-agents ; https://dev.to/sahil_kat/how-to-keep-parallel-coding-agents-from-stepping-on-each-other-e5g

### Protocols and standards
- MCP security: https://modelcontextprotocol.io/docs/latest/tutorials/security/security_best_practices ; https://cheatsheetseries.owasp.org/cheatsheets/MCP_Security_Cheat_Sheet
- ACP: https://zed.dev/acp ; https://www.theregister.com/2025/08/28/google_zed_acp/ ; https://agentic-ai.readthedocs.io/en/latest/Standards/agent-client-protocol/
- A2A: https://www.linuxfoundation.org/press/a2a-protocol-surpasses-150-organizations-lands-in-major-cloud-platforms-and-sees-enterprise-production-use-in-first-year ; https://developers.googleblog.com/en/google-cloud-donates-a2a-to-linux-foundation/ ; https://arxiv.org/pdf/2507.10644
- Agent Skills: https://agentskills.io/ ; https://github.com/agentskills/agentskills ; https://docs.rs/crate/skillrt/latest/source/spec/SKILL-SPEC.md

### Security literature
- https://simonwillison.net/2025/jun/16/the-lethal-trifecta/
- https://arxiv.org/html/2605.11418v1 (SKILL.md semantic supply-chain attacks)
- https://labs.cloudsecurityalliance.org/research/csa-research-note-skill-md-agent-context-poisoning-20260506/
- https://arxiv.org/pdf/2604.06550 (SkillSieve; cites Koi and Snyk reports)

### Evaluation literature
- MAST: https://arxiv.org/abs/2503.13657
- Multi-agent debate: https://arxiv.org/pdf/2502.08788 ; https://arxiv.org/html/2509.05396v2 ; https://arxiv.org/html/2603.20324v1 ; https://aclanthology.org/2026.acl-srw.1.pdf ; https://www.alphaxiv.org/abs/2608.00685.md
- LLM judge bias: https://arxiv.org/html/2504.03846v3 ; https://arxiv.org/abs/2604.22891 ; https://arxiv.org/abs/2604.16790 ; https://arxiv.org/pdf/2607.06624
- Benchmarks: https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/ ; https://openai.com/index/separating-signal-from-noise-coding-evaluations ; https://arxiv.org/html/2509.16941v2 ; https://arxiv.org/pdf/2608.09802 ; https://arxiv.org/html/2609.08149

---

*End of agent-01 report. No Phase 2 work was started. No repository files were modified.*
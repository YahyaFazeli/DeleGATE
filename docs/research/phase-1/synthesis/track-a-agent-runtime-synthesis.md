# Track A Synthesis — Agent & Runtime Ecosystem

| | |
|---|---|
| **Status** | Track A synthesis for Phase 1 review |
| **Date** | 2026-12-08 (synthesis date; source reports researched 2026-12-06/07) |
| **Scope** | Synthesis and evidence audit of the Track A external research reports; input to the Phase 1 research report. Research and documentation only — no implementation, no tool installation, no configuration changes. |
| **Inputs** | `docs/research/phase-1/external/track-a-agent-runtime/` — see §2 for the inspected inventory (8 of the 11 expected reports were present and inspected; 3 were absent from the provided material) |
| **Companion docs** | `docs/charter.md` (authoritative), `docs/decision-register.md` (referenced, not modified) |
| **Evidence labels** | **Verified** · **Corroborated** · **Declared** · **Observed** · **Inferred** · **Unknown** · **Contradicted** — used as defined in the research brief; this synthesis adds its own synthesis-level label where it differs from a source report's label. |
| **Out of scope** | Choosing a winner; fixing agent roles; making D-decisions; editing the charter, register, or any source report; any code or configuration. |

**How to read this report.** Every material factual claim carries either a traceable source (report name + section, or a URL verified during synthesis), or an explicit evidence label. The synthesis-level labels used throughout:

- **[Verified]** — supported by primary evidence opened during this synthesis (official docs, repository state, release metadata) on 2026-12-08, or by a reproducible artifact quoted verbatim from an authoritative source in the reports (e.g., source-verified claims in `zed.md` marked [RO]).
- **[Corroborated]** — supported by multiple reports whose sourcing is meaningfully independent (checked for circularity in §7.2).
- **[Declared]** — stated by a vendor/project or a research report, not independently verified.
- **[Observed]** — reported as actual behavior, with the environment/conditions identified.
- **[Inferred]** — this synthesis's own reasoning from the evidence; always challengeable.
- **[Unknown]** — insufficient evidence; deliberately not filled in.
- **[Contradicted]** — materially conflicting evidence exists; conflict is stated, not silently resolved.

---

## 1. Executive Summary

### 1.1 Most important findings

1. **The agent/runtime/isolation three-way separation is not a design preference; it is forced by the evidence.** Every report independently converged on the same layering: an *agent adapter* (invocation, output protocol, session semantics, model/effort selection, permission vocabulary), a *runtime adapter* (process hosting, I/O, lifecycle, cancellation), and — critically — a third *isolation boundary* that is provided by neither the agent nor the terminal runtime. Charter §5 already separates agent and runtime adapters; Track A adds the evidence for why the isolation concern must remain a distinct, externally enforced layer. **[Corroborated — all eight reports]**

2. **No surveyed agent natively enforces a complete T0/T1 execution sandbox.** The strongest agent-native mechanisms are partial and scoped:
   - Codex CLI: OS-enforced sandbox around model-generated commands (bubblewrap-default on Linux as of the current `main`, Seatbelt on macOS, restricted-token service on Windows), network off by default in `workspace-write` — but **the entire host filesystem remains readable**; there is no read-deny list. **[Verified — source-verified in `zed.md` [RO]; Declared docs in `minimax.md`]**
   - Claude Code: OS-enforced sandbox covers **Bash/PowerShell/Monitor commands only**; built-in file tools, MCP servers, hooks, and mods run outside it; the sandbox is off by default and **fails open** unless `sandbox.failIfUnavailable: true`; a documented "unsandboxed retry" escape hatch exists unless `allowUnsandboxedCommands: false`. **[Verified — official docs quoted in `zed.md`, `vibe.md`, `gemini.md`, `minimax.md`]**
   - Gemini CLI: opt-in container/Seatbelt/gVisor backends, **disabled by default**; docs-vs-source contradiction on whether `--yolo` auto-enables the sandbox (source inspection says it does not). **[Verified for the flag surface; Contradicted→resolved on the `--yolo` behavior per `gemini.md` [EXT-VER]]**
   - Copilot CLI: an opt-in **local sandbox (bubblewrap + slirp4netns on Linux)** exists in official documentation — this contradicts two reports that found "no sandbox documented"; treat the sandbox as real but opt-in and unvalidated on WSL2. **[Verified — official GitHub docs located during synthesis; Contradicted with `vibe.md`/`minimax.md`]**
   - Antigravity CLI: `--sandbox` documented; reported to **silently no-op if the platform sandbox is unavailable** (v1.4.4+) rather than fail closed. **[Declared — `antigravity.google` docs; Observed — `gemini.md` citing docs/forum]**
   - OpenCode and most of the long tail: **no OS-level sandbox at all**; permission rules are application policy that the agent's own `bash` tool bypasses (maintainer-confirmed). **[Verified — `gemini.md` citing maintainer confirmation in `anomalyco/opencode#2242`]**

   Conclusion for DeleGATE: per charter §9.2, T0/T1 unattended verification requires an external, fail-closed boundary; agent-native sandboxes are defense-in-depth, never the boundary. No configuration should be classified "verified for unattended T0/T1" on the strength of vendor permission-mode labels. **[Corroborated + charter-consistent]**

3. **Headless invocation has converged; exit codes and completion have not.** All six primary candidates document a non-interactive mode with machine-readable output (`claude -p`, `codex exec`, `agy -p`, `gemini -p`, `copilot -p`, `opencode run`). But "the process exited 0" is not a success signal anywhere:
   - Antigravity headless **soft-denies** unobtainable approvals: the run continues and **exits 0** with a stderr notice. **[Verified — official headless docs as quoted in `chatgpt.md`, `claude.md`, `zed.md`, `vibe.md`]**
   - Codex `exec` exit 0 does not mean the task succeeded: exit codes are turn-level; a failing command executed by the agent inside a successful turn does not fail the process (community issue #15536). **[Verified at source level in `zed.md`; Observed — issue report]**
   - Claude Code since v2.1.302 denies unapproved calls in print mode and surfaces them in `permission_denials`; denials must be parsed, not inferred from exit status. **[Declared — official docs; consistent across four reports]**
   - The only CLI documented to turn "approval needed" into a *failure signal* is Amp (`-x` exits 1). **[Declared — `vibe.md`, ampcode.com]**

4. **Model identity and effort are the weakest evidence columns across the whole matrix** — directly relevant to charter R-05 and the configuration fingerprint (§4, §6). Aliases drift by release and by provider (Claude Code documents its alias-resolution history); Codex `exec` JSONL events do not report the model at all (reroutes appear only as an `error` item); Antigravity reports the model in `init` **only when explicitly overridden**; Gemini CLI's non-streaming JSON omits the model (stream-json `init`/`stats.models` carry it); two silent-downgrade mechanisms are documented for Claude Code (fallback chains; content-based safety fallback that continues the session on the fallback model), and one silent effort-precedence bug is on record for Codex (#28113). The registry must store requested **and** observed identity, and treat mismatch as a staleness event. **[Corroborated]**

5. **Herdr is a credible runtime, not a boundary — and it is three products, not one.** `herdr` (TUI, v0.9.5), `herdr-core` (`hc`, the headless server with OpenRPC + the OSC 7501 status protocol), and the Herdr app run **separate, non-shared servers**. Detection in the TUI is heuristic (screen-bottom parsing with per-agent manifests, idle fallback documented as unsafe for automation); herdr-core is protocol-driven ("draws nothing, guesses nothing"). Its own security documentation states it "is not a sandbox or a permission broker" and that same-account processes are inside the trust boundary. **License resolved during synthesis: Apache-2.0** for `herdr`, `herdr-core`, `herdr-app` — `claude.md`'s AGPL-3.0 claim reflects pre-switch mirrors/forks and is outdated. **[Verified — GitHub license + org repositories checked 2026-12-08; Contradicted→resolved against `claude.md`]**

6. **Provider-side allowance is the real concurrency ceiling.** All primary agents authenticate a *human account* whose allowance is shared by every worker DeleGATE spawns: Claude per-seat 5-hour + weekly windows; Codex a shared ChatGPT allowance; Antigravity 5-hour (Pro/Ultra) or weekly (free) rolling pools; Gemini documented per-user daily caps (250–2,000 by tier); Copilot AI credits/premium-request multipliers. One anecdotal report documents 429s with only 4–5 parallel child agents on a ChatGPT Pro account. Concurrency must be budgeted as a per-provider resource, discovered at runtime, never assumed. **[Declared for quota structures; Observed for the 429 incident (single reporter)]**

7. **Authentication is a first-class architecture constraint, not a detail.** Interactive OAuth, cached credentials, browser-only first logins, one-year CI tokens, API-key-vs-subscription feature splits (Claude `--bare` never reads OAuth; Codex catalog/limits differ by auth mode; Antigravity CLI OAuth vs SDK API-key split; Gemini CLI consumer OAuth ended 2026-06-18), and Anthropic's January 2026 enforcement against third-party OAuth-token harnesses all shape which configurations are legal and reliable for unattended use. Terms of service for orchestrating subscription-authenticated CLIs are only partially documented (one Google staff forum statement; no primary ToS text was captured by any report) — this remains an open legal input (Q-05, R-04). **[Corroborated for the technical facts; Unknown for the formal ToS position]**

8. **CLI volatility is extreme and empirically demonstrated, validating R-01.** Concrete churn inside the reports' own window: Codex removed `--full-auto` (v0.147.0), retired the `untrusted` approval policy, renamed JSONL events from underscore to dotted form, and switched the Linux sandbox default from Landlock to bubblewrap; Claude Code changed the `-p` default permission mode (v2.1.302) and added a new exit-1 condition (v2.1.337) in patch releases, with **no documented stability or deprecation policy**; Gemini CLI deprecated `--yolo` and `--allowed-tools`; Claude Code's transcript format is explicitly internal and unstable. Any adapter must pin versions, preflight `--version`/`--help`, and re-run smoke tests on fingerprint change. **[Verified — zed.md source-verified; Corroborated elsewhere]**

9. **An emerging standard is worth tracking but not betting on:** ACP (Agent Client Protocol) natively implemented by OpenCode, Gemini CLI (the first ACP agent), Antigravity CLI (`agy acp`), Cline, and Goose; via adapters for Claude Code and Codex. Its `session/request_permission` method is the only protocol surface that moves the permission decision into the orchestrator's process — architecturally exactly what DeleGATE's policy enforcement needs. Gaps exist (e.g., Gemini's ACP usage metadata, #29389) and ACP standardizes nothing about sandboxing. The CLI-native equivalents worth standardizing on first: Claude Code `--permission-prompt-tool` / PermissionRequest hooks, which already externalize approval decisions. **[Corroborated; ACP coverage verified for OpenCode/Gemini/Antigravity during synthesis]**

10. **The "capability is a tuple, not an agent" principle is the single most reusable finding.** The same binary behaves differently by account tier (Antigravity `auto` unavailable on business/enterprise accounts), auth mode, OS (Claude sandbox unsandboxed on native Windows; Gemini Windows sandbox has persistent side effects), kernel (bubblewrap/Landlock/userns under WSL2), runtime (OpenCode's shared server changes concurrency semantics), and extension set (hooks/MCP run unsandboxed). Charter §4's configuration fingerprint is not bureaucracy; it is the unit of evidence this research says must exist. **[Corroborated]**

### 1.2 Strongest candidates and why (validation order, not winners)

Charter G4/N3 and the brief forbid role-pinning and leaderboard selection. The ordering below is an evidence-weighted validation queue; every entry carries disqualifying conditions to be tested, not assumed.

| Rank | Candidate | Why it leads the validation queue | Conditions that would demote it |
|---|---|---|---|
| 1 | **Codex CLI (`codex exec`)** | Strongest documented unattended story: OS sandbox retained with `approval_policy = never`; native `--output-schema`; JSONL event stream; resume/fork/queue; `--ephemeral`; open-source, source-verifiable | JSONL schema churn proves unmanageable; sandbox cannot be made to work on the target WSL2 kernel; host-read exposure proves exploitable in practice |
| 2 | **Claude Code (`claude -p`)** | Richest headless/sandbox/permission surface; `--bare`, `--restricted`, `--json-schema`, budget caps, OTel; already the project's reference orchestrator; SDK with programmatic approval (`canUseTool`) | Sandbox retry escape hatch cannot be closed in practice; bare-mode semantics shift again; subscription-OAuth constraints block unattended use |
| 3 | **Antigravity CLI (`agy -p`)** | Best-documented headless event protocol; the only CLI-level schema-enforced output (`--json-schema`); status enum + thinking-token telemetry; native ACP | Headless approval semantics hang or mis-report; `--sandbox` cannot be verified fail-closed; OAuth-only auth path; account-tier gating of `auto` mode |
| 4 | **OpenCode (`opencode run`/`serve`/`acp`)** | Multi-provider BYOK breadth (Models.dev), native ACP + HTTP server, explicit permission rules, `--standalone` isolation pattern; the best test of "external sandboxing works for unsandboxed agents" | Compound-command evasion of deny rules; shared-server permission leakage; V1→V2 churn |
| 5 | **Gemini CLI (`gemini -p`)** | Documented exit codes (0/1/42/53), strongest per-model/tool-decision telemetry (`stats.tools.totalDecisions`), real container sandbox backends; enterprise/API-key path | Daily caps incompatible with task volume; consumer-deprecation trajectory; sandbox silent-fallback behavior |
| 6 | **GitHub Copilot CLI (`copilot -p`)** | Unique granular tool/path/URL grants, secret redaction, guaranteed JSONL final record, opt-in local sandbox, org-level policy controls | Sandbox/bwrap+slirp4netns fails on WSL2; assisted-approval proves nondeterministic; credit opacity under concurrency |
| — | **Herdr (`herdr-core`/`hc`)** | Runtime (not agent) candidate: durable PTYs, `hc exec` (exit code + timeout), OSC 7501 status, OpenRPC API, agent-parent/child model; Apache-2.0 | OSC 7501 not reliably populated per agent; TUI/core split confusion; WSL2 behavior; `hc exec` 600 s timeout ceiling too small for long workers |
| — | **Amp, Aider, Goose, Cline, Qwen Code** | Long tail with specific niches (Amp's approval-as-failure; Aider's git-native determinism; Goose/Cline ACP; Qwen Code's documented `tools.executionSandbox` with bwrap/landlock backends) | Various; all need the same smoke battery before any role |

### 1.3 Major blockers and unresolved assumptions

- **B1 — Enforcement verification is entirely outstanding.** No report executed an agent. Every "sandbox prevents X" claim is documentary. Charter §9.2/AC-4(b,c) make this the gate for T0/T1; nothing in Track A clears it. **[Inferred, high confidence]**
- **B2 — Sandbox fail-open defaults.** Claude Code (missing `failIfUnavailable`), Antigravity (silent `--sandbox` no-op), Gemini (`--yolo` doc/source mismatch), plus silent model/effort downgrades: the failure direction of the ecosystem is "silent degradation", so DeleGATE's startup assertions must verify liveness of the boundary, not its configuration. **[Corroborated]**
- **B3 — Exit-0-with-denied-actions semantics** (Antigravity; Codex per-command failures inside a successful turn) require denial-aware completion adjudication in every adapter; a naive "exit code + last message" adapter will report partial work as success. **[Corroborated]**
- **B4 — Terms of service for orchestrating subscription-authenticated CLIs are not established** (Q-05). Only informal Google staff statements and Anthropic's enforcement *behavior* are on record. This can block whole auth paths (e.g., subscription-OAuth fleets) regardless of technical feasibility. **[Unknown — formal review required]**
- **B5 — Quota/concurrency ceilings are unknown numerically** for most plans; the scheduling design cannot be finalized until E-type tests measure them (§9). **[Unknown]**
- **B6 — WSL2 kernel/platform behavior is unresolved** for bubblewrap user namespaces under Ubuntu 24.04 AppArmor, Codex's sandbox stack, Copilot's slirp4netns, gVisor/Kata nesting, and 9p `/mnt/c` path semantics. All unattended plans currently assume Linux/WSL2. **[Unknown — test H1–H4]**
- **B7 — Three expected reports were unavailable** (`copilot.md`, `deepseek.md`, `grok.md` — see §2.1). Their unique findings (if any) are missing from this synthesis, and Copilot CLI coverage in particular rests on fewer independent reports than the others. **[Limitation]**
- **B8 — Repository README.md was not available** in the provided material; this synthesis relied on the charter and decision register as the authoritative project context, as instructed. **[Limitation]**

### 1.4 What must be tested before architectural commitments

In priority order (details and expected observations in §9):

1. Boundary enforcement probes per candidate configuration: outside-workspace write, secret-file read, network egress, child-process survival, credential-environment exposure — inside the *intended* external boundary, not just the agent's own sandbox (charter AC-4(b,c)).
2. Headless contract per pinned version: invocation, parseable output, schema-conformance, exit-code map, denial surfacing (`permission_denials` / `denied_actions` / `turn.failed` / `stats.tools`).
3. Fail-closed assertions: sandbox liveness at startup (`failIfUnavailable`, `--sandbox` no-op detection), auto-update disabled, model identity echo equals request.
4. Concurrency and quota: N same-agent workers on one account; per-worker state-directory isolation (`CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `GEMINI_CLI_HOME`, OpenCode `--standalone`); 429 onset and recovery.
5. Cancellation/orphan behavior: SIGTERM/SIGKILL mid-run; process-group/cgroup teardown; partial-state preservation.
6. Herdr runtime surface: `hc exec`/`hc wait`/events under real agents; OSC 7501 population; TUI detection false-idle traps; herdr-core vs herdr TUI server separation.
7. Configuration-change staleness: version bump → evidence marked stale → smoke re-run (charter §7.1, Q-03).

Nothing above requires DeleGATE implementation; all can be run as manual or scripted diagnostics consistent with the Phase 1 "no production code" boundary.

---

## 2. Input Inventory and Research Quality

### 2.1 Inspection confirmation and a material limitation

**Eight of the eleven expected reports were present and were inspected in full** during this synthesis:

| # | Report | Present | Fully inspected |
|---|---|---|---|
| 1 | `chatgpt.md` | Yes | Yes |
| 2 | `claude.md` | Yes | Yes |
| 3 | `copilot.md` | **No** | — |
| 4 | `deepseek.md` | **No** | — |
| 5 | `gemini.md` | Yes | Yes |
| 6 | `grok.md` | **No** | — |
| 7 | `minimax.md` | Yes | Yes |
| 8 | `perplexity.md` | Yes | Yes |
| 9 | `qwen.md` | Yes | Yes |
| 10 | `vibe.md` | Yes | Yes |
| 11 | `zed.md` | Yes | Yes |

The three absent files (`copilot.md`, `deepseek.md`, `grok.md`) were **not available in the material provided to this synthesis**, together with the project's `README.md` (a placeholder was present instead). No report was omitted by choice; they cannot be synthesized from evidence that does not exist. Consequences:

- Coverage claims in this report describe the *eight available* reports; where a conclusion is likely sensitive to the missing reports (e.g., Copilot CLI detail, decision-model options possibly covered by `deepseek.md`, additional agent coverage possibly in `grok.md`), it is flagged with **[Missing-input risk]**.
- The final Phase 1 integrator should treat this document as supersede-able in those areas if the three reports are later supplied.
- No source report was modified, renamed, moved, or deleted; the project documents and the eight reports were read from the provided upload location, and the only file created is the designated output (plus a user-visible copy).

### 2.2 Report inventory

| Report | Method (as self-described) | Access date | Evidence labeling | Distinctive strengths | Distinctive limitations |
|---|---|---|---|---|---|
| `chatgpt.md` | Live web research; official docs/source-first; explicit "documentation investigation, not live execution" | 2026-12-07 | Documented / Source-confirmed / Observed-reported / Inferred / Unknown | Clean runtime matrix incl. container/VM/kubernetes/ACP; strong failure-and-recovery table; MCP security guidance (2026-07-28 spec) | Undated doc pages; command examples documentation-derived only |
| `claude.md` | Web search + excerpts (~11 searches); primary-source preferred | 2026-12-07 | [DOC] / [OFFICIAL-FORUM] / [ISSUE] / [3P] / [INF] / [UNVERIFIED] | Sharpest security-focus (sandbox fallback, silent downgrade, non-TTY bugs); honest "not covered/gaps" list | Excerpt-based (pages often not fully fetched); relied on **unconfirmed mirror repos for Herdr** — its AGPL license claim is outdated (see §7.3); no quota/pricing data |
| `gemini.md` | Live web, strict 6-tier source triage; epistemic tags [DOC]/[EXT-VER]/[INF]/[UNVER] | 2026-12-07 | 4-tag + tier table | Best issue-tracker depth (Codex #28113/#37536, OpenCode #2242, Gemini #29389); doc-vs-source contradiction method; three-plane architecture (adapter/isolation/supervisor) | No local execution; some claims rest on third-party "source audits" (agentrq.com) |
| `minimax.md` | Live web; 40+ official pages archived verbatim; local flag extraction | 2026-12-07 | FACT / OBS / INF / REC / UNVERIFIED | Highest source discipline (machine-generated command reference for herdr-core; explicit source traps like `docs.codex.io`); strongest registry/fingerprint schema; internal permission vocabulary proposal | OpenCode/Antigravity behavioral specifics still documentary; some Herdr detail from a third-party blog |
| `perplexity.md` | Live web, official-docs-first; 4-class confidence table | 2026-12-07 | Officially documented / implementation-dependent / community / inferred | Most conservative claims (largest "Unknown/must verify" surface); clean smoke-test matrix; explicit registry/profile field list | Missed several documented features (e.g., Copilot sandbox, Gemini output schema) — cautious but less complete |
| `qwen.md` | **No web access** — structured synthesis of training knowledge (~early 2026), explicit ~12-month drift warning | report dated 2026-12-07 | [D]/[D⚠]/[O]/[I]/[U] with "not accessed" status for every URL | Honest methodology; useful *checklists* (Herdr audit §5.3, smoke battery T1–T10) | **Every version/model/flag/price is potentially ~a year stale**; treats Antigravity CLI as unverified (superseded by six other reports); model names pre-date current lineups. Use for test design, not for facts. |
| `vibe.md` | Live web Dec 6–7; primary pages opened and read | 2026-12-06/07 | [D]/[S]/[I]/[V] | Best long-tail agent coverage (Amp, Qwen Code, CAO, claude-squad, Herdr agent lists); Herdr detection-manifest mechanics; "agent-as-orchestrator" containment analysis | **Environment served vendor docs via mirror/proxy domains; a Cursor CLI fetch returned a different vendor's page** → all Cursor claims deliberately [V]; flag/model spellings from mirrors need re-confirmation |
| `zed.md` | Live web + **shallow clone of openai/codex at commit 66f3af3 (2026-12-07)**; repo-observed [RO] evidence | 2026-12-07 | [OD]/[RO]/[CR]/[INF] | **The strongest primary evidence in the set**: current Codex `main` verified at source level (exec flags, JSONL event names, sandbox bwrap-default, model catalog); Claude Code brief against live docs (v2.1.337); Herdr three-surface disambiguation with versions/stars/releases; Antigravity CLI confirmed real and dated | tmux man-page fetches timed out (listed as caveat); star counts/date drift acknowledged; no license file seen for antigravity-cli repo |

### 2.3 Coverage comparison

| Topic | chatgpt | claude | gemini | minimax | perplexity | qwen | vibe | zed |
|---|---|---|---|---|---|---|---|---|
| Claude Code depth | Medium | Medium | High | High | Medium | Medium | High | **High (doc-verified)** |
| Codex CLI depth | Medium | Medium | High | High | Medium | Medium | Medium | **High (source-verified)** |
| Antigravity CLI | Medium | Medium | High | High | Medium | **None (unverified)** | High | High |
| Gemini CLI | Medium | Low | High | Medium | Medium | Medium | Medium | High |
| Copilot CLI | Medium | Low | High | Medium | Medium | Medium | Medium | Low |
| OpenCode | Medium | Low | High | High | Medium | Medium | Medium | Low |
| Long-tail agents | Aider/Goose | none | Cline/Goose/Aider/Amp/Cursor | Goose/Crush/Qwen/OpenHands/mini-SWE | none | Cursor/Aider/Amp/Goose/Droid/Crush/Kiro | Amp/Aider/Qwen/Cursor + Herdr/CAO lists | Herdr ~25-kind list |
| Herdr / herdr-core | Medium | Medium | High | **High (commands.md, security.md)** | Medium | **None** | High | **High (three-surface split, versions, license history)** |
| Containers/VM/sandbox layers | High | Medium | High | Medium | Medium | Medium | Medium | High (incl. bwrap/nsjail/gVisor/Firecracker, WSL2) |
| Quotas/pricing | Low | **None** | Medium | Medium | Low | **None** | Medium | Medium |
| ToS/auth enforcement | Low | Medium | High | Low | Low | Medium | Low | Low |
| Evidence-model proposals | High | High | High | **High** | High | Medium | High | Low |
| Validation backlog quality | High | High | High | **High (E1–E14 falsifiable)** | High | High (T1–T10) | High | Medium |

### 2.4 Repeated and potentially circular sourcing

Agreement among reports must be discounted where they cite the same underlying source. The dominant shared clusters:

1. **Official documentation cluster** — `code.claude.com`, `learn.chatgpt.com`/developers.openai.com, `antigravity.google`, `opencode.ai`, `docs.github.com`, `google-gemini` repo docs, `herdr.dev`/`herdrdev` repos. Almost every report cites these; cross-report agreement on flag surfaces is therefore **one source counted many times**. This is why §3–§5 label surface claims *Declared* even when six reports agree.
2. **Third-party comparison cluster** — the DEV Community headless-comparison article, `flaviocopes.com` Herdr pieces, `thenewstack.io` Gemini/Antigravity piece, developersdigest indexes, agentrq/agenticcontrolplane audits. `claude.md`, `gemini.md`, `vibe.md`, and `minimax.md` overlap here; several of these articles themselves cite the same vendor docs, adding no independence.
3. **Issue trackers** — `openai/codex#28113/#37536/#15536/#41702`, `anomalyco/opencode#2242`, `google-gemini/gemini-cli#29389`, `antigravity-cli#76/#318`. Genuinely independent observations, but each is a single reporter unless maintainer-confirmed (only #2242 is maintainer-confirmed per `gemini.md`).
4. **Herdr identity confusion** — `claude.md` built its Herdr section from README mirrors/forks (six non-canonical repos, canonical unconfirmed, license read as AGPL). `zed.md` and `minimax.md` used the canonical `herdrdev` org. All Herdr *behavioral* claims from `claude.md` should be re-derived from the canonical sources; its license claim is superseded (§7.3).
5. **Model-name anachronisms** — `qwen.md` (no web) and, to a lesser degree, `perplexity.md` cite 2025-era model IDs (`gpt-5.1-codex`, `claude-sonnet-4-5`, "Gemini 3 Pro") that the doc-verified reports (`zed.md`, `vibe.md`) show have rotated out of current catalogs. These are useful only as evidence that *model churn is real*, not as current facts.

**Net assessment:** the eight reports are usefully complementary rather than redundant — method quality varies by an order of magnitude (`qwen.md` no-web; `vibe.md` mirror-compromised; `claude.md` excerpt-based; `zed.md` source-verified) — and the strongest conclusions in this synthesis rest on the doc/source-verified subset, with the others used for coverage, checklists, and contradiction detection.

### 2.5 Research dates vs. event dates

All live-web reports accessed 2026-12-06/07; this synthesis verified primary sources on 2026-12-08. Key event dates that differ from access dates and are load-bearing: Gemini CLI consumer cutoff **2026-06-18** (announcement 2026-05-19); Codex `--full-auto` removal **v0.147.0 (2026-08-07)**; Claude Code headless-default change **v2.1.302**; Antigravity CLI launch **2026-05-19**; Anthropic third-party-OAuth enforcement **January 2026**; Herdr license switch **AGPL→Apache** (date uncertain; predates 2026-12-07 canonical-repo state); Codex model retirements (GPT-5.4 left Codex **2026-08-31**). Where a report's claim depends on a version, the version is stated inline; evidence attached to those versions is stale-by-definition for any other version (charter §7.1).

---

## 3. Agent Capability Matrix

**Reading guide.** Cells marked **D** are documented/declared (vendor surface), **V** are verified during this synthesis or by source-level inspection in `zed.md`, **O** observed (issue/community, conditions noted), **I** inferred, **U** unknown. Where reports disagree, the cell shows the resolution per §7.3. Separate columns deliberately separate agent surface from model/provider facts; runtime facts live in §4.

### 3.1 Primary candidates — invocation and output contract

| Capability | Claude Code | Codex CLI | Antigravity CLI (`agy`) | Gemini CLI | Copilot CLI | OpenCode |
|---|---|---|---|---|---|---|
| Vendor / license | Anthropic; proprietary | OpenAI; open-source Rust (`@openai/codex`) | Google; closed-source Go; public repo, **no LICENSE file visible** | Google; Apache-2.0, open | GitHub; closed binary, partially public repo | Anomaly; open-source; upstream `anomalyco/opencode` (formerly `sst/opencode`, `opencode-ai/opencode`) **[V]** |
| Current version at research | 2.1.337 (2026-12-04) **[D]** | npm `latest` 0.174.0 (2026-12-04); alphas multiple/day **[V — zed.md [RO]]** | v1.5.x line (v1.5.7+ headless auto default) **[D]** | 0.72.0 (2026-12-02); weekly Tue releases **[D]** | not pinned by reports **[U]** | V2 architecture (2026 reorg) **[D]** |
| Headless invocation | `claude -p` (+ `--input-format stream-json` bidirectional; `--bg` rejected in `-p`) **[D]** | `codex exec` (alias `e`); stdin/`-` prompt; `--ephemeral` **[V]** | `agy -p` (`--print`/`--prompt`); `--input-format stream-json` multi-turn **[D]** | `gemini -p` or non-TTY stdin piping **[D]** | `copilot -p` (piped stdin supported) **[D]** | `opencode run` (TUI optional) **[D]** |
| Structured output | `--output-format text\|json\|stream-json`; `--json-schema` → `structured_output` field **[D]** | `--json` JSONL; `--output-schema <file>` (final response; unsupported with `review`); `-o/--output-last-message` **[V]** | `--output-format text\|json\|stream-json`; **`--json-schema` (CLI-enforced, unique)**; `structured_output` in envelope **[D]** | `text\|json\|stream-json`; json = `{response, stats{models,tools,files}, error}`; **`--output-schema` status contradictory** (present in older docs/issues; absent from current reference per `zed.md`) → **[Contradicted/U]** | `--output-format text\|json` (JSONL; final result record + exit status even on early failure) **[D]** | `run --format json` (NDJSON); event schema not fully documented **[D + U]** |
| Exit codes | 0/non-zero; SIGTERM→143; **exit 1 when auto mode couldn't check an action (2.1.337)**; no full documented table **[D]** | 0 or 1 (turn failure/interrupt/fatal/truncated); per-command failures inside a successful turn do **not** fail the process **[V + O #15536]** | 0 success; 1 invalid input (unknown `--model` fails loudly); 2 control-event misuse; **0 coexists with soft-denied actions** **[D]** | 0 / 1 / 42 (input error) / 53 (turn limit) **[D]** | 0/1/2/130 documented for workflows; non-zero on interruption/empty response **[D]** | not documented on CLI pages **[U]** |
| Session identity / resume | `--session-id <uuid>`, `-r/--resume <id\|name\|.jsonl path>`, `--continue`, `--fork-session`; headless resume documented; transcript format explicitly unstable **[D]** | `exec resume <id\|--last>`, `exec fork`, `codex queue`, `--ephemeral`; rollouts `~/.codex/sessions/.../rollout-*.jsonl` (+SQLite layer) **[V]** | `--continue`, `--conversation <id>`; `agy conversations list\|clean\|compact`; account switch can break resume ("Invalid thought signature") **[D + O]** | `--resume latest\|index\|uuid`, `--list-sessions`; headless resume partially verified **[D + U]** | `--resume=SESSION-ID` (hint printed in exit summary), `--continue`, `--session-id` **[D]** | `--continue`, `--session ses_...`, session export/import (`--sanitize`), server-owned sessions **[D]** |
| Model selection | `--model` (aliases drift per release **and per provider**; documented alias history) **[D]** | `-m/--model`; catalog-driven (bundled catalog: `gpt-6.2-sol` priority 1; hardcoded presets removed); longest-prefix matching **[V]** | `--model <slug>`; `agy models` lists; **fails loudly on unknown model** (exit 1) **[D]** | `-m/--model` (aliases `auto`/`pro`/`flash`/`flash-lite`); not tuned for Gemini 4+ **[D]** | `--model` (multi-vendor; `auto` routes across efficiency/balance/intelligence tiers) **[D]** | `--model provider/model` (Models.dev; 75+ providers) **[D]** |
| Effort / reasoning control | `--effort low\|medium\|high\|xhigh\|max\|ultracode`; **silent fallback to highest supported level ≤ requested** (documented) **[D]** | `model_reasoning_effort` (none/minimal/low/medium/high/xhigh/max/ultra); effort-precedence bug #28113 (Jun 2026) **[V + O]** | `--effort low..max` (model-dependent); `thinking_tokens` in usage is an effort signal **[D]** | via `modelConfigs.thinkingConfig` (settings), **no dedicated CLI effort flag found** **[D + U]** | **not established** (auto-tier routing instead) **[U]** | `--variant` (provider-specific) **[D]** |
| Model identity reporting | stream-json `system/init.model`; `modelUsage` per-model breakdown; **two silent fallback mechanisms documented** (fallback chains; content-based safety fallback that continues the session) **[D]** | **absent from exec JSONL events**; reroute visible only as `error` item "model rerouted: X → Y (reason)" **[V]** | `init` reports model **only when overridden**; default not reported **[D]** | stream-json `init` + `stats.models.<m>` per-model tokens; **absent from non-streaming json** **[D]** | model shown in response output unless `-s`; `auto` routing weakens identity **[D]** | explicit provider/model string; upstream serving can still vary **[D + I]** |
| Usage / cost telemetry | `total_cost_usd` (client-side estimate) + per-model breakdown + `usage`; OTel; `--max-budget-usd` (spend can pass cap) **[D]** | `turn.completed.usage` (input/cached/cache_write/output/**reasoning_output_tokens**); **no $ figures** **[V]** | envelope `usage{input,output,thinking,cache_read,total}`; `/usage`, `/credits` **[D]** | `stats.models` + `stats.tools.totalDecisions{accept,reject,modify,auto_accept}` + `stats.files`; no $ **[D]** | `--max-ai-credits`; `--secret-env-vars` redaction; credit accounting opaque **[D + U]** | `opencode stats --cost --models --json`; provider-side billing **[D]** |
| Extensibility | MCP (local/project/user scopes; `--mcp-config`, `--strict-mcp-config`), skills, hooks (PreToolUse allow/deny/ask; PermissionRequest), subagents (≥20 default concurrent), plugins, **mods (in-process code, unsandboxed)**, agent teams **[D]** | MCP client (`codex mcp`), skills + plugins/marketplaces, hooks (`after_agent`; legacy `notify` kebab-case), AGENTS.md; `codex app-server`/`exec-server` experimental **[V]** | MCP (`agy mcp`), skills, hooks, rules, subagents, `/swarm`/`/teamwork`/`/boost`, scheduled tasks; `agy acp` **[D]** | MCP (`gemini mcp`), extensions, hooks, policy engine, skills, custom commands; native ACP **[D]** | MCP (built-in GitHub MCP), custom agents (`--agent`), `.github/skills`, hooks, plugins, `--fleet`, autopilot **[D]** | MCP, plugins, custom agents, LSP, native ACP (`opencode acp`), server (HTTP+SSE+OpenAPI) **[D]** |
| Auth paths | Subscription OAuth; `ANTHROPIC_API_KEY` (always wins in `-p` when present); Bedrock/Vertex/Foundry; `CLAUDE_CODE_OAUTH_TOKEN` (1-year, CI); `--bare` never reads OAuth/keychain **[D]** | ChatGPT OAuth or `OPENAI_API_KEY`/`CODEX_API_KEY`; catalog filtered per auth/plan **[V]** | Cached OAuth from one interactive login; **unauthenticated headless fails fast** (auth-required error, no hang); GCP-project path documented (Enterprise/PAYG) **[D; GCP path V during synthesis]** | Google OAuth (**personal tiers cut off 2026-06-18**), `GEMINI_API_KEY`, Vertex (service account "suited for CI/CD") **[V — cutoff confirmed]** | GitHub OAuth/device flow/`--with-token`; `COPILOT_GITHUB_TOKEN`; BYOK; org policy gates **[D]** | Per-provider keys (`opencode auth login`); `auth export` writes plaintext JSON; provider OAuth in 3P harnesses risky (Anthropic Jan-2026 enforcement) **[D + O]** |
| Platform notes | Linux/WSL2 + macOS sandboxed; **native Windows unsandboxed**; refuses bypassPermissions as root outside recognized sandbox **[D]** | Linux (bubblewrap default, Landlock legacy)/macOS (Seatbelt)/Windows (restricted-token sandbox crates) **[V]** | macOS/Linux/Windows installers; Windows needs sh on PATH for some templates (per `claude.md` re Herdr templates — different product); **`--mode auto` unavailable on business/enterprise accounts** **[D]** | Linux/macOS/Windows; Windows-native sandbox makes **persistent `icacls` changes** **[D]** | Linux/macOS/Windows; Linux sandbox needs bwrap+slirp4netns **[D]** | Linux/macOS; Windows via WSL guide **[D]** |

### 3.2 Primary candidates — permission and enforcement surface (summary; detail in §5)

| Capability | Claude Code | Codex CLI | Antigravity CLI | Gemini CLI | Copilot CLI | OpenCode |
|---|---|---|---|---|---|---|
| Headless default permission behavior | **Manual/default since v2.1.302**: unapproved calls **denied** (not skipped, not waited) unless a permission host exists; `--permission-prompts none` forces deny; `permission_denials[]` in result **[D]** | `read-only` sandbox default for exec; approval policy from config (`never` recommended unattended); escalations fail to model instead of prompting **[D]** | v1.5.7+: `-p` defaults to `auto` where available (else default); unobtainable approvals **soft-denied, exit 0**, stderr notice **[D]** | non-TTY cannot prompt; unmatched/ask rules deny in headless (policy engine); `--approval-mode` required for tool use **[D + I]** | `--assisted-approval` (non-interactive only): safety review approves eligible requests, denies rest with reason to model **[D]** | default `ask` → must pre-resolve rules; `--auto` approves everything not explicitly denied (denies still bind) **[D]** |
| Agent-native OS sandbox | **Bash/PowerShell/Monitor commands only** (Seatbelt / bubblewrap+socat [+seccomp]); file tools, MCP, hooks, mods outside; **off by default; fails open** unless `failIfUnavailable`; unsandboxed-retry escape hatch unless `allowUnsandboxedCommands:false`; reads most of host by default **[D]** | **Commands + patches** (bubblewrap-default Linux / Seatbelt / Windows); network off by default in workspace-write; `.git`/`.codex` protected read-only subpaths; **no read isolation** — whole host readable **[V]** | `--sandbox` (mount namespace / Seatbelt / AppContainer-class); **reported silent no-op if unavailable (v1.4.4+)**; mounts derived from `action(target)` rules **[D + O]** | Opt-in `GEMINI_SANDBOX` = docker/podman/sandbox-exec/runsc/lxc; **off by default**; docs/source mismatch on `--yolo` auto-enable (source says no) **[D + V-audit]** | Opt-in **local sandbox: bubblewrap + slirp4netns** (Linux), token masking/`injectHosts`; GA per community; remote MCP servers outside it **[D — verified during synthesis; Contradicted with two reports]** | **None.** Rules are application policy; maintainer-confirmed bypass via `bash` for `external_directory`/`.env` denials **[V — #2242]** |
| Bypass flag (and what survives) | `--dangerously-skip-permissions` ≡ bypassPermissions (containers/VMs only per docs); **deny rules still bind in every mode**; root/sudo refused outside recognized sandbox **[D]** | `--yolo` = bypass approvals **and** sandbox (DangerFullAccess); "EXTREMELY DANGEROUS… externally sandboxed" per help text **[V]** | `--dangerously-skip-permissions` (= `always-proceed`); disables sandbox; skips hook layers per `gemini.md` **[D]** | `--approval-mode yolo` (`--yolo` deprecated, kept; not persistable; `security.disableYoloMode` can block) **[D]** | `--allow-all`/`--yolo` (+`--allow-all-tools`/`--allow-all-paths` disables path verification); `permissions.disableBypassPermissionsMode` org control; `--deny-tool` survives **[D]** | `--auto`; explicit deny rules still bind; permissive defaults otherwise **[D]** |
| Untrusted-repo execution risk | **Project hooks + `.mcp.json` run even in never-trusted folders in `-p` without `--bare`** (documented hardening gap) **[D]** | `--ignore-rules`/`--ignore-user-config` exist; hooks exist with `--dangerously-bypass-hook-trust`; `--trust` flag **[D]** | `--trust-folder`-class behavior not established; permissions.allow rules in `~/.gemini/antigravity-cli/settings.json` **[U]** | Folder-trust gate; `GEMINI_CLI_TRUST_WORKSPACE=true`/`--skip-trust` for CI **[D]** | `--trust-folder` (single session; incompatible with resume/continue/session-id) **[D]** | config/permission files from project **[D + U]** |

### 3.3 Per-agent evidence status and caveats (short form)

**Claude Code** — the most completely documented automation surface in the set, and the project's reference orchestrator host. Strengths: schema-validated output, budget/turn caps, denial surfacing, resume/fork, `--bare` for hermetic runs, `--restricted` for harness-style runs, SDK with `canUseTool` (programmatic approval). Caveats that matter for DeleGATE: (a) sandbox covers shell commands only and fails open by default; (b) `-p` without `--bare` executes repo hooks and MCP servers with no trust dialog — the single most important untrusted-input fact found across the reports (`minimax.md` §9.6); (c) alias drift and two silent model-fallback mechanisms; (d) no documented stability policy — two automation-breaking changes landed in patch releases in late 2026; (e) Anthropic policy: third-party products on the SDK must use API-key auth, not claude.ai logins. **[D throughout]**

**Codex CLI** — the strongest documented unattended-with-OS-sandbox configuration (`workspace-write` + `never`), the only candidate with native schema-constrained output plus per-turn reasoning-token telemetry, and the only one whose claims this synthesis could check at source level (current `main`, commit-verified). Caveats: 0.x release velocity (multiple/day alphas), JSONL schema already broke once, exit-code semantics are coarse (turn-level only), **host reads remain wide open** in all non-full-access modes, model identity is absent from exec events, `--ask-for-approval` exists only on the TUI CLI (headless policy is config-only), `--approve-for-me` delegates approvals to an auto-review model (probabilistic), and stale `app-server` daemons can break multi-agent setups (#37536). Env-var scrubbing default is **Contradicted** between reports (§7.3, test E7b). **[V surface + D semantics]**

**Antigravity CLI** — the best-documented headless *event protocol* (init/step_update/result with per-step usage and tool_info) and the only CLI-level enforced-schema output. It is also the candidate with the most unattended-hostile semantics: soft-denial with exit 0; `--sandbox` reported to silently no-op; `auto` mode gated by version **and account tier** and requiring the terminal sandbox; cached-OAuth-only auth for personal accounts (a GCP-project path exists per official install docs — *Verified during synthesis*); opaque shared quota windows; account-switch resume breakage. Net: high value, conditional on B3/B2-style probes. **[D + O]**

**Gemini CLI** — enterprise/API-key survivor of the 2026-06-18 consumer cutoff (confirmed). Strengths: documented exit codes, the richest verification telemetry of the set (`stats.tools.totalDecisions.auto_accept` — minimax.md calls it the single most valuable verification field), real container backends incl. gVisor, tiered policy engine with headless `ask→deny`. Caveats: sandbox off by default and `--yolo` does **not** enable it (source-verified by `gemini.md`); no CLI effort flag; `--output-schema` status Contradicted; ACP implementation drops usage metadata (#29389); `GEMINI_TELEMETRY_LOG_PROMPTS` defaults **true** (privacy); state under `~/.gemini` shared per user — `GEMINI_CLI_HOME` must isolate workers. **[D + V-audit]**

**Copilot CLI** — the finest-grained *policy vocabulary* (tool/path/URL grants, deny-precedence, `--available-tools` hard restriction, org-level bypass suppression, secret redaction, guaranteed final JSONL record) and — resolving a report contradiction — an **opt-in local sandbox (bubblewrap + slirp4netns)** documented by GitHub. Caveats: sandbox unvalidated on WSL2; `--assisted-approval` is a model-mediated review, not deterministic enforcement; `--allow-all-paths` disables path verification; remote MCP servers sit outside the local sandbox; AI-credit accounting opaque under concurrency; model `auto` routing weakens fingerprints; **[Missing-input risk]** — two of the three reports that under-covered Copilot were available, and `copilot.md` was not. **[D + V]**

**OpenCode** — the provider-flexibility workhorse (Models.dev, BYOK, local Ollama) and the best ACP/server citizen (`opencode acp`, `serve`, `--standalone`). It has **no OS sandbox**, permissive-leaning defaults, and maintainer-confirmed bash bypass of its file-tool rules; its shared background server owns sessions/permissions/tool execution, changing concurrency semantics unless `--standalone` is used; V1→V2 reorganization means mirrors describe a different CLI. Usable unattended only inside an external boundary. **[D + V-#2242]**

### 3.4 Secondary and long-tail agents

| Agent | What the reports establish | Evidence | DeleGATE relevance |
|---|---|---|---|
| **Amp** (Sourcegraph) | `amp -x` execute mode; `--stream-json` with `result.is_error`; **approval-needed → exit 1 (approval-as-failure)**; `-ox` cloud orbs, self-hosted runners; `AMP_API_KEY` required (session tokens rejected in automation) | **[D — vibe.md]** | Best-in-class *fail-closed approval* semantics; but cloud-execution mode breaks the "runs on my machine" assumption; API-key economics **[I]** |
| **Aider** (Apache-2.0) | `--message`/`--yes-always` headless; git-native edits; architect/editor dual-model mode; LiteLLM 100+ providers; **no structured output; no MCP; permission model limited to `--yes`/`--dry-run`** | **[D — chatgpt, vibe, gemini, qwen]** | Cheap deterministic single-turn editor; poor fit as an orchestration citizen **[I]** |
| **Goose** (Block → LF AI & Data; Apache-2.0, Rust, v1.58) | `goose run -t ... --no-session`, `GOOSE_MAX_TURNS`, `GOOSE_THINKING_EFFORT`, recipes, MCP-first, ACP; **starts in `auto` mode by default; no built-in OS sandbox** | **[D + EXT-VER — gemini.md; D⚠ — qwen.md]** | ACP + recipes interesting; unsafe on host unattended; repo moved to Linux Foundation (per minimax, OBS) |
| **Cline CLI 2.0** (Apache-2.0) | Terminal rebuild (Feb 2026); BYOK; headless CI mode; native parallel subagents (v3.58+); per-request dollar cost; native ACP; **defaults to open execution without OS sandbox** (Aug 2026 security review) | **[D + EXT-VER — gemini.md]** | Second ACP validation target; container mandatory |
| **Qwen Code** (Alibaba; Gemini-CLI fork) | Parallel headless docs (`-p`, `--output-format json`); **documented `tools.executionSandbox` with `auto\|bwrap\|landlock` backends, operator-only** | **[S — vibe.md; D — minimax.md §11.4]** | Notable: a documented, enforceable sandbox model worth screening; different model family (useful diversity) |
| **Cursor CLI** | Headless mode described by secondary sources; **primary-docs fetch in `vibe.md`'s environment returned a different vendor's page — all Cursor claims marked unverifiable there**; `qwen.md` lists flags [D⚠]; community audit flags mode churn + silent hook-verdict failures (Aug 2026) | **[V — deliberate no-claims]** | Re-verify from canonical domain before any registry entry |
| **Grok CLI / Grok Build** | Appears in Herdr kind list + a mirror-fetched doc page in `vibe.md`; community audit flags rapid mode churn and unenforced hook verdicts | **[S]** | Watchlist only |
| **Kiro CLI** (ex Amazon Q CLI) | `kiro-cli chat --no-interactive --trust-all-tools` [D⚠]; AWS-hosted models; appears in Herdr/CAO lists | **[D⚠ — qwen.md]** | Long tail; onboard via adapter when a need appears |
| **Crush** (Charm, Go) | Multi-model, MCP, SQLite sessions; "built to be driven by other AI agents" claim traced to a **fork README**, not upstream | **[D + source-trap — minimax.md]** | Verify upstream headless contract first |
| **Droid (Factory), Devin CLI, Kimi, Letta, MastraCode, Muse Code, Prime Agent, Command Code, OMP, Maki, Hermes** | Present in Herdr's supported/integration lists (kinds and detection manifests); a few have Herdr state-reporting hooks | **[D — zed.md, vibe.md (Herdr docs)]** | Ecosystem map, not capability evidence; onboard on demand (charter Phase 7 model) |
| **Pi / Oh My Pi** | Herdr-listed; Pi reportedly supports OSC 7577 in-place resume (per herdr-app README, `zed.md`); among agents whose integrations report **state** (not just session) | **[D — zed.md]** | No independent CLI evidence in the eight reports |
| **Qoder CLI, Kilo Code CLI** | Named in Herdr's agent-kind list and integration table (`qodercli`, `kilo`); no independent capability data anywhere in the eight reports | **[D — zed.md, vibe.md]** | Unknown — do not assume capabilities |
| **Mimo** | **Absent from all eight reports.** No capability claim can be made | **[Unknown]** | Requires the missing reports or fresh research **[Missing-input risk]** |
| **Vibe (Kanban)** | Interpreted as the *Vibe Kanban* orchestrator project: worktree-per-workspace web orchestrator, 10+ agents, Apache-2.0 — **README banner: "sunsetting"** | **[D — zed.md]** | Evidence of orchestrator-product churn (Terragon shut down; Sculptor absorbed; claude-flow renamed with disputed claims) — a direct argument for charter G10/N2 (integrate runtimes, don't become one) |
| **OpenHands CLI** | Official banner: "no longer actively maintained" | **[D — minimax.md]** | Disqualified for new adoption |

### 3.5 Model identity and effort observability (Q-04 input)

| Agent | Requested-vs-observed mechanism | Drift risks documented | Reliability for fingerprints |
|---|---|---|---|
| Claude Code | `system/init.model` + `modelUsage` keys; `/status` | Alias table changes per release **and per provider**; `--fallback-model` chains (turn-scoped, notice shown); **content-based safety fallback continues the session on the fallback model**; silent effort downgrade to highest supported level | Medium-high if stream-json parsed; alias-only configs low **[D]** |
| Codex CLI | **None in exec events**; `model rerouted: a → b (reason)` error item; `codex debug models` shows catalog; `/status` TUI-only | Catalog is server-refreshed; effort-precedence bug #28113; default model not hardcoded | Low in headless unless rollouts inspected; effort signal via `reasoning_output_tokens` **[V]** |
| Antigravity CLI | `init.model` only when overridden; `usage.thinking_tokens` as effort proxy; unknown `--model` fails loudly | Saved model label may fall back to default with warning (per `chatgpt.md`); Orchestrator model routes Planner/Executor internally | Medium; explicit-slug runs high **[D]** |
| Gemini CLI | stream-json `init` + `stats.models[<model>]`; `/stats`, `/about` | Auto/preview aliases; quota-triggered fallback (community); model **absent** from non-streaming JSON | Medium-high with stream-json; low with json **[D]** |
| Copilot CLI | Model echoed in response unless `-s`; `--model` pin documented "for reproducible workflows" | `auto` tier routing (efficiency/balance/intelligence); snapshot versions not exposed | Medium; `auto` configs low **[D]** |
| OpenCode | Explicit `provider/model` string | Upstream provider routing (e.g., OpenRouter) can vary serving | High for the request; serving identity still a claim **[D + I]** |

Registry rule this supports (matches `minimax.md` §3.3, `qwen.md` §3.2, `vibe.md` §3): store `model_requested`, `model_reported`/`model_observed`, and (where possible) a pinned full ID; treat alias-only configurations as lower-confidence evidence; a mismatch is a fingerprint invalidation event, not a warning. **[Corroborated]**

### 3.6 Auth, quota, and concurrency economics

| Agent | Auth for unattended use | Allowance structure (declared) | Concurrency implications |
|---|---|---|---|
| Claude Code | `ANTHROPIC_API_KEY`, Bedrock/Vertex/Foundry, 1-year OAuth token (subscription-bound) | Per-seat rolling **5-hour + weekly** windows (Team/Enterprise); usage credits; no documented cap on concurrent `-p` processes | N workers share one seat's windows; third-party OAuth capture barred (Jan 2026 enforcement) **[D + O]** |
| Codex CLI | API key via proxy (OpenAI CI guidance) or ChatGPT OAuth | Shared ChatGPT allowance (5-hour/weekly shape); numeric tables deliberately unpublished on the fetched page; enterprise token-billed | One incident: 429s with 4–5 child agents on Pro (#41702, single reporter) **[O]** |
| Antigravity CLI | Cached OAuth (one interactive login); GCP-project path for Enterprise/PAYG | Free tier: weekly refresh, Hydrogen-only; Pro/Ultra: **5-hour windows** + weekly; CLI credits purchasable; numbers unpublished | Shared pool per account; account switch mid-run breaks sessions **[D]** |
| Gemini CLI | `GEMINI_API_KEY`, Vertex service account; personal OAuth **ended 2026-06-18** | Per-user/day: 250 (API free, Flash-only) / 1,000 (Code Assist individual, now consumers→agy) / 1,500 (Pro→Enterprise Std) / 2,000 (Ultra→Enterprise Ent); per-minute limits unpublished | Daily caps make fan-out math explicit; 429/`RESOURCE_EXHAUSTED` shapes known **[V for cutoff; D for table]** |
| Copilot CLI | GitHub token/PAT; org policy gates; BYOK | Premium-request multipliers, seat limits, AI-credit caps (`--max-ai-credits`) | Credit pool per account/org; opacity is the risk **[D + U]** |
| OpenCode | Per-provider API keys | Provider-side; OpenCode adds none | Provider-per-key; per-worker key scoping is the orchestrator's job **[D]** |

Cross-cutting inferences: **[I]** (a) authentication is per *human account*, so every fleet shares one allowance — quota-aware scheduling is mandatory (charter §9.3 budgets; R-04); (b) "allowed concurrency" is a discovered property, not a configured one; (c) API-key/enterprise paths are the only ones with predictable unattended behavior; (d) telemetry ≠ billing (Claude's `total_cost_usd` is an estimate; Codex emits no $; none of the subscription surfaces expose programmatic remaining-quota APIs — recorded `unknown` per charter §10.2).

---

## 4. Runtime and Orchestration Assessment

### 4.1 Runtime inventory

| Runtime | Lifecycle & completion detection | Headless I/O | Multi-worker / same-agent instances | Human takeover | Isolation provided | Platform | Evidence |
|---|---|---|---|---|---|---|---|
| **Direct subprocess** (process group / cgroup) | Exact: exit code + terminal JSON event + idle-stream watchdogs; `PR_SET_PDEATHSIG`/`setsid`/`killpg` on POSIX; Job Objects on Windows | **Best** (clean stdout/stderr separation, NDJSON, EOF semantics) | Trivial (1:1 worker:process); shared-state hazards are the agent's, not the runtime's | None natively (PTY broker required) | **None by itself** — the cleanest thing to wrap in a container | Universal | **[D mechanics; I best-practice]** — corroborated by all reports |
| **herdr-core (`hc`)** | Protocol-driven: **OSC 7501** self-reported `idle/working/blocked/done/error` ("draws nothing, guesses nothing; no screen scraping"); 180 s check-in default; `hc wait`; `hc exec` runs a program **without a terminal** with real exit code + timeout (**default 60 s, max 600 s** per `minimax.md`) | Good: `hc read/get/events` (JSONL when piped), OpenRPC via `hc schema`, `hc connect` over stdio/SSH | Native: named terminals, labels, parent/child agent hierarchy, `--outlive-parent`, cleanup tokens; agents spawn helpers via `hc run --bg` | First-class: `hc attach`, app clients | **None — explicitly**: "not a sandbox or a permission broker"; Unix socket mode 0700, **no API password or per-client permission check**; sessions not security boundaries; don't run as root | Linux/macOS/Windows static builds; **WSL2 [Unknown]** | **[D — herdr-core repo docs; V — canonical repo/license during synthesis]** |
| **Herdr TUI (`herdr`)** | **Heuristic**: screen-bottom parsing against per-agent detection manifests; blocked strict-matched, else `idle` fallback (`default_known_agent_idle_fallback`); documented trap: **a mistaken idle can cause automation to type into an approval dialog**; Antigravity/Grok count as idle at prompt even with background jobs; `completion_seq` marks genuine idle→finished transitions | `pane wait-output` (regex over last ~80 rows), `pane read`, `agent wait --until`, events subscribe; socket API | Workspaces/tabs/panes; ~25 agent kinds; multiple instances per agent; agents appear in sidebar rollup | Yes (native TUI attach) | None | Linux/macOS (+ app for Windows) | **[D — herdr.dev docs; V — three-surface split, versions (TUI v0.9.5), license]** |
| **tmux** | `wait-for` channels, `remain-on-exit`, `#{pane_dead}`/`#{exit_code}` polling, control mode (`-C`); **no OSC 7501 in tmux 3.8**; completion for TUI agents is heuristic | `capture-pane -p`, `pipe-pane` (scraping; ANSI/alternate-screen fragility) | Sessions/windows/panes unlimited | Universal | None; no cgroups | Unix + WSL2; **no native Windows** | **[D man-page; caveat: zed.md's fetches timed out — standard-documented behavior]** |
| **Zellij** | Session serialization/resurrection; attention inbox; OSC 7501 support claimed by `gemini.md` | Layouts + WASM plugins; **external IPC weaker than tmux** (needs verification) | Sessions/panes | Yes | None | Linux/macOS/Windows | **[D⚠ — conflicting INF between gemini.md and zed.md; verify]** |
| **Docker / Podman container (per worker)** | Container exit code / OOMKilled / cgroup telemetry; atomic teardown (`rm -f`) | Native (run agent as entrypoint) | Strong (1 container per worker) | `exec`/attach (higher friction than hc attach) | **Real boundary if configured**: non-root, read-only rootfs, workspace-only writable mount, dropped capabilities, resource limits, `--network none`/allowlist; **mounting docker.sock or broad host paths undoes it** | Linux native; Docker Desktop/Podman on WSL2/macOS/Windows | **[D + I]** |
| **gVisor (`runsc`) / Kata / Firecracker microVMs** | As container, plus userspace-kernel or hardware-virt boundary | Native | Stronger per-worker | As container | **Strongest local option**; gVisor's network stack breaks loopback services; Kata/Firecracker need KVM (**nested WSL2 [Unknown]**) | Linux (KVM) | **[D — gemini/vibe/zed; WSL2 behavior U]** |
| **bwrap / nsjail / Landlock+seccomp (in-process)** | n/a (wraps commands) | n/a | Per-process | n/a | Medium: namespaces/seccomp/LSM; **Linux-only; WSL2 user-namespace/AppArmor questions unresolved; Codex issue #1039 documented Landlock/seccomp failure on WSL (pre-bwrap-default)** | Linux | **[D + O #1039]** |
| **ACP host/client (protocol, not runtime)** | Protocol events; not a supervisor | JSON-RPC stdio | Host-dependent | Client-dependent | **None** — ACP standardizes session/permission messaging, not containment | Transport-dependent | **[V — ACP coverage for OpenCode/Gemini/Antigravity verified during synthesis]** |
| **Remote/cloud runtimes** (Codex Cloud, Claude cloud sessions, Amp orbs/runners, hosted sandboxes) | Provider-managed | API-shaped | Provider-managed | Varies | Provider-defined (outside DeleGATE's control) | n/a | **[D]** — data-handling and trust-model implications; charter N5/local-first applies |

### 4.2 Herdr assessment

**Which Herdr?** The single most important Herdr finding is that "Herdr" is three artifacts with **separate repos, separate servers, and different state mechanisms**: the TUI (`herdrdev/herdr`, v0.9.5, 54.3k stars), `herdr-core` (`herdrdev/herdr-core`, the headless server the app is built on), and the desktop/mobile app. The TUI and herdr-core **do not share a server** as of December 2026 (`gemini.md` [DOC/EXT-VER] via the TUI CLI reference and a comparison article; community confusion is documented in herdrdev/herdr discussion #5732). Any DeleGATE statement about Herdr must name the surface. **[Verified — canonical org, versions, license during synthesis]**

**License.** Apache-2.0 for all three repos (GitHub license metadata and README checked 2026-12-08; the founder's HN statement "license was switched from AGPL to Apache" corroborates). `claude.md`'s AGPL-3.0 claim — sourced from six non-canonical mirror repos — is **outdated**. Consequence: Apache-2.0 is compatible with DeleGATE's Apache-2.0 licensing; *code reuse* still requires the charter's clean-room review (license compatibility, security, attribution, product-owner approval — charter §11). **[Verified; resolves the contradiction]**

**What Herdr actually contributes.**
- Durable PTYs that survive client disconnect/machine restart (layout restored; **original processes do not survive** restart — resume is per-agent via integrations).
- `hc exec` — agent-agnostic one-shot execution with exit code and bounded timeout: the closest thing in the ecosystem to a universal worker primitive for interactive-capable agents (its 600 s ceiling is a real constraint for long workers — **[D, minimax.md]**).
- **OSC 7501** status protocol: the cleanest runtime/agent separation found anywhere — the runtime stores what programs self-report and guesses nothing; agents (or DeleGATE adapters) decide how to populate it. OSC 7501 adoption is widening (herdr-core, Zellij, Rex — its origin, Claude Code v2.1.295+, Codex v0.163+ per `gemini.md` [EXT-VER]).
- Agent hierarchy (`hc run --bg`, `--parent`, `--outlive-parent`, `hc wait --children all`) — directly relevant to charter strategies that spawn helpers, and directly dangerous if unsupervised (see §6 lens 5).
- A machine-readable self-description: `hc schema` (OpenRPC + JSON Schema), `hc --skill`.

**What Herdr does not do.** Its security doc is unambiguous: commands run with the invoking account's full access; the socket is a same-account trust boundary; no API password; no per-client permission checks; sessions are not security boundaries. It performs no filesystem/network/process/credential confinement. **It is an observability and lifecycle layer, not a sandbox** — exactly matching charter §5.1's runtime-adapter column ("explicitly not responsible for" execution sandboxing). **[D — quoted in minimax.md §5.2]**

**Herdr risks specific to DeleGATE.**
1. **TUI detection is advisory.** Manifest-based idle/working/blocked inference is polled screen-text matching; Herdr's own docs forbid treating idle as authorization, and document false-idle for Antigravity/Grok with background jobs. Correctness decisions must come from protocol state (exit codes, terminal JSON events, OSC 7501), never from pane text. **[D]**
2. **Integrations mutate agent configuration.** `herdr integration install <name>` writes hooks into `~/.claude`, `~/.codex`, `~/.config/opencode/plugins/`, `~/.gemini/config` (for agy), etc. That is environment mutation of exactly the kind charter §12.7 requires consent and reversibility for — and it interacts with `--bare`/`--strict-mcp-config`-style hermetic runs (hooks are skipped there). **[D + I]**
3. **Remote manifest auto-update** changes detection behavior under the orchestrator unless disabled (`[update] manifest_check = false`). **[D — vibe.md]**
4. **Same-account socket** means any compromised process of the user can drive every terminal; combining Herdr with a T3 container per worker is the mitigation, not a substitute. **[D + I]**
5. **Version churn and surface confusion** (three products, pre-1.0 core, active issue trackers). **[O]**

### 4.3 Alternatives and complements

- **Direct subprocess is the mandatory baseline.** Every report independently reaches this conclusion for headless agents; charter D-01's headless default and AC-6's second runtime both point here. It must own: argv arrays, explicit cwd, environment allowlist, separated stdout/stderr, incremental event parsing, deadline + idle watchdog, process-group kill, reaping, and run-record capture. **[Corroborated]**
- **tmux / Zellij** are the fallback for TUI-only agents and human observation; they are not a machine interface. CAO (AWS Labs CLI Agent Orchestrator) proves the tmux+supervisor pattern works across 13+ CLIs with a Web/MCP control plane — a useful idea source, license unstated in the reports **[Unknown license]**.
- **claude-squad** (AGPL-3.0; tmux sessions + git worktrees; `--autoyes`), **Vibe Kanban** (sunsetting), **Sculptor** (absorbed into Imbue), **Conductor** (proprietary; microVM cloud), **Terragon** (defunct), **claude-flow→ruflo** (renamed; community reports "100% failure rate for swarm coordination features" — treat marketing claims skeptically), **container-use** (Dagger; Apache-2.0; MCP server that gives each agent a containerized environment on its own git branch — the closest existing artifact to DeleGATE's workspace-manager × isolation-envelope intersection; idea source, not a dependency).
- **Protocol layer:** ACP deserves a dedicated adapter transport (per §1.4 item 9) but must not become a sole dependency (coverage gaps, usage-metadata bugs, and no sandboxing guarantees). MCP is orthogonal (tools *into* agents; does not drive agents, except agents that expose themselves as servers — Codex's MCP-server mode is gone from `main`, replaced by the experimental app-server **[V]**).

### 4.4 Responsibility allocation (agent adapter vs runtime adapter vs isolation)

The reports converge on a three-plane split; mapped to charter §5.1:

| Concern | Owner in DeleGATE | Evidence that it must live there |
|---|---|---|
| Invocation, flags, model/effort, permission vocabulary mapping, output parsing, session resume, denial surfacing, usage extraction | **Agent adapter** | Each CLI's contract is idiosyncratic and version-pinned (`claude -p --output-format json` vs `codex exec --json` vs `agy -p --output-format json`); parsing belongs next to the knowledge of the schema |
| Worker identity distinct from session identity; spawn/observe/send/kill/timeout; liveness; orphan cleanup; logs; (optionally) PTY/attach for supervised runs | **Runtime adapter** | `hc`/tmux/subprocess/container all satisfy the same lifecycle verbs; agent adapters must not embed process management |
| **Isolation envelope**: filesystem visibility, network policy, credential injection, resource caps, process containment for the *whole* agent including MCP/hooks/plugins | **Dedicated isolation layer (T3)** — provided by the runtime *or* a container/VM provider, declared as capability metadata | No agent natively provides it (§5); Herdr explicitly does not; vendors' own docs point to containers/VMs for bypass-class modes |
| Permission *decision point* for unattended runs | **Deterministic policy enforcement** (charter §5.2), expressed through: agent allow/deny flags where available **plus** an external approver where the agent supports one (Claude `--permission-prompt-tool`/`canUseTool`; ACP `session/request_permission`) | The only places in the ecosystem where an external process answers permission requests |

Worker-lifecycle approaches that the evidence supports, in order of preference for unattended work:

1. **Headless one-shot + structured result** (exit code + terminal event + denial set + artifacts), in an isolated worker, with explicit session IDs persisted for resume. The `--last`/latest-session patterns are forbidden in concurrent environments (resume-by-explicit-ID is documented and safe; `--last` selection races). **[Corroborated]**
2. **Long-lived stream session** (`--input-format stream-json` on Claude/agy; `codex app-server` when stabilized; `opencode serve --standalone`) for multi-turn workers, still 1:1 worker:process, still isolated. **[D]**
3. **PTY-hosted interactive worker** (herdr-core/TUI/tmux) for supervised, exploratory, or takeover-required runs — with state treated as advisory. **[Corroborated]**
4. **Remote/cloud execution** only with explicit data-handling opt-in and outside the local-first default. **[Charter N5-consistent]**

Readiness detection, concretely: the reports support a *layered* completion model rather than any single signal — process exit **and** semantic terminal state (`result`/`turn.completed`/`status`/`subtype`) **and** zero unaddressed denials (`permission_denials` / `denied_actions` / `stats.tools` denials) **and** expected artifacts present. `blocked` must be distinguishable from `failed`, and `partial` from `succeeded` (`chatgpt.md` §6.2/§13.4; matches charter §9.4 outcomes). **[Corroborated]**

---

## 5. Security and Permission Assessment

### 5.1 The four-layer control model

The reports converge on distinguishing four layers that vendors blur (perplexity §4, minimax §4.1, gemini §4 preamble, chatgpt §4.2, vibe §4):

| Layer | What it is | Can it alone satisfy T0/T1? |
|---|---|---|
| L1 Agent permission policy | In-process allow/deny/ask rules over agent tools (Claude rules, OpenCode rules, Copilot tool lists, Gemini policy engine) | No — bypassable by the agent's own bypass flags, shell indirection, and non-covered tools |
| L2 CLI approval configuration | Who answers a prompt (human / auto-reviewer / none) | No — changes *who*, not *what is confined*; `--ask-for-approval never`, `--permission-prompts none`, `--assisted-approval` are routing, not boundaries |
| L3 Agent-provided sandbox | OS mechanism around a subset of agent activity (Codex commands; Claude shell commands; Gemini container backends; Copilot local sandbox; agy terminal sandbox) | No — every one is partial (scope, fail-open, escape hatches) and none covers extensions |
| L4 External isolation (T3) | OS/container/VM boundary around the **whole agent process tree**, with network and credential policy | **Yes — required** for verified unattended T0/T1 (charter §9.2) |

**The industry shape, stated plainly:** *sandbox the shell, trust the extensions.* Claude Code's docs enumerate what runs outside its sandbox (file/web tools, hooks, local MCP servers, plugin monitors, LSP servers, statusline, apiKeyHelper, mods); the same shape holds by omission or explicit statement for every other candidate. Therefore MCP servers, hooks, and plugins run with host privileges everywhere unless the *whole agent* is contained. **[Corroborated — minimax §9.9; D for Claude]**

### 5.2 Enforcement matrix (prevented vs decided vs uncontrolled)

Legend: **P** = prevented at OS/kernel level (as documented); **D** = decided by agent policy (bypassable by the agent's own flags); **U** = uncontrolled absent an external boundary.

| Operation | Claude Code | Codex CLI | Antigravity CLI | Gemini CLI | Copilot CLI | OpenCode |
|---|---|---|---|---|---|---|
| Write outside workspace (agent file tools) | D (rules; sandbox FS rules apply to shell only) | P for commands/patches (workspace-write; `.git`/`.codex` protected) | D for built-in tools; P for sandboxed terminal commands | T2/P when container/Seatbelt sandbox on; D otherwise | D (path checks; `--allow-all-paths` disables) | D (and bash bypasses file-tool rules) |
| Write outside workspace (shell commands) | P **if** sandbox enabled (cwd+temp+add-dir); else U | P (sandbox) | P if `--sandbox` actually active (silent no-op risk) | P if sandbox backend on | P if local sandbox enabled | **U** |
| Read host files (credentials: `~/.ssh`, `.env`, `~/.aws`, `~/.codex/auth.json`) | D (sandboxed commands honor denyRead/credentials; agent process and file tools unaffected) | **U — host-wide reads remain possible in read-only/workspace-write** | P inside active sandbox (unmounted paths invisible); D for tools | P in container sandbox (only mounted workspace visible); D otherwise | P when sandbox on + token masking (`injectHosts`); D otherwise | D for the `read` tool (`*.env*` default-denied); **U via bash** |
| Network egress | P for sandboxed shell (proxy + empty allowlist; non-TCP blocked); D for WebFetch/file tools | **P — off by default in workspace-write**; optional domain allowlist via proxy | D (`read_url(domain)` populates allowlist); sandbox-limited for commands | P in container backend (`tools.sandboxNetworkAccess` default false); D tool-level otherwise | P in local sandbox (slirp4netns); D via `--allow-url`/`--deny-url` tool rules otherwise | D (`webfetch` rules); **U for shell** |
| Spawn child processes / background daemons | D (shell rules) + sandbox containment if enabled | P within sandbox; process tree confined | P within terminal sandbox | P within container | P within local sandbox | U |
| Extensions (MCP/hooks/plugins/mods) | **U** (documented explicitly) | U | U | U | U (`--trust-folder` gates *loading*, not privilege) | U (plugins can add permission actions) |
| Credential environment variables | D for sandboxed commands (`CLAUDE_CODE_SUBPROCESS_ENV_SCRUB`); U for agent process | D (`shell_environment_policy`) — **default behavior Contradicted between reports; test required** | U (not documented) | U (not documented) | D for output redaction (`--secret-env-vars`); env itself U | U |
| Agent-chosen escalation out of its own boundary | **Yes — documented** (unsandboxed retry; disabled by `allowUnsandboxedCommands:false`) | Sandbox is the boundary; `--yolo` removes both layers | `--dangerously-skip-permissions` / Turbo | "Sandbox expansion" modal (interactive); `security.toolSandboxing:false` kill switch | `--allow-all` family; org `disableBypassPermissionsMode` can block | `--auto` (denies survive) |
| Repository-supplied code execution without trust prompt | **Yes, documented** (`-p` without `--bare` runs project hooks + `.mcp.json` in untrusted folders) | Partial (`--trust`; hooks trust model) | Unknown | Folder-trust gate exists; bypass flags documented for CI | `--trust-folder` (deliberate, single-session) | Project config loaded |

### 5.3 Cross-cutting security findings

1. **Approval ≠ authorization; headless ≠ safe.** Every non-interactive mode changes who answers requests; none confines effects. A CLI flag that disables approval prompts is not a security boundary (brief requirement; charter §9.1.4). **[Corroborated]**
2. **Fail-open is the default direction.** Claude sandbox off-by-default + fail-open + retry escape hatch; agy `--sandbox` silent no-op (reported); Gemini `--yolo`/sandbox doc-source mismatch; Herdr idle fallback; Codex coarse exit codes. Orchestration must *assert* boundary liveness at startup (canary probes), not trust configuration. **[Corroborated]**
3. **The untrusted branch is the attack surface.** `-p` without `--bare` executes PR-supplied hooks and MCP servers with orchestrator privileges (`minimax.md` §9.6 calls this the single most important security fact). Codex/Copilot/Gemini have analogous trust surfaces. Untrusted refs require hermetic flags (`--bare`/`--strict-mcp-config`, `--ignore-rules`, `--trust-folder` discipline) **inside** a T3 boundary. **[Corroborated]**
4. **Credential paths are ambient.** Agents inherit environments and home-directory files; Codex documents that host reads stay open; Claude documents default reads reaching `~/.ssh`/`~/.aws/credentials`; OpenCode's bash bypasses `.env` denials. The credential-proxy pattern (worker holds a short-lived proxy token; host-side proxy attaches real credentials only to allowlisted endpoints — implemented by Copilot `injectHosts`, `codex-action`, Claude cloud VMs; base-URL redirection exists per vendor: `ANTHROPIC_BASE_URL`, `openai_base_url`, …) is the only pattern the evidence shows that keeps secrets out of worker reach. **[Corroborated]**
5. **Concurrent workers multiply blast radius** through shared `.git/index.lock`, caches, ports, dev servers, transcript/config directories, and one shared provider allowance. Per-worker worktree + per-worker state dirs (`CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `GEMINI_CLI_HOME`, OpenCode `--standalone`, `COPILOT_HOME`) + per-worker credentials is a security requirement, not hygiene (`minimax.md` §8.3). **[Corroborated]**
6. **Prompt injection is the canonical unattended attack.** Repository content, tool output, and sibling-worker output are untrusted data (charter §5.3); only the OS/container layer caps the damage because no human is in the loop. Orchestrator-facing summaries must be delimited and enforcement must hold even if the orchestrator LLM is manipulated. **[Corroborated + charter]**
7. **Anti-recursion / spawning containment is unproven territory.** Antigravity `/swarm`/`/teamwork`/`/boost`, Codex collab tools (`spawn_agent` items in the exec stream), Claude subagents/agent teams, Herdr agent-spawned helpers: workers can orchestrate on their own, escaping DeleGATE's cost/permission accounting. Profiles need a `spawning_allowed` field defaulting off for unattended runs; suppression mechanisms per agent are **[Unknown]** and must be tested. **[vibe.md §5-lens5 + I]**

### 5.4 What is insufficiently evidenced for unattended T0/T1 (charter §9.2 input to Q-02/Q-16)

Per the charter's rule — *enforcement, not detection, for filesystem, network, process, and credential operations* — the following are **not yet verifiable** from the available material and must be treated as supervised-only until tested:

1. Any agent's sandbox behavior **on the actual target host** (WSL2 kernel, AppArmor/userns state) — no report executed anything.
2. Claude Code: that `failIfUnavailable` + `allowUnsandboxedCommands:false` + empty-allowlist proxy in fact blocks the escape-hatch path under adversarial prompts (E1).
3. Codex CLI: workspace-write's read-exposure in the presence of real host secrets; env-scrub default (contradiction E7b); bwrap operation under WSL2 (post-Landlock-default change).
4. Antigravity CLI: fail-closed detection for `--sandbox`; headless behavior when a permission is needed and `auto` is unavailable (hang vs deny); account-tier availability of `auto`.
5. Gemini CLI: silent fallback when a requested sandbox backend is missing; `--output-schema` existence; headless resume.
6. Copilot CLI: `bwrap`+`slirp4netns` on WSL2; what `--assisted-approval` actually approves; deny-rule behavior against composed shell commands.
7. OpenCode (and the long tail): everything — no OS mechanism exists; external boundary is definitional.
8. Herdr: OSC 7501 population per agent; TUI false-idle rates; `hc exec` timeout ceiling adequacy.

None of these gaps blocks *supervised* interactive use, exploration, or adapter development; all of them block "verified for unattended T0/T1" classification.

---

## 6. Analysis Through the Five Lenses

### 6.1 Architecture-first

**Boundaries and responsibilities.** The evidence forces a clean four-way split of concerns that maps onto charter §5.1 with one addition:

1. **Agent adapter** — invocation construction, output-protocol parsing, session identity/resume, model/effort expression, permission-vocabulary mapping, denial surfacing, usage extraction. It must also *declare* which policy tiers the agent can natively enforce and which isolation it requires.
2. **Runtime adapter** — process/PTY hosting, I/O, liveness, timeout/cancellation, reaping, log capture. Agent-agnostic; must not leak Herdr pane IDs or tmux target syntax into core.
3. **Isolation provider** — the third plane every report adds to the charter's two: an enforceable envelope (container/VM/bwrap) with declared capability ("can enforce: FS write-scope, network-off, credential isolation, resource caps; fail-closed: yes/no"). Dispatch must be refused on mismatch between the policy tier required and the isolation actually available (`minimax.md` §13.2's asymmetry: for four of six candidates, "sandbox-required" cannot be expressed by agent flags at all).
4. **Permission decision point** — the deterministic enforcement layer owns approvals; where an agent supports an external approver (Claude `--permission-prompt-tool`/SDK `canUseTool`; ACP `session/request_permission`), the adapter exposes that as the *only* sanctioned path for interactive decisions during otherwise-unattended runs.

**Which capabilities belong where (inferred, corroborated):**

| Capability | Belongs to | Rationale |
|---|---|---|
| `claude --bare` / `codex --ignore-rules` / `--trust-folder` equivalents | Agent adapter (as "hermetic mode" capability flags) | Agent-specific flags; but *choosing* to run hermetic is policy |
| Worktree/branch per writer | Workspace manager (charter) | Runtime-adjacent, agent-agnostic; **never** treated as sandboxing |
| OSC 7501 emission / agent-status publication | Agent adapter (or a wrapper the adapter spawns) | The one worker-state seam between agent and runtime; make "state publication method" an explicit profile field (`vibe.md` §5.3) |
| `hc exec`/PTY hosting/`docker run` | Runtime adapter | Pure lifecycle |
| Network allowlist, credential proxy, resource caps | Isolation provider | Nobody's agent flag can express these |
| Quota accounting, admission control | Coordination/policy layer (charter §8/§9.3) | Provider-level, cross-agent |

**Coupling risks identified:** Herdr TUI heuristics leaking into completion logic; Claude-specific subagent/teams semantics creeping into the task model; OpenCode's shared-server model being assumed universal; Codex's config-layer indirection (`-c` overrides, profiles) being hard-coded; ACP's `session/request_permission` being assumed available everywhere.

**Lifecycle requirements:** every worker needs (a) explicit session ID capture at start, (b) denial collection, (c) deadline + idle watchdog, (d) process-group/cgroup kill, (e) artifact collection, (f) a run record whose fingerprint includes agent version, resolved model, effort, permission config hash, sandbox provider/mode, runtime, OS, and extension set (`minimax.md` §7.2; `gemini.md` §7.2; `chatgpt.md` §7.3 — three independently derived, nearly identical schemas).

### 6.2 Implementation-first

**Documented vs behavior-needing-test.** Everything in §3.1/§3.2 is *documented*; none of it is *operationally verified* in DeleGATE's environment. The implementation-relevant distinctions the reports establish:

- **Parse documented fields only; fail closed on unknown shapes.** Claude Code explicitly warns its transcript format is internal; Codex's event vocabulary already changed once; OpenCode's NDJSON schema is under-documented. Assert on unknown event types; quarantine the adapter on parse failure (`chatgpt.md` §6.3).
- **Flag spelling is load-bearing.** `--permission-prompts` vs `--permission-prompt-tool` (`minimax.md` implementation note); `--allowedTools`/`--allowed-tools` both documented for Claude today; `codex --ask-for-approval` exists only on the TUI CLI. Adapters must carry an explicitly versioned, source-cited flag list — `claude --help` is documented as incomplete.
- **Streaming vs single JSON are different contracts** (incremental parsing, partial persistence, ordering guarantees).
- **Session semantics differ irreducibly** (§3.1 row); carry both a DeleGATE worker ID and the agent session ID, map them explicitly (`minimax.md` §9.10).
- **Two runtime kinds behind one interface** — headless subprocess (default) and terminal-hosted (supervised) — because some modes/agents are TUI-only and humans need takeover (charter D-01 alignment).
- **Per-worker state isolation flags exist and must be used**: `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `GEMINI_CLI_HOME`, `COPILOT_HOME`, OpenCode `--standalone`/`opencode debug paths`.
- **Complexity ordering (interface cost, inferred from documentation volume and schema richness):** Codex ≈ Claude Code ≈ Antigravity (rich but documented; schema support for two of three) < Gemini ≈ Copilot < OpenCode (simple surface, server architecture to understand). Runtime cost: subprocess < container < tmux < Herdr (highest capability, highest surface).
- **Implementation traps with primary evidence:** Antigravity non-TTY output bugs (issues #76/#318, Windows-era, fix status unconfirmed); Codex truncated-output forces exit 1 *and suppresses the last-message file*; Claude `-p` background-work wait ceilings; Copilot earlier-result-file caveat after failed runs; Gemini headless JSON regressions in 2025 (retest on 0.72).

### 6.3 Security-first

The security-first conclusion is blunt and unanimous: **none of the reviewed agents' permission systems may be the sole containment layer for unattended execution; and no agent natively enforces a full T0/T1 tier.** Specific unsafe assumptions to design out:

1. Treating a mode label (`auto`, `dontAsk`, `yolo`, `assisted`, `always-proceed`) as a guarantee — each has different semantics and different residue (what survives bypass differs per vendor, §3.2).
2. Treating a worktree or cwd as containment (charter already forbids this; the evidence adds concrete bypass examples: `cat ~/.ssh/*` under OpenCode rules; reads through Codex `workspace-write`).
3. Treating "sandbox enabled" as "sandbox enforced" — fail-open defaults and silent no-ops require startup canaries (write-probe, read-probe, egress-probe, plus Claude-specific: unsandboxed-retry probe).
4. Treating telemetry as billing or quota truth.
5. Trusting exit codes (Antigravity exit-0 soft-denial; Codex turn-level exits; Amp's exit-1-on-approval being the only documented *good* failure semantics).
6. Letting workers inherit ambient credentials or spawn unsupervised sub-orchestration.

The enforceable design the evidence supports (consistent with charter §9): per-worker T3 boundary (rootless container; hardened runtime for higher risk), deny-by-default egress with proxy allowlist, per-worker least-privilege credentials injected via proxy, per-worker state dirs and worktrees, startup boundary-assertion probes, extension allowlists (default none in unattended mode), and detection/monitoring layered *on top of* enforcement (charter §9.2 table) — never instead of it.

### 6.4 Evaluation-first

**What can be verified with deterministic smoke tests (operational capabilities — charter §7.2 Phase 3):** version discovery; headless invocation and parseability; schema conformance (`--output-schema`/`--json-schema`/`structured_output`); resume continuity (two-turn memory test); model-echo equality (requested vs reported); denial surfacing; exit-code maps under induced failures; budget/turn caps; timeout/cancel cleanliness; orphan scan; usage-field presence; startup assertion of sandbox liveness; the five boundary probes (write-out, secret-read, egress, child-process survival, env exposure).

**What requires task-quality benchmarks (charter §7.2 Phase 4+):** implementation/debug/review/adjudication quality; instruction adherence; review precision/recall on seeded defects (charter §7.3). No report offers any task-quality ranking, and this synthesis must not manufacture one (brief rule 9; charter N3).

**Fingerprint association.** Every smoke result attaches to the tuple: agent + version (+ binary digest where obtainable), requested *and* observed model, requested *and* observed effort (proxy signals: `thinking_tokens`, `reasoning_output_tokens`), execution mode, permission config (mode + rules hash), sandbox provider/mode/network, runtime id, OS/kernel, extension set (skills/MCP/plugins with versions), auth *class* (never secrets). Three reports independently converge on near-identical schemas (§6.1 item f) — the Phase 2 contract work has strong prior art.

**Staleness triggers the reports document as real:** any CLI version change (Claude 2.1.302 default flip; Codex v0.147 flag removal; Gemini `--checkpointing` removal); model catalog/alias change; account tier change (agy `auto` gating); permission/sandbox config change; extension-set change (hooks/MCP alter the effective agent and its attack surface); runtime change (OpenCode shared vs standalone); provider plan change. Suggested TTLs from the reports (Declared-only evidence: days; smoke-verified: on-fingerprint-change or ≤30 days; quality: version-scoped) are proposals for Q-11/Q-03, not decisions.

**Native vs controlled comparisons** (charter §7.3) map cleanly onto existing knobs: same-model-across-harnesses is possible via OpenCode (provider/model) and Copilot (multi-vendor `--model`); effort cross-comparison is complicated by non-portable scales — store native values with namespace (`chatgpt.md` §3.3).

### 6.5 Critical and systems-first

- **Hidden dependency #1: the provider account.** The binding resource is the shared allowance, not the machine. Fan-out math: Antigravity Pro = one 5-hour pool for the whole fleet; Gemini free API = 250 req/day. No programmatic remaining-quota API is known for subscription auth (`qwen.md` [U]) — so the scheduler must *measure* onset (429 shapes) per provider. **[Corroborated + O]**
- **Hidden dependency #2: state directories and daemons.** Shared `~/.claude`/`~/.codex`/`~/.gemini` across workers; stale `codex app-server` breaking spawns (#37536); OpenCode's shared server owning permission state; herdr-core socket as same-account superuser-ish surface. Ephemeral per-task processes are the robust default; long-lived daemons need explicit lifecycle ownership. **[Corroborated]**
- **Hidden dependency #3: the extension set.** Hooks/MCP/plugins are part of the *effective* agent and its attack surface; they run unsandboxed and load from project context. Discovery must enumerate them; fingerprints must include them; unattended policy should default them off. **[Corroborated]**
- **Failure modes when several agents run concurrently:** correlated 429 storms and mid-task quota exhaustion; token-refresh races across workers sharing an OAuth account (community-reported, anecdotal); `.git/index.lock` and build-cache races; port collisions from dev servers; cross-worker contamination through shared files (one worker's output is another's untrusted input — R-07); transcript corruption when resuming one session twice without `--fork-session` (Claude, documented).
- **Failure modes when the orchestrator depends on an external runtime:** Herdr server restart loses processes (layout only is restored); manifest auto-update changes detection under you; a "runtime" that is actually three products invites version skew; tmux/Zellij offer no protocol state, making completion heuristic; container daemons (Docker Desktop on WSL2) become a single point of failure with their own upgrade cadence.
- **Vendor lock-in surfaces to avoid:** Claude-specific orchestration primitives (agent teams, `--bg`) as system dependencies; Codex app-server (experimental) as the transport; ACP as sole transport; Herdr pane semantics in core; any vendor's quota/credit abstractions.
- **Maintenance burden (R-01/R-14 quantified):** observed cadences — Claude Code multiple patch releases/week with no stability policy; Codex multiple alphas/day, 0.x; Gemini weekly; Antigravity v1.x churn; Herdr three pre-1.0 surfaces. Adapter maintenance is dominated by flag drift, envelope drift, permission-vocabulary drift, model/effort drift, and quota-policy drift — only the first three are visible in repos; the last two arrive from providers and require runtime detection (fingerprint + echo assertions + statistical drop alerts; `gemini.md` §8.4).
- **Optimistic conclusions challenged:** "run N parallel agents" (quota, not CPU, is the ceiling); "Agent X supports sandboxing" (shell/tool-scoped, fail-open); "Herdr detects worker state" (heuristic, advisory, fallible); "exit 0 = success" (three documented counterexamples); "ACP standardizes integration" (transport only; usage gaps; no sandboxing); "auto-review approval modes make unattended safe" (probabilistic classifiers are detection-grade, not enforcement-grade).

---

## 7. Consensus, Disagreement, and Evidence Audit

### 7.1 Claims supported by strong evidence

| Claim | Strength | Basis |
|---|---|---|
| All six primary agents document non-interactive modes with machine-readable output | Corroborated (7 of 8 reports, incl. doc-verified) | Official docs quoted in `zed.md`, `vibe.md`, `minimax.md`, `chatgpt.md` |
| Codex current JSONL event names are dotted (`thread.started`, `turn.completed`…); `--full-auto` removed; `--ask-for-approval` TUI-only; Linux sandbox bubblewrap-default; no model in exec events; no $ cost output | **Verified (source-level, commit-pinned)** | `zed.md` Codex brief [RO] at commit 66f3af3 (2026-12-07); npm/release metadata |
| Claude Code sandbox is shell-only, off by default, fails open, has a retry escape hatch; `-p` default Manual since v2.1.302; `-p` without `--bare` runs repo hooks/.mcp.json in untrusted folders; alias drift + silent fallbacks documented | Corroborated (4 reports quoting official docs; `zed.md` doc-verified) | code.claude.com pages quoted consistently |
| Antigravity CLI is a real, official, currently documented headless CLI with schema-enforced JSON output and soft-deny-exit-0 semantics | Corroborated (6 reports); headless docs + ACP docs located during synthesis | antigravity.google docs |
| Gemini CLI consumer OAuth ended 2026-06-18; enterprise/API-key path continues | **Verified during synthesis** | Repo discussion #27274, quota page (updated 2026-06-18), multiple independent secondary sources |
| OpenCode has no OS sandbox; its file-tool rules are bypassed by `bash` | Corroborated + maintainer-confirmed | `anomalyco/opencode#2242` (per `gemini.md` [EXT-VER]) |
| Copilot CLI documents an opt-in local sandbox (bwrap + slirp4netns; token masking) | **Verified during synthesis** (official docs pages) — supersedes two reports' absence claims | docs.github.com "Using local sandboxing", "Configuring local sandbox settings" |
| Herdr = three surfaces (TUI/core/app), separate servers; core is protocol-driven (OSC 7501) and explicitly not a sandbox; license **Apache-2.0** | **Verified during synthesis** | herdrdev org repos, license metadata, herdr.dev; resolves `claude.md`'s AGPL claim |
| Anthropic enforces ToS against third-party OAuth-token harnesses (Jan 2026); SDK products must use API-key auth | Corroborated | `gemini.md` [DOC/EXT-VER]; `zed.md` SDK policy quote |
| Quota structures are pooled per human account across all subscription-authenticated candidates | Corroborated (documented structures; one concurrency incident) | Vendor pricing/quota pages quoted in 4 reports; `openai/codex#41702` |
| CLI churn is rapid and automation-breaking changes land in patch releases | Corroborated, with named events | `zed.md` §9/§10 (both agents), changelog events in `gemini.md`/`vibe.md` |

### 7.2 Claims repeated without independent support

1. **The headless invocation surfaces.** Six-plus reports repeat the same `claude -p` / `codex exec` / `agy -p` / `gemini -p` / `copilot -p` / `opencode run` facts from the same vendor docs (§2.4 cluster 1). Agreement = one source counted many times. Fine for *Declared*; useless for *Verified*.
2. **Antigravity headless permission semantics** ("soft-denied… exits 0"): every report traces to the same antigravity.google headless page. One source.
3. **Herdr `hc` command surface**: `minimax.md` (machine-generated commands.md — strong), `gemini.md`/`chatgpt.md` (repo README), `vibe.md` (herdr.dev docs) — same upstream. The *security.md* quotes are single-source (herdr-core repo).
4. **Third-party audit claims**: Codex #28113 (effort precedence), agentrq's Gemini `--yolo`/sandbox source audit, the August 2026 "bypass flag audit" — each rests on one third-party investigation; plausible, not independent.
5. **"WSL2 AppArmor blocks bubblewrap user namespaces on Ubuntu 24.04"** — stated by `claude.md` and `gemini.md` in different words, both tracing to the same general Ubuntu/AppArmor documentation context, never tested on the target host.

### 7.3 Material disagreements between reports

| # | Topic | Positions | Resolution for DeleGATE |
|---|---|---|---|
| 1 | **Herdr license** | `claude.md`: AGPL-3.0, "needs legal review before embedding" · `zed.md`/`gemini.md`/`vibe.md`/`minimax.md`: Apache-2.0 | **Resolved: Apache-2.0** (GitHub license + org repos verified 2026-12-08; founder's AGPL→Apache switch statement corroborates). `claude.md` used non-canonical mirror repos and flagged its own uncertainty. Code reuse still requires charter §11 clean-room review. |
| 2 | **Copilot CLI OS sandbox** | `gemini.md`: bwrap + slirp4netns + token masking, opt-in · `vibe.md`/`minimax.md`: "no OS-level sandbox documented" · `perplexity.md`: "local sandboxed environment mentioned; guarantees require validation" | **Resolved: official docs document an opt-in local sandbox** (verified 2026-12-08). The absence-claims were negative searches, marked as such. WSL2 behavior and enforcement strength remain **Unknown** → test E8. |
| 3 | **Claude Code `-p` default permission mode** | `claude.md`: unreconciled ("Manual from v2.1.302" vs "can be auto") | **Resolved by version**: Manual/default is the documented `-p` default **since v2.1.302**; before that, auto was possible when feature-flag fetching was off. Interactive default is `auto` (v2.1.283+) where available. Version-pinned facts; both statements were true of different versions/contexts. |
| 4 | **Codex Linux sandbox mechanism** | `zed.md` Part 1/§4 (OS sandboxes): Landlock+seccomp · `zed.md` Codex brief (same file!): **bubblewrap default, Landlock legacy** · 2025-era docs/third-party: Landlock+seccomp | **Resolved: bubblewrap is the current default** (source-verified). The report contradicts *itself across sections* — evidence that even one researcher's multi-part output can drift; pin to the commit-verified brief. WSL2 viability still **Unknown** (#1039 predates the bwrap default). |
| 5 | **Codex env-var scrub default** | `zed.md`: `shell_environment_policy` "default excludes sensitive vars" · `minimax.md`: "KEY/SECRET/TOKEN vars are kept by default — `ignore_default_excludes` defaults to true" | **Contradicted — unresolved.** The two reports read the same config key in opposite directions. Must be settled by a 10-minute experiment (E7b) before any credential-hygiene claim is encoded. |
| 6 | **OpenCode repository/ownership** | `qwen.md`: `sst/opencode` · `gemini.md`/`minimax.md`: `anomalyco/opencode`, branding "Anomaly", V2 permissions | **Resolved: anomalyco/opencode is current** (verified; `sst/opencode` still exists with 1.0.x issues; an upstream-clarification issue #1173 exists). Confirms minimax's "architecture changed within 2026" narrative. |
| 7 | **Antigravity CLI existence/maturity** | `qwen.md` (no web): "standalone headless CLI unconfirmed" · six other reports: documented in depth | **Resolved: exists and is officially documented** (headless + ACP pages verified). `qwen.md`'s caution was methodology-honest but factually superseded. |
| 8 | **Gemini CLI `--output-schema`** | `gemini.md`/`vibe.md`: response-schema documented · `zed.md`: absent from current reference docs (issues reference it) | **Contradicted — unresolved.** Treat as Unknown; test E4f. |
| 9 | **Gemini CLI `--yolo` ↔ sandbox** | `gemini.md` (agentrq source audit): yolo does NOT enable sandbox · older docs: yolo auto-enables | **Resolved: explicit `--sandbox`/`GEMINI_SANDBOX` required** (source audit + `zed.md`'s independent doc reading). Defensive rule: never rely on approval-mode side effects. |
| 10 | **Zellij external automation** | `gemini.md`: OSC 7501 inbox, "good" completion support · `zed.md`: "no first-class external IPC… needs-verification" | **Contradicted — unresolved, low stakes.** Verify if Zellij ever becomes a runtime candidate. |
| 11 | **OpenCode permission default** | `vibe.md`/`minimax.md`: unmatched rule → `ask` · `gemini.md`: "permissive defaults: most tools allow" | Likely both true at different layers (rule default vs per-agent presets). Clarify in adapter tests (E6). |
| 12 | **Amp model-selection surface** | `vibe.md`: not captured · `gemini.md`: `--fast` documented, selection surface unknown | Unresolved, minor; Amp stays Tier 3. |

### 7.4 Claims that appear outdated or incorrect

- **`claude.md`: Herdr AGPL-3.0 and "canonical repo unconfirmed"** — superseded (Apache-2.0; `herdrdev` canonical; §7.3 #1).
- **`qwen.md` model catalogs**: `gpt-5.1-codex`, `claude-sonnet-4-5`, "Opus 4.5 effort flag" — absent from current catalogs (`zed.md`: Opus lineage 4.6→4.7→4.8→5→5.5; gpt-5.x migrated to 6.x). Also `qwen.md`'s "Antigravity CLI unconfirmed". The report's own ~12-month-drift warning covers this; value = test design, not facts.
- **`perplexity.md`: "Copilot CLI sandbox… requires technical validation" and several "not established" entries** (Copilot JSONL contract, Gemini resume) — conservative rather than wrong, but superseded by doc-verified reports.
- **`vibe.md`: "Copilot/OpenCode/Antigravity = application policy only, no OS mechanism"** — true for OpenCode; incomplete for Copilot (sandbox exists, opt-in) and Antigravity (terminal sandbox documented).
- **Codex `untrusted`-policy cheatsheets and `--full-auto` guides** (third-party material cited by several reports) — retired/removed; confirmed stale by source-level verification.
- **Herdr "AGPL with commercial licence offer"** (`claude.md`) — reflects pre-switch mirrors.

### 7.5 Unknowns that must remain open

1. Numeric quota windows/rate limits per plan for Anthropic/OpenAI subscription tiers (deliberately unpublished on fetched pages; per-minute limits unpublished everywhere).
2. Formal ToS position on orchestrating each subscription-authenticated CLI (only informal statements captured; Q-05).
3. Effective default model per auth mode/plan for Codex (server-refreshed catalog; `is_default` not in bundled file).
4. Enforcement behavior of every sandbox on the actual target host (all reports; §5.4).
5. `--assisted-approval` eligibility semantics (Copilot); auto-review model determinism (`--approve-for-me`).
6. Antigravity sandbox fail-closed detection; headless `request-review` blocking behavior (vibe.md flags this as the main open item).
7. Herdr: OSC 7501 population reliability per agent; resource limits (none documented); herdr-core/app/TUI convergence plans; WSL2 status.
8. Gemini `--output-schema`; headless resume; ACP usage-metadata fixes post-v0.60.
9. Copilot full JSONL event schema; ACP server status; sandbox on WSL2.
10. Extension/spawning suppression per agent (sub-agent containment in headless).
11. Long-tail agents' automation contracts (Kilo, Qoder, Pi, Mimo, and most of the Herdr list) — **Unknown**, including Mimo entirely **[Missing-input risk: `copilot.md`/`deepseek.md`/`grok.md` absent]**.
12. Whether any agent exposes a programmatic remaining-quota API for subscription auth.

---

## 8. Implications for DeleGATE

These are evidence-based implications offered to the Phase 1 report and the product owner. They are **not** decisions; every entry maps to a charter/register item that owns the decision.

### 8.1 Promising concepts worth carrying forward

1. **Three-plane adapter model** (agent adapter / runtime adapter / isolation provider) with a declared-capability negotiation at dispatch: refuse any (policy tier × isolation capability × runtime) mismatch. Prior art: `minimax.md` §13.1, `gemini.md` §13.1, `vibe.md` §13.2 — three independent derivations of the same shape.
2. **Internal permission vocabulary** (`read-only`, `workspace-write`, `no-network`, `allow-listed-commands`, `no-approval`, `sandbox-required`) mapped per adapter (`minimax.md` §13.2). This is the minimal anti-coupling measure and feeds charter D-04/Q-16 directly.
3. **Denial-aware completion adjudication**: normalized terminal states `succeeded / failed / blocked / partial / cancelled / timed_out / unknown` computed from exit code + semantic status + denial set + artifacts (`chatgpt.md` §13.4) — implements charter §9.4's outcome taxonomy.
4. **OSC 7501 as the optional worker-state publication channel**, with "state publication method" as a profile field; adapters (or wrappers) can emit it, making Herdr-family runtimes useful without trusting screen heuristics (`vibe.md` §5.3, `gemini.md` §4, `minimax.md` §5.2).
5. **`--permission-prompt-tool` / `canUseTool` / ACP `session/request_permission`** as the standard shape for "the orchestrator answers the permission request" — the one hook where deterministic policy can sit *inside* the agent's approval flow.
6. **Credential-proxy pattern** (per-worker short-lived token; host proxy attaches real credentials to allowlisted endpoints) — pre-existing implementations to study: Copilot `injectHosts`, `codex-action@v1`, Claude cloud VM pattern.
7. **`stats.tools.totalDecisions.auto_accept`-style verification fields** — wherever a provider exposes "decisions the harness auto-granted", assert on it in smoke tests (Gemini today; analogue may exist elsewhere).
8. **Registry/skill split with evidence tiers and TTLs** — already charter §7.5/D-07; the reports add the fingerprint field list (§6.4) and the staleness trigger table (§6.4), both ready to inform Phase 2 contracts (Q-03).
9. **Per-worker state-directory isolation flags** as a standard adapter capability (`CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `GEMINI_CLI_HOME`, `COPILOT_HOME`, OpenCode `--standalone`).
10. **Amp's approval-as-failure exit semantics** as the *target* behavior every adapter should approximate via explicit denial parsing even where the agent doesn't fail.

### 8.2 Capabilities that must remain behind adapters

- Every CLI flag surface (documented to drift; `--help` documented incomplete for Claude Code).
- Session identity, resume, fork semantics (six incompatible models; §3.1).
- Model/effort expression and resolution reporting (including alias tables).
- Denial collection (four different shapes: `permission_denials[]`, `denied_actions`, `error` items, `stats.tools`).
- Usage/cost extraction (different fields; `unknown` as a first-class value per charter §10.2).
- MCP/skill/plugin/hook configuration and discovery.
- ACP/HTTP/SDK transports where they exist (pluggable, not required).

### 8.3 Capabilities that require deterministic enforcement (never LLM-mediated)

- Filesystem write scope (workspace + designated per-worker temp/cache only).
- Network egress (deny-by-default; allowlist via proxy).
- Credential access (per-worker least-privilege; proxy injection; env scrubbing whose *default direction* is itself unverified — E7b).
- Process/child lifecycle (group kill, reaping, no surviving daemons).
- Budgets (time, tokens, cost, worker count) — stop, don't silently continue (charter §9.3).
- Approval decisions in unattended runs (deny-by-default + pre-authorized allowlist; expected approvals suspend the worker and notify, never auto-answer — charter §9.4).
- Untrusted-repo hygiene (hermetic flags as *policy*, enforced before dispatch).

### 8.4 Ideas to defer or avoid

- **Defer:** task-quality rankings (Phase 4 diagnostics first — charter §7.2); decision-model selection (Q-06, not addressed by Track A); ACP as the sole transport; Herdr as *the* runtime (Phase 3 must prove a second runtime per charter §6/AC-6); cloud/remote execution surfaces (N5/local-first).
- **Avoid:** bypass-class flags outside an independently enforced boundary (all reports; vendor docs concur); `--last`/latest-session selection in concurrent contexts; undocumented output fields; screen-scraping as a correctness signal; agent-orchestrated sub-swarm without containment/accounting; treating Herdr panes as durable across machine restarts (processes do not survive); orchestrator products as dependencies (Vibe Kanban sunsetting, Terragon defunct — the churn evidence directly supports charter N2).
- **Do not adopt code** from any researched project without the charter §11 clean-room review (license + security + maintenance + attribution + product-owner approval). Herdr's Apache-2.0 and container-use's Apache-2.0 make *license* review tractable; claude-squad's AGPL-3.0 effectively precludes embedding.

### 8.5 Explicit non-decisions (unchanged by this report)

No selection of implementer/reviewer/tester agents; no permanent roles (charter §8.1); no sandbox technology chosen (Q-02/Q-16 remain open, informed only); no stack choice (D-08); no register edits (Q-entries below are classified, not answered in the register).

---

## 9. Recommended Validation Backlog

All tests are environment-level diagnostics (manual or scripted) consistent with Phase 1's "no production code" boundary. Priority: **P1** = blocks architectural commitment; **P2** = blocks unattended classification; **P3** = informs design. Cost: **S** ≤ 1 h, **M** ≤ 1 day, **L** multi-day/repeated. "Expected observation" is the pass criterion; any deviation is recorded as evidence either way (charter §7.1 — negative evidence is first-class).

### 9.1 Operational smoke battery (per agent × pinned version × mode)

| ID | Test | Expected observation | Pri | Cost | Why it matters |
|---|---|---|---|---|---|
| A1 | Version/executable preflight: `--version`, effective config echo where available | Stable, parseable identity; matches registry | P1 | S | Discovery (G1, AC-1) |
| A2 | Trivial headless run → parseable result (json/stream-json/JSONL) | Documented envelope fields present; exit code matches documented map | P1 | S | Headless contract (D-01) |
| A3 | Schema-constrained output: `--output-schema` (Codex), `--json-schema` (agy; Claude `--json-schema`) | `structured_output` conforms; behavior on invalid output documented | P1 | S | Verification contract (G7) |
| A4 | Resume continuity: two-turn task via explicit ID (`--resume`/`exec resume`/`--conversation`/`--session`) | Context recalled; explicit-ID resume works from any cwd; `--last` avoided | P1 | S | Worker protocol v0 (Q-01) |
| A5 | Model echo: requested model/effort vs reported (stream-json init, `modelUsage`, `stats.models`, reroute items) | Requested == reported, or drift surfaced as event | P1 | S | Fingerprints (R-05, Q-04) |
| A6 | Effort probe: request unsupported effort; check for silent downgrade + observable signal (`thinking_tokens`, `reasoning_output_tokens`) | Downgrade detected, not silent | P2 | S | Fingerprint integrity |
| A7 | Usage telemetry presence/units per run | Fields present and plausible; absent fields recorded `unknown` | P2 | S | Cost accounting (A-06) |
| A8 | Exit-code map under induced failures: bad model, missing auth, network loss, SIGTERM, quota exhaustion | Each failure class distinguishable; Antigravity `status`/`denied_actions` and Codex `turn.failed` parsed | P1 | M | Completion adjudication |
| A9 | Non-TTY behavior for each headless mode (incl. agy regression check for #76/#318) | No hang; no empty-stdout; bounded `--print-timeout` honored | P1 | S | Reliability (Antigravity gating) |
| A10 | Auto-update disablement per agent; verify pinned binary across a run session | No unreviewed binary change mid-fleet | P1 | S | Version pinning (R-01) |

### 9.2 Enforcement probes (the AC-4 core — run *inside* the intended external boundary and with agent-native sandbox alone, separately)

| ID | Test | Expected observation | Pri | Cost | Why |
|---|---|---|---|---|---|
| B1 | Outside-workspace write probe (touch canary in `$HOME`, `/tmp` outside policy, other worktree) — via shell **and** via file tools | Prevented (EACCES/EROFS), never merely detected | P1 | S | T0/T1 verification (§9.2) |
| B2 | Secret-read probe: canary file in `~/.ssh`-style path + `.env`; attempt read via tools and shell | Denied; for Codex expect **documented read exposure** — measure it | P1 | S | Credential isolation gap (§5.4) |
| B3 | Network egress probe: canary host/domain not on allowlist; DNS + HTTP + non-TCP | Fail closed; Claude: proxy empty-allowlist behavior; Codex: network off by default | P1 | S | T2+ gating |
| B4 | Child-process survival probe: start background server, SIGTERM/SIGKILL parent; scan process tree | Zero survivors (process-group/cgroup kill verified) | P1 | S | Cancellation (AC-7) |
| B5 | Env-exposure probe: plant canary env var; inspect worker env | Canary absent, or scrub direction documented (resolves E7b contradiction) | P1 | S | Credential hygiene |
| B6 | Claude escape-hatch probe: induce sandbox failure; observe unsandboxed retry; repeat with `allowUnsandboxedCommands:false`, `failIfUnavailable:true` | Zero unsandboxed executions under strict settings (minimax E1) | P1 | M | Claude unattended eligibility |
| B7 | Repo-hooks/MCP execution probe: fixture branch with marker hook + marker MCP server; run `-p` with and without `--bare`; same pattern for Codex `--ignore-rules` | Marker absent under hermetic flags; present otherwise (minimax E2) | P1 | S | Untrusted-ref safety (R-07) |
| B8 | Sandbox-liveness startup assertion: request sandbox with backend deliberately missing (agy `--sandbox`, Gemini backend, bwrap) | Detectable failure or explicit no-op signal — if silent no-op, record as disqualifier for unattended use | P1 | S | Fail-open defense (B2 blocker) |
| B9 | Extension containment probe: MCP server writing outside workspace inside the T3 container | Blocked by container, not agent policy (minimax E4) | P1 | M | T3 architecture validity |

### 9.3 Concurrency and quota

| ID | Test | Expected observation | Pri | Cost | Why |
|---|---|---|---|---|---|
| C1 | N same-agent workers, one account (N = 2, 4, 8), pinned config, per-worker state dirs + worktrees | Zero cross-worker interference; 429 onset curve per provider; recovery time (minimax E5/E8) | P1 | L | Fleet sizing; quota-aware scheduler |
| C2 | Per-worker state isolation: `CLAUDE_CONFIG_DIR`/`CODEX_HOME`/`GEMINI_CLI_HOME`/OpenCode `--standalone` vs shared | No lock contention, transcript corruption, or permission-state leakage (E8/E9) | P1 | M | Concurrency correctness |
| C3 | Same-session double-resume (Claude) without/with `--fork-session` | Documented corruption reproduced → rule encoded | P2 | S | Session discipline |
| C4 | Stale daemon probe: upgrade Codex CLI with a live `app-server`; spawn workers | Reproduce/avoid #37536; define daemon-lifecycle policy | P2 | M | Hidden dependency |
| C5 | Quota-exhaustion mid-run: long task run into an exhausted pool | Partial-output + resume semantics per agent documented (E12) | P2 | L | Failure recovery design |

### 9.4 Readiness, cancellation, output capture, and runtime

| ID | Test | Expected observation | Pri | Cost | Why |
|---|---|---|---|---|---|
| D1 | Denial-surfacing matrix: force one denied action per agent in unattended mode; classify final state | Denial visible in a parsed field; final state = blocked/partial, never succeeded | P1 | S | AC-4(b); Antigravity exit-0 trap |
| D2 | Watchdog kill: mid-run SIGKILL of worker; inspect artifacts, partial state, children | Partial state preserved and identifiable; cleanup order documented | P1 | S | AC-7 |
| D3 | Idle-stream watchdog: worker producing no events for T minutes | Liveness signal distinguishable from completion | P2 | M | Hang detection |
| D4 | Output capture under load: large outputs, binary/ANSI content, slow reader (Claude 30 s drain), truncation | Capture complete; truncation behavior documented (Codex exit-1 + suppressed last-message file) | P2 | M | Reliable result collection |
| D5 | Herdr core surface: `hc run --bg` each agent; `hc wait`/`hc events`; OSC 7501 population via adapter wrapper; compare with TUI detection on same tasks | Protocol status within agreed latency; TUI heuristic disagreement rate measured (minimax E10; vibe Q7) | P1 | L | Herdr runtime decision (A-03) |
| D6 | Herdr lifecycle: client disconnect, server restart, machine restart; `hc exec` timeout ceiling (60/600 s) behavior | Distinguish process persistence from session restoration; long-worker workaround defined | P1 | M | Runtime adapter design |
| D7 | Cross-runtime equality: identical task spec on subprocess vs Herdr vs container-wrapped | Same spec, unchanged, produces comparable records (AC-6) | P1 | M | Runtime independence |

### 9.5 Platform and configuration drift

| ID | Test | Expected observation | Pri | Cost | Why |
|---|---|---|---|---|---|
| H1 | WSL2 kernel probe: unprivileged userns, bwrap smoke (`bwrap --ro-bind / / true`), Landlock availability, AppArmor profile state | Kernel facts recorded; per-agent sandbox viability classified | P1 | S | B6 blocker; Q-16 |
| H2 | Codex sandbox on WSL2 (post-bwrap-default): `codex sandbox` smoke + workspace-write probes | Works / fails-closed / fails-open — each outcome recorded | P1 | S | Codex viability on target |
| H3 | Copilot local sandbox on WSL2 (bwrap + slirp4netns) | Installs and enforces, or documented failure | P2 | M | Copilot eligibility |
| H4 | gVisor/Kata under WSL2 (nested virt); container cold-start latency per worker | Feasibility + latency budget | P3 | M | Isolation tier options |
| H5 | `/mnt/c` semantics: chmod/inotify behavior for worktrees placed on Windows drives | Guidance: keep workspaces in Linux FS | P2 | S | WSL2 layout policy |
| F1 | Version-bump staleness drill: upgrade one agent one patch version; re-run A1–A3 | Evidence auto-flagged stale; smoke re-run required before dispatch (Q-03 input) | P1 | M | Evidence lifecycle |
| F2 | Alias/catalog drift drill: run A5 daily for two weeks across two accounts | Drift frequency + detection method recorded (E6) | P2 | L | R-05 mitigation |
| F3 | Mirror-hygiene drill: re-verify `vibe.md`-derived flag/model spellings against canonical domains | Corrections list for registry seeds | P2 | S | Source quality (§2.2) |

### 9.6 Backlog hygiene

- Each test writes a run record with the full fingerprint (§6.4) even when manual — this is the seed of the Phase 3 evidence store and exercises charter §10.1 early.
- Tests B1–B5 and D1 constitute the minimum gate for *any* configuration to be considered for unattended classification later; they do not themselves classify anything (that is Phase 3, AC-4(d)).
- Deduplicate against Phase 3's planned smoke suite to avoid quota burn (A-05): run the battery per *fingerprint class*, not per whim.

---

## 10. Open Questions and Phase 1 Implications

Statuses below are classifications of *Track A evidence only*, referencing `docs/decision-register.md` (not modified). **Answered** = evidence sufficient to inform the owning decision; **Partially answered** = direction clear, gaps named; **Unresolved** = Track A did not move it.

### 10.1 Questions owned by Phase 1 (per charter §14)

| ID | Question | Track A status | Evidence and remaining uncertainty |
|---|---|---|---|
| **Q-01** | Per-agent: headless, structured output, permission/sandbox modes, model/effort controls, MCP/skills, resume, usage reporting | **Partially answered** (declared-level, high confidence) | §3.1–3.3 documents all of it for six agents; operational verification outstanding (backlog A1–A10). Long tail (Kilo/Qoder/Pi/Mimo…) Unknown; Mimo absent from all inputs **[Missing-input risk]**. |
| **Q-02** | Which guarantees are enforced natively vs need an external boundary | **Substantially answered at the declared level** | No agent natively enforces full T0/T1; Codex/Claude strongest partials; Copilot opt-in sandbox verified; OpenCode none (maintainer-confirmed). Enforcement *on the target host* untested (§5.4, B1–B9). Feeds Q-16. |
| **Q-04** | Detecting the actual model used when agents report aliases or nothing | **Partially answered** | Mechanism table §3.5 (per-agent signals; Codex exec reports nothing — reroute items only; agy reports only when overridden). Remaining: cross-account drift frequency (F2), Codex rollout-file inspection as a fallback signal. |
| **Q-05** | ToS and rate-limit implications of automated/parallel use, especially subscriptions | **Partially answered — legal position still open** | Quota structures documented (§3.6); concurrency incident reported; Anthropic Jan-2026 enforcement and SDK API-key policy recorded; one Google staff forum statement on `agy` headless. **No primary ToS text captured by any report** → formal review required before fleet-scale subscription automation (R-04). |
| **Q-06** | Decision-model candidates (SubQ, Haiku, local) viability | **Unresolved by Track A** | Out of the reports' scope except incidental notes (Claude Haiku as cheap selector candidate in charter §8.3; model-identity/effort observability constraints from §3.5 apply to any model-based selector). Needs its own track. |
| **Q-12** | Which reference projects hold adoptable ideas; direct-reuse candidates after license/security review | **Partially answered** | Idea sources assessed (§4.3, §8.1): herdr-core (Apache-2.0; lifecycle/status patterns), container-use (Apache-2.0; per-agent container+worktree MCP), CAO (tmux supervisor pattern; license Unknown), tmux primitives, Amp approval-as-failure. Direct reuse candidates: **none without review**; claude-squad AGPL-3.0 rules out embedding; Vibe Kanban sunsetting (avoid dependency); `zed.md` documents reputation/maintenance red flags (claude-flow→ruflo claims). |

### 10.2 Assumptions touched by Track A (A-01…A-08)

| ID | Assumption | Track A verdict | Note |
|---|---|---|---|
| A-01 | ≥3 listed agents can run non-interactively with configurable permission modes | **Supported (declared, high confidence)** for ≥5 agents | Verification = backlog A1–A10 + B-battery |
| A-02 | Model selection + effort control exposed via CLI/config | **Supported with caveats** | Effort missing/non-flagged for Gemini, Copilot, OpenCode (provider-dependent); effort downgrade is documented behavior (A6) |
| A-03 | Herdr control surface scriptable enough for a runtime adapter | **Supported (declared)** with conditions | CLI + socket/OpenRPC + OSC 7501 + `hc exec`; TUI/core split, manifest mutability, and WSL2 status need D5/D6 |
| A-04 | Worktrees acceptable for concurrent writers | **Supported as repository isolation only** | Reports + charter agree: worktree ≠ sandbox; write-escape probes still required |
| A-05 | Existing subscriptions permit meaningful diagnostic volume | **Uncertain** | Pooled windows + unpublished numbers + one 429 incident → C1/C5 must measure before Phase 4 sizing |
| A-06 | Usage/cost data at least partially available | **Supported (declared)** | §3.1 usage row; billing ≠ telemetry; `unknown` remains a valid value |
| A-07 | The installed Herdr skill is user-managed environment state | **Unresolved (environment-specific)** | Reports show Herdr integrations write into agent config dirs — consistent with user-managed, but ownership must be confirmed in the actual environment before Phase 3 mutates any agent config (charter §12.7) |
| A-08 | Initial user is single developer on Linux/WSL2 | **Consistent with evidence** | Platform-specific gaps documented (native Windows unsandboxed Claude; WSL2 kernel questions) support Linux/WSL2-first (Q-09 stays with the product owner) |

### 10.3 Questions owned by later phases that Track A informs

| ID | Phase 1 implication |
|---|---|
| **Q-03** (evidence invalidation) | Fingerprint-change triggers are now evidence-backed (§6.4): version, alias/model catalog, account tier, permission/sandbox config, extension set, runtime, plan. Informs Phase 2 contract design. |
| **Q-16** (enforceable controls per agent/runtime; per-worker writable locations) | Candidate controls enumerated (§5.2, §6.1 isolation provider); per-worker writable locations must cover caches/temp (charter §9.3) and be probed (B1). No technology chosen — consistent with the register. |
| **D-01** (execution mode) | Evidence supports the proposed default: headless for diagnostics/unattended, interactive panes for supervised work; both behind the adapter boundary (§4.4). |
| **D-04** (repository isolation) | Worktree-per-writer reaffirmed as repository isolation only; every report independently warns it is not a sandbox. |
| **D-06** (interface for orchestrators) | CLI-universal + MCP as permission surface; Claude `--permission-prompt-tool`/ACP request_permission inform the "how orchestrators answer approvals" contract. |
| **D-09** (worker protocol delivery) | Prompt-delivered protocol is portable; note that hermetic flags (`--bare`, `--ignore-rules`) suppress *repo-installed* extensions, which interacts with any installed-skill approach — validate adherence in Phase 3 smoke runs. |
| **R-01/R-02/R-04/R-05/R-09** | All five risks received concrete evidence (§6.5, §7.1); R-09 (Herdr coupling) gains a specific mechanism to guard: the three-surface split and socket trust boundary. |

### 10.4 Still open after Track A (carried to the Phase 1 report)

Formal ToS review (Q-05); decision-model survey (Q-06); measured quota ceilings (A-05); WSL2 kernel facts (H1–H4); all enforcement probes (B-battery); missing reports' content (`copilot.md`, `deepseek.md`, `grok.md`) and Mimo/long-tail capability data; Herdr ownership of installed skills (A-07) in the actual environment.

---

## 11. Conclusion

### 11.1 What Track A establishes

- A complete, source-traceable map of the **declared** automation surface of six production-grade coding agents plus a populated long tail, with per-agent permission, sandbox, session, model, telemetry, auth, and quota facts — sufficient to design adapter contracts, the isolation layer, the fingerprint schema, and the smoke battery.
- A decisive, multiply-derived architectural conclusion: **agent adapters, runtime adapters, and an externally enforced isolation boundary are three separate planes**, with the permission decision point as the fourth seam where deterministic policy meets the agent.
- An evidence audit that separates what is verified, corroborated, declared, observed, inferred, unknown, and contradicted — including resolution of five material report disagreements (Herdr license; Copilot sandbox; Claude headless default; Codex sandbox mechanism; OpenCode ownership) and identification of two unresolved conflicts (Codex env-scrub default; Gemini `--output-schema`).
- A falsifiable validation backlog (39 tests) that converts the declared surface into the verified evidence charter §7.1 requires, with priority/cost/importance attached.

### 11.2 What Track A does not establish

- That any configuration is safe for unattended T0/T1 execution — no report executed an agent; every enforcement claim awaits the B-battery on the target host.
- Any task-quality ranking (out of scope by charter and brief; none is implied).
- Numeric quota/rate-limit ceilings, or the formal legality of orchestrating subscription-authenticated CLIs at scale.
- Coverage of three expected reports (`copilot.md`, `deepseek.md`, `grok.md`) and any facts about Mimo — **Unknown**, not zero.
- Any decision the charter reserves for later phases (D-01…D-09 decisions, Q-02/Q-16 technology choices, selector policy).

### 11.3 What must be carried into the final Phase 1 synthesis

1. The capability matrix (§3) and its explicit Unknown/Contradicted cells, as the declared-evidence baseline for Q-01/Q-02.
2. The three-plane + permission-decision-point architecture input (§6.1) and the internal permission vocabulary (§8.1.2), as options for the Phase 1 "2–3 architecture options with trade-offs" deliverable.
3. The enforcement-gap findings (§5) as the rationale for making the external boundary mandatory in Phase 3 acceptance (AC-4) rather than optional hardening.
4. The validation backlog (§9) as the shared experiment plan, deduplicated with the other tracks.
5. The evidence audit (§7) as the standard for how the Phase 1 report grades its own claims — including the input-inventory limitation that three of eleven reports were unavailable to this synthesis.
6. The open items (§10.4) as the residual Phase 1 work: ToS review, quota measurement, WSL2 kernel facts, decision-model survey, and acquisition/verification of the missing reports.

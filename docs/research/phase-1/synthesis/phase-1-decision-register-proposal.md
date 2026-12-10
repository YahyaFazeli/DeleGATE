# DeleGATE — Phase 1 Decision Register Proposal

| | |
|---|---|
| **Authoritative Register** | [docs/decision-register.md](../../../decision-register.md) (unmodified per Phase 1 scope) |
| **Companion To** | [phase-1-final-synthesis.md](phase-1-final-synthesis.md), [phase-1-evidence-and-gap-register.md](phase-1-evidence-and-gap-register.md) |
| **Date** | 2026-12-09 |
| **Purpose** | Maps Phase 1 evidence strictly to existing IDs in `docs/decision-register.md` (`D-01..D-09`, `A-01..A-08`, `Q-01..Q-16`, `R-01..R-14`) and proposes status updates and new candidate entries for Product-Owner approval at the Phase 1→2 gate. |

---

## 1. Currently Accepted Decisions in `docs/decision-register.md`

Per direct inspection of [docs/decision-register.md](../../../decision-register.md):
- **Currently Accepted Decisions:** **None (0 of 9)**. All nine decisions currently hold status `Proposed` (`D-01..D-05`, `D-07`, `D-09`) or `Open` (`D-06`, `D-08`).
- Phase 1 does not alter `docs/decision-register.md`; all recommendations below are **proposals** awaiting Product-Owner ratification at the Phase 1→2 gate or during Phase 2.

---

## 2. Proposed Status Updates to Existing Decisions (`D-01` – `D-09`)

| ID | Topic | Current Status (`decision-register.md`) | Proposed Status / Phase 2 Direction | Evidence Summary & Rationale | Owner Phase |
|---|---|---|---|---|---|
| **D-01** | Worker execution mode | `Proposed` | **Keep `Proposed` — Ready to Accept in P2** (Headless default for diagnostics/unattended; interactive PTY/Herdr for supervised) | Track A + local `--help` confirm headless JSON/JSONL on `codex`, `agy`, `copilot`, plus documented `claude -p`, `gemini -p`, `opencode run`. Soft-denial/hang edge cases need `V-03`. | P1 (evid) → P2 (decide) |
| **D-02** | Registry and record storage | `Proposed` | **Keep `Proposed` — Ready for P2 Schema Design** (Git-versioned YAML/JSON catalogs/suites + local JSONL/SQLite store) | Track B/C confirm hybrid split; `herdr`/`codex` use JSONL+SQLite patterns; avoids Dolt/server sprawl (`Gas Town` lesson). Exact purge mechanics linked to `Q-15`. | P2 |
| **D-03** | Orchestrator architecture | `Proposed` | **Keep `Proposed` — Strongest Consensus for P2 Acceptance** (Option B: Hybrid Deterministic Core; LLM orchestrator as proposal-only client) | 7/8 Track B reports + `claude-delegate-skill` + `CAO` + `ADRA` + Track A/C converge on deterministic enforcement independent of LLM compliance. | P2 |
| **D-04** | Repository isolation mechanism | `Proposed` | **Keep `Proposed` — Refine Caveat for P2** (Worktree/branch per writer paired with mandatory external `IsolationProvider` for T0/T1 unattended) | Unanimously corroborated that worktrees isolate Git state only; local `bwrap` failed (`Operation not permitted`) in container → container/verified-sandbox fallback required (`V-01`/`V-02`). | P2 |
| **D-05** | Default selection mode | `Proposed` | **Keep `Proposed` — Ready for P2 Acceptance** (Pins + Rules + Verified Evidence + Effort-as-Escalation; learned/external selectors opt-in P6) | Track C shows `LLMRouterBench` failing to beat best-single on 400K instances, zero coding-routing lift evidence, SubQ ZDR conflict, and 42x effort-escalation ROI. Cold-start default to be ratified in P2. | P2 (init), P6 (rev) |
| **D-06** | Interface exposed to orchestrators/humans | `Open` | **Propose Default: CLI with Structured JSON Primary; Thin Skills; Optional MCP in P5+** | CLI works universally without mutating user configs or adding MCP permission surfaces; `codex mcp-server` was removed. | P2 |
| **D-07** | Generating skills from the registry | `Proposed` | **Keep `Proposed` — Reinforced by Observed Prose Rot** (Thin procedural skills querying registry; zero hand-copied facts) | Track B observed intra-repo model rot (`skill-codex` README vs `SKILL.md`); Track A observed rapid CLI churn (`agy 1.5.26` vs `1.5.25` in 2 days). | P2 (approach), P5 (impl) |
| **D-08** | Technology stack | `Open` | **Keep `Open` — Narrowed Criteria for P2 ADR** (Python stdlib/typed CLI vs Go/Rust compiled single binary) | Host has `Python 3.14.4`, `Go 1.26.8`, `Node v22.22.1`, `Docker 29.10.1`. `claude-delegate-skill` proved stdlib Python speed; `herdr`/`codex` use Rust/Go. Decide in P2 ADR. | P2 |
| **D-09** | Delivering the worker protocol | `Proposed` | **Keep `Proposed` — Ready for P2 Acceptance** (Prompt-delivered by default; installed skills optional) | Matches `adversarial-peers`/`delegate-skills` portability and Charter §12.7 non-mutation rule; adherence measured in P3 smoke runs. | P2 |

---

## 3. Proposed Updates to Assumptions (`A-01` – `A-08`)

| ID | Assumption | Current Status | Proposed Phase 1 Assessment | Validation Needed |
|---|---|---|---|---|
| **A-01** | ≥3 listed agents run non-interactively with configurable permission modes | Unverified | **Partially Supported (Documentary/CLI-flag level for 6 agents); Bounded Permission Enforcement Unverified** | `V-02`, `V-03` (P0) |
| **A-02** | Agents expose model selection and effort/reasoning controls | Unverified | **Supported with Caveats** (`claude`, `codex`, `agy`, and newly observed `copilot 1.0.121 --reasoning-effort`; `gemini` config-only; silent downgrades & absent `codex` echo) | `V-03` (P0) |
| **A-03** | Herdr control surface scriptable enough for runtime adapter | Unverified | **Supported at Documentation Level (`herdr 0.9.5` + `hc 0.1.23` OpenRPC + OSC 7501); Live Scriptability Unverified** | `V-04` (P1) |
| **A-04** | Git worktrees acceptable for concurrent writers | Unverified | **Supported for Repo Isolation Only** (universal pattern; hydration `.worktreeinclude` & `.git/index.lock` contention need sizing; never a sandbox) | `V-05` (P1) |
| **A-05** | Existing subscriptions/quotas permit meaningful diagnostic volume | Unverified | **At Risk / Uncertain** (pooled 5h/weekly human-account caps; 429 at 4–5 workers reported; 15x multi-agent multipliers; mid-band filter cuts cost 44–70%) | `V-05` + PO quota budget (P1/P4) |
| **A-06** | Usage/cost data at least partially available | Unverified | **Partially Supported** (`claude` `$` estimate, `codex`/`agy`/`gemini` tokens, `copilot --usage-output-file`; `unknown` must remain first-class) | `V-03` (P0) |
| **A-07** | Installed Herdr skill is user-managed environment state | Unverified | **Open — Requires Product-Owner Confirmation** on primary host (`~/.config/herdr` absent in container) | PO confirmation before P3 |
| **A-08** | Initial user is single developer on Linux/WSL2 | Unverified | **Consistent with Evidence** (Windows Claude unsandboxed, Gemini `icacls` side effects; container `bwrap` failed → test primary WSL2 host) | PO confirmation (`Q-09`) + `V-01` |

---

## 4. Proposed Status Updates to Open Questions (`Q-01` – `Q-16`)

| ID | Question (Short) | Owner Phase | Proposed Status After Phase 1 | Remaining Gap / Next Action |
|---|---|---|---|---|
| **Q-01** | Per-agent headless, structured output, permission/sandbox, model/effort, MCP/skills, resume, usage | 1 | **Answered (Documentary + Local `--help`); Pending Live Operational Verification** | `V-03` on installed primary-host CLIs (`claude`, `gemini`, `codex`, `agy`, `copilot`, `opencode`). |
| **Q-02** | Native vs external permission/sandbox guarantees | 1 | **Answered (Design Level: None enforces full T0/T1 natively → External Isolation Required)** | `V-01`, `V-02` boundary probes on primary WSL2 host. |
| **Q-03** | Fingerprint invalidation triggers & stale weighting | 2, 4 | **Substantially Informed (14-field fingerprint + 8 event triggers ready for P2 contract)** | Patch-release tolerance & TTL backstop calibrated in P4 (`V-07`). |
| **Q-04** | Detecting actual resolved model | 1 | **Answered (Mechanisms Mapped: `claude` init, `gemini` stream-json, `agy` override-only, `codex` absent/reroute-error)** | `V-03` rollout-file fallback check & silent-reroute rate audit. |
| **Q-05** | ToS & rate-limit implications of automated/parallel use | 1 | **Partially Answered — Open for PO Risk Acceptance** (Google `agy` Clause 6 allows unmodified `agy -p`/ACP; Anthropic limits OAuth token to native CLI/personal CI; pooled 429s) | Formal PO risk acceptance + concurrency caps + API-key fallback. |
| **Q-06** | Decision-model candidates (SubQ, Haiku, local) viability | 1 (surv), 6 (eval) | **Survey Complete (Phase 1 Scope Met); Empirical Eval Deferred to P6** (SubQ `$0.04/1M` + ZDR conflict; zero coding-routing lift evidence; Haiku/local unbenchmarked) | `V-08` offline replay + written ZDR gate in Phase 6. |
| **Q-07** | Per-project state location & git commit policy | 2 | **Informed (`.delegate/` vs `$XDG_DATA_HOME` + untrusted-repo trust gate)** | Decide in Phase 2 (`Charter §11` forbids personal data in git). |
| **Q-08** | Minimum viable `TaskSpec` format | 2 | **Informed (`sdd-parallel`, `delegate-skills`, Charter §4/§8.2 field sets)** | Design & validate in Phase 2 without workflow-language bloat. |
| **Q-09** | Native macOS/Windows required for v1 or Linux/WSL2 sufficient | PO (by P2) | **Informed (Linux/WSL2 strongly favored for v1; Windows/macOS have documented sandbox gaps)** | Product-Owner decision by Phase 2. |
| **Q-10** | Priority task categories for Phase 4 suites | PO (by P4) | **Informed (17-category Track C taxonomy available)** | Product-Owner prioritization by Phase 4. |
| **Q-11** | Numeric "verified" thresholds & reproducibility tolerance | 2, 4 | **Methodologically Informed (Wilson/task-clustered intervals, `pass^k`, 62–76% between-task variance)** | Calibrate empirically via `V-07` noise-floor run in P2/P4. |
| **Q-12** | Reference projects: reusable ideas vs direct adoption | 1 | **Answered (Patterns-Only Clean-Room Reuse; Zero Direct Platform Adoption)** | License/security check (`Charter §11`) if any small wrapper code is ever reconsidered. |
| **Q-13** | Orchestrator in same user session vs separate session | 2 | **Informed (`claude-delegate-skill`/EGM favor separate context for independence; CLI works in both)** | Decide UX vs isolation trade-off in Phase 2. |
| **Q-14** | Integration approval model (human vs auto-staging) | PO (by P5) | **Informed (`claude-delegate-skill` TTY approve; `gitagent` staging)** | Product-Owner decision by Phase 5. |
| **Q-15** | Privacy, retention, secret purge & non-disclosure tombstones | 2 | **Open (Charter §10.2 constraints + diff-scoped secret scan precedent)** | Specify retention TTLs & purge/tombstone mechanism in Phase 2. |
| **Q-16** | Enforceable controls per agent/runtime & designated writable paths | 2 | **Requirements & Probe Spec Ready (`V-01`/`V-02`); Tech Selection Pending Primary WSL2 Check** | Run `V-01`/`V-02` on primary WSL2 host; select container/`bwrap` stack in Phase 2. |

---

## 5. Proposed Updates to Risks (`R-01` – `R-14`)

- **Confirmed High-Likelihood / High-Impact:**
  - `R-01` (CLI volatility: confirmed by `agy 1.5.26` vs `1.5.25`, Codex dotted JSONL & removed flags, Claude patch-release flips).
  - `R-02` (Unattended feasibility: confirmed—no agent natively isolates full T0/T1; `bwrap` failed locally; `agy` exits 0 on soft-denials; `copilot` built-in edits unsandboxed).
  - `R-04` (ToS/rate-limits: pooled accounts + 429 at 4–5 workers; `agy`/Anthropic OAuth boundaries).
  - `R-05` (Opaque model identity: Codex `exec` omits model; `agy` omits default; Claude silent fallback chains).
  - `R-06` (Scope creep: 2025–2026 platform graveyard proves necessity of narrow Option B vertical slice).
  - `R-07` (Prompt injection: Claude `-p` runs repo hooks/MCPs without `--bare`; ClawHub 49.6% vulnerable skills study).
  - `R-10` (LLM-judge bias: <25% TNR agreeableness, position/style/self-preference biases).
  - `R-12` (Benchmark contamination: 59.4% SWE-bench Verified flaws, 19.78% SWE-ABS false passes, 63% gold-patch retrieval).
- **Mitigated / Clarified:**
  - `R-09` (Herdr coupling: mitigated by Option B `RuntimeAdapter` + `DirectSubprocess` second runtime + Apache-2.0 confirmation).
  - `R-13` (Licensing: mitigated by clean-room posture + verified licenses; `cli-agent-skills` and `claude-squad` excluded).

---

## 6. Candidate New Decision Entries for Phase 2 Consideration

*(Listed separately from existing `D-01..D-09` per register rules; no new permanent IDs are invented here until Product-Owner approval.)*

1. **Candidate New Decision — Execution Isolation Provider Contract (`T0–T3` Enforcement Layer):**
   - *Context:* Phase 1 proved agent-native sandboxes are incomplete/fail-open and worktrees do not isolate processes, network, credentials, or extensions (`EV-02`, `EV-03`, `EV-10`).
   - *Alternatives:* (a) Rootless container/microVM per worker as universal unattended default; (b) Verified OS sandbox (`bwrap`/Seatbelt) where kernel permits + container fallback; (c) Supervised-only mode when neither holds.
   - *Proposed Direction:* Abstract an explicit `IsolationProvider` plane alongside `AgentAdapter` and `RuntimeAdapter`, gated by startup canary probes (`V-01`/`V-02`).
2. **Candidate New Decision — Provider-Level Quota & Concurrency Guard:**
   - *Context:* Subscription allowances pool across all spawned workers per human account (`EV-12`, `EV-13`), making concurrency a provider-level budget rather than CPU-bound.
   - *Proposed Direction:* Enforce configurable per-provider concurrency caps in the Deterministic Core, distinguish `unavailable/rate_limited` from task `failed`, and support API-key + credential-proxy fallback.
3. **Candidate New Decision — Hermetic & Non-Recursion Defaults for Unattended Workers:**
   - *Context:* Unattended workers run repo hooks/MCPs (`claude -p` without `--bare`) or spawn uncounted sub-swarms (`agy /swarm`, `codex` collab, `claude` agent teams).
   - *Proposed Direction:* Default unattended runs to hermetic extension suppression (`--bare`, `--ignore-rules`, per-worker config homes) and `spawning_allowed = false` unless explicitly authorized in policy.

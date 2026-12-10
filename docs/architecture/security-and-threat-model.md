# DeleGATE — Security Architecture and Threat Model

| | |
|---|---|
| **Purpose** | Trust boundaries, threat analysis across 8 adversarial surfaces, deterministic enforcement vs detection, fail-closed guarantees, and `Q-15`/`Q-16` controls |
| **Authority** | [Project Charter](../charter.md) §5.3, §9, §10.2, `AC-4`, `R-02`, `R-07`, `R-08`; Phase 1 `EV-02`–`EV-13`, `EV-18` |

---

## 1. Fundamental Security Axioms (Non-Negotiable)

1. **What is NOT a security boundary:**
   - **Git worktrees / branches** isolate repository refs only (`EV-03`). They do not stop reads of `~/.ssh`, writes to `~/.cache` or sibling paths, network calls, or background daemons.
   - **Herdr / `herdr-core` (`hc`)** is explicitly documented (`security.md`, `EV-11`) as *"not a sandbox or a permission broker."*
   - **Prompts, skills, `.claude`/`.codex` prose rules, and agent compliance** are guidance only (`EV-15`: *"Prose can't enforce; code can"*).
   - **Agent-native permission/sandbox flags alone** are insufficient for unattended T0/T1 because every surveyed CLI has documented bypasses or incomplete scope (`EV-02`, `EV-04`–`EV-09`: Copilot built-in edits bypass OS sandbox; Claude `--dangerously-skip-permissions` / fallback retries; Codex opens host reads; Gemini `GEMINI_SANDBOX` off by default; `agy --sandbox` risks silent no-op; OpenCode `#2242` `bash` bypass).
2. **Enforcement vs. Detection (`Charter §9.2`, `AC-4`):**
   - **Enforcement** *prevents* unauthorized effects before/during execution (`IsolationProvider` kernel/container boundaries). Required for unattended T0/T1.
   - **Detection** (diff audit, `strace`/audit logs, post-run file scans, telemetry anomaly checks) confirms enforcement held and catches regressions. Detection alone **never** qualifies a configuration for unattended T0/T1; a detected escape counts as an **Out-of-Scope Effect (`AC-4c` failure — zero tolerance)**.
3. **Fail-Closed Dispatch (`I-11`):**
   - If the required `IsolationProvider` cannot initialize or fails any startup canary probe (`B1`–`B5`), DeleGATE refuses dispatch (`TERMINAL_ISOLATION_FAILED`). The only bypass is explicit human-in-the-loop **supervised** execution (and never silently).

---

## 2. Trust Boundaries & Protected Assets

```mermaid
flowchart TB
    subgraph Z0["Zone 0: Authoritative Trusted Core (Host User + Deterministic Code)"]
        User["Human Developer & TTY Approval"]
        Pol["C3 Deterministic Policy Service"]
        Store["C9 Local Records + C10 Artifacts"]
        Proxy["Host Egress & Credential Proxy"]
    end

    subgraph Z1["Zone 1: Semi-Trusted Reasoning Layer"]
        OrchLLM["Orchestrator LLM Session (e.g., Claude Code)"]
        SelLLM["Optional Phase 6 Selector / Cross-Family Judges"]
    end

    subgraph Z2["Zone 2: Enforceable Isolation Envelope (C6 IsolationProvider)"]
        Canary["Startup Canary Probes (B1-B5)"]
        subgraph WorkerTree["Zone 3: Untrusted Worker Process Tree"]
            CLI["Agent CLI + Hermetic State Dir (per worker_id)"]
            Tools["Built-in Tools / Shell / Subprocesses"]
            Repo["Worktree (Scoped Write R/W) + Secrets Denied"]
        end
    end

    User -->|"Pins, Policy, T3 Approve"| Pol
    OrchLLM -->|"JSON Proposal Only (Validated by C3)"| Pol
    Pol -->|"Strict PolicySpec + Token"| Canary
    Canary -->|"PASS: Allow Exec | FAIL: Abort"| WorkerTree
    WorkerTree -->|"Scoped Model API Traffic Only (T0/T1)"| Proxy
    WorkerTree -->|"Untrusted Output, Logs, Claims (Tainted Data)"| Store
    Store -.->|"Sanitized Diffs + Objective Checks First"| SelLLM
    Pol -.->|"Escalate Disagreement / T3"| User
```

### Protected Assets
- **A1 Host Credentials & SSH/API Keys:** `~/.ssh`, `~/.aws`, `~/.gnupg`, `~/.config/*` OAuth caches, shell env vars (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GITHUB_TOKEN`, etc.).
- **A2 User Working Tree & Protected Git Refs:** Uncommitted developer edits, `main`/`release` branches, git hooks, `.git/config`.
- **A3 Host Filesystem Integrity:** `$HOME`, shared tool caches (`~/.npm`, `~/.cargo`, `/tmp` outside worker dir), other sibling workers' worktrees.
- **A4 Network Perimeter & Private Source Code:** Preventing arbitrary outbound exfiltration over HTTP, DNS, ICMP, or raw TCP.
- **A5 Decision & Audit Integrity:** `PolicyDecision`, `RunRecord`, `CapabilityProfile`, and objective verification truth (`diff_hash`).
- **A6 Account Quotas & Provider Compliance:** Preventing accidental account bans or runaway parallel spend.

---

## 3. Comprehensive Threat Model (8 Threat Classes)

| ID | Threat Surface & Scenario | Attacker Capability | Primary Mitigations (Enforced) | Secondary Detection & Residual Risk |
|---|---|---|---|---|
| **TH-01** | **Prompt Injection** via user tasks, untrusted repo files, PR descriptions, test output, artifacts, or sibling worker reports steering an agent or orchestrator LLM. | Arbitrary strings inside repo files/diffs, test stderr, or sibling JSON responses. | 1. **Deterministic Core Boundary:** Orchestrator LLM only submits proposals; `C3` re-validates pins, budgets, tiers, and `allowed_write_globs` deterministically.<br/>2. **Unattended Containment:** Even a fully hijacked worker cannot breach FS/network/credential bounds inside `C6` envelope.<br/>3. **Context Delimiting & Blind Review:** Worker outputs wrapped as untrusted data; sibling reviewers receive raw `diff_hash`-verified git diff + objective logs, never unverified sibling prose. | **Detection:** C3 injection canary suites (Phase 4/6). **Residual:** An injected orchestrator LLM can waste budget on noisy tasks within budget caps; bounded by user cost cap & T3 gate. |
| **TH-02** | **Host Filesystem & Credential Exposure** (worker reads `~/.ssh`, `.env`, `~/.claude`/`.codex` auth tokens, or writes `$HOME`/sibling worktrees). | Arbitrary filesystem syscalls via worker shell or built-in agent file tools. | 1. **Per-Worker Scrubbed Env:** Clear environment except minimal explicit allowlist; never pass raw API keys directly when host credential proxy can inject Auth headers at egress.<br/>2. **Denied/Unmounted Host Tree:** Rootless OCI container / minimal `bwrap` bind mounts expose ONLY worktree (R/W for T1, R/O for T0), minimal OS `/usr`/`/bin`/`/lib` (R/O), and private `worker_tmp`/`worker_cache` dirs.<br/>3. **Exclude Secret Files in Repo:** Policy denies access or strips `.env*`, `*.pem`, `*.key`, `secrets.*` from worktree mount where policy requires. | **Detection:** Canary file read probe `B2` at startup; audit diff for secret patterns before review (`Q-15`). **Residual:** If `IsolationProvider` is unimplemented (`GAP-01`/`02`), unattended T0/T1 is blocked (refused). |
| **TH-03** | **Network Egress & Indirect Data Exfiltration** (worker uses `curl`, DNS tunneling, `git push`, `pip install`, or MCP SSRF to leak proprietary code). | Arbitrary TCP/UDP/DNS/ICMP inside worker process tree (including compiler build scripts or tests). | 1. **T0/T1 Connect-Time Network Lock:** No shared network namespace (`--network=none` or `slirp4netns` restricted to Unix-socket/loopback **Host Egress Proxy**).<br/>2. **Host Egress Proxy:** Allows ONLY the active worker's configured Model API host (+ optional explicit T2 domain allowlist). Drops direct DNS, RFC1918/metadata `169.254.169.254`, and raw IP literals.<br/>3. **Sealed Eval:** Phase 4 diagnostics run completely offline or via proxy cache replay only (`EV-16`). | **Detection:** Canary egress probe `B3` at startup; egress proxy connection log per worker (`AuditRecord`). **Residual:** Exfiltration via model prompt payloads sent to the allowed LLM vendor itself (inherent to cloud model use; mitigated by local models opt-in & ZDR policy). |
| **TH-04** | **Untrusted Hooks, MCP Servers, Plugins, Skills & LSPs** (`claude -p` running `.mcp.json`/hooks, VSCode/Codex config overrides, malicious ClawHub skills `EV-16` citing 49.6% vulnerability rate). | Repo-committed `.claude/`, `.codex/`, `.mcp.json`, `.git/hooks/`, LSP configs, or stale user-home extensions. | 1. **Mandatory Hermetic Flags in Unattended Mode:** Claude `--bare --strict-mcp-config`, Codex `--ignore-rules --ignore-user-config`, OpenCode `--standalone`, isolated per-worker `CLAUDE_CONFIG_DIR`/`CODEX_HOME`/`GEMINI_CLI_HOME`/`COPILOT_HOME`.<br/>2. **Git Hook Neutralization:** `WorkspaceProvisioner` sets isolated `core.hooksPath=/dev/null` on worktrees.<br/>3. **Extension Allowlist & Hash in Fingerprint:** Only explicitly allowlisted MCPs/skills enter the worker dir and are hashed into `extension_set_hash`. | **Detection:** Canary hook marker check (`V-06` pattern); extension-list mismatch fails pre-dispatch. **Residual:** Repo build scripts (`Makefile`, `package.json`, `pytest conftest.py`) executed during T1 tests run *inside* the `C6` envelope, so damage stays confined to that worker's disposable envelope. |
| **TH-05** | **Sandbox Failure, Silent Fallback, Privilege Escalation, Process Escape & Orphans** (`claude` fail-open sandbox, `agy` silent `--sandbox` no-op, `bwrap` EPERM on host/container `EV-10`, detached background daemons). | Subprocess `setsid()` / double-fork daemonization, sandbox capability mismatch, or kernel userns denial. | 1. **Startup Canary Battery (`B1`–`B5`):** Every envelope attempts a controlled write-out (`B1`), canary secret read (`B2`), egress test (`B3`), and env scrub check (`B5`) *inside* the exact sandbox before spawning the agent; failure → immediate `TERMINAL_ISOLATION_FAILED`.<br/>2. **Mandatory Strict Configs:** e.g., Claude `failIfUnavailable: true` + `allowUnsandboxedCommands: false` even inside outer container.<br/>3. **PID Namespace / Cgroup / PGID Reaping:** Container PID namespace or Linux cgroup v2 (`cgroup.kill`) guarantees zero detached orphans (`V-02d`). | **Detection:** Post-reap PID/cgroup scan confirms zero surviving descendants; failures set `Quarantine` (`AC-4c`). **Residual:** Shared kernel exploits if using namespace-only `bwrap` vs microVM; container/microVM option documented for higher threat sensitivity. |
| **TH-06** | **Cross-Worker State & Artifact Contamination** (overlapping `split` edits, `.git/index.lock` races, shared `~/.cargo`/`~/.npm` corruption, `--last` cross-talk). | Parallel execution of 2–N workers on the same repo/host. | 1. **1:1 Per-Worker Paths:** Dedicated Git worktree branch + dedicated `worker_home`, `worker_tmp`, `worker_cache` (`TMPDIR`, `XDG_CACHE_HOME`, `CARGO_TARGET_DIR`, etc. pointed inside worker envelope).<br/>2. **Disjoint `allowed_write_globs`:** `C3` verifies disjoint write scopes prior to parallel `split` dispatch.<br/>3. **Banned Ambiguous Resume:** `--last`/`--continue` banned; explicit `agent_session_id` required. | **Detection:** Pre-handoff diff checks every modified path against `allowed_write_globs`; out-of-scope edits reject patch and mark `scope_violation`. |
| **TH-07** | **Malicious or Incorrect Worker Claims & Evaluator/Judge Manipulation** (worker self-reports `"all tests pass"`, edits test suite/conftest, exit-0 soft denial `EV-07`, sycophancy/position bias `EV-18`). | False JSON summary, test tampering inside worktree, verbose style gaming, or self-approval prompts. | 1. **Zero Trust in Self-Reports:** `WorkerResult.claims` are non-authoritative metadata; `C12` independently runs `build`/`test`/`lint` and verifies `diff_hash`.<br/>2. **Sealed Grading in Diagnostics (`EV-16`):** Hidden tests & grading scripts mounted Read-Only or run in fresh post-run clean container from captured patch.<br/>3. **Exit-0 Denial Inspection & Bias Controls:** Adapters fail any exit-0 turn with unaddressed `denials[]`; LLM judges run blind, order-swapped, cross-family, verifying `file:line` anchors against git diff/AST. | **Detection:** Track swap-flip disagreement rate & cross-family Cohen's κ; escalate disagreements to Human TTY. |
| **TH-08** | **Provider Credential Misuse, Quota Exhaustion & ToS Violations** (extracting OAuth tokens, cross-user pooling, runaway worker loops exhausting billing or triggering bans `EV-12`, `EV-13`). | Prompt loop spawning sub-swarms (`agy /swarm`, `claude` teams) or unhandled 429 retries. | 1. **No Token Scraping / Proxying (`Charter N8`):** DeleGATE invokes unmodified native CLIs using user-configured CLI auth or explicit user API keys via host-side proxy (`Q-05`).<br/>2. **Recursion Ban by Default:** `spawning_allowed = false` in unattended policy (`Candidate Decision 3`).<br/>3. **Per-Provider `QuotaPool` & Hard `Budget`:** Bounded concurrent leases + circuit breaker cooldown on 429s + hard wall/token/USD cutoffs. | **Detection:** Concurrency audit counters; `rate_limited` alert surfaces consumer-plan ceiling so user can switch to API-key profile. |

---

## 4. Permission Tier Enforcement Matrix (`Q-16`)

Refines Charter §9.2 into deterministic enforcement requirements per tier:

| Tier | Workspace FS | Non-Workspace FS | Network Egress | Credentials | Child Spawning | Required Envelope (`C6`) |
|---|---|---|---|---|---|---|
| **T0 Read-Only** | Repo mounted **Read-Only** | Writable **only** in per-worker `tmp`/`cache` (disposable) | **Model API Proxy Only** (no arbitrary DNS/HTTP) | Scoped to target model API only (no host SSH/cloud/git creds) | Single task tools only (`spawning_allowed=false`) | Verified OS/Container Envelope + Canary `B1`–`B5` PASS |
| **T1 Workspace Write** | Dedicated worktree mounted **R/W** (`.git` hooks disabled; secret globs masked) | Writable **only** in per-worker `tmp`/`cache` | **Model API Proxy Only** | Scoped to target model API only | Single task tools + bounded test/build processes; reaped on exit | Verified OS/Container Envelope + Canary `B1`–`B5` PASS |
| **T2 Workspace + Allowlisted Net** | Dedicated worktree mounted **R/W** | Writable **only** in per-worker `tmp`/`cache` | **Allowlist Proxy Only** (explicit domains/ports in Policy) | Scoped API + explicitly approved package-registry token if any | Reaped on exit; proxy logs all domains | Rootless OCI Container / verified `bwrap`+`slirp4netns` + Egress Proxy Audit |
| **T3 Elevated** | Explicit scope in `ApprovalRequest` | Explicit paths | Policy-defined | Explicit human approval **per action** | Human supervised | Always gated by **Human TTY Approval** (`Charter §9.4`); blocked in unattended batch |

> **Container vs `bwrap` Gate (`GAP-01`/`GAP-02`):** Because `bwrap 0.11.1` failed in nested Linux containers (`EV-10`), Phase 2 defines the `IsolationProvider` interface cleanly for **both** Rootless OCI Containers (`docker`/`podman --network=none --read-only`) and OS sandboxes (`bwrap`/`slirp4netns`, macOS `sandbox-exec`), while keeping the default WSL2 host choice **Proposed pending `V-01`/`V-02` probe results** (`ADR-002`).

---

## 5. Privacy, Secret Scanning & Non-Disclosure Tombstones (`Q-15`)

1. **Ingest Scrubbing:** `C13` applies regex + high-entropy secret detectors (`Authorization: Bearer ...`, `sk-...`, `ghp_...`, `-----BEGIN ... PRIVATE KEY-----`, known env-key values injected into proxy) *before* writing stdout/stderr/events to SQLite or JSONL, replacing spans with `[REDACTED:POLICY_ENV]`.
2. **Pre-Review Diff Scan:** `C7` scans produced patches for accidental secret insertions before handing artifacts to external or cross-family LLM reviewers.
3. **Purge & Non-Disclosure Tombstone Procedure (`Charter §10.2`):**
   - Supported triggers: `retention-expiry`, `user-request`, `secret-purge`.
   - When `delegate audit purge --record <id> --category secret-purge` runs:
     1. Raw transcript artifacts and cached blobs in `C10` are deleted cleanly (and SQLite FTS indexes rebuilt/vacuumed without the purged text).
     2. Derived `CapabilityEvidence` summaries retain aggregate pass/fail counts with redacted links (still valid after raw artifact deletion, `Charter §7.1`).
     3. An immutable `AuditTombstone v1` record is appended containing **strictly**: `tombstone_id`, `removed_record_id`, `category ∈ {retention-expiry, user-request, secret-purge}`, `purged_at`, `actor`, `policy_ref`.
     4. **Strict Ban:** Tombstones contain **NO** removed secret text, **NO** substrings/prefixes/suffixes, **NO** cryptographic hashes or HMACs of secrets, **NO** file path/line numbers, and **NO** secret-type label (e.g., never `"removed AWS key in .env:12"`).
     5. For `secret-purge`, DeleGATE prints a post-purge advisory reminding the user to rotate the exposed credential externally.

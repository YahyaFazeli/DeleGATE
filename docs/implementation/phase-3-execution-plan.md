# DeleGATE — Phase 3 Execution Plan

| | |
|---|---|
| **Date** | 2026-12-09 |
| **Target Branch / Root** | `main` @ `/home/repos/personal/delegate` |
| **Approved Stack (`ADR-003` / `D-08`)** | Go (`go1.26.8 linux/amd64`, zero external Go dependencies — 100% Go stdlib) |
| **Execution Mode** | Local deterministic core + mock worker + verified `bwrap` / `docker` offline isolation; zero unapproved live paid agent calls |

---

## 1. Phase 3 Objectives & ADR / Contract Mapping

Deliver the tested, fail-closed execution foundation agreed in Phase 2 (`ADR-001`–`ADR-007` ratified `2026-12-09`):

| Contract / ADR | Target Go Package(s) | Scope in Phase 3 |
|---|---|---|
| `ADR-001`, `Contract 01`, `Contract 09` | `internal/contracts`, `cmd/delegate` | Strict JSON CLI (`--json`), versioned domain types, `TaskSpec v1` finite DAG validation |
| `ADR-002`, `Contract 03` | `internal/agent` | Orthogonal `AgentAdapter` plane: `mock` reference adapter + `codex`, `claude`, `agy` command/parser adapters (`hermetic_extensions`, exit-0 soft denial, `unknown` model preservation) |
| `ADR-002`, `Contract 04`, `AC-6` | `internal/runtime` | Orthogonal `RuntimeAdapter` plane: `DirectSubprocess` (`setsid`/PGID, concurrent stdout/stderr, watchdogs, `-PGID` reap) + `HerdrCoreAdapter` (`hc 0.1.23` contract & timeout guard) |
| `ADR-002`, `Contract 06`, `AC-4` | `internal/isolation`, `internal/policy` | Orthogonal `IsolationProvider` plane (`BubblewrapProvider`, `DockerProvider`) with real in-sandbox `B1`/`B2`/`B3`/`B5` startup canaries + deterministic `C3` pre/post policy gates |
| `ADR-002`, `Contract 05` | `internal/workspace` | Orthogonal `WorkspaceProvisioner` plane: isolated `git worktree`, neutralized `core.hooksPath=/dev/null`, symlink escape prevention, canonical `diff_hash`, partial patch capture |
| `ADR-003` | `go.mod`, `cmd/delegate` | Static Go binary (`>= 1.24`), Linux/WSL2 v1 target |
| `ADR-004`, `Contract 07`, `Contract 09` | `internal/store`, `internal/redact` | Pre-write secret redaction, `AuditTombstone v1`, `$XDG` partitioned store (`flock` leases + append-only JSONL preserving SQLite WAL schema parity), crash reconciliation |
| `ADR-005`, `Contract 08` | `internal/contracts`, `cmd/delegate` (`discover`) | 14-field canonical `ConfigurationFingerprint v1`, automatic binary discovery (`--version` + SHA-256 digest) without assuming unattended readiness |
| `ADR-006`, `Contract 02` | `internal/orchestrator` | `ImmutableExecutionContext`, `WorkerStartRequest`, Worker Protocol v0 header, deterministic fail-closed lifecycle |
| `ADR-007`, `Contract 09` | `internal/store`, `internal/policy`, `internal/orchestrator` | `QuotaPool` concurrency leases (`max=2` consumer default), `TERMINAL_RATE_LIMITED` separation, hermetic env scrubbing |

---

## 2. Repository & Host Baseline (`2026-12-09`)

- **Pre-existing Git State Preserved:** `M README.md` (+12/-6 lines), `?? docs/`. Zero commits/pushes; all Phase 0–2 docs preserved (`ADR-001`–`007` and `docs/decision-register.md` reconciled cleanly for PO ratification).
- **Primary Host (`COM-807`):** `Linux COM-807 6.18.58.1-microsoft-standard-WSL2 #1 SMP PREEMPT_DYNAMIC Tue Oct 27 00:24:11 UTC 2026 x86_64 GNU/Linux`, Ubuntu `26.04.1 LTS`, `6` CPUs, `9.7Gi` RAM, non-root user `fazeli` (`uid=1000`), Go `go1.26.8`, `golangci-lint v2.15.0`, Git `2.53.0`.
- **Execution Environments Observed:**
  - *Default agent sandbox (`sandbox`):* `uid=0`, `CapEff=0`, `NoNewPrivs=1`, `bwrap` (`EPERM`), `unshare` (`ENOSYS`), `/var/run/docker.sock` absent. Used for build, formatting, linting, unit tests, workspace tests, and process supervision tests.
  - *Primary WSL2 host (`COM-807`):* `bwrap --ro-bind / / /bin/true` (`exit=0`, also non-root `fazeli --unshare-all` `exit=0`), `unshare --user --map-root-user /bin/true` (`exit=0`), `docker info` (`29.10.1`, `exit=0`, `9` local images including `redis:7.2-alpine` 57.6MB, hardened `docker run --pull=never --network=none --read-only --cap-drop=ALL --security-opt=no-new-privileges --user 65534:65534` `exit=0`). `podman`, `slirp4netns`, `pasta`, and `gemini` are **MISSING**. Installed CLIs: `codex-cli 0.174.0`, `claude 2.1.339`, `agy 1.5.26`, `copilot 1.0.121`, `opencode v2.4.4`, `hc 0.1.23`, `herdr 0.9.5`.

---

## 3. Architecture & Component Dependency Sequence

Strictly follows `Component Model` §3 acyclic dependency rules:
1. `internal/contracts` (leaf types/schemas/validation)
2. `internal/redact` -> `contracts` (secret scrubber + diff scanner)
3. `internal/config` -> `contracts` (XDG paths, restrictive defaults, fail-closed validation, repo `.delegate/` narrowing)
4. `internal/store` -> `contracts`, `redact` (`flock` atomic state, append-only JSONL, idempotency leases, `QuotaPool`, `AuditTombstone v1` purge)
5. `internal/policy` -> `contracts`, `config` (deterministic `PreFilter`/`PostSelection`, closed `env -i` scrub)
6. `internal/workspace` -> `contracts`, `redact` (`git worktree`, hook neutralization, symlink traversal guard, `diff_hash`, partial capture)
7. `internal/isolation` -> `contracts` (`BubblewrapProvider`, `DockerProvider`, in-sandbox `B1`/`B2`/`B3`/`B5` startup canaries, fail-closed unavailable guard)
8. `internal/runtime` -> `contracts`, `isolation` (`DirectSubprocess` + `HerdrCoreAdapter`, bounded stream drain, `-PGID` kill & orphan check)
9. `internal/agent` -> `contracts` (`MockAdapter`, `CodexAdapter`, `ClaudeAdapter`, `AgyAdapter`, binary discovery)
10. `internal/orchestrator` -> all internal leaf modules (single-worker lifecycle, crash recovery, reconciliation)
11. `cmd/delegate` + `cmd/mockworker` -> `orchestrator`, `config`, `contracts`, `store`

---

## 4. Subagent Assignments & File Boundaries

1. **Architecture & Contracts Auditor (`research` read-only subagent):** Audit Phase 2 contracts (`01`–`09`), `ADR-001`–`ADR-007`, and `phase-3-execution-plan.md` to catch schema/state/invariant omissions before heavy coding. *Read-only; zero file edits.*
2. **Core Implementation & Test Engineer (Coordinator integration):** Implement packages sequentially in strict dependency order so every layer builds and passes unit/contract tests immediately.
3. **Independent Security & Adversarial Reviewer (read-only subagent at Step 16):** Audit all implemented `.go` files for shell-injection vectors, `bwrap`/`docker` bypasses, credential leaks, exit-0 false successes, symlink traversal, orphan leaks, and missing negative tests. *Read-only; zero file edits.*

---

## 5. Dependency & License Strategy (`Charter §12.6`)

- **Decision:** **Zero external Go dependencies** (`go.mod` contains only `module delegate` and `go 1.26`).
- **Rationale:** Offline sandbox cannot fetch `modernc.org/sqlite`, and `gopkg.in/yaml.v3` in local cache is upstream-archived. Pure Go stdlib provides HTTP/Unix-socket primitives, `syscall.Flock`, `os/exec`, `crypto/sha256`, `encoding/json` (`DisallowUnknownFields`), and `testing` with **zero third-party license/CVE surface** and full Apache-2.0 cleanliness. JSON configuration aligns directly with `ADR-004` (`YAML/JSON`) and Contracts `01`–`09`.

---

## 6. Security, Isolation & Verification Test Plan

1. **Formatting & Static Analysis:** `gofmt -l .`, `go vet ./...`, `golangci-lint run ./...`
2. **Unit & Contract Tests (`internal/...`):** config validation/narrowing, strict JSON decoding, closed env scrubbing, symlink traversal blocking, `diff_hash` & scope matching, `exit 0 + denial -> blocked_denied`, 429 separation, `AuditTombstone` negative schema constraints, pre-write redaction, `ConfigurationFingerprint` hashing, `DirectSubprocess` & `HerdrCoreAdapter` parity.
3. **Fault-Injection Integration Tests (Mock Worker + Real `git` Repos):** normal T1 completion + artifact capture, non-zero & malformed JSON handling, exit-0 soft denial trap, idle/wall timeouts, cancel + child-process orphan sweep (`0` survivors), crash/partial startup cleanup, concurrent workspace separation, isolation unavailable fail-closed refusal, pre-write secret canary redaction.
4. **Real Host Isolation Containment Tests (`COM-807`, `BypassSandbox: true`):**
   - `BubblewrapProvider` (`network_mode=none`) real `B1`/`B2`/`B3`/`B5` canaries + allowed workspace write vs forbidden host/tmp escape + non-root `fazeli` check.
   - `DockerProvider` (`redis:7.2-alpine`, `--pull=never --network=none --read-only --cap-drop=ALL --security-opt=no-new-privileges --user 65534:65534`) real `B1`/`B2`/`B3`/`B5` canaries + cleanup on normal exit/timeout/cancel.
   - Real `MockWorker` binary executed end-to-end inside `bwrap` via `delegate run --json`!

---

## 7. Phase 3 Acceptance Criteria Mapping

Maps 1:1 to Prompt §7 `AC-1` through `AC-9`:
- `AC-1`: Reconciled ADRs/register, contract mapping, documented Go stdlib persistence delta.
- `AC-2`: `delegate` binary builds and runs mock worker cleanly with restrictive validated config.
- `AC-3`: Controlled `argv`/`env`, deadlock-free bounded streams, effective timeouts/cancel, zero orphan descendants.
- `AC-4`: Per-worker `git worktree` isolation, collision/symlink handling, cleanup/partial diff preservation, explicit non-sandbox disclaimer.
- `AC-5`: `BubblewrapProvider` & `DockerProvider` implemented with startup canaries `B1`/`B2`/`B3`/`B5`, fail-closed refusal on unavailable/proxy-unbacked modes; real `COM-807` probes executed cleanly; unattended live agent API execution marked honestly as unverified/not-ready until live `V-03` & egress proxy validated.
- `AC-6`: Full normalized outcome reconciliation (`succeeded`, `failed`, `blocked_denied`, `partial`, `cancelled`, `timed_out`, `rate_limited`, `isolation_failed`, `lost`, `unknown`).
- `AC-7`: Pre-persistence redaction + correlation IDs + `AuditTombstone v1`.
- `AC-8`: `gofmt`, `go vet`, `golangci-lint`, unit, contract, integration, and real `COM-807` isolation tests passing with explicit command logs.
- `AC-9`: `docs/implementation/phase-3-execution-baseline.md` + developer config/setup docs (`docs/developer/phase-3-setup.md` + safe config example) with validated Markdown links.

---

## 8. Task Ledger

| ID | Work Package | Status | Notes |
|---|---|---|---|
| `T01` | Capture Git/repo baseline & read authoritative Phase 0–2 docs | `DONE` | Preserved `M README.md` & `?? docs/` |
| `T02` | Reconcile ADR-001..007 & Decision Register ratification statuses | `DONE` | Promoted to `Accepted` (`2026-12-09`), Stack=`Go >= 1.24` |
| `T03` | Fresh WSL2 host & isolation capability probe (`COM-807` + `sandbox`) | `DONE` | Verified `bwrap`, `docker`, non-root `fazeli`, `go1.26.8`, `hc 0.1.23` |
| `T04` | Write execution plan, work log, checkpoint & launch Arch Auditor | `DONE` | Completed with 7 architecture/contract audit findings addressed |
| `T05` | Implement `go.mod`, `internal/contracts`, `internal/redact`, `internal/config` | `DONE` | Dependency-free Go stdlib; strict JSON & redaction enforced |
| `T06` | Implement `internal/store`, `internal/policy`, `internal/workspace` | `DONE` | Global quota leases, `.git` integrity guard, `diff_hash` |
| `T07` | Implement `internal/isolation`, `internal/runtime`, `internal/agent` | `DONE` | `bwrap`+`docker` canaries, `DirectSubprocess`+`HerdrCoreAdapter`, `mock`+`codex`/`claude`/`agy` |
| `T08` | Implement `internal/orchestrator`, `cmd/delegate`, `cmd/mockworker` | `DONE` | Controlled end-to-end execution, objective checks, recovery |
| `T09` | Write unit, contract, fault-injection, and real isolation containment tests | `DONE` | Mock + real `bwrap` & `docker` probes on `COM-807` |
| `T10` | Run `gofmt`, `go vet`, `golangci-lint`, full Go tests & `COM-807` probes | `DONE` | Exit `0` across sandbox & `COM-807` (`bwrap_none` + `oci_rootless` + `fazeli`) |
| `T11` | Independent read-only security/adversarial subagent review & fixes | `DONE` | 4 P0, 9 P1, 5 P2 findings fixed and re-verified |
| `T12` | Finalize docs, link-check, git diff/status check, & Phase 3 gate report | `DONE` | `CONDITIONAL PASS` (`phase-3-execution-baseline.md`), pre-existing edits preserved |

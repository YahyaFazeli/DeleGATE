# DeleGATE — Phase 3 Execution Baseline Report

| | |
|---|---|
| **Final Gate Verdict** | **`CONDITIONAL PASS`** (Core deterministic execution foundation & offline `bwrap`/`docker` isolation verified on `COM-807`; live external agent & connected proxy execution deferred) |
| **Unattended Execution (Real External Agents)** | **`UNATTENDED EXECUTION: NOT READY`** (Requires live `V-03` CLI trace calibration and `slirp4netns`/proxy egress provisioning) |
| **Unattended Offline Mock / Containment Boundaries** | **Verified on `COM-807`** (`bwrap_none` & `oci_nonroot_container` — hardened non-root container workload UID `65534:65534` under rootful host `dockerd` — pass `B1`/`B2`/`B3`/`B5` startup canaries + `mockworker` end-to-end; strict `oci_rootless` refuses rootful daemon fail-closed) |
| **Date** | 2026-12-09 |
| **Authoritative Inputs** | [Charter](../charter.md), [Decision Register](../decision-register.md), [ADR-001..007](../architecture/decisions/README.md), [Contracts 01..09](../contracts/README.md) |

---

## 1. Governance & Decision Reconciliation (`ADR-001`–`ADR-007`)

Following explicit Product Owner approval of `ADR-001` through `ADR-007` on `2026-12-09`, repository records were reconciled without altering historical alternatives:

- **Promoted to `Accepted`:** [ADR-001](../architecture/decisions/ADR-001-hybrid-deterministic-core-and-interface.md), [ADR-002](../architecture/decisions/ADR-002-orthogonal-agent-runtime-isolation-workspace-planes.md), [ADR-003](../architecture/decisions/ADR-003-technology-stack.md) (`D-08` Primary Recommendation: **Go `>= 1.24`**), [ADR-004](../architecture/decisions/ADR-004-hybrid-storage-privacy-and-tombstones.md), [ADR-005](../architecture/decisions/ADR-005-capability-fingerprints-invalidation-and-thresholds.md), [ADR-006](../architecture/decisions/ADR-006-selection-pipeline-and-worker-protocol.md), [ADR-007](../architecture/decisions/ADR-007-provider-quota-admission-and-hermetic-defaults.md), [decisions/README.md](../architecture/decisions/README.md), [decision-register.md](../decision-register.md), [phase-2-exit-assessment.md](../architecture/phase-2-exit-assessment.md), and [overview.md](../architecture/overview.md).
- **Separated From Ratification (Preserved):** Phase 4 numeric variance calibration (`Q-11`, `V-07`), Phase 5 integration approval policy (`Q-14`), Phase 6 selector challengers (`V-08`), and live paid API payload checks (`V-03`, `V-05`) remain explicitly open/deferred.
- **Persistence Adaptation Recorded:** Offline sandbox constraints prevent fetching external SQLite Go drivers (`modernc.org/sqlite`), and cached `gopkg.in/yaml.v3` is upstream-archived. `internal/store` implements `ADR-004`/`D-02` parity in 100% pure Go stdlib (`flock`-locked atomic JSON state, global cross-repo `quotas.json`, append-only redacted JSONL logs, and `AuditTombstone v1`), leaving SQLite WAL driver swap behind `internal/store` cleanly.

---

## 2. Host & Toolchain Environment

- **Primary WSL2 Host (`COM-807`):** `Linux COM-807 6.18.58.1-microsoft-standard-WSL2 #1 SMP PREEMPT_DYNAMIC Tue Oct 27 00:24:11 UTC 2026 x86_64 GNU/Linux`, Ubuntu `26.04.1 LTS`, `6` CPUs, `9.7Gi` RAM.
  - Caller shell: `uid=0(root) gid=0(root) groups=0(root),986(docker)`; non-root user `fazeli` (`uid=1000`) verified cleanly for `bwrap_none`.
  - Toolchains: `go1.26.8 linux/amd64`, `golangci-lint v2.15.0`, `git 2.53.0`, `docker 29.10.1` (`9` local images, `redis:7.2-alpine`), `bwrap`, `unshare`. Missing: `podman`, `slirp4netns`, `pasta`, `gemini`.
  - Installed agent/runtime CLIs: `codex-cli 0.174.0`, `claude 2.1.339`, `agy 1.5.26`, `copilot 1.0.121`, `opencode v2.4.4`, `hc 0.1.23`, `herdr 0.9.5`.
- **Nested Agent Sandbox (`sandbox`):** `uid=0`, `CapEff=0000000000000000`, `NoNewPrivs=1`, `Seccomp=2`, `bwrap` (`EPERM`), `unshare` (`ENOSYS`), `/var/run/docker.sock` absent. Used strictly for offline code, format, lint, and unit/contract/workspace/process tests; real isolation & E2E verification executed explicitly on `COM-807`.

---

## 3. Architecture & Contract-to-Code Mapping

All components obey the strict acyclic dependency graph from [component-model.md](../architecture/component-model.md) (`go list` verified zero upward dependencies and zero edges between `runtime`, `isolation`, `agent`, and `workspace`):

| Component / Plane | Package(s) | Contracts Satisfied | Key Guarantees Implemented |
|---|---|---|---|
| **Contracts & Validation** | [internal/contracts](../../internal/contracts/types.go) | `Contract 01`–`09` | Recursive duplicate-key & case-canonical `DecodeStrictJSON`, DAG cycle check, disjoint split globs, `IntOrUnknown`/`FloatOrUnknown`, 14-field `ConfigurationFingerprint v1`, segment-accurate `MatchGlob`, `AuditTombstone v1` schema, `WorkerTerminalOutcome.Validate`. |
| **Config & Safe Defaults** | [internal/config](../../internal/config/config.go) | `Reliability §7`, `Q-07` | Restrictive `T0_READ_ONLY`, `fail_closed=true`, `hermetic_extensions=true`, `spawning_allowed=false`, unioned `excluded_secrets`, repo `.delegate/config.json` strictly narrowing override. |
| **Redaction & Diff Scan** | [internal/redact](../../internal/redact/redact.go) | `Q-15`, `Security §5` | Pre-persistence regex + registered literal scrubbing (tokens, PEMs, Bearer headers, quoted/unquoted secret env vars) to `[REDACTED:POLICY_ENV]` + added-line diff scanner. |
| **Persistence & Quotas** | [internal/store](../../internal/store/store.go) | `ADR-004`, `Contract 07/09` | Repo-partitioned redacted `runs.json`/`runs.jsonl`/`events.jsonl`/`decisions.jsonl`/`artifacts/`, global `$XDG_DATA_HOME/delegate/quotas.json` with dead-PID lease reclamation, exact `PurgeRecord` + `AuditTombstone v1`, startup `RecoverLostRuns`. |
| **Policy Service (`C3`)** | [internal/policy](../../internal/policy/policy.go) | `Contract 06` | Deterministic `Evaluate` (`PreFilter`/`PostSelection`), `T3` `human_tty` gate, `hermetic_extensions`/`spawning_allowed` enforcement, stage-pin precedence, cross-stage author independence, closed `env -i` `BuildScrubbedEnv`. |
| **Workspace (`C7`/`C10`)** | [internal/workspace](../../internal/workspace/workspace.go) | `Contract 05` | Per-worker `git worktree` (never a security sandbox), per-invocation `-c core.hooksPath=/dev/null -c core.fsmonitor=false -c diff.external= -c core.symlinks=false`, out-of-workspace `.delegate_git_pointer` tamper check, symlink escape scan, `-z` NUL-delimited `diff_hash`, idempotent cleanup. |
| **Isolation (`C6`)** | [internal/isolation](../../internal/isolation/provider.go) | `ADR-002`, `Contract 06` | `BubblewrapProvider` (`--unshare-all --cap-drop ALL --new-session --clearenv`, root-dropped `uid 65534`) & `DockerProvider` (`--pull=never --network=none --read-only --cap-drop=ALL --security-opt=no-new-privileges --user 65534:65534`, distinguishing true `oci_rootless` daemon from rootful daemon `oci_nonroot_container`), real in-sandbox `B1`/`B2`/`B3`/`B5` startup canaries (`B4` unassigned in Contract 06), fail-closed refusal on unavailable/proxy/daemon-mismatch modes. |
| **Runtime (`C5`)** | [internal/runtime](../../internal/runtime/runtime.go) | `Contract 04`, `AC-6` | `DirectSubprocess` (`setsid`, concurrent bounded pipe readers with `stopStreams` deadlock protection, idle/wall watchdogs, `SIGTERM -> SIGKILL` `-PGID` reap verified via `/proc`) & `HerdrCoreAdapter` (`hc run --json --bg --`, closed env, stdin, incremental `read` + idle cap). |
| **Agent Adapters (`C4`)** | [internal/agent](../../internal/agent/agent.go) | `Contract 03`, `D-09` | Pure builders/parsers for `mock`, `codex` (`--ephemeral --ignore-rules --ignore-user-config`), `claude` (`--bare --strict-mcp-config`), `agy` (`--sandbox`), Worker Protocol v0 header, exit-0 soft-denial/is_error extraction, 429 separation, `--version` + SHA-256 discovery. |
| **Orchestrator (`C2`/`C13`) & CLI (`C1`)** | [internal/orchestrator](../../internal/orchestrator/orchestrator.go), [cmd/delegate](../../cmd/delegate/main.go), [cmd/mockworker](../../cmd/mockworker/main.go) | `Contract 01`–`09`, `D-06` | Controlled single-worker lifecycle, isolated objective `AcceptanceChecks` prior to `StatusSucceeded`, strict CLI JSON envelopes with error redaction, static reference `mockworker`. |

---

## 4. Verification Summary

| Check | Environment | Command | Exit / Outcome | Notes / Skips |
|---|---|---|---|---|
| **Formatter** | `sandbox` | `test -z "$(gofmt -l cmd internal)"` | `0` (`PASS`) | 0 unformatted files |
| **Static Analysis & Lint** | `sandbox` | `go vet ./... && golangci-lint run ./...` | `0` (`PASS`, `0 issues`) | Clean across all 12 packages |
| **Unit, Contract & Mock Integration (`-race`)** | `sandbox` | `go test -v -count=1 -race ./...` | `0` (`PASS` on 9 test packages) | `TestHostRealContainmentBwrapAndDocker` explicitly skipped (`SKIP`) inside nested sandbox (`bwrap`/`docker.sock` absent); `cmd/*` have `[no test files]` |
| **Real Host Isolation & Orchestrator Suite** | `COM-807` | `DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -v -count=1 ./internal/isolation ./internal/orchestrator` | `0` (`PASS`, `0` skips) | Both `bwrap_none` and hardened Docker (`oci_nonroot_container` under rootful `dockerd`, `redis:7.2-alpine`, while strict `oci_rootless` verifies fail-closed refusal) pass `B1`/`B2`/`B3`/`B5` + all 11 orchestrator fault-injection scenarios (`TestOrchestratorEndToEndScenariosAndFaultInjection`) |
| **CLI E2E (`bwrap_none`, `oci_nonroot_container`, non-root `fazeli`, `status`, `audit purge`)** | `COM-807` | Temporary `/tmp/delegate-e2e.*` running built `delegate` & `mockworker` | `0` (`PASS`) | Root `bwrap_none` (`succeeded`), root Docker non-root container UID `65534` (`succeeded`), non-root `fazeli` `bwrap_none` (`succeeded`), `discover`, `config validate`, `status`, `audit purge` (`AuditTombstone v1`) verified |
| **Markdown Link Integrity** | `sandbox` | Python link check across modified/created `docs/` | `0` (`PASS`) | `checked_links=82 broken=[]` |

---

## 5. Independent Security Review Summary (Step 16)

An independent read-only Security & Adversarial Reviewer audited all Go packages before final verification and uncovered 4 `P0`, 9 `P1`, and 5 `P2` defects, **all resolved and re-verified before gate sign-off**:

- **Fixed `P0` defects:** (1) Out-of-workspace `.delegate_git_pointer` integrity verification + hardcoded `core.fsmonitor=false`/`diff.external=`/`core.symlinks=false` blocking `.git` tamper host RCE in `HarvestArtifact`; (2) wired `*redact.Scrubber` into `HarvestArtifact` & fail-closed on `HarvestArtifact` errors; (3) executed `Stage.AcceptanceChecks` inside isolated boundaries prior to permitting `StatusSucceeded` and enforced in `WorkerTerminalOutcome.Validate`; (4) replaced `cmd.Env = nil` host env leak and wired `StdinBytes` + `--` delimiter in `HerdrCoreAdapter`.
- **Fixed `P1`/`P2` defects:** Redacted `AppendEvent` return copy + `runs.json` + CLI JSON errors; multiline/quoted PEM & env redaction; recursive duplicate-key & case-canonical JSON check; enforced `HermeticExtensions`/`SpawningAllowed`/invalid pin tier in `policy.Evaluate`; forbade `--unattended=true --allow-unverified-mock`; applied `<repo>/.delegate/config.json` narrowing in CLI; hardened `DockerProvider` probe tool checks/limits/cleanup & `BubblewrapProvider` `--cap-drop ALL --new-session --uid 65534`; segment-based `MatchGlob`; non-blocking `stopStreams` PGID teardown; `crypto/rand` worker IDs + global `quotas.json` + exact `PurgeRecord` correlation cleanup; `safe.directory=*` transient git flag for root-supervisor + UID-65534 container worktree harvesting.

---

## 6. Known Limitations, Dependencies & Deferred Work

- **Dependencies (`Charter §12.6`):** Zero external Go module dependencies (`module delegate`, `go 1.26` Apache-2.0 clean-room). Zero third-party CVE/license drift.
- **Remaining Phase 3 Limitations:**
  - `slirp4netns` and `pasta` are missing on `COM-807`; `network_mode=model_api_proxy` / `allowlist_proxy` (`T2`) refuse fail-closed.
  - Real external agent CLIs (`codex`, `claude`, `agy`, `copilot`, `opencode`) have command/parser contracts and SHA-256 discovery implemented, but **live API execution (`V-03`) and live `hc` daemon execution (`V-04`) are unverified**.
  - SQLite WAL persistence (`modernc.org/sqlite`) deferred until network dependency fetch is authorized for Phase 4.
- **Next Actions for Full `PASS` / Phase 4 Entry:** Install `slirp4netns` (or implement Unix-socket host egress proxy translation), validate live `V-03` traces on `>= 2` installed CLIs cleanly under explicit budget opt-in, validate live `hc` daemon (`V-04`), then proceed to [Phase 4 Diagnostics and Capability Profiles](../prompts/03-phase-4-diagnostics-and-profiles.md).

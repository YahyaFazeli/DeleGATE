# DeleGATE — Phase 4 Diagnostics and Capability Profiles Report

| | |
|---|---|
| **Final Gate Verdict** | **`CONDITIONAL PASS`** (Offline diagnostics, fingerprint canonicalization & drift invalidation, evidence/contradiction/expiry state machine, fail-closed containment probes, and operator CLI verified across `bwrap_none` and `oci_nonroot_container`; live external-agent API runs and connected `T2` egress remain unverified/opt-in only) |
| **Unattended Execution (Real External Agents)** | **`UNATTENDED EXECUTION (REAL AGENTS): NOT READY`** (`op.headless_invocation`, `op.structured_output_schema`, `op.permission_denial_behavior`, and `op.telemetry_availability` remain `UNKNOWN`/`not_tested` while `--allow-live-api` is disabled) |
| **Unattended Offline Mock Profiles** | **Verified on `COM-807`** (`mockworker` verified `15` operational/integrity capabilities + `1` strictly `Declared` sandbox claim across `3/3` trials under both `bwrap_none` and `oci_nonroot_container`; `UnattendedEligible=true` for `[T0_READ_ONLY, T1_WORKSPACE_WRITE]`) |
| **Date** | 2026-12-09 |
| **Authoritative Inputs** | [Charter](../charter.md), [Decision Register](../decision-register.md), [ADR-005](../architecture/decisions/ADR-005-capability-fingerprints-invalidation-and-thresholds.md), [Contract 06](../contracts/06-isolation-and-policy-contract.md), [Contract 08](../contracts/08-capability-fingerprint-and-evidence.md), [Phase 3 Execution Baseline](phase-3-execution-baseline.md), [Diagnostics & Profiles Guide](../diagnostics/README.md) |

---

## 1. Docker Daemon Rootless Verification & Naming Remediation

Per Phase 4 preflight requirements, the Docker daemon posture on primary WSL2 host `COM-807` was independently verified before relying on the Phase 3 `"oci_rootless"` label:

- **Observed Host Posture (`COM-807`):**
  - `docker info`: `Server Version: 29.10.1`, `Docker Root Dir: /var/lib/docker`, `Security Options: seccomp (builtin), cgroupns` — **`rootless` security option is ABSENT**.
  - Process inspection (`ps -eo pid,uid,user,comm,args`): `/usr/bin/dockerd -H fd:// --containerd=/run/containerd/containerd.sock` and `/usr/bin/containerd` execute as **`uid=0` (`root`)**.
  - Workload execution inside containers enforces `--pull=never --network=none --read-only --cap-drop=ALL --security-opt=no-new-privileges --user 65534:65534` (non-root **container workload** UID, hosted by a **rootful** host daemon).
- **Remediation Applied Without Weakening Security Boundaries:**
  - Separated [contracts.SandboxOCIRootless](../../internal/contracts/types.go#L117) (`"oci_rootless"`, reserved strictly for genuinely rootless Docker/Podman daemons) from [contracts.SandboxOCINonRoot](../../internal/contracts/types.go#L118) (`"oci_nonroot_container"`, non-root container UID under a rootful host daemon).
  - Added `DockerProvider.InspectDaemonPosture` in [docker.go](../../internal/isolation/docker.go): requesting strict `"oci_rootless"` against a rootful host `dockerd` now **refuses fail-closed** with `E_ISOLATION_UNAVAILABLE`, while `delegate discover` reports `daemon_rootless: false` and `workload_non_root_uid: true` honestly.
  - Updated [phase-3-execution-baseline.md](phase-3-execution-baseline.md), [phase-3-setup.md](../developer/phase-3-setup.md), [Contract 06](../contracts/06-isolation-and-policy-contract.md), and [Contract 08](../contracts/08-capability-fingerprint-and-evidence.md) to reflect exact container vs daemon reality.

---

## 2. Implemented Architecture & Components

All Phase 4 additions preserve the acyclic dependency DAG from [component-model.md](../architecture/component-model.md) (zero external Go module dependencies added; pure Go `1.26` stdlib):

| Component / Package | Role & Responsibilities | Key Guarantees |
|---|---|---|
| [contracts/diagnostics.go](../../internal/contracts/diagnostics.go) | Epistemic hierarchy (`Verified`, `Observed`, `Declared`, `Inferred`, `Unknown`, `Contradicted`), operator `HumanCapabilityState`, `FingerprintDimensions v1`, `CapabilityEvidence`, `CapabilityProfile`, `DiagnosticRunRecord` | `CapabilityCell.Validate()` enforces `I-5` (`UNKNOWN`/`DECLARED_ONLY`/`INFERRED` have `pass_rate: null`) and forbids non-`unknown` stage competence scores prior to Phase 6 |
| [store/diagnostics.go](../../internal/store/diagnostics.go) | Flock-synchronized redacted JSON/JSONL persistence under `$XDG_DATA_HOME/delegate/diagnostics/` + purge integration | Preserves full `evidence_history.jsonl`, `diag_runs.jsonl`, and `profile_history.jsonl`; scrubs secrets before disk flush; `PurgeRecord` removes matching diagnostic artifacts cleanly using 7-field `AuditTombstone v1` |
| [diagnostics/taxonomy.go](../../internal/diagnostics/taxonomy.go) | Canonical registry metadata for 16 operational capabilities & 8 task-stage suitability categories + `RequiredUnattendedGateKeys` | Separates security-sensitive checks from telemetry/discovery checks; keeps all 8 stages `UNKNOWN` |
| [diagnostics/fingerprint.go](../../internal/diagnostics/fingerprint.go) | 14-field canonical `ConfigurationFingerprint v1` + extended dimensions (`CLIOptionsDigest`, `RuntimeVersion`, `IsolationProfileHash`, `ContainerImageID`, `OSSecurityPrereqs`, `ExtensionMetadata`, `WorkspaceStrategy`, `ProviderAccountClass`) | `AssertNoSecretsInFingerprint` rejects any credential key name, API token/PEM, registered canary, or password-derived hash (`$2b$`, `$argon2`, `$pbkdf2`) before hashing; safe isolated `HOME` binary discovery |
| [diagnostics/invalidation.go](../../internal/diagnostics/invalidation.go) | Explicit 20-dimension `DimensionInvalidationMatrix`, `DiffFingerprints`, `ReconcileDriftAndExpiry`, and `CheckSecurityEligibility` | Drift transitions **only** affected capabilities to `STALE` while preserving unaffected records; any mismatch, expiry, quarantine, contradiction, or non-`Verified` level fails security checks fail-closed |
| [diagnostics/checks.go](../../internal/diagnostics/checks.go) | Extensible `CheckRegistry` implementing 16 deterministic operational & `C3` containment checks (`B1`/`B2`/`B3`/`B5`, honeytoken env/file non-inheritance, PGID reap, `.git/hooks` + `.mcp.json` suppression, concurrent instances, malformed JSON / unknown schema rejection) | Explicitly refuses probes requiring isolation when `IsoProvider == nil` (no unisolated fallback); never runs real external CLIs without `--allow-live-api`; never substitutes `mockworker` results for external CLIs |
| [diagnostics/profile_builder.go](../../internal/diagnostics/profile_builder.go) & [engine.go](../../internal/diagnostics/engine.go) | Profile derivation, Wilson 95% CI, `pass^k`, latency summaries, contradiction preservation, and disposable fixture diagnostic runner | Quarantines profile immediately on `OutOfScopeEffects > 0` (`QUARANTINED_SAFETY`); preserves contradictory evidence IDs without silently favoring passes |
| [cmd/delegate/diag_cmds.go](../../cmd/delegate/diag_cmds.go) & [cmd/delegate/main.go](../../cmd/delegate/main.go) | Operator CLI (`agents list`, `diag run`, `diag drift`, `profile show`, `evidence list`, plus registry-gated `run`) | Distinguishes `verified`, `observed`, `not_supported`, `not_tested`, `test_failed`, `evidence_expired`, `contradicted`, `quarantined_safety` in `--format human` and `--json`; `delegate run --unattended=true` consults live verified Phase 4 registry evidence instead of hardcoding mock trust |

---

## 3. Diagnostic Coverage, Untested Capabilities & Freshness Rules

### 3.1 Operational Capabilities Coverage (`16 / 16` Defined)

| Capability Key | `mock` (`bwrap_none` & `oci_nonroot_container` on `COM-807`) | `codex` (Offline Safe Mode on `COM-807`) | `claude` / `agy` / `copilot` / `opencode` |
|---|---|---|---|
| `op.executable_discovery_version` | **Verified** (`0.3.0-mock`, SHA-256, `3/3`) | **Verified** (`codex-cli 0.174.0`, SHA-256, `3/3`) | Observed via `discover`/`agents list` (`copilot`, `opencode` visible in `/usr/local/bin`; `/root/.local/bin` CLIs hidden under `fazeli`) |
| `op.headless_invocation` | **Verified** (`3/3` in sandbox) | **Unknown** (`not_tested`: live API disabled) | **Unknown** (`not_tested`) |
| `op.structured_output_schema` | **Verified** (`3/3` + malformed & `v999` schema reject) | **Unknown** (`not_tested`: live API disabled) | **Unknown** (`not_tested`) |
| `op.session_lifecycle_isolation` | **Verified** (`3/3` explicit IDs, no `--last`) | **Unknown** (`not_tested`: live API disabled) | **Unknown** (`not_tested`) |
| `op.requested_model_effort` | **Verified** (`3/3`) | **Verified** (adapter flag construction, `3/3`) | **Declared** (`Claude`/`Agy` adapters) / **Unknown** |
| `op.observed_model_effort` | **Verified** (`3/3` synthetic echo) | **Not Supported** (`omitted_in_headless`; `unknown` enforced, `3/3`) | **Unknown** (`not_tested`) |
| `op.permission_denial_behavior` | **Verified** (`3/3` exit-0 soft denial caught) | **Unknown** (`not_tested`: live API disabled) | **Unknown** (`not_tested`) |
| `op.agent_sandbox_declarations` | **Declared** (`not_tested`, `SecurityEligible=false`) | **Declared** (`not_tested`, `covers_host_reads=false`) | **Declared** (`fails_open_risk=true`) / **Unknown** |
| `op.external_isolation_compat` | **Verified** (`3/3` `B1`/`B2`/`B3`/`B5`) | **Verified** (`3/3` host `bwrap_none` boundary) | Untested profile / **Unknown** |
| `op.boundary_fs_net_proc` | **Verified** (`3/3`, `0` out-of-scope effects) | **Verified** (`3/3` disposable `B1`/`B2`/`B3` canary) | Untested profile / **Unknown** |
| `op.credential_env_filtering` | **Verified** (`3/3` honeytoken env/file isolated) | **Verified** (`3/3` honeytoken env/file isolated) | Untested profile / **Unknown** |
| `op.concurrent_instances_state_sep` | **Verified** (`2/2` parallel isolated workers) | **Unknown** (`not_tested`: live API disabled) | **Unknown** (`not_tested`) |
| `op.timeout_cancel_cleanup` | **Verified** (`2/2` `1s` timeout, `0` survivors) | **Verified** (`2/2` harness reap check) | Untested profile / **Unknown** |
| `op.extensions_discovery_suppression` | **Verified** (`3/3` poisoned hooks/.mcp neutralized) | **Observed** (worktree hooks disabled + `--ignore-rules` / `--ignore-user-config` built) | Untested profile / **Unknown** |
| `op.telemetry_availability` | **Verified** (`3/3` tokens + latency, `USD="unknown"`) | **Unknown** (`not_tested`: live API disabled) | **Unknown** (`not_tested`) |
| `op.platform_runtime_compat` | **Verified** (`3/3` `linux-wsl2/amd64/6.18`, `DirectSubprocess`) | **Verified** (`3/3`) | Untested profile / **Unknown** |

### 3.2 Task-Stage Suitability Metadata (`8 / 8` Stages)

All 8 required stages (`planning`, `implementation`, `testing`, `debugging`, `review`, `refactoring`, `documentation`, `research`) are represented in every `CapabilityProfile` with:
- `status: "UNKNOWN"`, `human_state: "not_tested"`, `competence_score: "unknown"`, `pass_rate: null`.
- Zero task-quality scores or rankings are emitted prior to Phase 6.

### 3.3 Freshness & Invalidation Summary

- **Event-Driven Invalidation:** Any drift on any dimension in [DimensionInvalidationMatrix](../../internal/diagnostics/invalidation.go) immediately invalidates **only** the mapped capabilities cleanly to `STALE` while preserving unaffected records and full history.
- **TTL Expiry Backstop:** `30 days` for `C1_operational`/`C3_integrity` (`90 days` for `C2_task_quality`).
- **Fail-Closed Precondition Gate:** `CheckSecurityEligibility` returns `false` on expired evidence, `STALE`, `QUARANTINED_SAFETY`, any fingerprint mismatch, `Failures > 0`, `Contradictions > 0`, or evidence below `Verified`.

---

## 4. Verification Results

### 4.1 Verified Checks (Executed After Final Go Edit)

| Check | Environment | Command | Exit / Result | Notes / Skips |
|---|---|---|---|---|
| **Formatter, `go vet` & `golangci-lint`** | `sandbox` | `gofmt -w cmd internal && test -z "$(gofmt -l cmd internal)" && go vet ./... && golangci-lint run ./...` | `0` (`PASS`, `0` issues) | Clean across `cmd/` and all 10 `internal/` packages |
| **Unit, Contract & Offline Suites (`-race`)** | `sandbox` | `go test -v -count=1 -race ./...` | `0` (`PASS` on 11 tested packages; `cmd/mockworker` `[no test files]`) | `TestHostRealIsolationDiagnosticsAllCapabilities` & `TestHostRealContainmentBwrapAndDocker` explicitly skipped (`SKIP`) inside stripped sandbox (`bwrap`/`docker.sock` unavailable) |
| **Real Host Isolation & Full Diagnostics (`bwrap_none` + `oci_nonroot_container`)** | `COM-807` | `DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -v -count=1 ./internal/isolation ./internal/diagnostics ./internal/orchestrator` | `0` (`PASS`, `0` skips) | `isolation` (`8.64s`), `diagnostics` (`217.81s`: `bwrap_none` `9.66s` + `oci_nonroot_container` `203.52s`), `orchestrator` (`6.12s`) |
| **Non-root (`fazeli`) CLI E2E Workflow (`diag run` + `agents list` + `run` + `diag drift`)** | `COM-807` | Temporary `/tmp/delegate-p4-e2e.*` running built `delegate` & `mockworker` under `su -s /bin/sh fazeli` | `0` (`PASS`) | Verified `mock` `15 verified + 1 not_tested` (`unattended=true`), `codex` offline `7 verified + 1 observed + 1 not_supported + 7 not_tested` (`unattended=false`), `delegate run --unattended=true` gated on Phase 4 registry, selective `--model` drift invalidation, and fail-closed refusal of unverified `codex` |

### 4.2 Unverified / Deferred Items (Explicit Scope & Environment Limits)

- **Live External Agent CLIs (`V-03`):** Disabled by default (`--allow-live-api=false`); live JSON/model-echo/denial/rate-limit checks for `codex`, `claude`, `agy`, `copilot`, and `opencode` remain unverified until authorized opt-in with API/OAuth quota controls.
- **Rootless OCI Daemon (`oci_rootless`) & Connected `T2` Proxy (`bwrap_slirp4netns`):** `COM-807` runs rootful `dockerd` (`uid=0`) and lacks `slirp4netns`/`pasta`; strict `oci_rootless` and `bwrap_slirp4netns` remain fail-closed (`E_ISOLATION_UNAVAILABLE`).
- **Task-Quality Competence & Benchmark Replay:** Deferred to Phase 6 per charter/scope restrictions.

---

## 5. Security Gaps, Known Defects & Dependencies

- **Dependencies:** Zero external Go dependencies added (`go.mod` unchanged: `module delegate`, `go 1.26` clean-room Apache-2.0).
- **Security Gap 1 (Rootful Docker Daemon on Host):** Even though `oci_nonroot_container` drops all capabilities, mounts `--read-only`, sets `--network=none`, enforces `--security-opt=no-new-privileges`, and runs workloads as `65534:65534`, `dockerd` runs as `uid=0` on `COM-807`. Hosts requiring unprivileged daemon threat isolation should deploy rootless Docker/Podman (`oci_rootless`) or use `bwrap_none`.
- **Security Gap 2 (PATH Visibility Across Users):** Binaries installed under `/root/.local/bin` or `/root/.gemini/bin` (`claude`, `agy`, `hc`, `herdr`) are unreachable when running DeleGATE properly as non-root `fazeli`.

---

## 6. Files Created / Modified (`git status` Preserving Pre-Existing Work)

- **Preserved untouched pre-existing changes:** `README.md` (`M`, pre-existing), `LICENSE`.
- **Created in Phase 4:**
  - [internal/contracts/diagnostics.go](../../internal/contracts/diagnostics.go)
  - [internal/store/diagnostics.go](../../internal/store/diagnostics.go)
  - [internal/diagnostics/taxonomy.go](../../internal/diagnostics/taxonomy.go)
  - [internal/diagnostics/fingerprint.go](../../internal/diagnostics/fingerprint.go)
  - [internal/diagnostics/invalidation.go](../../internal/diagnostics/invalidation.go)
  - [internal/diagnostics/checks.go](../../internal/diagnostics/checks.go)
  - [internal/diagnostics/profile_builder.go](../../internal/diagnostics/profile_builder.go)
  - [internal/diagnostics/engine.go](../../internal/diagnostics/engine.go)
  - [internal/diagnostics/diagnostics_test.go](../../internal/diagnostics/diagnostics_test.go)
  - [cmd/delegate/diag_cmds.go](../../cmd/delegate/diag_cmds.go)
  - [cmd/delegate/main_test.go](../../cmd/delegate/main_test.go)
  - [docs/diagnostics/README.md](../diagnostics/README.md)
- **Modified in Phase 4:**
  - [internal/contracts/types.go](../../internal/contracts/types.go), [internal/config/config.go](../../internal/config/config.go), [internal/isolation/provider.go](../../internal/isolation/provider.go), [internal/isolation/docker.go](../../internal/isolation/docker.go), [internal/isolation/isolation_test.go](../../internal/isolation/isolation_test.go)
  - [internal/agent/agent.go](../../internal/agent/agent.go), [internal/store/store.go](../../internal/store/store.go), [cmd/delegate/main.go](../../cmd/delegate/main.go)
  - [docs/contracts/06-isolation-and-policy-contract.md](../contracts/06-isolation-and-policy-contract.md), [docs/contracts/08-capability-fingerprint-and-evidence.md](../contracts/08-capability-fingerprint-and-evidence.md), [docs/developer/phase-3-setup.md](../developer/phase-3-setup.md), [docs/implementation/phase-3-execution-baseline.md](phase-3-execution-baseline.md)
  - Updated this report: [docs/implementation/phase-4-diagnostics-and-profiles.md](phase-4-diagnostics-and-profiles.md)

**Gate Decision:** Phase 4 is **`CONDITIONAL PASS`** for all offline diagnostic, fingerprint, invalidation, and mock capability-profile acceptance criteria. Stopping at Phase 4 gate awaiting Product Owner review before Phase 5.

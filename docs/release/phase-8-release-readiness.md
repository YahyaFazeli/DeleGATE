# DeleGATE — Phase 8 Release Readiness and Operational Handover

| | |
|---|---|
| **Final Acceptance Verdict** | **`READY WITH EXPLICIT LIMITATIONS`** (Production-bounded release candidate verified on Linux/WSL2 `COM-807` for **offline `mock` delegation, diagnostics, evaluation, and onboarding under `bwrap_none` and `oci_nonroot_container` at `T0_READ_ONLY` and `T1_WORKSPACE_WRITE`**; **`NOT READY`** for live external-agent unattended delegation or connected `T2` egress) |
| **Release Candidate Version** | `0.7.0-phase7` (`go 1.26`, zero external Go dependencies, `Apache-2.0`) |
| **Target Environment** | Linux / WSL2 (`linux/amd64`, verified on `COM-807` `6.18.58.1-microsoft-standard-WSL2`, Ubuntu `26.04.1 LTS`, `6` CPUs, `9.715 GiB` RAM) |
| **Date** | 2026-12-09 |
| **Authoritative Inputs** | [Charter](../charter.md), [Decision Register](../decision-register.md), [ADR-001..007](../architecture/decisions/README.md), [Contracts 01..09](../contracts/README.md), [Phase 3](../implementation/phase-3-execution-baseline.md), [Phase 4](../implementation/phase-4-diagnostics-and-profiles.md), [Phase 5](../implementation/phase-5-delegation-mvp.md), [Phase 6](../implementation/phase-6-comparison-and-decision-models.md), [Phase 7](../implementation/phase-7-onboarding-and-learning.md), [Operations Guide](../operations/README.md) |

---

## 1. Final Acceptance Statement

**DeleGATE is `READY WITH EXPLICIT LIMITATIONS`.**

All deterministic core planes (policy, isolation verification, workspace isolation, runtime PGID supervision, diagnostic fingerprinting, sealed Phase 6 benchmarking, Phase 7 onboarding/drift/learning, secret redaction, and `Q-15` non-disclosing tombstones) pass all unit, `-race`, security, reliability, packaging, and host-containment gates with **zero unresolved P0 defects**. However, DeleGATE is **NOT READY** for unattended delegation with live external coding agents (`codex`, `copilot`, `opencode`, `claude`, `agy`) or connected `T2_WORKSPACE_NET` execution because host `slirp4netns`/`pasta` egress tooling, non-root provider credentials, and authorized live API budget checks remain absent/disabled.

---

## 2. Separate Release Classification Matrix

### 2.1 By Configuration & Execution Tier

| Classification Category | Exact Configuration | Supported Tiers | Release Status | Evidence & Bounds |
|---|---|---|---|---|
| **1. Verified Offline Mock-Backed** | `mock` (`0.3.0-mock`) + `DirectSubprocess` + `bwrap_none` (`uid=1000` / `65534`) | `T0_READ_ONLY`, `T1_WORKSPACE_WRITE` | **`READY`** | Full Phase 3–7 E2E + `-race` + `B1/B2/B3/B5` + `fazeli` non-root CLI verified (`3/3` C1/C3, sealed 8-stage benchmark, onboarding + drift re-diag). |
| **1b. Verified Offline Mock (OCI Non-Root)** | `mock` (`0.3.0-mock`) + `DirectSubprocess` + `oci_nonroot_container` (`65534:65534` on rootful `dockerd`) | `T0_READ_ONLY`, `T1_WORKSPACE_WRITE` | **`READY (Bounded)`** | Verified for host docker-group/supervisor runner only; requires rootful host `dockerd` awareness (never mislabeled `oci_rootless`). `fazeli` without `docker` group uses `bwrap_none`. |
| **2a. Real Agent — Codex CLI** | `codex` (`codex-cli 0.174.0`, `/usr/local/bin/codex`) + `bwrap_none` | None unattended (`T0` discovery only) | **`NOT READY` (Offline Partial)** | CLI discovery, adapter flags, and offline `B1/B2/B3` harness probes pass; `7` live capabilities (`headless`, `JSON schema`, `session`, `denials`, `telemetry`) remain **`UNKNOWN`**. |
| **2b. Real Agent — GitHub Copilot CLI** | `copilot` (`1.0.121.`, `/usr/local/bin/copilot`) + `bwrap_none` | None unattended | **`NOT READY` (Offline Partial)** | CLI discovery & adapter conformance pass under `fazeli`; `8` live capabilities remain **`UNKNOWN`**. |
| **2c. Real Agent — OpenCode** | `opencode` (`v2.4.4`, `/usr/local/bin/opencode`) + `bwrap_none` | None unattended | **`NOT READY` (Offline Partial)** | CLI discovery & adapter conformance pass under `fazeli`; `8` live capabilities remain **`UNKNOWN`**. |
| **2d. Real Agents — Claude / Agy** | `claude`, `agy` | None | **`NOT READY` (Absent for `fazeli`)** | Not installed on `fazeli` `PATH`; live execution `UNKNOWN`. |
| **3. Experimental / Partially Verified** | `HerdrCoreAdapter` (`hc`), `oci_rootless`, `bwrap_slirp4netns`, opt-in challenger selectors | None unattended | **`NOT READY`** | Contract-tested offline only (`HerdrCoreAdapter`); `slirp4netns`/`pasta` & rootless Docker absent on `COM-807`; challengers default-off (`deferred`). |
| **4. Connected `T2` & Elevated `T3` Tiers** | `T2_WORKSPACE_NET` / `T3_ELEVATED` | `T2`: Blocked; `T3`: Human TTY gated | **`T2: BLOCKED` / `T3: HUMAN-GATED`** | `T2` refuses fail-closed (`E_ISOLATION_UNAVAILABLE`); `T3` always requires explicit `human_tty` approval (`LLM_T3_FORBIDDEN`). |

---

## 3. Release Gates Assessment (`9 / 9` Assessed)

| # | Release Gate | Status | Justification |
|---|---|---|---|
| **1** | **Functional Acceptance** | **`CONDITIONAL`** | Full Phase 3–7 workflows pass for `mock` (`bwrap_none`, `oci_nonroot_container`) and offline real-CLI discovery (`codex`, `copilot`, `opencode`); live external-agent execution unverified. |
| **2** | **Security & Isolation** | **`PASS`** | Zero P0/P1 defects; `B1/B2/B3/B5` containment, `.git` pointer/hook protection, symlink traversal checks, canary scrubbing, policy non-widening, and human approval gates all verified (`0` skips in host suite). |
| **3** | **Reliability & Recovery** | **`PASS`** | Timeouts, `-PGID` process-tree cleanup, duplicate idempotency, crash/restart recovery (`RecoverInterruptedTasks`), malformed output rejection, quota backpressure, and partial artifact preservation verified. |
| **4** | **Performance & Resource Bounds** | **`PASS`** | Measured on `COM-807` (`6` CPUs, `9.7GiB`): `onboard run` mock `7.34s` wall, `12,880 KiB` peak child RSS, `490,296 B` persisted data; full host diagnostic suite `25.14s` (`bwrap_none`) / `221.68s` (`oci_nonroot_container`). |
| **5** | **Supply Chain & Licensing** | **`PASS`** | Pure Go `1.26.8` stdlib (`0` third-party Go modules in `go list -m all`), `Apache-2.0` clean-room codebase, bit-for-bit reproducible `CGO_ENABLED=0 -trimpath -ldflags="-s -w"` builds (`4.8M` `delegate`, `2.7M` `mockworker`). |
| **6** | **Data Lifecycle & Privacy** | **`PASS`** | Safe defaults (`T0_READ_ONLY`, `fail_closed=true`), `Q-15` redacted persistence + `PurgeRecord` sweeping runs/diagnostics/onboarding under non-disclosing `AuditTombstone v1` verified. |
| **7** | **Packaging, Install, Upgrade, Rollback** | **`PASS`** | Clean non-root `fazeli` install from source, config validation, backup tarball, upgrade, rollback, and clean uninstall all verified (`exit 0`). |
| **8** | **Observability & Operator Docs** | **`PASS`** | Structured JSON/human CLI (`version`, `status`, `profile show`, `evidence list`, `eval readiness`, `onboard drift`, `learn report`) + [Operations Guide](../operations/README.md) published. |
| **9** | **User Experience & Usability** | **`CONDITIONAL`** | Operator workflows distinguish `verified`, `not_supported`, `not_tested`, `test_failed`, `evidence_expired`, and `contradicted`; live real-agent onboarding requires manual prerequisites below. |

---

## 4. Real-Agent Validation Prerequisites (Workstream for `fazeli`, `uid=1000`)

Observed host environment under `fazeli`: `PATH` includes `/usr/local/bin` with `codex` (`0.174.0`), `copilot` (`1.0.121.`), and `opencode` (`v2.4.4`); `claude`, `agy`, `slirp4netns`, and `pasta` are **missing**; no `/root` credentials were inspected or copied.

Before running live validation (`--allow-live-api --confirm-paid-api-opt-in`):
1. **Connected Egress (`T2`):** Install `slirp4netns` or `pasta` (or provision an explicit Unix-socket host egress proxy) so `bwrap_slirp4netns` can allowlist provider API endpoints cleanly without opening raw network access.
2. **Non-Root CLIs & Auth:** Install `claude` / `agy` under `~fazeli/.local/bin` if needed; authenticate `codex` / `copilot` / `opencode` directly as `fazeli` using scoped API keys or authorized accounts (never copy `/root` credentials).
3. **Quotas & Budget Bounds:** Configure explicit per-task `max_usd` and conservative `oauth_max_concurrent` (`<= 2` per `ADR-007`).
4. **Vendor Terms & Automation Rules:** Confirm subscription/API ToS permits automated headless invocation before enabling unattended dispatch.

---

## 5. Verification Evidence & Residual-Risk Register

### 5.1 Executed Verification (Current Session)

| Check | Env | Result |
|---|---|---|
| `gofmt -w cmd internal && test -z "$(gofmt -l cmd internal)" && go vet ./... && golangci-lint run ./... && go test -v -count=1 -race ./...` | `sandbox` | **PASS** (`0` lint issues; `15` tested packages pass; `4` host-gated tests cleanly `SKIP` in stripped sandbox) |
| `DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -v -count=1 ./internal/isolation ./internal/diagnostics ./internal/orchestrator ./internal/evaluation ./internal/onboarding` | `COM-807` | **PASS** (`0` skips: `isolation` `20.3s`, `diagnostics` `251.6s`, `orchestrator` `34.5s`, `evaluation` `35.1s`, `onboarding` `28.9s`) |
| Reproducible Build & SBOM Check (`CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`) | `sandbox` | **PASS** (`delegate` `4.8M` SHA-256 `de9db190f59ce0408f3d590543efbed39a8b05f932137964c51c38644cf15a16` identical across builds; `mockworker` `2.7M` SHA-256 `0790758fee7ce3d2e84c344e5885b6ee1d7340bef86bb325dfd2da19837d97b6`; `go list -m all` = `delegate` only) |
| Non-Root (`fazeli`) Clean-Install, Timing/RSS, Backup/Upgrade/Rollback/Uninstall | `COM-807` | **PASS** (`onboard_wall_sec=7.34`, `max_rss_kb=12880`, `data_bytes=490296`, `post_upgrade_profile_count=1`, `post_rollback_profile_count=1`, `uninstall_clean=OK`) |

### 5.2 Residual Risks

| Risk | Severity | Owner | Mitigation & Acceptance Status |
|---|---|---|---|
| **Live External-Agent Unverified Behavior (`V-03`)** | High (Bounded) | Operator / Product Owner | Mitigated fail-closed (`UnattendedEligible=false` blocks unattended dispatch); **Accepted for offline-bounded RC**. |
| **Missing `slirp4netns`/`pasta` (`T2` Connected Egress)** | Medium | Host Ops | `T2` refuses fail-closed (`E_ISOLATION_UNAVAILABLE`); **Accepted for offline `T0`/`T1` RC**. |
| **Rootful `dockerd` Host Posture** | Medium | Host Ops | Non-root container `65534:65534` (`oci_nonroot_container`) separated from strict `oci_rootless`; `/var/run/docker.sock` never mounted into workers; unprivileged `fazeli` uses `bwrap_none`. |

**Handover Conclusion:** **READY WITH EXPLICIT LIMITATIONS** — Safe for non-root Linux/WSL2 offline `mock`-backed `T0_READ_ONLY` / `T1_WORKSPACE_WRITE` operation and safe offline CLI discovery/onboarding; **`NOT READY`** for live external-agent unattended delegation until Section 4 prerequisites are completed. Stopped at Phase 8 gate awaiting Product Owner review.

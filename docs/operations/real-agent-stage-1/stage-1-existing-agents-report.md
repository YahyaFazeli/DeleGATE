# DeleGATE — Stage 1: Existing Agent Enablement & Live Diagnostics Report

**Date:** 2026-12-10  
**Overall Stage 1 Verdict:** **`CONDITIONAL PASS`**  
*(All three installed candidates — `codex`, `copilot`, and `opencode` — were discovered, provenance-checked, root-auth-checked without secret exposure, adapter-reconciled, and offline-diagnosed through DeleGATE's onboarding/diagnostic engine under `bwrap_none`. Live external-agent API diagnostics remain **`BLOCKED_EGRESS`** because DeleGATE's `T2` / `model_api_proxy` connected-egress path is not yet implemented and `slirp4netns`/`pasta` are absent on the host.)*

---

## 1. Executive Summary & Overall Verdict

DeleGATE **does not** claim `READY FOR USE` for live external agents from Stage 1. All three installed CLIs remain **`UnattendedEligible: false`** (`VerifiedUnattendedTiers: []`), and all 8 Phase 6 task-stage quality scores remain **`UNKNOWN`**.

| Agent ID | Installed Version | Outcome Classification | Root Auth Readiness | Offline `bwrap_none` Profile | Unattended Eligible |
|---|---|---|---|---|---|
| `codex` | `codex-cli 0.174.0` | **`BLOCKED_EGRESS`** | Authenticated (`Logged in using ChatGPT`) | `prof_ff8382b5a8c2dece` (`6` verified, `1` not_supported, `9` not_tested) | `false` (`[]`) |
| `copilot` | `GitHub Copilot CLI 1.0.121.` | **`BLOCKED_EGRESS`** *(also `AUTHENTICATION_REQUIRED` / ambiguous)* | `gh auth status` not logged in; env tokens `unset`; no `copilot auth status` CLI | `prof_12177fb881e6bf97` (`6` verified, `10` not_tested) | `false` (`[]`) |
| `opencode` | `opencode v2.4.4` | **`AUTHENTICATION_REQUIRED`** & **`BLOCKED_EGRESS`** | `opencode auth list` -> `No authenticated integrations` | `prof_725dbd601ced66f0` (`6` verified, `10` not_tested) | `false` (`[]`) |

---

## 2. Root Execution Identity & Environment Details

- **Authorized Identity:** `uid=0(root) gid=0(root) groups=0(root),65534(nogroup)` (`HOME=/root`), explicitly authorized by the Product Owner for Stage 1 only. **No non-root validation workstream was in scope or performed in Stage 1.**
- **Host OS / Kernel:** `Linux sandbox 6.18.58.1-microsoft-standard-WSL2 #1 SMP PREEMPT_DYNAMIC Tue Oct 27 00:24:11 UTC 2026 x86_64 GNU/Linux` (`linux/amd64`), `go version go1.26.8 linux/amd64`.
- **Containment Boundary:** Root host privileges were never treated as a worker isolation substitute; workers executed under `bwrap_none` (`--unshare-all --clearenv --cap-drop ALL --uid 65534 --gid 65534`) and `oci_nonroot_container` (`65534:65534` on rootful `dockerd`).

---

## 3. Initial Git State & Preservation

- **Repository Root:** `/home/repos/personal/delegate` (branch `main`)
- **Initial & Final `git status --short`:** `M README.md`, `?? cmd/`, `?? docs/`, `?? go.mod`, `?? internal/`
- **Staged Diff (`git diff --cached --stat`):** empty
- **Confirmation:** Pre-existing `M README.md` was preserved untouched; nothing was staged, committed, tagged, pushed, or deleted.

---

## 4. Per-Agent Executable, Provenance & Root-Auth Matrix

| Candidate | `command -v` | Canonical Path | Version | Package Provenance | Root Auth Check (No Secrets Exposed) |
|---|---|---|---|---|---|
| `codex` | `/usr/local/bin/codex` | `/usr/local/lib/node_modules/@openai/codex/bin/codex.js` (native `x86_64-unknown-linux-musl/bin/codex`) | `codex-cli 0.174.0` | `@openai/codex@0.174.0` (`Apache-2.0`) | `codex login status` -> `Logged in using ChatGPT` (`exit 0`) |
| `copilot` | `/usr/local/bin/copilot` | `/usr/local/lib/node_modules/@github/copilot/npm-loader.js` | `GitHub Copilot CLI 1.0.121.` | `@github/copilot@1.0.118` (`package.json` vs `1.0.121` native binary) | `gh auth status` -> not logged in (`exit 1`); `COPILOT_GITHUB_TOKEN`/`GH_TOKEN`/`GITHUB_TOKEN` `unset`; `/root/.copilot` present |
| `opencode` | `/usr/local/bin/opencode` | `/usr/local/lib/node_modules/@opencode/cli/bin/opencode.exe` | `opencode v2.4.4` | `@opencode/cli@2.4.4` (`MIT`) | `opencode auth list` -> `No authenticated integrations` (`exit 0`) |

Detailed candidate reports: [codex.md](codex.md), [copilot.md](copilot.md), [opencode.md](opencode.md).

---

## 5. Offline Diagnostic Coverage & Results (WS-5 & WS-7)

Executed via `delegate onboard run --agent <id> --sandbox bwrap_none --json` (default `/root/.local/share/delegate` store, `--allow-live-api=false`):
- **`codex`, `copilot`, `opencode` all `Verified` (`6/6` offline/isolation capabilities):**
  - `op.executable_discovery_version`
  - `op.requested_model_effort`
  - `op.external_isolation_compat` (`bwrap_none` `Create -> Verify(B1,B2,B3,B5) -> Destroy`)
  - `op.boundary_fs_net_proc`
  - `op.credential_env_filtering`
  - `op.platform_runtime_compat`
- **`not_supported` (`1` on `codex`):** `op.observed_model_effort` (`codex exec --json` omits resolved model).
- **`not_tested` (`9` on `codex`, `10` on `copilot`/`opencode`):** All live-execution capabilities (`op.headless_invocation`, `op.structured_output_schema`, `op.session_lifecycle_isolation`, `op.permission_denial_behavior`, `op.concurrent_instances_state_sep`, `op.extensions_discovery_suppression`, `op.timeout_cancel_cleanup`, `op.telemetry_availability`, `op.agent_sandbox_declarations`, plus `op.observed_model_effort` on `copilot`/`opencode`).
- **Task-Stage Suitability (`stage.*`):** All `8` stages remain `UNKNOWN` / `not_tested` (`competence_score: "unknown"`).

---

## 6. Live Diagnostic Status

- **Status:** **`BLOCKED`** (`BLOCKED_EGRESS` for all 3 candidates; additionally `AUTHENTICATION_REQUIRED` for `opencode` and unverified for `copilot`).
- **Reason:**
  1. `internal/isolation/bwrap.go` (`Create`) and `internal/isolation/docker.go` (`Create`) both fail-closed reject `req.NetworkMode != NetworkNone`; no `model_api_proxy` / `allowlist_proxy` exists yet.
  2. `slirp4netns` and `pasta` are absent on the host.
  3. `internal/diagnostics/checks.go` currently skips non-`mock` live checks (`DiagSkippedPrerequisite`) even when `AllowLiveAPI=true`.

---

## 7. Network Isolation / Egress Provider & Negative-Test Evidence

- `DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -v -count=1 ./internal/isolation` (`COM-807`): **PASS** (`5.604s`) — `TestFailClosedIsolationSelectionAndRefusals` verified `bwrap_none` refuses `network_mode=model_api_proxy`, `oci_rootless` refuses rootful `dockerd`, and `TestHostRealContainmentBwrapAndDocker` verified `B1/B2/B3/B5` + `0o700` workspace writes under both `bwrap_none` (`0.12s`) and `oci_nonroot_container` (`4.82s`).
- `delegate diag run --agent codex --sandbox bwrap_slirp4netns --allow-live-api --json` (`COM-807`): **Verified fail-closed** — `isolation_verified: false`, `unattended_eligible: false`, only `3` non-isolation checks passed (`1` `not_supported`, `12` `not_tested`).

---

## 8. Capability Profile / Fingerprint References & Freshness

- `codex`: `prof_ff8382b5a8c2dece` | `sha256:ff8382b5a8c2dece26ca5fcd73ffa5120e31948f7fe9b6d6a7d31867c164e701` | `FRESH` (`expires_at_utc` 30d TTL)
- `copilot`: `prof_12177fb881e6bf97` | `sha256:12177fb881e6bf971afa76af30ed00616645732f4584bb1e33cbe342f08dfa67` | `FRESH`
- `opencode`: `prof_725dbd601ced66f0` | `sha256:725dbd601ced66f057e18eda033469645dedaef8502b857a3f82c8c4dba329e0` | `FRESH`

---

## 9. Live-Call Count & Spend

- **Live API calls executed:** **`0`** (retries: `0`)
- **Aggregate spend:** **`$0.00` USD** (strictly within the **USD 3.00** aggregate ceiling)

---

## 10. Tests Executed & Exact Results

| Command | Env | Result |
|---|---|---|
| `gofmt -w cmd internal && test -z "$(gofmt -l cmd internal)" && go vet ./... && golangci-lint run ./... && go test -count=1 -race ./...` | `sandbox` | **PASS** (`0` lint issues; `15` packages pass; `cmd/mockworker` no test files; host-gated tests skipped) |
| `DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -v -count=1 ./internal/isolation` | `COM-807` | **PASS** (`5.604s`, `0` skips) |
| `DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -v -count=1 -run TestHostRealIsolationDiagnosticsAllCapabilities/bwrap_none ./internal/diagnostics` | `COM-807` | **PASS** (`17.453s`) |
| `DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -v -count=1 ./internal/onboarding` (with built `./bin/{delegate,mockworker}`) | `COM-807` | **PASS** (`19.719s`, `0` skips) |

*(Note: A combined run of `DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -count=1 ./internal/isolation ./internal/diagnostics ./internal/onboarding` prior to building `./bin/mockworker` failed on `internal/onboarding` due to missing `./bin/mockworker` and saw a transient `contradicted: 1` on `bwrap_none` in `TestHostRealIsolationDiagnosticsAllCapabilities`; both `internal/diagnostics/bwrap_none` and `internal/onboarding` passed cleanly when re-run.)*

---

## 11. Files Changed, Packages & Configuration

- **Modified Go files (narrow Stage 1 adapter/security fixes + regression tests):**
  - `internal/agent/agent.go` (Codex explicit resume + `cached_input_tokens`; Copilot `COPILOT_HOME`/`COPILOT_CACHE_HOME` + nested `data.*` parsing; OpenCode `-m` model flag + `sessionID` + `part.tokens`/`part.cost` parsing)
  - `internal/agent/agent_test.go` (Stage 1 regression tests)
  - `internal/config/config.go` (`IsForbiddenEnvVar` additions: `PYTHONPATH`, `NODE_OPTIONS`, `SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE`, `X_API_KEY`, `COOKIE`, `AUTH_HEADER`)
  - `internal/redact/redact.go` (`x-api-key:`, JWT, URL userinfo scrubbing)
  - `internal/isolation/isolation_test.go` (`0o700` per-worker dirs check)
- **Created Stage 1 operational artifacts:** `docs/operations/real-agent-stage-1/{plan,task-ledger,work-log,checkpoint,codex,copilot,opencode,security-review,stage-1-existing-agents-report}.md`
- **Packages installed / dependency changes:** **None** (`0` Ubuntu packages installed, `0` Go dependencies added).

---

## 12. Security Review Findings & Unresolved Risks

See [security-review.md](security-review.md) for full details:
- **P0-1:** No `model_api_proxy` / `allowlist_proxy` or `slirp4netns` netns wiring exists yet.
- **P0-2:** Root auth absent/unverified for `opencode` and `copilot`.
- **P1-1:** Extend `parseGenericJSONL` for nested `data.*` / `part.state.*` error & denial extraction before live runs.
- **P2-1 / P2-2:** Reconcile `AgentReportedSuccess: false` on exit-0 T0 runs; extend `redact.go` (`ghs_`/`ghr_`, `CREDENTIAL`/`PASS`).

---

## 13. Exact Next Steps (Stage 2 & Stage 3)

1. **Before Live Qualification (Prerequisite for Stage 1 re-run & Stage 2):**
   - Install `slirp4netns` (`1.3.3-1` from Ubuntu `resolute/universe`) and implement host-side `model_api_proxy` + `bwrap_slirp4netns` in `internal/isolation/` with DNS-on-host, IPv4/IPv6 SSRF filtering, UDP/QUIC drop, and redirect/CONNECT enforcement.
   - Implement real-CLI live execution paths in `internal/diagnostics/checks.go` when `AllowLiveAPI=true` + verified `T2` egress, and harden `parseGenericJSONL` nested denials.
   - Authenticate `copilot` (`gh auth login` or scoped token) and `opencode` (`opencode auth login`) on the authorized account.
2. **Stage 2 (Claude Code & Antigravity Enablement):** Discover, provenance-check, and diagnose `claude` (`2.1.339` observed on `PATH`) and `agy` (`1.5.27` observed on `PATH`) using the same gated workflow.
3. **Stage 3 (Cross-Agent Comparison):** Once candidates achieve `LIVE_DIAGNOSTICS_VERIFIED` and `UnattendedEligible=true`, execute Phase 6 sealed comparative benchmarks under identical fingerprints.

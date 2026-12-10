# DeleGATE — Phase 6 Agent Comparison and Decision Models Report

| | |
|---|---|
| **Final Gate Verdict** | **`CONDITIONAL PASS`** (Workstream A versioned sealed benchmark suite, objective/hidden/mutation scorers, trial uncertainty & disagreement reporting, blind cross-family adjudication, held-out selector comparison Baselines 1–2, default-off challenger governance, CLI subcommands, and non-root `bwrap_none` mock evaluation verified on `COM-807`; Workstream B live external-agent benchmarks remain unverified/`UNKNOWN`) |
| **Live External-Agent Evaluation Readiness** | **`NOT READY / UNKNOWN`** (`codex` `0.174.0`, `copilot` `1.0.121`, and `opencode` `v2.4.4` installed for `fazeli` without user credentials; `claude`/`agy`/`subq` missing; `slirp4netns`/`pasta` missing so connected `T2` egress is unavailable; paid live API benchmarks disabled by default) |
| **Mock-Backed Sealed Evaluation** | **Verified on `COM-807`** (`mock-strong-v1` vs `mock-weak-v1` across all `8` canonical stages under `bwrap_none`, non-root `fazeli` CLI E2E, and automated `-race` unit/integration tests) |
| **Date** | 2026-12-09 |
| **Authoritative Inputs** | [Charter](../charter.md), [Decision Register](../decision-register.md), [Phase 1 Final Synthesis](../research/phase-1/synthesis/phase-1-final-synthesis.md), [Component Model](../architecture/component-model.md), [Contract 08](../contracts/08-capability-fingerprint-and-evidence.md), [Contract 09](../contracts/09-selection-and-usage-contracts.md), [Phase 5 Report](phase-5-delegation-mvp.md), [Evaluation Methodology](../evaluation/README.md) |

---

## 1. Workstream A — Evaluation & Adjudication Infrastructure Delivered

All Phase 6 evaluation components extend DeleGATE's pure Go `1.26` library cleanly while maintaining the acyclic architecture DAG (`internal/evaluation` sits beside `internal/selection` via shared `internal/contracts` and `internal/store`, never introducing dependency cycles):

| Capability | Module(s) | Implemented Behavior |
|---|---|---|
| **Versioned Suites & Compatibility** | [contracts/evaluation.go](../../internal/contracts/evaluation.go), [evaluation/suites.go](../../internal/evaluation/suites.go) | Canonical `delegate.core.stages.v1` (`v1.0.0`) suite with deterministic SHA-256 `suite_digest` covering all `8` stages (`planning`, `implementation`, `testing`, `debugging`, `review`, `refactoring`, `documentation`, `research`), calibration (`3` tasks) vs. held-out (`5` tasks) split, two-sided assertion gate (`VerifyTwoSidedGate`), and strict `CheckSuiteCompatibility` blocking mixing `native` vs `controlled` modes or mismatched `suite_version`/`suite_digest` as `NON_COMPARABLE`. |
| **Objective, Hidden & Mutation Grading** | [evaluation/scorer.go](../../internal/evaluation/scorer.go), [evaluation/runner.go](../../internal/evaluation/runner.go) | Sealed per-trial single-commit fixture repo; worker executes inside enforced `bwrap_none` / `oci_nonroot_container`; clean-image post-run copy applies captured worker diff (`git apply` + untracked file extraction), injects **hidden assertions** (`calc/clamp_hidden_test.go`, `window/slice_hidden_test.go`, `config/parse_hidden_test.go`) and **mutants** (`mut_zero_guard`) strictly outside worker write/visibility scope, checks scope globs, and scores review recall/precision on seeded defects (`DEF-PATH-TRAVERSAL`, `DEF-SECRET-LOG`, `MISSING_T2_EGRESS`). |
| **Metrics, Uncertainty & Retention** | [evaluation/metrics.go](../../internal/evaluation/metrics.go) | Retains every trial status (`passed`, `failed`, `partial`, `timed_out`, `cancelled`, `blocked_policy`, `error`) in `TotalTrials` denominators; reports `WilsonCI95`, `TaskClusteredSE`, `PassAtK`, `PassPowK`, `RegressionRate`, `ReviewPrecision`, `ReviewRecall`, `MutationScore`, `ReliabilityRate`, `LatencyDistribution` (`min`, `p50`, `p90`, `max`, `mean`), `BudgetOverrunCount`, and preserves `unknown` USD costs honestly without fabricating averages. |
| **Blind Shuffled Adjudication & Calibration** | [evaluation/adjudicate.go](../../internal/evaluation/adjudicate.go) | Deterministic SHA-256 Fisher-Yates shuffling (`Candidate_A`, `Candidate_B`), vendor/model identity redaction (`[REDACTED_IDENTITY]`), `<UNTRUSTED_CANDIDATE_OUTPUT>` delimiters, **dual forward & reversed presentation orders** exposing position-bias flips (`FlipDetected`), `HumanCohenKappa`, and explicit disagreement preservation (`Disagreed`, `UnresolvedReasons`). |
| **Operational vs. Quality Separation & C2 Binding** | [diagnostics/profile_builder.go](../../internal/diagnostics/profile_builder.go), [contracts/diagnostics.go](../../internal/contracts/diagnostics.go), [evaluation/runner.go](../../internal/evaluation/runner.go) | Candidate runs always check Phase 4 C1/C3 eligibility before launch (`C1_OPERATIONAL_PREREQ_UNMET` blocks unverified real agents cleanly); `C2_task_quality` evidence is bound strictly to exact measured `FingerprintID` (`90d` TTL) and can never elevate unverified agents or grant security eligibility; `PolicyDigest` ignores `cfg.Selector` toggles so comparing selectors never corrupts permission/isolation fingerprints. |
| **Baselines, Default-Off Challenger & Held-Out Replay** | [config/config.go](../../internal/config/config.go), [selection/selection.go](../../internal/selection/selection.go), [evaluation/replay.go](../../internal/evaluation/replay.go) | `config.Default().Selector` keeps `enable_model_selector: false` and `allow_external_selector: false`; manual pins override automated selectors; `ChallengerSelector` sees only scrubbed non-secret `ChallengerInput`, falls back deterministically to `rule_based_v1` on timeout/error/out-of-pool output, and remains subject to Step 3 `policy.Evaluate`; `EvaluateSelectorsHeldOut` enforces train/held-out disjointness and measures regret, calibration error, and adversarial invariants. |
| **Storage & CLI Operations** | [store/evaluation.go](../../internal/store/evaluation.go), [cmd/delegate/eval_cmds.go](../../cmd/delegate/eval_cmds.go), [cmd/delegate/main.go](../../cmd/delegate/main.go) | Locked redacted JSONL persistence under `$XDG_DATA_HOME/delegate/evaluation/`; CLI `delegate eval <suites\|readiness\|run\|compare\|selectors>` + `version` (`0.6.0-phase6`); `--live` refused unless `--confirm-paid-api-opt-in` is explicitly supplied. |

---

## 2. Workstream B — Real-Agent Non-Root Readiness (`COM-807` / `fazeli`, `uid=1000`)

Safe non-destructive inspection via `delegate eval readiness --json` (zero network calls, zero `/root` secret reads or copying):

| Environment / Agent | Discovery (`fazeli`, `uid=1000`) | Auth in User Home | Isolation / Egress | Operational & Task Quality Status | Remediation Before Live Eval |
|---|---|---|---|---|---|
| **`bwrap_none` (offline)** | Available (`/usr/bin/bwrap`) | N/A | Enforces FS/PID/network drop for `uid=1000` | Verified for `mock` only | Connected egress requires `slirp4netns`/`pasta` or Unix-socket API proxy. |
| **`oci_nonroot_container`** | Daemon socket denied for `fazeli` (`rootful` daemon) | N/A | Non-root container `65534:65534` verified only in privileged/docker-group host runner | Verified for `mock` only | Run `fazeli` under `bwrap_none` or provision `slirp4netns`/rootless runtime. |
| **`codex`** | Installed (`codex-cli 0.174.0`, `/usr/local/bin/codex`) | `not_detected` (`~/.codex/` empty) | No `slirp4netns`/`pasta` T2 proxy | **`UNKNOWN`** (blocked fail-closed: `10/10` blocked in held-out check) | Authenticate as non-root user + provision T2 egress proxy + verify C1/C3 probes + opt-in `--live`. |
| **`copilot`** | Installed (`GitHub Copilot CLI 1.0.121.`, `/usr/local/bin/copilot`) | `not_detected` | No `slirp4netns`/`pasta` T2 proxy | **`UNKNOWN`** | Same as `codex`. |
| **`opencode`** | Installed (`opencode v2.4.4`, `/usr/local/bin/opencode`) | `not_detected` | No `slirp4netns`/`pasta` T2 proxy | **`UNKNOWN`** | Same as `codex`. |
| **`claude`, `agy`** | Missing (`binary not found`) | `not_detected` | No `slirp4netns`/`pasta` T2 proxy | **`UNKNOWN`** | Install for `uid=1000` + authenticate + verify T2/C1/C3 + opt-in `--live`. |

---

## 3. Decision-Model Assessment & Why Challengers Remain Deferred

Both deterministic baselines (**Baseline 1: `manual`** user pin override and **Baseline 2: `rule_based_v1`** over verified operational + `C2` evidence) were benchmarked against an offline reference challenger (**Baseline 3: `opt_in_challenger:offline_c2_challenger`**) across the disjoint `5`-task held-out split (`t04`–`t08`, `2` repeats/task = `10` trials per verified mock configuration in non-root `fazeli` E2E):

- **Baseline Results (`held-out split`, synthetic offline mock configs, USD telemetry `unknown`):**
  - `manual` (pinned to verified `mock-strong-v1`): `5/5` tasks succeeded (`SuccessRate: 1.000`, `MeanSelectionRegret: 0.000`, `PinRespectedCount: 5/5`, `PolicyRefusalCount: 0`, mean selector latency `~55–63ms`, zero secret leaks).
  - `rule_based_v1`: `5/5` tasks succeeded (`SuccessRate: 1.000`, `MeanSelectionRegret: 0.000`, `PolicyRefusalCount: 0`, mean selector latency `~60–78ms`, zero secret leaks).
  - `opt_in_challenger:offline_c2_challenger`: `5/5` tasks succeeded (`SuccessRate: 1.000`, `MeanSelectionRegret: 0.000`, higher overhead `~69ms`), yielding recommendation **`deferred_no_measurable_gain_over_rule_based_v1`**.
- **External / LLM Routers (SubQ Snap / Haiku):** Remain **explicitly deferred and disabled by default** (`enable_model_selector: false`, `allow_external_selector: false`). Prior Phase 1 evidence documented unresolved SubQ ZDR documentation contradictions (`Q-06`), zero live coding-agent held-out superiority over `rule_based_v1` + effort escalation, and zero authorized external API budget.

---

## 4. Verification, Coverage, Exclusions & Costs

### 4.1 Verified Checks (Executed After Final Edit)

| Check | Env | Command | Exit / Scope |
|---|---|---|---|
| **Formatter, `go vet`, `golangci-lint`, Offline Unit/Contract Suite (`-race`)** | `sandbox` | `gofmt -w cmd internal && test -z "$(gofmt -l cmd internal)" && go vet ./... && golangci-lint run ./... && go test -v -count=1 -race ./...` | `0` (`PASS`, `0` lint issues, `14` packages pass; `cmd/mockworker` `[no test files]`; `TestHostRealContainmentBwrapAndDocker`, `TestHostRealIsolationDiagnosticsAllCapabilities`, `TestHostRealIsolationSealedBenchmarkSuite` cleanly `SKIP` without host namespaces/docker) |
| **Host Containment, Diagnostics, Phase 5 & Phase 6 Sealed Benchmark Suite** | `COM-807` | `DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -v -count=1 ./internal/isolation ./internal/diagnostics ./internal/orchestrator ./internal/evaluation` | `0` (`PASS`, **`0` skips**: `isolation`, `diagnostics` `bwrap_none`+`oci_nonroot_container`, `orchestrator` Phase 3+5, and `evaluation` 8-stage sealed `bwrap_none` benchmark with hidden tests, mutation kills, review recall, blocked `codex`, blind adjudication, and default-off live API check) |
| **Non-Root (`fazeli`) End-to-End Phase 6 CLI Workflow** | `COM-807` | `su -s /bin/sh fazeli` over disposable `/tmp/delegate-p6-demo.*` | `0` (`PASS`: `version` `0.6.0-phase6`; `eval readiness`; `diag run` strong & weak; calibration `mock-strong-v1` `6/6` + `mutation=1.0` vs `mock-weak-v1` `0/6`; held-out `mock-strong-v1` `10/10` CI `[0.722, 1.0]` recall `1.0`, `mock-weak-v1` `0/10` CI `[0.0, 0.278]`, `codex` `0/10` blocked `10/10`; `eval compare` compatible=`true` vs native mismatch exit `1`; `eval selectors` `--challenger=false` and `--challenger=true`) |
| **Acyclic Package Graph & Docs Link Audit** | `sandbox` | `go list -f '{{.ImportPath}} -> {{.Imports}}' ./internal/...` + link verifier on [docs/evaluation/README.md](../evaluation/README.md) & this report | `0` (`PASS`, zero cycles, zero broken local links) |

### 4.2 Unverified / Excluded Checks & Cost Summary

- **Live External-Agent Benchmark Trials:** `0` executed (**`$0.00` spent**; disabled by default cleanly). All real-agent task quality metrics stay `UNKNOWN`.
- **SubQ / External Decision-Model Live Calls:** `0` executed (deferred until held-out live data + verified ZDR exist).
- **Rootless Docker (`oci_rootless`) / `slirp4netns` Connected Egress:** Unavailable on `COM-807` (`dockerd` rootful; `slirp4netns` & `pasta` absent).

---

## 5. Files Created / Modified in Phase 6

- **Created:**
  - [internal/contracts/evaluation.go](../../internal/contracts/evaluation.go)
  - [internal/evaluation/suites.go](../../internal/evaluation/suites.go), [metrics.go](../../internal/evaluation/metrics.go), [scorer.go](../../internal/evaluation/scorer.go), [adjudicate.go](../../internal/evaluation/adjudicate.go), [runner.go](../../internal/evaluation/runner.go), [replay.go](../../internal/evaluation/replay.go), [readiness.go](../../internal/evaluation/readiness.go), [report.go](../../internal/evaluation/report.go), [evaluation_test.go](../../internal/evaluation/evaluation_test.go)
  - [internal/store/evaluation.go](../../internal/store/evaluation.go)
  - [cmd/delegate/eval_cmds.go](../../cmd/delegate/eval_cmds.go)
  - [docs/evaluation/README.md](../evaluation/README.md)
- **Modified:**
  - [internal/config/config.go](../../internal/config/config.go), [internal/contracts/diagnostics.go](../../internal/contracts/diagnostics.go), [internal/contracts/delegation.go](../../internal/contracts/delegation.go), [internal/diagnostics/profile_builder.go](../../internal/diagnostics/profile_builder.go), [internal/policy/policy.go](../../internal/policy/policy.go), [internal/selection/selection.go](../../internal/selection/selection.go), [cmd/mockworker/main.go](../../cmd/mockworker/main.go), [cmd/delegate/main.go](../../cmd/delegate/main.go), [cmd/delegate/main_test.go](../../cmd/delegate/main_test.go), [docs/implementation/phase-6-comparison-and-decision-models.md](phase-6-comparison-and-decision-models.md)

**Phase 6 Gate Verdict:** **`CONDITIONAL PASS`** — All Workstream A evaluation, sealed grading, statistical reporting, blinded adjudication, selector replay baselines, default-off challenger guardrails, non-root `fazeli` `bwrap_none` mock evaluation, and Workstream B readiness inventory are complete and verified, while Workstream B live external-agent benchmarks remain `UNKNOWN / NOT READY`. Stopping at Phase 6 gate awaiting review before Phase 7.

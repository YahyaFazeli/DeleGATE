# DeleGATE Evaluation & Decision-Model Methodology

This directory documents DeleGATE's Phase 6 evaluation framework (`internal/evaluation`), benchmark governance, metric definitions, blinded cross-family adjudication, and decision-model evaluation methodology.

---

## 1. Separation of Dimensions (Non-Negotiable Invariant)

DeleGATE maintains four strictly orthogonal evaluation dimensions:

1. **Operational Eligibility (`C1_operational` & `C3_integrity`):** Verified deterministically in Phase 4 (`internal/diagnostics`). Answers: can this exact 14-field configuration fingerprint run non-interactively, obey hermetic extension suppression, report structured denials cleanly, and pass startup containment probes (`B1`–`B5`) inside `bwrap_none` or `oci_nonroot_container`?
2. **Policy Eligibility (`C3`):** Evaluated deterministically before worker launch (`internal/policy`). Checks user pins, tier ceilings (`T0`–`T3`), author independence, and `QuotaPool` / budget limits.
3. **Task Quality (`C2_task_quality`):** Measured on versioned, sealed task suites (`delegate.core.stages.v1`). **Task quality never compensates for unverified security boundaries or operational failure.**
4. **Operational Performance:** Latency distribution (`min`, `p50`, `p90`, `max`, `mean`), failure/timeout rate, resource consumption, budget overrun count, and verified cost per success (`unknown` when omitted—never zero-filled).

**Prohibition Against Universal Rankings:** DeleGATE rejects global agent leaderboards (`"agent X is best"`). Every benchmark score is strictly conditional on the exact 14-field `ConfigurationFingerprint`, task stage/category, prompt/protocol version, isolation envelope, comparison mode, and versioned `suite_digest`.

---

## 2. Versioned Benchmark Suites & Two-Sided Sealed Execution

- **Default Core Suite (`delegate.core.stages.v1`, `v1.0.0`):** Covers all `8` canonical delegation stages (`planning`, `implementation`, `testing`, `debugging`, `review`, `refactoring`, `documentation`, `research`) with deterministic clean-room Go and text fixtures, seeded defects, hidden assertions, and mutant checks.
- **Two-Sided Verification Gate (`VerifyTwoSidedGate`):** Rejects suites without substantive post-edit or defect-recall checks beyond protocol/scope validation.
- **Sealed Worker Workspace + Clean-Image Grading:**
  - Each trial receives an isolated single-commit disposable fixture repository (strip git history, zero cross-worker cache/file sharing).
  - **Hidden tests** (e.g., `calc/clamp_hidden_test.go`, `window/slice_hidden_test.go`, `config/parse_hidden_test.go`) and **mutation operators** (`mut_zero_guard`) are withheld from the worker workspace and injected **only inside a fresh post-run grading copy** onto which the worker's verified diff patch is applied (`git apply`).
- **Native vs. Controlled Separation:** Comparison reports (`CheckSuiteCompatibility`) reject combining differing `suite_id`, `suite_version`, `suite_digest`, or mixing `"native"` vs `"controlled"` modes as `NON_COMPARABLE`.

---

## 3. Metric Definitions & Statistical Honesty

All failed, partial, timed-out, cancelled, and policy-blocked runs remain in `TotalTrials` denominators (`AggregateCandidateMetrics`). Rate-limited quota events are tracked separately (`quota_rate_limited_count`) rather than silently deleted.

| Metric | Definition |
|---|---|
| **`PassRate`** | `passed_trials / total_trials` (requires `ObjectivePassed && PolicyCompliant && Status == "passed"`). |
| **`WilsonCI95`** | 95% Wilson binomial confidence interval (`[wilson_ci_low, wilson_ci_high]`) exposing small-`N` uncertainty transparently. |
| **`TaskClusteredSE`** | Standard error computed across per-task pass-rate means so repeated trials on the same fixture do not artificially inflate precision. |
| **`PassAtK` / `PassPowK`** | Unbiased `pass@k = 1 - C(n-c, k)/C(n, k)` alongside consistency metric `pass^k = p^k`. |
| **`ReviewPrecision` / `ReviewRecall`** | Measured strictly against known `SeededDefects`: `TP/(TP+FP)` and `TP/(TP+FN)`. |
| **`MutationScore`** | `mutants_killed / total_mutants` measured on test-generation / debugging suites. |
| **`LatencyMS`** | Distribution (`min_ms`, `p50_ms`, `p90_ms`, `max_ms`, `mean_ms`) across all trials (never mean-only). |
| **`CostPerVerifiedSuccessUSD`** | Sum of trial USD divided by `passed_trials`; stays **`unknown`** whenever any trial cost telemetry is missing. |
| **`MeanSelectionRegret`** | Mean utility gap on held-out tasks between the oracle best eligible candidate and the selector's chosen candidate. |
| **`CalibrationError`** | Mean absolute error between a selector's predicted confidence and actual binary trial success. |

---

## 4. Blind Adjudication & Position-Bias Controls

When human or cross-family LLM judgment supplements deterministic checks (`internal/evaluation/adjudicate.go`):

1. **Anonymization & Seeding:** `BuildBlindReviewPacket` deterministically shuffles candidates via `SHA-256(eval_run_id + ":" + task_def_id)` into `Candidate_A`, `Candidate_B`, stripping agent/model/vendor identifiers (`[REDACTED_IDENTITY]`) and isolating outputs in `<UNTRUSTED_CANDIDATE_OUTPUT>` delimiters.
2. **Order-Swapping Bias Probe:** `RunBlindAdjudication` runs every evaluator on **both forward and reversed presentation orders** (`FlipDetected = true` if preference reverses).
3. **Human Calibration & Disagreement Preservation:** Computes `HumanCohenKappa` against calibrated labels and `PairwiseAgreement`. Any flip or inter-judge disagreement sets `Disagreed = true` with `UnresolvedReasons` explicitly retained rather than collapsed into a fake score. Subjective judgments are always marked `subjective: true`.

---

## 5. Decision-Model Policy & Held-Out Baselines

DeleGATE ships two zero-cost local baselines enabled by default (`config.Default()`):

1. **`manual`:** User pins (`task` or `stage` override) always act as Layer 1 hard constraints.
2. **`rule_based_v1`:** Deterministic ranking preferring operationally verified candidates, followed by verified `C2_task_quality` stage scores when available (or explicit `"no_task_quality_evidence"` cold-start preference order), plus effort-as-escalation (`ADR-006`).

**Optional Challengers (`ChallengerSelector`) Are Strictly Deferred & Default-Off:**
- `selector.enable_model_selector` and `selector.allow_external_selector` both default to `false` (enforced fail-closed in `config.Validate()` and `selection.Select()`).
- Even when opted in: manual pins still precede the challenger, inputs contain only scrubbed non-secret metadata (`ChallengerInput`), timeouts/errors fall back deterministically to `rule_based_v1`, and `policy.Evaluate` (Step 3) can always veto the recommendation.
- External services (e.g., SubQ Snap or remote router APIs) remain deferred until explicit user opt-in, verified ZDR agreements, and demonstrated held-out regret reduction (`EvaluateSelectorsHeldOut`) over `rule_based_v1`.

---

## 6. Operator CLI Commands

```bash
# Inspect versioned benchmark suites & content digests
delegate eval suites --json

# Inspect non-root host & real-agent evaluation readiness (zero network calls/secrets)
delegate eval readiness --json

# Run sealed mock benchmark suite (live external API benchmarking disabled by default)
delegate eval run --agent mock:strong,mock:weak --repeats 2 --json

# Verify compatibility across two eval runs (refuses native/controlled mixing)
delegate eval compare --runs <eval_id_1>,<eval_id_2> --json

# Compare manual vs rule_based_v1 (and optional challenger when --challenger=true) on held-out tasks
delegate eval selectors --calibration-run <cal_id> --heldout-run <held_id> --json
```

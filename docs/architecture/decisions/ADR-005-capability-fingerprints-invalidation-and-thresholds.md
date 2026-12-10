# ADR-005: Configuration Fingerprints, Invalidation & Verification Thresholds

| | |
|---|---|
| **Status** | **Accepted** (Ratified by Product Owner `2026-12-09`; 14-field fingerprint & invalidation rules active; numeric `Q-11` sample/patch calibration remains scheduled for Phase 4 `V-07`) |
| **Maps To** | `Q-03`, `Q-04`, `Q-11`, `R-01`, `R-03`, `R-05`, `AC-2`, `AC-3` |
| **Phase 1 Evidence** | `EV-05`, `EV-07`, `EV-16`, `EV-17` |

---

## Context

Phase 1 demonstrated that harness/scaffold choice shifts token cost up to ~40x (`EV-17`), effort shifts cost up to 42x (`arXiv:2610.34491`), and CLIs mutate behavior silently across minor releases (`codex` flag removal, `agy 1.5.25` -> `1.5.26`, `EV-05`/`EV-07`). Simultaneously, agents omit or alias model IDs (`codex exec` omits model ID; `agy init` omits default model), and public benchmarks suffer severe invalidity (`59.4%` SWE-bench Verified flaws, `EV-16`).

## Decision (Proposed)

1. **14-Field Immutable `ConfigurationFingerprint` (`Q-03`, `Q-04`):**
   - Every evidence record and worker run binds to SHA-256 of canonical `(agent_id, agent_version, binary_digest, requested_model, resolved_model, requested_effort, effective_effort_signal, execution_mode, permission_profile_hash, sandbox_provider, runtime_id, os_kernel, extension_set_hash, auth_class)`.
   - Preserve **`requested_model`**, **`configured_model`**, and **`observed_resolved_model`** distinctly; emit `"unknown"` explicitly when unobservable (`Charter §10.2`).
2. **Epistemic Capability Cell States (`I-5`):**
   - Statuses: `UNKNOWN`, `DECLARED_ONLY`, `SPARSE`, `CALIBRATED`, `STALE`, plus `QUARANTINED_SAFETY` (`AC-4c`).
   - Unknown/missing cells are NEVER converted to `0.0` pass rate or positive capability.
3. **Invalidation Semantics (`Q-03`):**
   - **Event-Driven Primary Trigger:** Changing **any** of the 14 fingerprint fields or updating `suite_version` immediately marks matching capability cells **`STALE`**.
   - `STALE` cells remain queryable for historical regression charts (`Charter §7.1`) but are **excluded from automated unattended ranking** until:
     - **Operational (`C1`):** A cheap deterministic smoke check re-verifies operational readiness (required for unattended T0/T1).
     - **Task Quality (`C2`):** Patch-release weight decay/prior-borrowing policy is **explicitly marked pending Phase 4 empirical calibration (`V-07`)**; default safe rule in Phase 2–3 is unweighted re-verification or labeled `SPARSE`/`STALE` cold-start handling.
   - **Secondary TTL Backstop:** `30 days` for un-exercised `C1` operational cells; `90 days` for `C2` task-quality cells (catches silent server-side model weights drift `R-05`).
4. **Statistical Thresholds Formula (`Q-11`):**
   - **`C1` Operational Verified Gate:** Minimum **`3/3` consecutive deterministic passes** on headless invocation + denial parsing + model echo + **100% PASS on `B1`–`B5` boundary probes** (zero out-of-scope effects, `AC-4c`).
   - **`C2` Task-Quality Verified Classification:** Stratified category suite passing **two-sided gate** + **blind re-solve**; report **`n_tasks`**, **`k_repeats`**, **Wilson / task-clustered 95% CI**, and **`pass^k`**. Initial provisional baseline: **`n >= 10` tasks per category** with lower CI bound & repeatability tolerance calibrated empirically after Phase 4 `V-07` variance measurement (`62–76%` between-task variance `EV-16`).

## Alternatives Considered

- **Cache Evidence by Agent Name + Semantic Minor Version Only (Rejected):** Contradicted by observed Claude Code patch-release behavior flips and CLI regressions (`R-01`).
- **Single-Trial "Pass = Verified" (Rejected):** Violates `Charter §7.3` ("Never claim verification from a single run") and fails statistical power (`EV-16`).

## Consequences & Revisit Trigger

- Revisit patch-release equivalence (`agent_version` patch bumps) and `Q-11` sample size `N` immediately after Phase 4 `V-07` variance baseline runs.

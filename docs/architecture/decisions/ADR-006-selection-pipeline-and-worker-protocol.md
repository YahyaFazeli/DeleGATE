# ADR-006: Selection Pipeline, Worker Protocol & Thin Skills

| | |
|---|---|
| **Status** | **Accepted** (Ratified by Product Owner `2026-12-09`; deterministic dual-gated rules/pins & Worker Protocol v0 active; Phase 6 challengers explicitly deferred to `V-08`) |
| **Maps To** | `D-05`, `D-07`, `D-09`, `Q-06`, `Q-08`, `R-10`, `AC-8`, `AC-9`, `AC-11` |
| **Phase 1 Evidence** | `EV-15`, `EV-17`, `EV-18`, `EV-19` |

---

## Context

Charter §8 requires dynamic task/stage selection with full user override (`G4`, `G9`), zero fixed vendor roles, and zero policy bypass (`§5.2`). Track C showed learned routers (`LLMRouterBench`) failed to beat best-single baselines across 400K general instances, SubQ Snap suffers ZDR doc contradictions, and effort-as-escalation delivers high cost/quality leverage locally (`EV-17`, `EV-19`). Track B showed skills containing hand-copied model flags rot (`EV-14`, `skill-codex`).

## Decision (Proposed)

1. **Four-Step Dual-Gated Selection Pipeline (`D-05`):**
   - **Step 1 — Deterministic Hard Filter (`C3`):** Enforces user pins (task + stage precedence), exclusions, `verified_operational` gate for unattended tier, remaining `Budget` + `QuotaPool` health, and cross-stage author independence (`reviewer.fingerprint_id != implementer.fingerprint_id` & cross-family preference). Empty candidate set → fail-closed stop + explanation (`Charter §8.5`).
   - **Step 2 — Pluggable Selector (`C11`):** Chooses `(agent, model, effort, skills, strategy)` **only within Step 1's candidate set**.
     - **Default Mode (`D-05`):** **Manual Pins + Deterministic Rule Scorer** over `CALIBRATED`/`SPARSE` local evidence using **Effort-as-Escalation** (start at `low`/`medium` effort within task policy; escalate on deterministic objective verification miss).
     - **Cold Start (`Charter §8.5`):** Configurable ordered preference (`configured_default_order` vs `ask_user` on high-stakes/sensitive tiers), explicitly labeling `SelectionExplanation` as `"no_task_quality_evidence"`.
     - **Phase 6 Opt-In Challengers (`Q-06`):** Orchestrator LLM / local classifier / SubQ Snap remain strictly schema-enum-constrained over Step 1 candidate IDs, opt-in per-repo only, and blocked until `V-08` offline replay + verified written ZDR.
   - **Step 3 — Deterministic Policy Re-Validation (`C3`):** Verifies zero widened tier, zero broken pins, budget within bounds. Any violation rejects the proposal deterministically (`AC-8`).
   - **Step 4 — `DecisionRecord` Commit (`C9`):** Always logged before dispatch (`AC-9`).
2. **Minimum Viable `TaskSpec` Format (`Q-08`):**
   - Finite declarative JSON/YAML DAG supporting `stages[]` (`plan`, `implement`, `review`, `verify`, `adjudicate`), `subtasks[]` (with disjoint `allowed_write_globs` for `split`), `pins`, `budget`, and `acceptance_checks[]`. Explicitly omits loops, arbitrary expressions, or Turing-complete workflow scripting.
3. **Worker Protocol Delivery (`D-09`) & Thin Registry-Backed Skills (`D-07`):**
   - Deliver **`Worker Protocol v0`** (explicit output schema, path scope reminder, zero-git-commit rule matching `delegate-relay.result.v1`) **inside the per-run prompt / `--output-schema`** cleanly without mutating user config (`Charter §12.7`).
   - Any agent/delegation **Skills (`D-07`)** stay thin procedural templates invoking `delegate profile query --json` rather than duplicating mutable model/flag claims.

## Consequences & Risks

- **Positive:** 100% local, zero paid routing dependency (`AC-11`), zero prompt-injection risk inside enforcement, immune to doc rot.
- **Risk:** Rule weights need initial conservative defaults until Phase 4 produces real `C2` evidence (mitigated by clean `no_task_quality_evidence` cold-start preference ordering).
- **Revisit Trigger:** Phase 3 protocol adherence (`V-03`) & Phase 6 offline selector evaluation (`V-08`).

# Contract 09: Selection, Manual Override, Usage/Quota & Audit Tombstones

- **`schema_version`:** `"delegate.manual_pin_override.v1"`, `"delegate.selection_explanation.v1"`, `"delegate.usage_quota_event.v1"`, `"delegate.audit_tombstone.v1"`
- **Owners:** `Selection Engine (C11)`, `Policy Service (C3)`, `Quota & Observability (C13)`

---

## 1. `ManualPinOverride v1` & `SelectionExplanation v1` (`Charter §8.2–8.3`, `AC-8`, `AC-9`)

### `ManualPinOverride v1`
- **Fields (all optional; unspecified = eligible for automated selection):**
  - `schema_version` (`"delegate.manual_pin_override.v1"`), `scope` (`"task"` \| `"stage"`), `pinned_agent_id`, `pinned_model`, `pinned_effort`, `pinned_strategy`, `pinned_runtime_id`, `pinned_skills[]`, `excluded_agents[]`, `disable_automated_selection` (`bool`), `preferred_cross_family` (`bool`).
- **Precedence:** Stage pins override Task pins; User pins act as Layer 1 hard constraints inside `C3`; zero pins may relax security tier or budget limits (`I-3`, `I-7`).

### `SelectionExplanation v1` (Committed Before Dispatch)
- **Required:** `schema_version`, `decision_record_id`, `task_id`, `stage_id`, `selector_used` (`"manual"` \| `"rule_based_v1"` \| `"opt_in_challenger:<id>"`), `selector_version`, `candidate_pool[]`, `filtered_out[]` (each `{fingerprint_id, reason_code}`), `chosen` (`{fingerprint_id, agent_id, model, effort, strategy}`), `evidence_basis` (`"calibrated"` \| `"sparse"` \| `"no_task_quality_evidence"`), `cold_start_policy_applied` (`string | null`), `sample_n` (`int`), `pins_applied` (`object`), `post_policy_validation_id` (`string`), `external_data_disclosed` (`bool` — `true` **forbidden** unless user opted in for Phase 6 external selector `Charter §8.3`).

---

## 2. `UsageQuotaBudgetEvent v1` (`C13`, `A-06`, `Q-05`)

- **Required:** `schema_version` (`"delegate.usage_quota_event.v1"`), `event_id`, `timestamp_utc`, `provider_id`, `account_label` (non-secret handle like `"openai-personal-api"`), `pool_id`, `worker_id`, `event_kind` (`"lease_acquired"` \| `"lease_released"` \| `"rate_limit_cooldown"` \| `"usage_recorded"` \| `"budget_halt"`), `usage` (`{input_tokens, output_tokens, usd_amount, source: "reported"|"estimated"|"unknown"}`), `pool_active_leases`, `pool_max_concurrent`.
- **Never Trust / Non-Zero Rule:** Missing costs MUST record `"unknown"`. Event never carries keys, OAuth tokens, or email addresses.

---

## 3. `AuditTombstone v1` (`Charter §10.2`, `Q-15`)

- **Required (`additionalProperties: false`):**
  - `schema_version`: `"delegate.audit_tombstone.v1"`
  - `tombstone_id`: ULID
  - `removed_record_id`: ID of purged record/artifact
  - `category`: `"retention-expiry"` \| `"user-request"` \| `"secret-purge"`
  - `purged_at_utc`: RFC3339 timestamp
  - `actor`: `"user_cli"` \| `"retention_policy_cron"`
  - `policy_ref`: e.g., `"policy.q15.v1"`
- **Strict Negative Constraint (`Charter §10.2`):** NO secret text, NO fragments/prefixes, NO SHA/MD5/HMAC hashes of removed secrets, NO file paths, NO line numbers, NO secret-type names. Schema validator rejects any extra key!

---

## 4. Synthetic Examples

### Example A: `SelectionExplanation v1` (Cold Start / Rules Baseline)
```json
{
  "schema_version": "delegate.selection_explanation.v1",
  "decision_record_id": "dec_01JH1A2D00001",
  "task_id": "01JH1A2B3C4D5E6F7G8H9J0K1L",
  "stage_id": "stg_impl",
  "selector_used": "rule_based_v1",
  "selector_version": "1.0.0",
  "candidate_pool": ["fp_sha256_synthetic_codex_01740_t1", "fp_sha256_synthetic_claude_t1"],
  "filtered_out": [
    { "fingerprint_id": "fp_sha256_opencode_nosandbox", "reason_code": "C1_T1_ISOLATION_UNVERIFIED" }
  ],
  "chosen": {
    "fingerprint_id": "fp_sha256_synthetic_codex_01740_t1",
    "agent_id": "codex",
    "model": "gpt-synthetic-codex",
    "effort": "low",
    "strategy": "implement_review"
  },
  "evidence_basis": "sparse",
  "cold_start_policy_applied": "prefer_initial_low_effort_escalation",
  "sample_n": 4,
  "pins_applied": { "effort_escalation": true },
  "post_policy_validation_id": "pol_01JH1A2P0000000000000001",
  "external_data_disclosed": false
}
```

### Example B: `AuditTombstone v1` (Non-Disclosure Compliant)
```json
{
  "schema_version": "delegate.audit_tombstone.v1",
  "tombstone_id": "tmb_01JH1Z9900001",
  "removed_record_id": "art_stdout_01JH1A3W000000000000000001",
  "category": "secret-purge",
  "purged_at_utc": "2026-12-09T01:20:00Z",
  "actor": "user_cli",
  "policy_ref": "policy.q15.v1"
}
```

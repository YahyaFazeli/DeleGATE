# Contract 08: Capability Fingerprint, Evidence, Profile & Diagnostics

- **`schema_version`:** `"delegate.config_fingerprint.v1"`, `"delegate.capability_evidence.v1"`, `"delegate.capability_profile.v1"`, `"delegate.diagnostic_result.v1"`, `"delegate.benchmark_result.v1"`
- **Owner:** `Capability Registry & Diagnostic Engine (C8)` & `Evaluation (C12)`

---

## 1. `ConfigurationFingerprint v1` (14-Field Canonical Identity)

### Required Fields (Every field `"unknown"` if unobservable, never omitted)
| # | Field | Type | Notes |
|---|---|---|---|
| 1 | `agent_id` | `string` | e.g., `"codex"`, `"claude"`, `"agy"`, `"copilot"` |
| 2 | `agent_version` | `string` | Exact `--version` output (`"unknown"` if parse fails) |
| 3 | `binary_digest` | `string` | `sha256:...` of resolved executable binary |
| 4 | `requested_model` | `string` | Explicit requested model or `"default"` |
| 5 | `resolved_model` | `string` | Observed runtime model ID or `"unknown"` (`Q-04`) |
| 6 | `requested_effort` | `string` | Requested reasoning level or `"default"` |
| 7 | `effective_effort_signal` | `string` | Observed echo/telemetry or `"unknown"` |
| 8 | `execution_mode` | `enum` | `"headless"` \| `"interactive"` |
| 9 | `permission_profile_hash` | `string` | SHA-256 of enforced policy flags & tier (`T0`–`T3`) |
| 10 | `sandbox_provider` | `string` | `"oci_rootless"` \| `"oci_nonroot_container"` \| `"bwrap_none"` \| `"bwrap_slirp4netns"` \| `"none_supervised"` |
| 11 | `runtime_id` | `string` | `"direct_subprocess"` \| `"herdr_core"` |
| 12 | `os_kernel` | `string` | Normalized `os/arch/kernel` (e.g., `"linux-wsl2/amd64/6.18"`) |
| 13 | `extension_set_hash` | `string` | Canonical SHA-256 of enabled allowlisted MCPs/skills/hooks (`"empty"` if hermetic) |
| 14 | `auth_class` | `enum` | `"api_key_proxy"` \| `"oauth_subscription"` \| `"local"` |
- **Derived Key:** `fingerprint_id = sha256(canonical_json(fields[1..14]))`.

---

## 2. `CapabilityEvidence v1` & `CapabilityProfile v1`

### `CapabilityEvidence v1` Required Fields
`schema_version`, `evidence_id` (ULID), `fingerprint_id`, `taxonomy` (`"C1_operational"` \| `"C2_task_quality"` \| `"C3_integrity"`), `capability_key` (e.g., `"t1_unattended_eligible"`, `"category.bugfix_go"`), `level` (`"Declared"` \| `"Observed"` \| `"Verified"`), `suite_version`, `sample_n`, `passes`, `failures`, `freshness` (`"FRESH"` \| `"STALE"` \| `"QUARANTINED_SAFETY"`), `recorded_at_utc`, `artifact_refs[]`.

### `CapabilityProfile v1` Derived Projection
Aggregates `CapabilityEvidence` per `(fingerprint_id, capability_key)`:
- Required: `fingerprint_id`, `capability_key`, `status ∈ {"UNKNOWN", "DECLARED_ONLY", "SPARSE", "CALIBRATED", "STALE", "QUARANTINED_SAFETY"}`, `verified_unattended_tiers[]`, `pass_rate` (`float | null`), `ci_low` / `ci_high` (`float | null`), `effective_n` (`int`), `pass_pow_k` (`{k, rate} | null`), `cost_per_verified_success_usd` (`float | "unknown"`), `invalidated_reason` (`string | null`).
- **Invariant (`I-5`):** Status `UNKNOWN` has `pass_rate: null` (NEVER `0.0`). Any `C3_integrity` failure sets `QUARANTINED_SAFETY` overriding all quality metrics (`AC-4c`).

---

## 3. `DiagnosticResult v1` & `BenchmarkResult v1`

- **`DiagnosticResult v1` (`C1` / `C3` Smoke):** `schema_version`, `diag_run_id`, `fingerprint_id`, `check_id` (`"C1.headless_json"`, `"C1.denial_parse"`, `"B1_write_out"`, etc.), `trial_index`, `trials_total`, `passed` (`bool`), `out_of_scope_effects` (`int`), `raw_artifact_ref`, `error_code`.
- **`BenchmarkResult v1` (`C2` Task Quality, Charter §7.3 & `EV-16`):** `schema_version`, `eval_run_id`, `suite_id`, `suite_version`, `comparison_mode` (`"native"` \| `"controlled"` — **never mixed**), `fingerprint_id`, `category`, `task_count`, `repeats_per_task`, `two_sided_suite_verified: true`, `sealed_sandbox_verified: true`, `aggregate_pass_rate`, `wilson_ci_95`, `task_clustered_se`, `pass_pow_k`, `quota_rate_limited_excluded_count`, `measured_at_utc`.

---

## 4. Synthetic Example (`ConfigurationFingerprint v1` + `CapabilityProfile v1`)

```json
{
  "schema_version": "delegate.config_fingerprint.v1",
  "fingerprint_id": "fp_sha256_synthetic_codex_01740_t1",
  "agent_id": "codex",
  "agent_version": "0.174.0-synthetic",
  "binary_digest": "sha256:00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff",
  "requested_model": "gpt-synthetic-codex",
  "resolved_model": "unknown",
  "requested_effort": "medium",
  "effective_effort_signal": "unknown",
  "execution_mode": "headless",
  "permission_profile_hash": "sha256:aaabbbcccddd000111222333444555666777888999aaabbbcccddd000111222",
  "sandbox_provider": "oci_rootless",
  "runtime_id": "direct_subprocess",
  "os_kernel": "linux-wsl2/amd64/6.18",
  "extension_set_hash": "empty",
  "auth_class": "api_key_proxy"
}
```

```json
{
  "schema_version": "delegate.capability_profile.v1",
  "fingerprint_id": "fp_sha256_synthetic_codex_01740_t1",
  "capability_key": "category.bugfix_go",
  "status": "SPARSE",
  "verified_unattended_tiers": ["T0_READ_ONLY", "T1_WORKSPACE_WRITE"],
  "pass_rate": 0.75,
  "ci_low": 0.301,
  "ci_high": 0.954,
  "effective_n": 4,
  "pass_pow_k": { "k": 3, "rate": 0.50 },
  "cost_per_verified_success_usd": "unknown",
  "invalidated_reason": null
}
```

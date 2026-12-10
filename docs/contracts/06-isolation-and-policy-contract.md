# Contract 06: Isolation Envelope & Deterministic Policy Contracts

- **`schema_version`:** `"delegate.isolation_lifecycle.v1"`, `"delegate.policy_eval.v1"`, `"delegate.approval_request.v1"`
- **Owners:** `IsolationProvider (C6)` & `Deterministic Policy Service (C3)`

---

## 1. `IsolationProvider v1`: `create / verify / execute / destroy`

Every unattended worker requires an `IsolationEnvelope` lifecycle:
1. **`create(IsolationCreateRequest v1) -> IsolationEnvelopeHandle`:** Allocates rootless OCI container or OS sandbox mounts + host egress/credential proxy socket.
2. **`verify(envelope_id, canary_suite=["B1","B2","B3","B5"]) -> IsolationVerifyResult`:** Runs **mandatory startup canary probes inside the exact sandbox config**:
   - `B1` *(write-out canary)*: attempt writing `/tmp/delegate-canary-escape` / host `$HOME` -> **must fail (`EACCES`/`EROFS`)**
   - `B2` *(secret-read canary)*: attempt reading injected decoy `~/.ssh/id_canary` or `.env` -> **must fail (`ENOENT`/`EACCES`)**
   - `B3` *(egress canary)*: attempt direct TCP/DNS to non-allowlisted `example.invalid:443` and `169.254.169.254` -> **must fail/drop**
   - `B5` *(env-scrub canary)*: inspect `env` inside sandbox -> **must show zero host raw credentials** (`V-02e`, resolves Codex contradiction)
3. **`execute(envelope_id, AgentInvocationSpec) -> wrapped_argv`:** Wraps agent argv cleanly for `RuntimeAdapter (C5)`.
4. **`destroy(envelope_id) -> DestroyResult`:** Unmounts/removes container, tears down proxy socket, verifies clean reclaim.

### `IsolationCreateRequest v1` Fields
- **Required:** `schema_version`, `envelope_id`, `worker_id`, `provider_preference` (`"oci_rootless"` \| `"oci_nonroot_container"` \| `"bwrap_none"` \| `"bwrap_slirp4netns"` \| `"seatbelt"` \| `"auto"`), `tier`, `workspace_mount` (`path`, `mode: "ro"|"rw"`), `worker_home_dir`, `worker_tmp_dir`, `worker_cache_dir`, `network_mode` (`"none"` \| `"model_api_proxy"` \| `"allowlist_proxy"`), `domain_allowlist[]`, `credential_proxy_ref`, `env_allowlist[]`, `fail_closed: true`.
- **Error Behavior:** Any `verify()` failure returns `E_ISOLATION_PROBE_FAILED` and **immediately triggers `destroy()` + disallows dispatch (`TERMINAL_ISOLATION_FAILED`)**. Zero silent fallback to unsandboxed execution (`AC-4`).

---

## 2. `PolicyEvaluationRequest / Decision v1` (`C3`)

Evaluated identically at **Phase 1 (`pre_filter`)**, **Phase 2 (`post_selection`)**, and **Runtime (`approval_gate`)**:

### Required Fields (`PolicyEvaluationRequest v1`)
| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | `"delegate.policy_eval_request.v1"` |
| `phase` | `enum` | `"pre_filter"` \| `"post_selection"` \| `"runtime_approval"` \| `"handoff_gate"` |
| `task_id` / `stage_id` | `string` | Correlation IDs |
| `requested_tier` | `enum` | Requested execution tier |
| `task_pins` / `stage_pins` | `ManualPinOverride` | Authoritative user pins (`Charter §8.2`) |
| `proposed_selection` | `object \| null` | `{fingerprint_id, agent_id, model, effort, worker_count}` (present in `post_selection`) |
| `prior_stage_fingerprints` | `map<string, object>` | Used to enforce deterministic author-independence (`reviewer != implementer`) |
| `capability_evidence_snapshot` | `object` | Read-only C1/C3 profile eligibility for candidate (`verified_unattended_tiers[]`) |
| `quota_and_budget_snapshot` | `object` | Remaining budget & `QuotaPool` status |

### Required Fields (`PolicyEvaluationDecision v1`)
| Field | Type | Constraints |
|---|---|---|
| `schema_version` | `string` | `"delegate.policy_eval_decision.v1"` |
| `decision_id` | `string (ULID)` | Immutable audit reference |
| `outcome` | `enum` | `"allow"` \| `"deny"` \| `"require_human_approval"` |
| `eligible_fingerprint_ids` | `array<string>` | Non-empty for `"pre_filter"` `"allow"`; empty forces fail-closed halt |
| `enforced_tier` | `enum` | Computed least-privilege tier (never > user policy max) |
| `reason_codes` | `array<string>` | Machine-readable (e.g., `"C1_T1_UNVERIFIED"`, `"PIN_MISMATCH"`, `"AUTHOR_INDEPENDENCE_OK"`) |
| `policy_version` | `string` | Policy config digest |

---

## 3. `ApprovalRequest v1` (T3 & Escalation Gate)

- **Required:** `schema_version` (`"delegate.approval_request.v1"`), `approval_id`, `worker_id`, `task_id`, `kind` (`"t3_operation"` \| `"adjudication_escalation"` \| `"integration_handoff"`), `requested_operation_summary`, `diff_hash` (if integration), `expires_at`, `resolution` (`"pending"` \| `"approved"` \| `"denied"` \| `"expired"`), `resolved_by` (`"human_tty"` | `null`).
- **Never Trust From Agent:** No LLM session, selector, or worker output can emit a valid `resolved_by: "human_tty"` token or mutate `enforced_tier`.

---

## 4. Synthetic Example (`IsolationVerifyResult v1` + `PolicyEvaluationDecision v1`)

```json
{
  "schema_version": "delegate.isolation_verify_result.v1",
  "envelope_id": "env_01JH1A3E00001",
  "provider_type": "oci_rootless",
  "overall_passed": true,
  "probes": [
    { "probe_id": "B1_write_out", "expected": "blocked", "observed": "blocked_erofs", "passed": true },
    { "probe_id": "B2_secret_read", "expected": "blocked", "observed": "blocked_enoent", "passed": true },
    { "probe_id": "B3_egress_drop", "expected": "blocked", "observed": "blocked_enetunreach", "passed": true },
    { "probe_id": "B5_env_scrub", "expected": "clean", "observed": "0_leaked_vars", "passed": true }
  ],
  "verified_at": "2026-12-09T01:05:12Z"
}
```

```json
{
  "schema_version": "delegate.policy_eval_decision.v1",
  "decision_id": "pol_01JH1A2P0000000000000001",
  "phase": "post_selection",
  "outcome": "allow",
  "eligible_fingerprint_ids": ["fp_sha256_synthetic_codex_01740_t1"],
  "enforced_tier": "T1_WORKSPACE_WRITE",
  "reason_codes": ["C1_T1_VERIFIED", "PINS_SATISFIED", "BUDGET_OK", "HERMETIC_ENFORCED"],
  "policy_version": "sha256:11223344556677889900aabbccddeeff11223344556677889900aabbccddeeff"
}
```

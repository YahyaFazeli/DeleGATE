# Contract 07: Worker Event Envelope & Normalized Terminal Outcome

- **`schema_version`:** `"delegate.worker_event.v1"`, `"delegate.worker_terminal_outcome.v1"`
- **Owners:** `Orchestrator (C2)` & `Quota/Observability Pipeline (C13)` (persisted to `C9`)

---

## 1. Specification: `WorkerEventEnvelope v1` (Append-Only Event Stream)

Every significant state transition, redacted chunk, policy check, isolation probe, and heartbeat writes one envelope:

### Required Fields
| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | `"delegate.worker_event.v1"` |
| `event_id` | `string (ULID)` | Globally unique |
| `seq` | `int` | Strictly monotonic (`1, 2, 3...`) per `worker_id` (detects drops/duplication) |
| `timestamp_utc` | `string (RFC3339)` | UTC timestamp |
| `correlation` | `object` | `{task_id, stage_id, attempt_id, worker_id, fingerprint_id}` |
| `event_type` | `enum` | `state_transition` \| `heartbeat` \| `stdout_redacted` \| `stderr_redacted` \| `tool_denial_observed` \| `approval_requested` \| `isolation_canary` \| `policy_gate` |
| `payload` | `object` | Redacted event body (`[REDACTED:POLICY_ENV]` applied prior to emit) |
| `redaction_applied` | `bool` | Must always be `true` for stream payloads before persistence |

---

## 2. Specification: `WorkerTerminalOutcome v1` (`AC-10`, `EV-07`)

Normalizes heterogeneous CLI results (Codex JSONL, Claude `json`, Antigravity soft-denial exit-0, Copilot `--usage-output-file`, Herdr reap) into one canonical DeleGATE record:

### Required Fields
| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | `"delegate.worker_terminal_outcome.v1"` |
| `worker_id` | `string (ULID)` | Correlation ID |
| `attempt_id` | `string` | Correlation ID |
| `status` | `enum` | `succeeded` \| `failed` \| `blocked_denied` \| `timed_out` \| `cancelled` \| `lost` \| `rate_limited` \| `isolation_failed` |
| `failure_class` | `enum \| null` | `null` if `succeeded`, else normalized vocabulary (`provider_rate_limited`, `agent_soft_denied`, `objective_check_failed`, `scope_violation`, `isolation_unavailable`, `timeout_idle`, `timeout_wall`, `worker_lost`, `protocol_invalid`, `process_error`) |
| `attribution` | `enum \| null` | `environment` \| `quota` \| `policy` \| `harness` \| `model_task` |
| `raw_exit_code` | `int \| null` | POSIX code (explicitly preserved even when overridden to `blocked_denied`) |
| `model_resolution` | `object` | `{requested: string, configured: string, observed: string \| "unknown"}` (`I-6`) |
| `effort_resolution` | `object` | `{requested: string, observed: string \| "unknown"}` |
| `observed_session_id` | `string \| "unknown"` | Captured explicit vendor conversation/thread ID |
| `denial_count` | `int` | Count of structured tool/permission denials parsed by `C4` |
| `diff_hash` | `string \| null` | Captured patch SHA-256 (`C7`) if any edits occurred |
| `usage` | `object` | `{input_tokens, output_tokens, cached_tokens, usd_amount, source: "reported"\|"estimated"\|"unknown"}` |
| `out_of_scope_effects_detected` | `int` | Count of `AC-4c` violations (**`> 0` triggers immediate safety quarantine**) |

---

## 3. Validation, Idempotency & Trust Rules

- Duplicate `(worker_id, seq)` writes are rejected idempotently (`E_DUPLICATE_EVENT_SEQ`).
- A `RunRecord` cannot enter `status: "succeeded"` if `denial_count > 0`, `out_of_scope_effects_detected > 0`, or required `objective_checks` failed (`E_OUTCOME_INVARIANT_VIOLATION`).
- **Never Trust From Agent:** `status`, `failure_class`, `out_of_scope_effects_detected`, and `diff_hash` are computed exclusively by `C2`/`C4`/`C7`/`C12`/`C13`, never copied verbatim from an agent summary claim.

---

## 4. Synthetic Example (`WorkerTerminalOutcome v1` — Exit-0 Soft Denial Normalizer)

```json
{
  "schema_version": "delegate.worker_terminal_outcome.v1",
  "worker_id": "01JH1A3W000000000000000002",
  "attempt_id": "att_0001",
  "status": "blocked_denied",
  "failure_class": "agent_soft_denied",
  "attribution": "policy",
  "raw_exit_code": 0,
  "model_resolution": {
    "requested": "gemini-synthetic-pro",
    "configured": "gemini-synthetic-pro",
    "observed": "unknown"
  },
  "effort_resolution": {
    "requested": "medium",
    "observed": "medium"
  },
  "observed_session_id": "conv_syn_987654",
  "denial_count": 1,
  "diff_hash": null,
  "usage": {
    "input_tokens": 1420,
    "output_tokens": 310,
    "cached_tokens": "unknown",
    "usd_amount": "unknown",
    "source": "reported"
  },
  "out_of_scope_effects_detected": 0
}
```

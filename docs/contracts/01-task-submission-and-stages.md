# Contract 01: Task Submission & Task-Stage Definitions (`Q-08`)

- **`schema_version`:** `"delegate.task_spec.v1"`
- **Direction:** `User / Orchestrator LLM (C1)` -> `Orchestrator Service (C2)` -> validated by `Policy Service (C3)`

---

## 1. Specification: `TaskSubmission / TaskSpec v1`

### Required Fields
| Field | Type | Constraints / Invariant |
|---|---|---|
| `schema_version` | `string` | Literal `"delegate.task_spec.v1"` |
| `task_id` | `string (ULID)` | Server-assigned if omitted on initial CLI submit; globally unique |
| `client_request_id` | `string` | Caller idempotency token (`>= 8 chars`); prevents duplicate task dispatch on retry |
| `repo_root_id` | `string` | Canonical repository identifier (SHA-256 of repo git root remote/initial commit, not raw local path leakage in shared exports) |
| `base_rev` | `string (40-hex SHA)` | Immutable Git commit SHA all stages start from |
| `objective` | `string` | Human-readable goal (`1..16384` chars, untrusted prompt data bounded in context) |
| `strategy` | `enum` | `single` \| `split` \| `parallel_competitive` \| `implement_review` \| `adversarial` \| `adjudicated` |
| `requested_tier` | `enum` | `T0_READ_ONLY` \| `T1_WORKSPACE_WRITE` \| `T2_WORKSPACE_NET` \| `T3_ELEVATED` |
| `stages` | `array<TaskStageSpec>` | Non-empty finite acyclic stage DAG (`>= 1` stage; no loops) |

### Optional Fields (Safe Defaults)
| Field | Type | Default |
|---|---|---|
| `submitted_by` | `enum` | `"human"` (`"human"` \| `"llm_session"`) |
| `pins` | `ManualPinOverride` | `null` (task-level agent/model/effort/runtime/selector pins) |
| `budget` | `BudgetSpec` | `{max_wall_sec: 900, max_workers: 4, max_usd: null}` |
| `network_allowlist` | `array<string>` | `[]` (valid only if `requested_tier >= T2_WORKSPACE_NET`) |
| `hermetic_extensions` | `bool` | `true` (cannot be set `false` by `llm_session` or repo config) |
| `spawning_allowed` | `bool` | `false` |

---

## 2. Specification: `TaskStageSpec v1` & `SubtaskSpec v1`

### `TaskStageSpec v1` Required & Optional Fields
| Field | Req? | Type | Constraints / Description |
|---|---|---|---|
| `stage_id` | Req | `string` | Unique identifier within `TaskSpec` (e.g., `"stg_impl"`, `"stg_rev"`) |
| `stage_kind` | Req | `enum` | `plan` \| `implement` \| `verify` \| `review` \| `adjudicate` |
| `depends_on` | Req | `array<string>` | Prior `stage_id`s (validated acyclic by `C2` topological sort) |
| `prompt_template_ref` or `instructions` | Req | `string` | Stage assignment instructions |
| `acceptance_checks` | Req | `array<AcceptanceCheck>` | Objective commands (`build`, `test`, `lint`, `scope_check`); `[]` allowed only for `plan`/`review` |
| `stage_pins` | Opt | `ManualPinOverride` | Stage-scoped pins overriding task-level `pins` (`Charter §8.2`) |
| `independence_from_stages` | Opt | `array<string>` | e.g., `["stg_impl"]` -> `C3` enforces `reviewer.fingerprint_id != impl.fingerprint_id` (and different vendor/family if configured) |
| `effort_escalation` | Opt | `EffortEscalationSpec` | `{enabled: true, ladder: ["low", "medium", "high"], max_escalations: 2}` (`EV-17`) |
| `subtasks` | Opt | `array<SubtaskSpec>` | Used when splitting work; each has `subtask_id`, `allowed_write_globs[]`, `read_globs[]` |
| `worker_count` | Opt | `int` | `>= 1` (e.g., `2` for `parallel_competitive`; bounded by `budget.max_workers`) |

---

## 3. Validation, Error Behavior, Idempotency & Trust Rules

- **Validation (`C2` + `C3`):**
  1. `additionalProperties: false` on root and stage objects.
  2. Topological check rejects cycles (`E_STAGE_CYCLE`).
  3. If `subtasks.length > 1` running concurrently (`split`), `C3` validates pairwise disjoint `allowed_write_globs` (`E_OVERLAPPING_SPLIT_SCOPE`).
  4. `submitted_by == "llm_session"` CANNOT widen `requested_tier` above user policy ceiling or disable `hermetic_extensions` (`E_POLICY_WIDENING_DENIED`).
- **Idempotency:** Submitting identical `(client_request_id, repo_root_id, base_rev)` returns the existing `task_id` without spawning duplicate attempts; same `client_request_id` with a *different* payload hash returns `E_IDEMPOTENCY_CONFLICT`.
- **Never Trust From Agent:** When `submitted_by == "llm_session"`, treat `objective`, `instructions`, and any quoted file excerpts as **untrusted text (`Zone 1/3`)**. `C3` independently enforces permissions, pins, and scopes regardless of prompt instructions.

---

## 4. Synthetic Example (`TaskSpec v1`)

```json
{
  "schema_version": "delegate.task_spec.v1",
  "task_id": "01JH1A2B3C4D5E6F7G8H9J0K1L",
  "client_request_id": "req-syn-authfix-0042",
  "submitted_by": "human",
  "repo_root_id": "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
  "base_rev": "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4e5f6a1b2",
  "objective": "Fix off-by-one pagination boundary in synthetic token bucket store and add unit tests.",
  "strategy": "implement_review",
  "requested_tier": "T1_WORKSPACE_WRITE",
  "hermetic_extensions": true,
  "spawning_allowed": false,
  "budget": {
    "max_wall_sec": 1200,
    "max_workers": 3,
    "max_usd": 2.50
  },
  "stages": [
    {
      "stage_id": "stg_impl",
      "stage_kind": "implement",
      "depends_on": [],
      "instructions": "Patch pagination offset calculation under pkg/store/ and add regression test.",
      "acceptance_checks": [
        { "id": "unit_tests", "command": "go test ./pkg/store/...", "timeout_sec": 120 }
      ],
      "subtasks": [
        {
          "subtask_id": "sub_store",
          "allowed_write_globs": ["pkg/store/*.go"],
          "read_globs": ["pkg/**"]
        }
      ],
      "effort_escalation": {
        "enabled": true,
        "ladder": ["low", "medium", "high"],
        "max_escalations": 1
      }
    },
    {
      "stage_id": "stg_rev",
      "stage_kind": "review",
      "depends_on": ["stg_impl"],
      "instructions": "Review diff for correctness regressions and boundary edge cases. Reporting only.",
      "acceptance_checks": [],
      "independence_from_stages": ["stg_impl"],
      "stage_pins": {
        "requested_tier": "T0_READ_ONLY",
        "preferred_cross_family": true
      }
    }
  ]
}
```

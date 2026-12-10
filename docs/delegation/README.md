# DeleGATE — Phase 5 Delegation MVP Operator Guide

| | |
|---|---|
| **Version / Scope** | Phase 5 Delegation MVP (`0.5.0-phase5`, Linux/WSL2 baseline) |
| **Contracts** | [Contract 01](../contracts/01-task-submission-and-stages.md)–[Contract 09](../contracts/09-selection-and-usage-contracts.md), [Lifecycle State Machines](../architecture/lifecycle-and-state-machines.md) |
| **Safe Config & Examples** | [delegate.safe-example.json](../developer/delegate.safe-example.json), [delegate.phase5-example-task.json](../developer/delegate.phase5-example-task.json) |

---

## 1. Security & Trust Rules

1. **Unattended T0/T1 Requires Verified Isolation + Fresh Phase 4 Evidence:**
   `selection.Select` and `policy.Evaluate` reject any candidate lacking verified `RequiredUnattendedGateKeys`, fresh non-expired evidence, or an enforceable `IsolationProvider` (`bwrap_none` / `oci_nonroot_container` / `oci_rootless`). Never use `none_supervised` unattended.
2. **Manual Selection & Rule-Based Engine (No LLM Selector):**
   Selection uses manual pins + deterministic rules over verified capability profiles (`rule_based_v1`). Every decision commits `SelectionExplanation v1` (`candidate_pool`, `filtered_out` reasons, `chosen`, `evidence_basis`) before worker dispatch.
3. **Human Integration Gate (`Q-14` Default):**
   Verified `implement` stages halt at `HANDOFF_PENDING` with a `diff_hash`-bound `ApprovalRequest v1`. Explicit `delegate task approve` applies patches strictly to `delegate/integrated/<task_id>` after verifying identical `diff_hash`, clean scope, zero conflicts, and zero secret findings. DeleGATE never auto-merges into protected branches or pushes automatically.
4. **Untrusted Worker Outputs & Non-Authoritative Reviews:**
   Worker logs, claims, diffs, and `review` opinions (`untrusted_advisory: true`) cannot pass failing objective `acceptance_checks` or spoof `human_tty` approval.

---

## 2. End-to-End CLI Workflow

### Step 1: Verify Host & Build Offline Capability Profile

```bash
./bin/delegate diag run --config <cfg> --agent mock --sandbox bwrap_none --mock-bin ./bin/mockworker --trials 3
./bin/delegate select --config <cfg> --tier T1_WORKSPACE_WRITE --format human
```

### Step 2: Generate a Bounded Template Task or Submit a TaskSpec

```bash
./bin/delegate task template \
  --template implement_review \
  --repo /path/to/repo \
  --objective "SCENARIO=success_write WRITE_FILE=pkg/fix.txt" \
  --globs "pkg/*.txt" \
  --check-cmd "test -f pkg/fix.txt" > /tmp/task.json

./bin/delegate task run \
  --config <cfg> \
  --repo /path/to/repo \
  --task /tmp/task.json \
  --unattended=true \
  --format human
```

### Step 3: Observe Status, Quotas, Logs & Cancel/Retry

```bash
./bin/delegate task status --config <cfg> --repo-id <repo_id> --task-id <task_id> --format human
./bin/delegate task inspect --config <cfg> --repo-id <repo_id> --task-id <task_id>
./bin/delegate quota status --config <cfg>
./bin/delegate task cancel --config <cfg> --repo-id <repo_id> --task-id <task_id>
./bin/delegate task retry --config <cfg> --repo-id <repo_id> --task-id <task_id>
```

### Step 4: Human Approval or Rejection

```bash
./bin/delegate task approve --config <cfg> --repo-id <repo_id> --task-id <task_id> --diff-hash <sha256:...> --by human_cli
# Or reject cleanly with zero repository changes:
./bin/delegate task reject --config <cfg> --repo-id <repo_id> --task-id <task_id>
```

---

## 3. Thin Registry-Backed Procedural Delegation Skill (`D-07`)

For interactive coding agents acting as Zone 1 orchestrator sessions, follow this procedural sequence (never embed hard-coded model or capability claims in static skills):

1. Query live capability profiles first: `delegate agents list --json` and `delegate select --tier T1_WORKSPACE_WRITE --json`.
2. If the chosen fingerprint lacks verified operational evidence, run `delegate diag run --agent <id> --sandbox <provider>` first — never fall back to unisolated host runs.
3. Submit a bounded `TaskSpec v1` via `delegate task run --task <path> --json`.
4. Inspect `delegate task inspect --task-id <id> --json` for objective checks, `diff_hash`, and conflicts.
5. Present the summary and `diff_hash` to the human operator for explicit `delegate task approve` / `reject`.

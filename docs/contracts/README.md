# DeleGATE — Versioned Internal & Protocol Contracts (`v1`)

| | |
|---|---|
| **Purpose** | Language-neutral, implementation-ready contract specifications (`v1`) with required/optional fields, validation, errors, idempotency, untrusted-data boundaries, and synthetic examples |
| **Authority** | [Overview](../architecture/overview.md), [Domain Model](../architecture/domain-model.md), [Charter §5.2 #6 & §10.2](../charter.md) |
| **Synthetic Example Discipline** | All examples use **100% synthetic values** (`example-repo`, synthetic hashes/IDs, `api.model.invalid`). Zero real credentials, secret fragments, secret hashes, or local workstation paths. |

---

## 1. Contract Index (Covering All 13 Architecture Interfaces)

| File | Contract Specifications Defined | Owners |
|---|---|---|
| **[01-task-submission-and-stages.md](01-task-submission-and-stages.md)** | `TaskSubmission / TaskSpec v1`, `TaskStageSpec v1`, `SubtaskSpec v1` | `C1` -> `C2` |
| **[02-worker-execution-context.md](02-worker-execution-context.md)** | `WorkerStartRequest v1`, `ImmutableExecutionContext v1`, Worker Protocol v0 | `C2` -> `C4`/`C5`/`C6` |
| **[03-agent-adapter-contract.md](03-agent-adapter-contract.md)** | `AgentAdapterCapabilities v1`, `AgentInvocationSpec v1`, `ParsedAgentOutcome v1` | `C4` |
| **[04-runtime-adapter-contract.md](04-runtime-adapter-contract.md)** | `RuntimeSpawnRequest v1`, `RuntimeStreamEvent v1`, `RuntimeCancelRequest v1`, `RuntimeReapResult v1` | `C5` |
| **[05-workspace-and-artifact-handoff.md](05-workspace-and-artifact-handoff.md)** | `WorkspaceProvisionRequest/Result v1`, `WorkspaceCleanupRequest v1`, `ArtifactPatchHandoff v1` | `C7` / `C10` |
| **[06-isolation-and-policy-contract.md](06-isolation-and-policy-contract.md)** | `IsolationCreate/Verify/Execute/Destroy v1`, `PolicyEvaluationRequest/Decision v1`, `ApprovalRequest v1` | `C6` / `C3` |
| **[07-worker-events-and-outcome.md](07-worker-events-and-outcome.md)** | `WorkerEventEnvelope v1`, `WorkerTerminalOutcome v1` | `C2` / `C13` |
| **[08-capability-fingerprint-and-evidence.md](08-capability-fingerprint-and-evidence.md)** | `ConfigurationFingerprint v1`, `CapabilityEvidence v1`, `CapabilityProfile v1`, `DiagnosticResult v1`, `BenchmarkResult v1` | `C8` / `C12` |
| **[09-selection-and-usage-contracts.md](09-selection-and-usage-contracts.md)** | `ManualPinOverride v1`, `SelectionExplanation v1`, `UsageQuotaBudgetEvent v1`, `AuditTombstone v1` | `C11` / `C13` |

---

## 2. Global Contract Conventions

1. **Versioning (`SemVer` Major Lockstep):**
   - Every payload MUST carry `schema_version` matching `"delegate.<contract_name>.v1"`.
   - Minor additive fields are optional and backward-compatible. Unknown top-level fields on security-critical inputs (`TaskSubmission`, `PolicyEvaluationRequest`, `SelectionProposal`) are **rejected strictly (`additionalProperties: false`)** to block silent typos or policy smuggling.
2. **Global Epistemic Rule (`I-5`, `I-6`):**
   - Any missing measurement (e.g., `resolved_model`, `usd_amount`, `input_tokens`) MUST be encoded explicitly as `{"status": "unknown"}` or `"unknown"`, never guessed or encoded as `0`.
3. **Standard Error Envelope (`ContractError v1`):**
   - Every failed validation, refusal, or adapter error emits:
     ```json
     {
       "schema_version": "delegate.error.v1",
       "code": "E_ISOLATION_PROBE_FAILED",
       "category": "isolation",
       "retryable": false,
       "message": "Startup canary probe B2 (secret_read) succeeded inside envelope; fail-closed abort.",
       "correlation": { "task_id": "01J...", "worker_id": "01J..." }
     }
     ```
4. **Strict Redaction & Non-Disclosure Rules (`Q-15`):**
   - Contracts MUST NEVER carry raw API keys, OAuth tokens, secret fragments, secret hashes, or host private paths outside explicitly scrubbed proxy configuration handles (`auth_ref`).
5. **Untrusted Input Rule:**
   - Fields inside `ParsedAgentOutcome`, `WorkerEventEnvelope.raw_payload`, git commit messages, and diff patch bodies are **untrusted data (`Zone 3`)** and must never be evaluated as policy directives, template code, or authoritative verification truth.

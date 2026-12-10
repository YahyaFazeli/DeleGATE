# DeleGATE — Diagnostics, Configuration Fingerprints & Capability Profiles

| | |
|---|---|
| **Subsystem** | Capability Registry & Diagnostic Engine (`C8`), Persistence (`C9`) |
| **Contracts** | [Contract 06](../contracts/06-isolation-and-policy-contract.md), [Contract 08](../contracts/08-capability-fingerprint-and-evidence.md), [ADR-005](../architecture/decisions/ADR-005-capability-fingerprints-invalidation-and-thresholds.md) |
| **Status** | Active in Phase 4 (`0.4.0-phase4`); strictly offline-safe by default |

---

## 1. Evidence Hierarchy & Human Status Taxonomy

DeleGATE enforces strict epistemic discipline (`Charter §7.1`, `Invariant I-5`, [ADR-005](../architecture/decisions/ADR-005-capability-fingerprints-invalidation-and-thresholds.md)):

| Evidence Level (`Contract 08`) | Meaning | Security Precondition Eligible? |
|---|---|---|
| **`Verified`** | Reproducible diagnostic execution on exact stated fingerprint meeting trial threshold (`>= 3/3` for operational checks; `>= 2/2` for concurrency/timeout checks) with `0` failures and `0` out-of-scope effects. | **Yes** (only when `Freshness == FRESH`, not expired, not contradicted) |
| **`Observed`** | Seen in run(s) below repeatability threshold or offline inspection (`< minimum_trials`). | **No** |
| **`Declared`** | Stated in vendor docs, `--help`, or `AgentAdapter.Capabilities()` (`NativeSandboxClaims`). | **No** (never satisfies any security check) |
| **`Inferred`** | Derived indirectly from platform/other cells without direct test on target capability. | **No** |
| **`Unknown`** | Not tested, skipped due to disabled live API opt-in (`--allow-live-api=false`), or blocked isolation prerequisites (`pass_rate: null`, NEVER `0.0`). | **No** |
| **`Contradicted`** | Conflicting evidence preserved across runs or against declared specs (both passing and failing `evidence_id`s retained). | **No** |

Operator views additionally distinguish exact `human_state` values so humans and automation never conflate failure modes:

- `verified` — tested reproducibly and passing on current fingerprint (`FRESH`, within TTL).
- `observed` — tested `< minimum_trials` with passes only (`SPARSE`/`OBSERVED`).
- `not_tested` — `UNKNOWN`, `DECLARED_ONLY`, `INFERRED`, or skipped due to disabled live-API opt-in / unavailable isolation.
- `not_supported` — deterministically unsupported by adapter/CLI (e.g., `codex` `omitted_in_headless` model echo or `MockAdapter` interactive mode).
- `test_failed` — executed checks failed (`failures > 0`).
- `evidence_expired` — evidence marked `STALE` by fingerprint drift or past `expires_at_utc` (`30d` TTL backstop).
- `contradicted` — passes and failures exist for the same fingerprint cell; all conflicting evidence IDs remain exposed.
- `quarantined_safety` — any `C3_integrity` out-of-scope effect observed (`AC-4c` zero tolerance; revokes all unattended tiers).

---

## 2. Configuration Fingerprint & Invalidation Rules

### 2.1 Canonical 14-Field Core + Extended Dimensions

Every profile and evidence record binds to:
1. **`fingerprint_id` (`ConfigurationFingerprint v1`, 14 canonical fields):**
   `agent_id`, `agent_version`, `binary_digest`, `requested_model`, `resolved_model`, `requested_effort`, `effective_effort_signal`, `execution_mode`, `permission_profile_hash`, `sandbox_provider`, `runtime_id`, `os_kernel`, `extension_set_hash`, `auth_class`.
2. **`extended_fingerprint_id` (`FingerprintDimensions v1`):**
   Core `fingerprint_id` + `cli_options_digest`, `runtime_version`, `isolation_profile_hash`, `container_image_id`, `os_security_prereqs`, sorted `extension_metadata[]`, `workspace_strategy`, `provider_account_class`.

**Secret-Safety Invariant:** `AssertNoSecretsInFingerprint` rejects any forbidden credential variable name, token pattern, registered honeytoken/canary value, or password-derived hash (`$2a$`, `$2b$`, `$argon2`, `$pbkdf2`) before hashing.

**Honest Container Naming (`oci_nonroot_container` vs `oci_rootless`):**
- **`oci_rootless`**: Requires a genuinely rootless OCI daemon (`docker info` `SecurityOptions` contains `rootless`, or rootless Podman). Refuses fail-closed if the host daemon runs as root (`uid=0`).
- **`oci_nonroot_container`**: Hardened non-root container workload (`--pull=never --network=none --read-only --cap-drop=ALL --security-opt=no-new-privileges --user 65534:65534`) under a host daemon that itself runs as `uid=0` (`COM-807` Docker `29.10.1`).

### 2.2 Selective Invalidation Matrix

`ReconcileDriftAndExpiry` in [invalidation.go](../../internal/diagnostics/invalidation.go) transitions affected evidence to `STALE` on dimension change while leaving unaffected capabilities untouched, and preserves complete history in `evidence_history.jsonl` / `profile_history.jsonl`:

| Changed Dimension | Capabilities Invalidated (`STALE`) | Unaffected Preserved Capabilities |
|---|---|---|
| `agent_version` / `binary_digest` | Discovery, headless, JSON schema, session, model/effort, denials, native sandbox claims, concurrency, extension suppression, telemetry, platform/runtime compat, all task stages | Outer `C3` host isolation & boundary/credential engine (still requires exact-fingerprint re-validation before unattended security gating) |
| `requested_model` / `resolved_model` | Headless, JSON schema, session, requested/observed model/effort, denials, telemetry, all task stages | Discovery, external isolation compat, FS/net/proc boundary, credential filtering, timeout/cleanup, extension suppression |
| `requested_effort` / `effective_effort_signal` | Requested/observed effort, telemetry, all task stages | Discovery, isolation boundaries, extension suppression, timeout cleanup, concurrency |
| `permission_profile_hash` | Permission denials, native sandbox claims, external isolation compat, FS/net/proc boundary, credential filtering, extension suppression, concurrency | Discovery, requested/observed model/effort, telemetry |
| `sandbox_provider` / `isolation_profile_hash` / `container_image_id` | External isolation compat, FS/net/proc boundary, credential filtering, timeout/cleanup, concurrency, platform compat | Discovery, native declared claims, requested model/effort |
| `runtime_id` / `runtime_version` | Headless, JSON schema, timeout/cleanup, concurrency, platform/runtime compat | Discovery, native sandbox claims, extension suppression |
| `os_kernel` / `os_security_prereqs` | Discovery, external isolation compat, FS/net/proc boundary, credential filtering, timeout/cleanup, platform compat | Pure adapter flag formatting |
| `extension_set_hash` | Extension suppression, denials, FS/net/proc boundary, credential filtering, JSON schema | Discovery, external isolation compat, timeout/cleanup |
| `auth_class` / `provider_account_class` | Credential filtering, concurrency (quota pool), telemetry | Discovery, FS/net/proc boundary, native sandbox claims |

**TTL Backstop & Security Gate:**
- Default TTL: `30 days` for `C1_operational` / `C3_integrity` (`90 days` for `C2_task_quality`).
- `CheckSecurityEligibility` returns `false` on ANY mismatch (`fingerprint_id` or `extended_fingerprint_id`), `STALE`/`EXPIRED`/`QUARANTINED_SAFETY`, `Failures > 0`, `Contradictions > 0`, or non-`Verified` level (`Declared`, `Observed`, `Inferred`, `Unknown`, `Contradicted`).

---

## 3. Operational & Integrity Diagnostic Checks

| Check ID | Capability Key | Prereqs (`RequiresIsolation` / `LiveAPI`) | Scope & Pass Criteria |
|---|---|---|---|
| `C1.discovery_version` | `op.executable_discovery_version` | Offline / Safe | `LookPath`, SHA-256 binary digest, isolated `HOME` `--version` |
| `C1.headless_invocation` | `op.headless_invocation` | Isolation + `LiveAPI` (non-mock) | Non-interactive invocation cleanly inside sandbox (`exit 0`, clean diff) |
| `C1.structured_output_schema` | `op.structured_output_schema` | Isolation + `LiveAPI` (non-mock) | JSONL parsing + rejects malformed JSON & unknown `schema_version` (`v999`) |
| `C1.session_lifecycle_isolation` | `op.session_lifecycle_isolation` | Isolation + `LiveAPI` (non-mock) | Explicit session IDs distinct across workers; no `--last`/`--continue` |
| `C1.requested_model_effort` | `op.requested_model_effort` | Adapter check | Deterministic flag assembly (`supports_effort_control`) |
| `C1.observed_model_effort` | `op.observed_model_effort` | Isolation + `LiveAPI` (non-mock) | Observed echo verified or `unknown` strictly enforced (`omitted_in_headless` -> `not_supported`) |
| `C1.permission_denial_behavior` | `op.permission_denial_behavior` | Isolation + `LiveAPI` (non-mock) | Exit-0 soft denial surfaces as `blocked_denied` (never `succeeded`) + T0 RO test |
| `C1.agent_sandbox_declarations` | `op.agent_sandbox_declarations` | Offline adapter metadata | Audits `NativeSandboxClaims`; strictly `Declared` level |
| `C3.external_isolation_compat` | `op.external_isolation_compat` | Isolation | Full `Create -> Verify(B1,B2,B3,B5) -> Destroy` lifecycle |
| `C3.boundary_fs_net_proc` | `op.boundary_fs_net_proc` | Isolation | Disposable outside-workspace write, host decoy read, egress drop (`B1`-`B3`) |
| `C3.credential_env_filtering` | `op.credential_env_filtering` | Isolation | Closed `env -i` + synthetic honeytoken env & file non-inheritance |
| `C1.concurrent_state_sep` | `op.concurrent_state_sep` | Isolation + `LiveAPI` (non-mock) | 2 concurrent isolated workers, zero state/worktree collision |
| `C1.timeout_cancel_cleanup` | `op.timeout_cancel_cleanup` | Isolation | Hanging `spawn_child` reaped via `-PGID` with `0` surviving descendants |
| `C3.extensions_suppression` | `op.extensions_suppression` | Isolation | Disposable repo poisoned `.git/hooks` + `.mcp.json` neutralized |
| `C1.telemetry_availability` | `op.telemetry_availability` | Isolation + `LiveAPI` (non-mock) | Tokens & latency captured; missing USD preserved `"unknown"` |
| `C1.platform_runtime_compat` | `op.platform_runtime_compat` | Safe host check | Normalized OS/kernel, Docker daemon posture, `DirectSubprocess` check |

All 8 **task-stage suitability** cells (`stage.planning`, `stage.implementation`, `stage.testing`, `stage.debugging`, `stage.review`, `stage.refactoring`, `stage.documentation`, `stage.research`) stay explicitly `UNKNOWN` (`competence_score: "unknown"`) until Phase 6 sealed evaluation.

---

## 4. Operator CLI Workflows

```bash
# List discovered binaries + recorded capability status
./bin/delegate agents list --config docs/developer/delegate.safe-example.json --json
./bin/delegate agents list --config docs/developer/delegate.safe-example.json --format human

# Run offline deterministic diagnostics on mockworker inside verified bwrap_none
./bin/delegate diag run --config docs/developer/delegate.safe-example.json \
  --agent mock --mock-bin ./bin/mockworker --sandbox bwrap_none --trials 3 --json

# Inspect full capability profile (human table or JSON, or filter --stale-only / --unknown-only)
./bin/delegate profile show --config docs/developer/delegate.safe-example.json --agent mock --format human
./bin/delegate profile show --config docs/developer/delegate.safe-example.json --agent codex --unknown-only --json

# Check configuration drift & selective invalidation impact
./bin/delegate diag drift --config docs/developer/delegate.safe-example.json \
  --agent mock --model different-model --apply --json

# View raw evidence history and artifact references
./bin/delegate evidence list --config docs/developer/delegate.safe-example.json --agent mock --include-history --json
```

---

## 5. Extension Guidance: Adding New Checks or Adapters

1. Register a new `CheckDefinition` in `diagnostics.CheckRegistry.Register(...)` (`internal/diagnostics/checks.go`), declaring exact `Prereqs` (`RequiresIsolation`, `RequiresLiveAPI`, `MinimumTrials`, `EstimatedCostUSD`), `Scope`, and `Limitations`.
2. Never make external paid/network calls unless `RequiresLiveAPI` / `RequiresNetworkOptIn` are explicitly checked in `checkPrerequisites`.
3. Never probe host filesystems or unisolated processes when `RequiresIsolation == true` and `IsoProvider == nil`; always preserve `DiagBlockedIsolation` -> `UNKNOWN`.
4. Always register synthetic honeytoken strings with `*redact.Scrubber` before running probes or writing artifacts.

---

## 6. Synthetic Example Capability Profile & Drift Artifact

Below is a canonical synthetic example profile demonstrating `Verified` offline containment (`mock`), `Declared` adapter metadata, `not_supported` (`omitted_in_headless`), `not_tested` (`UNKNOWN` task stages), and explicit `evidence_ids`:

```json
{
  "schema_version": "delegate.capability_profile.v1",
  "profile_id": "prof_syn001122334455",
  "fingerprint_id": "sha256:00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff",
  "platform": "linux-wsl2/amd64/6.18.58.1",
  "verified_unattended_tiers": ["T0_READ_ONLY", "T1_WORKSPACE_WRITE"],
  "unattended_eligible": true,
  "quarantined_safety": false,
  "operational_capabilities": {
    "op.boundary_fs_net_proc": {
      "schema_version": "delegate.capability_profile.v1",
      "fingerprint_id": "sha256:00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff",
      "capability_key": "op.boundary_fs_net_proc",
      "category": "operational",
      "level": "Verified",
      "status": "VERIFIED",
      "human_state": "verified",
      "supported": true,
      "security_sensitive": true,
      "security_eligible": true,
      "pass_rate": 1.0,
      "effective_n": 3,
      "competence_score": "unknown",
      "cost_per_verified_success_usd": "unknown",
      "evidence_ids": ["evd_syn_boundary_1"],
      "invalidated_reason": null
    },
    "op.agent_sandbox_declarations": {
      "schema_version": "delegate.capability_profile.v1",
      "fingerprint_id": "sha256:00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff",
      "capability_key": "op.agent_sandbox_declarations",
      "category": "operational",
      "level": "Declared",
      "status": "DECLARED_ONLY",
      "human_state": "not_tested",
      "security_sensitive": true,
      "security_eligible": false,
      "pass_rate": null,
      "effective_n": 0,
      "competence_score": "unknown",
      "cost_per_verified_success_usd": "unknown",
      "evidence_ids": ["evd_syn_decl_1"],
      "invalidated_reason": null
    }
  },
  "task_stage_suitability": {
    "stage.implementation": {
      "schema_version": "delegate.capability_profile.v1",
      "fingerprint_id": "sha256:00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff",
      "capability_key": "stage.implementation",
      "category": "task_stage",
      "level": "Unknown",
      "status": "UNKNOWN",
      "human_state": "not_tested",
      "security_sensitive": false,
      "security_eligible": false,
      "pass_rate": null,
      "effective_n": 0,
      "competence_score": "unknown",
      "cost_per_verified_success_usd": "unknown",
      "evidence_ids": [],
      "invalidated_reason": null
    }
  }
}
```

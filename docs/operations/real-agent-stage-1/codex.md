# Stage 1 Candidate Report: OpenAI Codex CLI (`codex`)

**Date:** 2026-12-10  
**Classification:** **`BLOCKED_EGRESS`** (Offline discovery, root auth check, adapter contract fixes, and offline `bwrap_none` diagnostics completed; live API call blocked by unmet T2 connected-egress & credential-proxy prerequisite)

---

## 1. Executable Discovery & Provenance

| Property | Observed Value |
|---|---|
| **`command -v codex`** | `/usr/local/bin/codex` |
| **Canonical Path (`readlink -f`)** | `/usr/local/lib/node_modules/@openai/codex/bin/codex.js` (Node.js ESM launcher) |
| **Underlying Native Binary** | `.../vendor/x86_64-unknown-linux-musl/bin/codex` (ELF 64-bit static-pie, 292 MB) |
| **`codex --version`** | `codex-cli 0.174.0` |
| **SHA-256 Binary Digest** | `sha256:2df5872e22d0da48d1a4bcc4791ce30ae7e00f9b9214b2dd261ba6d9baae590b` |
| **Package Provenance** | `@openai/codex@0.174.0` (`@openai/codex-linux-x64@0.174.0-linux-x64`), `Apache-2.0`, `git+https://github.com/openai/codex.git` |

---

## 2. Root-Account Authentication Readiness (WS-2)

- **Command Run:** `codex login status` (on `COM-807` host as `uid=0(root)`)
- **Observed Result:** `Logged in using ChatGPT` (exit `0`)
- **Secret Handling:** Zero credential files (`auth.json`, tokens) were read, printed, or copied.
- **Billing/Auth Basis:** ChatGPT subscription/workspace OAuth (`oauth_subscription` pool). Note that inside `bwrap_none`, `CODEX_HOME` is isolated to `ctx.WorkerHomeDir` without copying `/root/.codex/auth.json`.

---

## 3. Adapter & Protocol Verification (WS-4)

- **Headless Invocation (`CodexAdapter`):** Uses `codex exec --json --ephemeral --ignore-rules --ignore-user-config [-m <model>] [-c model_reasoning_effort=<effort>] --sandbox <read-only|workspace-write> -` with `CODEX_HOME=ctx.WorkerHomeDir`.
- **Stage 1 Fixes Applied (`internal/agent/agent.go`):**
  1. Wired `ctx.ExplicitResumeSessionID` to `codex exec resume --json ... <session_id> -` (omitting `--ephemeral` and `--sandbox`, since `codex exec resume` rejects `--sandbox`).
  2. Added `cached_input_tokens` parsing in `parseGenericJSONL` alongside `cached_tokens` to match `codex exec --json` `turn.completed.usage`.
- **Known Limitations / Non-Fixes:**
  - `codex exec --json` omits resolved model identity (`ModelObservability: "omitted_in_headless"` -> `op.observed_model_effort` is deterministically `not_supported`).
  - `covers_host_reads: false`: Codex's native `--sandbox` does not prevent host reads, requiring DeleGATE's `bwrap_none` / `oci_nonroot_container` envelope.

---

## 4. Offline Diagnostics & Capability Profile (WS-5 & WS-7)

- **Command Run:** `delegate onboard run --agent codex --sandbox bwrap_none --json`
- **Profile ID:** `prof_ff8382b5a8c2dece`
- **Fingerprint ID:** `sha256:ff8382b5a8c2dece26ca5fcd73ffa5120e31948f7fe9b6d6a7d31867c164e701`
- **Unattended Eligible:** `false` (`VerifiedUnattendedTiers: []`, `QuarantinedSafety: false`)
- **Status Summary:** `verified: 6`, `not_supported: 1`, `not_tested: 9` (plus all 8 `stage.*` task-quality cells `UNKNOWN` / `not_tested`)

| Capability Key | Human State | Evidence Level | Scope / Reason |
|---|---|---|---|
| `op.executable_discovery_version` | `verified` | `Verified` | `codex-cli 0.174.0`, SHA-256 digest & isolated `--version` |
| `op.requested_model_effort` | `verified` | `Verified` | Deterministic `-m` / `-c model_reasoning_effort=...` propagation |
| `op.external_isolation_compat` | `verified` | `Verified` | `bwrap_none` `Create -> Verify(B1,B2,B3,B5) -> Destroy` |
| `op.boundary_fs_net_proc` | `verified` | `Verified` | Disposable B1/B2/B3 probes inside `bwrap_none` |
| `op.credential_env_filtering` | `verified` | `Verified` | Closed `env -i` + synthetic honeytoken non-inheritance |
| `op.platform_runtime_compat` | `verified` | `Verified` | `linux-wsl2/amd64/6.18.58.1` + `DirectSubprocess` |
| `op.observed_model_effort` | `not_supported` | `Declared` | `omitted_in_headless` in `codex exec --json` |
| `op.headless_invocation`, `op.structured_output_schema`, `op.session_lifecycle_isolation`, `op.permission_denial_behavior`, `op.concurrent_instances_state_sep`, `op.extensions_discovery_suppression`, `op.timeout_cancel_cleanup`, `op.telemetry_availability`, `op.agent_sandbox_declarations` | `not_tested` | `Declared` / `Unknown` | Live execution blocked (`BLOCKED_EGRESS`: `bwrap_slirp4netns` / `model_api_proxy` unimplemented & `slirp4netns`/`pasta` absent) |

---

## 5. Sources (Accessed 2026-12-10)

- Local CLI inspection (`codex-cli 0.174.0`): `codex --version`, `codex --help`, `codex exec --help`, `codex exec resume --help`, `codex login status`
- Official OpenAI Codex CLI docs: `https://github.com/openai/codex`, `https://developers.openai.com/codex/cli`, `https://developers.openai.com/codex/noninteractive`, `https://developers.openai.com/codex/auth`

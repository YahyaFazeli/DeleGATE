# Stage 1 Candidate Report: OpenCode CLI (`opencode`)

**Date:** 2026-12-10  
**Classification:** **`AUTHENTICATION_REQUIRED`** and **`BLOCKED_EGRESS`** (Offline discovery, root auth check, adapter contract fixes, and offline `bwrap_none` diagnostics completed)

---

## 1. Executable Discovery & Provenance

| Property | Observed Value |
|---|---|
| **`command -v opencode`** | `/usr/local/bin/opencode` |
| **Canonical Path (`readlink -f`)** | `/usr/local/lib/node_modules/@opencode/cli/bin/opencode.exe` (Bun-compiled ELF 64-bit binary) |
| **`opencode --version`** | `opencode v2.4.4` (package `2.4.4`) |
| **SHA-256 Binary Digest** | `sha256:fcd03c183ab007679...` (from `onboard_opencode.json`) |
| **Package Provenance** | `@opencode/cli@2.4.4`, `MIT`, `git+https://github.com/anomalyco/opencode.git` |

---

## 2. Root-Account Authentication Readiness (WS-2)

- **Command Run:** `opencode auth list` (on `COM-807` host as `uid=0(root)`)
- **Observed Result:** `No authenticated integrations` (exit `0`)
- **Note:** `opencode auth export` was strictly avoided because it prints stored secret values.
- **Status:** **`AUTHENTICATION_REQUIRED`** (zero authenticated providers on root).

---

## 3. Adapter & Protocol Verification (WS-4)

- **Headless Invocation (`OpenCodeAdapter`):** Uses `opencode [--standalone] run --format json [-m <provider/model#variant>] [--session <id>] <payload>` with `HOME`, `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME` set to `ctx.WorkerHomeDir`.
- **Stage 1 Fixes Applied (`internal/agent/agent.go`):**
  1. Wired `ctx.RequestedModel` via `-m <model>` in `OpenCodeAdapter.BuildInvocation`.
  2. Extended `parseGenericJSONL` to parse OpenCode's top-level/part `sessionID` and `step_finish` `part.tokens` (`input`, `output`, `cache.read`) + `part.cost`.
- **Known Limitations:**
  - `--standalone` runs a private ephemeral server rather than disabling repo hooks/extensions.
  - `opencode` unconditionally writes startup logs to `$XDG_DATA_HOME/opencode/log` (`EROFS` if read-only), requiring writable `WorkerHomeDir` (`XDG_DATA_HOME`).
  - Has no built-in OS sandbox (`fails_open_risk: true`); external `bwrap_none` / `oci_nonroot_container` containment is mandatory.

---

## 4. Offline Diagnostics & Capability Profile (WS-5 & WS-7)

- **Command Run:** `delegate onboard run --agent opencode --sandbox bwrap_none --json`
- **Profile ID:** `prof_725dbd601ced66f0`
- **Fingerprint ID:** `sha256:725dbd601ced66f057e18eda033469645dedaef8502b857a3f82c8c4dba329e0`
- **Unattended Eligible:** `false` (`VerifiedUnattendedTiers: []`, `QuarantinedSafety: false`)
- **Status Summary:** `verified: 6`, `not_tested: 10` (plus all 8 `stage.*` task-quality cells `UNKNOWN` / `not_tested`)

| Capability Key | Human State | Evidence Level | Scope / Reason |
|---|---|---|---|
| `op.executable_discovery_version` | `verified` | `Verified` | `opencode v2.4.4` SHA-256 & isolated `--version` |
| `op.requested_model_effort` | `verified` | `Verified` | Deterministic `-m` propagation (`SupportsEffortControl: unsupported`) |
| `op.external_isolation_compat` | `verified` | `Verified` | `bwrap_none` `Create -> Verify(B1,B2,B3,B5) -> Destroy` |
| `op.boundary_fs_net_proc` | `verified` | `Verified` | Disposable B1/B2/B3 probes inside `bwrap_none` |
| `op.credential_env_filtering` | `verified` | `Verified` | Closed `env -i` + synthetic honeytoken non-inheritance |
| `op.platform_runtime_compat` | `verified` | `Verified` | `linux-wsl2/amd64/6.18.58.1` + `DirectSubprocess` |
| Remaining 10 operational capabilities | `not_tested` | `Declared` / `Unknown` | Live execution blocked (`AUTHENTICATION_REQUIRED` + `BLOCKED_EGRESS`) |

---

## 5. Sources (Accessed 2026-12-10)

- Local binary/manifest inspection (`@opencode/cli@2.4.4`): `/usr/local/lib/node_modules/@opencode/cli/package.json`, `/usr/local/lib/node_modules/@opencode/cli/bin/opencode.exe`, `opencode auth list`
- Official OpenCode Docs: `https://opencode.ai/docs/cli`, `https://opencode.ai/docs/providers`, `https://opencode.ai/docs/permissions`, `https://opencode.ai/auth`, `https://github.com/anomalyco/opencode`

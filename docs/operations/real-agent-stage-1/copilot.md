# Stage 1 Candidate Report: GitHub Copilot CLI (`copilot`)

**Date:** 2026-12-10  
**Classification:** **`BLOCKED_EGRESS`** (Also **`AUTHENTICATION_REQUIRED`** / ambiguous on root account; offline discovery, adapter contract fixes, and offline `bwrap_none` diagnostics completed)

---

## 1. Executable Discovery & Provenance

| Property | Observed Value |
|---|---|
| **`command -v copilot`** | `/usr/local/bin/copilot` |
| **Canonical Path (`readlink -f`)** | `/usr/local/lib/node_modules/@github/copilot/npm-loader.js` (spawns `@github/copilot-linux-x64` native binary) |
| **`copilot --version`** | `GitHub Copilot CLI 1.0.121.` |
| **SHA-256 Binary Digest** | `sha256:4304dbf303efcfac6...` (from `onboard_copilot.json`) |
| **Package Provenance** | `@github/copilot@1.0.118` in `package.json` (gitCommit `24482e5a040`), native binary reports `1.0.121` |

---

## 2. Root-Account Authentication Readiness (WS-2)

- **Commands Run:** `gh auth status` and boolean env checks (`COPILOT_GITHUB_TOKEN`, `GH_TOKEN`, `GITHUB_TOKEN`)
- **Observed Result:**
  - `gh auth status`: `You are not logged into any GitHub hosts.` (exit `1`)
  - `COPILOT_GITHUB_TOKEN`, `GH_TOKEN`, `GITHUB_TOKEN`: all `unset`
  - `/root/.copilot/` directory exists on host, but `copilot` CLI provides no `auth status` subcommand to verify stored OAuth state without inspecting credential files.
- **Status:** **`AUTHENTICATION_REQUIRED`** (or unverified on root without secret inspection).

---

## 3. Adapter & Protocol Verification (WS-4)

- **Headless Invocation (`CopilotAdapter`):** Uses `copilot --output-format json --no-auto-update --no-color --no-ask-user --silent [--disable-builtin-mcps --no-custom-instructions --sandbox] [--model <m>] [--reasoning-effort <e>] [--session-id <id>] -p <payload>`.
- **Stage 1 Fixes Applied (`internal/agent/agent.go`):**
  1. Added `"COPILOT_HOME": ctx.WorkerHomeDir` and `"COPILOT_CACHE_HOME": ctx.WorkerCacheDir` to `EnvOverrides` (per `copilot help environment`, XDG vars do not relocate Copilot state).
  2. Extended `parseGenericJSONL` to inspect nested `data.selectedModel`, `data.model`, and `data.summary` emitted in Copilot JSONL envelopes (`session.start`, `assistant.message`, `workflow.result`).
- **Known Limitations:**
  - `--sandbox` uses MXC/`bwrap` only for shell commands, **not** built-in file edits (`covers_builtin_edits: false`).
  - Non-interactive `-p` mode denies tool calls without `--allow-all` / `--allow-tool` rules and can exit `0` after soft denials (`ExitZeroSoftDenialRisk: true`).

---

## 4. Offline Diagnostics & Capability Profile (WS-5 & WS-7)

- **Command Run:** `delegate onboard run --agent copilot --sandbox bwrap_none --json`
- **Profile ID:** `prof_12177fb881e6bf97`
- **Fingerprint ID:** `sha256:12177fb881e6bf971afa76af30ed00616645732f4584bb1e33cbe342f08dfa67`
- **Unattended Eligible:** `false` (`VerifiedUnattendedTiers: []`, `QuarantinedSafety: false`)
- **Status Summary:** `verified: 6`, `not_tested: 10` (plus all 8 `stage.*` task-quality cells `UNKNOWN` / `not_tested`)

| Capability Key | Human State | Evidence Level | Scope / Reason |
|---|---|---|---|
| `op.executable_discovery_version` | `verified` | `Verified` | `GitHub Copilot CLI 1.0.121.` SHA-256 & isolated `--version` |
| `op.requested_model_effort` | `verified` | `Verified` | Deterministic `--model` / `--reasoning-effort` propagation |
| `op.external_isolation_compat` | `verified` | `Verified` | `bwrap_none` `Create -> Verify(B1,B2,B3,B5) -> Destroy` |
| `op.boundary_fs_net_proc` | `verified` | `Verified` | Disposable B1/B2/B3 probes inside `bwrap_none` |
| `op.credential_env_filtering` | `verified` | `Verified` | Closed `env -i` + synthetic honeytoken non-inheritance |
| `op.platform_runtime_compat` | `verified` | `Verified` | `linux-wsl2/amd64/6.18.58.1` + `DirectSubprocess` |
| Remaining 10 operational capabilities | `not_tested` | `Declared` / `Unknown` | Live execution blocked (`BLOCKED_EGRESS` + root auth absent/unverified) |

---

## 5. Sources (Accessed 2026-12-10)

- Local CLI inspection (`1.0.121.`): `copilot --version`, `copilot --help`, `copilot help environment`, `copilot help permissions`, `copilot help sandbox`, `copilot help billing`
- Official GitHub Docs: `https://docs.github.com/en/copilot/how-tos/use-copilot-agents/use-copilot-cli`, `https://docs.github.com/en/copilot/reference/cli-command-reference`, `https://docs.github.com/en/copilot/concepts/about-cloud-and-local-sandboxes`

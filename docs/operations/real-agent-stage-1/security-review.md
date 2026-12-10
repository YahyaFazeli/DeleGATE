# Stage 1 Security Review Report

**Reviewers:**
- Pre-Live Security Reviewer (`d8c3a082`) — read-only inspection prior to WS-5/WS-6
- Final Adversarial Security Reviewer (`e5fba73e`) — read-only inspection after WS-4/WS-5/WS-7

**Date:** 2026-12-10  
**Scope:** Isolation providers (`bwrap_none`, `bwrap_slirp4netns`, `oci_nonroot_container`, `oci_rootless`), environment scrubbing, secret redaction, adapter parsers, capability profiles, and Stage 1 logs/reports under root (`uid=0`) authorization.

---

## 1. Pre-Live Security Gate Verdict

- **Connected Egress (`T2` / `model_api_proxy`):** **`BLOCKED`**
  - Both `BubblewrapProvider.Create` (`internal/isolation/bwrap.go`) and `DockerProvider.Create` (`internal/isolation/docker.go`) fail-closed reject `req.NetworkMode != contracts.NetworkNone`.
  - `slirp4netns` and `pasta` are absent on the host (`BubblewrapProvider.Available` fails closed for `bwrap_slirp4netns`).
  - No host-side `model_api_proxy` / `allowlist_proxy` with DNS/SSRF/IPv6/UDP/redirect/`CONNECT` controls is implemented yet.
  - **Result:** Zero live API calls were executed; all three candidates are blocked at the egress gate (`BLOCKED_EGRESS`) rather than weakened or run directly on the host.

---

## 2. Remediations Applied During Stage 1

1. **`internal/config/config.go` (`IsForbiddenEnvVar`):** Added `PYTHONPATH`, `NODE_OPTIONS`, `SSL_CERT_FILE`, `REQUESTS_CA_BUNDLE`, `X_API_KEY`, `COOKIE`, and `AUTH_HEADER` to block non-suffix auth and runtime-hijack env vars.
2. **`internal/redact/redact.go` (`secretPatterns`):** Added scrubbing for `x-api-key:` headers, JWTs (`eyJ...`), and URL userinfo (`https?://user:pass@`).
3. **`internal/isolation/isolation_test.go`:** Tightened `TestHostRealContainmentBwrapAndDocker` per-worker directory modes from `0o755` to `0o700` to match `workspace.Provisioner` and verified both `bwrap_none` and `oci_nonroot_container` pass on `COM-807` under `uid=0(root)`. (Note: `bwrap_none` intentionally does **not** `chown` dirs to `65534:65534` because `bwrap --uid 65534` maps container `65534` to invoking host UID `0`.)

---

## 3. Final Adversarial Checklist Results (`e5fba73e`)

| Check | Verdict | Evidence |
|---|---|---|
| **1. Unrestricted Host FS/Net Access** | **PASS** | `0` live API calls run; `--allow-live-api` defaults `false`; `bwrap_slirp4netns` fails closed (`isolation_verified: false`, `unattended_eligible: false`). |
| **2. Root Credentials / Ambient Env Isolation** | **PASS** | `EnvAllowlist` (`PATH`, `LANG`, `LC_ALL`, `TERM`), `IsForbiddenEnvVar`, `bwrap --clearenv --unshare-all --cap-drop ALL --uid 65534 --gid 65534`, selective RO mounts (never `/root`), and isolated `DiscoverSingle` env. |
| **3. Egress Bypass Resistance** | **PASS (Offline)** | `bwrap_none` isolates netns (`lo` only, no `/etc/resolv.conf`, blocks DNS/IPv6/UDP/redirects). `bwrap_slirp4netns` fails closed. |
| **4. Secrets in Logs / Fingerprints / Reports** | **PASS** | Zero tokens, keys, or credential file contents in `docs/operations/real-agent-stage-1/*.md` or `AssertNoSecretsInFingerprint`. |
| **5. Exit-0 Soft-Denial / Incomplete Task Gaps** | **OPEN (P1/P2)** | Top-level `turn.failed`/`error`/`is_error`/`permission_denials` work, but nested `data`/`part` denials (Copilot/OpenCode) and `agent_reported_success: false` on exit-0 T0 runs need hardening before live unattended runs. |
| **6. Profile Claims vs. Collected Evidence** | **PASS** | All 3 profiles report `UnattendedEligible: false`, `VerifiedUnattendedTiers: []`, `6` verified offline capabilities, `9-10` `not_tested`, `1` `not_supported` (`codex` model echo), and all `stage.*` task scores `UNKNOWN`. |

---

## 4. Open Security Findings Carried Forward

- **P0-1 (Live Gate):** Implement `bwrap_slirp4netns` (or UDS-bridged netns) + host-side `model_api_proxy` with DNS-on-host, IPv4/IPv6 SSRF filtering (`127.0.0.0/8`, RFC1918, CGNAT, `169.254.0.0/16`, `::1`, `fc00::/7`, `fe80::/10`), UDP/QUIC drop, redirect re-validation, and strict `CONNECT` allowlisting.
- **P0-2 (Auth):** Provision root-account (or dedicated operator) auth cleanly for `opencode` and `copilot` via official login flows (never copy credentials from another user).
- **P1-1 (Parser Hardening):** Inspect nested `data.*` (Copilot) and `part.state.*` (OpenCode) error/denial payloads and object-typed `error` fields in `parseGenericJSONL`.
- **P2-1 / P2-2:** Reconcile `AgentReportedSuccess: false` / missing terminal events on exit-0 T0 runs; add `ghs_`/`ghr_` to `redact.go` and `CREDENTIAL`/`PASS` to `isSensitiveKeyName`.

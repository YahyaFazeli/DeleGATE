# DeleGATE — Operator & User Guide (`v0.7.0`)

This guide covers safe installation, configuration, operation, backup/upgrade/rollback, observability, and incident triage for DeleGATE on Linux / WSL2 (`linux/amd64`).

> **Non-Root Principle:** Always run `delegate` as an unprivileged user (e.g., `uid=1000`). Do **not** run routine delegation as `root` and never mount `/var/run/docker.sock` inside worker environments.

---

## 1. Quick Start & Safe First-Run Workflow

### Build & Clean Install (from source, zero external dependencies)
```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ~/.local/bin/delegate ./cmd/delegate
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ~/.local/bin/mockworker ./cmd/mockworker
export PATH="$HOME/.local/bin:$PATH"
```

### Verify Safe Defaults & Onboard Mock Worker
```bash
delegate version
delegate config validate
delegate onboard run --agent mock --sandbox bwrap_none --model mock-v1 --effort medium --json
delegate profile show --agent mock --json
```

### Submit & Review a Bounded Task
```bash
delegate task create --repo /path/to/repo --spec task.json --json
delegate task status --task <task_id> --json
delegate task approve --task <task_id> --diff-hash <sha256> --approve-by human_tty
```

---

## 2. Configuration Reference (`config.Default()`)

| Setting | Default | Security Role |
|---|---|---|
| `default_tier` / `max_allowed_tier` | `T0_READ_ONLY` / `T1_WORKSPACE_WRITE` | Caps unattended execution below network (`T2`) and elevated (`T3`) tiers. |
| `isolation.provider` / `fail_closed` | `bwrap_none` / `true` | Refuses dispatch if namespace/sandbox probes (`B1`–`B5`) fail. |
| `worker.hermetic_extensions` | `true` | Suppresses untrusted repo `.git/hooks`, `.mcp.json`, and user configs. |
| `worker.spawning_allowed` | `false` | Disables nested worker spawning by default. |
| `quota.oauth_max_concurrent` | `2` | Conservative concurrency bound for consumer OAuth pools (`ADR-007`). |
| `selector.mode` | `rule_based_v1` | Deterministic rule selection; `enable_model_selector: false` and `allow_external_selector: false`. |
| `retention` | `90d` transcripts, `7d` worktrees, `30d` C1/C3 TTL | Bounded history with `Q-15` non-disclosing `AuditTombstone v1` purges. |

Repo-level `.delegate/config.json` may only **narrow** permissions or budgets; widening attempts are rejected fail-closed.

---

## 3. Security Model & Explicit Non-Goals

- **Defense-in-Depth Boundary:** Agent permission flags (`--sandbox`, `--ask-for-approval`) never replace external OS containment (`bwrap_none` or `oci_nonroot_container`).
- **Untrusted Inputs:** Repository files, `.mcp.json`, hooks, worker stdout/stderr, and worker `"done"` claims are untrusted; objective checks (`C12`) and `diff_hash`-bound human TTY approval gate integration.
- **Explicit Non-Goals (v1):** Native non-WSL2 Windows unattended isolation, shared mutable worker workspaces, automated `T3` approval, self-modifying policy skills, and mandatory external LLM routers.

---

## 4. Observability & Incident Runbooks

| Symptom / Code | Probable Cause | Triage & Recovery |
|---|---|---|
| **Adapter Drift / `STALE`** | Agent binary updated or model/effort/policy changed. | Run `delegate onboard drift --agent <id> --auto-rediagnose` and inspect `delegate profile show --stale-only`. |
| **`E_ISOLATION_UNAVAILABLE` / `E_ISOLATION_PROBE_FAILED`** | Missing `bwrap` userns, missing `slirp4netns` for `T2`, or rootful `dockerd` requested as `oci_rootless`. | Verify `bwrap --ro-bind / / /bin/true`; use `bwrap_none` for offline `uid=1000` work; keep `T2` disabled until `slirp4netns`/`pasta` is provisioned. |
| **`E_QUOTA_SATURATED` / `TERMINAL_RATE_LIMITED`** | Pool concurrency limit or provider cooldown active. | Inspect `delegate quota status --json`; wait for cooldown expiry; stale dead-PID leases reclaim automatically. |
| **Stuck Worker / Orphan Processes** | Worker hung or failed to exit on `SIGTERM`. | Orchestrator watchdogs escalate `SIGTERM` -> `SIGKILL` to `-PGID` cleanly; inspect `delegate status` and verify `/proc` cleanup. |
| **Corrupted State / Secret Exposure** | Unexpected host crash or sensitive string in artifact. | Inspect `events.jsonl` / `runs.json`; run `delegate audit purge --id <record_id> --category secret-purge` to sweep record & emit `AuditTombstone v1`. |

---

## 5. Backup, Upgrade, Rollback & Uninstall

- **Backup:** Archive binaries (`~/.local/bin/delegate`, `~/.local/bin/mockworker`) plus `$XDG_DATA_HOME/delegate` and `$XDG_STATE_HOME/delegate` (`tar -czf delegate-backup.tar.gz ...`).
- **Upgrade:** Replace binaries with newly built `CGO_ENABLED=0 go build -trimpath` artifacts and verify `delegate version` + `delegate profile show`. Drift checks automatically flag version changes.
- **Rollback:** Restore previous binaries and `$XDG_DATA_HOME/delegate` archive cleanly.
- **Uninstall:** Remove `~/.local/bin/delegate`, `~/.local/bin/mockworker`, `$XDG_DATA_HOME/delegate`, and `$XDG_STATE_HOME/delegate`.

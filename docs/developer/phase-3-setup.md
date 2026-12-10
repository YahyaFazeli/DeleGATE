# DeleGATE — Phase 3 Developer Setup, Safe Configuration & Troubleshooting

| | |
|---|---|
| **Applies To** | Phase 3 Execution Baseline (`0.3.0-phase3`, Go `>= 1.24`, zero external Go dependencies) |
| **Safe Example Config** | [delegate.safe-example.json](delegate.safe-example.json) |
| **Authoritative Specs** | [Deployment Model](../architecture/deployment-and-platform-model.md), [Reliability & Observability](../architecture/reliability-and-observability.md), [Security & Threat Model](../architecture/security-and-threat-model.md) |

---

## 1. Prerequisites & Build Commands

Run as a normal **non-root developer user** on Linux / WSL2 (never normalize running DeleGATE or workers as `root`):

- **Go toolchain:** `go >= 1.24` (verified with `go1.26.8 linux/amd64`)
- **Git:** `git >= 2.38` (verified with `git 2.53.0`)
- **Linter (optional / CI):** `golangci-lint` (verified with `v2.15.0`)
- **Isolation providers (choose one operational offline backend):**
  - `bwrap` (bubblewrap with user namespace support for `bwrap_none`), **or**
  - `docker` daemon reachable for `oci_nonroot_container` (rootful `dockerd` enforcing non-root container UID `65534:65534`, `--cap-drop=ALL`, `--security-opt=no-new-privileges`, `--read-only`, `--network=none`) or `oci_rootless` (true rootless Docker/Podman daemon) with a minimal local image (verified offline using `--pull=never` on `redis:7.2-alpine`)

Build binaries cleanly (zero network access required):

```bash
go build -o ./bin/delegate ./cmd/delegate
CGO_ENABLED=0 go build -o ./bin/mockworker ./cmd/mockworker
```

---

## 2. Supported vs. Unsupported Host & Runtime Combinations

| Runtime / Isolation Combination | Status in Phase 3 | Notes / Constraints |
|---|---|---|
| `direct_subprocess` + `bwrap_none` (`T0`/`T1`, `network_mode=none`) | **Supported (Verified)** | Tested root & non-root (`fazeli`, `uid=1000`) on `COM-807` WSL2 kernel `6.18.58.1`. |
| `direct_subprocess` + `oci_nonroot_container` (`docker`, `--network=none --read-only`) | **Supported (Verified offline)** | Verified with `redis:7.2-alpine` (`--pull=never`, `--cap-drop=ALL`, `--security-opt=no-new-privileges`, `--user 65534:65534`). Note: host `dockerd` on `COM-807` is rootful (`uid=0`); strict `oci_rootless` refuses fail-closed when daemon lacks `rootless` security option. |
| `bwrap_slirp4netns` / `network_mode=model_api_proxy` / `T2_WORKSPACE_NET` | **Unsupported / Fail-Closed** | `slirp4netns` and `pasta` are missing on host; dispatch refuses cleanly with `E_ISOLATION_UNAVAILABLE`. |
| `herdr_core` (`hc 0.1.23`) | **Contract-Tested via Shim** | CLI binary observed (`hc 0.1.23`); live `hc` daemon execution (`V-04`) remains unverified. |
| External LLM agents (`codex`, `claude`, `agy`, `copilot`, `opencode`) | **Live Runs Unverified** | Binary discovery (`--version` + SHA-256) and adapter spec/parser unit tests work; live API runs & `V-03` remain unverified. |
| Inside stripped nested containers (`sandbox`) | **Isolation Blocked (Fail-Closed)** | `bwrap` (`EPERM`), `unshare` (`ENOSYS`), and absent `docker.sock` cause fail-closed refusal (`TERMINAL_ISOLATION_FAILED`). |
| Native Windows (non-WSL2) / macOS | **Out of Scope / Experimental** | Per ratified `Q-09` (`Linux/WSL2` v1 target). |

---

## 3. Safe Configuration Defaults

See [delegate.safe-example.json](delegate.safe-example.json). Key security invariants enforced by `internal/config`:

- `default_tier = "T0_READ_ONLY"`, `max_allowed_tier = "T1_WORKSPACE_WRITE"`
- `isolation.fail_closed = true` (cannot be set `false`)
- `isolation.allowed_network_modes = ["none"]`
- `worker.hermetic_extensions = true`, `worker.spawning_allowed = false`
- `worker.excluded_secrets` always includes `[".env*", "**/.env*", "**/*.pem", "**/*.key"]`
- `env_allowlist` contains only safe baseline vars (`PATH`, `LANG`, `LC_ALL`, `TERM`); credential vars (`*_API_KEY`, `*_TOKEN`, `*_SECRET`, `LD_PRELOAD`, `BASH_ENV`, `GIT_SSH_COMMAND`, etc.) are strictly rejected.
- Optional repository `<repo>/.delegate/config.json` files must be regular non-symlink files and may **only narrow** `max_tier`, `max_wall_timeout_sec`, or `max_concurrent`.
- **Important warning (`D-04` / `I-2`):** Git worktrees isolate repository refs/files only. Never use `--sandbox none_supervised` (`--allow-supervised-unisolated-dev`) for unattended execution; `--unattended=true` rejects `none_supervised` and `--allow-unverified-mock` fail-closed.

---

## 4. Verification & CLI Usage Commands

Run formatting, static analysis, and unit/contract/integration suites:

```bash
gofmt -l cmd internal
go vet ./...
golangci-lint run ./...
go test -v -count=1 -race ./...
```

Run real `bwrap` and hardened Docker containment tests on a capable Linux/WSL2 host:

```bash
DELEGATE_RUN_HOST_ISOLATION_TESTS=1 go test -v -count=1 ./internal/isolation ./internal/orchestrator
```

Basic CLI commands:

```bash
./bin/delegate version
./bin/delegate config validate --config docs/developer/delegate.safe-example.json
./bin/delegate discover --config docs/developer/delegate.safe-example.json --json
./bin/delegate status --config <cfg> --repo-id <id> --json
./bin/delegate audit purge --config <cfg> --repo-id <id> --record <worker_or_task_id> --category secret-purge --json
```

---

## 5. Troubleshooting

- **`E_ISOLATION_UNAVAILABLE` (`bwrap namespace probe failed: Operation not permitted`):** You are inside a stripped container (`NoNewPrivs=1`, `CapEff=0`) or lack unprivileged userns; DeleGATE refuses to fall back to unsandboxed host execution.
- **`E_ISOLATION_UNAVAILABLE` (`slirp4netns` missing):** `bwrap_slirp4netns` requires `slirp4netns` or `pasta`. Use `bwrap_none` or `oci_nonroot_container` for offline validation (or configure rootless Docker/Podman for `oci_rootless`).
- **`docker` local image missing (`--pull=never`):** DeleGATE disables implicit image pulls in offline isolation; load or tag the configured `container_image` locally first.

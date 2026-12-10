# DeleGATE — Deployment and Platform Model

| | |
|---|---|
| **Purpose** | Local-first deployment topology, filesystem state layout (`Q-07`), OS/platform portability (`Q-09`/`A-08`), runtime paths (`AC-6`), and `IsolationProvider` host mapping (`Q-16`) |
| **Observed Environment Baseline** | Linux/WSL2 host target (`Linux 6.18.58.1-microsoft-standard-WSL2`, Ubuntu 26.04.1 LTS nested container inspected `2026-12-09`) |

---

## 1. Local-First Single-Node Deployment Topology

Consistent with Charter N5 & N9 ("Local-first comes first; multi-tenant/server deferred past Phase 8"), DeleGATE deploys as a **single-user local CLI & modular core library** with zero background web server, zero remote control plane, and zero telemetry phone-home.

```mermaid
flowchart TB
    subgraph Host["Developer Workstation (Linux / WSL2 Initial Target)"]
        CLI["delegate CLI Binary / Entrypoint"]
        SQLite[("SQLite WAL + JSONL Store<br/>$XDG_DATA_HOME/delegate/")]
        Repo["User Target Git Repo<br/>(Protected Working Tree Untouched)"]
        WT["Per-Worker Ephemeral Worktrees<br/>$XDG_STATE_HOME/delegate/worktrees/<worker_id>"]
        StateDirs["Per-Worker Hermetic Agent Homes & Temp<br/>$XDG_STATE_HOME/delegate/workers/<worker_id>/{home,tmp,cache}"]
        Proxy["Per-Run Host Egress & Credential Proxy<br/>(Unix Socket / 127.0.0.1 Ephemeral Port)"]

        subgraph RuntimeChoice["Selectable RuntimeAdapter (AC-6)"]
            Direct["DirectSubprocess<br/>(Headless Default)"]
            Herdr["HerdrCoreAdapter<br/>(Optional: hc 0.1.23 OpenRPC + OSC 7501)"]
        end

        subgraph SandboxHost["C6 IsolationProvider Envelope"]
            WorkerProc["Agent CLI Worker Process Tree"]
        end
    end

    CLI --> SQLite
    CLI -->|"Creates worktree from clean commit"| Repo
    CLI -->|"Maps R/W worktree + home/tmp/cache"| SandboxHost
    CLI --> Proxy
    CLI --> Direct
    CLI --> Herdr
    Direct --> SandboxHost
    Herdr --> SandboxHost
    WorkerProc -->|"Scoped Model API only"| Proxy
```

---

## 2. Filesystem & Project State Layout (`Q-07`, `D-02`)

To honor **Charter §11** ("No personal or environment-specific data in the repository") and **Charter §12.7** ("Never mutate global agent or repo config silently"), DeleGATE separates **versioned shared intent** from **local runtime state**:

| Data Category | Storage Location (`Proposed Q-07`) | Git Committed? | Notes |
|---|---|---|---|
| **Policies, User Pins, Auth Profiles** | `$XDG_CONFIG_HOME/delegate/config.yaml` (`~/.config/delegate/`) | No | Authoritative host policy & concurrency caps. |
| **Capability Registry, SQLite DB, Run/Decision JSONL, Artifacts, Tombstones** | `$XDG_DATA_HOME/delegate/` (`~/.local/share/delegate/`) partitioned by `repo_id` hash | No | High-volume records (`D-02`), zero target-repo clutter, safe across `git clean` and branch switches. |
| **Ephemeral Worktrees, Worker Homes (`CODEX_HOME`, `CLAUDE_CONFIG_DIR`, etc.), Temp/Caches** | `$XDG_STATE_HOME/delegate/runs/<worker_id>/` (or `/tmp/delegate-<uid>/<worker_id>`) | No | Mounted inside worker `IsolationEnvelope`; reaped on completion or retention expiry. |
| **Project-Scoped Diagnostic Suites & Non-Secret Policies** | `<repo>/.delegate/` (Optional, git-tracked YAML/JSON only) | Optional | Subject to **Untrusted-Repo Gate**: `.delegate/` files in arbitrary repos CANNOT raise permission tier, add MCP servers, or override user pins (`Reliability §7`). |

> **Why not `.delegate/` inside target repo for run records?** Target repos are frequently checked out at different revisions, cleaned (`git clean -fd`), or opened untrusted. Putting worktrees, SQLite databases, or transcripts inside the working tree risks secret leakage into commits (`R-08`) and `.git` lock interference.

---

## 3. Platform Support Matrix & Honest Capabilities (`Q-09`, `A-08`)

DeleGATE uses portable interfaces (`RuntimeAdapter`, `IsolationProvider`) while explicitly refusing to fake cross-OS security equivalence (`I-12`):

| Platform | Target Status (`Proposed Q-09`) | Process & Terminal Control (`RuntimeAdapter`) | Enforced Sandbox Options (`IsolationProvider`) | Known Blockers / Evidence |
|---|---|---|---|---|
| **Linux / WSL2 (x86_64/arm64)** | **Primary v1 Target** (`A-08`) | `DirectSubprocess` (`setsid`/cgroups) + `HerdrCoreAdapter` (`hc` OpenRPC/OSC 7501) | **Option 1:** Rootless OCI container (`docker`/`podman --network=none --read-only`)<br/>**Option 2:** `bwrap` + `slirp4netns` egress proxy | On this container (`Linux 6.18.58.1-microsoft-standard-WSL2`), `docker 29.10.1` is present while `bwrap 0.11.1` failed (`Operation not permitted` creating userns, `EV-10`). **Needs `V-01`/`V-02` on primary WSL2 host (`C1`).** |
| **macOS** | **Deferred / Best-Effort Experimental (`Q-09`)** | `DirectSubprocess` (`setsid`/process group) + `Herdr` (if installed) | Seatbelt (`sandbox-exec`, deprecated by Apple) or Docker Desktop / Lima VM | Untested in Phase 1; Seatbelt profiles brittle across macOS upgrades. Unattended T0/T1 blocked unless external VM/container passes startup canary `B1`–`B5`. |
| **Native Windows (non-WSL2)** | **Out of Scope for Unattended v1 (`Q-09`)** | Win32 Job Objects + ConPTY | No verified lightweight equivalent; Claude Code unsandboxed (`EV-06`), Gemini CLI `icacls` side effects, `cp1252` pipe bugs | **Recommend WSL2 as mandatory runtime on Windows** for unattended T0/T1 until/unless Win32 container isolation is verified in future phase. |

---

## 4. Runtime Adapter Hosting Modes (`AC-6`, `D-01`)

| Runtime Adapter | Intended Use (`D-01`) | Capabilities | Isolation Interaction | Phase 1 Status & Limits |
|---|---|---|---|---|
| **`DirectSubprocess`** | **Default for Diagnostics & Unattended T0/T1** | Zero daemon dependency; direct pipe/NDJSON streaming; clean `pgid`/cgroup reap | Spawns the wrapped `IsolationProvider` command directly (`docker run` / `bwrap`) | Simplest, lowest latency, works in containers where `hc` config dir is absent. |
| **`HerdrCoreAdapter` (`hc 0.1.23`)** | **Optional Supervised Interactive & Durable Pane Runtime (`AC-6`)** | Durable PTY sessions, human attach/observe, OpenRPC + OSC 7501 structured state notifications (`EV-11`) | `hc` hosts the command **inside** `IsolationProvider`; `hc` itself is **never** treated as a sandbox | Requires writable config dir (`hc ls` blocked on RO `/root/.config`); `hc exec` caps synchronous runs at `600s` (`V-04` must validate `hc run --bg` + `hc wait`). |
| **`ContainerExecAdapter`** *(Optional alias via IsolationProvider)* | Unified when `IsolationProvider` manages container lifecycle | `docker/podman create` -> `start` -> `logs -f` -> `stop/rm` | Built-in container PID/mount/net isolation | Cleanest cross-host boundary if `V-01` shows host `bwrap` limitations on WSL2. |

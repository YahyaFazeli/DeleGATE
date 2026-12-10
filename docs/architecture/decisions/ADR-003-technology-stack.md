# ADR-003: Core Implementation Technology Stack (`D-08`)

| | |
|---|---|
| **Status** | **Accepted** (Ratified by Product Owner `2026-12-09` approving Primary Recommendation: **Go `>= 1.24`**; observed host `Go 1.26.8`) |
| **Maps To** | `D-08`, `Q-09`, `A-08` |
| **Selection Criteria (`decision-register.md`)** | Process & terminal control (Linux/WSL2, future macOS), ease of contribution, single-binary vs package distribution, JSON Schema/validation tooling, testability of deterministic core, minimal dependency footprint |
| **Observed Local Toolchains (`2026-12-09`)** | `Go 1.26.8`, `Python 3.14.4`, `Node v22.22.1`, `Git 2.53.0`, `Docker 29.10.1` |

---

## Context

The repository currently contains zero implementation code (`README.md`, `LICENSE`, `docs/` only). Phase 2 prompt rules explicitly forbid silently choosing a language/runtime stack without Product-Owner approval. Phase 1 narrowed candidate stacks cleanly to **Go**, **Python (typed CLI)**, or **Rust** (`phase-1-decision-register-proposal.md` §2 `D-08`).

## Alternatives Evaluated Against Charter Criteria

| Criterion | Option 1: **Go (Recommended Primary)** | Option 2: **Python 3.12+ (Typed Core + Optional Binary Packaging)** | Option 3: **Rust** |
|---|---|---|---|
| **Distribution & Zero Env Setup** | **Single static binary** (trivial install on Linux/WSL2/CI; zero virtualenv drift) | Requires Python 3.12+ / `uv` / `pipx` or PyInstaller packaging | Single static binary (excellent) |
| **Process, Signal, PGID & PTY Control** | **Native stdlib (`os/exec`, `syscall.SysProcAttr`, `Setpgid`, cgroups, Unix sockets)** + lightweight concurrency (`goroutines`) | Good stdlib (`subprocess`, `pty`), weaker native static concurrency & binary packaging | Strongest low-level control (`nix`/`portable-pty`), higher compile/dev friction |
| **Minimal Dependency Footprint (`Charter §12.6`)** | SQLite (`modernc.org/sqlite` pure Go or CGo), JSON/YAML stdlib/minimal libs; low transitive bloat | Rich ecosystem (`jsonschema`, `sqlite3` in stdlib!), very fast adapter prototyping (`claude-delegate-skill` proof) | Heavy `Cargo.lock` dependency graph (high license-audit overhead `R-13`) |
| **Contributor Velocity & Diagnostics (`R-14`)** | High readability, strict static types, fast builds; JSON Schema validation libraries available | Highest scripting/YAML/stats speed (`wilson`/intervals), weaker type safety without strict `mypy`/`pyright` | Highest learning curve for contributors writing thin agent adapters |
| **HTTP/Unix Credential Proxy (`T0–T2`)** | **Built-in high-performance stdlib `net/http` + `net.Listen("unix", ...)`** | `asyncio`/`http.server` viable but heavier overhead per worker | Strong (`hyper`), high boilerplate |

## Recommendation (Proposed — Awaiting PO Decision)

- **Primary Recommendation:** **Go (`>= 1.24`, host has `Go 1.26.8`)** for the DeleGATE CLI and deterministic core, optionally delegating heavy Phase 4/6 statistical notebooks/plots (if needed later) to standalone read-only scripts consuming the open SQLite/JSONL exports (`D-02`).
  - *Why Go wins slightly over Python:* Single zero-dependency binary distribution (`delegate`), native `PGID`/Unix-socket/host-credential-proxy concurrency with zero GIL/venv issues inside user shells and CI, and strong static interface contracts (`AgentAdapter`, `RuntimeAdapter`, `IsolationProvider`).
- **Co-Viable Alternative:** **Python (`>= 3.12`, host has `Python 3.14.4`)** if the Product Owner prioritizes maximum rapid adapter hacking (`claude-delegate-skill` style) and Phase 4 statistical library ergonomics (`scipy`/`numpy`) over single-binary distribution.

## Consequences & Revisit Trigger

- **Ratification Record (`2026-12-09`):** Product Owner ratified `ADR-001`–`ADR-007`, adopting `ADR-003`'s Primary Recommendation (**Go `>= 1.24`**, `go1.26.8 linux/amd64` verified on host) for `D-08`.
- **Previously:** Phase 3 (`02-phase-3-execution-baseline.md`) was gated on ratifying `D-08`.
- All Phase 2 contracts (`docs/contracts/`) remain **100% language-neutral JSON/JSON Schema specifications** so neither choice requires contract rewrites.

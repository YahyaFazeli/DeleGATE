# DeleGATE — Stage 1: Existing Agent Enablement & Live Diagnostics Plan

**Created:** 2026-12-10  
**Target Host:** Linux / WSL2 (`linux/amd64`, `6.18.58.1-microsoft-standard-WSL2`)  
**Execution Identity:** `uid=0(root)` explicitly authorized by Product Owner for Stage 1 only (no non-root validation workstream; no credential copying from other users; worker isolation must remain enforced).

---

## 1. Objectives & Scope

Qualify the three installed coding-agent CLIs in DeleGATE without weakening security, policy, or evidence-freshness controls:
1. `codex` (`/usr/local/bin/codex`) — OpenAI Codex CLI
2. `copilot` (`/usr/local/bin/copilot`) — GitHub Copilot CLI
3. `opencode` (`/usr/local/bin/opencode`) — OpenCode CLI

Out of scope:
- Installing `claude` or `agy` (Stage 2).
- Cross-agent comparative coding benchmarks (Stage 3 / Phase 6).
- Staging, committing, tagging, pushing, or modifying `README.md`.
- Exceeding **USD 3.00** aggregate live API spend or **2** live requests per candidate (1 primary + max 1 retry).

---

## 2. Ordered Workstreams & Dependencies

| Workstream | Description | Dependencies | Gate / Stop Condition |
|---|---|---|---|
| **WS-0** | Confirm repo root, git status, binary/env baseline, CLI opt-in flags | None | Pre-existing `M README.md` preserved untouched |
| **WS-1** | Candidate discovery & provenance (`codex`, `copilot`, `opencode`) via 3 read-only subagents | WS-0 | Exact binary path, version, package origin, `--help`, official docs compared |
| **WS-2** | Root-account authentication readiness (`auth status` / safe CLI check only, zero secret reads/dumps) | WS-1 | Auth status per candidate recorded without exposing secrets |
| **WS-3** | Connected-egress prerequisite & isolation (`bwrap_slirp4netns`, `slirp4netns`/`pasta`, `model_api_proxy`/`allowlist_proxy` in `internal/isolation/`) | WS-0 | Must verify fail-closed allowlist egress + negative tests; if unimplemented/unavailable, live calls are `BLOCKED_EGRESS` |
| **WS-4** | Adapter & diagnostic integration (`internal/agent/agent.go`, `internal/diagnostics/`, `internal/config/`) | WS-1, WS-3 | Narrow contract-compatible fixes only if needed; regression tests added |
| **WS-5** | Offline diagnostics for all 3 candidates (`delegate onboard run` / `delegate diag run` with `--allow-live-api=false`) | WS-4 | Profiles/evidence updated in DeleGATE store; `UNKNOWN` preserved for live capabilities |
| **WS-6** | Bounded live diagnostics (sequential: `codex` -> `copilot` -> `opencode`, max 1+1 retry each, <= $3.00 total) | WS-2, WS-3, WS-5, Pre-Live Security Review | Only run for candidates with auth + verified egress + budget + security sign-off |
| **WS-7** | Operational capability profile & evidence review (all 15 operational dimensions, `T0/T1/T2` unattended eligibility) | WS-5, WS-6 | No `not_supported` / `not_tested` conflation; task quality stays `UNKNOWN` |
| **WS-8** | Final adversarial security review & consolidated report | WS-7 | Independent security reviewer inspects logs, profiles, fingerprints, egress, and claims |

---

## 3. Risks & Mitigations

1. **Connected-Egress Gap (`bwrap_slirp4netns` / `model_api_proxy`):** Currently `slirp4netns` and `pasta` are absent on host, and `internal/isolation/bwrap.go` (`Create`) rejects `NetworkMode != NetworkNone`. Installing `slirp4netns` from signed Ubuntu `resolute/universe` + implementing a fail-closed host egress proxy or documenting exact `BLOCKED_EGRESS` boundary is a hard gate before any live call.
2. **Root Identity Leakage:** Running as `uid=0(root)` risks credential inheritance if `env` or `$HOME` is exposed. Mitigated by `bwrap_none` (`--clearenv --uid 65534 --gid 65534`) and DeleGATE's `EnvAllowlist` + `IsForbiddenEnvVar`.
3. **Adapter Flag Drift:** Installed CLI flags (`codex`, `copilot`, `opencode`) may differ from `internal/agent/agent.go` assumptions. WS-1 investigators will verify exact `--help` flags against `agent.go`.
4. **Budget / Quota Overrun:** Live calls run strictly sequentially with lowest-cost models and hard stop at USD 3.00 aggregate.

---

## 4. Acceptance Criteria

- All 3 candidates inspected at exact installed versions with provenance and root-auth status.
- Offline diagnostics executed via `delegate` CLI/engine for all 3 candidates.
- Egress prerequisite evaluated and negative-tested if enabled; otherwise live calls cleanly marked `BLOCKED_EGRESS`.
- Pre-live and post-execution security reviews documented in `security-review.md`.
- Consolidated report `stage-1-existing-agents-report.md` and per-agent reports completed with exact command outputs, exit codes, and `CONDITIONAL PASS` / `PASS` / `BLOCKED` verdict.

# Stage 1 Task Ledger

| ID | Workstream | Task | Status | Evidence / Artifact |
|---|---|---|---|---|
| T0.1 | WS-0 | Confirm repo root, git status, `id`, `HOME`, `PATH`, kernel, Go, tool paths | DONE | `work-log.md` |
| T0.2 | WS-0 | Inspect `phase-8-release-readiness.md`, `contracts/03,06,08`, `isolation/`, `agent/`, `diag_cmds.go` | DONE | `work-log.md` |
| T1.1 | WS-1 | Read-only Codex CLI investigation (binary, version, provenance, `--help`, docs, `agent.go`) | DONE | `codex.md` (`0ddb5154`) |
| T1.2 | WS-1 | Read-only Copilot CLI investigation (binary, version, provenance, `--help`, docs, `agent.go`) | DONE | `copilot.md` (`1d98c165`) |
| T1.3 | WS-1 | Read-only OpenCode CLI investigation (binary, version, provenance, `--help`, docs, `agent.go`) | DONE | `opencode.md` (`1a979070`) |
| T2.1 | WS-2 | Check root-account auth readiness for `codex`, `copilot`, `opencode` (status only, no secrets) | DONE | `stage-1-existing-agents-report.md` |
| T3.1 | WS-3 | Assess `slirp4netns`/`passt` availability & `internal/isolation` T2/proxy implementation status | DONE | `security-review.md`, `stage-1-existing-agents-report.md` |
| T3.2 | WS-3 | Security reviewer pre-live inspection of isolation, credential, and egress path | DONE | `security-review.md` (`d8c3a082`) |
| T4.1 | WS-4 | Verify/fix minimal adapter flags, `IsForbiddenEnvVar`, `redact`, `0o700` test & run `-race`/lint | DONE | `internal/agent/`, `internal/config/`, `internal/redact/`, `internal/isolation/` |
| T5.1 | WS-5 | Run offline diagnostics via `delegate onboard run` (`bwrap_none`) for `codex`, `copilot`, `opencode` | DONE | `codex.md`, `copilot.md`, `opencode.md` |
| T6.1 | WS-6 | Bounded sequential live diagnostics | BLOCKED | `BLOCKED_EGRESS` (0 calls, $0.00 spend) |
| T7.1 | WS-7 | Review resulting capability profiles & evidence freshness across all 15 capabilities | DONE | `stage-1-existing-agents-report.md` |
| T8.1 | WS-8 | Final adversarial security review & consolidated Stage 1 report | DONE | `security-review.md` (`e5fba73e`), `stage-1-existing-agents-report.md` |

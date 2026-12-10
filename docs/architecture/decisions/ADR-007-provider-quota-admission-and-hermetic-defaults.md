# ADR-007: Per-Provider Quota Admission Guard & Hermetic Defaults

| | |
|---|---|
| **Status** | **Accepted** (Ratified by Product Owner `2026-12-09`; safe default `max_concurrent_workers=2` for `oauth_subscription` & hermetic non-recursive defaults active; external paid calls opt-in only) |
| **Maps To** | `Q-05`, `A-05`, `R-04`, `R-07`, `AC-4`, `Candidate Decisions 2 & 3` |
| **Phase 1 Evidence** | `EV-04`, `EV-06`, `EV-08`, `EV-12`, `EV-13` |

---

## Context

Phase 1 surfaced three operational realities that cross agent adapters:
1. Consumer subscriptions (`Claude`, `Codex`, `Antigravity`, `Copilot`, `Gemini`) pool allowances across 5-hour/weekly/daily human windows; spawning only 4–5 parallel workers already triggered HTTP 429 limits in reported Codex usage (`EV-12`, `EV-13`), and Anthropic forbids OAuth token extraction in third-party harnesses (`CLAUDE_CODE_OAUTH_TOKEN` restricted to native unmodified CLI / personal CI).
2. `claude -p` executes repo `.mcp.json` and hooks unless `--bare` is passed, and untrusted workers may spawn uncounted sub-swarms (`agy /swarm`, `claude` teams) bypassing concurrency & budget controls (`EV-06`, Phase 1 Register Proposal §6).
3. Treating HTTP 429s as generic agent failure corrupts task capability statistics.

## Decision (Proposed)

1. **Per-Provider `QuotaPool` Admission Control:**
   - Bound concurrent leases per `(provider_id, account_id)` inside `C13` prior to worktree/sandbox startup.
   - Safe default `max_concurrent_workers`: **`2`** for `oauth_subscription` pools until `V-05` measures empirical 429 ceilings; configurable higher (e.g., **`4–8`**) for `api_key` pools behind the host credential proxy.
   - Classify HTTP 429 / quota exhaustion explicitly as **`TERMINAL_RATE_LIMITED`**, triggering exponential pool cooldown without penalizing capability quality scores.
   - **Strict Credential Rule (`Charter N8`):** Never extract, scrape, pool, or proxy consumer OAuth tokens across users or third-party endpoints (`EV-12`, `EV-13`). Unmodified CLI invocation uses native user auth or user-configured API keys via host-side proxy.
2. **Hermetic & Non-Recursion Unattended Defaults:**
   - All unattended T0/T1 dispatches inject adapter hermetic flags by default (`hermetic_extensions = true`: Claude `--bare --strict-mcp-config`, Codex `--ignore-rules --ignore-user-config`, OpenCode `--standalone`, isolated per-worker `HOME`/`CODEX_HOME`/`CLAUDE_CONFIG_DIR`/`GEMINI_CLI_HOME`, and git `core.hooksPath=/dev/null`).
   - Nested sub-agent spawning defaults to disabled (`spawning_allowed = false`) unless explicitly authorized by task policy so concurrency & isolation stay 100% governed by DeleGATE.

## Alternatives Considered

- **Uncapped Parallel Spawning (Rejected):** Guarantees 429 storms on pooled subscriptions and quota waste (`EV-13`).
- **Auto-Enable Repo Hooks/MCPs for Convenience (Rejected):** Immediate RCE/secret exfiltration vector on untrusted repos (`EV-06`, `TH-04`).

## Consequences & Risks

- **Requires PO Decision (`Blocker C3`):** Product Owner must confirm whether Phase 3–4 unattended concurrency should require **API keys (`ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY`)** or accept consumer subscription throttling at low concurrency (`max=2`, `V-05`).
- **Revisit Trigger:** `V-05` concurrency burst measurements and any provider ToS updates.

# DeleGATE — Phase 7 Agent Onboarding & History-Based Learning Guide

This guide documents DeleGATE's repeatable Phase 7 onboarding workflow (`internal/onboarding`), D-07 Skill proposal governance, human activation gates, drift monitoring, and Charter §10.3 Stage 1–2 learning reports.

---

## 1. Staged Onboarding Workflow (`delegate onboard run`)

1. **Discovery (`DiscoverAndInspect`):** Locates the target binary, computes SHA-256 digest, and runs `--version` + `--help` inside a stripped temporary `HOME` (`3s` timeout). Never executes vendor install scripts or reads host credentials. Unsupported or malformed CLIs preserve `unknown` fields and set `unsupported_or_malformed_cli: true`.
2. **Risk Classification (`ClassifyRisk`):** Classifies auth model, network posture, extension/hook loading, default permissions, sandbox behavior, credential inheritance, provider quota uncertainty, and OS platform support.
3. **Adapter Conformance (`AssessConformance`):** Checks `agent.Resolve(agent_id)`. If no Go adapter exists, generates a non-executable `AdapterProposal` (`approved: false`, `auto_generated_code: false`) with manual implementation steps instead of synthesizing production code.
4. **Safe Smoke Diagnostics:** Runs deterministic Phase 4 diagnostics (`diagnostics.Engine.RunDiagnostics`) inside enforced `bwrap_none` or `oci_nonroot_container` isolation. Live external API calls remain disabled (`--allow-live-api=false` by default). Capabilities requiring auth or external network stay `UNKNOWN`.
5. **Capability Profile Creation:** Persists a fingerprinted `CapabilityProfile` preserving unknowns, contradictions, and TTL expiry (`30d` C1/C3, `90d` C2).
6. **Optional Benchmark Suite (`--with-benchmark`):** Runs Phase 6 calibration tasks cleanly inside sealed workspaces; task quality (`C2_task_quality`) never substitutes for or refreshes `C1`/`C3` security evidence.
7. **Proposal-Only Skill Generation (`GenerateSkillProposal`):** Emits a `D-07` Markdown proposal strictly separated into:
   - Agent-specific operational guidance (bound to exact `agent_id`, `version`, `fingerprint_id`, and `delegate profile show`)
   - General DeleGATE delegation protocol (`Protocol v0` / `D-09`)
   - Runtime & isolation posture (`ADR-002` / `Contract 06`)
   Every generated proposal starts `status: "PROPOSED"`, `active: false`, and must pass `ValidateSkillProposal` security guardrails.
8. **Human Review & Activation (`delegate onboard approve`):** Explicit human review (`--approve-by human_tty`) is required before activating a Skill proposal, registering an adapter, enabling unattended dispatch, allowing network access, or changing permission profiles. Automated/LLM reviewers (`auto`, `llm_session`, `agent`) are refused fail-closed (`E_POLICY_WIDENING_DENIED`).
9. **Drift Monitoring & Targeted Re-Diagnostics (`delegate onboard drift`):** Detects fingerprint dimension drift and C1/C3 TTL expiry, maps affected capabilities to exact check IDs via `DimensionInvalidationMatrix`, and optionally executes targeted re-diagnostics (`--auto-rediagnose`) while preserving history.

---

## 2. Example Operator CLI Workflow

```bash
# 1. Onboard mock agent with bwrap_none isolation + Phase 6 calibration
delegate onboard run --agent mock --sandbox bwrap_none --model mock-v1 --effort medium --with-benchmark --json

# 2. Verify repeat onboarding is idempotent
delegate onboard run --agent mock --sandbox bwrap_none --model mock-v1 --effort medium --with-benchmark --json
delegate onboard diff --agent mock

# 3. Review and activate generated Skill proposal (human reviewer required)
delegate onboard approve --agent mock --proposal <proposal_id> --action activate_skill --approve-by human_tty --rationale "reviewed guidance"

# 4. Monitor drift after effort/version change and trigger targeted re-diagnostic
delegate onboard drift --agent mock --sandbox bwrap_none --model mock-v1 --effort high --auto-rediagnose

# 5. Inspect §10.3 Stage 1–2 learning history report
delegate learn report --repo . --json
```

---

## 3. Charter §10.3 Stage 1–2 Learning Rules

- **Stage 1 (Reporting):** Aggregates real persisted `RunRecord` outcomes by `(agent_id, fingerprint_id, stage)` with `PassRate`, Wilson 95% CI, mean latency, and known USD totals (`unknown` preserved).
- **Stage 2 (Suggestions):** Emits read-only `LearningSuggestion` records (`small_sample_caution`, `exploration_needed`, `version_regression_check`, `rediagnostic_required`) with supporting evidence IDs. `requires_human_review` is always `true` and `policy_mutation_allowed` is always `false`.

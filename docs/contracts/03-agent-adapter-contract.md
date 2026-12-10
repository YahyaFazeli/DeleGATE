# Contract 03: Agent Adapter Capabilities & Invocation Contract

- **`schema_version`:** `"delegate.agent_capabilities.v1"`, `"delegate.agent_invocation.v1"`, `"delegate.agent_parsed_outcome.v1"`
- **Owner:** `AgentAdapter Registry (C4)` — Pure invocation builder & parser (ZERO process spawning, ZERO worktree logic)

---

## 1. Specification: `AgentAdapterCapabilities v1` (Self-Description Metadata)

Declared by each compiled/registered adapter and checked against observed `CapabilityProfile` in `C8`:

| Field | Req? | Type | Description |
|---|---|---|---|
| `schema_version` | Req | `string` | `"delegate.agent_capabilities.v1"` |
| `agent_id` | Req | `string` | Canonical slug (`"claude"`, `"codex"`, `"agy"`, `"copilot"`, `"gemini"`, `"opencode"`) |
| `adapter_version` | Req | `string` | Adapter SemVer (changes trigger fingerprint invalidation check) |
| `min_cli_version` / `max_tested_cli_version` | Req | `string` | Supported upstream CLI SemVer bounds (`R-01`) |
| `supported_modes` | Req | `array<enum>` | `["headless", "interactive"]` |
| `structured_output_format` | Req | `enum` | `"json"` \| `"jsonl"` \| `"ndjson"` \| `"text_fallback"` |
| `native_sandbox_claims` | Req | `object` | Honest declaration of native limits (e.g., `covers_builtin_edits`, `covers_network`, `fails_open_risk`, `covers_host_reads`) |
| `hermetic_isolation_strategy` | Req | `object` | `{state_dir_env_var, disable_repo_hooks_flags[], disable_user_config_flags[], strict_mcp_flags[]}` |
| `supports_explicit_session_resume` | Req | `bool` | Whether vendor exposes explicit session ID flag (never `--last`) |
| `supports_effort_control` | Req | `enum` | `"cli_flag"` \| `"config_only"` \| `"unsupported"` |
| `model_observability` | Req | `enum` | `"always_in_init"` \| `"override_only"` \| `"omitted_in_headless"` (`Q-04`) |
| `exit_zero_soft_denial_risk` | Req | `bool` | `true` for `agy` & others where unapproved tools soft-deny with exit 0 (`EV-07`) |

---

## 2. Specification: `AgentInvocationSpec v1` (Adapter Build Output)

Produced by `AgentAdapter.build_invocation(ImmutableExecutionContext, PromptPayload)` -> passed to `C6` (wrapping) -> `C5`:

### Required Fields
| Field | Type | Description |
|---|---|---|
| `schema_version` | `string` | `"delegate.agent_invocation.v1"` |
| `argv` | `array<string>` | Exact argument vector (**zero shell interpolation**, `argv[0]` is verified binary path/name) |
| `stdin_payload` | `string \| null` | Stdin bytes if CLI reads prompt/schema cleanly from stdin (avoids CLI length limits & ps-arg exposure) |
| `env_overrides` | `map<string, string>` | Strictly scoped hermetic env overrides (`CODEX_HOME`, `TMPDIR`, etc.) — **no raw credentials** |
| `env_allowlist_passthru` | `array<string>` | Minimal OS/proxy vars allowed (`PATH`, `TERM`, `LANG`, proxy vars) |
| `required_rw_paths` | `array<string>` | Subset of `worker_home_dir`, `worker_tmp_dir`, `worker_cache_dir`, `workspace_path` needed inside envelope |
| `expected_output_parser` | `string` | Identifier for deterministic streaming parser |

---

## 3. Specification: `ParsedAgentOutcome v1` (Adapter Parse Output)

Produced by `AgentAdapter.parse_outcome(raw_exit_code, raw_stdout_bytes, raw_stderr_bytes)`:

### Required Fields
| Field | Type | Constraints |
|---|---|---|
| `schema_version` | `string` | `"delegate.agent_parsed_outcome.v1"` |
| `parsed_ok` | `bool` | `false` if structured JSON/JSONL malformed (`E_PROTOCOL_CORRUPTION`) |
| `observed_session_id` | `string \| "unknown"` | Captured explicit vendor session/thread ID (`EV-05`/`EV-06`) |
| `observed_resolved_model` | `string \| "unknown"` | Exact resolved model emitted by agent, or `"unknown"` (`I-6`) |
| `observed_effort_signal` | `string \| "unknown"` | Echoed reasoning/effort level if emitted, else `"unknown"` |
| `denials_detected` | `array<DenialItem>` | Normalized permission/tool denials (`permission_denials`, `denied_actions`, `turn.failed`) |
| `rate_limit_detected` | `bool` | `true` if HTTP 429 / quota message parsed cleanly |
| `raw_claims` | `AgentClaims` | Strictly labeled **UNTRUSTED** (`agent_reported_success`, `claimed_files[]`, `summary_text`) |
| `usage` | `UsageSnapshot` | `{input_tokens, output_tokens, cached_tokens, usd_amount, source: "reported"\|"estimated"\|"unknown"}` |

---

## 4. Validation, Error Behavior & Untrusted Boundary

- Adapter **refuses** building invocation (`E_UNSUPPORTED_MODE` / `E_ADAPTER_CONSTRAINT`) if `explicit_resume_session_id` is requested for an adapter without explicit ID resume, or if `hermetic_extensions == true` on an adapter lacking isolation suppression until wrapped in `C6`.
- **Never Trust From Agent:** `raw_claims.agent_reported_success` MUST NEVER determine task success; `denials_detected.length > 0` forces `TERMINAL_BLOCKED_DENIED` even when `raw_exit_code == 0` (`EV-07`).

---

## 5. Synthetic Examples (Codex & Antigravity Patterns)

### Example A: `Codex` Invocation Spec (Phase 1 observed flags: `codex-cli 0.174.0`)
```json
{
  "schema_version": "delegate.agent_invocation.v1",
  "argv": [
    "codex", "exec", "--json", "--ephemeral",
    "--ignore-rules", "--ignore-user-config",
    "-m", "gpt-synthetic-codex",
    "-c", "model_reasoning_effort=medium",
    "--sandbox", "workspace-write",
    "-"
  ],
  "stdin_payload": "[DELEGATE PROTOCOL v0] ...",
  "env_overrides": {
    "CODEX_HOME": "/run/delegate/w_01/home",
    "TMPDIR": "/run/delegate/w_01/tmp",
    "XDG_CACHE_HOME": "/run/delegate/w_01/cache"
  },
  "env_allowlist_passthru": ["PATH", "LANG", "HTTPS_PROXY", "HTTP_PROXY"],
  "required_rw_paths": ["/work/wt_01JH1A3W...", "/run/delegate/w_01/home", "/run/delegate/w_01/tmp", "/run/delegate/w_01/cache"],
  "expected_output_parser": "codex_exec_jsonl_v1"
}
```

### Example B: `Antigravity (agy)` Soft-Denial Trap Parsed Outcome (`exit_code: 0`)
```json
{
  "schema_version": "delegate.agent_parsed_outcome.v1",
  "parsed_ok": true,
  "observed_session_id": "conv_syn_987654",
  "observed_resolved_model": "unknown",
  "observed_effort_signal": "medium",
  "denials_detected": [
    {
      "tool": "shell_exec",
      "reason": "Permission denied in current sandbox policy",
      "raw_code": "TOOL_DENIED"
    }
  ],
  "rate_limit_detected": false,
  "raw_claims": {
    "agent_reported_success": false,
    "claimed_files": [],
    "summary_text": "Unable to run tests because tool execution was blocked."
  },
  "usage": {
    "input_tokens": 1420,
    "output_tokens": 310,
    "cached_tokens": "unknown",
    "usd_amount": "unknown",
    "source": "reported"
  }
}
```
*(Because `denials_detected` is non-empty, Orchestrator `C2` classifies this `exit_code == 0` run as `TERMINAL_BLOCKED_DENIED`, never `TERMINAL_SUCCEEDED`.)*

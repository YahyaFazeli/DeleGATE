# Mistral Vibe CLI — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | Mistral Vibe CLI |
| Vendor | Mistral AI |
| Executable name | `vibe` |
| Installed version | `3.2.1` |
| Executable path | `/home/z/.local/bin/vibe` |
| Official website | https://mistral.ai/products/vibe |
| Official documentation | https://github.com/mistralai/mistral-vibe (README and repository docs) |
| Source repository | https://github.com/mistralai/mistral-vibe |
| Package / distribution channel | PyPI: mistral-vibe@3.2.1 (installed via uv tool) |
| Runtime requirement | Python ≥ 3.12 required (GIL-enabled build); upstream recommends 3.14 — uv installed a managed CPython 3.14 |
| Identity verification | `vibe --version` → `vibe 3.2.1` |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- Official installer (macOS/Linux): `curl -LsSf https://mistral.ai/vibe/install.sh | bash`
- Via uv (documented for any platform): `uv tool install --python 3.14 mistral-vibe`

### Method used in this environment
```bash
uv tool install --python 3.14 mistral-vibe
```
- Source: PyPI package `mistral-vibe` through the official `uv` tool installer (uv 0.9.x already present at `/usr/local/bin/uv`).
- Result: version 3.2.1; three executables installed into `~/.local/bin`: `vibe`, `vibe-acp`, `vibe-app-server`; `vibe --version` and the complete help extraction succeeded.

### Dependencies and PATH
- uv downloaded a user-local managed CPython 3.14 (`~/.local/share/uv/python/...`) because the system Python is 3.12; this is contained in the user's home directory and does not modify any system Python.
- `~/.local/bin` must be on `PATH` for the executables to be found. It was **not** on `PATH` in this environment's default shell configuration; it was exported in the working session (`export PATH="$HOME/.local/bin:$PATH"`). Users of this environment must ensure the same for their shells. No shell configuration file was modified by this installation.

### Caveats
- Mistral API credentials (or an alternative provider) are required for actual agent use; authentication was **not** performed. Help/version inspection works without credentials.
- The upstream installer script was not executed (the uv route is the officially documented alternative and avoids piping remote scripts into a shell).

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.local/bin/vibe` |
| Resolved target | /home/z/.local/share/uv/tools/mistral-vibe/bin/vibe (Python entry-point script in the uv tool venv; companion executables `vibe-acp` and `vibe-app-server` in `~/.local/bin`) |
| Installed version | `3.2.1` |
| Package | PyPI: mistral-vibe@3.2.1 (installed via uv tool) |
| Help transcript | 18 invocations (17 succeeded, 1 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

- **Default mode — interactive TUI.** Root help first line: `Run the Mistral Vibe interactive CLI`; usage: `vibe [OPTIONS] [INITIAL_PROMPT] [COMMAND]`. The positional `[INITIAL_PROMPT]` starts an interactive session with an initial prompt ("Initial prompt for the interactive session, or the prompt in headless mode" — captured).
- **Non-interactive one-shot (headless):** `-p, --prompt [<PROMPT>]` — "Run in headless (programmatic) mode: send prompt, output response, exit". Alternatives (captured): `--prompt-file <PATH>` (prompt read from PATH, "instead of -p TEXT or stdin"); with `-p` and no text the prompt is read from stdin **[docs]** (`docs/programmatic-mode.md`).
- **Single prompt:** one `INITIAL_PROMPT` positional; headless runs a single task then exits.
- **Working directory:** `--workdir <CWD>` — "Change to this directory before running [env: VIBE_CWD=]" (captured). Without it, Vibe works in the current directory.
- **Session resume/continue (captured):** `-c, --continue` — "Continue this terminal's last session in this folder, else the folder's most recent"; `--resume [<RESUME>]` — "Resume a session. Without SESSION_ID, shows an interactive picker"; `--worktree [<WORKTREE>]` — run inside a git worktree under `$VIBE_HOME/worktrees` and "Combines with `-c`/`--resume`: the worktree is prepared first and the resume is then scoped to the worktree directory". Full ID or 8-character short ID accepted by `--resume SESSION_ID` **[docs]**. In-session counterparts (`/resume`, `/sessions`, `/branch`) **[docs]**.
- **Output handling:** `--output <OUTPUT>` — "Output format for headless mode [default: text] [possible values: text, json, streaming]". `--output-dir <DIR>` — "On every exit, write export.json (Vibe version, effective config, token usage, cost, stop reason, outcome) and a copy of the session journal (session/) to DIR". Run bounds: `--max-turns`, `--max-price`, `--max-tokens`, `--time-limit <SECONDS>` ("Interrupt the run once SECONDS have passed since start, write the export and exit 3. SIGTERM stops the run the same way").
- **Companion binaries:** `vibe-acp` (Agent Client Protocol mode) and `vibe-app-server` (app server) ship in `~/.local/bin` alongside `vibe` — see Command reference.

## 5. Global options

All root options, verbatim from captured `vibe --help` (clap-style help, 4,139 B). Default = Unknown unless the help text states it.

| Option | Arguments | Description (help wording) | Default | Notes |
|---|---|---|---|---|
| `-v, --version` | no | Show version and exit | — | Verified: prints `vibe 3.2.1` |
| `--workdir <CWD>` | yes | Change to this directory before running [env: VIBE_CWD=] | current directory | Env fallback `VIBE_CWD` |
| `-c, --continue` | no | Continue this terminal's last session in this folder, else the folder's most recent | — | — |
| `--resume [<RESUME>]` | optional | Resume a session. Without SESSION_ID, shows an interactive picker | Unknown | Optional value |
| `--setup` | no | Setup API key and exit | — | — |
| `-p, --prompt [<PROMPT>]` | optional | Run in headless (programmatic) mode: send prompt, output response, exit | — | Optional value; stdin used when empty **[docs]** |
| `--output <OUTPUT>` | yes | Output format for headless mode [default: text] [possible values: text, json, streaming] | `text` | Headless only |
| `--max-turns <MAX_TURNS>` | yes | Maximum number of assistant turns (headless mode only) | Unknown | Headless only |
| `--max-price <MAX_PRICE>` | yes | Maximum cumulative cost in dollars of the run's root session and subagents (headless mode only). A model priced at 0 is free; a limit of 0 stops the run before the next call once any call has cost money | Unknown | Headless only; "indicative only, not a hard budget limit" **[docs]** |
| `--max-tokens <MAX_TOKENS>` | yes | Maximum cumulative prompt + completion tokens of the run's root session and subagents (headless mode only) | Unknown | Headless only |
| `--time-limit <SECONDS>` | yes | Interrupt the run once SECONDS have passed since start, write the export and exit 3. SIGTERM stops the run the same way | Unknown | Exit code 3 stated in help |
| `--prompt-file <PATH>` | yes | Run in programmatic mode with the prompt read from PATH, instead of -p TEXT or stdin | Unknown | — |
| `--system-prompt-file <PATH>` | yes | Replace Vibe's own system prompt instructions with the text in PATH (headless mode only). Project context and AGENTS.md still follow it | Unknown | Headless only |
| `--output-dir <DIR>` | yes | On every exit, write export.json (Vibe version, effective config, token usage, cost, stop reason, outcome) and a copy of the session journal (session/) to DIR | Unknown | — |
| `--agent <NAME>` | yes | Agent to use (default, or custom from `~/.vibe/agents/NAME.toml`). Defaults to the 'default_agent' config setting. Approval policy names are still accepted for compatibility | `default_agent` setting | — |
| `--approval-policy <NAME>` | yes | Approval policy to use (ask, accept-edits, smart-approve, auto-approve, or custom). Defaults to the 'default_approval_policy' config setting | `default_approval_policy` setting; `accept-edits` unless changed **[docs]** | — |
| `--model <ALIAS>` | yes | Model alias to use instead of 'active_model' (new sessions only). Not saved as the default | `active_model` setting | New sessions only |
| `--thinking <LEVEL>` | yes | Thinking level of the model (off, low, medium, high, xhigh, max, or a level the model lists; any other word is sent as written), new sessions only. Not saved | Unknown | New sessions only |
| `--auto-approve` | no | Approves all tool calls without prompting: a new session on a built-in mode starts the auto-approve agent instead [alias: --yolo] | — | Unsafe; see Permission section |
| `--smart-approve` | no | Classify each tool call and auto-run the safe ones, prompting only for risky ones | — | — |
| `--enabled-tools <ENABLED_TOOLS>` | yes | Enable specific tools (headless: disables all others). Repeat the flag | Unknown | Repeatable; glob/regex support **[docs]** |
| `--disabled-tools <DISABLED_TOOLS>` | yes | Disable specific tools after --enabled-tools filtering. Repeat the flag | Unknown | Repeatable |
| `--trust` | no | Trust the working directory for this invocation only | — | — |
| `--worktree [<WORKTREE>]` | optional | Run inside a git worktree under $VIBE_HOME/worktrees. With NAME, create (or reuse) a worktree and branch named NAME. Without NAME, create a new one named after the prompt (or a random slug). Combines with `-c`/`--resume` | Unknown | Optional value |
| `--add-dir <ADD_DIR>` | yes | Additional working directory for file access. Repeat the flag | Unknown | Repeatable |
| `--check-upgrade` | no | Check for a Vibe update now, prompt to install it, and exit | — | — |
| `-h, --help` | no | Print help | — | Verified: exits 0 |

Positional argument: `[INITIAL_PROMPT]` — "Initial prompt for the interactive session, or the prompt in headless mode".
No `--provider` flag exists in the captured help (Mistral models only; provider/API-key setup via `--setup` and config **[docs]**).

## 6. Complete command hierarchy

```
vibe (root) — Run the Mistral Vibe interactive CLI
├── vibe mcp                  Manage MCP server configuration without starting a session
│   ├── vibe mcp add          Add an MCP server to the user configuration
│   ├── vibe mcp remove       Remove an MCP server from the user configuration
│   └── vibe mcp help         Print mcp help (clap built-in help subcommand)
├── vibe config               Describe Vibe's configuration without starting a session
│   ├── vibe config schema    Print the JSON schema of config.toml, each builtin tool's settings included
│   └── vibe config help      Print config help (clap built-in help subcommand)
├── vibe help                 Print this message or the help of the given subcommand(s)
├── vibe run-server           Serve many headless runs over JSON-RPC on stdin and stdout (experimental; hidden from root help listing)
└── (listed in help text only) vibe update — "Check for a Vibe update now (same as --check-upgrade)" — NOT a working subcommand (see Limitations)

Companion executables (installed in ~/.local/bin by the mistral-vibe package):
├── vibe-acp                  Run Mistral Vibe in ACP mode
└── vibe-app-server           Run the Mistral Vibe app server
```

## 7. Detailed command reference

### vibe (root)

- **Purpose:** Run the Mistral Vibe interactive CLI; headless one-shot via `-p/--prompt`/`--prompt-file`.
- **Arguments:** `[INITIAL_PROMPT]`.
- **Options:** full table under *Global options* above.
- **Children:** `mcp`, `config`, `help`; hidden: `run-server`.
- **Notes:** a trailing help-text block also lists "Commands: update — Check for a Vibe update now (same as --check-upgrade)." but that is not a real subcommand (verified; see Limitations). Hidden `--agent-socket` flag exists **[docs]** (`docs/programmatic-mode.md`, experimental).

### vibe mcp

- **Purpose:** Manage MCP server configuration without starting a session.
- **Usage:** `vibe mcp <COMMAND>`; children `add`, `remove`, `help`; option `-h, --help`.
- **Captured via:** `vibe mcp --help`, `vibe help mcp`, `vibe mcp help` (all exit 0, identical output).

### vibe mcp add

- **Purpose:** Add an MCP server to the user configuration.
- **Usage:** `vibe mcp add [OPTIONS] <NAME_OR_URL>` — "Server name with --url or --transport stdio; otherwise a hosted server URL".
- **Options (all captured):** `--url <URL>` (Remote server URL — use a positional server name); `--name <NAME>` (Server alias for the legacy URL-first syntax); `--transport <TRANSPORT>` [default: streamable-http] [possible values: http, streamable-http, stdio]; `--scope <SCOPES>` (OAuth scope, repeatable); `--no-login` (Save an OAuth server without starting browser login); `--allow-insecure-http` (Allow plaintext HTTP to non-localhost hosts; credentials are unencrypted — **unsafe**); `--header <NAME=VALUE>` (Static header, stored in plaintext; use --api-key-env for secrets); `--api-key-env <VAR>` [alias: --bearer-token-env-var] (Environment variable containing the API key); `--api-key-header <HEADER>` (default: Authorization); `--api-key-format <FORMAT>` (default: Bearer {token}); `--command <COMMAND>` (Executable for a stdio server); `--arg <VALUE>` (repeatable); `--env <NAME=VALUE>` (repeatable); `--startup-timeout-sec <SECONDS>`; `--tool-timeout-sec <SECONDS>`; `-h, --help`.
- **Children:** none.

### vibe mcp remove

- **Purpose:** Remove an MCP server from the user configuration.
- **Usage:** `vibe mcp remove <NAME>`. No options beyond `-h, --help`.
- **Children:** none.

### vibe mcp help

- **Purpose:** Clap built-in: print `vibe mcp` help. Captured via `vibe mcp help` (alternative mechanism).

### vibe config

- **Purpose:** Describe Vibe's configuration without starting a session.
- **Usage:** `vibe config <COMMAND>`; children `schema`, `help`; option `-h, --help`.

### vibe config schema

- **Purpose:** Print the JSON schema of config.toml, each builtin tool's settings included.
- **Usage:** `vibe config schema` (no options beyond `-h, --help`).
- **Children:** none.

### vibe config help

- **Purpose:** Clap built-in: print `vibe config` help. Captured via `vibe config help` (alternative mechanism).

### vibe help

- **Purpose:** Print the root message or the help of the given subcommand(s).
- **Usage:** `vibe help [COMMAND]...` — "Print help for the subcommand(s)" (captured via `vibe help help`).
- **Captured behaviors:** `vibe help` = root help; `vibe help mcp` / `vibe help config` = the respective subcommand help; `vibe help update` = error, exit 1 ("unrecognized subcommand 'update'").

### vibe run-server

- **Purpose:** "Serve many headless runs over JSON-RPC on stdin and stdout (experimental)" — not listed in the root help's Commands block.
- **Usage:** `vibe run-server [OPTIONS]`.
- **Options:** `--max-runs <N>` (Refuse a run while this many are live); `--runs-per-app-server <K>` (Runs one app-server process serves at most [default: 16]); `-h, --help`.
- **Children:** none. **[docs]** `docs/programmatic-mode.md` describes the JSON-RPC protocol, `--agent-socket` pairing, and exit codes; the command is "hidden from --help" per docs, but `vibe run-server --help` was captured successfully.

### vibe update (listed in help text only)

- **Purpose per root help block:** "Check for a Vibe update now (same as --check-upgrade)."
- **Status:** **help failed** — `vibe help update` exits 1 with `error: unrecognized subcommand 'update'`, and `vibe update --help` exits 0 printing the root help (no dedicated help). Treat `update` as a help-text artifact; the working surface is the `--check-upgrade` flag.

### vibe-acp (companion binary)

- **Purpose:** "Run Mistral Vibe in ACP mode" (Agent Client Protocol; usage with ACP-capable editors **[docs]** `docs/acp-setup.md`).
- **Usage:** `vibe-acp [-h] [-v] [--setup]`.
- **Options:** `-h, --help`; `-v, --version` ("show program's version number and exit"); `--setup` ("Sign in to Mistral or register an API key, then exit").

### vibe-app-server (companion binary)

- **Purpose:** "Run the Mistral Vibe app server".
- **Usage:** `vibe-app-server [-h] [--multiplex] [--additional-builtin-plugin-root PATH] [--cli-plugins]`.
- **Options:** `--multiplex` ("Serve isolated Unified Harness connections in one stdio process."); `--additional-builtin-plugin-root PATH` ("Directory to discover built-in plugins from, in addition to the ones shipped inside the package. May be given more than once."); `--cli-plugins` ("Also load the built-in plugins of the Vibe CLI, which passes it.").

## 8. Model and reasoning options

Help-extracted:

- `--model <ALIAS>` — model alias instead of `active_model`; new sessions only; not saved as default. Unknown alias is a usage error **[docs]** (`docs/programmatic-mode.md`).
- `--thinking <LEVEL>` — "off, low, medium, high, xhigh, max, or a level the model lists; any other word is sent as written", new sessions only, not saved.
- `--agent <NAME>` — selects an agent profile from `~/.vibe/agents/NAME.toml` (can change tools/model behavior).
- No model *listing* command exists in the help (`vibe config schema` prints the config schema, which includes model-related settings, but is not a model catalog). **not-found-in-help**
- No `--provider` flag — **not found in help**; Vibe targets Mistral models, credentials via `--setup` / config **[docs]**.
- In-session `/model`, `/thinking` slash commands and `active_model` config **[docs]** (docs.mistral.ai "Commands and shortcuts", "Work with the CLI") — docs-only, not a CLI flag.

Default model/thinking: **not stated in help** (driven by `active_model` config setting, whose default value is not in help).

## 9. Permission and sandbox options

Help-extracted:

- `--approval-policy <NAME>` — "ask, accept-edits, smart-approve, auto-approve, or custom"; default from `default_approval_policy` config (docs default: `accept-edits` **[docs]**).
- `--auto-approve` [alias `--yolo`] — quote: "Approves all tool calls without prompting: a new session on a built-in mode starts the auto-approve agent instead". **Label: unsafe.** What it does not guarantee: docs note an administrator can make Vibe ignore it (`enable_auto_approve = false`), and a resumed session keeps its policy with every call approved; it provides no sandboxing — the agent still runs on the host **[docs]** (`docs/programmatic-mode.md`, docs.mistral.ai "Work with the CLI").
- `--smart-approve` — quote: "Classify each tool call and auto-run the safe ones, prompting only for risky ones".
- `--trust` — "Trust the working directory for this invocation only" (trust gates loading of project-level config/skills/agent files **[docs]**; trusted folders stored in `~/.vibe/trusted_folders.toml` **[docs]**).
- `--enabled-tools <TOOL>` / `--disabled-tools <TOOL>` — repeatable; in headless mode `--enabled-tools` disables all other tools; supports exact names, globs (`bash*`), and `re:`-prefixed regex **[docs]** (regex/glob detail from `docs/programmatic-mode.md`).
- `--add-dir <ADD_DIR>` — additional working directories for file access.
- **Safe pattern for unattended runs (docs-backed):** run headless *without* `--auto-approve` — "a tool call that would ask for approval is denied, and the agent is told so" — and allowlist precisely with `--enabled-tools` (optionally a dedicated agent TOML with per-tool `permission`/`allowlist`). Do not recommend broad bypass (`--yolo`) for unattended runs.
- No sandbox flags in the captured help. **[docs]**-only sandboxing: the hidden experimental `--agent-socket` flag can run file/shell tools on a remote sandbox server (`docs/programmatic-mode.md`).
- `--allow-insecure-http` (`vibe mcp add`) — quote: "Allow plaintext HTTP to non-localhost hosts; credentials are unencrypted". **Label: unsafe** for credentials.

## 10. Automation and structured output

Help-extracted:

- `--output text|json|streaming` (headless; default text) — text: final answer; json: JSON array at end; streaming: newline-delimited JSON per message **[docs]** detail (`docs/programmatic-mode.md`; on a resumed session text/streaming cover only the new run).
- `--output-dir <DIR>` — writes `export.json` (version, effective config redacted, token usage, cost, steps, stop reason, outcome, warnings) plus `session/` journal copy **[docs]** field detail.
- Run bounds: `--max-turns`, `--max-tokens`, `--max-price`, `--time-limit` (help states time-limit exit 3).
- `vibe config schema` — machine-readable JSON schema of `config.toml` (captured).
- `vibe run-server` — experimental JSON-RPC multi-run server on stdin/stdout (captured help; protocol **[docs]**).
- `vibe-acp` — ACP protocol mode for editors (captured help; setup **[docs]** `docs/acp-setup.md`); `vibe-app-server` — app-server process, stdio, `--multiplex` (captured).
- Sessions: `-c/--continue`, `--resume [ID]` (picker without ID); session id available as `session_id` in `export.json` **[docs]**; journals copied by `--output-dir`.
- Exit codes: `3` for `--time-limit`/SIGTERM stop is stated in help. Full table 0 finished / 1 usage_error|config_error / 2 infrastructure_failure / 3 stopped-without-finishing (turn_limit, token_limit, price_limit, deadline, terminated, length, refusal) / 4 aborted (agent-socket) is **[docs]** (`docs/programmatic-mode.md`; docs.mistral.ai page lists 0–3, GitHub docs add 4).
- Hooks/plugins/skills: **[docs]** only (docs.mistral.ai "Hooks", "Plugins", "Skills"; in-session `/hooks`) — not present in captured help.
- Hidden experimental flag `--agent-socket PATH` (requires `-p`/`--prompt-file`; incompatible with `--workdir`, `--worktree`, `--add-dir`, `--continue`; Windows unsupported) — **[docs]** only, not in help.

## 11. Limitations and unknowns

- **Confirmed-by-help:** root options and subcommands `mcp` (`add`, `remove`), `config` (`schema`), `help`, hidden `run-server`; companion binaries `vibe-acp`, `vibe-app-server`.
- **Quirk — phantom `update` command:** the root help's trailing block lists `update — Check for a Vibe update now (same as --check-upgrade).` but `vibe help update` → exit 1 `error: unrecognized subcommand 'update'`, while `vibe update --help` → exit 0 printing the root help. The functional surface is `--check-upgrade`.
- **Quirk — hidden `run-server`:** absent from the root help's Commands list, yet `vibe run-server --help` exits 0 with dedicated help (captured). Docs label it experimental.
- **not-found-in-help:** default model / default thinking values; any model-listing command; `--provider`; sandbox flags; hook flags; full exit-code table (only the time-limit exit 3 appears in help).
- **needs-testing:** actual `--output json`/`streaming` payloads, `export.json` schema, ACP handshake, and run-server protocol behavior were not executed (help-only capture).
- **unknown:** whether `vibe mcp add` writes to `~/.vibe/config.toml` or a separate MCP file (help says "user configuration" without naming the file; docs mention config.toml **[docs]**).
- **[docs]-only items used above:** `docs/programmatic-mode.md` (stdin prompt, tool matchers, exit codes 0–4, `--agent-socket`, redaction), `docs/acp-setup.md`, docs.mistral.ai "Work with the CLI" (accept-edits default, --trust semantics, worktree, 8-char session short IDs) and "Commands and shortcuts" (in-session slash commands).

## 12. Command coverage checklist

| Command | Help invocation(s) attempted | Status | Notes |
|---|---|---|---|
| `vibe` (root) | `vibe --help`; `vibe help` | help-extracted | 4,139 B stdout, exit 0 |
| `vibe --version` | `vibe --version` | help-extracted (version) | prints `vibe 3.2.1` |
| `vibe mcp` | `vibe mcp --help`; `vibe help mcp`; `vibe mcp help` | help-extracted | identical outputs |
| `vibe mcp add` | `vibe mcp add --help` | help-extracted | 1,686 B, full option list |
| `vibe mcp remove` | `vibe mcp remove --help` | help-extracted | minimal (138 B) |
| `vibe mcp help` | `vibe mcp help` | help-extracted (alternative mechanism) | clap help subcommand |
| `vibe config` | `vibe config --help`; `vibe help config`; `vibe config help` | help-extracted | identical outputs |
| `vibe config schema` | `vibe config schema --help` | help-extracted | no options beyond -h |
| `vibe config help` | `vibe config help` | help-extracted (alternative mechanism) | clap help subcommand |
| `vibe help` | `vibe help`; `vibe help help`; `vibe help mcp`; `vibe help config`; `vibe help update` | help-extracted (alternative mechanism) | `vibe help update` exits 1 (unrecognized subcommand) |
| `vibe run-server` | `vibe run-server --help` | help-extracted | hidden from root help listing; docs-marked experimental |
| `vibe update` (help-text listing) | `vibe update --help`; `vibe help update` | help failed | `--help` prints root help (exit 0); `help update` exits 1; not a real subcommand |
| `vibe-acp` (companion) | `vibe-acp --help` | help-extracted | separate executable in ~/.local/bin |
| `vibe-app-server` (companion) | `vibe-app-server --help` | help-extracted | separate executable in ~/.local/bin |

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **18** (17 succeeded, 1 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ vibe --version`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 11 B · stderr 0 B

````text
vibe 3.2.1
````

`$ vibe --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 4139 B · stderr 0 B

````text
Run the Mistral Vibe interactive CLI

Usage: vibe [OPTIONS] [INITIAL_PROMPT] [COMMAND]

Commands:
  mcp     Manage MCP server configuration without starting a session
  config  Describe Vibe's configuration without starting a session
  help    Print this message or the help of the given subcommand(s)

Arguments:
  [INITIAL_PROMPT]  Initial prompt for the interactive session, or the prompt in headless mode

Options:
  -v, --version
          Show version and exit
      --workdir <CWD>
          Change to this directory before running [env: VIBE_CWD=]
  -c, --continue
          Continue this terminal's last session in this folder, else the folder's most recent
      --resume [<RESUME>]
          Resume a session. Without SESSION_ID, shows an interactive picker
      --setup
          Setup API key and exit
  -p, --prompt [<PROMPT>]
          Run in headless (programmatic) mode: send prompt, output response, exit
      --output <OUTPUT>
          Output format for headless mode [default: text] [possible values: text, json, streaming]
      --max-turns <MAX_TURNS>
          Maximum number of assistant turns (headless mode only)
      --max-price <MAX_PRICE>
          Maximum cumulative cost in dollars of the run's root session and subagents (headless mode only). A model priced at 0 is free; a limit of 0 stops the run before the next call once any call has cost money
      --max-tokens <MAX_TOKENS>
          Maximum cumulative prompt + completion tokens of the run's root session and subagents (headless mode only)
      --time-limit <SECONDS>
          Interrupt the run once SECONDS have passed since start, write the export and exit 3. SIGTERM stops the run the same way
      --prompt-file <PATH>
          Run in programmatic mode with the prompt read from PATH, instead of -p TEXT or stdin
      --system-prompt-file <PATH>
          Replace Vibe's own system prompt instructions with the text in PATH (headless mode only). Project context and AGENTS.md still follow it
      --output-dir <DIR>
          On every exit, write export.json (Vibe version, effective config, token usage, cost, stop reason, outcome) and a copy of the session journal (session/) to DIR
      --agent <NAME>
          Agent to use (default, or custom from ~/.vibe/agents/NAME.toml). Defaults to the 'default_agent' config setting. Approval policy names are still accepted for compatibility
      --approval-policy <NAME>
          Approval policy to use (ask, accept-edits, smart-approve, auto-approve, or custom). Defaults to the 'default_approval_policy' config setting
      --model <ALIAS>
          Model alias to use instead of 'active_model' (new sessions only). Not saved as the default
      --thinking <LEVEL>
          Thinking level of the model (off, low, medium, high, xhigh, max, or a level the model lists; any other word is sent as written), new sessions only. Not saved
      --auto-approve
          Approves all tool calls without prompting: a new session on a built-in mode starts the auto-approve agent instead [alias: --yolo]
      --smart-approve
          Classify each tool call and auto-run the safe ones, prompting only for risky ones
      --enabled-tools <ENABLED_TOOLS>
          Enable specific tools (headless: disables all others). Repeat the flag
      --disabled-tools <DISABLED_TOOLS>
          Disable specific tools after --enabled-tools filtering. Repeat the flag
      --trust
          Trust the working directory for this invocation only
      --worktree [<WORKTREE>]
          Run inside a git worktree under $VIBE_HOME/worktrees. With NAME, create (or reuse) a worktree and branch named NAME. Without NAME, create a new one named after the prompt (or a random slug). Combines with `-c`/`--resume`: the worktree is prepared first and the resume is then scoped to the worktree directory
      --add-dir <ADD_DIR>
          Additional working directory for file access. Repeat the flag
      --check-upgrade
          Check for a Vibe update now, prompt to install it, and exit
  -h, --help
          Print help

Commands:
  update         Check for a Vibe update now (same as --check-upgrade).
````

`$ vibe mcp --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 313 B · stderr 0 B

````text
Manage MCP server configuration without starting a session

Usage: vibe mcp <COMMAND>

Commands:
  add     Add an MCP server to the user configuration
  remove  Remove an MCP server from the user configuration
  help    Print this message or the help of the given subcommand(s)

Options:
  -h, --help  Print help
````

`$ vibe config --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 287 B · stderr 0 B

````text
Describe Vibe's configuration without starting a session

Usage: vibe config <COMMAND>

Commands:
  schema  Print the JSON schema of config.toml, each builtin tool's settings included
  help    Print this message or the help of the given subcommand(s)

Options:
  -h, --help  Print help
````

`$ vibe help`

- Exit code: `0` · succeeded · duration 0.11 s · stdout 4139 B · stderr 0 B

````text
Run the Mistral Vibe interactive CLI

Usage: vibe [OPTIONS] [INITIAL_PROMPT] [COMMAND]

Commands:
  mcp     Manage MCP server configuration without starting a session
  config  Describe Vibe's configuration without starting a session
  help    Print this message or the help of the given subcommand(s)

Arguments:
  [INITIAL_PROMPT]  Initial prompt for the interactive session, or the prompt in headless mode

Options:
  -v, --version
          Show version and exit
      --workdir <CWD>
          Change to this directory before running [env: VIBE_CWD=]
  -c, --continue
          Continue this terminal's last session in this folder, else the folder's most recent
      --resume [<RESUME>]
          Resume a session. Without SESSION_ID, shows an interactive picker
      --setup
          Setup API key and exit
  -p, --prompt [<PROMPT>]
          Run in headless (programmatic) mode: send prompt, output response, exit
      --output <OUTPUT>
          Output format for headless mode [default: text] [possible values: text, json, streaming]
      --max-turns <MAX_TURNS>
          Maximum number of assistant turns (headless mode only)
      --max-price <MAX_PRICE>
          Maximum cumulative cost in dollars of the run's root session and subagents (headless mode only). A model priced at 0 is free; a limit of 0 stops the run before the next call once any call has cost money
      --max-tokens <MAX_TOKENS>
          Maximum cumulative prompt + completion tokens of the run's root session and subagents (headless mode only)
      --time-limit <SECONDS>
          Interrupt the run once SECONDS have passed since start, write the export and exit 3. SIGTERM stops the run the same way
      --prompt-file <PATH>
          Run in programmatic mode with the prompt read from PATH, instead of -p TEXT or stdin
      --system-prompt-file <PATH>
          Replace Vibe's own system prompt instructions with the text in PATH (headless mode only). Project context and AGENTS.md still follow it
      --output-dir <DIR>
          On every exit, write export.json (Vibe version, effective config, token usage, cost, stop reason, outcome) and a copy of the session journal (session/) to DIR
      --agent <NAME>
          Agent to use (default, or custom from ~/.vibe/agents/NAME.toml). Defaults to the 'default_agent' config setting. Approval policy names are still accepted for compatibility
      --approval-policy <NAME>
          Approval policy to use (ask, accept-edits, smart-approve, auto-approve, or custom). Defaults to the 'default_approval_policy' config setting
      --model <ALIAS>
          Model alias to use instead of 'active_model' (new sessions only). Not saved as the default
      --thinking <LEVEL>
          Thinking level of the model (off, low, medium, high, xhigh, max, or a level the model lists; any other word is sent as written), new sessions only. Not saved
      --auto-approve
          Approves all tool calls without prompting: a new session on a built-in mode starts the auto-approve agent instead [alias: --yolo]
      --smart-approve
          Classify each tool call and auto-run the safe ones, prompting only for risky ones
      --enabled-tools <ENABLED_TOOLS>
          Enable specific tools (headless: disables all others). Repeat the flag
      --disabled-tools <DISABLED_TOOLS>
          Disable specific tools after --enabled-tools filtering. Repeat the flag
      --trust
          Trust the working directory for this invocation only
      --worktree [<WORKTREE>]
          Run inside a git worktree under $VIBE_HOME/worktrees. With NAME, create (or reuse) a worktree and branch named NAME. Without NAME, create a new one named after the prompt (or a random slug). Combines with `-c`/`--resume`: the worktree is prepared first and the resume is then scoped to the worktree directory
      --add-dir <ADD_DIR>
          Additional working directory for file access. Repeat the flag
      --check-upgrade
          Check for a Vibe update now, prompt to install it, and exit
  -h, --help
          Print help

Commands:
  update         Check for a Vibe update now (same as --check-upgrade).
````

`$ vibe update --help`

- Exit code: `0` · succeeded · duration 0.1 s · stdout 4139 B · stderr 0 B

````text
Run the Mistral Vibe interactive CLI

Usage: vibe [OPTIONS] [INITIAL_PROMPT] [COMMAND]

Commands:
  mcp     Manage MCP server configuration without starting a session
  config  Describe Vibe's configuration without starting a session
  help    Print this message or the help of the given subcommand(s)

Arguments:
  [INITIAL_PROMPT]  Initial prompt for the interactive session, or the prompt in headless mode

Options:
  -v, --version
          Show version and exit
      --workdir <CWD>
          Change to this directory before running [env: VIBE_CWD=]
  -c, --continue
          Continue this terminal's last session in this folder, else the folder's most recent
      --resume [<RESUME>]
          Resume a session. Without SESSION_ID, shows an interactive picker
      --setup
          Setup API key and exit
  -p, --prompt [<PROMPT>]
          Run in headless (programmatic) mode: send prompt, output response, exit
      --output <OUTPUT>
          Output format for headless mode [default: text] [possible values: text, json, streaming]
      --max-turns <MAX_TURNS>
          Maximum number of assistant turns (headless mode only)
      --max-price <MAX_PRICE>
          Maximum cumulative cost in dollars of the run's root session and subagents (headless mode only). A model priced at 0 is free; a limit of 0 stops the run before the next call once any call has cost money
      --max-tokens <MAX_TOKENS>
          Maximum cumulative prompt + completion tokens of the run's root session and subagents (headless mode only)
      --time-limit <SECONDS>
          Interrupt the run once SECONDS have passed since start, write the export and exit 3. SIGTERM stops the run the same way
      --prompt-file <PATH>
          Run in programmatic mode with the prompt read from PATH, instead of -p TEXT or stdin
      --system-prompt-file <PATH>
          Replace Vibe's own system prompt instructions with the text in PATH (headless mode only). Project context and AGENTS.md still follow it
      --output-dir <DIR>
          On every exit, write export.json (Vibe version, effective config, token usage, cost, stop reason, outcome) and a copy of the session journal (session/) to DIR
      --agent <NAME>
          Agent to use (default, or custom from ~/.vibe/agents/NAME.toml). Defaults to the 'default_agent' config setting. Approval policy names are still accepted for compatibility
      --approval-policy <NAME>
          Approval policy to use (ask, accept-edits, smart-approve, auto-approve, or custom). Defaults to the 'default_approval_policy' config setting
      --model <ALIAS>
          Model alias to use instead of 'active_model' (new sessions only). Not saved as the default
      --thinking <LEVEL>
          Thinking level of the model (off, low, medium, high, xhigh, max, or a level the model lists; any other word is sent as written), new sessions only. Not saved
      --auto-approve
          Approves all tool calls without prompting: a new session on a built-in mode starts the auto-approve agent instead [alias: --yolo]
      --smart-approve
          Classify each tool call and auto-run the safe ones, prompting only for risky ones
      --enabled-tools <ENABLED_TOOLS>
          Enable specific tools (headless: disables all others). Repeat the flag
      --disabled-tools <DISABLED_TOOLS>
          Disable specific tools after --enabled-tools filtering. Repeat the flag
      --trust
          Trust the working directory for this invocation only
      --worktree [<WORKTREE>]
          Run inside a git worktree under $VIBE_HOME/worktrees. With NAME, create (or reuse) a worktree and branch named NAME. Without NAME, create a new one named after the prompt (or a random slug). Combines with `-c`/`--resume`: the worktree is prepared first and the resume is then scoped to the worktree directory
      --add-dir <ADD_DIR>
          Additional working directory for file access. Repeat the flag
      --check-upgrade
          Check for a Vibe update now, prompt to install it, and exit
  -h, --help
          Print help

Commands:
  update         Check for a Vibe update now (same as --check-upgrade).
````

`$ vibe-acp --help`

- Exit code: `0` · succeeded · duration 1.27 s · stdout 251 B · stderr 0 B

````text
usage: vibe-acp [-h] [-v] [--setup]

Run Mistral Vibe in ACP mode

options:
  -h, --help     show this help message and exit
  -v, --version  show program's version number and exit
  --setup        Sign in to Mistral or register an API key, then exit
````

`$ vibe-app-server --help`

- Exit code: `0` · succeeded · duration 0.36 s · stdout 565 B · stderr 0 B

````text
usage: vibe-app-server [-h] [--multiplex] [--additional-builtin-plugin-root PATH] [--cli-plugins]

Run the Mistral Vibe app server

options:
  -h, --help            show this help message and exit
  --multiplex           Serve isolated Unified Harness connections in one stdio process.
  --additional-builtin-plugin-root PATH
                        Directory to discover built-in plugins from, in addition to the ones shipped inside the package. May be given more than once.
  --cli-plugins         Also load the built-in plugins of the Vibe CLI, which passes it.
````

`$ vibe help update`

- Exit code: `1` · failed · duration 0.19 s · stdout 0 B · stderr 127 B

````text
error: unrecognized subcommand 'update'

Usage: vibe [OPTIONS] [INITIAL_PROMPT] [COMMAND]

For more information, try '--help'.
````

`$ vibe help mcp`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 313 B · stderr 0 B

````text
Manage MCP server configuration without starting a session

Usage: vibe mcp <COMMAND>

Commands:
  add     Add an MCP server to the user configuration
  remove  Remove an MCP server from the user configuration
  help    Print this message or the help of the given subcommand(s)

Options:
  -h, --help  Print help
````

`$ vibe help config`

- Exit code: `0` · succeeded · duration 0.32 s · stdout 287 B · stderr 0 B

````text
Describe Vibe's configuration without starting a session

Usage: vibe config <COMMAND>

Commands:
  schema  Print the JSON schema of config.toml, each builtin tool's settings included
  help    Print this message or the help of the given subcommand(s)

Options:
  -h, --help  Print help
````

`$ vibe help help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 150 B · stderr 0 B

````text
Print this message or the help of the given subcommand(s)

Usage: vibe help [COMMAND]...

Arguments:
  [COMMAND]...  Print help for the subcommand(s)
````

`$ vibe mcp add --help`

- Exit code: `0` · succeeded · duration 0.37 s · stdout 1686 B · stderr 0 B

````text
Add an MCP server to the user configuration

Usage: vibe mcp add [OPTIONS] <NAME_OR_URL>

Arguments:
  <NAME_OR_URL>  Server name with --url or --transport stdio; otherwise a hosted server URL

Options:
      --url <URL>                      Remote server URL (use a positional server name)
      --name <NAME>                    Server alias for the legacy URL-first syntax
      --transport <TRANSPORT>          Server transport [default: streamable-http] [possible values: http, streamable-http, stdio]
      --scope <SCOPES>                 OAuth scope. Repeat for multiple scopes
      --no-login                       Save an OAuth server without starting browser login
      --allow-insecure-http            Allow plaintext HTTP to non-localhost hosts; credentials are unencrypted
      --header <NAME=VALUE>            Static header NAME=VALUE. Stored in plaintext; use --api-key-env for secrets
      --api-key-env <VAR>              Environment variable containing the API key [alias: --bearer-token-env-var]
      --api-key-header <HEADER>        API key header (default: Authorization)
      --api-key-format <FORMAT>        API key header format containing {token} (default: Bearer {token})
      --command <COMMAND>              Executable for a stdio server
      --arg <VALUE>                    Argument for the stdio executable. Repeat for multiple arguments
      --env <NAME=VALUE>               Environment variable for the stdio process. Repeat for multiple variables
      --startup-timeout-sec <SECONDS>  Server startup timeout in seconds
      --tool-timeout-sec <SECONDS>     Tool execution timeout in seconds
  -h, --help                           Print help
````

`$ vibe mcp remove --help`

- Exit code: `0` · succeeded · duration 0.39 s · stdout 138 B · stderr 0 B

````text
Remove an MCP server from the user configuration

Usage: vibe mcp remove <NAME>

Arguments:
  <NAME>  

Options:
  -h, --help  Print help
````

`$ vibe mcp help`

- Exit code: `0` · succeeded · duration 0.37 s · stdout 313 B · stderr 0 B

````text
Manage MCP server configuration without starting a session

Usage: vibe mcp <COMMAND>

Commands:
  add     Add an MCP server to the user configuration
  remove  Remove an MCP server from the user configuration
  help    Print this message or the help of the given subcommand(s)

Options:
  -h, --help  Print help
````

`$ vibe config schema --help`

- Exit code: `0` · succeeded · duration 0.4 s · stdout 138 B · stderr 0 B

````text
Print the JSON schema of config.toml, each builtin tool's settings included

Usage: vibe config schema

Options:
  -h, --help  Print help
````

`$ vibe run-server --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 323 B · stderr 0 B

````text
Serve many headless runs over JSON-RPC on stdin and stdout (experimental)

Usage: vibe run-server [OPTIONS]

Options:
      --max-runs <N>             Refuse a run while this many are live
      --runs-per-app-server <K>  Runs one app-server process serves at most [default: 16]
  -h, --help                     Print help
````

`$ vibe config help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 287 B · stderr 0 B

````text
Describe Vibe's configuration without starting a session

Usage: vibe config <COMMAND>

Commands:
  schema  Print the JSON schema of config.toml, each builtin tool's settings included
  help    Print this message or the help of the given subcommand(s)

Options:
  -h, --help  Print help
````


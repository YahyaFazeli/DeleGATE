# Google Antigravity CLI — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | Antigravity CLI |
| Vendor | Google |
| Executable name | `agy` |
| Installed version | `1.5.25` |
| Executable path | `/home/z/.local/bin/agy` |
| Official website | https://antigravity.google/product/antigravity-cli |
| Official documentation | https://antigravity.google/docs/cli/overview |
| Source repository | https://github.com/google-antigravity/antigravity-cli |
| Package / distribution channel | Standalone binary via official installer script (no npm package) |
| Runtime requirement | Self-contained native binary (glibc build selected for Debian 13 x86_64) |
| Identity verification | `agy --version` → `1.5.25`; binary downloaded from Google's official release manifest |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- Official installer script (macOS/Linux): `curl -fsSL https://antigravity.google/cli/install.sh | bash` — installs to `~/.local/bin/agy`.
- Homebrew (macOS): `brew install --cask antigravity-cli`.

### Method used in this environment
The installer script was downloaded and inspected before execution (per installation policy):
1. `curl -fsSL https://antigravity.google/cli/install.sh -o /tmp/agy-install.sh` (242 lines)
2. Inspection findings: downloads a JSON manifest from `https://antigravity-cli-auto-updater-974169037036.us-central1.run.app` (Google Cloud Run endpoint referenced by the official script), fetches the platform binary, **verifies SHA-512 checksum** against the manifest, installs to `$HOME/.local/bin/agy`, then runs `agy install` to configure the shell environment.
3. Executed: `bash /tmp/agy-install.sh` (not piped into a shell).
- Source: `antigravity.google` official domain; checksum verified by the installer itself.
- Result: version 1.5.25 (release manifest value); `agy --version` verified.

### Dependencies and PATH
- No external dependencies. The installer requires `curl` or `wget` (present).
- The installer's `agy install` step appended `export PATH="/home/z/.local/bin:$PATH"` to `~/.bashrc` and `~/.profile` (observed and documented; this is default installer behaviour, not a manual change).

### Caveats
- The CLI self-updates in the background during regular runs (per installer notice).
- Authentication uses Google Sign-In via system keyring/browser. Authentication was **not** performed; `--version` and `--help` work without auth.
- Help output is written to **stderr** with exit code 0 (captured verbatim).
- Two help-probe deviations occurred during discovery and are preserved in the transcript (see Limitations): `agy update help` performed a read-only update check ("already on the latest version"), and `agy plugin uninstall --help` was interpreted by the CLI as an uninstall request for a plugin named `--help` (a no-op against a nonexistent plugin).

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.local/bin/agy` |
| Resolved target | /home/z/.local/bin/agy (native ELF binary, no wrapper) |
| Installed version | `1.5.25` |
| Package | Standalone binary via official installer script (no npm package) |
| Help transcript | 41 invocations (31 succeeded, 10 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

- **Interactive TUI vs print mode** — captured root help exposes no default-command line; the surface is a flag-driven client. Non-interactive single prompt: `-p` ("Short alias for --print"), `--print` ("Run a single prompt non-interactively and print the response"), `--prompt` ("Alias for --print"). Interactive-with-initial-prompt: `-i`/`--prompt-interactive` ("Run an initial prompt interactively and continue the session"). **[docs-only]** the docs describe the interactive TUI as the default experience ("A keyboard-first terminal client…"); the headless docs call `-p` "print mode" / "Headless mode (also called print mode) sends a single prompt to the agent, streams or returns the response, and exits."
- **Working directory / workspace** — `--add-dir` ("Add a directory to the workspace (repeatable) (default [])").
- **Session/conversation resume** — `-c`/`--continue` ("Continue the most recent conversation"), `--conversation` ("Resume a previous conversation by ID"), `-r` ("Short alias for --conversation"), `--resume` ("Alias for --conversation"). Saved conversations are managed by `agy conversations` (list/clean/compact). `--project` ("Project ID or project name for the current CLI session") and `--new-project` ("Create a new project for this session") scope sessions to projects.
- **Server/headless modes** — `agy acp` ("Start the Agent Client Protocol (ACP) stdio server", "Use stdio JSON-RPC transport (default)" flag `--stdio`); `--remote-control` ("Create a remote connection for the CLI session on start up") and the `agy remote-control` daemon (start/status/stop); `--remote-agent` ("Run this session's conversations using remote agents…"). `agy mic-serve` serves "this machine's microphone to a CLI on another host". There is **no `serve`-style long-lived HTTP server command** in the captured help; headless is the `-p` print mode plus `--input-format stream-json` stdin sessions (**[docs-only]** details: "stream-json reads one NDJSON message per line from stdin and runs a turn for each; it requires --output-format stream-json" — stated in the captured `--input-format` help itself).
- **Output handling** — `--output-format` ("Output format for print mode (text, json, stream-json) (default text)"); `--json-schema` ("Optional JSON schema string or path to a schema file to enforce structured output (for stream-json, only applicable to the final result)"); `--print-timeout` ("Optional time limit for print mode; 0 waits until the turn completes (default 0s)"); `--disable-slash-commands` ("Disable slash command and skill expansion in print mode"); `usage --json` ("Shorthand for --output-format json") and `usage --output-format` ("Output format (text, json, stream-json)"). **[docs-only]** exit-code and result-envelope semantics are documented on the headless docs page (see Structured output).

## 5. Global options

All 28 root options from `agy --help` (stderr), in captured order. "Default" = Unknown unless the captured help states one; docs-stated defaults are marked.

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `--add-dir` | repeatable | "Add a directory to the workspace (repeatable)" | [] | help states default |
| `--agent` | value | "Agent for the current CLI session" | Unknown | see also `agy agents` listing |
| `-c` | none | "Short alias for --continue" | — | alias entry |
| `--continue` | none | "Continue the most recent conversation" | Unknown | **[docs-only]** default false |
| `--conversation` | value | "Resume a previous conversation by ID" | Unknown | aliases `-r`, `--resume` |
| `--dangerously-skip-permissions` | none | "Auto-approve all tool permission requests without prompting" | Unknown | **unsafe flag**; **[docs-only]** default false |
| `--disable-slash-commands` | none | "Disable slash command and skill expansion in print mode" | Unknown | **[docs-only]** default false |
| `--effort` | value | "Reasoning effort for the current CLI session (low\|medium\|high\|xhigh\|max)" | Unknown | reasoning control |
| `-i` | none | "Short alias for --prompt-interactive" | — | alias entry |
| `--input-format` | value | "Input format for print mode (text, stream-json). stream-json reads one NDJSON message per line from stdin and runs a turn for each; it requires --output-format stream-json" | text | help states default |
| `--json-schema` | value | "Optional JSON schema string or path to a schema file to enforce structured output (for stream-json, only applicable to the final result)" | Unknown | structured output |
| `--log-file` | value | "Override CLI log file path" | Unknown | — |
| `--mode` | value | "Set the agent execution mode for this session (accept-edits, auto, plan)" | Unknown | **[docs-only]** default ""; availability limits on `auto` documented (v1.3.5+ macOS/Linux, v1.4.4+ Windows, business/enterprise excluded) |
| `--model` | value | "Model for the current CLI session" | Unknown | see also `agy models` listing |
| `--new-project` | none | "Create a new project for this session" | Unknown | **[docs-only]** default false |
| `--output-format` | value | "Output format for print mode (text, json, stream-json)" | text | help states default |
| `-p` | none | "Short alias for --print" | — | alias entry |
| `--print` | value expected | "Run a single prompt non-interactively and print the response" | Unknown | headless entry |
| `--print-timeout` | duration | "Optional time limit for print mode; 0 waits until the turn completes" | 0s | help states default |
| `--project` | value | "Project ID or project name for the current CLI session" | Unknown | — |
| `--prompt` | value | "Alias for --print" | Unknown | — |
| `--prompt-interactive` | value | "Run an initial prompt interactively and continue the session" | Unknown | alias `-i` |
| `-r` | none | "Short alias for --conversation" | — | alias entry |
| `--remote-agent` | none | "Run this session's conversations using remote agents; --project then names a remote project by ID or name, otherwise they open in this machine's default remote project" | Unknown | **[docs-only]** default false |
| `--remote-control` | none | "Create a remote connection for the CLI session on start up" | Unknown | **[docs-only]** default false |
| `--resume` | value | "Alias for --conversation" | Unknown | — |
| `--sandbox` | none | "Run in a sandbox with terminal restrictions enabled" | Unknown | **[docs-only]** default false; v1.4.4+ "no effect if the sandbox isn't available on your machine" |
| `--settings` | value | "Settings for this session only, never saved: a JSON object of settings.json keys, inline or as a file path" | Unknown | — |

Subcommand help flags: every captured subcommand help lists `-h` ("Show help") and `--help` ("Show help").

## 6. Complete command hierarchy

```
agy                                      interactive TUI / print-mode client
├── acp                                  Start the Agent Client Protocol (ACP) stdio server
├── agent, agents                        List available agents
├── changelog                            Show changelog and release notes
├── conversations                        Manage saved conversations
│   ├── list                             List saved conversations and disk usage
│   ├── clean [id...]                    Delete old or specific saved conversations
│   └── compact [id...]                  Shrink idle conversations, keeping the originals as backups
├── help                                 Show help for subcommands (agy help <sub>)
├── install                              Configure environment paths and shell settings
├── mcp                                  Manage MCP servers
│   ├── add <name> <commandOrUrl> [args...]   Add or update an MCP server configuration
│   ├── remove <name>                    Remove an MCP server configuration
│   ├── list                             List all configured MCP servers
│   ├── enable <name>                    Enable an MCP server
│   └── disable <name>                   Disable an MCP server
├── mic-serve                            Serve this machine's microphone to a CLI on another host
├── models                               List available models
├── plugin, plugins                      Manage plugins
│   ├── list [--json]                    List installed plugins
│   ├── import [source]                  Import plugins from gemini or claude
│   ├── install <target>                 Install a plugin (supports plugin[@marketplace])
│   ├── uninstall <name>                 Uninstall a plugin
│   ├── enable <name>                    Enable a plugin
│   ├── disable <name>                   Disable a plugin
│   ├── validate [target] [--strict] [--json]   Check a plugin's manifest and files
│   ├── link <mp> <target>               Generate link to a marketplace
│   └── help                             Show this help
├── remote-control                       Connect this machine to web/mobile Remote Control
│   ├── start                            Register and start the remote-control daemon
│   ├── status                           Show the daemon's status
│   └── stop                             Stop the daemon and unregister it
├── update                               Update CLI
└── usage                                Show account quota usage
```

## 7. Detailed command reference

All wording quotes captured help verbatim (stderr). Flag defaults are stated only where the captured help includes them; otherwise Unknown (docs-stated defaults marked).

### agy (root)

- Purpose: interactive TUI / print-mode client. The captured help is a pure flag table ("Usage of agy:") plus "Available subcommands" — no DESCRIPTION line.
- Arguments: none documented (prompt via `--print`/`--prompt-interactive`; **[docs-only]** the docs' flag table shows the same set).
- Options: full table in **Global options** above.
- Children: 13 distinct subcommands + 2 aliases (`agents` → `agent`, `plugins` → `plugin`).
- Help mechanics: `agy help` (bare) prints the same usage to stderr, exit 0; `agy help acp` prints acp help, exit 0; `agy help --help` and `agy help help` exit 1 with "Error: unknown subcommand: --help" (as captured).

### agy acp

- Purpose: "Start the Agent Client Protocol (ACP) stdio server". Usage: `agy acp [flags]`.
- Flags (captured): `--add-dir` ("Add a directory to the workspace (repeatable) (default [])"), `--agent` ("Agent for the ACP session"), `--app-data-dir` / `--app_data_dir` ("Path where application data is stored (default antigravity-cli)"), `--cli_dir_name` ("Subdirectory under app_data_dir for CLI settings and logs"), `--cli_log_file` / `--log-file` ("Override ACP log file path"), `--cloud_code_endpoint` ("CCPA API URL (default https://daily-cloudcode-pa.googleapis.com)"), `--dangerously-skip-permissions` ("Auto-approve all tool permission requests"), `--disable-telemetry` / `--disable_telemetry` ("If true, disable telemetry"), `--gemini-dir` / `--gemini_dir` ("Path where Gemini files are stored (default .gemini)"), `-h`/`--help` ("Show help"), `--ide-mcp-port` / `--ide_mcp_port` ("Port for host IDE tools MCP server (requires 'nc' in $PATH) (default 0)"), `--include-default-customizations` ("Include default customizations (default true)"), `--is_google3_workspace` ("Whether running in Google environment"), `--is_google_internal` ("Deprecated: use is_google3_workspace"), `--login` ("Log in with Google interactively, then exit (ACP terminal auth)"), `--override_user_agent_name` ("Override user agent name for HTTP requests"), `--process-per-session` ("Serve each session from an isolated worker process"), `--sandbox` ("Run in a sandbox with terminal restrictions enabled"), `--stdio` ("Use stdio JSON-RPC transport (default)"), `--use_stubby_auth` ("Use LOAS auth"), `--worker` ("Serve a single session for an ACP front process (internal)").
- Notes: server start — not executed; `--login` would trigger Google auth — not executed per safety rules.

### agy agent (alias: agents)

- Purpose: "List available agents". Usage: `agy agent [flags]`. Flags: `-h`, `--help` only. Listing not executed.

### agy changelog

- Purpose: "Show changelog and release notes". Usage: `agy changelog [flags]`. Flags: `-h`, `--help` only.

### agy conversations

- Purpose: container for saved-conversation management. Help: "Usage: agy conversations <subcommand> [flags] [args]" with children list, clean, compact and the note "Run \"agy conversations <subcommand> --help\" for flags and examples."

### agy conversations list

- Purpose: "List saved conversations and disk usage". Usage: `agy conversations list [flags]`. Flags: `--limit` ("Maximum conversations to show (0 for all) (default 20)"), `--sort` ("Sort order: size or age (default size)"), `-h`, `--help`.

### agy conversations clean [id...]

- Purpose: "Delete old or specific saved conversations". Flags: `--dry-run` ("Preview matched conversations without modifying disk"), `--keep-recent` ("Always keep the N most recently modified conversations (default 0)"), `--min-size` ("Match conversations at least this size (e.g. 50MB, 1GB)"), `--older-than` ("Match conversations older than duration (e.g. 30d, 2w, 24h)"), `-y` ("Short alias for --yes"), `--yes` ("Skip confirmation prompt"), `-h`, `--help`.

### agy conversations compact [id...]

- Purpose: "Shrink idle conversations, keeping the originals as backups". Flags: `--delete-backups` ("Delete pre-compact backups (all, or only the given IDs)"), `--dry-run` ("Preview matched conversations without modifying disk"), `--undo` ("Restore the given conversations from their pre-compact backups"), `-y` ("Short alias for --yes"), `--yes` ("Skip confirmation prompt"), `-h`, `--help`.

### agy help

- Purpose (root help): "Show help for subcommands". Behavior captured: bare `agy help` → full root usage, exit 0 (stderr); `agy help acp` → acp help, exit 0; `agy help --help` and `agy help help` → exit 1, "Error: unknown subcommand: --help"; `agy help update` → exit 2, "Usage of update:" (mirrors `agy update --help`).

### agy install

- Purpose: "Configure environment paths and shell settings". Flags: `--dir` ("Custom directory target to configure PATH for"), `--skip-aliases` ("Bypasses shell profile alias purging"), `--skip-path` ("Bypasses shell profile PATH appending"), `-h`, `--help`. Not executed (modifies shell profiles). **[docs-only]** docs link this to Installation ("Configure environment paths and shell settings (Installation)").

### agy mcp

- Purpose: "Manage MCP servers (add, remove, list, enable, disable)" (root help wording); `agy mcp --help` shows "Usage: agy mcp <subcommand> [flags] [args]" with the same five children and the note "Run \"agy mcp <subcommand> --help\" for flags, argument rules, and examples."

### agy mcp add <name> <commandOrUrl> [args...]

- Purpose: "Add or update an MCP server configuration".
- Flags: `-H` ("Short alias for --header (default [])"), `--header` ("HTTP header Key: Value (repeatable) (default [])"), `-e` ("Short alias for --env (default [])"), `--env` ("Environment variable KEY=value (repeatable) (default [])"), `-t` ("Short alias for --type (default stdio)"), `--type` ("Server type: 'stdio' or 'http' (default stdio)"), `-h`, `--help`.
- Arguments (captured): `<name>` — "Unique name for the server."; `<commandOrUrl>` — "Executable for a stdio server, or the URL for an http server."; `[args...]` — "Arguments passed to the stdio command."
- Notes (captured): "Flags must come before <name>; a flag placed after it is rejected."; "http/https URLs are detected automatically, so --type is usually unnecessary."; "Use -- before the command to pass a command or args that begin with '-'."; examples include `agy mcp add fs npx -y @modelcontextprotocol/server-filesystem /work`.

### agy mcp remove <name>

- Purpose: "Remove an MCP server configuration". Usage: `agy mcp remove <name> [flags]`. Flags: `-h`, `--help` only.

### agy mcp list

- Purpose: "List all configured MCP servers". Flags: `-h`, `--help` only.

### agy mcp enable <name>

- Purpose: "Enable an MCP server". Usage: `agy mcp enable <name> [flags]`. Flags: `-h`, `--help` only.

### agy mcp disable <name>

- Purpose: "Disable an MCP server". Usage: `agy mcp disable <name> [flags]`. Flags: `-h`, `--help` only.

### agy mic-serve

- Purpose: "Serve this machine's microphone to a CLI on another host". Flags: `--addr` ("Address to listen on; keep it on loopback (default 127.0.0.1:4713)"), `-h`, `--help`. Not executed.

### agy models

- Purpose: "List available models". Usage: `agy models [flags]`. Flags: `-h`, `--help` only. Listing not executed (would contact Google services).

### agy plugin (alias: plugins)

- Purpose: "Manage plugins". The captured `agy plugin --help` shows "Usage: agy plugin <command> [arguments]" and lists: `list [--json]` ("List installed plugins"), `import [source]` ("Import plugins from gemini or claude"), `install <target>` ("Install a plugin (supports plugin[@marketplace])"), `uninstall <name>` ("Uninstall a plugin"), `enable <name>` ("Enable a plugin"), `disable <name>` ("Disable a plugin"), `validate [target] [--strict] [--json]` ("Check a plugin's manifest and files… (see validate --help)"), `link <mp> <target>` ("Generate link to a marketplace"), `help` ("Show this help").
- Quirk: most plugin subcommands do **not** support `--help` — see individual entries below. The root help only advertised "(install, uninstall, list, enable, disable)"; import/validate/link are visible only in the plugin help.

### agy plugin validate [target] [--strict] [--json]

- Purpose: "Checks a plugin the way the plugin loader reads it, and reports the files and fields that the loader skips or ignores."
- Arguments (captured): `target` — "One of (default: the current directory): a plugin directory, or its plugin.json; a .zip of a plugin, as a file or an https URL; a github.com repository URL; a marketplace.json, as a file or an https URL… A zip or a repository is fetched to a temporary folder and only read: nothing in it is installed or run."
- Flags: `--strict` ("Also fail on warnings"), `--json` ("Print the report as JSON"), `-h, --help` ("Show this help").
- Notes (captured): "Exits non-zero if there are errors, or warnings with --strict."

### agy plugin list / import / install / enable / disable / link

- These subcommands reject `--help` and treat it as an argument (captured errors, all exit 1):
  - `list --help` → "Error: unknown list option \"--help\": only --json is supported" (confirms `--json` is list's only option).
  - `import --help` → "Error: unknown import source or invalid path: --help".
  - `install --help` → "Error: install target must be a directory: --help".
  - `enable --help` → "Error: plugin \"--help\" not found or invalid".
  - `disable --help` → "Error: plugin \"--help\" not found or invalid".
  - `link --help` → "Error: link requires marketplace name and target".
- Status: help failed (no separate help surface available for these).

### agy plugin uninstall <name>

- `uninstall --help` was **not** rejected: the command executed and printed `Uninstalled plugin "--help"` to stdout, exit 0 — i.e. it treats `--help` as a plugin name. No plugin named "--help" is known to exist, so this was almost certainly a no-op, but it is a live-side-effect example, not a help surface. Status: help failed / no separate help.

### agy plugin help

- Purpose (listed inside `agy plugin --help`): "Show this help". It is the help mechanism itself; no separate help surface exists to capture. Not invoked separately (would simply reprint plugin help).

### agy remote-control

- Purpose: "Connect this machine to web/mobile Remote Control" (root help); `agy remote-control --help` shows "Usage: agy remote-control <subcommand>" with children start, status, stop and the note "Run \"agy remote-control <subcommand> --help\" for flags."

### agy remote-control start

- Purpose: "Register and start the remote-control daemon". Flags: `--name` ("Set this machine's instance name shown in Remote Control"), `--session` ("Register the daemon login-scoped (stops at logout) instead of starting at boot"), `-h`, `--help`. Daemon start — not executed.

### agy remote-control status

- Purpose: "Show the daemon's status". Flags: `-h`, `--help` only.

### agy remote-control stop

- Purpose: "Stop the daemon and unregister it". Flags: `-h`, `--help` only.

### agy update

- Purpose (root help): "Update CLI". **[docs-only]** "Update Antigravity CLI to the latest version."
- Help surface: `agy update --help` prints only "Usage of update:" to stderr and exits **2** — no flag list is shown. `agy help update` behaves identically (exit 2). Status: help failed (no flag list available from help).
- Deviation note: an early alternate-form probe `agy update help` was interpreted as a live invocation and performed an update **check** ("⟳ Checking for updates... (current version 1.5.25) / ✓ You are already on the latest version.", exit 0, stdout). No install/upgrade occurred; no further update invocations were made.

### agy usage

- Purpose: "Show account quota usage". Flags: `--json` ("Shorthand for --output-format json"), `--output-format` ("Output format (text, json, stream-json)"), `-h`, `--help`. **[docs-only]** docs note `agy usage` exists "v1.5.22+" and to "Add --json or --output-format (text, json, stream-json) for scripts". Not executed (account query).

## 8. Model and reasoning options

- `--model` — "Model for the current CLI session" (root; also `acp --agent`-style ACP session flag for agent). **Model listing**: `agy models` — "List available models" (help-extracted; not executed). `agy agent`/`agy agents` — "List available agents" (agent dimension, not models).
- **Reasoning**: `--effort` — "Reasoning effort for the current CLI session (low|medium|high|xhigh|max)". No `--variant` flag exists (not found). **[docs-only]** the docs flag table adds: `--model` "Select the model for the current CLI session (refer to agy models)"; `--effort` "Set the reasoning effort … (low through max, depending on the model)"; `--mode` selects execution mode, not reasoning; settings.json keys `agentMode` and `model` ("The model you chose with /model, saved by its label") and `customModelsConfig` are documented but not CLI flags.
- **Execution modes** (adjacent to reasoning): `--mode` — "Set the agent execution mode for this session (accept-edits, auto, plan)". **[docs-only]** availability rules and behavior of `auto` are documented extensively (sandbox requirement, business/enterprise exclusion, Shift+Tab cycling order default > accept-edits > auto > plan).

## 9. Permission and sandbox options

- `--dangerously-skip-permissions` (root; also on `acp`): root help — "Auto-approve all tool permission requests without prompting"; acp help — "Auto-approve all tool permission requests". The captured help states no scope limits. **[docs-only]** headless docs warning: "--dangerously-skip-permissions approves all tool calls, including file writes and command execution. Prefer scoped permissions.allow rules unless you fully trust the prompt and environment." **Label: unsafe.** It does not guarantee safe unattended operation — it removes all confirmation gates; do not recommend broad bypass for unattended runs.
- `--sandbox` (root; also on `acp`): "Run in a sandbox with terminal restrictions enabled". **[docs-only]**: "Run with terminal sandbox restrictions enabled (in v1.4.4+, no effect if the sandbox isn't available on your machine)"; docs "Terminal sandbox" feature; settings key `enableTerminalSandbox` ("Restricts all local execution commands launched by agents to OS containment rings"). The help does not enumerate what the restrictions block.
- `--mode` (root): "accept-edits, auto, plan" — execution-mode permission presets. **[docs-only]** semantics: `accept-edits` auto-approves workspace file edits; `auto` (conditions above) "auto-approves workspace edits, allows reading files outside the workspace without prompting in v1.5.14+… runs commands in the terminal sandbox by default"; `plan` "research and outline steps before writing code".
- `--settings` (root): "Settings for this session only, never saved: a JSON object of settings.json keys, inline or as a file path" — can inject permission settings per run. **[docs-only]** settings.json key `toolPermission` presets: "request-review" | "proceed-in-sandbox" | "always-proceed" | "strict" ("Deny rules apply in every mode"); `permissions` object with `allow`/`ask`/`deny` rules and `allowNonWorkspaceAccess` (default false). **Label for `always-proceed` and broad allow rules: unsafe; prefer scoped `action(target)` allow rules.**
- `conversations clean --yes/-y` ("Skip confirmation prompt") and `conversations compact --yes/-y` — destructive-action bypasses scoped to conversation cleanup (mitigated by `--dry-run` "Preview matched conversations without modifying disk" and `--keep-recent`).
- `install --skip-aliases` ("Bypasses shell profile alias purging") / `--skip-path` ("Bypasses shell profile PATH appending") — scoping flags for shell-profile modification.
- `acp --login` ("Log in with Google interactively, then exit (ACP terminal auth)") — auth entry point; not executed per safety rules.
- Not found in captured help: yolo-style alias; per-tool permission flags; tool-restriction flags on the root.

## 10. Automation and structured output

- Output flags (help-extracted): `--output-format` (text, json, stream-json; default text), `--input-format` (text, stream-json; default text; stream-json "reads one NDJSON message per line from stdin and runs a turn for each; it requires --output-format stream-json"), `--json-schema` (structured output; "only applicable to the final result" in stream-json), `--print-timeout` (default 0s), `usage --json` / `usage --output-format`.
- Session/conversation IDs: `--conversation` / `-r` / `--resume` ("Resume a previous conversation by ID"); `conversations list` (disk usage), `conversations clean [id...]`, `conversations compact [id...]`, `conversations compact --undo`. **[docs-only]** headless result envelope carries `conversation_id`, `status` (SUCCESS/ERROR/CANCELED/INTERRUPTED/INVALID/WAITING/RUNNING), `response`, `error`, `duration_seconds`, `num_turns`, `usage` counters.
- ACP: `agy acp` with `--stdio` ("Use stdio JSON-RPC transport (default)"), `--process-per-session` ("Serve each session from an isolated worker process"), `--worker` ("Serve a single session for an ACP front process (internal)"), `--ide-mcp-port` ("Port for host IDE tools MCP server (requires 'nc' in $PATH) (default 0)").
- Remote/automation: `--remote-control`, `remote-control` daemon (start/status/stop), `--remote-agent` + `--project`/`--new-project`, `mic-serve --addr` (default 127.0.0.1:4713).
- Exit codes: not documented in captured help; observed: `--help` exit 0 (stderr), `update --help` exit 2, `help --help` exit 1, plugin subcommand `--help` attempts exit 1 (uninstall exit 0). **[docs-only]** headless exit codes: "A successful run exits 0"; "a run that isn't already authenticated exits with" non-zero in CI without a terminal; malformed stream input → "ERROR result, session ends" with exit 2 (unrecognized event name / CLI-handled slash command) or exit 1 (missing event field, invalid JSON, non-text block); permission soft-denials "the run continues, exits 0, and prints a notice to stderr"; unknown `--model` "exits non-zero with an ERROR status".
- Hooks: not found in captured help. **[docs-only]** docs reference "Lifecycle hooks" (feature docs) and `/hooks` slash command; no `agy` subcommand exposes them.

## 11. Limitations and unknowns

- Confirmed-by-help: 34 distinct commands (root + 13 level-1 + 20 level-2 incl. the plugin help entry), 2 aliases (`agents`, `plugins`); all root flags; acp flag list; conversations/mcp/remote-control/plugin children; `--input-format`/`--output-format`/`--print-timeout`/`--add-dir` defaults.
- Docs-only: settings.json permission model (`toolPermission` presets incl. `always-proceed`, `permissions.allow/ask/deny`, `allowNonWorkspaceAccess`, `enableTerminalSandbox`, `agentMode`); headless exit codes and result envelope; `auto` mode availability rules; `usage` v1.5.22+ note; update subcommand description; lifecycle hooks; `gcli-migration` page exists (not fetched in depth).
- not-found-in-help: no `--variant`; no share-URL flags; no hooks subcommand; no exit-code table; no default TUI documentation line; plugin subcommand help (list/import/install/uninstall/enable/disable/link).
- help failed (captured): `agy update --help` (exit 2, bare "Usage of update:"); `agy help help` / `agy help --help` (exit 1); `plugin list|import|install|enable|disable|link --help` (exit 1, treated as argument); `plugin uninstall --help` executed a no-op uninstall (exit 0, stdout).
- needs-testing: whether `--settings` accepts file paths vs inline JSON identically; `stream-json` envelope shapes (docs-only); `acp` handshake; `mic-serve` pairing; `update` actual upgrade path (never run beyond the accidental check).
- unknown: defaults of most root flags (help states none besides the four listed); semantics of `--worker`/`--use_stubby_auth`/`--is_google3_workspace` (internal/Google-internal, undocumented beyond help strings).
- Quirks observed: **all `agy` help output goes to stderr**; `agy --version` prints `1.5.25` to stdout; `agy help --help` error message says "unknown subcommand: --help"; `plugin uninstall --help` performed a side effect; `update --help` exits 2 with an empty flag list; duplicate snake_case/kebab-case flag spellings on `acp` (`--app-data-dir`/`--app_data_dir`, `--disable-telemetry`/`--disable_telemetry`, `--gemini-dir`/`--gemini_dir`, `--ide-mcp-port`/`--ide_mcp_port`) and deprecated `--is_google_internal`.

## 12. Command coverage checklist

Status legend: help-extracted = captured help parsed (stderr unless noted); help-extracted (alternative mechanism) = also verified via `agy help <sub>`; help failed = --help did not yield a usable help surface.

| Command | Help invocation(s) attempted | Status | Notes |
|---|---|---|---|
| agy (root) | `agy --help`; `agy help` | help-extracted | stderr; also `agy --version` captured (stdout `1.5.25`) |
| agy acp | `agy acp --help`; `agy help acp` | help-extracted (alternative mechanism) | both exit 0 |
| agy agent | `agy agent --help` | help-extracted | alias `agents` (captured) |
| agy agents | `agy agents --help` | help-extracted | alias of `agent` |
| agy changelog | `agy changelog --help` | help-extracted | |
| agy conversations | `agy conversations --help` | help-extracted | |
| agy conversations list | `agy conversations list --help` | help-extracted | |
| agy conversations clean | `agy conversations clean --help` | help-extracted | |
| agy conversations compact | `agy conversations compact --help` | help-extracted | |
| agy help | `agy help`; `agy help --help`; `agy help help`; `agy help acp`; `agy help update` | help-extracted (bare form); help failed (`--help` on itself exit 1; `help update` exit 2 mirrors update) | |
| agy install | `agy install --help` | help-extracted | modifies shell profiles; not run |
| agy mcp | `agy mcp --help` | help-extracted | |
| agy mcp add | `agy mcp add --help` | help-extracted | richest leaf help (examples) |
| agy mcp remove | `agy mcp remove --help` | help-extracted | |
| agy mcp list | `agy mcp list --help` | help-extracted | |
| agy mcp enable | `agy mcp enable --help` | help-extracted | |
| agy mcp disable | `agy mcp disable --help` | help-extracted | |
| agy mic-serve | `agy mic-serve --help` | help-extracted | not run |
| agy models | `agy models --help` | help-extracted | listing not run |
| agy plugin | `agy plugin --help`; `agy plugins --help` | help-extracted | alias `plugins` captured |
| agy plugin list | `agy plugin list --help` | help failed | exit 1: "unknown list option \\"--help\\": only --json is supported" |
| agy plugin import | `agy plugin import --help` | help failed | exit 1: treated as source/path |
| agy plugin install | `agy plugin install --help` | help failed | exit 1: "install target must be a directory" |
| agy plugin uninstall | `agy plugin uninstall --help` | help failed | exit 0 but EXECUTED: printed `Uninstalled plugin "--help"` (no-op against nonexistent name) |
| agy plugin enable | `agy plugin enable --help` | help failed | exit 1: treated as plugin name |
| agy plugin disable | `agy plugin disable --help` | help failed | exit 1: treated as plugin name |
| agy plugin validate | `agy plugin validate --help` | help-extracted | full help with flags and exit semantics |
| agy plugin link | `agy plugin link --help` | help failed | exit 1: "link requires marketplace name and target" |
| agy plugin help | (listed in `agy plugin --help` capture) | no separate help available | "Show this help" — the help mechanism itself; no separate surface to capture |
| agy remote-control | `agy remote-control --help` | help-extracted | |
| agy remote-control start | `agy remote-control start --help` | help-extracted | daemon not started |
| agy remote-control status | `agy remote-control status --help` | help-extracted | not run |
| agy remote-control stop | `agy remote-control stop --help` | help-extracted | not run |
| agy update | `agy update --help`; `agy help update` | help failed | both exit 2, only "Usage of update:"; **see deviation note**: `agy update help` probe performed a read-only update check ("already on the latest version"); no install occurred |
| agy usage | `agy usage --help` | help-extracted | not run |

Counts: 34 distinct commands + 2 aliases discovered (root + 13 level-1 + 20 level-2, the level-2 total including the `plugin help` entry); 25 help-extracted (incl. root and 2 via alternative mechanism); 1 no-separate-help (`agy plugin help` — it IS the help mechanism, listed in captured plugin help); 8 help-failed on `--help` (update + 7 plugin subcommands, of which plugin uninstall produced a side effect instead of help).

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **41** (31 succeeded, 10 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ agy --version`

- Exit code: `0` · succeeded · duration 0.13 s · stdout 7 B · stderr 0 B

````text
1.5.25
````

`$ agy --help`

- Exit code: `0` · succeeded · duration 0.12 s · stdout 0 B · stderr 3560 B

````text
Usage of agy:
  --add-dir                       Add a directory to the workspace (repeatable) (default [])
  --agent                         Agent for the current CLI session
  -c                              Short alias for --continue
  --continue                      Continue the most recent conversation
  --conversation                  Resume a previous conversation by ID
  --dangerously-skip-permissions  Auto-approve all tool permission requests without prompting
  --disable-slash-commands        Disable slash command and skill expansion in print mode
  --effort                        Reasoning effort for the current CLI session (low|medium|high|xhigh|max)
  -i                              Short alias for --prompt-interactive
  --input-format                  Input format for print mode (text, stream-json). stream-json reads one NDJSON message per line from stdin and runs a turn for each; it requires --output-format stream-json (default text)
  --json-schema                   Optional JSON schema string or path to a schema file to enforce structured output (for stream-json, only applicable to the final result)
  --log-file                      Override CLI log file path
  --mode                          Set the agent execution mode for this session (accept-edits, auto, plan)
  --model                         Model for the current CLI session
  --new-project                   Create a new project for this session
  --output-format                 Output format for print mode (text, json, stream-json) (default text)
  -p                              Short alias for --print
  --print                         Run a single prompt non-interactively and print the response
  --print-timeout                 Optional time limit for print mode; 0 waits until the turn completes (default 0s)
  --project                       Project ID or project name for the current CLI session
  --prompt                        Alias for --print
  --prompt-interactive            Run an initial prompt interactively and continue the session
  -r                              Short alias for --conversation
  --remote-agent                  Run this session's conversations using remote agents; --project then names a remote project by ID or name, otherwise they open in this machine's default remote project
  --remote-control                Create a remote connection for the CLI session on start up
  --resume                        Alias for --conversation
  --sandbox                       Run in a sandbox with terminal restrictions enabled
  --settings                      Settings for this session only, never saved: a JSON object of settings.json keys, inline or as a file path

Available subcommands:
  acp             Start the Agent Client Protocol (ACP) stdio server
  agent           List available agents
  agents          List available agents
  changelog       Show changelog and release notes
  conversations   Manage saved conversations (list, clean, compact)
  help            Show help for subcommands
  install         Configure environment paths and shell settings
  mcp             Manage MCP servers (add, remove, list, enable, disable)
  mic-serve       Serve this machine's microphone to a CLI on another host
  models          List available models
  plugin          Manage plugins (install, uninstall, list, enable, disable)
  plugins         Alias for plugin
  remote-control  Connect this machine to web/mobile Remote Control (start, status, stop)
  update          Update CLI
  usage           Show account quota usage
````

`$ agy acp --help`

- Exit code: `0` · succeeded · duration 0.48 s · stdout 0 B · stderr 2254 B

````text
Usage: agy acp [flags]

Start the Agent Client Protocol (ACP) stdio server

Flags:
  --add-dir                         Add a directory to the workspace (repeatable) (default [])
  --agent                           Agent for the ACP session
  --app-data-dir                    Path where application data is stored (default antigravity-cli)
  --app_data_dir                    Path where application data is stored (default antigravity-cli)
  --cli_dir_name                    Subdirectory under app_data_dir for CLI settings and logs
  --cli_log_file                    Override ACP log file path
  --cloud_code_endpoint             CCPA API URL (default https://daily-cloudcode-pa.googleapis.com)
  --dangerously-skip-permissions    Auto-approve all tool permission requests
  --disable-telemetry               If true, disable telemetry
  --disable_telemetry               If true, disable telemetry
  --gemini-dir                      Path where Gemini files are stored (default .gemini)
  --gemini_dir                      Path where Gemini files are stored (default .gemini)
  -h                                Show help
  --help                            Show help
  --ide-mcp-port                    Port for host IDE tools MCP server (requires 'nc' in $PATH) (default 0)
  --ide_mcp_port                    Port for host IDE tools MCP server (requires 'nc' in $PATH) (default 0)
  --include-default-customizations  Include default customizations (default true)
  --is_google3_workspace            Whether running in Google environment
  --is_google_internal              Deprecated: use is_google3_workspace
  --log-file                        Override ACP log file path
  --login                           Log in with Google interactively, then exit (ACP terminal auth)
  --override_user_agent_name        Override user agent name for HTTP requests
  --process-per-session             Serve each session from an isolated worker process
  --sandbox                         Run in a sandbox with terminal restrictions enabled
  --stdio                           Use stdio JSON-RPC transport (default)
  --use_stubby_auth                 Use LOAS auth
  --worker                          Serve a single session for an ACP front process (internal)
````

`$ agy agent --help`

- Exit code: `0` · succeeded · duration 0.39 s · stdout 0 B · stderr 96 B

````text
Usage: agy agent [flags]

List available agents

Flags:
  -h      Show help
  --help  Show help
````

`$ agy changelog --help`

- Exit code: `0` · succeeded · duration 0.46 s · stdout 0 B · stderr 111 B

````text
Usage: agy changelog [flags]

Show changelog and release notes

Flags:
  -h      Show help
  --help  Show help
````

`$ agy conversations --help`

- Exit code: `0` · succeeded · duration 0.35 s · stdout 0 B · stderr 322 B

````text
Usage: agy conversations <subcommand> [flags] [args]

Available subcommands:
  list     List saved conversations and disk usage
  clean    Delete old or specific saved conversations
  compact  Shrink idle conversations, keeping the originals as backups

Run "agy conversations <subcommand> --help" for flags and examples.
````

`$ agy help --help`

- Exit code: `1` · failed · duration 0.39 s · stdout 0 B · stderr 34 B

````text
Error: unknown subcommand: --help
````

`$ agy install --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 0 B · stderr 314 B

````text
Usage: agy install [flags]

Configure environment paths and shell settings

Flags:
  --dir           Custom directory target to configure PATH for
  -h              Show help
  --help          Show help
  --skip-aliases  Bypasses shell profile alias purging
  --skip-path     Bypasses shell profile PATH appending
````

`$ agy mcp --help`

- Exit code: `0` · succeeded · duration 0.25 s · stdout 0 B · stderr 350 B

````text
Usage: agy mcp <subcommand> [flags] [args]

Available subcommands:
  add      Add or update an MCP server configuration
  remove   Remove an MCP server configuration
  list     List all configured MCP servers
  enable   Enable an MCP server
  disable  Disable an MCP server

Run "agy mcp <subcommand> --help" for flags, argument rules, and examples.
````

`$ agy mic-serve --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 0 B · stderr 212 B

````text
Usage: agy mic-serve [flags]

Serve this machine's microphone to a CLI on another host

Flags:
  --addr  Address to listen on; keep it on loopback (default 127.0.0.1:4713)
  -h      Show help
  --help  Show help
````

`$ agy models --help`

- Exit code: `0` · succeeded · duration 0.25 s · stdout 0 B · stderr 97 B

````text
Usage: agy models [flags]

List available models

Flags:
  -h      Show help
  --help  Show help
````

`$ agy plugin --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 0 B · stderr 697 B

````text
Usage: agy plugin <command> [arguments]

Commands:
  list [--json]          List installed plugins
  import [source]        Import plugins from gemini or claude
  install <target>       Install a plugin (supports plugin[@marketplace])
  uninstall <name>       Uninstall a plugin
  enable <name>          Enable a plugin
  disable <name>         Disable a plugin
  validate [target] [--strict] [--json]
                         Check a plugin's manifest and files: a directory,
                         a .zip, a URL, or the plugins of a marketplace.json
                         (see validate --help)
  link <mp> <target>     Generate link to a marketplace
  help                   Show this help
````

`$ agy remote-control --help`

- Exit code: `0` · succeeded · duration 0.22 s · stdout 0 B · stderr 257 B

````text
Usage: agy remote-control <subcommand>

Available subcommands:
  start    Register and start the remote-control daemon
  status   Show the daemon's status
  stop     Stop the daemon and unregister it

Run "agy remote-control <subcommand> --help" for flags.
````

`$ agy update --help`

- Exit code: `2` · failed · duration 0.25 s · stdout 0 B · stderr 17 B

````text
Usage of update:
````

`$ agy usage --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 0 B · stderr 230 B

````text
Usage: agy usage [flags]

Show account quota usage

Flags:
  -h               Show help
  --help           Show help
  --json           Shorthand for --output-format json
  --output-format  Output format (text, json, stream-json)
````

`$ agy help update`

- Exit code: `2` · failed · duration 0.34 s · stdout 0 B · stderr 17 B

````text
Usage of update:
````

`$ agy help help`

- Exit code: `1` · failed · duration 0.36 s · stdout 0 B · stderr 34 B

````text
Error: unknown subcommand: --help
````

`$ agy update help`

- Exit code: `0` · succeeded · duration 1.06 s · stdout 92 B · stderr 0 B

````text
⟳ Checking for updates... (current version 1.5.25)
✓ You are already on the latest version.
````

`$ agy agents --help`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 0 B · stderr 96 B

````text
Usage: agy agent [flags]

List available agents

Flags:
  -h      Show help
  --help  Show help
````

`$ agy plugins --help`

- Exit code: `0` · succeeded · duration 0.37 s · stdout 0 B · stderr 697 B

````text
Usage: agy plugin <command> [arguments]

Commands:
  list [--json]          List installed plugins
  import [source]        Import plugins from gemini or claude
  install <target>       Install a plugin (supports plugin[@marketplace])
  uninstall <name>       Uninstall a plugin
  enable <name>          Enable a plugin
  disable <name>         Disable a plugin
  validate [target] [--strict] [--json]
                         Check a plugin's manifest and files: a directory,
                         a .zip, a URL, or the plugins of a marketplace.json
                         (see validate --help)
  link <mp> <target>     Generate link to a marketplace
  help                   Show this help
````

`$ agy conversations list --help`

- Exit code: `0` · succeeded · duration 0.22 s · stdout 0 B · stderr 245 B

````text
Usage: agy conversations list [flags]

List saved conversations and disk usage

Flags:
  -h       Show help
  --help   Show help
  --limit  Maximum conversations to show (0 for all) (default 20)
  --sort   Sort order: size or age (default size)
````

`$ agy conversations clean --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 0 B · stderr 538 B

````text
Usage: agy conversations clean [flags] [id...]

Delete old or specific saved conversations

Flags:
  --dry-run      Preview matched conversations without modifying disk
  -h             Show help
  --help         Show help
  --keep-recent  Always keep the N most recently modified conversations (default 0)
  --min-size     Match conversations at least this size (e.g. 50MB, 1GB)
  --older-than   Match conversations older than duration (e.g. 30d, 2w, 24h)
  -y             Short alias for --yes
  --yes          Skip confirmation prompt
````

`$ agy conversations compact --help`

- Exit code: `0` · succeeded · duration 0.29 s · stdout 0 B · stderr 497 B

````text
Usage: agy conversations compact [flags] [id...]

Shrink idle conversations, keeping the originals as backups

Flags:
  --delete-backups  Delete pre-compact backups (all, or only the given IDs)
  --dry-run         Preview matched conversations without modifying disk
  -h                Show help
  --help            Show help
  --undo            Restore the given conversations from their pre-compact backups
  -y                Short alias for --yes
  --yes             Skip confirmation prompt
````

`$ agy mcp add --help`

- Exit code: `0` · succeeded · duration 0.29 s · stdout 0 B · stderr 1156 B

````text
Usage: agy mcp add [flags] <name> <commandOrUrl> [args...]

Add or update an MCP server configuration

Flags:
  -H        Short alias for --header (default [])
  -e        Short alias for --env (default [])
  --env     Environment variable KEY=value (repeatable) (default [])
  -h        Show help
  --header  HTTP header Key: Value (repeatable) (default [])
  --help    Show help
  -t        Short alias for --type (default stdio)
  --type    Server type: 'stdio' or 'http' (default stdio)

Arguments:
  <name>          Unique name for the server.
  <commandOrUrl>  Executable for a stdio server, or the URL for an http server.
  [args...]       Arguments passed to the stdio command.

Notes:
  Flags must come before <name>; a flag placed after it is rejected.
  http/https URLs are detected automatically, so --type is usually unnecessary.
  Use -- before the command to pass a command or args that begin with '-'.

Examples:
  agy mcp add fs npx -y @modelcontextprotocol/server-filesystem /work
  agy mcp add --header "Authorization: Bearer TOKEN" api https://example.com/mcp
  agy mcp add --env GITHUB_TOKEN=xxx gh -- docker run -i ghcr.io/github/mcp
````

`$ agy mcp remove --help`

- Exit code: `0` · succeeded · duration 0.22 s · stdout 0 B · stderr 121 B

````text
Usage: agy mcp remove <name> [flags]

Remove an MCP server configuration

Flags:
  -h      Show help
  --help  Show help
````

`$ agy mcp list --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 0 B · stderr 109 B

````text
Usage: agy mcp list [flags]

List all configured MCP servers

Flags:
  -h      Show help
  --help  Show help
````

`$ agy mcp enable --help`

- Exit code: `0` · succeeded · duration 0.23 s · stdout 0 B · stderr 107 B

````text
Usage: agy mcp enable <name> [flags]

Enable an MCP server

Flags:
  -h      Show help
  --help  Show help
````

`$ agy mcp disable --help`

- Exit code: `0` · succeeded · duration 0.25 s · stdout 0 B · stderr 109 B

````text
Usage: agy mcp disable <name> [flags]

Disable an MCP server

Flags:
  -h      Show help
  --help  Show help
````

`$ agy remote-control start --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 0 B · stderr 302 B

````text
Usage: agy remote-control start [flags]

Register and start the remote-control daemon

Flags:
  -h         Show help
  --help     Show help
  --name     Set this machine's instance name shown in Remote Control
  --session  Register the daemon login-scoped (stops at logout) instead of starting at boot
````

`$ agy remote-control status --help`

- Exit code: `0` · succeeded · duration 0.25 s · stdout 0 B · stderr 115 B

````text
Usage: agy remote-control status [flags]

Show the daemon's status

Flags:
  -h      Show help
  --help  Show help
````

`$ agy remote-control stop --help`

- Exit code: `0` · succeeded · duration 0.27 s · stdout 0 B · stderr 122 B

````text
Usage: agy remote-control stop [flags]

Stop the daemon and unregister it

Flags:
  -h      Show help
  --help  Show help
````

`$ agy plugin list --help`

- Exit code: `1` · failed · duration 0.21 s · stdout 0 B · stderr 62 B

````text
Error: unknown list option "--help": only --json is supported
````

`$ agy plugin import --help`

- Exit code: `1` · failed · duration 0.21 s · stdout 0 B · stderr 53 B

````text
Error: unknown import source or invalid path: --help
````

`$ agy plugin install --help`

- Exit code: `1` · failed · duration 0.26 s · stdout 0 B · stderr 50 B

````text
Error: install target must be a directory: --help
````

`$ agy plugin uninstall --help`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 28 B · stderr 0 B

````text
Uninstalled plugin "--help"
````

`$ agy plugin enable --help`

- Exit code: `1` · failed · duration 0.29 s · stdout 0 B · stderr 44 B

````text
Error: plugin "--help" not found or invalid
````

`$ agy plugin disable --help`

- Exit code: `1` · failed · duration 0.31 s · stdout 0 B · stderr 44 B

````text
Error: plugin "--help" not found or invalid
````

`$ agy plugin validate --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 0 B · stderr 1199 B

````text
Usage: agy plugin validate [target] [--strict] [--json]

Checks a plugin the way the plugin loader reads it, and reports the files and
fields that the loader skips or ignores.

Arguments:
  target      One of (default: the current directory):
              - a plugin directory, or its plugin.json
              - a .zip of a plugin, as a file or an https URL
              - a github.com repository URL; for a plugin in a subfolder,
                https://github.com/<owner>/<repo>/tree/<branch>/<path>
              - a marketplace.json, as a file or an https URL, to check
                every plugin the catalog lists
              A zip or a repository is fetched to a temporary folder and only
              read: nothing in it is installed or run.

Flags:
  --strict    Also fail on warnings
  --json      Print the report as JSON
  -h, --help  Show this help

Each finding is an error (the loader skips a file or the plugin, or an item
can never work), a warning (a field or file is ignored or falls back to a
default, or the plugin marketplace in Antigravity can't build or list the
plugin) or a note (how the plugin loads). Exits non-zero if there are errors,
or warnings with --strict.
````

`$ agy plugin link --help`

- Exit code: `1` · failed · duration 0.21 s · stdout 0 B · stderr 49 B

````text
Error: link requires marketplace name and target
````

`$ agy help`

- Exit code: `0` · succeeded · duration 0.23 s · stdout 0 B · stderr 3560 B

````text
Usage of agy:
  --add-dir                       Add a directory to the workspace (repeatable) (default [])
  --agent                         Agent for the current CLI session
  -c                              Short alias for --continue
  --continue                      Continue the most recent conversation
  --conversation                  Resume a previous conversation by ID
  --dangerously-skip-permissions  Auto-approve all tool permission requests without prompting
  --disable-slash-commands        Disable slash command and skill expansion in print mode
  --effort                        Reasoning effort for the current CLI session (low|medium|high|xhigh|max)
  -i                              Short alias for --prompt-interactive
  --input-format                  Input format for print mode (text, stream-json). stream-json reads one NDJSON message per line from stdin and runs a turn for each; it requires --output-format stream-json (default text)
  --json-schema                   Optional JSON schema string or path to a schema file to enforce structured output (for stream-json, only applicable to the final result)
  --log-file                      Override CLI log file path
  --mode                          Set the agent execution mode for this session (accept-edits, auto, plan)
  --model                         Model for the current CLI session
  --new-project                   Create a new project for this session
  --output-format                 Output format for print mode (text, json, stream-json) (default text)
  -p                              Short alias for --print
  --print                         Run a single prompt non-interactively and print the response
  --print-timeout                 Optional time limit for print mode; 0 waits until the turn completes (default 0s)
  --project                       Project ID or project name for the current CLI session
  --prompt                        Alias for --print
  --prompt-interactive            Run an initial prompt interactively and continue the session
  -r                              Short alias for --conversation
  --remote-agent                  Run this session's conversations using remote agents; --project then names a remote project by ID or name, otherwise they open in this machine's default remote project
  --remote-control                Create a remote connection for the CLI session on start up
  --resume                        Alias for --conversation
  --sandbox                       Run in a sandbox with terminal restrictions enabled
  --settings                      Settings for this session only, never saved: a JSON object of settings.json keys, inline or as a file path

Available subcommands:
  acp             Start the Agent Client Protocol (ACP) stdio server
  agent           List available agents
  agents          List available agents
  changelog       Show changelog and release notes
  conversations   Manage saved conversations (list, clean, compact)
  help            Show help for subcommands
  install         Configure environment paths and shell settings
  mcp             Manage MCP servers (add, remove, list, enable, disable)
  mic-serve       Serve this machine's microphone to a CLI on another host
  models          List available models
  plugin          Manage plugins (install, uninstall, list, enable, disable)
  plugins         Alias for plugin
  remote-control  Connect this machine to web/mobile Remote Control (start, status, stop)
  update          Update CLI
  usage           Show account quota usage
````

`$ agy help acp`

- Exit code: `0` · succeeded · duration 0.25 s · stdout 0 B · stderr 2254 B

````text
Usage: agy acp [flags]

Start the Agent Client Protocol (ACP) stdio server

Flags:
  --add-dir                         Add a directory to the workspace (repeatable) (default [])
  --agent                           Agent for the ACP session
  --app-data-dir                    Path where application data is stored (default antigravity-cli)
  --app_data_dir                    Path where application data is stored (default antigravity-cli)
  --cli_dir_name                    Subdirectory under app_data_dir for CLI settings and logs
  --cli_log_file                    Override ACP log file path
  --cloud_code_endpoint             CCPA API URL (default https://daily-cloudcode-pa.googleapis.com)
  --dangerously-skip-permissions    Auto-approve all tool permission requests
  --disable-telemetry               If true, disable telemetry
  --disable_telemetry               If true, disable telemetry
  --gemini-dir                      Path where Gemini files are stored (default .gemini)
  --gemini_dir                      Path where Gemini files are stored (default .gemini)
  -h                                Show help
  --help                            Show help
  --ide-mcp-port                    Port for host IDE tools MCP server (requires 'nc' in $PATH) (default 0)
  --ide_mcp_port                    Port for host IDE tools MCP server (requires 'nc' in $PATH) (default 0)
  --include-default-customizations  Include default customizations (default true)
  --is_google3_workspace            Whether running in Google environment
  --is_google_internal              Deprecated: use is_google3_workspace
  --log-file                        Override ACP log file path
  --login                           Log in with Google interactively, then exit (ACP terminal auth)
  --override_user_agent_name        Override user agent name for HTTP requests
  --process-per-session             Serve each session from an isolated worker process
  --sandbox                         Run in a sandbox with terminal restrictions enabled
  --stdio                           Use stdio JSON-RPC transport (default)
  --use_stubby_auth                 Use LOAS auth
  --worker                          Serve a single session for an ACP front process (internal)
````


# OpenCode — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | OpenCode |
| Vendor | Anomaly (OpenCode project) |
| Executable name | `opencode` |
| Installed version | `2.4.5` |
| Executable path | `/home/z/.npm-global/bin/opencode` |
| Official website | https://opencode.ai |
| Official documentation | https://opencode.ai/docs |
| Source repository | https://github.com/anomalyco/opencode |
| Package / distribution channel | npm: @opencode/cli@2.4.5 (registry.npmjs.org) |
| Runtime requirement | Self-contained native binary (postinstall selects the platform build); Node.js not required at runtime |
| Identity verification | `opencode --version` → `opencode v2.4.5` |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- Official installer: `curl -fsSL https://opencode.ai/v2/install | bash`
- npm: `npm install -g @opencode/cli` (officially documented; the npm package uses a postinstall script to select the native binary — Bun/pnpm installs must explicitly allow the script)
- Homebrew, AUR, mise, standalone binaries are also documented.
- Legacy note: the V1 line was distributed as the npm package `opencode-ai` (1.x); V2 documentation instructs removing it before installing `@opencode/cli`. It was not present in this environment.

### Method used in this environment
```bash
npm install -g @opencode/cli@latest
```
- Source: official npm registry, package `@opencode/cli` (publisher: the OpenCode project).
- Package manager: npm 11.21.3, user prefix `/home/z/.npm-global`.
- Result: version 2.4.5; `opencode --version` and the complete help extraction succeeded.

### Dependencies and PATH
- None beyond the bundled binary. `/home/z/.npm-global/bin` already on `PATH`.

### Caveats
- npm reported that the package's `postinstall` script (`node ./postinstall.mjs`) was not executed because of this environment's npm `allowScripts` policy. The native binary is bundled in the tarball and the CLI was verified functional across all 54 help captures.

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.npm-global/bin/opencode` |
| Resolved target | /home/z/.npm-global/lib/node_modules/@opencode/cli/bin/opencode.exe (native ELF binary bundled in the npm package) |
| Installed version | `2.4.5` |
| Package | npm: @opencode/cli@2.4.5 (registry.npmjs.org) |
| Help transcript | 54 invocations (54 succeeded, 0 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

- **Default invocation** — captured root help usage is `opencode <subcommand> [flags] [<directory>]` with the argument `directory string    Directory to start OpenCode in (optional)`. The help itself does not say what a bare `opencode` does; **[docs-only]**: "Run the CLI in a project to open the full-screen terminal interface: `opencode`", optionally `opencode ~/code/my-project` to work in a different project (docs also list suggested terminals Ghostty/WezTerm/Alacritty/Kitty and truecolor support).
- **Minimal interactive interface** — `opencode mini` (help: "Start the minimal interactive interface"), with session-resume, replay, model, agent, and prompt flags. **[docs-only]**: "Use opencode mini to start OpenCode's minimal interactive interface instead of the full-screen TUI."
- **Non-interactive single prompt** — `opencode run [message...]` (help: "Run OpenCode with a message"). **[docs-only]**: "Use opencode run to submit a prompt without opening the interactive interface. It is designed for scripts, CI jobs, and other workflows that need model output directly in the terminal."
- **Session resume/share options** (help-extracted): `--continue, -c` (root, mini, run: "Continue the last session"), `--session, -s string` (root/mini/run: "Session ID to continue, or to create if it does not exist"), run/mini `--fork` ("Fork the session before continuing" / "Fork the session when continuing"), run `--worktree, -w [=name]` ("Start a new session in a new git worktree, optionally with this name"), run `--title string` (session title), run `--archived` ("Create the session archived so it stays out of session lists (useful for scripted or CI runs)"), mini `--replay` ("Restore session history on resume and resize (disable with --no-replay)") and `--replay-limit integer` ("Limit replay to the newest N messages (default: 200)"). Session management lives under `opencode session` (list/delete/export/import). No share-URL flag appears in any captured help; **[docs-only]** shareable usage statistics exist via `opencode stats` ("Show shareable usage statistics").
- **Server/headless modes** (help-extracted): root flags `--standalone` ("Run with a private server instead of the background service") and `--server string` ("Connect to a server URL instead of the background service") also appear in the GLOBAL FLAGS block of server-touching subcommands (api, auth, models, stats, session, reload, machine). `opencode serve` = "Start the v2 API and web server" (flags `--hostname`, `--port`, `--cors` repeatable, `--service`, `--stdio`); `opencode acp` = "Start an Agent Client Protocol server" (`--login` = "Run auth login instead of starting the server"); `opencode service` = "Manage the background server" (start/restart/status/stop/get/set/unset); `opencode pair` = "Print one-time links to connect a browser or app"; `opencode machine` = "Manage remote machines". **[docs-only]**: "By default, OpenCode discovers or starts one shared background server for your user account… which owns sessions, configuration, integrations, permissions, and tool execution"; `opencode --server http://localhost:4096` is the documented example URL; `opencode service set disabled true` disables the shared service, "Pairing requires the shared service and is unavailable while it is disabled."
- **Output handling** (help-extracted): `run --format choice` (choices: default, json); `stats --json` ("Output statistics as JSON"); `session list --format choice` (choices: table, json); `auth list --format choice` (choices: default, json); `session export` ("Export session data as JSON", `--sanitize` = "Redact sensitive transcript and file data"); `session import <file>` accepts "JSON file or URL"; `auth export` prints stored credentials "as JSON". `--print-logs` prints "logs to stderr (server logs require --standalone)".

## 5. Global options

Root command options from `opencode --help` (FLAGS block). No defaults are stated in the captured help for any of them.

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `--standalone` | none | "Run with a private server instead of the background service" | Unknown | Also listed as a global flag on api/auth/models/stats/session/reload/machine |
| `--server` | string | "Connect to a server URL instead of the background service" | Unknown | **[docs-only]** example: `--server http://localhost:4096` |
| `--auto` | none | "Auto-approve permissions that are not explicitly denied" | Unknown | Permission bypass; see Permission section |
| `--continue`, `-c` | none | "Continue the last session" | Unknown | Also on `run` and `mini` |
| `--session`, `-s` | string | "Session ID to continue, or to create if it does not exist" | Unknown | — |
| `--prompt`, `-p` | string | "Prompt to use" | Unknown | — |

GLOBAL FLAGS block (shown in every captured help):

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `--help`, `-h` | none | "Show help information" | — | Exit 0, stdout |
| `--version`, `-v` | none | "Show version information" | — | Captured output: `opencode v2.4.5` |
| `--wizard` | none | "Start wizard mode for a command" | Unknown | — |
| `--completions` | `<bash\|zsh\|fish\|powershell\|sh\|pwsh>` | "Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)" | Unknown | — |
| `--log-level` | `<all\|trace\|debug\|info\|warn\|warning\|error\|fatal\|none>` | "Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)" | Unknown | — |
| `--print-logs` | none | "Print logs to stderr (server logs require --standalone)" | Unknown | — |

## 6. Complete command hierarchy

```
opencode [directory]                    CLI entry point (18 subcommands, 1 alias)
├── upgrade, update [target]            Upgrade to latest or specific version
├── uninstall                           Uninstall (keeps session data, config, state)
├── acp                                 Agent Client Protocol server
├── api <operation | method path...>    Request the running server
├── debug <subcommand>                  Debugging and troubleshooting tools
│   ├── agents                          List all agents
│   ├── config                          List configuration sources
│   ├── heap-dump                       Heap snapshot of the running server
│   └── paths [name]                    Show global paths (db, home, data, config,
│                                       cache, state, tmp, bin, log, repos)
├── auth <subcommand>                   manage integrations and credentials
│   ├── list                            list integrations and credentials
│   ├── login [target]                  connect an integration
│   ├── logout [target] [credential]    log out of a saved account
│   ├── export [target]                 print stored credentials (incl. secrets) as JSON
│   ├── import [file]                   import credentials exported by auth export
│   └── switch [target] [credential]    switch the active account for an integration
├── mcp <subcommand>                    Manage MCP (Model Context Protocol) servers
│   ├── list                            List configured MCP servers and their status
│   ├── add <name> [command...]         Add an MCP server to your configuration
│   ├── auth [name]                     Authenticate with an OAuth-capable remote MCP server
│   └── logout <name>                   Remove stored OAuth credentials for an MCP server
├── plugin <subcommand>                 Manage plugins
│   ├── list                            List plugins
│   ├── add <package>                   Install a plugin and add it to global configuration
│   ├── check [target]                  Check package plugins for updates
│   ├── update [target]                 Update package plugins
│   └── remove <package>                Remove a plugin from global configuration
├── models                              List all available models
├── stats                               Show shareable usage statistics
├── mini                                Start the minimal interactive interface
├── run [message...]                    Run OpenCode with a message
├── session <subcommand>                Manage sessions
│   ├── list                            List top-level sessions, newest first
│   ├── delete <sessionID>              Delete a session and its child sessions
│   ├── export [session]                Export session data as JSON
│   └── import <file>                   Import session data from a JSON file or URL
├── service <subcommand>                Manage the background server
│   ├── start                           Start the background server
│   ├── restart                         Restart the background server
│   ├── status                          Show background server status
│   ├── stop                            Stop the background server
│   ├── get [key] [name]                Get service configuration
│   ├── set <key> <value> [env-value]   Set service configuration
│   └── unset <key> [name]              Unset service configuration
├── reload                              Reload configuration
├── machine <subcommand>                Manage remote machines
│   ├── add <name>                      Add a machine and print a one-time join string
│   ├── list                            List machines
│   ├── remove <name>                   Remove a machine
│   └── update [name]                   Update a machine's worker
├── pair                                Print one-time links to connect a browser or app
└── serve                               Start the v2 API and web server
```

## 7. Detailed command reference

All option rows below quote the captured help verbatim. "Default: Unknown" means the captured help does not state a default.

### opencode (root)

- Purpose (help DESCRIPTION): "OpenCode command line interface". Usage: `opencode <subcommand> [flags] [<directory>]`.
- Arguments: `directory string` — "Directory to start OpenCode in (optional)".
- Flags: see **Global options** table above (`--standalone`, `--server`, `--auto`, `--continue/-c`, `--session/-s`, `--prompt/-p`) plus the GLOBAL FLAGS block.
- Children: 18 subcommands (see Command hierarchy). Alias: `upgrade` ↔ `update`.
- Notes: **[docs-only]** bare `opencode` opens the full-screen TUI; docs describe the shared background service model and `service set disabled true`.

### opencode upgrade (alias: update)

- Purpose: "Upgrade OpenCode to the latest or a specific version". Usage: `opencode upgrade [flags] [<target>]`.
- Arguments: `target string` — "Version to upgrade to (with or without a leading v) (optional)".
- Options: `--method, -m choice` — "Installation method to use (choices: curl, npm, pnpm, bun, yarn, vp, brew, winget)"; default Unknown.
- Notes: install/upgrade action — not executed in this documentation pass (help capture only).

### opencode uninstall

- Purpose: "Uninstall OpenCode, keeping session data, configuration, and state". Usage: `opencode uninstall [flags]`.
- Options: `--dry-run` — "Show what would be removed without removing"; `--force, -f` — "Skip confirmation prompts". Defaults Unknown.
- Notes: **[docs-only]** uninstall stops registered background services and persistent terminals; "Session data, configuration, and state are never removed."

### opencode acp

- Purpose: "Start an Agent Client Protocol server". Usage: `opencode acp [flags]`.
- Options: `--login` — "Run auth login instead of starting the server". Default Unknown.
- Notes: auth-adjacent (`--login` runs auth login); not executed live.

### opencode api

- Purpose: "Make a request to the running server". Usage: `opencode api [flags] <operation | method path...>`.
- Arguments: `operation | method path... string` — "OpenAPI operation ID, or an HTTP method followed by a path".
- Options: `--data, -d string` ("Request body"), `--header, -H string` ("Request header in name:value form"), `--param key=value` ("OpenAPI path or query parameter"). Defaults Unknown.
- Notes: GLOBAL FLAGS include `--standalone` and `--server string`.

### opencode debug

- Purpose: "Debugging and troubleshooting tools". Usage: `opencode debug <subcommand> [flags]`. Children: agents, config, heap-dump, paths.

### opencode debug agents

- Purpose: "List all agents". Usage: `opencode debug agents [flags]`. No command-specific flags.

### opencode debug config

- Purpose: "List configuration sources". Usage: `opencode debug config [flags]`. No command-specific flags.

### opencode debug heap-dump

- Purpose: "Write a heap snapshot of the running server and print its path". Usage: `opencode debug heap-dump [flags]`.
- Options: `--directory string` — "Directory to write the snapshot into instead of the server's log directory". Default Unknown.

### opencode debug paths

- Purpose: "Show global paths (data, config, cache, state)". Usage: `opencode debug paths [flags] [<name>]`.
- Arguments: `name choice` — "Print only one path: db, home, data, config, cache, state, tmp, bin, log, repos (optional)".
- Notes: **[docs-only]** the selector "prints only the path and a newline"; the database path "respects the release channel and OPENCODE_DB"; "This command does not start a server or open the database." Docs example: `sqlite3 "$(opencode debug paths db)"`.

### opencode auth

- Purpose: "manage integrations and credentials". Usage: `opencode auth <subcommand> [flags]`. Children: list, login, logout, export, import, switch. GLOBAL FLAGS include `--standalone`, `--server string`.

### opencode auth list

- Purpose: "list integrations and credentials". Options: `--format choice` — "Output format (choices: default, json)". Default Unknown.

### opencode auth login

- Purpose: "connect an integration". Usage: `opencode auth login [flags] [<target>]`.
- Arguments: `target string` — "Integration ID, name, or well-known provider URL (optional)".
- Options: `--method string` ("Authentication method ID"), `--answer string` ("Provider form answer (key=value; repeat for multiple fields)"). Defaults Unknown.
- Notes: credential entry — not executed live.

### opencode auth logout

- Purpose: "log out of a saved account". Usage: `opencode auth logout [flags] [<target>] [<credential>]`. Arguments: `target string` ("Integration ID or name (optional)"); `credential string` — "Credential ID or label (opens an account picker when omitted) (optional)". No command-specific options.

### opencode auth export

- Purpose: "print stored credentials, including secrets, as JSON". Usage: `opencode auth export [flags] [<target>]`. Arguments: `target string` — "Integration ID or name (exports every integration when omitted) (optional)". No command-specific options. Security-sensitive (prints secrets).

### opencode auth import

- Purpose: "import credentials exported by auth export". Usage: `opencode auth import [flags] [<file>]`. Arguments: `file string` — "JSON file to import (reads stdin when omitted) (optional)". No command-specific options.

### opencode auth switch

- Purpose: "switch the active account for an integration". Usage: `opencode auth switch [flags] [<target>] [<credential>]`. Arguments: `target string` ("Integration ID or name (optional)"); `credential string` ("Credential ID or label (opens an account picker when omitted) (optional)"). No command-specific options.

### opencode mcp

- Purpose: "Manage MCP (Model Context Protocol) servers". Usage: `opencode mcp <subcommand> [flags]`. Children: list, add, auth, logout.

### opencode mcp list

- Purpose: "List configured MCP servers and their status". Usage: `opencode mcp list [flags]`. No command-specific options.

### opencode mcp add

- Purpose: "Add an MCP server to your configuration". Usage: `opencode mcp add [flags] <name> [<command...>]`.
- Arguments: `name string` ("Name of the MCP server"); `command... string` — "Command and arguments for a local server, passed after -- (optional)".
- Options: `--url string` ("URL for a remote MCP server"), `--header key=value` ("HTTP header for a remote server, as name=value"), `--env key=value` ("Environment variable for a local server, as name=value"), `--global` ("Write to the global config instead of the project config"). Defaults Unknown.

### opencode mcp auth

- Purpose: "Authenticate with an OAuth-capable remote MCP server". Usage: `opencode mcp auth [flags] [<name>]`. Arguments: `name string` — "Name of the MCP server (optional)". No command-specific options. OAuth flow — not executed live.

### opencode mcp logout

- Purpose: "Remove stored OAuth credentials for an MCP server". Usage: `opencode mcp logout [flags] <name>`. Arguments: `name string` — "Name of the MCP server". No command-specific options.

### opencode plugin

- Purpose: "Manage plugins". Usage: `opencode plugin <subcommand> [flags]`. Children: list, add, check, update, remove.

### opencode plugin list

- Purpose: "List plugins". Options: `--builtin` — "Include built-in server plugins". Default Unknown.

### opencode plugin add

- Purpose: "Install a plugin and add it to the global configuration". Usage: `opencode plugin add [flags] <package>`. Arguments: `package string` — "npm registry or Git package specifier". No command-specific options. Install action — not executed live.

### opencode plugin check

- Purpose: "Check package plugins for updates". Usage: `opencode plugin check [flags] [<target>]`. Arguments: `target string` — "Configured package target (optional)". No command-specific options.

### opencode plugin update

- Purpose: "Update package plugins". Usage: `opencode plugin update [flags] [<target>]`. Arguments: `target string` — "Configured package target; omit to update all outdated plugins (optional)". No command-specific options.

### opencode plugin remove

- Purpose: "Remove a plugin from global configuration". Usage: `opencode plugin remove [flags] <package>`. Arguments: `package string` — "configured package specifier". No command-specific options.

### opencode models

- Purpose: "List all available models". Usage: `opencode models [flags]`. No command-specific options. GLOBAL FLAGS include `--standalone`, `--server string`.

### opencode stats

- Purpose: "Show shareable usage statistics". Usage: `opencode stats [flags]`.
- Options: `--days integer` ("Show the last N days; 0 means today"), `--year integer` ("Show a calendar year"), `--all` ("Show lifetime statistics"), `--project string` ("Filter by project ID, or use \".\" for the current project"), `--models` ("Show model usage"), `--tools` ("Show tool reliability"), `--cost` ("Show cost and token details"), `--full` ("Show every detailed section"), `--limit integer` ("Number of rows in detailed sections"), `--json` ("Output statistics as JSON"). All defaults Unknown.

### opencode mini

- Purpose: "Start the minimal interactive interface". Usage: `opencode mini [flags]`.
- Options: `--continue, -c` ("Continue the last session"), `--session, -s string` ("Session ID to continue, or to create if it does not exist"), `--fork` ("Fork the session when continuing"), `--replay` ("Restore session history on resume and resize (disable with --no-replay)"), `--replay-limit integer` ("Limit replay to the newest N messages (default: 200)"), `--model, -m string` ("Model to use in the format provider/model"), `--agent string` ("Agent to use"), `--prompt, -p string` ("Prompt to use"). Defaults Unknown except the replay limit's "(default: 200)" note.

### opencode run

- Purpose: "Run OpenCode with a message". Usage: `opencode run [flags] [<message...>]`.
- Arguments: `message... string` — "Message to send (optional)".
- Options: `--continue, -c` ("Continue the last session"), `--session, -s string` ("Session ID to continue, or to create if it does not exist"), `--fork` ("Fork the session before continuing"), `--worktree, -w [=name]` ("Start a new session in a new git worktree, optionally with this name"), `--model, -m string` ("Model to use in the format provider/model#variant"), `--agent string` ("Agent to use"), `--format choice` ("Output format (choices: default, json)"), `--file, -f string` ("File to attach to the message"), `--title string` ("Session title"), `--archived` ("Create the session archived so it stays out of session lists (useful for scripted or CI runs)"), `--thinking` ("Show thinking blocks"), `--auto` ("Auto-approve permissions that are not explicitly denied"). Defaults Unknown.

### opencode session

- Purpose: "Manage sessions". Usage: `opencode session <subcommand> [flags]`. Children: list, delete, export, import. GLOBAL FLAGS include `--standalone`, `--server string`.

### opencode session list

- Purpose: "List top-level sessions in the current project, newest first". Options: `--max-count, -n integer` ("Limit to N most recent sessions (default: 100)"), `--format choice` ("Output format (choices: table, json)").

### opencode session delete

- Purpose: "Delete a session and its child sessions". Usage: `opencode session delete [flags] <sessionID>`. Arguments: `sessionID string` — "Session ID to delete". No command-specific options.

### opencode session export

- Purpose: "Export session data as JSON". Usage: `opencode session export [flags] [<session>]`. Arguments: `session string` — "Session ID to export (optional)". Options: `--sanitize` — "Redact sensitive transcript and file data". Default Unknown.

### opencode session import

- Purpose: "Import session data from a JSON file or URL". Usage: `opencode session import [flags] <file>`. Arguments: `file string` — "JSON file or URL to import". Options: `--directory string` — "Directory in which to import the session". Default Unknown.

### opencode service

- Purpose: "Manage the background server". Usage: `opencode service <subcommand> [flags]`. Children: start, restart, status, stop, get, set, unset.

### opencode service start

- Purpose: "Start the background server". Usage: `opencode service start [flags]`. No command-specific options. Server action — not executed live.

### opencode service restart

- Purpose: "Restart the background server". Usage: `opencode service restart [flags]`. No command-specific options. Server action — not executed live.

### opencode service status

- Purpose: "Show background server status". Usage: `opencode service status [flags]`. No command-specific options.

### opencode service stop

- Purpose: "Stop the background server". Usage: `opencode service stop [flags]`. No command-specific options. Server action — not executed live.

### opencode service get

- Purpose: "Get service configuration". Usage: `opencode service get [flags] [<key>] [<name>]`. Arguments: `key string` ("Service setting or env (optional)"); `name string` ("Environment variable name (optional)"). No command-specific options.

### opencode service set

- Purpose: "Set service configuration". Usage: `opencode service set [flags] <key> <value> [<env-value>]`. Arguments: `key string` ("Service setting or env"), `value string` ("Setting value or environment variable name"), `env-value string` ("Environment variable value (optional)"). No command-specific options. **[docs-only]** documented use: `opencode service set disabled true`.

### opencode service unset

- Purpose: "Unset service configuration". Usage: `opencode service unset [flags] <key> [<name>]`. Arguments: `key string` ("Service setting or env"), `name string` ("Environment variable name (optional)"). No command-specific options. **[docs-only]**: `opencode service unset disabled` restores automatic service use.

### opencode reload

- Purpose: "Reload configuration". Usage: `opencode reload [flags]`. No command-specific options. GLOBAL FLAGS include `--standalone`, `--server string`.

### opencode machine

- Purpose: "Manage remote machines". Usage: `opencode machine <subcommand> [flags]`. Children: add, list, remove, update. GLOBAL FLAGS include `--standalone`, `--server string`.

### opencode machine add

- Purpose: "Add a machine and print a one-time join string". Usage: `opencode machine add [flags] <name>`. Arguments: `name string` — "Name of the machine". Options: `--url string` ("Use an external HTTP(S) server URL in the join string"), `--replace` ("Replace the key of an already-paired machine"). Defaults Unknown.

### opencode machine list

- Purpose: "List machines". Usage: `opencode machine list [flags]`. No command-specific options.

### opencode machine remove

- Purpose: "Remove a machine". Usage: `opencode machine remove [flags] <name>`. Arguments: `name string` — "Name of the machine". No command-specific options.

### opencode machine update

- Purpose: "Update a machine's worker". Usage: `opencode machine update [flags] [<name>]`. Arguments: `name string` — "Name of the machine (optional)".
- Options: `--all` ("Update every online machine"), `--to string` ("Worker version to update to, such as 0.2.0 (default: the one this server recommends)"), `--force` ("Stop running commands and port forwards instead of waiting for them"), `--wait` ("Wait until each machine reconnects on the new version"). Defaults Unknown (the `--to` description itself states its fallback).

### opencode pair

- Purpose: "Print one-time links to connect a browser or app". Usage: `opencode pair [flags]`.
- Options: `--url string` ("Use an external HTTP(S) server URL in pairing links"), `--remote` ("Pair through the OpenTunnel remote address, enabling remote access if needed (exposes the server to the internet)"), `--yes, -y` ("Accept exposing the server to the internet when --remote enables remote access for the first time (required without an interactive terminal)"). Defaults Unknown.
- Notes: network-exposure flag; see Permission section. Pairing action — not executed live.

### opencode serve

- Purpose: "Start the v2 API and web server". Usage: `opencode serve [flags]`.
- Options (captured verbatim; descriptions empty in help where shown blank): `--hostname string` (no description text), `--port integer` (no description text), `--cors string` ("Additional allowed CORS origin (repeat for multiple origins)"), `--service` (no description text), `--stdio` (no description text). Defaults Unknown.
- Notes: server start — not executed live.

## 8. Model and reasoning options

- `--model, -m` appears on `run` ("Model to use in the format provider/model#variant") and `mini` ("Model to use in the format provider/model"). The root command and all other subcommands have no model flag in the captured help.
- **Model variant flag**: no `--variant` flag found in any captured opencode 2.4.5 help; variant selection is folded into `--model provider/model#variant` syntax on `run`.
- **Model listing**: `opencode models` — "List all available models" (help-extracted; no options). Not executed live (would contact providers).
- **Reasoning/thinking**: `run --thinking` — "Show thinking blocks". No other reasoning/thinking/effort flag found in captured help. "not found" for: reasoning effort level flags, temperature/top-p flags.
- **[docs-only]** none: the docs CLI page does not document model/variant/reasoning flags beyond what help shows.

## 9. Permission and sandbox options

- `--auto` (root FLAGS; also `run --auto`): "Auto-approve permissions that are not explicitly denied" — a partial bypass (explicit denies still apply). The captured help gives no further guarantees. Treat as a trust decision; it does not make unattended runs safe.
- `uninstall --force, -f`: "Skip confirmation prompts" (destructive-action bypass, scoped to uninstall confirmation).
- `machine update --force`: "Stop running commands and port forwards instead of waiting for them" (aborts remote work; not a permission bypass).
- `pair --remote`: "Pair through the OpenTunnel remote address, enabling remote access if needed (exposes the server to the internet)" — **network-exposure flag, potentially unsafe**; the help explicitly warns it exposes the server to the internet. `--yes, -y`: "Accept exposing the server to the internet when --remote enables remote access for the first time (required without an interactive terminal)". Neither flag guarantees any restriction on who can reach the exposed server beyond OpenCode's own pairing mechanism; do not use for unattended exposure without compensating controls.
- `session export --sanitize`: "Redact sensitive transcript and file data" (data-minimization option, opt-in).
- `auth export`: "print stored credentials, including secrets, as JSON" (the help itself flags secret disclosure).
- `acp --login`: "Run auth login instead of starting the server" (auth entry point).
- No yolo flag, no sandbox flag, no tool-restriction flags found in captured opencode help. **[docs-only]**: the background service "owns sessions, configuration, integrations, permissions, and tool execution" (docs CLI page).
- Do not recommend broad bypass for unattended runs; prefer explicit denies plus scoped automation flags (`--archived`, `--format json`).

## 10. Automation and structured output

- JSON output flags (help-extracted): `run --format choice` (choices: default, json); `stats --json`; `session list --format choice` (choices: table, json); `auth list --format choice` (choices: default, json). JSON event schema: not described in help.
- Session identifiers: `--session, -s string` — "Session ID to continue, or to create if it does not exist" (root/mini/run) — implies caller-chosen session IDs are possible (help text verbatim; behavior needs-testing). `session list` prints existing sessions; `session delete <sessionID>`, `session export [<session>]` take session IDs. No share-URL flag found in help; `stats` is described as "shareable usage statistics".
- Server/headless surfaces: `serve` (v2 API and web server; `--hostname`, `--port integer`, `--cors` repeatable, `--service`, `--stdio` — port default Unknown), `acp` (Agent Client Protocol server; `--login` variant), `service` start/restart/status/stop (background server lifecycle), `api` (OpenAPI operation ID or `method path` requests against the running server with `--data/-d`, `--header/-H`, `--param key=value`).
- Machine/remote automation: `machine add` prints "a one-time join string"; `pair` prints "one-time links to connect a browser or app".
- Hooks: not found in help. Exit codes: not documented in help; observed `--help` exits are 0. **[docs-only]**: docs point to an "API reference for server endpoints"; `--server http://localhost:4096` example URL; `service set disabled true` / `service unset disabled` service-control recipe; `debug paths db` for scripting against the SQLite DB; docs example `opencode --standalone` for private servers.

## 11. Limitations and unknowns

- Confirmed-by-help: full command tree above (53 commands incl. root); every listed flag's existence and description string.
- Docs-only: bare `opencode` = full-screen TUI; `run` designed for scripts/CI; `mini` vs full TUI distinction; shared background service ownership model; `--server http://localhost:4096` example; `service set disabled true` / `unset disabled`; `debug paths` selector behavior incl. `OPENCODE_DB` and `:memory:`; uninstall details (stops services, keeps session data/config/state, package-manager detection); suggested terminals.
- not-found-in-help: `--variant` flag (opencode has model#variant syntax instead); share-URL flags; hooks; sandbox flags; yolo flags; tool restriction flags; exit-code documentation; `serve` port default; descriptions for `serve --hostname`, `--port`, `--service`, `--stdio` (blank in captured help).
- needs-testing: whether `--session <id>` truly creates a session when it does not exist (help says "or to create if it does not exist"); actual JSON shapes of `--format json` outputs; behavior of `--wizard`; `--completions` scripts; effect of `--log-level all|trace|...` choices; whether `--auto` interacts with `run --archived` CI flows.
- unknown: defaults for all root/`run`/`mini`/`stats`/`api`/`mcp add`/`machine`/`pair`/`serve` options (help states none); whether `--server`/`--standalone` are honored by every subcommand (they appear in GLOBAL FLAGS only on server-touching ones).
- Quirks observed: `--help` prints to stdout with exit 0 for all 53 captured commands; `--version` prints `opencode v2.4.5` to stdout, exit 0. `upgrade`'s alias is `update` (single alias in help). `pair --remote`/`--yes` and `auth export` are security-sensitive surfaces documented from help only — never executed.

## 12. Command coverage checklist

Status legend: help-extracted = captured `<path> --help` exit 0 and parsed.

| Command | Help invocation(s) attempted | Status | Notes |
|---|---|---|---|
| opencode (root) | `opencode --help` | help-extracted | also `opencode --version` captured |
| opencode upgrade | `opencode upgrade --help` | help-extracted | alias `update` shown in root help |
| opencode uninstall | `opencode uninstall --help` | help-extracted | |
| opencode acp | `opencode acp --help` | help-extracted | `--login` = auth entry; not run |
| opencode api | `opencode api --help` | help-extracted | |
| opencode debug | `opencode debug --help` | help-extracted | |
| opencode debug agents | `opencode debug agents --help` | help-extracted | |
| opencode debug config | `opencode debug config --help` | help-extracted | |
| opencode debug heap-dump | `opencode debug heap-dump --help` | help-extracted | |
| opencode debug paths | `opencode debug paths --help` | help-extracted | 10 path choices in help |
| opencode auth | `opencode auth --help` | help-extracted | |
| opencode auth list | `opencode auth list --help` | help-extracted | |
| opencode auth login | `opencode auth login --help` | help-extracted | credentials flow not run |
| opencode auth logout | `opencode auth logout --help` | help-extracted | |
| opencode auth export | `opencode auth export --help` | help-extracted | prints secrets per help |
| opencode auth import | `opencode auth import --help` | help-extracted | |
| opencode auth switch | `opencode auth switch --help` | help-extracted | |
| opencode mcp | `opencode mcp --help` | help-extracted | |
| opencode mcp list | `opencode mcp list --help` | help-extracted | |
| opencode mcp add | `opencode mcp add --help` | help-extracted | |
| opencode mcp auth | `opencode mcp auth --help` | help-extracted | OAuth flow not run |
| opencode mcp logout | `opencode mcp logout --help` | help-extracted | |
| opencode plugin | `opencode plugin --help` | help-extracted | |
| opencode plugin list | `opencode plugin list --help` | help-extracted | |
| opencode plugin add | `opencode plugin add --help` | help-extracted | install not run |
| opencode plugin check | `opencode plugin check --help` | help-extracted | |
| opencode plugin update | `opencode plugin update --help` | help-extracted | |
| opencode plugin remove | `opencode plugin remove --help` | help-extracted | |
| opencode models | `opencode models --help` | help-extracted | listing not run |
| opencode stats | `opencode stats --help` | help-extracted | |
| opencode mini | `opencode mini --help` | help-extracted | TUI not opened |
| opencode run | `opencode run --help` | help-extracted | no prompts submitted |
| opencode session | `opencode session --help` | help-extracted | |
| opencode session list | `opencode session list --help` | help-extracted | |
| opencode session delete | `opencode session delete --help` | help-extracted | |
| opencode session export | `opencode session export --help` | help-extracted | |
| opencode session import | `opencode session import --help` | help-extracted | |
| opencode service | `opencode service --help` | help-extracted | |
| opencode service start | `opencode service start --help` | help-extracted | not run |
| opencode service restart | `opencode service restart --help` | help-extracted | not run |
| opencode service status | `opencode service status --help` | help-extracted | not run |
| opencode service stop | `opencode service stop --help` | help-extracted | not run |
| opencode service get | `opencode service get --help` | help-extracted | |
| opencode service set | `opencode service set --help` | help-extracted | |
| opencode service unset | `opencode service unset --help` | help-extracted | |
| opencode reload | `opencode reload --help` | help-extracted | |
| opencode machine | `opencode machine --help` | help-extracted | |
| opencode machine add | `opencode machine add --help` | help-extracted | |
| opencode machine list | `opencode machine list --help` | help-extracted | |
| opencode machine remove | `opencode machine remove --help` | help-extracted | |
| opencode machine update | `opencode machine update --help` | help-extracted | |
| opencode pair | `opencode pair --help` | help-extracted | network-exposure flags; not run |
| opencode serve | `opencode serve --help` | help-extracted | server not started |

Counts: 53 commands discovered (root + 18 level-1 + 34 level-2); 53/53 help-extracted; 0 failed; no docs-only commands (docs list none beyond the help tree).

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **54** (54 succeeded, 0 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ opencode --version`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 16 B · stderr 0 B

````text
opencode v2.4.5
````

`$ opencode --help`

- Exit code: `0` · succeeded · duration 0.08 s · stdout 2367 B · stderr 0 B

````text
DESCRIPTION
  OpenCode command line interface

USAGE
  opencode <subcommand> [flags] [<directory>]

ARGUMENTS
  directory string    Directory to start OpenCode in (optional)

FLAGS
  --standalone            Run with a private server instead of the background service
  --server string         Connect to a server URL instead of the background service
  --auto                  Auto-approve permissions that are not explicitly denied
  --continue, -c          Continue the last session
  --session, -s string    Session ID to continue, or to create if it does not exist
  --prompt, -p string     Prompt to use

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)

SUBCOMMANDS
  upgrade, update    Upgrade OpenCode to the latest or a specific version
  uninstall          Uninstall OpenCode, keeping session data, configuration, and state
  acp                Start an Agent Client Protocol server
  api                Make a request to the running server
  debug              Debugging and troubleshooting tools
  auth               manage integrations and credentials
  mcp                Manage MCP (Model Context Protocol) servers
  plugin             Manage plugins
  models             List all available models
  stats              Show shareable usage statistics
  mini               Start the minimal interactive interface
  run                Run OpenCode with a message
  session            Manage sessions
  service            Manage the background server
  reload             Reload configuration
  machine            Manage remote machines
  pair               Print one-time links to connect a browser or app
  serve              Start the v2 API and web server
````

`$ opencode upgrade --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 1065 B · stderr 0 B

````text
DESCRIPTION
  Upgrade OpenCode to the latest or a specific version

USAGE
  opencode upgrade [flags] [<target>]

ARGUMENTS
  target string    Version to upgrade to (with or without a leading v) (optional)

FLAGS
  --method, -m choice    Installation method to use (choices: curl, npm, pnpm, bun, yarn, vp, brew, winget)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode uninstall --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 973 B · stderr 0 B

````text
DESCRIPTION
  Uninstall OpenCode, keeping session data, configuration, and state

USAGE
  opencode uninstall [flags]

FLAGS
  --dry-run      Show what would be removed without removing
  --force, -f    Skip confirmation prompts

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode acp --help`

- Exit code: `0` · succeeded · duration 0.13 s · stdout 893 B · stderr 0 B

````text
DESCRIPTION
  Start an Agent Client Protocol server

USAGE
  opencode acp [flags]

FLAGS
  --login    Run auth login instead of starting the server

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode api --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 1380 B · stderr 0 B

````text
DESCRIPTION
  Make a request to the running server

USAGE
  opencode api [flags] <operation | method path...>

ARGUMENTS
  operation | method path... string OpenAPI operation ID, or an HTTP method followed by a path

FLAGS
  --data, -d string      Request body
  --header, -H string    Request header in name:value form
  --param key=value      OpenAPI path or query parameter

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode debug --help`

- Exit code: `0` · succeeded · duration 0.15 s · stdout 1066 B · stderr 0 B

````text
DESCRIPTION
  Debugging and troubleshooting tools

USAGE
  opencode debug <subcommand> [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)

SUBCOMMANDS
  agents       List all agents
  config       List configuration sources
  heap-dump    Write a heap snapshot of the running server and print its path
  paths        Show global paths (data, config, cache, state)
````

`$ opencode auth --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 1407 B · stderr 0 B

````text
DESCRIPTION
  manage integrations and credentials

USAGE
  opencode auth <subcommand> [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service

SUBCOMMANDS
  list      list integrations and credentials
  login     connect an integration
  logout    log out of a saved account
  export    print stored credentials, including secrets, as JSON
  import    import credentials exported by auth export
  switch    switch the active account for an integration
````

`$ opencode mcp --help`

- Exit code: `0` · succeeded · duration 0.31 s · stdout 1095 B · stderr 0 B

````text
DESCRIPTION
  Manage MCP (Model Context Protocol) servers

USAGE
  opencode mcp <subcommand> [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)

SUBCOMMANDS
  list      List configured MCP servers and their status
  add       Add an MCP server to your configuration
  auth      Authenticate with an OAuth-capable remote MCP server
  logout    Remove stored OAuth credentials for an MCP server
````

`$ opencode plugin --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 1061 B · stderr 0 B

````text
DESCRIPTION
  Manage plugins

USAGE
  opencode plugin <subcommand> [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)

SUBCOMMANDS
  list      List plugins
  add       Install a plugin and add it to the global configuration
  check     Check package plugins for updates
  update    Update package plugins
  remove    Remove a plugin from global configuration
````

`$ opencode models --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 1076 B · stderr 0 B

````text
DESCRIPTION
  List all available models

USAGE
  opencode models [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode stats --help`

- Exit code: `0` · succeeded · duration 0.22 s · stdout 1604 B · stderr 0 B

````text
DESCRIPTION
  Show shareable usage statistics

USAGE
  opencode stats [flags]

FLAGS
  --days integer      Show the last N days; 0 means today
  --year integer      Show a calendar year
  --all               Show lifetime statistics
  --project string    Filter by project ID, or use "." for the current project
  --models            Show model usage
  --tools             Show tool reliability
  --cost              Show cost and token details
  --full              Show every detailed section
  --limit integer     Number of rows in detailed sections
  --json              Output statistics as JSON

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode mini --help`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 1630 B · stderr 0 B

````text
DESCRIPTION
  Start the minimal interactive interface

USAGE
  opencode mini [flags]

FLAGS
  --continue, -c            Continue the last session
  --session, -s string      Session ID to continue, or to create if it does not exist
  --fork                    Fork the session when continuing
  --replay                  Restore session history on resume and resize (disable with --no-replay)
  --replay-limit integer    Limit replay to the newest N messages (default: 200)
  --model, -m string        Model to use in the format provider/model
  --agent string            Agent to use
  --prompt, -p string       Prompt to use

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode run --help`

- Exit code: `0` · succeeded · duration 0.32 s · stdout 1999 B · stderr 0 B

````text
DESCRIPTION
  Run OpenCode with a message

USAGE
  opencode run [flags] [<message...>]

ARGUMENTS
  message... string    Message to send (optional)

FLAGS
  --continue, -c            Continue the last session
  --session, -s string      Session ID to continue, or to create if it does not exist
  --fork                    Fork the session before continuing
  --worktree, -w [=name]    Start a new session in a new git worktree, optionally with this name
  --model, -m string        Model to use in the format provider/model#variant
  --agent string            Agent to use
  --format choice           Output format (choices: default, json)
  --file, -f string         File to attach to the message
  --title string            Session title
  --archived                Create the session archived so it stays out of session lists (useful for scripted or CI runs)
  --thinking                Show thinking blocks
  --auto                    Auto-approve permissions that are not explicitly denied

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode session --help`

- Exit code: `0` · succeeded · duration 0.18 s · stdout 1314 B · stderr 0 B

````text
DESCRIPTION
  Manage sessions

USAGE
  opencode session <subcommand> [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service

SUBCOMMANDS
  list      List top-level sessions in the current project, newest first
  delete    Delete a session and its child sessions
  export    Export session data as JSON
  import    Import session data from a JSON file or URL
````

`$ opencode service --help`

- Exit code: `0` · succeeded · duration 0.25 s · stdout 1134 B · stderr 0 B

````text
DESCRIPTION
  Manage the background server

USAGE
  opencode service <subcommand> [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)

SUBCOMMANDS
  start      Start the background server
  restart    Restart the background server
  status     Show background server status
  stop       Stop the background server
  get        Get service configuration
  set        Set service configuration
  unset      Unset service configuration
````

`$ opencode reload --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 1071 B · stderr 0 B

````text
DESCRIPTION
  Reload configuration

USAGE
  opencode reload [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode machine --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 1252 B · stderr 0 B

````text
DESCRIPTION
  Manage remote machines

USAGE
  opencode machine <subcommand> [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service

SUBCOMMANDS
  add       Add a machine and print a one-time join string
  list      List machines
  remove    Remove a machine
  update    Update a machine's worker
````

`$ opencode pair --help`

- Exit code: `0` · succeeded · duration 0.27 s · stdout 1207 B · stderr 0 B

````text
DESCRIPTION
  Print one-time links to connect a browser or app

USAGE
  opencode pair [flags]

FLAGS
  --url string    Use an external HTTP(S) server URL in pairing links
  --remote        Pair through the OpenTunnel remote address, enabling remote access if needed (exposes the server to the internet)
  --yes, -y       Accept exposing the server to the internet when --remote enables remote access for the first time (required without an interactive terminal)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode serve --help`

- Exit code: `0` · succeeded · duration 0.29 s · stdout 1010 B · stderr 0 B

````text
DESCRIPTION
  Start the v2 API and web server

USAGE
  opencode serve [flags]

FLAGS
  --hostname string    
  --port integer       
  --cors string        Additional allowed CORS origin (repeat for multiple origins)
  --service            
  --stdio              

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode debug agents --help`

- Exit code: `0` · succeeded · duration 0.12 s · stdout 1072 B · stderr 0 B

````text
DESCRIPTION
  List all agents

USAGE
  opencode debug agents [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode debug config --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 1083 B · stderr 0 B

````text
DESCRIPTION
  List configuration sources

USAGE
  opencode debug config [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode debug heap-dump --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 1098 B · stderr 0 B

````text
DESCRIPTION
  Write a heap snapshot of the running server and print its path

USAGE
  opencode debug heap-dump [flags]

FLAGS
  --directory string    Directory to write the snapshot into instead of the server's log directory

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode debug paths --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 972 B · stderr 0 B

````text
DESCRIPTION
  Show global paths (data, config, cache, state)

USAGE
  opencode debug paths [flags] [<name>]

ARGUMENTS
  name choice    Print only one path: db, home, data, config, cache, state, tmp, bin, log, repos (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode auth list --help`

- Exit code: `0` · succeeded · duration 0.22 s · stdout 1154 B · stderr 0 B

````text
DESCRIPTION
  list integrations and credentials

USAGE
  opencode auth list [flags]

FLAGS
  --format choice    Output format (choices: default, json)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode auth login --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 1313 B · stderr 0 B

````text
DESCRIPTION
  connect an integration

USAGE
  opencode auth login [flags] [<target>]

ARGUMENTS
  target string    Integration ID, name, or well-known provider URL (optional)

FLAGS
  --method string    Authentication method ID
  --answer string    Provider form answer (key=value; repeat for multiple fields)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode auth logout --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 1272 B · stderr 0 B

````text
DESCRIPTION
  log out of a saved account

USAGE
  opencode auth logout [flags] [<target>] [<credential>]

ARGUMENTS
  target string        Integration ID or name (optional)
  credential string    Credential ID or label (opens an account picker when omitted) (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode auth export --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 1224 B · stderr 0 B

````text
DESCRIPTION
  print stored credentials, including secrets, as JSON

USAGE
  opencode auth export [flags] [<target>]

ARGUMENTS
  target string    Integration ID or name (exports every integration when omitted) (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode auth import --help`

- Exit code: `0` · succeeded · duration 0.18 s · stdout 1193 B · stderr 0 B

````text
DESCRIPTION
  import credentials exported by auth export

USAGE
  opencode auth import [flags] [<file>]

ARGUMENTS
  file string    JSON file to import (reads stdin when omitted) (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode auth switch --help`

- Exit code: `0` · succeeded · duration 0.13 s · stdout 1290 B · stderr 0 B

````text
DESCRIPTION
  switch the active account for an integration

USAGE
  opencode auth switch [flags] [<target>] [<credential>]

ARGUMENTS
  target string        Integration ID or name (optional)
  credential string    Credential ID or label (opens an account picker when omitted) (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode mcp list --help`

- Exit code: `0` · succeeded · duration 0.15 s · stdout 1097 B · stderr 0 B

````text
DESCRIPTION
  List configured MCP servers and their status

USAGE
  opencode mcp list [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode mcp add --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 1294 B · stderr 0 B

````text
DESCRIPTION
  Add an MCP server to your configuration

USAGE
  opencode mcp add [flags] <name> [<command...>]

ARGUMENTS
  name string          Name of the MCP server
  command... string    Command and arguments for a local server, passed after -- (optional)

FLAGS
  --url string          URL for a remote MCP server
  --header key=value    HTTP header for a remote server, as name=value
  --env key=value       Environment variable for a local server, as name=value
  --global              Write to the global config instead of the project config

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode mcp auth --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 1176 B · stderr 0 B

````text
DESCRIPTION
  Authenticate with an OAuth-capable remote MCP server

USAGE
  opencode mcp auth [flags] [<name>]

ARGUMENTS
  name string    Name of the MCP server (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode mcp logout --help`

- Exit code: `0` · succeeded · duration 0.18 s · stdout 1162 B · stderr 0 B

````text
DESCRIPTION
  Remove stored OAuth credentials for an MCP server

USAGE
  opencode mcp logout [flags] <name>

ARGUMENTS
  name string    Name of the MCP server

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode plugin list --help`

- Exit code: `0` · succeeded · duration 0.27 s · stdout 1122 B · stderr 0 B

````text
DESCRIPTION
  List plugins

USAGE
  opencode plugin list [flags]

FLAGS
  --builtin    Include built-in server plugins

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode plugin add --help`

- Exit code: `0` · succeeded · duration 0.18 s · stdout 931 B · stderr 0 B

````text
DESCRIPTION
  Install a plugin and add it to the global configuration

USAGE
  opencode plugin add [flags] <package>

ARGUMENTS
  package string    npm registry or Git package specifier

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode plugin check --help`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 1168 B · stderr 0 B

````text
DESCRIPTION
  Check package plugins for updates

USAGE
  opencode plugin check [flags] [<target>]

ARGUMENTS
  target string    Configured package target (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode plugin update --help`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 1195 B · stderr 0 B

````text
DESCRIPTION
  Update package plugins

USAGE
  opencode plugin update [flags] [<target>]

ARGUMENTS
  target string    Configured package target; omit to update all outdated plugins (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode plugin remove --help`

- Exit code: `0` · succeeded · duration 0.29 s · stdout 911 B · stderr 0 B

````text
DESCRIPTION
  Remove a plugin from global configuration

USAGE
  opencode plugin remove [flags] <package>

ARGUMENTS
  package string    configured package specifier

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode session list --help`

- Exit code: `0` · succeeded · duration 0.34 s · stdout 1266 B · stderr 0 B

````text
DESCRIPTION
  List top-level sessions in the current project, newest first

USAGE
  opencode session list [flags]

FLAGS
  --max-count, -n integer    Limit to N most recent sessions (default: 100)
  --format choice            Output format (choices: table, json)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode session delete --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 1164 B · stderr 0 B

````text
DESCRIPTION
  Delete a session and its child sessions

USAGE
  opencode session delete [flags] <sessionID>

ARGUMENTS
  sessionID string    Session ID to delete

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode session export --help`

- Exit code: `0` · succeeded · duration 0.36 s · stdout 1226 B · stderr 0 B

````text
DESCRIPTION
  Export session data as JSON

USAGE
  opencode session export [flags] [<session>]

ARGUMENTS
  session string    Session ID to export (optional)

FLAGS
  --sanitize    Redact sensitive transcript and file data

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode session import --help`

- Exit code: `0` · succeeded · duration 0.31 s · stdout 1236 B · stderr 0 B

````text
DESCRIPTION
  Import session data from a JSON file or URL

USAGE
  opencode session import [flags] <file>

ARGUMENTS
  file string    JSON file or URL to import

FLAGS
  --directory string    Directory in which to import the session

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode service start --help`

- Exit code: `0` · succeeded · duration 0.3 s · stdout 827 B · stderr 0 B

````text
DESCRIPTION
  Start the background server

USAGE
  opencode service start [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode service restart --help`

- Exit code: `0` · succeeded · duration 0.35 s · stdout 831 B · stderr 0 B

````text
DESCRIPTION
  Restart the background server

USAGE
  opencode service restart [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode service status --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 830 B · stderr 0 B

````text
DESCRIPTION
  Show background server status

USAGE
  opencode service status [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode service stop --help`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 825 B · stderr 0 B

````text
DESCRIPTION
  Stop the background server

USAGE
  opencode service stop [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode service get --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 956 B · stderr 0 B

````text
DESCRIPTION
  Get service configuration

USAGE
  opencode service get [flags] [<key>] [<name>]

ARGUMENTS
  key string     Service setting or env (optional)
  name string    Environment variable name (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode service set --help`

- Exit code: `0` · succeeded · duration 0.3 s · stdout 1032 B · stderr 0 B

````text
DESCRIPTION
  Set service configuration

USAGE
  opencode service set [flags] <key> <value> [<env-value>]

ARGUMENTS
  key string          Service setting or env
  value string        Setting value or environment variable name
  env-value string    Environment variable value (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode service unset --help`

- Exit code: `0` · succeeded · duration 0.29 s · stdout 947 B · stderr 0 B

````text
DESCRIPTION
  Unset service configuration

USAGE
  opencode service unset [flags] <key> [<name>]

ARGUMENTS
  key string     Service setting or env
  name string    Environment variable name (optional)

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
````

`$ opencode machine add --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 1299 B · stderr 0 B

````text
DESCRIPTION
  Add a machine and print a one-time join string

USAGE
  opencode machine add [flags] <name>

ARGUMENTS
  name string    Name of the machine

FLAGS
  --url string    Use an external HTTP(S) server URL in the join string
  --replace       Replace the key of an already-paired machine

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode machine list --help`

- Exit code: `0` · succeeded · duration 0.45 s · stdout 1070 B · stderr 0 B

````text
DESCRIPTION
  List machines

USAGE
  opencode machine list [flags]

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode machine remove --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 1130 B · stderr 0 B

````text
DESCRIPTION
  Remove a machine

USAGE
  opencode machine remove [flags] <name>

ARGUMENTS
  name string    Name of the machine

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````

`$ opencode machine update --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 1462 B · stderr 0 B

````text
DESCRIPTION
  Update a machine's worker

USAGE
  opencode machine update [flags] [<name>]

ARGUMENTS
  name string    Name of the machine (optional)

FLAGS
  --all          Update every online machine
  --to string    Worker version to update to, such as 0.2.0 (default: the one this server recommends)
  --force        Stop running commands and port forwards instead of waiting for them
  --wait         Wait until each machine reconnects on the new version

GLOBAL FLAGS
  --help, -h                                                          Show help information
  --version, -v                                                       Show version information
  --wizard                                                            Start wizard mode for a command
  --completions <bash|zsh|fish|powershell|sh|pwsh>                    Print shell completion script (choices: bash, zsh, fish, powershell, sh, pwsh)
  --log-level <all|trace|debug|info|warn|warning|error|fatal|none>    Sets the minimum log level (choices: all, trace, debug, info, warn, warning, error, fatal, none)
  --print-logs                                                        Print logs to stderr (server logs require --standalone)
  --standalone                                                        Run with a private server instead of the background service
  --server string                                                     Connect to a server URL instead of the background service
````


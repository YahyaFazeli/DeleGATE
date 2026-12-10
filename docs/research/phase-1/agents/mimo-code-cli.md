# MiMo Code CLI — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | MiMo Code (MiMoCode) |
| Vendor | Xiaomi |
| Executable name | `mimo` |
| Installed version | `0.1.18` |
| Executable path | `/home/z/.mimocode/bin/mimo` |
| Official website | https://mimo.xiaomi.com/mimocode |
| Official documentation | https://mimo.xiaomi.com/coder/docs |
| Source repository | https://github.com/XiaomiMiMo/MiMo-Code |
| Package / distribution channel | Standalone binary via official installer script (no npm package) |
| Runtime requirement | Self-contained native binary; a fork of OpenCode tuned for Xiaomi MiMo models (distinct product) |
| Identity verification | `mimo --version` → `0.1.18`; binary fetched from Xiaomi's official FDS release server |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- One-line install (macOS/Linux, official README): `curl -fsSL https://mimo.xiaomi.com/install | bash`
- Optional flags: `--version <v>` (pinned install), `--binary <path>` (local binary), `--no-modify-path` (do not touch shell configuration files).

### Method used in this environment
The installer script was downloaded and inspected before execution (per installation policy):
1. `curl -fsSL https://mimo.xiaomi.com/install -o /tmp/mimo-install.sh` (493 lines)
2. Inspection findings: detects OS/arch (incl. musl and AVX2-baseline variants), downloads from Xiaomi's FDS server `https://mimocode.cnbj1.mi-fds.com/mimocode/mimocode` (overridable via `MIMO_FDS_BASE`), extracts to `$HOME/.mimocode/bin/mimo`, and by default appends `export PATH=$HOME/.mimocode/bin:$PATH` to the shell rc file. **The script performs no checksum verification** of the downloaded archive.
3. Executed: `bash /tmp/mimo-install.sh --no-modify-path` (not piped into a shell; shell configuration files intentionally left untouched).
- Source: `mimo.xiaomi.com` official domain / Xiaomi FDS release server.
- Result: version 0.1.18; `mimo --version` verified.

### Dependencies and PATH
- `tar` required for the Linux archive (present). No other dependencies.
- Because `--no-modify-path` was used, **`~/.mimocode/bin` is not on `PATH`** in fresh shells; users must add `export PATH="$HOME/.mimocode/bin:$PATH"` themselves. It was exported in the working session for help extraction.

### Caveats
- The official installer performs **no checksum verification** — recorded as an upstream limitation (contrast: the Antigravity installer verifies SHA-512).
- All help output is written to **stderr** with exit code 0 (captured verbatim).
- Actual model use requires provider configuration; none was performed. Help/version inspection works without credentials.

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.mimocode/bin/mimo` |
| Resolved target | /home/z/.mimocode/bin/mimo (native ELF binary, no wrapper) |
| Installed version | `0.1.18` |
| Package | Standalone binary via official installer script (no npm package) |
| Help transcript | 70 invocations (68 succeeded, 2 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

- **Interactive TUI is the default** — captured root help lists `mimo [project]   start mimocode tui    [default]` with positional `project  path to start mimocode in [string]`. (Differs from OpenCode 2.4.5, whose help shows only `<subcommand>` usage.)
- **Non-interactive single prompt** — `mimo run [message...]` ("run mimocode with a message"), with `--format` choice `default|json` ("format: default (formatted) or json (raw JSON events)", default: "default").
- **Attach mode** — `mimo attach <url>` ("attach to a running mimocode server", positional `url` = "server base URL printed by `mimo serve`"); `run --attach string` ("attach to a running mimocode server (use the URL printed by `mimo serve`)") with `-p, --password` ("basic auth password (defaults to MIMOCODE_SERVER_PASSWORD)").
- **Working directory** — root positional `project`; `run --dir string` ("directory to run in, path on remote server if attaching"); `attach --dir string` ("directory to run in"); `acp --cwd string` ("working directory", default shown as the current directory at capture time).
- **Session resume** — `-c, --continue` ("continue the last session"), `-s, --session` ("session id to continue"), `--fork` ("fork the session when continuing (use with --continue or --session)"), on root, `run`, and `attach`; `run --title string` ("title for the session (uses truncated prompt if no value provided)").
- **Server/headless modes** — `mimo serve` ("starts a headless mimocode server") and `mimo acp` ("start ACP (Agent Client Protocol) server"), both with `--port` ("port to listen on (0 = OS-assigned ephemeral; pass an explicit port when a fixed URL is required)", default: 0), `--hostname` (default: "127.0.0.1"), `--mdns` (default: false), `--mdns-domain` (default: "mimocode.local"), `--cors` (default: []), `--no-auth` ("allow starting without authentication on non-loopback addresses (DANGEROUS)", default: false). `mimo llm-server` mints credentials "that let a task reach this instance's models".
- **Output handling** — `run --format default|json` (raw JSON events in json mode); `session list --format table|json` (default: "table"); `export` writes "session data as JSON"; `db --format json|tsv` (default: "tsv"); `llm-server issue/list --json` ("print connection details as JSON"); `run --thinking` ("show thinking blocks", default: false). **[docs-only]** `mimo run --share` is listed in the official docs CLI page but does not appear in captured 0.1.18 help.
- Help output quirk: **every `mimo --help` prints to STDERR** (exit 0 for all except `completion`, see Limitations).

## 5. Global options

From `mimo --help` (Options block). This is the full root option set; subcommand helps repeat `-h/-v/--print-logs/--log-level/--pure` and add their own.

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-h`, `--help` | none | "show help" | — | boolean; **stderr** |
| `-v`, `--version` | none | "show version number" | — | captured output: `0.1.18` (stdout) |
| `--print-logs` | none | "print logs to stderr" | — | boolean |
| `--log-level` | string, choices "DEBUG", "INFO", "WARN", "ERROR" | "log level" | Unknown | — |
| `--pure` | none | "run without external plugins" | — | boolean |
| `--port` | number | "port to listen on (0 = OS-assigned ephemeral; pass an explicit port when a fixed URL is required)" | 0 | server surfaces |
| `--hostname` | string | "hostname to listen on" | "127.0.0.1" | server surfaces |
| `--mdns` | none | "enable mDNS service discovery (defaults hostname to 0.0.0.0)" | false | boolean |
| `--mdns-domain` | string | "custom domain name for mDNS service (default: mimocode.local)" | "mimocode.local" | — |
| `--cors` | array | "additional domains to allow for CORS" | [] | repeatable per yargs array type |
| `--no-auth` | none | "allow starting without authentication on non-loopback addresses (DANGEROUS)" | false | **unsafe flag**, see Permission section |
| `-m`, `--model` | string | "model to use in the format of provider/model" | Unknown | — |
| `-c`, `--continue` | none | "continue the last session" | — | boolean |
| `-s`, `--session` | string | "session id to continue" | Unknown | — |
| `--fork` | none | "fork the session when continuing (use with --continue or --session)" | — | boolean |
| `--prompt` | string | "prompt to use" | Unknown | — |
| `--agent` | string | "agent to use" | Unknown | — |
| `--never-ask` | none | "start in never-ask mode — auto-decide without asking (permissions excluded), toggle at runtime with /never-ask" | false | boolean |
| `--trust` | none | "skip workspace trust prompt and trust the directory" | false | boolean; trust bypass |
| `--dangerously-skip-permissions`, `--yolo` | none | "auto-approve permissions that are not explicitly denied (dangerous!)" | false | boolean; **unsafe flag** |

Positional: `project` — "path to start mimocode in" [string].

## 6. Complete command hierarchy

```
mimo [project]                        start mimocode tui            [default]
├── completion                        generate shell completion script
├── acp                               start ACP (Agent Client Protocol) server
├── mcp                               manage MCP (Model Context Protocol) servers
│   ├── add                           add an MCP server
│   ├── list, ls                      list MCP servers and their status
│   ├── auth [name]                   authenticate with an OAuth-enabled MCP server
│   │   └── list, ls                  list OAuth-capable MCP servers and their auth status
│   ├── logout [name]                 remove OAuth credentials for an MCP server
│   └── debug <name>                  debug OAuth connection for an MCP server
├── attach <url>                      attach to a running mimocode server
├── run [message...]                  run mimocode with a message
├── debug                             debugging and troubleshooting tools
│   ├── config                        show resolved configuration
│   ├── lsp                           LSP debugging utilities
│   │   ├── diagnostics <file>        get diagnostics for a file
│   │   ├── symbols <query>           search workspace symbols
│   │   └── document-symbols <uri>    get symbols from a document
│   ├── rg                            ripgrep debugging utilities
│   │   ├── tree                      show file tree using ripgrep
│   │   ├── files                     list files using ripgrep
│   │   └── search <pattern>          search file contents using ripgrep
│   ├── file                          file system debugging utilities
│   │   ├── read <path>               read file contents as JSON
│   │   ├── status                    show file status information
│   │   ├── list <path>               list files in a directory
│   │   ├── search <query>            search files by query
│   │   └── tree [dir]                show directory tree
│   ├── scrap                         list all known projects
│   ├── skill                         list all available skills
│   ├── snapshot                      snapshot debugging utilities
│   │   ├── track                     track current snapshot state
│   │   ├── patch <hash>              show patch for a snapshot hash
│   │   └── diff <hash>               show diff for a snapshot hash
│   ├── agent <name>                  show agent configuration details
│   ├── paths                         show global paths (data, config, cache, state)
│   └── wait                          wait indefinitely (for debugging)
├── providers, auth                   manage AI providers and credentials
│   ├── list, ls                      list providers and credentials
│   ├── login [url]                   log in to a provider
│   ├── logout                        log out from a configured provider
│   └── whoami                        show current logged-in user info
├── agent                             manage agents
│   ├── create                        create a new agent
│   └── list                          list all available agents
├── upgrade [target]                  upgrade mimocode to the latest or a specific version
├── uninstall                         uninstall mimocode and remove all related files
├── serve                             starts a headless mimocode server
├── llm-server                        mint and manage credentials that let a task reach this instance's models
│   ├── issue                         mint a token for the local LLM server and print how to reach it
│   ├── list                          list tokens issued for this directory
│   └── revoke [id]                   revoke a token by id, or every token with --all
├── models [provider]                 list all available models
├── stats                             show token usage and cost statistics
├── export [sessionID]                export session data as JSON
├── import <file>                     import session data from local JSON...
├── github                            manage GitHub agent
│   ├── install                       install the GitHub agent
│   └── run                           run the GitHub agent
├── pr <number>                       fetch and checkout a GitHub PR branch, then run mimocode
├── session                           manage sessions
│   ├── list                          list sessions
│   ├── delete <sessionID>            delete a session
│   └── import-claude                 import Claude Code sessions (~/.claude/projects) into mimocode
├── plugin, plug <module>             install plugin and update config
└── db                                database tools
    ├── [query] (default)             open an interactive sqlite3 shell or run a query
    ├── path                          print the database path
    └── migrate                       migrate JSON data to SQLite (merges with existing data)
```

## 7. Detailed command reference

All wording below quotes captured help verbatim (yargs style; help delivered on stderr).

### mimo (root)

- Purpose: default command starts the TUI (`mimo [project]  start mimocode tui  [default]`).
- Arguments: `project` — "path to start mimocode in" [string].
- Options: full table in **Global options** above.
- Children: 21 subcommands (see hierarchy).
- Quirks: root help prints to stderr; on first capture run it also emitted "Performing one time database migration, may take a few minutes... sqlite-migration:done / Database migration complete." plus an ASCII "MIMOCODE" banner before the usage text.

### mimo completion

- Purpose (root help): "generate shell completion script".
- `mimo completion --help` and `mimo completion bash --help` both **exit 1** and print the ROOT help to stderr — no completion-specific help exists in 0.1.18. Status: no separate help available.

### mimo acp

- Purpose: "start ACP (Agent Client Protocol) server".
- Options (beyond repeated globals `-h/-v/--print-logs/--log-level/--pure`): `--port` (default: 0), `--hostname` (default: "127.0.0.1"), `--mdns` (default: false), `--mdns-domain` (default: "mimocode.local"), `--cors` (default: []), `--no-auth` ("allow starting without authentication on non-loopback addresses (DANGEROUS)", default: false), `--cwd` ("working directory"; default captured as the shell's cwd).
- Notes: server start — not executed live.

### mimo mcp

- Purpose: "manage MCP (Model Context Protocol) servers". Children: add, list (ls), auth, logout, debug.

### mimo mcp add

- Purpose: "add an MCP server". No options beyond globals captured. **[docs-only]** docs say the command "will guide you through adding a local or remote MCP server" (interactive flow).

### mimo mcp list (alias: ls)

- Purpose: "list MCP servers and their status". No extra options.

### mimo mcp auth [name]

- Purpose: "authenticate with an OAuth-enabled MCP server". Positional: `name` — "name of the MCP server" [string]. No extra options. **[docs-only]**: "If you do not provide a server name, you will be prompted to choose from available OAuth-capable servers."
- Child: `mimo mcp auth list` (alias `ls`) — "list OAuth-capable MCP servers and their auth status".
- OAuth flow — not executed live.

### mimo mcp logout [name]

- Purpose: "remove OAuth credentials for an MCP server". Positional: `name` [string]. No extra options.

### mimo mcp debug <name>

- Purpose: "debug OAuth connection for an MCP server". Positional: `name` [string] [required]. No extra options.

### mimo attach <url>

- Purpose: "attach to a running mimocode server". Positional: `url` — "server base URL printed by `mimo serve`" [string] [required].
- Options: `--dir` ("directory to run in"), `-c, --continue` ("continue the last session"), `-s, --session` ("session id to continue"), `--fork` ("fork the session when continuing (use with --continue or --session)"), `-p, --password` ("basic auth password (defaults to MIMOCODE_SERVER_PASSWORD)"). Defaults Unknown.

### mimo run [message...]

- Purpose: "run mimocode with a message". Positional: `message` — "message to send" [array] [default: []].
- Options: `--command string` ("the command to run, use message for args"), `-c, --continue` ("continue the last session"), `-s, --session` ("session id to continue"), `--fork` ("fork the session before continuing (requires --continue or --session)"), `-m, --model` ("model to use in the format of provider/model"), `--agent string` ("agent to use"), `--format` ("format: default (formatted) or json (raw JSON events)"; choices "default", "json"; default: "default"), `-f, --file` ("file(s) to attach to message" [array]), `--title` ("title for the session (uses truncated prompt if no value provided)"), `--attach string` ("attach to a running mimocode server (use the URL printed by `mimo serve`)"), `-p, --password` ("basic auth password (defaults to MIMOCODE_SERVER_PASSWORD)"), `--dir string` ("directory to run in, path on remote server if attaching"), `--port number` ("port for the local server (defaults to random port if no value provided)"), `--variant string` ("model variant (provider-specific reasoning effort, e.g., high, max, minimal)"), `--thinking` ("show thinking blocks", default: false), `--role` ("role for the injected message (assistant injects text as model output then triggers continuation)"; choices "user", "assistant"), `--dangerously-skip-permissions, --yolo` ("auto-approve permissions that are not explicitly denied (dangerous!)", default: false).
- Quirk: the captured help's usage header renders as `mimo run essage..]` (truncated "message...]" in the banner).
- **[docs-only]** docs also list `--share` ("share session") for `run`, absent from captured 0.1.18 help.

### mimo debug

- Purpose: "debugging and troubleshooting tools". Children: config, lsp, rg, file, scrap, skill, snapshot, agent, paths, wait.

### mimo debug config

- Purpose: "show resolved configuration". No extra options.

### mimo debug lsp

- Purpose: "LSP debugging utilities". Children: diagnostics, symbols, document-symbols.

### mimo debug lsp diagnostics <file>

- Purpose: "get diagnostics for a file". Positional `file` required (from parent header). No extra options.

### mimo debug lsp symbols <query>

- Purpose: "search workspace symbols". Positional `query`. No extra options.

### mimo debug lsp document-symbols <uri>

- Purpose: "get symbols from a document". Positional `uri`. No extra options.

### mimo debug rg

- Purpose: "ripgrep debugging utilities". Children: tree, files, search.

### mimo debug rg tree

- Purpose: "show file tree using ripgrep". No extra options.

### mimo debug rg files

- Purpose: "list files using ripgrep". No extra options.

### mimo debug rg search <pattern>

- Purpose: "search file contents using ripgrep". Positional `pattern`. No extra options.

### mimo debug file

- Purpose: "file system debugging utilities". Children: read, status, list, search, tree.

### mimo debug file read <path>

- Purpose: "read file contents as JSON". Positional `path`. No extra options.

### mimo debug file status

- Purpose: "show file status information". No extra options.

### mimo debug file list <path>

- Purpose: "list files in a directory". Positional `path`. No extra options.

### mimo debug file search <query>

- Purpose: "search files by query". Positional `query`. No extra options.

### mimo debug file tree [dir]

- Purpose: "show directory tree". Positional `dir` optional. No extra options.

### mimo debug scrap

- Purpose: "list all known projects". No extra options.

### mimo debug skill

- Purpose: "list all available skills". No extra options.

### mimo debug snapshot

- Purpose: "snapshot debugging utilities". Children: track, patch, diff.

### mimo debug snapshot track

- Purpose: "track current snapshot state". No extra options.

### mimo debug snapshot patch <hash>

- Purpose: "show patch for a snapshot hash". Positional `hash`. No extra options.

### mimo debug snapshot diff <hash>

- Purpose: "show diff for a snapshot hash". Positional `hash`. No extra options.

### mimo debug agent <name>

- Purpose: "show agent configuration details". Positional: `name` — "Agent name" [string] [required].
- Options: `--tool string` ("Tool id to execute"), `--params string` ("Tool params as JSON or a JS object literal"). Defaults Unknown.

### mimo debug paths

- Purpose: "show global paths (data, config, cache, state)". No extra options.

### mimo debug wait

- Purpose: "wait indefinitely (for debugging)". No extra options.

### mimo providers (alias: auth)

- Purpose: "manage AI providers and credentials". Children: list (ls), login, logout, whoami. **[docs-only]** the docs reference page still documents these commands under the older name `mimo auth` (`mimo auth login|list|logout`) and states keys are stored in `~/.local/share/mimocode/auth.json`; captured 0.1.18 help names the command `providers` with alias `auth`.

### mimo providers list (alias: ls)

- Purpose: "list providers and credentials". No extra options.

### mimo providers login [url]

- Purpose: "log in to a provider". Positional: `url` — "mimocode auth provider" [string].
- Options: `-p, --provider string` ("provider id or name to log in to (skips provider selection)"), `-m, --method string` ("login method label (skips method selection)"). Defaults Unknown. Credential entry — not executed live.

### mimo providers logout

- Purpose: "log out from a configured provider". No extra options.

### mimo providers whoami

- Purpose: "show current logged-in user info". No extra options.

### mimo agent

- Purpose: "manage agents". Children: create, list.

### mimo agent create

- Purpose: "create a new agent".
- Options: `--path string` ("directory path to generate the agent file"), `--description string` ("what the agent should do"), `--mode` ("agent mode"; choices "all", "primary", "subagent"), `--tools string` ("comma-separated list of tools to enable (default: all). Available: \"bash, read, write, edit, glob, grep, webfetch, actor, task\""), `-m, --model string` ("model to use in the format of provider/model"). Defaults Unknown except tools "(default: all)".

### mimo agent list

- Purpose: "list all available agents". No extra options.

### mimo upgrade [target]

- Purpose: "upgrade mimocode to the latest or a specific version". Positional: `target` — "version to upgrade to, for ex '0.1.48' or 'v0.1.48'" [string].
- Options: `-m, --method` ("installation method to use"; choices "curl", "npm", "pnpm", "bun", "brew", "choco", "scoop").
- **[docs-only]** the docs CLI page lists only "curl、npm、pnpm、bun、brew" — the captured 0.1.18 help adds choco and scoop. Upgrade action — not executed.

### mimo uninstall

- Purpose: "uninstall mimocode and remove all related files".
- Options: `-c, --keep-config` ("keep configuration files", default: false), `-d, --keep-data` ("keep session data and snapshots", default: false), `--dry-run` ("show what would be removed without removing", default: false), `-f, --force` ("skip confirmation prompts", default: false).

### mimo serve

- Purpose: "starts a headless mimocode server".
- Options: `--port` (default: 0), `--hostname` (default: "127.0.0.1"), `--mdns` (default: false), `--mdns-domain` (default: "mimocode.local"), `--cors` (default: []), `--no-auth` ("allow starting without authentication on non-loopback addresses (DANGEROUS)", default: false). Server not started.

### mimo llm-server

- Purpose: "mint and manage credentials that let a task reach this instance's models". Children: issue, list, revoke.

### mimo llm-server issue

- Purpose: "mint a token for the local LLM server and print how to reach it".
- Options: `--ttl string` ("sliding lifetime, measured from last use (e.g. 30m, 12h, 1d, none)"), `--max-age string` ("absolute ceiling from issue regardless of activity (e.g. 7d, none)"), `--model` ("restrict this token to the given provider/model (repeatable)" [array] [default: []]), `--label string` ("a note for `llm-server list`, e.g. the skill's name"), `--json` ("print connection details as JSON", default: false).

### mimo llm-server list

- Purpose: "list tokens issued for this directory". Options: `--json` (default: false).

### mimo llm-server revoke [id]

- Purpose: "revoke a token by id, or every token with --all". Positional: `id` — "token id from `llm-server list`" [string]. Options: `--all` ("revoke every token for this directory", default: false).

### mimo models [provider]

- Purpose: "list all available models". Positional: `provider` — "provider ID to filter models by" [string].
- Options: `--verbose` ("use more verbose model output (includes metadata like costs)"), `--refresh` ("refresh the models cache from models.dev"). Defaults Unknown. Listing not executed (would contact models.dev).

### mimo stats

- Purpose: "show token usage and cost statistics".
- Options: `--days number` ("show stats for the last N days (default: all time)"), `--tools number` ("number of tools to show (default: all)"), `--models` ("show model statistics (default: hidden). Pass a number to show top N, otherwise shows all"), `--project string` ("filter by project (default: all projects, empty string: current project)"). Defaults Unknown except the inline "default:" notes.

### mimo export [sessionID]

- Purpose: "export session data as JSON". Positional: `sessionID` — "session id to export" [string]. Options: `--sanitize` ("redact sensitive transcript and file data") — default Unknown (no yargs default shown).

### mimo import <file>

- Purpose: "import session data from local JSON without starting runs or transferring live process ownership". Positional: `file` — "path to local JSON file" [string] [required]. No extra options.

### mimo github

- Purpose: "manage GitHub agent". Children: install, run.

### mimo github install

- Purpose: "install the GitHub agent". No extra options. Install action — not executed.

### mimo github run

- Purpose: "run the GitHub agent".
- Options: `--event string` ("GitHub mock event to run the agent for"), `--token string` ("GitHub personal access token (github_pat_********)"). Defaults Unknown. Agent run — not executed.

### mimo pr <number>

- Purpose: "fetch and checkout a GitHub PR branch, then run mimocode". Positional: `number` — "PR number to checkout" [number] [required]. No extra options.

### mimo session

- Purpose: "manage sessions". Children: list, delete, import-claude.

### mimo session list

- Purpose: "list sessions". Options: `-n, --max-count number` ("limit to N most recent sessions"), `--format` ("output format"; choices "table", "json"; default: "table"). Defaults as stated.

### mimo session delete <sessionID>

- Purpose: "delete a session". Positional: `sessionID` — "session ID to delete" [string] [required]. No extra options.

### mimo session import-claude

- Purpose: "import Claude Code sessions (~/.claude/projects) into mimocode". Options: `--force` ("re-sync every session, ignoring the mtime cache", default: false).

### mimo plugin (alias: plug) <module>

- Purpose: "install plugin and update config". Positional: `module` — "npm module name" [string] [required].
- Options: `-g, --global` ("install in global config", default: false), `-f, --force` ("replace existing plugin version", default: false). Install action — not executed.

### mimo db

- Purpose: "database tools". Default subcommand: `mimo db [query]` — "open an interactive sqlite3 shell or run a query" (positional `query` — "SQL query to execute" [string]).
- Children: `path` ("print the database path"), `migrate` ("migrate JSON data to SQLite (merges with existing data)").
- Options: `--format` ("Output format"; choices "json", "tsv"; default: "tsv").

## 8. Model and reasoning options

- `-m, --model` ("model to use in the format of provider/model") appears in the root options, on `run`, on `agent create`, and on `providers login` (`-m, --method` is a different flag with the same short form). `mimo models [provider]` lists models with `--verbose` ("includes metadata like costs") and `--refresh` ("refresh the models cache from models.dev") — listing not executed.
- **Model variant flag**: `run --variant string` — "model variant (provider-specific reasoning effort, e.g., high, max, minimal)". This is mimo-specific; no equivalent flag exists on the root or other subcommands in captured help.
- **Reasoning/thinking**: `run --thinking` ("show thinking blocks", default: false). No other reasoning/effort flags found in captured help; "not found" for effort-level flags and temperature-style controls.
- **[docs-only]**: docs "权限/模型" pages were not fetched in this pass beyond cli-options/cli-subcommands; the docs CLI page lists no additional reasoning flags beyond the above (its `run` table matches captured help plus the docs-only `--share`).

## 9. Permission and sandbox options

- `--dangerously-skip-permissions`, `--yolo` (root and `run`): "auto-approve permissions that are not explicitly denied (dangerous!)" (default: false). The help wording itself labels it dangerous; it does **not** guarantee safe automation — explicit deny rules still apply, but anything not explicitly denied is auto-approved. **[docs-only, README]**: "This is dangerous. With permissions bypassed, a malicious prompt, file, or plugin can run arbitrary shell commands and read, modify, or exfiltrate your data without any confirmation. Only use it where you fully trust the workspace." The README also documents the env var `MIMOCODE_DANGEROUSLY_SKIP_PERMISSIONS=1` and the `/skip-permissions` TUI toggle ("deny rules still block, and forced-ask operations (e.g. destructive bash) auto-reject after 60 seconds"). Do not recommend broad bypass for unattended runs.
- `--never-ask` (root): "start in never-ask mode — auto-decide without asking (permissions excluded), toggle at runtime with /never-ask" (default: false) — a partial bypass: help states permissions are excluded from auto-deciding.
- `--trust` (root): "skip workspace trust prompt and trust the directory" (default: false) — bypasses the workspace trust gate; unsafe on untrusted directories.
- `--no-auth` (root/`serve`/`acp`): "allow starting without authentication on non-loopback addresses (DANGEROUS)" (default: false) — **unsafe network-exposure flag**; the help explicitly marks it DANGEROUS and it does not guarantee any protection for exposed instances.
- `agent create --tools` — "comma-separated list of tools to enable (default: all). Available: \"bash, read, write, edit, glob, grep, webfetch, actor, task\"" (agent-scoped tool restriction at creation time).
- `export --sanitize` — "redact sensitive transcript and file data" (data minimization).
- **[docs-only, README]**: outside-project access triggers an `external_directory` permission prompt by default; a config `permission.external_directory` allowlist (e.g. `/tmp/**`) can auto-allow it, with the README's own warnings about world-writable `/tmp` ("Auto-allowing it means the model can read and write there without confirmation... predictable temp-path / symlink tricks"). Agent modes: `build` = "Default. Full tool permissions for development", `plan` = "Read-only analysis mode" (README; Tab switches primary agents). README also mentions config key `experimental.maxMode` and `/skip-permissions`.
- Not found in mimo 0.1.18 captured help: sandbox flags, tool-restriction flags on run/root, permission-mode choice flags beyond the above.

## 10. Automation and structured output

- JSON output flags (help-extracted): `run --format json` ("raw JSON events"); `session list --format json` (choices table/json); `db --format json|tsv`; `llm-server issue --json` and `llm-server list --json`; `debug file read` ("read file contents as JSON"); `export` ("export session data as JSON"). JSON event schema: not documented in help.
- Session identifiers/share URLs: `-s, --session` ("session id to continue") on root/attach/run; `export [sessionID]`; `session delete <sessionID>`. No share-URL flag in captured help; **[docs-only]** `mimo run --share` appears in the official docs CLI page (not in 0.1.18 help).
- Server/headless automation surfaces: `serve` (headless server; port default 0 = "OS-assigned ephemeral"; hostname 127.0.0.1; mdns discovery; cors; `--no-auth` danger), `acp` (ACP server, same server options plus `--cwd`), `attach <url>` / `run --attach` + `-p, --password` (MIMOCODE_SERVER_PASSWORD default per help), `llm-server` token minting for programmatic model access. **[docs-only]** README SSH workflow: `mimo serve --port 4096` on the remote host, `ssh -N -L 4096:127.0.0.1:4096`, `mimo attach http://127.0.0.1:4096` locally.
- Hooks: not found in help. Exit codes: not documented in help; observed `--help` exits are 0 (all commands) except `completion` variants (exit 1).
- **[docs-only]** slash commands `/never-ask` (root help text references it) and `/skip-permissions` (README) toggle permission behavior at runtime.

## 11. Limitations and unknowns

- Confirmed-by-help: the 68-command tree above (root + 21 level-1 + 31 level-2 + 15 level-3); every flag/description quoted from stderr captures.
- Docs-only: `mimo run --share`; `mimo web` subcommand (docs CLI page lists `mimo web` with --port/--hostname/--mdns/--cors — **not present in captured 0.1.18 help at all**); `mimo auth` naming and `~/.local/share/mimocode/auth.json` storage path; upgrade methods curl/npm/pnpm/bun/brew (docs) vs +choco/scoop (captured); README env vars `MIMOCODE_DANGEROUSLY_SKIP_PERMISSIONS`, `MIMOCODE_SERVER_PASSWORD` (help also mentions the latter), `MIMOCODE_ENABLE_EXA`/`EXA_API_KEY`; README permission config (`permission.external_directory`), agent modes build/plan, `/skip-permissions`, `experimental.maxMode`; docs attach table shows fewer flags than 0.1.18 help (docs appear to lag).
- not-found-in-help: hooks; share flags (help); sandbox flags; exit-code documentation; `--log-level` default; `--model`/`--session`/`--prompt`/`--agent`/`--dir`/`--attach`/`--password`/`--title`/`--command`/`--variant`/`--tool`/`--params` defaults (not stated).
- needs-testing: actual behavior of `completion <shell>` (no help); JSON event shapes of `run --format json`; `--never-ask` interplay with permission rules; `db` interactive shell; `attach` auth flow.
- unknown: whether docs' `mimo web` is planned/newer than 0.1.18; yargs defaults hidden behind help renderer for optional strings.
- Quirks observed: **all help output goes to STDERR** (root and every subcommand), exit 0; `mimo completion --help` and `mimo completion bash --help` exit **1** and print the root help to stderr; `mimo --version` prints to stdout (`0.1.18`); first run of the capture triggered a one-time SQLite migration banner on stderr; root help banner ASCII-art renders "MIMOCODE"; `mimo run` usage header renders as "mimo run essage..]" (text truncation bug in the binary's help).

## 12. Command coverage checklist

Status legend: help-extracted = captured `<path> --help`, exit 0, parsed (stderr).

| Command | Help invocation(s) attempted | Status | Notes |
|---|---|---|---|
| mimo (root) | `mimo --help` | help-extracted | stderr; also `mimo --version` captured (stdout `0.1.18`) |
| mimo completion | `mimo completion --help` | no separate help available | exit 1, prints root help to stderr |
| mimo acp | `mimo acp --help` | help-extracted | |
| mimo mcp | `mimo mcp --help` | help-extracted | |
| mimo mcp add | `mimo mcp add --help` | help-extracted | no options beyond globals |
| mimo mcp list | `mimo mcp list --help` | help-extracted | alias `ls` from parent help |
| mimo mcp auth | `mimo mcp auth --help` | help-extracted | OAuth flow not run |
| mimo mcp auth list | `mimo mcp auth list --help` | help-extracted | alias `ls` from parent help |
| mimo mcp logout | `mimo mcp logout --help` | help-extracted | |
| mimo mcp debug | `mimo mcp debug --help` | help-extracted | |
| mimo attach | `mimo attach --help` | help-extracted | |
| mimo run | `mimo run --help` | help-extracted | "essage..]" banner quirk |
| mimo debug | `mimo debug --help` | help-extracted | |
| mimo debug config | `mimo debug config --help` | help-extracted | |
| mimo debug lsp | `mimo debug lsp --help` | help-extracted | |
| mimo debug lsp diagnostics | `mimo debug lsp diagnostics --help` | help-extracted | |
| mimo debug lsp symbols | `mimo debug lsp symbols --help` | help-extracted | |
| mimo debug lsp document-symbols | `mimo debug lsp document-symbols --help` | help-extracted | |
| mimo debug rg | `mimo debug rg --help` | help-extracted | |
| mimo debug rg tree | `mimo debug rg tree --help` | help-extracted | |
| mimo debug rg files | `mimo debug rg files --help` | help-extracted | |
| mimo debug rg search | `mimo debug rg search --help` | help-extracted | |
| mimo debug file | `mimo debug file --help` | help-extracted | |
| mimo debug file read | `mimo debug file read --help` | help-extracted | |
| mimo debug file status | `mimo debug file status --help` | help-extracted | |
| mimo debug file list | `mimo debug file list --help` | help-extracted | |
| mimo debug file search | `mimo debug file search --help` | help-extracted | |
| mimo debug file tree | `mimo debug file tree --help` | help-extracted | |
| mimo debug scrap | `mimo debug scrap --help` | help-extracted | |
| mimo debug skill | `mimo debug skill --help` | help-extracted | |
| mimo debug snapshot | `mimo debug snapshot --help` | help-extracted | |
| mimo debug snapshot track | `mimo debug snapshot track --help` | help-extracted | |
| mimo debug snapshot patch | `mimo debug snapshot patch --help` | help-extracted | |
| mimo debug snapshot diff | `mimo debug snapshot diff --help` | help-extracted | |
| mimo debug agent | `mimo debug agent --help` | help-extracted | |
| mimo debug paths | `mimo debug paths --help` | help-extracted | |
| mimo debug wait | `mimo debug wait --help` | help-extracted | |
| mimo providers | `mimo providers --help` | help-extracted | alias `auth` |
| mimo providers list | `mimo providers list --help` | help-extracted | alias `ls` |
| mimo providers login | `mimo providers login --help` | help-extracted | credential entry not run |
| mimo providers logout | `mimo providers logout --help` | help-extracted | |
| mimo providers whoami | `mimo providers whoami --help` | help-extracted | |
| mimo agent | `mimo agent --help` | help-extracted | |
| mimo agent create | `mimo agent create --help` | help-extracted | |
| mimo agent list | `mimo agent list --help` | help-extracted | |
| mimo upgrade | `mimo upgrade --help` | help-extracted | not executed |
| mimo uninstall | `mimo uninstall --help` | help-extracted | |
| mimo serve | `mimo serve --help` | help-extracted | server not started |
| mimo llm-server | `mimo llm-server --help` | help-extracted | |
| mimo llm-server issue | `mimo llm-server issue --help` | help-extracted | |
| mimo llm-server list | `mimo llm-server list --help` | help-extracted | |
| mimo llm-server revoke | `mimo llm-server revoke --help` | help-extracted | |
| mimo models | `mimo models --help` | help-extracted | listing not run |
| mimo stats | `mimo stats --help` | help-extracted | |
| mimo export | `mimo export --help` | help-extracted | |
| mimo import | `mimo import --help` | help-extracted | |
| mimo github | `mimo github --help` | help-extracted | |
| mimo github install | `mimo github install --help` | help-extracted | install not run |
| mimo github run | `mimo github run --help` | help-extracted | run not executed |
| mimo pr | `mimo pr --help` | help-extracted | |
| mimo session | `mimo session --help` | help-extracted | |
| mimo session list | `mimo session list --help` | help-extracted | |
| mimo session delete | `mimo session delete --help` | help-extracted | |
| mimo session import-claude | `mimo session import-claude --help` | help-extracted | |
| mimo plugin | `mimo plugin --help` | help-extracted | alias `plug`; install not run |
| mimo db | `mimo db --help` | help-extracted | interactive shell not opened |
| mimo db path | `mimo db path --help` | help-extracted | no options beyond globals |
| mimo db migrate | `mimo db migrate --help` | help-extracted | no options beyond globals |
| mimo completion bash | `mimo completion bash --help` | help failed | exit 1, root help on stderr (same as `completion`) |

Counts: 68 commands discovered (root + 21 level-1 + 31 level-2 + 15 level-3); 67 help-extracted (incl. root); 1 no-separate-help (`completion`); 2 failed help capture records against that same command (`completion --help`, `completion bash --help`, same quirk).

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **70** (68 succeeded, 2 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ mimo --version`

- Exit code: `0` · succeeded · duration 1.16 s · stdout 7 B · stderr 0 B

````text
0.1.18
````

`$ mimo --help`

- Exit code: `0` · succeeded · duration 1.77 s · stdout 0 B · stderr 5111 B

````text
Performing one time database migration, may take a few minutes...
sqlite-migration:done
Database migration complete.
⠀                                       
█▀▄▀█ █ █▄ ▄█ █▀▀█ █▀▀ █▀▀█ █▀▀▄ █▀▀▀
█ ▀ █ █ █ ▀ █ █  █ █   █  █ █  █ █▀▀ 
▀   ▀ ▀ ▀   ▀ ▀▀▀▀ ▀▀▀ ▀▀▀▀ ▀▀▀  ▀▀▀▀

Commands:
  mimo completion          generate shell completion script
  mimo acp                 start ACP (Agent Client Protocol) server
  mimo mcp                 manage MCP (Model Context Protocol) servers
  mimo [project]           start mimocode tui                                              [default]
  mimo attach <url>        attach to a running mimocode server
  mimo run [message..]     run mimocode with a message
  mimo debug               debugging and troubleshooting tools
  mimo providers           manage AI providers and credentials                       [aliases: auth]
  mimo agent               manage agents
  mimo upgrade [target]    upgrade mimocode to the latest or a specific version
  mimo uninstall           uninstall mimocode and remove all related files
  mimo serve               starts a headless mimocode server
  mimo llm-server          mint and manage credentials that let a task reach this instance's models
  mimo models [provider]   list all available models
  mimo stats               show token usage and cost statistics
  mimo export [sessionID]  export session data as JSON
  mimo import <file>       import session data from local JSON without starting runs or transferring
                           live process ownership
  mimo github              manage GitHub agent
  mimo pr <number>         fetch and checkout a GitHub PR branch, then run mimocode
  mimo session             manage sessions
  mimo plugin <module>     install plugin and update config                          [aliases: plug]
  mimo db                  database tools

Positionals:
  project  path to start mimocode in                                                        [string]

Options:
  -h, --help                                  show help                                    [boolean]
  -v, --version                               show version number                          [boolean]
      --print-logs                            print logs to stderr                         [boolean]
      --log-level                             log level
                                                [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure                                  run without external plugins                 [boolean]
      --port                                  port to listen on (0 = OS-assigned ephemeral; pass an
                                              explicit port when a fixed URL is required)
                                                                               [number] [default: 0]
      --hostname                              hostname to listen on  [string] [default: "127.0.0.1"]
      --mdns                                  enable mDNS service discovery (defaults hostname to
                                              0.0.0.0)                    [boolean] [default: false]
      --mdns-domain                           custom domain name for mDNS service (default:
                                              mimocode.local)   [string] [default: "mimocode.local"]
      --cors                                  additional domains to allow for CORS
                                                                               [array] [default: []]
      --no-auth                               allow starting without authentication on non-loopback
                                              addresses (DANGEROUS)       [boolean] [default: false]
  -m, --model                                 model to use in the format of provider/model  [string]
  -c, --continue                              continue the last session                    [boolean]
  -s, --session                               session id to continue                        [string]
      --fork                                  fork the session when continuing (use with --continue
                                              or --session)                                [boolean]
      --prompt                                prompt to use                                 [string]
      --agent                                 agent to use                                  [string]
      --never-ask                             start in never-ask mode — auto-decide without asking
                                              (permissions excluded), toggle at runtime with
                                              /never-ask                  [boolean] [default: false]
      --trust                                 skip workspace trust prompt and trust the directory
                                                                          [boolean] [default: false]
      --dangerously-skip-permissions, --yolo  auto-approve permissions that are not explicitly
                                              denied (dangerous!)         [boolean] [default: false]
````

`$ mimo completion --help`

- Exit code: `1` · failed · duration 2.44 s · stdout 0 B · stderr 4994 B

````text
⠀                                       
█▀▄▀█ █ █▄ ▄█ █▀▀█ █▀▀ █▀▀█ █▀▀▄ █▀▀▀
█ ▀ █ █ █ ▀ █ █  █ █   █  █ █  █ █▀▀ 
▀   ▀ ▀ ▀   ▀ ▀▀▀▀ ▀▀▀ ▀▀▀▀ ▀▀▀  ▀▀▀▀

Commands:
  mimo completion          generate shell completion script
  mimo acp                 start ACP (Agent Client Protocol) server
  mimo mcp                 manage MCP (Model Context Protocol) servers
  mimo [project]           start mimocode tui                                              [default]
  mimo attach <url>        attach to a running mimocode server
  mimo run [message..]     run mimocode with a message
  mimo debug               debugging and troubleshooting tools
  mimo providers           manage AI providers and credentials                       [aliases: auth]
  mimo agent               manage agents
  mimo upgrade [target]    upgrade mimocode to the latest or a specific version
  mimo uninstall           uninstall mimocode and remove all related files
  mimo serve               starts a headless mimocode server
  mimo llm-server          mint and manage credentials that let a task reach this instance's models
  mimo models [provider]   list all available models
  mimo stats               show token usage and cost statistics
  mimo export [sessionID]  export session data as JSON
  mimo import <file>       import session data from local JSON without starting runs or transferring
                           live process ownership
  mimo github              manage GitHub agent
  mimo pr <number>         fetch and checkout a GitHub PR branch, then run mimocode
  mimo session             manage sessions
  mimo plugin <module>     install plugin and update config                          [aliases: plug]
  mimo db                  database tools

Positionals:
  project  path to start mimocode in                                                        [string]

Options:
  -h, --help                                  show help                                    [boolean]
  -v, --version                               show version number                          [boolean]
      --print-logs                            print logs to stderr                         [boolean]
      --log-level                             log level
                                                [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure                                  run without external plugins                 [boolean]
      --port                                  port to listen on (0 = OS-assigned ephemeral; pass an
                                              explicit port when a fixed URL is required)
                                                                               [number] [default: 0]
      --hostname                              hostname to listen on  [string] [default: "127.0.0.1"]
      --mdns                                  enable mDNS service discovery (defaults hostname to
                                              0.0.0.0)                    [boolean] [default: false]
      --mdns-domain                           custom domain name for mDNS service (default:
                                              mimocode.local)   [string] [default: "mimocode.local"]
      --cors                                  additional domains to allow for CORS
                                                                               [array] [default: []]
      --no-auth                               allow starting without authentication on non-loopback
                                              addresses (DANGEROUS)       [boolean] [default: false]
  -m, --model                                 model to use in the format of provider/model  [string]
  -c, --continue                              continue the last session                    [boolean]
  -s, --session                               session id to continue                        [string]
      --fork                                  fork the session when continuing (use with --continue
                                              or --session)                                [boolean]
      --prompt                                prompt to use                                 [string]
      --agent                                 agent to use                                  [string]
      --never-ask                             start in never-ask mode — auto-decide without asking
                                              (permissions excluded), toggle at runtime with
                                              /never-ask                  [boolean] [default: false]
      --trust                                 skip workspace trust prompt and trust the directory
                                                                          [boolean] [default: false]
      --dangerously-skip-permissions, --yolo  auto-approve permissions that are not explicitly
                                              denied (dangerous!)         [boolean] [default: false]
````

`$ mimo acp --help`

- Exit code: `0` · succeeded · duration 3.22 s · stdout 0 B · stderr 1631 B

````text
mimo acp

start ACP (Agent Client Protocol) server

Options:
  -h, --help         show help                                                             [boolean]
  -v, --version      show version number                                                   [boolean]
      --print-logs   print logs to stderr                                                  [boolean]
      --log-level    log level                  [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure         run without external plugins                                          [boolean]
      --port         port to listen on (0 = OS-assigned ephemeral; pass an explicit port when a
                     fixed URL is required)                                    [number] [default: 0]
      --hostname     hostname to listen on                           [string] [default: "127.0.0.1"]
      --mdns         enable mDNS service discovery (defaults hostname to 0.0.0.0)
                                                                          [boolean] [default: false]
      --mdns-domain  custom domain name for mDNS service (default: mimocode.local)
                                                                [string] [default: "mimocode.local"]
      --cors         additional domains to allow for CORS                      [array] [default: []]
      --no-auth      allow starting without authentication on non-loopback addresses (DANGEROUS)
                                                                          [boolean] [default: false]
      --cwd          working directory              [string] [default: "/home/z/my-project/scripts"]
````

`$ mimo mcp --help`

- Exit code: `0` · succeeded · duration 4.69 s · stdout 0 B · stderr 933 B

````text
mimo mcp

manage MCP (Model Context Protocol) servers

Commands:
  mimo mcp add            add an MCP server
  mimo mcp list           list MCP servers and their status                            [aliases: ls]
  mimo mcp auth [name]    authenticate with an OAuth-enabled MCP server
  mimo mcp logout [name]  remove OAuth credentials for an MCP server
  mimo mcp debug <name>   debug OAuth connection for an MCP server

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo attach --help`

- Exit code: `0` · succeeded · duration 2.6 s · stdout 0 B · stderr 1190 B

````text
mimo attach <url>

attach to a running mimocode server

Positionals:
  url  server base URL printed by `mimo serve`                                   [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --dir         directory to run in                                                     [string]
  -c, --continue    continue the last session                                              [boolean]
  -s, --session     session id to continue                                                  [string]
      --fork        fork the session when continuing (use with --continue or --session)    [boolean]
  -p, --password    basic auth password (defaults to MIMOCODE_SERVER_PASSWORD)              [string]
````

`$ mimo run --help`

- Exit code: `0` · succeeded · duration 3.19 s · stdout 0 B · stderr 3489 B

````text
mimo run [message..]

run mimocode with a message

Positionals:
  message  message to send                                                     [array] [default: []]

Options:
  -h, --help                                  show help                                    [boolean]
  -v, --version                               show version number                          [boolean]
      --print-logs                            print logs to stderr                         [boolean]
      --log-level                             log level
                                                [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure                                  run without external plugins                 [boolean]
      --command                               the command to run, use message for args      [string]
  -c, --continue                              continue the last session                    [boolean]
  -s, --session                               session id to continue                        [string]
      --fork                                  fork the session before continuing (requires
                                              --continue or --session)                     [boolean]
  -m, --model                                 model to use in the format of provider/model  [string]
      --agent                                 agent to use                                  [string]
      --format                                format: default (formatted) or json (raw JSON events)
                                          [string] [choices: "default", "json"] [default: "default"]
  -f, --file                                  file(s) to attach to message                   [array]
      --title                                 title for the session (uses truncated prompt if no
                                              value provided)                               [string]
      --attach                                attach to a running mimocode server (use the URL
                                              printed by `mimo serve`)                      [string]
  -p, --password                              basic auth password (defaults to
                                              MIMOCODE_SERVER_PASSWORD)                     [string]
      --dir                                   directory to run in, path on remote server if
                                              attaching                                     [string]
      --port                                  port for the local server (defaults to random port if
                                              no value provided)                            [number]
      --variant                               model variant (provider-specific reasoning effort,
                                              e.g., high, max, minimal)                     [string]
      --thinking                              show thinking blocks        [boolean] [default: false]
      --role                                  role for the injected message (assistant injects text
                                              as model output then triggers continuation)
                                                             [string] [choices: "user", "assistant"]
      --dangerously-skip-permissions, --yolo  auto-approve permissions that are not explicitly
                                              denied (dangerous!)         [boolean] [default: false]
````

`$ mimo debug --help`

- Exit code: `0` · succeeded · duration 3.51 s · stdout 0 B · stderr 1149 B

````text
mimo debug

debugging and troubleshooting tools

Commands:
  mimo debug config        show resolved configuration
  mimo debug lsp           LSP debugging utilities
  mimo debug rg            ripgrep debugging utilities
  mimo debug file          file system debugging utilities
  mimo debug scrap         list all known projects
  mimo debug skill         list all available skills
  mimo debug snapshot      snapshot debugging utilities
  mimo debug agent <name>  show agent configuration details
  mimo debug paths         show global paths (data, config, cache, state)
  mimo debug wait          wait indefinitely (for debugging)

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo providers --help`

- Exit code: `0` · succeeded · duration 4.54 s · stdout 0 B · stderr 858 B

````text
mimo providers

manage AI providers and credentials

Commands:
  mimo providers list         list providers and credentials                           [aliases: ls]
  mimo providers login [url]  log in to a provider
  mimo providers logout       log out from a configured provider
  mimo providers whoami       show current logged-in user info

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo agent --help`

- Exit code: `0` · succeeded · duration 4.93 s · stdout 0 B · stderr 639 B

````text
mimo agent

manage agents

Commands:
  mimo agent create  create a new agent
  mimo agent list    list all available agents

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo upgrade --help`

- Exit code: `0` · succeeded · duration 3.3 s · stdout 0 B · stderr 854 B

````text
mimo upgrade [target]

upgrade mimocode to the latest or a specific version

Positionals:
  target  version to upgrade to, for ex '0.1.48' or 'v0.1.48'                               [string]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
  -m, --method      installation method to use
                          [string] [choices: "curl", "npm", "pnpm", "bun", "brew", "choco", "scoop"]
````

`$ mimo uninstall --help`

- Exit code: `0` · succeeded · duration 2.5 s · stdout 0 B · stderr 983 B

````text
mimo uninstall

uninstall mimocode and remove all related files

Options:
  -h, --help         show help                                                             [boolean]
  -v, --version      show version number                                                   [boolean]
      --print-logs   print logs to stderr                                                  [boolean]
      --log-level    log level                  [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure         run without external plugins                                          [boolean]
  -c, --keep-config  keep configuration files                             [boolean] [default: false]
  -d, --keep-data    keep session data and snapshots                      [boolean] [default: false]
      --dry-run      show what would be removed without removing          [boolean] [default: false]
  -f, --force        skip confirmation prompts                            [boolean] [default: false]
````

`$ mimo serve --help`

- Exit code: `0` · succeeded · duration 3.07 s · stdout 0 B · stderr 1525 B

````text
mimo serve

starts a headless mimocode server

Options:
  -h, --help         show help                                                             [boolean]
  -v, --version      show version number                                                   [boolean]
      --print-logs   print logs to stderr                                                  [boolean]
      --log-level    log level                  [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure         run without external plugins                                          [boolean]
      --port         port to listen on (0 = OS-assigned ephemeral; pass an explicit port when a
                     fixed URL is required)                                    [number] [default: 0]
      --hostname     hostname to listen on                           [string] [default: "127.0.0.1"]
      --mdns         enable mDNS service discovery (defaults hostname to 0.0.0.0)
                                                                          [boolean] [default: false]
      --mdns-domain  custom domain name for mDNS service (default: mimocode.local)
                                                                [string] [default: "mimocode.local"]
      --cors         additional domains to allow for CORS                      [array] [default: []]
      --no-auth      allow starting without authentication on non-loopback addresses (DANGEROUS)
                                                                          [boolean] [default: false]
````

`$ mimo llm-server --help`

- Exit code: `0` · succeeded · duration 3.62 s · stdout 0 B · stderr 859 B

````text
mimo llm-server

mint and manage credentials that let a task reach this instance's models

Commands:
  mimo llm-server issue        mint a token for the local LLM server and print how to reach it
  mimo llm-server list         list tokens issued for this directory
  mimo llm-server revoke [id]  revoke a token by id, or every token with --all

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo models --help`

- Exit code: `0` · succeeded · duration 3.68 s · stdout 0 B · stderr 882 B

````text
mimo models [provider]

list all available models

Positionals:
  provider  provider ID to filter models by                                                 [string]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --verbose     use more verbose model output (includes metadata like costs)           [boolean]
      --refresh     refresh the models cache from models.dev                               [boolean]
````

`$ mimo stats --help`

- Exit code: `0` · succeeded · duration 3.68 s · stdout 0 B · stderr 997 B

````text
mimo stats

show token usage and cost statistics

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --days        show stats for the last N days (default: all time)                      [number]
      --tools       number of tools to show (default: all)                                  [number]
      --models      show model statistics (default: hidden). Pass a number to show top N, otherwise
                    shows all
      --project     filter by project (default: all projects, empty string: current project)[string]
````

`$ mimo export --help`

- Exit code: `0` · succeeded · duration 3.59 s · stdout 0 B · stderr 784 B

````text
mimo export [sessionID]

export session data as JSON

Positionals:
  sessionID  session id to export                                                           [string]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --sanitize    redact sensitive transcript and file data                              [boolean]
````

`$ mimo import --help`

- Exit code: `0` · succeeded · duration 4.1 s · stdout 0 B · stderr 747 B

````text
mimo import <file>

import session data from local JSON without starting runs or transferring live process ownership

Positionals:
  file  path to local JSON file                                                  [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo github --help`

- Exit code: `0` · succeeded · duration 4.68 s · stdout 0 B · stderr 651 B

````text
mimo github

manage GitHub agent

Commands:
  mimo github install  install the GitHub agent
  mimo github run      run the GitHub agent

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo pr --help`

- Exit code: `0` · succeeded · duration 2.9 s · stdout 0 B · stderr 705 B

````text
mimo pr <number>

fetch and checkout a GitHub PR branch, then run mimocode

Positionals:
  number  PR number to checkout                                                  [number] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo session --help`

- Exit code: `0` · succeeded · duration 2.31 s · stdout 0 B · stderr 755 B

````text
mimo session

manage sessions

Commands:
  mimo session list                list sessions
  mimo session delete <sessionID>  delete a session
  mimo session import-claude       import Claude Code sessions (~/.claude/projects) into mimocode

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo plugin --help`

- Exit code: `0` · succeeded · duration 2.56 s · stdout 0 B · stderr 887 B

````text
mimo plugin <module>

install plugin and update config

Positionals:
  module  npm module name                                                        [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
  -g, --global      install in global config                              [boolean] [default: false]
  -f, --force       replace existing plugin version                       [boolean] [default: false]
````

`$ mimo db --help`

- Exit code: `0` · succeeded · duration 4.33 s · stdout 0 B · stderr 991 B

````text
mimo db

database tools

Commands:
  mimo db [query]     open an interactive sqlite3 shell or run a query                     [default]
  mimo db path        print the database path
  mimo db migrate     migrate JSON data to SQLite (merges with existing data)

Positionals:
  query  SQL query to execute                                                               [string]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --format      Output format                 [string] [choices: "json", "tsv"] [default: "tsv"]
````

`$ mimo mcp add --help`

- Exit code: `0` · succeeded · duration 3.2 s · stdout 0 B · stderr 547 B

````text
mimo mcp add

add an MCP server

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo mcp list --help`

- Exit code: `0` · succeeded · duration 4.28 s · stdout 0 B · stderr 564 B

````text
mimo mcp list

list MCP servers and their status

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo mcp auth --help`

- Exit code: `0` · succeeded · duration 2.88 s · stdout 0 B · stderr 810 B

````text
mimo mcp auth [name]

authenticate with an OAuth-enabled MCP server

Commands:
  mimo mcp auth list  list OAuth-capable MCP servers and their auth status             [aliases: ls]

Positionals:
  name  name of the MCP server                                                              [string]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo mcp logout --help`

- Exit code: `0` · succeeded · duration 2.6 s · stdout 0 B · stderr 697 B

````text
mimo mcp logout [name]

remove OAuth credentials for an MCP server

Positionals:
  name  name of the MCP server                                                              [string]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo mcp debug --help`

- Exit code: `0` · succeeded · duration 2.34 s · stdout 0 B · stderr 694 B

````text
mimo mcp debug <name>

debug OAuth connection for an MCP server

Positionals:
  name  name of the MCP server                                                   [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug config --help`

- Exit code: `0` · succeeded · duration 1.67 s · stdout 0 B · stderr 562 B

````text
mimo debug config

show resolved configuration

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug lsp --help`

- Exit code: `0` · succeeded · duration 1.58 s · stdout 0 B · stderr 769 B

````text
mimo debug lsp

LSP debugging utilities

Commands:
  mimo debug lsp diagnostics <file>      get diagnostics for a file
  mimo debug lsp symbols <query>         search workspace symbols
  mimo debug lsp document-symbols <uri>  get symbols from a document

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug rg --help`

- Exit code: `0` · succeeded · duration 1.55 s · stdout 0 B · stderr 760 B

````text
mimo debug rg

ripgrep debugging utilities

Commands:
  mimo debug rg tree              show file tree using ripgrep
  mimo debug rg files             list files using ripgrep
  mimo debug rg search <pattern>  search file contents using ripgrep

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug file --help`

- Exit code: `0` · succeeded · duration 1.68 s · stdout 0 B · stderr 869 B

````text
mimo debug file

file system debugging utilities

Commands:
  mimo debug file read <path>     read file contents as JSON
  mimo debug file status          show file status information
  mimo debug file list <path>     list files in a directory
  mimo debug file search <query>  search files by query
  mimo debug file tree [dir]      show directory tree

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug scrap --help`

- Exit code: `0` · succeeded · duration 1.59 s · stdout 0 B · stderr 557 B

````text
mimo debug scrap

list all known projects

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug skill --help`

- Exit code: `0` · succeeded · duration 1.73 s · stdout 0 B · stderr 559 B

````text
mimo debug skill

list all available skills

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug snapshot --help`

- Exit code: `0` · succeeded · duration 1.58 s · stdout 0 B · stderr 774 B

````text
mimo debug snapshot

snapshot debugging utilities

Commands:
  mimo debug snapshot track         track current snapshot state
  mimo debug snapshot patch <hash>  show patch for a snapshot hash
  mimo debug snapshot diff <hash>   show diff for a snapshot hash

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug agent --help`

- Exit code: `0` · succeeded · duration 1.48 s · stdout 0 B · stderr 890 B

````text
mimo debug agent <name>

show agent configuration details

Positionals:
  name  Agent name                                                               [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --tool        Tool id to execute                                                      [string]
      --params      Tool params as JSON or a JS object literal                              [string]
````

`$ mimo debug paths --help`

- Exit code: `0` · succeeded · duration 1.62 s · stdout 0 B · stderr 580 B

````text
mimo debug paths

show global paths (data, config, cache, state)

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug wait --help`

- Exit code: `0` · succeeded · duration 1.48 s · stdout 0 B · stderr 566 B

````text
mimo debug wait

wait indefinitely (for debugging)

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo providers list --help`

- Exit code: `0` · succeeded · duration 2.0 s · stdout 0 B · stderr 567 B

````text
mimo providers list

list providers and credentials

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo providers login --help`

- Exit code: `0` · succeeded · duration 3.38 s · stdout 0 B · stderr 881 B

````text
mimo providers login [url]

log in to a provider

Positionals:
  url  mimocode auth provider                                                               [string]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
  -p, --provider    provider id or name to log in to (skips provider selection)             [string]
  -m, --method      login method label (skips method selection)                             [string]
````

`$ mimo providers logout --help`

- Exit code: `0` · succeeded · duration 3.99 s · stdout 0 B · stderr 573 B

````text
mimo providers logout

log out from a configured provider

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo providers whoami --help`

- Exit code: `0` · succeeded · duration 3.72 s · stdout 0 B · stderr 571 B

````text
mimo providers whoami

show current logged-in user info

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo agent create --help`

- Exit code: `0` · succeeded · duration 4.28 s · stdout 0 B · stderr 1159 B

````text
mimo agent create

create a new agent

Options:
  -h, --help         show help                                                             [boolean]
  -v, --version      show version number                                                   [boolean]
      --print-logs   print logs to stderr                                                  [boolean]
      --log-level    log level                  [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure         run without external plugins                                          [boolean]
      --path         directory path to generate the agent file                              [string]
      --description  what the agent should do                                               [string]
      --mode         agent mode                     [string] [choices: "all", "primary", "subagent"]
      --tools        comma-separated list of tools to enable (default: all). Available: "bash, read,
                     write, edit, glob, grep, webfetch, actor, task"                        [string]
  -m, --model        model to use in the format of provider/model                           [string]
````

`$ mimo agent list --help`

- Exit code: `0` · succeeded · duration 3.44 s · stdout 0 B · stderr 558 B

````text
mimo agent list

list all available agents

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo llm-server issue --help`

- Exit code: `0` · succeeded · duration 2.6 s · stdout 0 B · stderr 1188 B

````text
mimo llm-server issue

mint a token for the local LLM server and print how to reach it

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --ttl         sliding lifetime, measured from last use (e.g. 30m, 12h, 1d, none)      [string]
      --max-age     absolute ceiling from issue regardless of activity (e.g. 7d, none)      [string]
      --model       restrict this token to the given provider/model (repeatable)
                                                                               [array] [default: []]
      --label       a note for `llm-server list`, e.g. the skill's name                     [string]
      --json        print connection details as JSON                      [boolean] [default: false]
````

`$ mimo llm-server list --help`

- Exit code: `0` · succeeded · duration 2.58 s · stdout 0 B · stderr 676 B

````text
mimo llm-server list

list tokens issued for this directory

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --json                                                              [boolean] [default: false]
````

`$ mimo llm-server revoke --help`

- Exit code: `0` · succeeded · duration 3.87 s · stdout 0 B · stderr 808 B

````text
mimo llm-server revoke [id]

revoke a token by id, or every token with --all

Positionals:
  id  token id from `llm-server list`                                                       [string]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --all         revoke every token for this directory                 [boolean] [default: false]
````

`$ mimo github install --help`

- Exit code: `0` · succeeded · duration 3.82 s · stdout 0 B · stderr 561 B

````text
mimo github install

install the GitHub agent

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo github run --help`

- Exit code: `0` · succeeded · duration 3.02 s · stdout 0 B · stderr 755 B

````text
mimo github run

run the GitHub agent

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --event       GitHub mock event to run the agent for                                  [string]
      --token       GitHub personal access token (github_pat_********)                      [string]
````

`$ mimo session list --help`

- Exit code: `0` · succeeded · duration 2.25 s · stdout 0 B · stderr 750 B

````text
mimo session list

list sessions

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
  -n, --max-count   limit to N most recent sessions                                         [number]
      --format      output format             [string] [choices: "table", "json"] [default: "table"]
````

`$ mimo session delete --help`

- Exit code: `0` · succeeded · duration 2.68 s · stdout 0 B · stderr 680 B

````text
mimo session delete <sessionID>

delete a session

Positionals:
  sessionID  session ID to delete                                                [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo session import-claude --help`

- Exit code: `0` · succeeded · duration 2.7 s · stdout 0 B · stderr 707 B

````text
mimo session import-claude

import Claude Code sessions (~/.claude/projects) into mimocode

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --force       re-sync every session, ignoring the mtime cache       [boolean] [default: false]
````

`$ mimo completion bash --help`

- Exit code: `1` · failed · duration 2.9 s · stdout 0 B · stderr 4994 B

````text
⠀                                       
█▀▄▀█ █ █▄ ▄█ █▀▀█ █▀▀ █▀▀█ █▀▀▄ █▀▀▀
█ ▀ █ █ █ ▀ █ █  █ █   █  █ █  █ █▀▀ 
▀   ▀ ▀ ▀   ▀ ▀▀▀▀ ▀▀▀ ▀▀▀▀ ▀▀▀  ▀▀▀▀

Commands:
  mimo completion          generate shell completion script
  mimo acp                 start ACP (Agent Client Protocol) server
  mimo mcp                 manage MCP (Model Context Protocol) servers
  mimo [project]           start mimocode tui                                              [default]
  mimo attach <url>        attach to a running mimocode server
  mimo run [message..]     run mimocode with a message
  mimo debug               debugging and troubleshooting tools
  mimo providers           manage AI providers and credentials                       [aliases: auth]
  mimo agent               manage agents
  mimo upgrade [target]    upgrade mimocode to the latest or a specific version
  mimo uninstall           uninstall mimocode and remove all related files
  mimo serve               starts a headless mimocode server
  mimo llm-server          mint and manage credentials that let a task reach this instance's models
  mimo models [provider]   list all available models
  mimo stats               show token usage and cost statistics
  mimo export [sessionID]  export session data as JSON
  mimo import <file>       import session data from local JSON without starting runs or transferring
                           live process ownership
  mimo github              manage GitHub agent
  mimo pr <number>         fetch and checkout a GitHub PR branch, then run mimocode
  mimo session             manage sessions
  mimo plugin <module>     install plugin and update config                          [aliases: plug]
  mimo db                  database tools

Positionals:
  project  path to start mimocode in                                                        [string]

Options:
  -h, --help                                  show help                                    [boolean]
  -v, --version                               show version number                          [boolean]
      --print-logs                            print logs to stderr                         [boolean]
      --log-level                             log level
                                                [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure                                  run without external plugins                 [boolean]
      --port                                  port to listen on (0 = OS-assigned ephemeral; pass an
                                              explicit port when a fixed URL is required)
                                                                               [number] [default: 0]
      --hostname                              hostname to listen on  [string] [default: "127.0.0.1"]
      --mdns                                  enable mDNS service discovery (defaults hostname to
                                              0.0.0.0)                    [boolean] [default: false]
      --mdns-domain                           custom domain name for mDNS service (default:
                                              mimocode.local)   [string] [default: "mimocode.local"]
      --cors                                  additional domains to allow for CORS
                                                                               [array] [default: []]
      --no-auth                               allow starting without authentication on non-loopback
                                              addresses (DANGEROUS)       [boolean] [default: false]
  -m, --model                                 model to use in the format of provider/model  [string]
  -c, --continue                              continue the last session                    [boolean]
  -s, --session                               session id to continue                        [string]
      --fork                                  fork the session when continuing (use with --continue
                                              or --session)                                [boolean]
      --prompt                                prompt to use                                 [string]
      --agent                                 agent to use                                  [string]
      --never-ask                             start in never-ask mode — auto-decide without asking
                                              (permissions excluded), toggle at runtime with
                                              /never-ask                  [boolean] [default: false]
      --trust                                 skip workspace trust prompt and trust the directory
                                                                          [boolean] [default: false]
      --dangerously-skip-permissions, --yolo  auto-approve permissions that are not explicitly
                                              denied (dangerous!)         [boolean] [default: false]
````

`$ mimo debug lsp diagnostics --help`

- Exit code: `0` · succeeded · duration 1.61 s · stdout 0 B · stderr 692 B

````text
mimo debug lsp diagnostics <file>

get diagnostics for a file

Positionals:
  file                                                                           [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug lsp symbols --help`

- Exit code: `0` · succeeded · duration 1.68 s · stdout 0 B · stderr 687 B

````text
mimo debug lsp symbols <query>

search workspace symbols

Positionals:
  query                                                                          [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug lsp document-symbols --help`

- Exit code: `0` · succeeded · duration 1.58 s · stdout 0 B · stderr 697 B

````text
mimo debug lsp document-symbols <uri>

get symbols from a document

Positionals:
  uri                                                                            [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug file read --help`

- Exit code: `0` · succeeded · duration 1.74 s · stdout 0 B · stderr 686 B

````text
mimo debug file read <path>

read file contents as JSON

Positionals:
  path  File path to read                                                        [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug file status --help`

- Exit code: `0` · succeeded · duration 1.5 s · stdout 0 B · stderr 568 B

````text
mimo debug file status

show file status information

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug file list --help`

- Exit code: `0` · succeeded · duration 2.21 s · stdout 0 B · stderr 685 B

````text
mimo debug file list <path>

list files in a directory

Positionals:
  path  File path to list                                                        [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug file search --help`

- Exit code: `0` · succeeded · duration 3.12 s · stdout 0 B · stderr 684 B

````text
mimo debug file search <query>

search files by query

Positionals:
  query  Search query                                                            [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug file tree --help`

- Exit code: `0` · succeeded · duration 3.63 s · stdout 0 B · stderr 678 B

````text
mimo debug file tree [dir]

show directory tree

Positionals:
  dir  Directory to tree                            [string] [default: "/home/z/my-project/scripts"]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug rg tree --help`

- Exit code: `0` · succeeded · duration 3.58 s · stdout 0 B · stderr 665 B

````text
mimo debug rg tree

show file tree using ripgrep

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --limit                                                                               [number]
````

`$ mimo debug rg files --help`

- Exit code: `0` · succeeded · duration 3.54 s · stdout 0 B · stderr 864 B

````text
mimo debug rg files

list files using ripgrep

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --query       Filter files by query                                                   [string]
      --glob        Glob pattern to match files                                             [string]
      --limit       Limit number of results                                                 [number]
````

`$ mimo debug rg search --help`

- Exit code: `0` · succeeded · duration 3.8 s · stdout 0 B · stderr 899 B

````text
mimo debug rg search <pattern>

search file contents using ripgrep

Positionals:
  pattern  Search pattern                                                        [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
      --glob        File glob patterns                                                       [array]
      --limit       Limit number of results                                                 [number]
````

`$ mimo debug snapshot track --help`

- Exit code: `0` · succeeded · duration 3.61 s · stdout 0 B · stderr 571 B

````text
mimo debug snapshot track

track current snapshot state

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug snapshot patch --help`

- Exit code: `0` · succeeded · duration 2.06 s · stdout 0 B · stderr 695 B

````text
mimo debug snapshot patch <hash>

show patch for a snapshot hash

Positionals:
  hash  hash                                                                     [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo debug snapshot diff --help`

- Exit code: `0` · succeeded · duration 1.55 s · stdout 0 B · stderr 693 B

````text
mimo debug snapshot diff <hash>

show diff for a snapshot hash

Positionals:
  hash  hash                                                                     [string] [required]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo mcp auth list --help`

- Exit code: `0` · succeeded · duration 2.16 s · stdout 0 B · stderr 703 B

````text
mimo mcp auth list

list OAuth-capable MCP servers and their auth status

Positionals:
  name  name of the MCP server                                                              [string]

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo db path --help`

- Exit code: `0` · succeeded · duration 1.57 s · stdout 0 B · stderr 553 B

````text
mimo db path

print the database path

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````

`$ mimo db migrate --help`

- Exit code: `0` · succeeded · duration 1.52 s · stdout 0 B · stderr 588 B

````text
mimo db migrate

migrate JSON data to SQLite (merges with existing data)

Options:
  -h, --help        show help                                                              [boolean]
  -v, --version     show version number                                                    [boolean]
      --print-logs  print logs to stderr                                                   [boolean]
      --log-level   log level                   [string] [choices: "DEBUG", "INFO", "WARN", "ERROR"]
      --pure        run without external plugins                                           [boolean]
````


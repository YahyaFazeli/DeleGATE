# Qoder CLI — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | Qoder CLI |
| Vendor | Alibaba (Qoder) |
| Executable name | `qoder` |
| Installed version | `1.1.107` |
| Executable path | `/home/z/.npm-global/bin/qoder` |
| Official website | https://qoder.com/cli |
| Official documentation | https://docs.qoder.com/cli/installation (and sibling pages under docs.qoder.com/cli) |
| Source repository | Not publicly advertised in package metadata; official docs at docs.qoder.com |
| Package / distribution channel | npm: @qoder-ai/qodercli@1.1.107 (registry.npmjs.org) |
| Runtime requirement | Node.js ≥ 20 required only for the npm installation route |
| Identity verification | `qoder --version` → `1.1.107` |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- Installation script (recommended by docs.qoder.com): `curl -fsSL https://qoder.com/install | bash`
- npm (documented alternative; “not recommended for new installations” by upstream): `npm install -g @qoder-ai/qodercli`
- A China-region variant (`qoder.com.cn`) is documented by Alibaba Cloud for Qoder CLI CN; the international package was used here.

### Method used in this environment
```bash
npm install -g @qoder-ai/qodercli@latest
```
- Source: official npm registry, package `@qoder-ai/qodercli` (publisher: qoder-ai; homepage qoder.com/cli).
- Package manager: npm 11.21.3, user prefix `/home/z/.npm-global`.
- Result: version 1.1.107; `qoder --version` and the complete help extraction succeeded.

### Dependencies and PATH
- Node.js 24.23.0 present; `/home/z/.npm-global/bin` already on `PATH`.

### Caveats
- npm reported that dependency install scripts (`sharp@0.34.5` and the package's own postinstall) were not executed because of this environment's npm `allowScripts` policy; the CLI was verified functional across all 59 help captures.
- On first execution the CLI installed a **dispatcher**: a `QODER_DISPATCHER_PATH v1` block was appended to `~/.bashrc` and `~/.profile`, prepending `$HOME/.qoder/entry` to `PATH` in future shells. This is default product behaviour (part of its self-update design), observed and documented here; no other settings were changed.
- Several help surfaces are **authentication-gated** and fail without login: `qoder help`, `qoder help skills`, `qoder help wiki`, `qoder wiki --help`, `qoder sites list --help` (exact errors captured verbatim in the transcript and reflected in the coverage checklist). Actual use requires `qoder login`; authentication was **not** performed.

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.npm-global/bin/qoder` |
| Resolved target | /home/z/.npm-global/lib/node_modules/@qoder-ai/qodercli/bundle/qoder-npm-dispatcher.cjs (npm dispatcher entry) |
| Installed version | `1.1.107` |
| Package | npm: @qoder-ai/qodercli@1.1.107 (registry.npmjs.org) |
| Help transcript | 59 invocations (50 succeeded, 9 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

- **Interactive REPL (default)**: root help: "Defaults to interactive mode." Docs: `qoder` in a project root opens the TUI [docs-only framing; consistent with help]. Positional `Arguments: query — Initial prompt.` seeds the session.
- **Non-interactive single prompt**: `-p, --print` — "Print response and exit (non-interactive)". Note: unlike Copilot, `--print` takes no prompt value; the prompt is the positional `query` argument and/or stdin (docs show `qoder -p hi`) [stdin detail docs-only]. `-i, --prompt-interactive <text>` — "Execute prompt and continue in interactive mode".
- **Working directory**: `-w, --cwd <dir>` — "Change working directory before startup". `--worktree [name]` — "Start in a new git worktree". Docs (Run Tasks): worktrees live under `<repo>/.qoder/worktrees/<flattened-name>` with branch `worktree-<flattened-name>` [docs-only].
- **Session/resume**: `-c, --continue` ("Continue the most recent session"), `-r, --resume [id]`, `--fork-session` ("Create a new session from a resumed conversation"), `-n, --name <name>`, `--session-id <id>`, `--list-sessions` ("List available sessions and exit"), `--delete-session <index>`, `--no-session-persistence` ("Disable session persistence … (only works with --print)"). Remote: `--remote-session <id>`, `--remote-control <session-id>`, `--remote [task]`.
- **Agentic behaviors**: `--agent <name>` ("Agent for the current session"), `--agents <json>` ("JSON object defining custom agents"), `--system-prompt <text>`, `--append-system-prompt <text>`, `--output-style <style>`, `--max-output-tokens <size>`, `--max-model-request-retries <count>`, `--permission-mode <mode>`. Docs describe additional working modes (Plan, Goal, Scheduled Task, /loop, Headless) reachable via slash commands/skills rather than root flags [docs-only].
- **Attachments**: `--attachment <file>` — "Attach files to the initial prompt".
- **Misc**: `-d, --debug` ("Run in debug mode (default: false)"); `--config-dir <dir>`; `--setting-sources <source>`; `--settings <json>`; `--input-format <format>`; `-o, --output-format <format>`.

## 5. Global options

All root options from captured `qoder --help` (47 options) plus the positional argument. Default = Unknown unless the help states it.

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-d, --debug` | none | "Run in debug mode" | `false` | `(default: false)` in help |
| `-m, --model <model>` | model | "Model for the current session. Default and New Models use model name; Custom uses modelID" | Unknown | Docs: `--model efficient`, `--model auto` work for tiers [docs-only values] |
| `--reasoning-effort <level>` | level | "Set reasoning effort level" | Unknown | Allowed values not enumerated in help; docs show low/medium/high/xhigh/max per model [docs-only values] |
| `--thinking <mode>` | mode | "Set thinking mode (auto, adaptive, enabled, or disabled)" | Unknown | Enumerated in help |
| `--thinking-budget <tokens>` | tokens | "Set a fixed thinking token budget (implies --thinking enabled)" | Unknown | |
| `--context-window <size>` | size | "Explicit context window for supported models" | Unknown | Docs example `--context-window 400000` [docs-only value] |
| `-i, --prompt-interactive <text>` | text | "Execute prompt and continue in interactive mode" | Unknown | |
| `-w, --cwd <dir>` | dir | "Change working directory before startup" | Unknown | |
| `--config-dir <dir>` | dir | "Use a custom user-level config root for this run" | Unknown | Docs: default config root `~/.qoder`, env `QODER_CONFIG_DIR` [docs-only] |
| `--worktree [name]` | optional name | "Start in a new git worktree" | Unknown | |
| `--permission-mode <mode>` | mode | "Set the permission mode" | Unknown | `(choices: default, accept_edits, bypass_permissions, dont_ask, auto)` |
| `--dangerously-skip-permissions` | none | "Bypass all permission checks" | Unknown | Dangerous; see permission section |
| `--allowed-mcp-server-names <name>` | name | "Allowed MCP server names" | Unknown | |
| `--tools <tools...>` | tools (variadic) | "Restrict available built-in tools (\"\" to disable all, \"default\" for all; use -p or -- to separate from query)" | Unknown | Variadic |
| `--allowed-tools <tool>` | tool | "Tools to allow" | Unknown | Repeatable not stated |
| `--disallowed-tools <tool>` | tool | "Tools to deny" | Unknown | |
| `--attachment <file>` | file | "Attach files to the initial prompt" | Unknown | |
| `--plugin-dir <dir>` | dir | "Plugin directories to load" | Unknown | |
| `-c, --continue` | none | "Continue the most recent session" | Unknown | |
| `--fork-session` | none | "Create a new session from a resumed conversation" | Unknown | |
| `-r, --resume [id]` | optional id | "Resume a previous session by identifier" | Unknown | |
| `-n, --name <name>` | name | "Set a display name for this session" | Unknown | |
| `--session-id <id>` | id | "Use a specific session ID" | Unknown | |
| `--list-sessions` | none | "List available sessions and exit" | Unknown | |
| `--delete-session <index>` | index | "Delete a session by index number" | Unknown | Index-based |
| `--add-dir <dir>` | dir | "Additional directories to include in the workspace" | Unknown | |
| `-o, --output-format <format>` | format | "The format of the CLI output" | Unknown | Choices not enumerated in help; docs: text, JSON, stream-json [docs-only values] |
| `--input-format <format>` | format | "The format of the CLI input" | Unknown | Choices not enumerated in help |
| `--max-output-tokens <size>` | size | "Set maximum model output tokens" | Unknown | |
| `-p, --print` | none | "Print response and exit (non-interactive)" | Unknown | Takes no value; prompt via positional `query`/stdin |
| `--no-session-persistence` | none | "Disable session persistence - sessions will not be saved to disk and cannot be resumed (only works with --print)" | Unknown | `--print` only |
| `--agent <name>` | name | "Agent for the current session" | Unknown | |
| `--agents <json>` | json | "JSON object defining custom agents" | Unknown | |
| `--append-system-prompt <text>` | text | "Append to the default system prompt" | Unknown | |
| `--system-prompt <text>` | text | "System prompt for the session" | Unknown | |
| `--output-style <style>` | style | "Output style for this session" | Unknown | |
| `--max-model-request-retries <count>` | count | "Maximum retries for Provider model requests" | Unknown | |
| `--mcp-config <config>` | config | "Load MCP servers from JSON file(s) or inline JSON" | Unknown | |
| `--strict-mcp-config` | none | "Only use MCP servers from --mcp-config" | `false` | `(default: false)` in help |
| `--setting-sources <source>` | source | "Setting sources to load (user, project, local)" | Unknown | |
| `--settings <json>` | json | "Load additional settings from a JSON file path or inline JSON string" | Unknown | |
| `-v, --version` | none | "output the version number" | — | |
| `--list-models` | none | "List available models for the current user" | Unknown | Not executed (safety rule: no live model lists) |
| `--remote-session <id>` | id | "Cold-load and attach to an existing remote session" | Unknown | |
| `--remote-control <session-id>` | session-id | "Run a headless Worker for an existing remote session." | Unknown | Distinct from the `remote-control` subcommand (daemon) |
| `--remote [task]` | optional task | "Create a cloud remote session and print its access URL (preset: \"\")" | Unknown | |
| `-h, --help` | none | "display help for command" | — | |

Positional argument: `query` — "Initial prompt."

## 6. Complete command hierarchy

```
qoder (root) — interactive TUI by default; positional query; -p/--print for non-interactive
├── hooks (hook)                Manage hooks
│   └── migrate                 Migrate hooks from Claude Code to Qoder CLI
├── update                      Update to the latest version
├── rollback                    Rollback to a previous version
├── plugins (plugin)            Manage plugins
│   ├── list                    List installed plugins
│   ├── validate                Validate a plugin from a local directory or manifest
│   ├── install (i)             Install a plugin
│   ├── uninstall (remove)      Uninstall a plugin
│   ├── enable                  Enable a disabled plugin
│   ├── disable                 Disable an enabled plugin (-a/--all)
│   ├── update                  Update a plugin from its marketplace
│   └── marketplace (mp)        Manage plugin marketplaces
│       ├── add                 Add a marketplace (URL, path, or GitHub repo)
│       ├── remove (rm)         Remove a configured marketplace
│       ├── list                List all configured marketplaces
│       └── update              Update marketplace(s) from their source
├── mcp                         Configure and manage MCP servers
│   ├── add                     Add a server
│   ├── add-json                Add a server from a JSON config string
│   ├── remove                  Remove a server
│   ├── get                     Get details about an MCP server
│   ├── list                    List all configured MCP servers
│   ├── enable                  Enable an MCP server (--session to clear session-only disable)
│   ├── disable                 Disable an MCP server (--session for session-only)
│   └── reset-project-choices   Reset approved/rejected project-scoped (.mcp.json) servers
├── commit                      Generate a commit message and commit changes
├── agents (agent)              Manage agents
│   └── list                    Lists discovered agents
├── skills (skill)              Manage agent skills
│   ├── list                    Lists discovered agent skills
│   ├── enable                  Enables an agent skill
│   ├── disable                 Disables an agent skill
│   ├── inherit                 Clear a local skill override to restore inheritance
│   ├── install                 Install an agent skill (git URL, HTTPS .zip, local path/archive)
│   ├── link                    Link an agent skill from a local path
│   └── uninstall               Uninstall an agent skill by name
├── edit-skill-overrides        Persist one skill override in local settings (stdin JSON)
├── feedback                    Submit feedback
│   └── action                  Submit Host UI action events
│       └── send                Send one Host action event from stdin
├── security                    Scan source code for security issues
│   └── scan                    Scan a repository or selected paths for security issues
├── login                       Sign in to your account
├── status                      Show session status
├── remote-control              Start the remote-control daemon
├── sites                       Build, publish and manage Qoder Sites (custom usage; auth-gated)
└── wiki                        Generate wiki documentation for projects (auth-gated even for --help)
```

Aliases observed in captured help (commander `commands:` lines): `hooks|hook`, `plugins|plugin`, `plugins install|i`, `plugins uninstall|remove`, `plugins marketplace|mp`, `plugins marketplace remove|rm`, `agents|agent`, `skills|skill`. Quirk: the alias spelling `skill` produced help while the canonical `skills` spelling failed (see Limitations).

## 7. Detailed command reference

### qoder (root)
Usage: `qodercli [options] [command] [query...]` — "Qoder CLI - Defaults to interactive mode. Use -p/--print for non-interactive output." Arguments: `query` ("Initial prompt."). 47 options (see Global options); 16 commands. Docs note: printed as "Qoder CLI" version 1.1.107 via `qoder --version` (captured).

### qoder hooks (alias: hook)
Usage: `qodercli hooks|hook [options] [command]` — "Manage hooks". Options: `-h, --help`. Child: `migrate`.

### qoder hooks migrate
Usage: `qodercli hooks migrate [options]` — "Migrate hooks from Claude Code to Qoder CLI". Options: `--from-claude` ("Migrate from Claude Code hooks (default: false)"), `-h, --help`. Children: none.

### qoder update
Usage: `qodercli update [options]` — "Update to the latest version". Options: `--check` ("Only check if an update is available without installing it."), `-h, --help`. **Never executed live** (safety rule). Docs: Auto-Upgrade enabled by default; disable via `general.enableAutoUpdate: false` in `~/.qoder/settings.json` [docs-only].

### qoder rollback
Usage: `qodercli rollback [options]` — "Rollback to a previous version". Options: `--to <version>` ("Target version to roll back to. Native installs default to the previous local version."), `-h, --help`. Children: none.

### qoder plugins (alias: plugin)
Usage: `qodercli plugins|plugin [options] [command]` — "Manage plugins". Options: `-h, --help`. Children: list, validate, install, uninstall, enable, disable, update, marketplace.

### qoder plugins list
Usage: `qodercli plugins list [options]` — "List installed plugins." Options: `--json` ("(default: false)"), `--available` ("Include available plugins from marketplaces (requires --json). (default: false)"), `-o, --output-format <format>` ("(choices: \"text\", \"json\")"), `--plugin-dir <dirs...>` ("Additional plugin directories to scan."), `-h, --help`. Children: none.

### qoder plugins validate
Usage: `qodercli plugins validate [options] <path>` — "Validates a plugin from a local directory or manifest." Argument `path`: "The path to a plugin directory or plugin manifest." Options: `--json` ("Output a structured validation report as JSON. (default: false)"), `--strict` ("Exit with status 1 when validation produces warnings. (default: false)"), `-h, --help`. Children: none.

### qoder plugins install (alias: i)
Usage: `qodercli plugins install|i [options] <plugin>` — "Install a plugin from available marketplaces, a remote HTTPS .zip URL, or a local directory path." Argument `plugin`: "Plugin name, plugin@marketplace, remote HTTPS .zip URL, or local plugin directory path." Options: `-s, --scope <scope>` ("Installation scope: \"user\" (global, default), \"project\" (shared, committed to VCS), or \"local\" (personal, not committed). (choices: \"user\", \"project\", \"local\", default: \"user\")"), `--json` ("(default: false)"), `-h, --help`. Children: none.

### qoder plugins uninstall (alias: remove)
Usage: `qodercli plugins uninstall|remove [options] <plugin>` — "Uninstall a plugin." Argument `plugin`: "Plugin name to uninstall." Options: `-s, --scope <scope>` ("Scope to uninstall from: \"user\" (global, default), \"project\" (shared, committed to VCS), or \"local\" (personal, not committed). (choices: \"user\", \"project\", \"local\", default: \"user\")"), `--keep-data` ("Preserve the plugin data directory. (default: false)"), `--json` ("(default: false)"), `-h, --help`. Children: none.

### qoder plugins enable
Usage: `qodercli plugins enable [options] <plugin>` — "Enable a disabled plugin." Argument `plugin`: "Plugin name or plugin@marketplace identifier." Options: `-s, --scope <scope>` ("Installation scope: user, project, or local (default: auto-detect). (choices: \"user\", \"project\", \"local\")"), `-h, --help`. Children: none.

### qoder plugins disable
Usage: `qodercli plugins disable [options] [plugin]` — "Disable an enabled plugin." Argument `plugin` (optional): "Plugin name or plugin@marketplace identifier." Options: `-a, --all` ("Disable all enabled plugins. (default: false)"), `-s, --scope <scope>` ("(choices: \"user\", \"project\", \"local\")"), `-h, --help`. Children: none.

### qoder plugins update
Usage: `qodercli plugins update [options] <plugin>` — "Update a plugin to the latest version from its marketplace." Argument `plugin`: "Plugin ID (e.g., my-plugin@marketplace)." Options: `-s, --scope <scope>` ("Scope to update. (choices: \"user\", \"project\", \"local\", default: \"user\")"), `-h, --help`. Children: none.

### qoder plugins marketplace (alias: mp)
Usage: `qodercli plugins marketplace|mp [options] [command]` — "Manage plugin marketplaces." Options: `-h, --help`. Children: add, remove, list, update.

### qoder plugins marketplace add
Usage: `qodercli plugins marketplace add [options] <source>` — "Add a marketplace from a URL, path, or GitHub repo." Argument `source`: "Marketplace source: owner/repo, URL, git URL, or path." Options: `--sparse <paths...>` ("Limit checkout to specific directories via git sparse-checkout."), `--scope <scope>` ("Where to declare the marketplace: user (default), project, or local. (choices: \"user\", \"project\", \"local\", default: \"user\")"), `-h, --help`. Children: none.

### qoder plugins marketplace remove (alias: rm)
Usage: `qodercli plugins marketplace remove|rm [options] <name>` — "Remove a configured marketplace." Argument `name`: "Name of the marketplace to remove." Options: `--scope <scope>` ("Remove the marketplace declaration from a specific settings scope: user, project, or local. Omit to remove it from every scope. (choices: \"user\", \"project\", \"local\")"), `-h, --help`. Children: none.

### qoder plugins marketplace list
Usage: `qodercli plugins marketplace list [options]` — "List all configured marketplaces." Options: `--json` ("(default: false)"), `-h, --help`. Children: none.

### qoder plugins marketplace update
Usage: `qodercli plugins marketplace update [options] [name]` — "Update marketplace(s) from their source; updates all if omitted." Argument `name` (optional): "Marketplace name to update." Options: `-h, --help`. Children: none.

### qoder mcp
Usage: `qodercli mcp [options] [command]` — "Configure and manage MCP servers". Options: `-h, --help`. Children: add, add-json, remove, get, list, enable, disable, reset-project-choices.

### qoder mcp add
Usage: `qodercli mcp add [options] <name> [commandOrUrl] [args...]` — "Add a server". Arguments: `name` ("Name of the server"), `commandOrUrl` ("Command (stdio) or URL (sse, http)"), `args` ("Additional arguments for the server command"). Options: `-s, --scope <scope>` ("Configuration scope (user, local, or project) (choices: \"user\", \"local\", \"project\", default: \"local\")"), `-t, --transport <transport>` ("Transport type (stdio, sse, http, ws). Defaults to stdio if not specified. (choices: \"stdio\", \"sse\", \"http\", \"ws\")"), `-e, --env <env...>` ("Set environment variables (e.g. -e KEY=value)"), `-H, --header <header...>` ("Set HTTP headers for SSE and HTTP transports (e.g. -H \"X-Api-Key: abc123\")"), `--headers-helper <headersHelper>` ("External script to generate dynamic HTTP headers."), `--client-id <clientId>` ("OAuth client ID for HTTP/SSE servers"), `--client-secret` ("Prompt for OAuth client secret (or set MCP_CLIENT_SECRET env var)"), `--callback-port <callbackPort>` ("Fixed port for OAuth callback"), `--qoder-url <qoderUrl>` ("Complete HTTPS endpoint for a Qoder-managed MCP Gateway."), `-h, --help`. Children: none.

### qoder mcp add-json
Usage: `qodercli mcp add-json [options] <name> <json>` — "Add a server from a JSON config string". Arguments: `name`, `json` ("JSON configuration string"). Options: `-s, --scope <scope>` ("(choices: \"user\", \"local\", \"project\", default: \"local\")"), `--client-secret` ("Prompt for OAuth client secret (or set MCP_CLIENT_SECRET env var)"), `-h, --help`. Children: none.

### qoder mcp remove
Usage: `qodercli mcp remove [options] <name>` — "Remove a server". Argument `name`. Options: `-s, --scope <scope>` ("Configuration scope (user, local, or project). If not specified, removes from the scope the server is defined in; errors if it exists in multiple scopes. (choices: \"user\", \"local\", \"project\")"), `-h, --help`. Children: none.

### qoder mcp get
Usage: `qodercli mcp get [options] <name>` — "Get details about an MCP server. Prints a summary of the final effective configuration by default." Argument `name`. Options: `-s, --scope <scope>` ("Only look up the server in a specific scope … Defaults to the first scope the server is defined in. (choices: \"user\", \"local\", \"project\")"), `--json` ("Print the raw stored config for the server as JSON instead of the summary view (default: false)"), `-h, --help`. Children: none.

### qoder mcp list
Usage: `qodercli mcp list [options]` — "List all configured MCP servers". Options: `-h, --help` only (no `--json` here, unlike plugins list). Children: none.

### qoder mcp enable
Usage: `qodercli mcp enable [options] <name>` — "Enable an MCP server". Argument `name` ("MCP server name to enable"). Options: `--session` ("Clear session-only disable (default: false)"), `-h, --help`. Children: none.

### qoder mcp disable
Usage: `qodercli mcp disable [options] <name>` — "Disable an MCP server". Argument `name` ("MCP server name to disable"). Options: `--session` ("Disable for current session only (default: false)"), `-h, --help`. Children: none.

### qoder mcp reset-project-choices
Usage: `qodercli mcp reset-project-choices [options]` — "Reset all approved and rejected project-scoped (.mcp.json) servers within this project". Options: `-h, --help`. Children: none.

### qoder commit
Usage: `qodercli commit [options]` — "Generate a commit message and commit changes". Options: `-m, --message <message>` ("Commit message (required)"), `-w, --workspace <workspace>` ("Working directory (defaults to current directory)"), `-h, --help`. Children: none. (The `--message` is required by the commit itself; help does not say the message is AI-generated on the fly.)

### qoder agents (alias: agent)
Usage: `qodercli agents|agent [options] [command]` — "Manage agents". Options: `--setting-sources <sources...>` ("Comma-separated list of setting sources to filter (user, project, local)"), `-h, --help`. Child: `list`.

### qoder agents list
Usage: `qodercli agents list [options]` — "Lists discovered agents." Options: `--setting-sources <sources...>`, `-h, --help`. Children: none.

### qoder skills (alias: skill)
Usage (captured via `qoder skill -h`): `qodercli skills|skill [options] [command]` — "Manage agent skills." Options: `-h, --help`. Children: list, enable, disable, inherit, install, link, uninstall. **Quirk:** `qoder skills --help` / `qoder skills -h` fail with exit 127 and stderr "Qoder IDE is not installed. Download: https://qoder.com / Tip: `qoder` (CLI) is still available - run `qoder --help`.", while the alias form `qoder skill -h` succeeds.

### qoder skills list
Usage: `qodercli skills list [options]` — "Lists discovered agent skills." Options: `--all` ("Show all skills, including built-in ones. (default: false)"), `-h, --help`. Children: none.

### qoder skills enable
Usage: `qodercli skills enable [options] <name>` — "Enables an agent skill." Argument `name` ("The name of the skill to enable."). Options: `-s, --scope <scope>` ("Settings scope for the change (default: local). (choices: \"local\", \"user\", \"workspace\", \"project\", default: \"local\")"), `-h, --help`. Children: none.

### qoder skills disable
Usage: `qodercli skills disable [options] <name>` — "Disables an agent skill." Argument `name`. Options: `-s, --scope <scope>` ("(choices: \"local\", \"user\", \"workspace\", \"project\", default: \"local\")"), `-h, --help`. Children: none.

### qoder skills inherit
Usage: `qodercli skills inherit [options] <name>` — "Clear a local skill override to restore inheritance." Argument `name` ("The name of the skill."). Options: `-h, --help`. Children: none.

### qoder skills install
Usage: `qodercli skills install [options] <source>` — "Installs an agent skill from a git repository URL, a remote HTTPS .zip URL, a local path, or a local .skill/.zip archive." Argument `source`. Options: `-s, --scope <scope>` ("Installation scope: \"user\" (global, default) or \"workspace\" (also accepted as \"project\"). (choices: \"user\", \"workspace\", \"project\", default: \"user\")"), `--path <path>` ("Sub-path within the repository or archive to install from."), `--consent` ("Acknowledge the security risks of installing a skill and skip the confirmation prompt. (default: false)"), `-h, --help`. Children: none.

### qoder skills link
Usage: `qodercli skills link [options] <path>` — "Links an agent skill from a local path. Updates to the source will be reflected immediately." Argument `path` ("The local path of the skill to link."). Options: `-s, --scope <scope>` ("(choices: \"user\", \"workspace\", \"project\", default: \"user\")"), `--consent` ("Acknowledge the security risks of linking a skill and skip the confirmation prompt. (default: false)"), `-h, --help`. Children: none.

### qoder skills uninstall
Usage: `qodercli skills uninstall [options] <name>` — "Uninstalls an agent skill by name." Argument `name`. Options: `-s, --scope <scope>` ("(choices: \"user\", \"workspace\", \"project\", default: \"user\")"), `-h, --help`. Children: none.

### qoder edit-skill-overrides
Usage: `qodercli edit-skill-overrides [options]` — "Persist one skill override in local settings." Options: `--json` ("Read one strict JSON edit from stdin."), `-h, --help`. Children: none.

### qoder feedback
Usage: `qodercli feedback [options] [command]` — "Submit feedback". Options: `-c, --content <content>` ("Feedback description (max 2000 characters)"), `-s, --session-id <sessionId>` ("Session id to associate the feedback with (defaults to the most recently updated session in the working directory)"), `--workdir <workdir>` ("Working directory whose state should be collected"), `--email <email>` ("Contact email (optional when logged in)"), `--images <images...>` ("Screenshot file paths to attach (max 5; png/jpg/jpeg/gif/webp)"), `--caller-version <callerVersion>` ("External application version to report (defaults to qodercli version)"), `--ide-type <ideType>` ("Business-type identifier reported as ide_type. Defaults to CLI."), `--json` ("Emit a single JSON line on stdout instead of plain text"), `-h, --help`. Child: `action`.

### qoder feedback action
Usage: `qodercli feedback action [options] [command]` — "Submit Host UI action events". Options: `-h, --help`. Child: `send`.

### qoder feedback action send
Usage: `qodercli feedback action send [options]` — "Send one Host action event from stdin". Options: `--proxy <url>` ("Proxy used by the SDK session"), `--json` ("Read one feedback/action JSON event from stdin"), `-h, --help`. Children: none.

### qoder security
Usage: `qodercli security [options] [command]` — "Scan source code for security issues". Options: `-h, --help`. Child: `scan`.

### qoder security scan
Usage: `qodercli security scan [options] [paths...]` — "Scan a repository or selected paths for security issues". Arguments: `paths` ("Files or directories to scan"). Options: `--all` ("Scan the whole repository"), `--report <format[=path]>` ("Generate a report; repeat for multiple formats or destinations"), `--fail-on <severity>` ("Exit non-zero when findings at this severity or higher exist (choices: \"critical\", \"high\", \"medium\", \"low\", \"none\", default: \"high\")"), `--wait-timeout <seconds>` ("Maximum seconds to wait for the scan result (default: \"3600\")"), `--config <path>` ("Use a qodersec configuration file"), `-h, --help`. Children: none. Help examples: `qodercli security scan --all`; `qodercli --cwd /path/to/repository security scan --all`; `qodercli security scan packages/core --report sarif=security.sarif` (implies a `sarif` report format; other formats not enumerated in help).

### qoder login
Usage: `qodercli login [options]` — "Sign in to your account". Options: `-h, --help` only. **Not executed live** (safety rule). Docs describe first-run sign-in flow [docs-only].

### qoder status
Usage: `qodercli status [options]` — "Show session status". Options: `-o, --output <format>` ("Output format (text, json) (default: \"text\")"), `-h, --help`. Children: none.

### qoder remote-control
Usage: `qodercli remote-control [options]` — "Start the remote-control daemon". Options: `--name <name>` ("Environment display name."), `--spawn <mode>` ("How the server schedules sessions. (choices: \"same-dir\", \"worktree\", default: \"same-dir\")"), `--capacity <count>` ("Maximum concurrent sessions (default 32). (default: \"32\")"), `--directory <dir>` ("Directory to report and use as cwd for local sessions."), `--verbose` ("Stream Session events as prefixed JSON lines. (default: false)"), `-h, --help`. Children: none. Distinct from the root `--remote-control <session-id>` option (headless Worker).

### qoder sites
Usage (captured `qoder sites --help` / `-h`, custom non-commander text): "Build, publish and manage Qoder Sites." The help text itself lists invocations:
```
sites list                     List your sites (add --input '{"scope":"shared"}' for sites shared with you)
sites operations               List the available operations catalog
sites describe <operation>     Show one operation's input JSON Schema
sites <operation> [--input <JSON> | --input-file <path>]
                               Run one operation; uses the local Qoder login
sites --session <id> ...       Session-scoped invocation used by in-session Skills

Pipe any command to get single-line JSON.
```
Options/flags `--input <JSON>`, `--input-file <path>`, `--session <id>` appear only in this usage text (not in a commander Options block). Verification attempts: `qoder sites -h` → exit 0 with the same usage text; `qoder sites list -h` → exit 3, stdout JSON `{"schemaVersion":1,"ok":false,"error":"sites_auth_required","details":{"hint":"No credential was supplied. Check the current host login."}}` (the operation ran and hit auth); `qoder sites operations -h` → exit 2, stdout `{"schemaVersion":1,"ok":false,"error":"sites_invalid_request"}`. No live operations executed beyond these help-flag attempts. Docs: https://docs.qoder.com/cli/sites.md [listed in llms.txt; not fetched in this pass].

### qoder wiki
Usage (root Commands list only): "Generate wiki documentation for projects"; commander line `wiki [args...]`. **`qoder wiki --help` fails with exit 1 and stderr "External command wiki requires authentication, but qodercli is not authenticated."** — even the help flag is auth-gated. Attempts: `qoder wiki --help` (exit 1), `qoder wiki -h` (exit 1), `qoder help wiki` (exit 1, stderr "Not logged in · Please run /login"). No subcommand help exists; the command was not executed live. Docs page https://docs.qoder.com/cli/repo-wiki.md describes `qoder wiki` behavior [docs-only, listed in llms.txt; not fetched in this pass].

## 8. Model and reasoning options

- Captured root flags: `-m, --model <model>` ("Model for the current session. Default and New Models use model name; Custom uses modelID"), `--reasoning-effort <level>` (values not enumerated in help), `--thinking <mode>` (auto, adaptive, enabled, or disabled), `--thinking-budget <tokens>` ("implies --thinking enabled"), `--context-window <size>`, `--max-output-tokens <size>`, `--max-model-request-retries <count>`, `--list-models` ("List available models for the current user").
- Model identifiers: **not found in help** (no concrete model names). The CLI was not run with `--list-models` (safety rule: no live model lists). Docs-only model info (docs.qoder.com/cli/model.md): tiered pools "Smart Routing (Auto)", "Ultimate", "Performance", "Efficient" selectable with `--model auto` / `--model efficient`; frontier "New Models" table lists Qwen3.8-Max, Qwen3.7-Max, Qwen3.7-Plus, Kimi-K3, Kimi-K2.7-Code, GLM-5.3, GLM-5.2, DeepSeek-V4-Pro, DeepSeek-V4-Flash, MiniMax-M3; per-model reasoning effort levels (low/medium/high/xhigh/max) and context windows (200K/400K/1M); Custom models via providers Alibaba Cloud Model Studio, DeepSeek, Z.ai, Kimi, MiniMax, Xiaomi MIMO. Docs explicitly say the model list "may change with server-side model list updates. Refer to the `/model` interface and `--list-models` output".
- Reasoning effort: docs list low/medium/high/xhigh/max as options that "vary by model", plus TUI `/effort high`, `/effort auto --session-only`, `/effort off` [docs-only; captured help does not enumerate `--reasoning-effort` values].
- Interactive `/model` selector and `/context-window`, `/effort` slash commands [docs-only].

## 9. Permission and sandbox options

Captured permission-related root flags:

| Flag | Captured help text |
| --- | --- |
| `--permission-mode <mode>` | "Set the permission mode (choices: default, accept_edits, bypass_permissions, dont_ask, auto)" |
| `--dangerously-skip-permissions` | "Bypass all permission checks" |
| `--allowed-tools <tool>` | "Tools to allow" |
| `--disallowed-tools <tool>` | "Tools to deny" |
| `--tools <tools...>` | "Restrict available built-in tools (\"\" to disable all, \"default\" for all; use -p or -- to separate from query)" |
| `--allowed-mcp-server-names <name>` | "Allowed MCP server names" |
| `--add-dir <dir>` | "Additional directories to include in the workspace" |

**Dangerous flags — quoted documented effect (UNSAFE; do not use as a broad bypass for unattended runs):**
- `--dangerously-skip-permissions`: "Bypass all permission checks" — UNSAFE. The help states no guardrails, conditions, or residual protections; what it does NOT guarantee is entirely undocumented in help.
- `--permission-mode bypass_permissions`: the mode name itself implies bypassing permission prompts; captured help gives no further description. Related settings documented in docs [docs-only]: `security.disableYoloMode` ("Disable the `bypass_permissions` (YOLO) permission mode (requires restart)") in docs.qoder.com/cli/settings.md.
- Docs-only flags seen in docs.qoder.com/cli/run-tasks.md but absent from captured help: `--yolo` ("Skip permission checks") and `--max-turns` — treat as docs-only/needs-testing.
- `qoder skills install --consent` / `qoder skills link --consent`: "Acknowledge the security risks of installing/linking a skill and skip the confirmation prompt." (captured; scoped to skill install/link, not a global bypass).
- Sandboxing: no sandbox flags exist in captured help (not found). Tool visibility is via `--tools`/`--allowed-tools`/`--disallowed-tools`.
- Prefer narrow `--allowed-tools`/`--disallowed-tools`/`--tools` restrictions over any bypass mode; no recommendation of `--dangerously-skip-permissions` for unattended runs.

## 10. Automation and structured output

- Output: `-o, --output-format <format>` ("The format of the CLI output"; choices not enumerated in captured help). Docs-only: formats text, JSON, stream-json (docs.qoder.com/cli/run-tasks.md). `--input-format <format>` for input. JSON-capable subcommands (captured): `plugins list --json`, `plugins validate --json`, `plugins install --json`, `plugins uninstall --json`, `plugins marketplace list --json`, `mcp get --json`, `feedback --json`, `status -o json`, `edit-skill-overrides --json` (stdin), `feedback action send --json` (stdin event), `qoder sites` ("Pipe any command to get single-line JSON" — captured sites usage text).
- Session persistence: sessions saved by default; `--no-session-persistence` ("only works with --print"); `--list-sessions`, `--delete-session <index>` for management; `-c`/`-r`/`--fork-session`/`--session-id`/`-n` for resume/control.
- Exit codes documented in captured help: `qoder sites` operations return JSON envelopes with error codes (`sites_auth_required` exit 3; `sites_invalid_request` exit 2 — observed in this capture session); `security scan --fail-on <severity>` ("Exit non-zero when findings at this severity or higher exist", default "high"); `plugins validate --strict` ("Exit with status 1 when validation produces warnings"). Other exit codes: not found in help.
- MCP configuration: `--mcp-config <config>` (JSON file(s) or inline JSON), `--strict-mcp-config` (only those servers), `--allowed-mcp-server-names`; persistent management via `qoder mcp add/add-json/remove/get/list/enable/disable/reset-project-choices`; `qoder mcp disable --session` for session-only disables.
- Update/version: `qoder update` (+ `--check`), `qoder rollback --to <version>`, `qoder --version`. Docs: auto-upgrade default on, disabled via `general.enableAutoUpdate: false` in `~/.qoder/settings.json`; config root `~/.qoder` (env `QODER_CONFIG_DIR`) [docs-only].
- Headless automation docs: docs.qoder.com/cli/run-in-scripts.md and /cli/qoder-action.md [docs-only; not fetched in this pass].
- `qoder --list-models` exists as a root flag but was not executed (safety rule: no live model lists).

## 11. Limitations and unknowns

- Confirmed by captured help: full command tree (49 nodes incl. root), 47 root options, subcommand aliases, defaults explicitly stated in help (`-d` false, `--strict-mcp-config` false, scopes user/local defaults, `--fail-on` high, `--wait-timeout` 3600, `--capacity` 32, `--spawn` same-dir, `status -o` text).
- Auth-gated help (observed quirks, all captured): `qoder help` (bare) exits 1 with "Not logged in · Please run /login"; `qoder help skills` and `qoder help wiki` likewise; `qoder wiki --help`/`-h` exit 1 with "External command wiki requires authentication, but qodercli is not authenticated."; `qoder sites list -h` reaches a live auth check (exit 3, `sites_auth_required`). The `--help` flag on the root and most subcommands works without auth.
- `qoder skills --help`/`-h` exit 127 with "Qoder IDE is not installed. Download: https://qoder.com" while alias `qoder skill -h` works — the canonical spelling appears to route through an IDE presence check that the alias form avoids (exact cause unknown; observed behavior only).
- Docs-only flags/behaviors (absent from captured help, needs-testing): `--yolo`, `--max-turns` (docs Run Tasks page); output formats text/JSON/stream-json; worktree directory layout; permission-mode descriptions (docs Permissions page not fetched).
- Not found in help: concrete model identifiers; `--reasoning-effort` allowed values; `--output-format` choices; sandbox flags; a `qoder sessions` subcommand (session management is via root flags only); any export/share command.
- Unknown: default model behavior; whether `-p/--print` reads the prompt from stdin when no positional `query` is given (docs imply yes — needs-testing); exit codes of most subcommands; `--remote [task]` preset semantics.
- Not executed per safety rules: `qoder login`, `qoder update` (live), `qoder --list-models`, any `sites` operation, `qoder wiki`, interactive TUI.

## 12. Command coverage checklist

| Command | Help invocation(s) attempted | Status | Notes |
| --- | --- | --- | --- |
| `qoder` (root) | `qoder --help`; `qoder --version`; `qoder help` | --help/--version OK (exit 0); `help` FAIL exit 1 "Not logged in · Please run /login" | 47 options, 16 commands |
| `qoder hooks` (`hook`) | `qoder hooks --help` | OK | |
| `qoder hooks migrate` | `qoder hooks migrate --help` | OK | |
| `qoder update` | `qoder update --help` | OK | Help only; never run live |
| `qoder rollback` | `qoder rollback --help` | OK | |
| `qoder plugins` (`plugin`) | `qoder plugins --help` | OK | |
| `qoder plugins list` | `qoder plugins list --help` | OK | |
| `qoder plugins validate` | `qoder plugins validate --help` | OK | |
| `qoder plugins install` (`i`) | `qoder plugins install --help` | OK | |
| `qoder plugins uninstall` (`remove`) | `qoder plugins uninstall --help` | OK | |
| `qoder plugins enable` | `qoder plugins enable --help` | OK | |
| `qoder plugins disable` | `qoder plugins disable --help` | OK | |
| `qoder plugins update` | `qoder plugins update --help` | OK | |
| `qoder plugins marketplace` (`mp`) | `qoder plugins marketplace --help` | OK | |
| `qoder plugins marketplace add` | `qoder plugins marketplace add --help` | OK | |
| `qoder plugins marketplace remove` (`rm`) | `qoder plugins marketplace remove --help` | OK | |
| `qoder plugins marketplace list` | `qoder plugins marketplace list --help` | OK | |
| `qoder plugins marketplace update` | `qoder plugins marketplace update --help` | OK | |
| `qoder mcp` | `qoder mcp --help` | OK | |
| `qoder mcp add` | `qoder mcp add --help` | OK | |
| `qoder mcp add-json` | `qoder mcp add-json --help` | OK | |
| `qoder mcp remove` | `qoder mcp remove --help` | OK | |
| `qoder mcp get` | `qoder mcp get --help` | OK | |
| `qoder mcp list` | `qoder mcp list --help` | OK | |
| `qoder mcp enable` | `qoder mcp enable --help` | OK | |
| `qoder mcp disable` | `qoder mcp disable --help` | OK | |
| `qoder mcp reset-project-choices` | `qoder mcp reset-project-choices --help` | OK | |
| `qoder commit` | `qoder commit --help` | OK | |
| `qoder agents` (`agent`) | `qoder agents --help` | OK | |
| `qoder agents list` | `qoder agents list --help` | OK | |
| `qoder skills` (`skill`) | `qoder skills --help` (FAIL exit 127 "Qoder IDE is not installed"); `qoder skills -h` (FAIL exit 127); `qoder help skills` (FAIL exit 1 auth); `qoder skill -h` (OK) | OK via alias `skill -h` | Canonical spelling fails without Qoder IDE; alias works |
| `qoder skills list` | `qoder skill list --help` | OK | |
| `qoder skills enable` | `qoder skill enable --help` | OK | |
| `qoder skills disable` | `qoder skill disable --help` | OK | |
| `qoder skills inherit` | `qoder skill inherit --help` | OK | |
| `qoder skills install` | `qoder skill install --help` | OK | |
| `qoder skills link` | `qoder skill link --help` | OK | |
| `qoder skills uninstall` | `qoder skill uninstall --help` | OK | |
| `qoder edit-skill-overrides` | `qoder edit-skill-overrides --help` | OK | |
| `qoder feedback` | `qoder feedback --help` | OK | |
| `qoder feedback action` | `qoder feedback action --help` | OK | |
| `qoder feedback action send` | `qoder feedback action send --help` | OK | |
| `qoder security` | `qoder security --help` | OK | |
| `qoder security scan` | `qoder security scan --help` | OK | |
| `qoder login` | `qoder login --help` | OK | Help only; never run live (auth) |
| `qoder status` | `qoder status --help` | OK | |
| `qoder remote-control` | `qoder remote-control --help` | OK | |
| `qoder sites` | `qoder sites --help` (OK); `qoder sites -h` (OK); `qoder sites list -h` (FAIL exit 3 `sites_auth_required`); `qoder sites operations -h` (FAIL exit 2 `sites_invalid_request`) | OK for usage text | Custom usage text; operations auth-gated; no live operations run |
| `qoder wiki` | `qoder wiki --help` (FAIL exit 1 auth); `qoder wiki -h` (FAIL exit 1 auth); `qoder help wiki` (FAIL exit 1 auth) | FAIL | Help itself is auth-gated; documented from root Commands list + docs |

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **59** (50 succeeded, 9 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ qoder --version`

- Exit code: `0` · succeeded · duration 1.65 s · stdout 8 B · stderr 0 B

````text
1.1.107
````

`$ qoder --help`

- Exit code: `0` · succeeded · duration 1.69 s · stdout 6255 B · stderr 0 B

````text
Usage: qodercli [options] [command] [query...]

Qoder CLI - Defaults to interactive mode. Use -p/--print for non-interactive
output.

Arguments:
  query                                Initial prompt.

Options:
  -d, --debug                          Run in debug mode (default: false)
  -m, --model <model>                  Model for the current session. Default
                                       and New Models use model name; Custom
                                       uses modelID
  --reasoning-effort <level>           Set reasoning effort level
  --thinking <mode>                    Set thinking mode (auto, adaptive,
                                       enabled, or disabled)
  --thinking-budget <tokens>           Set a fixed thinking token budget
                                       (implies --thinking enabled)
  --context-window <size>              Explicit context window for supported
                                       models
  -i, --prompt-interactive <text>      Execute prompt and continue in
                                       interactive mode
  -w, --cwd <dir>                      Change working directory before startup
  --config-dir <dir>                   Use a custom user-level config root for
                                       this run
  --worktree [name]                    Start in a new git worktree
  --permission-mode <mode>             Set the permission mode (choices:
                                       default, accept_edits,
                                       bypass_permissions, dont_ask, auto)
  --dangerously-skip-permissions       Bypass all permission checks
  --allowed-mcp-server-names <name>    Allowed MCP server names
  --tools <tools...>                   Restrict available built-in tools ("" to
                                       disable all, "default" for all; use -p
                                       or -- to separate from query)
  --allowed-tools <tool>               Tools to allow
  --disallowed-tools <tool>            Tools to deny
  --attachment <file>                  Attach files to the initial prompt
  --plugin-dir <dir>                   Plugin directories to load
  -c, --continue                       Continue the most recent session
  --fork-session                       Create a new session from a resumed
                                       conversation
  -r, --resume [id]                    Resume a previous session by identifier
  -n, --name <name>                    Set a display name for this session
  --session-id <id>                    Use a specific session ID
  --list-sessions                      List available sessions and exit
  --delete-session <index>             Delete a session by index number
  --add-dir <dir>                      Additional directories to include in the
                                       workspace
  -o, --output-format <format>         The format of the CLI output
  --input-format <format>              The format of the CLI input
  --max-output-tokens <size>           Set maximum model output tokens
  -p, --print                          Print response and exit
                                       (non-interactive)
  --no-session-persistence             Disable session persistence - sessions
                                       will not be saved to disk and cannot be
                                       resumed (only works with --print)
  --agent <name>                       Agent for the current session
  --agents <json>                      JSON object defining custom agents
  --append-system-prompt <text>        Append to the default system prompt
  --system-prompt <text>               System prompt for the session
  --output-style <style>               Output style for this session
  --max-model-request-retries <count>  Maximum retries for Provider model
                                       requests
  --mcp-config <config>                Load MCP servers from JSON file(s) or
                                       inline JSON
  --strict-mcp-config                  Only use MCP servers from --mcp-config
                                       (default: false)
  --setting-sources <source>           Setting sources to load (user, project,
                                       local)
  --settings <json>                    Load additional settings from a JSON
                                       file path or inline JSON string
  -v, --version                        output the version number
  --list-models                        List available models for the current
                                       user
  --remote-session <id>                Cold-load and attach to an existing
                                       remote session
  --remote-control <session-id>        Run a headless Worker for an existing
                                       remote session.
  --remote [task]                      Create a cloud remote session and print
                                       its access URL (preset: "")
  -h, --help                           display help for command

Commands:
  hooks|hook                           Manage hooks
  update [options]                     Update to the latest version
  rollback [options]                   Rollback to a previous version
  plugins|plugin                       Manage plugins
  mcp                                  Configure and manage MCP servers
  commit [options]                     Generate a commit message and commit
                                       changes
  agents|agent [options]               Manage agents
  skills|skill                         Manage agent skills.
  edit-skill-overrides [options]       Persist one skill override in local
                                       settings.
  feedback [options]                   Submit feedback
  security                             Scan source code for security issues
  login                                Sign in to your account
  status [options]                     Show session status
  remote-control [options]             Start the remote-control daemon
  sites [args...]                      Build, publish and manage Qoder Sites
  wiki [args...]                       Generate wiki documentation for projects
````

`$ qoder hooks --help`

- Exit code: `0` · succeeded · duration 4.46 s · stdout 193 B · stderr 0 B

````text
Usage: qodercli hooks|hook [options] [command]

Manage hooks

Options:
  -h, --help         display help for command

Commands:
  migrate [options]  Migrate hooks from Claude Code to Qoder CLI
````

`$ qoder update --help`

- Exit code: `0` · succeeded · duration 5.49 s · stdout 186 B · stderr 0 B

````text
Usage: qodercli update [options]

Update to the latest version

Options:
  --check     Only check if an update is available without installing it.
  -h, --help  display help for command
````

`$ qoder rollback --help`

- Exit code: `0` · succeeded · duration 4.23 s · stdout 243 B · stderr 0 B

````text
Usage: qodercli rollback [options]

Rollback to a previous version

Options:
  --to <version>  Target version to roll back to. Native installs default to
                  the previous local version.
  -h, --help      display help for command
````

`$ qoder plugins --help`

- Exit code: `0` · succeeded · duration 3.06 s · stdout 958 B · stderr 0 B

````text
Usage: qodercli plugins|plugin [options] [command]

Manage plugins

Options:
  -h, --help                           display help for command

Commands:
  list [options]                       List installed plugins.
  validate [options] <path>            Validates a plugin from a local
                                       directory or manifest.
  install|i [options] <plugin>         Install a plugin from available
                                       marketplaces, a remote HTTPS .zip URL,
                                       or a local directory path.
  uninstall|remove [options] <plugin>  Uninstall a plugin.
  enable [options] <plugin>            Enable a disabled plugin.
  disable [options] [plugin]           Disable an enabled plugin.
  update [options] <plugin>            Update a plugin to the latest version
                                       from its marketplace.
  marketplace|mp                       Manage plugin marketplaces.
````

`$ qoder mcp --help`

- Exit code: `0` · succeeded · duration 3.02 s · stdout 890 B · stderr 0 B

````text
Usage: qodercli mcp [options] [command]

Configure and manage MCP servers

Options:
  -h, --help                                     display help for command

Commands:
  add [options] <name> [commandOrUrl] [args...]  Add a server
  add-json [options] <name> <json>               Add a server from a JSON config string
  remove [options] <name>                        Remove a server
  get [options] <name>                           Get details about an MCP server. Prints a summary of the final effective configuration by default.
  list                                           List all configured MCP servers
  enable [options] <name>                        Enable an MCP server
  disable [options] <name>                       Disable an MCP server
  reset-project-choices                          Reset all approved and rejected project-scoped (.mcp.json) servers within this project
````

`$ qoder commit --help`

- Exit code: `0` · succeeded · duration 4.17 s · stdout 314 B · stderr 0 B

````text
Usage: qodercli commit [options]

Generate a commit message and commit changes

Options:
  -m, --message <message>      Commit message (required)
  -w, --workspace <workspace>  Working directory (defaults to current
                               directory)
  -h, --help                   display help for command
````

`$ qoder agents --help`

- Exit code: `0` · succeeded · duration 4.19 s · stdout 344 B · stderr 0 B

````text
Usage: qodercli agents|agent [options] [command]

Manage agents

Options:
  --setting-sources <sources...>  Comma-separated list of setting sources to
                                  filter (user, project, local)
  -h, --help                      display help for command

Commands:
  list [options]                  Lists discovered agents.
````

`$ qoder skills --help`

- Exit code: `127` · failed · duration 0.1 s · stdout 0 B · stderr 116 B

````text
Qoder IDE is not installed. Download: https://qoder.com
Tip: `qoder` (CLI) is still available - run `qoder --help`.
````

`$ qoder edit-skill-overrides --help`

- Exit code: `0` · succeeded · duration 3.64 s · stdout 195 B · stderr 0 B

````text
Usage: qodercli edit-skill-overrides [options]

Persist one skill override in local settings.

Options:
  --json      Read one strict JSON edit from stdin.
  -h, --help  display help for command
````

`$ qoder feedback --help`

- Exit code: `0` · succeeded · duration 3.88 s · stdout 1250 B · stderr 0 B

````text
Usage: qodercli feedback [options] [command]

Submit feedback

Options:
  -c, --content <content>           Feedback description (max 2000 characters)
  -s, --session-id <sessionId>      Session id to associate the feedback with
                                    (defaults to the most recently updated
                                    session in the working directory)
  --workdir <workdir>               Working directory whose state should be
                                    collected
  --email <email>                   Contact email (optional when logged in)
  --images <images...>              Screenshot file paths to attach (max 5;
                                    png/jpg/jpeg/gif/webp)
  --caller-version <callerVersion>  External application version to report
                                    (defaults to qodercli version)
  --ide-type <ideType>              Business-type identifier reported as
                                    ide_type. Defaults to CLI.
  --json                            Emit a single JSON line on stdout instead
                                    of plain text
  -h, --help                        display help for command

Commands:
  action                            Submit Host UI action events
````

`$ qoder security --help`

- Exit code: `0` · succeeded · duration 3.55 s · stdout 272 B · stderr 0 B

````text
Usage: qodercli security [options] [command]

Scan source code for security issues

Options:
  -h, --help                 display help for command

Commands:
  scan [options] [paths...]  Scan a repository or selected paths for security
                             issues
````

`$ qoder login --help`

- Exit code: `0` · succeeded · duration 4.19 s · stdout 106 B · stderr 0 B

````text
Usage: qodercli login [options]

Sign in to your account

Options:
  -h, --help  display help for command
````

`$ qoder status --help`

- Exit code: `0` · succeeded · duration 3.06 s · stdout 184 B · stderr 0 B

````text
Usage: qodercli status [options]

Show session status

Options:
  -o, --output <format>  Output format (text, json) (default: "text")
  -h, --help             display help for command
````

`$ qoder remote-control --help`

- Exit code: `0` · succeeded · duration 2.59 s · stdout 577 B · stderr 0 B

````text
Usage: qodercli remote-control [options]

Start the remote-control daemon

Options:
  --name <name>       Environment display name.
  --spawn <mode>      How the server schedules sessions. (choices: "same-dir",
                      "worktree", default: "same-dir")
  --capacity <count>  Maximum concurrent sessions (default 32). (default: "32")
  --directory <dir>   Directory to report and use as cwd for local sessions.
  --verbose           Stream Session events as prefixed JSON lines. (default:
                      false)
  -h, --help          display help for command
````

`$ qoder sites --help`

- Exit code: `0` · succeeded · duration 8.94 s · stdout 566 B · stderr 0 B

````text
Build, publish and manage Qoder Sites.

Usage:
  sites list                     List your sites (add --input '{"scope":"shared"}' for sites shared with you)
  sites operations               List the available operations catalog
  sites describe <operation>     Show one operation's input JSON Schema
  sites <operation> [--input <JSON> | --input-file <path>]
                                 Run one operation; uses the local Qoder login
  sites --session <id> ...       Session-scoped invocation used by in-session Skills

Pipe any command to get single-line JSON.
````

`$ qoder wiki --help`

- Exit code: `1` · failed · duration 11.09 s · stdout 0 B · stderr 82 B

````text
External command wiki requires authentication, but qodercli is not authenticated.
````

`$ qoder help skills`

- Exit code: `1` · failed · duration 2.19 s · stdout 0 B · stderr 34 B

````text
Not logged in · Please run /login
````

`$ qoder skill -h`

- Exit code: `0` · succeeded · duration 3.97 s · stdout 860 B · stderr 0 B

````text
Usage: qodercli skills|skill [options] [command]

Manage agent skills.

Options:
  -h, --help                  display help for command

Commands:
  list [options]              Lists discovered agent skills.
  enable [options] <name>     Enables an agent skill.
  disable [options] <name>    Disables an agent skill.
  inherit <name>              Clear a local skill override to restore
                              inheritance.
  install [options] <source>  Installs an agent skill from a git repository
                              URL, a remote HTTPS .zip URL, a local path, or a
                              local .skill/.zip archive.
  link [options] <path>       Links an agent skill from a local path. Updates
                              to the source will be reflected immediately.
  uninstall [options] <name>  Uninstalls an agent skill by name.
````

`$ qoder skills -h`

- Exit code: `127` · failed · duration 0.08 s · stdout 0 B · stderr 116 B

````text
Qoder IDE is not installed. Download: https://qoder.com
Tip: `qoder` (CLI) is still available - run `qoder --help`.
````

`$ qoder help wiki`

- Exit code: `1` · failed · duration 4.62 s · stdout 0 B · stderr 34 B

````text
Not logged in · Please run /login
````

`$ qoder wiki -h`

- Exit code: `1` · failed · duration 4.61 s · stdout 0 B · stderr 82 B

````text
External command wiki requires authentication, but qodercli is not authenticated.
````

`$ qoder hooks migrate --help`

- Exit code: `0` · succeeded · duration 2.41 s · stdout 202 B · stderr 0 B

````text
Usage: qodercli hooks migrate [options]

Migrate hooks from Claude Code to Qoder CLI

Options:
  --from-claude  Migrate from Claude Code hooks (default: false)
  -h, --help     display help for command
````

`$ qoder plugins list --help`

- Exit code: `0` · succeeded · duration 4.88 s · stdout 531 B · stderr 0 B

````text
Usage: qodercli plugins list [options]

List installed plugins.

Options:
  --json                        Output as JSON. (default: false)
  --available                   Include available plugins from marketplaces
                                (requires --json). (default: false)
  -o, --output-format <format>  The format of the CLI output. (choices: "text",
                                "json")
  --plugin-dir <dirs...>        Additional plugin directories to scan.
  -h, --help                    display help for command
````

`$ qoder plugins validate --help`

- Exit code: `0` · succeeded · duration 4.86 s · stdout 409 B · stderr 0 B

````text
Usage: qodercli plugins validate [options] <path>

Validates a plugin from a local directory or manifest.

Arguments:
  path        The path to a plugin directory or plugin manifest.

Options:
  --json      Output a structured validation report as JSON. (default: false)
  --strict    Exit with status 1 when validation produces warnings. (default:
              false)
  -h, --help  display help for command
````

`$ qoder plugins install --help`

- Exit code: `0` · succeeded · duration 3.7 s · stdout 681 B · stderr 0 B

````text
Usage: qodercli plugins install|i [options] <plugin>

Install a plugin from available marketplaces, a remote HTTPS .zip URL, or a
local directory path.

Arguments:
  plugin               Plugin name, plugin@marketplace, remote HTTPS .zip URL,
                       or local plugin directory path.

Options:
  -s, --scope <scope>  Installation scope: "user" (global, default), "project"
                       (shared, committed to VCS), or "local" (personal, not
                       committed). (choices: "user", "project", "local",
                       default: "user")
  --json               Output as JSON. (default: false)
  -h, --help           display help for command
````

`$ qoder plugins uninstall --help`

- Exit code: `0` · succeeded · duration 3.86 s · stdout 606 B · stderr 0 B

````text
Usage: qodercli plugins uninstall|remove [options] <plugin>

Uninstall a plugin.

Arguments:
  plugin               Plugin name to uninstall.

Options:
  -s, --scope <scope>  Scope to uninstall from: "user" (global, default),
                       "project" (shared, committed to VCS), or "local"
                       (personal, not committed). (choices: "user", "project",
                       "local", default: "user")
  --keep-data          Preserve the plugin data directory. (default: false)
  --json               Output as JSON. (default: false)
  -h, --help           display help for command
````

`$ qoder plugins enable --help`

- Exit code: `0` · succeeded · duration 2.61 s · stdout 368 B · stderr 0 B

````text
Usage: qodercli plugins enable [options] <plugin>

Enable a disabled plugin.

Arguments:
  plugin               Plugin name or plugin@marketplace identifier.

Options:
  -s, --scope <scope>  Installation scope: user, project, or local (default:
                       auto-detect). (choices: "user", "project", "local")
  -h, --help           display help for command
````

`$ qoder plugins disable --help`

- Exit code: `0` · succeeded · duration 2.8 s · stdout 439 B · stderr 0 B

````text
Usage: qodercli plugins disable [options] [plugin]

Disable an enabled plugin.

Arguments:
  plugin               Plugin name or plugin@marketplace identifier.

Options:
  -a, --all            Disable all enabled plugins. (default: false)
  -s, --scope <scope>  Installation scope: user, project, or local (default:
                       auto-detect). (choices: "user", "project", "local")
  -h, --help           display help for command
````

`$ qoder plugins update --help`

- Exit code: `0` · succeeded · duration 2.85 s · stdout 363 B · stderr 0 B

````text
Usage: qodercli plugins update [options] <plugin>

Update a plugin to the latest version from its marketplace.

Arguments:
  plugin               Plugin ID (e.g., my-plugin@marketplace).

Options:
  -s, --scope <scope>  Scope to update. (choices: "user", "project", "local",
                       default: "user")
  -h, --help           display help for command
````

`$ qoder plugins marketplace --help`

- Exit code: `0` · succeeded · duration 4.26 s · stdout 528 B · stderr 0 B

````text
Usage: qodercli plugins marketplace|mp [options] [command]

Manage plugin marketplaces.

Options:
  -h, --help                  display help for command

Commands:
  add [options] <source>      Add a marketplace from a URL, path, or GitHub
                              repo.
  remove|rm [options] <name>  Remove a configured marketplace.
  list [options]              List all configured marketplaces.
  update [name]               Update marketplace(s) from their source; updates
                              all if omitted.
````

`$ qoder mcp add --help`

- Exit code: `0` · succeeded · duration 3.77 s · stdout 1595 B · stderr 0 B

````text
Usage: qodercli mcp add [options] <name> [commandOrUrl] [args...]

Add a server

Arguments:
  name                              Name of the server
  commandOrUrl                      Command (stdio) or URL (sse, http)
  args                              Additional arguments for the server command

Options:
  -s, --scope <scope>               Configuration scope (user, local, or
                                    project) (choices: "user", "local",
                                    "project", default: "local")
  -t, --transport <transport>       Transport type (stdio, sse, http, ws).
                                    Defaults to stdio if not specified.
                                    (choices: "stdio", "sse", "http", "ws")
  -e, --env <env...>                Set environment variables (e.g. -e
                                    KEY=value)
  -H, --header <header...>          Set HTTP headers for SSE and HTTP
                                    transports (e.g. -H "X-Api-Key: abc123")
  --headers-helper <headersHelper>  External script to generate dynamic HTTP
                                    headers.
  --client-id <clientId>            OAuth client ID for HTTP/SSE servers
  --client-secret                   Prompt for OAuth client secret (or set
                                    MCP_CLIENT_SECRET env var)
  --callback-port <callbackPort>    Fixed port for OAuth callback
  --qoder-url <qoderUrl>            Complete HTTPS endpoint for a Qoder-managed
                                    MCP Gateway.
  -h, --help                        display help for command
````

`$ qoder mcp add-json --help`

- Exit code: `0` · succeeded · duration 2.75 s · stdout 514 B · stderr 0 B

````text
Usage: qodercli mcp add-json [options] <name> <json>

Add a server from a JSON config string

Arguments:
  name                 Name of the server
  json                 JSON configuration string

Options:
  -s, --scope <scope>  Configuration scope (user, local, or project) (choices:
                       "user", "local", "project", default: "local")
  --client-secret      Prompt for OAuth client secret (or set MCP_CLIENT_SECRET
                       env var)
  -h, --help           display help for command
````

`$ qoder mcp remove --help`

- Exit code: `0` · succeeded · duration 2.91 s · stdout 457 B · stderr 0 B

````text
Usage: qodercli mcp remove [options] <name>

Remove a server

Arguments:
  name                 Name of the server

Options:
  -s, --scope <scope>  Configuration scope (user, local, or project). If not
                       specified, removes from the scope the server is defined
                       in; errors if it exists in multiple scopes. (choices:
                       "user", "local", "project")
  -h, --help           display help for command
````

`$ qoder mcp get --help`

- Exit code: `0` · succeeded · duration 2.66 s · stdout 650 B · stderr 0 B

````text
Usage: qodercli mcp get [options] <name>

Get details about an MCP server. Prints a summary of the final effective
configuration by default.

Arguments:
  name                 Name of the server

Options:
  -s, --scope <scope>  Only look up the server in a specific scope (user,
                       local, or project). Defaults to the first scope the
                       server is defined in. (choices: "user", "local",
                       "project")
  --json               Print the raw stored config for the server as JSON
                       instead of the summary view (default: false)
  -h, --help           display help for command
````

`$ qoder mcp list --help`

- Exit code: `0` · succeeded · duration 2.94 s · stdout 117 B · stderr 0 B

````text
Usage: qodercli mcp list [options]

List all configured MCP servers

Options:
  -h, --help  display help for command
````

`$ qoder mcp enable --help`

- Exit code: `0` · succeeded · duration 2.45 s · stdout 225 B · stderr 0 B

````text
Usage: qodercli mcp enable [options] <name>

Enable an MCP server

Arguments:
  name        MCP server name to enable

Options:
  --session   Clear session-only disable (default: false)
  -h, --help  display help for command
````

`$ qoder mcp disable --help`

- Exit code: `0` · succeeded · duration 2.37 s · stdout 234 B · stderr 0 B

````text
Usage: qodercli mcp disable [options] <name>

Disable an MCP server

Arguments:
  name        MCP server name to disable

Options:
  --session   Disable for current session only (default: false)
  -h, --help  display help for command
````

`$ qoder mcp reset-project-choices --help`

- Exit code: `0` · succeeded · duration 1.79 s · stdout 189 B · stderr 0 B

````text
Usage: qodercli mcp reset-project-choices [options]

Reset all approved and rejected project-scoped (.mcp.json) servers within this
project

Options:
  -h, --help  display help for command
````

`$ qoder agents list --help`

- Exit code: `0` · succeeded · duration 1.73 s · stdout 274 B · stderr 0 B

````text
Usage: qodercli agents list [options]

Lists discovered agents.

Options:
  --setting-sources <sources...>  Comma-separated list of setting sources to
                                  filter (user, project, local)
  -h, --help                      display help for command
````

`$ qoder feedback action --help`

- Exit code: `0` · succeeded · duration 1.77 s · stdout 202 B · stderr 0 B

````text
Usage: qodercli feedback action [options] [command]

Submit Host UI action events

Options:
  -h, --help      display help for command

Commands:
  send [options]  Send one Host action event from stdin
````

`$ qoder security scan --help`

- Exit code: `0` · succeeded · duration 1.79 s · stdout 979 B · stderr 0 B

````text
Usage: qodercli security scan [options] [paths...]

Scan a repository or selected paths for security issues

Arguments:
  paths                     Files or directories to scan

Options:
  --all                     Scan the whole repository
  --report <format[=path]>  Generate a report; repeat for multiple formats or
                            destinations
  --fail-on <severity>      Exit non-zero when findings at this severity or
                            higher exist (choices: "critical", "high",
                            "medium", "low", "none", default: "high")
  --wait-timeout <seconds>  Maximum seconds to wait for the scan result
                            (default: "3600")
  --config <path>           Use a qodersec configuration file
  -h, --help                display help for command

Examples:
  qodercli security scan --all
  qodercli --cwd /path/to/repository security scan --all
  qodercli security scan packages/core --report sarif=security.sarif
````

`$ qoder skill list --help`

- Exit code: `0` · succeeded · duration 1.75 s · stdout 192 B · stderr 0 B

````text
Usage: qodercli skills list [options]

Lists discovered agent skills.

Options:
  --all       Show all skills, including built-in ones. (default: false)
  -h, --help  display help for command
````

`$ qoder skill enable --help`

- Exit code: `0` · succeeded · duration 1.84 s · stdout 384 B · stderr 0 B

````text
Usage: qodercli skills enable [options] <name>

Enables an agent skill.

Arguments:
  name                 The name of the skill to enable.

Options:
  -s, --scope <scope>  Settings scope for the change (default: local).
                       (choices: "local", "user", "workspace", "project",
                       default: "local")
  -h, --help           display help for command
````

`$ qoder skill disable --help`

- Exit code: `0` · succeeded · duration 1.68 s · stdout 387 B · stderr 0 B

````text
Usage: qodercli skills disable [options] <name>

Disables an agent skill.

Arguments:
  name                 The name of the skill to disable.

Options:
  -s, --scope <scope>  Settings scope for the change (default: local).
                       (choices: "local", "user", "workspace", "project",
                       default: "local")
  -h, --help           display help for command
````

`$ qoder skill inherit --help`

- Exit code: `0` · succeeded · duration 1.69 s · stdout 200 B · stderr 0 B

````text
Usage: qodercli skills inherit [options] <name>

Clear a local skill override to restore inheritance.

Arguments:
  name        The name of the skill.

Options:
  -h, --help  display help for command
````

`$ qoder skill install --help`

- Exit code: `0` · succeeded · duration 1.8 s · stdout 862 B · stderr 0 B

````text
Usage: qodercli skills install [options] <source>

Installs an agent skill from a git repository URL, a remote HTTPS .zip URL, a
local path, or a local .skill/.zip archive.

Arguments:
  source               The git repository URL, remote HTTPS .zip URL, local
                       path, or local .skill/.zip archive to install.

Options:
  -s, --scope <scope>  Installation scope: "user" (global, default) or
                       "workspace" (also accepted as "project"). (choices:
                       "user", "workspace", "project", default: "user")
  --path <path>        Sub-path within the repository or archive to install
                       from.
  --consent            Acknowledge the security risks of installing a skill and
                       skip the confirmation prompt. (default: false)
  -h, --help           display help for command
````

`$ qoder skill link --help`

- Exit code: `0` · succeeded · duration 1.72 s · stdout 626 B · stderr 0 B

````text
Usage: qodercli skills link [options] <path>

Links an agent skill from a local path. Updates to the source will be reflected
immediately.

Arguments:
  path                 The local path of the skill to link.

Options:
  -s, --scope <scope>  Link scope: "user" (global, default) or "workspace"
                       (also accepted as "project"). (choices: "user",
                       "workspace", "project", default: "user")
  --consent            Acknowledge the security risks of linking a skill and
                       skip the confirmation prompt. (default: false)
  -h, --help           display help for command
````

`$ qoder skill uninstall --help`

- Exit code: `0` · succeeded · duration 1.76 s · stdout 430 B · stderr 0 B

````text
Usage: qodercli skills uninstall [options] <name>

Uninstalls an agent skill by name.

Arguments:
  name                 The name of the skill to uninstall.

Options:
  -s, --scope <scope>  Uninstall scope: "user" (global, default) or "workspace"
                       (also accepted as "project"). (choices: "user",
                       "workspace", "project", default: "user")
  -h, --help           display help for command
````

`$ qoder feedback action send --help`

- Exit code: `0` · succeeded · duration 4.02 s · stdout 249 B · stderr 0 B

````text
Usage: qodercli feedback action send [options]

Send one Host action event from stdin

Options:
  --proxy <url>  Proxy used by the SDK session
  --json         Read one feedback/action JSON event from stdin
  -h, --help     display help for command
````

`$ qoder plugins marketplace add --help`

- Exit code: `0` · succeeded · duration 3.93 s · stdout 563 B · stderr 0 B

````text
Usage: qodercli plugins marketplace add [options] <source>

Add a marketplace from a URL, path, or GitHub repo.

Arguments:
  source               Marketplace source: owner/repo, URL, git URL, or path.

Options:
  --sparse <paths...>  Limit checkout to specific directories via git
                       sparse-checkout.
  --scope <scope>      Where to declare the marketplace: user (default),
                       project, or local. (choices: "user", "project", "local",
                       default: "user")
  -h, --help           display help for command
````

`$ qoder plugins marketplace remove --help`

- Exit code: `0` · succeeded · duration 3.64 s · stdout 440 B · stderr 0 B

````text
Usage: qodercli plugins marketplace remove|rm [options] <name>

Remove a configured marketplace.

Arguments:
  name             Name of the marketplace to remove.

Options:
  --scope <scope>  Remove the marketplace declaration from a specific settings
                   scope: user, project, or local. Omit to remove it from every
                   scope. (choices: "user", "project", "local")
  -h, --help       display help for command
````

`$ qoder plugins marketplace list --help`

- Exit code: `0` · succeeded · duration 3.65 s · stdout 182 B · stderr 0 B

````text
Usage: qodercli plugins marketplace list [options]

List all configured marketplaces.

Options:
  --json      Output as JSON. (default: false)
  -h, --help  display help for command
````

`$ qoder plugins marketplace update --help`

- Exit code: `0` · succeeded · duration 4.27 s · stdout 229 B · stderr 0 B

````text
Usage: qodercli plugins marketplace update [options] [name]

Update marketplace(s) from their source; updates all if omitted.

Arguments:
  name        Marketplace name to update.

Options:
  -h, --help  display help for command
````

`$ qoder help`

- Exit code: `1` · failed · duration 3.44 s · stdout 0 B · stderr 34 B

````text
Not logged in · Please run /login
````

`$ qoder sites -h`

- Exit code: `0` · succeeded · duration 5.78 s · stdout 566 B · stderr 0 B

````text
Build, publish and manage Qoder Sites.

Usage:
  sites list                     List your sites (add --input '{"scope":"shared"}' for sites shared with you)
  sites operations               List the available operations catalog
  sites describe <operation>     Show one operation's input JSON Schema
  sites <operation> [--input <JSON> | --input-file <path>]
                                 Run one operation; uses the local Qoder login
  sites --session <id> ...       Session-scoped invocation used by in-session Skills

Pipe any command to get single-line JSON.
````

`$ qoder sites list -h`

- Exit code: `3` · failed · duration 6.09 s · stdout 140 B · stderr 0 B

````text
{"schemaVersion":1,"ok":false,"error":"sites_auth_required","details":{"hint":"No credential was supplied. Check the current host login."}}
````

`$ qoder sites operations -h`

- Exit code: `2` · failed · duration 8.37 s · stdout 63 B · stderr 0 B

````text
{"schemaVersion":1,"ok":false,"error":"sites_invalid_request"}
````


# GitHub Copilot CLI — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | GitHub Copilot CLI |
| Vendor | GitHub (Microsoft) |
| Executable name | `copilot` |
| Installed version | `1.0.122` |
| Executable path | `/home/z/.npm-global/bin/copilot` |
| Official website | https://github.com/features/copilot |
| Official documentation | https://docs.github.com/en/copilot (see “Installing GitHub Copilot CLI” and Copilot CLI how-tos) |
| Source repository | https://github.com/github/copilot-cli |
| Package / distribution channel | npm: @github/copilot@1.0.122 (registry.npmjs.org) |
| Runtime requirement | Node.js ≥ 22 required (npm route) |
| Identity verification | `copilot --version` → `GitHub Copilot CLI 1.0.122.` |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- npm (all platforms): `npm install -g @github/copilot` — prerequisite Node.js ≥ 22
- Homebrew (macOS and Linux), WinGet (Windows), and an install script (macOS/Linux) are documented at docs.github.com.

### Method used in this environment
```bash
npm install -g @github/copilot@latest
```
- Source: official npm registry, package `@github/copilot` (publisher: GitHub).
- Package manager: npm 11.21.3, user prefix `/home/z/.npm-global`.
- Result: version 1.0.122; `copilot --version` and the complete help extraction succeeded.

### Dependencies and PATH
- Node.js 24.23.0 present (satisfies ≥ 22); `/home/z/.npm-global/bin` already on `PATH`.

### Caveats
- Actual agent use requires GitHub authentication (`copilot login`); authentication was **not** performed. Help/version inspection works without authentication.
- The CLI's own version line advertises `copilot update`; live update execution was intentionally not run (installation policy).

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.npm-global/bin/copilot` |
| Resolved target | /home/z/.npm-global/lib/node_modules/@github/copilot/npm-loader.js (Node.js loader; downloads/wraps the platform binary) |
| Installed version | `1.0.122` |
| Package | npm: @github/copilot@1.0.122 (registry.npmjs.org) |
| Help transcript | 56 invocations (56 succeeded, 0 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

- **Interactive REPL (default)**: `copilot` with no arguments starts an interactive session ("Start an interactive session to chat with Copilot" — root help). `-i, --interactive <prompt>` "Start interactive mode and automatically execute this prompt".
- **Non-interactive single prompt**: `-p, --prompt <text>` — "Execute a prompt in non-interactive mode (exits after completion)". Piped stdin also feeds a prompt (examples: `copilot -p "Classify this issue" ... < issue.txt`). Docs confirm programmatic use of `-p/--prompt` [docs-only context, flag confirmed by help].
- **Working directory**: `-C <directory>` — "Change working directory before doing anything else". Relative `--add-dir`, `--additional-mcp-config @path`, and `--plugin-dir` paths resolve against "the session working directory (the --resume/--worktree/-C directory)" per root help. (A `--worktree` flag is referenced by those help strings but is not itself listed in root Options — not found in help; needs-testing.)
- **Sessions/resume**: `--continue` ("Resume the most recent session"), `-r, --resume [<value>]` ("Resume from a previous session (optionally specify existing session ID, task ID, ID prefix, or name; name matching is exact, case-insensitive)"), `--session-id <id>` ("Resume an existing session or task by ID, or set the UUID for a new session"), `--connect [<sessionId>]` ("Connect directly to a remote session (optionally specify session ID or task ID)"), `-n, --name <name>` ("Set a name for the new session"). `copilot help sessions` (captured) documents storage at `~/.copilot/session-state/<session-id>/` and resume semantics.
- **Agentic behaviors**: `--mode <mode>` (interactive, plan, autopilot), `--plan`, `--autopilot` ("Start in autopilot mode"), `--fleet` ("Run the prompt in fleet mode (parallel subagent orchestration); combine with -i, -p, or piped stdin"), `--agent <agent>` ("Specify a custom agent to use"), `--max-autopilot-continues <count>` [default: 5], `--decision <kind>` (one-shot decision inference; requires `-p/--prompt` and DECISIONS_API opt-in), `--acp` ("Start as Agent Client Protocol server"). `copilot help permissions` (captured): "In autopilot and -p runs, a tool permission request that would prompt is denied."
- **Attachments**: `--attachment <path>` — "Attach a file (image or native document) to the initial prompt; only valid in non-interactive mode".
- Prompt-mode trust: `--trust-folder` — "Trust the resolved working directory's configuration for one new prompt-mode session only".

## 5. Global options

All root options from captured `copilot --help` (80 options). Default = Unknown unless the help states it.

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--acp` | none | "Start as Agent Client Protocol server" | Unknown | Help topic `acp` exists |
| `--add-dir <directory>` | directory | "Allow file access to a directory and load its .github/skills and .github/agents as trusted configuration (can be used multiple times). A relative path resolves against the session working directory (the --resume/--worktree/-C directory), whatever order the options appear in" | Unknown | Repeatable |
| `--add-github-mcp-tool <tool>` | tool | "Add a tool to enable for the GitHub MCP server instead of the default CLI subset (can be used multiple times). Use \"*\" for all tools." | Unknown | Repeatable |
| `--add-github-mcp-toolset <toolset>` | toolset | "Add a toolset to enable for the GitHub MCP server in addition to the default CLI subset (can be used multiple times). Use \"default\" for the server's default toolsets or \"all\" for all toolsets." | Unknown | Repeatable |
| `--additional-mcp-config <json>` | json (string or @file path) | "Additional MCP servers configuration as JSON string or file path (prefix with @) (can be used multiple times; augments config from ~/.copilot/mcp-config.json for this session). A relative @ path resolves against the session working directory (the --resume/--worktree/-C directory) and a leading ~/ expands to your home directory" | Unknown | Repeatable |
| `--agent <agent>` | agent | "Specify a custom agent to use" | Unknown | |
| `--allow-all` | none | "Enable all permissions (equivalent to --allow-all-tools --allow-all-paths --allow-all-urls)" | Unknown | Dangerous; see permission section |
| `--allow-all-mcp-server-instructions` | none | "Include initialization instructions from all MCP servers in the system prompt instead of only allowlisted servers" | Unknown | |
| `--allow-all-paths` | none | "Disable file path verification and allow access to any path" | Unknown | Dangerous |
| `--allow-all-tools` | none | "Allow all tools to run automatically without confirmation. Non-interactive mode cannot ask, so it denies tool requests that no allow rule (or `--assisted-approval`) approves. Run `copilot help environment` for what COPILOT_ALLOW_ALL accepts and what exact \"true\" grants" | Unknown | `[env: COPILOT_ALLOW_ALL=]` |
| `--allow-all-urls` | none | "Allow access to all URLs without confirmation" | Unknown | Dangerous |
| `--allow-tool [<tools>...]` | tools (variadic) | "Tools the CLI has permission to use; will not prompt for permission. Takes rules like 'shell(npm:*)' for every npm command or 'write' for all file edits. Rules last for this run. Run `copilot help permissions` for the rule syntax" | Unknown | Repeatable; variadic |
| `--allow-url [<urls>...]` | urls (variadic) | "Allow access to specific URLs or domains" | Unknown | |
| `--assisted-approval` | none | "Review tool permission requests with the assisted-approval safety judge instead of approving them outright. The judge is probabilistic and not a security boundary. Equivalent to the `assisted` mode of /permissions. Takes precedence over --allow-all-tools when the judge engages. Ignored, with a warning, when managed policy blocks it." | Unknown | `(env: COPILOT_ASSISTED_APPROVAL)` |
| `--attachment <path>` | path | "Attach a file (image or native document) to the initial prompt; only valid in non-interactive mode (can be used multiple times)" | Unknown | Repeatable; non-interactive only |
| `--auto-tier <preference>` | preference | "Set the Auto routing profile by its exact advertised ID (validated against the available catalog)" | Unknown | |
| `--autopilot` | none | "Start in autopilot mode" | Unknown | |
| `--available-tools [<tools>...]` | tools (variadic) | "Only these tools will be available to the model" | Unknown | Repeatable; variadic |
| `--banner` | none | "Show the startup banner" | Unknown | |
| `--bash-env [<value>]` | optional value | "Enable BASH_ENV support for bash shells (on\|off)" | Unknown | |
| `--blind` | none | "Blind model evaluation: hide model identity and usage details for this launch (requires --model). Disables the Sessions sidebar." | Unknown | Requires `--model` |
| `-C <directory>` | directory | "Change working directory before doing anything else" | Unknown | Short flag only |
| `--choice <value>` | value | "Allowed answer for --decision choice (repeat at least twice)" | Unknown | Repeatable; needs ≥2 occurrences |
| `--connect [<sessionId>]` | optional sessionId | "Connect directly to a remote session (optionally specify session ID or task ID)" | Unknown | |
| `--context <tier>` | tier | "Set the context window tier (overrides persisted setting)" | Unknown | `[possible values: default, long_context]` |
| `--continue` | none | "Resume the most recent session" | Unknown | |
| `--decision <kind>` | kind | "Use one-shot decision inference instead of the agent loop (requires -p/--prompt and DECISIONS_API opt-in via COPILOT_CLI_ENABLED_FEATURE_FLAGS; piped stdin is context). Refusals exit with a nonzero status." | Unknown | `[possible values: boolean, choice]` |
| `--deny-tool [<tools>...]` | tools (variadic) | "Tools the CLI does not have permission to use; will not prompt for permission. Takes rules like 'shell(git push)' or 'write(.env)'. Deny rules win over every allow, even --allow-all and --yolo. Run `copilot help permissions` for the rule syntax" | Unknown | Repeatable; variadic |
| `--deny-url [<urls>...]` | urls (variadic) | "Deny access to specific URLs or domains, takes precedence over --allow-url" | Unknown | |
| `--disable-builtin-mcps` | none | "Disable all built-in MCP servers (currently: github-mcp-server, githubiq)" | Unknown | |
| `--disable-client-telemetry` | none | "Disable Copilot-owned GitHub and Entra telemetry (does not affect OpenTelemetry or server-side telemetry)" | Unknown | Also on `copilot init` |
| `--disable-mcp-server <server-name>` | server-name | "Disable an MCP server by name (case-insensitive; exact matches take precedence; repeatable)" | Unknown | Repeatable |
| `--disallow-temp-dir` | none | "Prevent automatic access to the system temporary directory (and your /tmp files on macOS)" | Unknown | |
| `--dynamic-retrieval <category=on\|off>` | category=on\|off | "Enable or disable embeddings-based dynamic retrieval per category and persist the choice (category: skills). Repeatable, e.g. --dynamic-retrieval skills=off" | Unknown | Persists choice |
| `--enable-all-github-mcp-tools` | none | "Enable all GitHub MCP server tools instead of the default CLI subset. Overrides --add-github-mcp-toolset and --add-github-mcp-tool options." | Unknown | |
| `--enable-mcp-server <server-name>` | server-name | "Enable an MCP server disabled in settings for this run only; nothing is persisted (can be used multiple times)" | Unknown | Repeatable; run-scoped |
| `--enable-memory` | none | "Enable memory in prompt mode (disabled by default)" | Unknown | |
| `--excluded-tools [<tools>...]` | tools (variadic) | "These tools will not be available to the model" | Unknown | Repeatable; variadic |
| `--experimental` | none | "Enable experimental features" | Unknown | |
| `--extension-preload <file>` | file | "Load a trusted Node.js module into every extension process before the extension. Use an absolute .cjs or .mjs file path. Repeatable in load order. Granted read-only sandbox access." | Unknown | Repeatable |
| `--extension-sdk-path <directory>` | directory | "Override the bundled @microsoft/copilot-sdk injected into extension subprocesses with a local `copilot-sdk/` folder. Invalid paths fall back to the bundled SDK." | Unknown | |
| `--fleet` | none | "Run the prompt in fleet mode (parallel subagent orchestration); combine with -i, -p, or piped stdin" | Unknown | |
| `-h, --help` | none | "Print help" | — | |
| `-i, --interactive <prompt>` | prompt | "Start interactive mode and automatically execute this prompt" | Unknown | |
| `--log-dir <directory>` | directory | "Set log file directory (default: ~/.copilot/logs/)" | `~/.copilot/logs/` | Default stated in help |
| `--log-level <level>` | level | "Set the log level" | Unknown | `[possible values: none, error, warning, info, debug, all, default]` |
| `--max-ai-credits <credits>` | credits | "Set max AI credits for this session" | Unknown | |
| `--max-autopilot-continues <count>` | count | "Maximum number of continuation messages in autopilot mode" | `5` | `[default: 5]` |
| `--mcp-github-auth <server=origin>` | server=origin | "Send the signed-in GitHub account credential only to this explicit --additional-mcp-config server and approved origin. HTTPS is required except for literal loopback HTTP. Never put a token in this argument. Can be used multiple times." | Unknown | Repeatable |
| `--mode <mode>` | mode | "Set the initial agent mode" | Unknown | `[possible values: interactive, plan, autopilot]` |
| `--model <model>` | model | "Set the AI model to use (use 'auto' to let Copilot pick automatically)" | Unknown | Example uses `gpt-5.6-sol` |
| `--mouse [<value>]` | optional value | "Enable mouse support in alt screen mode (on\|off)" | Unknown | |
| `-n, --name <name>` | name | "Set a name for the new session" | Unknown | |
| `--no-ask-user` | none | "Disable the ask_user tool (the agent can still ask in its replies, but not through the question form)" | Unknown | |
| `--no-auto-update` | none | "Disable downloading CLI updates automatically. Copilot then runs the version bundled in the executable you launched rather than a newer previously downloaded one" | Unknown | |
| `--no-bash-env` | none | "Disable BASH_ENV support for bash shells" | Unknown | Counterpart of `--bash-env` |
| `--no-color` | none | "Disable all color output" | Unknown | |
| `--no-custom-instructions` | none | "Disable loading of custom instructions from AGENTS.md and related files" | Unknown | |
| `--no-eager-powershell-resolution` | none | "Disable background PowerShell prompt resolution on Windows" | Unknown | Also on `copilot init` |
| `--no-experimental` | none | "Disable experimental features" | Unknown | Also on `copilot init` |
| `--no-mouse` | none | "Disable mouse support in alt screen mode" | Unknown | Counterpart of `--mouse` |
| `--output-format <format>` | format | "Output format: 'text' (default) or 'json' (JSONL, one JSON object per line)" | `text` | `[possible values: text, json]` |
| `--plan` | none | "Start in plan mode (combine with --mode autopilot to auto-approve the plan and implement it autonomously)" | Unknown | |
| `--plugin-dir <directory>` | directory | "Load a plugin from a local directory (can be used multiple times). A relative path resolves against the session working directory (the --resume/--worktree/-C directory), whatever order the options appear in" | Unknown | Repeatable |
| `-p, --prompt <text>` | text | "Execute a prompt in non-interactive mode (exits after completion)" | Unknown | |
| `--reasoning-effort <level>` | level | "Set the reasoning effort level; supported levels depend on the model" | Unknown | `[possible values: none, minimal, low, medium, high, xhigh, max]` |
| `-r, --resume [<value>]` | optional value | "Resume from a previous session (optionally specify existing session ID, task ID, ID prefix, or name; name matching is exact, case-insensitive)" | Unknown | |
| `--sandbox` | none | "Run this session's shell commands inside the OS-level sandbox for this run only (does not change your saved sandbox setting)" | Unknown | Run-scoped |
| `--screen-reader` | none | "Enable screen reader optimizations" | Unknown | |
| `--secret-env-vars [<vars>...]` | vars (variadic) | "Environment variable names to remove from shell and MCP server environments. Their values are also masked in some output, such as --output-format json, but a value that reaches a tool result another way still goes to the model and is saved in the session history (e.g., --secret-env-vars=MY_KEY,OTHER_KEY)" | Unknown | |
| `--session-id <id>` | id | "Resume an existing session or task by ID, or set the UUID for a new session" | Unknown | |
| `--share [<path>]` | optional path | "Share session to markdown file after completion in non-interactive mode (default: ./copilot-session-<id>.md)" | `./copilot-session-<id>.md` | Default stated in help |
| `--share-gist` | none | "Share session to a secret GitHub gist after completion in non-interactive mode" | Unknown | |
| `-s, --silent` | none | "Output only the agent response (no stats), useful for scripting with -p" | Unknown | |
| `--stream <mode>` | mode | "Enable or disable streaming mode" | Unknown | `[possible values: on, off]` |
| `--sync-session[=<on\|off>]` | optional on\|off | "Enable or disable read-only account history sync for this run only (omitted: use configured/default behavior). Without a value, enables sync; does not enable incoming control." | Unknown | `[possible values: on, off]` |
| `--trust-folder` | none | "Trust the resolved working directory's configuration for one new prompt-mode session only (no saved trust or tool, path, or URL approvals)" | Unknown | |
| `--usage-output-file <file>` | file | "Write final usage statistics as JSON to the specified file when the session ends, also for -p and --silent runs: AI credits, premium requests, and input, output, cache and reasoning tokens per model and per agent (main and each subagent)" | Unknown | |
| `-v, --version` | none | "show version information" | — | |
| `--yolo` | none | "Enable all permissions (equivalent to --allow-all-tools --allow-all-paths --allow-all-urls)" | Unknown | Dangerous; alias of `--allow-all` |

## 6. Complete command hierarchy

```
copilot (root) — flags-driven agent; positional [COMMAND]
├── app                       Open the GitHub Copilot app in the current directory
├── login                     Authenticate with Copilot via OAuth
├── help                      Display help information (also `copilot help <topic>`; 30 topics)
├── init                      Initialize Copilot instructions (.github/copilot-instructions.md)
├── config                    Read and change Copilot settings
├── update                    Download the latest version
├── version                   Display version information and check for updates
├── workflow                  Run dynamic workflows
│   └── run                   Run a registered dynamic workflow
├── sessions                  Manage saved sessions
│   └── import                Import a semantic session from JSONL
├── memories                  Manage memories
│   └── import                Import semantic memories through the native memory service
├── plugin                    Manage plugins and plugin marketplaces
│   ├── install               Install a plugin
│   ├── uninstall             Uninstall a plugin
│   ├── update                Update a plugin (or --all)
│   ├── list                  List installed and --plugin-dir plugins
│   ├── enable                Enable a plugin
│   ├── disable               Disable a plugin
│   └── marketplace           Manage plugin marketplaces
│       ├── add               Add a marketplace
│       ├── remove            Remove a marketplace (-f/--force)
│       ├── list              List registered marketplaces
│       ├── browse            Browse plugins in a marketplace
│       └── update            Update marketplace plugin catalogs
├── mcp                       Manage MCP server configuration
│   ├── list                  List configured MCP servers
│   ├── get                   Show server details
│   ├── add                   Add an MCP server
│   ├── remove                Remove an MCP server
│   ├── enable                Enable an MCP server
│   └── disable               Disable an MCP server
├── skill                     Manage skills
│   ├── list                  List available skills
│   ├── add                   Add a skill from a file, URL, or directory
│   ├── remove                Remove a skill or custom skill directory
│   ├── enable                Enable a skill
│   └── disable               Disable a skill
├── instruction               Inspect instruction sources
│   └── list                  List discovered instruction sources
├── lsp                       Inspect language server configuration
│   └── list                  List configured language servers
├── sandbox                   Manage command sandboxing
│   └── ca                    Manage the credential proxy certificate authority
│       ├── status            Show whether the OS trusts the certificate authority
│       ├── rotate            Replace the certificate authority
│       ├── remove            Remove the certificate authority from OS trust
│       ├── create            Create the certificate authority without trusting it
│       └── trust             Add the certificate authority to OS trust
└── completion                Generate a shell completion script (bash, zsh, fish)
```

No aliases are shown anywhere in the captured help. `help` is both a command and a topic router: `copilot help permissions`, `copilot help providers`, `copilot help sessions` were captured; the full topic list from root help is: acp, agents, billing, commands, config, environment, extensions, hooks, input, limits, logging, lsp, mcp, monitoring, network, parallel-work, permissions, providers, providers-env, providers-local, sandbox, sessions, skills, timeline.

## 7. Detailed command reference

### copilot (root)
Usage: `copilot [OPTIONS] [COMMAND]` — "GitHub Copilot CLI - An AI-powered coding assistant." Interactive by default; `-p/--prompt` for non-interactive scripting. 80 options (see Global options) and 17 listed commands (incl. `help`). Subcommands: app, login, help, init, config, update, version, workflow, sessions, memories, plugin, mcp, skill, instruction, lsp, sandbox, completion. Help topics block lists 30 topics. Examples in help cover `-i`, `-p` with `--allow-all-tools`, `--decision`, `--trust-folder`, `--allow-all`/`--yolo`, `--model gpt-5.6-sol`, resume/name/session-id, `--add-dir`, `--allow-tool`/`--deny-tool` rule syntax, `--allow-url`/`--deny-url`, `--allow-all-urls`, and `copilot init`.

### copilot app
Usage: `copilot app` — "Open the GitHub Copilot app in the current directory." Options: `-h, --help` only ("Print help (see a summary with '-h')"). No children. No arguments.

### copilot login
Usage: `copilot login [OPTIONS]` — "Authenticate with Copilot via OAuth." Long help describes browser/web flow default on local desktop, device-code flow default in remote/CI environments, token storage in system credential store (fallback plain-text under `~/.copilot/`), `--with-token` stdin input, env token precedence COPILOT_GITHUB_TOKEN → GH_TOKEN → GITHUB_TOKEN, and GHE data-residency `--host`. Options: `--device-code` ("Authenticate using the OAuth device code flow (default in remote environments, CI, and non-interactive Linux with no display)"), `--host <host>` ("GitHub host URL (overrides COPILOT_GH_HOST and GH_HOST)"), `--web-flow` ("Authenticate using the browser (web) flow (default on local desktops)"), `--with-token` ("Read an authentication token from standard input"), `-h, --help`. Children: none. **Not executed live** (safety rule); help text only. Supported token types per help: fine-grained PATs (v2) with "Copilot Requests" permission, OAuth tokens from the GitHub Copilot CLI app, OAuth tokens from the GitHub CLI (gh) app; "Classic personal access tokens (ghp_) are not supported."

### copilot help
"Display help information" (root Commands list). `copilot help` prints the same root help as `--help` (captured, 17,308 B stdout). `copilot help <topic>` prints topic pages; captured: `permissions` (approval prompts, tool rule grammar `shell()/write()/read()/memory/<server>(tool)/url()`, paths/URLs, allow-all caveats, folder trust), `providers` (model discovery via `/model`, BYOK), `sessions` (storage, resume, cleanup). 30 topics listed in root help.

### copilot init
Usage: `copilot init [OPTIONS]` — "Initialize Copilot instructions for this repository." Analyzes the codebase "using a restricted set of read-only tools" and generates `.github/copilot-instructions.md`. Options: `--disable-client-telemetry`, `--no-eager-powershell-resolution`, `--no-experimental`, `-h, --help`. No children.

### copilot config
Usage: `copilot config [OPTIONS] [key] [value]` — "Read and change Copilot settings." Arguments: `[key]` ("Setting key in dot notation"), `[value]` ("Value to set, append, or remove from a list with --rm"). Options: `--global` ("Use your user settings file (the default)"), `--json` ("Output --list as JSON"), `--list` ("List settings as key=value lines"), `--local` ("Use the repository's .github/copilot/settings.local.json"), `--repo` ("Use the repository's .github/copilot/settings.json"), `--rm` ("Remove the key, or only the given item from a list"), `-h, --help`. Notable help text: unset key exits with status 1; secret values are redacted; commands use `settings.json` in `~/.copilot` (or `$COPILOT_HOME` when set) by default; `copilot help config` lists available settings. No children.

### copilot update
Usage: `copilot update [channel]` — "Download the latest version." Argument `[channel]`: `[possible values: stable, prerelease]`. Options: `-h, --help`. Help text: auto-update on startup by default, applies at next launch for standalone-binary installs, disabled in CI (CI/BUILD_NUMBER/RUN_ID/SYSTEM_COLLECTIONURI env detection), disable via `--no-auto-update` or `COPILOT_AUTO_UPDATE=false`; downgrade via `npm install -g @github/copilot@<version>` plus `--no-auto-update`. **Never executed live** (safety rule).

### copilot version
Usage: `copilot version` — "Display version information and check for updates." Makes a network request to check for a newer release on the configured update channel. Options: `-h, --help`. No children.

### copilot workflow
Usage: `copilot workflow <COMMAND>` — "Run dynamic workflows". Options: `-h, --help`. Children: `run`.

### copilot workflow run
Usage: `copilot workflow run [OPTIONS] <name>` — "Run a registered dynamic workflow directly without a parent agent turn." Requires experimental mode and an extension mode other than disabled; "needs usage-based billing, a Microsoft 365 account, or a custom model provider (BYOK) while signed out of GitHub." Argument `<name>`: "Registered dynamic workflow name". Options: `--args <json|@path>` ("Workflow arguments as inline JSON or an @-prefixed JSON file"), `--output-format <format>` (`[possible values: text, json]`; "'text' (default) or 'json' (JSONL)"), `--result-file <path>` ("Write only the workflow result to this JSON file"), `-s, --silent` ("Suppress workflow progress output"), `-h, --help`. Children: none.

### copilot sessions
Usage: `copilot sessions <COMMAND>` — "Manage saved sessions". Options: `-h, --help`. Children: `import`.

### copilot sessions import
Usage: `copilot sessions import [OPTIONS] <transcript.jsonl>` — "Import a semantic session from JSONL". Argument `<transcript.jsonl>`: "Semantic session JSONL file". Options: `--dry-run` ("Validate without writing a session"), `--name <name>` ("Override the imported session name"), `--output <format>` (`[possible values: json]`), `--working-directory <path>` ("Override the imported working directory"), `-h, --help`. Children: none.

### copilot memories
Usage: `copilot memories <COMMAND>` — "Manage memories". Options: `-h, --help`. Children: `import`.

### copilot memories import
Usage: `copilot memories import [OPTIONS] <memories.jsonl>` — "Import semantic memories through the native memory service". Argument `<memories.jsonl>`: "Semantic memory JSONL file". Options: `--dry-run` ("Validate without submitting memories"), `--on-conflict <behavior>` ("Conflict behavior `[default: error]` `[possible values: skip, error]`"), `--output <format>` (`[possible values: json]`), `-h, --help`. Children: none.

### copilot plugin
Usage: `copilot plugin <COMMAND>` — "Manage plugins and plugin marketplaces." Plugins add skills, agents, hooks, MCP servers, LSP servers. Default marketplace: `awesome-copilot (github/awesome-copilot)`. Options: `-h, --help`. Children: install, uninstall, update, list, enable, disable, marketplace.

### copilot plugin install
Usage: `copilot plugin install [OPTIONS] [source]` — "Install a plugin from a marketplace or repository." Source parse order: git URL, local directory copy, `owner/repo`, `owner/repo:path`, `plugin@marketplace`. Help text: direct installs (owner/repo, git URL, local directory) are deprecated — "only plugin@marketplace installs will be supported in a future release"; `--from-github` installs verified Skills/plugins and asks for terminal confirmation before installing. Argument `[source]`: "Plugin source (plugin@marketplace, owner/repo, owner/repo:path, URL, or local directory)". Options: `--bundle-digest <sha256:digest>`, `--descriptor-digest <sha256:digest>`, `--from-github <resource@revision>`, `--schema-version <version>` ("Descriptor schema version for --from-github (default: 1.0.0)"), `-h, --help`. Children: none.

### copilot plugin uninstall
Usage: `copilot plugin uninstall <name>` — "Uninstall a plugin. Removes a previously installed plugin and its associated skills." Argument `<name>`: "Plugin name (plugin-name or plugin-name@marketplace-name)". Options: `-h, --help`. Children: none.

### copilot plugin update
Usage: `copilot plugin update [OPTIONS] [name]` — "Update a plugin to the latest version, or update all installed plugins." Argument `[name]`: "Plugin name (plugin-name@marketplace-name); omit when using --all". Options: `--all` ("Update all installed plugins"), `-h, --help`. Children: none.

### copilot plugin list
Usage: `copilot plugin list [OPTIONS]` — "List installed plugins." Also lists `--plugin-dir` plugins under "External Plugins (via --plugin-dir)". Options: `--json` ("Output as JSON"), `-h, --help`. Children: none.

### copilot plugin enable
Usage: `copilot plugin enable <name>` — "Enable an installed plugin by name." Accepts bare `name`, `name@marketplace`, or direct-install source id; "The change is persisted to your configuration and applies to future sessions." Argument `<name>`: "Plugin name, name@marketplace, or direct-install source id". Options: `-h, --help`. Children: none.

### copilot plugin disable
Usage: `copilot plugin disable <name>` — "Disable an installed plugin by name." Accepts bare `name`, `name@marketplace`, or direct-install source id; "The change is persisted to your configuration and applies to future sessions." Argument `<name>`: "Plugin name, name@marketplace, or direct-install source id". Options: `-h, --help`. Children: none.

### copilot plugin marketplace
Usage: `copilot plugin marketplace <COMMAND>` — "Manage plugin marketplaces." Marketplaces are GitHub repositories containing a `marketplace.json`. Options: `-h, --help`. Children: add, remove, list, browse, update.

### copilot plugin marketplace add
Usage: `copilot plugin marketplace add <source>` — "Add a marketplace." Argument `<source>`: "Marketplace source (owner/repo for GitHub, URL, or local path)". Options: `-h, --help`. Children: none.

### copilot plugin marketplace remove
Usage: `copilot plugin marketplace remove [OPTIONS] <name>` — "Remove a marketplace." Options: `-f, --force` ("Force removal even if plugins are installed"), `-h, --help`. Argument `<name>`: "Marketplace name". Children: none.

### copilot plugin marketplace list
Usage: `copilot plugin marketplace list [OPTIONS]` — "List registered marketplaces," including default marketplaces. Options: `--json`, `-h, --help`. Children: none.

### copilot plugin marketplace browse
Usage: `copilot plugin marketplace browse [OPTIONS] <name>` — "Browse plugins in a marketplace." Argument `<name>`: "Marketplace name". Options: `--json`, `-h, --help`. Children: none.

### copilot plugin marketplace update
Usage: `copilot plugin marketplace update [name]` — "Update marketplace plugin catalogs." Argument `[name]`: "Marketplace name (omit to update all)". Options: `-h, --help`. Children: none.

### copilot mcp
Usage: `copilot mcp <COMMAND>` — "Manage MCP server configuration." Configuration sources per help: User `~/.copilot/mcp-config.json`; Workspace `.mcp.json` or `.github/mcp.json`; Plugin. Options: `-h, --help`. Children: list, get, add, remove, enable, disable.

### copilot mcp list
Usage: `copilot mcp list [OPTIONS]` — "List all configured MCP servers from all sources," grouped by source (User, Workspace, Plugin, Builtin). Options: `--json`, `-h, --help`. Children: none.

### copilot mcp get
Usage: `copilot mcp get [OPTIONS] <name>` — "Show details for a specific MCP server" (type, command/URL, env vars, headers, tools, source). Argument `<name>`: "Server name". Options: `--json`, `--show-secrets` ("Show full environment variable and header values (masked by default)"), `-h, --help`. Children: none.

### copilot mcp add
Usage: `copilot mcp add [OPTIONS] <name> [url-or-command-and-args]...` — "Add a new MCP server to the user configuration." Local stdio: `copilot mcp add <name> -- <command> [args...]`; remote: `copilot mcp add --transport http <name> <url>`. Arguments: `<name>` ("Server name"), `[url-or-command-and-args]...` ("URL for remote servers, or command and args for local servers (after --)"). Options: `--env <env>` ("Environment variable (KEY=VALUE, can be repeated)"), `--header <header>` ("HTTP header for remote servers, can be repeated"), `--json` ("Output added config as JSON"), `--show-secrets`, `--timeout <ms>` ("Timeout in milliseconds (1-4294967295)"), `--tools <tools>` ("Tool filter: \"*\" for all, comma-separated list, or \"\" for none `[default: *]`"), `--transport <transport>` ("Server transport `[default: stdio]` `[possible values: stdio, http, sse]`"), `-h, --help`. Children: none.

### copilot mcp remove
Usage: `copilot mcp remove <name>` — "Remove an MCP server from the user configuration." Only user-config servers removable; workspace servers via their files; plugin servers via uninstall. Argument `<name>`: "Server name". Options: `-h, --help`. Children: none.

### copilot mcp enable
Usage: `copilot mcp enable <name>` — "Enable a configured MCP server by name." "The change is persisted to your configuration and applies to future sessions." Argument `<name>`: "MCP server name". Options: `-h, --help`. Children: none.

### copilot mcp disable
Usage: `copilot mcp disable <name>` — "Disable a configured MCP server by name." "The change is persisted to your configuration and applies to future sessions." Argument `<name>`: "MCP server name". Options: `-h, --help`. Children: none.

### copilot skill
Usage: `copilot skill <COMMAND>` — "Manage skills available to Copilot." Skill sources per help: Project `.github/skills/`, `.agents/skills/`, `.claude/skills/`; Personal `~/.copilot/skills/`, `~/.agents/skills/`; Plugin; Custom directories added via `copilot skill add <directory>`. Options: `-h, --help`. Children: list, add, remove, enable, disable.

### copilot skill list
Usage: `copilot skill list [OPTIONS]` — "List all available skills grouped by source." Options: `--json`, `-h, --help`. Children: none.

### copilot skill add
Usage: `copilot skill add [OPTIONS] <source>` — "Add a skill from a file, URL, or directory." Directory → register directory; file → create from local SKILL.md; URL → fetch single SKILL.md over HTTPS. Materialized to `~/.copilot/skills/<name>/SKILL.md` or, with `--project`, the project's `.github/skills`. Argument `<source>`: "Skill source (file path, URL, or directory)". Options: `--project` ("Install the skill into the project's .github/skills directory"), `-h, --help`. Children: none.

### copilot skill remove
Usage: `copilot skill remove <name-or-directory>` — "Remove a skill or a custom skill directory." Searches personal dirs and project dirs up to the repository root; "Skills provided by a plugin or the builtin set cannot be removed this way." Argument `<name-or-directory>`: "Skill name or custom skill directory". Options: `-h, --help`. Children: none.

### copilot skill enable
Usage: `copilot skill enable <name>` — "Enable a skill by name." "The change is persisted to your configuration and applies to future sessions." Argument `<name>`: "Skill name". Options: `-h, --help`. Children: none.

### copilot skill disable
Usage: `copilot skill disable <name>` — "Disable a skill by name." "The change is persisted to your configuration and applies to future sessions." Argument `<name>`: "Skill name". Options: `-h, --help`. Children: none.

### copilot instruction
Usage: `copilot instruction <COMMAND>` — "Inspect the instruction sources a session would load." Sources come from "your repository, the working directory, your personal configuration, and installed plugins." Options: `-h, --help`. Children: `list`.

### copilot instruction list
Usage: `copilot instruction list [OPTIONS]` — "List every instruction source discovered for this repository." "Host-projected instructions are excluded: this lists what THIS process would load." Options: `--json`, `-h, --help`. Children: none.

### copilot lsp
Usage: `copilot lsp <COMMAND>` — "Inspect the language servers configured for this CLI." "Starting, stopping, and reloading language servers needs a running session; use the interactive `/lsp` command for those." Options: `-h, --help`. Children: `list`.

### copilot lsp list
Usage: `copilot lsp list [OPTIONS]` — "List every configured language server," with handled extensions and contributing plugin. Options: `--json`, `-h, --help`. Children: none.

### copilot sandbox
Usage: `copilot sandbox <COMMAND>` — "Manage command sandboxing outside an interactive session." "Use `copilot help sandbox` for how sandboxing works, and the interactive `/sandbox` command to change its settings." Options: `-h, --help`. Children: `ca`.

### copilot sandbox ca
Usage: `copilot sandbox ca <COMMAND>` — "Manage the certificate authority that the credential-masking proxy uses." Masked sandboxed commands receive the CA bundle via `SSL_CERT_FILE`, `NODE_EXTRA_CA_CERTS`, `REQUESTS_CA_BUNDLE`, `CURL_CA_BUNDLE`, `GIT_SSL_CAINFO`; OS trust install is "a compatibility fallback for clients that ignore those variables." Documents exit statuses for `sandbox ca status`: 0 trusted; 1 status unreadable/invalid command line; 3 not trusted; 4 OS trust unsupported on platform; 5 must be rotated first. Options: `-h, --help`. Children: status, rotate, remove, create, trust.

### copilot sandbox ca status
Usage: `copilot sandbox ca status` — "Show whether the OS trusts the certificate authority." "It changes nothing, so it is safe to run as a compliance check." Exit codes 0/1/3/4/5 as above. Options: `-h, --help`. Children: none.

### copilot sandbox ca rotate
Usage: `copilot sandbox ca rotate` — "Replace the certificate authority with a new one constrained to the currently configured credential hosts." "A trusted authority stays trusted; an untrusted one stays untrusted. Restart running sandboxed tools afterwards." Options: `-h, --help`. Children: none.

### copilot sandbox ca remove
Usage: `copilot sandbox ca remove` — "Remove the certificate authority from OS trust." "The stored authority is kept, so the per-process certificate bundle keeps working and a later `copilot sandbox ca trust` needs no new key." Options: `-h, --help`. Children: none.

### copilot sandbox ca create
Usage: `copilot sandbox ca create` — "Create the certificate authority if none exists, without changing OS trust, and print the path of its public certificate." "An existing authority is kept, so this is safe to run repeatedly." Options: `-h, --help`. Children: none.

### copilot sandbox ca trust
Usage: `copilot sandbox ca trust [OPTIONS] [certificate]` — "Add a certificate authority that `copilot sandbox ca create` wrote to OS trust. Without a file, trusts your own." Trusts the file only when it is a Copilot CA "whose name constraints permit nothing beyond github.com, api.github.com, uploads.github.com, your saved credential hosts, and the hosts given with --allow-host." On Windows adds to machine root store (prompt unless elevated/SYSTEM); on macOS adds to login Keychain and asks for the login password. Argument `[certificate]`: "Certificate file that `copilot sandbox ca create` printed (default: your own)". Options: `--allow-host <host>` ("Also allow a host the certificate may be constrained to (can be used multiple times)"), `-h, --help`. Children: none.

### copilot completion
Usage: `copilot completion <shell>` — "Generate a shell completion script for the chosen shell." Script is written to stdout and is self-contained ("it does not call back into the `copilot` binary at completion time"). Argument `<shell>`: "Target shell `[possible values: bash, zsh, fish]`". Options: `-h, --help`. Children: none.

## 8. Model and reasoning options

- `--model <model>` — captured root help: "Set the AI model to use (use 'auto' to let Copilot pick automatically)". The only concrete model identifier in captured help is the example `copilot --model gpt-5.6-sol`. `--auto-tier <preference>` sets "the Auto routing profile by its exact advertised ID (validated against the available catalog)". `--blind` hides model identity for evaluation (requires `--model`).
- `--reasoning-effort <level>` — captured: "Set the reasoning effort level; supported levels depend on the model `[possible values: none, minimal, low, medium, high, xhigh, max]`".
- `--context <tier>` — captured: `[possible values: default, long_context]`.
- Model listing: **not found in help** as a non-interactive command. `copilot help providers` (captured) says "Run /model to see every model you can use" — an interactive slash command, not a CLI subcommand. No `copilot models` subcommand exists in help. Default-model change is via `/config model` [captured help text; interactive-only].
- BYOK: `copilot help providers` (captured) — GitHub-hosted models, enterprise custom models, and bring-your-own models; more via `copilot help providers-local` and `copilot help providers-env` (topics not captured).
- Docs' "Choose a model" how-to exists [docs-only; not fetched in this pass beyond surface/install pages].

## 9. Permission and sandbox options

Tool/permission flags (all captured; rule grammar from captured `copilot help permissions`):

| Flag | Captured effect |
| --- | --- |
| `--allow-tool [<tools>...]` | "Tools the CLI has permission to use; will not prompt for permission. Takes rules like 'shell(npm:*)' ... Rules last for this run." |
| `--deny-tool [<tools>...]` | "Tools the CLI does not have permission to use; will not prompt ... Deny rules win over every allow, even --allow-all and --yolo." |
| `--allow-url [<urls>...]` / `--deny-url [<urls>...]` | "Deny access ... takes precedence over --allow-url". Rules are protocol-aware, default `https://` (captured help permissions). |
| `--allow-all-tools` | "Allow all tools to run automatically without confirmation. Non-interactive mode cannot ask, so it denies tool requests that no allow rule (or `--assisted-approval`) approves." `[env: COPILOT_ALLOW_ALL=]` |
| `--allow-all-paths` | "Disable file path verification and allow access to any path" |
| `--allow-all-urls` | "Allow access to all URLs without confirmation" |
| `--allow-all` / `--yolo` | "Enable all permissions (equivalent to --allow-all-tools --allow-all-paths --allow-all-urls)" |
| `--available-tools [<tools>...]` / `--excluded-tools [<tools>...]` | Visibility filters: "Only these tools will be available to the model" / "These tools will not be available to the model" (they decide what the model can see at all, per captured help permissions). |
| `--assisted-approval` | "Review tool permission requests with the assisted-approval safety judge ... The judge is probabilistic and not a security boundary." `(env: COPILOT_ASSISTED_APPROVAL)` |
| `--add-dir <directory>` | Add a directory to file access; also loads its `.github/skills`/`.github/agents` as trusted configuration |
| `--allow-all-paths` + `--disallow-temp-dir` | "File access is limited to the working directory and the system temp directory. --add-dir (or /add-dir) adds a directory, --allow-all-paths removes the check, and --disallow-temp-dir drops the temp directory." (captured help permissions) |
| `--sandbox` | "Run this session's shell commands inside the OS-level sandbox for this run only (does not change your saved sandbox setting)" |
| `--trust-folder` | "Trust the resolved working directory's configuration for one new prompt-mode session only (no saved trust or tool, path, or URL approvals)" |
| `--secret-env-vars [<vars>...]` | Removes env vars from shell/MCP environments; masking caveat quoted in Global options |

**Dangerous flags — quoted documented effect and what they do NOT guarantee (UNSAFE, do not use for unattended broad bypass):**

- `--allow-all` / `--yolo`: quoted above ("Enable all permissions …"). Even in allow-all mode, captured `help permissions` lists residual prompts/denials: `--deny-tool` rules still deny; "A command that asks to run outside the sandbox always prompts"; organization rules (`permissions.deny`, `permissions.ask`, `permissions.allow`) still apply and "ask" rules always prompt; managed `permissions.disableBypassPermissionsMode` still blocks. These flags are not a security boundary and do not guarantee that all actions are pre-approved.
- `--assisted-approval`: "The judge is probabilistic and not a security boundary."
- Tool rules last only for the run ("Rules last for this run"), and an unscoped `write` allow "approves a shell command's redirection of output into a file, but not the command itself" (captured help permissions). Warning quoted in captured help: "allowing 'shell(gh pr)' also allows 'gh pr merge' and 'gh pr close'".
- Non-interactive behavior: "In autopilot and -p runs, a tool permission request that would prompt is denied. Use --allow-all or --allow-tool rules for unattended work." (captured `help permissions`). We do **not** recommend broad `--allow-all`/`--yolo` for unattended runs; prefer narrow `--allow-tool`/`--deny-tool` rules.
- Sandboxing: `--sandbox` (run-scoped) plus `copilot sandbox ca *` subcommands for the credential-masking proxy CA (see Command reference); `copilot help sandbox` topic exists (not captured).

## 10. Automation and structured output

- Output formats: `--output-format <format>` — "'text' (default) or 'json' (JSONL, one JSON object per line) `[possible values: text, json]`". `-s, --silent` — "Output only the agent response (no stats), useful for scripting with -p". `--stream <mode>` (on/off). `--usage-output-file <file>` writes "final usage statistics as JSON". Subcommand JSON outputs: `config --list --json`, `instruction list --json`, `lsp list --json`, `mcp list --json`, `mcp get --json`, `plugin list --json`, `plugin marketplace list/browse --json`, `skill list --json`, `workflow run --output-format json`, `sessions import --output json`, `memories import --output json`.
- Session persistence: sessions saved automatically; `--continue`, `--resume`, `--session-id`, `--connect`, `--name`, `--share [<path>]` (default `./copilot-session-<id>.md`), `--share-gist`, `--sync-session[=<on|off>]`. Captured `help sessions`: storage `~/.copilot/session-state/<session-id>/` (events.jsonl, workspace.yaml, plan.md, session.db, checkpoints/, files/); `copilot sessions import` imports a semantic session from JSONL (no export subcommand in help — export is via `--share` in prompt mode).
- Exit codes documented in captured help: `copilot config` — "An unset key exits with status 1"; `--decision` — "Refusals exit with a nonzero status"; `copilot sandbox ca status` — 0/1/3/4/5 (documented in `sandbox ca` help). Other commands' exit codes: not found in help.
- MCP configuration: root flags `--additional-mcp-config <json>` (JSON string or @file; augments `~/.copilot/mcp-config.json`), `--enable-mcp-server`/`--disable-mcp-server`, `--disable-builtin-mcps` ("currently: github-mcp-server, githubiq"), `--mcp-github-auth <server=origin>`, `--allow-all-mcp-server-instructions`, GitHub MCP tool flags (`--add-github-mcp-tool`, `--add-github-mcp-toolset`, `--enable-all-github-mcp-tools`); persistent management via `copilot mcp add/remove/get/list/enable/disable`.
- Update/version: `copilot update [stable|prerelease]` (never run live), `copilot version` (performs network update check), `--no-auto-update`, `copilot --version`.
- Automation examples from captured root help: `copilot -p "Fix the bug in main.js" --allow-all-tools`; `COPILOT_CLI_ENABLED_FEATURE_FLAGS=DECISIONS_API copilot -p "Is this a bug report?" --decision boolean --output-format json`; stdin classification with `--decision choice --choice bug --choice feature`.
- ACP: `--acp` — "Start as Agent Client Protocol server"; topic `acp` ("Agent Client Protocol and foreground activity") [topic page not captured].

## 11. Limitations and unknowns

- Confirmed by captured help: full command tree (52 nodes incl. root); all 80 root options; exit codes for `config` (unset key), `--decision` refusals, `sandbox ca status`.
- Docs-only: npm install command `npm install -g @github/copilot`; prerequisite Node.js 22+; programmatic `-p` usage framing; policy gating ("the Copilot CLI policy must be enabled in the organization's settings") — from docs.github.com install/surface pages.
- Not found in help: a non-interactive model-list command (interactive `/model` only); `--worktree` is referenced in option help text ("the --resume/--worktree/-C directory") but has no root Options entry — needs-testing; exit codes for most subcommands; any `copilot sessions list/export` subcommand (only `import` exists).
- Unknown: default values of most flags (marked Unknown above); behavior of `--decision` without the DECISIONS_API feature flag; `--connect` remote-session semantics; whether `--fleet` requires specific flags beyond -i/-p/stdin.
- Needs-testing / quirks: `-h` prints a short summary versus `--help` long form ("Print help (see a summary with '-h')" — short forms not captured); `copilot help` output (17,308 B) is byte-identical in content to `--help` in coverage; `--bash-env`/`--mouse` accept optional `on|off` values with unspecified default behavior; `copilot update` and `copilot login` were never executed per safety rules.
- Env vars seen in captured help: `COPILOT_ALLOW_ALL`, `COPILOT_ASSISTED_APPROVAL`, `COPILOT_CLI_ENABLED_FEATURE_FLAGS`, `COPILOT_GITHUB_TOKEN`/`GH_TOKEN`/`GITHUB_TOKEN`, `COPILOT_GH_HOST`/`GH_HOST`, `COPILOT_AUTO_UPDATE`, `COPILOT_HOME`; full list in `copilot help environment` (topic not captured).

## 12. Command coverage checklist

| Command | Help invocation(s) attempted | Status | Notes |
| --- | --- | --- | --- |
| `copilot` (root) | `copilot --help`; `copilot help`; `copilot --version` | OK (exit 0) | 80 options, 17 commands, 30 help topics |
| `copilot app` | `copilot app --help` | OK | No subcommands |
| `copilot login` | `copilot login --help` | OK | Help only; never run live (auth) |
| `copilot help` | `copilot help`; `copilot help permissions`; `copilot help providers`; `copilot help sessions` | OK | Topic router; 3 topics captured |
| `copilot init` | `copilot init --help` | OK | |
| `copilot config` | `copilot config --help` | OK | |
| `copilot update` | `copilot update --help` | OK | Help only; never run live |
| `copilot version` | `copilot version --help` | OK | |
| `copilot workflow` | `copilot workflow --help` | OK | |
| `copilot workflow run` | `copilot workflow run --help` | OK | |
| `copilot sessions` | `copilot sessions --help` | OK | |
| `copilot sessions import` | `copilot sessions import --help` | OK | |
| `copilot memories` | `copilot memories --help` | OK | |
| `copilot memories import` | `copilot memories import --help` | OK | |
| `copilot plugin` | `copilot plugin --help` | OK | |
| `copilot plugin install` | `copilot plugin install --help` | OK | |
| `copilot plugin uninstall` | `copilot plugin uninstall --help` | OK | |
| `copilot plugin update` | `copilot plugin update --help` | OK | |
| `copilot plugin list` | `copilot plugin list --help` | OK | |
| `copilot plugin enable` | `copilot plugin enable --help` | OK | |
| `copilot plugin disable` | `copilot plugin disable --help` | OK | |
| `copilot plugin marketplace` | `copilot plugin marketplace --help` | OK | |
| `copilot plugin marketplace add` | `copilot plugin marketplace add --help` | OK | |
| `copilot plugin marketplace remove` | `copilot plugin marketplace remove --help` | OK | |
| `copilot plugin marketplace list` | `copilot plugin marketplace list --help` | OK | |
| `copilot plugin marketplace browse` | `copilot plugin marketplace browse --help` | OK | |
| `copilot plugin marketplace update` | `copilot plugin marketplace update --help` | OK | |
| `copilot mcp` | `copilot mcp --help` | OK | |
| `copilot mcp list` | `copilot mcp list --help` | OK | |
| `copilot mcp get` | `copilot mcp get --help` | OK | |
| `copilot mcp add` | `copilot mcp add --help` | OK | |
| `copilot mcp remove` | `copilot mcp remove --help` | OK | |
| `copilot mcp enable` | `copilot mcp enable --help` | OK | |
| `copilot mcp disable` | `copilot mcp disable --help` | OK | |
| `copilot skill` | `copilot skill --help` | OK | |
| `copilot skill list` | `copilot skill list --help` | OK | |
| `copilot skill add` | `copilot skill add --help` | OK | |
| `copilot skill remove` | `copilot skill remove --help` | OK | |
| `copilot skill enable` | `copilot skill enable --help` | OK | |
| `copilot skill disable` | `copilot skill disable --help` | OK | |
| `copilot instruction` | `copilot instruction --help` | OK | |
| `copilot instruction list` | `copilot instruction list --help` | OK | |
| `copilot lsp` | `copilot lsp --help` | OK | |
| `copilot lsp list` | `copilot lsp list --help` | OK | |
| `copilot sandbox` | `copilot sandbox --help` | OK | |
| `copilot sandbox ca` | `copilot sandbox ca --help` | OK | |
| `copilot sandbox ca status` | `copilot sandbox ca status --help` | OK | |
| `copilot sandbox ca rotate` | `copilot sandbox ca rotate --help` | OK | |
| `copilot sandbox ca remove` | `copilot sandbox ca remove --help` | OK | |
| `copilot sandbox ca create` | `copilot sandbox ca create --help` | OK | |
| `copilot sandbox ca trust` | `copilot sandbox ca trust --help` | OK | |
| `copilot completion` | `copilot completion --help` | OK | |

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **56** (56 succeeded, 0 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ copilot --version`

- Exit code: `0` · succeeded · duration 0.1 s · stdout 71 B · stderr 0 B

````text
GitHub Copilot CLI 1.0.122.
Run 'copilot update' to check for updates.
````

`$ copilot --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 17308 B · stderr 0 B

````text
Usage: copilot [OPTIONS] [COMMAND]

GitHub Copilot CLI - An AI-powered coding assistant.

Start an interactive session to chat with Copilot, or use -p/--prompt for
non-interactive scripting. Copilot can edit files, run shell commands, search
your codebase, and more — all with configurable permissions.

Run `copilot <command> --help` for details on any subcommand.

Commands:
  app          Open the GitHub Copilot app
  login        Authenticate with Copilot
  help         Display help information
  init         Initialize Copilot instructions
  config       Manage configuration settings
  update       Download the latest version
  version      Display version information
  workflow     Run dynamic workflows
  sessions     Manage saved sessions
  memories     Manage memories
  plugin       Manage plugins
  mcp          Manage MCP servers
  skill        Manage skills
  instruction  Inspect instruction sources
  lsp          Inspect language server configuration
  sandbox      Manage command sandboxing
  completion   Generate a shell completion script

Options:
      --acp
          Start as Agent Client Protocol server
      --add-dir <directory>
          Allow file access to a directory and load its .github/skills
          and .github/agents as trusted configuration (can be used
          multiple times). A relative path resolves against the
          session working directory (the --resume/--worktree/-C
          directory), whatever order the options appear in
      --add-github-mcp-tool <tool>
          Add a tool to enable for the GitHub MCP server instead of
          the default CLI subset (can be used multiple times). Use "*"
          for all tools.
      --add-github-mcp-toolset <toolset>
          Add a toolset to enable for the GitHub MCP server in addition
          to the default CLI subset (can be used multiple times). Use
          "default" for the server's default toolsets or "all" for all
          toolsets.
      --additional-mcp-config <json>
          Additional MCP servers configuration as JSON string or file
          path (prefix with @) (can be used multiple times; augments
          config from ~/.copilot/mcp-config.json for this session). A
          relative @ path resolves against the session working
          directory (the --resume/--worktree/-C directory) and a
          leading ~/ expands to your home directory
      --agent <agent>
          Specify a custom agent to use
      --allow-all
          Enable all permissions (equivalent to --allow-all-tools
          --allow-all-paths --allow-all-urls)
      --allow-all-mcp-server-instructions
          Include initialization instructions from all MCP servers in
          the system prompt instead of only allowlisted servers
      --allow-all-paths
          Disable file path verification and allow access to any path
      --allow-all-tools
          Allow all tools to run automatically without confirmation.
          Non-interactive mode cannot ask, so it denies tool requests
          that no allow rule (or `--assisted-approval`) approves.
          Run `copilot help environment` for what COPILOT_ALLOW_ALL
          accepts and what exact "true" grants [env: COPILOT_ALLOW_ALL=]
      --allow-all-urls
          Allow access to all URLs without confirmation
      --allow-tool [<tools>...]
          Tools the CLI has permission to use; will not prompt for
          permission. Takes rules like 'shell(npm:*)' for every npm
          command or 'write' for all file edits. Rules last for this
          run. Run `copilot help permissions` for the rule syntax
      --allow-url [<urls>...]
          Allow access to specific URLs or domains
      --assisted-approval
          Review tool permission requests with the assisted-approval
          safety judge instead of approving them outright. The judge
          is probabilistic and not a security boundary. Equivalent
          to the `assisted` mode of /permissions. Takes precedence
          over --allow-all-tools when the judge engages. Ignored, with
          a warning, when managed policy blocks it.
          (env: COPILOT_ASSISTED_APPROVAL)
      --attachment <path>
          Attach a file (image or native document) to the initial
          prompt; only valid in non-interactive mode (can be used
          multiple times)
      --auto-tier <preference>
          Set the Auto routing profile by its exact advertised ID
          (validated against the available catalog)
      --autopilot
          Start in autopilot mode
      --available-tools [<tools>...]
          Only these tools will be available to the model
      --banner
          Show the startup banner
      --bash-env [<value>]
          Enable BASH_ENV support for bash shells (on|off)
      --blind
          Blind model evaluation: hide model identity and usage details
          for this launch (requires --model). Disables the Sessions sidebar.
  -C <directory>
          Change working directory before doing anything else
      --choice <value>
          Allowed answer for --decision choice (repeat at least twice)
      --connect [<sessionId>]
          Connect directly to a remote session (optionally specify
          session ID or task ID)
      --context <tier>
          Set the context window tier (overrides persisted setting) [possible values: default, long_context]
      --continue
          Resume the most recent session
      --decision <kind>
          Use one-shot decision inference instead of the agent loop
          (requires -p/--prompt and DECISIONS_API opt-in via
          COPILOT_CLI_ENABLED_FEATURE_FLAGS; piped stdin is context).
          Refusals exit with a nonzero status. [possible values: boolean, choice]
      --deny-tool [<tools>...]
          Tools the CLI does not have permission to use; will not
          prompt for permission. Takes rules like 'shell(git push)'
          or 'write(.env)'. Deny rules win over every allow, even
          --allow-all and --yolo. Run `copilot help permissions`
          for the rule syntax
      --deny-url [<urls>...]
          Deny access to specific URLs or domains, takes precedence
          over --allow-url
      --disable-builtin-mcps
          Disable all built-in MCP servers (currently:
          github-mcp-server, githubiq)
      --disable-client-telemetry
          Disable Copilot-owned GitHub and Entra telemetry
          (does not affect OpenTelemetry or server-side telemetry)
      --disable-mcp-server <server-name>
          Disable an MCP server by name (case-insensitive; exact matches take precedence; repeatable)
      --disallow-temp-dir
          Prevent automatic access to the system temporary directory (and your /tmp files on macOS)
      --dynamic-retrieval <category=on|off>
          Enable or disable embeddings-based dynamic retrieval per
          category and persist the choice (category: skills).
          Repeatable, e.g. --dynamic-retrieval skills=off
      --enable-all-github-mcp-tools
          Enable all GitHub MCP server tools instead of the default
          CLI subset. Overrides --add-github-mcp-toolset and
          --add-github-mcp-tool options.
      --enable-mcp-server <server-name>
          Enable an MCP server disabled in settings for this run only;
          nothing is persisted (can be used multiple times)
      --enable-memory
          Enable memory in prompt mode (disabled by default)
      --excluded-tools [<tools>...]
          These tools will not be available to the model
      --experimental
          Enable experimental features
      --extension-preload <file>
          Load a trusted Node.js module into every extension process
          before the extension. Use an absolute .cjs or .mjs file path.
          Repeatable in load order. Granted read-only sandbox access.
      --extension-sdk-path <directory>
          Override the bundled @microsoft/copilot-sdk injected into
          extension subprocesses with a local `copilot-sdk/` folder.
          Invalid paths fall back to the bundled SDK.
      --fleet
          Run the prompt in fleet mode (parallel subagent
          orchestration); combine with -i, -p, or piped stdin
  -h, --help
          Print help
  -i, --interactive <prompt>
          Start interactive mode and automatically execute this prompt
      --log-dir <directory>
          Set log file directory (default: ~/.copilot/logs/)
      --log-level <level>
          Set the log level [possible values: none, error, warning, info, debug, all, default]
      --max-ai-credits <credits>
          Set max AI credits for this session
      --max-autopilot-continues <count>
          Maximum number of continuation messages in autopilot mode [default: 5]
      --mcp-github-auth <server=origin>
          Send the signed-in GitHub account credential only to this
          explicit --additional-mcp-config server and approved origin.
          HTTPS is required except for literal loopback HTTP. Never
          put a token in this argument. Can be used multiple times.
      --mode <mode>
          Set the initial agent mode [possible values: interactive, plan, autopilot]
      --model <model>
          Set the AI model to use (use 'auto' to let Copilot pick
          automatically)
      --mouse [<value>]
          Enable mouse support in alt screen mode (on|off)
  -n, --name <name>
          Set a name for the new session
      --no-ask-user
          Disable the ask_user tool (the agent can still ask in its
          replies, but not through the question form)
      --no-auto-update
          Disable downloading CLI updates automatically. Copilot then
          runs the version bundled in the executable you launched
          rather than a newer previously downloaded one
      --no-bash-env
          Disable BASH_ENV support for bash shells
      --no-color
          Disable all color output
      --no-custom-instructions
          Disable loading of custom instructions from AGENTS.md and
          related files
      --no-eager-powershell-resolution
          Disable background PowerShell prompt resolution on Windows
      --no-experimental
          Disable experimental features
      --no-mouse
          Disable mouse support in alt screen mode
      --output-format <format>
          Output format: 'text' (default) or 'json' (JSONL, one JSON
          object per line) [possible values: text, json]
      --plan
          Start in plan mode (combine with --mode autopilot to
          auto-approve the plan and implement it autonomously)
      --plugin-dir <directory>
          Load a plugin from a local directory (can be used multiple
          times). A relative path resolves against the session working
          directory (the --resume/--worktree/-C directory), whatever
          order the options appear in
  -p, --prompt <text>
          Execute a prompt in non-interactive mode (exits after
          completion)
      --reasoning-effort <level>
          Set the reasoning effort level; supported levels depend on the model [possible values: none, minimal, low, medium, high, xhigh, max]
  -r, --resume [<value>]
          Resume from a previous session (optionally specify existing
          session ID, task ID, ID prefix, or name; name matching is
          exact, case-insensitive)
      --sandbox
          Run this session's shell commands inside the OS-level
          sandbox for this run only (does not change your saved
          sandbox setting)
      --screen-reader
          Enable screen reader optimizations
      --secret-env-vars [<vars>...]
          Environment variable names to remove from shell and MCP
          server environments. Their values are also masked in some
          output, such as --output-format json, but a value that
          reaches a tool result another way still goes to the model
          and is saved in the session history
          (e.g., --secret-env-vars=MY_KEY,OTHER_KEY)
      --session-id <id>
          Resume an existing session or task by ID, or set the UUID
          for a new session
      --share [<path>]
          Share session to markdown file after completion in
          non-interactive mode (default: ./copilot-session-<id>.md)
      --share-gist
          Share session to a secret GitHub gist after completion in
          non-interactive mode
  -s, --silent
          Output only the agent response (no stats), useful for
          scripting with -p
      --stream <mode>
          Enable or disable streaming mode [possible values: on, off]
      --sync-session[=<on|off>]
          Enable or disable read-only account history sync for this
          run only (omitted: use configured/default behavior).
          Without a value, enables sync; does not enable incoming control. [possible values: on, off]
      --trust-folder
          Trust the resolved working directory's configuration for
          one new prompt-mode session only (no saved trust or tool,
          path, or URL approvals)
      --usage-output-file <file>
          Write final usage statistics as JSON to the specified file
          when the session ends, also for -p and --silent runs: AI
          credits, premium requests, and input, output, cache and
          reasoning tokens per model and per agent (main and each
          subagent)
  -v, --version
          show version information
      --yolo
          Enable all permissions (equivalent to --allow-all-tools
          --allow-all-paths --allow-all-urls)

Help Topics:
  acp              Agent Client Protocol and foreground activity
  agents           Custom agents
  billing          AI credit usage
  commands         Interactive Mode Commands
  config           Configuration Settings
  environment      Environment Variables
  extensions       Extensions
  hooks            Hooks
  input            Input and Keys
  limits           Session Limits Controls
  logging          Logging
  lsp              Language Servers
  mcp              MCP Servers
  monitoring       Monitoring with OpenTelemetry
  network          Corporate proxies and certificates
  parallel-work    Working in Parallel
  permissions      Permissions
  providers        Models and providers (BYOK)
  providers-env    Provider environment variables (legacy)
  providers-local  Models you bring or run yourself
  sandbox          Command Sandboxing
  sessions         Sessions
  skills           Skills and custom slash commands
  timeline         Timeline and Tool Output

Examples:
  # Start interactive mode
  $ copilot

  # Start interactive mode and automatically execute a prompt
  $ copilot -i "Fix the bug in main.js"

  # Execute a prompt in non-interactive mode (exits after completion)
  $ copilot -p "Fix the bug in main.js" --allow-all-tools

  # Ask a decision model a yes/no question (POSIX shell; API opt-in required)
  $ COPILOT_CLI_ENABLED_FEATURE_FLAGS=DECISIONS_API copilot -p "Is this a bug report?" --decision boolean --output-format json

  # Classify input from stdin using a decision model (POSIX shell; API opt-in required)
  $ COPILOT_CLI_ENABLED_FEATURE_FLAGS=DECISIONS_API copilot -p "Classify this issue" --decision choice --choice bug --choice feature < issue.txt

  # Trust this checkout's configuration for one prompt-mode session only
  $ copilot --trust-folder -p "Summarize this project"

  # Enable all permissions with a single flag
  $ copilot -p "Fix the bug in main.js" --allow-all
  $ copilot -p "Fix the bug in main.js" --yolo

  # Start with a specific model
  $ copilot --model gpt-5.6-sol

  # Resume the most recent session
  $ copilot --continue

  # Resume a previous session using session picker
  $ copilot --resume

  # Resume a specific session by ID
  $ copilot --resume=<session-id>

  # Name a new session
  $ copilot --name="my feature"

  # Start a new session with a specific UUID
  $ copilot --session-id=0cb916db-26aa-40f2-86b5-1ba81b225fd2

  # Resume or attach to an existing session or task by ID
  $ copilot --session-id=<session-or-task-id>

  # Resume a session by name
  $ copilot --resume="my feature"

  # Resume a session by ID prefix (7+ hex chars)
  $ copilot --resume=0cb916d

  # Resume with auto-approval
  $ copilot --allow-all-tools --resume

  # Allow access to additional directory
  $ copilot --add-dir /home/user/projects

  # Allow multiple directories
  $ copilot --add-dir ~/workspace --add-dir /tmp

  # Disable path verification (allow access to any path)
  $ copilot --allow-all-paths

  # Allow all git commands except git push
  $ copilot --allow-tool='shell(git:*)' --deny-tool='shell(git push)'

  # Allow all file editing
  $ copilot --allow-tool='write'

  # Allow all but one specific tool from MCP server with name "MyMCP"
  $ copilot --deny-tool='MyMCP(denied_tool)' --allow-tool='MyMCP'

  # Allow GitHub API access (defaults to HTTPS)
  $ copilot --allow-url=github.com

  # Deny access to specific domain over HTTPS
  $ copilot --deny-url=https://malicious-site.com
  $ copilot --deny-url=malicious-site.com

  # Allow all URLs without confirmation
  $ copilot --allow-all-urls

  # Initialize Copilot instructions for a repository
  $ copilot init

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot app --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 144 B · stderr 0 B

````text
Usage: copilot app

Open the GitHub Copilot app in the current directory.

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot login --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 2888 B · stderr 0 B

````text
Usage: copilot login [OPTIONS]

Authenticate with Copilot via OAuth.

The default authentication mode on a local desktop is a web-based browser flow:
Copilot opens your browser to authorize and captures the result on a local
loopback callback. Known remote environments (including SSH, Codespaces, dev
containers, and CI) default to the OAuth device code flow instead, as does a
non-interactive Linux process with no display. Use --device-code or --web-flow
to force a specific mode.
After
completion, an authentication token will be stored securely in the system
credential store. If a credential store is not found or there is an issue using
it, the token will be stored in a plain text config file under ~/.copilot/.

Alternatively, use --with-token to pass a token on standard input. When standard
input is a terminal, Copilot prompts for the token without displaying it.

Copilot login will also use an authentication token found in environment
variables. This method is most suitable for "headless" use such as automation.
The following are checked in order of precedence: COPILOT_GITHUB_TOKEN,
GH_TOKEN,
GITHUB_TOKEN. See `copilot help environment` for more info.

Supported token types include fine-grained personal access tokens (v2 PATs) with
the "Copilot Requests" permission, OAuth tokens from the GitHub Copilot CLI app,
and OAuth tokens from the GitHub CLI (gh) app.

Classic personal access tokens (ghp_) are not supported.

Use --host to authenticate with a GitHub Enterprise Cloud instance that uses
data residency (e.g., https://example.ghe.com). Without --host, all login flows
use COPILOT_GH_HOST, then GH_HOST, then https://github.com.

Options:
      --device-code
          Authenticate using the OAuth device code flow (default in
          remote environments, CI, and non-interactive Linux with no display)

  -h, --help
          Print help (see a summary with '-h')

      --host <host>
          GitHub host URL (overrides COPILOT_GH_HOST and GH_HOST)

      --web-flow
          Authenticate using the browser (web) flow (default on local
          desktops)

      --with-token
          Read an authentication token from standard input

Examples:
  # Authenticate with github.com
  $ copilot login

  # Authenticate using the device code flow
  $ copilot login --device-code

  # Force the browser (web) flow on a remote terminal
  $ copilot login --web-flow

  # Authenticate by reading a token from a file
  $ copilot login --with-token < mytoken.txt

  # Authenticate with GitHub Enterprise Cloud (data residency)
  $ copilot login --host https://example.ghe.com

  # Authenticate using a fine-grained PAT from an environment variable
  $ COPILOT_GITHUB_TOKEN=github_pat_... copilot login

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot init --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 1277 B · stderr 0 B

````text
Usage: copilot init [OPTIONS]

Initialize Copilot instructions for this repository.

Analyzes your codebase using a restricted set of read-only tools and generates a
`.github/copilot-instructions.md` file with contextual guidance for Copilot,
including build and test commands, coding conventions, project structure, and
technology stack.

The generated instructions help Copilot understand your project's conventions so
it can produce more relevant code suggestions and follow your team's practices.

For more information, see:
https://docs.github.com/copilot/how-tos/configure-custom-instructions/add-repository-instructions

Options:
      --disable-client-telemetry
          Disable Copilot-owned GitHub and Entra telemetry
          (does not affect OpenTelemetry or server-side telemetry)

  -h, --help
          Print help (see a summary with '-h')

      --no-eager-powershell-resolution
          Disable background PowerShell prompt resolution on Windows

      --no-experimental
          Disable experimental features

Examples:
  # Initialize instructions in the current repository
  $ copilot init

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot config --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 2433 B · stderr 0 B

````text
Usage: copilot config [OPTIONS] [key] [value]

Read and change Copilot settings.

Give a key to print its value, or a key and value to set it. For a list setting,
the value is appended only if it is not already present. Reading a list prints
one item per line; reading a group prints JSON. An unset key exits with status 1.

Use --list to print key=value lines, or --list --json for machine-readable
output. Use --rm <key> to remove a setting, or --rm <key> <value> to remove one
item from a list. Removing an absent key or item succeeds without a change.

Values must match the setting's type: on/off or true/false for booleans, a number
for numeric settings, or an accepted choice for enums. Put -- before a value
that starts with -. Secret values are redacted from output.

Keys use dot notation, for example `footer.showQuota`. Commands use your user
settings file (settings.json in ~/.copilot, or in $COPILOT_HOME when set) by
default. Use --repo for the repository's .github/copilot/settings.json, or
--local for .github/copilot/settings.local.json. Those two files accept only
the settings a repository can override.

Run `copilot help config` for the available settings.

Arguments:
  [key]
          Setting key in dot notation

  [value]
          Value to set, append, or remove from a list with --rm

Options:
      --global
          Use your user settings file (the default)

  -h, --help
          Print help (see a summary with '-h')

      --json
          Output --list as JSON

      --list
          List settings as key=value lines

      --local
          Use the repository's
          .github/copilot/settings.local.json

      --repo
          Use the repository's .github/copilot/settings.json

      --rm
          Remove the key, or only the given item from a list

Examples:
  # Print a setting
  $ copilot config theme

  # Set a nested value
  $ copilot config footer.showQuota off

  # Append an item to a list
  $ copilot config allowedUrls github.com

  # Append an item that starts with a dash
  $ copilot config powershellFlags -- -NoProfile

  # Remove a key, or one list item
  $ copilot config --rm theme
  $ copilot config --rm allowedUrls github.com

  # List repository settings as JSON
  $ copilot config --repo --list --json

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot update --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 1722 B · stderr 0 B

````text
Usage: copilot update [channel]

Download the latest version.

Checks for a newer release and downloads it. The CLI supports two update
channels: "stable" and "prerelease". When you pass no channel and have not set
autoUpdatesChannel, a prerelease build stays on prerelease. Other builds use
stable, except staff with experimental mode enabled use prerelease.

By default, the CLI also checks for updates automatically on startup, and on
standalone-binary installations a downloaded version applies at your next
launch of the CLI, as long as auto-update is still enabled then.

Auto-update is disabled in CI environments (detected via CI, BUILD_NUMBER,
RUN_ID, or SYSTEM_COLLECTIONURI environment variables).

Use --no-auto-update or set COPILOT_AUTO_UPDATE=false to disable it manually.

To downgrade (roll back to an earlier release) or install a specific version,
run npm install -g @github/copilot@<version>, or download that release from
https://github.com/github/copilot-cli/releases. Then launch the CLI with
--no-auto-update or COPILOT_AUTO_UPDATE=false: otherwise a newer version
already in its package cache can run instead, and auto-update can download
the latest again.

Arguments:
  [channel]
          update channel
          
          [possible values: stable, prerelease]

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Check for and install updates
  $ copilot update

  # Update to the latest stable release
  $ copilot update stable

  # Update to the latest prerelease
  $ copilot update prerelease

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot version --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 609 B · stderr 0 B

````text
Usage: copilot version

Display version information and check for updates.

Shows the currently installed version and performs a network request to check
whether a newer release is available on your configured update channel.

If a newer version is found, displays a download link. Use `copilot update` to
download it.

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Show current version
  $ copilot version

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot workflow --help`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 228 B · stderr 0 B

````text
Usage: copilot workflow <COMMAND>

Run registered dynamic workflows directly without a parent agent turn.

Commands:
  run  Run a registered dynamic workflow

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot sessions --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 150 B · stderr 0 B

````text
Usage: copilot sessions <COMMAND>

Manage saved sessions

Commands:
  import  Import a semantic session from JSONL

Options:
  -h, --help  Print help
````

`$ copilot memories --help`

- Exit code: `0` · succeeded · duration 0.15 s · stdout 166 B · stderr 0 B

````text
Usage: copilot memories <COMMAND>

Manage memories

Commands:
  import  Import semantic memories through the native memory service

Options:
  -h, --help  Print help
````

`$ copilot plugin --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 941 B · stderr 0 B

````text
Usage: copilot plugin <COMMAND>

Manage plugins and plugin marketplaces.

Plugins extend Copilot CLI with additional skills, agents, hooks, MCP servers,
and LSP servers. They can be installed from plugin marketplaces, GitHub
repositories, repository subdirectories, or direct git URLs.

One marketplace is included by default:
  awesome-copilot   github/awesome-copilot

Use `copilot plugin marketplace browse <name>` to discover available plugins,
or install directly from any GitHub repository.

For more information, see:
https://docs.github.com/copilot/concepts/agents/copilot-cli/about-cli-plugins

Commands:
  install      Install a plugin
  uninstall    Uninstall a plugin
  update       Update a plugin
  list         List installed and --plugin-dir plugins
  enable       Enable a plugin
  disable      Disable a plugin
  marketplace  Manage plugin marketplaces

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot mcp --help`

- Exit code: `0` · succeeded · duration 0.23 s · stdout 803 B · stderr 0 B

````text
Usage: copilot mcp <COMMAND>

Manage MCP server configuration.

MCP (Model Context Protocol) servers extend Copilot with additional tools
and capabilities. Servers can be local (stdio) processes or remote (HTTP/SSE)
endpoints.

Configuration is loaded from multiple sources:
  User       ~/.copilot/mcp-config.json
  Workspace  .mcp.json or .github/mcp.json
  Plugin     Installed plugins with MCP servers

Use `copilot mcp list` to see all configured servers,
or `copilot mcp get <name>` for details about a specific server.

Commands:
  list     List configured MCP servers
  get      Show server details
  add      Add an MCP server
  remove   Remove an MCP server
  enable   Enable an MCP server
  disable  Disable an MCP server

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot skill --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 790 B · stderr 0 B

````text
Usage: copilot skill <COMMAND>

Manage skills available to Copilot.

Skills are reusable instructions (SKILL.md files) that extend Copilot with
specialized capabilities. They are discovered from several sources:
  Project   .github/skills/, .agents/skills/, or .claude/skills/
  Personal  ~/.copilot/skills/ or ~/.agents/skills/
  Plugin    Installed plugins that bundle skills
  Custom    Directories added with `copilot skill add <directory>`

Use `copilot skill add` to add a skill from a file, URL, or directory.

Commands:
  list     List available skills
  add      Add a skill from a file, URL, or directory
  remove   Remove a skill or custom skill directory
  enable   Enable a skill
  disable  Disable a skill

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot instruction --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 333 B · stderr 0 B

````text
Usage: copilot instruction <COMMAND>

Inspect the instruction sources a session would load.

Instructions come from your repository, the working directory, your
personal configuration, and installed plugins.

Commands:
  list  List discovered instruction sources

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot lsp --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 329 B · stderr 0 B

````text
Usage: copilot lsp <COMMAND>

Inspect the language servers configured for this CLI.

Starting, stopping, and reloading language servers needs a running
session; use the interactive `/lsp` command for those.

Commands:
  list  List configured language servers

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot sandbox --help`

- Exit code: `0` · succeeded · duration 0.23 s · stdout 346 B · stderr 0 B

````text
Usage: copilot sandbox <COMMAND>

Manage command sandboxing outside an interactive session.

Use `copilot help sandbox` for how sandboxing works, and the interactive
`/sandbox` command to change its settings.

Commands:
  ca  Manage the credential proxy certificate authority

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot completion --help`

- Exit code: `0` · succeeded · duration 0.15 s · stdout 1253 B · stderr 0 B

````text
Usage: copilot completion <shell>

Generate a shell completion script for the chosen shell.

The script is written to stdout. Source it (or write it to the
right location for your shell) to enable tab completion of
`copilot` subcommands and flags.

For `copilot config`, completion includes setting keys, boolean and enum
values, and files or directories for path-valued settings.

The generated script is self-contained — it does not call back
into the `copilot` binary at completion time, so it works
even if `copilot` is slow to start.

Arguments:
  <shell>
          Target shell
          
          [possible values: bash, zsh, fish]

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Bash (current session)
  $ source <(copilot completion bash)

  # Bash (persistent, Linux)
  $ copilot completion bash | sudo tee /etc/bash_completion.d/copilot

  # Zsh — write to a directory on your $fpath, then restart the shell
  $ copilot completion zsh > "${fpath[1]}/_copilot"

  # Fish
  $ copilot completion fish > ~/.config/fish/completions/copilot.fish

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot sandbox ca --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 1726 B · stderr 0 B

````text
Usage: copilot sandbox ca <COMMAND>

Manage the certificate authority that the credential-masking proxy uses.

Masked sandboxed commands already receive a certificate bundle through
SSL_CERT_FILE, NODE_EXTRA_CA_CERTS, REQUESTS_CA_BUNDLE, CURL_CA_BUNDLE, and
GIT_SSL_CAINFO, so most tools need no OS trust. Installing the authority into OS
trust is a compatibility fallback for clients that ignore those variables.

To add the authority to OS trust, run create and then trust. Run create as the
user who runs Copilot, not elevated or as SYSTEM or root: the authority is
stored in that user's Copilot home. trust asks for administrator approval on
Windows and for the login password on macOS.

For unattended Windows setup, run trust as SYSTEM or elevated instead, on the
certificate file that create printed. It then changes the machine store
without a prompt.

Commands:
  status  Show whether the OS trusts the certificate authority
  rotate  Replace the certificate authority
  remove  Remove the certificate authority from OS trust
  create  Create the certificate authority without trusting it
  trust   Add the certificate authority to OS trust

Options:
  -h, --help
          Print help (see a summary with '-h')

Exit status for `copilot sandbox ca status`:
  0  The certificate authority is trusted by the OS
  1  The status could not be read, or the command line is invalid
  3  The certificate authority is not trusted by the OS
  4  OS trust is not supported on this platform
  5  The certificate authority must be rotated first; the output says why

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin install --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 2511 B · stderr 0 B

````text
Usage: copilot plugin install [OPTIONS] [source]

Install a plugin from a marketplace or repository.

The source argument is parsed in the following order:
  https://...          Install from a git URL
  ./path or /path      Install a copy of a local plugin directory
  owner/repo           Install from a GitHub repository
  owner/repo:path      Install from a subdirectory within a repo
  plugin@marketplace   Install from a registered marketplace

For marketplace plugins, the marketplace must first be registered with
`copilot plugin marketplace add`.

Direct installs (owner/repo, a git URL or a local directory) are
deprecated: only plugin@marketplace installs will be supported in a future
release. To try a plugin you are developing without installing it, start
Copilot with --plugin-dir <directory>.

--from-github installs a verified Skill or plugin from GitHub using the
resource, revision and digests in the install command copied from
github.com. A Copilot App install link (ghapp://air/install?...) is also
accepted as the source. Either way, Copilot verifies the exact files, shows
them for review and asks you to confirm in the terminal before anything is
installed.

Arguments:
  [source]
          Plugin source (plugin@marketplace, owner/repo,
          owner/repo:path, URL, or local directory)

Options:
      --bundle-digest <sha256:digest>
          Bundle digest for --from-github

      --descriptor-digest <sha256:digest>
          Descriptor digest for --from-github

      --from-github <resource@revision>
          Install a verified Skill or plugin from GitHub by its
          resource and revision IDs

  -h, --help
          Print help (see a summary with '-h')

      --schema-version <version>
          Descriptor schema version for --from-github (default: 1.0.0)

Examples:
  # Install from a marketplace
  $ copilot plugin install arch@awesome-copilot

  # Install directly from a GitHub repository
  $ copilot plugin install owner/repo

  # Install from a repository subdirectory
  $ copilot plugin install owner/repo:plugins/my-plugin

  # Install from a git URL
  $ copilot plugin install https://github.com/owner/my-plugin.git

  # Install a verified Skill or plugin from GitHub
  $ copilot plugin install --from-github 45862@3 \
      --descriptor-digest sha256:<64 hex> --bundle-digest sha256:<64 hex>

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin uninstall --help`

- Exit code: `0` · succeeded · duration 0.15 s · stdout 627 B · stderr 0 B

````text
Usage: copilot plugin uninstall <name>

Uninstall a plugin.

Removes a previously installed plugin and its associated skills.

Arguments:
  <name>
          Plugin name (plugin-name or plugin-name@marketplace-name)

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Uninstall a marketplace plugin
  $ copilot plugin uninstall arch@awesome-copilot

  # Uninstall a directly installed plugin
  $ copilot plugin uninstall my-plugin

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin update --help`

- Exit code: `0` · succeeded · duration 0.15 s · stdout 818 B · stderr 0 B

````text
Usage: copilot plugin update [OPTIONS] [name]

Update a plugin to the latest version, or update all installed plugins.

Fetches and installs the latest version of previously installed plugins.

Arguments:
  [name]
          Plugin name (plugin-name@marketplace-name); omit when using
          --all

Options:
      --all
          Update all installed plugins

  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Update a marketplace plugin
  $ copilot plugin update arch@awesome-copilot

  # Update a directly installed plugin
  $ copilot plugin update my-plugin

  # Update all installed plugins
  $ copilot plugin update --all

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin list --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 778 B · stderr 0 B

````text
Usage: copilot plugin list [OPTIONS]

List installed plugins.

Shows all plugins currently installed, their versions, and status.
Plugins mounted via the global --plugin-dir option are also listed,
under a separate "External Plugins (via --plugin-dir)" section.

Options:
  -h, --help
          Print help (see a summary with '-h')

      --json
          Output as JSON

Examples:
  # List all installed plugins
  $ copilot plugin list

  # Also include plugins loaded via the global --plugin-dir option
  $ copilot --plugin-dir ./my-plugin plugin list

  # Machine-readable output
  $ copilot plugin list --json

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin enable --help`

- Exit code: `0` · succeeded · duration 0.13 s · stdout 734 B · stderr 0 B

````text
Usage: copilot plugin enable <name>

Enable an installed plugin by name.

Accepts a bare `name`, a marketplace-qualified `name@marketplace`,
or a direct-install source id. The change is persisted to your
configuration and applies to future sessions.

Arguments:
  <name>
          Plugin name, name@marketplace, or direct-install source id

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Enable a marketplace plugin
  $ copilot plugin enable arch@awesome-copilot

  # Enable a plugin by bare name
  $ copilot plugin enable my-plugin

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin disable --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 740 B · stderr 0 B

````text
Usage: copilot plugin disable <name>

Disable an installed plugin by name.

Accepts a bare `name`, a marketplace-qualified `name@marketplace`,
or a direct-install source id. The change is persisted to your
configuration and applies to future sessions.

Arguments:
  <name>
          Plugin name, name@marketplace, or direct-install source id

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Disable a marketplace plugin
  $ copilot plugin disable arch@awesome-copilot

  # Disable a plugin by bare name
  $ copilot plugin disable my-plugin

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin marketplace --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 731 B · stderr 0 B

````text
Usage: copilot plugin marketplace <COMMAND>

Manage plugin marketplaces.

Marketplaces are GitHub repositories containing a `marketplace.json` file that
indexes available plugins. Add a marketplace to browse and install its plugins.

One marketplace is included by default and does not need to be added:
  awesome-copilot   github/awesome-copilot

For more information, see:
https://docs.github.com/copilot/how-tos/copilot-cli/customize-copilot/plugins-marketplace

Commands:
  add     Add a marketplace
  remove  Remove a marketplace
  list    List registered marketplaces
  browse  Browse plugins in a marketplace
  update  Update marketplace plugin catalogs

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot mcp list --help`

- Exit code: `0` · succeeded · duration 0.18 s · stdout 570 B · stderr 0 B

````text
Usage: copilot mcp list [OPTIONS]

List all configured MCP servers from all sources.

Shows servers grouped by source (User, Workspace, Plugin, Builtin).
Use `--json` for machine-readable output.

Options:
  -h, --help
          Print help (see a summary with '-h')

      --json
          Output as JSON

Examples:
  # List all servers
  $ copilot mcp list

  # Output as JSON
  $ copilot mcp list --json

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot mcp get --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 837 B · stderr 0 B

````text
Usage: copilot mcp get [OPTIONS] <name>

Show details for a specific MCP server.

Displays the full configuration including type, command/URL,
environment variables, headers, tools, and source information.

Arguments:
  <name>
          Server name

Options:
  -h, --help
          Print help (see a summary with '-h')

      --json
          Output as JSON

      --show-secrets
          Show full environment variable and header values (masked by
          default)

Examples:
  # Show server details
  $ copilot mcp get github

  # Show server details with secrets visible
  $ copilot mcp get github --show-secrets

  # Output as JSON
  $ copilot mcp get github --json

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot mcp add --help`

- Exit code: `0` · succeeded · duration 0.27 s · stdout 2093 B · stderr 0 B

````text
Usage: copilot mcp add [OPTIONS] <name> [url-or-command-and-args]...

Add a new MCP server to the user configuration.

For local (stdio) servers, provide the command after `--`:
  copilot mcp add <name> -- <command> [args...]

For remote (HTTP/SSE) servers, provide the URL:
  copilot mcp add --transport http <name> <url>

Environment variables and headers can be repeated:
  --env KEY=VALUE --env KEY2=VALUE2
  --header "Authorization: Bearer token" --header "X-Custom: val"

Arguments:
  <name>
          Server name

  [url-or-command-and-args]...
          URL for remote servers, or command and args for local
          servers (after --)

Options:
      --env <env>
          Environment variable (KEY=VALUE, can be repeated)

      --header <header>
          HTTP header for remote servers, can be repeated

  -h, --help
          Print help (see a summary with '-h')

      --json
          Output added config as JSON

      --show-secrets
          Show full environment variable and header values in output,
          masked by default

      --timeout <ms>
          Timeout in milliseconds (1-4294967295)

      --tools <tools>
          Tool filter: "*" for all, comma-separated list, or "" for
          none
          
          [default: *]

      --transport <transport>
          Server transport
          
          [default: stdio]
          [possible values: stdio, http, sse]

Examples:
  # Add a local stdio server:
  $ copilot mcp add context7 -- npx -y @upstash/context7-mcp

  # Add a local server with environment variables:
  $ copilot mcp add github --env GITHUB_PERSONAL_ACCESS_TOKEN=ghp_xxx -- npx -y @modelcontextprotocol/server-github

  # Add a remote HTTP server:
  $ copilot mcp add --transport http notion https://mcp.notion.com/mcp

  # Add a remote server with auth header:
  $ copilot mcp add --transport http --header "Authorization: Bearer rk_live_xxx" stripe https://mcp.stripe.com

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot mcp remove --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 613 B · stderr 0 B

````text
Usage: copilot mcp remove <name>

Remove an MCP server from the user configuration.

Only servers in the user configuration (~/.copilot/mcp-config.json)
can be removed. Workspace servers must be removed from their
respective config files. Plugin servers must be uninstalled.

Arguments:
  <name>
          Server name

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Remove a server
  $ copilot mcp remove github

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot mcp enable --help`

- Exit code: `0` · succeeded · duration 0.35 s · stdout 495 B · stderr 0 B

````text
Usage: copilot mcp enable <name>

Enable a configured MCP server by name.

The change is persisted to your configuration and applies to future
sessions.

Arguments:
  <name>
          MCP server name

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Enable a server
  $ copilot mcp enable github

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot mcp disable --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 499 B · stderr 0 B

````text
Usage: copilot mcp disable <name>

Disable a configured MCP server by name.

The change is persisted to your configuration and applies to future
sessions.

Arguments:
  <name>
          MCP server name

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Disable a server
  $ copilot mcp disable github

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot skill list --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 502 B · stderr 0 B

````text
Usage: copilot skill list [OPTIONS]

List all available skills grouped by source.

Use `--json` for machine-readable output.

Options:
  -h, --help
          Print help (see a summary with '-h')

      --json
          Output as JSON

Examples:
  # List all skills
  $ copilot skill list

  # Output as JSON
  $ copilot skill list --json

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot skill add --help`

- Exit code: `0` · succeeded · duration 0.29 s · stdout 1383 B · stderr 0 B

````text
Usage: copilot skill add [OPTIONS] <source>

Add a skill from a file, URL, or directory.

  <directory>   Register a directory of skills (added to your settings)
  <file>        Create a skill from a local SKILL.md file
  <url>         Create a skill from a single SKILL.md file fetched over HTTPS

For file and URL sources, the skill is materialized into your personal skills
directory (~/.copilot/skills/<name>/SKILL.md), or the project's .github/skills
directory when --project is passed. The skill name comes from the SKILL.md
frontmatter `name` field, falling back to a name inferred from the file or URL.

Arguments:
  <source>
          Skill source (file path, URL, or directory)

Options:
  -h, --help
          Print help (see a summary with '-h')

      --project
          Install the skill into the project's .github/skills
          directory

Examples:
  # Add a directory of skills
  $ copilot skill add ~/my-custom-skills

  # Add a skill from a local file
  $ copilot skill add ./my-skill/SKILL.md

  # Add a skill to the current project
  $ copilot skill add --project ./my-skill/SKILL.md

  # Add a skill from a URL (single SKILL.md file)
  $ copilot skill add https://example.com/my-skill/SKILL.md

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot skill remove --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 1014 B · stderr 0 B

````text
Usage: copilot skill remove <name-or-directory>

Remove a skill or a custom skill directory.

Pass a custom directory previously added with `copilot skill add` to unregister
it, or pass the name of a skill to delete it from your personal skills directory
(~/.copilot/skills/ or ~/.agents/skills/) or from a project skills directory
(.github/skills/, .agents/skills/ or .claude/skills/ in the current directory or
a parent up to the repository root).

Skills provided by a plugin or the builtin set cannot be removed this way.

Arguments:
  <name-or-directory>
          Skill name or custom skill directory

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Remove a custom skill directory
  $ copilot skill remove ~/my-custom-skills

  # Delete a personal or project skill by name
  $ copilot skill remove my-skill

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot skill enable --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 479 B · stderr 0 B

````text
Usage: copilot skill enable <name>

Enable a skill by name.

The change is persisted to your configuration and applies to future
sessions.

Arguments:
  <name>
          Skill name

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Enable a skill
  $ copilot skill enable my-skill

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot skill disable --help`

- Exit code: `0` · succeeded · duration 0.29 s · stdout 483 B · stderr 0 B

````text
Usage: copilot skill disable <name>

Disable a skill by name.

The change is persisted to your configuration and applies to future
sessions.

Arguments:
  <name>
          Skill name

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Disable a skill
  $ copilot skill disable my-skill

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot workflow run --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 1543 B · stderr 0 B

````text
Usage: copilot workflow run [OPTIONS] <name>

Run a registered dynamic workflow directly without a parent agent turn.

Workflows are registered by extensions, so this needs experimental mode
(copilot --experimental workflow run <name>, saved for later runs) and an
extension mode other than disabled (/extensions mode). A run also needs
usage-based billing, a Microsoft 365 account, or a custom model provider
(BYOK) while signed out of GitHub.

Workflow arguments may be inline JSON or a path prefixed with @. Progress is
written before the final result unless --silent is set.

Arguments:
  <name>
          Registered dynamic workflow name

Options:
      --args <json|@path>
          Workflow arguments as inline JSON or an @-prefixed JSON file

  -h, --help
          Print help (see a summary with '-h')

      --output-format <format>
          Output format: 'text' (default) or 'json' (JSONL)
          
          [possible values: text, json]

      --result-file <path>
          Write only the workflow result to this JSON file

  -s, --silent
          Suppress workflow progress output

Examples:
  # Run a workflow without arguments
  $ copilot workflow run summarize

  # Pass inline JSON arguments
  $ copilot workflow run phased --args '{"tag":"demo"}'

  # Read arguments from a JSON file and write the result to another file
  $ copilot workflow run phased --args @input.json --result-file result.json

  # Emit one machine-readable result
  $ copilot workflow run echo --args '{"value":42}' --silent --output-format json
````

`$ copilot sessions import --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 499 B · stderr 0 B

````text
Usage: copilot sessions import [OPTIONS] <transcript.jsonl>

Import a semantic session from JSONL

Arguments:
  <transcript.jsonl>  Semantic session JSONL file

Options:
      --dry-run                   Validate without writing a session
  -h, --help                      Print help
      --name <name>               Override the imported session name
      --output <format>           Output format [possible values: json]
      --working-directory <path>  Override the imported working directory
````

`$ copilot memories import --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 467 B · stderr 0 B

````text
Usage: copilot memories import [OPTIONS] <memories.jsonl>

Import semantic memories through the native memory service

Arguments:
  <memories.jsonl>  Semantic memory JSONL file

Options:
      --dry-run                 Validate without submitting memories
  -h, --help                    Print help
      --on-conflict <behavior>  Conflict behavior [default: error] [possible values: skip, error]
      --output <format>         Output format [possible values: json]
````

`$ copilot instruction list --help`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 652 B · stderr 0 B

````text
Usage: copilot instruction list [OPTIONS]

List every instruction source discovered for this repository.

Sources are grouped by where they come from. Host-projected
instructions are excluded: this lists what THIS process would load.

Options:
  -h, --help
          Print help (see a summary with '-h')

      --json
          Output as JSON

Examples:
  # List discovered instruction sources
  $ copilot instruction list

  # Machine-readable output
  $ copilot instruction list --json

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot lsp list --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 590 B · stderr 0 B

````text
Usage: copilot lsp list [OPTIONS]

List every configured language server.

Shows the file extensions each server handles and, when the server
came from a plugin, which plugin contributed it.

Options:
  -h, --help
          Print help (see a summary with '-h')

      --json
          Output as JSON

Examples:
  # List configured language servers
  $ copilot lsp list

  # Machine-readable output
  $ copilot lsp list --json

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot sandbox ca status --help`

- Exit code: `0` · succeeded · duration 0.68 s · stdout 503 B · stderr 0 B

````text
Usage: copilot sandbox ca status

Show whether the OS trusts the certificate authority.

Exits 0 when it is trusted, 3 when it is not, 4 when this platform has no OS
trust integration, 5 when it must be rotated first (to cover a new credential
host, to replace an older, less restricted root, or because trust would
refuse it), and 1 when the status could not be read. It
changes nothing, so it is safe to run as a compliance check.

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot sandbox ca rotate --help`

- Exit code: `0` · succeeded · duration 0.35 s · stdout 325 B · stderr 0 B

````text
Usage: copilot sandbox ca rotate

Replace the certificate authority with a new one constrained to the
currently configured credential hosts.

A trusted authority stays trusted; an untrusted one stays untrusted. Restart
running sandboxed tools afterwards.

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot sandbox ca remove --help`

- Exit code: `0` · succeeded · duration 0.27 s · stdout 292 B · stderr 0 B

````text
Usage: copilot sandbox ca remove

Remove the certificate authority from OS trust.

The stored authority is kept, so the per-process certificate bundle keeps
working and a later `copilot sandbox ca trust` needs no new key.

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot sandbox ca create --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 352 B · stderr 0 B

````text
Usage: copilot sandbox ca create

Create the certificate authority if none exists, without changing OS trust,
and print the path of its public certificate.

An existing authority is kept, so this is safe to run repeatedly. Then run
`copilot sandbox ca trust` to add it to OS trust.

Options:
  -h, --help
          Print help (see a summary with '-h')
````

`$ copilot sandbox ca trust --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 1562 B · stderr 0 B

````text
Usage: copilot sandbox ca trust [OPTIONS] [certificate]

Add a certificate authority that `copilot sandbox ca create` wrote to OS
trust. Without a file, trusts your own.

It trusts the file only when it is a Copilot certificate authority whose name
constraints permit nothing beyond github.com, api.github.com,
uploads.github.com, your saved credential hosts, and the hosts given with
--allow-host.

On Windows it adds the file to the machine root store: without a prompt when
run elevated or as SYSTEM, otherwise after administrator approval. On macOS
it adds the file to your login Keychain and asks for your login password.

When SYSTEM trusts another user's file, run it from a Copilot installation
that standard users cannot modify.

Arguments:
  [certificate]
          Certificate file that `copilot sandbox ca create` printed
          (default: your own)

Options:
      --allow-host <host>
          Also allow a host the certificate may be constrained to (can
          be used multiple times)

  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Trust your own certificate authority
  $ copilot sandbox ca trust

  # Trust a user's certificate authority from a SYSTEM script
  $ copilot sandbox ca trust C:\Users\octocat\.copilot\credential-proxy-ca\ca.pem

  # Also allow a masked credential host
  $ copilot sandbox ca trust ca.pem --allow-host api.example.com

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin marketplace add --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 785 B · stderr 0 B

````text
Usage: copilot plugin marketplace add <source>

Add a marketplace.

Registers a new marketplace source so its plugins can be discovered and
installed.

Arguments:
  <source>
          Marketplace source (owner/repo for GitHub, URL, or local
          path)

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Add a marketplace from a GitHub repository
  $ copilot plugin marketplace add github/copilot-plugins

  # Add a marketplace from a URL
  $ copilot plugin marketplace add https://example.com/marketplace.git
  $ copilot plugin marketplace add ssh://git@example.com/marketplace.git

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin marketplace remove --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 772 B · stderr 0 B

````text
Usage: copilot plugin marketplace remove [OPTIONS] <name>

Remove a marketplace.

Unregisters a marketplace. If plugins from this marketplace are installed, use
--force to remove the marketplace and uninstall its plugins.

Arguments:
  <name>
          Marketplace name

Options:
  -f, --force
          Force removal even if plugins are installed

  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Remove a marketplace
  $ copilot plugin marketplace remove my-marketplace

  # Force removal even if plugins are installed
  $ copilot plugin marketplace remove my-marketplace --force

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin marketplace list --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 620 B · stderr 0 B

````text
Usage: copilot plugin marketplace list [OPTIONS]

List registered marketplaces.

Shows all marketplaces currently registered, including the default marketplaces
included with GitHub Copilot.

Options:
  -h, --help
          Print help (see a summary with '-h')

      --json
          Output as JSON

Examples:
  # List all registered marketplaces
  $ copilot plugin marketplace list

  # Machine-readable output
  $ copilot plugin marketplace list --json

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin marketplace browse --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 693 B · stderr 0 B

````text
Usage: copilot plugin marketplace browse [OPTIONS] <name>

Browse plugins in a marketplace.

Lists all available plugins in the specified marketplace along with their
descriptions.

Arguments:
  <name>
          Marketplace name

Options:
  -h, --help
          Print help (see a summary with '-h')

      --json
          Output as JSON

Examples:
  # Browse plugins in a marketplace
  $ copilot plugin marketplace browse awesome-copilot

  # Machine-readable output
  $ copilot plugin marketplace browse awesome-copilot --json

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot plugin marketplace update --help`

- Exit code: `0` · succeeded · duration 0.25 s · stdout 672 B · stderr 0 B

````text
Usage: copilot plugin marketplace update [name]

Update marketplace plugin catalogs.

Re-fetches the plugin catalog for the specified marketplace, or for all
registered marketplaces if no name is given.

Arguments:
  [name]
          Marketplace name (omit to update all)

Options:
  -h, --help
          Print help (see a summary with '-h')

Examples:
  # Update all marketplaces
  $ copilot plugin marketplace update

  # Update a specific marketplace
  $ copilot plugin marketplace update awesome-copilot

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot help`

- Exit code: `0` · succeeded · duration 0.6 s · stdout 17308 B · stderr 0 B

````text
Usage: copilot [OPTIONS] [COMMAND]

GitHub Copilot CLI - An AI-powered coding assistant.

Start an interactive session to chat with Copilot, or use -p/--prompt for
non-interactive scripting. Copilot can edit files, run shell commands, search
your codebase, and more — all with configurable permissions.

Run `copilot <command> --help` for details on any subcommand.

Commands:
  app          Open the GitHub Copilot app
  login        Authenticate with Copilot
  help         Display help information
  init         Initialize Copilot instructions
  config       Manage configuration settings
  update       Download the latest version
  version      Display version information
  workflow     Run dynamic workflows
  sessions     Manage saved sessions
  memories     Manage memories
  plugin       Manage plugins
  mcp          Manage MCP servers
  skill        Manage skills
  instruction  Inspect instruction sources
  lsp          Inspect language server configuration
  sandbox      Manage command sandboxing
  completion   Generate a shell completion script

Options:
      --acp
          Start as Agent Client Protocol server
      --add-dir <directory>
          Allow file access to a directory and load its .github/skills
          and .github/agents as trusted configuration (can be used
          multiple times). A relative path resolves against the
          session working directory (the --resume/--worktree/-C
          directory), whatever order the options appear in
      --add-github-mcp-tool <tool>
          Add a tool to enable for the GitHub MCP server instead of
          the default CLI subset (can be used multiple times). Use "*"
          for all tools.
      --add-github-mcp-toolset <toolset>
          Add a toolset to enable for the GitHub MCP server in addition
          to the default CLI subset (can be used multiple times). Use
          "default" for the server's default toolsets or "all" for all
          toolsets.
      --additional-mcp-config <json>
          Additional MCP servers configuration as JSON string or file
          path (prefix with @) (can be used multiple times; augments
          config from ~/.copilot/mcp-config.json for this session). A
          relative @ path resolves against the session working
          directory (the --resume/--worktree/-C directory) and a
          leading ~/ expands to your home directory
      --agent <agent>
          Specify a custom agent to use
      --allow-all
          Enable all permissions (equivalent to --allow-all-tools
          --allow-all-paths --allow-all-urls)
      --allow-all-mcp-server-instructions
          Include initialization instructions from all MCP servers in
          the system prompt instead of only allowlisted servers
      --allow-all-paths
          Disable file path verification and allow access to any path
      --allow-all-tools
          Allow all tools to run automatically without confirmation.
          Non-interactive mode cannot ask, so it denies tool requests
          that no allow rule (or `--assisted-approval`) approves.
          Run `copilot help environment` for what COPILOT_ALLOW_ALL
          accepts and what exact "true" grants [env: COPILOT_ALLOW_ALL=]
      --allow-all-urls
          Allow access to all URLs without confirmation
      --allow-tool [<tools>...]
          Tools the CLI has permission to use; will not prompt for
          permission. Takes rules like 'shell(npm:*)' for every npm
          command or 'write' for all file edits. Rules last for this
          run. Run `copilot help permissions` for the rule syntax
      --allow-url [<urls>...]
          Allow access to specific URLs or domains
      --assisted-approval
          Review tool permission requests with the assisted-approval
          safety judge instead of approving them outright. The judge
          is probabilistic and not a security boundary. Equivalent
          to the `assisted` mode of /permissions. Takes precedence
          over --allow-all-tools when the judge engages. Ignored, with
          a warning, when managed policy blocks it.
          (env: COPILOT_ASSISTED_APPROVAL)
      --attachment <path>
          Attach a file (image or native document) to the initial
          prompt; only valid in non-interactive mode (can be used
          multiple times)
      --auto-tier <preference>
          Set the Auto routing profile by its exact advertised ID
          (validated against the available catalog)
      --autopilot
          Start in autopilot mode
      --available-tools [<tools>...]
          Only these tools will be available to the model
      --banner
          Show the startup banner
      --bash-env [<value>]
          Enable BASH_ENV support for bash shells (on|off)
      --blind
          Blind model evaluation: hide model identity and usage details
          for this launch (requires --model). Disables the Sessions sidebar.
  -C <directory>
          Change working directory before doing anything else
      --choice <value>
          Allowed answer for --decision choice (repeat at least twice)
      --connect [<sessionId>]
          Connect directly to a remote session (optionally specify
          session ID or task ID)
      --context <tier>
          Set the context window tier (overrides persisted setting) [possible values: default, long_context]
      --continue
          Resume the most recent session
      --decision <kind>
          Use one-shot decision inference instead of the agent loop
          (requires -p/--prompt and DECISIONS_API opt-in via
          COPILOT_CLI_ENABLED_FEATURE_FLAGS; piped stdin is context).
          Refusals exit with a nonzero status. [possible values: boolean, choice]
      --deny-tool [<tools>...]
          Tools the CLI does not have permission to use; will not
          prompt for permission. Takes rules like 'shell(git push)'
          or 'write(.env)'. Deny rules win over every allow, even
          --allow-all and --yolo. Run `copilot help permissions`
          for the rule syntax
      --deny-url [<urls>...]
          Deny access to specific URLs or domains, takes precedence
          over --allow-url
      --disable-builtin-mcps
          Disable all built-in MCP servers (currently:
          github-mcp-server, githubiq)
      --disable-client-telemetry
          Disable Copilot-owned GitHub and Entra telemetry
          (does not affect OpenTelemetry or server-side telemetry)
      --disable-mcp-server <server-name>
          Disable an MCP server by name (case-insensitive; exact matches take precedence; repeatable)
      --disallow-temp-dir
          Prevent automatic access to the system temporary directory (and your /tmp files on macOS)
      --dynamic-retrieval <category=on|off>
          Enable or disable embeddings-based dynamic retrieval per
          category and persist the choice (category: skills).
          Repeatable, e.g. --dynamic-retrieval skills=off
      --enable-all-github-mcp-tools
          Enable all GitHub MCP server tools instead of the default
          CLI subset. Overrides --add-github-mcp-toolset and
          --add-github-mcp-tool options.
      --enable-mcp-server <server-name>
          Enable an MCP server disabled in settings for this run only;
          nothing is persisted (can be used multiple times)
      --enable-memory
          Enable memory in prompt mode (disabled by default)
      --excluded-tools [<tools>...]
          These tools will not be available to the model
      --experimental
          Enable experimental features
      --extension-preload <file>
          Load a trusted Node.js module into every extension process
          before the extension. Use an absolute .cjs or .mjs file path.
          Repeatable in load order. Granted read-only sandbox access.
      --extension-sdk-path <directory>
          Override the bundled @microsoft/copilot-sdk injected into
          extension subprocesses with a local `copilot-sdk/` folder.
          Invalid paths fall back to the bundled SDK.
      --fleet
          Run the prompt in fleet mode (parallel subagent
          orchestration); combine with -i, -p, or piped stdin
  -h, --help
          Print help
  -i, --interactive <prompt>
          Start interactive mode and automatically execute this prompt
      --log-dir <directory>
          Set log file directory (default: ~/.copilot/logs/)
      --log-level <level>
          Set the log level [possible values: none, error, warning, info, debug, all, default]
      --max-ai-credits <credits>
          Set max AI credits for this session
      --max-autopilot-continues <count>
          Maximum number of continuation messages in autopilot mode [default: 5]
      --mcp-github-auth <server=origin>
          Send the signed-in GitHub account credential only to this
          explicit --additional-mcp-config server and approved origin.
          HTTPS is required except for literal loopback HTTP. Never
          put a token in this argument. Can be used multiple times.
      --mode <mode>
          Set the initial agent mode [possible values: interactive, plan, autopilot]
      --model <model>
          Set the AI model to use (use 'auto' to let Copilot pick
          automatically)
      --mouse [<value>]
          Enable mouse support in alt screen mode (on|off)
  -n, --name <name>
          Set a name for the new session
      --no-ask-user
          Disable the ask_user tool (the agent can still ask in its
          replies, but not through the question form)
      --no-auto-update
          Disable downloading CLI updates automatically. Copilot then
          runs the version bundled in the executable you launched
          rather than a newer previously downloaded one
      --no-bash-env
          Disable BASH_ENV support for bash shells
      --no-color
          Disable all color output
      --no-custom-instructions
          Disable loading of custom instructions from AGENTS.md and
          related files
      --no-eager-powershell-resolution
          Disable background PowerShell prompt resolution on Windows
      --no-experimental
          Disable experimental features
      --no-mouse
          Disable mouse support in alt screen mode
      --output-format <format>
          Output format: 'text' (default) or 'json' (JSONL, one JSON
          object per line) [possible values: text, json]
      --plan
          Start in plan mode (combine with --mode autopilot to
          auto-approve the plan and implement it autonomously)
      --plugin-dir <directory>
          Load a plugin from a local directory (can be used multiple
          times). A relative path resolves against the session working
          directory (the --resume/--worktree/-C directory), whatever
          order the options appear in
  -p, --prompt <text>
          Execute a prompt in non-interactive mode (exits after
          completion)
      --reasoning-effort <level>
          Set the reasoning effort level; supported levels depend on the model [possible values: none, minimal, low, medium, high, xhigh, max]
  -r, --resume [<value>]
          Resume from a previous session (optionally specify existing
          session ID, task ID, ID prefix, or name; name matching is
          exact, case-insensitive)
      --sandbox
          Run this session's shell commands inside the OS-level
          sandbox for this run only (does not change your saved
          sandbox setting)
      --screen-reader
          Enable screen reader optimizations
      --secret-env-vars [<vars>...]
          Environment variable names to remove from shell and MCP
          server environments. Their values are also masked in some
          output, such as --output-format json, but a value that
          reaches a tool result another way still goes to the model
          and is saved in the session history
          (e.g., --secret-env-vars=MY_KEY,OTHER_KEY)
      --session-id <id>
          Resume an existing session or task by ID, or set the UUID
          for a new session
      --share [<path>]
          Share session to markdown file after completion in
          non-interactive mode (default: ./copilot-session-<id>.md)
      --share-gist
          Share session to a secret GitHub gist after completion in
          non-interactive mode
  -s, --silent
          Output only the agent response (no stats), useful for
          scripting with -p
      --stream <mode>
          Enable or disable streaming mode [possible values: on, off]
      --sync-session[=<on|off>]
          Enable or disable read-only account history sync for this
          run only (omitted: use configured/default behavior).
          Without a value, enables sync; does not enable incoming control. [possible values: on, off]
      --trust-folder
          Trust the resolved working directory's configuration for
          one new prompt-mode session only (no saved trust or tool,
          path, or URL approvals)
      --usage-output-file <file>
          Write final usage statistics as JSON to the specified file
          when the session ends, also for -p and --silent runs: AI
          credits, premium requests, and input, output, cache and
          reasoning tokens per model and per agent (main and each
          subagent)
  -v, --version
          show version information
      --yolo
          Enable all permissions (equivalent to --allow-all-tools
          --allow-all-paths --allow-all-urls)

Help Topics:
  acp              Agent Client Protocol and foreground activity
  agents           Custom agents
  billing          AI credit usage
  commands         Interactive Mode Commands
  config           Configuration Settings
  environment      Environment Variables
  extensions       Extensions
  hooks            Hooks
  input            Input and Keys
  limits           Session Limits Controls
  logging          Logging
  lsp              Language Servers
  mcp              MCP Servers
  monitoring       Monitoring with OpenTelemetry
  network          Corporate proxies and certificates
  parallel-work    Working in Parallel
  permissions      Permissions
  providers        Models and providers (BYOK)
  providers-env    Provider environment variables (legacy)
  providers-local  Models you bring or run yourself
  sandbox          Command Sandboxing
  sessions         Sessions
  skills           Skills and custom slash commands
  timeline         Timeline and Tool Output

Examples:
  # Start interactive mode
  $ copilot

  # Start interactive mode and automatically execute a prompt
  $ copilot -i "Fix the bug in main.js"

  # Execute a prompt in non-interactive mode (exits after completion)
  $ copilot -p "Fix the bug in main.js" --allow-all-tools

  # Ask a decision model a yes/no question (POSIX shell; API opt-in required)
  $ COPILOT_CLI_ENABLED_FEATURE_FLAGS=DECISIONS_API copilot -p "Is this a bug report?" --decision boolean --output-format json

  # Classify input from stdin using a decision model (POSIX shell; API opt-in required)
  $ COPILOT_CLI_ENABLED_FEATURE_FLAGS=DECISIONS_API copilot -p "Classify this issue" --decision choice --choice bug --choice feature < issue.txt

  # Trust this checkout's configuration for one prompt-mode session only
  $ copilot --trust-folder -p "Summarize this project"

  # Enable all permissions with a single flag
  $ copilot -p "Fix the bug in main.js" --allow-all
  $ copilot -p "Fix the bug in main.js" --yolo

  # Start with a specific model
  $ copilot --model gpt-5.6-sol

  # Resume the most recent session
  $ copilot --continue

  # Resume a previous session using session picker
  $ copilot --resume

  # Resume a specific session by ID
  $ copilot --resume=<session-id>

  # Name a new session
  $ copilot --name="my feature"

  # Start a new session with a specific UUID
  $ copilot --session-id=0cb916db-26aa-40f2-86b5-1ba81b225fd2

  # Resume or attach to an existing session or task by ID
  $ copilot --session-id=<session-or-task-id>

  # Resume a session by name
  $ copilot --resume="my feature"

  # Resume a session by ID prefix (7+ hex chars)
  $ copilot --resume=0cb916d

  # Resume with auto-approval
  $ copilot --allow-all-tools --resume

  # Allow access to additional directory
  $ copilot --add-dir /home/user/projects

  # Allow multiple directories
  $ copilot --add-dir ~/workspace --add-dir /tmp

  # Disable path verification (allow access to any path)
  $ copilot --allow-all-paths

  # Allow all git commands except git push
  $ copilot --allow-tool='shell(git:*)' --deny-tool='shell(git push)'

  # Allow all file editing
  $ copilot --allow-tool='write'

  # Allow all but one specific tool from MCP server with name "MyMCP"
  $ copilot --deny-tool='MyMCP(denied_tool)' --allow-tool='MyMCP'

  # Allow GitHub API access (defaults to HTTPS)
  $ copilot --allow-url=github.com

  # Deny access to specific domain over HTTPS
  $ copilot --deny-url=https://malicious-site.com
  $ copilot --deny-url=malicious-site.com

  # Allow all URLs without confirmation
  $ copilot --allow-all-urls

  # Initialize Copilot instructions for a repository
  $ copilot init

Learn More:
  Use `copilot <command> --help` for more information about a command.
  Read the documentation at https://docs.github.com/copilot/how-tos/copilot-cli
````

`$ copilot help permissions`

- Exit code: `0` · succeeded · duration 0.43 s · stdout 8236 B · stderr 0 B

````text
Permissions:

  Copilot asks before it runs shell commands, edits files, uses paths or URLs outside what is
  allowed, or calls MCP tools, unless a rule or mode already allows the request. Commands it
  recognizes as read-only run without asking.

Approval prompt:

  Yes                                      Allow this request once.
  Yes, and don't ask again for <command> in this repo (or in this directory)
                                           Saved for that repository or directory in
                                           ~/.copilot/permissions-config.json.
  Yes, and approve <command> for this session (including after resume)
                                           Offered instead when there is no location to save.
  No, and tell Copilot what to do differently
                                           Deny, optionally with instructions.

  URL prompts can approve a domain for the session or permanently; permanent approvals are added
  to `allowedUrls` in settings.json. A prompt for docs.example.com also offers to approve
  "https://*.example.com" and its subdomains, so other subdomains of the site stop asking
  (not for IP addresses or names like localhost). Session URL approvals are not saved to
  settings, but still apply when you resume that session. /reset-allowed-tools clears session
  approvals, turns off allow-all, and clears saved approvals for the current location.

Tool rules:

  To let Copilot run a command without asking, start it with --allow-tool, such as
  --allow-tool='shell(npm:*)' for every npm command; --deny-tool='shell(git push)' blocks one.
  These rules last for that run. To stop being asked in a repository, answer the approval prompt
  with "Yes, and don't ask again".

  --allow-tool and --deny-tool take a permission pattern of form kind(argument); the argument is
  optional. Deny rules win over every allow, including --allow-all-tools. --available-tools and
  --excluded-tools instead decide which tools the model can see at all.

    shell(command:*?)
        Matches a shell command; with no argument, every shell command. git, gh, npm, pnpm, yarn,
        cargo, go, pip, mvn, gradle, dotnet and similar tools are matched with their subcommand, as
        in "shell(git push)" or "shell(gh pr)". Only the first subcommand is part of the name, so
        "shell(gh pr)" covers "gh pr create --fill" and "shell(gh pr create)" does not.
        Warning: allowing "shell(gh pr)" also allows "gh pr merge" and "gh pr close" without a
        command approval prompt; shell rules cannot allow only "gh pr create".
        The :* suffix matches that command and anything after it: "shell(git:*)" matches
        "git push" but not "gitea". PowerShell commands match by the name as typed, e.g.
        "shell(Get-ChildItem)", which does not cover its aliases.

    write(path?)
        Matches tools that create and modify files. If the path is omitted, matches all such writes. A relative path
        matches by trailing path components, so "write(.env)" matches a file named ".env" in any directory, not only
        the one in the current working directory; use an absolute path such as "write(/path/to/.env)" or a path
        under your home directory such as "write(~/notes/todo.md)" to scope the rule to a single location.

        Paths also accept glob patterns: "*" and "?" match within one path segment and "**" matches across
        directories, so "write(reports/*/output.txt)" matches reports/a/output.txt and "write(reports/**)" matches
        every file under a reports directory. A pattern cannot exclude paths (there is no "!" negation); to exclude
        a path, add a --deny-tool rule for it. A backslash is read as a path separator, not an escape; to match a
        literal "*", "?" or "[", wrap it in brackets, as in "[*]".

        A rule with a path does not apply to shell commands. An unscoped "write" rule (for example
        --allow-tool='write') approves a shell command's redirection of output into a file, but not the command
        itself: a command that is not read-only, such as "touch marker > output.log", still needs its own shell
        rule, such as "shell(touch)", or --allow-all-tools.

    read(path?)
        Matches file-read requests from built-in tools. If the path is omitted, matches all such reads. Paths match
        the same way as write(path?), so "read(.env)" matches a file named ".env" in any directory.

    memory
        Matches requests to store a memory.

    <mcp-server-name>(tool-name?)
        One tool of an MCP server, or all of its tools, e.g. "MyMCP(my_tool)".

    url(domain-or-url?)
        URL access by the shell and web-fetch tools, e.g. "url(https://*.github.com)".

Paths and URLs:

  File access is limited to the working directory and the system temp directory. --add-dir (or
  /add-dir) adds a directory, --allow-all-paths removes the check, and --disallow-temp-dir drops the
  temp directory. On macOS, your own files under /tmp are allowed too, unless --disallow-temp-dir is
  set. --allow-url, --deny-url and `allowedUrls` are protocol-aware and default to
  https://, so https://example.com does not allow http://example.com. --allow-all-urls allows all.

Allow-all and autopilot:

  --allow-all and --yolo equal --allow-all-tools --allow-all-paths --allow-all-urls. In a session,
  /allow-all (or /permissions allow-all) turns it on and /permissions manual turns it off.
  Even in allow-all (yolo) mode, Copilot still prompts or denies in these cases:

    - --deny-tool rules still deny.
    - A command that asks to run outside the sandbox always prompts.
    - Organization rules (`permissions.deny`, `permissions.ask`, `permissions.allow`) still apply,
      and "ask" rules always prompt. They come only from organization policy, not your settings.json.
    - The effective managed `permissions.disableBypassPermissionsMode` is true.

  `sandbox.permissions.disableBypassPermissionsMode` overrides that source's default while
  sandboxing is enabled. A false override of a true default requires verified mandatory
  enforcement, forbidden bypass, and no permissive learning. It does not turn allow-all on.
  Only sandbox-mediated requests gain blanket approval; external tools and host capabilities
  keep separate authorization. Unavailable or incompatible required enforcement stops execution.

  In autopilot and -p runs, a tool permission request that would prompt is denied.
  Use --allow-all or --allow-tool rules for unattended work.

  When the agent would ask you a question in autopilot, Copilot answers for you that you are not
  available and will review the work later. The agent then makes its best guess and keeps going,
  or, if the request is genuinely ambiguous, ends the task with a summary of what is unclear. The
  timeline shows the question with "Making best guess".

  MCP input and consent requests that reach the interactive UI, including URL prompts, wait for
  your explicit answer without leaving Autopilot. Pre-approved MCP requests keep their existing
  approval policy. Background Autopilot sessions and -p runs still decline requests that need
  manual MCP input.

Passwords for sudo, ssh and git:

  Commands the agent runs have no terminal, so sudo, ssh or git over HTTPS fails when it asks for
  a password. Run such a command yourself in the interactive shell that a lone $ opens.

  With experimental mode on (/settings experimental on or --experimental), the interactive CLI
  shows the prompt instead: type the answer, masked as you type, and press Enter, or Esc to
  cancel. Only the program that asked gets it; the agent never sees it. Not in autopilot or for
  sandboxed commands; on Windows only git and ssh ask.

Folder trust:

  When you start in a folder that is not trusted, Copilot asks:
    Yes                                                  Trust it for this session.
    Yes, and remember this folder for future sessions    Add it to `trustedFolders` in config.json.
    No                                                   Exit.
  Subfolders of a trusted folder are trusted. A -p run in an untrusted folder skips its workspace
  MCP servers and repository hooks; --trust-folder trusts the folder for that run only.
````

`$ copilot help providers`

- Exit code: `0` · succeeded · duration 0.53 s · stdout 1683 B · stderr 0 B

````text
Models and providers:

  GitHub Copilot CLI works with models hosted by GitHub, custom models from
  your enterprise, and models you bring yourself. Using your own models is
  also known as bring your own key (BYOK).

  The goal is one experience wherever a model runs. You can use models from
  GitHub, your enterprise, or your own machine and switch between them
  without leaving Copilot CLI.

Find your models:

  Run /model to see every model you can use, then select one. Run /model again
  any time to switch. Your choice applies to the current session. To change
  the default for future sessions, use /config model.

  You can switch while the agent is working, too: the running turn finishes on
  the model it started with, and the new model is queued to apply after it.
  Effort changes apply on the next model request unless a model switch is
  queued. On Sonnet 5.5 and Haiku 5.5, cache-preserving changes wait for new
  user input rather than applying on tool results alone.

Models hosted by GitHub:

  These models need a Copilot subscription. Your organization or enterprise
  administrators may also limit which models you can use. GitHub doesn't
  charge for custom models from your enterprise or models you bring yourself.

More help:

  copilot help providers-local   Models you bring or run yourself
  copilot help providers-env     Environment variables (legacy)

Learn more:

  Add your own model to Copilot CLI:
    https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/use-byok-models
  Enable custom models for your enterprise:
    https://docs.github.com/en/copilot/how-tos/administer-copilot/manage-for-enterprise/enable-custom-models
````

`$ copilot help sessions`

- Exit code: `0` · succeeded · duration 0.59 s · stdout 5166 B · stderr 0 B

````text
Sessions:

  Every conversation is a session with an ID, saved as you work. /session id shows and copies the
  current ID, /session info its details, and /rename names it.

Starting and resuming:

  copilot --name <name>       Start a new session with a name.
  copilot --continue          Resume the most recent session, preferring one from the current
                              branch, repository or directory and skipping any session open
                              in another Copilot process.
  copilot --resume [value]    Resume by session ID, ID prefix, task ID or name (exact,
                              case-insensitive). With no value, open the session picker when
                              there is more than one session to choose from; otherwise resume
                              the only local session, or start a new one if there is none.
  /resume [value]             The same inside the CLI, but with no value it always opens the
                              picker; /continue is an alias.

  In the picker, / searches names, first messages, folders and ID prefixes, enter opens, s cycles
  the sort (relevance, last used, created, name), r refreshes, x deletes and esc cancels.
  Relevance groups sessions by this branch, repository, git root and directory. Unnamed sessions
  with no messages are not listed. Signed in, left/right switches between All, Local and Remote;
  Remote lists sessions in your GitHub account, such as ones synced from another machine. Choose
  Local to pull one's history into a new session here.

What carries over on resume:

  A resumed session keeps its conversation, model, agent mode and allow-all state. --model, --mode,
  --plan, --autopilot and --allow-all still apply when given; `defaultMode` and
  `defaultPermissionMode` only affect new sessions.

Where sessions are stored:

  Each local session is a directory, ~/.copilot/session-state/<session-id>/ (under $COPILOT_HOME
  when set), with its event log (events.jsonl), metadata (workspace.yaml), plan (plan.md), the
  database the agent's sql tool uses (session.db), checkpoints/ and files/. session-store.db indexes
  sessions for search. These files are not encrypted; --secret-env-vars keeps variables out of
  shells, but a value that reaches a tool result is saved in the history.

The session database (session.db):

  Each session has its own SQLite database file, session.db in its session folder, which the agent
  reads and writes with its sql tool. It keeps its to-do list there, in the todos and todo_deps
  tables, and can add tables of its own to track multi-step work. Other sessions do not see it.
  To see what is in it or to use it, ask the agent, for example "show the pending todos" or "track
  this work as todos"; /fleet works through the open ones.

New sessions, forks and rewind:

  /new starts a new session and keeps the current one running in the background; /clear closes it.
  /fork [name] copies the current session into a new one and switches to it. /new worktree and
  /fork worktree do the same in a new git worktree. /undo (or /rewind, or esc twice on an empty
  prompt) restores an earlier turn: "Conversation only" or "Conversation + files". Compaction saves
  a checkpoint; /session checkpoints [n] lists them or shows one.

Sync, sharing and remote control:

  When you are signed in and your account allows it, session history is synced read-only to your
  GitHub account. Set `remoteExport` to false to stop, or pass --sync-session=off (or =on) for one
  run. /share link makes a synced session visible to anyone who can read its repository;
  /share link off stops that. /share file [path] and /share html [path] export the transcript
  (default copilot-session-<id>.md or copilot-session-<id>.html), /share gist makes a secret gist,
  and -p runs take --share and --share-gist. /remote on lets you steer the session from GitHub on
  the web or mobile, /remote off disconnects and /remote show reports status. If remote control is
  not enabled, an organization administrator has to allow it.

Cleaning up and retention:

  Sessions are kept until you delete them; nothing expires them. These commands act on local
  sessions only, and never on the current session or one open in another process:
    /session cleanup                      Show storage used by other sessions, grouped by age.
    /session prune --older-than <days>    Delete older sessions; --dry-run previews and
                                          --include-named also deletes sessions you named.
    /session delete <id> --yes            Delete one session; without --yes it only previews.
    /session delete-all --yes             Delete all other sessions; without --yes it only previews.
  /session delete with no ID deletes the current session and starts a new one. For a synced
  session it asks "Delete local only" or "Delete local and synced data".

  Process logs clean up after themselves: in ~/.copilot/logs/ (or the --log-dir directory), logs
  older than 7 days, and all but the newest 50, are deleted automatically. "Files and
  directories" in copilot help config lists everything else kept under ~/.copilot.
````


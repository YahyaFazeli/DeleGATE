# Claude Code — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | Claude Code |
| Vendor | Anthropic |
| Executable name | `claude` |
| Installed version | `2.1.337` |
| Executable path | `/home/z/.npm-global/bin/claude` |
| Official website | https://claude.com/claude-code |
| Official documentation | https://code.claude.com/docs/en |
| Source repository | https://github.com/anthropics/claude-code |
| Package / distribution channel | npm: @anthropic-ai/claude-code@2.1.337 (registry.npmjs.org) |
| Runtime requirement | Node.js ≥ 22 (npm install route); standalone native binary shipped inside the npm tarball |
| Identity verification | `claude --version` → `2.1.337 (Claude Code)` |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- Native installer (recommended by upstream docs): `curl -fsSL https://claude.ai/install.sh | bash` — installs the binary to `~/.local/bin/claude`, application data to `~/.local/share/claude`, auto-updates in the background.
- npm: `npm install -g @anthropic-ai/claude-code@latest` — requires Node.js ≥ 22; the upstream GitHub README notes npm installation is deprecated in favour of the native installer. The npm package remains an officially documented alternative.
- Linux package managers (apt/dnf/apk) and Homebrew are also documented upstream.

### Method used in this environment
```bash
npm install -g @anthropic-ai/claude-code@latest
```
- Source: official npm registry (`https://registry.npmjs.org/`), package `@anthropic-ai/claude-code` (publisher: Anthropic).
- Package manager: npm 11.21.3 with user prefix `/home/z/.npm-global` (no sudo, no system change).
- Result: version 2.1.337; `claude --version` and the complete help extraction succeeded.

### Dependencies and PATH
- Node.js 24.23.0 present (satisfies ≥ 22 requirement). `/home/z/.npm-global/bin` was already on `PATH`; no PATH change was needed.

### Caveats
- npm reported that the package's `postinstall` script (`node install.cjs`) was not executed because of this environment's npm `allowScripts` policy. The binary itself is bundled in the tarball (`bin/claude.exe`, native ELF) and the CLI was verified functional; however any installer-side optional setup performed by that script was skipped.
- Because npm-installed Claude Code does not auto-update by default (per upstream docs), the version recorded here stays pinned until manually upgraded. No upgrade was performed (out of scope).

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.npm-global/bin/claude` |
| Resolved target | /home/z/.npm-global/lib/node_modules/@anthropic-ai/claude-code/bin/claude.exe (native ELF binary bundled in the npm package) |
| Installed version | `2.1.337` |
| Package | npm: @anthropic-ai/claude-code@2.1.337 (registry.npmjs.org) |
| Help transcript | 84 invocations (83 succeeded, 1 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

Everything in this section comes from the captured `claude --help` / `claude --version` output (exit 0, printed to stdout) unless marked `[docs-only]` (source: https://code.claude.com/docs/en/cli-reference).

- **Basic invocation**: `Usage: claude [options] [command] [prompt]`. Optional positional `prompt` argument is described by help as "Your prompt".
- **Interactive TUI (default)**: per the help epigraph, "Claude Code - starts an interactive session by default, use -p/--print for non-interactive output".
- **Non-interactive / headless**: `-p, --print` — "Print response and exit (useful for pipes)". The help text warns: "The workspace trust dialog is skipped when Claude is run in non-interactive mode (via -p, or when stdout is not a TTY, e.g. piped or redirected output). Only use this in directories you trust. Settings files that fail validation are silently ignored in this mode (no error dialog is shown)."
- **Single-prompt usage**: pass the prompt as the positional argument (interactive), or with `-p` for one-shot output. `[docs-only]` piped stdin form: `cat file | claude -p "query"`.
- **Working-directory selection**: the session runs in the current directory; `--add-dir <directories...>` grants access to "More directories Claude can access". `[docs-only]` details: `--add-dir` validates each path exists as a directory and mostly does not discover `.claude/` configuration from those directories.
- **Session handling**:
  - `-c, --continue` — "Continue the most recent conversation in the current directory".
  - `-r, --resume [value]` — "Resume a conversation by session ID or name, or pick from a list (optionally with a search term)".
  - `--session-id <uuid>` — use a specific session ID (must be a valid UUID).
  - `--fork-session` — when resuming, create a new session ID instead of reusing the original.
  - `--bg, --background` — start the session in the background and return immediately; prints the id that `claude attach`, `logs`, `stop` and `rm` take; `claude agents` lists them. With `--resume <session-id>`, continues that session in the background under the same ID, or starts a copy and says so when the session is already running.
  - `-n, --name <name>` — display name for the session (shown in the prompt box, /resume picker, and terminal title).
  - Background-session management commands: `claude agents`, `claude attach <id|name>`, `claude logs <id|name>`, `claude stop|kill <id>`, `claude rm <id>`, `claude respawn <id>|--all`.
- **Output handling**: `--output-format <format>` with choices `text` (default), `json` (single result), `stream-json` (realtime streaming) — "only works with --print". Related: `--input-format`, `--json-schema`, `--include-partial-messages`, `--include-hook-events`, `--replay-user-messages`, `--forward-subagent-text`, `--verbose`. See "Structured output and automation".
- **Version**: `claude --version` / `-v` prints `2.1.337 (Claude Code)` (captured).
- **Help**: `claude --help` and `claude -h` print the root help (captured, exit 0, stdout). Bare `claude help` is **not** a help mechanism in this build — see "Limitations and unknowns".
- `[docs-only]` `claude --desktop` opens the session in the Claude Desktop app instead of the terminal; `claude --teleport [session]` resumes a teleport/cloud session locally (both flags are in captured help; behavior detail is from docs).
- `[docs-only]` If a subcommand is mistyped, Claude Code suggests the closest match and exits without starting a session (e.g. `claude udpate` prints `Did you mean claude update?`).
- `[docs-only]` `claude --dangerously-skip-permissions daemon <subcommand>` routes to the `daemon` subcommand so it works when `claude` is aliased to include that flag; only a leading `--dangerously-skip-permissions` or `--allow-dangerously-skip-permissions` routes this way.

## 5. Global options

Complete table of ALL root-level options from the captured `claude --help` (exit 0, stdout). Option spelling and descriptions are verbatim (long prose condensed without changing meaning). "Default" is filled only where the help text explicitly states a default; otherwise `Unknown`. Docs-only flags are NOT in this table — they are listed under "Limitations and unknowns".

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--add-dir` | `<directories...>` | More directories Claude can access | Unknown | Variadic |
| `--agent` | `<agent>` | Agent for the current session. Overrides the 'agent' setting | Unknown | |
| `--agents` | `<json-or-file>` | JSON object defining custom agents, or with --print the path to a file that holds one (e.g. `'{"reviewer": {"description": "Reviews code", "prompt": "You are a code reviewer"}}'`) | Unknown | |
| `--allow-dangerously-skip-permissions` | — | Enable bypassing all permission checks as an option, without it being enabled by default. Recommended only for sandboxes with no internet access | Unknown | UNSAFE — see permission section |
| `--allowedTools`, `--allowed-tools` | `<tools...>` | Comma or space-separated list of tool names to allow (e.g. "Bash(git *) Edit") | Unknown | Variadic; two spellings |
| `--append-system-prompt` | `<prompt>` | Add text to the end of the default system prompt | Unknown | |
| `--autocompact` | `<auto\|tokens>` | Auto-compact window size (auto, or at least 100k tokens) | Unknown | Values: `auto` or ≥100k tokens |
| `--ax-screen-reader` | — | Render screen-reader friendly output (flat text, no decorative borders or animations) | Unknown | |
| `--bg`, `--background` | — | Start the session in the background and return immediately. Prints the id that `claude attach`, `logs`, `stop` and `rm` take; `claude agents` lists them. With --resume <session-id>, continues that session in the background under the same ID, or starts a copy and says so when the session is already running | Unknown | Two spellings |
| `--bare` | — | Minimal mode: skip hooks (settings- and plugin-defined; built-in features and organization-managed plugin hooks unaffected), LSP, plugin sync, attribution, auto-memory, background prefetches, keychain reads, and CLAUDE.md auto-discovery. Sets CLAUDE_CODE_SIMPLE=1. Anthropic auth is strictly ANTHROPIC_API_KEY or apiKeyHelper via --settings (OAuth and keychain are never read). Third-party providers (Bedrock/Vertex/Foundry) use their own credentials. Skills still resolve via /skill-name. Explicitly provide context via: --system-prompt[-file], --append-system-prompt[-file], --add-dir (CLAUDE.md dirs), --mcp-config, --settings, --agents, --plugin-dir | Unknown | |
| `--betas` | `<betas...>` | Beta headers to include in API requests (API key users only) | Unknown | Variadic |
| `--brief` | — | Turn on the SendUserMessage tool, which Claude uses to message you | Unknown | |
| `--chrome` | — | Turn on Claude in Chrome | Unknown | |
| `--cloud` | `[description\|session_id\|url]` | Create a cloud session with the given description, or attach to an existing one by session ID or claude.ai/code URL | Unknown | Optional value |
| `-c`, `--continue` | — | Continue the most recent conversation in the current directory | Unknown | |
| `--dangerously-skip-permissions` | — | Bypass all permission checks. Recommended only for sandboxes with no internet access | Unknown | UNSAFE — see permission section |
| `-d`, `--debug` | `[filter]` | Enable debug mode with optional category filtering (e.g., --debug=hooks,mcp or --debug='!hooks,!mcp') | Unknown | Optional value |
| `--debug-file` | `<path>` | Write debug logs to a specific file path (implicitly enables debug mode) | Unknown | |
| `--desktop` | — | Open in the Claude Desktop app instead of the terminal (with --continue or --resume <id> to pick the session) | Unknown | |
| `--disable-slash-commands` | — | Disable all skills and commands | Unknown | |
| `--disallowedTools`, `--disallowed-tools` | `<tools...>` | Comma or space-separated list of tool names to deny (e.g. "Bash(git *) Edit") | Unknown | Variadic; two spellings |
| `--effort` | `<level>` | Effort level for the current session (low, medium, high, xhigh, max) | Unknown | Help lists 5 choices; `[docs-only]` adds `ultracode` |
| `--environment` | `<environment_id>` | Create a new cloud session that runs on the given self-hosted environment (ccpool_...) | Unknown | |
| `--exclude-dynamic-system-prompt-sections` | — | Move per-machine sections (cwd, env info, memory paths, git status) from the system prompt into the first user message. Improves cross-user prompt-cache reuse. Only applies with the default system prompt (ignored with --system-prompt) | `false` | Help states "(default: false)" |
| `--fallback-model` | `<model>` | Models to fall back to when the main model is busy or unavailable (comma-separated, in order). The main model is tried again at the start of each turn | Unknown | |
| `--file` | `<specs...>` | Files to download at startup. Format: file_id:relative_path (e.g., --file file_abc:doc.txt file_def:img.png) | Unknown | Variadic |
| `--fork-session` | — | When resuming, create a new session ID instead of reusing the original (use with --resume or --continue) | Unknown | |
| `--forward-subagent-text` | — | Forward subagent text and thinking blocks as assistant/user messages with parent_tool_use_id set (only works with --print and --output-format=stream-json) | Unknown | |
| `--from-pr` | `[value]` | Resume a session linked to a PR by number or URL, or pick from a list (optionally with a search term) | Unknown | Optional value |
| `-h`, `--help` | — | Display help for command | — | |
| `--ide` | — | Automatically connect to IDE on startup if exactly one valid IDE is available | Unknown | |
| `--include-hook-events` | — | Include all hook lifecycle events in the output stream (only works with --output-format=stream-json) | Unknown | |
| `--include-partial-messages` | — | Include partial message chunks as they arrive (only works with --print and --output-format=stream-json) | Unknown | |
| `--input-format` | `<format>` | Input format (only works with --print): "text" (default), or "stream-json" (realtime streaming input) | `text` | Help states choices "text", "stream-json" |
| `--json-schema` | `<schema>` | JSON Schema for structured output validation (only works with --print). Example: `{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}` | Unknown | |
| `--max-budget-usd` | `<amount>` | Maximum dollar amount to spend on API calls (only works with --print) | Unknown | |
| `--mcp-config` | `<configs...>` | Load MCP servers from JSON files or strings (space-separated) | Unknown | Variadic |
| `--model` | `<model>` | Model for the current session. Use an alias for the latest model (e.g. 'fable', 'opus', or 'sonnet') or a model's full name | Unknown | See model section |
| `-n`, `--name` | `<name>` | Set a display name for this session (shown in the prompt box, /resume picker, and terminal title). Also names a new cloud session | Unknown | |
| `--no-chrome` | — | Turn off Claude in Chrome | Unknown | |
| `--no-session-persistence` | — | Don't save sessions to disk; they can't be resumed (only works with --print) | Unknown | |
| `--output-format` | `<format>` | Output format (only works with --print): "text" (default), "json" (single result), or "stream-json" (realtime streaming) | `text` | Help states choices "text", "json", "stream-json" |
| `--permission-mode` | `<mode>` | Permission mode to use for the session | Unknown | Help states choices "acceptEdits", "auto", "bypassPermissions", "manual", "dontAsk", "plan" |
| `--permission-prompts` | `<target>` | Who answers permission prompts with --print: "host" (the SDK host or --permission-prompt-tool) or "none" (nobody: anything that would prompt is denied automatically; the permission mode still decides everything else) | `host` | Help states choices "host", "none", default: "host" |
| `--plugin-dir` | `<path>` | Load a plugin from a directory or .zip for this session only; a folder of plugins loads each child (repeatable: --plugin-dir A --plugin-dir B.zip) | `[]` | Help states "(default: [])"; repeatable |
| `--plugin-url` | `<url>` | Fetch a plugin .zip from a URL for this session only (repeatable: --plugin-url A --plugin-url B) | `[]` | Help states "(default: [])"; repeatable |
| `-p`, `--print` | — | Print response and exit (useful for pipes). Note: The workspace trust dialog is skipped when Claude is run in non-interactive mode (via -p, or when stdout is not a TTY, e.g. piped or redirected output). Only use this in directories you trust. Settings files that fail validation are silently ignored in this mode (no error dialog is shown) | Unknown | |
| `--prompt-suggestions` | `[value]` | Turn on prompt suggestions. In print/SDK mode, sends a prompt_suggestion message after each turn with a predicted next user prompt | Unknown | Help states choices "true", "false", "1", "0", "yes", "no", "on", "off", preset: "true" |
| `--remote-control` | `[name]` | Start an interactive session with Remote Control enabled (optionally named) | Unknown | Optional value |
| `--remote-control-session-name-prefix` | `<prefix>` | Prefix for auto-generated Remote Control session names | `hostname` | Help states "(default: hostname)" |
| `--replay-user-messages` | — | Re-emit user messages from stdin back on stdout for acknowledgment (only works with --input-format=stream-json and --output-format=stream-json) | Unknown | |
| `--restricted` | — | Restricted mode: removes the built-in tools that run commands or code (Bash, PowerShell and the other code-running tools) and WebFetch unless --tools names them, and ignores user, project and local settings files (managed settings and --settings still apply; add --strict-mcp-config to skip MCP servers too). Also starts no plugin language servers, confines the file tools to the working directories (--add-dir included), refuses bypassPermissions, and lets only a person or the configured permission handler approve writes to settings, git and tool-configuration files | Unknown | Hardening flag |
| `-r`, `--resume` | `[value]` | Resume a conversation by session ID or name, or pick from a list (optionally with a search term) | Unknown | Optional value |
| `--safe-mode` | — | Start with all customizations (CLAUDE.md, skills, installed plugins, hooks, MCP servers, custom commands and agents, output styles, workflows, custom themes, keybindings, and more) disabled — useful for troubleshooting a broken configuration. Admin-managed (policy) settings and the hooks of managed plugins still apply. Auth, model selection, built-in tools and plugins, and permissions work normally. Sets CLAUDE_CODE_SAFE_MODE=1 | Unknown | |
| `--session-id` | `<uuid>` | Use a specific session ID for the conversation (must be a valid UUID) | Unknown | |
| `--setting-sources` | `<sources>` | Comma-separated list of setting sources to load (user, project, local) | Unknown | |
| `--settings` | `<file-or-json>` | Settings file or JSON string to load more settings from | Unknown | |
| `--strict-mcp-config` | — | Only use MCP servers from --mcp-config, ignoring all other MCP configurations | Unknown | |
| `--system-prompt` | `<prompt>` | System prompt to use for the session | Unknown | |
| `--system-prompt-snapshot` | `<on\|off>` | Record the system prompt once per conversation and reuse it verbatim on every request and resume. on (the default, except under --bare outside cloud and background sessions): the prompt is rendered on the conversation's first request — a --system-prompt or --append-system-prompt included — sent, and recorded; every later request and resume sends the record as-is, even when a later launch passes different text, until the conversation is compacted. off: never record; the prompt is rendered fresh every request (for iterating on prompt text) | `on` | Help states choices "on", "off"; default "on" stated in option text (with the --bare exception) |
| `--teleport` | `[session]` | Resume a teleport session, optionally specify session ID | Unknown | Optional value |
| `--tmux` | — | Create a tmux session for the worktree (requires --worktree). Uses iTerm2 native panes when available; use --tmux=classic for traditional tmux | Unknown | Requires `--worktree` |
| `--tools` | `<tools...>` | Built-in tools to make available: "" for none, "default" for the default set, or tool names (e.g. "Bash,Edit,Read") | Unknown | Variadic |
| `--verbose` | — | Override the verbose setting | Unknown | |
| `-v`, `--version` | — | Output the version number | — | |
| `-w`, `--worktree` | `[name]` | Create a git worktree for this session (optionally named) | Unknown | Optional value |

## 6. Complete command hierarchy

Discovered from the root help `Commands:` section, then recursively via each group's own help. Three command groups exist in the binary but are NOT listed in the root help; they were verified by direct help attempts after cross-checking the official docs — marked `[hidden, verified via help]`. `[docs-only]` marks subcommands documented only in official docs. `help` entries are the commander-style `help [command]` helpers listed inside group help.

- `claude` (root) — interactive coding session by default; `-p/--print` for non-interactive output
  - `claude accept-program [path]` — Let Claude Code run a moved or newly installed program, such as git or bwrap. With no path, list what changed
  - `claude agents [options]` — Manage background agents
  - `claude attach <id|name>` — Open a background session in this terminal
  - `claude auth` — Manage authentication
    - `claude auth login [options]` — Sign in to your Anthropic account
    - `claude auth logout [options]` — Log out from your Anthropic account
    - `claude auth status [options]` — Show authentication status
    - `claude auth help [command]` — display help for command
  - `claude auto-mode` — Inspect or reset auto mode configuration
    - `claude auto-mode config` — Print the auto mode config in use as JSON
    - `claude auto-mode critique [options]` — Get AI feedback on your custom auto mode rules
    - `claude auto-mode defaults [options]` — Print the default auto mode environment, allow, soft_deny, and hard_deny rules as JSON
    - `claude auto-mode reset [options]` — Reset auto mode to its defaults by removing the autoMode section from your user settings file
    - `claude auto-mode help [command]` — display help for command
  - `claude daemon` `[hidden, verified via help]` — background-session supervisor service lifecycle
    - `claude daemon run [json-path]` — Run the supervisor in the foreground (default when piped) `[via parent group help]`
    - `claude daemon status` — Show daemon pid, version, uptime `[via parent group help]`
    - `claude daemon logs` — Tail the daemon log (Ctrl-C to stop) `[via parent group help]`
    - `claude daemon uninstall` — Remove the background service (launchctl/systemd) `[via parent group help]`
    - `claude daemon stop` — Shut down the supervisor and terminate background sessions `[via parent group help]`
  - `claude doctor` — Check the health of your Claude Code installation
  - `claude gateway [options]` — Run the enterprise auth/telemetry gateway
  - `claude import [options] [source]` — Import config from another AI coding agent into Claude Code
  - `claude install [options] [target]` — Install the Claude Code native build
  - `claude logs <id|name>` — Print a background session's recent terminal output
  - `claude mcp` — Configure and manage MCP servers
    - `claude mcp add [options] <name> <commandOrUrl> [args...]` — Add an MCP server
    - `claude mcp add-from-claude-desktop [options]` — Import MCP servers from Claude Desktop (Mac and WSL only)
    - `claude mcp add-json [options] <name> <json>` — Add an MCP server with a JSON string, or `-` to read it from stdin
    - `claude mcp get <name>` — Get details about an MCP server
    - `claude mcp help [command]` — display help for command
    - `claude mcp list` — List configured MCP servers
    - `claude mcp login [options] <name>` — Authenticate with an MCP server (HTTP, SSE, or claude.ai connector)
    - `claude mcp logout <name>` — Clear stored OAuth credentials for an MCP server
    - `claude mcp remove [options] <name>` — Remove an MCP server
    - `claude mcp reset-project-choices` — Reset all approved and rejected project-scoped (.mcp.json) servers within this project
    - `claude mcp serve [options]` — Start the Claude Code MCP server
  - `claude plugin` (alias: `plugins`) — Manage Claude Code plugins
    - `claude plugin configure [options] <plugin>` — Show a plugin's options and which are unset, or save values from stdin with --values-stdin
    - `claude plugin details [options] <name>` — Show a plugin's component inventory and projected token cost
    - `claude plugin disable [options] [plugin]` — Disable an enabled plugin
    - `claude plugin enable [options] <plugin>` — Enable a disabled plugin
    - `claude plugin eval [options] [command] [target]` — Run eval cases against a plugin and report scored results
      - `claude plugin eval init [options] [name]` — Author an eval suite under the eval dir via an interview (`--bare` for a blank single-case template)
    - `claude plugin help [command]` — display help for command
    - `claude plugin init` (alias: `new`) `[options] <name>` — Scaffold a new plugin at ~/.claude/skills/<name>/
    - `claude plugin install` (alias: `i`) `[options] <plugin>` — Install a plugin from available marketplaces
    - `claude plugin list [options]` — List installed plugins
    - `claude plugin marketplace` — Manage Claude Code marketplaces
      - `claude plugin marketplace add [options] <source>` — Add a marketplace from a URL, path, or GitHub repo
      - `claude plugin marketplace help [command]` — display help for command
      - `claude plugin marketplace list [options]` — List all configured marketplaces
      - `claude plugin marketplace remove` (alias: `rm`) `[options] <name>` — Remove a configured marketplace
      - `claude plugin marketplace update [options] [name]` — Update marketplace(s) from their source
    - `claude plugin prune` (alias: `autoremove`) `[options]` — Remove auto-installed dependencies that are no longer needed
    - `claude plugin restore-set-aside [options] <plugin>` — Give a plugin id back the options and secrets set aside when a marketplace your organization declares replaced another source
    - `claude plugin tag [options] [path]` — Create a {name}--v{version} git tag for a plugin release
    - `claude plugin test [dir]` — Run a mod's tests
    - `claude plugin uninstall` (alias: `remove`) `[options] <plugin>` — Uninstall an installed plugin
    - `claude plugin update [options] <plugin>` — Update a plugin to the latest version (restart required to apply)
    - `claude plugin validate [options] <path>` — Validate a plugin or marketplace manifest, or the skills, agents, and commands in a directory
  - `claude purge [options] [path]` — Delete a project's Claude Code data from this computer only
  - `claude remote-control` (alias: `rc`) `[hidden, verified via help]` — Control local sessions from claude.ai/code or the Claude mobile app (persistent server)
  - `claude respawn <id>|--all` — Restart a background session, or all of them, so it runs the current Claude Code version
  - `claude rm <id>` — Remove a background session from the list and delete its worktree (if safe)
  - `claude self-hosted-runner` `[hidden, verified via help]` — Runner process hosting Claude Code cloud sessions on your infrastructure
    - `claude self-hosted-runner setup [args...]` — Interactive wizard: zero to a working self-hosted runner environment `[not listed in parent help output; verified via own help]`
    - `claude self-hosted-runner doctor [args...]` — Interactive wizard: diagnose a self-hosted runner deployment `[not listed in parent help output; verified via own help]`
    - `claude self-hosted-runner orchestrator [options]` — Polls the spawn-hints queue and runs the spawn-runner hook per hint `[not listed in parent help output; verified via own help]`
  - `claude setup-token` — Set up a long-lived authentication token (requires Claude subscription)
  - `claude stop` (alias: `kill`) `<id>` — Stop a background session
  - `claude ultrareview [options] [target]` — Run a cloud-hosted multi-agent code review of the current branch (or a PR number / base branch) and print the findings
  - `claude update` (alias: `upgrade`) — Check for updates and install if available

## 7. Detailed command reference

### claude (root)

- **Purpose** (help epigraph): "Claude Code - starts an interactive session by default, use -p/--print for non-interactive output".
- **Usage**: `claude [options] [command] [prompt]`.
- **Arguments**: `prompt` — "Your prompt".
- **Options**: all 66 root options — see the **Global options** table above (identical content; not duplicated here).
- **Behavior**: interactive TUI by default; `-p/--print` runs one prompt and exits (non-interactive). Subcommand names switch to management commands (see hierarchy). No default model is stated anywhere in captured help.
- **Constraints**: passing a prompt plus an unknown command name is interpreted as a session prompt (see the bare `claude help` failure under Limitations).

### claude accept-program

- **Path**: `claude accept-program [path]`
- **Purpose**: "Let Claude Code run a moved or newly installed program, such as git or bwrap. With no path, list what changed."
- **Arguments**: `[path]` (optional).
- **Options**: only `-h, --help` — "Display help for command".

### claude agents

- **Path**: `claude agents [options]`
- **Purpose**: "Manage background agents".
- **Arguments**: none.
- **Interactive/non-interactive**: opens the agent view (TUI); `--json` prints active sessions as a JSON array and exits "(for scripts; works without a terminal)".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--add-dir` | `<directory>` | Another directory Claude can access in dispatched sessions (repeatable) | Unknown | Repeatable |
| `--agent` | `<agent>` | Default agent for sessions dispatched from agent view. Overrides the 'agent' setting | Unknown | |
| `--all` | — | With --json: also include completed background sessions | Unknown | |
| `--allow-dangerously-skip-permissions` | — | Make bypass-permissions mode available to dispatched sessions without defaulting to it | Unknown | UNSAFE-adjacent |
| `--cwd` | `<path>` | Show only background sessions started under <path> | Unknown | |
| `--dangerously-skip-permissions` | — | Alias for --permission-mode bypassPermissions | Unknown | UNSAFE |
| `--effort` | `<level>` | Default effort level for sessions dispatched from agent view | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Print active sessions (interactive and background) as a JSON array and exit (for scripts; works without a terminal) | Unknown | |
| `--mcp-config` | `<config>` | MCP server configuration to apply to dispatched sessions (repeatable) | Unknown | Repeatable |
| `--model` | `<model>` | Default model for sessions dispatched from agent view | Unknown | |
| `--permission-mode` | `<mode>` | Default permission mode for sessions dispatched from agent view | Unknown | |
| `--plugin-dir` | `<path>` | Load plugins from this directory for the agent view and dispatched sessions; a folder of plugins loads each child (repeatable) | Unknown | Repeatable |
| `--restricted` | — | Start dispatched sessions in restricted mode | Unknown | |
| `--setting-sources` | `<sources>` | Comma-separated list of setting sources to load (user, project, local) | Unknown | |
| `--settings` | `<file-or-json>` | Settings file or JSON string to apply to the agent view and dispatched sessions | Unknown | |
| `--strict-mcp-config` | — | Only use MCP servers from --mcp-config in dispatched sessions | Unknown | |

- **Child commands**: none.

### claude attach

- **Path**: `claude attach <id|name>`
- **Purpose** (minimal help style): "Open the background session in this terminal." Full text: "← returns to agent view, Ctrl+Z drops back to your shell. The session keeps running either way. Part of the session name works in place of the id. Put a name with spaces in quotes."
- **Arguments**: `<id|name>` (required).
- **Options**: none listed — this command's help has no Options section (usage + description only).
- **Child commands**: none.

### claude auth

- **Path**: `claude auth`
- **Purpose**: "Manage authentication".
- **Options**: only `-h, --help`.
- **Child commands**: `login`, `logout`, `status`, `help`.

### claude auth login

- **Path**: `claude auth login [options]`
- **Purpose**: "Sign in to your Anthropic account".
- **Arguments**: none.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--claudeai` | — | Use Claude subscription | Unknown | Help text marks this "(default)" |
| `--console` | — | Use Anthropic Console (API usage billing) instead of Claude subscription | Unknown | |
| `--email` | `<email>` | Fill in the email address on the login page | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `--sso` | — | Log in with SSO | Unknown | |

- **Interactive behavior**: launches an account sign-in flow (interactive by nature; details not in help).

### claude auth logout

- **Path**: `claude auth logout [options]`
- **Purpose**: "Log out from your Anthropic account".
- **Options**: only `-h, --help`.

### claude auth status

- **Path**: `claude auth status [options]`
- **Purpose**: "Show authentication status".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Output as JSON | JSON | Help text says "(default)" |
| `--text` | — | Output as plain text | Unknown | |

- `[docs-only]` exit codes: exits 0 if logged in, 1 if not; JSON includes `configDirectory`, `authMethod` (`none`/`claude.ai`/`oauth_token`/`api_key`/`api_key_helper`/`third_party`) and, from v2.1.318, `loginExpiresAt`.

### claude auth help

- **Path**: `claude auth help [command]`
- **Purpose**: "display help for command" (listed in `claude auth` help).
- **Status**: extracted via `claude auth help` (prints the `claude auth` group help, exit 0).

### claude auto-mode

- **Path**: `claude auto-mode [options] [command]`
- **Purpose**: "Inspect or reset auto mode configuration".
- **Options**: only `-h, --help`.
- **Child commands**: `config`, `critique`, `defaults`, `reset`, `help`.

### claude auto-mode config

- **Path**: `claude auto-mode config [options]`
- **Purpose**: "Print the auto mode config in use as JSON: your settings where set, defaults otherwise".
- **Options**: only `-h, --help`.

### claude auto-mode critique

- **Path**: `claude auto-mode critique [options]`
- **Purpose**: "Get AI feedback on your custom auto mode rules".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--model` | `<model>` | Model to use | Unknown | |

### claude auto-mode defaults

- **Path**: `claude auto-mode defaults [options]`
- **Purpose**: "Print the default auto mode environment, allow, soft_deny, and hard_deny rules as JSON".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--label` | `<prefix>` | Show only rules whose label starts with this prefix (case-insensitive) | Unknown | |

### claude auto-mode reset

- **Path**: `claude auto-mode reset [options]`
- **Purpose**: "Reset auto mode to its defaults by removing the autoMode section from your user settings file".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `-y`, `--yes` | — | Skip the confirmation prompt | Unknown | |

### claude auto-mode help

- **Path**: `claude auto-mode help [command]`
- **Purpose**: "display help for command" (listed in `claude auto-mode` help).
- **Status**: extracted via `claude auto-mode help` (prints the group help, exit 0).

### claude daemon `[hidden, verified via help]`

- **Path**: `claude daemon [subcommand] [options]` — NOT listed in the root help; verified by direct help attempt after the official docs listed it. Custom (non-commander) help layout.
- **Purpose**: background-session supervisor ("daemon") service lifecycle. Help groups it under "Service lifecycle:".
- **Subcommands** (from the group help output only — see note below):
  - `run [json-path]` — "Run the supervisor in the foreground (default when piped)"
  - `status` — "Show daemon pid, version, uptime"
  - `logs` — "Tail the daemon log (Ctrl-C to stop)"
  - `uninstall` — "Remove the background service (launchctl/systemd)"
  - `stop` — "Shut down the supervisor and terminate background sessions", with `--any` ("also stop a transient (non-service) daemon") and `--keep-workers` ("leave detached sessions running")
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--json-path` | `<p>` | Config file | `~/.claude/daemon.json` | Stated in help |
| `--log-file` | `<p>` | Log file | `~/.claude/daemon.log` | Stated in help |
| `--help`, `-h` | — | Show this help | — | |

- **Constraints** (verbatim from help): "Service install is disabled in this version — the daemon runs on demand and exits once no client is connected and no background session is running." "Idle background sessions usually stop after about an hour. A session you moved to the background with ← before typing anything usually stops after about 5 minutes, or right away if you exit agent view."
- **Note**: `claude daemon <sub> --help` for run/status/logs/stop/uninstall all exit 0 but print this same group help (verified — identical 1086-byte output for each); the subcommands do not have individual help pages.

### claude daemon run

- **Path**: `claude daemon run [json-path]`
- **Purpose** (from the `claude daemon` group help): "Run the supervisor in the foreground (default when piped)".
- **Options**: none stated for this subcommand; individual `claude daemon run --help` exits 0 but returns the group help (see above).

### claude daemon status

- **Path**: `claude daemon status`
- **Purpose** (from the `claude daemon` group help): "Show daemon pid, version, uptime".
- **Options**: none stated for this subcommand; individual `--help` returns the group help.

### claude daemon logs

- **Path**: `claude daemon logs`
- **Purpose** (from the `claude daemon` group help): "Tail the daemon log (Ctrl-C to stop)".
- **Options**: none stated for this subcommand; individual `--help` returns the group help.

### claude daemon uninstall

- **Path**: `claude daemon uninstall`
- **Purpose** (from the `claude daemon` group help): "Remove the background service (launchctl/systemd)".
- **Options**: none stated for this subcommand; individual `--help` returns the group help. Note: the help also states "Service install is disabled in this version — the daemon runs on demand".

### claude daemon stop

- **Path**: `claude daemon stop`
- **Purpose** (from the `claude daemon` group help): "Shut down the supervisor and terminate background sessions".
- **Options** (indented under `stop` in the group help):

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--any` | — | also stop a transient (non-service) daemon | Unknown | From group help |
| `--keep-workers` | — | leave detached sessions running | Unknown | From group help |

- Individual `claude daemon stop --help` exits 0 but returns the group help.

### claude doctor

- **Path**: `claude doctor [options]`
- **Purpose**: "Check the health of your Claude Code installation. Reads settings files in the current directory without a trust prompt."
- **Options**: only `-h, --help`.

### claude gateway

- **Path**: `claude gateway [options]`
- **Purpose**: "Run the enterprise auth/telemetry gateway".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--check` | `<checks...>` | Run these checks (comma or space-separated) and exit without starting. Available: config | Unknown | Variadic |
| `--config` | `<path>` | Path to gateway YAML config | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |

### claude import

- **Path**: `claude import [options] [source]`
- **Purpose**: "Import config from another AI coding agent into Claude Code".
- **Arguments**: `source` — "Which agent to import from (codex, gemini, cursor)".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--dry-run` | — | Show what would be imported without writing anything | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `--yes` | — | Skip the interactive picker. In non-interactive mode, pass --yes=<digest> from the `/import` preview | Unknown | |

### claude install

- **Path**: `claude install [options] [target]`
- **Purpose**: "Install the Claude Code native build. Use [target] to pick a version (stable, latest, or a version number)".
- **Arguments**: `[target]` (optional; stable | latest | version number).
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--force` | — | Install even if already installed | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |

### claude logs

- **Path**: `claude logs <id|name>`
- **Purpose** (minimal help style): "Print the background session's recent terminal output. Part of the session name works in place of the id. Put a name with spaces in quotes."
- **Arguments**: `<id|name>` (required).
- **Options**: none listed (no Options section in help).

### claude mcp

- **Path**: `claude mcp [options] [command]`
- **Purpose**: "Configure and manage MCP servers".
- **Options**: only `-h, --help`.
- **Child commands**: `add`, `add-from-claude-desktop`, `add-json`, `get`, `help`, `list`, `login`, `logout`, `remove`, `reset-project-choices`, `serve`.

### claude mcp add

- **Path**: `claude mcp add [options] <name> <commandOrUrl> [args...]`
- **Purpose**: "Add an MCP server to Claude Code."
- **Arguments**: `<name>`, `<commandOrUrl>`, `[args...]`.
- **Examples** (verbatim from help): `claude mcp add --transport http sentry https://mcp.sentry.dev/mcp`; `claude mcp add --transport http corridor https://app.corridor.dev/api/mcp --header "Authorization: Bearer ..."`; `claude mcp add my-server -e API_KEY=xxx -- node ./my-server.js`; `claude mcp add my-server -- my-command --some-flag arg1`; `claude mcp add --web notion https://mcp.notion.com/mcp`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--callback-port` | `<port>` | Fixed port for OAuth callback (for servers requiring pre-registered redirect URIs) | Unknown | |
| `--client-id` | `<clientId>` | OAuth client ID for HTTP/SSE servers | Unknown | |
| `--client-secret` | — | Prompt for OAuth client secret (or set MCP_CLIENT_SECRET env var) | Unknown | |
| `-e`, `--env` | `<env...>` | Set environment variables (e.g. -e KEY=value) | Unknown | Variadic |
| `-H`, `--header` | `<header...>` | Set headers for HTTP/SSE servers, repeat for more (e.g. -H "X-Api-Key: abc123") | Unknown | Variadic/repeatable |
| `-h`, `--help` | — | Display help for command | — | |
| `-s`, `--scope` | `<scope>` | Configuration scope (local, user, or project) | `local` | Help states (default: "local") |
| `-t`, `--transport` | `<transport>` | Transport type (stdio, sse, http). Defaults to stdio | `stdio` | Default stated in option text |
| `--web` | — | Add the server to claude.ai as a connector, not to your Claude Code config (needs a claude.ai sign-in on a paid plan) | Unknown | |

### claude mcp add-from-claude-desktop

- **Path**: `claude mcp add-from-claude-desktop [options]`
- **Purpose**: "Import MCP servers from Claude Desktop (Mac and WSL only)".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `-s`, `--scope` | `<scope>` | Configuration scope (local, user, or project) | `local` | Help states (default: "local") |

### claude mcp add-json

- **Path**: `claude mcp add-json [options] <name> <json>`
- **Purpose**: "Add an MCP server (stdio, SSE, HTTP, or WebSocket) with a JSON string, or - to read it from stdin".
- **Arguments**: `<name>`, `<json>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--client-secret` | — | Prompt for OAuth client secret (or set MCP_CLIENT_SECRET env var) | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `-s`, `--scope` | `<scope>` | Configuration scope (local, user, or project) | `local` | Help states (default: "local") |

### claude mcp get

- **Path**: `claude mcp get [options] <name>`
- **Purpose**: "Get details about an MCP server. Unapproved .mcp.json servers are shown as ⏸ Pending approval and not connected to; approved servers are health-checked unless disabled for this project. In a folder you have not trusted, user, plugin, and managed stdio servers are not started and show Not checked."
- **Arguments**: `<name>`.
- **Options**: only `-h, --help`.

### claude mcp help

- **Path**: `claude mcp help [command]`
- **Purpose**: "display help for command" (listed in `claude mcp` help).
- **Status**: extracted via `claude mcp help` and verified for lookup (`claude mcp help add` prints the same output as `claude mcp add --help`, exit 0).

### claude mcp list

- **Path**: `claude mcp list [options]`
- **Purpose**: "List configured MCP servers." (same pending-approval / health-check / untrusted-folder detail as `mcp get`).
- **Options**: only `-h, --help`.

### claude mcp login

- **Path**: `claude mcp login [options] <name>`
- **Purpose**: "Authenticate with an MCP server (HTTP, SSE, or claude.ai connector)".
- **Arguments**: `<name>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--no-browser` | — | Print the authorization URL instead of opening a browser (for SSH or no-browser sessions — paste the redirect URL back when prompted) | Unknown | |

### claude mcp logout

- **Path**: `claude mcp logout [options] <name>`
- **Purpose**: "Clear stored OAuth credentials for an MCP server".
- **Arguments**: `<name>`.
- **Options**: only `-h, --help`.

### claude mcp remove

- **Path**: `claude mcp remove [options] <name>`
- **Purpose**: "Remove an MCP server".
- **Arguments**: `<name>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `-s`, `--scope` | `<scope>` | Configuration scope (local, user, or project); if not set, removes it from whichever scope has it | Unknown | No default stated |

### claude mcp reset-project-choices

- **Path**: `claude mcp reset-project-choices [options]`
- **Purpose**: "Reset all approved and rejected project-scoped (.mcp.json) servers within this project".
- **Options**: only `-h, --help`.

### claude mcp serve

- **Path**: `claude mcp serve [options]`
- **Purpose**: "Start the Claude Code MCP server".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-d`, `--debug` | — | Enable debug mode | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `--verbose` | — | Override the verbose setting | Unknown | |

### claude plugin (alias: plugins)

- **Path**: `claude plugin|plugins [options] [command]` (help usage line shows the alias).
- **Purpose**: "Manage Claude Code plugins".
- **Options**: only `-h, --help`.
- **Child commands**: `configure`, `details`, `disable`, `enable`, `eval`, `help`, `init|new`, `install|i`, `list`, `marketplace`, `prune|autoremove`, `restore-set-aside`, `tag`, `test`, `uninstall|remove`, `update`, `validate`.
- Aliases captured separately: `claude plugins --help` prints output byte-identical to `claude plugin --help` (exit 0).
- `[docs-only]` shared behavior from the plugin CLI reference: exit codes 0 success / 1 failure for every subcommand; `validate` adds exit 2 for an unexpected error; `eval` adds its own codes; `<plugin>` is `name` or `name@marketplace`; `--scope` takes `user`, `project`, or `local`, and `update` also takes `managed`.

### claude plugin configure

- **Path**: `claude plugin configure [options] <plugin>`
- **Purpose**: "Show a plugin's options and which are unset, or save values from stdin with --values-stdin".
- **Arguments**: `<plugin>` (must be qualified `name@marketplace` per docs).
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Output as JSON | Unknown | |
| `--values-stdin` | — | Read option values from stdin as a JSON object of single-line strings; options left out keep their values | Unknown | |

### claude plugin details

- **Path**: `claude plugin details [options] <name>`
- **Purpose**: "Show a plugin's component inventory and projected token cost".
- **Arguments**: `<name>`.
- **Options**: only `-h, --help`.

### claude plugin disable

- **Path**: `claude plugin disable [options] [plugin]`
- **Purpose**: "Disable an enabled plugin".
- **Arguments**: `[plugin]` (optional; with `-a/--all` it is omitted).
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-a`, `--all` | — | Disable all enabled plugins | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Print one machine-readable result line on stdout instead of the human message (same exit codes) | Unknown | |
| `-s`, `--scope` | `<scope>` | Installation scope: user, project, local | Unknown | Help states "(default: auto-detect)" |

### claude plugin enable

- **Path**: `claude plugin enable [options] <plugin>`
- **Purpose**: "Enable a disabled plugin".
- **Arguments**: `<plugin>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Print one machine-readable result line on stdout instead of the human message (same exit codes) | Unknown | |
| `-s`, `--scope` | `<scope>` | Installation scope: user, project, local | Unknown | Help states "(default: auto-detect)" |

### claude plugin eval

- **Path**: `claude plugin eval [options] [command] [target]`
- **Purpose**: "Run eval cases (<eval dir>/**/case.yaml or prompt.md + graders/*.md; the eval dir is evals/ unless --eval-dir or the manifest says otherwise) against a plugin and report scored results. Target is a path, a plugin name, or a `plugin@marketplace` id — installed and skills-dir plugins both resolve (and add a no-plugin baseline arm)." Safety text (verbatim, condensed): "It loads the plugin and runs its eval suite (prompts, graders; scaffold scripts and real MCP servers only when you opt in) on your machine, as you: only evaluate plugins you trust — the run's sandboxing limits what a malicious plugin can reach but is not a guarantee, and a bundled suite passing is not a security vetting. The first run in an untrusted plugin directory asks you to confirm (--trust-plugin answers for CI)".
- **Arguments**: `[command]` (child `init`), `[target]`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--ablation` | `<mode>` | Run a no-plugin baseline arm and report the score delta (none \| with-without; default: with-without whenever a plugin resolves — by name, or from the target path — and none when nothing does; under with-without, graders marked with-only, incl. `tool_used: Skill`, are a plugin-fired indicator rather than part of the score) | `with-without` when a plugin resolves; `none` otherwise | Stated in option text |
| `--allow-real-servers` | — | With --mocks record: also start the plugin's REAL MCP server processes for servers that have no mock (they run as you, outside the OS sandbox that confines shell tools; use only on plugins you trust) | Unknown | UNSAFE-adjacent |
| `--allow-tools` | `<tools...>` | Operator grant for gated tools (Bash, Write, Edit, WebFetch, mcp__*). Supports Tool(pattern:*) syntax | Unknown | Variadic |
| `--case` | `<glob>` | Filter cases by name glob | Unknown | |
| `-j`, `--concurrency` | `<n>` | Run up to <n> agent runs at once (1-8; default 1). Each run is a full claude child on your own credential, so they share one rate limit; results and the report keep case order | `1` | Stated in option text |
| `--disallow-tools` | `<tools...>` | Built-in tools to keep from Claude in every case, even if granted (e.g. Agent TaskStop) | Unknown | Variadic |
| `--eval-dir` | `<dir>` | Directory name (below the plugin) that holds the eval cases; results go to <plugin>/<dir>/results/ — for an installed-plugin target, ./<dir>/results/ with this flag, else ./evals/results/ (default dir: the manifest's experimental.evals value, else evals/) | `evals/` (or manifest value) | Stated in option text |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | `[path]` | Print the full run result (prompts, graders, per-run scores) as JSON to stdout, or write it to this .json file | Unknown | Optional value |
| `--judge-model` | `<model>` | Override LLM-grader model | `haiku` | Help states "(default: haiku)" |
| `--keep-temp` | — | Keep scaffold directories for debugging | Unknown | |
| `--max-cost-usd` | `<usd>` | Optional hard cost ceiling; abort and report partial results if hit (exit 2). The ceiling is checked before each run launches, so overrun is bounded to the runs in flight — when a run breaches, paid graders (llm/baseline) are skipped while free graders still score it. Runs are already bounded by max_turns and timeout_seconds — only set this when you need a strict budget | Unknown | Exit 2 on breach |
| `--mocks` | `<mode>` | Mock stand-ins for MCP servers, from <eval dir>/mocks/ (record \| off; default: record). record: a plugin server with no mock is NOT started (see --allow-real-servers); off: no stand-ins, every real server starts (as you, outside the OS sandbox), its tools gated by --allow-tools | `record` | Choices record/off |
| `--model` | `<model>` | Override model for all cases | Unknown | |
| `--no-publish` | — | Keep the HTML report local only; skip publishing it to claude.ai | Unknown | |
| `--no-scaffold` | — | Explicitly skip scaffold_script | Unknown | |
| `--output-dir` | `<dir>` | Directory for aggregate-result.json | `./<eval dir>/results/<timestamp>/` | Help states "(default: ./<eval dir>/results/<timestamp>/)" |
| `--publish-report` | — | Also require publishing the report to claude.ai (already the default when your account supports it); explains why if unavailable | Unknown | |
| `--report` | `<path>` | Write the self-contained HTML report (scores, prompts, grader verdicts) to <path> instead of the results dir | Unknown | |
| `--runs` | `<n>` | Override per-case runs | `case.runs ?? 3` | Help states "(default: case.runs ?? 3)" |
| `--scaffold` | — | Run each case's scaffold_script (runs author-supplied bash as you; off by default — only use on case files you authored) | Unknown | OFF by default; UNSAFE-adjacent |
| `--tag` | `<tag...>` | Filter cases by tag (repeatable) | Unknown | Repeatable |
| `--threshold` | `<0..1>` | Exit 1 if any case score is below this threshold | `1.0` | Help states "(default: 1.0)" |
| `--trust-plugin` | — | Assert that you trust this plugin's code and eval suite, and skip the first-run trust prompt (for CI; like --dangerously-skip-permissions, only pass it for plugins you would run yourself). Does not imply --scaffold, --allow-tools or --mocks off | Unknown | UNSAFE-adjacent |
| `--verbose` | — | Log per-message trace events to the debug log (use --debug-file to read them) | Unknown | |

- **Child commands**: `init`.

### claude plugin eval init

- **Path**: `claude plugin eval init [options] [name]`
- **Purpose**: "Author an eval suite under the eval dir (evals/ unless --eval-dir or the manifest says otherwise) via an interview that sources inputs and designs graders. Use --bare <name> for a blank single-case template."
- **Arguments**: `[name]` (optional).
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--bare` | — | Write a blank template (prompt.md + graders/criteria.md) instead of running the interview | Unknown | |
| `--eval-dir` | `<dir>` | Directory (below the current directory) to write cases into | `experimental.evals` from the plugin.json in the current directory, else `evals/` | Stated in help |
| `-h`, `--help` | — | Display help for command | — | |
| `-i`, `--interactive` | — | Run the authoring interview (already the default in a terminal); requires an interactive terminal | Unknown | |

### claude plugin help

- **Path**: `claude plugin help [command]`
- **Purpose**: "display help for command" (listed in `claude plugin` help).
- **Status**: extracted via `claude plugin help`; lookup verified (`claude plugin help install` prints the same output as `claude plugin install --help`, exit 0).

### claude plugin init (alias: new)

- **Path**: `claude plugin init|new [options] <name>`
- **Purpose**: "Scaffold a new plugin at ~/.claude/skills/<name>/ (auto-loads next session as <name>@skills-dir)".
- **Arguments**: `<name>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--author` | `<name>` | Author name | `git config user.name` | Help states "(default: git config user.name)" |
| `--author-email` | `<email>` | Author email | `git config user.email` | Help states "(default: git config user.email)" |
| `--description` | `<text>` | Manifest description | Unknown | |
| `-f`, `--force` | — | Overwrite an existing .claude-plugin/ at the target | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `--with` | `<components...>` | Also scaffold: skills, agents, hooks, mcp, lsp, output-style, channel | Unknown | Variadic |

### claude plugin install (alias: i)

- **Path**: `claude plugin install|i [options] <plugin>`
- **Purpose**: "Install a plugin from available marketplaces (use plugin@marketplace for specific marketplace)".
- **Arguments**: `<plugin>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--accept-command` | `<sha256>` | Accept the marketplace-declared command (a command-source install, or the headersHelper that fetches the archive) whose sha256 a previous --json run reported as shownCommand.sha256; counts as -y for exactly that command, for that plugin and marketplace catalog, and nothing else. If either changed (a refresh that moved the catalog counts), the run refuses and reports the command again, to be shown to a person again | Unknown | |
| `--config` | `<key=value>` | Set a userConfig option declared in the plugin's manifest, or a bundled .mcpb server's own user_config field as <server>.<key>=<value> (a bare key works when only one bundled server declares it). Repeatable. Values are validated against the schema and stored via the same path as the interactive /plugin configure flow | Unknown | Repeatable |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Print one machine-readable result line on stdout instead of the human message (same exit codes; a marketplace-declared command is still shown and must be confirmed — pass -y when not interactive) | Unknown | |
| `--marketplace` | `<source>` | Install <plugin> (its bare name) from the marketplace at this source: owner/repo, a git or https URL, or a path. A marketplace not added yet is added first, in user settings, under the same checks as 'plugin marketplace add' | Unknown | |
| `-s`, `--scope` | `<scope>` | Installation scope: user, project, or local | `user` | Help states (default: "user") |
| `-y`, `--yes` | — | Accept the displayed marketplace-declared command without the confirmation prompt — a plugin installed by running a command, or one whose archive is fetched through a headersHelper command (required when stdin or stdout is not a TTY) | Unknown | |

### claude plugin list

- **Path**: `claude plugin list [options]`
- **Purpose**: "List installed plugins".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--available` | — | Include available plugins from marketplaces (requires --json) | Unknown | Requires `--json` |
| `--data-size` | `[plugin]` | Measure each installed plugin's saved data directory, or only the named plugin's (requires --json) | Unknown | Optional value; requires `--json` |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Output as JSON | Unknown | |

### claude plugin marketplace

- **Path**: `claude plugin marketplace [options] [command]`
- **Purpose**: "Manage Claude Code marketplaces".
- **Options**: only `-h, --help`.
- **Child commands**: `add`, `help`, `list`, `remove|rm`, `update`.

### claude plugin marketplace add

- **Path**: `claude plugin marketplace add [options] <source>`
- **Purpose**: "Add a marketplace from a URL, path, or GitHub repo".
- **Arguments**: `<source>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--claudeai` | — | Add the marketplace of this name that claude.ai hosts for you, by its listed name or its local name (see: claude plugin marketplace list) | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Print one machine-readable result line as the last line on stdout (same exit codes) | Unknown | |
| `--scope` | `<scope>` | Where to declare the marketplace: user (default), project, or local | `user` | Default stated in option text |
| `--sparse` | `<paths...>` | Limit checkout to specific directories via git sparse-checkout (for monorepos). Example: --sparse .claude-plugin plugins | Unknown | Variadic |

### claude plugin marketplace help

- **Path**: `claude plugin marketplace help [command]`
- **Purpose**: "display help for command" (listed in `claude plugin marketplace` help).
- **Status**: extracted via `claude plugin marketplace help` (prints the group help, exit 0).

### claude plugin marketplace list

- **Path**: `claude plugin marketplace list [options]`
- **Purpose**: "List all configured marketplaces".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Output as JSON | Unknown | |

### claude plugin marketplace remove (alias: rm)

- **Path**: `claude plugin marketplace remove|rm [options] <name>`
- **Purpose**: "Remove a configured marketplace".
- **Arguments**: `<name>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Print one machine-readable result line as the last line on stdout (same exit codes) | Unknown | |
| `--scope` | `<scope>` | Remove the marketplace declaration from a specific settings scope: user, project, or local. Omit to remove it from every scope | Unknown | No default stated |

- Alias captured separately: `claude plugin marketplace rm --help` prints byte-identical output (exit 0).

### claude plugin marketplace update

- **Path**: `claude plugin marketplace update [options] [name]`
- **Purpose**: "Update marketplace(s) from their source - updates all if no name specified".
- **Arguments**: `[name]` (optional).
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | With a marketplace name: print one machine-readable result line as the last line on stdout (same exit codes) | Unknown | |

### claude plugin prune (alias: autoremove)

- **Path**: `claude plugin prune|autoremove [options]`
- **Purpose**: "Remove auto-installed dependencies that are no longer needed".
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--dry-run` | — | List what would be removed without removing | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `-s`, `--scope` | `<scope>` | Prune at scope: user, project, or local | `user` | Help states (default: "user") |
| `-y`, `--yes` | — | Skip the confirmation prompt (required when input or output is piped or redirected) | Unknown | |

### claude plugin restore-set-aside

- **Path**: `claude plugin restore-set-aside [options] <plugin>`
- **Purpose**: "Give a plugin id back the options and secrets set aside when a marketplace your organization declares replaced another source".
- **Arguments**: `<plugin>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--discard` | — | Delete what is set aside instead of restoring it | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |

### claude plugin tag

- **Path**: `claude plugin tag [options] [path]`
- **Purpose**: "Create a {name}--v{version} git tag for a plugin release, validating that plugin.json and any enclosing marketplace entry agree".
- **Arguments**: `[path]` (optional).
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--dry-run` | — | Print what would be tagged without creating it | Unknown | |
| `-f`, `--force` | — | Skip the dirty-working-tree and tag-already-exists checks | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `-m`, `--message` | `<msg>` | Tag annotation message (use %s for the version) | Unknown | |
| `--push` | — | Push the tag to --remote after creating it | Unknown | |
| `--remote` | `<name>` | Remote to push to with --push | `origin` | Help states (default: "origin") |

### claude plugin test

- **Path**: `claude plugin test [dir]`
- **Purpose**: "Run a mod's tests".
- **Arguments**: `dir` — "The mod's folder (default: the current folder)".
- **Options**: only `-h, --help`.
- **Constraints** (from help): "Runs every *.test.ts and *.test.tsx under dir, each file in a child of this binary, in an environment like the one the mod's hooks run in. A test file imports its kit from 'claude-code/testing'. Exits 1 when a test fails." "To test a folder whose name starts with a dash, put -- first, or ./ in front of it."

### claude plugin uninstall (alias: remove)

- **Path**: `claude plugin uninstall|remove [options] <plugin>`
- **Purpose**: "Uninstall an installed plugin".
- **Arguments**: `<plugin>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Print one machine-readable result line on stdout instead of the human message (same exit codes; not with --prune) | Unknown | Conflicts with `--prune` |
| `--keep-data` | — | Preserve the plugin's persistent data directory (~/.claude/plugins/data/{id}/) | Unknown | |
| `--prune` | — | Also remove auto-installed dependencies that are no longer needed (requires -y in non-interactive contexts) | Unknown | |
| `-s`, `--scope` | `<scope>` | Uninstall from scope: user, project, or local | `user` | Help states (default: "user") |
| `-y`, `--yes` | — | Skip the --prune confirmation prompt (required when input or output is piped or redirected) | Unknown | |

### claude plugin update

- **Path**: `claude plugin update [options] <plugin>`
- **Purpose**: "Update a plugin to the latest version (restart required to apply)".
- **Arguments**: `<plugin>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--accept-command` | `<sha256>` | Accept the marketplace-declared command (a command-source install, or the headersHelper that fetches the archive) whose sha256 a previous --json run reported as shownCommand.sha256; counts as -y for exactly that command, for that plugin and marketplace catalog, and nothing else. If either changed (a refresh that moved the catalog counts), the run refuses and reports the command again, to be shown to a person again | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Print one machine-readable result line on stdout instead of the human message (same exit codes; a marketplace-declared command is still shown and must be confirmed — pass -y when not interactive) | Unknown | |
| `-s`, `--scope` | `<scope>` | Installation scope: user, project, local, managed | Unknown | Help states "(default: auto-detect)" |
| `-y`, `--yes` | — | Accept the displayed marketplace-declared command without the confirmation prompt — a changed install command, or the headersHelper command that fetches its archive (required when stdin or stdout is not a TTY) | Unknown | |

### claude plugin validate

- **Path**: `claude plugin validate [options] <path>`
- **Purpose**: "Validate a plugin or marketplace manifest, or the skills, agents, and commands in a directory".
- **Arguments**: `<path>`.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Output the validation report as JSON (same exit codes) | Unknown | |
| `--profile` | `<name>` | Also exit 1 when the plugin directory (the catalog that plugins are submitted to) would refuse a submission of the plugin on a check this command runs, such as a missing README, or when such a check could not be made: plugin.json lists more than 16 files for MCP servers or for hooks (16 of each are checked), or an MCP or hooks file is one these checks cannot use, such as one that is not valid JSON. With --strict, also fail on its warnings. The directory runs more checks | Unknown | Help states choices: "directory" |
| `--strict` | — | Treat warnings as errors (exit 1). Use in CI to fail on unrecognized fields, missing metadata, and other issues that the runtime tolerates | Unknown | |

### claude purge

- **Path**: `claude purge [options] [path]`
- **Purpose**: "Delete a project's Claude Code data (transcripts, tasks, file history, and its entry in ~/.claude.json) from this computer only".
- **Arguments**: `[path]` (optional).
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--all` | — | Delete data for every project (can't be used with [path]) | Unknown | Conflicts with positional path |
| `--dry-run` | — | List what would be deleted without deleting anything | Unknown | |
| `-h`, `--help` | — | Display help for command | — | |
| `-i`, `--interactive` | — | Ask before deleting each item | Unknown | |
| `-y`, `--yes` | — | Skip confirmation prompt | Unknown | |

### claude remote-control (alias: rc) `[hidden, verified via help]`

- **Path**: `claude remote-control [options]` — NOT listed in the root help; verified by direct help attempt after the official docs listed it (custom help layout; `claude rc --help` prints byte-identical output).
- **Purpose** (help title): "Remote Control - Control local sessions from claude.ai/code or the Claude mobile app".
- **Behavior** (from help description): "Remote Control runs as a persistent server that accepts multiple concurrent sessions in the current directory. One session is pre-created on start so you have somewhere to type immediately. Use --spawn=worktree to isolate each on-demand session in its own git worktree, or --spawn=session for the classic single-session mode (exits when that session ends). Press 'w' during runtime to toggle between same-dir and worktree." Requires a Claude account with a subscription; asks for folder trust; worktree mode requires a git repository or WorktreeCreate/WorktreeRemove hooks.
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--name` | `<name>` | Name for the session (shown in claude.ai/code) | Unknown | |
| `--remote-control-session-name-prefix` | `<prefix>` | Prefix for auto-generated session names | `hostname` | Help states "(default: hostname; env: CLAUDE_REMOTE_CONTROL_SESSION_NAME_PREFIX)" |
| `-c`, `--continue` | — | Reattach to the session `claude remote-control` last recorded for this directory (or one of its git worktrees) instead of creating a new one. Exits with an error if nothing was recorded here within roughly the last 4 hours | Unknown | |
| `--session-id` | `<id>` | Reattach to a specific session by ID (cannot be used with spawn flags or --continue) | Unknown | |
| `--permission-mode` | `<mode>` | Permission mode for new sessions (acceptEdits, auto, bypassPermissions, default, dontAsk, plan) | Unknown | Note: this list includes `default`, unlike the root flag's list |
| `--settings` | `<file>` | JSON settings file for new sessions. Read once, at start: if it changes, no session starts until you restart Remote Control. Keep it where sessions can't write. With it, sessions started from a project don't get auto-compact, or auto mode ahead of this computer's own settings, which Remote Control otherwise turns on for them | Unknown | |
| `--[no-]chrome` | — | Claude in Chrome for new sessions | off | Help states "(default: off; a session started from a project follows this machine's /chrome setting)" |
| `-d`, `--debug` | `[=<filter>]` | Enable debug mode for this process, with optional category filtering (e.g. --debug=api,hooks) | Unknown | `=` form for filter |
| `--debug-file` | `<path>` | Write debug logs to file | Unknown | |
| `-v`, `--verbose` | — | Enable verbose output | Unknown | Note: here `-v` is verbose, not version |
| `-h`, `--help` | — | Show this help | — | |
| `--spawn` | `<mode>` | Spawn mode: same-dir, worktree, session | `same-dir` | Help states "(default: same-dir)" |
| `--capacity` | `<N>` | Max concurrent sessions in worktree or same-dir mode | `32` | Help states "(default: 32)" |
| `--[no-]create-session-in-dir` | — | Pre-create a session in the current directory; in worktree mode this session stays in cwd while on-demand sessions get isolated worktrees | on | Help states "(default: on)" |

### claude respawn

- **Path**: `claude respawn <id>|--all`
- **Purpose** (minimal help style): "Restart a background session (or all of them) so it picks up the current Claude binary."
- **Arguments**: `<id>` or `--all`.
- **Options**: none listed (no Options section in help; `--all` appears only in the usage line).

### claude rm

- **Path**: `claude rm <id> [--discard-unpushed <commit>@<worktree-id>] [--force-remove-worktree <worktree-id>]`
- **Purpose** (minimal help style): "If it's safe, remove a background session from the list and delete its worktree. Its conversation is kept: `claude --resume` lists it. Unlike `stop`, works on already-exited sessions."
- **Arguments**: `<id>` (required).
- **Options** (from help body):

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--discard-unpushed` | `<commit>@<worktree-id>` | also discard the worktree's unpushed commits (and any uncommitted changes) while it is still the same worktree at that commit — pass the value a previous 'claude rm <id>' reported | Unknown | Destructive |
| `--force-remove-worktree` | `<worktree-id>` | delete the worktree directory even though the WorktreeRemove hook or git couldn't remove it (its repository must list it as a worktree, or have dropped it in a removal that couldn't delete it; no uncommitted changes to tracked files, submodules included; the branch is kept) — pass the value a previous 'claude rm <id>' reported | Unknown | Destructive |

### claude self-hosted-runner `[hidden, verified via help]`

- **Path**: `claude self-hosted-runner [options]` — NOT listed in the root help; verified by direct help attempt after the official docs listed it. Its own `--help` output lists flags only (no subcommand list); its three subcommands were verified by individual help attempts.
- **Purpose**: runner process that registers this machine with a self-hosted environment and hosts Claude Code cloud sessions on your infrastructure (docs wording; CLI help describes options only).
- **Options** (grouped as in help; long prose condensed):

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--api-url` | `<url>` | API base URL | `https://api.anthropic.com` | Stated in help |
| `--environment-secret-file` | `<path>` | Path to environment secret file (or set SELF_HOSTED_RUNNER_ENVIRONMENT_SECRET); `--pool-secret-file` / SELF_HOSTED_RUNNER_POOL_SECRET are deprecated aliases | Unknown | Env var supported |
| `--lock-to-account` | `<id>` | Lock runner to a single account at registration (webhook-driven on-demand spawn). Only that account's sessions are assigned | Unknown | Env: SELF_HOSTED_RUNNER_LOCK_TO_ACCOUNT |
| `--client-label` | `<label>` | Observability label sent at registration (default: hostname), shown in the Anthropic console; never used for authorization or routing | `hostname` | Stated in help |
| `--proxy-authorization-command` | `<shell command>` | For egress proxies that require a Proxy-Authorization header on every CONNECT: command's stdout is the full header value, run afresh per new connection. Starts a local forward proxy on 127.0.0.1 and rewrites HTTPS_PROXY/HTTP_PROXY for child processes. The value is never logged. Not supported with the orchestrator subcommand yet. Requires HTTPS_PROXY (or HTTP_PROXY) | Unknown | |
| `--proxy-authorization-file` | `<path>` | Same as --proxy-authorization-command but header value read from a file (re-read per new connection). Set only one of the two | Unknown | |
| `--agent-proxy-url` | `<url>` | Route every session this runner runs through the agent proxy at <url> (https:// only). Also clones repositories through it; multiple preconditions and refusals apply (see full help) | Unknown | Long constraint text in help |
| `--no-agent-proxy-session-tokens` | — | Register directly, not through the agent proxy, so this runner and its sessions hold real tokens. Sessions still go through the proxy | Unknown | |
| `--capacity` | `<n>` | Max concurrent sessions | `1` | Stated in help |
| `--base-dir` | `<path>` | Base directory for repo checkouts | `/workspace` | Required on Windows (no default there) |
| `--exec-path` | `<path>` | Binary to spawn for child sessions. Default: this process's own binary | Own binary | Stated in help |
| `--hooks-dir` | `<path>` | Directory of lifecycle hook scripts (checkout, command, post-session). Absent hooks fall through to built-in behavior | Unknown | |
| `--session-stop-grace-sec` | `<n>` | How long to wait for the Claude process to exit cleanly after a session ends before force-killing; post-session hook runs after this | `5` | Stated in help |
| `--post-session-hook-timeout-sec` | `<n>` | SIGTERM budget for the post-session lifecycle hook, on every session end including runner shutdown | `60` | Stated in help |
| `--checkout-hook-timeout-min` | `<n>` | Wall-clock budget for each run of the checkout lifecycle hook; a hook still running at the budget is stopped and the session fails setup with a "checkout hook timed out" error | `30`; 0 disables; max 10080 | Stated in help |
| `--drain-wait-sec` | `<n>` | On SIGTERM/SIGINT, wait up to N seconds for each session's in-flight turn and running background tasks to finish before sending SIGTERM. Adds N to the advertised shutdown budget; several grace bounds described in help | `0` (send SIGTERM immediately); max 86400 | `--drain-wait-bg-tasks-sec` is a deprecated alias |
| `--drain-marker-file` | `<path>` | For hosts that announce a graceful drain by writing a marker file: if the file exists when the drain begins, the runner reports its exit to the server as a host drain rather than a plain shutdown signal. Telemetry only | unset (off) | |
| `--git-ssh-rewrite` | `<host>` | Rewrite https://<host>/... source URLs to git@<host>:... (repeatable). For SSH-only git hosts | Unknown | Repeatable |
| `--git-host-rewrite` | `<f>=<t>` | Rewrite https://<f>/... source URLs to https://<t>/... (repeatable, `<f>=<t>` form). Applied before --git-ssh-rewrite | Unknown | Repeatable |
| `--use-anthropic-git-proxy` | — | Opt this runner into Anthropic-managed git (clones authenticated server-side). Supersedes --git-host-rewrite and --git-ssh-rewrite. Refuses to start unless --capacity is 1, git is 2.32+, and global git config is not a device. WARNING (verbatim, condensed): deletes and replaces the HOME-level git config of the account running the runner (~/.gitconfig, GIT_CONFIG_GLOBAL target, whole $XDG_CONFIG_HOME/git directory) at startup and before every session, with no backup. Run only under a dedicated runner account or container, never a personal login | Unknown | DESTRUCTIVE to git config |
| `--use-anthropic-gh` | `[bool]` | Offer Claude Code's built-in `gh api` to sessions where no gh is installed; github.com REST API only; requests go through Anthropic which adds the GitHub credential. Withheld in many situations (Windows, --capacity>1, --agent-proxy-url, etc. — see full help) | `on` | Help: "Default: on. false, 0, no or off turns it off." |
| `--configure-git` | — | Set global git identity to Claude <noreply@anthropic.com> and enable commit signing via Anthropic's signing service. Writes ~/.gitconfig at runner startup. Refuses to start if git cannot be run or reports a version older than 2.34 | Unknown | Writes ~/.gitconfig |
| `--push-outcome-on-release` | `[bool]` | On a runner-initiated non-completed session end, push every tracked outcome branch to origin before deleting it, so in-flight commits survive a runner restart. CAVEAT (help): the resume-fetch trusts refs/heads/<outcome-branch> on the source remote — anyone with push access to that ref can place content into the resumed workspace | Unknown | |
| `--trust-workspace` | `[bool]` | Seed persisted trust for each session's repo paths so repo-level .claude/settings.json permissions.allow and additionalDirectories are honored by the child | `true` | `false` selects a stricter gate (cli#44151) |
| `--remove-session-state` | `[bool]` | Remove a session's per-session state under <base-dir>/_sessions/ when it ends on this runner, on every outcome (Claude config directory, staged uploads, per-session gitconfig, session working directory). Default false: state stays on disk, readable by any later session this --base-dir serves (same Unix user) | `false` | Best-effort; primary control is a fresh filesystem per runner |
| `--diff-finds-nested-repository` | `[bool]` | Let the web session's Changes pane show changes in a repository cloned into a sub-folder of a session's working folder (conditions apply — see full help) | Unknown | |
| `--nested-model-access` | `[bool]` | (present in help; detailed behavior in full help text) | Unknown | |
| `--nested-model-call-budget` | `<n>` | (present in help; budget for nested model calls — see full help) | Unknown | |
| `--nested-model-allow` | `<models>` | (present in help; allowlist for nested model calls — see full help) | Unknown | |
| `--repository-folder` | `<owner>` | (present in help; see full help) | Unknown | |
| `--confine-repo-settings` | `<mode>` | (present in help; see full help) | Unknown | |
| `--start-dir` | `<owner>` | (present in help; see full help) | Unknown | |
| `--server-auto-mode-lists` | `<mode>` | (present in help; see full help) | Unknown | |
| `--host-config-snapshot` | `<disk\|memory>` | (present in help; see full help) | Unknown | Choices visible from value form: disk, memory |
| `--health-port` | `<port>` | Port for /healthz HTTP listener | Unknown | Also on orchestrator (default 8080 there) |
| `--log-level` | `<level>` | Log level: info or debug | `info` | Choices info/debug per orchestrator section |
| `--log-file` | `<path>` | (present in help; log destination — see full help) | Unknown | |
| `--log-file-no-follow` | — | (present in help; see full help) | Unknown | |
| `--exit-if-unused-min` | `<n>` | (present in help; see full help) | Unknown | |
| `--drain-grace-sec` | `<n>` | (present in help; see full help) | Unknown | |
| `--retire-at` | `<epoch-seconds>` | (present in help; see full help) | Unknown | |
| `--defer-shutdown-max-min` | `<m>` | (present in help; see full help) | Unknown | |
| `--release-idle-session-min` | `<n>` | Release idle sessions after N min (referenced by --startup-timeout-min text) | Unknown | |
| `--hold-idle-file` | `<path>` | Idle hold file; an idle limit from Anthropic's control plane interacts with it (see full help) | Unknown | |
| `--max-hold-min` | `<n>` | Max minutes a session is held idle | `1440`; 0 disables; max 10080 | Stated in help tail |
| `--startup-timeout-min` | `<n>` | Release a session slot if the child has not finished starting up N min after spawn (full criteria in help) | `15`; 0 disables timeout, not the sooner release; max 10080 | Stated in help |
| `--kill-session-after-min` | `<n>` | Cap a session child's wall-clock life at N min (runaway backstop). At the deadline an idle/parked session is RELEASED (paused server-side, resumable), not killed; a still-running turn is SIGTERMed at the hard cap, 15 min past the deadline | `never` (no default cap); max 10080 | Stated in help |
| `--debug-token-dir` | `<path>` | DEBUG ONLY — writes live tokens to disk. Do not use in production | Unknown | Debug only |
| `--help`, `-h` | — | Show this help message | — | |

- **Child commands** (not listed in its help output; each verified via its own `--help`): `setup`, `doctor`, `orchestrator`.

### claude self-hosted-runner setup

- **Path**: `claude self-hosted-runner setup [args...]`
- **Purpose** (own help): "Interactive wizard: walks you from zero to a working self-hosted runner environment for Claude Code cloud sessions. Helps you create an environment or use one you have, starts a local runner, checks that it shows on the Cloud environments page, and writes a CHEAT-SHEET.md. That runner takes only sessions started by the account you are signed in as, and exits after 60 minutes if none arrives."
- **Arguments**: `[args...]` — "Any extra args are passed to the underlying Claude Code session." "With no args, on macOS and Linux, it first asks for the environment key, hides it, and saves it in a file in your home folder."
- **Options**: none beyond the usage line.

### claude self-hosted-runner doctor

- **Path**: `claude self-hosted-runner doctor [args...]`
- **Purpose** (own help): "Interactive wizard: diagnoses a self-hosted runner deployment. Walks the diagnostic decision tree (auth chain, network, lifecycle, session execution, queue, version, observability), gathers evidence from /healthz, runner logs, and the admin API, fixes what it can, and generates a redacted diagnostic bundle for escalation."
- **Arguments**: `[args...]` — "Any extra args are passed to the underlying Claude Code session."
- **Options**: none beyond the usage line.

### claude self-hosted-runner orchestrator

- **Path**: `claude self-hosted-runner orchestrator [options]`
- **Purpose** (own help): "Polls the spawn-hints queue (server returns immediately) and runs ${hooks-dir}/spawn-runner once per hint. The hook must submit work asynchronously (kubectl create job, EC2 RunInstances, ...) and exit within --hook-timeout. Exit-code contract (session spawns): 0 = success (no-op); 1 = retryable failure (backoff); >=2 = non-retryable (circuit-break); stderr tail is forwarded as the nack error. The last stderr line that starts with \"user-message: \" is also sent, for the session's user. Standby (--min-idle) spawns: any non-zero exit is logged locally and re-requested after the lease."
- **Options** (condensed; full text in captured help):

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `--api-url` | `<url>` | API base URL | `https://api.anthropic.com` | Stated in help |
| `--environment-secret-file` | `<path>` | Path to environment secret file (deprecated aliases --pool-secret-file / SELF_HOSTED_RUNNER_POOL_SECRET) | Unknown | |
| `--hooks-dir` | `<path>` | Directory containing the spawn-runner hook | Unknown | REQUIRED |
| `--hook-concurrency` | `<n>` | Max spawn-runner hooks running in parallel; also caps hints claimed per poll | `4` | Stated in help |
| `--hook-timeout` | `<sec>` | SIGTERM the hook after <sec> seconds | `60` | Stated in help |
| `--hook-label` | `<label>=<values>` | Hand this entry of a session's metadata to the hook as CLAUDE_RUNNER_META_<LABEL>. <values>: words (size=small,large) or a range of whole numbers (cpus=1..64). Repeatable; --min-idle must be 0 | Unknown | Repeatable |
| `--expected-spawn-seconds` | `<n>` | p99 boot time for runners this orchestrator spawns; sent on every Poll as the server-side lease. HA replicas MUST use the same value | `120` | Stated in help |
| `--min-idle` | `<n>` | Keep at least <n> idle slots free; the server mints standby work_orders for the gap on every Poll | `0` (disabled) | Stated in help |
| `--scm-connector-host` | `<h[:p]>` | GHES hostname to forward to (port defaults to 443). Setting this enables the standing SCM connector tunnel | Unknown | Optional |
| `--scm-connector-id` | `<n>` | ghe_configurations.id for this org | Unknown | REQUIRED with --scm-connector-host |
| `--scm-connector-provider` | `<s>` | Provider slug | `ghe` | Stated in help |
| `--scm-connector-ca-file` | `<path>` | Extra CA bundle (PEM) for TLS to the GHES host | Unknown | |
| `--scm-connector-host-rewrite` | `<from>=<to_host:to_port>` | e2e only — redirect the TCP connect while keeping Host/SNI as --scm-connector-host | Unknown | |
| `--shutdown-drain-sec` | `<n>` | On SIGTERM, stop polling but give the poll in flight and the running hooks up to <n> seconds to end before they are stopped. SIGINT, or a second SIGTERM, stops them at once | `0` | Set to at least --hook-timeout + 10 |
| `--health-port` | `<port>` | Port for /healthz HTTP listener. ALWAYS returns 200 (liveness); body carries readiness/alerting fields. 0 disables | `8080` | Env: SELF_HOSTED_RUNNER_HEALTH_PORT |
| `--health-host` | `127.0.0.1` | Serve /healthz and /metrics on 127.0.0.1 only. No other value is accepted. Default: every network interface, as probes and Prometheus over the network need | every interface; 127.0.0.1 accepted | Unusual fixed-value flag |
| `--log-level` | `<level>` | Log level: info or debug | `info` | Choices: info, debug |
| `--agent-proxy-url` | `<url>` | Agent proxy for the runners the spawn-runner hook starts; passed to the hook as SELF_HOSTED_RUNNER_AGENT_PROXY_URL and checked | Unknown | |
| `--no-agent-proxy-session-tokens` | — | The runners' option of that name, passed to the hook the same way | Unknown | |
| `--debug-dir` | `<path>` | DEV ONLY — writes each work-order JWT + decoded JSON + hook stderr to <dir>/<jti>.{jwt,json,stderr}. Auto-pruned after 5m | Unknown | Debug only |
| `--help`, `-h` | — | Show this help message | — | |

### claude setup-token

- **Path**: `claude setup-token [options]`
- **Purpose**: "Set up a long-lived authentication token (requires Claude subscription)".
- **Options**: only `-h, --help`.
- `[docs-only]` behavior: generates a long-lived OAuth token for CI and scripts; prints the token to the terminal without saving it.

### claude stop (alias: kill)

- **Path**: `claude stop <id>` (alias `claude kill <id>` per root help `stop|kill <id>`).
- **Purpose** (minimal help style): "Stop a background session. Its conversation is kept; resume it later with `claude attach <id>`."
- **Arguments**: `<id>` (required).
- **Options**: none listed (no Options section in help).
- Alias captured separately: `claude kill --help` prints byte-identical output (exit 0).

### claude ultrareview

- **Path**: `claude ultrareview [target] [options]`
- **Purpose**: "Run a cloud-hosted multi-agent code review of the current branch (or a PR number / base branch) and print the findings".
- **Arguments**: `[target]` (optional; PR number or base branch).
- **Options**:

| Option | Arguments | Description | Default | Notes |
| --- | --- | --- | --- | --- |
| `-h`, `--help` | — | Display help for command | — | |
| `--json` | — | Print the raw bugs.json payload instead of formatted findings | Unknown | |
| `--no-post` | — | Don't post the findings to the PR | Unknown | Help calls this "(the default)" |
| `--post` | — | Post the finished review's findings to the PR as you (PR targets only; one plain comment, not a review) | Unknown | |
| `--timeout` | `<minutes>` | Maximum minutes to wait for the review to finish | `45` | Help states "(default: 45)" |
| `--trust-workspace` | — | Trust the current folder for this run only, without asking (for scripts and CI). Takes no value: put a PR number or base branch before it. Use it only on folders you trust: the folder's git configuration and Claude Code project settings can run programs | Unknown | UNSAFE-adjacent |

- `[docs-only]` exit codes: 0 on success, 1 on failure. `--post`/`--no-post` require v2.1.227+.

### claude update (alias: upgrade)

- **Path**: `claude update|upgrade [options]`
- **Purpose**: "Check for updates and install if available; package-manager installs update through the package manager".
- **Options**: only `-h, --help`.
- Alias captured separately: `claude upgrade --help` prints byte-identical output (exit 0).

### claude plugins

- Alias of `claude plugin` — `claude plugins --help` prints byte-identical output to `claude plugin --help` (exit 0). No separate behavior documented.

## 8. Model and reasoning options

Everything below is from captured help unless marked `[docs-only]`.

- **Model selection**: root `--model <model>` — "Model for the current session. Use an alias for the latest model (e.g. 'fable', 'opus', or 'sonnet') or a model's full name." `[docs-only]` docs also show `haiku` as an alias and state `--model` overrides the `model` setting and the `ANTHROPIC_MODEL` environment variable.
- **Documented default model**: not found — neither the root help nor any captured subcommand help states a default model value.
- **Model listing command**: not found — no captured help exposes a command to list available models/aliases.
- **Effort/thinking**: root `--effort <level>` — "Effort level for the current session (low, medium, high, xhigh, max)". `[docs-only]` docs add a sixth value `ultracode` ("requests xhigh effort with ultracode turned on", requires v2.1.203+) and note available levels depend on the model. No separate "thinking" flags appear in captured help.
- **Fallback models**: `--fallback-model <model>` — "Models to fall back to when the main model is busy or unavailable (comma-separated, in order). The main model is tried again at the start of each turn."
- **Auto-compact window**: `--autocompact <auto|tokens>` — "Auto-compact window size (auto, or at least 100k tokens)".
- **Per-subcommand model flags**:
  - `claude agents --model <model>` — "Default model for sessions dispatched from agent view"; also `--effort <level>` for dispatched sessions.
  - `claude auto-mode critique --model <model>` — "Model to use".
  - `claude plugin eval --model <model>` — "Override model for all cases"; `--judge-model <model>` — "Override LLM-grader model (default: haiku)" (the only default model value stated in any captured help).
- `[docs-only]` **Advisor**: `--advisor <model>` enables the server-side advisor tool for the session with alias `fable`, `opus`, or `sonnet`, or a full model ID; not present in captured `--help`.

## 9. Permission and sandbox options

- **Permission modes**: root `--permission-mode <mode>` — help states choices: `acceptEdits`, `auto`, `bypassPermissions`, `manual`, `dontAsk`, `plan`. `[docs-only]` docs state `default` is also accepted (the help lists `manual` in place of `default`; both values work; `manual` selects the mode the UI labels Manual) and that the flag overrides the `defaultMode` setting.
- **Bypass flags** (UNSAFE / unrestricted — handle with care):
  - `--dangerously-skip-permissions` — documented effect (help, verbatim): "Bypass all permission checks. Recommended only for sandboxes with no internet access." What it does NOT guarantee: nothing in the captured help limits what tools may do once bypassed; the help's own restriction is only a recommendation about sandboxing. It is not recommended for unattended runs outside such sandboxes.
  - `--allow-dangerously-skip-permissions` — "Enable bypassing all permission checks as an option, without it being enabled by default. Recommended only for sandboxes with no internet access." (Makes bypass available, e.g. in the Shift+Tab mode cycle per docs, without starting in it.)
  - `claude agents` variants: `--dangerously-skip-permissions` ("Alias for --permission-mode bypassPermissions") and `--allow-dangerously-skip-permissions` ("Make bypass-permissions mode available to dispatched sessions without defaulting to it").
  - `[docs-only]` while bypassPermissions is in an interactive session's mode cycle, "most edits and commands Claude attempts in plan mode can run with no prompt, before you approve a plan".
- **Hardening flags** (restrictive, opposite direction):
  - `--restricted` — removes the built-in tools that run commands or code (Bash, PowerShell and the other code-running tools) and WebFetch unless `--tools` names them; ignores user, project and local settings files (managed settings and `--settings` still apply); starts no plugin language servers; confines file tools to the working directories; refuses bypassPermissions; lets only a person or the configured permission handler approve writes to settings, git and tool-configuration files.
  - `--safe-mode` — starts with all customizations disabled for troubleshooting; admin-managed settings and managed-plugin hooks still apply; auth, model selection, built-in tools and plugins, and permissions work normally. Sets CLAUDE_CODE_SAFE_MODE=1.
  - `--bare` — minimal mode skipping hooks, LSP, plugin sync, attribution, auto-memory, background prefetches, keychain reads, CLAUDE.md auto-discovery; sets CLAUDE_CODE_SIMPLE=1; strictly restricts Anthropic auth to ANTHROPIC_API_KEY or apiKeyHelper via --settings.
- **Tool allow/deny**:
  - `--allowedTools, --allowed-tools <tools...>` — tool names to allow (e.g. "Bash(git *) Edit").
  - `--disallowedTools, --disallowed-tools <tools...>` — tool names to deny (e.g. "Bash(git *) Edit").
  - `--tools <tools...>` — built-in tools to make available: `""` for none, `"default"` for the default set, or tool names.
- **Prompt answering in headless runs**: `--permission-prompts <target>` — who answers permission prompts with `--print`: `host` (default) or `none` ("nobody: anything that would prompt is denied automatically; the permission mode still decides everything else").
- **Sandboxing**: no dedicated sandbox flag in captured help; the closest are `--restricted` and the plugin-eval run sandbox described in `claude plugin eval --help` ("the run's sandboxing limits what a malicious plugin can reach but is not a guarantee").
- **Subcommand permission surfaces**: `claude agents --permission-mode` (default mode for dispatched sessions), `claude remote-control --permission-mode` (for new sessions; accepts `default` explicitly), `claude plugin eval --allow-tools` / `--disallow-tools` / `--trust-plugin`, `claude ultrareview --trust-workspace` ("Trust the current folder for this run only, without asking ... the folder's git configuration and Claude Code project settings can run programs").
- **Auto mode**: `claude auto-mode` group (config/critique/defaults/reset) inspects and resets the auto-mode classifier configuration; root `--permission-mode auto` starts a session in auto mode.
- `[docs-only]` **Permission prompt tool**: `--permission-prompt-tool` specifies an MCP tool to handle permission prompts in non-interactive mode (full name `mcp__<server>__<tool>`); not present in captured `--help`.
- **Do not** use `--dangerously-skip-permissions` for unattended runs except inside a no-internet sandbox; prefer `--permission-mode` with allow/deny lists and `--permission-prompts none` for headless runs.

## 10. Automation and structured output

- **Output formats**: `--output-format <format>` (only with `--print`): `text` (default), `json` (single result), `stream-json` (realtime streaming).
- **Input formats**: `--input-format <format>` (only with `--print`): `text` (default) or `stream-json` (realtime streaming input).
- **Stream enrichment**: `--include-partial-messages` (partial chunks; needs `--print` + stream-json), `--include-hook-events` (hook lifecycle events; needs stream-json), `--replay-user-messages` (needs stream-json in and out), `--forward-subagent-text` (needs `--print` + stream-json), `--verbose`.
- **Structured JSON validation**: `--json-schema <schema>` — JSON Schema for structured output validation (only with `--print`).
- **Budget/limits**: `--max-budget-usd <amount>` (only with `--print`); `[docs-only]` `--max-turns <n>` limits agentic turns in print mode.
- **Session identifiers for automation**: `--session-id <uuid>` (fixed ID), `-r/--resume [value]` (resume by ID or name), `-c/--continue`, `--fork-session`, `--bg` (prints the id that `attach`/`logs`/`stop`/`rm` take), `-n/--name`.
- **No-session persistence**: `--no-session-persistence` (only with `--print`).
- **JSON from subcommands** (all captured): `claude agents --json` (JSON array, works without a terminal), `claude auth status --json` (default output), `claude auto-mode config` and `auto-mode defaults` (print JSON), `claude plugin configure --json`, `claude plugin list --json` (+ `--available`, `--data-size` require it), `claude plugin disable/enable/install/uninstall/update --json` (one machine-readable result line), `claude plugin validate --json` (report as JSON), `claude plugin eval --json [path]` (full run result), `claude plugin marketplace add/list/remove/update --json`, `claude ultrareview --json` (raw bugs.json payload).
- **stdin**: the root positional `prompt`; with `--input-format stream-json` realtime streaming input is accepted. `[docs-only]` `cat file | claude -p "query"` piped-content pattern.
- **Hooks**: `--include-hook-events` surfaces hook events in stream-json output; `--bare` skips settings/plugin hooks (built-in features and organization-managed plugin hooks unaffected); `--safe-mode` disables customizations including hooks. `[docs-only]` print-mode hook triggers: `--init` (Setup hooks with `init` matcher), `--maintenance` (Setup hooks with `maintenance` matcher), `--init-only` (run Setup and SessionStart hooks then exit without a conversation).
- **Exit codes documented**:
  - Captured: every `--help`/`-h` invocation exited 0; bare `claude help` exited 1 (see Limitations). `claude plugin test` — "Exits 1 when a test fails". `claude plugin eval` — exit 1 if any case score is below `--threshold`; exit 2 if `--max-cost-usd` is hit. `claude plugin eval init -i` requires an interactive terminal.
  - `[docs-only]`: `claude auth status` exits 0 if logged in, 1 if not; plugin subcommands share exit codes 0 success / 1 failure (`validate` adds 2 for unexpected error); `claude ultrareview` exits 0 on success, 1 on failure; plugin JSON result contract on the last stdout line.

## 11. Limitations and unknowns

**(a) Confirmed via captured help** (all exit 0, stdout): the full root option table; all command/subcommand purposes, arguments and options shown in "Command reference"; aliases `plugins`, `kill`, `upgrade`, `i`, `new`, `autoremove`, `remove`, `rm` (marketplace); hidden commands `daemon`, `remote-control`/`rc`, `self-hosted-runner` (+ its `setup`/`doctor`/`orchestrator`); `claude -h` behaves identically to `claude --help` (byte-identical size); group-level `help` subcommands (`mcp help`, `auth help`, `auto-mode help`, `plugin help`, `plugin marketplace help`) print the group help, and `mcp help add` / `plugin help install` resolve leaf help.

**(b) Documented in official docs only** (https://code.claude.com/docs/en/cli-reference, /docs/en/plugins/cli-reference — not in any captured help):
- Commands: none left unverified — the docs-listed `daemon`, `remote-control`, `self-hosted-runner` were all confirmed present via help attempts. Docs also mention the daemon subcommands `logs`/`run`/`status`/`stop` (all present in `claude daemon --help` output) — but `daemon uninstall` appears only in the CLI's own help, not in the docs table.
- Flags: `--advisor <model>`, `--append-subagent-system-prompt`, `--append-subagent-system-prompt-file`, `--append-system-prompt-file`, `--channels`, `--correlation-id <id>`, `--dangerously-load-development-channels`, `--exec` (with `--bg`), `--init`, `--init-only`, `--maintenance`, `--max-turns <n>`, `--metadata <key=value>`, `--permission-prompt-tool`, `--ref <branch>`, `--remote` (deprecated alias of `--cloud`), `--rc` (alias of `--remote-control`), `--system-prompt-file`, `--teammate-mode`.
- Docs explicitly warn: "`claude --help` does not list every flag, so a flag's absence from `--help` does not mean it is unavailable."
- Behavioral notes: `--effort` also accepts `ultracode`; `--permission-mode` also accepts `default`; `auth status` exit codes/JSON fields; `ultrareview` exit codes; plugin exit-code contract and JSON result format; typo suggestion (`Did you mean claude update?`); trust-dialog and daemon-routing notes copied into "Execution overview".

**(c) Not found in CLI help** (do not assume the feature doesn't exist — phrase: "not exposed in CLI help"):
- `--enable-auto-mode` — docs say it was removed in v2.1.111 ("use `--permission-mode auto`"); it is not in captured help.
- Any default model name; any model-listing command; any dedicated "thinking budget" flag; exit-code tables for the root command; the `--rc` alias and the flags in list (b) — none appear in captured `--help` (flags cannot be safely probed without starting a session, which was out of scope).

**(d) Requires hands-on testing** (documented behavior claims that were not executed here): actual session start/stop, `--bg` background lifecycle, `--output-format json` payload shape, `--input-format stream-json` protocol, MCP server health checks, auth flows (`auth login` variants, `mcp login --no-browser`), `plugin eval` runs (costs money — spawns full `claude` children), `setup-token` token generation, `gateway` startup, `doctor` diagnostics, `purge` deletions.

**(e) Unknown/ambiguous**:
- Defaults marked `Unknown` in the tables (no default stated in help).
- `self-hosted-runner` options with "(present in help; see full help)" rows: the help text for those flags was captured but is highly infrastructure-specific; meanings condensed here, full verbatim text available in the transcript.
- Whether `claude daemon <sub>` accepts the group's `--json-path`/`--log-file` flags individually (only the group help was captured).

**Unusual findings**:
- All successful help output goes to **stdout**; the single failing invocation (bare `claude help`, exit 1) printed to **stderr**: `"help" isn't a Claude Code command, so this would have started a session. Claude Code stopped because output isn't going to a terminal and this folder isn't trusted, so no prompt could ask you to trust it. Nothing from this folder ran. For help, run claude --help. To start a session, run this at a terminal. If you trust this folder, add -p and a prompt instead: -p runs the folder's hooks and settings.` — i.e. bare `claude help` is NOT a help mechanism in 2.1.337; the string `help` is treated as a prompt.
- Five commands (`attach`, `logs`, `stop`, `rm`, `respawn`) print a minimal usage+description help with **no Options section** and no `-h` row.
- `claude daemon <sub> --help` ignores the subcommand and prints the group help (five identical 1086-byte outputs).
- `claude self-hosted-runner --help` prints ~41.7 KB of options but does NOT list its own `setup`/`doctor`/`orchestrator` subcommands; each still answers `--help` individually.
- `claude remote-control --help` uses a custom layout (not commander-style) where `-v` means verbose, unlike the root `-v` = version.
- Root `--version` prints `2.1.337 (Claude Code)`, exit 0, stdout.
- `[docs-only]` docs note a `--dangerously-skip-permissions daemon <subcommand>` routing quirk (see Execution overview).

## 12. Command coverage checklist

Status legend: `help-extracted` = help captured and parsed; `help-extracted (alternative mechanism)` = extracted via the group `help` subcommand or via the parent group's help output; `help failed` = invocation failed.

| Command | Help invocation(s) attempted | Status | Notes |
| --- | --- | --- | --- |
| `claude` (root) | `claude --help`; `claude -h` | help-extracted | exit 0, stdout; 66 options |
| `claude accept-program` | `claude accept-program --help` | help-extracted | `-h` only |
| `claude agents` | `claude agents --help` | help-extracted | 17 options; no child commands |
| `claude attach` | `claude attach --help` | help-extracted | minimal help, no options section |
| `claude auth` | `claude auth --help`; `claude auth help` | help-extracted | group |
| `claude auth login` | `claude auth login --help` | help-extracted | |
| `claude auth logout` | `claude auth logout --help` | help-extracted | |
| `claude auth status` | `claude auth status --help` | help-extracted | |
| `claude auth help` | `claude auth help` | help-extracted (alternative mechanism) | prints group help |
| `claude auto-mode` | `claude auto-mode --help`; `claude auto-mode help` | help-extracted | group |
| `claude auto-mode config` | `claude auto-mode config --help` | help-extracted | |
| `claude auto-mode critique` | `claude auto-mode critique --help` | help-extracted | |
| `claude auto-mode defaults` | `claude auto-mode defaults --help` | help-extracted | |
| `claude auto-mode reset` | `claude auto-mode reset --help` | help-extracted | |
| `claude auto-mode help` | `claude auto-mode help` | help-extracted (alternative mechanism) | prints group help |
| `claude daemon` | `claude daemon --help` | help-extracted | hidden (not in root help); custom help layout |
| `claude daemon run` | `claude daemon run --help` | help-extracted (alternative mechanism) | returns group help; purpose from group help |
| `claude daemon status` | `claude daemon status --help` | help-extracted (alternative mechanism) | returns group help; purpose from group help |
| `claude daemon logs` | `claude daemon logs --help` | help-extracted (alternative mechanism) | returns group help; purpose from group help |
| `claude daemon uninstall` | `claude daemon uninstall --help` | help-extracted (alternative mechanism) | returns group help; purpose from group help |
| `claude daemon stop` | `claude daemon stop --help` | help-extracted (alternative mechanism) | returns group help; `--any`, `--keep-workers` from group help |
| `claude doctor` | `claude doctor --help` | help-extracted | |
| `claude gateway` | `claude gateway --help` | help-extracted | |
| `claude import` | `claude import --help` | help-extracted | |
| `claude install` | `claude install --help` | help-extracted | |
| `claude logs` | `claude logs --help` | help-extracted | minimal help, no options section |
| `claude mcp` | `claude mcp --help`; `claude mcp help` | help-extracted | group, 11 children |
| `claude mcp add` | `claude mcp add --help`; `claude mcp help add` | help-extracted | 9 options + examples |
| `claude mcp add-from-claude-desktop` | `claude mcp add-from-claude-desktop --help` | help-extracted | |
| `claude mcp add-json` | `claude mcp add-json --help` | help-extracted | |
| `claude mcp get` | `claude mcp get --help` | help-extracted | |
| `claude mcp help` | `claude mcp help`; `claude mcp help add` | help-extracted (alternative mechanism) | prints group / leaf help |
| `claude mcp list` | `claude mcp list --help` | help-extracted | |
| `claude mcp login` | `claude mcp login --help` | help-extracted | |
| `claude mcp logout` | `claude mcp logout --help` | help-extracted | |
| `claude mcp remove` | `claude mcp remove --help` | help-extracted | |
| `claude mcp reset-project-choices` | `claude mcp reset-project-choices --help` | help-extracted | |
| `claude mcp serve` | `claude mcp serve --help` | help-extracted | |
| `claude plugin` | `claude plugin --help`; `claude plugin help`; `claude plugins --help` (alias) | help-extracted | group, 17 children |
| `claude plugin configure` | `claude plugin configure --help` | help-extracted | |
| `claude plugin details` | `claude plugin details --help` | help-extracted | |
| `claude plugin disable` | `claude plugin disable --help` | help-extracted | |
| `claude plugin enable` | `claude plugin enable --help` | help-extracted | |
| `claude plugin eval` | `claude plugin eval --help` | help-extracted | 24 options; child `init`; ~6.7 KB help |
| `claude plugin eval init` | `claude plugin eval init --help` | help-extracted | |
| `claude plugin help` | `claude plugin help`; `claude plugin help install` | help-extracted (alternative mechanism) | prints group / leaf help |
| `claude plugin init` | `claude plugin init --help` | help-extracted | alias `new` shown in usage |
| `claude plugin install` | `claude plugin install --help`; `claude plugin help install` | help-extracted | alias `i` shown in usage |
| `claude plugin list` | `claude plugin list --help` | help-extracted | |
| `claude plugin marketplace` | `claude plugin marketplace --help`; `claude plugin marketplace help` | help-extracted | group, 5 children |
| `claude plugin marketplace add` | `claude plugin marketplace add --help` | help-extracted | |
| `claude plugin marketplace help` | `claude plugin marketplace help` | help-extracted (alternative mechanism) | prints group help |
| `claude plugin marketplace list` | `claude plugin marketplace list --help` | help-extracted | |
| `claude plugin marketplace remove` | `claude plugin marketplace remove --help`; `claude plugin marketplace rm --help` (alias) | help-extracted | alias `rm`, byte-identical |
| `claude plugin marketplace update` | `claude plugin marketplace update --help` | help-extracted | |
| `claude plugin prune` | `claude plugin prune --help` | help-extracted | alias `autoremove` shown in usage |
| `claude plugin restore-set-aside` | `claude plugin restore-set-aside --help` | help-extracted | |
| `claude plugin tag` | `claude plugin tag --help` | help-extracted | |
| `claude plugin test` | `claude plugin test --help` | help-extracted | exit 1 on test failure |
| `claude plugin uninstall` | `claude plugin uninstall --help` | help-extracted | alias `remove` shown in usage |
| `claude plugin update` | `claude plugin update --help` | help-extracted | |
| `claude plugin validate` | `claude plugin validate --help` | help-extracted | |
| `claude purge` | `claude purge --help` | help-extracted | |
| `claude rc` | `claude rc --help` | help-extracted | alias of `remote-control`, byte-identical |
| `claude remote-control` | `claude remote-control --help` | help-extracted | hidden (not in root help); custom help layout |
| `claude respawn` | `claude respawn --help` | help-extracted | minimal help; `--all` only in usage line |
| `claude rm` | `claude rm --help` | help-extracted | minimal help; 2 options in help body |
| `claude self-hosted-runner` | `claude self-hosted-runner --help` | help-extracted | hidden (not in root help); ~41.7 KB, options only |
| `claude self-hosted-runner doctor` | `claude self-hosted-runner doctor --help` | help-extracted | not listed in parent help output |
| `claude self-hosted-runner orchestrator` | `claude self-hosted-runner orchestrator --help` | help-extracted | not listed in parent help output |
| `claude self-hosted-runner setup` | `claude self-hosted-runner setup --help` | help-extracted | not listed in parent help output |
| `claude setup-token` | `claude setup-token --help` | help-extracted | |
| `claude stop` | `claude stop --help`; `claude kill --help` (alias) | help-extracted | minimal help, no options section |
| `claude ultrareview` | `claude ultrareview --help` | help-extracted | |
| `claude update` | `claude update --help`; `claude upgrade --help` (alias) | help-extracted | alias `upgrade`, byte-identical |
| `claude help` (bare, not a command) | `claude help` | help failed | exit 1, stderr: "help" isn't a Claude Code command — treated as a prompt; folder not trusted, non-TTY |

Not attempted (safety): any invocation without a help/version argument, session starts, auth flows, `--version` on subcommands (no subcommand help advertises it).

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **84** (83 succeeded, 1 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ claude --version`

- Exit code: `0` · succeeded · duration 0.01 s · stdout 22 B · stderr 0 B

````text
2.1.337 (Claude Code)
````

`$ claude --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 22459 B · stderr 0 B

````text
Usage: claude [options] [command] [prompt]

Claude Code - starts an interactive session by default, use -p/--print for
non-interactive output

Arguments:
  prompt                                Your prompt

Options:
  --add-dir <directories...>            More directories Claude can access
  --agent <agent>                       Agent for the current session. Overrides
                                        the 'agent' setting.
  --agents <json-or-file>               JSON object defining custom agents, or
                                        with --print the path to a file that
                                        holds one (e.g. '{"reviewer":
                                        {"description": "Reviews code",
                                        "prompt": "You are a code reviewer"}}')
  --allow-dangerously-skip-permissions  Enable bypassing all permission checks
                                        as an option, without it being enabled
                                        by default. Recommended only for
                                        sandboxes with no internet access.
  --allowedTools, --allowed-tools <tools...>
      Comma or space-separated list of tool names to allow (e.g. "Bash(git *)
      Edit")
  --append-system-prompt <prompt>       Add text to the end of the default
                                        system prompt
  --autocompact <auto|tokens>           Auto-compact window size (auto, or at
                                        least 100k tokens)
  --ax-screen-reader                    Render screen-reader friendly output
                                        (flat text, no decorative borders or
                                        animations).
  --bg, --background                    Start the session in the background and
                                        return immediately. Prints the id that
                                        `claude attach`, `logs`, `stop` and `rm`
                                        take; `claude agents` lists them. With
                                        --resume <session-id>, continues that
                                        session in the background under the same
                                        ID, or starts a copy and says so when
                                        the session is already running
  --bare                                Minimal mode: skip hooks (those defined
                                        in settings and by installed plugins;
                                        features built into Claude Code and the
                                        hooks of your organization's managed
                                        plugins are unaffected), LSP, plugin
                                        sync, attribution, auto-memory,
                                        background prefetches, keychain reads,
                                        and CLAUDE.md auto-discovery. Sets
                                        CLAUDE_CODE_SIMPLE=1. Anthropic auth is
                                        strictly ANTHROPIC_API_KEY or
                                        apiKeyHelper via --settings (OAuth and
                                        keychain are never read). Third-party
                                        providers (Bedrock/Vertex/Foundry) use
                                        their own credentials. Skills still
                                        resolve via /skill-name. Explicitly
                                        provide context via:
                                        --system-prompt[-file],
                                        --append-system-prompt[-file], --add-dir
                                        (CLAUDE.md dirs), --mcp-config,
                                        --settings, --agents, --plugin-dir.
  --betas <betas...>                    Beta headers to include in API requests
                                        (API key users only)
  --brief                               Turn on the SendUserMessage tool, which
                                        Claude uses to message you
  --chrome                              Turn on Claude in Chrome
  --cloud [description|session_id|url]  Create a cloud session with the given
                                        description, or attach to an existing
                                        one by session ID or claude.ai/code URL
  -c, --continue                        Continue the most recent conversation in
                                        the current directory
  --dangerously-skip-permissions        Bypass all permission checks.
                                        Recommended only for sandboxes with no
                                        internet access.
  -d, --debug [filter]                  Enable debug mode with optional category
                                        filtering (e.g., --debug=hooks,mcp or
                                        --debug='!hooks,!mcp')
  --debug-file <path>                   Write debug logs to a specific file path
                                        (implicitly enables debug mode)
  --desktop                             Open in the Claude Desktop app instead
                                        of the terminal (with --continue or
                                        --resume <id> to pick the session)
  --disable-slash-commands              Disable all skills and commands
  --disallowedTools, --disallowed-tools <tools...>
      Comma or space-separated list of tool names to deny (e.g. "Bash(git *)
      Edit")
  --effort <level>                      Effort level for the current session
                                        (low, medium, high, xhigh, max)
  --environment <environment_id>        Create a new cloud session that runs on
                                        the given self-hosted environment
                                        (ccpool_...).
  --exclude-dynamic-system-prompt-sections
      Move per-machine sections (cwd, env info, memory paths, git status) from
      the system prompt into the first user message. Improves cross-user
      prompt-cache reuse. Only applies with the default system prompt (ignored
      with --system-prompt). (default: false)
  --fallback-model <model>              Models to fall back to when the main
                                        model is busy or unavailable
                                        (comma-separated, in order). The main
                                        model is tried again at the start of
                                        each turn.
  --file <specs...>                     Files to download at startup. Format:
                                        file_id:relative_path (e.g., --file
                                        file_abc:doc.txt file_def:img.png)
  --fork-session                        When resuming, create a new session ID
                                        instead of reusing the original (use
                                        with --resume or --continue)
  --forward-subagent-text               Forward subagent text and thinking
                                        blocks as assistant/user messages with
                                        parent_tool_use_id set (only works with
                                        --print and --output-format=stream-json)
  --from-pr [value]                     Resume a session linked to a PR by
                                        number or URL, or pick from a list
                                        (optionally with a search term)
  -h, --help                            Display help for command
  --ide                                 Automatically connect to IDE on startup
                                        if exactly one valid IDE is available
  --include-hook-events                 Include all hook lifecycle events in the
                                        output stream (only works with
                                        --output-format=stream-json)
  --include-partial-messages            Include partial message chunks as they
                                        arrive (only works with --print and
                                        --output-format=stream-json)
  --input-format <format>               Input format (only works with --print):
                                        "text" (default), or "stream-json"
                                        (realtime streaming input) (choices:
                                        "text", "stream-json")
  --json-schema <schema>                JSON Schema for structured output
                                        validation (only works with --print).
                                        Example:
                                        {"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}
  --max-budget-usd <amount>             Maximum dollar amount to spend on API
                                        calls (only works with --print)
  --mcp-config <configs...>             Load MCP servers from JSON files or
                                        strings (space-separated)
  --model <model>                       Model for the current session. Use an
                                        alias for the latest model (e.g.
                                        'fable', 'opus', or 'sonnet') or a
                                        model's full name.
  -n, --name <name>                     Set a display name for this session
                                        (shown in the prompt box, /resume
                                        picker, and terminal title). Also names
                                        a new cloud session.
  --no-chrome                           Turn off Claude in Chrome
  --no-session-persistence              Don't save sessions to disk; they can't
                                        be resumed (only works with --print)
  --output-format <format>              Output format (only works with --print):
                                        "text" (default), "json" (single
                                        result), or "stream-json" (realtime
                                        streaming) (choices: "text", "json",
                                        "stream-json")
  --permission-mode <mode>              Permission mode to use for the session
                                        (choices: "acceptEdits", "auto",
                                        "bypassPermissions", "manual",
                                        "dontAsk", "plan")
  --permission-prompts <target>         Who answers permission prompts with
                                        --print: "host" (the SDK host or
                                        --permission-prompt-tool) or "none"
                                        (nobody: anything that would prompt is
                                        denied automatically; the permission
                                        mode still decides everything else)
                                        (choices: "host", "none", default:
                                        "host")
  --plugin-dir <path>                   Load a plugin from a directory or .zip
                                        for this session only; a folder of
                                        plugins loads each child (repeatable:
                                        --plugin-dir A --plugin-dir B.zip)
                                        (default: [])
  --plugin-url <url>                    Fetch a plugin .zip from a URL for this
                                        session only (repeatable: --plugin-url A
                                        --plugin-url B) (default: [])
  -p, --print                           Print response and exit (useful for
                                        pipes). Note: The workspace trust dialog
                                        is skipped when Claude is run in
                                        non-interactive mode (via -p, or when
                                        stdout is not a TTY, e.g. piped or
                                        redirected output). Only use this in
                                        directories you trust. Settings files
                                        that fail validation are silently
                                        ignored in this mode (no error dialog is
                                        shown).
  --prompt-suggestions [value]          Turn on prompt suggestions. In print/SDK
                                        mode, sends a prompt_suggestion message
                                        after each turn with a predicted next
                                        user prompt (choices: "true", "false",
                                        "1", "0", "yes", "no", "on", "off",
                                        preset: "true")
  --remote-control [name]               Start an interactive session with Remote
                                        Control enabled (optionally named)
  --remote-control-session-name-prefix <prefix>
      Prefix for auto-generated Remote Control session names (default: hostname)
  --replay-user-messages                Re-emit user messages from stdin back on
                                        stdout for acknowledgment (only works
                                        with --input-format=stream-json and
                                        --output-format=stream-json)
  --restricted                          Restricted mode: removes the built-in
                                        tools that run commands or code (Bash,
                                        PowerShell and the other code-running
                                        tools) and WebFetch unless --tools names
                                        them, and ignores user, project and
                                        local settings files (managed settings
                                        and --settings still apply; add
                                        --strict-mcp-config to skip MCP servers
                                        too). Also starts no plugin language
                                        servers, confines the file tools to the
                                        working directories (--add-dir
                                        included), refuses bypassPermissions,
                                        and lets only a person or the configured
                                        permission handler approve writes to
                                        settings, git and tool-configuration
                                        files.
  -r, --resume [value]                  Resume a conversation by session ID or
                                        name, or pick from a list (optionally
                                        with a search term)
  --safe-mode                           Start with all customizations
                                        (CLAUDE.md, skills, installed plugins,
                                        hooks, MCP servers, custom commands and
                                        agents, output styles, workflows, custom
                                        themes, keybindings, and more) disabled
                                        — useful for troubleshooting a broken
                                        configuration. Admin-managed (policy)
                                        settings and the hooks of managed
                                        plugins still apply. Auth, model
                                        selection, built-in tools and plugins,
                                        and permissions work normally. Sets
                                        CLAUDE_CODE_SAFE_MODE=1.
  --session-id <uuid>                   Use a specific session ID for the
                                        conversation (must be a valid UUID)
  --setting-sources <sources>           Comma-separated list of setting sources
                                        to load (user, project, local).
  --settings <file-or-json>             Settings file or JSON string to load
                                        more settings from
  --strict-mcp-config                   Only use MCP servers from --mcp-config,
                                        ignoring all other MCP configurations
  --system-prompt <prompt>              System prompt to use for the session
  --system-prompt-snapshot <on|off>     Record the system prompt once per
                                        conversation and reuse it verbatim on
                                        every request and resume. on (the
                                        default, except under --bare outside
                                        cloud and background sessions): the
                                        prompt is rendered on the conversation's
                                        first request — a --system-prompt or
                                        --append-system-prompt included — sent,
                                        and recorded; every later request and
                                        resume sends the record as-is, even when
                                        a later launch passes different text,
                                        until the conversation is compacted.
                                        off: never record; the prompt is
                                        rendered fresh every request (for
                                        iterating on prompt text). (choices:
                                        "on", "off")
  --teleport [session]                  Resume a teleport session, optionally
                                        specify session ID
  --tmux                                Create a tmux session for the worktree
                                        (requires --worktree). Uses iTerm2
                                        native panes when available; use
                                        --tmux=classic for traditional tmux.
  --tools <tools...>                    Built-in tools to make available: "" for
                                        none, "default" for the default set, or
                                        tool names (e.g. "Bash,Edit,Read")
  --verbose                             Override the verbose setting
  -v, --version                         Output the version number
  -w, --worktree [name]                 Create a git worktree for this session
                                        (optionally named)

Commands:
  accept-program [path]                 Let Claude Code run a moved or newly
                                        installed program, such as git or bwrap.
                                        With no path, list what changed.
  agents [options]                      Manage background agents
  attach <id|name>                      Open a background session in this
                                        terminal. <id> is the short id that
                                        `claude --bg` prints and `claude agents`
                                        lists. Part of the session name works
                                        too
  auth                                  Manage authentication
  auto-mode                             Inspect or reset auto mode configuration
  doctor                                Check the health of your Claude Code
                                        installation. Reads settings files in
                                        the current directory without a trust
                                        prompt.
  gateway [options]                     Run the enterprise auth/telemetry
                                        gateway
  import [options] [source]             Import config from another AI coding
                                        agent into Claude Code
  install [options] [target]            Install the Claude Code native build.
                                        Use [target] to pick a version (stable,
                                        latest, or a version number)
  logs <id|name>                        Print a background session's recent
                                        terminal output
  mcp                                   Configure and manage MCP servers
  plugin|plugins                        Manage Claude Code plugins
  purge [options] [path]                Delete a project's Claude Code data
                                        (transcripts, tasks, file history, and
                                        its entry in ~/.claude.json) from this
                                        computer only
  respawn [options] [id]                Restart a background session, or all of
                                        them with --all, so it runs the current
                                        Claude Code version
  rm <id>                               If it's safe, remove a background
                                        session from the list and delete its
                                        worktree. Its conversation is kept:
                                        `claude --resume` lists it. Works on
                                        sessions that have already exited
  setup-token                           Set up a long-lived authentication token
                                        (requires Claude subscription)
  stop|kill <id>                        Stop a background session. Its
                                        conversation is kept: `claude attach
                                        <id>` opens it again, `claude --resume`
                                        works once it is stopped
  ultrareview [options] [target]        Run a cloud-hosted multi-agent code
                                        review of the current branch (or a PR
                                        number / base branch) and print the
                                        findings
  update|upgrade                        Check for updates and install if
                                        available; package-manager installs
                                        update through the package manager
````

`$ claude agents --help`

- Exit code: `0` · succeeded · duration 0.18 s · stdout 2761 B · stderr 0 B

````text
Usage: claude agents [options]

Manage background agents

Options:
  --add-dir <directory>                 Another directory Claude can access in
                                        dispatched sessions (repeatable)
  --agent <agent>                       Default agent for sessions dispatched
                                        from agent view. Overrides the 'agent'
                                        setting.
  --all                                 With --json: also include completed
                                        background sessions
  --allow-dangerously-skip-permissions  Make bypass-permissions mode available
                                        to dispatched sessions without
                                        defaulting to it
  --cwd <path>                          Show only background sessions started
                                        under <path>
  --dangerously-skip-permissions        Alias for --permission-mode
                                        bypassPermissions
  --effort <level>                      Default effort level for sessions
                                        dispatched from agent view
  -h, --help                            Display help for command
  --json                                Print active sessions (interactive and
                                        background) as a JSON array and exit
                                        (for scripts; works without a terminal)
  --mcp-config <config>                 MCP server configuration to apply to
                                        dispatched sessions (repeatable)
  --model <model>                       Default model for sessions dispatched
                                        from agent view
  --permission-mode <mode>              Default permission mode for sessions
                                        dispatched from agent view
  --plugin-dir <path>                   Load plugins from this directory for the
                                        agent view and dispatched sessions; a
                                        folder of plugins loads each child
                                        (repeatable)
  --restricted                          Start dispatched sessions in restricted
                                        mode
  --setting-sources <sources>           Comma-separated list of setting sources
                                        to load (user, project, local).
  --settings <file-or-json>             Settings file or JSON string to apply to
                                        the agent view and dispatched sessions
  --strict-mcp-config                   Only use MCP servers from --mcp-config
                                        in dispatched sessions
````

`$ claude auth --help`

- Exit code: `0` · succeeded · duration 0.13 s · stdout 330 B · stderr 0 B

````text
Usage: claude auth [options] [command]

Manage authentication

Options:
  -h, --help        Display help for command

Commands:
  help [command]    display help for command
  login [options]   Sign in to your Anthropic account
  logout [options]  Log out from your Anthropic account
  status [options]  Show authentication status
````

`$ claude auto-mode --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 670 B · stderr 0 B

````text
Usage: claude auto-mode [options] [command]

Inspect or reset auto mode configuration

Options:
  -h, --help          Display help for command

Commands:
  config              Print the auto mode config in use as JSON: your settings
                      where set, defaults otherwise
  critique [options]  Get AI feedback on your custom auto mode rules
  defaults [options]  Print the default auto mode environment, allow, soft_deny,
                      and hard_deny rules as JSON
  help [command]      display help for command
  reset [options]     Reset auto mode to its defaults by removing the autoMode
                      section from your user settings file
````

`$ claude doctor --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 202 B · stderr 0 B

````text
Usage: claude doctor [options]

Check the health of your Claude Code installation. Reads settings files in the
current directory without a trust prompt.

Options:
  -h, --help  Display help for command
````

`$ claude accept-program --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 207 B · stderr 0 B

````text
Usage: claude accept-program [options] [path]

Let Claude Code run a moved or newly installed program, such as git or bwrap.
With no path, list what changed.

Options:
  -h, --help  Display help for command
````

`$ claude attach --help`

- Exit code: `0` · succeeded · duration 0.36 s · stdout 261 B · stderr 0 B

````text
Usage: claude attach <id|name>

  Open the background session in this terminal. ← returns to agent view, Ctrl+Z drops back to your shell. The session keeps running either way. Part of the session name works in place of the id. Put a name with spaces in quotes.
````

`$ claude gateway --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 319 B · stderr 0 B

````text
Usage: claude gateway [options]

Run the enterprise auth/telemetry gateway

Options:
  --check <checks...>  Run these checks (comma or space-separated) and exit
                       without starting. Available: config
  --config <path>      Path to gateway YAML config
  -h, --help           Display help for command
````

`$ claude import --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 424 B · stderr 0 B

````text
Usage: claude import [options] [source]

Import config from another AI coding agent into Claude Code

Arguments:
  source      Which agent to import from (codex, gemini, cursor)

Options:
  --dry-run   Show what would be imported without writing anything
  -h, --help  Display help for command
  --yes       Skip the interactive picker. In non-interactive mode, pass
              --yes=<digest> from the `/import` preview.
````

`$ claude install --help`

- Exit code: `0` · succeeded · duration 0.5 s · stdout 246 B · stderr 0 B

````text
Usage: claude install [options] [target]

Install the Claude Code native build. Use [target] to pick a version (stable,
latest, or a version number)

Options:
  --force     Install even if already installed
  -h, --help  Display help for command
````

`$ claude logs --help`

- Exit code: `0` · succeeded · duration 0.13 s · stdout 172 B · stderr 0 B

````text
Usage: claude logs <id|name>

  Print the background session's recent terminal output. Part of the session name works in place of the id. Put a name with spaces in quotes.
````

`$ claude mcp --help`

- Exit code: `0` · succeeded · duration 0.23 s · stdout 2501 B · stderr 0 B

````text
Usage: claude mcp [options] [command]

Configure and manage MCP servers

Options:
  -h, --help                            Display help for command

Commands:
  add [options] <name> <commandOrUrl> [args...]
      Add an MCP server
  add-from-claude-desktop [options]     Import MCP servers from Claude Desktop
                                        (Mac and WSL only)
  add-json [options] <name> <json>      Add an MCP server (stdio, SSE, HTTP, or
                                        WebSocket) with a JSON string, or - to
                                        read it from stdin
  get <name>                            Get details about an MCP server.
                                        Unapproved .mcp.json servers are shown
                                        as ⏸ Pending approval and not connected
                                        to; approved servers are health-checked
                                        unless disabled for this project. In a
                                        folder you have not trusted, user,
                                        plugin, and managed stdio servers are
                                        not started and show Not checked.
  help [command]                        display help for command
  list                                  List configured MCP servers. Unapproved
                                        .mcp.json servers are shown as ⏸ Pending
                                        approval and not connected to; approved
                                        servers are health-checked unless
                                        disabled for this project. In a folder
                                        you have not trusted, user, plugin, and
                                        managed stdio servers are not started
                                        and show Not checked.
  login [options] <name>                Authenticate with an MCP server (HTTP,
                                        SSE, or claude.ai connector)
  logout <name>                         Clear stored OAuth credentials for an
                                        MCP server
  remove [options] <name>               Remove an MCP server
  reset-project-choices                 Reset all approved and rejected
                                        project-scoped (.mcp.json) servers
                                        within this project
  serve [options]                       Start the Claude Code MCP server
````

`$ claude plugin --help`

- Exit code: `0` · succeeded · duration 0.35 s · stdout 4035 B · stderr 0 B

````text
Usage: claude plugin|plugins [options] [command]

Manage Claude Code plugins

Options:
  -h, --help                            Display help for command

Commands:
  configure [options] <plugin>          Show a plugin's options and which are
                                        unset, or save values from stdin with
                                        --values-stdin
  details [options] <name>              Show a plugin's component inventory and
                                        projected token cost
  disable [options] [plugin]            Disable an enabled plugin
  enable [options] <plugin>             Enable a disabled plugin
  eval [options] [target]               Run eval cases (<eval dir>/**/case.yaml
                                        or prompt.md + graders/*.md; the eval
                                        dir is evals/ unless --eval-dir or the
                                        manifest says otherwise) against a
                                        plugin and report scored results. Target
                                        is a path, a plugin name, or a
                                        `plugin@marketplace` id — installed and
                                        skills-dir plugins both resolve (and add
                                        a no-plugin baseline arm). It loads the
                                        plugin and runs its eval suite (prompts,
                                        graders; scaffold scripts and real MCP
                                        servers only when you opt in) on your
                                        machine, as you: only evaluate plugins
                                        you trust — the run's sandboxing limits
                                        what a malicious plugin can reach but is
                                        not a guarantee, and a bundled suite
                                        passing is not a security vetting. The
                                        first run in an untrusted plugin
                                        directory asks you to confirm
                                        (--trust-plugin answers for CI)
  help [command]                        display help for command
  init|new [options] <name>             Scaffold a new plugin at
                                        ~/.claude/skills/<name>/ (auto-loads
                                        next session as <name>@skills-dir)
  install|i [options] <plugin>          Install a plugin from available
                                        marketplaces (use plugin@marketplace for
                                        specific marketplace)
  list [options]                        List installed plugins
  marketplace                           Manage Claude Code marketplaces
  prune|autoremove [options]            Remove auto-installed dependencies that
                                        are no longer needed
  restore-set-aside [options] <plugin>  Give a plugin id back the options and
                                        secrets set aside when a marketplace
                                        your organization declares replaced
                                        another source
  tag [options] [path]                  Create a {name}--v{version} git tag for
                                        a plugin release, validating that
                                        plugin.json and any enclosing
                                        marketplace entry agree
  test [dir]                            Run a mod's tests
  uninstall|remove [options] <plugin>   Uninstall an installed plugin
  update [options] <plugin>             Update a plugin to the latest version
                                        (restart required to apply)
  validate [options] <path>             Validate a plugin or marketplace
                                        manifest, or the skills, agents, and
                                        commands in a directory
````

`$ claude purge --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 472 B · stderr 0 B

````text
Usage: claude purge [options] [path]

Delete a project's Claude Code data (transcripts, tasks, file history, and its
entry in ~/.claude.json) from this computer only

Options:
  --all              Delete data for every project (can't be used with [path])
  --dry-run          List what would be deleted without deleting anything
  -h, --help         Display help for command
  -i, --interactive  Ask before deleting each item
  -y, --yes          Skip confirmation prompt
````

`$ claude respawn --help`

- Exit code: `0` · succeeded · duration 0.27 s · stdout 124 B · stderr 0 B

````text
Usage: claude respawn <id>|--all

  Restart a background session (or all of them) so it picks up the current Claude binary.
````

`$ claude rm --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 892 B · stderr 0 B

````text
Usage: claude rm <id> [--discard-unpushed <commit>@<worktree-id>] [--force-remove-worktree <worktree-id>]

  If it's safe, remove a background session from the list and delete its worktree. Its conversation is kept: `claude --resume` lists it. Unlike `stop`, works on already-exited sessions.
  --discard-unpushed <commit>@<worktree-id>  also discard the worktree's unpushed commits (and any uncommitted changes) while it is still the same worktree at that commit — pass the value a previous 'claude rm <id>' reported
  --force-remove-worktree <worktree-id>      delete the worktree directory even though the WorktreeRemove hook or git couldn't remove it (its repository must list it as a worktree, or have dropped it in a removal that couldn't delete it; no uncommitted changes to tracked files, submodules included; the branch is kept) — pass the value a previous 'claude rm <id>' reported
````

`$ claude setup-token --help`

- Exit code: `0` · succeeded · duration 0.44 s · stdout 158 B · stderr 0 B

````text
Usage: claude setup-token [options]

Set up a long-lived authentication token (requires Claude subscription)

Options:
  -h, --help  Display help for command
````

`$ claude stop --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 123 B · stderr 0 B

````text
Usage: claude stop <id>

  Stop a background session. Its conversation is kept; resume it later with `claude attach <id>`.
````

`$ claude ultrareview --help`

- Exit code: `0` · succeeded · duration 0.12 s · stdout 1030 B · stderr 0 B

````text
Usage: claude ultrareview [target] [options]

Run a cloud-hosted multi-agent code review of the current branch (or a PR number
/ base branch) and print the findings

Options:
  -h, --help           Display help for command
  --json               Print the raw bugs.json payload instead of formatted
                       findings
  --no-post            Don't post the findings to the PR (the default)
  --post               Post the finished review's findings to the PR as you (PR
                       targets only; one plain comment, not a review)
  --timeout <minutes>  Maximum minutes to wait for the review to finish
                       (default: 45)
  --trust-workspace    Trust the current folder for this run only, without
                       asking (for scripts and CI). Takes no value: put a PR
                       number or base branch before it. Use it only on folders
                       you trust: the folder's git configuration and Claude Code
                       project settings can run programs
````

`$ claude update --help`

- Exit code: `0` · succeeded · duration 0.11 s · stdout 193 B · stderr 0 B

````text
Usage: claude update|upgrade [options]

Check for updates and install if available; package-manager installs update
through the package manager

Options:
  -h, --help  Display help for command
````

`$ claude plugins --help`

- Exit code: `0` · succeeded · duration 0.13 s · stdout 4035 B · stderr 0 B

````text
Usage: claude plugin|plugins [options] [command]

Manage Claude Code plugins

Options:
  -h, --help                            Display help for command

Commands:
  configure [options] <plugin>          Show a plugin's options and which are
                                        unset, or save values from stdin with
                                        --values-stdin
  details [options] <name>              Show a plugin's component inventory and
                                        projected token cost
  disable [options] [plugin]            Disable an enabled plugin
  enable [options] <plugin>             Enable a disabled plugin
  eval [options] [target]               Run eval cases (<eval dir>/**/case.yaml
                                        or prompt.md + graders/*.md; the eval
                                        dir is evals/ unless --eval-dir or the
                                        manifest says otherwise) against a
                                        plugin and report scored results. Target
                                        is a path, a plugin name, or a
                                        `plugin@marketplace` id — installed and
                                        skills-dir plugins both resolve (and add
                                        a no-plugin baseline arm). It loads the
                                        plugin and runs its eval suite (prompts,
                                        graders; scaffold scripts and real MCP
                                        servers only when you opt in) on your
                                        machine, as you: only evaluate plugins
                                        you trust — the run's sandboxing limits
                                        what a malicious plugin can reach but is
                                        not a guarantee, and a bundled suite
                                        passing is not a security vetting. The
                                        first run in an untrusted plugin
                                        directory asks you to confirm
                                        (--trust-plugin answers for CI)
  help [command]                        display help for command
  init|new [options] <name>             Scaffold a new plugin at
                                        ~/.claude/skills/<name>/ (auto-loads
                                        next session as <name>@skills-dir)
  install|i [options] <plugin>          Install a plugin from available
                                        marketplaces (use plugin@marketplace for
                                        specific marketplace)
  list [options]                        List installed plugins
  marketplace                           Manage Claude Code marketplaces
  prune|autoremove [options]            Remove auto-installed dependencies that
                                        are no longer needed
  restore-set-aside [options] <plugin>  Give a plugin id back the options and
                                        secrets set aside when a marketplace
                                        your organization declares replaced
                                        another source
  tag [options] [path]                  Create a {name}--v{version} git tag for
                                        a plugin release, validating that
                                        plugin.json and any enclosing
                                        marketplace entry agree
  test [dir]                            Run a mod's tests
  uninstall|remove [options] <plugin>   Uninstall an installed plugin
  update [options] <plugin>             Update a plugin to the latest version
                                        (restart required to apply)
  validate [options] <path>             Validate a plugin or marketplace
                                        manifest, or the skills, agents, and
                                        commands in a directory
````

`$ claude kill --help`

- Exit code: `0` · succeeded · duration 0.1 s · stdout 123 B · stderr 0 B

````text
Usage: claude stop <id>

  Stop a background session. Its conversation is kept; resume it later with `claude attach <id>`.
````

`$ claude upgrade --help`

- Exit code: `0` · succeeded · duration 0.11 s · stdout 193 B · stderr 0 B

````text
Usage: claude update|upgrade [options]

Check for updates and install if available; package-manager installs update
through the package manager

Options:
  -h, --help  Display help for command
````

`$ claude mcp add --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 1749 B · stderr 0 B

````text
Usage: claude mcp add [options] <name> <commandOrUrl> [args...]

Add an MCP server to Claude Code.

Examples:
  # Add HTTP server:
  claude mcp add --transport http sentry https://mcp.sentry.dev/mcp

  # Add HTTP server with headers:
  claude mcp add --transport http corridor https://app.corridor.dev/api/mcp --header "Authorization: Bearer ..."

  # Add stdio server with environment variables:
  claude mcp add my-server -e API_KEY=xxx -- node ./my-server.js

  # Add stdio server with subprocess flags:
  claude mcp add my-server -- my-command --some-flag arg1

  # Add HTTP server as a claude.ai connector:
  claude mcp add --web notion https://mcp.notion.com/mcp

Options:
  --callback-port <port>       Fixed port for OAuth callback (for servers
                               requiring pre-registered redirect URIs)
  --client-id <clientId>       OAuth client ID for HTTP/SSE servers
  --client-secret              Prompt for OAuth client secret (or set
                               MCP_CLIENT_SECRET env var)
  -e, --env <env...>           Set environment variables (e.g. -e KEY=value)
  -H, --header <header...>     Set headers for HTTP/SSE servers, repeat for more
                               (e.g. -H "X-Api-Key: abc123")
  -h, --help                   Display help for command
  -s, --scope <scope>          Configuration scope (local, user, or project)
                               (default: "local")
  -t, --transport <transport>  Transport type (stdio, sse, http). Defaults to
                               stdio.
  --web                        Add the server to claude.ai as a connector, not
                               to your Claude Code config (needs a claude.ai
                               sign-in on a paid plan)
````

`$ claude mcp add-from-claude-desktop --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 280 B · stderr 0 B

````text
Usage: claude mcp add-from-claude-desktop [options]

Import MCP servers from Claude Desktop (Mac and WSL only)

Options:
  -h, --help           Display help for command
  -s, --scope <scope>  Configuration scope (local, user, or project) (default:
                       "local")
````

`$ claude mcp add-json --help`

- Exit code: `0` · succeeded · duration 0.15 s · stdout 431 B · stderr 0 B

````text
Usage: claude mcp add-json [options] <name> <json>

Add an MCP server (stdio, SSE, HTTP, or WebSocket) with a JSON string, or - to
read it from stdin

Options:
  --client-secret      Prompt for OAuth client secret (or set MCP_CLIENT_SECRET
                       env var)
  -h, --help           Display help for command
  -s, --scope <scope>  Configuration scope (local, user, or project) (default:
                       "local")
````

`$ claude mcp get --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 387 B · stderr 0 B

````text
Usage: claude mcp get [options] <name>

Get details about an MCP server. Unapproved .mcp.json servers are shown as ⏸
Pending approval and not connected to; approved servers are health-checked
unless disabled for this project. In a folder you have not trusted, user,
plugin, and managed stdio servers are not started and show Not checked.

Options:
  -h, --help  Display help for command
````

`$ claude mcp list --help`

- Exit code: `0` · succeeded · duration 0.23 s · stdout 377 B · stderr 0 B

````text
Usage: claude mcp list [options]

List configured MCP servers. Unapproved .mcp.json servers are shown as ⏸ Pending
approval and not connected to; approved servers are health-checked unless
disabled for this project. In a folder you have not trusted, user, plugin, and
managed stdio servers are not started and show Not checked.

Options:
  -h, --help  Display help for command
````

`$ claude mcp login --help`

- Exit code: `0` · succeeded · duration 0.27 s · stdout 343 B · stderr 0 B

````text
Usage: claude mcp login [options] <name>

Authenticate with an MCP server (HTTP, SSE, or claude.ai connector)

Options:
  -h, --help    Display help for command
  --no-browser  Print the authorization URL instead of opening a browser (for
                SSH or no-browser sessions — paste the redirect URL back when
                prompted)
````

`$ claude mcp logout --help`

- Exit code: `0` · succeeded · duration 0.27 s · stdout 141 B · stderr 0 B

````text
Usage: claude mcp logout [options] <name>

Clear stored OAuth credentials for an MCP server

Options:
  -h, --help  Display help for command
````

`$ claude mcp remove --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 266 B · stderr 0 B

````text
Usage: claude mcp remove [options] <name>

Remove an MCP server

Options:
  -h, --help           Display help for command
  -s, --scope <scope>  Configuration scope (local, user, or project); if not
                       set, removes it from whichever scope has it
````

`$ claude mcp reset-project-choices --help`

- Exit code: `0` · succeeded · duration 0.18 s · stdout 187 B · stderr 0 B

````text
Usage: claude mcp reset-project-choices [options]

Reset all approved and rejected project-scoped (.mcp.json) servers within this
project

Options:
  -h, --help  Display help for command
````

`$ claude mcp serve --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 195 B · stderr 0 B

````text
Usage: claude mcp serve [options]

Start the Claude Code MCP server

Options:
  -d, --debug  Enable debug mode
  -h, --help   Display help for command
  --verbose    Override the verbose setting
````

`$ claude plugin list --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 415 B · stderr 0 B

````text
Usage: claude plugin list [options]

List installed plugins

Options:
  --available           Include available plugins from marketplaces (requires
                        --json)
  --data-size [plugin]  Measure each installed plugin's saved data directory, or
                        only the named plugin's (requires --json)
  -h, --help            Display help for command
  --json                Output as JSON
````

`$ claude plugin marketplace --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 558 B · stderr 0 B

````text
Usage: claude plugin marketplace [options] [command]

Manage Claude Code marketplaces

Options:
  -h, --help                  Display help for command

Commands:
  add [options] <source>      Add a marketplace from a URL, path, or GitHub repo
  help [command]              display help for command
  list [options]              List all configured marketplaces
  remove|rm [options] <name>  Remove a configured marketplace
  update [options] [name]     Update marketplace(s) from their source - updates
                              all if no name specified
````

`$ claude plugin prune --help`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 446 B · stderr 0 B

````text
Usage: claude plugin prune|autoremove [options]

Remove auto-installed dependencies that are no longer needed

Options:
  --dry-run            List what would be removed without removing
  -h, --help           Display help for command
  -s, --scope <scope>  Prune at scope: user, project, or local (default: "user")
  -y, --yes            Skip the confirmation prompt (required when input or
                       output is piped or redirected)
````

`$ claude plugin restore-set-aside --help`

- Exit code: `0` · succeeded · duration 0.29 s · stdout 297 B · stderr 0 B

````text
Usage: claude plugin restore-set-aside [options] <plugin>

Give a plugin id back the options and secrets set aside when a marketplace your
organization declares replaced another source

Options:
  --discard   Delete what is set aside instead of restoring it
  -h, --help  Display help for command
````

`$ claude plugin tag --help`

- Exit code: `0` · succeeded · duration 0.3 s · stdout 590 B · stderr 0 B

````text
Usage: claude plugin tag [options] [path]

Create a {name}--v{version} git tag for a plugin release, validating that
plugin.json and any enclosing marketplace entry agree

Options:
  --dry-run            Print what would be tagged without creating it
  -f, --force          Skip the dirty-working-tree and tag-already-exists checks
  -h, --help           Display help for command
  -m, --message <msg>  Tag annotation message (use %s for the version)
  --push               Push the tag to --remote after creating it
  --remote <name>      Remote to push to with --push (default: "origin")
````

`$ claude plugin configure --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 370 B · stderr 0 B

````text
Usage: claude plugin configure [options] <plugin>

Show a plugin's options and which are unset, or save values from stdin with
--values-stdin

Options:
  -h, --help      Display help for command
  --json          Output as JSON
  --values-stdin  Read option values from stdin as a JSON object of single-line
                  strings; options left out keep their values
````

`$ claude plugin details --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 157 B · stderr 0 B

````text
Usage: claude plugin details [options] <name>

Show a plugin's component inventory and projected token cost

Options:
  -h, --help  Display help for command
````

`$ claude plugin disable --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 436 B · stderr 0 B

````text
Usage: claude plugin disable [options] [plugin]

Disable an enabled plugin

Options:
  -a, --all            Disable all enabled plugins
  -h, --help           Display help for command
  --json               Print one machine-readable result line on stdout instead
                       of the human message (same exit codes)
  -s, --scope <scope>  Installation scope: user, project, local (default:
                       auto-detect)
````

`$ claude plugin enable --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 383 B · stderr 0 B

````text
Usage: claude plugin enable [options] <plugin>

Enable a disabled plugin

Options:
  -h, --help           Display help for command
  --json               Print one machine-readable result line on stdout instead
                       of the human message (same exit codes)
  -s, --scope <scope>  Installation scope: user, project, local (default:
                       auto-detect)
````

`$ claude plugin eval --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 6689 B · stderr 0 B

````text
Usage: claude plugin eval [options] [command] [target]

Run eval cases (<eval dir>/**/case.yaml or prompt.md + graders/*.md; the eval
dir is evals/ unless --eval-dir or the manifest says otherwise) against a plugin
and report scored results. Target is a path, a plugin name, or a
`plugin@marketplace` id — installed and skills-dir plugins both resolve (and add
a no-plugin baseline arm). It loads the plugin and runs its eval suite (prompts,
graders; scaffold scripts and real MCP servers only when you opt in) on your
machine, as you: only evaluate plugins you trust — the run's sandboxing limits
what a malicious plugin can reach but is not a guarantee, and a bundled suite
passing is not a security vetting. The first run in an untrusted plugin
directory asks you to confirm (--trust-plugin answers for CI)

Options:
  --ablation <mode>            Run a no-plugin baseline arm and report the score
                               delta (none | with-without; default: with-without
                               whenever a plugin resolves — by name, or from the
                               target path — and none when nothing does; under
                               with-without, graders marked with-only, incl.
                               `tool_used: Skill`, are a plugin-fired indicator
                               rather than part of the score)
  --allow-real-servers         With --mocks record: also start the plugin's REAL
                               MCP server processes for servers that have no
                               mock (they run as you, outside the OS sandbox
                               that confines shell tools; use only on plugins
                               you trust)
  --allow-tools <tools...>     Operator grant for gated tools (Bash, Write,
                               Edit, WebFetch, mcp__*). Supports Tool(pattern:*)
                               syntax
  --case <glob>                Filter cases by name glob
  -j, --concurrency <n>        Run up to <n> agent runs at once (1-8; default
                               1). Each run is a full claude child on your own
                               credential, so they share one rate limit; results
                               and the report keep case order
  --disallow-tools <tools...>  Built-in tools to keep from Claude in every case,
                               even if granted (e.g. Agent TaskStop)
  --eval-dir <dir>             Directory name (below the plugin) that holds the
                               eval cases; results go to <plugin>/<dir>/results/
                               — for an installed-plugin target,
                               ./<dir>/results/ with this flag, else
                               ./evals/results/ (default dir: the manifest's
                               experimental.evals value, else evals/)
  -h, --help                   Display help for command
  --json [path]                Print the full run result (prompts, graders,
                               per-run scores) as JSON to stdout, or write it to
                               this .json file
  --judge-model <model>        Override LLM-grader model (default: haiku)
  --keep-temp                  Keep scaffold directories for debugging
  --max-cost-usd <usd>         Optional hard cost ceiling; abort and report
                               partial results if hit (exit 2). The ceiling is
                               checked before each run launches, so overrun is
                               bounded to the runs in flight (one, or up to
                               --concurrency) — when a run breaches, paid
                               graders (llm/baseline) are skipped while free
                               graders still score it. Runs are already bounded
                               by max_turns and timeout_seconds — only set this
                               when you need a strict budget
  --mocks <mode>               Mock stand-ins for MCP servers, from <eval
                               dir>/mocks/ (record | off; default: record).
                               record: a plugin server with no mock is NOT
                               started (see --allow-real-servers); off: no
                               stand-ins, every real server starts (as you,
                               outside the OS sandbox), its tools gated by
                               --allow-tools
  --model <model>              Override model for all cases
  --no-publish                 Keep the HTML report local only; skip publishing
                               it to claude.ai
  --no-scaffold                Explicitly skip scaffold_script
  --output-dir <dir>           Directory for aggregate-result.json (default:
                               ./<eval dir>/results/<timestamp>/)
  --publish-report             Also require publishing the report to claude.ai
                               (already the default when your account supports
                               it); explains why if unavailable
  --report <path>              Write the self-contained HTML report (scores,
                               prompts, grader verdicts) to <path> instead of
                               the results dir
  --runs <n>                   Override per-case runs (default: case.runs ?? 3)
  --scaffold                   Run each case's scaffold_script (runs
                               author-supplied bash as you; off by default —
                               only use on case files you authored)
  --tag <tag...>               Filter cases by tag (repeatable)
  --threshold <0..1>           Exit 1 if any case score is below this threshold
                               (default: 1.0)
  --trust-plugin               Assert that you trust this plugin's code and eval
                               suite, and skip the first-run trust prompt (for
                               CI; like --dangerously-skip-permissions, only
                               pass it for plugins you would run yourself). Does
                               not imply --scaffold, --allow-tools or --mocks
                               off
  --verbose                    Log per-message trace events to the debug log
                               (use --debug-file to read them)

Commands:
  init [options] [name]        Author an eval suite under the eval dir (evals/
                               unless --eval-dir or the manifest says otherwise)
                               via an interview that sources inputs and designs
                               graders. Use --bare <name> for a blank
                               single-case template.
````

`$ claude plugin init --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 595 B · stderr 0 B

````text
Usage: claude plugin init|new [options] <name>

Scaffold a new plugin at ~/.claude/skills/<name>/ (auto-loads next session as
<name>@skills-dir)

Options:
  --author <name>         Author name (default: git config user.name)
  --author-email <email>  Author email (default: git config user.email)
  --description <text>    Manifest description
  -f, --force             Overwrite an existing .claude-plugin/ at the target
  -h, --help              Display help for command
  --with <components...>  Also scaffold: skills, agents, hooks, mcp, lsp,
                          output-style, channel
````

`$ claude plugin install --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 2593 B · stderr 0 B

````text
Usage: claude plugin install|i [options] <plugin>

Install a plugin from available marketplaces (use plugin@marketplace for
specific marketplace)

Options:
  --accept-command <sha256>  Accept the marketplace-declared command (a
                             command-source install, or the headersHelper that
                             fetches the archive) whose sha256 a previous --json
                             run reported as shownCommand.sha256; counts as -y
                             for exactly that command, for that plugin and
                             marketplace catalog, and nothing else. If either
                             changed (a refresh that moved the catalog counts),
                             the run refuses and reports the command again, to
                             be shown to a person again
  --config <key=value>       Set a userConfig option declared in the plugin's
                             manifest, or a bundled .mcpb server's own
                             user_config field as <server>.<key>=<value> (a bare
                             key works when only one bundled server declares
                             it). Repeatable. Values are validated against the
                             schema and stored via the same path as the
                             interactive /plugin configure flow.
  -h, --help                 Display help for command
  --json                     Print one machine-readable result line on stdout
                             instead of the human message (same exit codes; a
                             marketplace-declared command is still shown and
                             must be confirmed — pass -y when not interactive)
  --marketplace <source>     Install <plugin> (its bare name) from the
                             marketplace at this source: owner/repo, a git or
                             https URL, or a path. A marketplace not added yet
                             is added first, in user settings, under the same
                             checks as 'plugin marketplace add'
  -s, --scope <scope>        Installation scope: user, project, or local
                             (default: "user")
  -y, --yes                  Accept the displayed marketplace-declared command
                             without the confirmation prompt — a plugin
                             installed by running a command, or one whose
                             archive is fetched through a headersHelper command
                             (required when stdin or stdout is not a TTY)
````

`$ claude plugin test --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 481 B · stderr 0 B

````text
Usage: claude plugin test [dir]

Run a mod's tests

Arguments:
  dir         The mod's folder (default: the current folder)

Options:
  -h, --help  Display help for command

Runs every *.test.ts and *.test.tsx under dir, each file in a child of this
binary, in an environment like the one the mod's hooks run in. A test file
imports its kit from 'claude-code/testing'. Exits 1 when a test fails.

To test a folder whose name starts with a dash, put -- first, or ./ in front
of it.
````

`$ claude plugin uninstall --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 833 B · stderr 0 B

````text
Usage: claude plugin uninstall|remove [options] <plugin>

Uninstall an installed plugin

Options:
  -h, --help           Display help for command
  --json               Print one machine-readable result line on stdout instead
                       of the human message (same exit codes; not with --prune)
  --keep-data          Preserve the plugin's persistent data directory
                       (~/.claude/plugins/data/{id}/)
  --prune              Also remove auto-installed dependencies that are no
                       longer needed (requires -y in non-interactive contexts)
  -s, --scope <scope>  Uninstall from scope: user, project, or local (default:
                       "user")
  -y, --yes            Skip the --prune confirmation prompt (required when input
                       or output is piped or redirected)
````

`$ claude plugin update --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 1655 B · stderr 0 B

````text
Usage: claude plugin update [options] <plugin>

Update a plugin to the latest version (restart required to apply)

Options:
  --accept-command <sha256>  Accept the marketplace-declared command (a
                             command-source install, or the headersHelper that
                             fetches the archive) whose sha256 a previous --json
                             run reported as shownCommand.sha256; counts as -y
                             for exactly that command, for that plugin and
                             marketplace catalog, and nothing else. If either
                             changed (a refresh that moved the catalog counts),
                             the run refuses and reports the command again, to
                             be shown to a person again
  -h, --help                 Display help for command
  --json                     Print one machine-readable result line on stdout
                             instead of the human message (same exit codes; a
                             marketplace-declared command is still shown and
                             must be confirmed — pass -y when not interactive)
  -s, --scope <scope>        Installation scope: user, project, local, managed
                             (default: auto-detect)
  -y, --yes                  Accept the displayed marketplace-declared command
                             without the confirmation prompt — a changed install
                             command, or the headersHelper command that fetches
                             its archive (required when stdin or stdout is not a
                             TTY)
````

`$ claude plugin validate --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 1151 B · stderr 0 B

````text
Usage: claude plugin validate [options] <path>

Validate a plugin or marketplace manifest, or the skills, agents, and commands
in a directory

Options:
  -h, --help        Display help for command
  --json            Output the validation report as JSON (same exit codes)
  --profile <name>  Also exit 1 when the plugin directory (the catalog that
                    plugins are submitted to) would refuse a submission of the
                    plugin on a check this command runs, such as a missing
                    README, or when such a check could not be made: plugin.json
                    lists more than 16 files for MCP servers or for hooks (16 of
                    each are checked), or an MCP or hooks file is one these
                    checks cannot use, such as one that is not valid JSON. With
                    --strict, also fail on its warnings. The directory runs more
                    checks. (choices: "directory")
  --strict          Treat warnings as errors (exit 1). Use in CI to fail on
                    unrecognized fields, missing metadata, and other issues that
                    the runtime tolerates.
````

`$ claude auth login --help`

- Exit code: `0` · succeeded · duration 0.34 s · stdout 386 B · stderr 0 B

````text
Usage: claude auth login [options]

Sign in to your Anthropic account

Options:
  --claudeai       Use Claude subscription (default)
  --console        Use Anthropic Console (API usage billing) instead of Claude
                   subscription
  --email <email>  Fill in the email address on the login page
  -h, --help       Display help for command
  --sso            Log in with SSO
````

`$ claude auth logout --help`

- Exit code: `0` · succeeded · duration 0.34 s · stdout 122 B · stderr 0 B

````text
Usage: claude auth logout [options]

Log out from your Anthropic account

Options:
  -h, --help  Display help for command
````

`$ claude auth status --help`

- Exit code: `0` · succeeded · duration 0.24 s · stdout 187 B · stderr 0 B

````text
Usage: claude auth status [options]

Show authentication status

Options:
  -h, --help  Display help for command
  --json      Output as JSON (default)
  --text      Output as plain text
````

`$ claude auto-mode config --help`

- Exit code: `0` · succeeded · duration 0.41 s · stdout 178 B · stderr 0 B

````text
Usage: claude auto-mode config [options]

Print the auto mode config in use as JSON: your settings where set, defaults
otherwise

Options:
  -h, --help  Display help for command
````

`$ claude auto-mode critique --help`

- Exit code: `0` · succeeded · duration 0.42 s · stdout 177 B · stderr 0 B

````text
Usage: claude auto-mode critique [options]

Get AI feedback on your custom auto mode rules

Options:
  -h, --help       Display help for command
  --model <model>  Model to use
````

`$ claude auto-mode defaults --help`

- Exit code: `0` · succeeded · duration 0.52 s · stdout 297 B · stderr 0 B

````text
Usage: claude auto-mode defaults [options]

Print the default auto mode environment, allow, soft_deny, and hard_deny rules
as JSON

Options:
  -h, --help        Display help for command
  --label <prefix>  Show only rules whose label starts with this prefix
                    (case-insensitive)
````

`$ claude auto-mode reset --help`

- Exit code: `0` · succeeded · duration 0.41 s · stdout 227 B · stderr 0 B

````text
Usage: claude auto-mode reset [options]

Reset auto mode to its defaults by removing the autoMode section from your user
settings file

Options:
  -h, --help  Display help for command
  -y, --yes   Skip the confirmation prompt
````

`$ claude plugin marketplace add --help`

- Exit code: `0` · succeeded · duration 0.34 s · stdout 807 B · stderr 0 B

````text
Usage: claude plugin marketplace add [options] <source>

Add a marketplace from a URL, path, or GitHub repo

Options:
  --claudeai           Add the marketplace of this name that claude.ai hosts for
                       you, by its listed name or its local name (see: claude
                       plugin marketplace list)
  -h, --help           Display help for command
  --json               Print one machine-readable result line as the last line
                       on stdout (same exit codes)
  --scope <scope>      Where to declare the marketplace: user (default),
                       project, or local
  --sparse <paths...>  Limit checkout to specific directories via git
                       sparse-checkout (for monorepos). Example: --sparse
                       .claude-plugin plugins
````

`$ claude plugin marketplace list --help`

- Exit code: `0` · succeeded · duration 0.31 s · stdout 160 B · stderr 0 B

````text
Usage: claude plugin marketplace list [options]

List all configured marketplaces

Options:
  -h, --help  Display help for command
  --json      Output as JSON
````

`$ claude plugin marketplace remove --help`

- Exit code: `0` · succeeded · duration 0.28 s · stdout 454 B · stderr 0 B

````text
Usage: claude plugin marketplace remove|rm [options] <name>

Remove a configured marketplace

Options:
  -h, --help       Display help for command
  --json           Print one machine-readable result line as the last line on
                   stdout (same exit codes)
  --scope <scope>  Remove the marketplace declaration from a specific settings
                   scope: user, project, or local. Omit to remove it from every
                   scope.
````

`$ claude plugin marketplace update --help`

- Exit code: `0` · succeeded · duration 0.26 s · stdout 319 B · stderr 0 B

````text
Usage: claude plugin marketplace update [options] [name]

Update marketplace(s) from their source - updates all if no name specified

Options:
  -h, --help  Display help for command
  --json      With a marketplace name: print one machine-readable result line as
              the last line on stdout (same exit codes)
````

`$ claude plugin marketplace rm --help`

- Exit code: `0` · succeeded · duration 0.37 s · stdout 454 B · stderr 0 B

````text
Usage: claude plugin marketplace remove|rm [options] <name>

Remove a configured marketplace

Options:
  -h, --help       Display help for command
  --json           Print one machine-readable result line as the last line on
                   stdout (same exit codes)
  --scope <scope>  Remove the marketplace declaration from a specific settings
                   scope: user, project, or local. Omit to remove it from every
                   scope.
````

`$ claude plugin eval init --help`

- Exit code: `0` · succeeded · duration 0.35 s · stdout 797 B · stderr 0 B

````text
Usage: claude plugin eval init [options] [name]

Author an eval suite under the eval dir (evals/ unless --eval-dir or the
manifest says otherwise) via an interview that sources inputs and designs
graders. Use --bare <name> for a blank single-case template.

Options:
  --bare             Write a blank template (prompt.md + graders/criteria.md)
                     instead of running the interview
  --eval-dir <dir>   Directory (below the current directory) to write cases into
                     (default: experimental.evals from the plugin.json in the
                     current directory, else evals/)
  -h, --help         Display help for command
  -i, --interactive  Run the authoring interview (already the default in a
                     terminal); requires an interactive terminal
````

`$ claude help`

- Exit code: `1` · failed · duration 0.33 s · stdout 0 B · stderr 405 B

````text
"help" isn't a Claude Code command, so this would have started a session. Claude Code stopped because output isn't going to a terminal and this folder isn't trusted, so no prompt could ask you to trust it. Nothing from this folder ran.
For help, run claude --help. To start a session, run this at a terminal. If you trust this folder, add -p and a prompt instead: -p runs the folder's hooks and settings.
````

`$ claude mcp help`

- Exit code: `0` · succeeded · duration 0.37 s · stdout 2501 B · stderr 0 B

````text
Usage: claude mcp [options] [command]

Configure and manage MCP servers

Options:
  -h, --help                            Display help for command

Commands:
  add [options] <name> <commandOrUrl> [args...]
      Add an MCP server
  add-from-claude-desktop [options]     Import MCP servers from Claude Desktop
                                        (Mac and WSL only)
  add-json [options] <name> <json>      Add an MCP server (stdio, SSE, HTTP, or
                                        WebSocket) with a JSON string, or - to
                                        read it from stdin
  get <name>                            Get details about an MCP server.
                                        Unapproved .mcp.json servers are shown
                                        as ⏸ Pending approval and not connected
                                        to; approved servers are health-checked
                                        unless disabled for this project. In a
                                        folder you have not trusted, user,
                                        plugin, and managed stdio servers are
                                        not started and show Not checked.
  help [command]                        display help for command
  list                                  List configured MCP servers. Unapproved
                                        .mcp.json servers are shown as ⏸ Pending
                                        approval and not connected to; approved
                                        servers are health-checked unless
                                        disabled for this project. In a folder
                                        you have not trusted, user, plugin, and
                                        managed stdio servers are not started
                                        and show Not checked.
  login [options] <name>                Authenticate with an MCP server (HTTP,
                                        SSE, or claude.ai connector)
  logout <name>                         Clear stored OAuth credentials for an
                                        MCP server
  remove [options] <name>               Remove an MCP server
  reset-project-choices                 Reset all approved and rejected
                                        project-scoped (.mcp.json) servers
                                        within this project
  serve [options]                       Start the Claude Code MCP server
````

`$ claude auth help`

- Exit code: `0` · succeeded · duration 0.43 s · stdout 330 B · stderr 0 B

````text
Usage: claude auth [options] [command]

Manage authentication

Options:
  -h, --help        Display help for command

Commands:
  help [command]    display help for command
  login [options]   Sign in to your Anthropic account
  logout [options]  Log out from your Anthropic account
  status [options]  Show authentication status
````

`$ claude auto-mode help`

- Exit code: `0` · succeeded · duration 0.38 s · stdout 670 B · stderr 0 B

````text
Usage: claude auto-mode [options] [command]

Inspect or reset auto mode configuration

Options:
  -h, --help          Display help for command

Commands:
  config              Print the auto mode config in use as JSON: your settings
                      where set, defaults otherwise
  critique [options]  Get AI feedback on your custom auto mode rules
  defaults [options]  Print the default auto mode environment, allow, soft_deny,
                      and hard_deny rules as JSON
  help [command]      display help for command
  reset [options]     Reset auto mode to its defaults by removing the autoMode
                      section from your user settings file
````

`$ claude plugin help`

- Exit code: `0` · succeeded · duration 0.27 s · stdout 4035 B · stderr 0 B

````text
Usage: claude plugin|plugins [options] [command]

Manage Claude Code plugins

Options:
  -h, --help                            Display help for command

Commands:
  configure [options] <plugin>          Show a plugin's options and which are
                                        unset, or save values from stdin with
                                        --values-stdin
  details [options] <name>              Show a plugin's component inventory and
                                        projected token cost
  disable [options] [plugin]            Disable an enabled plugin
  enable [options] <plugin>             Enable a disabled plugin
  eval [options] [target]               Run eval cases (<eval dir>/**/case.yaml
                                        or prompt.md + graders/*.md; the eval
                                        dir is evals/ unless --eval-dir or the
                                        manifest says otherwise) against a
                                        plugin and report scored results. Target
                                        is a path, a plugin name, or a
                                        `plugin@marketplace` id — installed and
                                        skills-dir plugins both resolve (and add
                                        a no-plugin baseline arm). It loads the
                                        plugin and runs its eval suite (prompts,
                                        graders; scaffold scripts and real MCP
                                        servers only when you opt in) on your
                                        machine, as you: only evaluate plugins
                                        you trust — the run's sandboxing limits
                                        what a malicious plugin can reach but is
                                        not a guarantee, and a bundled suite
                                        passing is not a security vetting. The
                                        first run in an untrusted plugin
                                        directory asks you to confirm
                                        (--trust-plugin answers for CI)
  help [command]                        display help for command
  init|new [options] <name>             Scaffold a new plugin at
                                        ~/.claude/skills/<name>/ (auto-loads
                                        next session as <name>@skills-dir)
  install|i [options] <plugin>          Install a plugin from available
                                        marketplaces (use plugin@marketplace for
                                        specific marketplace)
  list [options]                        List installed plugins
  marketplace                           Manage Claude Code marketplaces
  prune|autoremove [options]            Remove auto-installed dependencies that
                                        are no longer needed
  restore-set-aside [options] <plugin>  Give a plugin id back the options and
                                        secrets set aside when a marketplace
                                        your organization declares replaced
                                        another source
  tag [options] [path]                  Create a {name}--v{version} git tag for
                                        a plugin release, validating that
                                        plugin.json and any enclosing
                                        marketplace entry agree
  test [dir]                            Run a mod's tests
  uninstall|remove [options] <plugin>   Uninstall an installed plugin
  update [options] <plugin>             Update a plugin to the latest version
                                        (restart required to apply)
  validate [options] <path>             Validate a plugin or marketplace
                                        manifest, or the skills, agents, and
                                        commands in a directory
````

`$ claude plugin marketplace help`

- Exit code: `0` · succeeded · duration 0.34 s · stdout 558 B · stderr 0 B

````text
Usage: claude plugin marketplace [options] [command]

Manage Claude Code marketplaces

Options:
  -h, --help                  Display help for command

Commands:
  add [options] <source>      Add a marketplace from a URL, path, or GitHub repo
  help [command]              display help for command
  list [options]              List all configured marketplaces
  remove|rm [options] <name>  Remove a configured marketplace
  update [options] [name]     Update marketplace(s) from their source - updates
                              all if no name specified
````

`$ claude mcp help add`

- Exit code: `0` · succeeded · duration 0.19 s · stdout 1749 B · stderr 0 B

````text
Usage: claude mcp add [options] <name> <commandOrUrl> [args...]

Add an MCP server to Claude Code.

Examples:
  # Add HTTP server:
  claude mcp add --transport http sentry https://mcp.sentry.dev/mcp

  # Add HTTP server with headers:
  claude mcp add --transport http corridor https://app.corridor.dev/api/mcp --header "Authorization: Bearer ..."

  # Add stdio server with environment variables:
  claude mcp add my-server -e API_KEY=xxx -- node ./my-server.js

  # Add stdio server with subprocess flags:
  claude mcp add my-server -- my-command --some-flag arg1

  # Add HTTP server as a claude.ai connector:
  claude mcp add --web notion https://mcp.notion.com/mcp

Options:
  --callback-port <port>       Fixed port for OAuth callback (for servers
                               requiring pre-registered redirect URIs)
  --client-id <clientId>       OAuth client ID for HTTP/SSE servers
  --client-secret              Prompt for OAuth client secret (or set
                               MCP_CLIENT_SECRET env var)
  -e, --env <env...>           Set environment variables (e.g. -e KEY=value)
  -H, --header <header...>     Set headers for HTTP/SSE servers, repeat for more
                               (e.g. -H "X-Api-Key: abc123")
  -h, --help                   Display help for command
  -s, --scope <scope>          Configuration scope (local, user, or project)
                               (default: "local")
  -t, --transport <transport>  Transport type (stdio, sse, http). Defaults to
                               stdio.
  --web                        Add the server to claude.ai as a connector, not
                               to your Claude Code config (needs a claude.ai
                               sign-in on a paid plan)
````

`$ claude plugin help install`

- Exit code: `0` · succeeded · duration 0.13 s · stdout 2593 B · stderr 0 B

````text
Usage: claude plugin install|i [options] <plugin>

Install a plugin from available marketplaces (use plugin@marketplace for
specific marketplace)

Options:
  --accept-command <sha256>  Accept the marketplace-declared command (a
                             command-source install, or the headersHelper that
                             fetches the archive) whose sha256 a previous --json
                             run reported as shownCommand.sha256; counts as -y
                             for exactly that command, for that plugin and
                             marketplace catalog, and nothing else. If either
                             changed (a refresh that moved the catalog counts),
                             the run refuses and reports the command again, to
                             be shown to a person again
  --config <key=value>       Set a userConfig option declared in the plugin's
                             manifest, or a bundled .mcpb server's own
                             user_config field as <server>.<key>=<value> (a bare
                             key works when only one bundled server declares
                             it). Repeatable. Values are validated against the
                             schema and stored via the same path as the
                             interactive /plugin configure flow.
  -h, --help                 Display help for command
  --json                     Print one machine-readable result line on stdout
                             instead of the human message (same exit codes; a
                             marketplace-declared command is still shown and
                             must be confirmed — pass -y when not interactive)
  --marketplace <source>     Install <plugin> (its bare name) from the
                             marketplace at this source: owner/repo, a git or
                             https URL, or a path. A marketplace not added yet
                             is added first, in user settings, under the same
                             checks as 'plugin marketplace add'
  -s, --scope <scope>        Installation scope: user, project, or local
                             (default: "user")
  -y, --yes                  Accept the displayed marketplace-declared command
                             without the confirmation prompt — a plugin
                             installed by running a command, or one whose
                             archive is fetched through a headersHelper command
                             (required when stdin or stdout is not a TTY)
````

`$ claude -h`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 22459 B · stderr 0 B

````text
Usage: claude [options] [command] [prompt]

Claude Code - starts an interactive session by default, use -p/--print for
non-interactive output

Arguments:
  prompt                                Your prompt

Options:
  --add-dir <directories...>            More directories Claude can access
  --agent <agent>                       Agent for the current session. Overrides
                                        the 'agent' setting.
  --agents <json-or-file>               JSON object defining custom agents, or
                                        with --print the path to a file that
                                        holds one (e.g. '{"reviewer":
                                        {"description": "Reviews code",
                                        "prompt": "You are a code reviewer"}}')
  --allow-dangerously-skip-permissions  Enable bypassing all permission checks
                                        as an option, without it being enabled
                                        by default. Recommended only for
                                        sandboxes with no internet access.
  --allowedTools, --allowed-tools <tools...>
      Comma or space-separated list of tool names to allow (e.g. "Bash(git *)
      Edit")
  --append-system-prompt <prompt>       Add text to the end of the default
                                        system prompt
  --autocompact <auto|tokens>           Auto-compact window size (auto, or at
                                        least 100k tokens)
  --ax-screen-reader                    Render screen-reader friendly output
                                        (flat text, no decorative borders or
                                        animations).
  --bg, --background                    Start the session in the background and
                                        return immediately. Prints the id that
                                        `claude attach`, `logs`, `stop` and `rm`
                                        take; `claude agents` lists them. With
                                        --resume <session-id>, continues that
                                        session in the background under the same
                                        ID, or starts a copy and says so when
                                        the session is already running
  --bare                                Minimal mode: skip hooks (those defined
                                        in settings and by installed plugins;
                                        features built into Claude Code and the
                                        hooks of your organization's managed
                                        plugins are unaffected), LSP, plugin
                                        sync, attribution, auto-memory,
                                        background prefetches, keychain reads,
                                        and CLAUDE.md auto-discovery. Sets
                                        CLAUDE_CODE_SIMPLE=1. Anthropic auth is
                                        strictly ANTHROPIC_API_KEY or
                                        apiKeyHelper via --settings (OAuth and
                                        keychain are never read). Third-party
                                        providers (Bedrock/Vertex/Foundry) use
                                        their own credentials. Skills still
                                        resolve via /skill-name. Explicitly
                                        provide context via:
                                        --system-prompt[-file],
                                        --append-system-prompt[-file], --add-dir
                                        (CLAUDE.md dirs), --mcp-config,
                                        --settings, --agents, --plugin-dir.
  --betas <betas...>                    Beta headers to include in API requests
                                        (API key users only)
  --brief                               Turn on the SendUserMessage tool, which
                                        Claude uses to message you
  --chrome                              Turn on Claude in Chrome
  --cloud [description|session_id|url]  Create a cloud session with the given
                                        description, or attach to an existing
                                        one by session ID or claude.ai/code URL
  -c, --continue                        Continue the most recent conversation in
                                        the current directory
  --dangerously-skip-permissions        Bypass all permission checks.
                                        Recommended only for sandboxes with no
                                        internet access.
  -d, --debug [filter]                  Enable debug mode with optional category
                                        filtering (e.g., --debug=hooks,mcp or
                                        --debug='!hooks,!mcp')
  --debug-file <path>                   Write debug logs to a specific file path
                                        (implicitly enables debug mode)
  --desktop                             Open in the Claude Desktop app instead
                                        of the terminal (with --continue or
                                        --resume <id> to pick the session)
  --disable-slash-commands              Disable all skills and commands
  --disallowedTools, --disallowed-tools <tools...>
      Comma or space-separated list of tool names to deny (e.g. "Bash(git *)
      Edit")
  --effort <level>                      Effort level for the current session
                                        (low, medium, high, xhigh, max)
  --environment <environment_id>        Create a new cloud session that runs on
                                        the given self-hosted environment
                                        (ccpool_...).
  --exclude-dynamic-system-prompt-sections
      Move per-machine sections (cwd, env info, memory paths, git status) from
      the system prompt into the first user message. Improves cross-user
      prompt-cache reuse. Only applies with the default system prompt (ignored
      with --system-prompt). (default: false)
  --fallback-model <model>              Models to fall back to when the main
                                        model is busy or unavailable
                                        (comma-separated, in order). The main
                                        model is tried again at the start of
                                        each turn.
  --file <specs...>                     Files to download at startup. Format:
                                        file_id:relative_path (e.g., --file
                                        file_abc:doc.txt file_def:img.png)
  --fork-session                        When resuming, create a new session ID
                                        instead of reusing the original (use
                                        with --resume or --continue)
  --forward-subagent-text               Forward subagent text and thinking
                                        blocks as assistant/user messages with
                                        parent_tool_use_id set (only works with
                                        --print and --output-format=stream-json)
  --from-pr [value]                     Resume a session linked to a PR by
                                        number or URL, or pick from a list
                                        (optionally with a search term)
  -h, --help                            Display help for command
  --ide                                 Automatically connect to IDE on startup
                                        if exactly one valid IDE is available
  --include-hook-events                 Include all hook lifecycle events in the
                                        output stream (only works with
                                        --output-format=stream-json)
  --include-partial-messages            Include partial message chunks as they
                                        arrive (only works with --print and
                                        --output-format=stream-json)
  --input-format <format>               Input format (only works with --print):
                                        "text" (default), or "stream-json"
                                        (realtime streaming input) (choices:
                                        "text", "stream-json")
  --json-schema <schema>                JSON Schema for structured output
                                        validation (only works with --print).
                                        Example:
                                        {"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}
  --max-budget-usd <amount>             Maximum dollar amount to spend on API
                                        calls (only works with --print)
  --mcp-config <configs...>             Load MCP servers from JSON files or
                                        strings (space-separated)
  --model <model>                       Model for the current session. Use an
                                        alias for the latest model (e.g.
                                        'fable', 'opus', or 'sonnet') or a
                                        model's full name.
  -n, --name <name>                     Set a display name for this session
                                        (shown in the prompt box, /resume
                                        picker, and terminal title). Also names
                                        a new cloud session.
  --no-chrome                           Turn off Claude in Chrome
  --no-session-persistence              Don't save sessions to disk; they can't
                                        be resumed (only works with --print)
  --output-format <format>              Output format (only works with --print):
                                        "text" (default), "json" (single
                                        result), or "stream-json" (realtime
                                        streaming) (choices: "text", "json",
                                        "stream-json")
  --permission-mode <mode>              Permission mode to use for the session
                                        (choices: "acceptEdits", "auto",
                                        "bypassPermissions", "manual",
                                        "dontAsk", "plan")
  --permission-prompts <target>         Who answers permission prompts with
                                        --print: "host" (the SDK host or
                                        --permission-prompt-tool) or "none"
                                        (nobody: anything that would prompt is
                                        denied automatically; the permission
                                        mode still decides everything else)
                                        (choices: "host", "none", default:
                                        "host")
  --plugin-dir <path>                   Load a plugin from a directory or .zip
                                        for this session only; a folder of
                                        plugins loads each child (repeatable:
                                        --plugin-dir A --plugin-dir B.zip)
                                        (default: [])
  --plugin-url <url>                    Fetch a plugin .zip from a URL for this
                                        session only (repeatable: --plugin-url A
                                        --plugin-url B) (default: [])
  -p, --print                           Print response and exit (useful for
                                        pipes). Note: The workspace trust dialog
                                        is skipped when Claude is run in
                                        non-interactive mode (via -p, or when
                                        stdout is not a TTY, e.g. piped or
                                        redirected output). Only use this in
                                        directories you trust. Settings files
                                        that fail validation are silently
                                        ignored in this mode (no error dialog is
                                        shown).
  --prompt-suggestions [value]          Turn on prompt suggestions. In print/SDK
                                        mode, sends a prompt_suggestion message
                                        after each turn with a predicted next
                                        user prompt (choices: "true", "false",
                                        "1", "0", "yes", "no", "on", "off",
                                        preset: "true")
  --remote-control [name]               Start an interactive session with Remote
                                        Control enabled (optionally named)
  --remote-control-session-name-prefix <prefix>
      Prefix for auto-generated Remote Control session names (default: hostname)
  --replay-user-messages                Re-emit user messages from stdin back on
                                        stdout for acknowledgment (only works
                                        with --input-format=stream-json and
                                        --output-format=stream-json)
  --restricted                          Restricted mode: removes the built-in
                                        tools that run commands or code (Bash,
                                        PowerShell and the other code-running
                                        tools) and WebFetch unless --tools names
                                        them, and ignores user, project and
                                        local settings files (managed settings
                                        and --settings still apply; add
                                        --strict-mcp-config to skip MCP servers
                                        too). Also starts no plugin language
                                        servers, confines the file tools to the
                                        working directories (--add-dir
                                        included), refuses bypassPermissions,
                                        and lets only a person or the configured
                                        permission handler approve writes to
                                        settings, git and tool-configuration
                                        files.
  -r, --resume [value]                  Resume a conversation by session ID or
                                        name, or pick from a list (optionally
                                        with a search term)
  --safe-mode                           Start with all customizations
                                        (CLAUDE.md, skills, installed plugins,
                                        hooks, MCP servers, custom commands and
                                        agents, output styles, workflows, custom
                                        themes, keybindings, and more) disabled
                                        — useful for troubleshooting a broken
                                        configuration. Admin-managed (policy)
                                        settings and the hooks of managed
                                        plugins still apply. Auth, model
                                        selection, built-in tools and plugins,
                                        and permissions work normally. Sets
                                        CLAUDE_CODE_SAFE_MODE=1.
  --session-id <uuid>                   Use a specific session ID for the
                                        conversation (must be a valid UUID)
  --setting-sources <sources>           Comma-separated list of setting sources
                                        to load (user, project, local).
  --settings <file-or-json>             Settings file or JSON string to load
                                        more settings from
  --strict-mcp-config                   Only use MCP servers from --mcp-config,
                                        ignoring all other MCP configurations
  --system-prompt <prompt>              System prompt to use for the session
  --system-prompt-snapshot <on|off>     Record the system prompt once per
                                        conversation and reuse it verbatim on
                                        every request and resume. on (the
                                        default, except under --bare outside
                                        cloud and background sessions): the
                                        prompt is rendered on the conversation's
                                        first request — a --system-prompt or
                                        --append-system-prompt included — sent,
                                        and recorded; every later request and
                                        resume sends the record as-is, even when
                                        a later launch passes different text,
                                        until the conversation is compacted.
                                        off: never record; the prompt is
                                        rendered fresh every request (for
                                        iterating on prompt text). (choices:
                                        "on", "off")
  --teleport [session]                  Resume a teleport session, optionally
                                        specify session ID
  --tmux                                Create a tmux session for the worktree
                                        (requires --worktree). Uses iTerm2
                                        native panes when available; use
                                        --tmux=classic for traditional tmux.
  --tools <tools...>                    Built-in tools to make available: "" for
                                        none, "default" for the default set, or
                                        tool names (e.g. "Bash,Edit,Read")
  --verbose                             Override the verbose setting
  -v, --version                         Output the version number
  -w, --worktree [name]                 Create a git worktree for this session
                                        (optionally named)

Commands:
  accept-program [path]                 Let Claude Code run a moved or newly
                                        installed program, such as git or bwrap.
                                        With no path, list what changed.
  agents [options]                      Manage background agents
  attach <id|name>                      Open a background session in this
                                        terminal. <id> is the short id that
                                        `claude --bg` prints and `claude agents`
                                        lists. Part of the session name works
                                        too
  auth                                  Manage authentication
  auto-mode                             Inspect or reset auto mode configuration
  doctor                                Check the health of your Claude Code
                                        installation. Reads settings files in
                                        the current directory without a trust
                                        prompt.
  gateway [options]                     Run the enterprise auth/telemetry
                                        gateway
  import [options] [source]             Import config from another AI coding
                                        agent into Claude Code
  install [options] [target]            Install the Claude Code native build.
                                        Use [target] to pick a version (stable,
                                        latest, or a version number)
  logs <id|name>                        Print a background session's recent
                                        terminal output
  mcp                                   Configure and manage MCP servers
  plugin|plugins                        Manage Claude Code plugins
  purge [options] [path]                Delete a project's Claude Code data
                                        (transcripts, tasks, file history, and
                                        its entry in ~/.claude.json) from this
                                        computer only
  respawn [options] [id]                Restart a background session, or all of
                                        them with --all, so it runs the current
                                        Claude Code version
  rm <id>                               If it's safe, remove a background
                                        session from the list and delete its
                                        worktree. Its conversation is kept:
                                        `claude --resume` lists it. Works on
                                        sessions that have already exited
  setup-token                           Set up a long-lived authentication token
                                        (requires Claude subscription)
  stop|kill <id>                        Stop a background session. Its
                                        conversation is kept: `claude attach
                                        <id>` opens it again, `claude --resume`
                                        works once it is stopped
  ultrareview [options] [target]        Run a cloud-hosted multi-agent code
                                        review of the current branch (or a PR
                                        number / base branch) and print the
                                        findings
  update|upgrade                        Check for updates and install if
                                        available; package-manager installs
                                        update through the package manager
````

`$ claude daemon --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 1086 B · stderr 0 B

````text
Usage: claude daemon [subcommand] [options]

Service lifecycle:
  run [json-path]   Run the supervisor in the foreground (default when piped)
  status            Show daemon pid, version, uptime
  logs              Tail the daemon log (Ctrl-C to stop)
  uninstall         Remove the background service (launchctl/systemd)
  stop              Shut down the supervisor and terminate background sessions
                      --any           also stop a transient (non-service) daemon
                      --keep-workers  leave detached sessions running

  Service install is disabled in this version — the daemon runs on demand and
  exits once no client is connected and no background session is running.

  Idle background sessions usually stop after about an hour. A session you
  moved to the background with ← before typing anything usually stops after
  about 5 minutes, or right away if you exit agent view.

Options:
  --json-path <p>   Config file (default: ~/.claude/daemon.json)
  --log-file <p>    Log file (default: ~/.claude/daemon.log)
  --help, -h        Show this help
````

`$ claude daemon logs --help`

- Exit code: `0` · succeeded · duration 0.12 s · stdout 1086 B · stderr 0 B

````text
Usage: claude daemon [subcommand] [options]

Service lifecycle:
  run [json-path]   Run the supervisor in the foreground (default when piped)
  status            Show daemon pid, version, uptime
  logs              Tail the daemon log (Ctrl-C to stop)
  uninstall         Remove the background service (launchctl/systemd)
  stop              Shut down the supervisor and terminate background sessions
                      --any           also stop a transient (non-service) daemon
                      --keep-workers  leave detached sessions running

  Service install is disabled in this version — the daemon runs on demand and
  exits once no client is connected and no background session is running.

  Idle background sessions usually stop after about an hour. A session you
  moved to the background with ← before typing anything usually stops after
  about 5 minutes, or right away if you exit agent view.

Options:
  --json-path <p>   Config file (default: ~/.claude/daemon.json)
  --log-file <p>    Log file (default: ~/.claude/daemon.log)
  --help, -h        Show this help
````

`$ claude daemon run --help`

- Exit code: `0` · succeeded · duration 0.12 s · stdout 1086 B · stderr 0 B

````text
Usage: claude daemon [subcommand] [options]

Service lifecycle:
  run [json-path]   Run the supervisor in the foreground (default when piped)
  status            Show daemon pid, version, uptime
  logs              Tail the daemon log (Ctrl-C to stop)
  uninstall         Remove the background service (launchctl/systemd)
  stop              Shut down the supervisor and terminate background sessions
                      --any           also stop a transient (non-service) daemon
                      --keep-workers  leave detached sessions running

  Service install is disabled in this version — the daemon runs on demand and
  exits once no client is connected and no background session is running.

  Idle background sessions usually stop after about an hour. A session you
  moved to the background with ← before typing anything usually stops after
  about 5 minutes, or right away if you exit agent view.

Options:
  --json-path <p>   Config file (default: ~/.claude/daemon.json)
  --log-file <p>    Log file (default: ~/.claude/daemon.log)
  --help, -h        Show this help
````

`$ claude daemon status --help`

- Exit code: `0` · succeeded · duration 0.1 s · stdout 1086 B · stderr 0 B

````text
Usage: claude daemon [subcommand] [options]

Service lifecycle:
  run [json-path]   Run the supervisor in the foreground (default when piped)
  status            Show daemon pid, version, uptime
  logs              Tail the daemon log (Ctrl-C to stop)
  uninstall         Remove the background service (launchctl/systemd)
  stop              Shut down the supervisor and terminate background sessions
                      --any           also stop a transient (non-service) daemon
                      --keep-workers  leave detached sessions running

  Service install is disabled in this version — the daemon runs on demand and
  exits once no client is connected and no background session is running.

  Idle background sessions usually stop after about an hour. A session you
  moved to the background with ← before typing anything usually stops after
  about 5 minutes, or right away if you exit agent view.

Options:
  --json-path <p>   Config file (default: ~/.claude/daemon.json)
  --log-file <p>    Log file (default: ~/.claude/daemon.log)
  --help, -h        Show this help
````

`$ claude daemon stop --help`

- Exit code: `0` · succeeded · duration 0.15 s · stdout 1086 B · stderr 0 B

````text
Usage: claude daemon [subcommand] [options]

Service lifecycle:
  run [json-path]   Run the supervisor in the foreground (default when piped)
  status            Show daemon pid, version, uptime
  logs              Tail the daemon log (Ctrl-C to stop)
  uninstall         Remove the background service (launchctl/systemd)
  stop              Shut down the supervisor and terminate background sessions
                      --any           also stop a transient (non-service) daemon
                      --keep-workers  leave detached sessions running

  Service install is disabled in this version — the daemon runs on demand and
  exits once no client is connected and no background session is running.

  Idle background sessions usually stop after about an hour. A session you
  moved to the background with ← before typing anything usually stops after
  about 5 minutes, or right away if you exit agent view.

Options:
  --json-path <p>   Config file (default: ~/.claude/daemon.json)
  --log-file <p>    Log file (default: ~/.claude/daemon.log)
  --help, -h        Show this help
````

`$ claude remote-control --help`

- Exit code: `0` · succeeded · duration 0.07 s · stdout 4326 B · stderr 0 B

````text

Remote Control - Control local sessions from claude.ai/code or the Claude mobile app

USAGE
  claude remote-control [options]
OPTIONS
  --name <name>                    Name for the session (shown in claude.ai/code)
  --remote-control-session-name-prefix <prefix>
                                   Prefix for auto-generated session names
                                   (default: hostname; env:
                                   CLAUDE_REMOTE_CONTROL_SESSION_NAME_PREFIX)
  -c, --continue                   Reattach to the session `claude remote-control`
                                   last recorded for this directory (or one of its
                                   git worktrees) instead of creating a new one.
                                   Exits with an error if nothing was recorded
                                   here within roughly the last 4 hours
  --session-id <id>                Reattach to a specific session by ID (cannot be
                                   used with spawn flags or --continue)
  --permission-mode <mode>         Permission mode for new sessions
                                   (acceptEdits, auto, bypassPermissions, default, dontAsk, plan)
  --settings <file>                JSON settings file for new sessions.
                                   Read once, at start: if it changes, no session
                                   starts until you restart Remote Control. Keep
                                   it where sessions can't write.
                                   With it, sessions started from a project
                                   don't get auto-compact, or auto mode ahead of
                                   this computer's own settings, which Remote
                                   Control otherwise turns on for them
  --[no-]chrome                    Claude in Chrome for new sessions
                                   (default: off; a session started from a
                                   project follows this machine's /chrome
                                   setting)
  -d, --debug[=<filter>]           Enable debug mode for this process, with
                                   optional category filtering (e.g.
                                   --debug=api,hooks)
  --debug-file <path>              Write debug logs to file
  -v, --verbose                    Enable verbose output
  -h, --help                       Show this help
  --spawn <mode>                   Spawn mode: same-dir, worktree, session
                                   (default: same-dir)
  --capacity <N>                   Max concurrent sessions in worktree or
                                   same-dir mode (default: 32)
  --[no-]create-session-in-dir     Pre-create a session in the current
                                   directory; in worktree mode this session
                                   stays in cwd while on-demand sessions get
                                   isolated worktrees (default: on)

DESCRIPTION
  Remote Control allows you to control sessions on your local device from
  claude.ai/code (https://claude.ai/code) or the Claude mobile app. Run
  this command in the directory you want to work in, then connect from
  your phone or a browser. Your projects on claude.ai can also ask Claude to
  work in this directory.

  Claude and its commands run on this computer; claude.ai and the app only
  show the session. Keep this computer awake and this command running, or
  the session stops. (A Cloud session is the opposite: Claude runs in the
  cloud and this computer can be off.)

  Remote Control runs as a persistent server that accepts multiple concurrent
  sessions in the current directory. One session is pre-created on start so
  you have somewhere to type immediately. Use --spawn=worktree to isolate
  each on-demand session in its own git worktree, or --spawn=session for
  the classic single-session mode (exits when that session ends). Press 'w'
  during runtime to toggle between same-dir and worktree.

NOTES
  - You must be logged in with a Claude account that has a subscription
  - In a folder you haven't trusted yet you'll be asked whether to trust it
    (with no terminal to ask on, run `claude` there once first)
  - Worktree mode requires a git repository or WorktreeCreate/WorktreeRemove hooks
````

`$ claude rc --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 4326 B · stderr 0 B

````text

Remote Control - Control local sessions from claude.ai/code or the Claude mobile app

USAGE
  claude remote-control [options]
OPTIONS
  --name <name>                    Name for the session (shown in claude.ai/code)
  --remote-control-session-name-prefix <prefix>
                                   Prefix for auto-generated session names
                                   (default: hostname; env:
                                   CLAUDE_REMOTE_CONTROL_SESSION_NAME_PREFIX)
  -c, --continue                   Reattach to the session `claude remote-control`
                                   last recorded for this directory (or one of its
                                   git worktrees) instead of creating a new one.
                                   Exits with an error if nothing was recorded
                                   here within roughly the last 4 hours
  --session-id <id>                Reattach to a specific session by ID (cannot be
                                   used with spawn flags or --continue)
  --permission-mode <mode>         Permission mode for new sessions
                                   (acceptEdits, auto, bypassPermissions, default, dontAsk, plan)
  --settings <file>                JSON settings file for new sessions.
                                   Read once, at start: if it changes, no session
                                   starts until you restart Remote Control. Keep
                                   it where sessions can't write.
                                   With it, sessions started from a project
                                   don't get auto-compact, or auto mode ahead of
                                   this computer's own settings, which Remote
                                   Control otherwise turns on for them
  --[no-]chrome                    Claude in Chrome for new sessions
                                   (default: off; a session started from a
                                   project follows this machine's /chrome
                                   setting)
  -d, --debug[=<filter>]           Enable debug mode for this process, with
                                   optional category filtering (e.g.
                                   --debug=api,hooks)
  --debug-file <path>              Write debug logs to file
  -v, --verbose                    Enable verbose output
  -h, --help                       Show this help
  --spawn <mode>                   Spawn mode: same-dir, worktree, session
                                   (default: same-dir)
  --capacity <N>                   Max concurrent sessions in worktree or
                                   same-dir mode (default: 32)
  --[no-]create-session-in-dir     Pre-create a session in the current
                                   directory; in worktree mode this session
                                   stays in cwd while on-demand sessions get
                                   isolated worktrees (default: on)

DESCRIPTION
  Remote Control allows you to control sessions on your local device from
  claude.ai/code (https://claude.ai/code) or the Claude mobile app. Run
  this command in the directory you want to work in, then connect from
  your phone or a browser. Your projects on claude.ai can also ask Claude to
  work in this directory.

  Claude and its commands run on this computer; claude.ai and the app only
  show the session. Keep this computer awake and this command running, or
  the session stops. (A Cloud session is the opposite: Claude runs in the
  cloud and this computer can be off.)

  Remote Control runs as a persistent server that accepts multiple concurrent
  sessions in the current directory. One session is pre-created on start so
  you have somewhere to type immediately. Use --spawn=worktree to isolate
  each on-demand session in its own git worktree, or --spawn=session for
  the classic single-session mode (exits when that session ends). Press 'w'
  during runtime to toggle between same-dir and worktree.

NOTES
  - You must be logged in with a Claude account that has a subscription
  - In a folder you haven't trusted yet you'll be asked whether to trust it
    (with no terminal to ask on, run `claude` there once first)
  - Worktree mode requires a git repository or WorktreeCreate/WorktreeRemove hooks
````

`$ claude self-hosted-runner --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 41703 B · stderr 0 B

````text
Usage: claude self-hosted-runner [options]

Connection:
  --api-url <url>             API base URL (default: https://api.anthropic.com)
  --environment-secret-file <path>
                              Path to environment secret file (or set SELF_HOSTED_RUNNER_ENVIRONMENT_SECRET)
                              (--pool-secret-file / SELF_HOSTED_RUNNER_POOL_SECRET are deprecated aliases.)
  --lock-to-account <id>      Lock runner to a single account at registration (webhook-driven on-demand
                              spawn). Only that account's sessions are assigned.
                              [env: SELF_HOSTED_RUNNER_LOCK_TO_ACCOUNT]
  --client-label <label>      Observability label sent at registration (default: hostname). Shown
                              beside the runner in the Anthropic console; never used for
                              authorization or routing. Set it when the hostname is not
                              meaningful, e.g. to a VM or container name.
                              [env: SELF_HOSTED_RUNNER_CLIENT_LABEL]
  --proxy-authorization-command <shell command>
                              For egress proxies that require a Proxy-Authorization header (for
                              example a short-lived bearer token) on every CONNECT. The command's
                              stdout is the full header value (e.g. "Bearer <token>"); it is run
                              afresh for each new connection to the proxy, so rotating tokens stay
                              current. Requires HTTPS_PROXY (or HTTP_PROXY) to name that upstream
                              proxy; ALL_PROXY alone is not consulted. When set, the runner starts a
                              small forward proxy on 127.0.0.1 that adds the header, and points
                              itself and every session it runs at it (HTTPS_PROXY/HTTP_PROXY are
                              rewritten for child processes, other proxy variables incl. ALL_PROXY
                              are cleared for them; NO_PROXY is unchanged). The value is never
                              logged. Not supported with the orchestrator subcommand yet.
                              [env: SELF_HOSTED_RUNNER_PROXY_AUTHORIZATION_COMMAND]
  --proxy-authorization-file <path>
                              Same, but the header value is read from a file (re-read for each new
                              connection, so a file rotated in place is picked up). Set only one of
                              the two. [env: SELF_HOSTED_RUNNER_PROXY_AUTHORIZATION_FILE]
  --agent-proxy-url <url>     Route every session this runner runs through the agent proxy at <url>
                              (https:// only, no user name or password). The runner also clones
                              http(s) repositories through it, without this machine's git login,
                              so save a credential for the git host at the proxy (needs git 2.31
                              or newer; not with --use-anthropic-git-proxy). Anthropic-managed git
                              sessions need git 2.32 or newer and go through it too, except on
                              Windows and when the server sends no git setup for them, which are
                              refused. For them to work, a claude started through --exec-path or a
                              command hook must be this version or newer, so keep it updated (with
                              an older one, git and gh fail if its traffic goes through the proxy,
                              or else use this machine's own network access and credentials). While
                              it is set the runner refuses sessions that the environment's relay
                              mode sends through Anthropic's relay, and it cannot be combined with
                              --proxy-authorization-command or --proxy-authorization-file. Sessions
                              receive the URL under the variable's name. The flag wins over the
                              variable when both are set. Before each session starts, the runner
                              tries for up to 5 seconds to connect to the proxy and complete a TLS
                              handshake with the runner's CA list and client certificate, and fails
                              the session with the proxy's address if it can't;
                              SELF_HOSTED_RUNNER_SKIP_AGENT_PROXY_CHECK=1 skips that check, and turns
                              on --no-agent-proxy-session-tokens unless its variable is 0.
                              [env: SELF_HOSTED_RUNNER_AGENT_PROXY_URL]
  --no-agent-proxy-session-tokens
                              Register directly, not through the agent proxy, so this runner and its
                              sessions hold real tokens. Sessions still go through the proxy.
                              [env: SELF_HOSTED_RUNNER_NO_AGENT_PROXY_SESSION_TOKENS=1]

Runtime:
  --capacity <n>              Max concurrent sessions (default: 1)
  --base-dir <path>           Base directory for repo checkouts (default: /workspace;
                              required on Windows, which has no default)
                              [env: SELF_HOSTED_RUNNER_BASE_DIR]
  --exec-path <path>          Binary to spawn for child sessions. Default: this process's own binary.
                              [env: SELF_HOSTED_RUNNER_EXEC_PATH]
  --hooks-dir <path>          Directory of lifecycle hook scripts (checkout, command, post-session).
                              Absent hooks fall through to built-in behavior.
                              [env: SELF_HOSTED_RUNNER_HOOKS_DIR]
  --session-stop-grace-sec <n>
                              How long to wait for the Claude process to exit cleanly after a
                              session ends, before force-killing it. The post-session hook runs
                              after this. Default: 5.
                              [env: SELF_HOSTED_RUNNER_SESSION_STOP_GRACE_MS, in ms]
  --post-session-hook-timeout-sec <n>
                              SIGTERM budget for the post-session lifecycle hook, on every session
                              end including runner shutdown. Default: 60.
                              [env: SELF_HOSTED_RUNNER_POST_SESSION_HOOK_TIMEOUT_MS, in ms]
  --checkout-hook-timeout-min <n>
                              Wall-clock budget for each run of the checkout lifecycle hook. A hook
                              still running at the budget is stopped (SIGTERM, then SIGKILL) and the
                              session fails setup with a "checkout hook timed out" error instead of
                              staying at "Preparing…". Default: 30. 0 disables. Max: 10080.
                              [env: SELF_HOSTED_RUNNER_CHECKOUT_HOOK_TIMEOUT_MS, in ms]
  --drain-wait-sec <n>        On SIGTERM/SIGINT, wait up to N seconds for each session's in-flight
                              turn (a foreground tool call) and running background tasks to finish
                              before sending the session process its SIGTERM. Adds N to the
                              advertised shutdown budget.
                              A background task that has JUST finished also counts as
                              in-flight until the follow-up turn that reads its result starts
                              (bounded by SELF_HOSTED_RUNNER_BG_RESULT_GRACE_MS, in ms;
                              default: 30s; 0 or an unusable value falls back
                              to the default — the hold cannot be disabled).
                              A turn that has JUST finished likewise counts as in flight until
                              the session process has reported its end to the server (bounded by
                              SELF_HOSTED_RUNNER_POST_TURN_SETTLE_MS, in ms; default: 7s;
                              normally about two seconds), so its result is not lost to the SIGTERM.
                              Default: 0 (send SIGTERM immediately). Max: 86400.
                              [env: SELF_HOSTED_RUNNER_DRAIN_WAIT_MS, in ms]
                              (--drain-wait-bg-tasks-sec is a deprecated alias for this flag.)
  --drain-marker-file <path>  For hosts that announce a graceful drain by writing a marker file
                              inside the machine and then sending the runner SIGTERM: if the
                              file exists when the drain begins, the runner reports its exit to
                              the server as a host drain rather than a plain shutdown signal,
                              with the host's force-delete time when the file's FIRST LINE is
                              that time as a plain integer in Unix seconds (the time is read only
                              from a regular file; anything else at the path — unreadable, a
                              directory, a symlink, a pipe — still counts as a host drain, with
                              no time). Telemetry only — the drain itself behaves exactly as
                              without the flag. No file at the path reads as "no host drain".
                              Name a path on a local filesystem that your sessions cannot write
                              to (a read that hangs on a network mount cannot delay the drain,
                              but can keep the exiting process alive until the mount answers).
                              Default: unset (off). [env: SELF_HOSTED_RUNNER_DRAIN_MARKER_FILE]
  --git-ssh-rewrite <host>    Rewrite https://<host>/... source URLs to git@<host>:... (repeatable).
                              For SSH-only git hosts. Listing ssh.bitbucket.org also connects
                              https://bitbucket.org/... sources to git@ssh.bitbucket.org:...
  --git-host-rewrite <f>=<t>  Rewrite https://<f>/... source URLs to https://<t>/... (repeatable).
                              For split-horizon DNS where the runner reaches GHE via a different
                              hostname than the control plane. Applied before --git-ssh-rewrite.
  --use-anthropic-git-proxy   Opt this runner into Anthropic-managed git (clones are authenticated
                              server-side with the session creator's stored GitHub OAuth token, or
                              the org's GitHub App installation token for bot/agent sessions; you
                              don't manage git auth on the runner). Supersedes --git-host-rewrite
                              and --git-ssh-rewrite.
                              Refuses to start unless --capacity is 1, git is 2.32 or newer, and the
                              global git config (GIT_CONFIG_GLOBAL if set, else ~/.gitconfig) is not a
                              device such as /dev/null. These are checked before the runner registers
                              or deletes any git config.
                              WARNING: deletes and replaces the HOME-level git config of the
                              account running the runner: ~/.gitconfig, the GIT_CONFIG_GLOBAL target
                              if set, and the whole $XDG_CONFIG_HOME/git directory (default
                              ~/.config/git; config, ignore, attributes and anything else in it),
                              at startup and before every session, with no backup, so one session's
                              git settings cannot reach the next. (If GIT_CONFIG_GLOBAL names another
                              directory at startup, one that is not empty, cannot be removed or
                              holds one of these, it is left alone and the value is ignored, with a
                              warning.)
                              The replacement holds only this runner's git credential settings for
                              the Anthropic API host (plus the --configure-git settings, if set) and
                              is left in place when the runner exits. Before every session the runner
                              also writes $XDG_CONFIG_HOME/git/ignore, with the one rule that keeps
                              Claude Code's .claude/settings.local.json out of git. Run this flag only
                              under a dedicated runner account or container, never a personal login;
                              keep operator git config in /etc/gitconfig or use --configure-git.
                              [env: CLAUDE_RUNNER_USE_GIT_PROXY=1]
  --use-anthropic-gh [bool]   Offer Claude Code's built-in `gh api` to sessions on this runner where
                              no gh is installed. It reaches github.com's REST API only (no GraphQL,
                              no other gh command, no GitHub Enterprise host). Its requests go
                              through Anthropic, which adds the GitHub credential, if any, that
                              Anthropic holds for the session, for that session's repositories: in
                              a person's own session, that person's GitHub sign-in. git is untouched,
                              and an installed gh is left alone. A session that Anthropic-managed git
                              serves is not affected. Withheld (with true, the log says why) on
                              Windows, at --capacity above 1, with --agent-proxy-url, with
                              --exec-path or a command hook, while nonessential traffic is
                              disabled, with a model provider other than Anthropic's own API, on a
                              runner started from a Claude Code session's shell, in code reviews,
                              in tools-only sessions, and where the older git proxy carries a
                              session's git. With true, the runner's log says for each session
                              whether it was offered and whether Claude Code set it up. By default it
                              says so once at start-up, and where Claude Code set it up.
                              Default: on. false, 0, no or off turns it off.
                              [env: SELF_HOSTED_RUNNER_USE_ANTHROPIC_GH=1]
  --configure-git             Set global git identity to Claude <noreply@anthropic.com> and enable
                              commit signing via Anthropic's signing service, matching 1P sessions.
                              Writes ~/.gitconfig at runner startup. Without this flag, your image
                              must provide its own git identity.
                              Refuses to start if git cannot be run or reports a version older than
                              2.34: that is checked before the runner registers or writes any git
                              config.
                              [env: SELF_HOSTED_RUNNER_CONFIGURE_GIT=1]
  --push-outcome-on-release [bool]
                              On a runner-initiated non-completed session end (SIGTERM drain,
                              idle-release, failed), push every tracked outcome branch to origin
                              before deleting it, so in-flight commits survive a runner restart.
                              Skipped on server-initiated deassign. On a resumed session (worker
                              epoch > 1), the prep path fetches any previously pushed outcome
                              branch from origin and continues from it, so histories stay
                              linear. CAVEAT: the resume-fetch trusts refs/heads/<outcome-branch>
                              on the source remote — anyone with push access to that ref can
                              place content into the resumed workspace; if your source revision
                              is protected but claude/* refs are not, that collaborator write
                              surface widens on resume. Repos checked out via the checkout
                              lifecycle hook are NOT pushed — use the post-session hook to
                              snapshot those. Adds 30s
                              (total, shared across all pushes) to the advertised
                              shutdown budget.
                              Where Anthropic's service names the commit that a resumed
                              session last pushed through it, the session starts there at
                              --capacity 1 without this option too, if the branch still holds
                              it and the source does not, unless it differs from the source in
                              a file that Claude Code or git acts on by itself (.claude,
                              .mcp.json and the like; not CLAUDE.md); false refuses that.
                              [env: SELF_HOSTED_RUNNER_PUSH_OUTCOME_ON_RELEASE=1 or =0]
  --trust-workspace [bool]    Seed persisted trust for each session's repo paths so repo-level
                              .claude/settings.json permissions.allow and additionalDirectories
                              are honored by the child. Default: true.
                              Set to false for cli#44151's stricter gate: repo-committed grants
                              are dropped with an "Ignoring N permissions.allow" stderr
                              diagnostic; configure host-level grants via the host-config dir's
                              settings.json permissions.allow (userSettings source) instead.
                              A session that the server starts without the repository's own
                              settings gets no workspace trust, as with false, whatever
                              this flag says.
                              [env: SELF_HOSTED_RUNNER_TRUST_WORKSPACE=0 to disable]
  --remove-session-state [bool]
                              Remove a session's per-session state under <base-dir>/_sessions/
                              when it ends on this runner, on every outcome: its Claude config
                              directory (local transcript copy, shell snapshots, session env,
                              file history, debug log), staged uploads, per-session gitconfig
                              and session working directory (worktrees, hook checkouts, no-repo
                              cwd). Default: false. Off: they stay on disk until you recycle it,
                              readable by any later session this --base-dir serves (same Unix
                              user). Best-effort: a runner killed before its cleanup leaves
                              them; canonical clones and files written elsewhere (temp dir) are
                              not touched; a fresh filesystem per runner remains the primary
                              control. Copy the debug log from the post-session hook
                              (CLAUDE_RUNNER_DEBUG_LOG_PATH) if you need it locally.
                              [env: SELF_HOSTED_RUNNER_REMOVE_SESSION_STATE=1]
  --diff-finds-nested-repository [bool]
                              Let the web session's Changes pane show the changes in a repository
                              that was cloned into a sub-folder of a session's working folder, when
                              the session was started with no repository. Only while the child's
                              tool sandbox is off; only one repository (a checkout declared for the
                              session inside that folder if there is one; else, of the repositories
                              directly under that folder, the one the shell is in, or the only one);
                              and only through a copy of its git settings that Claude Code takes and
                              checks first: a repository whose settings hold any key outside a fixed
                              list (harmless ones, and a few that Claude Code overrides) is refused
                              whole.
                              The pane then stays empty, and this runner's log says why in a
                              "[changes pane] repository not shown: ..." line with the session's
                              id; the operator guide's row for this option says more.
                              In exchange, such a session shows no repository that is in its working
                              folder itself or in a folder above it, sandbox on or off: while one is
                              there the pane stays empty. With the option off, that one is shown.
                              Off by default: with it on, Claude Code's own git commands read a
                              repository that the session itself could have written, on this host,
                              with no tool sandbox.
                              Requires --capacity 1: another session's process, run by the same
                              Unix user at the same time, could rewrite the checked copy after the
                              check. Under the copy Claude Code runs no "git diff", only git
                              commands that look things up. In its tests none of them started a
                              program with each setting that git documents written into the copy.
                              That is a measurement (git 2.55, Linux), not a proof: if it misses
                              a case, a rewritten setting starts a program as that user. Hence
                              the limit. Use git 2.45 or later. A rewrite can still stall the
                              pane or make it show false rows. A session of another runner
                              started as that user on this host, or a process an earlier session
                              left on a reused host, could rewrite the copy too: the runner
                              cannot prevent those two. The copy (in
                              _sessions/<session id>.diff-copies) can hold a secret from the
                              repository's settings. If the session's process is killed the copy
                              stays behind; the runner removes it when the session ends.
                              Default: false.
                              [env: SELF_HOSTED_RUNNER_DIFF_FINDS_NESTED_REPOSITORY=1]
  --nested-model-access [bool]
                              Let a command that a session runs start a Claude Code of its own
                              ('claude -p') that can use the model. Off (the default): no
                              socket. On: the runner opens a private socket for each session
                              and puts the session's model credential on the model calls that
                              arrive there; the commands are handed no model credential. Needs
                              --nested-model-allow: the runner will not start without a list of
                              models. With the option on, a session's commands can spend as the
                              session's owner: on the listed models, at any length, at standard
                              speed, up to --nested-model-call-budget calls per session. The
                              runner does not apply the model restrictions of managed settings,
                              and does not ask for the confirmation that Claude Code asks for
                              before it uses a model billed to usage credits. Those calls are
                              not recorded in the session. Any process of this Unix user that
                              holds the session's token can use the socket while the session
                              lasts, so give each person's sessions a Unix user of their own
                              on a host. No socket is opened for a session whose organization
                              is under HIPAA or has server-managed settings (the runner asks
                              the API as each session starts, a wait of at most 3 seconds, and
                              opens nothing without a clear answer), for a session that uses
                              governed git, which a nested Claude Code would break, or for
                              the others that the guide lists; the runner's log says which
                              ("nested model access NOT OPENED"). The settings and HIPAA are
                              asked again at each renewal of the model token: a refusal ends
                              the access ("ENDED"); two failed reads in a row suspend it. The
                              rest is judged once, as a session starts. Uses --agent-proxy-url.
                              Refuses --proxy-authorization-* and ANTHROPIC_UNIX_SOCKET.
                              The operator guide's row for this option says what the socket
                              forwards and refuses, and which Claude Code can use it.
                              Default: false.
                              [env: SELF_HOSTED_RUNNER_NESTED_MODEL_ACCESS=1]
  --nested-model-call-budget <n>
                              Most model calls that --nested-model-access forwards for one
                              session; further ones are refused, and 0 refuses every one. A
                              call is one request, whatever its model and length: the number
                              bounds calls, not spend. Token counts spend none of it. The
                              count is kept while this runner runs: it begins again when the
                              runner restarts, or when the session moves to another runner.
                              Default: 200.
                              [env: SELF_HOSTED_RUNNER_NESTED_MODEL_CALL_BUDGET]
  --nested-model-allow <models>
                              The only models that --nested-model-access forwards calls to: a
                              comma-separated list of model ids. An id ending in * matches
                              every id with that prefix (<prefix>*). Repeatable. Checked
                              against the request's model, each fallback's and the advisor's;
                              a call that names another model, or none, is refused. List
                              every model a nested Claude Code uses: main, small (side
                              tasks), subagents', fallback and advisor. Required with
                              --nested-model-access: without it the runner will not start.
                              Limits which models, not how many tokens.
                              [env: SELF_HOSTED_RUNNER_NESTED_MODEL_ALLOW]
  --repository-folder <owner>/<repo>=<folder>
                              The folder that sessions use for a repository, such as its
                              pre-warmed checkout on a volume, in place of <owner>/<repo>
                              under --base-dir. '<owner>/*=<folder>/*' (quoted) is for each
                              repository of the owner: the folder in <folder> that has its
                              name. Repeatable. Each folder must exist when the runner
                              starts, under its real path. Does nothing at --capacity above
                              1, where none may lie in the base folder.
                              [env: SELF_HOSTED_RUNNER_REPOSITORY_FOLDER (comma-separated)]
  --confine-repo-settings <mode>
                              Repo-committed-settings confine guard mode: warn (default) logs
                              a would-refuse diagnostic per violation (up to 50 for a session,
                              then a line that says so) and still spawns;
                              enforce refuses to spawn the session; off disables the scan.
                              Invalid values fail closed at startup.
                              [env: SELF_HOSTED_RUNNER_CONFINE_REPO_SETTINGS]
  --start-dir <owner>/<repo>=<folder>
                              Have Claude start its work in this folder of that repository, for
                              example acme/web=services/api. Settings, hooks, and MCP servers load
                              as they do without this flag, not from this folder. Repeatable.
                              [env: SELF_HOSTED_RUNNER_START_DIR (comma-separated)]
  --server-auto-mode-lists <mode>
                              Which of the server's auto mode classifier lists a session may
                              receive in its launcher settings, when the server asks this
                              runner to apply them: all applies all three; no-allow (default)
                              withholds allow, the exceptions to soft block rules, and applies
                              environment and soft_deny (an environment entry can make the
                              classifier allow more as well as less); none applies none of
                              them. The choice is reported to the server at registration. An
                              invalid value stops the runner at startup.
                              [env: SELF_HOSTED_RUNNER_SERVER_AUTO_MODE_LISTS]
  [env: SELF_HOSTED_RUNNER_HOST_CONFIG_DIR]
                              Directory seeded into each session's CLAUDE_CONFIG_DIR (settings,
                              agents/, skills/, plugins/, …; runtime state excluded). Default:
                              ~/.claude. Point at an empty dir to disable.
  --host-config-snapshot <disk|memory>
                              Where the startup snapshot of that directory is held. disk
                              (default): copied once into a runner-owned directory under
                              --base-dir and verified against an in-memory manifest at every
                              session start — no size limit; a session that finds the copy
                              modified fails and the runner must be restarted. memory: held on
                              the heap, limited to 64 MiB in total (over that, sessions start
                              without host config and say so).
                              [env: SELF_HOSTED_RUNNER_HOST_CONFIG_SNAPSHOT]
  --health-port <port>        Port for /healthz HTTP listener (default: 8080). 0 disables.
                              [env: SELF_HOSTED_RUNNER_HEALTH_PORT]
  --log-level <level>         Log level: info or debug (default: info)
  --log-file <path>           Tee runner logs to a file in append mode. Stdout is unchanged.
                              [env: SELF_HOSTED_RUNNER_LOG_FILE]
  --log-file-no-follow        Write no log file, and warn on stderr, where --log-file lies behind a
                              symbolic link or names a hard-linked file.

Runner lifecycle:
  --exit-if-unused-min <n>    Exit the runner if never assigned work for N min (autoscaler scale-down).
                              Default: never. Max: 10080.
                              [env: SELF_HOSTED_RUNNER_IDLE_SHUTDOWN_MS, in ms]
  --drain-grace-sec <n>       Default: 0 — exit immediately after active sessions finish, WITHOUT
                              polling for more (one-shot when --capacity=1).
                              Set a positive value (e.g. 30) to keep the runner warm and re-poll the
                              locked account's queue for that many seconds before exiting.
                              At --capacity 1, when the runner clones through the agent proxy, the
                              repository is cloned again once a different session ran in this process.
                              Max: 604800. [env: SELF_HOSTED_RUNNER_DRAIN_GRACE_MS, in ms]
  --retire-at <epoch-seconds> Retire the runner at the given wall-clock time (absolute Unix timestamp, in
                              seconds): release every active session through the ReleaseSession path that
                              --release-idle-session-min uses (the session parks server-side and a fresh
                              runner picks it up on the user's next message), stop taking new work, and
                              exit 0 once the slots are empty. A session still mid-turn at that time is
                              released as soon as its turn ends; background work a finished turn left
                              running gets up to 60s of grace, then the session parks anyway (perpetual
                              monitor tasks don't hold it at all). Use this when the host hard-kills the
                              runner at a known time (e.g. a sandbox lifetime cap): set it far enough
                              before the kill to cover typical turns PLUS the per-session shutdown
                              budget (--session-stop-grace-sec, the push-outcome window, the full
                              --post-session-hook-timeout-sec, the 60s background-work grace, one poll)
                              so sessions park cleanly and the post-session hook isn't truncated by
                              the kill. Default: never. [env: SELF_HOSTED_RUNNER_RETIRE_AT, in seconds]
  --defer-shutdown-max-min <m>
                              On the FIRST SIGTERM/SIGINT, do not drain: stop taking new work (the runner
                              advertises zero capacity and keeps polling only as its lease heartbeat) and
                              otherwise keep running as it does today, then finish shutting down M minutes
                              later. Until then attached sessions are served normally and leave only the way
                              they would without any signal: an idle limit (--release-idle-session-min, or
                              one that Anthropic's control plane sends for a session) releases a session
                              whose user has gone idle (it parks server-side and a fresh runner resumes it on
                              the user's next message); a session it would not release — it has no idle limit,
                              Anthropic's limit found changes or new commits in its checkouts or something
                              in its own folder, or could not check them, or the finished turn still has
                              background work running — simply stays attached. M minutes after the first
                              signal every session still attached
                              is released through that same park path at once regardless of idle time (one
                              mid-turn as soon as its turn ends; background work a finished turn left running
                              gets up to 60s), and anything STILL attached 75s later (that 60s + a 15s
                              margin; --drain-wait-sec + 15s if longer) is drained as on a second signal —
                              the one path that requeues instead of parking. The runner exits 0 as soon as
                              it holds no session, before or after M. A SECOND signal drains immediately, as
                              the first does without this flag; a third force-exits (so does a signal during
                              that last-resort drain). READ THIS BEFORE ENABLING: your supervisor sends one
                              SIGTERM and then SIGKILLs at its stop timeout; if that timeout ends first,
                              every still-attached session is killed WITHOUT its post-session hook or
                              deregister and is requeued to another runner about a minute later — strictly
                              worse than the default drain. So set the stop timeout
                              (terminationGracePeriodSeconds etc.) to at least M minutes + 75s (that post-ceiling
                              grace; --drain-wait-sec + 15s if longer) + the shutdown budget above — the runner
                              prints this sum at startup when the flag is set. --startup-timeout-min and
                              --kill-session-after-min keep working unchanged during the wait. Fractional
                              minutes are accepted. Default: 0 (off — drain on the first signal).
                              Max: 10080. [env: SELF_HOSTED_RUNNER_DEFER_SHUTDOWN_MAX_MS, in ms]

Per-session watchdogs:
  --release-idle-session-min <n>  Release a session slot after N min of no user input (turn finished,
                                  or parked at a permission prompt, user idle; also a session picked up
                                  again that loaded with nothing to run, where N min end sooner than
                                  --startup-timeout-min or that is 0). Runner exits if this drops it to
                                  zero active sessions.
                                  Default: never, unless Anthropic's control plane sends a session an
                                  idle limit. That limit releases sessions only on Linux runners, only
                                  after a finished turn, never at a permission prompt, and only a session
                                  whose checkouts hold no uncommitted changes and are still at the
                                  commit that the runner checked out, and whose own folder
                                  (<base-dir>/_sessions/<id>) holds only what the runner put there.
                                  Any value set here, 0 (never) included, overrides it.
                                  Max: 10080.
                                  [env: SELF_HOSTED_RUNNER_SESSION_IDLE_MS, in ms]
  --hold-idle-file <path>         Do not release an idle session (--release-idle-session-min, or an
                                  idle limit from Anthropic's control plane) while
                                  <path> is a regular file changed in the last 180s: your host
                                  keeps it fresh while a process the session left running (nohup,
                                  tmux) lives. Looked at again every 30s. Does not hold a
                                  session at startup, at --retire-at, at the --defer-shutdown-max-min
                                  ceiling or at --kill-session-after-min. Default: off.
                                  [env: SELF_HOSTED_RUNNER_HOLD_IDLE_FILE]
  --max-hold-min <n>              With --hold-idle-file: hold a session no longer than N min after it
                                  went idle. If an idle limit from Anthropic's control plane reaches a
                                  session that is already idle and has none in force (at first, or
                                  after one was withdrawn), the N minutes count from then. Afterwards
                                  the session is handled as it would be without the file.
                                  Default: 1440. 0 disables the hold.
                                  Max: 10080. [env: SELF_HOSTED_RUNNER_MAX_HOLD_MS, in ms]
  --startup-timeout-min <n>       Release a session slot if the child has not finished starting up
                                  N min after spawn — covers a child hung during --resume hydration or
                                  MCP connect, and a session assigned with no pending input (sooner where
                                  --release-idle-session-min ends sooner, see there). Output the
                                  child writes before it has begun a turn, initialized or reported its
                                  state restarts the N min. Once the child begins a turn, however long
                                  that turn works before system:init, it is released only if the runner
                                  hears nothing from it for N min: a live child writes a line by itself
                                  several times in N min, so that means frozen, dead or cut off by a
                                  wrapper (a pinned older Claude Code version: the N min run until
                                  system:init). Cleared at system:init, after which
                                  --release-idle-session-min takes over. Default: 15. 0 disables
                                  it, not the sooner release.
                                  Max: 10080.
                                  [env: SELF_HOSTED_RUNNER_STARTUP_TIMEOUT_MS, in ms]
  --kill-session-after-min <n>    Cap a session child's wall-clock life at N min (runaway backstop).
                                  At the deadline a session that is waiting on its user (idle, parked
                                  at a permission prompt, or still starting up) is RELEASED — paused
                                  server-side, resumable — not killed; a turn in flight is released
                                  when it next parks or finishes; a turn still running (or a release
                                  the server keeps declining) is SIGTERMed at the hard cap, 15 min past
                                  the deadline (override: SELF_HOSTED_RUNNER_MAX_LIFETIME_GRACE_MS, in
                                  ms). Default: never. Max: 10080.
                                  [env: SELF_HOSTED_RUNNER_MAX_LIFETIME_MS, in ms]

Debug:
  --debug-token-dir <path>    DEBUG ONLY — writes live tokens to disk. Do not use in production.
                              [env: SELF_HOSTED_RUNNER_DEBUG_TOKEN_DIR]

  --help, -h                  Show this help message
````

`$ claude self-hosted-runner setup --help`

- Exit code: `0` · succeeded · duration 0.18 s · stdout 639 B · stderr 0 B

````text
Usage: claude self-hosted-runner setup [args...]

Interactive wizard: walks you from zero to a working self-hosted runner
environment for Claude Code cloud sessions. Helps you create an environment or use
one you have, starts a local runner, checks that it shows on the Cloud environments
page, and writes a CHEAT-SHEET.md. That runner takes only sessions started by the account
you are signed in as, and exits after 60 minutes if none arrives.

With no args, on macOS and Linux, it first asks for the environment key, hides it,
and saves it in a file in your home folder.

Any extra args are passed to the underlying Claude Code session.
````

`$ claude self-hosted-runner doctor --help`

- Exit code: `0` · succeeded · duration 0.22 s · stdout 441 B · stderr 0 B

````text
Usage: claude self-hosted-runner doctor [args...]

Interactive wizard: diagnoses a self-hosted runner deployment. Walks the
diagnostic decision tree (auth chain, network, lifecycle, session
execution, queue, version, observability), gathers evidence
from /healthz, runner logs, and the admin API, fixes what it can, and
generates a redacted diagnostic bundle for escalation.

Any extra args are passed to the underlying Claude Code session.
````

`$ claude self-hosted-runner orchestrator --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 5564 B · stderr 0 B

````text
Usage: claude self-hosted-runner orchestrator [options]

Polls the spawn-hints queue (server returns immediately) and runs ${hooks-dir}/spawn-runner once per
hint. The hook must submit work asynchronously (kubectl create job, EC2
RunInstances, ...) and exit within --hook-timeout. Exit-code contract (session
spawns): 0 = success (no-op); 1 = retryable failure (backoff); >=2 = non-retryable
(circuit-break); stderr tail is forwarded as the nack error. The last stderr line that
starts with "user-message: " is also sent, for the session's user. Standby (--min-idle)
spawns: any non-zero exit is logged locally and re-requested after the lease.

Connection:
  --api-url <url>             API base URL (default: https://api.anthropic.com)
  --environment-secret-file <path>
                              Path to environment secret file (or set SELF_HOSTED_RUNNER_ENVIRONMENT_SECRET)
                              (--pool-secret-file / SELF_HOSTED_RUNNER_POOL_SECRET are deprecated aliases.)

Hook:
  --hooks-dir <path>          Directory containing the spawn-runner hook (REQUIRED).
                              [env: SELF_HOSTED_RUNNER_HOOKS_DIR]
  --hook-concurrency <n>      Max spawn-runner hooks running in parallel (default: 4).
                              Also caps how many hints are claimed per poll.
  --hook-timeout <sec>        SIGTERM the hook after <sec> seconds (default: 60).
  --hook-label <label>=<values>
                              Hand this entry of a session's metadata to the hook as
                              CLAUDE_RUNNER_META_<LABEL>. <values>: words (size=small,large) or a
                              range of whole numbers (cpus=1..64). For a session with another value
                              the hook does not run. Repeatable, once for each label; --min-idle
                              must be 0.
  --expected-spawn-seconds <n>  p99 boot time for runners this orchestrator spawns
                              (default: 120). Sent on every Poll as the
                              server-side lease; if the runner doesn't register before then, the
                              session is re-hinted with a fresh jti. HA replicas MUST use the same value.
  --min-idle <n>              Keep at least <n> idle slots free (free capacity across runners, not
                              runner count; default: 0, disabled). The server mints standby
                              work_orders (no session binding) for the gap on every Poll.

SCM connector (optional — standing tunnel so Anthropic-hosted pre-session flows can
reach a GHES host that is only routable from inside your network):
  --scm-connector-host <h[:p]>   GHES hostname to forward to (port defaults to 443).
                                 Setting this enables the connector.
  --scm-connector-id <n>         ghe_configurations.id for this org (REQUIRED with --scm-connector-host).
  --scm-connector-provider <s>   Provider slug (default: ghe).
  --scm-connector-ca-file <path> Extra CA bundle (PEM) for TLS to the GHES host.
  --scm-connector-host-rewrite <from>=<to_host:to_port>
                                 e2e only — redirect the TCP connect while keeping
                                 Host/SNI as --scm-connector-host.

Runtime:
  --shutdown-drain-sec <n>    On SIGTERM, stop polling but give the poll in flight and the running hooks
                              up to <n> seconds to end before they are stopped (default: 0, stop them
                              at once). SIGINT, or a second SIGTERM, stops them at once; a signal after
                              that exits at once, without waiting for them. Set <n> to at least
                              --hook-timeout + 10, and the process manager's kill delay to at least
                              <n> + 15.
  --health-port <port>        Port for /healthz HTTP listener (default: 8080). 0 disables.
                              ALWAYS returns 200 (liveness). Body carries connected/last_*/queue_counts/warm_hints_dispatched
                              for readiness/alerting. [env: SELF_HOSTED_RUNNER_HEALTH_PORT]
  --health-host 127.0.0.1     Serve /healthz and /metrics, which ask for no password, on 127.0.0.1
                              only. Whatever shares this host's (or pod's) loopback interface can
                              still read them. No other value is accepted. Default: every network
                              interface, as probes and Prometheus over the network need.
  --log-level <level>         Log level: info or debug (default: info)
  --agent-proxy-url <url>     Agent proxy for the runners the spawn-runner hook starts. Passed to the
                              hook as SELF_HOSTED_RUNNER_AGENT_PROXY_URL (the hook must pass it on to
                              each runner, as it would the variable); checked here as the runners
                              check it. The flag wins over the variable when both are set.
                              [env: SELF_HOSTED_RUNNER_AGENT_PROXY_URL]
  --no-agent-proxy-session-tokens
                              The runners' option of that name, passed to the hook the same way.
                              [env: SELF_HOSTED_RUNNER_NO_AGENT_PROXY_SESSION_TOKENS=1]

Debug:
  --debug-dir <path>          DEV ONLY — writes each work-order JWT + decoded JSON + hook stderr to
                              <dir>/<jti>.{jwt,json,stderr}. Auto-pruned after 5m.
                              [env: SELF_HOSTED_RUNNER_DEBUG_DIR]

  --help, -h                  Show this help message
````

`$ claude daemon uninstall --help`

- Exit code: `0` · succeeded · duration 0.2 s · stdout 1086 B · stderr 0 B

````text
Usage: claude daemon [subcommand] [options]

Service lifecycle:
  run [json-path]   Run the supervisor in the foreground (default when piped)
  status            Show daemon pid, version, uptime
  logs              Tail the daemon log (Ctrl-C to stop)
  uninstall         Remove the background service (launchctl/systemd)
  stop              Shut down the supervisor and terminate background sessions
                      --any           also stop a transient (non-service) daemon
                      --keep-workers  leave detached sessions running

  Service install is disabled in this version — the daemon runs on demand and
  exits once no client is connected and no background session is running.

  Idle background sessions usually stop after about an hour. A session you
  moved to the background with ← before typing anything usually stops after
  about 5 minutes, or right away if you exit agent view.

Options:
  --json-path <p>   Config file (default: ~/.claude/daemon.json)
  --log-file <p>    Log file (default: ~/.claude/daemon.log)
  --help, -h        Show this help
````


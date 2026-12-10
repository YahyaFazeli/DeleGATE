# Google Gemini CLI — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | Gemini CLI |
| Vendor | Google |
| Executable name | `gemini` |
| Installed version | `0.72.1` |
| Executable path | `/home/z/.npm-global/bin/gemini` |
| Official website | https://github.com/google-gemini/gemini-cli |
| Official documentation | https://geminicli.com/docs (official documentation site; project docs also live in the GitHub repository) |
| Source repository | https://github.com/google-gemini/gemini-cli |
| Package / distribution channel | npm: @google/gemini-cli@0.72.1 (registry.npmjs.org) |
| Runtime requirement | Node.js ≥ 20 required |
| Identity verification | `gemini --version` → `0.72.1` |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- npm (recommended): `npm install -g @google/gemini-cli` (stable channel via the `latest` tag; preview and nightly channels exist)
- Homebrew: `brew install gemini-cli`; MacPorts and Anaconda documented; `npx @google/gemini-cli` for ephemeral use.

### Method used in this environment
```bash
npm install -g @google/gemini-cli@latest
```
- Source: official npm registry, package `@google/gemini-cli` (publisher: Google).
- Package manager: npm 11.21.3, user prefix `/home/z/.npm-global`.
- Result: version 0.72.1 (stable channel); `gemini --version` and the complete help extraction succeeded.

### Dependencies and PATH
- Node.js 24.23.0 present (satisfies ≥ 20); `/home/z/.npm-global/bin` already on `PATH`.

### Caveats
- npm reported that two dependency install scripts (`node-pty@1.0.0`, `@github/keytar`) were not executed because of this environment's npm `allowScripts` policy. These native modules affect some interactive-terminal/OS-keychain features; the CLI itself was verified functional across all 38 help captures.
- Actual model use requires Google sign-in; authentication was **not** performed. Help/version inspection works without authentication.

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.npm-global/bin/gemini` |
| Resolved target | /home/z/.npm-global/lib/node_modules/@google/gemini-cli/bundle/gemini.js (Node.js bundle) |
| Installed version | `0.72.1` |
| Package | npm: @google/gemini-cli@0.72.1 (registry.npmjs.org) |
| Help transcript | 38 invocations (37 succeeded, 1 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

From captured root help (`gemini --help`):

- "Gemini CLI - Defaults to interactive mode. Use -p/--prompt for non-interactive (headless) mode."
- Default command: `gemini [query..]` — "Launch Gemini CLI"; positional `query` = "Initial prompt. Runs in interactive mode by default; use -p/--prompt for non-interactive."
- Single-prompt non-interactive: `-p, --prompt` ("Run in non-interactive (headless) mode with the given prompt. Appended to input on stdin (if any).").
- Prompt-then-interactive: `-i, --prompt-interactive` ("Execute the provided prompt and continue in interactive mode").
- Working directory: the root help advertises no explicit `--cwd`/`--workdir` option; workspace extension beyond the working directory is via `--include-directories` (captured) and the docs-only `/directory add` slash command **[docs]**. Git worktrees are exposed with `-w, --worktree` (captured: "Start Gemini in a new git worktree. If no name is provided, one is generated automatically.").
- Session resume/checkpoint (captured): `-r, --resume` ("Resume a previous session. Use \"latest\" for most recent or index number (e.g. --resume 5)"), `--session-file` ("Load a session from a JSON file"), `--session-id`, `--list-sessions`, `--delete-session`. Checkpointing as a feature (auto snapshots before file edits) is documented on the docs Checkpointing page with the `/restore` slash command **[docs]**; no `--checkpointing` flag exists in captured help (not found).
- Sandbox mode: `-s, --sandbox` ("Run in sandbox?" [boolean]; default not stated in help — docs state `false` **[docs]**).
- Machine modes: `--acp` ("Starts the agent in ACP mode"), `--experimental-acp` (deprecated, "use --acp instead") — captured.
- There is no serve/daemon subcommand in this build (unlike Qwen Code); automation is via `-p` headless + `-o` output formats + ACP.
- **[docs-only]** The docs CLI cheatsheet lists a `gemini update` command ("Update to latest version"). It does not appear in captured root help; it was not executed (would modify the installation). Treat as docs-only/unverified for 0.72.1.

## 5. Global options

All root options exactly as printed by `gemini --help` (option spellings verbatim). Where help shows no default, Default = Unknown.

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-d, --debug` | flag | Run in debug mode (open debug console with F12) | `false` | boolean |
| `-m, --model` | string | Model | Unknown | no choices listed in help; docs-only default alias "auto" |
| `-p, --prompt` | string | Run in non-interactive (headless) mode with the given prompt. Appended to input on stdin (if any). | Unknown | forces headless mode |
| `-i, --prompt-interactive` | string | Execute the provided prompt and continue in interactive mode | Unknown | |
| `--skip-trust` | flag | Trust the current workspace for this session. | `false` | boolean |
| `-w, --worktree` | string | Start Gemini in a new git worktree. If no name is provided, one is generated automatically. | Unknown | |
| `-s, --sandbox` | flag (boolean) | Run in sandbox? | Unknown (help shows no default) | docs say `false` **[docs]** |
| `-y, --yolo` | flag | Automatically accept all actions (aka YOLO mode, see https://www.youtube.com/watch?v=xvFZjo5PgG0 for more details)? | `false` | docs label it deprecated in favor of `--approval-mode=yolo` **[docs]**; help itself shows no deprecation |
| `--approval-mode` | choice | Set the approval mode: default (prompt for approval), auto_edit (auto-approve edit tools), yolo (auto-approve all tools), plan (read-only mode) | Unknown | choices: `default`, `auto_edit`, `yolo`, `plan` |
| `--policy` | array | Additional policy files or directories to load (comma-separated or multiple --policy) | Unknown | Policy Engine input |
| `--admin-policy` | array | Additional admin policy files or directories to load (comma-separated or multiple --admin-policy) | Unknown | |
| `--acp` | flag | Starts the agent in ACP mode | Unknown | |
| `--experimental-acp` | flag | Starts the agent in ACP mode (deprecated, use --acp instead) | Unknown | deprecated per help |
| `--allowed-mcp-server-names` | array | Allowed MCP server names | Unknown | |
| `--allowed-tools` | array | [DEPRECATED: Use Policy Engine instead See https://geminicli.com/docs/core/policy-engine] Tools that are allowed to run without confirmation | Unknown | deprecation text is in captured help |
| `-e, --extensions` | array | A list of extensions to use. If not provided, all extensions are used. | Unknown (all) | |
| `-l, --list-extensions` | flag | List all available extensions and exit. | — | exits after listing |
| `--list-models` | flag | List available Gemini models and exit. | — | |
| `-r, --resume` | string | Resume a previous session. Use "latest" for most recent or index number (e.g. --resume 5) | Unknown | |
| `--session-file` | string | Load a session from a JSON file | Unknown | |
| `--session-id` | string | Start a new session with a manually provided UUID. | Unknown | |
| `--list-sessions` | flag | List available sessions for the current project and exit. | — | |
| `--delete-session` | string | Delete a session by index number (use --list-sessions to see available sessions). | Unknown | |
| `--include-directories` | array | Additional directories to include in the workspace (comma-separated or multiple --include-directories) | Unknown | |
| `--screen-reader` | flag | Enable screen reader mode for accessibility. | Unknown | |
| `-o, --output-format` | choice | The format of the CLI output. | Unknown (help shows no default) | choices: `text`, `json`, `stream-json`; docs default `text` **[docs]** |
| `--raw-output` | flag | Disable sanitization of model output (e.g. allow ANSI escape sequences). WARNING: This can be a security risk if the model output is untrusted. | Unknown | security warning is in captured help |
| `--accept-raw-output-risk` | flag | Suppress the security warning when using --raw-output. | Unknown | |
| `-v, --version` | flag | Show version number | — | prints `0.72.1` |
| `-h, --help` | flag | Show help | — | |

Not present at root (despite appearing in the generic template for this doc): `--checkpointing` (not found), `--telemetry` (not found), `--exclude-tools` (not found at root; exists only as an option of `gemini mcp add`), `--include-directories` alias `--add-dir` (not found), `--experimental-zed-integration` (docs only **[docs]**, not in captured help).

## 6. Complete command hierarchy

From captured root help; indentation = subcommand depth. Aliases as printed.

```
gemini  (root; default command: gemini [query..])
├── mcp                            Manage MCP servers
│   ├── add <name> <commandOrUrl> [args...]
│   ├── remove <name>
│   ├── list
│   ├── enable <name>
│   └── disable <name>
├── extensions <command>           [alias: extension]
│   ├── install <source>
│   ├── uninstall [names..]
│   ├── list
│   ├── update [<name>]
│   ├── disable <name>
│   ├── enable <name>
│   ├── link <path>
│   ├── new <path> [template]
│   ├── validate <path>
│   └── config [name] [setting]
├── skills <command>               [alias: skill]
│   ├── list
│   ├── enable <name>
│   ├── disable <name>
│   ├── install <source>
│   ├── link <path>
│   └── uninstall <name>
├── hooks <command>                [alias: hook]
│   └── migrate
├── gemma                          Manage local Gemma model routing
│   ├── setup
│   ├── start
│   ├── stop
│   ├── status
│   └── logs
└── models [command]
    └── list
```

Totals: 35 commands (1 root + 6 depth-1 + 28 depth-2). No depth-3 commands.

## 7. Detailed command reference

### gemini (root)

- Purpose: "Gemini CLI - Defaults to interactive mode. Use -p/--prompt for non-interactive (headless) mode."
- Default command/positional: `gemini [query..]` — "Launch Gemini CLI"; `query` = "Initial prompt. Runs in interactive mode by default; use -p/--prompt for non-interactive."
- Options: identical to the complete Global options table above (30 options).
- Children: `mcp`, `extensions` (alias `extension`), `skills` (alias `skill`), `hooks` (alias `hook`), `gemma`, `models`.
- Notes: no `help` subcommand — `gemini help` (captured) prints the same usage to stdout but exits 41 with stderr "Please set an Auth method in your /home/z/.gemini/settings.json or specify one of the following environment variables before running: GEMINI_API_KEY, GOOGLE_GENAI_USE_VERTEXAI, GOOGLE_GENAI_USE_GCA", i.e. bare `help` is treated as a positional query and falls into the auth-gated headless path.

### gemini mcp

- Purpose: "Manage MCP servers". Children: `add`, `remove`, `list`, `enable`, `disable`. Own options: `-d/--debug`, `-h/--help` only.

### gemini mcp add

- Usage: `gemini mcp add [options] <name> <commandOrUrl> [args...]`
- Positionals: `name` ("Name of the server", required), `commandOrUrl` ("Command (stdio) or URL (sse, http)", required), `args...`.
- Options:

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-s, --scope` | choice | Configuration scope (user or project) | `project` | choices: `user`, `project` |
| `-t, --transport, --type` | choice | Transport type (stdio, sse, http) | `stdio` | choices: `stdio`, `sse`, `http` |
| `-e, --env` | array | Set environment variables (e.g. -e KEY=value) | Unknown | |
| `-H, --header` | array | Set HTTP headers for SSE and HTTP transports (e.g. -H "X-Api-Key: abc123" -H "Authorization: Bearer abc123") | Unknown | |
| `--timeout` | number | Set connection timeout in milliseconds | Unknown | |
| `--trust` | flag | Trust the server (bypass all tool call confirmation prompts) | Unknown | **unsafe** — disables confirmation prompts for this server's tools |
| `--description` | string | Set the description for the server | Unknown | |
| `--include-tools` | array | A comma-separated list of tools to include | Unknown | |
| `--exclude-tools` | array | A comma-separated list of tools to exclude | Unknown | the only `--exclude-tools` in the captured surface |
| `-h, --help` | flag | Show help | — | |

### gemini mcp remove

- Usage: `gemini mcp remove [options] <name>`; positional `name` required ("Name of the server").
- Options: `-s, --scope` (choices `user`/`project`, default `project`), `-d/--debug`, `-h/--help`.

### gemini mcp list

- Purpose: "List all configured MCP servers". Options: `-d/--debug`, `-h/--help` only. (Live listing was not executed; documented from help only.)

### gemini mcp enable

- Usage: `gemini mcp enable <name>`; positional `name` required ("MCP server name to enable").
- Options: `--session` ("Clear session-only disable", default `false`), `-d/--debug`, `-h/--help`.

### gemini mcp disable

- Usage: `gemini mcp disable <name>`; positional `name` required ("MCP server name to disable").
- Options: `--session` ("Disable for current session only", default `false`), `-d/--debug`, `-h/--help`.

### gemini extensions

- Purpose: "Manage Gemini CLI extensions." Alias (root help): `extension`. Children: `install`, `uninstall`, `list`, `update`, `disable`, `enable`, `link`, `new`, `validate`, `config`. Own options: `-d/--debug`, `-h/--help`.

### gemini extensions install

- Usage: `gemini extensions install <source> [--auto-update] [--pre-release]`; positional `source` required ("The github URL or local path of the extension to install.").
- Options:

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `--ref` | string | The git ref to install from. | Unknown | |
| `--auto-update` | flag | Enable auto-update for this extension. | Unknown | |
| `--pre-release` | flag | Enable pre-release versions for this extension. | Unknown | |
| `--consent` | flag | Acknowledge the security risks of installing an extension and skip the confirmation prompt. | `false` | **unsafe** — skips a security confirmation |
| `--skip-settings` | flag | Skip the configuration on install process. | `false` | |
| `-d, --debug` | flag | Run in debug mode (open debug console with F12) | `false` | |

### gemini extensions uninstall

- Usage: `gemini extensions uninstall [names..]`; positional `names` array default `[]` ("The name(s) or source path(s) of the extension(s) to uninstall.").
- Options: `--all` ("Uninstall all installed extensions.", default `false`), `-d/--debug`, `-h/--help`.

### gemini extensions list

- Purpose: "Lists installed extensions." Options: `-d/--debug`, `-o, --output-format` (choices `text`/`json`, default `text`), `-h/--help`.

### gemini extensions update

- Usage: `gemini extensions update [<name>] [--all]`; positional `name` optional ("The name of the extension to update.").
- Options: `--all` ("Update all extensions."), `-d/--debug`, `-h/--help`.

### gemini extensions disable

- Usage: `gemini extensions disable [--scope] <name>`; positional `name` required ("The name of the extension to disable.").
- Options: `--scope` ("The scope to disable the extension in.", default `"User"`), `-d/--debug`, `-h/--help`.

### gemini extensions enable

- Usage: `gemini extensions enable [--scope] <name>`; positional `name` required ("The name of the extension to enable.").
- Options: `--scope` ("The scope to enable the extension in. If not set, will be enabled in all scopes."; no default shown), `-d/--debug`, `-h/--help`.

### gemini extensions link

- Usage: `gemini extensions link <path>`; positional `path` required ("The name of the extension to link.").
- Options: `--consent` ("Acknowledge the security risks of installing an extension and skip the confirmation prompt.", default `false`), `-d/--debug`, `-h/--help`.

### gemini extensions new

- Usage: `gemini extensions new <path> [template]`; positionals: `path` required ("The path to create the extension in."), `template` optional ("The boilerplate template to use."; choices: `custom-commands`, `exclude-tools`, `hooks`, `mcp-server`, `policies`, `skills`, `themes-example`).
- Options: `-d/--debug`, `-h/--help`.

### gemini extensions validate

- Usage: `gemini extensions validate <path>`; positional `path` required ("The path of the extension to validate.").
- Options: `-d/--debug`, `-h/--help`.

### gemini extensions config

- Usage: `gemini extensions config [name] [setting]`; positionals optional: `name` ("Name of the extension to configure."), `setting` ("The specific setting to configure (name or env var).").
- Options: `--scope` ("The scope to set the setting in.", choices `user`/`workspace`, default `user`), `-d/--debug`, `-h/--help`.

### gemini skills

- Purpose: "Manage agent skills." Alias (root help): `skill`. Children: `list`, `enable`, `disable`, `install`, `link`, `uninstall`. Own options: `-d/--debug`, `-h/--help`.

### gemini skills list

- Usage: `gemini skills list [--all]`. Options: `--all` ("Show all skills, including built-in ones.", default `false`), `-d/--debug`, `-h/--help`.

### gemini skills enable

- Usage: `gemini skills enable <name>`; positional `name` required ("The name of the skill to enable."). Options: `-d/--debug`, `-h/--help`. (Docs show `gemini skills enable --all` **[docs]**; no `--all` in captured help — docs drift.)

### gemini skills disable

- Usage: `gemini skills disable <name> [--scope]`; positional `name` required ("The name of the skill to disable.").
- Options: `-s, --scope` ("The scope to disable the skill in (user or workspace).", choices `user`/`workspace`, default `workspace`), `-d/--debug`, `-h/--help`.

### gemini skills install

- Usage: `gemini skills install <source> [--scope] [--path]`; positional `source` required ("The git repository URL or local path of the skill to install.").
- Options: `--scope` (choices `user`/`workspace`, default `user`; "Defaults to \"user\" (global)."), `--path` ("Sub-path within the repository to install from (only used for git repository sources)."), `--consent` ("Acknowledge the security risks of installing a skill and skip the confirmation prompt.", default `false`; **unsafe** — skips a security confirmation), `-d/--debug`, `-h/--help`.

### gemini skills link

- Usage: `gemini skills link <path>`; positional `path` required ("The local path of the skill to link.").
- Options: `--scope` (choices `user`/`workspace`, default `user`), `--consent` ("Acknowledge the security risks of linking a skill and skip the confirmation prompt.", default `false`; **unsafe** — skips a security confirmation), `-d/--debug`, `-h/--help`.

### gemini skills uninstall

- Usage: `gemini skills uninstall <name> [--scope]`; positional `name` required ("The name of the skill to uninstall.").
- Options: `--scope` (choices `user`/`workspace`, default `user`), `-d/--debug`, `-h/--help`.

### gemini hooks

- Purpose: "Manage Gemini CLI hooks." Alias (root help): `hook`. Children: `migrate`.

### gemini hooks migrate

- Purpose: "Migrate hooks from Claude Code to Gemini CLI". Options: `--from-claude` ("Migrate from Claude Code hooks", default `false`), `-d/--debug`, `-h/--help`.

### gemini gemma

- Purpose: "Manage local Gemma model routing". Children: `setup`, `start`, `stop`, `status`, `logs`. Own options: `-d/--debug`, `-h/--help`.

### gemini gemma setup

- Purpose: "Download and configure Gemma local model routing".
- Options: `--port` ("Port for the LiteRT server", number, default `9379`), `--skip-model` ("Skip model download (binary only)", default `false`), `--start` ("Start the server after setup", default `true`), `--force` ("Re-download binary and model even if already present", default `false`), `--consent` ("Skip interactive consent prompt (implies acceptance)", default `false`; **unsafe** — implies acceptance without a prompt), `-d/--debug`, `-h/--help`.

### gemini gemma start

- Purpose: "Start the LiteRT-LM server". Options: `--port` (number; no default shown), `-d/--debug`, `-h/--help`.

### gemini gemma stop

- Purpose: "Stop the LiteRT-LM server". Options: `--port` ("Port where the LiteRT server is running"), `-d/--debug`, `-h/--help`.

### gemini gemma status

- Purpose: "Check Gemma local model routing status". Options: `--port` ("Port to check for the LiteRT server"), `-d/--debug`, `-h/--help`.

### gemini gemma logs

- Purpose: "View LiteRT-LM server logs". Options: `-n, --lines` ("Show the last N lines and exit (omit to follow live)", number), `-f, --follow` ("Follow log output (defaults to true when --lines is omitted)"), `-d/--debug`, `-h/--help`.

### gemini models

- Purpose: "Manage or list Gemini models." Usage line `gemini models [command]` shows no Commands block, but a `list` child exists (captured via `gemini models list --help`).
- Options: `-d/--debug`, `-o, --output-format` (choices `text`/`json`, default `text`), `-h/--help`.

### gemini models list

- Purpose: "Lists available Gemini models." Options: `-d/--debug`, `-o, --output-format` (choices `text`/`json`, default `text`), `-h/--help`. (Live listing not executed; documented from help only.)

## 8. Model and reasoning options

- `-m, --model` — captured at root ("Model", string); no default or choices in help → Default Unknown.
- `--list-models` — captured at root ("List available Gemini models and exit.").
- `gemini models` / `gemini models list` — captured commands; `models list` supports `-o text|json`.
- `gemini gemma …` — captured commands to set up/run/stop/status/log a local Gemma LiteRT-LM routing server (`gemma setup --port` default `9379`).
- Model env vars: not found in any captured `--help` stdout. The only model-adjacent env vars in the transcript are auth env vars printed by the captured `gemini help` failure stderr: `GEMINI_API_KEY`, `GOOGLE_GENAI_USE_VERTEXAI`, `GOOGLE_GENAI_USE_GCA`.
- Interactive slash commands (docs only — the CLI help does not list slash commands): `/model` ("Manage model configuration." with sub-commands `manage` — "Opens a dialog to configure the model." — and `set` — "Set the model to use. Usage: /model set <model-name> [--persist]") per the docs command reference **[docs]**. A `/model-usage` slash command is **not found** — it appears neither in captured help nor in the docs command-reference listing (built-in list: /about /agents /auth /bug /chat /clear /commands /compress /copy /directory /docs /editor /extensions /help /hooks /ide /init /mcp /memory /model /permissions /plan /policies /privacy /quit /restore /rewind /resume /settings /shells /setup-github /skills /stats /terminal-setup /theme /tools /upgrade /vim).
- Model aliases (`auto`, `pro`, `flash`, `flash-lite`) and a default of `auto` for `-m` are documented on the docs CLI reference page **[docs]** — docs-only; the captured help states no default.
- Thinking/reasoning knobs (thinking budget, temperature) are documented on the docs "Model configuration" page **[docs]**; no such CLI option appears in captured help.

## 9. Permission and sandbox options

- `--approval-mode` — captured choices and meanings, quoted from help: "Set the approval mode: default (prompt for approval), auto_edit (auto-approve edit tools), yolo (auto-approve all tools), plan (read-only mode)". Default not stated in help (docs say `default` **[docs]**).
- `-y, --yolo` — captured text: "Automatically accept all actions (aka YOLO mode, see https://www.youtube.com/watch?v=xvFZjo5PgG0 for more details)?" default `false`. The docs page labels it "Deprecated. Auto-approve all actions. Use --approval-mode=yolo instead." **[docs]**. **Unsafe:** auto-approves all tool actions, including edits and shell commands; documented effect means the agent can act with the user's permissions without per-action confirmation. It does not guarantee safety of the executed actions, and it provides no sandboxing by itself.
- `--allowed-tools` — captured with in-help deprecation: "[DEPRECATED: Use Policy Engine instead See https://geminicli.com/docs/core/policy-engine] Tools that are allowed to run without confirmation". **Unsafe** when populated: named tools run without confirmation.
- `--exclude-tools` — not present at root (only under `gemini mcp add`, scoping a server's tools).
- `--policy` / `--admin-policy` — captured; load additional (admin) policy files/directories for the Policy Engine.
- MCP-scoped bypass: `gemini mcp add --trust` — captured: "Trust the server (bypass all tool call confirmation prompts)". **Unsafe** — removes confirmation prompts for that server's tools.
- Consent-skipper flags (captured, each default `false`): `extensions install --consent`, `extensions link --consent`, `skills install --consent`, `skills link --consent` ("Acknowledge the security risks … and skip the confirmation prompt") and `gemma setup --consent` ("Skip interactive consent prompt (implies acceptance)"). **Unsafe** in unattended contexts: they bypass human security confirmations.
- Sandbox: `-s, --sandbox` (captured, boolean, no default in help; docs default `false` **[docs]**). Sandbox docs page covers isolation of tool execution **[docs]**.
- Recommendation stance: for unattended/headless runs, prefer the narrowest mode that works (e.g. `--approval-mode plan` for read-only analysis); broad bypass (`--yolo` / `--approval-mode yolo`, `--allowed-tools`, `--trust`, `--consent`) should not be recommended as a default because help/docs describe them as removing confirmation gates without guaranteeing the safety of executed actions.

## 10. Automation and structured output

- `-o, --output-format` — captured at root with choices `text`, `json`, `stream-json` (no default in help; docs default `text` **[docs]**). Subsets exist on `gemini models list` and `gemini extensions list` (`text`/`json`, default `text`).
- `--raw-output` / `--accept-raw-output-risk` — captured; raw disables output sanitization (warning quoted in Global options).
- Exit-and-list automation flags (captured): `--list-extensions`, `--list-models`, `--list-sessions`; mutation counterparts `--delete-session`, `--session-file`, `--session-id`.
- ACP: `--acp` and deprecated `--experimental-acp` (captured) for editor/IDE integrations. IDE integration is also a docs feature page **[docs]**.
- Extensions/skills/hooks/MCP management (captured subcommands above) are the CLI-side automation surface; docs add extension lifecycle detail **[docs]**.
- Checkpointing: **not found** in captured help (no `--checkpointing` flag, no checkpoint subcommand); docs document Checkpointing and the `/restore` slash command **[docs]**.
- Telemetry: **not found** in captured help (no telemetry option on any captured command); docs have a Telemetry page and configuration-reference **[docs]** (docs-only).
- Policy engine: `--policy` / `--admin-policy` captured; docs page `/docs/reference/policy-engine` **[docs]**.

## 11. Limitations and unknowns

- Confirmed-by-help: the full 35-command tree, all option tables above, version `0.72.1` (captured `gemini --version`).
- Docs-only: `gemini update`; `/model`, `/mcp`, `/resume`, `/permissions`, `/restore` and other slash commands; model aliases and `auto` default; `--experimental-zed-integration`; `gemini skills enable/disable --all`; sandbox default `false`; `--output-format` default `text`; `--yolo` deprecation notice; Checkpointing and Telemetry features; policy-engine reference.
- Not-found-in-help: `--checkpointing`, `--telemetry` (any telemetry option), root `--exclude-tools`, `--add-dir` alias, `/model-usage`, model env vars (only auth env vars seen, from a captured stderr).
- Help-failed: `gemini help` (exit 41; auth-gated). This is not a command but a quirk — the word is treated as a positional query.
- Needs-testing / unknown: actual defaults of `-m`, `-s`, `-o`, `--approval-mode` at runtime (help does not state them); behavior of `--session-file`; exact `stream-json` event schema (docs-only description); whether `gemini models` has additional hidden children (none advertised).
- Quirks observed: (1) `gemini models` usage line hides its `list` child; (2) `--experimental-acp` still present alongside `--acp`; (3) `extensions disable --scope` default prints as `"User"` (capital U) while `skills disable --scope` uses lowercase choices; (4) docs site banner states Gemini CLI was replaced by "Antigravity CLI" for unpaid tier users (docs observation, unrelated to the help surface).
- Safety note: no command was executed without `--help`/`-h`/`--version`; live listings (`models list`, `mcp list`, `extensions list`, `--list-*`) were documented from help text only.

## 12. Command coverage checklist

Status legend: `help-extracted` = help text captured via the capture tool.

| Command | Help invocation(s) attempted | Status | Notes |
|---|---|---|---|
| gemini (root) | `gemini --help` | help-extracted | also `gemini --version` |
| gemini mcp | `gemini mcp --help` | help-extracted | |
| gemini mcp add | `gemini mcp add --help` | help-extracted | |
| gemini mcp remove | `gemini mcp remove --help` | help-extracted | |
| gemini mcp list | `gemini mcp list --help` | help-extracted | |
| gemini mcp enable | `gemini mcp enable --help` | help-extracted | |
| gemini mcp disable | `gemini mcp disable --help` | help-extracted | |
| gemini extensions | `gemini extensions --help` | help-extracted | alias `extension` |
| gemini extensions install | `gemini extensions install --help` | help-extracted | |
| gemini extensions uninstall | `gemini extensions uninstall --help` | help-extracted | |
| gemini extensions list | `gemini extensions list --help` | help-extracted | |
| gemini extensions update | `gemini extensions update --help` | help-extracted | |
| gemini extensions disable | `gemini extensions disable --help` | help-extracted | |
| gemini extensions enable | `gemini extensions enable --help` | help-extracted | |
| gemini extensions link | `gemini extensions link --help` | help-extracted | |
| gemini extensions new | `gemini extensions new --help` | help-extracted | |
| gemini extensions validate | `gemini extensions validate --help` | help-extracted | |
| gemini extensions config | `gemini extensions config --help` | help-extracted | |
| gemini skills | `gemini skills --help` | help-extracted | alias `skill` |
| gemini skills list | `gemini skills list --help` | help-extracted | |
| gemini skills enable | `gemini skills enable --help` | help-extracted | |
| gemini skills disable | `gemini skills disable --help` | help-extracted | |
| gemini skills install | `gemini skills install --help` | help-extracted | |
| gemini skills link | `gemini skills link --help` | help-extracted | |
| gemini skills uninstall | `gemini skills uninstall --help` | help-extracted | |
| gemini hooks | `gemini hooks --help` | help-extracted | alias `hook` |
| gemini hooks migrate | `gemini hooks migrate --help` | help-extracted | |
| gemini gemma | `gemini gemma --help` | help-extracted | |
| gemini gemma setup | `gemini gemma setup --help` | help-extracted | |
| gemini gemma start | `gemini gemma start --help` | help-extracted | |
| gemini gemma stop | `gemini gemma stop --help` | help-extracted | |
| gemini gemma status | `gemini gemma status --help` | help-extracted | |
| gemini gemma logs | `gemini gemma logs --help` | help-extracted | |
| gemini models | `gemini models --help`, `gemini models -h` | help-extracted (alternative mechanism) | both captured; child not advertised in usage line |
| gemini models list | `gemini models list --help` | help-extracted | discovered by probing |
| (non-command) gemini help | `gemini help` | help-failed | exit 41; treated as positional query; auth-gated headless path |

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **38** (37 succeeded, 1 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ gemini --version`

- Exit code: `0` · succeeded · duration 1.56 s · stdout 7 B · stderr 0 B

````text
0.72.1
````

`$ gemini --help`

- Exit code: `0` · succeeded · duration 1.57 s · stdout 4134 B · stderr 0 B

````text
Usage: gemini [options] [command]

Gemini CLI - Defaults to interactive mode. Use -p/--prompt for non-interactive (headless) mode.

Commands:
  gemini mcp                   Manage MCP servers
  gemini extensions <command>  Manage Gemini CLI extensions.  [aliases: extension]
  gemini skills <command>      Manage agent skills.  [aliases: skill]
  gemini hooks <command>       Manage Gemini CLI hooks.  [aliases: hook]
  gemini gemma                 Manage local Gemma model routing
  gemini models [command]      Manage or list Gemini models.
  gemini [query..]             Launch Gemini CLI  [default]

Positionals:
  query  Initial prompt. Runs in interactive mode by default; use -p/--prompt for non-interactive.

Options:
  -d, --debug                     Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -m, --model                     Model  [string]
  -p, --prompt                    Run in non-interactive (headless) mode with the given prompt. Appended to input on stdin (if any).  [string]
  -i, --prompt-interactive        Execute the provided prompt and continue in interactive mode  [string]
      --skip-trust                Trust the current workspace for this session.  [boolean] [default: false]
  -w, --worktree                  Start Gemini in a new git worktree. If no name is provided, one is generated automatically.  [string]
  -s, --sandbox                   Run in sandbox?  [boolean]
  -y, --yolo                      Automatically accept all actions (aka YOLO mode, see https://www.youtube.com/watch?v=xvFZjo5PgG0 for more details)?  [boolean] [default: false]
      --approval-mode             Set the approval mode: default (prompt for approval), auto_edit (auto-approve edit tools), yolo (auto-approve all tools), plan (read-only mode)  [string] [choices: "default", "auto_edit", "yolo", "plan"]
      --policy                    Additional policy files or directories to load (comma-separated or multiple --policy)  [array]
      --admin-policy              Additional admin policy files or directories to load (comma-separated or multiple --admin-policy)  [array]
      --acp                       Starts the agent in ACP mode  [boolean]
      --experimental-acp          Starts the agent in ACP mode (deprecated, use --acp instead)  [boolean]
      --allowed-mcp-server-names  Allowed MCP server names  [array]
      --allowed-tools             [DEPRECATED: Use Policy Engine instead See https://geminicli.com/docs/core/policy-engine] Tools that are allowed to run without confirmation  [array]
  -e, --extensions                A list of extensions to use. If not provided, all extensions are used.  [array]
  -l, --list-extensions           List all available extensions and exit.  [boolean]
      --list-models               List available Gemini models and exit.  [boolean]
  -r, --resume                    Resume a previous session. Use "latest" for most recent or index number (e.g. --resume 5)  [string]
      --session-file              Load a session from a JSON file  [string]
      --session-id                Start a new session with a manually provided UUID.  [string]
      --list-sessions             List available sessions for the current project and exit.  [boolean]
      --delete-session            Delete a session by index number (use --list-sessions to see available sessions).  [string]
      --include-directories       Additional directories to include in the workspace (comma-separated or multiple --include-directories)  [array]
      --screen-reader             Enable screen reader mode for accessibility.  [boolean]
  -o, --output-format             The format of the CLI output.  [string] [choices: "text", "json", "stream-json"]
      --raw-output                Disable sanitization of model output (e.g. allow ANSI escape sequences). WARNING: This can be a security risk if the model output is untrusted.  [boolean]
      --accept-raw-output-risk    Suppress the security warning when using --raw-output.  [boolean]
  -v, --version                   Show version number  [boolean]
  -h, --help                      Show help  [boolean]
````

`$ gemini mcp --help`

- Exit code: `0` · succeeded · duration 1.57 s · stdout 533 B · stderr 0 B

````text
gemini mcp

Manage MCP servers

Commands:
  gemini mcp add <name> <commandOrUrl> [args...]  Add a server
  gemini mcp remove <name>                        Remove a server
  gemini mcp list                                 List all configured MCP servers
  gemini mcp enable <name>                        Enable an MCP server
  gemini mcp disable <name>                       Disable an MCP server

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini hooks --help`

- Exit code: `0` · succeeded · duration 2.21 s · stdout 266 B · stderr 0 B

````text
gemini hooks <command>

Manage Gemini CLI hooks.

Commands:
  gemini hooks migrate  Migrate hooks from Claude Code to Gemini CLI

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini extensions --help`

- Exit code: `0` · succeeded · duration 2.04 s · stdout 1365 B · stderr 0 B

````text
gemini extensions <command>

Manage Gemini CLI extensions.

Commands:
  gemini extensions install <source> [--auto-update] [--pre-release]  Installs an extension from a git repository URL or a local path.
  gemini extensions uninstall [names..]                               Uninstalls one or more extensions.
  gemini extensions list                                              Lists installed extensions.
  gemini extensions update [<name>] [--all]                           Updates all extensions or a named extension to the latest version.
  gemini extensions disable [--scope] <name>                          Disables an extension.
  gemini extensions enable [--scope] <name>                           Enables an extension.
  gemini extensions link <path>                                       Links an extension from a local path. Updates made to the local path will always be reflected.
  gemini extensions new <path> [template]                             Create a new extension from a boilerplate example.
  gemini extensions validate <path>                                   Validates an extension from a local path.
  gemini extensions config [name] [setting]                           Configure extension settings.

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini gemma --help`

- Exit code: `0` · succeeded · duration 1.53 s · stdout 478 B · stderr 0 B

````text
gemini gemma

Manage local Gemma model routing

Commands:
  gemini gemma setup   Download and configure Gemma local model routing
  gemini gemma start   Start the LiteRT-LM server
  gemini gemma stop    Stop the LiteRT-LM server
  gemini gemma status  Check Gemma local model routing status
  gemini gemma logs    View LiteRT-LM server logs

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini models --help`

- Exit code: `0` · succeeded · duration 2.51 s · stdout 315 B · stderr 0 B

````text
gemini models [command]

Manage or list Gemini models.

Options:
  -d, --debug          Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -o, --output-format  The format of the CLI output.  [string] [choices: "text", "json"] [default: "text"]
  -h, --help           Show help  [boolean]
````

`$ gemini skills --help`

- Exit code: `0` · succeeded · duration 1.64 s · stdout 787 B · stderr 0 B

````text
gemini skills <command>

Manage agent skills.

Commands:
  gemini skills list [--all]                         Lists discovered agent skills.
  gemini skills enable <name>                        Enables an agent skill.
  gemini skills disable <name> [--scope]             Disables an agent skill.
  gemini skills install <source> [--scope] [--path]  Installs an agent skill from a git repository URL or a local path.
  gemini skills link <path>                          Links an agent skill from a local path. Updates to the source will be reflected immediately.
  gemini skills uninstall <name> [--scope]           Uninstalls an agent skill by name.

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini models list --help`

- Exit code: `0` · succeeded · duration 2.41 s · stdout 311 B · stderr 0 B

````text
gemini models list

Lists available Gemini models.

Options:
  -d, --debug          Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -o, --output-format  The format of the CLI output.  [string] [choices: "text", "json"] [default: "text"]
  -h, --help           Show help  [boolean]
````

`$ gemini models -h`

- Exit code: `0` · succeeded · duration 2.3 s · stdout 315 B · stderr 0 B

````text
gemini models [command]

Manage or list Gemini models.

Options:
  -d, --debug          Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -o, --output-format  The format of the CLI output.  [string] [choices: "text", "json"] [default: "text"]
  -h, --help           Show help  [boolean]
````

`$ gemini mcp add --help`

- Exit code: `0` · succeeded · duration 1.53 s · stdout 1248 B · stderr 0 B

````text
Usage: gemini mcp add [options] <name> <commandOrUrl> [args...]

Positionals:
  name          Name of the server  [string] [required]
  commandOrUrl  Command (stdio) or URL (sse, http)  [string] [required]

Options:
  -d, --debug              Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -s, --scope              Configuration scope (user or project)  [string] [choices: "user", "project"] [default: "project"]
  -t, --transport, --type  Transport type (stdio, sse, http)  [string] [choices: "stdio", "sse", "http"] [default: "stdio"]
  -e, --env                Set environment variables (e.g. -e KEY=value)  [array]
  -H, --header             Set HTTP headers for SSE and HTTP transports (e.g. -H "X-Api-Key: abc123" -H "Authorization: Bearer abc123")  [array]
      --timeout            Set connection timeout in milliseconds  [number]
      --trust              Trust the server (bypass all tool call confirmation prompts)  [boolean]
      --description        Set the description for the server  [string]
      --include-tools      A comma-separated list of tools to include  [array]
      --exclude-tools      A comma-separated list of tools to exclude  [array]
  -h, --help               Show help  [boolean]
````

`$ gemini mcp remove --help`

- Exit code: `0` · succeeded · duration 1.77 s · stdout 354 B · stderr 0 B

````text
Usage: gemini mcp remove [options] <name>

Positionals:
  name  Name of the server  [string] [required]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -s, --scope  Configuration scope (user or project)  [string] [choices: "user", "project"] [default: "project"]
  -h, --help   Show help  [boolean]
````

`$ gemini mcp list --help`

- Exit code: `0` · succeeded · duration 2.65 s · stdout 186 B · stderr 0 B

````text
gemini mcp list

List all configured MCP servers

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini mcp enable --help`

- Exit code: `0` · succeeded · duration 3.08 s · stdout 329 B · stderr 0 B

````text
gemini mcp enable <name>

Enable an MCP server

Positionals:
  name  MCP server name to enable  [string] [required]

Options:
  -d, --debug    Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --session  Clear session-only disable  [boolean] [default: false]
  -h, --help     Show help  [boolean]
````

`$ gemini mcp disable --help`

- Exit code: `0` · succeeded · duration 4.48 s · stdout 338 B · stderr 0 B

````text
gemini mcp disable <name>

Disable an MCP server

Positionals:
  name  MCP server name to disable  [string] [required]

Options:
  -d, --debug    Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --session  Disable for current session only  [boolean] [default: false]
  -h, --help     Show help  [boolean]
````

`$ gemini extensions install --help`

- Exit code: `0` · succeeded · duration 1.54 s · stdout 843 B · stderr 0 B

````text
gemini extensions install <source> [--auto-update] [--pre-release]

Installs an extension from a git repository URL or a local path.

Positionals:
  source  The github URL or local path of the extension to install.  [string] [required]

Options:
  -d, --debug          Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --ref            The git ref to install from.  [string]
      --auto-update    Enable auto-update for this extension.  [boolean]
      --pre-release    Enable pre-release versions for this extension.  [boolean]
      --consent        Acknowledge the security risks of installing an extension and skip the confirmation prompt.  [boolean] [default: false]
      --skip-settings  Skip the configuration on install process.  [boolean] [default: false]
  -h, --help           Show help  [boolean]
````

`$ gemini extensions uninstall --help`

- Exit code: `0` · succeeded · duration 1.86 s · stdout 400 B · stderr 0 B

````text
gemini extensions uninstall [names..]

Uninstalls one or more extensions.

Positionals:
  names  The name(s) or source path(s) of the extension(s) to uninstall.  [array] [default: []]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --all    Uninstall all installed extensions.  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini extensions list --help`

- Exit code: `0` · succeeded · duration 2.24 s · stdout 312 B · stderr 0 B

````text
gemini extensions list

Lists installed extensions.

Options:
  -d, --debug          Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -o, --output-format  The format of the CLI output.  [string] [choices: "text", "json"] [default: "text"]
  -h, --help           Show help  [boolean]
````

`$ gemini extensions update --help`

- Exit code: `0` · succeeded · duration 1.83 s · stdout 365 B · stderr 0 B

````text
gemini extensions update [<name>] [--all]

Updates all extensions or a named extension to the latest version.

Positionals:
  name  The name of the extension to update.  [string]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --all    Update all extensions.  [boolean]
  -h, --help   Show help  [boolean]
````

`$ gemini extensions disable --help`

- Exit code: `0` · succeeded · duration 1.59 s · stdout 367 B · stderr 0 B

````text
gemini extensions disable [--scope] <name>

Disables an extension.

Positionals:
  name  The name of the extension to disable.  [string] [required]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --scope  The scope to disable the extension in.  [string] [default: "User"]
  -h, --help   Show help  [boolean]
````

`$ gemini extensions enable --help`

- Exit code: `0` · succeeded · duration 1.75 s · stdout 388 B · stderr 0 B

````text
gemini extensions enable [--scope] <name>

Enables an extension.

Positionals:
  name  The name of the extension to enable.  [string] [required]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --scope  The scope to enable the extension in. If not set, will be enabled in all scopes.  [string]
  -h, --help   Show help  [boolean]
````

`$ gemini extensions link --help`

- Exit code: `0` · succeeded · duration 1.88 s · stdout 482 B · stderr 0 B

````text
gemini extensions link <path>

Links an extension from a local path. Updates made to the local path will always be reflected.

Positionals:
  path  The name of the extension to link.  [string] [required]

Options:
  -d, --debug    Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --consent  Acknowledge the security risks of installing an extension and skip the confirmation prompt.  [boolean] [default: false]
  -h, --help     Show help  [boolean]
````

`$ gemini extensions new --help`

- Exit code: `0` · succeeded · duration 2.26 s · stdout 477 B · stderr 0 B

````text
gemini extensions new <path> [template]

Create a new extension from a boilerplate example.

Positionals:
  path      The path to create the extension in.  [string] [required]
  template  The boilerplate template to use.  [string] [choices: "custom-commands", "exclude-tools", "hooks", "mcp-server", "policies", "skills", "themes-example"]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini extensions validate --help`

- Exit code: `0` · succeeded · duration 2.12 s · stdout 296 B · stderr 0 B

````text
gemini extensions validate <path>

Validates an extension from a local path.

Positionals:
  path  The path of the extension to validate.  [string] [required]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini extensions config --help`

- Exit code: `0` · succeeded · duration 2.53 s · stdout 462 B · stderr 0 B

````text
gemini extensions config [name] [setting]

Configure extension settings.

Positionals:
  name     Name of the extension to configure.  [string]
  setting  The specific setting to configure (name or env var).  [string]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --scope  The scope to set the setting in.  [string] [choices: "user", "workspace"] [default: "user"]
  -h, --help   Show help  [boolean]
````

`$ gemini skills list --help`

- Exit code: `0` · succeeded · duration 4.81 s · stdout 281 B · stderr 0 B

````text
gemini skills list [--all]

Lists discovered agent skills.

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --all    Show all skills, including built-in ones.  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini skills enable --help`

- Exit code: `0` · succeeded · duration 2.54 s · stdout 266 B · stderr 0 B

````text
gemini skills enable <name>

Enables an agent skill.

Positionals:
  name  The name of the skill to enable.  [string] [required]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -h, --help   Show help  [boolean]
````

`$ gemini skills disable --help`

- Exit code: `0` · succeeded · duration 2.98 s · stdout 413 B · stderr 0 B

````text
gemini skills disable <name> [--scope]

Disables an agent skill.

Positionals:
  name  The name of the skill to disable.  [string] [required]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -s, --scope  The scope to disable the skill in (user or workspace).  [string] [choices: "user", "workspace"] [default: "workspace"]
  -h, --help   Show help  [boolean]
````

`$ gemini skills install --help`

- Exit code: `0` · succeeded · duration 3.64 s · stdout 745 B · stderr 0 B

````text
gemini skills install <source> [--scope] [--path]

Installs an agent skill from a git repository URL or a local path.

Positionals:
  source  The git repository URL or local path of the skill to install.  [string] [required]

Options:
  -d, --debug    Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --scope    The scope to install the skill into. Defaults to "user" (global).  [choices: "user", "workspace"] [default: "user"]
      --path     Sub-path within the repository to install from (only used for git repository sources).  [string]
      --consent  Acknowledge the security risks of installing a skill and skip the confirmation prompt.  [boolean] [default: false]
  -h, --help     Show help  [boolean]
````

`$ gemini skills link --help`

- Exit code: `0` · succeeded · duration 3.88 s · stdout 600 B · stderr 0 B

````text
gemini skills link <path>

Links an agent skill from a local path. Updates to the source will be reflected immediately.

Positionals:
  path  The local path of the skill to link.  [string] [required]

Options:
  -d, --debug    Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --scope    The scope to link the skill into. Defaults to "user" (global).  [choices: "user", "workspace"] [default: "user"]
      --consent  Acknowledge the security risks of linking a skill and skip the confirmation prompt.  [boolean] [default: false]
  -h, --help     Show help  [boolean]
````

`$ gemini skills uninstall --help`

- Exit code: `0` · succeeded · duration 5.25 s · stdout 426 B · stderr 0 B

````text
gemini skills uninstall <name> [--scope]

Uninstalls an agent skill by name.

Positionals:
  name  The name of the skill to uninstall.  [string] [required]

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --scope  The scope to uninstall the skill from. Defaults to "user" (global).  [choices: "user", "workspace"] [default: "user"]
  -h, --help   Show help  [boolean]
````

`$ gemini hooks migrate --help`

- Exit code: `0` · succeeded · duration 3.57 s · stdout 296 B · stderr 0 B

````text
gemini hooks migrate

Migrate hooks from Claude Code to Gemini CLI

Options:
  -d, --debug        Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --from-claude  Migrate from Claude Code hooks  [boolean] [default: false]
  -h, --help         Show help  [boolean]
````

`$ gemini gemma setup --help`

- Exit code: `0` · succeeded · duration 3.71 s · stdout 649 B · stderr 0 B

````text
gemini gemma setup

Download and configure Gemma local model routing

Options:
  -d, --debug       Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --port        Port for the LiteRT server  [number] [default: 9379]
      --skip-model  Skip model download (binary only)  [boolean] [default: false]
      --start       Start the server after setup  [boolean] [default: true]
      --force       Re-download binary and model even if already present  [boolean] [default: false]
      --consent     Skip interactive consent prompt (implies acceptance)  [boolean] [default: false]
  -h, --help        Show help  [boolean]
````

`$ gemini gemma start --help`

- Exit code: `0` · succeeded · duration 3.68 s · stdout 236 B · stderr 0 B

````text
gemini gemma start

Start the LiteRT-LM server

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --port   Port for the LiteRT server  [number]
  -h, --help   Show help  [boolean]
````

`$ gemini gemma stop --help`

- Exit code: `0` · succeeded · duration 3.72 s · stdout 247 B · stderr 0 B

````text
gemini gemma stop

Stop the LiteRT-LM server

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --port   Port where the LiteRT server is running  [number]
  -h, --help   Show help  [boolean]
````

`$ gemini gemma status --help`

- Exit code: `0` · succeeded · duration 3.46 s · stdout 258 B · stderr 0 B

````text
gemini gemma status

Check Gemma local model routing status

Options:
  -d, --debug  Run in debug mode (open debug console with F12)  [boolean] [default: false]
      --port   Port to check for the LiteRT server  [number]
  -h, --help   Show help  [boolean]
````

`$ gemini gemma logs --help`

- Exit code: `0` · succeeded · duration 4.4 s · stdout 352 B · stderr 0 B

````text
gemini gemma logs

View LiteRT-LM server logs

Options:
  -d, --debug   Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -n, --lines   Show the last N lines and exit (omit to follow live)  [number]
  -f, --follow  Follow log output (defaults to true when --lines is omitted)  [boolean]
  -h, --help    Show help  [boolean]
````

`$ gemini help`

- Exit code: `41` · failed · duration 2.53 s · stdout 4134 B · stderr 198 B

````text
Usage: gemini [options] [command]

Gemini CLI - Defaults to interactive mode. Use -p/--prompt for non-interactive (headless) mode.

Commands:
  gemini mcp                   Manage MCP servers
  gemini extensions <command>  Manage Gemini CLI extensions.  [aliases: extension]
  gemini skills <command>      Manage agent skills.  [aliases: skill]
  gemini hooks <command>       Manage Gemini CLI hooks.  [aliases: hook]
  gemini gemma                 Manage local Gemma model routing
  gemini models [command]      Manage or list Gemini models.
  gemini [query..]             Launch Gemini CLI  [default]

Positionals:
  query  Initial prompt. Runs in interactive mode by default; use -p/--prompt for non-interactive.

Options:
  -d, --debug                     Run in debug mode (open debug console with F12)  [boolean] [default: false]
  -m, --model                     Model  [string]
  -p, --prompt                    Run in non-interactive (headless) mode with the given prompt. Appended to input on stdin (if any).  [string]
  -i, --prompt-interactive        Execute the provided prompt and continue in interactive mode  [string]
      --skip-trust                Trust the current workspace for this session.  [boolean] [default: false]
  -w, --worktree                  Start Gemini in a new git worktree. If no name is provided, one is generated automatically.  [string]
  -s, --sandbox                   Run in sandbox?  [boolean]
  -y, --yolo                      Automatically accept all actions (aka YOLO mode, see https://www.youtube.com/watch?v=xvFZjo5PgG0 for more details)?  [boolean] [default: false]
      --approval-mode             Set the approval mode: default (prompt for approval), auto_edit (auto-approve edit tools), yolo (auto-approve all tools), plan (read-only mode)  [string] [choices: "default", "auto_edit", "yolo", "plan"]
      --policy                    Additional policy files or directories to load (comma-separated or multiple --policy)  [array]
      --admin-policy              Additional admin policy files or directories to load (comma-separated or multiple --admin-policy)  [array]
      --acp                       Starts the agent in ACP mode  [boolean]
      --experimental-acp          Starts the agent in ACP mode (deprecated, use --acp instead)  [boolean]
      --allowed-mcp-server-names  Allowed MCP server names  [array]
      --allowed-tools             [DEPRECATED: Use Policy Engine instead See https://geminicli.com/docs/core/policy-engine] Tools that are allowed to run without confirmation  [array]
  -e, --extensions                A list of extensions to use. If not provided, all extensions are used.  [array]
  -l, --list-extensions           List all available extensions and exit.  [boolean]
      --list-models               List available Gemini models and exit.  [boolean]
  -r, --resume                    Resume a previous session. Use "latest" for most recent or index number (e.g. --resume 5)  [string]
      --session-file              Load a session from a JSON file  [string]
      --session-id                Start a new session with a manually provided UUID.  [string]
      --list-sessions             List available sessions for the current project and exit.  [boolean]
      --delete-session            Delete a session by index number (use --list-sessions to see available sessions).  [string]
      --include-directories       Additional directories to include in the workspace (comma-separated or multiple --include-directories)  [array]
      --screen-reader             Enable screen reader mode for accessibility.  [boolean]
  -o, --output-format             The format of the CLI output.  [string] [choices: "text", "json", "stream-json"]
      --raw-output                Disable sanitization of model output (e.g. allow ANSI escape sequences). WARNING: This can be a security risk if the model output is untrusted.  [boolean]
      --accept-raw-output-risk    Suppress the security warning when using --raw-output.  [boolean]
  -v, --version                   Show version number  [boolean]
  -h, --help                      Show help  [boolean]
````

````text
Please set an Auth method in your /home/z/.gemini/settings.json or specify one of the following environment variables before running: GEMINI_API_KEY, GOOGLE_GENAI_USE_VERTEXAI, GOOGLE_GENAI_USE_GCA
````


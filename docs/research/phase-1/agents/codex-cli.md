# OpenAI Codex CLI — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | Codex CLI |
| Vendor | OpenAI |
| Executable name | `codex` |
| Installed version | `0.174.0` |
| Executable path | `/home/z/.npm-global/bin/codex` |
| Official website | https://developers.openai.com/codex |
| Official documentation | https://learn.chatgpt.com/docs/codex/cli (CLI quickstart/reference) and https://developers.openai.com/codex |
| Source repository | https://github.com/openai/codex |
| Package / distribution channel | npm: @openai/codex@0.174.0 (registry.npmjs.org) |
| Runtime requirement | Node.js launcher; platform-native Rust binary selected by the package |
| Identity verification | `codex --version` → `codex-cli 0.174.0` |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- Standalone installer (recommended): `curl -fsSL https://chatgpt.com/codex/install.sh | sh`
- npm: `npm install -g @openai/codex` (documented install tab in the official quickstart)
- Homebrew: documented for macOS.

### Method used in this environment
```bash
npm install -g @openai/codex@latest
```
- Source: official npm registry, package `@openai/codex` (publisher: OpenAI).
- Package manager: npm 11.21.3, user prefix `/home/z/.npm-global`.
- Result: version 0.174.0; `codex --version` and the complete help extraction succeeded.

### Dependencies and PATH
- Node.js 24.23.0 present; `/home/z/.npm-global/bin` already on `PATH`. No additional dependencies installed.

### Caveats
- During documentation cross-check, `developers.openai.com` and `learn.chatgpt.com` returned HTTP 403 to automated fetches from this environment. The `openai/codex` GitHub repository docs are stubs that point to those pages. Consequently, this reference asserts **no** docs-only features for Codex; everything documented comes from captured CLI help output. Nothing was invented to fill that gap.
- Actual agent use requires sign-in (`codex login`); authentication was **not** performed. Help/version inspection works without authentication.

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.npm-global/bin/codex` |
| Resolved target | /home/z/.npm-global/lib/node_modules/@openai/codex/bin/codex.js (Node.js launcher script) |
| Installed version | `0.174.0` |
| Package | npm: @openai/codex@0.174.0 (registry.npmjs.org) |
| Help transcript | 96 invocations (95 succeeded, 1 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

From captured help only:

- **Interactive TUI (bare `codex`)** — `codex --help` states: *"If no subcommand is specified, options will be forwarded to the interactive CLI."* The bare invocation accepts an optional `[PROMPT]` positional: *"Optional user prompt to start the session"*.
- **Non-interactive `codex exec`** — *"Run Codex non-interactively"* (alias `e`). Takes `[PROMPT]` (*"Initial instructions for the agent. If not provided as an argument (or if `-` is used), instructions are read from stdin. If stdin is piped and a prompt is also provided, stdin is appended as a `<stdin>` block"*). Its full option set — the richest in the CLI — is documented in `### codex exec` below. It has three subcommands: `resume`, `fork`, `review`.
- **Working directory** — root-level `-C, --cd <DIR>` (*"Tell the agent to use the specified directory as its working root"*) and `--worktree` (*"Run the session in a new managed Git worktree"*) appear on the root, `exec`, `resume`, `fork`, `archive`, `delete`, `unarchive` and the `exec` subcommand helps. `codex sandbox -C` has its own wording (*"Working directory used for profile resolution and command execution"*) and `codex agents -C` another (*"Use this directory for new tasks on a remote server"*).
- **Session resume / fork** — interactive: `codex resume [SESSION_ID] [PROMPT]` (*"picker by default; use --last to continue the most recent"*) and `codex fork [SESSION_ID] [PROMPT]` (*"picker by default; use --last to fork the most recent"*). Non-interactive: `codex exec resume [SESSION_ID] [PROMPT]` and `codex exec fork <SESSION_ID> [PROMPT]`. Session management: `archive`, `unarchive`, `delete`, `queue`, `migrate-rollouts`.
- **Queueing** — `codex queue --thread <THREAD> --message <TEXT>` (*"Queue a message for an existing session"*), with optional `--resume` (*"After queueing, try to resume the thread on the local daemon or selected --remote server. A failed resume produces a warning and the command still succeeds"*).
- **Image input** — `-i, --image <FILE>...` (*"Optional image(s) to attach to the initial prompt"*) on root, `exec`, `resume`, `fork`, `archive`, `delete`, `unarchive`; `codex debug prompt-input` also accepts `-i, --image` (*"Optional image(s) to attach to the user prompt"*).
- **Cloud mode** — root-level `--cloud` (*"Open the session on Codex Cloud"*) + `--env <ENV_ID>` (*"Use this saved Cloud environment when starting a thread with --cloud"*); dedicated `codex cloud` group ([EXPERIMENTAL]) with `exec`, `status`, `list`, `apply`, `diff` children; `codex cloud exec` *"Submit a new Codex Cloud task without launching the TUI"* requires `--env <ENV_ID>`; root `codex apply <TASK_ID>` applies *"the latest diff produced by Codex agent as a `git apply` to your local working tree"*.
- **Docs-only note:** no items in this overview were sourced from the blocked official docs; everything above is from captured help.

## 5. Global options

Complete table of root-level options/flags from captured `codex --help` (long form). Where a default is stated in help it is recorded; otherwise **Unknown**.

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-c, --config` | `<key=value>` | Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML. If it fails to parse as TOML, the raw string is used as a literal. Examples in help: `-c model="o3"`, `-c 'sandbox_permissions=["disk-full-read-access"]'`, `-c shell_environment_policy.inherit=all` | Unknown | Repeatable in practice per help examples; appears on nearly every subcommand with this same text |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | Repeatable |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | Repeatable |
| `--remote` | `<ADDR>` | Connect the TUI to a remote app server endpoint. Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH` | — | On `exec` the wording differs: *"Connect to an existing app server. Explicit --model and -c model_reasoning_effort overrides update the remote thread for this turn and subsequent turns; omitted settings are inherited from the server"* |
| `--remote-auth-token-env` | `<ENV_VAR>` | Name of the environment variable containing the bearer token to send to a remote app server websocket | — | — |
| `--strict-config` | — | Error out when config.toml contains fields that are not recognized by this version of Codex | — | Flag |
| `--cloud` | — | Open the session on Codex Cloud | — | Flag; pairs with `--env` |
| `--env` | `<ENV_ID>` | Use this saved Cloud environment when starting a thread with `--cloud` | — | Required by `codex cloud exec` (its own wording: *"Target environment identifier (see `codex cloud` to browse)"*) |
| `-i, --image` | `<FILE>...` | Optional image(s) to attach to the initial prompt | — | Multiple values allowed (`...`); on `exec resume`/`exec fork` wording is *"to attach to the prompt sent after resuming/forking"* |
| `-m, --model` | `<MODEL>` | Model the agent should use | Unknown | No default model is stated anywhere in captured help |
| `--oss` | — | Use open-source provider | — | Flag |
| `--local-provider` | `<OSS_PROVIDER>` | Specify which local provider to use (lmstudio or ollama). If not specified with `--oss`, will use config default or show selection | Unknown | `lmstudio`/`ollama` named in description, but no `[possible values]` annotation is printed |
| `-p, --profile` | `<CONFIG_PROFILE_V2>` | Layer `$CODEX_HOME/<name>.config.toml` on top of the base user config | — | On `codex sandbox` the value placeholder is `<CONFIG_PROFILE>` (same description) |
| `-s, --sandbox` | `<SANDBOX_MODE>` | Select the sandbox policy to use when executing model-generated shell commands | Unknown | `[possible values: read-only, workspace-write, danger-full-access]` |
| `--approve-for-me` | — | Route approval requests through automatic review using the workspace-write sandbox | — | Flag |
| `--dangerously-bypass-approvals-and-sandbox` | — | Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed | — | Flag; unsafe/unrestricted |
| `--dangerously-bypass-hook-trust` | — | Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources | — | Flag; unsafe |
| `-C, --cd` | `<DIR>` | Tell the agent to use the specified directory as its working root | — | — |
| `--worktree` | — | Run the session in a new managed Git worktree | — | Flag |
| `--add-dir` | `<DIR>` | Additional directories that should be writable alongside the primary workspace | — | — |
| `-a, --ask-for-approval` | `<APPROVAL_POLICY>` | Configure when the model requires human approval before executing a command | Unknown | Possible values (with help's own descriptions): `on-request` — "The model decides when to ask the user for approval"; `never` — "Never ask for user approval Execution failures are immediately returned to the model" (no space/newline in help between these two sentences) |
| `--search` | — | Enable live web search. When enabled, the native Responses `web_search` tool is available to the model (no per‑call approval) | — | Flag |
| `--no-alt-screen` | — | Disable alternate screen mode. Runs the TUI in inline mode, preserving terminal scrollback history. | — | Flag |
| `--no-daemon` | — | Run without the shared background server, even if it is already running | — | Flag; on `agents` the wording is *"Run the agents overview with an embedded app server"*, on `remote-control` *"Run an embedded app-server in the foreground until Ctrl-C"* |
| `-h, --help` | — | Print help (see a summary with '-h') | — | Long help by default; `-h` gives the condensed variant (captured) |
| `-V, --version` | — | Print version | — | `codex --version` → `codex-cli 0.174.0` |

Root positional argument: `[PROMPT]` — *"Optional user prompt to start the session"*.

## 6. Complete command hierarchy

Indented tree of every command discovered via captured help, including aliases and the help text's own `[experimental]` markers. Aliases as printed by help: `exec [aliases: e]`, `apply [aliases: a]`.

- `codex` — Codex CLI; interactive TUI when no subcommand is given
  - `codex agents` — Open the agent command center to browse and switch sessions
  - `codex exec` — Run Codex non-interactively [aliases: e]
    - `codex exec resume` — Resume a previous session by id or pick the most recent with --last
    - `codex exec fork` — Fork a previous session by id into a new session
    - `codex exec review` — Run a code review against the current repository
    - `codex exec help` — Print this message or the help of the given subcommand(s)
  - `codex review` — Run a code review non-interactively
  - `codex login` — Manage login
    - `codex login status` — Show login status
    - `codex login help` — Print this message or the help of the given subcommand(s)
  - `codex logout` — Remove stored authentication credentials
  - `codex mcp` — Manage external MCP servers for Codex
    - `codex mcp list` — (no description in help)
    - `codex mcp get` — (no description in help)
    - `codex mcp add` — (no description in help)
    - `codex mcp remove` — (no description in help)
    - `codex mcp login` — (no description in help)
    - `codex mcp logout` — (no description in help)
    - `codex mcp help` — Print this message or the help of the given subcommand(s)
  - `codex plugin` — Manage Codex plugins
    - `codex plugin add` — Install a plugin from a configured or remote marketplace
    - `codex plugin list` — List plugins available from configured and remote marketplaces
    - `codex plugin marketplace` — Add, list, upgrade, or remove configured plugin marketplaces
      - `codex plugin marketplace add` — Add a local or Git marketplace to the configured marketplace sources
      - `codex plugin marketplace list` — List plugin marketplaces Codex is currently considering and their roots
      - `codex plugin marketplace upgrade` — Refresh configured Git marketplace snapshots
      - `codex plugin marketplace remove` — Remove a configured marketplace source by name
      - `codex plugin marketplace help` — Print this message or the help of the given subcommand(s)
    - `codex plugin remove` — Uninstall a plugin and remove its local cache
    - `codex plugin help` — Print this message or the help of the given subcommand(s)
  - `codex app-server` — [experimental] Run the app server or related tooling
    - `codex app-server daemon` — Manage the local app-server daemon
      - `codex app-server daemon bootstrap` — Install durable local app-server management for SSH-driven use
      - `codex app-server daemon start` — Start the local app server daemon if it is not already running
      - `codex app-server daemon restart` — Restart the local app server daemon
      - `codex app-server daemon update` — Update the daemon package (may interrupt running work)
      - `codex app-server daemon enable-remote-control` — Enable remote control for future starts and a currently running managed daemon
      - `codex app-server daemon disable-remote-control` — Disable remote control for future starts and a currently running managed daemon
      - `codex app-server daemon stop` — Stop the local app server daemon
      - `codex app-server daemon version` — Print local CLI and running app-server versions as JSON
      - `codex app-server daemon help` — Print this message or the help of the given subcommand(s)
    - `codex app-server proxy` — Proxy stdio bytes to the running app-server control socket
    - `codex app-server generate-ts` — [experimental] Generate TypeScript bindings for the app server protocol
    - `codex app-server generate-json-schema` — [experimental] Generate JSON Schema for the app server protocol
    - `codex app-server help` — Print this message or the help of the given subcommand(s)
  - `codex remote-control` — [experimental] Manage the app-server daemon with remote control enabled
    - `codex remote-control start` — Start the app-server daemon with remote control enabled
    - `codex remote-control stop` — Stop the app-server daemon
    - `codex remote-control pair` — Create and print a short-lived manual pairing code
    - `codex remote-control help` — Print this message or the help of the given subcommand(s)
  - `codex completion` — Generate shell completion scripts
  - `codex update` — Update Codex to the latest version
  - `codex doctor` — Diagnose local Codex installation, config, auth, and runtime health
  - `codex sandbox` — Run commands within a Codex-provided sandbox
    - `codex sandbox uninstall` — Remove the legacy Windows sandbox's machine-wide accounts and network rules
    - `codex sandbox help` — Print this message or the help of the given subcommand(s)
  - `codex debug` — Debugging tools
    - `codex debug models` — Render the raw model catalog as JSON
    - `codex debug app-server` — Tooling: helps debug the app server
      - `codex debug app-server send-message-v2` — (no description in help)
      - `codex debug app-server help` — Print this message or the help of the given subcommand(s)
    - `codex debug prompt-input` — Render the model-visible prompt input list as JSON
    - `codex debug help` — Print this message or the help of the given subcommand(s)
  - `codex apply` — Apply the latest diff produced by Codex agent as a `git apply` to your local working tree [aliases: a]
  - `codex resume` — Resume a previous interactive session (picker by default; use --last to continue the most recent)
  - `codex queue` — Queue a message for an existing session
  - `codex archive` — Archive a saved session by id or session name
  - `codex delete` — Permanently delete a saved session by id or session name
  - `codex migrate-rollouts` — Inspect or migrate legacy local sessions to paginated thread history
  - `codex migrate-nfs-db` — [experimental] Migrate configured SQLite databases to DELETE mode in place
  - `codex unarchive` — Unarchive a saved session by id or session name
  - `codex fork` — Fork a previous interactive session (picker by default; use --last to fork the most recent)
  - `codex cloud` — [EXPERIMENTAL] Browse tasks from Codex Cloud and apply changes locally
    - `codex cloud exec` — Submit a new Codex Cloud task without launching the TUI
    - `codex cloud status` — Show the status of a Codex Cloud task
    - `codex cloud list` — List Codex Cloud tasks
    - `codex cloud apply` — Apply the diff for a Codex Cloud task locally
    - `codex cloud diff` — Show the unified diff for a Codex Cloud task
    - `codex cloud help` — Print this message or the help of the given subcommand(s)
  - `codex exec-server` — [EXPERIMENTAL] Run the standalone exec-server service
    - `codex exec-server forward` — Register an existing WebSocket exec-server as a remote environment
    - `codex exec-server help` — Print this message or the help of the given subcommand(s)
  - `codex features` — Inspect feature flags
    - `codex features list` — List known features with their stage and effective state
    - `codex features enable` — Enable a feature in config.toml
    - `codex features disable` — Disable a feature in config.toml
    - `codex features help` — Print this message or the help of the given subcommand(s)
  - `codex help` — Print this message or the help of the given subcommand(s)
- Aliases: `codex e` = `codex exec`; `codex a` = `codex apply` (both verified: `codex e --help` and `codex a --help` print byte-identical output to their targets)

## 7. Detailed command reference

### codex (root)

**Purpose:** Codex CLI. *"If no subcommand is specified, options will be forwarded to the interactive CLI."*
**Usage:** `codex [OPTIONS] [PROMPT]` / `codex [OPTIONS] <COMMAND> [ARGS]`
**Arguments:** `[PROMPT]` — Optional user prompt to start the session.
**Options:** see the complete Global options table above (26 options incl. `-h`/`-V`).
**Children:** all 27 commands listed in the Command hierarchy.
**Notes:** `-h` prints the condensed help (captured, 5684 B) vs `--help` long form (5864 B). `codex help --help` fails with exit 2: `error: unrecognized subcommand '--help'` — clap treats `--help` after `help` as a subcommand name. Exit code 0 and stdout for all successful help captures.

### codex agents

**Purpose:** Open the agent command center to browse and switch sessions.
**Usage:** `codex agents [OPTIONS]`
**Options:**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-c, --config` | `<key=value>` | (same text as root `--config`) | Unknown | — |
| `--cloud` | — | Open the session on Codex Cloud | — | Flag |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | Repeatable |
| `--env` | `<ENV_ID>` | Use this saved Cloud environment when starting a thread with `--cloud` | — | — |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | Repeatable |
| `--no-daemon` | — | Run the agents overview with an embedded app server | — | Different wording than root `--no-daemon` |
| `--remote` | `<ADDR>` | Connect the TUI to a remote app server endpoint. Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH` | — | — |
| `--remote-auth-token-env` | `<ENV_VAR>` | Name of the environment variable containing the bearer token to send to a remote app server websocket | — | — |
| `-C, --cd` | `<DIR>` | Use this directory for new tasks on a remote server | — | Different wording than root `-C` |
| `--no-alt-screen` | — | Disable alternate screen mode | — | Shorter wording than root |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |

**Children:** none.

### codex exec (alias: e)

**Purpose:** Run Codex non-interactively.
**Usage:** `codex exec [OPTIONS] [PROMPT]` / `codex exec [OPTIONS] <COMMAND> [ARGS]`
**Arguments:** `[PROMPT]` — *"Initial instructions for the agent. If not provided as an argument (or if `-` is used), instructions are read from stdin. If stdin is piped and a prompt is also provided, stdin is appended as a `<stdin>` block"*.
**Children:** `resume`, `fork`, `review`, `help`.
**Full option table:**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-c, --config` | `<key=value>` | (same text as root `--config`) | Unknown | — |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | Repeatable |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | Repeatable |
| `--remote` | `<ADDR>` | Connect to an existing app server. Explicit `--model` and `-c model_reasoning_effort` overrides update the remote thread for this turn and subsequent turns; omitted settings are inherited from the server | — | — |
| `--remote-auth-token-env` | `<ENV_VAR>` | Environment variable containing the remote WebSocket bearer token | — | — |
| `--strict-config` | — | Error out when config.toml contains fields that are not recognized by this version of Codex | — | Flag |
| `-i, --image` | `<FILE>...` | Optional image(s) to attach to the initial prompt | — | — |
| `-m, --model` | `<MODEL>` | Model the agent should use | Unknown | — |
| `--oss` | — | Use open-source provider | — | Flag |
| `--local-provider` | `<OSS_PROVIDER>` | Specify which local provider to use (lmstudio or ollama). If not specified with `--oss`, will use config default or show selection | Unknown | — |
| `-p, --profile` | `<CONFIG_PROFILE_V2>` | Layer `$CODEX_HOME/<name>.config.toml` on top of the base user config | — | — |
| `-s, --sandbox` | `<SANDBOX_MODE>` | Select the sandbox policy to use when executing model-generated shell commands | Unknown | `[possible values: read-only, workspace-write, danger-full-access]` |
| `--approve-for-me` | — | Route approval requests through automatic review using the workspace-write sandbox | — | Flag |
| `--dangerously-bypass-approvals-and-sandbox` | — | Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed | — | Flag; unsafe |
| `--dangerously-bypass-hook-trust` | — | Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources | — | Flag; unsafe |
| `-C, --cd` | `<DIR>` | Tell the agent to use the specified directory as its working root | — | — |
| `--worktree` | — | Run the session in a new managed Git worktree | — | Flag |
| `--add-dir` | `<DIR>` | Additional directories that should be writable alongside the primary workspace | — | — |
| `--thread-source` | `<SOURCE>` | Source classification for newly created or forked threads | Unknown | — |
| `--cyber-access-program` | `<PROGRAM>` | Request an experimental Cyber access program for this turn (OpenAI provider only). Omit to use server defaults. Not supported with review; fork requires a prompt | Unknown | `[possible values: standard, daybreak_blue, daybreak_red]` |
| `--skip-git-repo-check` | — | Allow running Codex outside a Git repository | — | Flag |
| `--trust` | — | Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with `--ephemeral`. Does not override an explicitly untrusted project | — | Flag |
| `--ephemeral` | — | Run without persisting session files to disk | — | Flag |
| `--ignore-user-config` | — | Do not load `$CODEX_HOME/config.toml`; auth still uses `CODEX_HOME` | — | Flag |
| `--ignore-rules` | — | Do not load user or project execpolicy `.rules` files | — | Flag |
| `--output-schema` | `<FILE>` | Path to a JSON Schema file describing the model's final response shape | — | — |
| `--color` | `<COLOR>` | Specifies color settings for use in the output | `auto` | `[possible values: always, never, auto]` — only `codex exec` (not resume/fork/review) lists `--color` |
| `--json` | — | Print events to stdout as JSONL | — | Flag |
| `-o, --output-last-message` | `<FILE>` | Specifies file where the last message from the agent should be written | — | — |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |
| `-V, --version` | — | Print version | — | — |

**Notes:** help shows no default model; no exit-code documentation is printed by help.

### codex exec resume

**Purpose:** Resume a previous session by id or pick the most recent with `--last`.
**Usage:** `codex exec resume [OPTIONS] [SESSION_ID] [PROMPT]`
**Arguments:** `[SESSION_ID]` — *"Conversation/session id (UUID) or thread name. UUIDs take precedence if it parses. If omitted, use --last to pick the most recent recorded session"*; `[PROMPT]` — *"Prompt to send after resuming the session. If `-` is used, read from stdin"*.
**Options (beyond the common `-c/--config`, `--enable`, `--disable`, `-h`):** `--last` (*"Resume the most recent recorded session (newest) without specifying an id"*), `--all` (*"Show all sessions (disables cwd filtering)"*), `-i, --image <FILE>`, `--remote`, `--remote-auth-token-env`, `--strict-config`, `-m, --model`, `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust`, `--worktree`, `--thread-source <SOURCE>`, `--cyber-access-program <PROGRAM>` (possible values `standard`, `daybreak_blue`, `daybreak_red`), `--skip-git-repo-check`, `--trust`, `--ephemeral`, `--ignore-user-config`, `--ignore-rules`, `--output-schema <FILE>`, `--json`, `-o, --output-last-message <FILE>`. All descriptions identical to `codex exec` where repeated (help wording for `-i` here: *"Optional image(s) to attach to the prompt sent after resuming"*).
**Children:** none. **Notes:** no `-s/--sandbox`, `-a/--ask-for-approval`, `-C/--cd`, `--add-dir`, `-p/--profile`, `--approve-for-me`, or `--color` in this subcommand's help; it omits `--color` even though `codex exec` has it.

### codex exec fork

**Purpose:** Fork a previous session by id into a new session.
**Usage:** `codex exec fork [OPTIONS] <SESSION_ID> [PROMPT]` (SESSION_ID required).
**Arguments:** `<SESSION_ID>` — *"Conversation/session id (UUID) or thread name to fork"*; `[PROMPT]` — *"Optional prompt to send after forking. If `-` is used, read from stdin"*.
**Options:** `-c/--config`, `-i, --image <FILE>` (*"Optional image(s) to attach to the prompt sent after forking"*), `--enable`, `--disable`, `--remote`, `--remote-auth-token-env`, `--strict-config`, `-m/--model`, `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust`, `--worktree`, `--thread-source`, `--cyber-access-program`, `--skip-git-repo-check`, `--trust`, `--ephemeral`, `--ignore-user-config`, `--ignore-rules`, `--output-schema`, `--json`, `-o/--output-last-message`, `-h`. Same texts as `codex exec`.
**Children:** none. **Notes:** no `--last`/`--all` here (SESSION_ID is required).

### codex exec review

**Purpose:** Run a code review against the current repository.
**Usage:** `codex exec review [OPTIONS] [PROMPT]`
**Arguments:** `[PROMPT]` — *"Custom review instructions. If `-` is used, read from stdin"*.
**Options:** `-c/--config`, `--uncommitted` (*"Review staged, unstaged, and untracked changes"*), `--base <BRANCH>` (*"Review changes against the given base branch"*), `--enable`, `--commit <SHA>` (*"Review the changes introduced by a commit"*), `--disable`, `--remote`, `--title <TITLE>` (*"Optional commit title to display in the review summary"*), `--remote-auth-token-env`, `--strict-config`, `-m/--model`, `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust`, `--worktree`, `--thread-source`, `--cyber-access-program`, `--skip-git-repo-check`, `--trust`, `--ephemeral`, `--ignore-user-config`, `--ignore-rules`, `--output-schema`, `--json`, `-o/--output-last-message`, `-h`. Descriptions match `codex exec`.
**Children:** none.

### codex review

**Purpose:** Run a code review non-interactively.
**Usage:** `codex review [OPTIONS] [PROMPT]`
**Arguments:** `[PROMPT]` — *"Custom review instructions. If `-` is used, read from stdin"*.
**Options:**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-c, --config` | `<key=value>` | (same text as root) | Unknown | — |
| `--strict-config` | — | Error out when config.toml contains fields that are not recognized by this version of Codex | — | Flag |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | — |
| `--trust` | — | Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with `--ephemeral`. Does not override an explicitly untrusted project | — | Flag |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | — |
| `--uncommitted` | — | Review staged, unstaged, and untracked changes | — | Flag |
| `--base` | `<BRANCH>` | Review changes against the given base branch | — | — |
| `--commit` | `<SHA>` | Review the changes introduced by a commit | — | — |
| `--title` | `<TITLE>` | Optional commit title to display in the review summary | — | — |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |

**Children:** none. **Notes:** no `--json`/`-o` options on the interactive `codex review` (those exist only on `codex exec review`).

### codex login

**Purpose:** Manage login.
**Usage:** `codex login [OPTIONS] [COMMAND]` (subcommand optional).
**Options:** `-c/--config` (root text), `--with-api-key` (*"Read the API key from stdin (e.g. `printenv OPENAI_API_KEY | codex login --with-api-key`)"*), `--enable`, `--with-access-token` (*"Read the access token from stdin (e.g. `printenv CODEX_ACCESS_TOKEN | codex login --with-access-token`)"*), `--disable`, `--device-auth` (**empty description in help**), `-h`.
**Children:** `status`, `help`.
**Notes:** per safety rules only `--help` was run; the login flows themselves were not executed.

### codex login status

**Purpose:** Show login status.
**Usage:** `codex login status [OPTIONS]`
**Options:** `-c/--config` (root text), `--enable`, `--disable`, `-h`. **Children:** none.

### codex logout

**Purpose:** Remove stored authentication credentials.
**Usage:** `codex logout [OPTIONS]`
**Options:** `-c/--config` (root text), `--enable`, `--disable`, `-h`. **Children:** none.

### codex mcp

**Purpose:** Manage external MCP servers for Codex.
**Usage:** `codex mcp [OPTIONS] <COMMAND>` (a subcommand is required).
**Options:** `-c/--config` (root text), `--enable`, `--disable`, `-h`.
**Children:** `list`, `get`, `add`, `remove`, `login`, `logout`, `help`.
**Notes:** the child entries in help have **no descriptions** (blank purpose strings).

### codex mcp list

**Purpose:** (none printed in help) — Usage: `codex mcp list [OPTIONS]`.
**Options:** `-c/--config`, `--json` (*"Output the configured servers as JSON"*), `--enable`, `--disable`, `-h`. **Children:** none.

### codex mcp get

**Purpose:** (none printed in help) — Usage: `codex mcp get [OPTIONS] <NAME>`.
**Arguments:** `<NAME>` — Name of the MCP server to display.
**Options:** `-c/--config`, `--json` (*"Output the server configuration as JSON"*), `--enable`, `--disable`, `-h`. **Children:** none.

### codex mcp add

**Purpose:** (none printed in help) — Usage: `codex mcp add [OPTIONS] <NAME> (--url <URL> | -- <COMMAND>...)`.
**Arguments:** `<NAME>` — Name for the MCP server configuration; `[COMMAND]...` — *"Command to launch the MCP server. Use --url for a streamable HTTP server"*.
**Options:**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-c, --config` | `<key=value>` | (same text as root) | Unknown | — |
| `--env` | `<KEY=VALUE>` | Environment variables to set when launching the server. Only valid with stdio servers | — | — |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | — |
| `--url` | `<URL>` | URL for a streamable HTTP MCP server | — | Mutually required group with `--` COMMAND per usage line |
| `--bearer-token-env-var` | `<ENV_VAR>` | Optional environment variable to read for a bearer token. Only valid with streamable HTTP servers | — | — |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | — |
| `--oauth-client-id` | `<CLIENT_ID>` | Optional OAuth client identifier to use for this MCP server | — | — |
| `--oauth-client-secret` | `<CLIENT_SECRET>` | Optional OAuth client secret for the pre-registered client | — | — |
| `--oauth-client-registration` | `<AUTO\|CIMD\|DCR>` | OAuth client-registration strategy for the immediate login only | Unknown | `[possible values: auto, cimd, dcr]` |
| `--oauth-resource` | `<RESOURCE>` | Optional OAuth resource parameter to include during MCP login | — | — |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |

**Children:** none.

### codex mcp remove

**Purpose:** (none printed in help) — Usage: `codex mcp remove [OPTIONS] <NAME>`.
**Arguments:** `<NAME>` — Name of the MCP server configuration to remove.
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex mcp login

**Purpose:** (none printed in help) — Usage: `codex mcp login [OPTIONS] <NAME>`.
**Arguments:** `<NAME>` — Name of the MCP server to authenticate with oauth.
**Options:** `-c/--config`, `--no-browser` (*"Print the authorization URL and accept the callback URL without opening a browser"*), `--enable`, `--scopes <SCOPE,SCOPE>` (*"Comma-separated list of OAuth scopes to request"*), `--disable`, `--oauth-client-registration <AUTO\|CIMD\|DCR>` (*"OAuth client-registration strategy for this login only"*, `[possible values: auto, cimd, dcr]`), `-h`. **Children:** none.

### codex mcp logout

**Purpose:** (none printed in help) — Usage: `codex mcp logout [OPTIONS] <NAME>`.
**Arguments:** `<NAME>` — Name of the MCP server to deauthenticate.
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex plugin

**Purpose:** Manage Codex plugins.
**Usage:** `codex plugin [OPTIONS] <COMMAND>` (subcommand required).
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`.
**Children:** `add`, `list`, `marketplace`, `remove`, `help`.

### codex plugin add

**Purpose:** Install a plugin from a configured or remote marketplace. *"Pass either `PLUGIN@MARKETPLACE` or pass `PLUGIN` with `--marketplace MARKETPLACE`."*
**Usage:** `codex plugin add [OPTIONS] <PLUGIN[@MARKETPLACE]>`
**Arguments:** `<PLUGIN[@MARKETPLACE]>` — Plugin selector to install.
**Options:** `-c/--config`, `-m, --marketplace <MARKETPLACE>` (*"Marketplace name to use when PLUGIN does not include @MARKETPLACE"* — note `-m` here is marketplace, **not** model), `--enable`, `--json` (*"Output install result as JSON"*), `--disable`, `-h`.
**Examples (printed in help):** `codex plugin add sample@debug`; `codex plugin add sample --marketplace debug`.
**Children:** none.

### codex plugin list

**Purpose:** List plugins available from configured and remote marketplaces.
**Usage:** `codex plugin list [OPTIONS]`
**Options:** `-c/--config`, `-m, --marketplace <MARKETPLACE>` (*"Only list plugins from this marketplace name"*), `--enable`, `--json` (*"Output plugin list as JSON"*), `--available` (*"Include uninstalled marketplace plugins in the JSON output"*), `--disable`, `-h`.
**Examples (printed in help):** `codex plugin list`; `codex plugin list --marketplace debug`; `codex plugin list --json`; `codex plugin list --available --json`.
**Children:** none.

### codex plugin marketplace

**Purpose:** Add, list, upgrade, or remove configured plugin marketplaces.
**Usage:** `codex plugin marketplace [OPTIONS] <COMMAND>` (subcommand required).
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`.
**Children:** `add`, `list`, `upgrade`, `remove`, `help`.

### codex plugin marketplace add

**Purpose:** Add a local or Git marketplace to the configured marketplace sources.
**Usage:** `codex plugin marketplace add [OPTIONS] <SOURCE>`
**Arguments:** `<SOURCE>` — *"Marketplace source: a local path, owner/repo[@ref], HTTPS Git URL, or SSH Git URL"*.
**Options:** `-c/--config`, `--ref <REF>` (*"Git ref to fetch for Git marketplace sources"*), `--enable`, `--sparse <PATH>` (*"Sparse checkout path for Git marketplace sources. Can be repeated"*), `--disable`, `--json` (*"Output add result as JSON"*), `-h`.
**Examples (printed in help):** `codex plugin marketplace add ./path/to/marketplace`; `codex plugin marketplace add owner/repo --ref main`; `codex plugin marketplace add https://github.com/owner/repo --sparse plugins/foo`.
**Children:** none.

### codex plugin marketplace list

**Purpose:** List plugin marketplaces Codex is currently considering and their roots.
**Usage:** `codex plugin marketplace list [OPTIONS]`
**Options:** `-c/--config`, `--json`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex plugin marketplace upgrade

**Purpose:** Refresh configured Git marketplace snapshots. *"Omit MARKETPLACE_NAME to upgrade all configured Git marketplaces."*
**Usage:** `codex plugin marketplace upgrade [OPTIONS] [MARKETPLACE_NAME]`
**Arguments:** `[MARKETPLACE_NAME]` — Optional configured marketplace name to upgrade.
**Options:** `-c/--config`, `--json`, `--enable`, `--disable`, `-h`.
**Examples (printed in help):** `codex plugin marketplace upgrade`; `codex plugin marketplace upgrade debug`.
**Children:** none.

### codex plugin marketplace remove

**Purpose:** Remove a configured marketplace source by name.
**Usage:** `codex plugin marketplace remove [OPTIONS] <MARKETPLACE_NAME>`
**Arguments:** `<MARKETPLACE_NAME>` — Configured marketplace name to remove.
**Options:** `-c/--config`, `--json`, `--enable`, `--disable`, `-h`.
**Example (printed in help):** `codex plugin marketplace remove debug`.
**Children:** none.

### codex plugin remove

**Purpose:** Uninstall a plugin and remove its local cache. *"Pass either `PLUGIN@MARKETPLACE` or pass `PLUGIN` with `--marketplace MARKETPLACE`."*
**Usage:** `codex plugin remove [OPTIONS] <PLUGIN[@MARKETPLACE]>`
**Arguments:** `<PLUGIN[@MARKETPLACE]>` — Plugin selector to remove.
**Options:** `-c/--config`, `-m, --marketplace <MARKETPLACE>`, `--enable`, `--json`, `--disable`, `-h`.
**Examples (printed in help):** `codex plugin remove sample@debug`; `codex plugin remove sample --marketplace debug`.
**Children:** none.

### codex app-server [experimental]

**Purpose:** *[experimental]* Run the app server or related tooling.
**Usage:** `codex app-server [OPTIONS] [COMMAND]` (subcommand optional).
**Options:**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-c, --config` | `<key=value>` | (same text as root) | Unknown | — |
| `--startup-sign-out` | — | Sign out using the managed auth path before loading fresh startup requirements | — | Flag |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | — |
| `--startup-oauth` | — | Serve startup requirements and configuration-server OAuth requests over standard input and output | — | Flag |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | — |
| `--print-startup-config` | — | Validate configuration and print requirements as JSON without starting the app server | — | Flag |
| `--startup-client-info` | `<STARTUP_CLIENT_INFO>` | ClientInfo JSON used for configuration/auth request identity | — | — |
| `--cloud-skills-snapshot` | `<PATH>` | Load frozen cloud skills from a JSON snapshot instead of a live skill service | — | — |
| `--code-mode-host` | `<URL>` | Connect to a remote code-mode host instead of starting a local host | — | — |
| `--strict-config` | — | Error out when config.toml contains fields that are not recognized by this version of Codex | — | Flag |
| `--listen` | `<URL>` | Transport endpoint URL. Supported values: `stdio://` (default), `unix://`, `unix://PATH`, `ws://IP:PORT`, `off` | `stdio://` | — |
| `--stdio` | — | Use stdio as the transport (equivalent to `--listen stdio://`) | — | Flag |
| `--analytics-default-enabled` | — | Controls whether analytics are enabled by default. (Long help text: analytics disabled by default for app-server; opt-in via `analytics` config section; first-party cases like the VSCode extension set this flag; users can opt out with `[analytics] enabled = false`; cites https://developers.openai.com/codex/config-advanced/#metrics) | — | Flag |
| `--ws-auth` | `<MODE>` | Authentication mode for incoming WebSocket connections | Unknown | `[possible values: capability-token, signed-bearer-token]` |
| `--ws-token-file` | `<PATH>` | Absolute path to the capability-token file | — | — |
| `--ws-token-sha256` | `<HEX>` | Hex-encoded SHA-256 digest of the capability token | — | — |
| `--ws-shared-secret-file` | `<PATH>` | Absolute path to the shared secret file for signed JWT bearer tokens | — | — |
| `--ws-issuer` | `<ISSUER>` | Expected issuer for signed JWT bearer tokens | — | — |
| `--ws-audience` | `<AUDIENCE>` | Expected audience for signed JWT bearer tokens | — | — |
| `--ws-max-clock-skew-seconds` | `<SECONDS>` | Maximum clock skew when validating signed JWT bearer tokens | — | — |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |

**Children:** `daemon`, `proxy`, `generate-ts`, `generate-json-schema`, `help`.

### codex app-server daemon

**Purpose:** Manage the local app-server daemon.
**Usage:** `codex app-server daemon [OPTIONS] <COMMAND>` (subcommand required).
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`.
**Children:** `bootstrap`, `start`, `restart`, `update`, `enable-remote-control`, `disable-remote-control`, `stop`, `version`, `help`.

### codex app-server daemon bootstrap

**Purpose:** Install durable local app-server management for SSH-driven use.
**Usage:** `codex app-server daemon bootstrap [OPTIONS]`
**Options:** `-c/--config`, `--remote-control` (*"Launch the managed app-server with remote control enabled"*), `--enable`, `--disable`, `-h`. **Children:** none.

### codex app-server daemon start

**Purpose:** Start the local app server daemon if it is not already running.
**Usage:** `codex app-server daemon start [OPTIONS]`
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex app-server daemon restart

**Purpose:** Restart the local app server daemon.
**Usage:** `codex app-server daemon restart [OPTIONS]`
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex app-server daemon update

**Purpose:** Update the daemon package (may interrupt running work).
**Usage:** `codex app-server daemon update [OPTIONS]`
**Options:** `-c/--config`, `--from-cli` (*"Copy and pin this CLI package"*), `--enable`, `-y, --yes` (*"Confirm replacing the daemon package without an interactive prompt"*), `--disable`, `-h`. **Children:** none.

### codex app-server daemon enable-remote-control

**Purpose:** Enable remote control for future starts and a currently running managed daemon.
**Usage:** `codex app-server daemon enable-remote-control [OPTIONS]`
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex app-server daemon disable-remote-control

**Purpose:** Disable remote control for future starts and a currently running managed daemon.
**Usage:** `codex app-server daemon disable-remote-control [OPTIONS]`
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex app-server daemon stop

**Purpose:** Stop the local app server daemon.
**Usage:** `codex app-server daemon stop [OPTIONS]`
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex app-server daemon version

**Purpose:** Print local CLI and running app-server versions as JSON.
**Usage:** `codex app-server daemon version [OPTIONS]`
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex app-server proxy

**Purpose:** Proxy stdio bytes to the running app-server control socket.
**Usage:** `codex app-server proxy [OPTIONS]`
**Options:** `-c/--config`, `--sock <SOCKET_PATH>` (*"Path to the app-server Unix domain socket to connect to"*), `--enable`, `--disable`, `-h`. **Children:** none.

### codex app-server generate-ts [experimental]

**Purpose:** *[experimental]* Generate TypeScript bindings for the app server protocol.
**Usage:** `codex app-server generate-ts [OPTIONS] --out <DIR>` (`--out` required).
**Options:** `-c/--config`, `-o, --out <DIR>` (*"Output directory where .ts files will be written"*), `--enable`, `-p, --prettier <PRETTIER_BIN>` (*"Optional path to the Prettier executable to format generated files"* — note `-p` here is prettier, **not** profile), `--disable`, `--experimental` (*"Include experimental methods and fields in the generated output"*), `-h`. **Children:** none.

### codex app-server generate-json-schema [experimental]

**Purpose:** *[experimental]* Generate JSON Schema for the app server protocol.
**Usage:** `codex app-server generate-json-schema [OPTIONS] --out <DIR>` (`--out` required).
**Options:** `-c/--config`, `-o, --out <DIR>` (*"Output directory where the schema bundle will be written"*), `--enable`, `--experimental`, `--disable`, `-h`. **Children:** none.

### codex remote-control [experimental]

**Purpose:** *[experimental]* Manage the app-server daemon with remote control enabled.
**Usage:** `codex remote-control [OPTIONS] [COMMAND]` (subcommand optional).
**Options:** `-c/--config` (root text), `--json` (*"Emit machine-readable JSON"*), `--enable`, `--no-daemon` (*"Run an embedded app-server in the foreground until Ctrl-C"*), `--disable`, `-h`.
**Children:** `start`, `stop`, `pair`, `help`.

### codex remote-control start

**Purpose:** Start the app-server daemon with remote control enabled.
**Usage:** `codex remote-control start [OPTIONS]`
**Options:** `-c/--config`, `--json`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex remote-control stop

**Purpose:** Stop the app-server daemon.
**Usage:** `codex remote-control stop [OPTIONS]`
**Options:** `-c/--config`, `--json`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex remote-control pair

**Purpose:** Create and print a short-lived manual pairing code.
**Usage:** `codex remote-control pair [OPTIONS]`
**Options:** `-c/--config`, `--json`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex completion

**Purpose:** Generate shell completion scripts.
**Usage:** `codex completion [OPTIONS] [SHELL]`
**Arguments:** `[SHELL]` — Shell to generate completions for. **Default:** `bash`. `[possible values: bash, elvish, fish, powershell, zsh]`.
**Options:** `-c/--config` (root text), `--enable`, `--disable`, `-h`.
**Children:** none. **Notes:** per safety rules the actual completion scripts were NOT generated; only `--help` was captured.

### codex update

**Purpose:** Update Codex to the latest version.
**Usage:** `codex update [OPTIONS]`
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`.
**Children:** none. **Notes:** per safety rules `codex update` itself was NOT executed (state-changing).

### codex doctor

**Purpose:** Diagnose local Codex installation, config, auth, and runtime health.
**Usage:** `codex doctor [OPTIONS]`
**Options:**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-c, --config` | `<key=value>` | (same text as root) | Unknown | — |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | — |
| `--json` | — | Emit a redacted machine-readable report | — | Flag |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | — |
| `--network-only` | — | Run config, network environment, provider HTTP, and Responses WebSocket checks | — | Flag |
| `--summary` | — | Only show grouped check rows and the final count summary | — | Flag |
| `--all` | — | Expand long lists in detailed human output | — | Flag |
| `--no-color` | — | Disable ANSI color in human output | — | Flag |
| `--ascii` | — | Use ASCII status labels and separators in human output | — | Flag |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |

**Children:** none.

### codex sandbox

**Purpose:** Run commands within a Codex-provided sandbox.
**Usage:** `codex sandbox [OPTIONS] [COMMAND]... [COMMAND]` (usage line as printed; `[COMMAND]...` described as *"Full command args to run under the Linux sandbox"*).
**Options:**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-c, --config` | `<key=value>` | (same text as root) | Unknown | — |
| `--transparent-tcp` | — | Route outbound TCP through the managed SOCKS proxy | — | Flag |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | — |
| `--sandbox-state-json` | `<JSON>` | Opaque JSON value from `codex/sandbox-state` to apply directly | — | — |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | — |
| `--sandbox-state-readable-root` | `<SANDBOX_STATE_READABLE_ROOT>` | Add a readable root to the supplied sandbox state. Repeat for multiple roots | — | Repeatable |
| `--sandbox-state-disable-network` | — | Disable direct network access in the supplied sandbox state | — | Flag |
| `-P, --permission-profile` | `<NAME>` | Named permissions profile to apply from the active configuration stack | — | Note `-P`, distinct from `-p` |
| `-p, --profile` | `<CONFIG_PROFILE>` | Layer `$CODEX_HOME/<name>.config.toml` on top of the base user config | — | — |
| `-C, --cd` | `<DIR>` | Working directory used for profile resolution and command execution | — | — |
| `--include-managed-config` | — | Include managed requirements while resolving an explicit permissions profile | — | Flag |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |

**Children:** `uninstall`, `help`.
**Notes:** per safety rules, `codex sandbox -- <anything>` was NOT executed; only `--help`.

### codex sandbox uninstall

**Purpose:** Remove the legacy Windows sandbox's machine-wide accounts and network rules.
**Usage:** `codex sandbox uninstall [OPTIONS]`
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`.
**Additional prose printed by help (after options):** *"Run as administrator after stopping apps using the legacy sandbox and its provisioning service, if installed. Preserves Codex home, including sandbox directories and filesystem permissions."*
**Children:** none.

### codex debug

**Purpose:** Debugging tools.
**Usage:** `codex debug [OPTIONS] <COMMAND>` (subcommand required).
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`.
**Children:** `models`, `app-server`, `prompt-input`, `help`.

### codex debug models

**Purpose:** Render the raw model catalog as JSON.
**Usage:** `codex debug models [OPTIONS]`
**Options:** `--bundled` (*"Skip refresh and dump only the bundled catalog shipped with this binary"*), `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex debug app-server

**Purpose:** Tooling: helps debug the app server.
**Usage:** `codex debug app-server [OPTIONS] <COMMAND>` (subcommand required).
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`.
**Children:** `send-message-v2`, `help`.

### codex debug app-server send-message-v2

**Purpose:** (none printed in help) — Usage: `codex debug app-server send-message-v2 [OPTIONS] <USER_MESSAGE>`.
**Arguments:** `<USER_MESSAGE>` — (no description in help).
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex debug prompt-input

**Purpose:** Render the model-visible prompt input list as JSON.
**Usage:** `codex debug prompt-input [OPTIONS] [PROMPT]`
**Arguments:** `[PROMPT]` — Optional user prompt to append after session context.
**Options:** `-c/--config`, `-i, --image <FILE>...` (*"Optional image(s) to attach to the user prompt"*), `--enable`, `--disable`, `-h`. **Children:** none.

### codex apply (alias: a)

**Purpose:** Apply the latest diff produced by Codex agent as a `git apply` to your local working tree.
**Usage:** `codex apply [OPTIONS] <TASK_ID>`
**Arguments:** `<TASK_ID>` — (no description in help).
**Options:** `-c/--config` (root text), `--enable`, `--disable`, `-h`.
**Children:** none.

### codex resume

**Purpose:** Resume a previous interactive session (picker by default; use `--last` to continue the most recent).
**Usage:** `codex resume [OPTIONS] [SESSION_ID] [PROMPT]`
**Arguments:** `[SESSION_ID]` — *"Session id (UUID) or session name. UUIDs take precedence if it parses. If omitted, use --last to pick the most recent recorded session"*; `[PROMPT]` — Optional user prompt to start the session.
**Options:** `--last` (*"Continue the most recent session without showing the picker"*), `--all` (*"Show all sessions (disables cwd filtering and shows CWD column)"*), plus the full TUI-style set identical to root: `-c/--config`, `--enable`, `--disable`, `--include-non-interactive` (*"Include non-interactive sessions in the resume picker and --last selection"*), `--remote`, `--remote-auth-token-env`, `--strict-config`, `--cloud`, `--env`, `-i/--image`, `-m/--model`, `--oss`, `--local-provider`, `-p/--profile`, `-s/--sandbox`, `--approve-for-me`, `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust`, `-C/--cd`, `--worktree`, `--add-dir`, `-a/--ask-for-approval` (possible values `on-request`, `never`), `--search`, `--no-alt-screen` (with the inline-mode sentence), `--no-daemon`, `-h`, `-V`. All texts identical to root help.
**Children:** none.

### codex queue

**Purpose:** Queue a message for an existing session.
**Usage:** `codex queue [OPTIONS] --thread <THREAD> --message <TEXT>` (both required).
**Options:**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `--thread` | `<THREAD>` | Session UUID or exact session name | — | Required per usage line |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | — |
| `--message` | `<TEXT>` | Message text to queue | — | Required per usage line |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | — |
| `--resume` | — | After queueing, try to resume the thread on the local daemon or selected `--remote` server. A failed resume produces a warning and the command still succeeds | — | Flag |
| `--remote` | `<ADDR>` | Connect the TUI to a remote app server endpoint. Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH` | — | — |
| `--remote-auth-token-env` | `<ENV_VAR>` | Name of the environment variable containing the bearer token to send to a remote app server websocket | — | — |
| `-p, --profile` | `<CONFIG_PROFILE_V2>` | Layer `$CODEX_HOME/<name>.config.toml` on top of the base user config | — | — |
| `--strict-config` | — | Error out when config.toml contains fields that are not recognized by this version of Codex | — | Flag |
| `-c, --config` | `<key=value>` | Override a startup configuration value (key=value). Queued messages use the thread's model. | — | **Different text** from root `--config` |
| `-C, --cd` | `<DIR>` | Tell the agent to use the specified directory as its working root | — | Printed under the section heading *"Local server options (without --remote):"* |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |

**Children:** none. **Notes:** help prints options in an unusual interleaved order; no `-m/--model` here (thread keeps its own model per the `-c` description).

### codex archive

**Purpose:** Archive a saved session by id or session name.
**Usage:** `codex archive [OPTIONS] <SESSION>`
**Arguments:** `<SESSION>` — Session id (UUID) or session name. UUIDs take precedence if it parses.
**Options:** `--remote`, `--enable`, `--remote-auth-token-env`, `--disable`, `-i, --image <FILE>...`, `-m, --model <MODEL>`, `--oss`, `--local-provider <OSS_PROVIDER>`, `-p, --profile <CONFIG_PROFILE_V2>`, `-s, --sandbox <SANDBOX_MODE>` (possible values `read-only`, `workspace-write`, `danger-full-access`), `--approve-for-me`, `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust`, `-C, --cd <DIR>`, `--worktree`, `--add-dir <DIR>`, `--strict-config`, `-c, --config <key=value>`, `-h`. All texts identical to root help.
**Children:** none. **Notes:** carries the full TUI option set despite being a session-management command (observed help quirk).

### codex delete

**Purpose:** Permanently delete a saved session by id or session name.
**Usage:** `codex delete [OPTIONS] <SESSION>`
**Arguments:** `<SESSION>` — Session id (UUID) or session name. UUIDs take precedence if it parses.
**Options:** same set as `codex archive` **plus** `--force` (*"Delete without prompting. SESSION must be a UUID"*).
**Children:** none.

### codex migrate-rollouts

**Purpose:** Inspect or migrate legacy local sessions to paginated thread history.
**Usage:** `codex migrate-rollouts [OPTIONS]`
**Options:**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `--apply` | — | Publish the migration. Without this flag the command only reports eligible sessions | — | Flag |
| `-c, --config` | `<key=value>` | (same text as root) | Unknown | — |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | — |
| `--thread` | `<THREAD_ID>` | Restrict inspection or migration to one or more thread IDs | — | Repeatable wording |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | — |
| `--max-mib-per-second` | `<MIB>` | Limit aggregate rollout read and write throughput, in MiB per second | Unknown | — |
| `--json` | — | Emit the complete per-thread report as JSON | — | Flag |
| `--verbose` | — | Print one line for every inspected rollout | — | Flag |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |

**Children:** none.

### codex migrate-nfs-db [experimental]

**Purpose:** *[experimental]* Migrate configured SQLite databases to DELETE mode in place.
**Usage:** `codex migrate-nfs-db [OPTIONS]`
**Options:** `-c/--config` (root text), `--staging-dir <STAGING_DIR>` (*"Use a local directory with space for the database and WAL files. The default is the system temporary directory"* — **Default: `/tmp`** as printed), `--enable`, `--disable`, `-h`.
**Additional prose printed by help (after options):** *"Stop SQLite clients on every host and keep them stopped through cutover. The NFS mount must support cross-client POSIX locks (no nolock/local_lock=all). This command replaces configured databases in place and retains their WAL backups."*
**Children:** none.

### codex unarchive

**Purpose:** Unarchive a saved session by id or session name.
**Usage:** `codex unarchive [OPTIONS] <SESSION>`
**Arguments:** `<SESSION>` — Session id (UUID) or session name. UUIDs take precedence if it parses.
**Options:** identical set to `codex archive` (no `--force`).
**Children:** none.

### codex fork

**Purpose:** Fork a previous interactive session (picker by default; use `--last` to fork the most recent).
**Usage:** `codex fork [OPTIONS] [SESSION_ID] [PROMPT]`
**Arguments:** `[SESSION_ID]` — *"Conversation/session id (UUID). When provided, forks this session. If omitted, use --last to pick the most recent recorded session"*; `[PROMPT]` — Optional user prompt to start the session.
**Options:** `--last` (*"Fork the most recent session without showing the picker"*), `--all` (*"Show all sessions (disables cwd filtering and shows CWD column)"*), plus the full TUI-style set identical to root/resume (`-c`, `--enable`, `--disable`, `--remote`, `--remote-auth-token-env`, `--strict-config`, `--cloud`, `--env`, `-i`, `-m`, `--oss`, `--local-provider`, `-p`, `-s`, `--approve-for-me`, `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust`, `-C`, `--worktree`, `--add-dir`, `-a`, `--search`, `--no-alt-screen`, `--no-daemon`, `-h`, `-V`).
**Children:** none.

### codex cloud [EXPERIMENTAL]

**Purpose:** *[EXPERIMENTAL]* Browse tasks from Codex Cloud and apply changes locally.
**Usage:** `codex cloud [OPTIONS] [COMMAND]` (subcommand optional).
**Options:** `-c/--config` (root text), `--enable`, `--disable`, `-h`, `-V, --version`.
**Children:** `exec`, `status`, `list`, `apply`, `diff`, `help`.

### codex cloud exec

**Purpose:** Submit a new Codex Cloud task without launching the TUI.
**Usage:** `codex cloud exec [OPTIONS] --env <ENV_ID> [QUERY]` (`--env` required).
**Arguments:** `[QUERY]` — Task prompt to run in Codex Cloud.
**Options:** `-c/--config`, `--env <ENV_ID>` (*"Target environment identifier (see `codex cloud` to browse)"*), `--attempts <ATTEMPTS>` (*"Number of assistant attempts (best-of-N)"* — **Default: `1`**), `--enable`, `--branch <BRANCH>` (*"Git branch to run in Codex Cloud (defaults to current branch)"*), `--disable`, `-h`. **Children:** none.

### codex cloud status

**Purpose:** Show the status of a Codex Cloud task.
**Usage:** `codex cloud status [OPTIONS] <TASK_ID>`
**Arguments:** `<TASK_ID>` — Codex Cloud task identifier to inspect.
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex cloud list

**Purpose:** List Codex Cloud tasks.
**Usage:** `codex cloud list [OPTIONS]`
**Options:** `-c/--config`, `--env <ENV_ID>` (*"Filter tasks by environment identifier"*), `--enable`, `--limit <N>` (*"Maximum number of tasks to return (1-20)"* — **Default: `20`**), `--cursor <CURSOR>` (*"Pagination cursor returned by a previous call"*), `--disable`, `--json` (*"Emit JSON instead of plain text"*), `-h`. **Children:** none.

### codex cloud apply

**Purpose:** Apply the diff for a Codex Cloud task locally.
**Usage:** `codex cloud apply [OPTIONS] <TASK_ID>`
**Arguments:** `<TASK_ID>` — Codex Cloud task identifier to apply.
**Options:** `--attempt <N>` (*"Attempt number to apply (1-based)"*), `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex cloud diff

**Purpose:** Show the unified diff for a Codex Cloud task.
**Usage:** `codex cloud diff [OPTIONS] <TASK_ID>`
**Arguments:** `<TASK_ID>` — Codex Cloud task identifier to display.
**Options:** `--attempt <N>` (*"Attempt number to display (1-based)"*), `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex exec-server [EXPERIMENTAL]

**Purpose:** *[EXPERIMENTAL]* Run the standalone exec-server service.
**Usage:** `codex exec-server [OPTIONS] [COMMAND]` (subcommand optional).
**Options (full table):**

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-c, --config` | `<key=value>` | (same text as root) | Unknown | — |
| `--enable` | `<FEATURE>` | Enable a feature (repeatable). Equivalent to `-c features.<name>=true` | — | — |
| `--strict-config` | — | Error out when config.toml contains fields that are not recognized by this version of Codex | — | Flag |
| `--disable` | `<FEATURE>` | Disable a feature (repeatable). Equivalent to `-c features.<name>=false` | — | — |
| `--linux-sandbox-pid-namespace` | `<MODE>` | Linux PID namespace: isolate (default) or inherit. Inherit allows signals to other same-UID processes; enable only when provisioning a dedicated environment | `isolate` | Possible values not annotated; wording names `isolate`/`inherit` |
| `--linux-sandbox-transparent-tcp` | — | Route managed Linux sandbox TCP through the SOCKS proxy | — | Flag |
| `--tcp-upstream-proxy` | `<HOST:PORT>` | Require this HTTP CONNECT proxy for raw TCP from the managed SOCKS listener | — | — |
| `--proxy-private-ips-via-upstream` | — | Allow permitted private IP destinations to use the configured upstream proxy. If no valid upstream proxy applies to the request protocol, connect directly. Loopback stays local. This flag does not require upstream routing | — | Flag; `[env: CODEX_EXEC_SERVER_PROXY_PRIVATE_IPS_VIA_UPSTREAM=]` |
| `--concurrent-requests` | `<COUNT>` | Maximum number of requests to process concurrently on each connection | `1` | — |
| `--listen` | `<URL>` | Transport endpoint URL. Supported values: `ws://IP:PORT` (default), `stdio`, `stdio://` | Unknown (help names `ws://IP:PORT` as default in prose but prints no `[default:]` tag here) | Differs from app-server's `--listen` default `stdio://` |
| `--ws-auth` | `<MODE>` | Authentication mode for incoming WebSocket connections | Unknown | `[possible values: capability-token, signed-bearer-token]` |
| `--ws-token-file` | `<PATH>` | Absolute path to the capability-token file | — | — |
| `--ws-token-sha256` | `<HEX>` | Hex-encoded SHA-256 digest of the capability token | — | — |
| `--ws-shared-secret-file` | `<PATH>` | Absolute path to the shared secret file for signed JWT bearer tokens | — | — |
| `--ws-issuer` | `<ISSUER>` | Expected issuer for signed JWT bearer tokens | — | — |
| `--ws-audience` | `<AUDIENCE>` | Expected audience for signed JWT bearer tokens | — | — |
| `--ws-max-clock-skew-seconds` | `<SECONDS>` | Maximum clock skew when validating signed JWT bearer tokens | — | — |
| `--remote` | `<URL>` | Register this exec-server as a remote environment using the given base URL | — | Different meaning from TUI `--remote <ADDR>` |
| `--remote-transport` | `<REMOTE_TRANSPORT>` | Transport used for the remote executor connection | `noise` | `[possible values: noise, direct]` |
| `--environment-id` | `<ID>` | Environment id to attach to when registering remotely | — | Required by `exec-server forward` |
| `--name` | `<NAME>` | Human-readable environment name | — | — |
| `--use-agent-identity-auth` | — | Use Agent Identity auth from CODEX_ACCESS_TOKEN for remote registration | — | Flag |
| `--registration-bearer-stdin` | — | Read one registration bearer from stdin | — | Flag |
| `--executor-credential-stdin` | — | Read rotating executor credentials from stdin; exit when the pipe closes | — | Flag |
| `--chatgpt-token-stdin` | — | Read a ChatGPT access token from stdin for HTTPS registration | — | Flag (exec-server only; not on forward) |
| `--chatgpt-account-id` | `<ID>` | ChatGPT account ID. Must match the token's account claim when present | — | exec-server only |
| `--aws-sigv4` | — | Sign Direct registration and WebSocket handshake requests with AWS SigV4 | — | Flag |
| `--aws-profile` | `<PROFILE>` | AWS profile used for SigV4 authentication | — | — |
| `--aws-region` | `<REGION>` | AWS signing region. Uses the SDK region chain when omitted | — | — |
| `--aws-service` | `<SERVICE>` | AWS signing service | `execute-api` | — |
| `--exit-on-stdin-close` | — | Exit when the parent-owned standard-input pipe closes | — | Flag; `[env: CODEX_EXEC_SERVER_EXIT_ON_STDIN_CLOSE=]` |
| `-h, --help` | — | Print help (see a summary with '-h') | — | — |

**Children:** `forward`, `help`.

### codex exec-server forward

**Purpose:** Register an existing WebSocket exec-server as a remote environment.
**Usage:** `codex exec-server forward [OPTIONS] --remote <URL> --environment-id <ID> --connect <URL>` (all three required).
**Options:** same option set as `codex exec-server` except the exec-server-only `--chatgpt-token-stdin`/`--chatgpt-account-id`/`--listen`/`--concurrent-requests`/`--stdio` are absent, and it adds `--connect <URL>` (*"Destination exec-server WebSocket URL"*). All shared option texts identical to `codex exec-server`.
**Children:** none.

### codex features

**Purpose:** Inspect feature flags.
**Usage:** `codex features [OPTIONS] <COMMAND>` (subcommand required).
**Options:** `-c/--config` (root text), `--enable`, `--disable`, `-h`.
**Children:** `list`, `enable`, `disable`, `help`.
**Notes:** per safety rules only `--help` was captured; `codex features list` (live query) was NOT run.

### codex features list

**Purpose:** List known features with their stage and effective state.
**Usage:** `codex features list [OPTIONS]`
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex features enable

**Purpose:** Enable a feature in config.toml.
**Usage:** `codex features enable [OPTIONS] <FEATURE>`
**Arguments:** `<FEATURE>` — *"Feature key to update (for example: unified_exec)"*.
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex features disable

**Purpose:** Disable a feature in config.toml.
**Usage:** `codex features disable [OPTIONS] <FEATURE>`
**Arguments:** `<FEATURE>` — *"Feature key to update (for example: unified_exec)"*.
**Options:** `-c/--config`, `--enable`, `--disable`, `-h`. **Children:** none.

### codex help / nested `help` commands

**Purpose:** Print this message or the help of the given subcommand(s).
**Behavior (captured):** `codex help` prints the root long help; `codex help exec` prints `codex exec --help` output (byte-identical); `codex help mcp add` prints `codex mcp add --help` output (byte-identical); `codex exec help` prints the `exec` help. Every command group's help lists a `help` child with the same description.
**Quirk:** `codex help --help` fails with exit code 2 and stderr `error: unrecognized subcommand '--help'` followed by the root usage block.

## 8. Model and reasoning options

All from captured help unless marked otherwise:

- `-m, --model <MODEL>` — *"Model the agent should use"* (root, `exec`, `exec resume`, `exec fork`, `exec review`, `resume`, `fork`, `archive`, `delete`, `unarchive`). **Default: Unknown** — no default model is stated in any captured help.
- `-c model="o3"` — the `-c/--config` help text gives exactly this example, showing `model` is a config key; `-c model_reasoning_effort` appears in `exec`'s `--remote` description (*"Explicit --model and -c model_reasoning_effort overrides update the remote thread…"*), confirming it is a recognized config key; no value enumeration is printed anywhere in help.
- `--oss` — *"Use open-source provider"*.
- `--local-provider <OSS_PROVIDER>` — *"Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection"*.
- `-p, --profile <CONFIG_PROFILE_V2>` — *"Layer `$CODEX_HOME/<name>.config.toml` on top of the base user config"*.
- `codex debug models` — *"Render the raw model catalog as JSON"* with `--bundled` (*"Skip refresh and dump only the bundled catalog shipped with this binary"*). This is a live query and was NOT executed per safety rules.
- `/model` slash command — **not found in captured help** (help never mentions slash commands; the official docs page `/codex/cli/slash-commands` exists per the repo stub but is unreachable from this sandbox). Mark **docs-only/unverified**.
- Reasoning-effort CLI flag — **not found in captured help** as a dedicated flag; only the `-c model_reasoning_effort` config-key mention above.
- No default model value appears in any captured help text.

## 9. Permission and sandbox options

All from captured help:

- `-s, --sandbox <SANDBOX_MODE>` — *"Select the sandbox policy to use when executing model-generated shell commands"*, `[possible values: read-only, workspace-write, danger-full-access]`. Present on root, `exec`, `resume`, `fork`, `archive`, `delete`, `unarchive` (default: Unknown — not stated).
- `-a, --ask-for-approval <APPROVAL_POLICY>` — *"Configure when the model requires human approval before executing a command"*. Possible values with help's own texts: `on-request` — *"The model decides when to ask the user for approval"*; `never` — *"Never ask for user approval Execution failures are immediately returned to the model"*. Present on root, `resume`, `fork` (default: Unknown).
- `--approve-for-me` — *"Route approval requests through automatic review using the workspace-write sandbox"*.
- `--dangerously-bypass-approvals-and-sandbox` — documented effect, quoted: *"Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed"*. **What it does NOT guarantee:** the help states no safeguards; it removes confirmation prompts and sandboxing entirely — it does not confine the agent, does not ask for approval, and is only appropriate where an external sandbox already exists. Label: **unsafe / unrestricted**. Do not recommend broad bypass for unattended runs; prefer explicit `-s` + `-a` settings or `--approve-for-me`.
- `--dangerously-bypass-hook-trust` — documented effect, quoted: *"Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources"*. It skips the hook-trust gate only; it does not vet hook contents. Label: **unsafe**.
- `--trust` (exec/exec-resume/exec-fork/exec-review/review) — *"Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with `--ephemeral`. Does not override an explicitly untrusted project"*.
- `--add-dir <DIR>` — *"Additional directories that should be writable alongside the primary workspace"*.
- Sandbox-side tooling: `codex sandbox` runs *"commands within a Codex-provided sandbox"* with `--transparent-tcp` (*"Route outbound TCP through the managed SOCKS proxy"*), `-P, --permission-profile <NAME>` (*"Named permissions profile to apply from the active configuration stack"*), `--sandbox-state-json`, `--sandbox-state-readable-root` (repeatable), `--sandbox-state-disable-network`, `--include-managed-config`; `codex sandbox uninstall` removes the legacy **Windows** sandbox accounts/rules (help prose: *"Run as administrator after stopping apps using the legacy sandbox…"*).
- exec-server sandbox controls: `--linux-sandbox-pid-namespace <MODE>` (default `isolate`; *"Inherit allows signals to other same-UID processes; enable only when provisioning a dedicated environment"*), `--linux-sandbox-transparent-tcp`, `--tcp-upstream-proxy <HOST:PORT>`, `--proxy-private-ips-via-upstream` (env `CODEX_EXEC_SERVER_PROXY_PRIVATE_IPS_VIA_UPSTREAM`).

## 10. Automation and structured output

From captured help:

- **`codex exec` JSON output:** `--json` — *"Print events to stdout as JSONL"*; `--output-schema <FILE>` — *"Path to a JSON Schema file describing the model's final response shape"*; `-o, --output-last-message <FILE>` — *"Specifies file where the last message from the agent should be written"*. The same three options also appear on `codex exec resume`, `codex exec fork`, `codex exec review`.
- **`codex exec` stdin/prompt automation:** `[PROMPT]` accepts `-` for stdin; piped stdin is appended as a `<stdin>` block when a prompt is also provided. `codex exec review [PROMPT]` likewise accepts `-` (stdin).
- **Ephemeral/config isolation for automation:** `--ephemeral` (*"Run without persisting session files to disk"*), `--ignore-user-config` (*"Do not load `$CODEX_HOME/config.toml`; auth still uses `CODEX_HOME`"*), `--ignore-rules` (*"Do not load user or project execpolicy `.rules` files"*), `--skip-git-repo-check`.
- **exec session resume:** `codex exec resume [SESSION_ID] [PROMPT]` with `--last` / `--all` (*"Show all sessions (disables cwd filtering)"*); `codex exec fork <SESSION_ID> [PROMPT]`.
- **Queue:** `codex queue --thread <THREAD> --message <TEXT>` (both required), `--resume` re-attaches via local daemon or `--remote`; `-c` here is *"Override a startup configuration value (key=value). Queued messages use the thread's model."*
- **Session ids:** resume/fork accept *"Session id (UUID) or session name"* (interactive) / *"Conversation/session id (UUID) or thread name"* (exec); archive/unarchive/delete accept `<SESSION>` (*"Session id (UUID) or session name. UUIDs take precedence if it parses"*); `delete --force` requires a UUID (*"Delete without prompting. SESSION must be a UUID"*).
- **`codex apply <TASK_ID>`** — applies *"the latest diff produced by Codex agent as a `git apply` to your local working tree"*; `codex cloud apply <TASK_ID>` (with `--attempt <N>`) applies a Codex Cloud task diff; `codex cloud diff <TASK_ID>` shows the unified diff.
- **Cloud automation surface:** `codex cloud exec --env <ENV_ID> [QUERY]` (`--attempts <ATTEMPTS>` default 1, `--branch <BRANCH>` *"defaults to current branch"*), `codex cloud list` (`--limit` default 20, range 1–20, `--cursor` pagination, `--json`), `codex cloud status <TASK_ID>` — all [EXPERIMENTAL].
- **Machine-readable reports:** `codex doctor --json` (*"Emit a redacted machine-readable report"*), `codex mcp list --json`, `codex mcp get --json`, `codex plugin list --json` (+`--available`), `codex plugin add/remove --json`, `codex plugin marketplace add/list/upgrade/remove --json`, `codex remote-control {start,stop,pair} --json`, `codex app-server daemon version` (*"Print local CLI and running app-server versions as JSON"*), `codex debug models` and `codex debug prompt-input` (JSON renderers by design), `codex migrate-rollouts --json`, `codex cloud list --json`, `codex remote-control --json`, `codex app-server --print-startup-config`.
- **Completion scripts:** `codex completion [SHELL]` — `[possible values: bash, elvish, fish, powershell, zsh]`, default `bash`. Scripts were NOT generated per safety rules.
- **Exit codes:** not documented in any captured help. Observed: successful `--help` runs exit 0 and print to **stdout**; the single failure (`codex help --help`) exits 2 and prints the clap error to **stderr**.
- **Docs-only note:** nothing in this section relies on the blocked official docs site.

## 11. Limitations and unknowns

**Confirmed by captured help:**
- Full command tree above (77 distinct command paths incl. every `help` node; 2 aliases `e`, `a`).
- All option spellings, descriptions, `[possible values]`, and `[default: …]` values quoted in this document (defaults: `completion SHELL`=bash; `exec --color`=auto; `app-server --listen`=stdio://; `migrate-nfs-db --staging-dir`=/tmp; `exec-server --linux-sandbox-pid-namespace`=isolate, `--concurrent-requests`=1, `--remote-transport`=noise, `--aws-service`=execute-api; `cloud exec --attempts`=1; `cloud list --limit`=20; `exec-server forward` same as exec-server).
- Help mechanism variants: `--help`, `-h` (condensed at root), `codex help [SUB...]`, and per-group `help` children all work; successful help prints to stdout with exit 0.
- Experimental labels exactly as printed: `app-server`, `remote-control`, `migrate-nfs-db` ("[experimental]"), `cloud`, `exec-server` ("[EXPERIMENTAL]"), `app-server generate-ts`, `app-server generate-json-schema` ("[experimental]" in their own help), `--cyber-access-program` ("experimental" in description).
- Help-output quirks: `codex help --help` → exit 2, error on stderr; `mcp` children and `debug app-server send-message-v2`/`apply <TASK_ID>` print no purpose/description; `archive`/`delete`/`unarchive` carry the full TUI option set (`-s`, `-a`-adjacent flags, `-i`, `-m`) despite being pure session-management commands; `queue` prints `-C` under a separate *"Local server options (without --remote):"* heading; `exec resume`/`exec fork`/`exec review` omit `--color` although `exec` has it; `codex login --device-auth` has an empty description; short `-h` descriptions sometimes drop trailing sentences (e.g. root `--config`).

**Docs-only (unverified — official docs unreachable from this sandbox):**
- Everything on `https://developers.openai.com/codex/*` (config-basic/config-advanced/config-reference, security, auth, noninteractive, cli/features, cli/slash-commands) and `https://learn.chatgpt.com/docs/codex/cli`: both hosts returned HTTP 403 to curl and to a headless browser; archive.org also unreachable. The official repo doc stubs (`openai/codex` `docs/*.md`, fetched OK) confirm those pages exist but contain no CLI content themselves. No docs-only claims are therefore asserted anywhere in this document.

**Not found in captured help (verified absent from help text):**
- Default model name (anywhere), `/model` slash command, dedicated `--reasoning-effort` CLI flag (only `-c model_reasoning_effort` mention inside exec's `--remote` description), exit-code documentation, `-c` value enumerations, `--local-provider` possible-values annotation, `exec-server --listen` `[default:]` tag.

**Needs testing / not runnable under safety rules (help captured only):**
- Actual behavior of `login`/`logout`/`update`/`cloud`/`exec`/`review`/`apply`/`sandbox`/`resume`/`queue`/`features list`/`app-server`/`remote-control`/`exec-server` invocations without `--help` — intentionally never executed.
- Completion script content (`codex completion bash …`) — intentionally not generated.

**Unknown:**
- Defaults for `-s/--sandbox`, `-a/--ask-for-approval`, `-m/--model`, `-p/--profile`, `--remote` connection fallbacks, `migrate-rollouts --max-mib-per-second`, `app-server --ws-auth`, `exec` `--thread-source` values (possible values not annotated in help).
- Whether the `queue` `-c` difference and the `archive/delete/unarchive` extra option set are intentional semantics or help-generation artifacts.

## 12. Command coverage checklist

Status legend: `help-extracted` = `--help` captured, exit 0, output parsed; `(alternative mechanism)` = captured via `codex help …`/`<group> help` because `--help` on the node itself is not usable.

| Command | Help invocation(s) attempted | Status | Notes |
|---|---|---|---|
| codex (root) | `codex --help`; `codex -h`; `codex help` | help-extracted | long + condensed variants captured; `codex --version` → `codex-cli 0.174.0` |
| codex help | `codex help --help` (exit 2); `codex help`; `codex help exec`; `codex help mcp add` | help-extracted (alternative mechanism) | `--help` after `help` is rejected: `error: unrecognized subcommand '--help'`, exit 2 |
| codex agents | `codex agents --help` | help-extracted | — |
| codex exec | `codex exec --help`; `codex exec help`; `codex help exec`; `codex e --help` | help-extracted | alias `e` byte-identical |
| codex e (alias) | `codex e --help` | help-extracted | alias of `codex exec` |
| codex exec resume | `codex exec resume --help` | help-extracted | — |
| codex exec fork | `codex exec fork --help` | help-extracted | — |
| codex exec review | `codex exec review --help` | help-extracted | — |
| codex exec help | `codex exec help` | help-extracted (alternative mechanism) | prints exec help |
| codex review | `codex review --help` | help-extracted | — |
| codex login | `codex login --help` | help-extracted | flows not executed (safety) |
| codex login status | `codex login status --help` | help-extracted | — |
| codex login help | `codex login help` | help-extracted (alternative mechanism) | output byte-identical to `codex login --help` |
| codex logout | `codex logout --help` | help-extracted | — |
| codex mcp | `codex mcp --help` | help-extracted | children have no descriptions in help |
| codex mcp list | `codex mcp list --help` | help-extracted | — |
| codex mcp get | `codex mcp get --help` | help-extracted | — |
| codex mcp add | `codex mcp add --help`; `codex help mcp add` | help-extracted | both variants captured |
| codex mcp remove | `codex mcp remove --help` | help-extracted | — |
| codex mcp login | `codex mcp login --help` | help-extracted | — |
| codex mcp logout | `codex mcp logout --help` | help-extracted | — |
| codex mcp help | `codex mcp help` | help-extracted (alternative mechanism) | output byte-identical to `codex mcp --help` |
| codex plugin | `codex plugin --help` | help-extracted | — |
| codex plugin add | `codex plugin add --help` | help-extracted | — |
| codex plugin list | `codex plugin list --help` | help-extracted | — |
| codex plugin marketplace | `codex plugin marketplace --help` | help-extracted | — |
| codex plugin marketplace add | `codex plugin marketplace add --help` | help-extracted | — |
| codex plugin marketplace list | `codex plugin marketplace list --help` | help-extracted | — |
| codex plugin marketplace upgrade | `codex plugin marketplace upgrade --help` | help-extracted | — |
| codex plugin marketplace remove | `codex plugin marketplace remove --help` | help-extracted | — |
| codex plugin marketplace help | `codex plugin marketplace help` | help-extracted (alternative mechanism) | output byte-identical to `codex plugin marketplace --help` |
| codex plugin remove | `codex plugin remove --help` | help-extracted | — |
| codex plugin help | `codex plugin help` | help-extracted (alternative mechanism) | output byte-identical to `codex plugin --help` |
| codex app-server | `codex app-server --help` | help-extracted | [experimental] |
| codex app-server daemon | `codex app-server daemon --help` | help-extracted | — |
| codex app-server daemon bootstrap | `codex app-server daemon bootstrap --help` | help-extracted | — |
| codex app-server daemon start | `codex app-server daemon start --help` | help-extracted | — |
| codex app-server daemon restart | `codex app-server daemon restart --help` | help-extracted | — |
| codex app-server daemon update | `codex app-server daemon update --help` | help-extracted | — |
| codex app-server daemon enable-remote-control | `codex app-server daemon enable-remote-control --help` | help-extracted | — |
| codex app-server daemon disable-remote-control | `codex app-server daemon disable-remote-control --help` | help-extracted | — |
| codex app-server daemon stop | `codex app-server daemon stop --help` | help-extracted | — |
| codex app-server daemon version | `codex app-server daemon version --help` | help-extracted | — |
| codex app-server daemon help | `codex app-server daemon help` | help-extracted (alternative mechanism) | output byte-identical to `codex app-server daemon --help` |
| codex app-server proxy | `codex app-server proxy --help` | help-extracted | — |
| codex app-server generate-ts | `codex app-server generate-ts --help` | help-extracted | [experimental]; `--out` required |
| codex app-server generate-json-schema | `codex app-server generate-json-schema --help` | help-extracted | [experimental]; `--out` required |
| codex app-server help | `codex app-server help` | help-extracted (alternative mechanism) | output byte-identical to `codex app-server --help` |
| codex remote-control | `codex remote-control --help` | help-extracted | [experimental] |
| codex remote-control start | `codex remote-control start --help` | help-extracted | — |
| codex remote-control stop | `codex remote-control stop --help` | help-extracted | — |
| codex remote-control pair | `codex remote-control pair --help` | help-extracted | — |
| codex remote-control help | `codex remote-control help` | help-extracted (alternative mechanism) | output byte-identical to `codex remote-control --help` |
| codex completion | `codex completion --help` | help-extracted | scripts NOT generated (safety) |
| codex update | `codex update --help` | help-extracted | update not executed (state-changing) |
| codex doctor | `codex doctor --help` | help-extracted | — |
| codex sandbox | `codex sandbox --help` | help-extracted | `sandbox -- <cmd>` not executed (safety) |
| codex sandbox uninstall | `codex sandbox uninstall --help` | help-extracted | Windows legacy sandbox; prose after options |
| codex sandbox help | `codex sandbox help` | help-extracted (alternative mechanism) | output byte-identical to `codex sandbox --help` |
| codex debug | `codex debug --help` | help-extracted | — |
| codex debug models | `codex debug models --help` | help-extracted | live query NOT run (safety) |
| codex debug app-server | `codex debug app-server --help` | help-extracted | — |
| codex debug app-server send-message-v2 | `codex debug app-server send-message-v2 --help` | help-extracted | no description in help |
| codex debug app-server help | `codex debug app-server help` | help-extracted (alternative mechanism) | output byte-identical to `codex debug app-server --help` |
| codex debug prompt-input | `codex debug prompt-input --help` | help-extracted | — |
| codex debug help | `codex debug help` | help-extracted (alternative mechanism) | output byte-identical to `codex debug --help` |
| codex apply | `codex apply --help`; `codex a --help` | help-extracted | alias `a` byte-identical |
| codex a (alias) | `codex a --help` | help-extracted | alias of `codex apply` |
| codex resume | `codex resume --help` | help-extracted | — |
| codex queue | `codex queue --help` | help-extracted | `--thread`/`--message` required |
| codex archive | `codex archive --help` | help-extracted | — |
| codex delete | `codex delete --help` | help-extracted | — |
| codex migrate-rollouts | `codex migrate-rollouts --help` | help-extracted | — |
| codex migrate-nfs-db | `codex migrate-nfs-db --help` | help-extracted | [experimental]; prose after options |
| codex unarchive | `codex unarchive --help` | help-extracted | — |
| codex fork | `codex fork --help` | help-extracted | — |
| codex cloud | `codex cloud --help` | help-extracted | [EXPERIMENTAL] |
| codex cloud exec | `codex cloud exec --help` | help-extracted | `--env` required |
| codex cloud status | `codex cloud status --help` | help-extracted | — |
| codex cloud list | `codex cloud list --help` | help-extracted | — |
| codex cloud apply | `codex cloud apply --help` | help-extracted | — |
| codex cloud diff | `codex cloud diff --help` | help-extracted | — |
| codex cloud help | `codex cloud help` | help-extracted (alternative mechanism) | output byte-identical to `codex cloud --help` |
| codex exec-server | `codex exec-server --help` | help-extracted | [EXPERIMENTAL] |
| codex exec-server forward | `codex exec-server forward --help` | help-extracted | three required options |
| codex exec-server help | `codex exec-server help` | help-extracted (alternative mechanism) | output byte-identical to `codex exec-server --help` |
| codex features | `codex features --help` | help-extracted | `features list` NOT run (safety) |
| codex features list | `codex features list --help` | help-extracted | — |
| codex features enable | `codex features enable --help` | help-extracted | — |
| codex features disable | `codex features disable --help` | help-extracted | — |
| codex features help | `codex features help` | help-extracted (alternative mechanism) | output byte-identical to `codex features --help` |

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **96** (95 succeeded, 1 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ codex --version`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 18 B · stderr 0 B

````text
codex-cli 0.174.0
````

`$ codex --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 5864 B · stderr 0 B

````text
Codex CLI

If no subcommand is specified, options will be forwarded to the interactive CLI.

Usage: codex [OPTIONS] [PROMPT]
       codex [OPTIONS] <COMMAND> [ARGS]

Commands:
  agents            Open the agent command center to browse and switch sessions
  exec              Run Codex non-interactively [aliases: e]
  review            Run a code review non-interactively
  login             Manage login
  logout            Remove stored authentication credentials
  mcp               Manage external MCP servers for Codex
  plugin            Manage Codex plugins
  app-server        [experimental] Run the app server or related tooling
  remote-control    [experimental] Manage the app-server daemon with remote control enabled
  completion        Generate shell completion scripts
  update            Update Codex to the latest version
  doctor            Diagnose local Codex installation, config, auth, and runtime health
  sandbox           Run commands within a Codex-provided sandbox
  debug             Debugging tools
  apply             Apply the latest diff produced by Codex agent as a `git apply` to your local working tree [aliases: a]
  resume            Resume a previous interactive session (picker by default; use --last to continue the most recent)
  queue             Queue a message for an existing session
  archive           Archive a saved session by id or session name
  delete            Permanently delete a saved session by id or session name
  migrate-rollouts  Inspect or migrate legacy local sessions to paginated thread history
  migrate-nfs-db    [experimental] Migrate configured SQLite databases to DELETE mode in place
  unarchive         Unarchive a saved session by id or session name
  fork              Fork a previous interactive session (picker by default; use --last to fork the most recent)
  cloud             [EXPERIMENTAL] Browse tasks from Codex Cloud and apply changes locally
  exec-server       [EXPERIMENTAL] Run the standalone exec-server service
  features          Inspect feature flags
  help              Print this message or the help of the given subcommand(s)

Arguments:
  [PROMPT]
          Optional user prompt to start the session

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --remote <ADDR>
          Connect the TUI to a remote app server endpoint.
          
          Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH`.

      --remote-auth-token-env <ENV_VAR>
          Name of the environment variable containing the bearer token to send to a remote app server websocket

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --cloud
          Open the session on Codex Cloud

      --env <ENV_ID>
          Use this saved Cloud environment when starting a thread with --cloud

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

  -a, --ask-for-approval <APPROVAL_POLICY>
          Configure when the model requires human approval before executing a command

          Possible values:
          - on-request: The model decides when to ask the user for approval
          - never:      Never ask for user approval Execution failures are immediately returned to the model

      --search
          Enable live web search. When enabled, the native Responses `web_search` tool is available to the model (no per‑call approval)

      --no-alt-screen
          Disable alternate screen mode
          
          Runs the TUI in inline mode, preserving terminal scrollback history.

      --no-daemon
          Run without the shared background server, even if it is already running

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex agents --help`

- Exit code: `0` · succeeded · duration 0.05 s · stdout 1552 B · stderr 0 B

````text
Open the agent command center to browse and switch sessions

Usage: codex agents [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --cloud
          Open the session on Codex Cloud

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --env <ENV_ID>
          Use this saved Cloud environment when starting a thread with --cloud

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --no-daemon
          Run the agents overview with an embedded app server

      --remote <ADDR>
          Connect the TUI to a remote app server endpoint.
          
          Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH`.

      --remote-auth-token-env <ENV_VAR>
          Name of the environment variable containing the bearer token to send to a remote app server websocket

  -C, --cd <DIR>
          Use this directory for new tasks on a remote server

      --no-alt-screen
          Disable alternate screen mode

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex exec --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 4808 B · stderr 0 B

````text
Run Codex non-interactively

Usage: codex exec [OPTIONS] [PROMPT]
       codex exec [OPTIONS] <COMMAND> [ARGS]

Commands:
  resume  Resume a previous session by id or pick the most recent with --last
  fork    Fork a previous session by id into a new session
  review  Run a code review against the current repository
  help    Print this message or the help of the given subcommand(s)

Arguments:
  [PROMPT]
          Initial instructions for the agent. If not provided as an argument (or if `-` is used), instructions are read from stdin. If stdin is piped and a prompt is also provided, stdin is appended
          as a `<stdin>` block

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --remote <ADDR>
          Connect to an existing app server. Explicit --model and -c model_reasoning_effort overrides update the remote thread for this turn and subsequent turns; omitted settings are inherited from
          the server

      --remote-auth-token-env <ENV_VAR>
          Environment variable containing the remote WebSocket bearer token

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

      --thread-source <SOURCE>
          Source classification for newly created or forked threads

      --cyber-access-program <PROGRAM>
          Request an experimental Cyber access program for this turn (OpenAI provider only). Omit to use server defaults. Not supported with review; fork requires a prompt
          
          [possible values: standard, daybreak_blue, daybreak_red]

      --skip-git-repo-check
          Allow running Codex outside a Git repository

      --trust
          Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with --ephemeral. Does not override an explicitly untrusted project

      --ephemeral
          Run without persisting session files to disk

      --ignore-user-config
          Do not load `$CODEX_HOME/config.toml`; auth still uses `CODEX_HOME`

      --ignore-rules
          Do not load user or project execpolicy `.rules` files

      --output-schema <FILE>
          Path to a JSON Schema file describing the model's final response shape

      --color <COLOR>
          Specifies color settings for use in the output
          
          [default: auto]
          [possible values: always, never, auto]

      --json
          Print events to stdout as JSONL

  -o, --output-last-message <FILE>
          Specifies file where the last message from the agent should be written

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex review --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1550 B · stderr 0 B

````text
Run a code review non-interactively

Usage: codex review [OPTIONS] [PROMPT]

Arguments:
  [PROMPT]
          Custom review instructions. If `-` is used, read from stdin

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --trust
          Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with --ephemeral. Does not override an explicitly untrusted project

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --uncommitted
          Review staged, unstaged, and untracked changes

      --base <BRANCH>
          Review changes against the given base branch

      --commit <SHA>
          Review the changes introduced by a commit

      --title <TITLE>
          Optional commit title to display in the review summary

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex login --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1196 B · stderr 0 B

````text
Manage login

Usage: codex login [OPTIONS] [COMMAND]

Commands:
  status  Show login status
  help    Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --with-api-key
          Read the API key from stdin (e.g. `printenv OPENAI_API_KEY | codex login --with-api-key`)

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --with-access-token
          Read the access token from stdin (e.g. `printenv CODEX_ACCESS_TOKEN | codex login --with-access-token`)

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --device-auth
          

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex logout --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 813 B · stderr 0 B

````text
Remove stored authentication credentials

Usage: codex logout [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex mcp --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 962 B · stderr 0 B

````text
Manage external MCP servers for Codex

Usage: codex mcp [OPTIONS] <COMMAND>

Commands:
  list    
  get     
  add     
  remove  
  login   
  logout  
  help    Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex plugin --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1174 B · stderr 0 B

````text
Manage Codex plugins

Usage: codex plugin [OPTIONS] <COMMAND>

Commands:
  add          Install a plugin from a configured or remote marketplace
  list         List plugins available from configured and remote marketplaces
  marketplace  Add, list, upgrade, or remove configured plugin marketplaces
  remove       Uninstall a plugin and remove its local cache
  help         Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 3774 B · stderr 0 B

````text
[experimental] Run the app server or related tooling

Usage: codex app-server [OPTIONS] [COMMAND]

Commands:
  daemon                Manage the local app-server daemon
  proxy                 Proxy stdio bytes to the running app-server control socket
  generate-ts           [experimental] Generate TypeScript bindings for the app server protocol
  generate-json-schema  [experimental] Generate JSON Schema for the app server protocol
  help                  Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --startup-sign-out
          Sign out using the managed auth path before loading fresh startup requirements

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --startup-oauth
          Serve startup requirements and configuration-server OAuth requests over standard input and output

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --print-startup-config
          Validate configuration and print requirements as JSON without starting the app server

      --startup-client-info <STARTUP_CLIENT_INFO>
          ClientInfo JSON used for configuration/auth request identity

      --cloud-skills-snapshot <PATH>
          Load frozen cloud skills from a JSON snapshot instead of a live skill service

      --code-mode-host <URL>
          Connect to a remote code-mode host instead of starting a local host

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --listen <URL>
          Transport endpoint URL. Supported values: `stdio://` (default), `unix://`, `unix://PATH`, `ws://IP:PORT`, `off`
          
          [default: stdio://]

      --stdio
          Use stdio as the transport (equivalent to `--listen stdio://`)

      --analytics-default-enabled
          Controls whether analytics are enabled by default.
          
          Analytics are disabled by default for app-server. Users have to explicitly opt in via the `analytics` section in the config.toml file.
          
          However, for first-party use cases like the VSCode IDE extension, we default analytics to be enabled by default by setting this flag. Users can still opt out by setting this in their
          config.toml:
          
          ```toml [analytics] enabled = false ```
          
          See https://developers.openai.com/codex/config-advanced/#metrics for more details.

      --ws-auth <MODE>
          Authentication mode for incoming WebSocket connections
          
          [possible values: capability-token, signed-bearer-token]

      --ws-token-file <PATH>
          Absolute path to the capability-token file

      --ws-token-sha256 <HEX>
          Hex-encoded SHA-256 digest of the capability token

      --ws-shared-secret-file <PATH>
          Absolute path to the shared secret file for signed JWT bearer tokens

      --ws-issuer <ISSUER>
          Expected issuer for signed JWT bearer tokens

      --ws-audience <AUDIENCE>
          Expected audience for signed JWT bearer tokens

      --ws-max-clock-skew-seconds <SECONDS>
          Maximum clock skew when validating signed JWT bearer tokens

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex remote-control --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1239 B · stderr 0 B

````text
[experimental] Manage the app-server daemon with remote control enabled

Usage: codex remote-control [OPTIONS] [COMMAND]

Commands:
  start  Start the app-server daemon with remote control enabled
  stop   Stop the app-server daemon
  pair   Create and print a short-lived manual pairing code
  help   Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Emit machine-readable JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --no-daemon
          Run an embedded app-server in the foreground until Ctrl-C

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex completion --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 986 B · stderr 0 B

````text
Generate shell completion scripts

Usage: codex completion [OPTIONS] [SHELL]

Arguments:
  [SHELL]
          Shell to generate completions for
          
          [default: bash]
          [possible values: bash, elvish, fish, powershell, zsh]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex update --help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 807 B · stderr 0 B

````text
Update Codex to the latest version

Usage: codex update [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex doctor --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1308 B · stderr 0 B

````text
Diagnose local Codex installation, config, auth, and runtime health

Usage: codex doctor [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --json
          Emit a redacted machine-readable report

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --network-only
          Run config, network environment, provider HTTP, and Responses WebSocket checks

      --summary
          Only show grouped check rows and the final count summary

      --all
          Expand long lists in detailed human output

      --no-color
          Disable ANSI color in human output

      --ascii
          Use ASCII status labels and separators in human output

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex sandbox --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1998 B · stderr 0 B

````text
Run commands within a Codex-provided sandbox

Usage: codex sandbox [OPTIONS] [COMMAND]... [COMMAND]

Commands:
  uninstall  Remove the legacy Windows sandbox's machine-wide accounts and network rules
  help       Print this message or the help of the given subcommand(s)

Arguments:
  [COMMAND]...
          Full command args to run under the Linux sandbox

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --transparent-tcp
          Route outbound TCP through the managed SOCKS proxy

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --sandbox-state-json <JSON>
          Opaque JSON value from `codex/sandbox-state` to apply directly

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --sandbox-state-readable-root <SANDBOX_STATE_READABLE_ROOT>
          Add a readable root to the supplied sandbox state. Repeat for multiple roots

      --sandbox-state-disable-network
          Disable direct network access in the supplied sandbox state

  -P, --permission-profile <NAME>
          Named permissions profile to apply from the active configuration stack

  -p, --profile <CONFIG_PROFILE>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -C, --cd <DIR>
          Working directory used for profile resolution and command execution

      --include-managed-config
          Include managed requirements while resolving an explicit permissions profile

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex debug --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1054 B · stderr 0 B

````text
Debugging tools

Usage: codex debug [OPTIONS] <COMMAND>

Commands:
  models        Render the raw model catalog as JSON
  app-server    Tooling: helps debug the app server
  prompt-input  Render the model-visible prompt input list as JSON
  help          Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex apply --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 906 B · stderr 0 B

````text
Apply the latest diff produced by Codex agent as a `git apply` to your local working tree

Usage: codex apply [OPTIONS] <TASK_ID>

Arguments:
  <TASK_ID>
          

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex resume --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 4343 B · stderr 0 B

````text
Resume a previous interactive session (picker by default; use --last to continue the most recent)

Usage: codex resume [OPTIONS] [SESSION_ID] [PROMPT]

Arguments:
  [SESSION_ID]
          Session id (UUID) or session name. UUIDs take precedence if it parses. If omitted, use --last to pick the most recent recorded session

  [PROMPT]
          Optional user prompt to start the session

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --last
          Continue the most recent session without showing the picker

      --all
          Show all sessions (disables cwd filtering and shows CWD column)

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --include-non-interactive
          Include non-interactive sessions in the resume picker and --last selection

      --remote <ADDR>
          Connect the TUI to a remote app server endpoint.
          
          Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH`.

      --remote-auth-token-env <ENV_VAR>
          Name of the environment variable containing the bearer token to send to a remote app server websocket

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --cloud
          Open the session on Codex Cloud

      --env <ENV_ID>
          Use this saved Cloud environment when starting a thread with --cloud

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

  -a, --ask-for-approval <APPROVAL_POLICY>
          Configure when the model requires human approval before executing a command

          Possible values:
          - on-request: The model decides when to ask the user for approval
          - never:      Never ask for user approval Execution failures are immediately returned to the model

      --search
          Enable live web search. When enabled, the native Responses `web_search` tool is available to the model (no per‑call approval)

      --no-alt-screen
          Disable alternate screen mode
          
          Runs the TUI in inline mode, preserving terminal scrollback history.

      --no-daemon
          Run without the shared background server, even if it is already running

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex queue --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1543 B · stderr 0 B

````text
Queue a message for an existing session

Usage: codex queue [OPTIONS] --thread <THREAD> --message <TEXT>

Options:
      --thread <THREAD>
          Session UUID or exact session name

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --message <TEXT>
          Message text to queue

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --resume
          After queueing, try to resume the thread on the local daemon or selected --remote server. A failed resume produces a warning and the command still succeeds

      --remote <ADDR>
          Connect the TUI to a remote app server endpoint.
          
          Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH`.

      --remote-auth-token-env <ENV_VAR>
          Name of the environment variable containing the bearer token to send to a remote app server websocket

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -c, --config <key=value>
          Override a startup configuration value (key=value). Queued messages use the thread's model.

  -h, --help
          Print help (see a summary with '-h')

Local server options (without --remote):
  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root
````

`$ codex archive --help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 2911 B · stderr 0 B

````text
Archive a saved session by id or session name

Usage: codex archive [OPTIONS] <SESSION>

Arguments:
  <SESSION>
          Session id (UUID) or session name. UUIDs take precedence if it parses

Options:
      --remote <ADDR>
          Connect the TUI to a remote app server endpoint.
          
          Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH`.

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --remote-auth-token-env <ENV_VAR>
          Name of the environment variable containing the bearer token to send to a remote app server websocket

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex delete --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 2995 B · stderr 0 B

````text
Permanently delete a saved session by id or session name

Usage: codex delete [OPTIONS] <SESSION>

Arguments:
  <SESSION>
          Session id (UUID) or session name. UUIDs take precedence if it parses

Options:
      --remote <ADDR>
          Connect the TUI to a remote app server endpoint.
          
          Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH`.

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --remote-auth-token-env <ENV_VAR>
          Name of the environment variable containing the bearer token to send to a remote app server websocket

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --force
          Delete without prompting. SESSION must be a UUID

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex migrate-rollouts --help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1308 B · stderr 0 B

````text
Inspect or migrate legacy local sessions to paginated thread history

Usage: codex migrate-rollouts [OPTIONS]

Options:
      --apply
          Publish the migration. Without this flag the command only reports eligible sessions

  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --thread <THREAD_ID>
          Restrict inspection or migration to one or more thread IDs

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --max-mib-per-second <MIB>
          Limit aggregate rollout read and write throughput, in MiB per second

      --json
          Emit the complete per-thread report as JSON

      --verbose
          Print one line for every inspected rollout

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex migrate-nfs-db --help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1285 B · stderr 0 B

````text
[experimental] Migrate configured SQLite databases to DELETE mode in place

Usage: codex migrate-nfs-db [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --staging-dir <STAGING_DIR>
          Use a local directory with space for the database and WAL files. The default is the system temporary directory
          
          [default: /tmp]

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')

Stop SQLite clients on every host and keep them stopped through cutover.
The NFS mount must support cross-client POSIX locks (no nolock/local_lock=all).
This command replaces configured databases in place and retains their WAL backups.
````

`$ codex unarchive --help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 2915 B · stderr 0 B

````text
Unarchive a saved session by id or session name

Usage: codex unarchive [OPTIONS] <SESSION>

Arguments:
  <SESSION>
          Session id (UUID) or session name. UUIDs take precedence if it parses

Options:
      --remote <ADDR>
          Connect the TUI to a remote app server endpoint.
          
          Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH`.

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --remote-auth-token-env <ENV_VAR>
          Name of the environment variable containing the bearer token to send to a remote app server websocket

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex fork --help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 4209 B · stderr 0 B

````text
Fork a previous interactive session (picker by default; use --last to fork the most recent)

Usage: codex fork [OPTIONS] [SESSION_ID] [PROMPT]

Arguments:
  [SESSION_ID]
          Conversation/session id (UUID). When provided, forks this session. If omitted, use --last to pick the most recent recorded session

  [PROMPT]
          Optional user prompt to start the session

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --last
          Fork the most recent session without showing the picker

      --all
          Show all sessions (disables cwd filtering and shows CWD column)

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --remote <ADDR>
          Connect the TUI to a remote app server endpoint.
          
          Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH`.

      --remote-auth-token-env <ENV_VAR>
          Name of the environment variable containing the bearer token to send to a remote app server websocket

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --cloud
          Open the session on Codex Cloud

      --env <ENV_ID>
          Use this saved Cloud environment when starting a thread with --cloud

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

  -a, --ask-for-approval <APPROVAL_POLICY>
          Configure when the model requires human approval before executing a command

          Possible values:
          - on-request: The model decides when to ask the user for approval
          - never:      Never ask for user approval Execution failures are immediately returned to the model

      --search
          Enable live web search. When enabled, the native Responses `web_search` tool is available to the model (no per‑call approval)

      --no-alt-screen
          Disable alternate screen mode
          
          Runs the TUI in inline mode, preserving terminal scrollback history.

      --no-daemon
          Run without the shared background server, even if it is already running

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex cloud --help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1230 B · stderr 0 B

````text
[EXPERIMENTAL] Browse tasks from Codex Cloud and apply changes locally

Usage: codex cloud [OPTIONS] [COMMAND]

Commands:
  exec    Submit a new Codex Cloud task without launching the TUI
  status  Show the status of a Codex Cloud task
  list    List Codex Cloud tasks
  apply   Apply the diff for a Codex Cloud task locally
  diff    Show the unified diff for a Codex Cloud task
  help    Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex exec-server --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 4512 B · stderr 0 B

````text
[EXPERIMENTAL] Run the standalone exec-server service

Usage: codex exec-server [OPTIONS] [COMMAND]

Commands:
  forward  Register an existing WebSocket exec-server as a remote environment
  help     Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --linux-sandbox-pid-namespace <MODE>
          Linux PID namespace: isolate (default) or inherit. Inherit allows signals to other same-UID processes; enable only when provisioning a dedicated environment
          
          [default: isolate]

      --linux-sandbox-transparent-tcp
          Route managed Linux sandbox TCP through the SOCKS proxy

      --tcp-upstream-proxy <HOST:PORT>
          Require this HTTP CONNECT proxy for raw TCP from the managed SOCKS listener

      --proxy-private-ips-via-upstream
          Allow permitted private IP destinations to use the configured upstream proxy. If no valid upstream proxy applies to the request protocol, connect directly. Loopback stays local. This flag
          does not require upstream routing
          
          [env: CODEX_EXEC_SERVER_PROXY_PRIVATE_IPS_VIA_UPSTREAM=]

      --concurrent-requests <COUNT>
          Maximum number of requests to process concurrently on each connection
          
          [default: 1]

      --listen <URL>
          Transport endpoint URL. Supported values: `ws://IP:PORT` (default), `stdio`, `stdio://`

      --ws-auth <MODE>
          Authentication mode for incoming WebSocket connections
          
          [possible values: capability-token, signed-bearer-token]

      --ws-token-file <PATH>
          Absolute path to the capability-token file

      --ws-token-sha256 <HEX>
          Hex-encoded SHA-256 digest of the capability token

      --ws-shared-secret-file <PATH>
          Absolute path to the shared secret file for signed JWT bearer tokens

      --ws-issuer <ISSUER>
          Expected issuer for signed JWT bearer tokens

      --ws-audience <AUDIENCE>
          Expected audience for signed JWT bearer tokens

      --ws-max-clock-skew-seconds <SECONDS>
          Maximum clock skew when validating signed JWT bearer tokens

      --remote <URL>
          Register this exec-server as a remote environment using the given base URL

      --remote-transport <REMOTE_TRANSPORT>
          Transport used for the remote executor connection
          
          [default: noise]
          [possible values: noise, direct]

      --environment-id <ID>
          Environment id to attach to when registering remotely

      --name <NAME>
          Human-readable environment name

      --use-agent-identity-auth
          Use Agent Identity auth from CODEX_ACCESS_TOKEN for remote registration

      --registration-bearer-stdin
          Read one registration bearer from stdin

      --executor-credential-stdin
          Read rotating executor credentials from stdin; exit when the pipe closes

      --chatgpt-token-stdin
          Read a ChatGPT access token from stdin for HTTPS registration

      --chatgpt-account-id <ID>
          ChatGPT account ID. Must match the token's account claim when present

      --aws-sigv4
          Sign Direct registration and WebSocket handshake requests with AWS SigV4

      --aws-profile <PROFILE>
          AWS profile used for SigV4 authentication

      --aws-region <REGION>
          AWS signing region. Uses the SDK region chain when omitted

      --aws-service <SERVICE>
          AWS signing service
          
          [default: execute-api]

      --exit-on-stdin-close
          Exit when the parent-owned standard-input pipe closes
          
          [env: CODEX_EXEC_SERVER_EXIT_ON_STDIN_CLOSE=]

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex features --help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1041 B · stderr 0 B

````text
Inspect feature flags

Usage: codex features [OPTIONS] <COMMAND>

Commands:
  list     List known features with their stage and effective state
  enable   Enable a feature in config.toml
  disable  Disable a feature in config.toml
  help     Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex help --help`

- Exit code: `2` · failed · duration 0.04 s · stdout 0 B · stderr 150 B

````text
error: unrecognized subcommand '--help'

Usage: codex [OPTIONS] [PROMPT]
       codex [OPTIONS] <COMMAND> [ARGS]

For more information, try '--help'.
````

`$ codex help`

- Exit code: `0` · succeeded · duration 0.06 s · stdout 5864 B · stderr 0 B

````text
Codex CLI

If no subcommand is specified, options will be forwarded to the interactive CLI.

Usage: codex [OPTIONS] [PROMPT]
       codex [OPTIONS] <COMMAND> [ARGS]

Commands:
  agents            Open the agent command center to browse and switch sessions
  exec              Run Codex non-interactively [aliases: e]
  review            Run a code review non-interactively
  login             Manage login
  logout            Remove stored authentication credentials
  mcp               Manage external MCP servers for Codex
  plugin            Manage Codex plugins
  app-server        [experimental] Run the app server or related tooling
  remote-control    [experimental] Manage the app-server daemon with remote control enabled
  completion        Generate shell completion scripts
  update            Update Codex to the latest version
  doctor            Diagnose local Codex installation, config, auth, and runtime health
  sandbox           Run commands within a Codex-provided sandbox
  debug             Debugging tools
  apply             Apply the latest diff produced by Codex agent as a `git apply` to your local working tree [aliases: a]
  resume            Resume a previous interactive session (picker by default; use --last to continue the most recent)
  queue             Queue a message for an existing session
  archive           Archive a saved session by id or session name
  delete            Permanently delete a saved session by id or session name
  migrate-rollouts  Inspect or migrate legacy local sessions to paginated thread history
  migrate-nfs-db    [experimental] Migrate configured SQLite databases to DELETE mode in place
  unarchive         Unarchive a saved session by id or session name
  fork              Fork a previous interactive session (picker by default; use --last to fork the most recent)
  cloud             [EXPERIMENTAL] Browse tasks from Codex Cloud and apply changes locally
  exec-server       [EXPERIMENTAL] Run the standalone exec-server service
  features          Inspect feature flags
  help              Print this message or the help of the given subcommand(s)

Arguments:
  [PROMPT]
          Optional user prompt to start the session

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --remote <ADDR>
          Connect the TUI to a remote app server endpoint.
          
          Accepted forms: `ws://host:port`, `wss://host:port`, `unix://`, or `unix://PATH`.

      --remote-auth-token-env <ENV_VAR>
          Name of the environment variable containing the bearer token to send to a remote app server websocket

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --cloud
          Open the session on Codex Cloud

      --env <ENV_ID>
          Use this saved Cloud environment when starting a thread with --cloud

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

  -a, --ask-for-approval <APPROVAL_POLICY>
          Configure when the model requires human approval before executing a command

          Possible values:
          - on-request: The model decides when to ask the user for approval
          - never:      Never ask for user approval Execution failures are immediately returned to the model

      --search
          Enable live web search. When enabled, the native Responses `web_search` tool is available to the model (no per‑call approval)

      --no-alt-screen
          Disable alternate screen mode
          
          Runs the TUI in inline mode, preserving terminal scrollback history.

      --no-daemon
          Run without the shared background server, even if it is already running

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex exec resume --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 3670 B · stderr 0 B

````text
Resume a previous session by id or pick the most recent with --last

Usage: codex exec resume [OPTIONS] [SESSION_ID] [PROMPT]

Arguments:
  [SESSION_ID]
          Conversation/session id (UUID) or thread name. UUIDs take precedence if it parses. If omitted, use --last to pick the most recent recorded session

  [PROMPT]
          Prompt to send after resuming the session. If `-` is used, read from stdin

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --last
          Resume the most recent recorded session (newest) without specifying an id

      --all
          Show all sessions (disables cwd filtering)

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -i, --image <FILE>
          Optional image(s) to attach to the prompt sent after resuming

      --remote <ADDR>
          Connect to an existing app server. Explicit --model and -c model_reasoning_effort overrides update the remote thread for this turn and subsequent turns; omitted settings are inherited from
          the server

      --remote-auth-token-env <ENV_VAR>
          Environment variable containing the remote WebSocket bearer token

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -m, --model <MODEL>
          Model the agent should use

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

      --worktree
          Run the session in a new managed Git worktree

      --thread-source <SOURCE>
          Source classification for newly created or forked threads

      --cyber-access-program <PROGRAM>
          Request an experimental Cyber access program for this turn (OpenAI provider only). Omit to use server defaults. Not supported with review; fork requires a prompt
          
          [possible values: standard, daybreak_blue, daybreak_red]

      --skip-git-repo-check
          Allow running Codex outside a Git repository

      --trust
          Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with --ephemeral. Does not override an explicitly untrusted project

      --ephemeral
          Run without persisting session files to disk

      --ignore-user-config
          Do not load `$CODEX_HOME/config.toml`; auth still uses `CODEX_HOME`

      --ignore-rules
          Do not load user or project execpolicy `.rules` files

      --output-schema <FILE>
          Path to a JSON Schema file describing the model's final response shape

      --json
          Print events to stdout as JSONL

  -o, --output-last-message <FILE>
          Specifies file where the last message from the agent should be written

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex exec fork --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 3387 B · stderr 0 B

````text
Fork a previous session by id into a new session

Usage: codex exec fork [OPTIONS] <SESSION_ID> [PROMPT]

Arguments:
  <SESSION_ID>
          Conversation/session id (UUID) or thread name to fork

  [PROMPT]
          Optional prompt to send after forking. If `-` is used, read from stdin

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

  -i, --image <FILE>
          Optional image(s) to attach to the prompt sent after forking

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --remote <ADDR>
          Connect to an existing app server. Explicit --model and -c model_reasoning_effort overrides update the remote thread for this turn and subsequent turns; omitted settings are inherited from
          the server

      --remote-auth-token-env <ENV_VAR>
          Environment variable containing the remote WebSocket bearer token

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -m, --model <MODEL>
          Model the agent should use

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

      --worktree
          Run the session in a new managed Git worktree

      --thread-source <SOURCE>
          Source classification for newly created or forked threads

      --cyber-access-program <PROGRAM>
          Request an experimental Cyber access program for this turn (OpenAI provider only). Omit to use server defaults. Not supported with review; fork requires a prompt
          
          [possible values: standard, daybreak_blue, daybreak_red]

      --skip-git-repo-check
          Allow running Codex outside a Git repository

      --trust
          Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with --ephemeral. Does not override an explicitly untrusted project

      --ephemeral
          Run without persisting session files to disk

      --ignore-user-config
          Do not load `$CODEX_HOME/config.toml`; auth still uses `CODEX_HOME`

      --ignore-rules
          Do not load user or project execpolicy `.rules` files

      --output-schema <FILE>
          Path to a JSON Schema file describing the model's final response shape

      --json
          Print events to stdout as JSONL

  -o, --output-last-message <FILE>
          Specifies file where the last message from the agent should be written

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex exec review --help`

- Exit code: `0` · succeeded · duration 0.07 s · stdout 3510 B · stderr 0 B

````text
Run a code review against the current repository

Usage: codex exec review [OPTIONS] [PROMPT]

Arguments:
  [PROMPT]
          Custom review instructions. If `-` is used, read from stdin

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --uncommitted
          Review staged, unstaged, and untracked changes

      --base <BRANCH>
          Review changes against the given base branch

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --commit <SHA>
          Review the changes introduced by a commit

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --remote <ADDR>
          Connect to an existing app server. Explicit --model and -c model_reasoning_effort overrides update the remote thread for this turn and subsequent turns; omitted settings are inherited from
          the server

      --title <TITLE>
          Optional commit title to display in the review summary

      --remote-auth-token-env <ENV_VAR>
          Environment variable containing the remote WebSocket bearer token

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -m, --model <MODEL>
          Model the agent should use

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

      --worktree
          Run the session in a new managed Git worktree

      --thread-source <SOURCE>
          Source classification for newly created or forked threads

      --cyber-access-program <PROGRAM>
          Request an experimental Cyber access program for this turn (OpenAI provider only). Omit to use server defaults. Not supported with review; fork requires a prompt
          
          [possible values: standard, daybreak_blue, daybreak_red]

      --skip-git-repo-check
          Allow running Codex outside a Git repository

      --trust
          Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with --ephemeral. Does not override an explicitly untrusted project

      --ephemeral
          Run without persisting session files to disk

      --ignore-user-config
          Do not load `$CODEX_HOME/config.toml`; auth still uses `CODEX_HOME`

      --ignore-rules
          Do not load user or project execpolicy `.rules` files

      --output-schema <FILE>
          Path to a JSON Schema file describing the model's final response shape

      --json
          Print events to stdout as JSONL

  -o, --output-last-message <FILE>
          Specifies file where the last message from the agent should be written

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex login status --help`

- Exit code: `0` · succeeded · duration 0.06 s · stdout 796 B · stderr 0 B

````text
Show login status

Usage: codex login status [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex mcp list --help`

- Exit code: `0` · succeeded · duration 0.1 s · stdout 835 B · stderr 0 B

````text
Usage: codex mcp list [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Output the configured servers as JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex mcp get --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 908 B · stderr 0 B

````text
Usage: codex mcp get [OPTIONS] <NAME>

Arguments:
  <NAME>
          Name of the MCP server to display

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Output the server configuration as JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex mcp add --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 1823 B · stderr 0 B

````text
Usage: codex mcp add [OPTIONS] <NAME> (--url <URL> | -- <COMMAND>...)

Arguments:
  <NAME>
          Name for the MCP server configuration

  [COMMAND]...
          Command to launch the MCP server. Use --url for a streamable HTTP server

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --env <KEY=VALUE>
          Environment variables to set when launching the server. Only valid with stdio servers

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --url <URL>
          URL for a streamable HTTP MCP server

      --bearer-token-env-var <ENV_VAR>
          Optional environment variable to read for a bearer token. Only valid with streamable HTTP servers

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --oauth-client-id <CLIENT_ID>
          Optional OAuth client identifier to use for this MCP server

      --oauth-client-secret <CLIENT_SECRET>
          Optional OAuth client secret for the pre-registered client

      --oauth-client-registration <AUTO|CIMD|DCR>
          OAuth client-registration strategy for the immediate login only
          
          [possible values: auto, cimd, dcr]

      --oauth-resource <RESOURCE>
          Optional OAuth resource parameter to include during MCP login

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex mcp remove --help`

- Exit code: `0` · succeeded · duration 0.12 s · stdout 860 B · stderr 0 B

````text
Usage: codex mcp remove [OPTIONS] <NAME>

Arguments:
  <NAME>
          Name of the MCP server configuration to remove

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex mcp login --help`

- Exit code: `0` · succeeded · duration 0.1 s · stdout 1234 B · stderr 0 B

````text
Usage: codex mcp login [OPTIONS] <NAME>

Arguments:
  <NAME>
          Name of the MCP server to authenticate with oauth

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --no-browser
          Print the authorization URL and accept the callback URL without opening a browser

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --scopes <SCOPE,SCOPE>
          Comma-separated list of OAuth scopes to request

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --oauth-client-registration <AUTO|CIMD|DCR>
          OAuth client-registration strategy for this login only
          
          [possible values: auto, cimd, dcr]

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex mcp logout --help`

- Exit code: `0` · succeeded · duration 0.06 s · stdout 854 B · stderr 0 B

````text
Usage: codex mcp logout [OPTIONS] <NAME>

Arguments:
  <NAME>
          Name of the MCP server to deauthenticate

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex plugin add --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 1326 B · stderr 0 B

````text
Install a plugin from a configured or remote marketplace.

Pass either `PLUGIN@MARKETPLACE` or pass `PLUGIN` with `--marketplace MARKETPLACE`.

Usage: codex plugin add [OPTIONS] <PLUGIN[@MARKETPLACE]>

Arguments:
  <PLUGIN[@MARKETPLACE]>
          Plugin selector to install: either PLUGIN@MARKETPLACE or PLUGIN with --marketplace

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

  -m, --marketplace <MARKETPLACE>
          Marketplace name to use when PLUGIN does not include @MARKETPLACE

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --json
          Output install result as JSON

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')

Examples:
  codex plugin add sample@debug
  codex plugin add sample --marketplace debug
````

`$ codex plugin list --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 1206 B · stderr 0 B

````text
List plugins available from configured and remote marketplaces

Usage: codex plugin list [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

  -m, --marketplace <MARKETPLACE>
          Only list plugins from this marketplace name

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --json
          Output plugin list as JSON

      --available
          Include uninstalled marketplace plugins in the JSON output

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')

Examples:
  codex plugin list
  codex plugin list --marketplace debug
  codex plugin list --json
  codex plugin list --available --json
````

`$ codex plugin marketplace --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 1212 B · stderr 0 B

````text
Add, list, upgrade, or remove configured plugin marketplaces

Usage: codex plugin marketplace [OPTIONS] <COMMAND>

Commands:
  add      Add a local or Git marketplace to the configured marketplace sources
  list     List plugin marketplaces Codex is currently considering and their roots
  upgrade  Refresh configured Git marketplace snapshots
  remove   Remove a configured marketplace source by name
  help     Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex plugin remove --help`

- Exit code: `0` · succeeded · duration 0.12 s · stdout 1322 B · stderr 0 B

````text
Uninstall a plugin and remove its local cache.

Pass either `PLUGIN@MARKETPLACE` or pass `PLUGIN` with `--marketplace MARKETPLACE`.

Usage: codex plugin remove [OPTIONS] <PLUGIN[@MARKETPLACE]>

Arguments:
  <PLUGIN[@MARKETPLACE]>
          Plugin selector to remove: either PLUGIN@MARKETPLACE or PLUGIN with --marketplace

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

  -m, --marketplace <MARKETPLACE>
          Marketplace name to use when PLUGIN does not include @MARKETPLACE

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --json
          Output remove result as JSON

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')

Examples:
  codex plugin remove sample@debug
  codex plugin remove sample --marketplace debug
````

`$ codex plugin marketplace add --help`

- Exit code: `0` · succeeded · duration 0.17 s · stdout 1403 B · stderr 0 B

````text
Add a local or Git marketplace to the configured marketplace sources

Usage: codex plugin marketplace add [OPTIONS] <SOURCE>

Arguments:
  <SOURCE>
          Marketplace source: a local path, owner/repo[@ref], HTTPS Git URL, or SSH Git URL

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --ref <REF>
          Git ref to fetch for Git marketplace sources

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --sparse <PATH>
          Sparse checkout path for Git marketplace sources. Can be repeated

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --json
          Output add result as JSON

  -h, --help
          Print help (see a summary with '-h')

Examples:
  codex plugin marketplace add ./path/to/marketplace
  codex plugin marketplace add owner/repo --ref main
  codex plugin marketplace add https://github.com/owner/repo --sparse plugins/foo
````

`$ codex plugin marketplace list --help`

- Exit code: `0` · succeeded · duration 0.21 s · stdout 917 B · stderr 0 B

````text
List plugin marketplaces Codex is currently considering and their roots

Usage: codex plugin marketplace list [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Output marketplace list as JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex plugin marketplace upgrade --help`

- Exit code: `0` · succeeded · duration 0.15 s · stdout 1194 B · stderr 0 B

````text
Refresh configured Git marketplace snapshots.

Omit MARKETPLACE_NAME to upgrade all configured Git marketplaces.

Usage: codex plugin marketplace upgrade [OPTIONS] [MARKETPLACE_NAME]

Arguments:
  [MARKETPLACE_NAME]
          Optional configured marketplace name to upgrade. Omit to upgrade all Git marketplaces

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Output upgrade result as JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')

Examples:
  codex plugin marketplace upgrade
  codex plugin marketplace upgrade debug
````

`$ codex plugin marketplace remove --help`

- Exit code: `0` · succeeded · duration 0.22 s · stdout 1041 B · stderr 0 B

````text
Remove a configured marketplace source by name

Usage: codex plugin marketplace remove [OPTIONS] <MARKETPLACE_NAME>

Arguments:
  <MARKETPLACE_NAME>
          Configured marketplace name to remove

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Output remove result as JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')

Example:
  codex plugin marketplace remove debug
````

`$ codex app-server daemon --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1596 B · stderr 0 B

````text
Manage the local app-server daemon

Usage: codex app-server daemon [OPTIONS] <COMMAND>

Commands:
  bootstrap               Install durable local app-server management for SSH-driven use
  start                   Start the local app server daemon if it is not already running
  restart                 Restart the local app server daemon
  update                  Update the daemon package (may interrupt running work)
  enable-remote-control   Enable remote control for future starts and a currently running managed daemon
  disable-remote-control  Disable remote control for future starts and a currently running managed daemon
  stop                    Stop the local app server daemon
  version                 Print local CLI and running app-server versions as JSON
  help                    Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server proxy --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 935 B · stderr 0 B

````text
Proxy stdio bytes to the running app-server control socket

Usage: codex app-server proxy [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --sock <SOCKET_PATH>
          Path to the app-server Unix domain socket to connect to

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server generate-ts --help`

- Exit code: `0` · succeeded · duration 0.06 s · stdout 1156 B · stderr 0 B

````text
[experimental] Generate TypeScript bindings for the app server protocol

Usage: codex app-server generate-ts [OPTIONS] --out <DIR>

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

  -o, --out <DIR>
          Output directory where .ts files will be written

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

  -p, --prettier <PRETTIER_BIN>
          Optional path to the Prettier executable to format generated files

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --experimental
          Include experimental methods and fields in the generated output

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server generate-json-schema --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 1055 B · stderr 0 B

````text
[experimental] Generate JSON Schema for the app server protocol

Usage: codex app-server generate-json-schema [OPTIONS] --out <DIR>

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

  -o, --out <DIR>
          Output directory where the schema bundle will be written

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --experimental
          Include experimental methods and fields in the generated output

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex remote-control start --help`

- Exit code: `0` · succeeded · duration 0.05 s · stdout 893 B · stderr 0 B

````text
Start the app-server daemon with remote control enabled

Usage: codex remote-control start [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Emit machine-readable JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex remote-control stop --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 863 B · stderr 0 B

````text
Stop the app-server daemon

Usage: codex remote-control stop [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Emit machine-readable JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex remote-control pair --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 887 B · stderr 0 B

````text
Create and print a short-lived manual pairing code

Usage: codex remote-control pair [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Emit machine-readable JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex sandbox uninstall --help`

- Exit code: `0` · succeeded · duration 0.05 s · stdout 1050 B · stderr 0 B

````text
Remove the legacy Windows sandbox's machine-wide accounts and network rules

Usage: codex sandbox uninstall [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')

Run as administrator after stopping apps using the legacy sandbox and its provisioning service, if installed.
Preserves Codex home, including sandbox directories and filesystem permissions.
````

`$ codex app-server daemon bootstrap --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 948 B · stderr 0 B

````text
Install durable local app-server management for SSH-driven use

Usage: codex app-server daemon bootstrap [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --remote-control
          Launch the managed app-server with remote control enabled

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server daemon start --help`

- Exit code: `0` · succeeded · duration 0.1 s · stdout 852 B · stderr 0 B

````text
Start the local app server daemon if it is not already running

Usage: codex app-server daemon start [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server daemon restart --help`

- Exit code: `0` · succeeded · duration 0.07 s · stdout 827 B · stderr 0 B

````text
Restart the local app server daemon

Usage: codex app-server daemon restart [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server daemon update --help`

- Exit code: `0` · succeeded · duration 0.06 s · stdout 993 B · stderr 0 B

````text
Update the daemon package (may interrupt running work)

Usage: codex app-server daemon update [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --from-cli
          Copy and pin this CLI package

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

  -y, --yes
          Confirm replacing the daemon package without an interactive prompt

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server daemon enable-remote-control --help`

- Exit code: `0` · succeeded · duration 0.07 s · stdout 884 B · stderr 0 B

````text
Enable remote control for future starts and a currently running managed daemon

Usage: codex app-server daemon enable-remote-control [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server daemon disable-remote-control --help`

- Exit code: `0` · succeeded · duration 0.08 s · stdout 886 B · stderr 0 B

````text
Disable remote control for future starts and a currently running managed daemon

Usage: codex app-server daemon disable-remote-control [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server daemon stop --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 821 B · stderr 0 B

````text
Stop the local app server daemon

Usage: codex app-server daemon stop [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server daemon version --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 847 B · stderr 0 B

````text
Print local CLI and running app-server versions as JSON

Usage: codex app-server daemon version [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex debug models --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 914 B · stderr 0 B

````text
Render the raw model catalog as JSON

Usage: codex debug models [OPTIONS]

Options:
      --bundled
          Skip refresh and dump only the bundled catalog shipped with this binary

  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex debug app-server --help`

- Exit code: `0` · succeeded · duration 0.12 s · stdout 936 B · stderr 0 B

````text
Tooling: helps debug the app server

Usage: codex debug app-server [OPTIONS] <COMMAND>

Commands:
  send-message-v2  
  help             Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex debug prompt-input --help`

- Exit code: `0` · succeeded · duration 0.06 s · stdout 1012 B · stderr 0 B

````text
Render the model-visible prompt input list as JSON

Usage: codex debug prompt-input [OPTIONS] [PROMPT]

Arguments:
  [PROMPT]
          Optional user prompt to append after session context

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

  -i, --image <FILE>...
          Optional image(s) to attach to the user prompt

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex cloud exec --help`

- Exit code: `0` · succeeded · duration 0.05 s · stdout 1224 B · stderr 0 B

````text
Submit a new Codex Cloud task without launching the TUI

Usage: codex cloud exec [OPTIONS] --env <ENV_ID> [QUERY]

Arguments:
  [QUERY]
          Task prompt to run in Codex Cloud

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --env <ENV_ID>
          Target environment identifier (see `codex cloud` to browse)

      --attempts <ATTEMPTS>
          Number of assistant attempts (best-of-N)
          
          [default: 1]

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --branch <BRANCH>
          Git branch to run in Codex Cloud (defaults to current branch)

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex cloud status --help`

- Exit code: `0` · succeeded · duration 0.1 s · stdout 899 B · stderr 0 B

````text
Show the status of a Codex Cloud task

Usage: codex cloud status [OPTIONS] <TASK_ID>

Arguments:
  <TASK_ID>
          Codex Cloud task identifier to inspect

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex cloud list --help`

- Exit code: `0` · succeeded · duration 0.11 s · stdout 1112 B · stderr 0 B

````text
List Codex Cloud tasks

Usage: codex cloud list [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --env <ENV_ID>
          Filter tasks by environment identifier

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --limit <N>
          Maximum number of tasks to return (1-20)
          
          [default: 20]

      --cursor <CURSOR>
          Pagination cursor returned by a previous call

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --json
          Emit JSON instead of plain text

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex cloud apply --help`

- Exit code: `0` · succeeded · duration 0.09 s · stdout 969 B · stderr 0 B

````text
Apply the diff for a Codex Cloud task locally

Usage: codex cloud apply [OPTIONS] <TASK_ID>

Arguments:
  <TASK_ID>
          Codex Cloud task identifier to apply

Options:
      --attempt <N>
          Attempt number to apply (1-based)

  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex cloud diff --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 971 B · stderr 0 B

````text
Show the unified diff for a Codex Cloud task

Usage: codex cloud diff [OPTIONS] <TASK_ID>

Arguments:
  <TASK_ID>
          Codex Cloud task identifier to display

Options:
      --attempt <N>
          Attempt number to display (1-based)

  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex exec-server forward --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 3258 B · stderr 0 B

````text
Register an existing WebSocket exec-server as a remote environment

Usage: codex exec-server forward [OPTIONS] --remote <URL> --environment-id <ID> --connect <URL>

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --connect <URL>
          Destination exec-server WebSocket URL

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --linux-sandbox-pid-namespace <MODE>
          Linux PID namespace: isolate (default) or inherit. Inherit allows signals to other same-UID processes; enable only when provisioning a dedicated environment
          
          [default: isolate]

      --linux-sandbox-transparent-tcp
          Route managed Linux sandbox TCP through the SOCKS proxy

      --tcp-upstream-proxy <HOST:PORT>
          Require this HTTP CONNECT proxy for raw TCP from the managed SOCKS listener

      --proxy-private-ips-via-upstream
          Allow permitted private IP destinations to use the configured upstream proxy. If no valid upstream proxy applies to the request protocol, connect directly. Loopback stays local. This flag
          does not require upstream routing
          
          [env: CODEX_EXEC_SERVER_PROXY_PRIVATE_IPS_VIA_UPSTREAM=]

      --remote <URL>
          Register this exec-server as a remote environment using the given base URL

      --remote-transport <REMOTE_TRANSPORT>
          Transport used for the remote executor connection
          
          [default: noise]
          [possible values: noise, direct]

      --environment-id <ID>
          Environment id to attach to when registering remotely

      --name <NAME>
          Human-readable environment name

      --use-agent-identity-auth
          Use Agent Identity auth from CODEX_ACCESS_TOKEN for remote registration

      --registration-bearer-stdin
          Read one registration bearer from stdin

      --executor-credential-stdin
          Read rotating executor credentials from stdin; exit when the pipe closes

      --aws-sigv4
          Sign Direct registration and WebSocket handshake requests with AWS SigV4

      --aws-profile <PROFILE>
          AWS profile used for SigV4 authentication

      --aws-region <REGION>
          AWS signing region. Uses the SDK region chain when omitted

      --aws-service <SERVICE>
          AWS signing service
          
          [default: execute-api]

      --exit-on-stdin-close
          Exit when the parent-owned standard-input pipe closes
          
          [env: CODEX_EXEC_SERVER_EXIT_ON_STDIN_CLOSE=]

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex features list --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 836 B · stderr 0 B

````text
List known features with their stage and effective state

Usage: codex features list [OPTIONS]

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex features enable --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 907 B · stderr 0 B

````text
Enable a feature in config.toml

Usage: codex features enable [OPTIONS] <FEATURE>

Arguments:
  <FEATURE>
          Feature key to update (for example: unified_exec)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex features disable --help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 909 B · stderr 0 B

````text
Disable a feature in config.toml

Usage: codex features disable [OPTIONS] <FEATURE>

Arguments:
  <FEATURE>
          Feature key to update (for example: unified_exec)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex debug app-server send-message-v2 --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 852 B · stderr 0 B

````text
Usage: codex debug app-server send-message-v2 [OPTIONS] <USER_MESSAGE>

Arguments:
  <USER_MESSAGE>
          

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex e --help`

- Exit code: `0` · succeeded · duration 0.14 s · stdout 4808 B · stderr 0 B

````text
Run Codex non-interactively

Usage: codex exec [OPTIONS] [PROMPT]
       codex exec [OPTIONS] <COMMAND> [ARGS]

Commands:
  resume  Resume a previous session by id or pick the most recent with --last
  fork    Fork a previous session by id into a new session
  review  Run a code review against the current repository
  help    Print this message or the help of the given subcommand(s)

Arguments:
  [PROMPT]
          Initial instructions for the agent. If not provided as an argument (or if `-` is used), instructions are read from stdin. If stdin is piped and a prompt is also provided, stdin is appended
          as a `<stdin>` block

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --remote <ADDR>
          Connect to an existing app server. Explicit --model and -c model_reasoning_effort overrides update the remote thread for this turn and subsequent turns; omitted settings are inherited from
          the server

      --remote-auth-token-env <ENV_VAR>
          Environment variable containing the remote WebSocket bearer token

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

      --thread-source <SOURCE>
          Source classification for newly created or forked threads

      --cyber-access-program <PROGRAM>
          Request an experimental Cyber access program for this turn (OpenAI provider only). Omit to use server defaults. Not supported with review; fork requires a prompt
          
          [possible values: standard, daybreak_blue, daybreak_red]

      --skip-git-repo-check
          Allow running Codex outside a Git repository

      --trust
          Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with --ephemeral. Does not override an explicitly untrusted project

      --ephemeral
          Run without persisting session files to disk

      --ignore-user-config
          Do not load `$CODEX_HOME/config.toml`; auth still uses `CODEX_HOME`

      --ignore-rules
          Do not load user or project execpolicy `.rules` files

      --output-schema <FILE>
          Path to a JSON Schema file describing the model's final response shape

      --color <COLOR>
          Specifies color settings for use in the output
          
          [default: auto]
          [possible values: always, never, auto]

      --json
          Print events to stdout as JSONL

  -o, --output-last-message <FILE>
          Specifies file where the last message from the agent should be written

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex a --help`

- Exit code: `0` · succeeded · duration 0.1 s · stdout 906 B · stderr 0 B

````text
Apply the latest diff produced by Codex agent as a `git apply` to your local working tree

Usage: codex apply [OPTIONS] <TASK_ID>

Arguments:
  <TASK_ID>
          

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex -h`

- Exit code: `0` · succeeded · duration 0.08 s · stdout 5684 B · stderr 0 B

````text
Codex CLI

Usage: codex [OPTIONS] [PROMPT]
       codex [OPTIONS] <COMMAND> [ARGS]

Commands:
  agents            Open the agent command center to browse and switch sessions
  exec              Run Codex non-interactively [aliases: e]
  review            Run a code review non-interactively
  login             Manage login
  logout            Remove stored authentication credentials
  mcp               Manage external MCP servers for Codex
  plugin            Manage Codex plugins
  app-server        [experimental] Run the app server or related tooling
  remote-control    [experimental] Manage the app-server daemon with remote control enabled
  completion        Generate shell completion scripts
  update            Update Codex to the latest version
  doctor            Diagnose local Codex installation, config, auth, and runtime health
  sandbox           Run commands within a Codex-provided sandbox
  debug             Debugging tools
  apply             Apply the latest diff produced by Codex agent as a `git apply` to your local working tree [aliases: a]
  resume            Resume a previous interactive session (picker by default; use --last to continue the most recent)
  queue             Queue a message for an existing session
  archive           Archive a saved session by id or session name
  delete            Permanently delete a saved session by id or session name
  migrate-rollouts  Inspect or migrate legacy local sessions to paginated thread history
  migrate-nfs-db    [experimental] Migrate configured SQLite databases to DELETE mode in place
  unarchive         Unarchive a saved session by id or session name
  fork              Fork a previous interactive session (picker by default; use --last to fork the most recent)
  cloud             [EXPERIMENTAL] Browse tasks from Codex Cloud and apply changes locally
  exec-server       [EXPERIMENTAL] Run the standalone exec-server service
  features          Inspect feature flags
  help              Print this message or the help of the given subcommand(s)

Arguments:
  [PROMPT]  Optional user prompt to start the session

Options:
  -c, --config <key=value>                        Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested
                                                  values. The `value` portion is parsed as TOML. If it fails to parse as TOML, the raw string is used as a literal
      --enable <FEATURE>                          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`
      --disable <FEATURE>                         Disable a feature (repeatable). Equivalent to `-c features.<name>=false`
      --remote <ADDR>                             Connect the TUI to a remote app server endpoint
      --remote-auth-token-env <ENV_VAR>           Name of the environment variable containing the bearer token to send to a remote app server websocket
      --strict-config                             Error out when config.toml contains fields that are not recognized by this version of Codex
      --cloud                                     Open the session on Codex Cloud
      --env <ENV_ID>                              Use this saved Cloud environment when starting a thread with --cloud
  -i, --image <FILE>...                           Optional image(s) to attach to the initial prompt
  -m, --model <MODEL>                             Model the agent should use
      --oss                                       Use open-source provider
      --local-provider <OSS_PROVIDER>             Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection
  -p, --profile <CONFIG_PROFILE_V2>               Layer $CODEX_HOME/<name>.config.toml on top of the base user config
  -s, --sandbox <SANDBOX_MODE>                    Select the sandbox policy to use when executing model-generated shell commands [possible values: read-only, workspace-write, danger-full-access]
      --approve-for-me                            Route approval requests through automatic review using the workspace-write sandbox
      --dangerously-bypass-approvals-and-sandbox  Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are
                                                  externally sandboxed
      --dangerously-bypass-hook-trust             Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources
  -C, --cd <DIR>                                  Tell the agent to use the specified directory as its working root
      --worktree                                  Run the session in a new managed Git worktree
      --add-dir <DIR>                             Additional directories that should be writable alongside the primary workspace
  -a, --ask-for-approval <APPROVAL_POLICY>        Configure when the model requires human approval before executing a command [possible values: on-request, never]
      --search                                    Enable live web search. When enabled, the native Responses `web_search` tool is available to the model (no per‑call approval)
      --no-alt-screen                             Disable alternate screen mode
      --no-daemon                                 Run without the shared background server, even if it is already running
  -h, --help                                      Print help (see more with '--help')
  -V, --version                                   Print version
````

`$ codex exec help`

- Exit code: `0` · succeeded · duration 0.07 s · stdout 4808 B · stderr 0 B

````text
Run Codex non-interactively

Usage: codex exec [OPTIONS] [PROMPT]
       codex exec [OPTIONS] <COMMAND> [ARGS]

Commands:
  resume  Resume a previous session by id or pick the most recent with --last
  fork    Fork a previous session by id into a new session
  review  Run a code review against the current repository
  help    Print this message or the help of the given subcommand(s)

Arguments:
  [PROMPT]
          Initial instructions for the agent. If not provided as an argument (or if `-` is used), instructions are read from stdin. If stdin is piped and a prompt is also provided, stdin is appended
          as a `<stdin>` block

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --remote <ADDR>
          Connect to an existing app server. Explicit --model and -c model_reasoning_effort overrides update the remote thread for this turn and subsequent turns; omitted settings are inherited from
          the server

      --remote-auth-token-env <ENV_VAR>
          Environment variable containing the remote WebSocket bearer token

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

      --thread-source <SOURCE>
          Source classification for newly created or forked threads

      --cyber-access-program <PROGRAM>
          Request an experimental Cyber access program for this turn (OpenAI provider only). Omit to use server defaults. Not supported with review; fork requires a prompt
          
          [possible values: standard, daybreak_blue, daybreak_red]

      --skip-git-repo-check
          Allow running Codex outside a Git repository

      --trust
          Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with --ephemeral. Does not override an explicitly untrusted project

      --ephemeral
          Run without persisting session files to disk

      --ignore-user-config
          Do not load `$CODEX_HOME/config.toml`; auth still uses `CODEX_HOME`

      --ignore-rules
          Do not load user or project execpolicy `.rules` files

      --output-schema <FILE>
          Path to a JSON Schema file describing the model's final response shape

      --color <COLOR>
          Specifies color settings for use in the output
          
          [default: auto]
          [possible values: always, never, auto]

      --json
          Print events to stdout as JSONL

  -o, --output-last-message <FILE>
          Specifies file where the last message from the agent should be written

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex help exec`

- Exit code: `0` · succeeded · duration 0.07 s · stdout 4808 B · stderr 0 B

````text
Run Codex non-interactively

Usage: codex exec [OPTIONS] [PROMPT]
       codex exec [OPTIONS] <COMMAND> [ARGS]

Commands:
  resume  Resume a previous session by id or pick the most recent with --last
  fork    Fork a previous session by id into a new session
  review  Run a code review against the current repository
  help    Print this message or the help of the given subcommand(s)

Arguments:
  [PROMPT]
          Initial instructions for the agent. If not provided as an argument (or if `-` is used), instructions are read from stdin. If stdin is piped and a prompt is also provided, stdin is appended
          as a `<stdin>` block

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --remote <ADDR>
          Connect to an existing app server. Explicit --model and -c model_reasoning_effort overrides update the remote thread for this turn and subsequent turns; omitted settings are inherited from
          the server

      --remote-auth-token-env <ENV_VAR>
          Environment variable containing the remote WebSocket bearer token

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

  -i, --image <FILE>...
          Optional image(s) to attach to the initial prompt

  -m, --model <MODEL>
          Model the agent should use

      --oss
          Use open-source provider

      --local-provider <OSS_PROVIDER>
          Specify which local provider to use (lmstudio or ollama). If not specified with --oss, will use config default or show selection

  -p, --profile <CONFIG_PROFILE_V2>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -s, --sandbox <SANDBOX_MODE>
          Select the sandbox policy to use when executing model-generated shell commands
          
          [possible values: read-only, workspace-write, danger-full-access]

      --approve-for-me
          Route approval requests through automatic review using the workspace-write sandbox

      --dangerously-bypass-approvals-and-sandbox
          Skip all confirmation prompts and execute commands without sandboxing. EXTREMELY DANGEROUS. Intended solely for running in environments that are externally sandboxed

      --dangerously-bypass-hook-trust
          Run enabled hooks without requiring persisted hook trust for this invocation. DANGEROUS. Intended only for automation that already vets hook sources

  -C, --cd <DIR>
          Tell the agent to use the specified directory as its working root

      --worktree
          Run the session in a new managed Git worktree

      --add-dir <DIR>
          Additional directories that should be writable alongside the primary workspace

      --thread-source <SOURCE>
          Source classification for newly created or forked threads

      --cyber-access-program <PROGRAM>
          Request an experimental Cyber access program for this turn (OpenAI provider only). Omit to use server defaults. Not supported with review; fork requires a prompt
          
          [possible values: standard, daybreak_blue, daybreak_red]

      --skip-git-repo-check
          Allow running Codex outside a Git repository

      --trust
          Save trust for this project and future chats, including MCP commands outside the sandbox. Persists even with --ephemeral. Does not override an explicitly untrusted project

      --ephemeral
          Run without persisting session files to disk

      --ignore-user-config
          Do not load `$CODEX_HOME/config.toml`; auth still uses `CODEX_HOME`

      --ignore-rules
          Do not load user or project execpolicy `.rules` files

      --output-schema <FILE>
          Path to a JSON Schema file describing the model's final response shape

      --color <COLOR>
          Specifies color settings for use in the output
          
          [default: auto]
          [possible values: always, never, auto]

      --json
          Print events to stdout as JSONL

  -o, --output-last-message <FILE>
          Specifies file where the last message from the agent should be written

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex help mcp add`

- Exit code: `0` · succeeded · duration 0.06 s · stdout 1823 B · stderr 0 B

````text
Usage: codex mcp add [OPTIONS] <NAME> (--url <URL> | -- <COMMAND>...)

Arguments:
  <NAME>
          Name for the MCP server configuration

  [COMMAND]...
          Command to launch the MCP server. Use --url for a streamable HTTP server

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --env <KEY=VALUE>
          Environment variables to set when launching the server. Only valid with stdio servers

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --url <URL>
          URL for a streamable HTTP MCP server

      --bearer-token-env-var <ENV_VAR>
          Optional environment variable to read for a bearer token. Only valid with streamable HTTP servers

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --oauth-client-id <CLIENT_ID>
          Optional OAuth client identifier to use for this MCP server

      --oauth-client-secret <CLIENT_SECRET>
          Optional OAuth client secret for the pre-registered client

      --oauth-client-registration <AUTO|CIMD|DCR>
          OAuth client-registration strategy for the immediate login only
          
          [possible values: auto, cimd, dcr]

      --oauth-resource <RESOURCE>
          Optional OAuth resource parameter to include during MCP login

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex login help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1196 B · stderr 0 B

````text
Manage login

Usage: codex login [OPTIONS] [COMMAND]

Commands:
  status  Show login status
  help    Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --with-api-key
          Read the API key from stdin (e.g. `printenv OPENAI_API_KEY | codex login --with-api-key`)

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --with-access-token
          Read the access token from stdin (e.g. `printenv CODEX_ACCESS_TOKEN | codex login --with-access-token`)

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --device-auth
          

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex mcp help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 962 B · stderr 0 B

````text
Manage external MCP servers for Codex

Usage: codex mcp [OPTIONS] <COMMAND>

Commands:
  list    
  get     
  add     
  remove  
  login   
  logout  
  help    Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex plugin help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1174 B · stderr 0 B

````text
Manage Codex plugins

Usage: codex plugin [OPTIONS] <COMMAND>

Commands:
  add          Install a plugin from a configured or remote marketplace
  list         List plugins available from configured and remote marketplaces
  marketplace  Add, list, upgrade, or remove configured plugin marketplaces
  remove       Uninstall a plugin and remove its local cache
  help         Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex plugin marketplace help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1212 B · stderr 0 B

````text
Add, list, upgrade, or remove configured plugin marketplaces

Usage: codex plugin marketplace [OPTIONS] <COMMAND>

Commands:
  add      Add a local or Git marketplace to the configured marketplace sources
  list     List plugin marketplaces Codex is currently considering and their roots
  upgrade  Refresh configured Git marketplace snapshots
  remove   Remove a configured marketplace source by name
  help     Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 3774 B · stderr 0 B

````text
[experimental] Run the app server or related tooling

Usage: codex app-server [OPTIONS] [COMMAND]

Commands:
  daemon                Manage the local app-server daemon
  proxy                 Proxy stdio bytes to the running app-server control socket
  generate-ts           [experimental] Generate TypeScript bindings for the app server protocol
  generate-json-schema  [experimental] Generate JSON Schema for the app server protocol
  help                  Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --startup-sign-out
          Sign out using the managed auth path before loading fresh startup requirements

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --startup-oauth
          Serve startup requirements and configuration-server OAuth requests over standard input and output

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --print-startup-config
          Validate configuration and print requirements as JSON without starting the app server

      --startup-client-info <STARTUP_CLIENT_INFO>
          ClientInfo JSON used for configuration/auth request identity

      --cloud-skills-snapshot <PATH>
          Load frozen cloud skills from a JSON snapshot instead of a live skill service

      --code-mode-host <URL>
          Connect to a remote code-mode host instead of starting a local host

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --listen <URL>
          Transport endpoint URL. Supported values: `stdio://` (default), `unix://`, `unix://PATH`, `ws://IP:PORT`, `off`
          
          [default: stdio://]

      --stdio
          Use stdio as the transport (equivalent to `--listen stdio://`)

      --analytics-default-enabled
          Controls whether analytics are enabled by default.
          
          Analytics are disabled by default for app-server. Users have to explicitly opt in via the `analytics` section in the config.toml file.
          
          However, for first-party use cases like the VSCode IDE extension, we default analytics to be enabled by default by setting this flag. Users can still opt out by setting this in their
          config.toml:
          
          ```toml [analytics] enabled = false ```
          
          See https://developers.openai.com/codex/config-advanced/#metrics for more details.

      --ws-auth <MODE>
          Authentication mode for incoming WebSocket connections
          
          [possible values: capability-token, signed-bearer-token]

      --ws-token-file <PATH>
          Absolute path to the capability-token file

      --ws-token-sha256 <HEX>
          Hex-encoded SHA-256 digest of the capability token

      --ws-shared-secret-file <PATH>
          Absolute path to the shared secret file for signed JWT bearer tokens

      --ws-issuer <ISSUER>
          Expected issuer for signed JWT bearer tokens

      --ws-audience <AUDIENCE>
          Expected audience for signed JWT bearer tokens

      --ws-max-clock-skew-seconds <SECONDS>
          Maximum clock skew when validating signed JWT bearer tokens

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex app-server daemon help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1596 B · stderr 0 B

````text
Manage the local app-server daemon

Usage: codex app-server daemon [OPTIONS] <COMMAND>

Commands:
  bootstrap               Install durable local app-server management for SSH-driven use
  start                   Start the local app server daemon if it is not already running
  restart                 Restart the local app server daemon
  update                  Update the daemon package (may interrupt running work)
  enable-remote-control   Enable remote control for future starts and a currently running managed daemon
  disable-remote-control  Disable remote control for future starts and a currently running managed daemon
  stop                    Stop the local app server daemon
  version                 Print local CLI and running app-server versions as JSON
  help                    Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex remote-control help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1239 B · stderr 0 B

````text
[experimental] Manage the app-server daemon with remote control enabled

Usage: codex remote-control [OPTIONS] [COMMAND]

Commands:
  start  Start the app-server daemon with remote control enabled
  stop   Stop the app-server daemon
  pair   Create and print a short-lived manual pairing code
  help   Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --json
          Emit machine-readable JSON

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --no-daemon
          Run an embedded app-server in the foreground until Ctrl-C

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex sandbox help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1998 B · stderr 0 B

````text
Run commands within a Codex-provided sandbox

Usage: codex sandbox [OPTIONS] [COMMAND]... [COMMAND]

Commands:
  uninstall  Remove the legacy Windows sandbox's machine-wide accounts and network rules
  help       Print this message or the help of the given subcommand(s)

Arguments:
  [COMMAND]...
          Full command args to run under the Linux sandbox

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --transparent-tcp
          Route outbound TCP through the managed SOCKS proxy

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --sandbox-state-json <JSON>
          Opaque JSON value from `codex/sandbox-state` to apply directly

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --sandbox-state-readable-root <SANDBOX_STATE_READABLE_ROOT>
          Add a readable root to the supplied sandbox state. Repeat for multiple roots

      --sandbox-state-disable-network
          Disable direct network access in the supplied sandbox state

  -P, --permission-profile <NAME>
          Named permissions profile to apply from the active configuration stack

  -p, --profile <CONFIG_PROFILE>
          Layer $CODEX_HOME/<name>.config.toml on top of the base user config

  -C, --cd <DIR>
          Working directory used for profile resolution and command execution

      --include-managed-config
          Include managed requirements while resolving an explicit permissions profile

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex debug help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1054 B · stderr 0 B

````text
Debugging tools

Usage: codex debug [OPTIONS] <COMMAND>

Commands:
  models        Render the raw model catalog as JSON
  app-server    Tooling: helps debug the app server
  prompt-input  Render the model-visible prompt input list as JSON
  help          Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex debug app-server help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 936 B · stderr 0 B

````text
Tooling: helps debug the app server

Usage: codex debug app-server [OPTIONS] <COMMAND>

Commands:
  send-message-v2  
  help             Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex cloud help`

- Exit code: `0` · succeeded · duration 0.03 s · stdout 1230 B · stderr 0 B

````text
[EXPERIMENTAL] Browse tasks from Codex Cloud and apply changes locally

Usage: codex cloud [OPTIONS] [COMMAND]

Commands:
  exec    Submit a new Codex Cloud task without launching the TUI
  status  Show the status of a Codex Cloud task
  list    List Codex Cloud tasks
  apply   Apply the diff for a Codex Cloud task locally
  diff    Show the unified diff for a Codex Cloud task
  help    Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')

  -V, --version
          Print version
````

`$ codex exec-server help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 4512 B · stderr 0 B

````text
[EXPERIMENTAL] Run the standalone exec-server service

Usage: codex exec-server [OPTIONS] [COMMAND]

Commands:
  forward  Register an existing WebSocket exec-server as a remote environment
  help     Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --strict-config
          Error out when config.toml contains fields that are not recognized by this version of Codex

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

      --linux-sandbox-pid-namespace <MODE>
          Linux PID namespace: isolate (default) or inherit. Inherit allows signals to other same-UID processes; enable only when provisioning a dedicated environment
          
          [default: isolate]

      --linux-sandbox-transparent-tcp
          Route managed Linux sandbox TCP through the SOCKS proxy

      --tcp-upstream-proxy <HOST:PORT>
          Require this HTTP CONNECT proxy for raw TCP from the managed SOCKS listener

      --proxy-private-ips-via-upstream
          Allow permitted private IP destinations to use the configured upstream proxy. If no valid upstream proxy applies to the request protocol, connect directly. Loopback stays local. This flag
          does not require upstream routing
          
          [env: CODEX_EXEC_SERVER_PROXY_PRIVATE_IPS_VIA_UPSTREAM=]

      --concurrent-requests <COUNT>
          Maximum number of requests to process concurrently on each connection
          
          [default: 1]

      --listen <URL>
          Transport endpoint URL. Supported values: `ws://IP:PORT` (default), `stdio`, `stdio://`

      --ws-auth <MODE>
          Authentication mode for incoming WebSocket connections
          
          [possible values: capability-token, signed-bearer-token]

      --ws-token-file <PATH>
          Absolute path to the capability-token file

      --ws-token-sha256 <HEX>
          Hex-encoded SHA-256 digest of the capability token

      --ws-shared-secret-file <PATH>
          Absolute path to the shared secret file for signed JWT bearer tokens

      --ws-issuer <ISSUER>
          Expected issuer for signed JWT bearer tokens

      --ws-audience <AUDIENCE>
          Expected audience for signed JWT bearer tokens

      --ws-max-clock-skew-seconds <SECONDS>
          Maximum clock skew when validating signed JWT bearer tokens

      --remote <URL>
          Register this exec-server as a remote environment using the given base URL

      --remote-transport <REMOTE_TRANSPORT>
          Transport used for the remote executor connection
          
          [default: noise]
          [possible values: noise, direct]

      --environment-id <ID>
          Environment id to attach to when registering remotely

      --name <NAME>
          Human-readable environment name

      --use-agent-identity-auth
          Use Agent Identity auth from CODEX_ACCESS_TOKEN for remote registration

      --registration-bearer-stdin
          Read one registration bearer from stdin

      --executor-credential-stdin
          Read rotating executor credentials from stdin; exit when the pipe closes

      --chatgpt-token-stdin
          Read a ChatGPT access token from stdin for HTTPS registration

      --chatgpt-account-id <ID>
          ChatGPT account ID. Must match the token's account claim when present

      --aws-sigv4
          Sign Direct registration and WebSocket handshake requests with AWS SigV4

      --aws-profile <PROFILE>
          AWS profile used for SigV4 authentication

      --aws-region <REGION>
          AWS signing region. Uses the SDK region chain when omitted

      --aws-service <SERVICE>
          AWS signing service
          
          [default: execute-api]

      --exit-on-stdin-close
          Exit when the parent-owned standard-input pipe closes
          
          [env: CODEX_EXEC_SERVER_EXIT_ON_STDIN_CLOSE=]

  -h, --help
          Print help (see a summary with '-h')
````

`$ codex features help`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 1041 B · stderr 0 B

````text
Inspect feature flags

Usage: codex features [OPTIONS] <COMMAND>

Commands:
  list     List known features with their stage and effective state
  enable   Enable a feature in config.toml
  disable  Disable a feature in config.toml
  help     Print this message or the help of the given subcommand(s)

Options:
  -c, --config <key=value>
          Override a configuration value that would otherwise be loaded from `~/.codex/config.toml`. Use a dotted path (`foo.bar.baz`) to override nested values. The `value` portion is parsed as TOML.
          If it fails to parse as TOML, the raw string is used as a literal.
          
          Examples: - `-c model="o3"` - `-c 'sandbox_permissions=["disk-full-read-access"]'` - `-c shell_environment_policy.inherit=all`

      --enable <FEATURE>
          Enable a feature (repeatable). Equivalent to `-c features.<name>=true`

      --disable <FEATURE>
          Disable a feature (repeatable). Equivalent to `-c features.<name>=false`

  -h, --help
          Print help (see a summary with '-h')
````


# Pi Coding Agent — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | Pi (coding agent) |
| Vendor | Earendil Works / Mario Zechner (badlogic) |
| Executable name | `pi` |
| Installed version | `1.8.0` |
| Executable path | `/home/z/.npm-global/bin/pi` |
| Official website | https://pi.dev |
| Official documentation | https://pi.dev (documentation hub; sources in the GitHub repository) |
| Source repository | https://github.com/earendil-works/pi |
| Package / distribution channel | npm: @earendil-works/pi-coding-agent@1.8.0 (registry.npmjs.org) |
| Runtime requirement | Node.js ≥ 22.19 required |
| Identity verification | `pi --version` → `1.8.0` |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- npm (official README command, verbatim): `npm install -g --ignore-scripts @earendil-works/pi-coding-agent` — requires Node.js ≥ 22.19.
- The project was formerly distributed as `@mariozechner/pi` / hosted at `badlogic/pi-mono`; the current canonical package and repository are `@earendil-works/pi-coding-agent` and `earendil-works/pi`.

### Method used in this environment
```bash
npm install -g --ignore-scripts @earendil-works/pi-coding-agent
```
- Source: official npm registry, package `@earendil-works/pi-coding-agent` (publisher: Earendil Works).
- Package manager: npm 11.21.3, user prefix `/home/z/.npm-global`.
- Result: version 1.8.0; `pi --version` and the complete help extraction succeeded.

### Dependencies and PATH
- Node.js 24.23.0 present (satisfies ≥ 22.19); `/home/z/.npm-global/bin` already on `PATH`.

### Caveats
- `--ignore-scripts` is part of the upstream README install command and was kept verbatim.
- Pi has no `help` subcommand: bare `pi help` is treated as a prompt argument and exits 1 (captured). Help probing therefore used `--help`/`-h` exclusively.
- The root `--help` output writes to **both** stdout and stderr (stderr carries a short credential/redaction warning); both streams are preserved verbatim in the transcript.
- Model/API use requires provider credentials (`pi auth login`); authentication was **not** performed.

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.npm-global/bin/pi` |
| Resolved target | /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js (Node.js bundle) |
| Installed version | `1.8.0` |
| Package | npm: @earendil-works/pi-coding-agent@1.8.0 (registry.npmjs.org) |
| Help transcript | 24 invocations (21 succeeded, 3 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

- **Default mode — interactive TUI.** Root help line: `pi - AI coding assistant with read, bash, edit, write tools`; usage line: `pi [options] [--] [@files...] [messages...]`. Zero or more positional prompt messages are accepted; `pi "List all .ts files in src/"` starts an interactive session with an initial prompt (root help example).
- **Non-interactive one-shot:** `--print, -p` — "Non-interactive mode: process prompt and exit" (captured). Root help example: `pi -p "List all .ts files in src/"`.
- **Single prompt / multiple messages:** positional arguments are messages; `@files` attach files to the first prompt (`pi @prompt.md @image.png "What color is the sky?"` — captured example). `--` ends option parsing so a prompt may begin with a dash (`pi -p -- "- Summarize these points"` — captured example). Piped stdin is prepended to the first prompt **[docs]** (`docs/cli.md`).
- **Working directory:** pi has no `--workdir`-style flag in its help; it works in the current directory, which controls project configuration, resource discovery and session grouping **[docs]**. Session lookup/continue is scoped "for the current directory" (captured help).
- **Session resume/continue (all captured):** `--continue, -c` (most recent session for the current directory), `--resume, -r` (pick a session), `--session <path|id>`, `--session-id <id>` (use/create the current directory's session with that ID), `--fork <path|id>` (fork into the current directory), `--session-dir <dir>` (storage/lookup directory override), `--no-session` (ephemeral), `--name, -n <name>` (display name). Constraint that `--fork` cannot be combined with `--session`, `--continue`, `--resume`, `--no-session` **[docs]** (`docs/cli.md`).
- **Output handling:** `--mode <mode>` — "Output mode: text (default), json, or rpc" (captured). Print mode writes the final assistant text to stdout; json mode writes JSONL events; rpc is a bidirectional JSONL protocol **[docs]** (`docs/cli.md`, `docs/json.md`, `docs/rpc.md`). `--export <file> [output]` exports a session file to HTML and exits (captured; destination derived when `output` is omitted **[docs]**).

## 5. Global options

All root options, verbatim from captured `pi --help` (11,191 B stdout). Default = Unknown unless the help text states it.

| Option | Arguments | Description (help wording) | Default | Notes |
|---|---|---|---|---|
| `--provider <name>` | yes | Provider to search for `--model` (requires `--model`) | Unknown | — |
| `--model <pattern>` | yes | Model pattern or ID (supports `"provider/id"` and optional `:<thinking>`) | Unknown | Also accepts a `:<thinking>` suffix, e.g. `sonnet:high` (captured example) |
| `--api-key <key>` | yes | API key (defaults to env vars) | env vars | Non-persistent **[docs]** |
| `--system-prompt <text>` | yes | System prompt (default: coding assistant prompt) | coding assistant prompt | Also accepts a file path **[docs]** |
| `--append-system-prompt <text>` | yes | Append text or file contents to the system prompt (can be used multiple times) | Unknown | Repeatable |
| `--mode <mode>` | yes | Output mode: text (default), json, or rpc | `text` | `text` does not force one-shot when stdin/stdout are TTYs **[docs]** |
| `--print, -p` | no | Non-interactive mode: process prompt and exit | — | — |
| `--continue, -c` | no | Continue the most recent session for the current directory | — | — |
| `--resume, -r` | no | Pick a session to resume | — | Opens picker; Tab includes other directories **[docs]** |
| `--session <path\|id>` | yes | Open a session by file path or full/partial ID | Unknown | — |
| `--session-id <id>` | yes | Use the current directory's existing session with the ID, creating it otherwise | Unknown | — |
| `--fork <path\|id>` | yes | Fork a session by file path or full/partial ID into the current directory | Unknown | — |
| `--session-dir <dir>` | yes | Directory for session storage and lookup (overrides `PI_CODING_AGENT_SESSION_DIR` and the `sessionDir` setting) | Unknown | — |
| `--agent-dir <dir>` | yes | Config directory for settings, auth, and resources (overrides `PI_CODING_AGENT_DIR`) | `~/.pi/agent` **[docs]** | Help states only that it overrides the env var |
| `--no-session` | no | Don't save session (ephemeral) | — | — |
| `--name, -n <name>` | yes | Set session display name | Unknown | — |
| `--models <patterns>` | yes | Comma-separated model patterns for Ctrl+P cycling. Supports globs (`anthropic/*`, `*sonnet*`) and fuzzy matching | Unknown | — |
| `--no-tools, -nt` | no | Disable all tools by default (built-in and extension) | — | — |
| `--no-builtin-tools, -nbt` | no | Disable built-in tools by default but keep extension/custom tools enabled | — | — |
| `--tools, -t <tools>` | yes | Comma-separated allowlist of tool names or patterns (`*`) to enable. Keeps MCP tools unless an entry starts with `mcp__`. Only `+name`/`-name` entries add to or remove from the defaults | read, bash, edit, write **[docs]** | Captured example: `pi --tools read,grep,find,ls -p "Review the code in src/"` |
| `--exclude-tools, -xt <tools>` | yes | Comma-separated denylist of tool names or patterns (`*`) to disable. Applies to all tools, MCP tools included | Unknown | Captured example: `pi --exclude-tools ask_question` |
| `--thinking <level>` | yes | Set thinking level: off, minimal, low, medium, high, xhigh, max | Unknown | — |
| `--extension, -e <path>` | yes | Load an extension file or `builtin:<name>` (can be used multiple times) | Unknown | Repeatable |
| `--no-extensions, -ne` | no | Disable extension discovery and built-in extensions (explicit `-e` paths still work) | — | — |
| `--no-mcp` | no | Disable built-in MCP support: no servers connect and no MCP tools | — | — |
| `--skill <path>` | yes | Load a skill file or directory (can be used multiple times) | Unknown | Repeatable |
| `--no-skills, -ns` | no | Disable skills discovery and loading | — | — |
| `--prompt-template <path>` | yes | Load a prompt template file or directory (can be used multiple times) | Unknown | Repeatable |
| `--no-prompt-templates, -np` | no | Disable prompt template discovery and loading | — | — |
| `--theme <path>` | yes | Load a theme file or directory (can be used multiple times) | Unknown | Repeatable |
| `--use-theme <name[/name]>` | yes | Set the initial interactive theme for this run | Unknown | — |
| `--no-themes` | no | Disable theme discovery and loading | — | — |
| `--no-context-files, -nc` | no | Disable AGENTS.md and CLAUDE.md discovery and loading | — | — |
| `--export <file> [output]` | 1–2 | Export session file to HTML and exit | output derived **[docs]** | Captured example: `pi --export ~/.pi/agent/sessions/--path--/session.jsonl` |
| `--list-models [search]` | optional | List available models (with optional fuzzy search) | — | — |
| `--verbose` | no | Force verbose startup (overrides `quietStartup` setting) | — | — |
| `--tui-mode <mode>` | yes | TUI mode: fullscreen (default) or regular | `fullscreen` | — |
| `--approve, -a` | no | Trust project-local files for this run | — | — |
| `--no-approve, -na` | no | Ignore project-local files for this run | — | — |
| `--offline` | no | Disable startup network operations (same as `PI_OFFLINE=1`) | — | — |
| `--` | no | End option parsing; treat remaining arguments as messages/files | — | — |
| `--help, -h` | no | Show this help | — | Verified: `pi --help` and `pi -h` both exit 0 |
| `--version, -v` | no | Show version number | — | Verified: prints `1.8.0` |

Last help line: "Extensions can register additional flags (e.g., `--plan` from plan-mode extension)." — `--plan` itself is not a built-in option; it appears only if that extension is loaded (not captured).

## 6. Complete command hierarchy

```
pi (root) — AI coding assistant with read, bash, edit, write tools
├── pi install <source>        Install extension source and add to settings
├── pi remove <source>         Remove extension source from settings
│   └── pi uninstall <source>  Alias for remove
├── pi update [source|self|pi] Update pi, extensions, or model catalogs
├── pi list                    List installed extensions from settings
├── pi config [-l]             Open TUI to enable/disable package resources (Tab switches scope)
├── pi auth <command>          Log in or out, print credentials, or check provider readiness
│   ├── pi auth login <provider>
│   ├── pi auth logout <provider>
│   ├── pi auth print-api-key
│   ├── pi auth print-bearer-token
│   └── pi auth check
└── pi mcp <command>           Manage MCP servers
    ├── pi mcp add <server>
    ├── pi mcp remove <server>
    ├── pi mcp list
    ├── pi mcp login <server>
    └── pi mcp logout <server>
```

No other subcommands exist in the captured v1.8.0 root help. RPC/ACP-style automation is provided by root flags (`--mode rpc`, `--mode json`), not subcommands. No `help` subcommand exists (see Limitations).

## 7. Detailed command reference

### pi (root)

- **Purpose:** AI coding assistant with read, bash, edit, write tools; interactive TUI by default, one-shot with `-p`.
- **Usage:** `pi [options] [--] [@files...] [messages...]`.
- **Options:** full table under *Global options* above.
- **Children:** `install`, `remove` (alias `uninstall`), `update`, `list`, `config`, `auth`, `mcp`.
- **Notes:** root help also documents 40+ environment variables (provider API keys plus `PI_CODING_AGENT_DIR`, `PI_CODING_AGENT_SESSION_DIR`, `PI_PACKAGE_DIR`, `PI_OFFLINE`, `PI_SELF_UPDATE_COMMAND`, `PI_SHARE_VIEWER_URL` with default `https://pi.dev/session/`) and built-in tool names (`read`, `bash`, `powershell`, `edit`, `write`, `grep`, `find`, `ls` — grep/find/ls "read-only, off by default").

### pi install

- **Usage:** `pi install <source> [-l] [--approve|--no-approve]`
- **Purpose:** Install a package and add it to settings.
- **Options:** `-l, --local` (Install project-locally, `.pi/settings.json`); `-a, --approve` (Trust project-local files for this command); `-na, --no-approve` (Ignore project-local files for this command).
- **Examples (captured):** `pi install npm:@foo/bar`, `pi install git:github.com/user/repo`, `pi install git:git@github.com:user/repo`, `pi install https://github.com/user/repo`, `pi install ssh://git@github.com/user/repo`, `pi install ./local/path`.
- **Children:** none.

### pi remove

- **Usage:** `pi remove <source> [-l] [--approve|--no-approve]`
- **Purpose:** Remove a package and its source from settings. Alias: `pi uninstall <source> [-l]` (stated in the captured help).
- **Options:** `-l, --local` (Remove from project settings `.pi/settings.json`); `-a, --approve`; `-na, --no-approve`.
- **Children:** none.

### pi uninstall

- **Usage / behavior:** identical captured output to `pi remove --help` ("Alias: pi uninstall <source> [-l]"). It is an alias, not a separate command path.

### pi update

- **Usage:** `pi update [source|self|pi] [--self|--extensions|--models|--all] [--extension <source>] [--approve|--no-approve] [--force]`
- **Purpose:** Update pi, installed packages, or model catalogs.
- **Options:** `--self` (Update pi only — default when no target is given); `--extensions` (Update installed packages only); `--models` (Refresh model catalogs only); `--all` (Update pi and installed packages); `--extension <source>` (Update one package only); `-a, --approve`; `-na, --no-approve`; `--force` (Reinstall pi even if the current version is latest).
- **Short forms (captured):** `pi update` = pi only; `pi update <source>` = one package; `pi update pi` = pi only ("self works as alias to pi").
- **Children:** none.

### pi list

- **Usage:** `pi list [--approve|--no-approve]`
- **Purpose:** List installed packages from user and project settings.
- **Options:** `-a, --approve`; `-na, --no-approve`.
- **Children:** none.

### pi config

- **Usage:** `pi config [-l] [--approve|--no-approve]`
- **Purpose:** Open the resource configuration TUI to enable or disable package resources. Without `-l`, starts in global settings (`~/.pi/agent/settings.json`). Press Tab in the TUI to switch between global and project-local modes.
- **Options:** `-l, --local` (Edit project overrides `.pi/settings.json`); `-a, --approve` (Trust project-local files for this command with `-l`); `-na, --no-approve`.
- **Children:** none.

### pi auth

- **Usage (captured):**
  - `pi auth login <provider> [--api-key] [--no-browser]`
  - `pi auth logout <provider>`
  - `pi auth print-api-key [--provider <provider>] [--model <model>]`
  - `pi auth print-bearer-token [--provider <provider>] [--model <model>] [--min-expiry <duration>]`
  - `pi auth check [--provider <provider>] [--model <model>] [--json] [--credentials] [--no-refresh]`
- **Purpose:** Log in to and out of model providers, print their credentials for external clients, or check that they are ready. Credentials stored in `~/.pi/agent/auth.json`.
- **Options:** `--provider <provider>` / `--model <model>` (resolve credentials; "at least one is required" for print-api-key, print-bearer-token, and check); `--api-key` (save an API key instead of browser sign-in — login); `--no-browser` (do not open a browser; another sign-in method e.g. device code — login); `--min-expiry <duration>` (minimum remaining token lifetime, e.g. `30m` or `1h` — print-bearer-token); `--json` (check result as JSON); `--credentials` (emit the credential from check, or include it in JSON output); `--no-refresh` (do not refresh expired OAuth credentials during check).
- **Children:** login, logout, print-api-key, print-bearer-token, check (documented only inside `pi auth --help`).

### pi auth login

- **Purpose:** "Sign in with an account in the browser, or save an API key, then exit."
- **Arguments:** `<provider>`. **Options:** `--api-key`, `--no-browser`.
- **Status:** no dedicated `--help` output; `pi auth login --help` reprints the `pi auth` parent help (captured).

### pi auth logout

- **Purpose:** "Remove the stored credentials; environment variables and models.json stay."
- **Arguments:** `<provider>`. **Status:** no dedicated help (parent help only).

### pi auth print-api-key

- **Purpose:** "Print the resolved API key."
- **Options:** `--provider`, `--model` (at least one required). **Status:** no dedicated help (parent help only). Writes a secret to stdout.

### pi auth print-bearer-token

- **Purpose:** "Print a resolved OAuth bearer token (refreshes if expired)."
- **Options:** `--provider`, `--model`, `--min-expiry <duration>`. **Status:** no dedicated help (parent help only). Writes a secret to stdout.

### pi auth check

- **Purpose:** "Print ready, not_ready, or invalid; exit with 0, 1, or 2."
- **Options:** `--provider`, `--model`, `--json` (Print the check result as JSON), `--credentials` (Emit the credential from check, or include it in JSON output), `--no-refresh` (Do not refresh expired OAuth credentials during check).
- **Status:** no dedicated help (parent help only).

### pi mcp

- **Usage (captured):**
  - `pi mcp add <server> [options] -- <command> [args...]`
  - `pi mcp add <server> [options] --url <url>`
  - `pi mcp remove <server> [-l]`
  - `pi mcp list [--json]`
  - `pi mcp login <server> [-l] [--timeout <seconds>]`
  - `pi mcp logout <server> [-l]`
- **Purpose:** Configure and check MCP servers and sign in to OAuth servers without starting a session. Reads `~/.pi/agent/mcp.json` and, in trusted projects, `.pi/mcp.json`.
- **Options (shared):** `-l, --local` (use `.pi/mcp.json` in the current project instead of the global file).
- **Options for add:** `--url <url>` (Streamable HTTP server URL, instead of a command); `--env <KEY=VALUE>` (repeatable); `--cwd <dir>`; `--header <KEY=VALUE>` (repeatable); `--bearer-token-env-var <NAME>` (send `Authorization: Bearer ${NAME}`); `--oauth-client-id <id>`; `--oauth-client-secret <secret>` (may be `${NAME}` or `!command`); `--oauth-callback-port <port>`; `--oauth-client-name <name>`; `--oauth-client-registration <mode>` (auto (default), cimd, or dcr); `--exposure <mode>` (codemode (default), deferred, direct, or hidden); `--description <text>`.
- **Other options:** `--json` (print the list as JSON); `--timeout <seconds>` (time limit for the whole sign-in; default: 300).
- **Children:** add, remove, list, login, logout (documented only inside `pi mcp --help`).

### pi mcp add

- **Purpose:** "Add or replace a server in mcp.json" (does not connect; run `pi mcp list` to check **[docs]**, `docs/cli.md`).
- **Arguments:** `<server>`, then `-- <command> [args...]` for stdio, or `--url <url>` for HTTP.
- **Status:** no dedicated help (parent `pi mcp --help` documents all options).

### pi mcp remove

- **Purpose:** "Remove a server from mcp.json." **Status:** no dedicated help. Stored OAuth credentials are kept **[docs]**.

### pi mcp list

- **Purpose:** "Show state, tools, and errors (exits 1 on failure)." **Options:** `--json`. **Status:** no dedicated help.

### pi mcp login

- **Purpose:** "Sign in through the browser." **Options:** `-l`, `--timeout <seconds>` (default 300). **Status:** no dedicated help.

### pi mcp logout

- **Purpose:** "Delete the stored OAuth credentials." **Options:** `-l`. **Status:** no dedicated help.

## 8. Model and reasoning options

All of the following are **help-extracted** (captured root help):

- `--provider <name>` — restricts `--model` lookup to one provider; "requires --model".
- `--model <pattern>` — pattern or ID; supports `provider/id` and optional `:<thinking>` suffix (e.g. `--model sonnet:high`).
- `--models <patterns>` — comma-separated patterns for Ctrl+P cycling; globs and fuzzy matching; supports `:<thinking>` suffixes per entry (captured example: `pi --models sonnet:high,haiku:low`).
- `--thinking <level>` — off, minimal, low, medium, high, xhigh, max.
- `--api-key <key>` — API key overriding env vars.
- `--list-models [search]` — list available models (optional fuzzy search), then exit.
- Provider credentials are configured via `pi auth` subcommands or the ~40 provider API-key environment variables listed in the root help (e.g. `ANTHROPIC_API_KEY`, `OPENAI_API_KEY`, `GEMINI_API_KEY`, `MISTRAL_API_KEY`, …).

Default model: **not stated in help** (Unknown). Default thinking level: **not stated in help**. Model-catalog files and per-provider details: **[docs]** `docs/models.md`, `docs/providers.md`, `docs/models-configuration.md`, `docs/custom-provider.md`, `docs/virtual-models.md`.

## 9. Permission and sandbox options

Help-extracted flags:

- `--approve, -a` — "Trust project-local files for this run"; also `-a/-na` on `install`, `remove`/`uninstall`, `update`, `list`, `config` (project-local trust per command). Trust gates project-local configuration/resources **[docs]** (`docs/security.md`).
- `--no-approve, -na` — "Ignore project-local files for this run".
- Tool selection (quote, captured): `--no-tools, -nt` "Disable all tools by default (built-in and extension)"; `--no-builtin-tools, -nbt` "Disable built-in tools by default but keep extension/custom tools enabled"; `--tools, -t` allowlist; `--exclude-tools, -xt` denylist ("Applies to all tools, MCP tools included"); `--no-mcp` "Disable built-in MCP support: no servers connect and no MCP tools".
- **Read-only pattern (captured example):** `pi --tools read,grep,find,ls -p "Review the code in src/"` — "Read-only mode (no file modifications possible)".
- **Dangerous / unsafe:** there is no single "yolo" flag in the captured help; the closest broad trust grants are `--approve` (trusts all project-local files for this run — **unsafe** on untrusted repositories because loaded project extensions/skills/config can run code) and wide `--tools` allowlists that include `bash`/`write` (they let the agent execute commands and overwrite files). Help does not state what these flags do *not* guarantee; **[docs]** `docs/security.md` covers trust and sandboxing limits (`docs/containerization.md`).
- No sandbox flags exist in the captured help. **[docs]** `docs/containerization.md` describes running pi inside containers; no CLI sandbox flag is exposed in v1.8.0 help.
- For unattended runs, restrict tools (read-only `--tools` set, `--exclude-tools`, `--no-mcp`, `--offline`) rather than broad trust; do not pair `-p` automation with wide trust grants on untrusted input.

## 10. Automation and structured output

Help-extracted:

- `--mode json` — JSONL events on stdout for one invocation; **[docs]** `docs/json.md` (session header + events; stdout reserved for protocol records).
- `--mode rpc` — long-lived subprocess controlled by JSONL commands on stdin, responses/events on stdout; **[docs]** `docs/rpc.md`, `docs/rpc-commands.md`, `docs/rpc-extension-ui.md`. RPC mode rejects `@file` arguments **[docs]**.
- `--print, -p` — one-shot text output.
- `--export <file> [output]` — session file → HTML and exit.
- `pi auth check --json` (and `--credentials`) — structured provider-readiness result; exit 0/1/2 for ready/not_ready/invalid (captured).
- `pi mcp list --json` — machine-readable MCP server list; exits 1 on failure (captured).
- Sessions: `--session-dir`, `--session-id`, `--fork`, `--no-session`, `--name`; env `PI_CODING_AGENT_SESSION_DIR`; session files are JSONL (captured example path `~/.pi/agent/sessions/--path--/session.jsonl`; format **[docs]** `docs/session-format.md`).
- Extensions/packages: `--extension/-e`, `--no-extensions`, `pi install/remove/update/list/config`; packages can register flags **[docs]** `docs/extensions.md`, `docs/packages.md`.
- SDK: **[docs]** `docs/sdk.md` (TypeScript in-process SDK — not a CLI surface).
- **Not found in help:** hook system (pi has none; extensions serve that role **[docs]**), sandbox flags, `--output-format`-style flags beyond `--mode`.
- Exit codes documented in help: `pi auth check` → 0/1/2; `pi mcp list` → 1 on failure. Other exit codes: not documented in help (needs-testing).

## 11. Limitations and unknowns

- **Confirmed by help:** the full command set is install/remove/uninstall/update/list/config/auth/mcp plus root flags; auth and mcp subcommands have no dedicated help pages — `pi auth <sub> --help` and `pi mcp <sub> --help` re-print the parent help verbatim (1680 B and 1980 B respectively, captured).
- **No `help` subcommand:** `pi help`, `pi help auth`, and `pi help mcp add` all exit 1; stderr shows the startup credential warning ("No API key found for the selected model. Use /login …"), i.e. pi treats `help …` as a prompt, not a help request. Use `--help`/`-h` flags only.
- **Quirk — dual-stream root help:** `pi --help` and `pi -h` write 11,191 B to stdout **and 266 B to stderr**; stderr is a warning ("Warning: No models available. Use /login to log into a provider via OAuth or API key. See: …docs/providers.md …docs/models.md") emitted because the capture environment has no configured credentials, not help text.
- **Note on the earlier "mangled usage" suspicion:** byte-level inspection of the transcript confirms the captured usage line is intact (`[messages...]`); a display-side sanitizer had eaten the literal `[m` sequence during review. No quirk in pi itself.
- **not-found-in-help:** default model; default thinking level; exit codes other than `auth check` 0/1/2 and `mcp list` 1; any `--sandbox`/hook flag; subcommands `rpc`, `acp`, `ssh`, `exec`, `sessions` mentioned in the task brief do **not** exist as subcommands in v1.8.0 help (rpc is a `--mode` value).
- **needs-testing:** actual behavior of `--mode json`/`--mode rpc` streams, `--export` output naming, and `--session-id` creation were not executed (only help captured).
- **unknown:** whether extension-registered flags appear in `--help` of a configured install (help says they can register flags; capture environment had none loaded).
- **[docs]-only items used above:** `docs/cli.md` (stdin piping, fork/session constraints, `--agent-dir` default `~/.pi/agent`, derived `--export` destination), `docs/json.md`, `docs/rpc.md`, `docs/session-format.md`, `docs/security.md`, `docs/containerization.md`, `docs/sdk.md`.

## 12. Command coverage checklist

| Command | Help invocation(s) attempted | Status | Notes |
|---|---|---|---|
| `pi` (root) | `pi --help`; `pi -h` | help-extracted | 11,191 B stdout + 266 B stderr warning |
| `pi --version` | `pi --version` | help-extracted (version) | prints `1.8.0` |
| `pi install` | `pi install --help` | help-extracted | — |
| `pi remove` | `pi remove --help` | help-extracted | — |
| `pi uninstall` | `pi uninstall --help` | help-extracted (alternative mechanism) | prints the `remove` help (alias) |
| `pi update` | `pi update --help` | help-extracted | — |
| `pi list` | `pi list --help` | help-extracted | — |
| `pi config` | `pi config --help` | help-extracted | — |
| `pi auth` | `pi auth --help` | help-extracted | — |
| `pi auth login` | `pi auth login --help` | no separate help available | reprints `pi auth --help` (1680 B) |
| `pi auth logout` | `pi auth logout --help` | no separate help available | same parent output |
| `pi auth print-api-key` | `pi auth print-api-key --help` | no separate help available | same parent output |
| `pi auth print-bearer-token` | `pi auth print-bearer-token --help` | no separate help available | same parent output |
| `pi auth check` | `pi auth check --help` | no separate help available | same parent output |
| `pi mcp` | `pi mcp --help` | help-extracted | — |
| `pi mcp add` | `pi mcp add --help` | no separate help available | reprints `pi mcp --help` (1980 B) |
| `pi mcp remove` | `pi mcp remove --help` | no separate help available | same parent output |
| `pi mcp list` | `pi mcp list --help` | no separate help available | same parent output |
| `pi mcp login` | `pi mcp login --help` | no separate help available | same parent output |
| `pi mcp logout` | `pi mcp logout --help` | no separate help available | same parent output |
| `pi help` (subcommand probe) | `pi help`; `pi help auth`; `pi help mcp add` | help failed | exit 1 — no `help` subcommand; treated as a prompt |

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **24** (21 succeeded, 3 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ pi --version`

- Exit code: `0` · succeeded · duration 0.32 s · stdout 6 B · stderr 0 B

````text
1.8.0
````

`$ pi --help`

- Exit code: `0` · succeeded · duration 0.43 s · stdout 11191 B · stderr 266 B

````text
pi - AI coding assistant with read, bash, edit, write tools

Usage:
  pi [options] [--] [@files...] [messages...]

Commands:
  pi install <source> [-l]     Install extension source and add to settings
  pi remove <source> [-l]      Remove extension source from settings
  pi uninstall <source> [-l]   Alias for remove
  pi update [source|self|pi]   Update pi, extensions, or model catalogs
  pi list                      List installed extensions from settings
  pi config [-l]               Open TUI to enable/disable package resources (Tab switches scope)
  pi auth <command>            Log in or out, print credentials, or check provider readiness
  pi mcp <command>             Manage MCP servers
  pi <command> --help          Show help for install/remove/uninstall/update/list/config/auth/mcp

Options:
  --provider <name>              Provider to search for --model (requires --model)
  --model <pattern>              Model pattern or ID (supports "provider/id" and optional ":<thinking>")
  --api-key <key>                API key (defaults to env vars)
  --system-prompt <text>         System prompt (default: coding assistant prompt)
  --append-system-prompt <text>  Append text or file contents to the system prompt (can be used multiple times)
  --mode <mode>                  Output mode: text (default), json, or rpc
  --print, -p                    Non-interactive mode: process prompt and exit
  --continue, -c                 Continue the most recent session for the current directory
  --resume, -r                   Pick a session to resume
  --session <path|id>            Open a session by file path or full/partial ID
  --session-id <id>              Use the current directory's existing session with the ID, creating it otherwise
  --fork <path|id>               Fork a session by file path or full/partial ID into the current directory
  --session-dir <dir>            Directory for session storage and lookup (overrides PI_CODING_AGENT_SESSION_DIR and the sessionDir setting)
  --agent-dir <dir>              Config directory for settings, auth, and resources (overrides PI_CODING_AGENT_DIR)
  --no-session                   Don't save session (ephemeral)
  --name, -n <name>              Set session display name
  --models <patterns>            Comma-separated model patterns for Ctrl+P cycling
                                 Supports globs (anthropic/*, *sonnet*) and fuzzy matching
  --no-tools, -nt                Disable all tools by default (built-in and extension)
  --no-builtin-tools, -nbt       Disable built-in tools by default but keep extension/custom tools enabled
  --tools, -t <tools>            Comma-separated allowlist of tool names or patterns (*) to enable
                                 Keeps MCP tools unless an entry starts with mcp__
                                 Only +name/-name entries add to or remove from the defaults
  --exclude-tools, -xt <tools>   Comma-separated denylist of tool names or patterns (*) to disable
                                 Applies to all tools, MCP tools included
  --thinking <level>             Set thinking level: off, minimal, low, medium, high, xhigh, max
  --extension, -e <path>         Load an extension file or builtin:<name> (can be used multiple times)
  --no-extensions, -ne           Disable extension discovery and built-in extensions (explicit -e paths still work)
  --no-mcp                       Disable built-in MCP support: no servers connect and no MCP tools
  --skill <path>                 Load a skill file or directory (can be used multiple times)
  --no-skills, -ns               Disable skills discovery and loading
  --prompt-template <path>       Load a prompt template file or directory (can be used multiple times)
  --no-prompt-templates, -np     Disable prompt template discovery and loading
  --theme <path>                 Load a theme file or directory (can be used multiple times)
  --use-theme <name[/name]>      Set the initial interactive theme for this run
  --no-themes                    Disable theme discovery and loading
  --no-context-files, -nc        Disable AGENTS.md and CLAUDE.md discovery and loading
  --export <file> [output]       Export session file to HTML and exit
  --list-models [search]         List available models (with optional fuzzy search)
  --verbose                      Force verbose startup (overrides quietStartup setting)
  --tui-mode <mode>              TUI mode: fullscreen (default) or regular
  --approve, -a                  Trust project-local files for this run
  --no-approve, -na              Ignore project-local files for this run
  --offline                      Disable startup network operations (same as PI_OFFLINE=1)
  --                             End option parsing; treat remaining arguments as messages/files
  --help, -h                     Show this help
  --version, -v                  Show version number

Extensions can register additional flags (e.g., --plan from plan-mode extension).

Examples:
  # Print a provider API key for an external client
  pi auth print-api-key --provider openai

  # Print an OAuth bearer token for an external client (refreshes if expired)
  pi auth print-bearer-token --provider openai-codex

  # Interactive mode
  pi

  # Interactive mode with initial prompt
  pi "List all .ts files in src/"

  # Include files in initial message
  pi @prompt.md @image.png "What color is the sky?"

  # Non-interactive mode (process and exit)
  pi -p "List all .ts files in src/"

  # Prompt beginning with a dash
  pi -p -- "- Summarize these points"

  # Multiple messages (interactive)
  pi "Read package.json" "What dependencies do we have?"

  # Continue previous session
  pi --continue "What did we discuss?"

  # Start a named session
  pi --name "Refactor auth module"

  # Use different model
  pi --provider openai --model gpt-4o-mini "Help me refactor this code"

  # Use model with provider prefix (no --provider needed)
  pi --model openai/gpt-4o "Help me refactor this code"

  # Use model with thinking level shorthand
  pi --model sonnet:high "Solve this complex problem"

  # Limit model cycling to specific models
  pi --models claude-sonnet,claude-haiku,gpt-4o

  # Limit to a specific provider with glob pattern
  pi --models "github-copilot/*"

  # Cycle models with fixed thinking levels
  pi --models sonnet:high,haiku:low

  # Start with a specific thinking level
  pi --thinking high "Solve this complex problem"

  # Read-only mode (no file modifications possible)
  pi --tools read,grep,find,ls -p "Review the code in src/"

  # Add codemode to the default tools
  pi --tools +codemode

  # Codemode with only the tools of one MCP server
  pi --tools read,bash,codemode,'mcp__radius__*'

  # Disable one tool while keeping the rest available
  pi --exclude-tools ask_question

  # Export a session file to HTML
  pi --export ~/.pi/agent/sessions/--path--/session.jsonl
  pi --export session.jsonl output.html

Environment Variables:
  ANTHROPIC_AUTH_TOKEN             - Anthropic bearer auth token
  ANTHROPIC_API_KEY                - Anthropic Claude API key
  ANTHROPIC_OAUTH_TOKEN            - Anthropic OAuth token (alternative to API key)
  ANT_LING_API_KEY                 - Ant Ling API key
  OPENAI_API_KEY                   - OpenAI GPT API key
  AZURE_OPENAI_API_KEY             - Azure OpenAI API key
  AZURE_OPENAI_BASE_URL            - Azure OpenAI/Cognitive Services base URL (e.g. https://{resource}.openai.azure.com)
  AZURE_OPENAI_RESOURCE_NAME       - Azure OpenAI resource name (alternative to base URL)
  AZURE_OPENAI_API_VERSION         - Azure OpenAI API version (default: v1)
  AZURE_OPENAI_DEPLOYMENT_NAME_MAP - Azure OpenAI model=deployment map (comma-separated)
  DEEPSEEK_API_KEY                 - DeepSeek API key
  NVIDIA_API_KEY                   - NVIDIA NIM API key
  GEMINI_API_KEY                   - Google Gemini API key
  GROQ_API_KEY                     - Groq API key
  CEREBRAS_API_KEY                 - Cerebras API key
  XAI_API_KEY                      - xAI Grok API key
  FIREWORKS_API_KEY                - Fireworks API key
  TOGETHER_API_KEY                 - Together AI API key
  BASETEN_API_KEY                  - Baseten API key
  OPENROUTER_API_KEY               - OpenRouter API key
  AI_GATEWAY_API_KEY               - Vercel AI Gateway API key
  ZAI_API_KEY                      - ZAI Coding Plan API key (Global)
  ZAI_CODING_CN_API_KEY            - ZAI Coding Plan API key (China)
  MISTRAL_API_KEY                  - Mistral API key
  MINIMAX_API_KEY                  - MiniMax API key
  MOONSHOT_API_KEY                 - Moonshot AI API key
  OPENCODE_API_KEY                 - OpenCode Zen/OpenCode Go API key
  KIMI_API_KEY                     - Kimi For Coding API key
  META_API_KEY                     - Meta Model API key
  CLOUDFLARE_API_KEY               - Cloudflare API token (Workers AI and AI Gateway)
  CLOUDFLARE_ACCOUNT_ID            - Cloudflare account id (required for both)
  CLOUDFLARE_GATEWAY_ID            - Cloudflare AI Gateway slug (required for AI Gateway)
  QWEN_TOKEN_PLAN_TEAM_API_KEY     - Qwen Token Plan Team API key (international region)
  QWEN_TOKEN_PLAN_TEAM_CN_API_KEY  - Qwen Token Plan Team API key (China region)
  QWEN_TOKEN_PLAN_INDIVIDUAL_API_KEY - Qwen Token Plan Individual API key (international region)
  QWEN_TOKEN_PLAN_INDIVIDUAL_CN_API_KEY - Qwen Token Plan Individual API key (China region)
  XIAOMI_API_KEY                   - Xiaomi MiMo API key (api.xiaomimimo.com billing)
  XIAOMI_TOKEN_PLAN_CN_API_KEY     - Xiaomi MiMo Token Plan API key (China region)
  XIAOMI_TOKEN_PLAN_AMS_API_KEY    - Xiaomi MiMo Token Plan API key (Amsterdam region)
  XIAOMI_TOKEN_PLAN_SGP_API_KEY    - Xiaomi MiMo Token Plan API key (Singapore region)
  AWS_PROFILE                      - AWS profile for Amazon Bedrock
  AWS_ACCESS_KEY_ID                - AWS access key for Amazon Bedrock
  AWS_SECRET_ACCESS_KEY            - AWS secret key for Amazon Bedrock
  AWS_BEARER_TOKEN_BEDROCK         - Bedrock API key (bearer token)
  AWS_REGION                       - AWS region for Amazon Bedrock (e.g., us-east-1)
  PI_CODING_AGENT_DIR              - Config directory (default: ~/.pi/agent, overridden by --agent-dir)
  PI_CODING_AGENT_SESSION_DIR      - Session storage directory (overridden by --session-dir)
  PI_PACKAGE_DIR                   - Override package directory (for Nix/Guix store paths)
  PI_OFFLINE                       - Disable startup network operations when set to 1/true/yes
  PI_SELF_UPDATE_COMMAND           - Command pi update runs to update pi itself ({packageName}, {version}, {installSpec})
  PI_SHARE_VIEWER_URL              - Base URL for /share command (default: https://pi.dev/session/)

Built-in Tool Names:
  read       - Read file contents
  bash       - Execute bash commands
  powershell - Execute PowerShell commands on Windows
  edit       - Edit files with find/replace
  write      - Write files (creates/overwrites)
  grep       - Search file contents (read-only, off by default)
  find       - Find files by glob pattern (read-only, off by default)
  ls         - List directory contents (read-only, off by default)
````

````text
Warning: No models available. Use /login to log into a provider via OAuth or API key. See:
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/providers.md
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/models.md
````

`$ pi install --help`

- Exit code: `0` · succeeded · duration 0.33 s · stdout 533 B · stderr 0 B

````text
Usage:
  pi install <source> [-l] [--approve|--no-approve]

Install a package and add it to settings.

Options:
  -l, --local       Install project-locally (.pi/settings.json)
  -a, --approve     Trust project-local files for this command
  -na, --no-approve Ignore project-local files for this command

Examples:
  pi install npm:@foo/bar
  pi install git:github.com/user/repo
  pi install git:git@github.com:user/repo
  pi install https://github.com/user/repo
  pi install ssh://git@github.com/user/repo
  pi install ./local/path
````

`$ pi remove --help`

- Exit code: `0` · succeeded · duration 0.48 s · stdout 411 B · stderr 0 B

````text
Usage:
  pi remove <source> [-l] [--approve|--no-approve]

Remove a package and its source from settings.
Alias: pi uninstall <source> [-l]

Options:
  -l, --local       Remove from project settings (.pi/settings.json)
  -a, --approve     Trust project-local files for this command
  -na, --no-approve Ignore project-local files for this command

Examples:
  pi remove npm:@foo/bar
  pi uninstall npm:@foo/bar
````

`$ pi uninstall --help`

- Exit code: `0` · succeeded · duration 0.51 s · stdout 411 B · stderr 0 B

````text
Usage:
  pi remove <source> [-l] [--approve|--no-approve]

Remove a package and its source from settings.
Alias: pi uninstall <source> [-l]

Options:
  -l, --local       Remove from project settings (.pi/settings.json)
  -a, --approve     Trust project-local files for this command
  -na, --no-approve Ignore project-local files for this command

Examples:
  pi remove npm:@foo/bar
  pi uninstall npm:@foo/bar
````

`$ pi update --help`

- Exit code: `0` · succeeded · duration 0.92 s · stdout 987 B · stderr 0 B

````text
Usage:
  pi update [source|self|pi] [--self|--extensions|--models|--all] [--extension <source>] [--approve|--no-approve] [--force]

Update pi, installed packages, or model catalogs.

Options:
  --self                  Update pi only (default when no target is given)
  --extensions            Update installed packages only
  --models                Refresh model catalogs only
  --all                   Update pi and installed packages
  --extension <source>    Update one package only
  -a, --approve           Trust project-local files for this command
  -na, --no-approve       Ignore project-local files for this command
  --force                 Reinstall pi even if the current version is latest

Short forms:
  pi update                Update pi only
  pi update --all          Update pi and all extensions
  pi update --models       Refresh model catalogs only
  pi update <source>       Update one package
  pi update pi             Update pi only (self works as alias to pi)
````

`$ pi list --help`

- Exit code: `0` · succeeded · duration 0.82 s · stdout 239 B · stderr 0 B

````text
Usage:
  pi list [--approve|--no-approve]

List installed packages from user and project settings.

Options:
  -a, --approve      Trust project-local files for this command
  -na, --no-approve  Ignore project-local files for this command
````

`$ pi config --help`

- Exit code: `0` · succeeded · duration 0.71 s · stdout 481 B · stderr 0 B

````text
Usage:
  pi config [-l] [--approve|--no-approve]

Open the resource configuration TUI to enable or disable package resources.
Without -l, starts in global settings (~/.pi/agent/settings.json).
Press Tab in the TUI to switch between global and project-local modes.

Options:
  -l, --local       Edit project overrides (.pi/settings.json)
  -a, --approve     Trust project-local files for this command with -l
  -na, --no-approve Ignore project-local files for this command with -l
````

`$ pi auth --help`

- Exit code: `0` · succeeded · duration 0.85 s · stdout 1680 B · stderr 0 B

````text
Usage:
  pi auth login <provider> [--api-key] [--no-browser]
  pi auth logout <provider>
  pi auth print-api-key [--provider <provider>] [--model <model>]
  pi auth print-bearer-token [--provider <provider>] [--model <model>] [--min-expiry <duration>]
  pi auth check [--provider <provider>] [--model <model>] [--json] [--credentials] [--no-refresh]

Log in to and out of model providers, print their credentials for external clients, or check that they are ready.
Credentials are stored in ~/.pi/agent/auth.json.

Commands:
  login <provider>        Sign in with an account in the browser, or save an API key, then exit
  logout <provider>       Remove the stored credentials; environment variables and models.json stay
  print-api-key           Print the resolved API key
  print-bearer-token      Print a resolved OAuth bearer token (refreshes if expired)
  check                   Print ready, not_ready, or invalid; exit with 0, 1, or 2

Options for print-api-key, print-bearer-token, and check (at least one is required):
  --provider <provider>   Resolve credentials for a provider
  --model <model>         Resolve credentials from a model

Options for login:
  --api-key               Save an API key instead of signing in with an account
  --no-browser            Do not open a browser; use another sign-in method, e.g. device code

Other options:
  --min-expiry <duration> Minimum remaining token lifetime for print-bearer-token, e.g. 30m or 1h
  --json                  Print the check result as JSON
  --credentials           Emit the credential from check, or include it in JSON output
  --no-refresh            Do not refresh expired OAuth credentials during check
````

`$ pi mcp --help`

- Exit code: `0` · succeeded · duration 0.36 s · stdout 1980 B · stderr 0 B

````text
Usage:
  pi mcp add <server> [options] -- <command> [args...]
  pi mcp add <server> [options] --url <url>
  pi mcp remove <server> [-l]
  pi mcp list [--json]
  pi mcp login <server> [-l] [--timeout <seconds>]
  pi mcp logout <server> [-l]

Configure and check MCP servers and sign in to OAuth servers without starting a session.
Reads ~/.pi/agent/mcp.json and, in trusted projects, .pi/mcp.json.

Commands:
  add <server>            Add or replace a server in mcp.json
  remove <server>         Remove a server from mcp.json
  list                    Show state, tools, and errors (exits 1 on failure)
  login <server>          Sign in through the browser
  logout <server>         Delete the stored OAuth credentials

Options for add, remove, login, and logout:
  -l, --local             Use .pi/mcp.json in the current project instead of the global file

Options for add:
  --url <url>             Streamable HTTP server URL (instead of a command)
  --env <KEY=VALUE>       Environment variable for a stdio server (repeatable)
  --cwd <dir>             Working directory for a stdio server
  --header <KEY=VALUE>    HTTP header (repeatable)
  --bearer-token-env-var <NAME>
                          Send "Authorization: Bearer ${NAME}"
  --oauth-client-id <id>  Pre-registered OAuth client id
  --oauth-client-secret <secret>
                          OAuth client secret (may be ${NAME} or !command)
  --oauth-callback-port <port>
                          Fixed OAuth callback port
  --oauth-client-name <name>
                          Client name sent when registering with the OAuth server
  --oauth-client-registration <mode>
                          auto (default), cimd, or dcr
  --exposure <mode>       codemode (default), deferred, direct, or hidden
  --description <text>    What the server offers, shown in the system prompt

Other options:
  --json                  Print the list as JSON
  --timeout <seconds>     Time limit for the whole sign-in (default: 300)
````

`$ pi auth login --help`

- Exit code: `0` · succeeded · duration 0.77 s · stdout 1680 B · stderr 0 B

````text
Usage:
  pi auth login <provider> [--api-key] [--no-browser]
  pi auth logout <provider>
  pi auth print-api-key [--provider <provider>] [--model <model>]
  pi auth print-bearer-token [--provider <provider>] [--model <model>] [--min-expiry <duration>]
  pi auth check [--provider <provider>] [--model <model>] [--json] [--credentials] [--no-refresh]

Log in to and out of model providers, print their credentials for external clients, or check that they are ready.
Credentials are stored in ~/.pi/agent/auth.json.

Commands:
  login <provider>        Sign in with an account in the browser, or save an API key, then exit
  logout <provider>       Remove the stored credentials; environment variables and models.json stay
  print-api-key           Print the resolved API key
  print-bearer-token      Print a resolved OAuth bearer token (refreshes if expired)
  check                   Print ready, not_ready, or invalid; exit with 0, 1, or 2

Options for print-api-key, print-bearer-token, and check (at least one is required):
  --provider <provider>   Resolve credentials for a provider
  --model <model>         Resolve credentials from a model

Options for login:
  --api-key               Save an API key instead of signing in with an account
  --no-browser            Do not open a browser; use another sign-in method, e.g. device code

Other options:
  --min-expiry <duration> Minimum remaining token lifetime for print-bearer-token, e.g. 30m or 1h
  --json                  Print the check result as JSON
  --credentials           Emit the credential from check, or include it in JSON output
  --no-refresh            Do not refresh expired OAuth credentials during check
````

`$ pi auth logout --help`

- Exit code: `0` · succeeded · duration 1.18 s · stdout 1680 B · stderr 0 B

````text
Usage:
  pi auth login <provider> [--api-key] [--no-browser]
  pi auth logout <provider>
  pi auth print-api-key [--provider <provider>] [--model <model>]
  pi auth print-bearer-token [--provider <provider>] [--model <model>] [--min-expiry <duration>]
  pi auth check [--provider <provider>] [--model <model>] [--json] [--credentials] [--no-refresh]

Log in to and out of model providers, print their credentials for external clients, or check that they are ready.
Credentials are stored in ~/.pi/agent/auth.json.

Commands:
  login <provider>        Sign in with an account in the browser, or save an API key, then exit
  logout <provider>       Remove the stored credentials; environment variables and models.json stay
  print-api-key           Print the resolved API key
  print-bearer-token      Print a resolved OAuth bearer token (refreshes if expired)
  check                   Print ready, not_ready, or invalid; exit with 0, 1, or 2

Options for print-api-key, print-bearer-token, and check (at least one is required):
  --provider <provider>   Resolve credentials for a provider
  --model <model>         Resolve credentials from a model

Options for login:
  --api-key               Save an API key instead of signing in with an account
  --no-browser            Do not open a browser; use another sign-in method, e.g. device code

Other options:
  --min-expiry <duration> Minimum remaining token lifetime for print-bearer-token, e.g. 30m or 1h
  --json                  Print the check result as JSON
  --credentials           Emit the credential from check, or include it in JSON output
  --no-refresh            Do not refresh expired OAuth credentials during check
````

`$ pi auth print-api-key --help`

- Exit code: `0` · succeeded · duration 1.11 s · stdout 1680 B · stderr 0 B

````text
Usage:
  pi auth login <provider> [--api-key] [--no-browser]
  pi auth logout <provider>
  pi auth print-api-key [--provider <provider>] [--model <model>]
  pi auth print-bearer-token [--provider <provider>] [--model <model>] [--min-expiry <duration>]
  pi auth check [--provider <provider>] [--model <model>] [--json] [--credentials] [--no-refresh]

Log in to and out of model providers, print their credentials for external clients, or check that they are ready.
Credentials are stored in ~/.pi/agent/auth.json.

Commands:
  login <provider>        Sign in with an account in the browser, or save an API key, then exit
  logout <provider>       Remove the stored credentials; environment variables and models.json stay
  print-api-key           Print the resolved API key
  print-bearer-token      Print a resolved OAuth bearer token (refreshes if expired)
  check                   Print ready, not_ready, or invalid; exit with 0, 1, or 2

Options for print-api-key, print-bearer-token, and check (at least one is required):
  --provider <provider>   Resolve credentials for a provider
  --model <model>         Resolve credentials from a model

Options for login:
  --api-key               Save an API key instead of signing in with an account
  --no-browser            Do not open a browser; use another sign-in method, e.g. device code

Other options:
  --min-expiry <duration> Minimum remaining token lifetime for print-bearer-token, e.g. 30m or 1h
  --json                  Print the check result as JSON
  --credentials           Emit the credential from check, or include it in JSON output
  --no-refresh            Do not refresh expired OAuth credentials during check
````

`$ pi auth print-bearer-token --help`

- Exit code: `0` · succeeded · duration 0.92 s · stdout 1680 B · stderr 0 B

````text
Usage:
  pi auth login <provider> [--api-key] [--no-browser]
  pi auth logout <provider>
  pi auth print-api-key [--provider <provider>] [--model <model>]
  pi auth print-bearer-token [--provider <provider>] [--model <model>] [--min-expiry <duration>]
  pi auth check [--provider <provider>] [--model <model>] [--json] [--credentials] [--no-refresh]

Log in to and out of model providers, print their credentials for external clients, or check that they are ready.
Credentials are stored in ~/.pi/agent/auth.json.

Commands:
  login <provider>        Sign in with an account in the browser, or save an API key, then exit
  logout <provider>       Remove the stored credentials; environment variables and models.json stay
  print-api-key           Print the resolved API key
  print-bearer-token      Print a resolved OAuth bearer token (refreshes if expired)
  check                   Print ready, not_ready, or invalid; exit with 0, 1, or 2

Options for print-api-key, print-bearer-token, and check (at least one is required):
  --provider <provider>   Resolve credentials for a provider
  --model <model>         Resolve credentials from a model

Options for login:
  --api-key               Save an API key instead of signing in with an account
  --no-browser            Do not open a browser; use another sign-in method, e.g. device code

Other options:
  --min-expiry <duration> Minimum remaining token lifetime for print-bearer-token, e.g. 30m or 1h
  --json                  Print the check result as JSON
  --credentials           Emit the credential from check, or include it in JSON output
  --no-refresh            Do not refresh expired OAuth credentials during check
````

`$ pi auth check --help`

- Exit code: `0` · succeeded · duration 0.91 s · stdout 1680 B · stderr 0 B

````text
Usage:
  pi auth login <provider> [--api-key] [--no-browser]
  pi auth logout <provider>
  pi auth print-api-key [--provider <provider>] [--model <model>]
  pi auth print-bearer-token [--provider <provider>] [--model <model>] [--min-expiry <duration>]
  pi auth check [--provider <provider>] [--model <model>] [--json] [--credentials] [--no-refresh]

Log in to and out of model providers, print their credentials for external clients, or check that they are ready.
Credentials are stored in ~/.pi/agent/auth.json.

Commands:
  login <provider>        Sign in with an account in the browser, or save an API key, then exit
  logout <provider>       Remove the stored credentials; environment variables and models.json stay
  print-api-key           Print the resolved API key
  print-bearer-token      Print a resolved OAuth bearer token (refreshes if expired)
  check                   Print ready, not_ready, or invalid; exit with 0, 1, or 2

Options for print-api-key, print-bearer-token, and check (at least one is required):
  --provider <provider>   Resolve credentials for a provider
  --model <model>         Resolve credentials from a model

Options for login:
  --api-key               Save an API key instead of signing in with an account
  --no-browser            Do not open a browser; use another sign-in method, e.g. device code

Other options:
  --min-expiry <duration> Minimum remaining token lifetime for print-bearer-token, e.g. 30m or 1h
  --json                  Print the check result as JSON
  --credentials           Emit the credential from check, or include it in JSON output
  --no-refresh            Do not refresh expired OAuth credentials during check
````

`$ pi mcp add --help`

- Exit code: `0` · succeeded · duration 0.73 s · stdout 1980 B · stderr 0 B

````text
Usage:
  pi mcp add <server> [options] -- <command> [args...]
  pi mcp add <server> [options] --url <url>
  pi mcp remove <server> [-l]
  pi mcp list [--json]
  pi mcp login <server> [-l] [--timeout <seconds>]
  pi mcp logout <server> [-l]

Configure and check MCP servers and sign in to OAuth servers without starting a session.
Reads ~/.pi/agent/mcp.json and, in trusted projects, .pi/mcp.json.

Commands:
  add <server>            Add or replace a server in mcp.json
  remove <server>         Remove a server from mcp.json
  list                    Show state, tools, and errors (exits 1 on failure)
  login <server>          Sign in through the browser
  logout <server>         Delete the stored OAuth credentials

Options for add, remove, login, and logout:
  -l, --local             Use .pi/mcp.json in the current project instead of the global file

Options for add:
  --url <url>             Streamable HTTP server URL (instead of a command)
  --env <KEY=VALUE>       Environment variable for a stdio server (repeatable)
  --cwd <dir>             Working directory for a stdio server
  --header <KEY=VALUE>    HTTP header (repeatable)
  --bearer-token-env-var <NAME>
                          Send "Authorization: Bearer ${NAME}"
  --oauth-client-id <id>  Pre-registered OAuth client id
  --oauth-client-secret <secret>
                          OAuth client secret (may be ${NAME} or !command)
  --oauth-callback-port <port>
                          Fixed OAuth callback port
  --oauth-client-name <name>
                          Client name sent when registering with the OAuth server
  --oauth-client-registration <mode>
                          auto (default), cimd, or dcr
  --exposure <mode>       codemode (default), deferred, direct, or hidden
  --description <text>    What the server offers, shown in the system prompt

Other options:
  --json                  Print the list as JSON
  --timeout <seconds>     Time limit for the whole sign-in (default: 300)
````

`$ pi mcp remove --help`

- Exit code: `0` · succeeded · duration 0.63 s · stdout 1980 B · stderr 0 B

````text
Usage:
  pi mcp add <server> [options] -- <command> [args...]
  pi mcp add <server> [options] --url <url>
  pi mcp remove <server> [-l]
  pi mcp list [--json]
  pi mcp login <server> [-l] [--timeout <seconds>]
  pi mcp logout <server> [-l]

Configure and check MCP servers and sign in to OAuth servers without starting a session.
Reads ~/.pi/agent/mcp.json and, in trusted projects, .pi/mcp.json.

Commands:
  add <server>            Add or replace a server in mcp.json
  remove <server>         Remove a server from mcp.json
  list                    Show state, tools, and errors (exits 1 on failure)
  login <server>          Sign in through the browser
  logout <server>         Delete the stored OAuth credentials

Options for add, remove, login, and logout:
  -l, --local             Use .pi/mcp.json in the current project instead of the global file

Options for add:
  --url <url>             Streamable HTTP server URL (instead of a command)
  --env <KEY=VALUE>       Environment variable for a stdio server (repeatable)
  --cwd <dir>             Working directory for a stdio server
  --header <KEY=VALUE>    HTTP header (repeatable)
  --bearer-token-env-var <NAME>
                          Send "Authorization: Bearer ${NAME}"
  --oauth-client-id <id>  Pre-registered OAuth client id
  --oauth-client-secret <secret>
                          OAuth client secret (may be ${NAME} or !command)
  --oauth-callback-port <port>
                          Fixed OAuth callback port
  --oauth-client-name <name>
                          Client name sent when registering with the OAuth server
  --oauth-client-registration <mode>
                          auto (default), cimd, or dcr
  --exposure <mode>       codemode (default), deferred, direct, or hidden
  --description <text>    What the server offers, shown in the system prompt

Other options:
  --json                  Print the list as JSON
  --timeout <seconds>     Time limit for the whole sign-in (default: 300)
````

`$ pi mcp list --help`

- Exit code: `0` · succeeded · duration 0.53 s · stdout 1980 B · stderr 0 B

````text
Usage:
  pi mcp add <server> [options] -- <command> [args...]
  pi mcp add <server> [options] --url <url>
  pi mcp remove <server> [-l]
  pi mcp list [--json]
  pi mcp login <server> [-l] [--timeout <seconds>]
  pi mcp logout <server> [-l]

Configure and check MCP servers and sign in to OAuth servers without starting a session.
Reads ~/.pi/agent/mcp.json and, in trusted projects, .pi/mcp.json.

Commands:
  add <server>            Add or replace a server in mcp.json
  remove <server>         Remove a server from mcp.json
  list                    Show state, tools, and errors (exits 1 on failure)
  login <server>          Sign in through the browser
  logout <server>         Delete the stored OAuth credentials

Options for add, remove, login, and logout:
  -l, --local             Use .pi/mcp.json in the current project instead of the global file

Options for add:
  --url <url>             Streamable HTTP server URL (instead of a command)
  --env <KEY=VALUE>       Environment variable for a stdio server (repeatable)
  --cwd <dir>             Working directory for a stdio server
  --header <KEY=VALUE>    HTTP header (repeatable)
  --bearer-token-env-var <NAME>
                          Send "Authorization: Bearer ${NAME}"
  --oauth-client-id <id>  Pre-registered OAuth client id
  --oauth-client-secret <secret>
                          OAuth client secret (may be ${NAME} or !command)
  --oauth-callback-port <port>
                          Fixed OAuth callback port
  --oauth-client-name <name>
                          Client name sent when registering with the OAuth server
  --oauth-client-registration <mode>
                          auto (default), cimd, or dcr
  --exposure <mode>       codemode (default), deferred, direct, or hidden
  --description <text>    What the server offers, shown in the system prompt

Other options:
  --json                  Print the list as JSON
  --timeout <seconds>     Time limit for the whole sign-in (default: 300)
````

`$ pi mcp login --help`

- Exit code: `0` · succeeded · duration 0.56 s · stdout 1980 B · stderr 0 B

````text
Usage:
  pi mcp add <server> [options] -- <command> [args...]
  pi mcp add <server> [options] --url <url>
  pi mcp remove <server> [-l]
  pi mcp list [--json]
  pi mcp login <server> [-l] [--timeout <seconds>]
  pi mcp logout <server> [-l]

Configure and check MCP servers and sign in to OAuth servers without starting a session.
Reads ~/.pi/agent/mcp.json and, in trusted projects, .pi/mcp.json.

Commands:
  add <server>            Add or replace a server in mcp.json
  remove <server>         Remove a server from mcp.json
  list                    Show state, tools, and errors (exits 1 on failure)
  login <server>          Sign in through the browser
  logout <server>         Delete the stored OAuth credentials

Options for add, remove, login, and logout:
  -l, --local             Use .pi/mcp.json in the current project instead of the global file

Options for add:
  --url <url>             Streamable HTTP server URL (instead of a command)
  --env <KEY=VALUE>       Environment variable for a stdio server (repeatable)
  --cwd <dir>             Working directory for a stdio server
  --header <KEY=VALUE>    HTTP header (repeatable)
  --bearer-token-env-var <NAME>
                          Send "Authorization: Bearer ${NAME}"
  --oauth-client-id <id>  Pre-registered OAuth client id
  --oauth-client-secret <secret>
                          OAuth client secret (may be ${NAME} or !command)
  --oauth-callback-port <port>
                          Fixed OAuth callback port
  --oauth-client-name <name>
                          Client name sent when registering with the OAuth server
  --oauth-client-registration <mode>
                          auto (default), cimd, or dcr
  --exposure <mode>       codemode (default), deferred, direct, or hidden
  --description <text>    What the server offers, shown in the system prompt

Other options:
  --json                  Print the list as JSON
  --timeout <seconds>     Time limit for the whole sign-in (default: 300)
````

`$ pi mcp logout --help`

- Exit code: `0` · succeeded · duration 0.68 s · stdout 1980 B · stderr 0 B

````text
Usage:
  pi mcp add <server> [options] -- <command> [args...]
  pi mcp add <server> [options] --url <url>
  pi mcp remove <server> [-l]
  pi mcp list [--json]
  pi mcp login <server> [-l] [--timeout <seconds>]
  pi mcp logout <server> [-l]

Configure and check MCP servers and sign in to OAuth servers without starting a session.
Reads ~/.pi/agent/mcp.json and, in trusted projects, .pi/mcp.json.

Commands:
  add <server>            Add or replace a server in mcp.json
  remove <server>         Remove a server from mcp.json
  list                    Show state, tools, and errors (exits 1 on failure)
  login <server>          Sign in through the browser
  logout <server>         Delete the stored OAuth credentials

Options for add, remove, login, and logout:
  -l, --local             Use .pi/mcp.json in the current project instead of the global file

Options for add:
  --url <url>             Streamable HTTP server URL (instead of a command)
  --env <KEY=VALUE>       Environment variable for a stdio server (repeatable)
  --cwd <dir>             Working directory for a stdio server
  --header <KEY=VALUE>    HTTP header (repeatable)
  --bearer-token-env-var <NAME>
                          Send "Authorization: Bearer ${NAME}"
  --oauth-client-id <id>  Pre-registered OAuth client id
  --oauth-client-secret <secret>
                          OAuth client secret (may be ${NAME} or !command)
  --oauth-callback-port <port>
                          Fixed OAuth callback port
  --oauth-client-name <name>
                          Client name sent when registering with the OAuth server
  --oauth-client-registration <mode>
                          auto (default), cimd, or dcr
  --exposure <mode>       codemode (default), deferred, direct, or hidden
  --description <text>    What the server offers, shown in the system prompt

Other options:
  --json                  Print the list as JSON
  --timeout <seconds>     Time limit for the whole sign-in (default: 300)
````

`$ pi help`

- Exit code: `1` · failed · duration 1.09 s · stdout 0 B · stderr 544 B

````text
Warning: No models available. Use /login to log into a provider via OAuth or API key. See:
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/providers.md
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/models.md
No API key found for the selected model.

Use /login to log into a provider via OAuth or API key. See:
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/providers.md
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/models.md
````

`$ pi help auth`

- Exit code: `1` · failed · duration 0.78 s · stdout 0 B · stderr 544 B

````text
Warning: No models available. Use /login to log into a provider via OAuth or API key. See:
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/providers.md
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/models.md
No API key found for the selected model.

Use /login to log into a provider via OAuth or API key. See:
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/providers.md
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/models.md
````

`$ pi help mcp add`

- Exit code: `1` · failed · duration 1.4 s · stdout 0 B · stderr 544 B

````text
Warning: No models available. Use /login to log into a provider via OAuth or API key. See:
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/providers.md
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/models.md
No API key found for the selected model.

Use /login to log into a provider via OAuth or API key. See:
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/providers.md
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/models.md
````

`$ pi -h`

- Exit code: `0` · succeeded · duration 1.32 s · stdout 11191 B · stderr 266 B

````text
pi - AI coding assistant with read, bash, edit, write tools

Usage:
  pi [options] [--] [@files...] [messages...]

Commands:
  pi install <source> [-l]     Install extension source and add to settings
  pi remove <source> [-l]      Remove extension source from settings
  pi uninstall <source> [-l]   Alias for remove
  pi update [source|self|pi]   Update pi, extensions, or model catalogs
  pi list                      List installed extensions from settings
  pi config [-l]               Open TUI to enable/disable package resources (Tab switches scope)
  pi auth <command>            Log in or out, print credentials, or check provider readiness
  pi mcp <command>             Manage MCP servers
  pi <command> --help          Show help for install/remove/uninstall/update/list/config/auth/mcp

Options:
  --provider <name>              Provider to search for --model (requires --model)
  --model <pattern>              Model pattern or ID (supports "provider/id" and optional ":<thinking>")
  --api-key <key>                API key (defaults to env vars)
  --system-prompt <text>         System prompt (default: coding assistant prompt)
  --append-system-prompt <text>  Append text or file contents to the system prompt (can be used multiple times)
  --mode <mode>                  Output mode: text (default), json, or rpc
  --print, -p                    Non-interactive mode: process prompt and exit
  --continue, -c                 Continue the most recent session for the current directory
  --resume, -r                   Pick a session to resume
  --session <path|id>            Open a session by file path or full/partial ID
  --session-id <id>              Use the current directory's existing session with the ID, creating it otherwise
  --fork <path|id>               Fork a session by file path or full/partial ID into the current directory
  --session-dir <dir>            Directory for session storage and lookup (overrides PI_CODING_AGENT_SESSION_DIR and the sessionDir setting)
  --agent-dir <dir>              Config directory for settings, auth, and resources (overrides PI_CODING_AGENT_DIR)
  --no-session                   Don't save session (ephemeral)
  --name, -n <name>              Set session display name
  --models <patterns>            Comma-separated model patterns for Ctrl+P cycling
                                 Supports globs (anthropic/*, *sonnet*) and fuzzy matching
  --no-tools, -nt                Disable all tools by default (built-in and extension)
  --no-builtin-tools, -nbt       Disable built-in tools by default but keep extension/custom tools enabled
  --tools, -t <tools>            Comma-separated allowlist of tool names or patterns (*) to enable
                                 Keeps MCP tools unless an entry starts with mcp__
                                 Only +name/-name entries add to or remove from the defaults
  --exclude-tools, -xt <tools>   Comma-separated denylist of tool names or patterns (*) to disable
                                 Applies to all tools, MCP tools included
  --thinking <level>             Set thinking level: off, minimal, low, medium, high, xhigh, max
  --extension, -e <path>         Load an extension file or builtin:<name> (can be used multiple times)
  --no-extensions, -ne           Disable extension discovery and built-in extensions (explicit -e paths still work)
  --no-mcp                       Disable built-in MCP support: no servers connect and no MCP tools
  --skill <path>                 Load a skill file or directory (can be used multiple times)
  --no-skills, -ns               Disable skills discovery and loading
  --prompt-template <path>       Load a prompt template file or directory (can be used multiple times)
  --no-prompt-templates, -np     Disable prompt template discovery and loading
  --theme <path>                 Load a theme file or directory (can be used multiple times)
  --use-theme <name[/name]>      Set the initial interactive theme for this run
  --no-themes                    Disable theme discovery and loading
  --no-context-files, -nc        Disable AGENTS.md and CLAUDE.md discovery and loading
  --export <file> [output]       Export session file to HTML and exit
  --list-models [search]         List available models (with optional fuzzy search)
  --verbose                      Force verbose startup (overrides quietStartup setting)
  --tui-mode <mode>              TUI mode: fullscreen (default) or regular
  --approve, -a                  Trust project-local files for this run
  --no-approve, -na              Ignore project-local files for this run
  --offline                      Disable startup network operations (same as PI_OFFLINE=1)
  --                             End option parsing; treat remaining arguments as messages/files
  --help, -h                     Show this help
  --version, -v                  Show version number

Extensions can register additional flags (e.g., --plan from plan-mode extension).

Examples:
  # Print a provider API key for an external client
  pi auth print-api-key --provider openai

  # Print an OAuth bearer token for an external client (refreshes if expired)
  pi auth print-bearer-token --provider openai-codex

  # Interactive mode
  pi

  # Interactive mode with initial prompt
  pi "List all .ts files in src/"

  # Include files in initial message
  pi @prompt.md @image.png "What color is the sky?"

  # Non-interactive mode (process and exit)
  pi -p "List all .ts files in src/"

  # Prompt beginning with a dash
  pi -p -- "- Summarize these points"

  # Multiple messages (interactive)
  pi "Read package.json" "What dependencies do we have?"

  # Continue previous session
  pi --continue "What did we discuss?"

  # Start a named session
  pi --name "Refactor auth module"

  # Use different model
  pi --provider openai --model gpt-4o-mini "Help me refactor this code"

  # Use model with provider prefix (no --provider needed)
  pi --model openai/gpt-4o "Help me refactor this code"

  # Use model with thinking level shorthand
  pi --model sonnet:high "Solve this complex problem"

  # Limit model cycling to specific models
  pi --models claude-sonnet,claude-haiku,gpt-4o

  # Limit to a specific provider with glob pattern
  pi --models "github-copilot/*"

  # Cycle models with fixed thinking levels
  pi --models sonnet:high,haiku:low

  # Start with a specific thinking level
  pi --thinking high "Solve this complex problem"

  # Read-only mode (no file modifications possible)
  pi --tools read,grep,find,ls -p "Review the code in src/"

  # Add codemode to the default tools
  pi --tools +codemode

  # Codemode with only the tools of one MCP server
  pi --tools read,bash,codemode,'mcp__radius__*'

  # Disable one tool while keeping the rest available
  pi --exclude-tools ask_question

  # Export a session file to HTML
  pi --export ~/.pi/agent/sessions/--path--/session.jsonl
  pi --export session.jsonl output.html

Environment Variables:
  ANTHROPIC_AUTH_TOKEN             - Anthropic bearer auth token
  ANTHROPIC_API_KEY                - Anthropic Claude API key
  ANTHROPIC_OAUTH_TOKEN            - Anthropic OAuth token (alternative to API key)
  ANT_LING_API_KEY                 - Ant Ling API key
  OPENAI_API_KEY                   - OpenAI GPT API key
  AZURE_OPENAI_API_KEY             - Azure OpenAI API key
  AZURE_OPENAI_BASE_URL            - Azure OpenAI/Cognitive Services base URL (e.g. https://{resource}.openai.azure.com)
  AZURE_OPENAI_RESOURCE_NAME       - Azure OpenAI resource name (alternative to base URL)
  AZURE_OPENAI_API_VERSION         - Azure OpenAI API version (default: v1)
  AZURE_OPENAI_DEPLOYMENT_NAME_MAP - Azure OpenAI model=deployment map (comma-separated)
  DEEPSEEK_API_KEY                 - DeepSeek API key
  NVIDIA_API_KEY                   - NVIDIA NIM API key
  GEMINI_API_KEY                   - Google Gemini API key
  GROQ_API_KEY                     - Groq API key
  CEREBRAS_API_KEY                 - Cerebras API key
  XAI_API_KEY                      - xAI Grok API key
  FIREWORKS_API_KEY                - Fireworks API key
  TOGETHER_API_KEY                 - Together AI API key
  BASETEN_API_KEY                  - Baseten API key
  OPENROUTER_API_KEY               - OpenRouter API key
  AI_GATEWAY_API_KEY               - Vercel AI Gateway API key
  ZAI_API_KEY                      - ZAI Coding Plan API key (Global)
  ZAI_CODING_CN_API_KEY            - ZAI Coding Plan API key (China)
  MISTRAL_API_KEY                  - Mistral API key
  MINIMAX_API_KEY                  - MiniMax API key
  MOONSHOT_API_KEY                 - Moonshot AI API key
  OPENCODE_API_KEY                 - OpenCode Zen/OpenCode Go API key
  KIMI_API_KEY                     - Kimi For Coding API key
  META_API_KEY                     - Meta Model API key
  CLOUDFLARE_API_KEY               - Cloudflare API token (Workers AI and AI Gateway)
  CLOUDFLARE_ACCOUNT_ID            - Cloudflare account id (required for both)
  CLOUDFLARE_GATEWAY_ID            - Cloudflare AI Gateway slug (required for AI Gateway)
  QWEN_TOKEN_PLAN_TEAM_API_KEY     - Qwen Token Plan Team API key (international region)
  QWEN_TOKEN_PLAN_TEAM_CN_API_KEY  - Qwen Token Plan Team API key (China region)
  QWEN_TOKEN_PLAN_INDIVIDUAL_API_KEY - Qwen Token Plan Individual API key (international region)
  QWEN_TOKEN_PLAN_INDIVIDUAL_CN_API_KEY - Qwen Token Plan Individual API key (China region)
  XIAOMI_API_KEY                   - Xiaomi MiMo API key (api.xiaomimimo.com billing)
  XIAOMI_TOKEN_PLAN_CN_API_KEY     - Xiaomi MiMo Token Plan API key (China region)
  XIAOMI_TOKEN_PLAN_AMS_API_KEY    - Xiaomi MiMo Token Plan API key (Amsterdam region)
  XIAOMI_TOKEN_PLAN_SGP_API_KEY    - Xiaomi MiMo Token Plan API key (Singapore region)
  AWS_PROFILE                      - AWS profile for Amazon Bedrock
  AWS_ACCESS_KEY_ID                - AWS access key for Amazon Bedrock
  AWS_SECRET_ACCESS_KEY            - AWS secret key for Amazon Bedrock
  AWS_BEARER_TOKEN_BEDROCK         - Bedrock API key (bearer token)
  AWS_REGION                       - AWS region for Amazon Bedrock (e.g., us-east-1)
  PI_CODING_AGENT_DIR              - Config directory (default: ~/.pi/agent, overridden by --agent-dir)
  PI_CODING_AGENT_SESSION_DIR      - Session storage directory (overridden by --session-dir)
  PI_PACKAGE_DIR                   - Override package directory (for Nix/Guix store paths)
  PI_OFFLINE                       - Disable startup network operations when set to 1/true/yes
  PI_SELF_UPDATE_COMMAND           - Command pi update runs to update pi itself ({packageName}, {version}, {installSpec})
  PI_SHARE_VIEWER_URL              - Base URL for /share command (default: https://pi.dev/session/)

Built-in Tool Names:
  read       - Read file contents
  bash       - Execute bash commands
  powershell - Execute PowerShell commands on Windows
  edit       - Edit files with find/replace
  write      - Write files (creates/overwrites)
  grep       - Search file contents (read-only, off by default)
  find       - Find files by glob pattern (read-only, off by default)
  ls         - List directory contents (read-only, off by default)
````

````text
Warning: No models available. Use /login to log into a provider via OAuth or API key. See:
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/providers.md
  /home/z/.npm-global/lib/node_modules/@earendil-works/pi-coding-agent/docs/models.md
````


# Qwen Code CLI — CLI Reference

## 1. Agent identity

| Field | Value |
|---|---|
| Official product name | Qwen Code |
| Vendor | Alibaba Qwen team |
| Executable name | `qwen` |
| Installed version | `0.29.5` |
| Executable path | `/home/z/.npm-global/bin/qwen` |
| Official website | https://github.com/QwenLM/qwen-code |
| Official documentation | https://github.com/QwenLM/qwen-code (README + docs/) and https://qwenlm.github.io/qwen-code-docs/ |
| Source repository | https://github.com/QwenLM/qwen-code |
| Package / distribution channel | npm: @qwen-code/qwen-code@0.29.5 (registry.npmjs.org) |
| Runtime requirement | Node.js ≥ 20 required |
| Identity verification | `qwen --version` → `0.29.5` |
| Installation status | Installed during this inventory (was absent before); functional — verified via `--version` and full help extraction |
| Inventory date | 2026-12-07 |

## 2. Installation and identity

### Official installation instructions (current upstream documentation)
- npm: `npm install -g @qwen-code/qwen-code@latest` (official installation guide; Node.js ≥ 20)
- Homebrew: `brew install qwen-code`

### Method used in this environment
```bash
npm install -g @qwen-code/qwen-code@latest
```
- Source: official npm registry, package `@qwen-code/qwen-code` (publisher: qwen-code; repository QwenLM/qwen-code).
- Package manager: npm 11.21.3, user prefix `/home/z/.npm-global`.
- Result: version 0.29.5; `qwen --version` and the complete help extraction succeeded.

### Dependencies and PATH
- Node.js 24.23.0 present (satisfies ≥ 20); `/home/z/.npm-global/bin` already on `PATH`.

### Caveats
- npm reported that one dependency install script (`@qwen-code/audio-capture@0.29.5`) was not executed because of this environment's npm `allowScripts` policy; voice/audio capture may be affected. The CLI was verified functional across all 142 help captures.
- Qwen Code descends from the Gemini CLI codebase but has diverged heavily (17 top-level command groups vs Gemini's 6; different approval-mode value spellings; different non-interactive semantics). This reference documents Qwen Code **only** from Qwen Code's own captured output — nothing was carried over from the Gemini CLI reference.
- Actual model use requires Qwen/ModelStudio credentials; authentication was **not** performed.

## 3. Version and executable information

| Field | Value |
|---|---|
| Executable on `PATH` | `/home/z/.npm-global/bin/qwen` |
| Resolved target | /home/z/.npm-global/lib/node_modules/@qwen-code/qwen-code/cli-entry.js (Node.js bundle) |
| Installed version | `0.29.5` |
| Package | npm: @qwen-code/qwen-code@0.29.5 (registry.npmjs.org) |
| Help transcript | 142 invocations (141 succeeded, 1 failed), captured 2026-12-07 |

## 4. Basic invocation and execution modes

From captured root help (`qwen --help`):

- "Qwen Code - Launch an interactive CLI, use -p/--prompt for non-interactive mode"
- Default command: `qwen [query..]` — "Launch Qwen Code CLI"; positional `query` = "Positional prompt. Defaults to one-shot; use -i/--prompt-interactive for interactive." (Qwen's positional prompt is one-shot by default, the opposite emphasis from Gemini CLI's interactive default.)
- Single-prompt non-interactive: `-p, --prompt` — captured but **deprecated**: "Use the positional prompt instead. This flag will be removed in a future version." "Prompt. Appended to input on stdin (if any)."
- Prompt-then-interactive: `-i, --prompt-interactive` ("Execute the provided prompt and continue in interactive mode").
- Working directory: no explicit working-directory option in root help; workspace extension via `--include-directories` (aliased `--add-dir`) and `serve --workspace`/`daemon start --workspace` (captured). Git worktrees via `--worktree` (captured: "Start the session inside a git worktree under the configured `worktree.root` directory (default `<repoRoot>/.qwen/worktrees/<slug>/`). Pass a slug (`--worktree my-feature`), a PR reference (`--worktree=#123` or a full GitHub pull-request URL), or use bare `--worktree` to auto-generate a slug. On exit, the WorktreeExitDialog prompts to keep or remove the worktree.").
- Session resume/checkpoint (captured): `-c, --continue` ("Resume the most recent session for the current project."), `-r, --resume` ("Resume a specific session by its ID. Use without an ID to show session picker."), `--session-id`, `--fork-session` ("Create a new forked session from the resumed session. Must be used with --resume or --continue."), `--chat-recording` ("Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work."), `--restore-ask-user-question`. Session management commands: `qwen sessions list|ps|controllers` and `qwen daemon`/`attach`. A `/restore` checkpoint-revert slash command is docs-only **[docs]**.
- Sandbox mode: `-s, --sandbox` — captured as a **string**: "Run in a sandbox: true, false, docker, podman, sandbox-exec. Use --sandbox -p <prompt> for automatic selection." plus `--sandbox-image` (deprecated) and a dedicated `qwen sandbox` command ("Inspect tool confinement, verify it, or run one confined command") with examples: `qwen sandbox` ("Report the effective execution policy"), `qwen sandbox --verify` ("Verify the kernel boundary"), `qwen sandbox -- sh -c 'ls /'` ("Run one command confined").
- Headless budgets (captured): `--max-session-turns`, `--max-wall-time` (duration string; "Aborts the run with exit code 55 when exceeded"), `--max-tool-calls` (also exit code 55), `--max-subagent-depth` ("Defaults to 5"), `--json-schema` ("headless mode only"), `--input-format`, `-o/--output-format`.
- Daemon/server mode (captured): `qwen serve` ("Run Qwen Code as a local HTTP daemon (Stage 1 experimental: --http-bridge)"), `qwen attach --session <session-id>`, `qwen daemon start|status|logs|stop|restart|token|link`, `qwen agents join <link>`. Docs describe `qwen serve --open` for the Web UI (experimental) **[docs]**.
- No `help` subcommand usable without auth: `qwen help hooks` exits 1 with captured stderr "No auth type is selected. Please configure an auth type (e.g. via settings or `--auth-type`) before running in non-interactive mode."

## 5. Global options

All root options exactly as printed by `qwen --help` (63 options; spellings verbatim). Where help shows no default, Default = Unknown.

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `--telemetry` | flag | Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own. | Unknown | deprecated: "Use the \"telemetry.enabled\" setting in settings.json instead." |
| `--telemetry-target` | choice | Set the telemetry target (local or gcp). Overrides settings files. | Unknown | choices: `local`, `gcp`; deprecated |
| `--telemetry-otlp-endpoint` | string | Set the OTLP endpoint for telemetry. Overrides environment variables and settings files. | Unknown | deprecated |
| `--telemetry-otlp-protocol` | choice | Set the OTLP protocol for telemetry (grpc or http). Overrides settings files. | Unknown | choices: `grpc`, `http`; deprecated |
| `--telemetry-log-prompts` | flag | Enable or disable logging of user prompts for telemetry. Overrides settings files. | Unknown | deprecated |
| `--telemetry-outfile` | string | Redirect all telemetry output to the specified file. | Unknown | deprecated |
| `-d, --debug` | flag | Run in debug mode? | `false` | |
| `--bare` | flag | Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs. | `false` | |
| `--safe-mode` | flag | Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting. | Unknown | |
| `--proxy` | string | Proxy for Qwen Code, like schema://user:password@host:port | Unknown | deprecated |
| `--insecure` | flag | Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks. | `false` | **unsafe**; warning text is in captured help |
| `--chat-recording` | flag | Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work. | Unknown | |
| `-m, --model` | string | Model | Unknown | |
| `--advisor` | string | Advisor model selector for this session. Use "off" to disable native Advisor for this run. | Unknown | |
| `--workflow-mode` | choice | Set the persistent Workflow guidance mode for this session. | Unknown | choices: `on`, `off` |
| `--fallback-model` | array | Fallback model(s) for capacity errors (429/503/529), repeatable or comma-separated (max 3) | Unknown | max 3 |
| `-p, --prompt` | string | Prompt. Appended to input on stdin (if any). | Unknown | deprecated: "Use the positional prompt instead." |
| `-i, --prompt-interactive` | string | Execute the provided prompt and continue in interactive mode | Unknown | |
| `--system-prompt` | string | Override the main session system prompt for this run. Can be combined with --append-system-prompt. | Unknown | |
| `--append-system-prompt` | string | Append instructions to the main session system prompt for this run. Can be combined with --system-prompt. | Unknown | |
| `--output-style` | string | Output style for this run, for example "Concise" or "Explanatory". Overrides the general.outputStyle setting; "default" selects no style. | Unknown | |
| `-s, --sandbox` | string | Run in a sandbox: true, false, docker, podman, sandbox-exec. Use --sandbox -p <prompt> for automatic selection. | Unknown | |
| `--sandbox-image` | string | Sandbox image URI. | Unknown | deprecated: "Use the \"tools.sandboxImage\" setting in settings.json instead." |
| `-y, --yolo` | flag | Automatically accept all actions (aka YOLO mode, see https://www.youtube.com/watch?v=xvFZjo5PgG0 for more details)? | `false` | **unsafe** — auto-approves all tools |
| `--approval-mode` | choice | Set the approval mode: plan (Analyze only, do not modify files or execute commands), default (Require approval for file edits or shell commands), auto-edit (Automatically approve file edits), auto (LLM classifier auto-approves safe actions, blocks risky ones), yolo (Automatically approve all tools) | Unknown | choices: `plan`, `default`, `auto-edit`, `auto`, `yolo` (hyphenated `auto-edit`, unlike gemini's `auto_edit`) |
| `--acp` | flag | Starts the agent in ACP mode | Unknown | |
| `--experimental-lsp` | flag | Enable experimental LSP (Language Server Protocol) feature for code intelligence | `false` | |
| `--restore-ask-user-question` | flag | On daemon session load/resume, re-hang a trailing unanswered ask_user_question instead of synthesizing a failed tool result | `false` | |
| `--channel` | choice | Channel identifier (VSCode, ACP, SDK, CI, desktop, daemon, managed) | Unknown | choices: `VSCode`, `ACP`, `SDK`, `CI`, `desktop`, `daemon`, `managed` |
| `--allowed-mcp-server-names` | array | Allowed MCP server names | Unknown | |
| `--disable-mcp-server` | array | MCP server names to disable for this invocation | Unknown | |
| `--mcp-config` | string | MCP server configuration as JSON string or file path. Can be a path to a JSON file or inline JSON with {"mcpServers": {...}} format. | Unknown | |
| `--allowed-tools` | array | Tools to allow, will bypass confirmation | Unknown | **unsafe** — bypasses confirmation |
| `-e, --extensions` | array | A list of extensions to use. If not provided, all extensions are used. | Unknown (all) | |
| `-l, --list-extensions` | flag | List all available extensions and exit. | — | |
| `--include-directories, --add-dir` | array | Additional directories to include in the workspace (comma-separated or multiple --include-directories) | Unknown | dual spelling in help |
| `--openai-logging` | flag | Enable logging of OpenAI API calls for debugging and analysis | Unknown | |
| `--openai-logging-dir` | string | Custom directory path for OpenAI API logs. Overrides settings files. | Unknown | |
| `--openai-api-key` | string | OpenAI API key to use for authentication | Unknown | |
| `--openai-base-url` | string | OpenAI base URL (for custom endpoints) | Unknown | |
| `--screen-reader` | flag | Enable screen reader mode for accessibility. | Unknown | |
| `--input-format` | choice | The format consumed from standard input. | `text` | choices: `text`, `stream-json` |
| `-o, --output-format` | choice | The format of the CLI output. | Unknown | choices: `text`, `json`, `stream-json` |
| `--include-partial-messages` | flag | Include partial assistant messages when using stream-json output. | `false` | |
| `--json-fd` | number | File descriptor for structured JSON event output (dual output mode). The TUI renders normally on stdout while JSON events are written to this fd. The caller must provide this fd via spawn stdio configuration. | Unknown | |
| `--json-file` | string | File path for structured JSON event output (dual output mode). Can be a regular file, FIFO (named pipe), or /dev/fd/N. | Unknown | |
| `--json-schema` | string | JSON Schema that the model's final output must conform to (headless mode only). Accepts a JSON literal or "@path/to/schema.json". Registers a synthetic `structured_output` tool; the session ends on the first valid call. | Unknown | headless only |
| `--input-file` | string | File path for receiving remote input commands (bidirectional sync). An external process writes JSONL commands; the TUI watches and processes them. | Unknown | |
| `-c, --continue` | flag | Resume the most recent session for the current project. | `false` | |
| `-r, --resume` | string | Resume a specific session by its ID. Use without an ID to show session picker. | Unknown | |
| `--session-id` | string | Specify a session ID for this run. | Unknown | |
| `--fork-session` | flag | Create a new forked session from the resumed session. Must be used with --resume or --continue. | `false` | |
| `--worktree` | string | Start the session inside a git worktree under the configured `worktree.root` directory (default `<repoRoot>/.qwen/worktrees/<slug>/`). Pass a slug (`--worktree my-feature`), a PR reference (`--worktree=#123` or a full GitHub pull-request URL), or use bare `--worktree` to auto-generate a slug. On exit, the WorktreeExitDialog prompts to keep or remove the worktree. | Unknown | |
| `--max-session-turns` | number | Maximum number of session turns (must be an integer) | Unknown | |
| `--max-wall-time` | string | Run-level wall-clock budget for headless / unattended runs. Accepts seconds (e.g. `90`), or a duration string with unit (e.g. `30s`, `5m`, `1h`, `1.5h`). Minimum 1s — sub-second values (`500ms`, `0.5`) are rejected as typos; max ~24 days. Aborts the run with exit code 55 when exceeded. | Unknown | |
| `--max-tool-calls` | number | Maximum cumulative tool calls executed during the run (success or failure; `structured_output` under --json-schema is exempt). Aborts with exit code 55 when exceeded. -1 / unset means no limit; 0 means "no tool calls allowed" (first call aborts). Capped at 1,000,000 to catch typos. | Unknown | |
| `--max-subagent-depth` | number | Maximum sub-agent nesting depth (1-based levels). 1 keeps sub-agents available but disables nesting; capped at 100. Overrides model.maxSubagentDepth from settings. Defaults to 5. | 5 | per help text |
| `--core-tools` | array | Core tool paths | Unknown | |
| `--exclude-tools` | array | Tools to exclude | Unknown | |
| `--disabled-slash-commands` | array | Slash command names to hide/disable (comma-separated or repeated). Merged with the `slashCommands.disabled` setting and QWEN_DISABLED_SLASH_COMMANDS. Matched case-insensitively against the final command name; a skill command matches under its registered name (rust:pdf) or its authored name (pdf). | Unknown | |
| `--auth-type` | choice | Authentication type | Unknown | choices: `openai`, `openai-responses`, `anthropic`, `qwen-oauth`, `qwen-subscription`, `gemini`, `vertex-ai` |
| `-v, --version` | flag | Show version number | — | prints `0.29.5` |
| `-h, --help` | flag | Show help | — | |

Not present in qwen root help despite appearing in the generic doc template: `--checkpointing` (not found; the closest captured session-safety flags are `--chat-recording`/`--restore-ask-user-question`), `-w/--worktree` short alias (captured as long-form only).

## 6. Complete command hierarchy

From captured root help and recursive `<sub> --help` captures; indentation = subcommand depth. No aliases are advertised anywhere in the qwen help output.

```
qwen  (root; default command: qwen [query..])
├── agents <command>                       Session agents: join a coordinator as a runtime
│   └── join <link>
├── attach --session <session-id>
├── autofix-pr <command>
│   ├── prepare <pr>
│   ├── snapshot <pr>
│   ├── ci-log <pr> <run-id>
│   ├── push <pr>
│   ├── sync <pr>
│   ├── reply <pr> <plan>
│   ├── rerun <pr> <run-id>
│   ├── schedule <pr>
│   ├── fix-start <pr>
│   ├── fix-end <pr>
│   ├── status [pr]
│   └── cleanup <pr>
├── auth                                   Configure authentication (removed)
├── batch <command>
│   ├── run <plan>
│   ├── collect <task-id>
│   ├── retry <task-id>
│   ├── cancel <task-id>
│   ├── list
│   ├── check
│   └── clean <task-id>
├── board <command>
│   ├── show
│   ├── task <subject>
│   ├── claim <id>
│   ├── done <id>
│   ├── ask <to> <question>
│   ├── answer <id> <answer>
│   ├── decline <id> <reason>
│   └── prune
├── channel <command>
│   ├── start [name]
│   ├── stop
│   ├── status
│   ├── reload
│   ├── set <names..>
│   ├── pairing
│   │   ├── list <name>
│   │   └── approve <name> <code>
│   └── configure-weixin [action]
├── extensions <command>
│   ├── install <source>
│   ├── uninstall <name>
│   ├── list
│   ├── update [<name>]
│   ├── disable <name>
│   ├── enable <name>
│   ├── link <path>
│   ├── new <path> [template]
│   ├── settings <command>
│   │   ├── set <name> <setting>
│   │   └── list <name>
│   └── sources <command>
│       ├── add <source>
│       ├── remove <name>
│       ├── list
│       └── update <name>
├── hooks                                  (no separate help available)
├── mcp
│   ├── add <name> <commandOrUrl> [args...]
│   ├── remove <name>
│   ├── list
│   ├── reconnect [server-name]
│   ├── approve [name]
│   └── reject [name]
├── memory
│   └── import <codex>
├── review <command>
│   ├── run [target]
│   ├── parse-args [raw]
│   ├── match-remote
│   ├── meta [pr_number]
│   ├── issue-context <pr_number>
│   ├── fetch-diff <pr_number>
│   ├── comment-body <id>
│   ├── fetch-pr <pr_number> <owner_repo>
│   ├── capture-local
│   ├── capture-tui
│   ├── plan-diff <diff_path>
│   ├── cache-commit
│   ├── repo-context
│   ├── pr-context <pr_number> <owner_repo>
│   ├── comment-status <pr_number> <owner_repo>
│   ├── load-rules <base_ref>
│   ├── agent-prompt
│   ├── emit-workflow
│   ├── build-test
│   ├── base-tree
│   ├── scratch-tree
│   ├── test-delta
│   ├── fix-delta
│   ├── drive
│   ├── ab-drive
│   ├── mock-provider
│   ├── extract-step
│   ├── script-lint
│   ├── dedup-candidates
│   ├── revert-hunk
│   ├── resolve-anchors
│   ├── check-coverage
│   ├── cost-ledger
│   ├── presubmit <pr_number> <commit_sha> <owner_repo> <out_path>
│   ├── test-efficacy <report>
│   ├── test-plan
│   ├── findings
│   ├── recover-findings
│   ├── publish-assets
│   ├── compose-review
│   ├── save-artifact
│   ├── submit
│   ├── cleanup <target>
│   └── watch-repo
├── sandbox [cmd...]
├── serve
├── daemon <command>
│   ├── start
│   ├── status
│   ├── logs
│   ├── stop
│   ├── restart
│   ├── token
│   └── link
│       ├── grant <label>
│       ├── revoke <label>
│       └── list
├── sessions <command>
│   ├── list
│   ├── ps
│   └── controllers
│       ├── add
│       ├── list
│       └── remove <id>
└── update
```

Totals: 138 commands (1 root + 17 depth-1 + 106 depth-2 + 14 depth-3).

## 7. Detailed command reference

Conventions: for leaves whose only options are **[std]**, the option line says so. Positional/option details are quoted or condensed from each command's own captured help. `qwen review`'s 44 internal helpers are individually listed.

### qwen (root)

- Purpose: "Qwen Code - Launch an interactive CLI, use -p/--prompt for non-interactive mode". Default command `qwen [query..]` — "Launch Qwen Code CLI"; positional `query` = "Positional prompt. Defaults to one-shot; use -i/--prompt-interactive for interactive."
- Options: identical to the complete Global options table above (63 options).
- Children: `agents`, `attach`, `autofix-pr`, `auth`, `batch`, `board`, `channel`, `extensions`, `hooks`, `mcp`, `memory`, `review`, `sandbox`, `serve`, `daemon`, `sessions`, `update`.
- Notes: no aliases advertised; `-p/--prompt` deprecated in favor of the positional prompt; `qwen help <sub>` is auth-gated (exit 1 without a configured auth type, captured stderr).

### qwen agents

- Purpose: "Session agents: join a coordinator as a runtime". Child: `join`. Options: **[std]**.

### qwen agents join

- Purpose: "Join a coordinator as an Agent Host from the running local qwen serve (no restart)". Positional: `link` — "The join link shown by the coordinator" (required).
- Options: **[std]** plus `--daemon-url` ("Local daemon base URL (default: $QWEN_DAEMON_URL or http://127.0.0.1:4170)"), `--token` ("Local daemon bearer token (default: $QWEN_SERVER_TOKEN or $QWEN_DAEMON_TOKEN)"), `--workspace` ("Workspace on the local daemon that joins (default: current directory)"), `--allow-http` ("Allow a plain-HTTP coordinator outside loopback (trusted networks only)").

### qwen attach

- Purpose: "Attach a terminal to a running daemon session". Root usage shows it as `qwen attach --session <session-id>`.
- Options: **[std]** plus `-v/--version`, `--port` ("Daemon port; required when more than one is registered"), `--session` ("Daemon session id to attach to", **required**), `--workspace` ("Workspace containing the session; required for a secondary workspace"), `--token` ("Bearer token; prefer QWEN_SERVER_TOKEN").

### qwen autofix-pr

- Purpose: "Internal helpers used by the /autofix-pr skill (PR worktree setup, change snapshot and its gate probe, CI logs, guarded push, replies, re-runs, the scheduled task, background fixes, status, cleanup)". Children: the 12 listed below. Options: **[std]**.

### qwen autofix-pr prepare

- Purpose: "Check that a PR can be watched and pushed to, then create its worktree and state file (re-running resumes an existing watch)". Positional: `pr` (number, required). Options: **[std]** plus `--repo`, `--host`, `--take-over`, `--in-place`, `--watch`.

### qwen autofix-pr snapshot

- Purpose: "Read a PR and print what changed since the last check, plus the next action (stop, resync, fix or wait); with --gate, print only new transitions and nothing when quiet". Positional: `pr` (number, required). Options: **[std]** plus `--repo`, `--host`, `--gate`, `--session`, `--task`.

### qwen autofix-pr ci-log

- Purpose: "Save the tail of a GitHub Actions run's failed job logs to a file and print its path". Positionals: `pr` (number, required), `run-id` (number, required). Options: **[std]** plus `--lines`, `--task`.

### qwen autofix-pr push

- Purpose: "Push the worktree's commits to the PR branch: fast-forward only, leased on the known head, never to the default branch". Positional: `pr` (number, required). Options: **[std]** plus `--task`, `--snapshot-round`.

### qwen autofix-pr sync

- Purpose: "Adopt a PR head pushed by someone else: fast-forward the worktree to it, say what to merge first, or follow a rewritten history". Positional: `pr` (number, required). Options: **[std]** plus `--discard`, `--task`.

### qwen autofix-pr reply

- Purpose: "Post a round's replies from a plan file and record the comments, failed checks and conflict it handled". Positionals: `pr` (number, required), `plan` ("Path of the reply plan (JSON)", required). Options: **[std]** plus `--post`, `--resolve`, `--task`.

### qwen autofix-pr rerun

- Purpose: "Re-run a run's failed jobs once per check and head, for a failure judged to be infrastructure". Positionals: `pr` (number, required), `run-id` (number, required). Options: **[std]** plus `--task`.

### qwen autofix-pr schedule

- Purpose: "Record a watch's scheduled task and print its cron, gate and prompt for cron_create". Positional: `pr` (number, required). Options: **[std]** plus `--every`, `--reply`, `--resolve`, `--instructions`, `--again`.

### qwen autofix-pr fix-start

- Purpose: "Open the attempt of a background fix agent (run by the session as it launches the agent)". Positional: `pr` (number, required). Options: **[std]** plus `--attempt`.

### qwen autofix-pr fix-end

- Purpose: "Claim a background fix's attempt once its agent ended, and print what the rest of the round needs". Positional: `pr` (number, required). Options: **[std]** plus `--attempt`, `--task`, `--abandon`.

### qwen autofix-pr status

- Purpose: "List this clone's watches from their files: head, pushes, owning session, last check and round, and what needs a human". Positional: `pr` (number, optional — "Only this PR"). Options: **[std]** plus `--work`.

### qwen autofix-pr cleanup

- Purpose: "End a watch: remove its worktree, branch and state file unless the worktree holds unpushed work". Positional: `pr` (number, required). Options: **[std]** plus `--force`, `--take-over`.

### qwen auth

- Purpose: "Configure authentication (removed)" — the command is explicitly labelled removed in its own help. Options: **[std]**. No children, no positionals. (The root option `--auth-type` with choices `openai`, `openai-responses`, `anthropic`, `qwen-oauth`, `qwen-subscription`, `gemini`, `vertex-ai` is the captured CLI-side auth selection.)

### qwen batch

- Purpose: "Run many independent requests through the DashScope Batch API". Children: `run`, `collect`, `retry`, `cancel`, `list`, `check`, `clean`. Options: **[std]**.

### qwen batch run

- Purpose: "Run an agent-prepared batch plan: assemble requests, submit, record the task". Positional: `plan` ("Plan JSON (usually written by the /batch-api skill): shared rules + source/target items", required). Options: **[std]** plus `--dry-run`, `--expect`.

### qwen batch collect

- Purpose: "Collect a workflow task: reconcile, download, validate, and deliver results". Positional: `task-id` ("Task id printed by `qwen batch run`", required). Options: **[std]** plus `--wait`, `--timeout`.

### qwen batch retry

- Purpose: "Resubmit only the failed items of a workflow task". Positional: `task-id` (required). Options: **[std]** plus `--max-output-tokens`.

### qwen batch cancel

- Purpose: "Cancel a workflow task's active batch (already-completed requests are still billed)". Positional: `task-id` (required). Options: **[std]**.

### qwen batch list

- Purpose: "List all recorded workflow tasks with their project". Options: **[std]**.

### qwen batch check

- Purpose: "Verify credentials and the Batch route, and show the settings a run would freeze (no billed request)". Options: **[std]**.

### qwen batch clean

- Purpose: "Delete a workflow task's local record (cancels nothing; refuses while a batch may be running)". Positional: `task-id` (required). Options: **[std]** plus `--force`.

### qwen board

- Purpose: "Share work with other agents through a board". Children: `show`, `task`, `claim`, `done`, `ask`, `answer`, `decline`, `prune`.
- Options: **[std]** plus `--board` ("Board name"), `--as` ("Declared actor name"), `--json` ("Emit JSON"). The three board-specific options repeat on every child below.

### qwen board show

- Purpose: "Print the board once". Options: **[std]** plus `--board`, `--as`, `--json`.

### qwen board task

- Purpose: "Create a task". Positional: `subject` (required). Options: **[std]** plus `--board`, `--as`, `--json`, `--owner`.

### qwen board claim

- Purpose: "Take ownership of a task". Positional: `id` (required). Options: **[std]** plus `--board`, `--as`, `--json`.

### qwen board done

- Purpose: "Complete a task you own". Positional: `id` (required). Options: **[std]** plus `--board`, `--as`, `--json`, `--note`.

### qwen board ask

- Purpose: "Ask another actor a question". Positionals: `to` (required), `question` (required). Options: **[std]** plus `--board`, `--as`, `--json`, `--about`, `--wait`, `--timeout`, `--ttl`.

### qwen board answer

- Purpose: "Answer an ask addressed to you". Positionals: `id` (required), `answer` (required). Options: **[std]** plus `--board`, `--as`, `--json`.

### qwen board decline

- Purpose: "Decline an ask addressed to you". Positionals: `id` (required), `reason` (required). Options: **[std]** plus `--board`, `--as`, `--json`.

### qwen board prune

- Purpose: "Remove settled items older than a cutoff". Options: **[std]** plus `--board`, `--as`, `--json`, `--older-than`.

### qwen channel

- Purpose: "Manage messaging channels (Telegram, Discord, etc.)". Children: `start`, `stop`, `status`, `reload`, `set`, `pairing`, `configure-weixin`. Options: **[std]**.

### qwen channel start

- Purpose: "Start channels (all if no name given, or a single named channel)". Positional: `name` ("Channel name (omit to start all configured channels)", optional). Options: **[std]**.

### qwen channel stop

- Purpose: "Stop the running channel service". Options: **[std]** plus `--daemon-url`, `--token`, `--timeout`.

### qwen channel status

- Purpose: "Show channel service status". Options: **[std]** plus `--daemon-url`, `--token`, `--timeout`.

### qwen channel reload

- Purpose: "Reload the daemon-managed channel worker so it re-reads settings.json". Options: **[std]** plus `--daemon-url`, `--token`, `--timeout`.

### qwen channel set

- Purpose: "Set the channel selection for a running qwen serve daemon". Positional: `names` ("Channel names, or the single value \"all\"", array, required, default `[]`). Options: **[std]** plus `--daemon-url`, `--token`, `--timeout`.

### qwen channel pairing

- Purpose: "Manage DM and group pairing requests". Children: `list`, `approve`. Options: **[std]**.

### qwen channel pairing list

- Purpose: "List pending pairing requests for a channel". Positional: `name` ("Channel name", required). Options: **[std]** plus `--cwd`.

### qwen channel pairing approve

- Purpose: "Approve a pending pairing request". Positionals: `name` ("Channel name", required), `code` ("Pairing code", required). Options: **[std]** plus `--cwd`.

### qwen channel configure-weixin

- Purpose: "Configure WeChat channel (login via QR code)". Positional: `action` ("\"clear\" to remove stored credentials, omit to login", optional). Options: **[std]**.

### qwen extensions

- Purpose: "Manage Qwen Code extensions." Children: `install`, `uninstall`, `list`, `update`, `disable`, `enable`, `link`, `new`, `settings`, `sources`. Options: **[std]**.

### qwen extensions install

- Purpose: "Installs an extension from a git repository URL, local path or archive, archive URL, npm package (name or @scope/name), or claude marketplace (marketplace-url:plugin-name)." Positional: `source` (required).
- Options: **[std]** plus `--ref` ("The git ref to install from."), `--auto-update`, `--pre-release`, `--registry` ("Custom npm registry URL (only for npm extensions)."), `--consent` ("Acknowledge the security risks of installing an extension and skip the confirmation prompt.", default `false`; **unsafe** — skips a security confirmation), `--scope` ("The scope to install the extension in: \"user\" (global, default) or \"project\" (current workspace only).", choices `user`/`project`/`workspace`; no default value shown).

### qwen extensions uninstall

- Purpose: "Uninstalls an extension." Positional: `name` ("The name or source path of the extension to uninstall.", required). Options: **[std]**.

### qwen extensions list

- Purpose: "Lists installed extensions." Options: **[std]**.

### qwen extensions update

- Purpose: "Updates all extensions or a named extension to the latest version." Positional: `name` (optional). Options: **[std]** plus `--all` ("Update all extensions.").

### qwen extensions disable

- Purpose: "Disables an extension." Positional: `name` (required). Options: **[std]** plus `--scope`.

### qwen extensions enable

- Purpose: "Enables an extension." Positional: `name` (required). Options: **[std]** plus `--scope`.

### qwen extensions link

- Purpose: "Links an extension from a local path. Updates made to the local path will always be reflected." Positional: `path` (required). Options: **[std]**.

### qwen extensions new

- Purpose: "Create a new extension from a boilerplate example." Positionals: `path` (required), `template` (optional; choices: `agent`, `commands`, `context`, `mcp-server`, `skills`, `starter` — a different template set from gemini's). Options: **[std]**.

### qwen extensions settings

- Purpose: "Manage extension settings." Children: `set`, `list`. Options: **[std]**.

### qwen extensions settings set

- Purpose: "Set a specific setting for an extension." Positionals: `name` (required), `setting` ("The setting to configure (name or env var).", required). Options: **[std]** plus `--scope`.

### qwen extensions settings list

- Purpose: "List all settings for an extension." Positional: `name` (required). Options: **[std]**.

### qwen extensions sources

- Purpose: "Manage marketplace sources for discovering extensions." Children: `add`, `remove`, `list`, `update`. Options: **[std]**.

### qwen extensions sources add

- Purpose: "Adds a marketplace source (Claude format)." Positional: `source` ("The marketplace source to add: owner/repo (GitHub), a git or https URL, or a local path.", required). Options: **[std]**.

### qwen extensions sources remove

- Purpose: "Removes a marketplace source." Positional: `name` ("The name of the marketplace to remove.", required). Options: **[std]**.

### qwen extensions sources list

- Purpose: "Lists configured marketplace sources." Options: **[std]**.

### qwen extensions sources update

- Purpose: "Re-fetches a marketplace source and its plugin listing." Positional: `name` ("The name of the marketplace to update.", required). Options: **[std]**.

### qwen hooks

- Purpose (from root help only): "Manage Qwen Code hooks (use /hooks in interactive mode)."
- Status: **no separate help available** — `qwen hooks --help` and `qwen hooks -h` both exit 0 with empty stdout/stderr (captured); `qwen help hooks` exits 1 with captured auth stderr. No subcommands or options were discoverable without launching the interactive mode (not attempted, per safety rules).

### qwen mcp

- Purpose: "Manage MCP servers". Usage: `qwen mcp <command>`. Children: `add`, `remove`, `list`, `reconnect`, `approve`, `reject`. No options block of its own in captured help.

### qwen mcp add

- Usage: `qwen mcp add [options] <name> <commandOrUrl> [args...]`. Positionals: `name` (required), `commandOrUrl` ("Command (stdio) or URL (sse, http)", required).
- Options (captured):

| Option | Arguments | Description | Default | Notes |
|---|---|---|---|---|
| `-s, --scope` | choice | Configuration scope (user or project) | `user` | choices: `user`, `project` — gemini defaults to `project`, qwen to `user` |
| `-t, --transport` | choice | Transport type (stdio, sse, http). Auto-detected from URL if not specified. | Unknown (auto-detected) | choices: `stdio`, `sse`, `http`; no `--type` alias (gemini has one) |
| `-e, --env` | array | Set environment variables (e.g. -e KEY=value) | Unknown | |
| `-H, --header` | array | Set HTTP headers for SSE and HTTP transports (e.g. -H "X-Api-Key: abc123" -H "Authorization: Bearer abc123") | Unknown | |
| `--timeout` | number | Set connection timeout in milliseconds | Unknown | |
| `--trust` | flag | Trust the server (bypass its tool call confirmations in a trusted workspace) | Unknown | **unsafe** — wording differs from gemini's "bypass all tool call confirmation prompts" |
| `--description` | string | Set the description for the server | Unknown | |
| `--include-tools` | array | A comma-separated list of tools to include | Unknown | |
| `--exclude-tools` | array | A comma-separated list of tools to exclude | Unknown | |
| `--oauth-client-id` | string | OAuth client ID for MCP server authentication | Unknown | qwen-only |
| `--oauth-client-secret` | string | OAuth client secret for MCP server authentication | Unknown | qwen-only |
| `--oauth-redirect-uri` | string | OAuth redirect URI (e.g., https://your-server.com/oauth/callback). Defaults to localhost for local setups. | Unknown | qwen-only |
| `--oauth-authorization-url` | string | OAuth authorization URL | Unknown | qwen-only |
| `--oauth-token-url` | string | OAuth token URL | Unknown | qwen-only |
| `--oauth-scopes` | array | OAuth scopes (comma-separated) | Unknown | qwen-only |
| `-h, --help` | flag | Show help | — | |

### qwen mcp remove

- Usage: `qwen mcp remove [options] <name>`. Positional: `name` (required). Options: `-s, --scope` (choices `user`/`project`, default `user`), `-h/--help`.

### qwen mcp list

- Purpose: "List all configured MCP servers". Options: `-h/--help` only. (Live listing not executed.)

### qwen mcp reconnect

- Usage: `qwen mcp reconnect [options] [server-name]`. Positional: `server-name` ("Name of the server to reconnect", optional). Options: `-a, --all` ("Reconnect all configured servers", default `false`), `-h/--help`. (qwen-only command; not in gemini's mcp.)

### qwen mcp approve

- Usage: `qwen mcp approve [options] [name]`. Positional: `name` ("Name of the gated server to approve", optional). Options: `--all` ("Approve all gated servers in this workspace", default `false`), `-h/--help`. (qwen-only.)

### qwen mcp reject

- Usage: `qwen mcp reject [options] [name]`. Positional: `name` ("Name of the gated server to reject", optional). Options: `--all` ("Reject all gated servers in this workspace", default `false`), `-h/--help`. (qwen-only.)

### qwen memory

- Purpose: "Preview and import external memories". Usage: `qwen memory <command>`. Child: `import`.

### qwen memory import

- Purpose: "Preview Codex memory; explicitly confirm selected sections to consolidate". Positional: `codex` ("External memory source", **required**, choices: `codex` — so the leaf is always invoked as `qwen memory import codex`; `qwen memory import codex --help` prints the identical help).
- Options (captured): `--source` ("Codex memories directory"), `--dry-run` ("Offline preview; no model or memory writes", default `false`), `--json` (default `false`; no description line printed), `--apply` ("Authorize model consolidation of an explicit selection", default `false`), `--selection` ("JSON array of {id, scope: project|user}"), `--idempotency-key` ("Stable caller key for this selection"), `--retry` ("Retry unfinished items of this submitted batch", default `false`), `-h/--help`.

### qwen review

- Purpose: "Run a review non-interactively (`run`), plus the internal helpers used by the /review skill (PR worktree setup, context fetch, rules loading, presubmit checks, cleanup)". 44 children (all captured with `--help`). Options: **[std]**.

### qwen review run

- Purpose: "Run a full /review non-interactively and print the verdict (machine-readable with --json)". Positional: `target` ("What to review: a PR number, a PR URL, or a file path; omit to review the local working tree", optional).
- Options: **[std]** plus `--effort` ("The review effort. Defaults to the skill default for the target (high for a PR, medium locally).", choices `low`/`medium`/`high`), `--comment` ("Authorise posting the review to GitHub (PR targets only) — same meaning as `/review <pr> --comment`", default `false`), `--resume` ("Continue an interrupted review of this PR when its on-disk state still matches…", default `false`), `--json` ("Print the full result as JSON on stdout", default `false`), `--fail-on` ("Exit 3 when the review completes with this outcome — lets CI gate on the verdict without parsing output", choices `none`/`request-changes`, default `none`), `--timeout-minutes` ("Terminate the review after this long without a verdict (exit 1)…", number, default `120`), `--approval-mode` ("Approval mode for the child CLI. The default is yolo: headless runs cannot answer confirmation prompts, and anything still unapproved would be auto-denied mid-review.", choices `plan`/`default`/`auto-edit`/`auto`/`yolo`, **default `yolo`**), `--quiet` ("Suppress the child CLI progress stream on stderr").
- Notes: the child CLI it spawns defaults to **yolo** approval — quoted effect above; treat unattended reviews with this default as auto-approving all tools for the child run.

### qwen review parse-args

- Purpose: "Parse the /review skill argument string (--comment, --fix, --resume, --effort, --severity-floor, --topology, target disambiguation) and emit the verdict as JSON; pass the string on stdin via --stdin (a positional that begins with a dash never reaches this handler — yargs rejects it as an unknown flag)". Positional: `raw` (optional, see caveat). Options: **[std]** plus `--stdin`, `--out`.

### qwen review match-remote

- Purpose: "Print the git remote whose URL matches an owner/repo by exact host + owner/repo equality (exit 6 when none, exit 7 when several)". Options: **[std]** plus `--owner`, `--repo`, `--host`, `--group-path`.

### qwen review meta

- Purpose: "Print the review platform identity facts for this repository (and, with a PR number, its live head SHA and URL) as one JSON object". Positional: `pr_number` (number, optional). Options: **[std]** plus `--repo`, `--host`.

### qwen review issue-context

- Purpose: "Fetch a PR's closing issues (title, body, comments — each from its own repository) and render them as one Markdown evidence file". Positional: `pr_number` (number, required). Options: **[std]** plus `--repo`, `--host`, `--issue`, `--out`.

### qwen review fetch-diff

- Purpose: "Write a PR's full unified diff to a file". Positional: `pr_number` (number, required). Options: **[std]** plus `--repo`, `--host`, `--out`.

### qwen review comment-body

- Purpose: "Print one comment body — the fetch a pr-context truncation note names". Positional: `id` (number, required). Options: **[std]** plus `--kind`, `--pr`, `--repo`, `--host`, `--out`.

### qwen review fetch-pr

- Purpose: "Prepare a PR review worktree: clean stale state, fetch the PR HEAD, create a worktree, and write a JSON state report". Positionals: `pr_number` (string, required), `owner_repo` ("GitHub \"owner/repo\"", required). Options: **[std]** plus `--remote`, `--out`, `--host`, `--max-chunk-lines`, `--resume`, `--effort`, `--deadline`, `--since`, `--since-model`.

### qwen review capture-local

- Purpose: "Capture staged + unstaged + untracked changes as one diff and partition it into review chunks". Options: **[std]** plus `--out`, `--file`, `--target`, `--untracked`, `--effort`, `--deadline`, `--cache`.

### qwen review capture-tui

- Purpose: "Run a command in a throwaway PRIVATE tmux server and capture what it rendered — .ans always, .png when freeze is available — as evidence for rendering claims". Options: **[std]** plus `--command`, `--cwd`, `--cols`, `--rows`, `--settle-ms`, `--until`, `--ready`, `--keys`, `--out`, `--timeout-ms`.

### qwen review plan-diff

- Purpose: "Partition a captured diff file into review chunks and write the plan as JSON". Positional: `diff_path` (required). Options: **[std]** plus `--out`, `--pr`, `--repo`, `--host`, `--max-chunk-lines`, `--effort`, `--deadline`.

### qwen review cache-commit

- Purpose: "Promote a capture's cache candidate into .qwen/review-cache/, merged with the round's ledger". Options: **[std]** plus `--candidate`, `--ledger`, `--out`, `--state-id`.

### qwen review repo-context

- Purpose: "Attach bounded repository-specific context to a review plan". Options: **[std]** plus `--plan`, `--worktree`, `--out`.

### qwen review pr-context

- Purpose: "Fetch PR metadata + existing comments and emit a Markdown context file for review agents". Positionals: `pr_number` (string, required), `owner_repo` (required). Options: **[std]** plus `--out`, `--host`.

### qwen review comment-status

- Purpose: "Emit a per-thread status index for a PR's existing inline comments (anchor validity, code drift since each comment, replies, blocker signal)". Positionals: `pr_number` (string, required), `owner_repo` (required). Options: **[std]** plus `--out`, `--host`.

### qwen review load-rules

- Purpose: "Read project review rules from the base branch (.qwen/review-rules.md, .github/copilot-instructions.md, AGENTS.md, QWEN.md) and write a combined Markdown file". Positional: `base_ref` (required; help notes "Loading from the base branch (not the PR branch) prevents a malicious PR from injecting bypass rules."). Options: **[std]** plus `--out`.

### qwen review agent-prompt

- Purpose: "Build a review agent's launch prompt from the plan… Exit codes: 0 built; 4 … termination rules …; 5 the reverse audit CONVERGED…". Options: **[std]** plus `--plan`, `--role`, `--chunk`, `--file`, `--all-chunks`, `--roster`, `--batch`, `--whole-diff`, `--rules`, `--findings`, `--hunks`, `--round`.

### qwen review emit-workflow

- Purpose: "Emit a review roster or selected batch as a runnable workflow script, so it is dispatched by code instead of hand-launched". Options: **[std]** plus `--plan`, `--rules`, `--batch`.

### qwen review build-test

- Purpose: "Build the workspaces the diff changes (and what they compile against), test those plus their dependents, with a deadline the commands can actually meet". Options: **[std]** plus `--plan`, `--worktree`, `--out`, `--timeout`, `--budget`, `--install`, `--build-only`, `--resume`.

### qwen review base-tree

- Purpose: "Build the PR's merge base in a sibling worktree, so a claim about changed behaviour can be measured against the code as it stood before". Options: **[std]** plus `--plan`, `--worktree`, `--out`, `--timeout`, `--install`.

### qwen review scratch-tree

- Purpose: "Create this agent's own throwaway worktree at the commit under review, so probes, mutants and candidate fixes never touch the shared review worktree other agents are reading". Options: **[std]** plus `--worktree`, `--label`, `--fetched-sha`, `--standalone`, `--out`.

### qwen review test-delta

- Purpose: "Rerun the PR side's failed test commands on the base tree and report which failing files are the PR's own (net-new) vs pre-existing (shared)". Options: **[std]** plus `--report`, `--baseline`, `--plan`, `--pr-worktree`, `--out`, `--timeout`.

### qwen review fix-delta

- Purpose: "Record the working tree before `--fix` edits it (--snapshot), then diff the tree against that record after the edits (--since): the hunks the fix applied, for the Step 6B fix audit. Never writes the user's index or the stash." Options: **[std]** plus `--snapshot`, `--since`, `--out`.

### qwen review drive

- Purpose: "Start something, wait until it is really up, drive it, and capture what it did — readiness polled rather than slept on, completion proven by a sentinel, cleanup guaranteed". Options: **[std]** plus `--script`, `--cwd`, `--ready`, `--ready-timeout`, `--timeout`, `--server`, `--capture`, `--out`.

### qwen review ab-drive

- Purpose: "Drive the SAME script against two trees (PR arm and base arm) and report the paired captures…". Options: **[std]** plus `--script`, `--arm-a`, `--arm-b`, `--ready`, `--ready-timeout`, `--timeout`, `--shared`, `--shared-ready`, `--shared-ready-timeout`, `--shared-once`, `--shared-cwd`, `--server`, `--out`.

### qwen review mock-provider

- Purpose: "Serve OpenAI (/v1/chat/completions) and Anthropic (/v1/messages) endpoints for the review to drive the real product against, recording every request as JSONL — the protocol is provided, the answers are yours…". Options: **[std]** plus `--responder`, `--log`, `--ttl`, `--out`.

### qwen review extract-step

- Purpose: "Extract one workflow step's run: script, verbatim, into an executable — with its env and ${{ }} stub list as metadata". Options: **[std]** plus `--workflow`, `--job`, `--step`, `--out`.

### qwen review script-lint

- Purpose: "Run shellcheck/actionlint/hadolint over the executable scripts a diff changed, filtered to the changed lines; the evidence is what the linters say". Options: **[std]** plus `--plan`, `--worktree`, `--diff`, `--out`.

### qwen review dedup-candidates

- Purpose: "Drop pooled review candidates that restate entries the carried ledger already holds (posted findings and deferrals), before any verifier is spent on them…". Options: **[std]** plus `--plan`, `--candidates`.

### qwen review revert-hunk

- Purpose: "List the diff's hunks (--list), or apply exactly one in reverse in a tree — the \"is this change load-bearing?\" mutation, done by git instead of by hand". Options: **[std]** plus `--diff`, `--list`, `--hunk`, `--tree`, `--out`.

### qwen review resolve-anchors

- Purpose: "Compute each finding's diff line from its quoted code snippet (never trust an agent's line number)". Options: **[std]** plus `--diff`, `--input`, `--out`.

### qwen review check-coverage

- Purpose: "Prove the diff was read, from the harness's own per-agent transcripts (not from any file the caller writes)". Options: **[std]** plus `--plan`, `--out`.

### qwen review cost-ledger

- Purpose: "Aggregate this review's model-call cost from the harness's usage records". Options: **[std]** plus `--plan`, `--out`.

### qwen review presubmit

- Purpose: "Pre-submission checks for /review Step 7 (self-PR detection, CI status, existing-comments classification)". Positionals: `pr_number`, `commit_sha` ("PR HEAD commit SHA"), `owner_repo` ("Target coordinate: GitHub \"owner/repo\" or Aone \"group/project\""), `out_path` ("Output JSON path (will be overwritten)") — all required. Options: **[std]** plus `--host`, `--new-findings`.

### qwen review test-efficacy

- Purpose: "Check whether the diff's new tests actually gate its new behaviour (unreachable + revert probe + statement-deletion mutants + per-hunk probes)". Positional: `report` ("Path to the fetch-pr / plan-diff report JSON", required). Options: **[std]** plus `--worktree`, `--base`, `--out`.

### qwen review test-plan

- Purpose: "Rule on the PR Test Plan's checkable claims (paths, npm scripts, test counts) against the reviewed tree". Options: **[std]** plus `--plan`, `--pr`, `--repo`, `--worktree`, `--build-test`, `--out`, `--host`.

### qwen review findings

- Purpose: "Validate and canonicalize the review's findings into a JSON artifact, and — with --outcomes — record what happened to each one after --fix (refusing any ledger that does not account for every finding)". Options: **[std]** plus `--input` ("JSON array of findings written by the review…", required), `--out`, `--outcomes`, `--test-delta`, `--to-anchors`, `--print`.

### qwen review recover-findings

- Purpose: "Recover the certified agent results of an interrupted review run from the harness transcripts, for a resumed run to read back". Options: **[std]** plus `--plan`, `--out`.

### qwen review publish-assets

- Purpose: "Publish review evidence images to the user-designated assets repository (QWEN_REVIEW_ASSETS_REPO) and emit commit-pinned URLs — gated on the same authorisation as submit". Options: **[std]** plus `--pr`, `--reviewed-repo`, `--files`, `--findings`, `--findings-out`, `--out`, `--host`, `--user-authorized`, `--skill-args`.

### qwen review compose-review

- Purpose: "Compute the review event and body from the drafted comments and run states (the Step 7 invariant, as code); reads the state JSON from --input or stdin". Options: **[std]** plus `--input`, `--comments`, `--out`, `--host`, `--pr`, `--repo`, `--skill-args`.

### qwen review save-artifact

- Purpose: "Create a durable versioned code-review JSON document from canonical review artifacts". Options: **[std]** plus `--findings`, `--composed`, `--report`, `--target`, `--effort`, `--out`, `--workspace-root`.

### qwen review submit

- Purpose: "Post the review to the pull request — GitHub via gh, Aone Code via a1 — the ONLY write in this skill. Refuses unless the run is authorised to publish."
- Options: **[std]** plus `--pr` ("PR number", number, required), `--repo` ("<owner>/<repo> to post to", required), `--review` ("Path to the review JSON (commit_id / comments / state)…", required), `--skill-args` ("Path to the CLI-written record of the review's invocation arguments (defaults to .qwen/tmp/qwen-skill-args-review.txt). Its `--comment` — or the standing `review.comment` setting — is what authorises a post…"), `--user-authorized` ("Pass ONLY when the user asked, in a message they typed this session, for this review to be published. Never infer it.", default `false`), `--comment-only` ("Authorized CI only: publish a new COMMENT review, never APPROVE or thread mutations.", default `false`), `--prev-reviews` ("Authorized CI only: path to prior own-account PR reviews JSON for cross-round ledger continuity."), `--host` ("The host the target lives on. SELECTS the platform the write lands on…"), `--dry-run` ("Check authorisation and payload consistency, then stop.", default `false`).

### qwen review cleanup

- Purpose: "Post-review cleanup: remove worktree, branch ref, and per-target temp files". Positional: `target` ("Review target — \"pr-<n>\" for a PR review, \"local\" for an uncommitted review, or a filename for a file review", required). Options: **[std]**.

### qwen review watch-repo

- Purpose: "Probe for a scheduled task gate: print the open PRs of a repository that were opened, pushed or marked ready since the last run, and nothing when none were". Options: **[std]** plus `--repo`, `--host`, `--limit`, `--author`, `--label`, `--review-requested`, `--exclude-drafts`, `--exclude-bots`, `--exclude-mine`.

### qwen sandbox

- Purpose: "Inspect tool confinement, verify it, or run one confined command". Positional: `cmd` (array, default `[]`).
- Options: **[std]** plus `-v/--version`, `--verify` (default `false`; no description line printed — examples say "Verify the kernel boundary"), `-s, --sandbox`, `--sandbox-image` (repeated from root).
- Captured examples: `qwen sandbox` — "Report the effective execution policy"; `qwen sandbox --verify` — "Verify the kernel boundary"; `qwen sandbox -- sh -c 'ls /'` — "Run one command confined".

### qwen serve

- Purpose: "Run Qwen Code as a local HTTP daemon (Stage 1 experimental: --http-bridge)". No children, no positionals.
- Options: **[std]** plus `-v/--version` and 73 serve-specific options (captured). Highlights (full list in the captured transcript record): `--port` (number, default `4170`), `--hostname` (default `"127.0.0.1"`; "Loopback … is auth-free; anything else requires a token"), `--profile` (choices `default`/`hosted-harness`, default `default`), `--managed` (default `false`; "requires Java 21"), `--token`, `--max-sessions` ("Defaults to 32…"), `--max-total-sessions`, `--load-admission` (default `true`), `--max-pending-prompts-per-session` (default `5`), `--workspace` (array), `--conversations-dir` ("defaults to ~/Documents/Qwen Code/Conversations"), `--max-connections` (default `256`), `--max-sse-connections`, `--require-auth` (default `false`; "Refuse to start without a bearer token, even on loopback…"), `--enable-session-shell` (default `false`), `--tls-cert`/`--tls-key`, `--experimental-lsp` (default `false`), `--restore-ask-user-question` (default `false`), `--channel` (array), `--web` (default `true`; "Use --no-web for an API-only daemon"), `--open` (default `false`), `--open-with-auth` (default `false`), `--token-qr`, `--local-control` (default `false`), `--local-control-address`, `--join`, `--agent-host-server`/`--agent-host-workspace-id`/`--agent-host-name`/`--agent-host-allow-http`, `--event-ring-size` (default `8000`), `--event-ring-max-bytes` (default `8388608`), `--compacted-replay-max-bytes` (default `4194304`), `--max-journal-events` ("Defaults to 10000 when unset"), `--max-journal-bytes` ("Defaults to 8388608 bytes when unset"), `--http-bridge` (default `true`), `--memory-budget-mb`, `--memory-pressure-mode` (choices `off`/`observe`, default `observe`), `--child-heap-mode` (choices `off`/`observe`/`admit`/`enforce`, default `observe`), `--mcp-client-budget`, `--mcp-budget-mode` (choices `enforce`/`warn`/`off`), `--allow-origin` (array), `--allow-private-auth-base-url` (default `false`), `--prompt-deadline-ms`, five `--experimental-managed*` flags ("Reserved experimental mode; not implemented and rejects startup"), `--managed-runtime-broker-url`/`--managed-runtime-broker-token`, `--writer-idle-timeout-ms` ("Default 60000 when unset"), `--channel-idle-timeout-ms`, `--initialize-timeout-ms` ("Default: 10000 (10 s)"), `--session-restore-timeout-ms` ("Default: 60000"), `--session-reap-interval-ms` ("Default: 60000"), `--session-idle-timeout-ms` ("Default: 1800000 (30 min)"), `--session-prompt-settled-close-grace-ms` ("Default: 0"), `--permission-response-timeout-ms` ("Default: 0"), `--external-tool-guard-mode` (choices `off`/`required`, default `off`), `--external-tool-guard-endpoint`, `--external-tool-guard-timeout-ms` ("Default: 3000"), `--rate-limit` ("Tiers: prompt (10/min), mutation (30/min), read (120/min). Health, heartbeat, SSE, and /acp are exempt."), `--rate-limit-prompt`/`--rate-limit-mutation`/`--rate-limit-read`/`--rate-limit-window-ms` (each "Requires --rate-limit").
- Notes: token/auth model is quoted in `--hostname`/`--token`/`--require-auth` help texts (captured).

### qwen daemon

- Purpose: "Inspect and control local qwen serve daemons". Children: `start`, `status`, `logs`, `stop`, `restart`, `token`, `link`. Options: **[std]**.

### qwen daemon start

- Purpose: "Start a local qwen serve daemon in the background". Options: **[std]** plus `--port`, `--hostname`, `--workspace`, `--conversations-dir`, `--web`, `--require-auth`, `--token`, `--save-token`, `--wait`, `--json`.

### qwen daemon status

- Purpose: "List local qwen serve daemons and their health". Options: **[std]** plus `--json`, `--prune`, `--detail`.

### qwen daemon logs

- Purpose: "Show or follow a local daemon log file". Options: **[std]** plus `--port`, `--follow`, `--lines`.

### qwen daemon stop

- Purpose: "Stop a local qwen serve daemon". Options: **[std]** plus `--port`, `--force`.

### qwen daemon restart

- Purpose: "Restart a local qwen serve daemon on its recorded port and workspaces". Options: **[std]** plus `--port`, `--token`, `--web`, `--require-auth`, `--force`.

### qwen daemon token

- Purpose: "Show or remove a persisted daemon bearer token". Options: **[std]** plus `--port`, `--json`, `--remove`.

### qwen daemon link

- Purpose: "Manage the grants that let other daemons start sub-sessions here". Children: `grant`, `revoke`, `list`. Options: **[std]** plus `--port`.

### qwen daemon link grant

- Purpose: "Let another daemon start sub-sessions here; prints the secret once". Positional: `label` ("A name for the daemon this grant is for", required). Options: **[std]** plus `--port`, `--workspace`.

### qwen daemon link revoke

- Purpose: "Revoke a grant; its next request is refused". Positional: `label` ("The grant to revoke", required). Options: **[std]** plus `--port`.

### qwen daemon link list

- Purpose: "List the grants other daemons hold". Options: **[std]** plus `--port`.

### qwen sessions

- Purpose: "Manage Qwen Code sessions". Children: `list`, `ps`, `controllers`. Options: **[std]**.

### qwen sessions list

- Purpose: "List sessions". Options: **[std]** plus `--json`, `--limit`.

### qwen sessions ps

- Purpose: "List registered and managed Qwen Code sessions". Options: **[std]** plus `--json`.

### qwen sessions controllers

- Purpose: "Manage the controller tokens that may drive your sessions". Children: `add`, `list`, `remove`. Options: **[std]**.

### qwen sessions controllers add

- Purpose: "Mint a controller token and print it once". Options: **[std]** plus `--label`, `--json`.

### qwen sessions controllers list

- Purpose: "List the controllers this Qwen home trusts". Options: **[std]** plus `--json`.

### qwen sessions controllers remove

- Purpose: "Revoke a controller by id". Positional: `id` ("The id shown by \"qwen sessions controllers list\"", required). Options: **[std]**.

### qwen update

- Purpose: "Check for Qwen Code updates and install if available". Options: **[std]** plus `-v/--version`, `--target-version` ("Install an exact version without querying npm").

## 8. Model and reasoning options

- `-m, --model` — captured at root ("Model", string); no default or choices stated in help → Default Unknown.
- `--fallback-model` — captured: "Fallback model(s) for capacity errors (429/503/529), repeatable or comma-separated (max 3)".
- `--advisor` — captured: "Advisor model selector for this session. Use \"off\" to disable native Advisor for this run."
- `--model` sub-selectors are interactive slash commands, docs-only: `/model`, `/model --fast <model-id>` (lighter model for prompt suggestions), `/model --voice <model-id>`, `/model --vision <model-id>`, `/model --compaction <model-id>` (chat compression), `/model --image <model-id>` (image generation); plus `/effort` ("Set reasoning effort for thinking-capable models … low/medium/high/xhigh/max; mapped & clamped per provider") and `/output-style` **[docs]**. A `/model-usage` slash command is **not found** in captured help or in the docs Commands page listing.
- System prompt control is captured: `--system-prompt` (override) and `--append-system-prompt` (append), combinable.
- Env vars named in captured help text: `QWEN_TLS_INSECURE` (via `--insecure`), `QWEN_SERVER_TOKEN`, `QWEN_DAEMON_TOKEN`, `QWEN_DAEMON_URL` (via `agents join`), `QWEN_DISABLED_SLASH_COMMANDS` (via `--disabled-slash-commands`), `QWEN_REVIEW_ASSETS_REPO` (via `review publish-assets`), `QWEN_CONVERSATIONS_DIR` (via `serve --conversations-dir`), `QWEN_HOSTED_HARNESS_CAPABILITY_DIGEST`, `QWEN_MANAGED_RUNTIME_BROKER_URL/TOKEN`, `QWEN_SERVE_PROMPT_DEADLINE_MS`, `QWEN_SERVE_WRITER_IDLE_TIMEOUT_MS` (via serve flags). No model-selection env var appears in any captured help (model provider/auth env config is docs-only **[docs]**).
- `qwen review run --effort` (choices low/medium/high) is a captured, task-scoped reasoning knob.
- `qwen auth` exists but is labelled "(removed)" (captured); auth selection at the CLI level is `--auth-type` with captured choices.

## 9. Permission and sandbox options

- `--approval-mode` — captured choices and meanings, quoted: "plan (Analyze only, do not modify files or execute commands), default (Require approval for file edits or shell commands), auto-edit (Automatically approve file edits), auto (LLM classifier auto-approves safe actions, blocks risky ones), yolo (Automatically approve all tools)". Default not stated in help (docs risk table: Plan lowest → Ask Permissions → Auto-Edit medium → Auto medium → YOLO highest **[docs]**).
- `-y, --yolo` — captured: "Automatically accept all actions (aka YOLO mode, see https://www.youtube.com/watch?v=xvFZjo5PgG0 for more details)?" default `false`. **Unsafe.** Docs' own words on the mode it selects: "YOLO Mode grants Qwen Code the highest permissions, automatically approving all tool calls including file editing and shell commands" and "Use YOLO Mode with caution: AI can execute any command with your terminal permissions" **[docs]**. It does not guarantee the safety of executed actions and provides no confinement by itself.
- `--allowed-tools` — captured: "Tools to allow, will bypass confirmation". **Unsafe** when populated; no deprecation note in qwen help (unlike gemini's, which is marked deprecated).
- `--exclude-tools` — captured at root ("Tools to exclude") — present here, unlike gemini 0.72.1 root.
- `--sandbox` / `--sandbox-image` / `qwen sandbox` / `qwen sandbox --verify` — captured; docs Sandboxing feature page **[docs]**. Sandbox is the documented confinement mechanism; `qwen sandbox` can verify the "kernel boundary".
- `--insecure` — captured warning: "WARNING: removes protection against man-in-the-middle attacks." **Unsafe**; equivalent to `QWEN_TLS_INSECURE=1`.
- MCP-scoped bypass: `qwen mcp add --trust` — captured: "Trust the server (bypass its tool call confirmations in a trusted workspace)". **Unsafe.**
- Consent bypass: `qwen extensions install --consent` — captured: "Acknowledge the security risks of installing an extension and skip the confirmation prompt." **Unsafe** in unattended contexts.
- Review-child-CLI bypass: `qwen review run --approval-mode` defaults to `yolo` (captured rationale quoted in the command reference). Treat unattended `qwen review run` as auto-approving all tools for its child CLI unless overridden (e.g. `--approval-mode plan` for read-only analysis).
- `--safe-mode` (captured) disables all customizations (context files, hooks, extensions, skills, MCP servers) — the documented troubleshooting tightening.
- Recommendation stance: for unattended runs, prefer `--approval-mode plan`/`default` plus sandbox and budgets (`--max-wall-time`, `--max-tool-calls`, `--max-session-turns`); do not recommend broad bypass (`--yolo`/`--approval-mode yolo`, `--allowed-tools`, `--trust`, `--consent`) as a default — the help and docs describe these as removing confirmation gates without any guarantee of safe outcomes.

## 10. Automation and structured output

- `-o, --output-format` — captured choices `text`, `json`, `stream-json` (no default in help); `--input-format` (choices `text`, `stream-json`, default `text`); `--include-partial-messages` (default `false`).
- Dual-output structured events: `--json-fd` and `--json-file` (captured, described above); schema-constrained headless output: `--json-schema` (captured: "headless mode only… Registers a synthetic `structured_output` tool; the session ends on the first valid call"). The docs "Dual Output" and "Structured Output" pages describe the same mechanisms **[docs]**.
- Remote/automation input: `--input-file` (bidirectional JSONL command sync, captured); `qwen serve` HTTP daemon (70 captured options incl. `--rate-limit*`, `--http-bridge` default `true`); `qwen attach`; `qwen daemon …`; `qwen agents join`. Docs: Daemon Mode and qwen-serve guide (experimental) **[docs]**.
- Telemetry — captured and extensive: six `--telemetry*` root options (all deprecated toward `telemetry.*` settings), repeated on every subcommand.
- Extensions/MCP/skills management (captured): `qwen extensions …` (10 children incl. `settings`/`sources` subtrees), `qwen mcp …` (6 children incl. qwen-only `reconnect`/`approve`/`reject`), `--mcp-config`, `--allowed-mcp-server-names`, `--disable-mcp-server`, `-e/-l` extension flags. Skills are managed through the interactive `/skills` command per docs **[docs]** (no `skills` CLI subcommand exists in qwen — not found).
- IDE integration: `--acp` (captured), `--experimental-lsp` (captured, default `false`), `--channel` choices include `VSCode`/`ACP`/`SDK`/`CI` (captured). Docs: integration pages **[docs]**.
- Checkpointing: **not found** in captured help (no `--checkpointing` flag); docs describe `/restore` (revert files to the checkpoint before a tool call) **[docs]**.
- Headless budgets for automation (captured): `--max-session-turns`, `--max-wall-time`, `--max-tool-calls`, `--max-subagent-depth`, `--json-schema`, `qwen review run --fail-on/--timeout-minutes`.
- Update automation: `qwen update --target-version` (captured).

## 11. Limitations and unknowns

- Confirmed-by-help: full 138-command tree; all option tables above; version `0.29.5` (captured `qwen --version`); `-p` deprecation; `qwen auth` removed; review `--approval-mode` default `yolo`; serve/daemon option defaults printed in help.
- Docs-only: slash commands (`/model` + sub-modes, `/effort`, `/approval-mode`, `/permissions`, `/mcp`, `/restore`, `/export`, `/plan`, `/skills`, `/memory`, `/remember`, `/trust`, …); `qwen serve --open` Web UI (experimental); Qwen Account/subscription auth flow; settings.json `approvalMode`/`telemetry.*`/`tools.sandboxImage` keys; channels feature matrix (Telegram/DingTalk/WeChat/WeCom/Feishu/QQ Bot/Email/GitHub).
- Not-found-in-help: any `/model-usage` command; `--checkpointing`; skills CLI subcommand; model-selection env var; interactive `/hooks` details (the `qwen hooks` CLI stub prints nothing).
- Help-failed: `qwen help hooks` (exit 1, auth-gated stderr captured). The generic `help` path requires a configured auth type in non-interactive mode.
- No-separate-help: `qwen hooks` (exit 0 with empty output on both `--help` and `-h`).
- Needs-testing / unknown: runtime default of `--approval-mode` at root (help states none; docs examples suggest settings-driven); exact `stream-json` event schema; `memory import --json` (flag captured but with no description text); `sandbox --verify` semantics beyond the example line; `qwen serve` live behavior (never started, per safety rules).
- Quirks observed: (1) `-p/--prompt` deprecated in favor of the positional prompt — inverted relative to gemini; (2) approval-mode value is `auto-edit` (hyphen) vs gemini's `auto_edit` (underscore); (3) `qwen mcp add --scope` defaults to `user` vs gemini's `project`; (4) `qwen hooks` swallows `--help` silently; (5) root help prints `qwen attach --session <session-id>` in the Commands block, i.e. a required option in the synopsis; (6) extensions `new` template sets differ entirely from gemini's (`agent, commands, context, mcp-server, skills, starter` vs `custom-commands, exclude-tools, hooks, mcp-server, policies, skills, themes-example`); (7) shared-fork ancestry is visible (mcp/extensions/yolo/ACP/screen-reader wording matches gemini) but qwen adds auth-type choices, OpenAI/Anthropic provider flags, daemon/serve, review/batch/autofix-pr/board/channel subsystems absent from gemini 0.72.1.
- Safety note: no command was executed without `--help`/`-h`/`--version`; nothing that starts daemons, sends requests, installs/updates, or lists live state was run (e.g. `qwen batch check`, `qwen sessions list`, `qwen update` were documented from help only).

## 12. Command coverage checklist

Status legend: `help-extracted` = help captured via the capture tool; `no separate help available` = listed in root help but its own help prints nothing; `help failed` = invocation errored.

| Command | Help invocation(s) attempted | Status | Notes |
|---|---|---|---|
| qwen (root) | `qwen --help` | help-extracted | also `qwen --version` |
| qwen agents | `qwen agents --help` | help-extracted | |
| qwen agents join | `qwen agents join --help` | help-extracted | |
| qwen attach | `qwen attach --help` | help-extracted | |
| qwen autofix-pr | `qwen autofix-pr --help` | help-extracted | |
| qwen autofix-pr prepare | `qwen autofix-pr prepare --help` | help-extracted | |
| qwen autofix-pr snapshot | `qwen autofix-pr snapshot --help` | help-extracted | |
| qwen autofix-pr ci-log | `qwen autofix-pr ci-log --help` | help-extracted | |
| qwen autofix-pr push | `qwen autofix-pr push --help` | help-extracted | |
| qwen autofix-pr sync | `qwen autofix-pr sync --help` | help-extracted | |
| qwen autofix-pr reply | `qwen autofix-pr reply --help` | help-extracted | |
| qwen autofix-pr rerun | `qwen autofix-pr rerun --help` | help-extracted | |
| qwen autofix-pr schedule | `qwen autofix-pr schedule --help` | help-extracted | |
| qwen autofix-pr fix-start | `qwen autofix-pr fix-start --help` | help-extracted | |
| qwen autofix-pr fix-end | `qwen autofix-pr fix-end --help` | help-extracted | |
| qwen autofix-pr status | `qwen autofix-pr status --help` | help-extracted | |
| qwen autofix-pr cleanup | `qwen autofix-pr cleanup --help` | help-extracted | |
| qwen auth | `qwen auth --help` | help-extracted | labelled "(removed)" |
| qwen batch | `qwen batch --help` | help-extracted | |
| qwen batch run | `qwen batch run --help` | help-extracted | |
| qwen batch collect | `qwen batch collect --help` | help-extracted | |
| qwen batch retry | `qwen batch retry --help` | help-extracted | |
| qwen batch cancel | `qwen batch cancel --help` | help-extracted | |
| qwen batch list | `qwen batch list --help` | help-extracted | |
| qwen batch check | `qwen batch check --help` | help-extracted | |
| qwen batch clean | `qwen batch clean --help` | help-extracted | |
| qwen board | `qwen board --help` | help-extracted | |
| qwen board show | `qwen board show --help` | help-extracted | |
| qwen board task | `qwen board task --help` | help-extracted | |
| qwen board claim | `qwen board claim --help` | help-extracted | |
| qwen board done | `qwen board done --help` | help-extracted | |
| qwen board ask | `qwen board ask --help` | help-extracted | |
| qwen board answer | `qwen board answer --help` | help-extracted | |
| qwen board decline | `qwen board decline --help` | help-extracted | |
| qwen board prune | `qwen board prune --help` | help-extracted | |
| qwen channel | `qwen channel --help` | help-extracted | |
| qwen channel start | `qwen channel start --help` | help-extracted | |
| qwen channel stop | `qwen channel stop --help` | help-extracted | |
| qwen channel status | `qwen channel status --help` | help-extracted | |
| qwen channel reload | `qwen channel reload --help` | help-extracted | |
| qwen channel set | `qwen channel set --help` | help-extracted | |
| qwen channel pairing | `qwen channel pairing --help` | help-extracted | |
| qwen channel pairing list | `qwen channel pairing list --help` | help-extracted | |
| qwen channel pairing approve | `qwen channel pairing approve --help` | help-extracted | |
| qwen channel configure-weixin | `qwen channel configure-weixin --help` | help-extracted | |
| qwen extensions | `qwen extensions --help` | help-extracted | |
| qwen extensions install | `qwen extensions install --help` | help-extracted | |
| qwen extensions uninstall | `qwen extensions uninstall --help` | help-extracted | |
| qwen extensions list | `qwen extensions list --help` | help-extracted | |
| qwen extensions update | `qwen extensions update --help` | help-extracted | |
| qwen extensions disable | `qwen extensions disable --help` | help-extracted | |
| qwen extensions enable | `qwen extensions enable --help` | help-extracted | |
| qwen extensions link | `qwen extensions link --help` | help-extracted | |
| qwen extensions new | `qwen extensions new --help` | help-extracted | |
| qwen extensions settings | `qwen extensions settings --help` | help-extracted | |
| qwen extensions settings set | `qwen extensions settings set --help` | help-extracted | |
| qwen extensions settings list | `qwen extensions settings list --help` | help-extracted | |
| qwen extensions sources | `qwen extensions sources --help` | help-extracted | |
| qwen extensions sources add | `qwen extensions sources add --help` | help-extracted | |
| qwen extensions sources remove | `qwen extensions sources remove --help` | help-extracted | |
| qwen extensions sources list | `qwen extensions sources list --help` | help-extracted | |
| qwen extensions sources update | `qwen extensions sources update --help` | help-extracted | |
| qwen hooks | `qwen hooks --help`, `qwen hooks -h` | no separate help available | both exit 0 with empty output |
| (non-command) qwen help hooks | `qwen help hooks` | help failed | exit 1; auth-gated generic help path |
| qwen mcp | `qwen mcp --help` | help-extracted | |
| qwen mcp add | `qwen mcp add --help` | help-extracted | |
| qwen mcp remove | `qwen mcp remove --help` | help-extracted | |
| qwen mcp list | `qwen mcp list --help` | help-extracted | |
| qwen mcp reconnect | `qwen mcp reconnect --help` | help-extracted | |
| qwen mcp approve | `qwen mcp approve --help` | help-extracted | |
| qwen mcp reject | `qwen mcp reject --help` | help-extracted | |
| qwen memory | `qwen memory --help` | help-extracted | |
| qwen memory import | `qwen memory import --help` | help-extracted | |
| qwen memory import codex | `qwen memory import codex --help` | help-extracted (alternative mechanism) | identical output to `memory import --help` |
| qwen review | `qwen review --help` | help-extracted | |
| qwen review run | `qwen review run --help` | help-extracted | `--approval-mode` default `yolo` |
| qwen review parse-args | `qwen review parse-args --help` | help-extracted | |
| qwen review match-remote | `qwen review match-remote --help` | help-extracted | |
| qwen review meta | `qwen review meta --help` | help-extracted | |
| qwen review issue-context | `qwen review issue-context --help` | help-extracted | |
| qwen review fetch-diff | `qwen review fetch-diff --help` | help-extracted | |
| qwen review comment-body | `qwen review comment-body --help` | help-extracted | |
| qwen review fetch-pr | `qwen review fetch-pr --help` | help-extracted | |
| qwen review capture-local | `qwen review capture-local --help` | help-extracted | |
| qwen review capture-tui | `qwen review capture-tui --help` | help-extracted | |
| qwen review plan-diff | `qwen review plan-diff --help` | help-extracted | |
| qwen review cache-commit | `qwen review cache-commit --help` | help-extracted | |
| qwen review repo-context | `qwen review repo-context --help` | help-extracted | |
| qwen review pr-context | `qwen review pr-context --help` | help-extracted | |
| qwen review comment-status | `qwen review comment-status --help` | help-extracted | |
| qwen review load-rules | `qwen review load-rules --help` | help-extracted | |
| qwen review agent-prompt | `qwen review agent-prompt --help` | help-extracted | |
| qwen review emit-workflow | `qwen review emit-workflow --help` | help-extracted | |
| qwen review build-test | `qwen review build-test --help` | help-extracted | |
| qwen review base-tree | `qwen review base-tree --help` | help-extracted | |
| qwen review scratch-tree | `qwen review scratch-tree --help` | help-extracted | |
| qwen review test-delta | `qwen review test-delta --help` | help-extracted | |
| qwen review fix-delta | `qwen review fix-delta --help` | help-extracted | |
| qwen review drive | `qwen review drive --help` | help-extracted | |
| qwen review ab-drive | `qwen review ab-drive --help` | help-extracted | |
| qwen review mock-provider | `qwen review mock-provider --help` | help-extracted | |
| qwen review extract-step | `qwen review extract-step --help` | help-extracted | |
| qwen review script-lint | `qwen review script-lint --help` | help-extracted | |
| qwen review dedup-candidates | `qwen review dedup-candidates --help` | help-extracted | |
| qwen review revert-hunk | `qwen review revert-hunk --help` | help-extracted | |
| qwen review resolve-anchors | `qwen review resolve-anchors --help` | help-extracted | |
| qwen review check-coverage | `qwen review check-coverage --help` | help-extracted | |
| qwen review cost-ledger | `qwen review cost-ledger --help` | help-extracted | |
| qwen review presubmit | `qwen review presubmit --help` | help-extracted | |
| qwen review test-efficacy | `qwen review test-efficacy --help` | help-extracted | |
| qwen review test-plan | `qwen review test-plan --help` | help-extracted | |
| qwen review findings | `qwen review findings --help` | help-extracted | |
| qwen review recover-findings | `qwen review recover-findings --help` | help-extracted | |
| qwen review publish-assets | `qwen review publish-assets --help` | help-extracted | |
| qwen review compose-review | `qwen review compose-review --help` | help-extracted | |
| qwen review save-artifact | `qwen review save-artifact --help` | help-extracted | |
| qwen review submit | `qwen review submit --help` | help-extracted | |
| qwen review cleanup | `qwen review cleanup --help` | help-extracted | |
| qwen review watch-repo | `qwen review watch-repo --help` | help-extracted | |
| qwen sandbox | `qwen sandbox --help` | help-extracted | |
| qwen serve | `qwen serve --help` | help-extracted | 73 serve-specific options |
| qwen daemon | `qwen daemon --help` | help-extracted | |
| qwen daemon start | `qwen daemon start --help` | help-extracted | |
| qwen daemon status | `qwen daemon status --help` | help-extracted | |
| qwen daemon logs | `qwen daemon logs --help` | help-extracted | |
| qwen daemon stop | `qwen daemon stop --help` | help-extracted | |
| qwen daemon restart | `qwen daemon restart --help` | help-extracted | |
| qwen daemon token | `qwen daemon token --help` | help-extracted | |
| qwen daemon link | `qwen daemon link --help` | help-extracted | |
| qwen daemon link grant | `qwen daemon link grant --help` | help-extracted | |
| qwen daemon link revoke | `qwen daemon link revoke --help` | help-extracted | |
| qwen daemon link list | `qwen daemon link list --help` | help-extracted | |
| qwen sessions | `qwen sessions --help` | help-extracted | |
| qwen sessions list | `qwen sessions list --help` | help-extracted | |
| qwen sessions ps | `qwen sessions ps --help` | help-extracted | |
| qwen sessions controllers | `qwen sessions controllers --help` | help-extracted | |
| qwen sessions controllers add | `qwen sessions controllers add --help` | help-extracted | |
| qwen sessions controllers list | `qwen sessions controllers list --help` | help-extracted | |
| qwen sessions controllers remove | `qwen sessions controllers remove --help` | help-extracted | |
| qwen update | `qwen update --help` | help-extracted | |

## 13. Complete raw help transcript

Every help invocation captured for this reference, verbatim. Captured 2026-12-07 with `scripts/help_capture.py`: stdin `/dev/null`, 45 s timeout, no TTY, environment `NO_COLOR=1 FORCE_COLOR=0 CLICOLOR=0 TERM=dumb COLUMNS=200 PAGER=cat`. Total invocations: **142** (141 succeeded, 1 failed or timed out). Failed invocations are preserved exactly as they occurred. Some CLIs print help to stderr while exiting 0 — both streams are reproduced in full.

`$ qwen --version`

- Exit code: `0` · succeeded · duration 0.04 s · stdout 7 B · stderr 0 B

````text
0.29.5
````

`$ qwen --help`

- Exit code: `0` · succeeded · duration 0.07 s · stdout 12835 B · stderr 0 B

````text
Usage: qwen [options] [command]

Qwen Code - Launch an interactive CLI, use -p/--prompt for non-interactive mode

Commands:
  qwen [query..]                      Launch Qwen Code CLI  [default]
  qwen agents <command>               Session agents: join a coordinator as a runtime
  qwen attach --session <session-id>  Attach a terminal to a running daemon session
  qwen autofix-pr <command>           Internal helpers used by the /autofix-pr skill (PR worktree setup, change snapshot and its gate probe, CI logs, guarded push, replies, re-runs, the scheduled task, status, cleanup)
  qwen auth                           Configure authentication (removed)
  qwen batch <command>                Run many independent requests through the DashScope Batch API
  qwen board <command>                Share work with other agents through a board
  qwen channel <command>              Manage messaging channels (Telegram, Discord, etc.)
  qwen extensions <command>           Manage Qwen Code extensions.
  qwen hooks                          Manage Qwen Code hooks (use /hooks in interactive mode).
  qwen mcp                            Manage MCP servers
  qwen memory                         Preview and import external memories
  qwen review <command>               Run a review non-interactively (`run`), plus the internal helpers used by the /review skill (PR worktree setup, context fetch, rules loading, presubmit checks, cleanup)
  qwen sandbox [cmd...]               Inspect the sandbox backend, or run a command inside it
  qwen serve                          Run Qwen Code as a local HTTP daemon (Stage 1 experimental: --http-bridge)
  qwen daemon <command>               Inspect and control local qwen serve daemons
  qwen sessions <command>             Manage Qwen Code sessions
  qwen update                         Check for Qwen Code updates and install if available

Positionals:
  query  Positional prompt. Defaults to one-shot; use -i/--prompt-interactive for interactive.

Options:
      --telemetry                       Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target                Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint         Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol         Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts           Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile               Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                           Run in debug mode?  [boolean] [default: false]
      --bare                            Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                       Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                           Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                        Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording                  Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -m, --model                           Model  [string]
      --advisor                         Advisor model selector for this session. Use "off" to disable native Advisor for this run.  [string]
      --workflow-mode                   Set the persistent Workflow guidance mode for this session.  [string] [choices: "on", "off"]
      --fallback-model                  Fallback model(s) for capacity errors (429/503/529), repeatable or comma-separated (max 3)  [array]
  -p, --prompt                          Prompt. Appended to input on stdin (if any).  [deprecated: Use the positional prompt instead. This flag will be removed in a future version.] [string]
  -i, --prompt-interactive              Execute the provided prompt and continue in interactive mode  [string]
      --system-prompt                   Override the main session system prompt for this run. Can be combined with --append-system-prompt.  [string]
      --append-system-prompt            Append instructions to the main session system prompt for this run. Can be combined with --system-prompt.  [string]
      --output-style                    Output style for this run, for example "Concise" or "Explanatory". Overrides the general.outputStyle setting; "default" selects no style.  [string]
  -s, --sandbox                         Run in a sandbox: true, false, docker, podman, sandbox-exec. Use --sandbox -p <prompt> for automatic selection.  [string]
      --sandbox-image                   Sandbox image URI.  [deprecated: Use the "tools.sandboxImage" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -y, --yolo                            Automatically accept all actions (aka YOLO mode, see https://www.youtube.com/watch?v=xvFZjo5PgG0 for more details)?  [boolean] [default: false]
      --approval-mode                   Set the approval mode: plan (Analyze only, do not modify files or execute commands), default (Require approval for file edits or shell commands), auto-edit (Automatically approve file edits), auto (LLM classifier auto-approves safe actions, blocks risky ones), yolo (Automatically approve all tools)  [string] [choices: "plan", "default", "auto-edit", "auto", "yolo"]
      --acp                             Starts the agent in ACP mode  [boolean]
      --experimental-lsp                Enable experimental LSP (Language Server Protocol) feature for code intelligence  [boolean] [default: false]
      --restore-ask-user-question       On daemon session load/resume, re-hang a trailing unanswered ask_user_question instead of synthesizing a failed tool result  [boolean] [default: false]
      --channel                         Channel identifier (VSCode, ACP, SDK, CI, desktop, daemon, managed)  [string] [choices: "VSCode", "ACP", "SDK", "CI", "desktop", "daemon", "managed"]
      --allowed-mcp-server-names        Allowed MCP server names  [array]
      --disable-mcp-server              MCP server names to disable for this invocation  [array]
      --mcp-config                      MCP server configuration as JSON string or file path. Can be a path to a JSON file or inline JSON with {"mcpServers": {...}} format.  [string]
      --allowed-tools                   Tools to allow, will bypass confirmation  [array]
  -e, --extensions                      A list of extensions to use. If not provided, all extensions are used.  [array]
  -l, --list-extensions                 List all available extensions and exit.  [boolean]
      --include-directories, --add-dir  Additional directories to include in the workspace (comma-separated or multiple --include-directories)  [array]
      --openai-logging                  Enable logging of OpenAI API calls for debugging and analysis  [boolean]
      --openai-logging-dir              Custom directory path for OpenAI API logs. Overrides settings files.  [string]
      --openai-api-key                  OpenAI API key to use for authentication  [string]
      --openai-base-url                 OpenAI base URL (for custom endpoints)  [string]
      --screen-reader                   Enable screen reader mode for accessibility.  [boolean]
      --input-format                    The format consumed from standard input.  [string] [choices: "text", "stream-json"] [default: "text"]
  -o, --output-format                   The format of the CLI output.  [string] [choices: "text", "json", "stream-json"]
      --include-partial-messages        Include partial assistant messages when using stream-json output.  [boolean] [default: false]
      --json-fd                         File descriptor for structured JSON event output (dual output mode). The TUI renders normally on stdout while JSON events are written to this fd. The caller must provide this fd via spawn stdio configuration.  [number]
      --json-file                       File path for structured JSON event output (dual output mode). Can be a regular file, FIFO (named pipe), or /dev/fd/N.  [string]
      --json-schema                     JSON Schema that the model's final output must conform to (headless mode only). Accepts a JSON literal or "@path/to/schema.json". Registers a synthetic `structured_output` tool; the session ends on the first valid call.  [string]
      --input-file                      File path for receiving remote input commands (bidirectional sync). An external process writes JSONL commands; the TUI watches and processes them.  [string]
  -c, --continue                        Resume the most recent session for the current project.  [boolean] [default: false]
  -r, --resume                          Resume a specific session by its ID. Use without an ID to show session picker.  [string]
      --session-id                      Specify a session ID for this run.  [string]
      --fork-session                    Create a new forked session from the resumed session. Must be used with --resume or --continue.  [boolean] [default: false]
      --worktree                        Start the session inside a git worktree under the configured `worktree.root` directory (default `<repoRoot>/.qwen/worktrees/<slug>/`). Pass a slug (`--worktree my-feature`), a PR reference (`--worktree=#123` or a full GitHub pull-request URL), or use bare `--worktree` to auto-generate a slug. On exit, the WorktreeExitDialog prompts to keep or remove the worktree.  [string]
      --max-session-turns               Maximum number of session turns (must be an integer)  [number]
      --max-wall-time                   Run-level wall-clock budget for headless / unattended runs. Accepts seconds (e.g. `90`), or a duration string with unit (e.g. `30s`, `5m`, `1h`, `1.5h`). Minimum 1s — sub-second values (`500ms`, `0.5`) are rejected as typos; max ~24 days. Aborts the run with exit code 55 when exceeded.  [string]
      --max-tool-calls                  Maximum cumulative tool calls executed during the run (success or failure; `structured_output` under --json-schema is exempt). Aborts with exit code 55 when exceeded. -1 / unset means no limit; 0 means "no tool calls allowed" (first call aborts). Capped at 1,000,000 to catch typos.  [number]
      --max-subagent-depth              Maximum sub-agent nesting depth (1-based levels). 1 keeps sub-agents available but disables nesting; capped at 100. Overrides model.maxSubagentDepth from settings. Defaults to 5.  [number]
      --core-tools                      Core tool paths  [array]
      --exclude-tools                   Tools to exclude  [array]
      --disabled-slash-commands         Slash command names to hide/disable (comma-separated or repeated). Merged with the `slashCommands.disabled` setting and QWEN_DISABLED_SLASH_COMMANDS. Matched case-insensitively against the final command name; a skill command matches under its registered name (rust:pdf) or its authored name (pdf).  [array]
      --auth-type                       Authentication type  [string] [choices: "openai", "openai-responses", "anthropic", "qwen-oauth", "qwen-subscription", "gemini", "vertex-ai"]
  -v, --version                         Show version number  [boolean]
  -h, --help                            Show help  [boolean]
````

`$ qwen agents --help`

- Exit code: `0` · succeeded · duration 0.85 s · stdout 2862 B · stderr 0 B

````text
qwen agents

Session agents: join a coordinator as a runtime

Commands:
  qwen agents join <link>  Join a coordinator as an Agent Host from the running local qwen serve (no restart)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen attach --help`

- Exit code: `0` · succeeded · duration 0.7 s · stdout 3180 B · stderr 0 B

````text
qwen attach

Attach a terminal to a running daemon session

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     Daemon port; required when more than one is registered  [number]
      --session                  Daemon session id to attach to  [string] [required]
      --workspace                Workspace containing the session; required for a secondary workspace  [string]
      --token                    Bearer token; prefer QWEN_SERVER_TOKEN  [string]
  -v, --version                  Show version number  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr --help`

- Exit code: `0` · succeeded · duration 1.9 s · stdout 4695 B · stderr 0 B

````text
qwen autofix-pr

Internal helpers used by the /autofix-pr skill (PR worktree setup, change snapshot and its gate probe, CI logs, guarded push, replies, re-runs, the scheduled task, background fixes, status, cleanup)

Commands:
  qwen autofix-pr prepare <pr>          Check that a PR can be watched and pushed to, then create its worktree and state file (re-running resumes an existing watch)
  qwen autofix-pr snapshot <pr>         Read a PR and print what changed since the last check, plus the next action (stop, resync, fix or wait); with --gate, print only new transitions and nothing when quiet
  qwen autofix-pr ci-log <pr> <run-id>  Save the tail of a GitHub Actions run's failed job logs to a file and print its path
  qwen autofix-pr push <pr>             Push the worktree's commits to the PR branch: fast-forward only, leased on the known head, never to the default branch
  qwen autofix-pr sync <pr>             Adopt a PR head pushed by someone else: fast-forward the worktree to it, say what to merge first, or follow a rewritten history
  qwen autofix-pr reply <pr> <plan>     Post a round's replies from a plan file and record the comments, failed checks and conflict it handled
  qwen autofix-pr rerun <pr> <run-id>   Re-run a run's failed jobs once per check and head, for a failure judged to be infrastructure
  qwen autofix-pr schedule <pr>         Record a watch's scheduled task and print its cron, gate and prompt for cron_create
  qwen autofix-pr fix-start <pr>        Open the attempt of a background fix agent (run by the session as it launches the agent)
  qwen autofix-pr fix-end <pr>          Claim a background fix's attempt once its agent ended, and print what the rest of the round needs
  qwen autofix-pr status [pr]           List this clone's watches from their files: head, pushes, owning session, last check and round, and what needs a human
  qwen autofix-pr cleanup <pr>          End a watch: remove its worktree, branch and state file unless the worktree holds unpushed work

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen auth --help`

- Exit code: `0` · succeeded · duration 1.35 s · stdout 2726 B · stderr 0 B

````text
qwen auth

Configure authentication (removed)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen batch --help`

- Exit code: `0` · succeeded · duration 1.23 s · stdout 3523 B · stderr 0 B

````text
qwen batch

Run many independent requests through the DashScope Batch API

Commands:
  qwen batch run <plan>         Run an agent-prepared batch plan: assemble requests, submit, record the task
  qwen batch collect <task-id>  Collect a workflow task: reconcile, download, validate, and deliver results
  qwen batch retry <task-id>    Resubmit only the failed items of a workflow task
  qwen batch cancel <task-id>   Cancel a workflow task's active batch (already-completed requests are still billed)
  qwen batch list               List all recorded workflow tasks with their project
  qwen batch check              Verify credentials and the Batch route, and show the settings a run would freeze (no billed request)
  qwen batch clean <task-id>    Delete a workflow task's local record (cancels nothing; refuses while a batch may be running)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen board --help`

- Exit code: `0` · succeeded · duration 1.03 s · stdout 3424 B · stderr 0 B

````text
qwen board

Share work with other agents through a board

Commands:
  qwen board show                   Print the board once
  qwen board task <subject>         Create a task
  qwen board claim <id>             Take ownership of a task
  qwen board done <id>              Complete a task you own
  qwen board ask <to> <question>    Ask another actor a question
  qwen board answer <id> <answer>   Answer an ask addressed to you
  qwen board decline <id> <reason>  Decline an ask addressed to you
  qwen board prune                  Remove settled items older than a cutoff

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --board                    Board name  [string]
      --as                       Declared actor name  [string]
      --json                     Emit JSON  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel --help`

- Exit code: `0` · succeeded · duration 1.06 s · stdout 3387 B · stderr 0 B

````text
qwen channel

Manage messaging channels (Telegram, Discord, etc.)

Commands:
  qwen channel start [name]               Start channels (all if no name given, or a single named channel)
  qwen channel stop                       Stop the running channel service
  qwen channel status                     Show channel service status
  qwen channel reload                     Reload the daemon-managed channel worker so it re-reads settings.json
  qwen channel set <names..>              Set the channel selection for a running qwen serve daemon
  qwen channel pairing                    Manage DM and group pairing requests
  qwen channel configure-weixin [action]  Configure WeChat channel (login via QR code)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions --help`

- Exit code: `0` · succeeded · duration 0.71 s · stdout 3753 B · stderr 0 B

````text
qwen extensions <command>

Manage Qwen Code extensions.

Commands:
  qwen extensions install <source>          Installs an extension from a git repository URL, local path or archive, archive URL, npm package (name or @scope/name), or claude marketplace (marketplace-url:plugin-name).
  qwen extensions uninstall <name>          Uninstalls an extension.
  qwen extensions list                      Lists installed extensions.
  qwen extensions update [<name>] [--all]   Updates all extensions or a named extension to the latest version.
  qwen extensions disable [--scope] <name>  Disables an extension.
  qwen extensions enable [--scope] <name>   Enables an extension.
  qwen extensions link <path>               Links an extension from a local path. Updates made to the local path will always be reflected.
  qwen extensions new <path> [template]     Create a new extension from a boilerplate example.
  qwen extensions settings <command>        Manage extension settings.
  qwen extensions sources <command>         Manage marketplace sources for discovering extensions.

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen hooks --help`

- Exit code: `0` · succeeded · duration 0.69 s · stdout 0 B · stderr 0 B

`$ qwen mcp --help`

- Exit code: `0` · succeeded · duration 0.06 s · stdout 380 B · stderr 0 B

````text
Usage: qwen mcp <command>

Manage MCP servers

Commands:
  qwen mcp add <name> <commandOrUrl> [args...]  Add a server
  qwen mcp remove <name>  Remove a server
  qwen mcp list  List all configured MCP servers
  qwen mcp reconnect [server-name]  Reconnect to MCP servers
  qwen mcp approve [name]  Approve a pending MCP server
  qwen mcp reject [name]  Reject a pending MCP server
````

`$ qwen memory --help`

- Exit code: `0` · succeeded · duration 0.06 s · stdout 180 B · stderr 0 B

````text
Usage: qwen memory <command>

Preview and import external memories

Commands:
  qwen memory import codex  Preview Codex memory; explicitly confirm selected sections to consolidate
````

`$ qwen review --help`

- Exit code: `0` · succeeded · duration 0.9 s · stdout 12834 B · stderr 0 B

````text
qwen review

Run a review non-interactively (`run`), plus the internal helpers used by the /review skill (PR worktree setup, context fetch, rules loading, presubmit checks, cleanup)

Commands:
  qwen review run [target]                                                Run a full /review non-interactively and print the verdict (machine-readable with --json)
  qwen review parse-args [raw]                                            Parse the /review skill argument string (--comment, --fix, --resume, --effort, --severity-floor, --topology, target disambiguation) and emit the verdict as JSON; pass the string on stdin via --stdin (a positional that begins with a dash never reaches this handler — yargs rejects it as an unknown flag)
  qwen review match-remote                                                Print the git remote whose URL matches an owner/repo by exact host + owner/repo equality (exit 6 when none, exit 7 when several)
  qwen review meta [pr_number]                                            Print the review platform identity facts for this repository (and, with a PR number, its live head SHA and URL) as one JSON object
  qwen review issue-context <pr_number>                                   Fetch a PR's closing issues (title, body, comments — each from its own repository) and render them as one Markdown evidence file
  qwen review fetch-diff <pr_number>                                      Write a PR's full unified diff to a file
  qwen review comment-body <id>                                           Print one comment body — the fetch a pr-context truncation note names
  qwen review fetch-pr <pr_number> <owner_repo>                           Prepare a PR review worktree: clean stale state, fetch the PR HEAD, create a worktree, and write a JSON state report
  qwen review capture-local                                               Capture staged + unstaged + untracked changes as one diff and partition it into review chunks
  qwen review capture-tui                                                 Run a command in a throwaway PRIVATE tmux server and capture what it rendered — .ans always, .png when freeze is available — as evidence for rendering claims
  qwen review plan-diff <diff_path>                                       Partition a captured diff file into review chunks and write the plan as JSON
  qwen review cache-commit                                                Promote a capture's cache candidate into .qwen/review-cache/, merged with the round's ledger
  qwen review repo-context                                                Attach bounded repository-specific context to a review plan
  qwen review pr-context <pr_number> <owner_repo>                         Fetch PR metadata + existing comments and emit a Markdown context file for review agents
  qwen review comment-status <pr_number> <owner_repo>                     Emit a per-thread status index for a PR's existing inline comments (anchor validity, code drift since each comment, replies, blocker signal)
  qwen review load-rules <base_ref>                                       Read project review rules from the base branch (.qwen/review-rules.md, .github/copilot-instructions.md, AGENTS.md, QWEN.md) and write a combined Markdown file
  qwen review agent-prompt                                                Build a review agent's launch prompt from the plan (the diff path, its line ranges and the agent's own brief are welded in, not left to the caller to remember). Exit codes: 0 built; 4 a build was refused — the review time budget refused another reverse-audit round (BUDGET line on stderr), the plan's round cap refused one (ROUND CAP line), the compose floor refused a verifier so compose/submit still fit (VERIFY BUDGET line), or the focused profile skips reverse audit (PROFILE SKIP line; no stop marker or unreviewedDimensions entry is owed) — all termination rules, not errors: stop and compose, do not retry; 5 the reverse audit CONVERGED — every chunk holds two consecutive substantive dry audits and none is due a cold check, so stop the loop and proceed to Step 6 (also a termination rule, and a clean one: no disclosure is owed); anything else is a bad call or a broken plan.
  qwen review emit-workflow                                               Emit a review roster or selected batch as a runnable workflow script, so it is dispatched by code instead of hand-launched
  qwen review build-test                                                  Build the workspaces the diff changes (and what they compile against), test those plus their dependents, with a deadline the commands can actually meet
  qwen review base-tree                                                   Build the PR's merge base in a sibling worktree, so a claim about changed behaviour can be measured against the code as it stood before
  qwen review scratch-tree                                                Create this agent's own throwaway worktree at the commit under review, so probes, mutants and candidate fixes never touch the shared review worktree other agents are reading
  qwen review test-delta                                                  Rerun the PR side's failed test commands on the base tree and report which failing files are the PR's own (net-new) vs pre-existing (shared)
  qwen review fix-delta                                                   Record the working tree before `--fix` edits it (--snapshot), then diff the tree against that record after the edits (--since): the hunks the fix applied, for the Step 6B fix audit. Never writes the user's index or the stash.
  qwen review drive                                                       Start something, wait until it is really up, drive it, and capture what it did — readiness polled rather than slept on, completion proven by a sentinel, cleanup guaranteed
  qwen review ab-drive                                                    Drive the SAME script against two trees (PR arm and base arm) and report the paired captures — same bytes both arms, shared upstream owned end to end, confounds named
  qwen review mock-provider                                               Serve OpenAI (/v1/chat/completions) and Anthropic (/v1/messages) endpoints for the review to drive the real product against, recording every request as JSONL — the protocol is provided, the answers are yours; for any other kind of upstream, start it yourself and use `drive`
  qwen review extract-step                                                Extract one workflow step's run: script, verbatim, into an executable — with its env and ${{ }} stub list as metadata
  qwen review script-lint                                                 Run shellcheck/actionlint/hadolint over the executable scripts a diff changed, filtered to the changed lines; the evidence is what the linters say
  qwen review dedup-candidates                                            Drop pooled review candidates that restate entries the carried ledger already holds (posted findings and deferrals), before any verifier is spent on them; the report is what the verify shards are built from
  qwen review revert-hunk                                                 List the diff's hunks (--list), or apply exactly one in reverse in a tree — the "is this change load-bearing?" mutation, done by git instead of by hand
  qwen review resolve-anchors                                             Compute each finding's diff line from its quoted code snippet (never trust an agent's line number)
  qwen review check-coverage                                              Prove the diff was read, from the harness's own per-agent transcripts (not from any file the caller writes)
  qwen review cost-ledger                                                 Aggregate this review's model-call cost from the harness's usage records
  qwen review presubmit <pr_number> <commit_sha> <owner_repo> <out_path>  Pre-submission checks for /review Step 7 (self-PR detection, CI status, existing-comments classification)
  qwen review test-efficacy <report>                                      Check whether the diff's new tests actually gate its new behaviour (unreachable + revert probe + statement-deletion mutants + per-hunk probes)
  qwen review test-plan                                                   Rule on the PR Test Plan's checkable claims (paths, npm scripts, test counts) against the reviewed tree
  qwen review findings                                                    Validate and canonicalize the review's findings into a JSON artifact, and — with --outcomes — record what happened to each one after --fix (refusing any ledger that does not account for every finding)
  qwen review recover-findings                                            Recover the certified agent results of an interrupted review run from the harness transcripts, for a resumed run to read back
  qwen review publish-assets                                              Publish review evidence images to the user-designated assets repository (QWEN_REVIEW_ASSETS_REPO) and emit commit-pinned URLs — gated on the same authorisation as submit
  qwen review compose-review                                              Compute the review event and body from the drafted comments and run states (the Step 7 invariant, as code); reads the state JSON from --input or stdin
  qwen review save-artifact                                               Create a durable versioned code-review JSON document from canonical review artifacts
  qwen review submit                                                      Post the review to the pull request — GitHub via gh, Aone Code via a1 — the ONLY write in this skill. Refuses unless the run is authorised to publish.
  qwen review cleanup <target>                                            Post-review cleanup: remove worktree, branch ref, and per-target temp files
  qwen review watch-repo                                                  Probe for a scheduled task gate: print the open PRs of a repository that were opened, pushed or marked ready since the last run, and nothing when none were

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen sandbox --help`

- Exit code: `0` · succeeded · duration 0.71 s · stdout 3456 B · stderr 0 B

````text
qwen sandbox [cmd...]

Inspect tool confinement, verify it, or run one confined command

Positionals:
  cmd  [array] [default: []]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --verify  [boolean] [default: false]
  -s, --sandbox                  Run in a sandbox: true, false, docker, podman, sandbox-exec. Use --sandbox -p <prompt> for automatic selection.  [string]
      --sandbox-image            Sandbox image URI.  [deprecated: Use the "tools.sandboxImage" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -v, --version                  Show version number  [boolean]
  -h, --help                     Show help  [boolean]

Examples:
  qwen sandbox                  Report the effective execution policy
  qwen sandbox --verify         Verify the kernel boundary
  qwen sandbox -- sh -c 'ls /'  Run one command confined
````

`$ qwen serve --help`

- Exit code: `0` · succeeded · duration 0.63 s · stdout 22667 B · stderr 0 B

````text
qwen serve

Run Qwen Code as a local HTTP daemon (Stage 1 experimental: --http-bridge)

Options:
      --telemetry                                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target                         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint                  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol                  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts                    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile                        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                                    Run in debug mode?  [boolean] [default: false]
      --bare                                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording                           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                                     TCP port to bind (use 0 for an OS-assigned ephemeral port)  [number] [default: 4170]
      --hostname                                 Interface to bind. Loopback (127.0.0.0/8, localhost, ::1, [::1]) is auth-free; anything else requires a token (one is generated and printed when neither --token nor QWEN_SERVER_TOKEN supplies one). A localhost bind that resolves off-loopback never generates, and still refuses when no token source resolved; an empty value is rejected as operator error.  [string] [default: "127.0.0.1"]
      --profile                                  Deployment profile. hosted-harness enables the private no-tool Managed Session API on loopback.  [choices: "default", "hosted-harness"] [default: "default"]
      --hosted-harness-capability-digest         SHA-256 capability digest for the private Hosted Harness profile. Falls back to QWEN_HOSTED_HARNESS_CAPABILITY_DIGEST.  [string]
      --managed                                  Start the daemon and Managed Agent with shared WebShell and embedded storage; downloads the server on first use and requires Java 21.  [boolean] [default: false]
      --managed-data-dir                         Private persistent data directory for --managed; defaults to <Qwen home>/managed-local.  [string]
      --managed-web-config                       Run only the authenticated Managed Web gateway using a JSON file with apiUrl, tenantId, actorId and signingKeyFile. Requires a non-empty independent browser token via QWEN_SERVER_TOKEN or --token.  [string]
      --token                                    Bearer token required on every request. Falls back to the QWEN_SERVER_TOKEN env var; a non-loopback bind with neither generates an ephemeral token at startup, while loopback keeps the trusted tokenless mode unless --require-auth is set.  [string]
      --max-sessions                             Cap on concurrent live sessions. New spawn requests beyond this return 503; attach to existing sessions still works. Set to 0 to disable. Defaults to 32, or to the serve.maxSessions setting (user, system, and system-defaults scopes only); the flag wins when passed.  [number]
      --max-total-sessions                       Non-negative integer cap on concurrent live sessions across all workspace runtimes. Set to 0 to disable.  [number]
      --load-admission                           Refuse new sessions with 503 system_overloaded while host load stays saturated corroborated by daemon event-loop lag, or while event-loop lag alone is severe. Live sessions and the control plane are never gated. Use --no-load-admission to disable.  [boolean] [default: true]
      --max-pending-prompts-per-session          Per-session cap on accepted prompts waiting or running. New prompts beyond this return 503. Set to 0 to disable.  [number] [default: 5]
      --workspace                                Absolute workspace path to register with this daemon. POST /session requests with a mismatched cwd return 400 workspace_mismatch. Defaults to process.cwd() when omitted. Repeat to register isolated workspace runtimes; the first is primary.  [array]
      --conversations-dir                        Absolute working-directory root shared by standalone and Live Conversations. Overrides QWEN_CONVERSATIONS_DIR; defaults to ~/Documents/Qwen Code/Conversations.  [string]
      --memory-project-scope                     Deprecated compatibility option. Project memory uses the registered workspace path.  [string] [choices: "git-root", "workspace"]
      --max-connections                          Listener-level TCP connection cap (server.maxConnections). Bounds raw sockets — slow/phantom SSE clients get rejected at accept time once full. Set to 0 to disable.  [number] [default: 256]
      --max-sse-connections                      Admission cap on concurrent long-lived streams: every SSE surface (session events, agent session-events, generation, artifact-library, hosted-harness events) plus ACP SSE/WebSocket. Defaults to 80% of --max-connections so short requests (/health, static assets) keep listener headroom; streams at the cap get 503 + Retry-After instead of a silent socket close. Pairing listeners (local-control / remote-access) additionally clamp at 80% of their own 64-socket budget. Explicit values floor to at least one stream and clamp to that headroom ceiling. Set to 0 to disable.  [number]
      --require-auth                             Refuse to start without a bearer token, even on loopback. Hardens the loopback developer default for shared dev hosts / CI runners / multi-tenant workstations where any local user can hit 127.0.0.1. Requires --token, QWEN_SERVER_TOKEN, or --open-with-auth (which installs its own generated loopback token); on non-loopback binds the generated ephemeral token also satisfies it, so the no-configured-secret fail-fast is loopback-only. /health also requires Authorization when enabled (no loopback exemption — k8s/Compose probes must pass the bearer too).  [boolean] [default: false]
      --enable-session-shell                     Enable direct POST /session/:id/shell execution. Available with bearer auth or trusted loopback; each call still requires a session-bound client id.  [boolean] [default: false]
      --tls-cert                                 Path to a PEM certificate file. Serve over HTTPS instead of HTTP. Required for secure-context browser APIs (voice input/getUserMedia, WebRTC) when accessed over a LAN IP. Must be used together with --tls-key. Generate a local cert with mkcert.  [string]
      --tls-key                                  Path to a PEM private key file. Must be used together with --tls-cert.  [string]
      --experimental-lsp                         Forward the experimental LSP opt-in to spawned agent sessions.  [boolean] [default: false]
      --restore-ask-user-question                On session load/resume, re-hang a trailing unanswered ask_user_question instead of synthesizing a failed tool result.  [boolean] [default: false]
      --channel                                  Experimental: start a daemon-managed channel worker for the named channel. Repeat to select multiple channels, or use --channel all.  [array]
      --web                                      Serve the Web Shell UI at the daemon root path. Use --no-web for an API-only daemon.  [boolean] [default: true]
      --open                                     Open the Web Shell in a browser once the daemon is listening. With a token configured, the launch URL (token included) is handed to the browser launcher and is visible in the process list, so prefer opening the URL manually on multi-user hosts. No-op with --no-web, when the UI assets are absent, or in headless/CI/SSH environments.  [boolean] [default: false]
      --open-with-auth                           Open the Web Shell with bearer authentication on loopback. Reuse --token or QWEN_SERVER_TOKEN, or generate a temporary 256-bit token and deliver it in the URL fragment. In headless environments, print the fragment URL for manual opening.  [boolean] [default: false]
      --token-qr                                 Print the token-bearing QR even when stdout is captured (not an interactive terminal) and the bearer is an operator-supplied (stable) token, which is withheld by default to keep stable credentials out of collected logs. Enable only when the log pipeline is as trusted as the daemon host. Can also be set via the serve.tokenQr setting (user, system, and system-defaults scopes only); the flag wins when passed. --no-token-qr suppresses the startup quickstart token QR for that run on every quickstart path — interactive terminal and generated token included. It does not govern the Local Control pairing QR, which --local-control prints by design.  [boolean]
      --local-control                            Share the Web Shell on the local IPv4 network with its own revocable pairing token, terminal QR code, and best-effort sleep inhibition. Ctrl+C turns it off by ending the whole daemon; the Web Shell Settings card turns it off while the daemon keeps running.  [boolean] [default: false]
      --local-control-address                    Which local IPv4 address to share when the host is on more than one network. Only needed if --local-control reports an ambiguous choice. Naming an address outside RFC 1918/3927 space, or one on a VPN/tunnel interface (e.g. phone and laptop on the same corporate VPN), is accepted as an explicit opt-in; out-of-private-space picks are logged with a warning.  [string]
      --join                                     Join another Qwen Code as a runtime, with the one-line link it shows under Agent → Runtime → Add runtime.  [string]
      --agent-host-server                        Register this daemon as an Agent Host with a primary Qwen daemon.  [string]
      --agent-host-workspace-id                  Control-plane workspace id printed by the primary daemon.  [string]
      --agent-host-name                          Display name advertised for this Agent Host.  [string]
      --agent-host-allow-http                    Allow unencrypted Agent Host HTTP connections outside loopback (trusted demo networks only).  [boolean] [default: false]
      --event-ring-size                          Per-session SSE replay ring depth. Sets the replay backlog available to `GET /session/:id/events` reconnects that send a `Last-Event-ID: N` header. Larger = more reconnect headroom at the cost of a few hundred KB extra RAM per session. Must be a positive finite integer.  [number] [default: 8000]
      --event-ring-max-bytes                     Per-session retained SSE replay ring byte cap, including the latest full commands snapshot. Must be a positive safe integer up to 256 MiB; no unlimited sentinel.  [number] [default: 8388608]
      --compacted-replay-max-bytes               Per-session in-memory compacted replay snapshot byte cap for `POST /session/:id/load` late attaches. Larger = more recent history in load snapshots at higher heap cost. Must be a positive safe integer no larger than 256 MiB.  [number] [default: 4194304]
      --max-journal-events                       Per-session baseline cap on replay entries retained in the in-flight live journal (current unfinished turn). Compatible text/thought chunks share bounded entries. When exceeded, the daemon first tries adaptive growth (see --max-journal-bytes); without granted headroom the oldest entries are dropped. Pinning this flag (or --max-journal-bytes) disables adaptive growth. Defaults to 10000 when unset. Must be a positive safe integer.  [number]
      --max-journal-bytes                        Per-session baseline source-event byte cap on the in-flight live journal. When a turn outgrows it, adaptive growth raises the session's caps (per-session hard cap 256 MiB) within a growth pool derived from the daemon memory budget (see --memory-budget-mb); without granted headroom the oldest entries are dropped whole (at least one is always kept), so the retained tail can be much smaller than the cap. Pinning this flag (or --max-journal-events) disables adaptive growth. Defaults to 8388608 bytes when unset. Must be a positive safe integer.  [number]
      --http-bridge                              HTTP bridge mode: attempt to preheat the primary `qwen --acp` child; trusted secondaries start one on demand. Stage 2 native in-process mode is not yet implemented; this flag will become opt-in then.  [boolean] [default: true]
      --memory-budget-mb                         Total memory budget in MB for the daemon process tree. When unset, derived as 50% of cgroup-constrained or host memory, and capped at the resolved available memory either way. In `admit` and `enforce` modes it determines managed ACP child capacity; `enforce` also applies the modeled per-child old-space ceiling. It also sizes one daemon-wide pool of 5% of the effective budget (capped at 1024 MB; 0, growth disabled, when the effective budget falls below the 1024 MB minimum; see --max-journal-bytes). Reported under `limits.memory` in daemon status, alongside a modeled per-child partition under `limits.memory.childHeap`. Must be an integer in [1024, 1048576].  [number]
      --memory-pressure-mode                     Whether the daemon derives a memory-pressure level from its own RSS and V8 heap. `observe` (default) reports the level in daemon status and raises a status issue when it leaves normal. `off` still reports the underlying figures but raises no issue, so the overall status rollup is unchanged — use it while calibrating, or if you alert on the top-level status. Nothing remediates in either mode.  [choices: "off", "observe"] [default: "observe"]
      --child-heap-mode                          Whether the daemon models a per-child heap partition of the memory budget. `observe` (default) reports the partition it would apply — `limits.memory.childHeap.perChildCeilingMb` and `maxConcurrentChildren` — and counts spawns that would have exceeded it. Nothing is applied: no child is sized from the budget and no spawn is refused. `off` models nothing. Note a refusal count of 0 does NOT mean the partition would be safe to apply; children still run on the much larger host-derived ceiling, so a workload needing more old space than the modeled ceiling looks healthy here. `admit` rejects starts past the modeled process limit but keeps the existing child heap arguments. Experimental `enforce` also applies the fixed modeled old-space ceiling to each managed child; it does not cap total process RSS.  [choices: "off", "observe", "admit", "enforce"] [default: "observe"]
      --mcp-client-budget                        Cap on live MCP clients spawned inside the ACP child for the bound workspace. Positive integer. Combine with --mcp-budget-mode to control behavior at the cap. When unset, mode defaults to off (no accounting-driven enforcement, but GET /workspace/mcp still reports `clientCount`). Distinct from claude-code MCP_SERVER_CONNECTION_BATCH_SIZE which gates startup concurrency, not the total client count.  [number]
      --mcp-budget-mode                          How --mcp-client-budget is enforced. `warn` (default when budget set): no refusal, snapshot surfaces warning at >=75% of budget. `enforce`: connects past the cap are refused (`disabledReason: "budget"`, deterministic by mcpServers declaration order). `off`: pure observability. Boot rejects `enforce` without a budget.  [choices: "enforce", "warn", "off"]
      --allow-origin                             Cross-origin allowlist for browser clients. Accepts `*`, a canonical origin, or a loopback port wildcard like `http://127.0.0.1:*` (requires a bearer token).  [array]
      --allow-private-auth-base-url              Allow /workspace/auth/provider to install localhost/private-network baseUrl values. Use only for local development with trusted clients.  [boolean] [default: false]
      --prompt-deadline-ms                       Server-side wallclock cap on POST /session/:id/prompt (ms). Falls back to QWEN_SERVE_PROMPT_DEADLINE_MS. Positive integer.  [number]
      --experimental-paired-engines              Experimental: build workspace runtimes, other than the private Conversations one, with paired Legacy and Managed engines. No Managed engine is available yet, so sessions run on Legacy with a durable owner.  [boolean] [default: false]
      --experimental-managed-agents              Reserved experimental mode; not implemented and rejects startup.  [boolean] [default: false]
      --experimental-managed-runtime-worker      Reserved experimental mode; not implemented and rejects startup.  [boolean] [default: false]
      --experimental-managed-runtime-auto-local  Reserved experimental mode; not implemented and rejects startup.  [boolean] [default: false]
      --experimental-managed-runtime-url         Reserved experimental Runtime URL; not implemented and rejects startup.  [string]
      --experimental-managed-runtime-token       Reserved experimental Runtime credential; not implemented and rejects startup.  [string]
      --managed-runtime-broker-url               Private Broker URL for --profile hosted-harness; required together with token for Workspace tool turns. Falls back to QWEN_MANAGED_RUNTIME_BROKER_URL.  [string]
      --managed-runtime-broker-token             Private Broker credential for --profile hosted-harness; required together with URL for Workspace tool turns. Falls back to QWEN_MANAGED_RUNTIME_BROKER_TOKEN; prefer the variable, since this option puts the credential in the process list.  [string]
      --writer-idle-timeout-ms                   Per-SSE-connection writer stall budget (ms): evict a stream whose write is stuck waiting for drain (consumer stopped reading) longer than this. Default 60000 when unset; healthy idle streams are never evicted. Falls back to QWEN_SERVE_WRITER_IDLE_TIMEOUT_MS. Positive integer.  [number]
      --channel-idle-timeout-ms                  Compatibility auto-reap delay for an idle workspace ACP child. 0 or unset = reap after work drains; keepalive windows may extend it (default).  [number]
      --initialize-timeout-ms                    ACP child request timeout, including the initialize handshake (ms). Default: 10000 (10 s).  [number]
      --session-restore-timeout-ms               ACP session load/resume timeout (ms). Default: 60000. An explicit --initialize-timeout-ms can raise (but never lower) this default.  [number]
      --session-reap-interval-ms                 Session reaper scan interval (ms). 0 = disabled. Default: 60000.  [number]
      --session-idle-timeout-ms                  Idle timeout before a disconnected session is reaped (ms). 0 = disabled. Default: 1800000 (30 min).  [number]
      --session-prompt-settled-close-grace-ms    Grace period after a prompt settles before an otherwise-idle session may be auto-closed (ms). Poll-based SSE clients use this window to reconnect without triggering a session rebuild. 0 = disabled (immediate close). Default: 0.  [number]
      --permission-response-timeout-ms           Wall-clock timeout for a human permission / ask_user_question response in daemon (ACP) mode (ms). 0 or unset = disabled (wait indefinitely). Default: 0.  [number]
      --external-tool-guard-mode                 Managed ACP pre-execution policy mode. Default off preserves current CLI and daemon behavior. Required fails startup unless a compatible loopback provider is available.  [choices: "off", "required"] [default: "off"]
      --external-tool-guard-endpoint             Origin-only loopback HTTP(S) endpoint for required external tool guarding, for example http://127.0.0.1:8787.  [string]
      --external-tool-guard-timeout-ms           Per-handshake/prepare external tool guard timeout in milliseconds. Default: 3000.  [number]
      --rate-limit                               Enable per-tier HTTP rate limiting. Tiers: prompt (10/min), mutation (30/min), read (120/min). Health, heartbeat, SSE, and /acp are exempt.  [boolean]
      --rate-limit-prompt                        Max prompt requests per window per client (default 10). Requires --rate-limit.  [number]
      --rate-limit-mutation                      Max mutation requests per window per client (default 30). Requires --rate-limit.  [number]
      --rate-limit-read                          Max read requests per window per client (default 120). Requires --rate-limit.  [number]
      --rate-limit-window-ms                     Rate limit window duration in ms (default 60000). Requires --rate-limit.  [number]
  -v, --version                                  Show version number  [boolean]
  -h, --help                                     Show help  [boolean]
````

`$ qwen daemon --help`

- Exit code: `0` · succeeded · duration 0.71 s · stdout 3259 B · stderr 0 B

````text
qwen daemon

Inspect and control local qwen serve daemons

Commands:
  qwen daemon start    Start a local qwen serve daemon in the background
  qwen daemon status   List local qwen serve daemons and their health
  qwen daemon logs     Show or follow a local daemon log file
  qwen daemon stop     Stop a local qwen serve daemon
  qwen daemon restart  Restart a local qwen serve daemon on its recorded port and workspaces
  qwen daemon token    Show or remove a persisted daemon bearer token
  qwen daemon link     Manage the grants that let other daemons start sub-sessions here

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen sessions --help`

- Exit code: `0` · succeeded · duration 0.77 s · stdout 2938 B · stderr 0 B

````text
qwen sessions

Manage Qwen Code sessions

Commands:
  qwen sessions list         List sessions
  qwen sessions ps           List registered and managed Qwen Code sessions
  qwen sessions controllers  Manage the controller tokens that may drive your sessions

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen update --help`

- Exit code: `0` · succeeded · duration 0.73 s · stdout 2899 B · stderr 0 B

````text
qwen update

Check for Qwen Code updates and install if available

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --target-version           Install an exact version without querying npm  [string]
  -v, --version                  Show version number  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen hooks -h`

- Exit code: `0` · succeeded · duration 1.52 s · stdout 0 B · stderr 0 B

`$ qwen help hooks`

- Exit code: `1` · failed · duration 2.81 s · stdout 0 B · stderr 133 B

````text
No auth type is selected. Please configure an auth type (e.g. via settings or `--auth-type`) before running in non-interactive mode.
````

`$ qwen extensions install --help`

- Exit code: `0` · succeeded · duration 1.39 s · stdout 3747 B · stderr 0 B

````text
qwen extensions install <source>

Installs an extension from a git repository URL, local path or archive, archive URL, npm package (name or @scope/name), or claude marketplace (marketplace-url:plugin-name).

Positionals:
  source  The github URL, local path or archive, archive URL, or marketplace source (marketplace-url:plugin-name) of the extension to install.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --ref                      The git ref to install from.  [string]
      --auto-update              Enable auto-update for this extension.  [boolean]
      --pre-release              Enable pre-release versions for this extension.  [boolean]
      --registry                 Custom npm registry URL (only for npm extensions).  [string]
      --consent                  Acknowledge the security risks of installing an extension and skip the confirmation prompt.  [boolean] [default: false]
      --scope                    The scope to install the extension in: "user" (global, default) or "project" (current workspace only).  [string] [choices: "user", "project", "workspace"]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions uninstall --help`

- Exit code: `0` · succeeded · duration 1.68 s · stdout 2837 B · stderr 0 B

````text
qwen extensions uninstall <name>

Uninstalls an extension.

Positionals:
  name  The name or source path of the extension to uninstall.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions list --help`

- Exit code: `0` · succeeded · duration 1.36 s · stdout 2730 B · stderr 0 B

````text
qwen extensions list

Lists installed extensions.

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions update --help`

- Exit code: `0` · succeeded · duration 1.42 s · stdout 2924 B · stderr 0 B

````text
qwen extensions update [<name>] [--all]

Updates all extensions or a named extension to the latest version.

Positionals:
  name  The name of the extension to update.  [string]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --all                      Update all extensions.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions disable --help`

- Exit code: `0` · succeeded · duration 1.42 s · stdout 2926 B · stderr 0 B

````text
qwen extensions disable [--scope] <name>

Disables an extension.

Positionals:
  name  The name of the extension to disable.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --scope                    The scope to disable the extension in.  [string] [default: "User"]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions enable --help`

- Exit code: `0` · succeeded · duration 1.39 s · stdout 2947 B · stderr 0 B

````text
qwen extensions enable [--scope] <name>

Enables an extension.

Positionals:
  name  The name of the extension to enable.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --scope                    The scope to enable the extension in. If not set, will be enabled in all scopes.  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions link --help`

- Exit code: `0` · succeeded · duration 1.53 s · stdout 2882 B · stderr 0 B

````text
qwen extensions link <path>

Links an extension from a local path. Updates made to the local path will always be reflected.

Positionals:
  path  The name of the extension to link.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions new --help`

- Exit code: `0` · succeeded · duration 1.81 s · stdout 2986 B · stderr 0 B

````text
qwen extensions new <path> [template]

Create a new extension from a boilerplate example.

Positionals:
  path      The path to create the extension in.  [string] [required]
  template  The boilerplate template to use.  [string] [choices: "agent", "commands", "context", "mcp-server", "skills", "starter"]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions settings --help`

- Exit code: `0` · succeeded · duration 1.38 s · stdout 2949 B · stderr 0 B

````text
qwen extensions settings <command>

Manage extension settings.

Commands:
  qwen extensions settings set [--scope] <name> <setting>  Set a specific setting for an extension.
  qwen extensions settings list <name>                     List all settings for an extension.

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions sources --help`

- Exit code: `0` · succeeded · duration 1.88 s · stdout 3112 B · stderr 0 B

````text
qwen extensions sources <command>

Manage marketplace sources for discovering extensions.

Commands:
  qwen extensions sources add <source>   Adds a marketplace source (Claude format).
  qwen extensions sources remove <name>  Removes a marketplace source.
  qwen extensions sources list           Lists configured marketplace sources.
  qwen extensions sources update <name>  Re-fetches a marketplace source and its plugin listing.

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen memory import --help`

- Exit code: `0` · succeeded · duration 0.3 s · stdout 1073 B · stderr 0 B

````text
qwen memory import codex

Preview Codex memory; explicitly confirm selected sections to consolidate

Positionals:
  codex  External memory source           [string] [required] [choices: "codex"]

Options:
      --source           Codex memories directory                       [string]
      --dry-run          Offline preview; no model or memory writes
                                                      [boolean] [default: false]
      --json                                          [boolean] [default: false]
      --apply            Authorize model consolidation of an explicit selection
                                                      [boolean] [default: false]
      --selection        JSON array of {id, scope: project|user}        [string]
      --idempotency-key  Stable caller key for this selection           [string]
      --retry            Retry unfinished items of this submitted batch
                                                      [boolean] [default: false]
  -h, --help             Show help                                     [boolean]
````

`$ qwen memory import codex --help`

- Exit code: `0` · succeeded · duration 0.16 s · stdout 1073 B · stderr 0 B

````text
qwen memory import codex

Preview Codex memory; explicitly confirm selected sections to consolidate

Positionals:
  codex  External memory source           [string] [required] [choices: "codex"]

Options:
      --source           Codex memories directory                       [string]
      --dry-run          Offline preview; no model or memory writes
                                                      [boolean] [default: false]
      --json                                          [boolean] [default: false]
      --apply            Authorize model consolidation of an explicit selection
                                                      [boolean] [default: false]
      --selection        JSON array of {id, scope: project|user}        [string]
      --idempotency-key  Stable caller key for this selection           [string]
      --retry            Retry unfinished items of this submitted batch
                                                      [boolean] [default: false]
  -h, --help             Show help                                     [boolean]
````

`$ qwen mcp add --help`

- Exit code: `0` · succeeded · duration 1.67 s · stdout 2554 B · stderr 0 B

````text
Usage: qwen mcp add [options] <name> <commandOrUrl> [args...]

Positionals:
  name          Name of the server                           [string] [required]
  commandOrUrl  Command (stdio) or URL (sse, http)           [string] [required]

Options:
  -s, --scope                    Configuration scope (user or project)
                         [string] [choices: "user", "project"] [default: "user"]
  -t, --transport                Transport type (stdio, sse, http). Auto-detecte
                                 d from URL if not specified.
                                      [string] [choices: "stdio", "sse", "http"]
  -e, --env                      Set environment variables (e.g. -e KEY=value)
                                                                         [array]
  -H, --header                   Set HTTP headers for SSE and HTTP transports (e
                                 .g. -H "X-Api-Key: abc123" -H "Authorization: B
                                 earer abc123")                          [array]
      --timeout                  Set connection timeout in milliseconds [number]
      --trust                    Trust the server (bypass its tool call confirma
                                 tions in a trusted workspace)         [boolean]
      --description              Set the description for the server     [string]
      --include-tools            A comma-separated list of tools to include
                                                                         [array]
      --exclude-tools            A comma-separated list of tools to exclude
                                                                         [array]
      --oauth-client-id          OAuth client ID for MCP server authentication
                                                                        [string]
      --oauth-client-secret      OAuth client secret for MCP server authenticati
                                 on                                     [string]
      --oauth-redirect-uri       OAuth redirect URI (e.g., https://your-server.c
                                 om/oauth/callback). Defaults to localhost for l
                                 ocal setups.                           [string]
      --oauth-authorization-url  OAuth authorization URL                [string]
      --oauth-token-url          OAuth token URL                        [string]
      --oauth-scopes             OAuth scopes (comma-separated)          [array]
  -h, --help                     Show help                             [boolean]
````

`$ qwen mcp remove --help`

- Exit code: `0` · succeeded · duration 1.55 s · stdout 360 B · stderr 0 B

````text
Usage: qwen mcp remove [options] <name>

Positionals:
  name  Name of the server                                   [string] [required]

Options:
  -s, --scope  Configuration scope (user or project)
                         [string] [choices: "user", "project"] [default: "user"]
  -h, --help   Show help                                               [boolean]
````

`$ qwen mcp list --help`

- Exit code: `0` · succeeded · duration 1.17 s · stdout 138 B · stderr 0 B

````text
qwen mcp list

List all configured MCP servers

Options:
  -h, --help  Show help                                                [boolean]
````

`$ qwen mcp reconnect --help`

- Exit code: `0` · succeeded · duration 1.75 s · stdout 317 B · stderr 0 B

````text
Usage: qwen mcp reconnect [options] [server-name]

Positionals:
  server-name  Name of the server to reconnect                          [string]

Options:
  -a, --all   Reconnect all configured servers        [boolean] [default: false]
  -h, --help  Show help                                                [boolean]
````

`$ qwen mcp approve --help`

- Exit code: `0` · succeeded · duration 1.1 s · stdout 366 B · stderr 0 B

````text
Usage: qwen mcp approve [options] [name]

Positionals:
  name  Name of the gated server to approve                             [string]

Options:
      --all   Approve all gated servers in this workspace
                                                      [boolean] [default: false]
  -h, --help  Show help                                                [boolean]
````

`$ qwen mcp reject --help`

- Exit code: `0` · succeeded · duration 1.52 s · stdout 364 B · stderr 0 B

````text
Usage: qwen mcp reject [options] [name]

Positionals:
  name  Name of the gated server to reject                              [string]

Options:
      --all   Reject all gated servers in this workspace
                                                      [boolean] [default: false]
  -h, --help  Show help                                                [boolean]
````

`$ qwen extensions settings set --help`

- Exit code: `0` · succeeded · duration 1.53 s · stdout 3061 B · stderr 0 B

````text
qwen extensions settings set [--scope] <name> <setting>

Set a specific setting for an extension.

Positionals:
  name     Name of the extension to configure.  [string] [required]
  setting  The setting to configure (name or env var).  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --scope                    The scope to set the setting in.  [string] [choices: "user", "workspace"] [default: "user"]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions settings list --help`

- Exit code: `0` · succeeded · duration 0.99 s · stdout 2820 B · stderr 0 B

````text
qwen extensions settings list <name>

List all settings for an extension.

Positionals:
  name  Name of the extension.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions sources add --help`

- Exit code: `0` · succeeded · duration 1.01 s · stdout 2895 B · stderr 0 B

````text
qwen extensions sources add <source>

Adds a marketplace source (Claude format).

Positionals:
  source  The marketplace source to add: owner/repo (GitHub), a git or https URL, or a local path.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions sources remove --help`

- Exit code: `0` · succeeded · duration 1.01 s · stdout 2831 B · stderr 0 B

````text
qwen extensions sources remove <name>

Removes a marketplace source.

Positionals:
  name  The name of the marketplace to remove.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions sources list --help`

- Exit code: `0` · succeeded · duration 1.06 s · stdout 2748 B · stderr 0 B

````text
qwen extensions sources list

Lists configured marketplace sources.

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen extensions sources update --help`

- Exit code: `0` · succeeded · duration 1.16 s · stdout 2857 B · stderr 0 B

````text
qwen extensions sources update <name>

Re-fetches a marketplace source and its plugin listing.

Positionals:
  name  The name of the marketplace to update.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen agents join --help`

- Exit code: `0` · succeeded · duration 1.03 s · stdout 3338 B · stderr 0 B

````text
qwen agents join <link>

Join a coordinator as an Agent Host from the running local qwen serve (no restart)

Positionals:
  link  The join link shown by the coordinator  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --daemon-url               Local daemon base URL (default: $QWEN_DAEMON_URL or http://127.0.0.1:4170)  [string]
      --token                    Local daemon bearer token (default: $QWEN_SERVER_TOKEN or $QWEN_DAEMON_TOKEN)  [string]
      --workspace                Workspace on the local daemon that joins (default: current directory)  [string]
      --allow-http               Allow a plain-HTTP coordinator outside loopback (trusted networks only)  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen batch run --help`

- Exit code: `0` · succeeded · duration 1.07 s · stdout 3192 B · stderr 0 B

````text
qwen batch run <plan>

Run an agent-prepared batch plan: assemble requests, submit, record the task

Positionals:
  plan  Plan JSON (usually written by the /batch-api skill): shared rules + source/target items  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --dry-run                  Assemble and show items, frozen settings and the estimate without uploading; prints a snapshot digest  [boolean] [default: false]
      --expect                   Submit only if the batch still matches this snapshot digest from --dry-run  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen batch collect --help`

- Exit code: `0` · succeeded · duration 1.09 s · stdout 3105 B · stderr 0 B

````text
qwen batch collect <task-id>

Collect a workflow task: reconcile, download, validate, and deliver results

Positionals:
  task-id  Task id printed by `qwen batch run`  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --wait                     Poll (over HTTP, holding no lock) until the batch settles, then collect  [boolean] [default: false]
      --timeout                  Seconds to wait with --wait before giving up (default: none)  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen batch retry --help`

- Exit code: `0` · succeeded · duration 1.5 s · stdout 2934 B · stderr 0 B

````text
qwen batch retry <task-id>

Resubmit only the failed items of a workflow task

Positionals:
  task-id  Task id  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --max-output-tokens        Output limit for the new attempt; required to resend items that were truncated  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen batch cancel --help`

- Exit code: `0` · succeeded · duration 1.72 s · stdout 2847 B · stderr 0 B

````text
qwen batch cancel <task-id>

Cancel a workflow task's active batch (already-completed requests are still billed)

Positionals:
  task-id  Task id  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen batch list --help`

- Exit code: `0` · succeeded · duration 1.32 s · stdout 2749 B · stderr 0 B

````text
qwen batch list

List all recorded workflow tasks with their project

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen batch check --help`

- Exit code: `0` · succeeded · duration 1.49 s · stdout 2799 B · stderr 0 B

````text
qwen batch check

Verify credentials and the Batch route, and show the settings a run would freeze (no billed request)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen batch clean --help`

- Exit code: `0` · succeeded · duration 1.7 s · stdout 2998 B · stderr 0 B

````text
qwen batch clean <task-id>

Delete a workflow task's local record (cancels nothing; refuses while a batch may be running)

Positionals:
  task-id  Task id  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --force                    Delete even if a batch may still be running or uncollected (it is not cancelled)  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen board show --help`

- Exit code: `0` · succeeded · duration 1.39 s · stdout 2889 B · stderr 0 B

````text
qwen board show

Print the board once

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --board                    Board name  [string]
      --as                       Declared actor name  [string]
      --json                     Emit JSON  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen board task --help`

- Exit code: `0` · succeeded · duration 1.76 s · stdout 2961 B · stderr 0 B

````text
qwen board task <subject>

Create a task

Positionals:
  subject  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --board                    Board name  [string]
      --as                       Declared actor name  [string]
      --json                     Emit JSON  [boolean]
      --owner  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen board claim --help`

- Exit code: `0` · succeeded · duration 1.74 s · stdout 2939 B · stderr 0 B

````text
qwen board claim <id>

Take ownership of a task

Positionals:
  id  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --board                    Board name  [string]
      --as                       Declared actor name  [string]
      --json                     Emit JSON  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen board done --help`

- Exit code: `0` · succeeded · duration 1.68 s · stdout 2960 B · stderr 0 B

````text
qwen board done <id>

Complete a task you own

Positionals:
  id  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --board                    Board name  [string]
      --as                       Declared actor name  [string]
      --json                     Emit JSON  [boolean]
      --note  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen board ask --help`

- Exit code: `0` · succeeded · duration 1.39 s · stdout 3109 B · stderr 0 B

````text
qwen board ask <to> <question>

Ask another actor a question

Positionals:
  to  [string] [required]
  question  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --board                    Board name  [string]
      --as                       Declared actor name  [string]
      --json                     Emit JSON  [boolean]
      --about  [string]
      --wait  [boolean]
      --timeout  [number] [default: 30]
      --ttl  [number] [default: 900]
  -h, --help                     Show help  [boolean]
````

`$ qwen board answer --help`

- Exit code: `0` · succeeded · duration 1.51 s · stdout 2985 B · stderr 0 B

````text
qwen board answer <id> <answer>

Answer an ask addressed to you

Positionals:
  id  [string] [required]
  answer  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --board                    Board name  [string]
      --as                       Declared actor name  [string]
      --json                     Emit JSON  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen board decline --help`

- Exit code: `0` · succeeded · duration 1.46 s · stdout 2987 B · stderr 0 B

````text
qwen board decline <id> <reason>

Decline an ask addressed to you

Positionals:
  id  [string] [required]
  reason  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --board                    Board name  [string]
      --as                       Declared actor name  [string]
      --json                     Emit JSON  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen board prune --help`

- Exit code: `0` · succeeded · duration 1.04 s · stdout 2952 B · stderr 0 B

````text
qwen board prune

Remove settled items older than a cutoff

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --board                    Board name  [string]
      --as                       Declared actor name  [string]
      --json                     Emit JSON  [boolean]
      --older-than  [number] [default: 7]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon start --help`

- Exit code: `0` · succeeded · duration 0.66 s · stdout 3793 B · stderr 0 B

````text
qwen daemon start

Start a local qwen serve daemon in the background

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     TCP port (default 4170; 0 picks an ephemeral port)  [number]
      --hostname                 Interface to bind  [string] [default: "127.0.0.1"]
      --workspace                Workspace path; repeat for multiple; defaults to the current directory  [array]
      --conversations-dir        Absolute Conversations working-directory root (overrides QWEN_CONVERSATIONS_DIR)  [string]
      --web                      Serve the Web Shell; use --no-web for API-only  [boolean] [default: true]
      --require-auth             Require the bearer token even on loopback  [boolean] [default: false]
      --token                    Bearer token for the child; prefer QWEN_SERVER_TOKEN  [string]
      --save-token               Persist the bearer token in a 0600 sidecar for daemon token  [boolean] [default: false]
      --wait                     Wait until the daemon runtime is serving before returning  [boolean] [default: false]
      --json                     Output a JSON summary  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon status --help`

- Exit code: `0` · succeeded · duration 0.64 s · stdout 3076 B · stderr 0 B

````text
qwen daemon status

List local qwen serve daemons and their health

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --json                     Output one JSON object per daemon  [boolean] [default: false]
      --prune                    Remove records whose process is gone  [boolean] [default: false]
      --detail                   Fetch /daemon/status for version, uptime, active sessions, and issue count  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon logs --help`

- Exit code: `0` · succeeded · duration 0.67 s · stdout 3017 B · stderr 0 B

````text
qwen daemon logs

Show or follow a local daemon log file

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     Daemon port; required when more than one is registered  [number]
  -f, --follow                   Keep printing new lines  [boolean] [default: false]
  -n, --lines                    Number of trailing lines to print first  [number] [default: 50]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon stop --help`

- Exit code: `0` · succeeded · duration 0.72 s · stdout 3028 B · stderr 0 B

````text
qwen daemon stop

Stop a local qwen serve daemon

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     Daemon port; required when more than one is registered  [number]
      --all                      Stop every registered daemon  [boolean] [default: false]
      --force                    SIGKILL a daemon that does not exit after SIGTERM  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon restart --help`

- Exit code: `0` · succeeded · duration 0.73 s · stdout 3438 B · stderr 0 B

````text
qwen daemon restart

Restart a local qwen serve daemon on its recorded port and workspaces

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     Daemon port; required when more than one is registered  [number]
      --token                    Bearer token for the restarted daemon; a running bearer daemon must accept it. Prefer QWEN_SERVER_TOKEN  [string]
      --web                      Serve the Web Shell; defaults to the recorded mode, use --no-web for API-only  [boolean]
      --require-auth             Require the bearer token even on loopback; defaults to the recorded setting  [boolean]
      --force                    Pass --force to daemon stop: confirm the Windows hard kill, or SIGKILL a POSIX daemon that does not exit after SIGTERM  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon token --help`

- Exit code: `0` · succeeded · duration 0.65 s · stdout 3014 B · stderr 0 B

````text
qwen daemon token

Show or remove a persisted daemon bearer token

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     Daemon port; required when more than one is registered  [number]
      --json                     Output a JSON object  [boolean] [default: false]
      --remove                   Remove the persisted token  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon link --help`

- Exit code: `0` · succeeded · duration 0.66 s · stdout 3123 B · stderr 0 B

````text
qwen daemon link

Manage the grants that let other daemons start sub-sessions here

Commands:
  qwen daemon link grant <label>   Let another daemon start sub-sessions here; prints the secret once
  qwen daemon link revoke <label>  Revoke a grant; its next request is refused
  qwen daemon link list            List the grants other daemons hold

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     Daemon port; required when more than one is registered  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen sessions list --help`

- Exit code: `0` · succeeded · duration 0.68 s · stdout 2888 B · stderr 0 B

````text
qwen sessions list

List sessions

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --json                     Output as JSON Lines  [boolean] [default: false]
      --limit                    Maximum number of sessions to show  [number] [default: 20]
  -h, --help                     Show help  [boolean]
````

`$ qwen sessions ps --help`

- Exit code: `0` · succeeded · duration 0.71 s · stdout 2827 B · stderr 0 B

````text
qwen sessions ps

List registered and managed Qwen Code sessions

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --json                     Output as JSON Lines  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen sessions controllers --help`

- Exit code: `0` · succeeded · duration 0.98 s · stdout 3010 B · stderr 0 B

````text
qwen sessions controllers

Manage the controller tokens that may drive your sessions

Commands:
  qwen sessions controllers add          Mint a controller token and print it once
  qwen sessions controllers list         List the controllers this Qwen home trusts
  qwen sessions controllers remove <id>  Revoke a controller by id

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel start --help`

- Exit code: `0` · succeeded · duration 1.21 s · stdout 2857 B · stderr 0 B

````text
qwen channel start [name]

Start channels (all if no name given, or a single named channel)

Positionals:
  name  Channel name (omit to start all configured channels)  [string]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel stop --help`

- Exit code: `0` · succeeded · duration 0.8 s · stdout 2961 B · stderr 0 B

````text
qwen channel stop

Stop the running channel service

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --daemon-url               Stop channels managed by the daemon at this URL  [string]
      --token                    Daemon bearer token  [string]
      --timeout                  Request timeout in milliseconds  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel status --help`

- Exit code: `0` · succeeded · duration 0.78 s · stdout 2957 B · stderr 0 B

````text
qwen channel status

Show channel service status

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --daemon-url               Read channel state from the daemon at this URL  [string]
      --token                    Daemon bearer token  [string]
      --timeout                  Request timeout in milliseconds  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel reload --help`

- Exit code: `0` · succeeded · duration 0.77 s · stdout 3066 B · stderr 0 B

````text
qwen channel reload

Reload the daemon-managed channel worker so it re-reads settings.json

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --daemon-url               Daemon base URL (default: $QWEN_DAEMON_URL or http://127.0.0.1:4170)  [string]
      --token                    Bearer token (default: $QWEN_SERVER_TOKEN or $QWEN_DAEMON_TOKEN)  [string]
      --timeout                  Request timeout in milliseconds  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel set --help`

- Exit code: `0` · succeeded · duration 0.81 s · stdout 3159 B · stderr 0 B

````text
qwen channel set <names..>

Set the channel selection for a running qwen serve daemon

Positionals:
  names  Channel names, or the single value "all"  [array] [required] [default: []]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --daemon-url               Daemon base URL (default: $QWEN_DAEMON_URL or http://127.0.0.1:4170)  [string]
      --token                    Bearer token (default: $QWEN_SERVER_TOKEN or $QWEN_DAEMON_TOKEN)  [string]
      --timeout                  Request timeout in milliseconds  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel pairing --help`

- Exit code: `0` · succeeded · duration 1.11 s · stdout 2920 B · stderr 0 B

````text
qwen channel pairing

Manage DM and group pairing requests

Commands:
  qwen channel pairing list <name>            List pending pairing requests for a channel
  qwen channel pairing approve <name> <code>  Approve a pending pairing request

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel configure-weixin --help`

- Exit code: `0` · succeeded · duration 1.86 s · stdout 2851 B · stderr 0 B

````text
qwen channel configure-weixin [action]

Configure WeChat channel (login via QR code)

Positionals:
  action  "clear" to remove stored credentials, omit to login  [string]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr prepare --help`

- Exit code: `0` · succeeded · duration 1.32 s · stdout 3626 B · stderr 0 B

````text
qwen autofix-pr prepare <pr>

Check that a PR can be watched and pushed to, then create its worktree and state file (re-running resumes an existing watch)

Positionals:
  pr  PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --repo                     The PR repository as <owner>/<repo>  [string] [required]
      --host                     GitHub host (omitted: inherit an exported GH_HOST, else github.com)  [string]
      --take-over                Move a watch of this PR that another session owns to this session  [boolean] [default: false]
      --in-place                 Fix in the user's own checkout of the PR head branch: attended, foreground, nothing ever discarded (one round per start; --watch only records consent for scheduled rounds, which `schedule` creates)  [boolean] [default: false]
      --watch                    With --in-place: record that the start consented to scheduled rounds (required by schedule)  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr snapshot --help`

- Exit code: `0` · succeeded · duration 0.91 s · stdout 3798 B · stderr 0 B

````text
qwen autofix-pr snapshot <pr>

Read a PR and print what changed since the last check, plus the next action (stop, resync, fix or wait); with --gate, print only new transitions and nothing when quiet

Positionals:
  pr  PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --repo                     <owner>/<repo> of the PR. With --gate it is needed on the first run unless the PR was prepared here.  [string]
      --host                     GitHub host (default: GH_HOST, else with --gate the host the PR is already watched on, else github.com)  [string]
      --gate                     Probe mode for a scheduled task gate: no worktree, a cursor in .qwen/tmp, only transitions since the last run on stdout and nothing when there are none  [boolean] [default: false]
      --session                  With --gate: the session whose scheduled task runs the gate (prepare's sessionId); a watch another session took over answers stop  [string]
      --task                     The scheduled task's id (schedule's task): with --gate, a watch another task drives answers stop; without, a round woken by another task is refused  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr ci-log --help`

- Exit code: `0` · succeeded · duration 1.11 s · stdout 3232 B · stderr 0 B

````text
qwen autofix-pr ci-log <pr> <run-id>

Save the tail of a GitHub Actions run's failed job logs to a file and print its path

Positionals:
  pr      PR number prepared with `qwen autofix-pr prepare`  [number] [required]
  run-id  Workflow run id (the `runId` of a `ci_failed` event)  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --lines                    Lines to keep from the end of each failed job  [number] [default: 200]
      --task                     The scheduled task that woke the round (its prompt's --task): refused unless it still drives the watch  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr push --help`

- Exit code: `0` · succeeded · duration 1.25 s · stdout 3152 B · stderr 0 B

````text
qwen autofix-pr push <pr>

Push the worktree's commits to the PR branch: fast-forward only, leased on the known head, never to the default branch

Positionals:
  pr  PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --task                     The scheduled task that woke the round (its prompt's --task): refused unless it still drives the watch  [string]
      --snapshot-round           Round id from the initiating snapshot; required to authorize review thread resolution  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr sync --help`

- Exit code: `0` · succeeded · duration 1.18 s · stdout 3189 B · stderr 0 B

````text
qwen autofix-pr sync <pr>

Adopt a PR head pushed by someone else: fast-forward the worktree to it, say what to merge first, or follow a rewritten history

Positionals:
  pr  PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --discard                  Return the worktree to the PR head, dropping a round's unpushed commits and uncommitted changes  [boolean] [default: false]
      --task                     The scheduled task that woke the round (its prompt's --task): refused unless it still drives the watch  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr reply --help`

- Exit code: `0` · succeeded · duration 1.09 s · stdout 3349 B · stderr 0 B

````text
qwen autofix-pr reply <pr> <plan>

Post a round's replies from a plan file and record the comments, failed checks and conflict it handled

Positionals:
  pr    PR number  [number] [required]
  plan  Path of the reply plan (JSON)  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --post                     Post the replies and the summary; --no-post only records what was handled  [boolean] [default: true]
      --resolve                  Resolve review threads marked fixed in the plan; --no-resolve leaves them open  [boolean] [default: true]
      --task                     The scheduled task that woke the round (its prompt's --task): refused unless it still drives the watch  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr rerun --help`

- Exit code: `0` · succeeded · duration 1.63 s · stdout 3089 B · stderr 0 B

````text
qwen autofix-pr rerun <pr> <run-id>

Re-run a run's failed jobs once per check and head, for a failure judged to be infrastructure

Positionals:
  pr      PR number  [number] [required]
  run-id  Actions run id (`runId` of a ci_failed event)  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --task                     The scheduled task that woke the round (its prompt's --task): refused unless it still drives the watch  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr schedule --help`

- Exit code: `0` · succeeded · duration 1.12 s · stdout 3513 B · stderr 0 B

````text
qwen autofix-pr schedule <pr>

Record a watch's scheduled task and print its cron, gate and prompt for cron_create

Positionals:
  pr  PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --every                    Minutes between checks (1, 2, 5, 10, 15, 30, 60; default 2)  [number]
      --reply                    Rounds post their replies; --no-reply records what they handled without posting  [boolean] [default: true]
      --resolve                  Rounds resolve review threads they fixed; --no-resolve leaves them open  [boolean] [default: true]
      --instructions             Take the user's instructions for every round from .qwen/tmp/autofix-pr-<pr>-instructions.txt  [boolean] [default: false]
      --again                    Schedule the task recorded already again, under a new id (after a take-over)  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr fix-start --help`

- Exit code: `0` · succeeded · duration 0.93 s · stdout 2949 B · stderr 0 B

````text
qwen autofix-pr fix-start <pr>

Open the attempt of a background fix agent (run by the session as it launches the agent)

Positionals:
  pr  PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --attempt                  The id the session opened the attempt with  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr fix-end --help`

- Exit code: `0` · succeeded · duration 0.7 s · stdout 3261 B · stderr 0 B

````text
qwen autofix-pr fix-end <pr>

Claim a background fix's attempt once its agent ended, and print what the rest of the round needs

Positionals:
  pr  PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --attempt                  The id the session opened the attempt with  [string] [required]
      --task                     The scheduled task that woke the round (its prompt's --task): refused unless it still drives the watch  [string]
      --abandon                  End an attempt no round claims (run by the session): remove the marker, keep the round's snapshot  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr status --help`

- Exit code: `0` · succeeded · duration 0.68 s · stdout 3042 B · stderr 0 B

````text
qwen autofix-pr status [pr]

List this clone's watches from their files: head, pushes, owning session, last check and round, and what needs a human

Positionals:
  pr  Only this PR  [number]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --work                     Say what each worktree holds that the PR does not (--no-work skips that git scan, for a quick ownership check)  [boolean] [default: true]
  -h, --help                     Show help  [boolean]
````

`$ qwen autofix-pr cleanup --help`

- Exit code: `0` · succeeded · duration 0.66 s · stdout 3143 B · stderr 0 B

````text
qwen autofix-pr cleanup <pr>

End a watch: remove its worktree, branch and state file unless the worktree holds unpushed work

Positionals:
  pr  PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --force                    Remove even when the worktree holds unpushed work or another session owns the watch  [boolean] [default: false]
      --take-over                Take the watch from the session that owns it first; unpushed work is still kept  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel pairing list --help`

- Exit code: `0` · succeeded · duration 0.74 s · stdout 2948 B · stderr 0 B

````text
qwen channel pairing list <name>

List pending pairing requests for a channel

Positionals:
  name  Channel name  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --cwd                      Workspace directory the channel runs in (defaults to the current directory)  [string] [default: "."]
  -h, --help                     Show help  [boolean]
````

`$ qwen channel pairing approve --help`

- Exit code: `0` · succeeded · duration 0.76 s · stdout 2990 B · stderr 0 B

````text
qwen channel pairing approve <name> <code>

Approve a pending pairing request

Positionals:
  name  Channel name  [string] [required]
  code  Pairing code  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --cwd                      Workspace directory the channel runs in (defaults to the current directory)  [string] [default: "."]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon link grant --help`

- Exit code: `0` · succeeded · duration 0.68 s · stdout 3095 B · stderr 0 B

````text
qwen daemon link grant <label>

Let another daemon start sub-sessions here; prints the secret once

Positionals:
  label  A name for the daemon this grant is for  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     Daemon port; required when more than one is registered  [number]
      --workspace                A workspace path or id the grant reaches; repeat for more. Default: every trusted workspace  [array]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon link revoke --help`

- Exit code: `0` · succeeded · duration 0.62 s · stdout 2919 B · stderr 0 B

````text
qwen daemon link revoke <label>

Revoke a grant; its next request is refused

Positionals:
  label  The grant to revoke  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     Daemon port; required when more than one is registered  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen daemon link list --help`

- Exit code: `0` · succeeded · duration 0.73 s · stdout 2836 B · stderr 0 B

````text
qwen daemon link list

List the grants other daemons hold

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --port                     Daemon port; required when more than one is registered  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen review run --help`

- Exit code: `0` · succeeded · duration 0.93 s · stdout 4661 B · stderr 0 B

````text
qwen review run [target]

Run a full /review non-interactively and print the verdict (machine-readable with --json)

Positionals:
  target  What to review: a PR number, a PR URL, or a file path; omit to review the local working tree  [string]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --effort                   The review effort. Defaults to the skill default for the target (high for a PR, medium locally).  [string] [choices: "low", "medium", "high"]
      --comment                  Authorise posting the review to GitHub (PR targets only) — same meaning as `/review <pr> --comment`  [boolean] [default: false]
      --resume                   Continue an interrupted review of this PR when its on-disk state still matches, instead of starting over (PR targets only) — same meaning as `/review <pr> --resume`. Falls back to a fresh review when nothing can be resumed. Not for a re-review after new commits — that is a plain run whose delta the incremental check scopes at high effort.  [boolean] [default: false]
      --json                     Print the full result as JSON on stdout  [boolean] [default: false]
      --fail-on                  Exit 3 when the review completes with this outcome — lets CI gate on the verdict without parsing output  [string] [choices: "none", "request-changes"] [default: "none"]
      --timeout-minutes          Terminate the review after this long without a verdict (exit 1). An explicit value also sets the soft deadline and tail reserve; huge reviews use at most 3 audit rounds, and a budget-stopped audit caps an otherwise-Approve verdict at Comment.  [number] [default: 120]
      --approval-mode            Approval mode for the child CLI. The default is yolo: headless runs cannot answer confirmation prompts, and anything still unapproved would be auto-denied mid-review.  [string] [choices: "plan", "default", "auto-edit", "auto", "yolo"] [default: "yolo"]
      --quiet                    Suppress the child CLI progress stream on stderr  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen review parse-args --help`

- Exit code: `0` · succeeded · duration 1.22 s · stdout 3477 B · stderr 0 B

````text
qwen review parse-args [raw]

Parse the /review skill argument string (--comment, --fix, --resume, --effort, --severity-floor, --topology, target disambiguation) and emit the verdict as JSON; pass the string on stdin via --stdin (a positional that begins with a dash never reaches this handler — yargs rejects it as an unknown flag)

Positionals:
  raw  The raw argument string as a single (quoted) argument — only safe when it cannot begin with a dash or contain quotes; otherwise use --stdin  [string]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --stdin                    Read the raw argument string from stdin (one trailing newline is stripped). Immune to flag-first strings and shell quoting; this is the form the /review skill uses.  [boolean]
      --out                      Also write the JSON verdict to this path  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review match-remote --help`

- Exit code: `0` · succeeded · duration 1.05 s · stdout 3445 B · stderr 0 B

````text
qwen review match-remote

Print the git remote whose URL matches an owner/repo by exact host + owner/repo equality (exit 6 when none, exit 7 when several)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --owner                    The repository owner (from the PR URL, or `review meta`)  [string] [required]
      --repo                     The repository name  [string] [required]
      --host                     The PR's host — from its URL, or from `review meta` for a bare number (omitted: inherit an operator-exported GH_HOST, else github.com)  [string]
      --group-path               The target's FULL group path (`group/subgroup/project`) when its URL carries a nested group — compares every path segment against nested-group remotes (without it only the last two segments are compared)  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review meta --help`

- Exit code: `0` · succeeded · duration 1.1 s · stdout 3434 B · stderr 0 B

````text
qwen review meta [pr_number]

Print the review platform identity facts for this repository (and, with a PR number, its live head SHA and URL) as one JSON object

Positionals:
  pr_number  A PR number — adds its live headSha and webUrl to the output  [number]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --repo                     owner/repo — skips the cwd repository resolution (a bare number resolves through the upstream of a fork clone)  [string]
      --host                     The host the target lives on. The canonical Aone hosts (code.alibaba-inc.com / gitlab.alibaba-inc.com) select the a1 backend — a non-canonical *.alibaba-inc.com host is a GitHub Enterprise instance and stays on gh; omitted: detected from the clone's origin, else GitHub (GH_HOST, then github.com).  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review issue-context --help`

- Exit code: `0` · succeeded · duration 1.11 s · stdout 3592 B · stderr 0 B

````text
qwen review issue-context <pr_number>

Fetch a PR's closing issues (title, body, comments — each from its own repository) and render them as one Markdown evidence file

Positionals:
  pr_number  The PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --repo                     The PR repository, owner/repo  [string] [required]
      --host                     The host the target lives on. The canonical Aone hosts (code.alibaba-inc.com / gitlab.alibaba-inc.com) select the a1 backend — a non-canonical *.alibaba-inc.com host is a GitHub Enterprise instance and stays on gh; omitted: detected from the clone's origin, else GitHub (GH_HOST, then github.com).  [string]
      --issue                    Also fetch this issue (repeatable): `123` (the PR's repo) or `owner/repo#123` (a referenced issue in a DIFFERENT repo)  [array]
      --out                      Where to write the Markdown evidence file  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review fetch-diff --help`

- Exit code: `0` · succeeded · duration 0.79 s · stdout 3322 B · stderr 0 B

````text
qwen review fetch-diff <pr_number>

Write a PR's full unified diff to a file

Positionals:
  pr_number  The PR number  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --repo                     The PR repository, owner/repo  [string] [required]
      --host                     The host the target lives on. The canonical Aone hosts (code.alibaba-inc.com / gitlab.alibaba-inc.com) select the a1 backend — a non-canonical *.alibaba-inc.com host is a GitHub Enterprise instance and stays on gh; omitted: detected from the clone's origin, else GitHub (GH_HOST, then github.com).  [string]
      --out                      Where to write the diff  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review comment-body --help`

- Exit code: `0` · succeeded · duration 0.81 s · stdout 3807 B · stderr 0 B

````text
qwen review comment-body <id>

Print one comment body — the fetch a pr-context truncation note names

Positionals:
  id  The comment id (a review id, inline-comment id, or issue-comment id)  [number] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --kind                     Which collection the id belongs to: a review summary, an inline (diff) comment, or an issue-level comment  [string] [required] [choices: "review", "inline", "issue"]
      --pr                       The PR number — required with --kind review (GitHub), and with every kind on Aone (comment bodies are addressed per-MR)  [number]
      --repo                     The repository, owner/repo  [string] [required]
      --host                     The host the target lives on. The canonical Aone hosts (code.alibaba-inc.com / gitlab.alibaba-inc.com) select the a1 backend — a non-canonical *.alibaba-inc.com host is a GitHub Enterprise instance and stays on gh; omitted: detected from the clone's origin, else GitHub (GH_HOST, then github.com).  [string]
      --out                      Write the body to this file instead of stdout (for tails too long for one shell preview)  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review fetch-pr --help`

- Exit code: `0` · succeeded · duration 0.71 s · stdout 6962 B · stderr 0 B

````text
qwen review fetch-pr <pr_number> <owner_repo>

Prepare a PR review worktree: clean stale state, fetch the PR HEAD, create a worktree, and write a JSON state report

Positionals:
  pr_number   PR number  [string] [required]
  owner_repo  GitHub "owner/repo"  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --remote                   Git remote to fetch from (use "upstream" for fork-based workflows)  [string] [default: "origin"]
      --out                      Output JSON path (will be overwritten)  [string] [required]
      --host                     The host the target lives on — it selects the platform, i.e. whether the fetch uses pull/<n>/head or refs/merge-requests/<id>/head. An Aone host (*.alibaba-inc.com) selects the Aone backend; omitted: detected from the remote under review, else the clone's origin, else GitHub.  [string]
      --max-chunk-lines          Target size, in diff lines, of each review chunk. A chunk boundary falls on a hunk boundary; a hunk larger than this is split only at a top-level declaration, never inside a function.  [number] [default: 400]
      --resume                   Continue an interrupted run of this PR when its on-disk state still matches (worktree at the fetched SHA, diff bytes unchanged, PR head unmoved, same model identity): keep the worktree, leave the plan untouched, and print {"resumed":true}. Falls through to a normal fresh fetch — printing {"resumed":false,"resumeRefused":"<reason>"} — whenever the state does not match.  [boolean] [default: false]
      --effort                   The review effort. `medium` (balanced) drops the adversarial personas (6a/6b/6c), the counter-frame audit (6d) and the language-pitfall and wrapper/proxy specialists (1d/1e) from the required roster; recorded in the plan so check-coverage, agent-prompt --roster and compose-review all read one value. Omit for the full (high) roster.  [string] [choices: "low", "medium", "high"]
      --deadline                 The review's wall, in minutes, recorded in the plan as a duration from the attempt's start — the round builder refuses a reverse-audit round that no longer fits inside it plus the tail reserve, and a `--resume` from a new session renews it. Omit for the topology's default (8h on a 3A diff, 12h on a 3B one, 16h when huge), which bounds a run that has stopped converging without touching a healthy one; `none` records no wall; a wall that cannot hold a convergence (two rounds plus the reserve — at or under ninety minutes under the default reserve, more under the shell's reserve / compose-floor overrides) is refused up front, and the fan-out before round 1 spends any wall too. Ignored on a resumed run once it parses (the grammar and the default rule still apply; the plan keeps its recorded wall). A QWEN_REVIEW_DEADLINE_EPOCH in the environment (CI) wins over the flag and the default. An explicit deadline, like the environment's, applies the huge tier's round reduction; the default does not. Pauses count against the wall and also price the next round; the Review Deadline section of the code-review docs gives the ceilings (about 3h20m / 5h20m / 7h20m on the 8h / 12h / 16h defaults).  [string]
      --since                    Incremental anchor: the head sha the last clean review round covered (from the review cache, or the posted ledger marker). Validated against the fetched history here — an anchor that is unknown, or not an ancestor of the head, falls back to the full diff with the reason in the report. Ancestry is skipped on Aone, where an update AMENDS the single CR commit and orphans the cached head, so the two heads' diff is the update itself; a valid anchor scopes the diff and the chunk plan to since..head. The decision is the report's `incremental` field.  [string]
      --since-model              WHO certified the --since anchor: the `lastModelId` beside it in the review cache, or the `model` beside the marker sha. Copy it through verbatim — do NOT compare it to anything yourself. The anchor is used only when it matches the identity running this review; otherwise the report says `cross-model-anchor` and the round reviews the full diff, because "clean up to this sha" is the recorded identity's verdict and this command validates an anchor against the history, never against who certified it.  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review capture-local --help`

- Exit code: `0` · succeeded · duration 0.78 s · stdout 5636 B · stderr 0 B

````text
qwen review capture-local

Capture staged + unstaged + untracked changes as one diff and partition it into review chunks

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --out                      Output JSON path for the chunk plan (will be overwritten)  [string] [required]
      --file                     Scope the capture to a single path (a `/review <file-path>` target)  [string]
      --target                   Target suffix for the artifact names. Defaults to `local`; a `--file` review derives it from the file path and ignores this.  [string] [default: "local"]
      --untracked                Include untracked, non-ignored files. On by default: `git diff` cannot see them, so without this a brand-new file goes unreviewed.  [boolean] [default: true]
      --effort                   The review effort. `medium` (balanced) drops the adversarial personas (6a/6b/6c), the counter-frame audit (6d) and the language-pitfall and wrapper/proxy specialists (1d/1e) from the required roster; recorded in the plan so check-coverage, agent-prompt --roster and compose-review all read one value. Omit for the full (high) roster.  [string] [choices: "low", "medium", "high"]
      --deadline                 The review's wall, in minutes, recorded in the plan as a duration from the attempt's start — the round builder refuses a reverse-audit round that no longer fits inside it plus the tail reserve. Omit for the topology's default (8h on a 3A diff, 12h on a 3B one, 16h when huge), which bounds a run that has stopped converging without touching a healthy one; `none` records no wall; a wall that cannot hold a convergence (two rounds plus the reserve — at or under ninety minutes under the default reserve, more under the shell's reserve / compose-floor overrides) is refused up front, and the fan-out before round 1 spends any wall too. A QWEN_REVIEW_DEADLINE_EPOCH in the environment (CI) wins over the flag and the default. An explicit deadline, like the environment's, applies the huge tier's round reduction; the default does not. Pauses count against the wall and also price the next round; the Review Deadline section of the code-review docs gives the ceilings (about 3h20m / 5h20m / 7h20m on the 8h / 12h / 16h defaults).  [string]
      --cache                    The previous local round's review cache — the file, or the DIRECTORY holding it (`.qwen/review-cache`), in which case this command resolves this target's cache file — the same spelling the plan publishes as `cachePath` — from the target IT derives. A path that does not exist yet is read as that directory unless it ends in `.json`. Prefer the directory for a file review: the target is this command's to compute, and a caller that predicts the name gets it wrong for any non-canonical spelling. When the anchor validates — same identity, same HEAD — the capture is scoped to files whose content changed since that round, widened by one import hop; on any refusal it degrades to the full capture and says why.  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review capture-tui --help`

- Exit code: `0` · succeeded · duration 0.73 s · stdout 4470 B · stderr 0 B

````text
qwen review capture-tui

Run a command in a throwaway PRIVATE tmux server and capture what it rendered — .ans always, .png when freeze is available — as evidence for rendering claims

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --command                  The command to run inside the capture terminal  [string] [required]
      --cwd                      Working directory for the command (default: current)  [string]
      --cols                     Terminal width — layout claims are claims about a width  [number] [default: 80]
      --rows                     Terminal height  [number] [default: 24]
      --settle-ms                Fixed delay before capturing (ignored when --until is set, and when a --ready gate times out)  [number] [default: 3000]
      --until                    Capture as soon as the pane text matches this regex; on timeout, capture anyway and record that the marker never appeared  [string]
      --ready                    Send --keys only after the pane matches this regex — keys fired at start straddle a slow-mounting UI and get partially eaten (measured); on timeout the keys are withheld and the manifest says so  [string]
      --keys                     tmux send-keys tokens sent after start (or after --ready matches), one per token (e.g. --keys "/review" Enter); a token starting with "-" must use the --keys=<token> form or yargs parses it as an unknown flag  [array]
      --out                      Output basename: <out>.ans, <out>.png (when rendered) and <out>.json (the manifest) are written  [string] [required]
      --timeout-ms               One shared deadline for the --ready gate and --until polling. NOT wall time: --settle-ms runs after it, and the freeze probe/render and the reap each carry their own belts (up to ~55s more on a wedged host)  [number] [default: 60000]
  -h, --help                     Show help  [boolean]
````

`$ qwen review plan-diff --help`

- Exit code: `0` · succeeded · duration 0.81 s · stdout 5222 B · stderr 0 B

````text
qwen review plan-diff <diff_path>

Partition a captured diff file into review chunks and write the plan as JSON

Positionals:
  diff_path  Path to a unified diff captured with the pinned flags  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --out                      Output JSON path (will be overwritten)  [string] [required]
      --pr                       The PR number this diff came from (lightweight cross-repo mode). Pass together with --repo, and ONLY after pr-context succeeded — it makes the roster require the issue-fidelity agent.  [number]
      --repo                     owner/repo of the PR, together with --pr  [string]
      --host                     The PR's host (GitHub Enterprise), together with --pr/--repo — recorded into the plan so Agent 0's issue-evidence fetch routes at it; github.com when omitted  [string]
      --max-chunk-lines          Target size, in diff lines, of each review chunk. A chunk boundary falls on a hunk boundary; a hunk larger than this is split only at a top-level declaration, never inside a function.  [number] [default: 400]
      --effort                   The review effort. `medium` (balanced) drops the adversarial personas (6a/6b/6c), the counter-frame audit (6d) and the language-pitfall and wrapper/proxy specialists (1d/1e) from the required roster; recorded in the plan so check-coverage, agent-prompt --roster and compose-review all read one value. Omit for the full (high) roster.  [string] [choices: "low", "medium", "high"]
      --deadline                 The review's wall, in minutes, recorded in the plan as a duration from the attempt's start — the round builder refuses a reverse-audit round that no longer fits inside it plus the tail reserve. Omit for the topology's default (8h on a 3A diff, 12h on a 3B one, 16h when huge), which bounds a run that has stopped converging without touching a healthy one; `none` records no wall; a wall that cannot hold a convergence (two rounds plus the reserve — at or under ninety minutes under the default reserve, more under the shell's reserve / compose-floor overrides) is refused up front, and the fan-out before round 1 spends any wall too. A QWEN_REVIEW_DEADLINE_EPOCH in the environment (CI) wins over the flag and the default. An explicit deadline, like the environment's, applies the huge tier's round reduction; the default does not. Pauses count against the wall and also price the next round; the Review Deadline section of the code-review docs gives the ceilings (about 3h20m / 5h20m / 7h20m on the 8h / 12h / 16h defaults).  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review cache-commit --help`

- Exit code: `0` · succeeded · duration 0.74 s · stdout 3386 B · stderr 0 B

````text
qwen review cache-commit

Promote a capture's cache candidate into .qwen/review-cache/, merged with the round's ledger

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --candidate                The capture's cache candidate (the plan's `cacheCandidatePath`)  [string] [required]
      --ledger                   A small JSON file with the round ledger: round, verdict, findingsCount, findings[]  [string] [required]
      --out                      The cache file to write (.qwen/review-cache/<target>.json)  [string] [required]
      --state-id                 The plan's `cacheCandidateStateId` — required for local and file rounds (any --out but `pr-<n>.json`), rejected for PR rounds: refuse a candidate whose stateId is not this one  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review repo-context --help`

- Exit code: `0` · succeeded · duration 0.75 s · stdout 3053 B · stderr 0 B

````text
qwen review repo-context

Attach bounded repository-specific context to a review plan

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     Existing review plan JSON to update  [string] [required]
      --worktree                 Repository worktree used to resolve context  [string] [required]
      --out                      Independent repository-context artifact path  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review pr-context --help`

- Exit code: `0` · succeeded · duration 0.77 s · stdout 3305 B · stderr 0 B

````text
qwen review pr-context <pr_number> <owner_repo>

Fetch PR metadata + existing comments and emit a Markdown context file for review agents

Positionals:
  pr_number   PR number  [string] [required]
  owner_repo  The repository, "owner/repo"  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --out                      Output Markdown path (will be overwritten)  [string] [required]
      --host                     The host the target lives on. An Aone host (*.alibaba-inc.com) selects the a1 backend; omitted: detected from the clone's origin, else GitHub (GH_HOST, then github.com). Baked into the emitted comment-body refetch commands.  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review comment-status --help`

- Exit code: `0` · succeeded · duration 0.77 s · stdout 3294 B · stderr 0 B

````text
qwen review comment-status <pr_number> <owner_repo>

Emit a per-thread status index for a PR's existing inline comments (anchor validity, code drift since each comment, replies, blocker signal)

Positionals:
  pr_number   PR number  [string] [required]
  owner_repo  GitHub "owner/repo"  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --out                      Output JSON path (will be overwritten)  [string] [required]
      --host                     The host the target lives on. An Aone host (*.alibaba-inc.com) selects the a1 backend; omitted: detected from the clone's origin, else GitHub (GH_HOST, then github.com).  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review load-rules --help`

- Exit code: `0` · succeeded · duration 0.78 s · stdout 3227 B · stderr 0 B

````text
qwen review load-rules <base_ref>

Read project review rules from the base branch (.qwen/review-rules.md, .github/copilot-instructions.md, AGENTS.md, QWEN.md) and write a combined Markdown file

Positionals:
  base_ref  Base ref to read rules from — typically the PR base branch (e.g. "origin/main"). Loading from the base branch (not the PR branch) prevents a malicious PR from injecting bypass rules.  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --out                      Output Markdown path (will be overwritten — empty if no rules found)  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review agent-prompt --help`

- Exit code: `0` · succeeded · duration 0.78 s · stdout 6941 B · stderr 0 B

````text
qwen review agent-prompt

Build a review agent's launch prompt from the plan (the diff path, its line ranges and the agent's own brief are welded in, not left to the caller to remember). Exit codes: 0 built; 4 a build was refused — the review time budget refused another reverse-audit round (BUDGET line on stderr), the plan's round cap refused one (ROUND CAP line), the compose floor refused a verifier so compose/submit still fit (VERIFY BUDGET line), or the focused profile skips reverse audit (PROFILE SKIP line; no stop marker or unreviewedDimensions entry is owed) — all termination rules, not errors: stop and compose, do not retry; 5 the reverse audit CONVERGED — every chunk holds two consecutive substantive dry audits and none is due a cold check, so stop the loop and proceed to Step 6 (also a termination rule, and a clean one: no disclosure is owed); anything else is a bad call or a broken plan.

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     Path to the plan report from fetch-pr / plan-diff / capture-local  [string] [required]
      --role                     The dimension this agent owns. Builds its WHOLE prompt — the diff's line ranges, the brief, the finding format, the severity definitions and the project rules. Pass it to the agent verbatim.  [string] [choices: "0", "2", "4", "5", "7", "docs-nav", "1a", "1b", "1c", "1d", "1e", "3a", "3b", "3c", "6a", "6b", "6c", "6d", "prose-exec", "test-matrix", "invariant-a", "invariant-b", "invariant-c", "verify", "reverse-audit", "fix-audit"]
      --chunk                    Which chunk id this agent owns (a Step 3B territory agent). With --role reverse-audit --round N it rebuilds ONE auditor of that round: a round already admitted is repaired without gates; a round never admitted answers to the same convergence and budget gates as --all-chunks.  [number]
      --file                     The heavily-rewritten file an invariant agent owns (--role invariant-a|invariant-b|invariant-c)  [string]
      --all-chunks               With --role reverse-audit --findings: build one block per chunk in one call, labelled and separated (Step 5, 3B). Never sample the output; each block is pasted verbatim to its own agent. From --round 3 on, a chunk whose two most recent audits were both substantive dry receipts is retired to alternating-round cold checks (the retirement note after the end-of-round line says which); a round where every chunk is retired and none is due exits 5 — the audit has converged.  [boolean]
      --roster                   Build EVERY prompt the plan requires — chunk, dimension and invariant agents alike — in one call, each labelled and separated. The list is the same one check-coverage reads out of the plan.  [boolean]
      --batch                    Emit a JSON batch manifest for emit-workflow, preserving the same admission and retirement gates  [boolean]
      --whole-diff               Build only the diff-reading block, for an agent whose brief this command does not hold (Agent 8, the diff-specialized finders). Prefer --role, which builds the whole prompt.  [boolean]
      --rules                    Path to the project rules file from `load-rules` (omit when the review has none)  [string]
      --findings                 Path to a file of findings for a --role verify (the shard it rules on) / --role reverse-audit (the cumulative confirmed list) build. The list is copied to a digest-named file the printed block points at, so you paste ONE short block however long the list is. The pointer is part of the recorded prompt (keyed per findings digest), so a launch that drops the read matches no record — paste the whole output verbatim, do not add a round number or reword it.  [string]
      --hunks                    Path to the hunks `--fix` applied (`fix-delta --since` output), for a --role fix-audit build. With --findings pointing at the outcome-bearing artifact, the command renders the `fixed` findings above the hunks into the one list file the block points at.  [string]
      --round                    Which round of a findings role this is (1-based). The CLI bakes it into the identity line and the record key, so pass it here instead of writing a round label into the prompt yourself — a hand-added label reads as a rewritten launch.  [number]
  -h, --help                     Show help  [boolean]
````

`$ qwen review emit-workflow --help`

- Exit code: `0` · succeeded · duration 0.78 s · stdout 3128 B · stderr 0 B

````text
qwen review emit-workflow

Emit a review roster or selected batch as a runnable workflow script, so it is dispatched by code instead of hand-launched

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     Path to the plan report from Step 1  [string] [required]
      --rules                    Path to the project rules from Step 2, if the project has any  [string]
      --batch                    Manifest paths emitted by agent-prompt --batch for this wave  [array]
  -h, --help                     Show help  [boolean]
````

`$ qwen review build-test --help`

- Exit code: `0` · succeeded · duration 0.77 s · stdout 5377 B · stderr 0 B

````text
qwen review build-test

Build the workspaces the diff changes (and what they compile against), test those plus their dependents, with a deadline the commands can actually meet

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     Path to the plan report from fetch-pr / plan-diff / capture-local  [string] [required]
      --worktree                 The tree to build in — the PR worktree for a PR review, or the project root for a local review. Never a PR-mode build of the main checkout.  [string] [required]
      --out                      Write the JSON report here  [string]
      --timeout                  Per-command deadline in seconds. Kept strictly below the 600s (600000ms) tool timeout the agent's brief welds onto the whole call, so a single hung command's own deadline fires — and build-test reports it as data — before the outer shell kill would discard the report. The default is sized to this repo's slowest single command (`npm test --workspace=packages/cli`, measured at 401s): a deadline below the slowest suite is not a margin, it is a guaranteed timeout. Commands that would SUM past the whole call are stopped and disclosed instead — see --budget and --resume.  [number] [default: 540]
      --budget                   Whole-call wall-clock budget in seconds, measured from the top of the call — install and build time count against it (default: 570s, what the shell tool's hard 600s ceiling leaves after headroom for process startup and the report write). A suite still gets whatever remains — a partial attempt is signal where a never-attempted suite is none — but a kill at that boundary is recorded as clamped: provisional, not "too slow", and --resume gives it a full deadline in the next call. Only suites the budget cannot attempt at all are named notRun. A partial report survives where the outer shell kill would discard the whole one.  [number]
      --install                  Fetch dependencies first: `npm ci`, or `corepack pnpm install` for a pnpm lockfile, when node_modules is absent  [boolean] [default: true]
      --build-only               Build, then stop — skip the changed workspaces' tests. For the merge-base tree an A/B probe compares against, whose suite says nothing about this PR.  [boolean] [default: false]
      --resume                   Continue the run recorded in --out instead of starting a new one: skip install and build (the tree is already installed and compiled) and run the suites the previous call left in notRun, plus any it started with a budget-shortened deadline and killed. Results merge into the same report. The 600s ceiling is per CALL, so this is how a repo whose suites do not fit one call still finishes them.  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen review base-tree --help`

- Exit code: `0` · succeeded · duration 0.76 s · stdout 3395 B · stderr 0 B

````text
qwen review base-tree

Build the PR's merge base in a sibling worktree, so a claim about changed behaviour can be measured against the code as it stood before

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     The plan report from fetch-pr (it carries `mergeBaseSha`)  [string] [required]
      --worktree                 The PR's worktree — the base tree is created beside it  [string] [required]
      --out                      Write the JSON report here  [string]
      --timeout                  Per-command deadline in seconds, as `build-test`'s  [number] [default: 300]
      --install                  Run `npm ci` (or `corepack pnpm install` for a pnpm lockfile) first when node_modules is absent  [boolean] [default: true]
  -h, --help                     Show help  [boolean]
````

`$ qwen review scratch-tree --help`

- Exit code: `0` · succeeded · duration 0.75 s · stdout 4237 B · stderr 0 B

````text
qwen review scratch-tree

Create this agent's own throwaway worktree at the commit under review, so probes, mutants and candidate fixes never touch the shared review worktree other agents are reading

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --worktree                 The PR worktree — the scratch tree is created beside it, at its HEAD  [string] [required]
      --label                    What makes this tree yours: pass the record key from your launch block. Two agents sharing a label share a tree, which is the race this command exists to remove.  [string] [required]
      --fetched-sha              The commit the worktree must hold, as fetch-pr recorded it in the plan: the shared-tree residue check pins the tree to it, so a healthy tree measures clean and a forged identity is refused. Without it an empty measurement is reported as unmeasured, never clean; malformed or disagreeing with the worktree HEAD, the command refuses before creating or resetting anything.  [string]
      --standalone               Stand the tree up as a standalone repository (its own .git, with the object store reached through an alternates pointer) instead of a linked worktree, so a git config, hook or ref write inside it stays inside it (the state does — a command-valued key written there still executes at the next git command run in the tree); rebuilt on every call, with no checkout or index refresh run in the user's repository to build it. For an agent that executes PR-authored instructions.  [boolean] [default: false]
      --out                      Write the JSON report here  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review test-delta --help`

- Exit code: `0` · succeeded · duration 0.74 s · stdout 3514 B · stderr 0 B

````text
qwen review test-delta

Rerun the PR side's failed test commands on the base tree and report which failing files are the PR's own (net-new) vs pre-existing (shared)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --report                   Agent 7's build-test report (its failed commands and outputs)  [string] [required]
      --baseline                 The BUILT base tree from `qwen review base-tree`  [string] [required]
      --plan                     Optional review plan JSON for tiered sandbox trust classification  [string]
      --pr-worktree              The PR worktree the report's failures were produced in — its root is stripped so both sides compare as repo-relative paths  [string]
      --out                      Write the JSON report here  [string]
      --timeout                  Per-command deadline in seconds, as build-test  [number] [default: 300]
  -h, --help                     Show help  [boolean]
````

`$ qwen review fix-delta --help`

- Exit code: `0` · succeeded · duration 0.82 s · stdout 3298 B · stderr 0 B

````text
qwen review fix-delta

Record the working tree before `--fix` edits it (--snapshot), then diff the tree against that record after the edits (--since): the hunks the fix applied, for the Step 6B fix audit. Never writes the user's index or the stash.

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --snapshot                 Record the working tree now, as a tree object, into --out  [boolean]
      --since                    A snapshot file from --snapshot; writes the diff from it to the tree now into --out (the review's own side files excluded)  [string]
      --out                      Where to write the snapshot (JSON) or the diff  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review drive --help`

- Exit code: `0` · succeeded · duration 0.83 s · stdout 4216 B · stderr 0 B

````text
qwen review drive

Start something, wait until it is really up, drive it, and capture what it did — readiness polled rather than slept on, completion proven by a sentinel, cleanup guaranteed

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --script                   Shell script to drive (its exit code is captured)  [string] [required]
      --cwd                      Working directory — usually the PR or base worktree  [string] [required]
      --ready                    Command polled until it exits 0 before driving (omit only when nothing needs to come up first)  [string]
      --ready-timeout            Seconds to wait for readiness  [number] [default: 60]
      --timeout                  Seconds to wait for the script to reach its sentinel  [number] [default: 300]
      --server                   tmux server name — namespaced so runs cannot capture each other  [string] [default: "qr-13774"]
      --capture                  name=<regex> read back out of this run's own output, e.g. baseUrl=listening on (https?://\S+). Repeatable. Group 1 when the pattern declares one, the whole match otherwise; null when nothing was captured — the pattern never matched, or its declared group did not participate. Keep patterns linear — no nested quantifiers like (a+)+: extraction runs after the drive ends, where no --timeout reaches, and a backtracking pattern hangs the run with no report. Use it for anything the service CHOSE rather than was told — above all the address it actually bound.  [array]
      --out                      Write the JSON report here  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review ab-drive --help`

- Exit code: `0` · succeeded · duration 0.76 s · stdout 4544 B · stderr 0 B

````text
qwen review ab-drive

Drive the SAME script against two trees (PR arm and base arm) and report the paired captures — same bytes both arms, shared upstream owned end to end, confounds named

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --script                   Shell script both arms run verbatim (required); AB_ARM (a|b) and AB_ARM_ROOT are exported, and the cwd is the arm root  [string]
      --arm-a                    Tree for arm a — conventionally the PR worktree (required)  [string]
      --arm-b                    Tree for arm b — conventionally the base-tree report's `path` (required)  [string]
      --ready                    Command polled (per arm, cwd = arm root, AB_* exported) until it exits 0 before that arm is driven  [string]
      --ready-timeout            Seconds to wait for each arm’s readiness  [number] [default: 60]
      --timeout                  Seconds each arm gets to reach its sentinel  [number] [default: 300]
      --shared                   Script for a shared upstream (a daemon, a mock provider). Fresh instance per arm by default; see --shared-once  [string]
      --shared-ready             Command polled until it exits 0 after starting --shared  [string]
      --shared-ready-timeout     Seconds to wait for the shared process  [number] [default: 60]
      --shared-once              One shared instance across BOTH arms (for observer-shaped drives where the arms only watch). Default is fresh-per-arm, because with sequential arms whatever arm a mutates is arm b’s starting state  [boolean] [default: false]
      --shared-cwd               Working directory for --shared. Default: the arm root (per-arm mode) or arm a’s root (--shared-once)  [string]
      --server                   tmux server name — namespaced so runs cannot capture each other  [string] [default: "qr-ab-13808"]
      --out                      Write the JSON report here  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review mock-provider --help`

- Exit code: `0` · succeeded · duration 0.74 s · stdout 3376 B · stderr 0 B

````text
qwen review mock-provider

Serve OpenAI (/v1/chat/completions) and Anthropic (/v1/messages) endpoints for the review to drive the real product against, recording every request as JSONL — the protocol is provided, the answers are yours; for any other kind of upstream, start it yourself and use `drive`

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --responder                Module exporting `respond(req)` returning {text} | {tool,args} | {status,body}  [string]
      --log                      Where to append the JSONL request record  [string] [required]
      --ttl                      Seconds to serve before shutting down on its own  [number] [default: 600]
      --out                      Write the JSON report here  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review extract-step --help`

- Exit code: `0` · succeeded · duration 0.75 s · stdout 3234 B · stderr 0 B

````text
qwen review extract-step

Extract one workflow step's run: script, verbatim, into an executable — with its env and ${{ }} stub list as metadata

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --workflow                 Path to the workflow YAML (in the tree being reviewed)  [string] [required]
      --job                      Job id  [string] [required]
      --step                     Step name, id, or 0-based index within the job (an all-digit value is always read as an index)  [string] [required]
      --out                      Where to write the executable script  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review script-lint --help`

- Exit code: `0` · succeeded · duration 0.75 s · stdout 3286 B · stderr 0 B

````text
qwen review script-lint

Run shellcheck/actionlint/hadolint over the executable scripts a diff changed, filtered to the changed lines; the evidence is what the linters say

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     Path to the plan report from Step 1  [string] [required]
      --worktree                 Path to the checkout whose files are linted  [string] [required]
      --diff                     Override the plan's captured diff (re-anchor refresh): ranges and the report's freshness hash bind to this diff instead  [string]
      --out                      Also write the report JSON to this path  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review dedup-candidates --help`

- Exit code: `0` · succeeded · duration 0.75 s · stdout 3152 B · stderr 0 B

````text
qwen review dedup-candidates

Drop pooled review candidates that restate entries the carried ledger already holds (posted findings and deferrals), before any verifier is spent on them; the report is what the verify shards are built from

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     Path to the plan report from Step 1  [string] [required]
      --candidates               JSON array of pooled candidates: {file, line?, title, severity}, extra fields ride through  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review revert-hunk --help`

- Exit code: `0` · succeeded · duration 0.84 s · stdout 3338 B · stderr 0 B

````text
qwen review revert-hunk

List the diff's hunks (--list), or apply exactly one in reverse in a tree — the "is this change load-bearing?" mutation, done by git instead of by hand

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --diff                     The unified diff file the plan records (required)  [string]
      --list                     Enumerate the hunks and their ids; touches no tree  [boolean]
      --hunk                     The hunk to revert, as <path>:<n> from --list  [string]
      --tree                     The tree to revert in — the verifier’s scratch tree, never the shared review worktree  [string]
      --out                      Also write the report JSON here  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review resolve-anchors --help`

- Exit code: `0` · succeeded · duration 0.8 s · stdout 3243 B · stderr 0 B

````text
qwen review resolve-anchors

Compute each finding's diff line from its quoted code snippet (never trust an agent's line number)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --diff                     Path to the captured diff (`diffPath` from fetch-pr / capture-local / plan-diff)  [string] [required]
      --input                    JSON array of findings: [{id, path, anchor, line?}]. `anchor` is a verbatim snippet from the diff; `line` is the agent's claim, used only to break ties.  [string] [required]
      --out                      Output JSON path (will be overwritten)  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review check-coverage --help`

- Exit code: `0` · succeeded · duration 0.71 s · stdout 2999 B · stderr 0 B

````text
qwen review check-coverage

Prove the diff was read, from the harness's own per-agent transcripts (not from any file the caller writes)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     Path to the plan report from Step 1  [string] [required]
      --out                      Output JSON path (will be overwritten)  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review cost-ledger --help`

- Exit code: `0` · succeeded · duration 0.75 s · stdout 2986 B · stderr 0 B

````text
qwen review cost-ledger

Aggregate this review's model-call cost from the harness's usage records

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     The plan report from Step 1 — its mtime marks the review start  [string] [required]
      --out                      Also write the full ledger as JSON to this path  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review presubmit --help`

- Exit code: `0` · succeeded · duration 0.71 s · stdout 4715 B · stderr 0 B

````text
qwen review presubmit <pr_number> <commit_sha> <owner_repo> <out_path>

Pre-submission checks for /review Step 7 (self-PR detection, CI status, existing-comments classification)

Positionals:
  pr_number   PR number  [string] [required]
  commit_sha  PR HEAD commit SHA  [string] [required]
  owner_repo  Target coordinate: GitHub "owner/repo" or Aone "group/project"  [string] [required]
  out_path    Output JSON path (will be overwritten)  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --host                     The host the target lives on. An Aone host (*.alibaba-inc.com) selects the a1 backend; omitted: detected from the clone's origin, else GitHub (GH_HOST, then github.com).  [string]
      --new-findings             Path to a JSON file shaped as [{path, line, start_line?, id?}] — the anchors of the comments you are about to post, one entry per location plus one id-less placeholder per body-only Critical. `line`/`start_line` come from the RESOLVED anchors (`resolve-anchors` writes them to `…-anchors-resolved.json` and names the range field `startLine`); rename `startLine` to `start_line` and keep only the four listed keys, dropping `anchor` and all other resolver metadata. An unexpected non-null key is refused and named in the report. `line` must be a nonnegative integer (missing/null means 0); `start_line`, when present, must be a positive integer with a positive `line`. `id` is the FINDING's carried ledger id (`R<round>-<n>`, from the carried-ledger set): join an aggregate's `<id>-k` back to the artifact's actual finding IDs, never blindly strip a trailing `-<n>`, and omit id on fresh findings. This is NOT the canonical findings artifact or either raw resolver file. When provided, existing comments are checked for same-(path, line) overlap with the new findings: an id-matched own-account comment — a root at the same location, or the pipeline's own carry-reply in that id's thread at any location — is reported in `repost` so the drop rule can exempt the re-post, and a fresh id could only corrupt that match.  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review test-efficacy --help`

- Exit code: `0` · succeeded · duration 0.75 s · stdout 3184 B · stderr 0 B

````text
qwen review test-efficacy <report>

Check whether the diff's new tests actually gate its new behaviour (unreachable + revert probe + statement-deletion mutants + per-hunk probes)

Positionals:
  report  Path to the fetch-pr / plan-diff report JSON  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --worktree                 Worktree to probe in  [string] [required]
      --base                     Base SHA to revert source files to  [string] [required]
      --out                      Output JSON path  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review test-plan --help`

- Exit code: `0` · succeeded · duration 0.7 s · stdout 3711 B · stderr 0 B

````text
qwen review test-plan

Rule on the PR Test Plan's checkable claims (paths, npm scripts, test counts) against the reviewed tree

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     The plan report from Step 1  [string] [required]
      --pr                       PR number  [string] [required]
      --repo                     owner/repo the PR belongs to  [string] [required]
      --worktree                 The PR's worktree — the tree claims are checked against  [string] [required]
      --build-test               Agent 7's build-test report; supplies the observed test counts and exit codes  [string]
      --out                      Write the JSON report here  [string]
      --host                     The host the target lives on. The canonical Aone hosts (code.alibaba-inc.com / gitlab.alibaba-inc.com) select the a1 backend (the body is the MR description) — a non-canonical *.alibaba-inc.com host is a GitHub Enterprise instance and stays on gh; omitted: detected from the clone's origin, else GitHub (GH_HOST, then github.com).  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review findings --help`

- Exit code: `0` · succeeded · duration 0.76 s · stdout 3824 B · stderr 0 B

````text
qwen review findings

Validate and canonicalize the review's findings into a JSON artifact, and — with --outcomes — record what happened to each one after --fix (refusing any ledger that does not account for every finding)

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --input                    JSON array of findings written by the review (or a saved review artifact/report object carrying the array as "findings")  [string] [required]
      --out                      Where to write the canonical findings artifact  [string] [required]
      --outcomes                 JSON array of {id, outcome, note?} recording what --fix did to each finding. Must cover every finding.  [string]
      --test-delta               The test-delta artifact. A Critical naming a test file that also failed on the merge base is held back to Suggestion, carrying the measurement that demoted it.  [string]
      --to-anchors               Also write the Step 7 resolver input: one {id, path, anchor, line?} per anchored location of every high-confidence Critical and Suggestion, ready for resolve-anchors.  [string]
      --print                    Also print one line per finding to stdout  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen review recover-findings --help`

- Exit code: `0` · succeeded · duration 0.77 s · stdout 3075 B · stderr 0 B

````text
qwen review recover-findings

Recover the certified agent results of an interrupted review run from the harness transcripts, for a resumed run to read back

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --plan                     The plan report from Step 1 (fetch-pr output)  [string] [required]
      --out                      Where to write the recovered final texts (Markdown, one section per certified agent)  [string] [required]
  -h, --help                     Show help  [boolean]
````

`$ qwen review publish-assets --help`

- Exit code: `0` · succeeded · duration 0.77 s · stdout 3966 B · stderr 0 B

````text
qwen review publish-assets

Publish review evidence images to the user-designated assets repository (QWEN_REVIEW_ASSETS_REPO) and emit commit-pinned URLs — gated on the same authorisation as submit

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --pr                       The pull request this evidence belongs to  [number] [required]
      --reviewed-repo            The owner/repo the reviewed PR lives in — strengthens the authorisation binding for URL-shaped review arguments; omit to bind by PR number alone  [string]
      --files                    Evidence image files to publish  [array]
      --findings                 Findings artifact whose per-finding assetFiles should be published  [string]
      --findings-out             Where to write the findings artifact with published URLs woven into each finding (requires --findings)  [string]
      --out                      Where to write the publish manifest  [string] [required]
      --host                     GitHub Enterprise host (defaults to github.com)  [string]
      --user-authorized          Pass ONLY when the user asked, in a message they typed this session, for this review to be published  [boolean] [default: false]
      --skill-args               Test seam: path to the recorded review arguments (ignored when a session id is present)  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review compose-review --help`

- Exit code: `0` · succeeded · duration 0.73 s · stdout 4113 B · stderr 0 B

````text
qwen review compose-review

Compute the review event and body from the drafted comments and run states (the Step 7 invariant, as code); reads the state JSON from --input or stdin

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --input                    Path to the state JSON (omit to read stdin)  [string]
      --comments                 Path to the drafted inline comments JSON (the review payload, or its bare comments array). The inline counts are counted from it, never typed — pass a file containing [] when nothing anchors inline.  [string] [required]
      --out                      Also write the {event, body} JSON to this path  [string]
      --host                     GitHub Enterprise host (routes gh via GH_HOST) — needed only when the bilingual body-language recovery has to fetch the PR description  [string]
      --pr                       The PR this compose is for — the recorded-floor recovery binds the record to it first, exactly as submit binds its own --pr. Pass it on every PR review.  [number]
      --repo                     <owner>/<repo> under review — the URL-shaped record bar binds it first, exactly as submit binds its own --repo. Pass it on every PR review.  [string]
      --skill-args               Path to the CLI-written record of the review's invocation arguments, for the recorded-floor recovery. Honoured only when no session id is present (tests) — a real run reads the session-scoped record, exactly as submit does.  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review save-artifact --help`

- Exit code: `0` · succeeded · duration 0.76 s · stdout 3461 B · stderr 0 B

````text
qwen review save-artifact

Create a durable versioned code-review JSON document from canonical review artifacts

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --findings                 Canonical findings JSON  [string] [required]
      --composed                 Composed verdict JSON  [string] [required]
      --report                   Existing durable Markdown report  [string] [required]
      --target                   Review target label  [string] [required]
      --effort                   Resolved review effort  [string] [required] [choices: "medium", "high"]
      --out                      Output path under .qwen/reviews/  [string] [required]
      --workspace-root           Root that containment and relative paths resolve against (default: the working directory — run from the main checkout)  [string]
  -h, --help                     Show help  [boolean]
````

`$ qwen review submit --help`

- Exit code: `0` · succeeded · duration 0.77 s · stdout 4504 B · stderr 0 B

````text
qwen review submit

Post the review to the pull request — GitHub via gh, Aone Code via a1 — the ONLY write in this skill. Refuses unless the run is authorised to publish.

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --pr                       PR number  [number] [required]
      --repo                     <owner>/<repo> to post to  [string] [required]
      --review                   Path to the review JSON (commit_id / comments / state). event and body are computed here from state and the comments — do not include them.  [string] [required]
      --skill-args               Path to the CLI-written record of the review's invocation arguments (defaults to .qwen/tmp/qwen-skill-args-review.txt). Its `--comment` — or the standing `review.comment` setting — is what authorises a post. Deliberately NOT the parser's JSON output: that is a document the caller writes, and a caller that wants to post can write anything in it.  [string]
      --user-authorized          Pass ONLY when the user asked, in a message they typed this session, for this review to be published. Never infer it.  [boolean] [default: false]
      --comment-only             Authorized CI only: publish a new COMMENT review, never APPROVE or thread mutations.  [boolean] [default: false]
      --prev-reviews             Authorized CI only: path to prior own-account PR reviews JSON for cross-round ledger continuity.  [string]
      --host                     The host the target lives on. SELECTS the platform the write lands on: a canonical Aone host (code.alibaba-inc.com or gitlab.alibaba-inc.com) routes the post at a1, anything else at gh (a GitHub Enterprise host routes gh via GH_HOST). It is also the remedy the target-platform-unbound refusal names.  [string]
      --dry-run                  Check authorisation and payload consistency, then stop.  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen review cleanup --help`

- Exit code: `0` · succeeded · duration 0.98 s · stdout 2940 B · stderr 0 B

````text
qwen review cleanup <target>

Post-review cleanup: remove worktree, branch ref, and per-target temp files

Positionals:
  target  Review target — "pr-<n>" for a PR review, "local" for an uncommitted review, or a filename for a file review  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````

`$ qwen review watch-repo --help`

- Exit code: `0` · succeeded · duration 0.84 s · stdout 3631 B · stderr 0 B

````text
qwen review watch-repo

Probe for a scheduled task gate: print the open PRs of a repository that were opened, pushed or marked ready since the last run, and nothing when none were

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --repo                     <owner>/<repo> to watch  [string] [required]
      --host                     GitHub host (default: GH_HOST or github.com)  [string]
      --limit                    Most recently updated open PRs to read (1-100)  [number] [default: 50]
      --author                   Only PRs by these logins  [array]
      --label                    Only PRs carrying one of these labels  [array]
      --review-requested         Only PRs whose review was requested from you  [boolean] [default: false]
      --exclude-drafts           Skip draft PRs  [boolean] [default: false]
      --exclude-bots             Skip PRs opened by bot accounts  [boolean] [default: false]
      --exclude-mine             Skip your own PRs  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen sessions controllers add --help`

- Exit code: `0` · succeeded · duration 0.66 s · stdout 2950 B · stderr 0 B

````text
qwen sessions controllers add

Mint a controller token and print it once

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --label                    What to call this controller, for later revocation  [string] [required]
      --json                     Output as a single JSON object  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen sessions controllers list --help`

- Exit code: `0` · succeeded · duration 0.65 s · stdout 2837 B · stderr 0 B

````text
qwen sessions controllers list

List the controllers this Qwen home trusts

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
      --json                     Output as JSON Lines  [boolean] [default: false]
  -h, --help                     Show help  [boolean]
````

`$ qwen sessions controllers remove --help`

- Exit code: `0` · succeeded · duration 0.64 s · stdout 2835 B · stderr 0 B

````text
qwen sessions controllers remove <id>

Revoke a controller by id

Positionals:
  id  The id shown by "qwen sessions controllers list"  [string] [required]

Options:
      --telemetry                Enable telemetry? This flag specifically controls if telemetry is sent. Other --telemetry-* flags set specific values but do not enable telemetry on their own.  [deprecated: Use the "telemetry.enabled" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-target         Set the telemetry target (local or gcp). Overrides settings files.  [deprecated: Use the "telemetry.target" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "local", "gcp"]
      --telemetry-otlp-endpoint  Set the OTLP endpoint for telemetry. Overrides environment variables and settings files.  [deprecated: Use the "telemetry.otlpEndpoint" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --telemetry-otlp-protocol  Set the OTLP protocol for telemetry (grpc or http). Overrides settings files.  [deprecated: Use the "telemetry.otlpProtocol" setting in settings.json instead. This flag will be removed in a future version.] [string] [choices: "grpc", "http"]
      --telemetry-log-prompts    Enable or disable logging of user prompts for telemetry. Overrides settings files.  [deprecated: Use the "telemetry.logPrompts" setting in settings.json instead. This flag will be removed in a future version.] [boolean]
      --telemetry-outfile        Redirect all telemetry output to the specified file.  [deprecated: Use the "telemetry.outfile" setting in settings.json instead. This flag will be removed in a future version.] [string]
  -d, --debug                    Run in debug mode?  [boolean] [default: false]
      --bare                     Minimal mode: skip implicit startup auto-discovery and only honor explicitly provided CLI inputs.  [boolean] [default: false]
      --safe-mode                Disable all customizations (context files, hooks, extensions, skills, MCP servers) for troubleshooting.  [boolean]
      --proxy                    Proxy for Qwen Code, like schema://user:password@host:port  [deprecated: Use the "proxy" setting in settings.json instead. This flag will be removed in a future version.] [string]
      --insecure                 Skip TLS certificate verification for API connections (for self-signed certs in trusted/lab environments). Equivalent to setting QWEN_TLS_INSECURE=1. WARNING: removes protection against man-in-the-middle attacks.  [boolean] [default: false]
      --chat-recording           Enable chat recording to disk. If false, chat history is not saved and --continue/--resume will not work.  [boolean]
  -h, --help                     Show help  [boolean]
````


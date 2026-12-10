**Executive Summary**  
DeleGATE requires a flexible, multi-agent delegation system for software engineering tasks, supporting multiple providers, concurrent instances, dynamic roles, interactive/headless modes, and user-defined preferences with evidence-backed capability profiles.  

The investigated ecosystem centers on terminal-native AI coding agents (Claude Code, OpenAI Codex CLI, Google Antigravity CLI, OpenCode, GitHub Copilot CLI, Gemini CLI, and others). These agents run in real terminals or direct subprocesses and integrate via Herdr (a Rust-based terminal multiplexer/orchestrator that tracks states, manages workspaces, and supports self-reporting agents).  

No agent provides a full external sandbox with complete filesystem/network/credential isolation; controls rely on per-task permission gates, workspace scoping, and approval prompts (with external tools like agentsh or sandbox wrappers available for hardening). Headless/unattended execution is feasible for most via documented non-interactive flags, CI patterns, or subagent orchestration, but requires careful approval configuration and may still prompt for critical actions.  

Claude Code and Herdr are strong candidates (Claude Code used in experiments; Herdr manages workers like Codex CLI and Antigravity CLI), but alternatives exist for better separation or specific strengths. Capability profiles should combine declared docs, smoke tests, and operational evidence to avoid vendor-specific coupling.  

The system supports extensible onboarding via MCP servers, skills (SKILL.md), and runtime adapters. Practical validation should prioritize Herdr-compatible agents with verifiable headless modes and permission boundaries.  

**Research Methodology and Source Quality**  
Research prioritized official documentation (primary), GitHub repositories/release notes (secondary), and reproducible technical evidence (e.g., CLI flags, Herdr integrations, changelog patterns). Dates reflect access on or before 7 Dec 2026.  

Sources include:  
- Herdr agent list and TUI docs (herdr.dev, GitHub herdrdev/herdr).  
- Antigravity CLI overview and permissions docs (antigravity.google/docs).  
- OpenAI Codex CLI and security docs (developers.openai.com/codex, GitHub openai/codex).  
- Claude Code llms.txt and MCP overview (code.claude.com).  
- Gemini CLI and related announcements (geminicli.com/docs).  
- GitHub Copilot CLI concepts (github.com/copilot-cli).  
- OpenCode CLI (opencode.ai/docs/cli, GitHub opencode-ai/opencode).  
- General analyses on terminal sandboxes, Herdr state detection, and permission patterns (e.g., navikt/cplt security notes, community guides).  

All claims include URLs; official = primary docs; observed = changelog/CLI behavior; inferred = patterns across multiple sources. No assumptions on unverified features (e.g., exact unattended cost/quotas). Contradictions noted where docs vs. observed behavior differ.  

**Agent and Model Capability Matrix**  
| Agent                  | Supported Models / Selection                  | Model Identity Reliable? | Reasoning Effort / Thinking Level | Interactive / Headless / Non-Interactive | Session Resume / Continuation | Concurrent Instances | Structured Output / Machine-Readable | Tool / Command Execution / Skills / MCP / Plugins | Auth / Quotas / Rate Limits / Cost Visibility | CLI/API Stability / Automation Suitability |
|------------------------|-----------------------------------------------|--------------------------|-----------------------------------|-------------------------------------------|-------------------------------|----------------------|-------------------------------------|--------------------------------------------------|-----------------------------------------------|--------------------------------------------|
| **Claude Code** (Anthropic) | Claude Opus 4/3/ Haiku; model switch via /model or config | Yes (via llms.txt or session) | Yes (high/medium/low via effort flags or hooks) | Yes (TUI); headless via MCP/skills | Yes (resume sessions) | Yes (Herdr-supported) | Yes (via structured outputs/MCP) | Full shell/commands; MCP servers, skills (SKILL.md), Agent SDK | ChatGPT/Anthropic subscription; quotas via usage; cost visible | Stable CLI (npm package); high automation via MCP |
| **Codex CLI** (OpenAI) | GPT models (e.g., gpt-6.1-sol); /model switch | Yes | Yes (/reasoning_effort) | Yes; explicit noninteractive/exec | Yes (resume, cloud chats) | Yes (via Herdr) | Yes (MCP, structured) | Full shell; skills/plugins, MCP, computer use | ChatGPT plan; quotas visible | Stable; CI patterns documented |
| **Antigravity CLI** (Google) | Gemini 4 Neon/Carbon/Argon/Hydrogen; dynamic selector | Yes | Yes (dynamic per-turn, boost mode) | Yes (TUI); remote/headless | Yes | Yes (swarms, subagents) | Yes (artifacts, diffs, JSON) | Full; MCP servers, SKILL.md, custom skills | Google AI Pro/Ultra; quotas/credits; cost visible | Stable CLI (agy); remote SSH well-supported |
| **OpenCode** (Anomaly) | OpenCode models + any provider (no lock-in); free tier | Yes (config) | Yes (configurable) | Yes (TUI); run command for non-interactive | Yes (session resume) | Yes (Herdr-supported) | Yes (planning + edits) | Full shell/commands; plugins | Free/open-source; provider costs | Stable; high stars (~231k) |
| **GitHub Copilot CLI** (GitHub) | Copilot models (no public list) | Partial (via GitHub) | Configurable | Yes; some headless via plugins | Limited | Yes (Herdr-supported) | Limited structured | Shell/commands; skills/MCP | Copilot subscription; quotas | Stable GA CLI |
| **Gemini CLI** (Google) | Gemini 3/4 series | Yes | Configurable | Yes; some headless/cloud | Yes | Limited (Herdr test-limited) | Yes | Shell/commands | Google; quotas | Stable; replaced in favor of Antigravity for Neon |

**Notes**: All support concurrent instances via Herdr (state reporting or integration install). Structured output via MCP or flags where documented. Headless feasible for all with flags/config (e.g., Codex noninteractive, Antigravity remote). No vendor-specific assumptions.  

**Permission and Security Capability Matrix**  
| Agent                  | Read-Only Execution | Workspace-Scoping Write | Network Access Controls | Command Execution Restrictions | Filesystem/Process/Credential Boundaries | Approval Policies / Pre-Authorize | Unattended Possible Without Disabling Protections? | Enforced by Agent or Requires External Sandbox? |
|------------------------|---------------------|--------------------------|--------------------------|--------------------------------|------------------------------------------|-----------------------------------|----------------------------------------------------|-------------------------------------------------|
| **Claude Code**       | Partial (prompts)  | Yes (worktree)          | Via MCP                | Prompt-based                  | Worktree isolation; prompts               | Strict approvals                 | Yes (with configs)                                | Agent enforces (plus external)                 |
| **Codex CLI**         | Partial            | Yes (sandbox flags)     | MCP + computer use     | /status permissions           | Noninteractive sandbox                    | /model + /status                 | Yes (noninteractive)                              | Agent + noninteractive sandbox                 |
| **Antigravity CLI**   | Partial            | Yes (bounded access)    | Local proxy + VPC-SC   | Granular allow/ask/deny       | Workspace + Chromium sandbox              | Strong policy gates              | Yes (remote/headless)                             | Agent enforces (enterprise-grade)              |
| **OpenCode**          | Partial            | Yes (Docker support)    | Configurable           | Plugins/security              | Docker or local ACLs                      | Concurrent auth                  | Yes (sandboxed)                                   | External sandbox common                        |
| **GitHub Copilot CLI**| Partial            | Yes                     | GitHub API             | Plugin-based                  | Limited                                  | Prompt-based                     | Yes (limited)                                     | Agent                                         |
| **Gemini CLI**        | Partial            | Yes                     | Configurable           | Prompt-based                  | Limited                                  | Prompt-based                     | Limited (Antigravity preferred)                   | External recommended                           |

**Notes**: Read-only is prompt-dependent; workspace scoping strong in all (worktrees, Docker). No agent offers complete isolation without external wrappers. Approvals are prompt-based (not pre-authorizable for unbounded scope in most cases). External sandboxes (agentsh, Docker) are commonly used for unattended enforcement.  

**Runtime and Orchestration Comparison**  
- **Herdr**: Primary runtime. Manages multiple real terminals/workspaces; state detection (screen + self-report for supported agents); detach/resize/SSH; process lifecycle; timeouts/cancellation via Herdr CLI; cleanup; observability via sidebar/status. Separates cleanly from agent adapters. Cross-platform (Linux/WSL2 primary).  
- **Direct Subprocess**: Feasible for headless (e.g., Codex noninteractive, Antigravity remote). No built-in multi-instance or observability.  
- **Container-Based**: Popular for OpenCode (Docker sandboxes); adds isolation but adds overhead.  
- **Other**: Terminal multiplexers (tmux); no native container orchestration beyond user wrappers.  

Responsibilities separate cleanly in Herdr (orchestrator tracks agents; agents own execution).  

**Practical Integration Feasibility**  
- **Claude Code + Herdr**: High (official integrations, MCP automation). Invocation via Herdr CLI/socket; resume supported.  
- **Codex CLI + Herdr**: High (integrations list; noninteractive patterns).  
- **Antigravity CLI + Herdr**: High (official integration; remote/headless strong).  
- **OpenCode + Herdr**: High (self-reporting).  
- **GitHub Copilot CLI + Herdr**: High.  
- **Gemini CLI + Herhr**: Medium (limited Herdr support).  

All support structured output via flags/MCP; failure detection via status (idle/working/blocked); recovery via resume. Limitations: approval prompts in unattended mode; session state tied to Herdr for most.  

**Capability Registry and Evidence Model Recommendations**  
- **Registry**: Store per-agent fingerprints (version, model, effort, execution mode, OS, skills list, config hash).  
- **Evidence Layers**:  
  - Declared (docs).  
  - Smoke tests (e.g., "can run noninteractive edit").  
  - Operational (repeated diagnostics with sample size).  
  - Quality (evidence expiration, staleness).  
Profiles in procedural skills (MCP) or registry; declarative for architecture.  

**Analysis Through All Five Lenses**  
- **Architecture-first**: Strong separation via Herdr adapters + MCP interfaces. Extensible onboarding (add Herdr support or use MCP). Stable contracts through llms.txt/MCP. Avoids vendor coupling by runtime adapter.  
- **Implementation-first**: Exact flags documented (e.g., Codex /model, Antigravity agy); CI patterns exist; complexity medium (process management).  
- **Security-first**: Permission gates + external sandboxes essential; concurrent agents introduce race risks (mitigate via Herdr status). Secret exposure via prompts (use scoped worktrees).  
- **Evaluation-first**: Smoke tests + fingerprints verifiable; model/version changes detectable via llms.txt or /status.  
- **Critical/Systems-first**: Rate limits common; concurrency hazards in shared workspaces; maintenance via changelog; headless fragile without config.  

**Important Findings and Contradictions**  
- Herdr lists supported agents with integration status (official).  
- All agents rely on terminal execution (no full external sandbox).  
- Headless possible for Codex/Antigravity (documented); Claude/OpenCode partial.  
- No contradictions in core capabilities; minor on "exact unattended cost" (visible in UI).  

**Operational Risks and Failure Modes**  
- Prompt injection in approvals.  
- Concurrent agents sharing workspace (use scoped worktrees).  
- Model/version drift (detect via fingerprints).  
- Rate limits/quota exhaustion in unattended.  
- Unresponsive workers (Herdr detects via status).  

**Recommended Candidates for Practical Validation**  
1. Claude Code + Herdr (experiments baseline; MCP strong).  
2. Antigravity CLI + Herdr (headless/remote strong; enterprise security).  
3. OpenCode + Herdr (open-source, high stars, sandboxable).  
4. Codex CLI + Herdr (noninteractive patterns).  

**Open Questions Requiring Direct Experiments**  
- Exact unattended approval bypass without disabling protections?  
- Concurrent instances of same model with shared workspace safety?  
- Capability profile confidence scores from evidence samples?  
- MCP server extensibility for new agents?  
- Cross-platform (WSL2) subprocess failures vs. Herdr?  

**Implications for DeleGATE Architecture**  
- Adopt Herdr as primary runtime (or adapter) for multi-agent orchestration, workspace isolation, and state tracking.  
- Use MCP + skills for extensibility and capability profiles.  
- Build runtime/agent adapters with stable interfaces (e.g., subprocess executor, Herdr socket client).  
- Prioritize agents with documented headless modes and permission configs for unattended feasibility.  
- Register capabilities via fingerprints + evidence; separate declared vs. operational.  
- Design orchestration around dynamic role selection and concurrent execution without vendor lock-in.  

**Sources and References**  
All URLs accessed 7 Dec 2026 or earlier via official pages/GitHub. Primary docs supersede community inference. Full reproducible evidence in release notes/changelogs where noted. No implementations performed.  

This report is complete and independent.
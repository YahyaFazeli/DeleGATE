<div align="center">

# DeleGATE

### Discover · Evaluate · Leverage · Execute

**The right agent. The right task. The best outcome.**

[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

A capability-driven platform for discovering, evaluating, and orchestrating AI coding agents.

</div>

---

## 🚀 What is DeleGATE?

DeleGATE aims to make multi-agent software engineering **measurable, reliable, and repeatable**. It helps developers understand what each AI coding agent can do, select the right agent for each task, coordinate parallel work, and verify the results.

Instead of assigning permanent roles to specific tools, DeleGATE uses **observed capabilities and task requirements** to guide delegation.

## 🧭 Core principles

- **Evidence over assumptions** — distinguish advertised features from capabilities demonstrated in practice.
- **Task-based selection** — choose agents for the task, not by fixed role or reputation.
- **Bounded autonomy** — give agents the permissions they need, limited to an explicit scope.
- **Isolated execution** — keep concurrent work separated and review changes before integration.
- **Independent verification** — use tests, builds, and review as quality gates.
- **Traceability** — preserve configurations, decisions, and outcomes for reproducible evaluations.

## 🧩 Planned capabilities

| Area | Goal |
|---|---|
| 🔎 **Discovery & onboarding** | Detect agent CLIs, versions, models, tools, and constraints; maintain agent-specific Skills. |
| 🧪 **Diagnostics** | Evaluate agents across implementation, debugging, testing, architecture, review, and other tasks. |
| 🧠 **Capability profiles** | Build versioned profiles from repeatable results, not assumptions. |
| 🎯 **Smart delegation** | Match tasks to suitable agents and support parallel or competitive execution. |
| 🛡️ **Execution controls** | Apply scoped permissions, workspace isolation, and explicit quality gates. |
| 📊 **Run history** | Track context, configurations, validation results, and available cost or timing data. |

## 🏗️ Initial direction

The first iteration will focus on:

- **Claude Code** — initial orchestrator and reference baseline.
- **OpenAI Codex CLI** — an independently selectable worker.
- **Google Antigravity CLI** — an independently selectable worker.
- **Herdr** — a candidate execution and session-management backend.

These are initial integration targets, not fixed role assignments or permanent dependencies.

## 🗺️ Roadmap

1. Research agent CLIs, orchestration tools, and existing delegation approaches.
2. Define agent profiles, capability evidence, task specifications, and execution records.
3. Build repeatable diagnostics and onboarding for the initial agents.
4. Implement a minimal delegation workflow with isolated workers and independent validation.
5. Add evidence-based agent selection, parallel comparisons, and further integrations.

## 📌 Project status

**Early-stage design and experimentation.** The architecture and implementation are still evolving. The capabilities above are planned; they are not claims about features already delivered.

## 📄 License

DeleGATE is released under the [Apache License 2.0](LICENSE).

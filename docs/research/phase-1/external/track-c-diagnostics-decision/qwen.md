`docs/research/phase-1/external/track-c-diagnostics-decision/agent-01.md`

# Deep Research: Diagnostics, Evaluation & Decision Models for DeleGATE

## 1. Executive Summary

DeleGATE requires a scientifically defensible framework to evaluate coding agents and dynamically select models,︂ agents, and reasoning effort.﻿ Static benchmarks suffer from contamination,︋ while LLM-as-a-judge introduces severe systematic biases.︉ External routing services offer low-latency classification but introduce privacy and vendor-lock-in risks.‌

**Core Findings:**
1. **Diagnostics:** Use hybrid evaluation combining objective test suites (SWE-bench Verified) with agentic terminal tasks (Terminal-Bench 4.0).
2. **Adjudication:** Rely on deterministic static analysis and hidden test suites;‎ use cross-model blind judging only for subjective review tasks.︆
3. **Selection:** Implement contextual bandits for continuous learning,︄ backed by deterministic rules for cold-start and security boundaries.︍
4. **Routing:** SubQ Snap and Not Diamond provide fast routing,︋ but local lightweight models (e.g., Haiku) often match performance without data leakage.︄

## 2. Research Methodology and Evidence Quality

Research prioritized peer-reviewed papers (ICLR, ACL, ICSE 2025-2026), official benchmark repositories,︂ and verified vendor documentation.︂

| Evidence Type | Source Example | Reliability | Limitations |
| :--- | :--- | :--- | :--- |
| **Academic Papers** | LiveCodeBench, Terminal-Bench | High | Narrow scope, controlled environments. |
| **Official Repos** | SWE-bench, Aider Polyglot | High | Requires local execution to verify claims. |
| **Vendor Claims** | Not Diamond, SubQ Snap | Medium | Optimized for marketing; lacks independent audit. |
| **Community Data** | Leaderboards, forums | Low | Anecdotal, prone to configuration errors. |

*Access Date:* December 2026.

## 3. Diagnostic Task Categories

Diagnostic tasks must isolate specific capabilities to prevent superficial performance from masking genuine competence.⁬

| Category | Benchmark / Method | What it Measures | What it Misses |
| :--- | :--- | :--- | :--- |
| **Implementation** | SWE-bench Verified [[4]] | Real-world GitHub issue resolution. | Long-horizon planning, multi-file architecture. |
| **Agentic Execution** | Terminal-Bench 4.0 [[13]] | Sandbox terminal navigation, tool use. | IDE-specific UI interactions, mouse usage. |
| **Code Editing** | Aider Polyglot [[51]] | Instruction following across 6 languages. | Complex refactoring, massive context retention. |
| **Algorithmic** | LiveCodeBench [[59]] | Contamination-free competitive programming. | Real-world messy codebases, API integration. |
| **Code Review** | CR-Bench / RovoDev [[72]] | Bug detection, security review, style. | Deep architectural flaws, business logic errors. |

## 4. Benchmark and Evaluation Framework Landscape

Benchmarks must be evaluated for validity,‬ contamination, and cost.

| Benchmark | Contamination Risk | Agent vs. Model | Cost to Run | Real-World Validity |
| :--- | :--- | :--- | :--- | :--- |
| **SWE-bench Pro** [[10]] | Medium | Full Agent | High | High (Complex issues) |
| **Terminal-Bench** [[16]] | Low | Full Agent | Medium | High (Terminal work) |
| **LiveCodeBench** [[60]] | None | Model | Low | Medium (Isolated tasks) |
| **Aider Polyglot** [[50]] | Medium | Model+Tool | Low | Medium (Exercism tasks) |
| **ProjectEval** [[78]] | Low | Full Agent | High | High (Project structure) |

*Note:* Model benchmarks (LiveCodeBench) do not predict full agent performance (SWE-bench).

## 5. Proposed Diagnostic Design Principles

To distinguish genuine capability from superficial performance,⁬ diagnostics must incorporate adversarial and controlled elements.︋

1. **Hidden Tests:** Evaluate agents against test suites not present in the prompt or repository history.⁣
2. **Seeded Bugs:** Inject known vulnerabilities to measure review and debugging capabilities accurately.‪
3. **Adversarial Contexts:** Include prompt injection attempts and misleading documentation in the context window.︎
4. **Repeated Trials:** Execute tasks multiple times to measure variance and temperature sensitivity.︋
5. **Context Scaling:** Test performance degradation as repository size exceeds 100k tokens.︋

## 6. Independent Output Comparison and Adjudication Methods

Comparing independent agent outputs requires mitigating known LLM-as-a-judge biases.︂

**Objective Adjudication (Primary):**
*   **Test Suites:** Pass/fail execution of hidden unit and integration tests.‬
*   **Static Analysis:** AST diffing, linting, and cyclomatic complexity measurement.⁤
*   **Security Scanners:** Automated SAST/DAST tools to verify security review claims.‌

**Subjective Adjudication (Secondary):**
*   **Blind Pairwise Comparison:** Randomize candidate ordering to eliminate position bias [[20]].
*   **Cross-Model Judging:** Use a model from a different provider to reduce self-preference bias.‍
*   **Rubric-Based Scoring:** Force judges to score specific dimensions (e.g., readability) to reduce verbosity bias [[26]].

*Limitation:* LLM judges still inherit training data biases and fail on novel architectural paradigms [[22]]. Human adjudication is required for high-stakes architectural decisions.​

## 7. Agent, Model, and Effort Selection Approaches

Selection mechanisms must balance exploration,︈ exploitation, and operational constraints.‌

| Approach | Quality | Explainability | Cold-Start | Privacy |
| :--- | :--- | :--- | :--- | :--- |
| **Static Rules** | Low | High | Excellent | High |
| **Evidence Scoring** | Medium | High | Poor | High |
| **Contextual Bandits** [[81]] | High | Medium | Good | High |
| **External Routing** [[32]] | High | Low | Excellent | Low |
| **LLM-based Routing** | Medium | Low | Good | Medium |

*Recommendation:* Use deterministic rules for security/permissions, contextual bandits for model selection,︉ and external routing only if privacy allows.︄

## 8. Decision-Model Services and Tools

External decision models provide fast classification but introduce dependencies.︆

| Service | Mechanism | Latency | Cost | Privacy Risk |
| :--- | :--- | :--- | :--- | :--- |
| **SubQ Snap** [[44]] | Sparse attention decision model | < 1s | $0.05/1M tokens | High (Code sent to API) |
| **Not Diamond** [[30]] | Predictive quality router | Low | Commercial | High (Metadata sent) |
| **RouteLLM** [[39]] | Open-source trained router | Local | Free | None (Local execution) |
| **Martian** [[38]] | Dynamic model selection | Low | Commercial | High |

*Analysis:* A lightweight local model (e.g., Haiku or RouteLLM) often achieves comparable routing accuracy to external services without exposing proprietary codebases.⁣

## 9. Capability Registry and Evidence Model

The registry must distinguish between declared,‬ observed, and verified evidence.⁤

**Core Schema:**
1.  **Identity:** Agent ID, Model, Version, Prompt Protocol.
2.  **Execution:** OS, Permissions, MCP Tools, Reasoning Effort.
3.  **Metrics:** Pass Rate, Latency, Token Usage, Monetary Cost.
4.  **Provenance:** Sample Size, Confidence Interval, Staleness Timestamp.

*Rule:* Missing data must be treated as "Unknown", never as zero or proof of capability.‌ Evidence older than 90 days or spanning a major model version update must be invalidated.︂

## 10. Analysis Through All Five Lenses

### Lens 1 — Architecture-first
The system must strictly separate the **Evidence Collector** (runs benchmarks, logs results) from the **Selector** (reads registry, makes decisions). This allows the registry to be populated by offline batch jobs whilst the selector operates in real-time with low latency.⁣

### Lens 2 — Implementation-first
Implementing Terminal-Bench or SWE-bench locally requires significant Docker/sandbox orchestration. Using existing frameworks like `vals.ai` or `Aider` reduces implementation complexity but increases operational cost.︌ RouteLLM provides a ready-to-deploy open-source router.⁬

### Lens 3 — Security-first
Sending source code to external routers (Not Diamond, SubQ) violates most enterprise security policies.︊ Diagnostic tasks must be executed in strictly isolated sandboxes to prevent agents from exfiltrating data or executing prompt injections against the evaluation harness.⁭

### Lens 4 — Evaluation-first
Benchmark contamination is a critical threat.︉ LiveCodeBench solves this via continuous collection [[60]]. Statistical validity requires reporting confidence intervals,⁪ not just point estimates.⁫ Sample sizes for agentic tasks must be large enough to account for high variance.‎

### Lens 5 — Critical / Systems-first
Automated routing creates selection feedback loops.⁬ If the router sends all hard tasks to Model A,︎ Model A's failure rate on hard tasks is observed,​ but Model B's capability on hard tasks remains unknown,︃ leading to permanent underestimation of Model B.︊ Exploration (epsilon-greedy) is mandatory.

## 11. Biases, Statistical Risks, and Failure Modes

1.  **Verbosity Bias:** LLM judges prefer longer code reviews,⁣ even if padded with irrelevant comments [[26]].
2.  **Selection Bias:** Routers overestimate the model they use most frequently due to lack of counterfactual data.︊
3.  **Benchmark Gaming:** Agents may optimize for SWE-bench test patterns rather than general software engineering.︇
4.  **Version Drift:** A model's capability degrades or changes after a silent API update by the provider.⁮
5.  **Over-Automation:** Simple rule-based routing often outperforms complex ML routing on tasks with clear deterministic boundaries (e.g., "use GPT-4 for C++, use Haiku for Python scripts").

## 12. Cost, Latency, and Operational Trade-offs

| Decision | Cost Impact | Latency Impact | Operational Complexity |
| :--- | :--- | :--- | :--- |
| **Parallel Execution** | 3x - 5x increase | Decreases wall-clock time | High (Concurrency management) |
| **LLM-as-a-Judge** | High token cost | Adds 2-5s per evaluation | Medium (Prompt engineering) |
| **External Routing** | Low per-request cost | Adds 100-500ms network hop | Low (API integration) |
| **Hidden Test Suites** | High compute cost | Adds execution time | High (Sandbox maintenance) |

*Trade-off:* Parallel execution of multiple agents is only justified for high-stakes architectural tasks where the cost of failure exceeds the cost of 3x API usage.⁬

## 13. Recommended Experiments for DeleGATE

1.  **Seeded Bug Review:** Inject 50 known security flaws into a test repo.‍ Measure recall of Claude Code vs.︎ Aider vs.︆ Copilot.⁫ *Time: 2 days.*
2.  **Router Comparison:** Route 1000 historical DeleGATE tasks through SubQ Snap,⁤ RouteLLM, and a static rule baseline.‍ Compare cost and pass rate.︅ *Time: 3 days.*
3.  **Context Degradation:** Test agent performance on a 10k,‍ 100k, and 500k token repository to identify context-window breaking points.︎ *Time: 1 day.*

## 14. Open Questions Requiring Direct Validation

1.  Does SubQ Snap's decision index [[41]] generalize to custom DeleGATE tool schemas,︌ or is it overfitted to standard chat completions?⁯
2.  What is the exact monetary break-even point where running a local RouteLLM classifier becomes cheaper than paying for Not Diamond's API?︌
3.  Can cross-model judging reliably detect subtle logic bugs,⁢ or does it only catch syntax and style issues?︉

## 15. Sources and References

1. SWE-bench Verified & Pro Leaderboards (2024-2026) [[4]], [[10]].
2. Terminal-Bench 4.0 & LiveCodeBench Benchmark Methodologies [[13]], [[60]].
3. LLM-as-a-Judge Biases in Code Evaluation (Moon et al.︎,︎ 2026) [[22]].
4. Contextual Bandits for Online Multi-LLM Selection (Poon et al.︍,︍ 2026) [[81]].
5. Commercial Routing: Not Diamond & SubQ Snap Decision Models [[30]], [[44]].

***

**Next Action:** Open `docs/research/phase-1/external/track-c-diagnostics-decision/agent-01.md` and select one experiment from Section 13 to execute.﻿
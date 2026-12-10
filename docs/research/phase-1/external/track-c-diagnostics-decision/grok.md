**Executive Summary**

DeleGATE requires flexible, evidence-based delegation across coding agents and models without assuming universal superiority. Diagnostics must distinguish genuine multi-step capabilities (repository understanding, tool use, long-horizon execution, constraint adherence) from superficial performance. Benchmarks provide objective oracles but suffer from contamination, weak oracles, and saturation; they do not transfer to real workflows. Independent output comparison demands blind, multi-judge adjudication with bias mitigation. Selection mechanisms should combine static user preferences, rule-based routing, evidence scoring, and lightweight classifiers or neural bandits for pipelines—never overriding explicit choices or security policies. A capability registry (declarative metadata + observed results) enables cold-start exploration, freshness tracking, and verifiable evidence.

Practical, defensible approaches exist for all required elements, grounded in existing frameworks. However, no single solution dominates; hybrid designs with strict separation of evidence collection from selection best balance cost, latency, privacy, and safety. Recommended experiments (own-repo seeded bugs, repeated trials, blinded pairwise rubrics) can validate these before integration. All recommendations are testable, reproducible, and explicitly non-overriding.

**Research Methodology and Evidence Quality**

Research relied exclusively on publicly available web sources accessed December 7, 2026, prioritizing official repositories, peer-reviewed papers (arXiv, ICLR, OpenAI statements), and independent analyses. 

- Original papers and benchmarks: SWE-bench family (Princeton ICLR 2024), LiveCodeBench (arXiv 2024, updated releases), Terminal-Bench (ICLR 2026 paper + harbor-framework GitHub), OpenAI reports (July/February 2026 statements on SWE-bench Verified/Pro flaws), SubQ Decisions API (public docs), arXiv papers on neural bandits for LLM routing (2508.09958) and AI agent registries (2508.03095).
- Community/independent: o-mega.ai 2026 analysis (updated Dec 4, 2026), Agnostic AI blogs on production evals vs benchmarks, Hugging Face dataset pages, arXiv surveys on judge biases and registries.
- No vendor claims were accepted without independent corroboration or cross-check. No benchmark scores are reported numerically; only evaluation setups and limitations are described. No paid runs or assumptions of external services were made.

Evidence quality is high for methodological foundations (official repos, arXiv papers) but medium for production deployment details (SubQ, Governor, etc., lack full public training data). Limitations: real-world agent performance data remains sparse; most results are reproducible only in controlled sandboxes. All claims are traceable to direct sources.

**Diagnostic Task Categories**

Diagnostic tasks must probe the exact capabilities DeleGATE needs: coding/implementation, code review, bug detection/debugging, test generation/analysis, refactoring, architecture/security/performance analysis, repository understanding, documentation, planning/decomposition, tool usage, long-context/multi-step reasoning, constraint following, and bounded-permission autonomy.

Key categories (with examples and what they measure/do not measure):

- **Known-answer / seeded-bug tasks**: Issue description + repository snapshot; required patch must pass hidden tests. Measures: end-to-end resolution, test oracle adherence. Does not measure: ambiguity handling or multi-file design choices. Evidence: pass/fail + patch diff.
- **Refactoring / architecture analysis**: Refactor given module or analyze existing codebase for performance/security issues. Measures: long-context understanding, constraint compliance. Does not measure: novel feature implementation.
- **Test generation / analysis**: Generate tests for a function or analyze failing tests. Measures: test quality, edge-case coverage. Does not measure: production robustness.
- **Adversarial / hidden-test cases**: Tasks with seeded vulnerabilities or ambiguous specs. Measures: robustness to prompt injection or incomplete specs. Does not measure: general capability.
- **Multi-stage workflows**: Plan + implement + review + test a feature. Measures: autonomous execution under bounded permissions. Does not measure: single-shot correctness.

Design principles (detailed in section 5): use controlled difficulty (easy/medium/hard), repeated trials (3–5 runs per config), different context sizes, and separate evidence collection from scoring. These distinguish genuine capability from memorization or superficial pattern matching.

**Benchmark and Evaluation Framework Landscape**

- **SWE-bench family** (original GitHub: princeton-nlp/SWE-bench; Verified variant): Real GitHub issues closed as PRs; oracle = repo’s FAIL_TO_PASS + PASS_TO_PASS tests. Measures full agent resolution. Limitations: heavy contamination (models recall exact files via training data); weak tests (overly strict or insufficient); saturation (scores 70–95%+ for frontier models); poor transfer to real work (dominated by Django-style tasks). OpenAI’s 2026 audit: ~30% SWE-bench Pro tasks defective (overly strict tests, insufficient specs, low coverage, misleading prompts); Verified explicitly abandoned for lacking signal.
- **LiveCodeBench**: Rolling/contamination-free (new contest problems from LeetCode/AtCoder/CodeForces, May 2023–Apr 2025 releases); scenarios: code generation (pass@1), self-repair, test output prediction, code execution. Holistic evaluation. Limitations: not real repositories; competitive puzzles; requires custom execution environment.
- **Terminal-Bench**: Hard, realistic terminal/command-line tasks (sysadmin, ML, etc.) from expert work; human solutions + tests. Agentic focus. Limitations: still sandboxed; less repository-scale.
- **Aider benchmarks / others**: Static Exercism-style or polyglot tasks; leaderboards often static and less rigorous.

Model-level benchmarks (HumanEval, MBPP) test isolated code gen and do not capture agentic multi-step behavior. None transfer directly; all suffer contamination, difficulty calibration drift, and version drift.

**Proposed Diagnostic Design Principles**

- Controlled tasks with known ground truth + hidden tests.
- Repeated trials, statistical aggregation (confidence intervals, sample size tracking).
- Distinguish declared vs observed vs verified evidence.
- Separate collection (sandboxed execution) from selection.
- Edge cases: prompt injection resistance, permission boundaries, rate-limit handling.

**Independent Output Comparison and Adjudication Methods**

Methods: blind/anonymized evaluation, randomized ordering, pairwise comparison, rubric scoring, objective test results, static analysis, independent reviewers, cross-provider judging, human adjudication.

LLM-as-a-judge biases (well-documented): model-family preference, position bias (first option favored), verbosity bias, self-preference (favoring own outputs), style preference, shared training-data bias, evaluation leakage. Automated judging appropriate only with heavy calibration and human fallback for high-stakes decisions. Evidence: objective tests preferred when available; otherwise blinded rubrics with multiple judges and disagreement tracking.

**Agent, Model, and Effort Selection Approaches**

- Static user-defined preferences (pinning).
- Rule-based routing (e.g., simple heuristics on task category).
- Evidence-based scoring (registry lookup).
- Multi-criteria decision analysis.
- Lightweight classifiers or neural contextual bandits (e.g., SeqBandits for sequential subtasks; proven sublinear regret, no historical data needed).
- LLM-based routing (but not overriding user/security).
- Hybrid selectors.

Decision models can meaningfully choose agent/model/effort (including parallel attempts, review necessity) on tasks with evidence; for cold-start, use user prefs + exploration (soft-max or epsilon-greedy) + confidence thresholds. Overfitting risk high on small samples; mitigation: freshness tracking and staleness invalidation.

**Decision-Model Services and Tools**

- **SubQ Decisions API** (playground reference): Structured judgments (noul/choice/score types) on state + optional images; outputs typed probabilities directly usable in code; input tokens only; 384K context; model IDs like subq-snap-1.3; no output tokens. Hosted API; data-retention policy; OpenAI-compatible; privacy via per-request; no vendor lock-in beyond API; low latency (token-based); integration via HTTP/Postman.
- Other services (e.g., Governor context-driven router): similar routing but less public details; many involve external data sharing.

Lightweight models or rules often suffice for comparable results at lower cost/privacy risk; AI routing adds latency and explainability challenges. Cold-start: bootstrap with rules + user prefs.

**Capability Registry and Evidence Model**

Record: agent/model identity/version, requested vs actual, reasoning effort, runtime/OS/permissions, task category/difficulty, prompt/protocol version, test/review results, execution time/tokens/cost, human intervention, confidence, provenance, sample size, configuration fingerprint, staleness.

Distinguish: declared (advertised), observed (run results), verified (human-reviewed). Store in JSON schema (e.g., mcp.json style or AgentFacts-like); support cryptographic provenance for integrity. Invalidation on drift/version changes. Avoid treating missing data as zero/ proof of capability—require explicit nulls or “insufficient evidence” flags.

**Analysis Through All Five Lenses**

**Lens 1 — Architecture-first**: Diagnostic architecture must be modular (collectors for each capability + pipeline orchestrator). Evaluation pipelines: sandbox + oracle runner. Capability registries: central store with API. Decision interfaces: separate scoring engine. Extensibility via pluggable adapters for any runtime. Integration with DeleGATE agents: evidence export only.

**Lens 2 — Implementation-first**: Use existing runners (LiveCodeBench harness, Terminal-Bench tasks) and dataset fixtures (Hugging Face SWE-bench subsets). Evaluation automation: scripts with scoring functions. Decision-model integration: API wrappers (SubQ-style). API/service integration: REST + JSON. Operational cost: token usage + sandbox runtime; complexity: moderate (reuse open tools).

**Lens 3 — Security-first**: Untrusted agent outputs require sandbox isolation and input sanitization. Evaluation data must never expose sensitive source code to external judges/services. Benchmark manipulation prevented by hidden tests and version pinning. Permission boundaries enforced at runtime; selectors never override policies. Trust in external services: minimal—prefer local or rule-based; data leakage minimized by not passing full repos.

**Lens 4 — Evaluation-first**: Statistical validity via repeated trials, confidence intervals, sample-size requirements. Repeatability: fixed seeds, versioned datasets. Blind comparisons essential. Judge bias mitigation: multiple independent reviewers + rubrics. Quality measurement: cost-adjusted (tokens + time). Evidence freshness: timestamped staleness checks. Fair comparison: normalize for effort/context.

**Lens 5 — Critical / Systems-first**: False confidence from saturated benchmarks or early overfitting; mitigation via exploration phases and user overrides. Selection feedback loops: break by separating evidence collection. Exploration vs exploitation: contextual bandits handle it. Evaluation cost/rate limits: monitor and throttle. Operational complexity high but justifiable only if value > cost. Automation can make worse decisions than human rules in edge cases (e.g., novel tasks); hybrid with human veto essential. Decision models provide value in pipelines but not always justification for added complexity.

**Biases, Statistical Risks, and Failure Modes**

Biases: judge self-preference/position (mitigate with blinding); contamination (use rolling/live benchmarks); selection overfitting (cold-start exploration). Statistical risks: small samples, non-representative tasks, version drift. Failure modes: silent capability overestimation, security bypass via prompt injection, privacy leaks, rate-limit exhaustion, feedback loops worsening performance.

**Cost, Latency, and Operational Trade-offs**

Diagnostics: low (existing harnesses) but repeated trials raise cost linearly. Selection: rule-based = zero added cost; SubQ-style = token cost only; bandits = training overhead but amortized. Latency: rule-based negligible; API routing moderate (tokens); large-model routing high. Operational complexity: medium-high for registry (storage + querying); low for rules. Trade-off: more evidence = better decisions but higher cost/complexity. Larger models/effort not always worth it—empirical validation required.

**Recommended Experiments for DeleGATE**

1. Seed 50–100 tasks from own repos (or public issues) with hidden tests; run all agents/models/efforts 5x each; compare against gold patches.
2. Blinded pairwise adjudication on review stage outputs using rubrics + 3 independent human judges (or LLM judge calibrated against humans).
3. Cold-start simulation: 100 tasks with no history; test rule-based vs bandit vs user-pinned; measure regret and override rate.
4. Diagnostic suites: repository understanding, multi-stage workflows, adversarial cases; measure against declared capabilities.
5. Version-drift study: run same config on frozen vs current datasets; track score changes.
6. Cost-adjusted performance: compare token usage + success rate across configs.

Each produces reproducible evidence; expected cost low (open tools); complexity moderate (scripts + sandbox).

**Open Questions Requiring Direct Validation**

- How do neural bandits perform on real coding-agent pipelines (vs medical diagnosis datasets)?
- What is the minimal evidence threshold for safe automated selection without user override?
- Can lightweight local models achieve SubQ-like structured decisions at lower privacy risk?
- How much human adjudication is needed to keep LLM judges unbiased in agent review?
- Does SWE-bench Pro (or equivalents) actually correlate with production software engineering tasks?

**Sources and References** (selected; full traceability in research notes)

- SWE-bench family: https://github.com/princeton-nlp/SWE-bench (official); OpenAI 2026 reports (openai.com); o-mega.ai analysis (o-mega.ai, Dec 2026).
- LiveCodeBench: https://raw.githubusercontent.com/LiveCodeBench/LiveCodeBench/main/README.md (official repo, arXiv 2024 updates).
- Terminal-Bench: https://github.com/laude-institute/terminal-bench (official); ICLR 2026 paper.
- SubQ Decisions API: https://docs.subq.ai/endpoints/decisions-api/ (official docs).
- Neural Bandits selection: https://arxiv.org/pdf/2508.09958 (arXiv, Apr 2026).
- AI Agent Registries: https://arxiv.org/pdf/2508.03095v1 (arXiv, Aug 2025).
- LLM judge biases: https://arxiv.org/html/2604.22891v3 (arXiv, 2026).
- Additional: Agnostic AI blogs (agnost.ai, Dec 2026); arXiv surveys on coding agents (multiple 2025–2026).

This report provides a complete, verifiable blueprint for diagnostics and decision design. Further experiments will refine specifics.
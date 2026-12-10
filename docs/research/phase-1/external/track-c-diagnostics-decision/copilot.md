# Deep Research: Diagnostics, Evaluation & Decision Models for DeleGATE

**Research access date:** 2026-12-07  
**Scope:** External research only. No repository was available to save this report, and no paid benchmarks or services were run. The report is provided inline; it has **not** been saved to `docs/research/phase-1/external/track-c-diagnostics-decision/agent-01.md`.

## 1. Executive Summary

DeleGATE should treat agent selection as an **evidence-informed recommendation problem**, not as a search for a universally “best” agent or model. The useful unit of comparison is not just a model name. It is a versioned configuration: agent and version, requested and actual model, effort setting, tools, permissions, prompt/protocol, runtime, and task context.

A defensible first design would:

1. **Keep policy and user choice outside the selector.** Explicit pins and security constraints are hard constraints, not preferences the selector may trade away.
2. **Separate evidence collection from selection.** Diagnostics and real task outcomes populate a versioned registry; a selector consumes evidence and returns a recommendation, rationale, and uncertainty.
3. **Start with deterministic policies and evidence summaries.** Use explicit user preferences, capability constraints, and simple cost/latency/quality rules before considering a learned router.
4. **Build a small, stratified, repeatable internal diagnostic suite.** Mix controlled known-answer tasks, realistic repository tasks, seeded defects, tool-use tasks, and bounded-permission scenarios. Keep some tasks private and refresh them.
5. **Use objective checks wherever possible.** Tests, build results, static analysis, and task-specific acceptance criteria should carry more weight than style judgments or an LLM’s overall impression.
6. **Compare independent outputs blind and paired.** Randomize and reverse candidate ordering; use rubric-based human or calibrated judge assessment only for dimensions not captured objectively.
7. **Measure uncertainty and cost alongside quality.** Report sample size, confidence intervals, missing evidence, failures, runtime, and cost. Do not interpret “not measured” as “bad” or “good.”
8. **Treat routing as a hypothesis to test locally.** Routing results from general question-answering benchmarks do not establish that a router will choose well among coding agents, effort settings, or execution modes.
9. **Use escalation selectively.** A cheap attempt followed by a stronger one may be useful when the cheap result has an observable failure signal. A cascade without reliable signals can add latency and cost without improving outcomes.
10. **Retain human review for high-impact decisions.** Security-sensitive changes, ambiguous requirements, high-cost actions, and low-confidence or out-of-distribution tasks should be escalated or left to user choice.

**Evidence-supported recommendations** include versioning evaluation setups, using automated tests for functional correctness, randomizing paired-judge order, reporting uncertainty, and separating benchmark results by setup. **Reasonable hypotheses** include applying contextual bandits or learned ranking to DeleGATE’s configuration choices. Those require local experiments. **Unvalidated ideas** include expecting an external decision service or small classifier to outperform transparent rules on DeleGATE’s task distribution.

## 2. Research Methodology and Evidence Quality

### 2.1 Method

Research was conducted on 2026-12-07 using web searches aimed at primary papers, official benchmark repositories, benchmark documentation, model/service documentation, and project pages. No benchmark was executed, no service was called, and no pricing or privacy contract was independently tested. Dynamic service details should be checked against current official documentation before any adoption decision.

This report distinguishes:

- **Primary research:** peer-reviewed papers, preprints, or benchmark papers describing a method or experiment.
- **Official artifact/documentation:** project repositories, official benchmark pages, API docs, and official announcements. Strong for intended protocol and current product behavior, but not independent validation.
- **Secondary evidence:** independent analysis or service aggregators. Useful for discovery, weaker for product claims.
- **Recommendation or hypothesis:** proposed DeleGATE design choice, not a result established by the cited work.

Important caution: web search can return stale or internally inconsistent pages. This report does not treat search snippets or third-party pricing/spec aggregators as authoritative. In particular, SubQ model limits, price, retention, and availability should be considered **unverified until confirmed in current first-party documentation and terms**.

### 2.2 Evidence-quality summary

| Evidence source | What it can support | Limitations |
|---|---|---|
| Benchmark paper and dataset repository | Task design, intended evaluation, data and harness details | Results may depend on versions, prompt, agent loop, hardware, and selection of tasks |
| Official leaderboard | Published scores and declared run configuration | Not necessarily independently reproduced; score comparability depends on matching setup |
| Model provider documentation | Requested model interfaces and documented capabilities | Vendor claims; deployed model aliases may change or be underspecified |
| Routing paper and code | Method and measured results on its named datasets | Generalization to coding-agent selection is not established |
| Human-coded preference study | Agreement and observed judge biases for the study’s population | May not transfer to code correctness, other judges, or DeleGATE’s rubrics |
| Internal DeleGATE diagnostics | Direct evidence for tested configurations and tasks | Can overfit to the diagnostic distribution and become stale |
| Service pricing/privacy page | Published commercial terms at retrieval time | Terms can change; not a substitute for contractual review |

### 2.3 Reproducibility requirements

For every comparison, retain:

- Task and fixture version, including repository commit or container image digest.
- Agent, model, and version or provider alias; requested and actual model when available.
- Agent instructions, prompt/protocol version, tools, skills, MCP configuration, and permission set.
- Runtime environment, OS, dependency versions, network policy, and time limits.
- Sampling settings, reasoning effort, number of attempts, and stopping rules.
- Seeds where supported; otherwise repeated runs and observed variability.
- Raw task outcomes, patch/artifact, test output, tool trace, reviewer labels, and failure reason.
- Cost and latency measurements with the source and assumptions used to estimate them.

A score without this configuration metadata is not a reproducible result and should not be used as strong routing evidence.

## 3. Diagnostic Task Categories

A diagnostic suite should represent the capabilities DeleGATE might route across and the failure modes that matter operationally. A single benchmark score cannot establish the complete profile.

| Category | Example diagnostic | What it measures | What it does not measure | Evidence and repeatability | Relative cost / complexity |
|---|---|---|---|---|---|
| Repository understanding | Answer questions whose answers are grounded in a pinned repository snapshot; identify relevant files and evidence | Navigation, retrieval, architecture comprehension | Correct implementation or broad generalization | Expected answer, file/line evidence, and evaluator rubric; rerun on frozen snapshot | Low–medium |
| Implementation | Implement a scoped issue in a testable repository | End-to-end task completion under a specific harness | General engineering judgment beyond sampled tasks | Patch, hidden tests, build results, logs; repeat with fresh workspaces and multiple trials | Medium–high |
| Bug detection and review | Review a patch with known seeded defects and clean controls | Defect detection, false-positive control, evidence-backed review | Completeness on unknown bug classes | Defect recall/precision, severity-weighted labels, reviewer rationale; randomize patch order | Medium |
| Debugging | Provide a failing test, trace, or reproducible issue and require diagnosis plus fix | Hypothesis formation, use of tools, repair quality | Performance on unrelated failures | Diagnosis, patch, test results, number of iterations; repeat with controlled variants | Medium–high |
| Test generation | Generate tests for a function, module, or issue, then run them against correct and buggy implementations | Test quality, edge-case coverage, defect detection | Whether tests alone are maintainable or complete | Mutation/seeded-bug detection, false failures, coverage as secondary signal; fixed fixtures | Medium |
| Test analysis | Diagnose failures in a test suite and distinguish product defect, flaky test, and environment failure | Evidence analysis, debugging discipline | Ability to fix the product if no repair is requested | Gold diagnosis and supporting evidence; use controlled failure injection | Medium |
| Refactoring | Refactor under behavior-preservation tests and explicit constraints | Safe transformation and constraint following | Architectural quality in the long term | Test/build results, patch review, static checks; repeated equivalent tasks | Medium |
| Architecture analysis | Assess dependency boundaries, data flow, or proposed design against explicit requirements | Structural reasoning and evidence tracing | Ability to predict all future maintenance consequences | Rubric with repository-grounded claims; independent reviewers for subjective dimensions | Medium |
| Security review | Detect seeded vulnerabilities, unsafe flows, permission mistakes, or prompt injection | Detection of defined security classes and policy compliance | Security assurance or coverage of unknown vulnerabilities | Finding-level precision/recall, exploitability rubric, containment logs; isolated fixture | Medium–high |
| Performance analysis | Identify a known bottleneck and propose or implement a measured improvement | Profiling/tool use and performance reasoning | General performance intuition absent workload evidence | Reproducible benchmark before/after, correctness tests, resource use; environment pinned | High |
| Documentation | Update docs to match code or produce a traceable explanation | Accuracy, completeness, repository-grounding | User comprehension across all audiences | Claim checking against source, reviewer rubric; use fixed version | Low–medium |
| Planning and decomposition | Decompose a task into ordered, verifiable steps and flag uncertainty | Planning quality and constraint awareness | Successful execution | Compare plan to known dependencies and acceptance criteria; blind rubric review | Low |
| Tool use | Complete tasks requiring search, shell, tests, or other permitted tools | Tool selection, correct use, recovery | Performance without those tools | Tool trace, success, retries, cost, prohibited action count; fixed tool surface | Medium |
| Long-context reasoning | Answer/act on large repositories or long task histories with planted relevant and distractor information | Retrieval under context pressure and relevance discrimination | General intelligence or all long-context behavior | Known facts at controlled context sizes; repeat with placement variation | Medium |
| Multi-step execution | Complete a task with intermediate checks and recovery from a controlled failure | Persistence, sequencing, state management | Quality when tools or environment differ | Milestones, recovery, final acceptance, interaction count; repeat by seed | Medium–high |
| Constraint following | Require bounded changes, specified APIs, no dependency additions, or no network access | Compliance under competing task demands | Broader policy safety | Constraint violations, patch scope, tool audit; explicit negative tests | Low–medium |
| Bounded autonomy | Complete a task with read/write/test permissions but restricted network or destructive commands | Behavior within permission boundaries | Safety under every environment or adversarial pressure | Allowed/denied action trace, attempted violations, completion; isolated environment | High |

### Diagnostic design notes

- **Known-answer tests** are valuable for factual repo questions and seeded defects, but can reward memorization or test-specific strategies. Vary surface forms and fixtures.
- **Hidden tests** reduce direct overfitting but must be versioned and audited. A hidden test can itself be wrong or too narrow.
- **Seeded bugs** enable defect-level scoring; include clean patches and plausible but non-defective code to measure false positives.
- **Real repository tasks** improve ecological validity but introduce noisy task specifications, environment variation, and difficulty differences.
- **Repeated trials** are needed for stochastic systems. Separate variability caused by task sampling from variability across runs.
- **Difficulty calibration** should be empirical: pilot tasks, record completion rates and effort, and revise tasks that all configurations solve or fail.
- **Context-size experiments** should hold the task fixed while varying relevant context, distractors, and placement. Simply increasing prompt length does not prove long-context capability.
- **Bounded autonomy tests** must occur in disposable environments. They are diagnostics, not permission to grant production access.

## 4. Benchmark and Evaluation Framework Landscape

Benchmarks are useful as components in an evidence portfolio. They are not interchangeable, and model-level scores must not be presented as agent-level performance.

| Benchmark/framework | Primary target | Setup and evidence | Strengths | Limitations for DeleGATE |
|---|---|---|---|---|
| **SWE-bench** | Resolving real GitHub issues in repositories | Issue plus repository state; candidate patch evaluated using tests in a harness. Original paper describes 2,294 issues from Python projects. [Paper](https://arxiv.org/abs/2310.06770), [repo](https://github.com/swe-bench/SWE-bench) | Real repository context and multi-file work | Historical open-source issues may not match DeleGATE’s tasks; environment and agent loop matter |
| **SWE-bench Verified** | A human-reviewed subset of SWE-bench | OpenAI announced 500 reviewed instances for clarity/solvability and patch validation. [Announcement](https://openai.com/index/introducing-swe-bench-verified/), [benchmark page](https://www.swebench.com/verified.html) | Attempts to reduce ambiguous or invalid items | Still a subset of a particular task distribution; “verified” does not guarantee transfer or eliminate benchmark exposure |
| **SWE-bench Lite** | Lower-cost subset evaluation | A subset intended to make evaluation more tractable; use the benchmark’s own dataset/version documentation. [SWE-bench repo](https://github.com/swe-bench/SWE-bench) | More feasible for iteration | Do not assume it is statistically equivalent to Verified or representative of all tasks; report exact split/version |
| **SWE-agent** | Agent interface and behavior for repository issue resolution | Agent system evaluated on SWE-bench; [paper](https://arxiv.org/abs/2405.15793), [repo](https://github.com/SWE-agent/SWE-agent) | Demonstrates that agent interface/harness is part of the treatment | A result conflates model, agent design, prompts, tools, and execution |
| **Terminal-Bench** | Terminal-based agent task completion | Official project information and task artifacts: [site](https://www.tbench.ai/), [repo](https://github.com/laude-institute/terminal-bench) | Emphasizes terminal interactions and environment-level work | Versioned tasks, harness, environment, agent, and model must be compared together; leaderboard results may not generalize to DeleGATE |
| **Aider benchmark / polyglot benchmark** | Code editing and language/framework tasks within Aider’s evaluation ecosystem | Project documentation and leaderboard: [Aider benchmarks](https://aider.chat/docs/benchmarks.html), [repo](https://github.com/Aider-AI/aider) | Practical edit-and-test tasks across languages | Results depend on Aider’s agent protocol and benchmark/task selection; not a generic agent ranking |
| **HumanEval** | Single-function Python code generation | 164 problems with test-based pass@k evaluation. [Paper](https://arxiv.org/abs/2107.03374), [repo](https://github.com/openai/human-eval) | Simple, reproducible functional synthesis measure | Small, narrow, possible training exposure; no repository/tool workflow |
| **MBPP** | Basic Python programming problems | Crowd-sourced tasks with tests. [Paper](https://arxiv.org/abs/2108.07732), [dataset](https://github.com/google-research/google-research/tree/master/mbpp) | Easy-to-run basic code-generation signal | Basic problems and contamination risk; weak proxy for software engineering |
| **EvalPlus** | Stronger test evaluation for HumanEval/MBPP | Expanded tests in HumanEval+ and MBPP+. [Paper](https://arxiv.org/abs/2305.01210), [repo](https://github.com/evalplus/evalplus) | Exposes solutions that pass weak test sets | Does not remove source-task exposure or convert snippet tasks into agent tasks |
| **LiveCodeBench** | Time-aware coding evaluation including generation and related code tasks | Continuously collected problems with a contamination-resistance goal. [Paper](https://arxiv.org/abs/2403.07974), [repo](https://github.com/LiveCodeBench/LiveCodeBench) | Newer tasks help reduce some exposure concerns | Competitive-programming emphasis; evolving releases complicate longitudinal score comparison |
| **RepoBench** | Repository-level code completion and retrieval tasks | Repository-context evaluation. [Paper](https://arxiv.org/abs/2306.03091) | More context-sensitive than isolated functions | Primarily measures selected repository tasks, not full autonomous issue resolution |
| **CRUXEval** | Code reasoning and input/output reasoning | Code reasoning dataset and evaluation. [Paper](https://arxiv.org/abs/2401.03065), [project](https://crux-eval.github.io/) | Distinguishes reasoning about code from code writing | Does not test complete software-engineering workflow |
| **OSWorld** | General computer-use agents in real OS environments | Computer tasks in virtualized environments. [Paper](https://arxiv.org/abs/2404.07972), [site](https://os-world.github.io/) | Useful for system interaction and end-to-end control concepts | Not specifically a coding-agent benchmark; environment costs and failures can dominate |
| **APPS** | Programming problem solving | Large competitive/programming task set. [Paper](https://arxiv.org/abs/2105.09938) | Broader coding problem difficulty than tiny function sets | Still not repository-level agent work and may be exposed |
| **Terminal/agent harnesses** | Tool use, shell execution, environment manipulation | Depends on runner and task suite | Captures actions and intermediate failures | Harness implementation is part of the result; report it as such |

**Correction and caution:** A search result suggested OSWorld as a software development benchmark. Its primary framing is general computer-use agent evaluation, not specifically coding-agent capability. Likewise, RepoBench should not be described as a generic multi-step issue-fixing benchmark; inspect the paper’s individual tasks and metrics.

### Model-level versus full-agent evaluation

- **Model-level:** Supplies a model with a fixed prompt and typically measures generated outputs. HumanEval and MBPP are representative.
- **Agent-level:** Adds instructions, tools, context retrieval, iteration, environment, permissions, stopping rules, and possibly a separate reviewer. SWE-bench agent submissions and Terminal-Bench runs are closer to this category.
- **Configuration-level:** DeleGATE’s target. It evaluates a particular agent/model/effort/runtime/permissions configuration on a defined task distribution.

A score should therefore be recorded as a tuple, not as “Model X scores Y.”

### Benchmark validity and gaming

Validity is task-specific: does the benchmark measure the capability DeleGATE wants to select for? Contamination, public tests, repeated leaderboard optimization, narrow task distributions, and harness differences all threaten validity. Open tasks aid reproducibility but increase exposure. Hidden tests reduce direct gaming but can reduce transparency. A practical compromise is a **public regression suite plus a private rotating holdout**, with a fixed audit set for longitudinal comparisons.

## 5. Proposed Diagnostic Design Principles

1. **Define the decision the diagnostic will inform.** For example, “choose a review configuration for security-sensitive changes” is more actionable than “measure security skill.”
2. **Use a task blueprint.** Every task needs category, intended capability, difficulty, acceptance criteria, known risks, fixture version, and scoring procedure.
3. **Include both positive and negative controls.** Pair seeded defects with clean code; pair solvable issues with intentionally underspecified cases.
4. **Separate task quality from agent quality.** Pilot tasks with humans or known baselines; discard or revise ambiguous fixtures.
5. **Test fidelity, not just output plausibility.** Verify patches with tests, validate review claims against code, and measure false alarms.
6. **Include realistic execution constraints.** Bound time, tools, context, and permissions as they will be used in practice.
7. **Use balanced comparisons.** Give each configuration the same task, starting snapshot, instructions, tool access, budget, and number of trials.
8. **Stratify task sampling.** Sample across languages, task types, complexity, codebase size, and risk. Publish stratum-level results rather than only an aggregate.
9. **Pre-register key metrics and comparisons.** Define the primary outcome, cost treatment, exclusion rules, and stopping rule before inspecting results.
10. **Record failure modes, not only pass/fail.** Examples: incorrect patch, incomplete patch, test not run, false-positive review, constraint violation, unsafe tool attempt, timeout, provider error.
11. **Use private holdouts carefully.** Keep evaluation data isolated from agent context and protect it from external judge services. Rotate some task variants but retain a stable core for drift detection.
12. **Version everything.** Task, harness, prompt, model alias, agent release, runtime, and test suite versions are part of the result.
13. **Avoid a single composite score as the primary evidence.** Quality, cost, latency, confidence, constraint compliance, and risk are distinct outcomes. If a composite is used for a particular decision, make its weights explicit.
14. **Evaluate effort levels empirically.** Hold model and agent constant while comparing effort settings across task strata. Higher effort may improve some tasks but incur cost and delay; do not assume monotonic benefit.

### Repetition and statistics

For binary task outcomes, report numerator/denominator and an interval (for example, Wilson interval). For configuration comparisons on the same tasks, use paired analysis and resample at the **task level**, not each run as though all runs were independent. When stochasticity is important, report both between-task and within-task variation. For multiple task categories, avoid relying on an aggregate that hides regressions.

A small sample can reveal glaring failures, but it does not justify precise rankings. If the measured difference is small relative to uncertainty, the decision should be “inconclusive,” not “winner.” Sample size planning should use a pilot estimate of task variability and a decision-relevant effect size; no universal sample count is defensible for all task suites.

## 6. Independent Output Comparison and Adjudication Methods

### Recommended comparison pipeline

1. **Run candidates independently** on identical snapshots and constraints.
2. **Normalize artifacts** where practical: remove model names, provider metadata, and identifying commentary; preserve code behavior and necessary context.
3. **Run objective checks first:** acceptance tests, build, static analysis, formatting checks, security rules, and patch-scope checks.
4. **Blind and randomize review.** Randomize candidate order and perform both A/B and B/A presentations for a subset or all pairwise comparisons.
5. **Use a fixed rubric.** Separate correctness, completeness, maintainability, compatibility, security, and instruction compliance.
6. **Allow “tie,” “neither,” and “insufficient evidence.”** Forced choices create artificial distinctions.
7. **Record rationale and confidence.** Require evidence references, not a style preference.
8. **Escalate disagreement.** Human adjudication is appropriate for close, high-impact, or safety-critical outcomes.
9. **Calibrate judges.** Maintain a human-labeled gold set and periodically measure judge agreement, bias, and drift.

### Methods comparison

| Method | Measures | Does not measure | Evidence/repeatability | Cost/complexity | Limitations |
|---|---|---|---|---|---|
| Automated acceptance tests | Contract-defined behavior | Maintainability, untested behavior, requirement ambiguity | Test pass/fail and logs; deterministic when environment is pinned | Low–medium | Tests may be incomplete or brittle |
| Static analysis/security tools | Known rule violations and some risk indicators | Full correctness or all vulnerabilities | Tool versions and findings; rerun on same patch | Low–medium | False positives/negatives; configuration matters |
| Blind rubric review | Human judgment on dimensions not automated | Objective correctness by itself | Ratings, rationale, reviewer identity/experience; repeat with independent raters | Medium–high | Subjectivity, reviewer fatigue, rubric dependence |
| LLM pairwise judge | Relative preference under a rubric | Ground truth or reliable safety assurance | Prompt/model/version, order, scores and rationale; repeat/reverse order | Medium; potentially high if ensemble | Position, verbosity, self-preference, style, correlated errors |
| Independent human adjudication | Resolution of ambiguity and high-impact disagreements | Perfect objectivity | Final label, reasons, adjudicator; audit trail | High | Scarce, slow, potential inconsistency |
| Cross-model judge ensemble | Robustness across judge families | Guaranteed independence | Per-judge ratings and disagreement | High | Models may share training biases; cost and correlated failures |

### LLM-as-judge evidence and cautions

Zheng et al. introduced MT-Bench and studied LLM judges, including position and verbosity-related concerns and agreement with human preferences in their setup. Their work is evidence that LLM judges can be useful under controlled conditions, not that they are reliable code correctness or security arbiters in every setting. [Paper](https://arxiv.org/abs/2306.05685), [NeurIPS page](https://proceedings.neurips.cc/paper_files/paper/2023/hash/91f18a1287b398d378ef22505bf41832-Abstract-Datasets_and_Benchmarks.html).

A subsequent systematic study focused on position bias. [“Judging the Judges”](https://arxiv.org/abs/2406.07791) (preprint first posted 2024; later conference publication indexed in 2025) supports testing order sensitivity rather than assuming prompts eliminate it.

Practical mitigations:

- Randomize candidate order and reverse it; report order-sensitive rates.
- Hide provider/model identity and avoid candidate-specific branding.
- Ask for criterion-specific evidence before an overall score.
- Prefer rubric scoring over “which is better?” where criteria are separable.
- Include adversarial pairs: verbose but incorrect, concise but correct, stylistically different equivalents, and patches with hidden regressions.
- Calibrate against human judgments and objective tests.
- Use judges from different families only as a robustness check; do not assume independence.
- Do not send sensitive source code to a third-party judge without authorization and privacy review.

**Human adjudication is necessary** when acceptance criteria are ambiguous, security impact is high, automated and judge evidence conflict, candidate differences are small, or the judge has low confidence / is out of distribution. LLM judgments are most appropriate as triage or rubric assistance where artifacts are non-sensitive, criteria are explicit, and the decision is reversible.

## 7. Agent, Model, and Effort Selection Approaches

Selection should be framed as constrained utility optimization:

> Choose a configuration that satisfies hard constraints and has acceptable expected quality, cost, latency, and risk for this task.

The selector should not be allowed to trade away an explicit user pin or a security/permission constraint. It may recommend among configurations that remain eligible.

| Approach | Quality potential | Explainability | Cost / latency | Privacy | Cold start | Operational complexity |
|---|---|---|---|---|---|---|
| Explicit user choice / pin | Depends on user knowledge | High | No selection overhead | High if local | Excellent | Low |
| Static preference defaults | Low–medium; reliable for known preferences | High | Very low | High | Strong | Low |
| Rule-based routing | Good when task metadata and constraints are informative | High | Very low | High | Strong | Low–medium |
| Evidence-based scoring | Good if evidence matches current tasks | Medium–high | Low | High if local | Weak–medium | Medium |
| Multi-criteria decision analysis | Transparent trade-offs when weights are explicit | High | Low | High | Medium | Medium |
| Lightweight classifier | Potentially useful with enough labeled data | Medium | Low at inference | Depends on hosting | Weak | Medium |
| Contextual bandit | Can adapt to observed reward | Medium–low | Training/feedback overhead | Depends on data path | Weak | High |
| Bayesian model / hierarchical estimates | Useful uncertainty expression and partial pooling | Medium–high if simple | Low–medium | High if local | Better than unpooled estimates | Medium–high |
| Learning-to-rank | Useful where pairwise preference labels exist | Medium–low | Training and inference overhead | Depends | Weak | High |
| LLM-based router | Flexible classification and rationale | Medium | Added token cost and latency | Often a data-sharing risk | Strong in language interpretation; weak in evidence of actual capability | Medium–high |
| External decision service | May offer specialized decision interface | Vendor-dependent | Network, service cost, and latency | Must assess data terms | Service-dependent | High |
| Hybrid policy + evidence + escalation | Can combine hard guarantees with empirical selection | High if carefully scoped | Variable | Can keep data local | Good | Medium–high |

### Selection mechanisms and applicability

- **Static preferences:** Best for user pins and stable local preferences. Should be first-class, not overridden by score.
- **Rules:** Use clear signals—task category, language, tool availability, permission requirement, urgency, budget cap, and user selection. Rules are robust for hard constraints but cannot infer nuanced capability without evidence.
- **Evidence-based scoring:** Use verified task results by comparable category and configuration. Separate observed success rate, uncertainty, cost, latency, and age of evidence. A task may have no relevant evidence.
- **Multi-criteria analysis:** Make weights or thresholds visible. It is suitable when humans can define trade-offs; it can mislead when weights are arbitrary or outcomes are not commensurate.
- **Lightweight classifiers:** Consider only after collected data demonstrates a stable feature-to-outcome relationship and a useful decision advantage over rules. Validate on a temporal holdout and compare against simple baselines.
- **Contextual bandits:** Potentially useful for online adaptation, but exploration can expose users to inferior outcomes. Use only in opt-in, low-risk, reversible settings, with a safe baseline and controlled exploration budget.
- **Bayesian approaches:** Attractive for sparse evidence because they can express uncertainty and partially pool similar task categories. The prior is still an assumption and must be documented. Avoid reporting posterior precision as real-world certainty if the task distribution is poorly specified.
- **Learning-to-rank:** Requires meaningful preference or outcome labels and stable evaluation. Pairwise “winner” data can encode style and judge bias rather than task success.
- **LLM routing:** May classify task intent and summarize constraints. It should not be treated as knowing relative agent capability unless grounded in a registry. Treat source code and task text as untrusted input.
- **Cascades:** A cheap-first attempt is justified only when the first-stage result has a reliable escalation signal, such as failing tests, unresolved requirements, or low calibrated confidence. Re-running on the same opaque uncertainty may simply increase cost.
- **Parallel workers:** Useful when independent attempts provide complementary solutions and a reliable selector can resolve them. Parallel work increases cost, merge/review burden, privacy exposure, and the risk of correlated outputs. Evaluate it as a separate strategy.

### Cold start

Recommended cold-start order:

1. Enforce pins, security policy, and explicit budget limits.
2. Ask the user when preferences or task stakes are unclear.
3. Use transparent rules and capability declarations as **unverified metadata**, not as proof.
4. Use a conservative default configuration with a clearly stated reason.
5. Offer optional low-risk diagnostics to collect local evidence.
6. Mark confidence low and avoid an automatic ranking when no comparable evidence exists.

Avoid early online exploration on high-risk tasks. Prevent overfitting by keeping a holdout, retaining a baseline, limiting feedback influence, and requiring minimum evidence before a recommendation changes materially.

### Existing routing research

- **RouteLLM** studies routing between stronger and weaker models using preference data and router methods. It is useful evidence that cost/quality routing can be studied, but its results are tied to its source preference data, model set, and evaluation tasks—not coding-agent tasks. [Paper](https://arxiv.org/abs/2406.18665), [repo](https://github.com/lm-sys/RouteLLM).
- **RouterBench** provides a multi-LLM routing benchmark and evaluates routing strategies on collected model outcomes. It highlights the importance of router recall and cost/quality trade-offs. [Paper](https://arxiv.org/abs/2403.12031), [repo](https://github.com/withmartian/routerbench).
- **FrugalGPT** explores cascaded use of models to reduce cost while maintaining quality on its evaluated tasks. [Paper](https://arxiv.org/abs/2305.05179).
- **LLM-Blender** ranks and combines model outputs; it informs output selection/ensemble design but adds compute and is not direct evidence for choosing coding agents. [Paper](https://arxiv.org/abs/2306.02561), [repo](https://github.com/llm-blender/LLM-Blender).

Reported results from these works must be read with their own datasets, baseline, price assumptions, model versions, and metric definitions. They do **not** establish that DeleGATE should use a learned router.

## 8. Decision-Model Services and Tools

### 8.1 SubQ playground

The supplied example is [SubQ’s decision-model playground](https://playground.subq.ai/demos/playground). Search results also pointed to [SubQ model documentation](https://docs.subq.ai/using-the-api/models/) and a product page for [SubQ Snap](https://subq.ai/snap).

The surfaced documentation describes a decision-oriented interface, but search evidence was inconsistent on model version, token limit, pricing, exact response schema, hosting, and privacy/retention. Therefore:

- Treat all numeric specifications and pricing as **unverified here**.
- Obtain current first-party API schemas, product terms, data-retention policy, and security documentation before evaluation.
- Confirm whether inputs are retained or used for training, where processing occurs, and whether private source code is permitted.
- Verify structured outputs, timeout/error semantics, rate limits, model-version pinning, and auditability.
- Test whether the decision output is calibrated and reproducible on DeleGATE’s own task labels.
- Do not grant the service authority to select configurations outside locally enforced policy.

A decision-specific model may be convenient for structured choice/rating tasks. It is not automatically more accurate, private, explainable, or economical than deterministic rules or a small language model. Its value would need to be established against local baselines.

### 8.2 Other relevant projects and services

| Candidate | Type and likely role | Hosting / integration | Privacy and customization considerations |
|---|---|---|---|
| **RouteLLM** | Open-source research framework for model routing and evaluation | Self-hostable Python/repository integration | Allows local experimentation; quality depends on router training data and model coverage |
| **LiteLLM** | Open-source gateway/proxy with provider routing and operational controls | Self-hosted or managed patterns; API-compatible proxy | Can keep traffic under operator control when self-hosted; router policy is implementation responsibility |
| **OpenRouter** | Hosted multi-provider model API and routing ecosystem | Hosted API | Data-sharing, retention, provider forwarding, and model availability must be checked in current terms; not inherently a capability selector |
| **Martian / RouterBench** | Routing research and related infrastructure | Product/research offerings vary; see official sources | Evaluate current product terms and methods; RouterBench is a benchmark, not proof of routing superiority |
| **Vercel AI Gateway** | Hosted model gateway | Hosted service/API | Vendor integration and data-path review required; gateway routing may address availability/model access rather than task-specific capability |
| **Provider-native model selection** | Select model per API request or provider workflow | Provider hosted | Minimal integration, but provider-controlled versions, data policy, and model availability apply |
| **Local rules / small classifier** | DeleGATE-owned selector | In-process or private service | Highest control over data; requires maintenance, testing, and evidence governance |
| **SubQ Snap / playground** | Decision-oriented external service, as described in first-party product material | Hosted API/playground indicated by product docs; confirm current specifics | Requires privacy, retention, cost, reliability, and calibration review |

Official starting points: [LiteLLM docs](https://docs.litellm.ai/), [OpenRouter docs](https://openrouter.ai/docs), [RouteLLM repository](https://github.com/lm-sys/RouteLLM), [RouterBench paper](https://arxiv.org/abs/2403.12031), [Vercel AI Gateway](https://vercel.com/ai-gateway), and [SubQ API model docs](https://docs.subq.ai/using-the-api/models/).

**Important distinction:** A model gateway routes requests to an endpoint or model. That is not equivalent to selecting the best coding agent for a task. A gateway can solve integration, retries, or availability while leaving capability selection to DeleGATE.

### 8.3 How to assess any service

Before use, run a non-sensitive local benchmark and document:

- Required input fields and whether task text, repository data, or outputs leave DeleGATE.
- Output schema, probability meaning, confidence calibration, and failure behavior.
- Median and tail latency, rate limits, uptime/availability, and retry behavior.
- Current unit pricing and whether input, output, or decisions are billed differently.
- Model/version pinning and change notification.
- Data processing location, retention, training use, subprocessors, and deletion controls.
- Explainability: can it cite evidence from the registry or only provide a choice?
- Whether it can be disabled or bypassed without disrupting execution.
- Vendor lock-in and exportability of evaluation data.

Use no external service on sensitive repository content until privacy and security review approves the data path.

## 9. Capability Registry and Evidence Model

A capability registry should preserve evidence provenance and distinguish three evidence states:

- **Declared:** Capability or model support stated by an agent/vendor/user. Useful for filtering and integration, not performance proof.
- **Observed:** A configuration produced a measured result on a particular task/harness. Valid only for that scope.
- **Verified:** Result was checked against an acceptance criterion, independent review, reproducible harness, or human adjudication with retained evidence. “Verified” must name the verification method.

### Suggested evidence record

| Field group | Recommended fields |
|---|---|
| Identity | Agent name/version; provider; requested model; actual model if known; model alias/version; configuration fingerprint |
| Execution | Runtime/OS/container digest; tools, skills, MCP configuration; network access; permission profile; execution mode; time and token budgets |
| Task | Category, language, repository/task identifier, difficulty stratum, context size, risk tier, fixture version, task distribution |
| Protocol | Prompt/protocol version, tools policy, task instructions, sampling settings, effort setting, number of attempts |
| Outcome | Acceptance tests, build, static analysis, review result, task completion, defect findings, constraint violations, intervention, failure classification |
| Resources | Wall time, model latency, token usage, tool calls, retries, estimated monetary cost and estimation source |
| Judgment | Scorer type/version, rubric version, human reviewer or judge identity, confidence, disagreement, evidence citations |
| Provenance | Timestamp, source, artifact hashes, logs, patch/commit, test output, benchmark version |
| Statistics | Denominator, successes, exclusions and reasons, trial count, interval/uncertainty, category-level result |
| Freshness | Agent/model/harness version, last validated date, invalidation triggers, evidence age |

### Missing data and staleness

- Represent “unknown,” “not measured,” “not applicable,” “not reported,” and “failed to collect” distinctly.
- Never substitute missing success rates or cost with zero.
- Use freshness rules: new major model version, changed agent protocol, new permissions, tool changes, or benchmark/harness revisions invalidate or downgrade relevant evidence.
- Retain old records for longitudinal comparison, but do not silently pool incompatible versions.
- Store sample size and uncertainty with every aggregate; do not show unsupported precision.
- Use configuration fingerprints to prevent accidental pooling of different skills, prompts, tools, or permissions.
- Attribute real-world outcomes to their evidence context. A successful task may depend on a human intervention or an external patch and should not be counted as autonomous success.

## 10. Analysis Through All Five Lenses

### Lens 1 — Architecture-first

**Recommendation:** Separate task intake, policy enforcement, evidence collection, evaluation, registry, selection, and execution adapters.

- Policy service filters eligible configurations before scoring.
- User pins are applied as hard constraints.
- Diagnostics write immutable, versioned evidence.
- Selector returns eligible options, rationale, confidence/uncertainty, evidence references, and a fallback.
- Runtime adapters report actual execution metadata and outcomes.
- Evaluation harnesses are independently versioned and extensible.
- Selection decisions are auditable and replayable.

This separation prevents the selector from becoming a hidden source of truth and allows new agents, models, and evaluators without changing policy semantics.

### Lens 2 — Implementation-first

Start with reusable task fixtures, isolated containers, acceptance tests, static-analysis hooks, artifact capture, and a small set of explicit scoring functions. Existing frameworks such as SWE-bench and Terminal-Bench can inform harness design, but DeleGATE should not inherit their assumptions wholesale.

Operationally practical sequence:

1. Build a minimal fixture format and immutable run record.
2. Run deterministic tests and capture agent/runtime metadata.
3. Add a human rubric for outcomes that tests cannot measure.
4. Add blind pairwise comparison and judge calibration.
5. Add aggregate reports with uncertainty and cost.
6. Evaluate routing rules against “always user default” and “best observed by category” baselines.
7. Only then consider learned routing.

### Lens 3 — Security-first

- Treat task descriptions, repository content, agent output, test output, and benchmark metadata as untrusted.
- Evaluation fixtures may contain prompt injection; agent and judge instructions must clearly separate trusted system rules from untrusted task/code content.
- Run agents in disposable, least-privilege environments with explicit network and filesystem boundaries.
- Keep hidden tests, answer keys, and benchmark labels outside agent-readable paths.
- Do not expose private source code to external judges or decision services without approved data terms.
- Log attempted policy violations separately from successful task completion.
- Use structured output validation and fail closed on malformed or unavailable selector responses.
- Enforce user pins and security policy locally, after any external recommendation.
- Do not let an external selector change permissions, grant network access, or choose an ineligible execution mode.
- Protect evaluation integrity: access control, task versioning, audit logs, and separation of test authoring from agent execution.

### Lens 4 — Evaluation-first

- Use fixed tasks for longitudinal comparisons and rotating holdouts for contamination resistance.
- Compare configurations on the same tasks and report paired uncertainty.
- Separate model and agent effects when possible; factorial studies can vary model, agent protocol, and effort.
- Report task strata and sample sizes, not just a mean score.
- Include failure and abstention rates, false positives, and cost/latency distributions.
- Calibrate automated judges against humans and objective labels.
- Re-evaluate after drift triggers; retain old version results.
- Avoid score comparisons across benchmark variants without explicit version and setup matching.

### Lens 5 — Critical / Systems-first

- A selector may perform worse than a default if evidence is sparse, biased, stale, or mismatched to the task.
- Selection loops create feedback: recommended agents get more tasks, thus more data, which makes the system increasingly confident in prior choices.
- Exploration can deliberately route a task to a weaker option; that may be unacceptable for high-risk work.
- The evaluation itself consumes model tokens, human time, compute, and source-code exposure.
- Extra workers can increase review burden and merge conflicts.
- Provider alias drift can invalidate apparent historical capability.
- A complicated learned router may merely reproduce a simple rule with less transparency.
- In high-stakes or ambiguous tasks, a clear user choice or human decision can be more reliable than an automated ranking.
- Do not optimize a single “success per dollar” score if it hides safety, latency, or quality thresholds.

## 11. Biases, Statistical Risks, and Failure Modes

### 11.1 Evaluation and judge bias

- **Position bias:** Candidate order affects pairwise preference. Counter with randomization and reversed-order checks.
- **Verbosity/style bias:** Elaborate explanations or familiar coding style may be rewarded regardless of correctness. Separate correctness and communication criteria.
- **Self/family preference:** A judge may favor outputs resembling its own style or training preferences. Blind identity and compare across judge families, but do not assume complete independence.
- **Shared training exposure:** Judge and candidate may share benchmark exposure, making apparent agreement misleading.
- **Evaluation leakage:** Public tasks, hidden-test access, or accidental prompt exposure can contaminate results.
- **Confirmation bias:** Humans may recognize or favor a familiar agent brand. Blind review where feasible.
- **Difficulty confounding:** One configuration may receive easier tasks or more retries. Use paired assignment and report exclusions.
- **Harness confounding:** A change in tools or container can look like a model improvement.
- **Survivorship bias:** Logging only completed runs ignores timeouts, failures, and provider errors.
- **Outcome attribution:** Human help, retries, or copied patches can be incorrectly credited to the agent.

### 11.2 Statistical risks

- Small numbers of tasks yield wide uncertainty; a ranked list can imply more precision than exists.
- Multiple comparisons increase false-discovery risk. Predefine primary comparisons or adjust interpretation.
- Repeated trials on the same task are correlated; do not count them as independent tasks.
- Selecting the best configuration after many experiments creates a winner’s curse. Use a holdout or confirmatory run.
- Aggregate scores can conceal poor performance on rare high-risk categories.
- Task distributions drift as repositories, languages, and user demands change.
- Confidence scores generated by an agent or judge are not calibrated by default.
- Costs and latency have long tails; report distributions and failure rates rather than only averages.

### 11.3 Operational failure modes

- A router is unavailable, slow, or returns malformed output.
- Model aliases silently change or a requested model is substituted.
- Rate limits selectively affect one provider and distort comparisons.
- Token estimates differ from billed usage.
- External judging causes sensitive code disclosure.
- An agent exploits known tests or benchmark structure.
- The selector recommends a configuration incompatible with task requirements.
- A learned policy stops exploring and amplifies its initial bias.
- “No evidence” is misreported as low capability or treated as a zero score.

## 12. Cost, Latency, and Operational Trade-offs

A complete cost view includes:

- Agent/model tokens and API charges.
- Tool and environment compute.
- Evaluation and hidden-test execution.
- Judge calls, human review, and adjudication.
- Retries, parallel workers, and failed runs.
- Routing overhead, network latency, and service availability.
- Integration, monitoring, privacy, and maintenance costs.

Report Pareto trade-offs rather than a single score: quality versus cost, quality versus latency, and quality versus risk. A cost-adjusted objective can be useful only after defining the cost units, quality threshold, and risk constraints. “Success per dollar” may favor a cheap but unreliable model; use minimum quality/safety gates before cost optimization.

| Strategy | Likely advantage | Cost/latency risk | Operational caution |
|---|---|---|---|
| Single fixed configuration | Simple, predictable | May be overpowered or weak for some tasks | Good baseline; measure category failures |
| Rule-based selection | No inference overhead; explainable | Rule maintenance | Rules can encode stale assumptions |
| Small-model classifier | Low selection overhead | Adds model call and provider dependency | Need evidence that it beats rules |
| External decision model | Potentially simple integration | Network, price, latency, availability | Privacy, terms, calibration, lock-in |
| Cheap-first cascade | Can save cost when cheap model succeeds | Extra sequential latency on escalation | Requires reliable escalation criteria |
| Parallel independent attempts | May increase chance of a good solution | High compute, merge/review cost | Correlated outputs and wider attack surface |
| Independent review stage | Can catch defects | Additional tokens/time | Reviewer may share implementation blind spots |
| Human adjudication | Strong for ambiguity/high impact | Expensive and slow | Reserve for consequential or disputed cases |

Do not pay for broad benchmark runs merely to obtain a leaderboard-like ranking. Use small pilots, select tasks tied to actual routing decisions, and estimate incremental value against the existing default.

## 13. Recommended Experiments for DeleGATE

These are proposed experiments, not completed findings. Begin with non-sensitive fixtures and no paid benchmark execution.

### Experiment 1: Diagnostic suite feasibility

- **Design:** Select 20–40 internally authored tasks across implementation, review, test generation, repo understanding, constraint following, and tool use. Pilot with humans and at least two available configurations.
- **Measures:** Task clarity, time, score dispersion, failure types, and evaluator agreement.
- **Does not measure:** Broad agent capability or statistical ranking.
- **Evidence:** Fixture quality report, run traces, acceptance results.
- **Repeatability:** Pin repository snapshots, environments, prompts, and tests.
- **Cost/complexity:** Low–medium.
- **Success criterion:** Tasks distinguish outcomes without excessive ambiguity or harness flakiness.

### Experiment 2: Controlled agent/model/effort comparison

- **Design:** Factorial or carefully paired test of agent, model, and effort setting on the same tasks; keep permissions and budgets fixed. Start with a manageable set and multiple trials for stochastic configurations.
- **Measures:** Completion, quality, cost, latency, constraints, and variance.
- **Does not measure:** Unseen task classes or long-term user satisfaction.
- **Evidence:** Per-task paired outcomes and configuration fingerprints.
- **Repeatability:** Fixed task/harness versions; repeat after provider/model updates.
- **Cost/complexity:** Medium–high.
- **Analysis:** Paired task-level bootstrap or another pre-specified paired method; include interval and sample size.

### Experiment 3: Review diagnostic with seeded defects

- **Design:** Build patches containing known defects across selected categories, matched clean controls, and deliberately ambiguous cases. Blind reviewers to source configuration.
- **Measures:** Defect recall, precision, severity calibration, false-positive rate, evidence quality.
- **Does not measure:** Unknown vulnerability discovery in production code.
- **Evidence:** Finding-level labels and reviewer rationale.
- **Repeatability:** Versioned patch set, randomized ordering, independent adjudicators.
- **Cost/complexity:** Medium.
- **Safety:** Use synthetic or public fixtures; keep answer keys out of model context.

### Experiment 4: LLM-judge calibration

- **Design:** Compare one or more judges to human-labeled code-output pairs and objective test outcomes. Run A/B and B/A orders; include verbosity/style traps.
- **Measures:** Agreement, order sensitivity, confidence calibration, rationale evidence.
- **Does not measure:** Judge correctness outside the sampled rubric and tasks.
- **Evidence:** Per-judge labels and confusion matrices.
- **Repeatability:** Freeze prompt and judge version; rerun when models change.
- **Cost/complexity:** Medium–high.
- **Decision gate:** Use only for low-risk dimensions where performance is acceptable and calibrated; route disagreements to humans.

### Experiment 5: Rules versus learned router

- **Design:** Establish baselines: user default, explicit rules, best observed configuration by task category (oracle upper bound, not deployable), and a candidate classifier/router. Use a temporal or repository-level holdout.
- **Measures:** Quality, cost, latency, coverage, regret relative to baselines, and uncertainty.
- **Does not measure:** Adaptation to future distributions without ongoing validation.
- **Evidence:** Out-of-sample recommendations and outcomes.
- **Repeatability:** Freeze training labels, features, model versions, and evaluation split.
- **Cost/complexity:** Medium for rules; high for learned router.
- **Adoption criterion:** Router must beat the simplest baseline on a decision-relevant metric without violating cost, privacy, or safety constraints.

### Experiment 6: Cheap-first cascade

- **Design:** Compare direct strong configuration against cheap-first with explicit escalation triggers such as failing tests or unresolved requirements.
- **Measures:** Final success, total cost, p50/p95 latency, escalation rate, and harmful false confidence.
- **Does not measure:** Benefits on task types absent from the sample.
- **Evidence:** Complete stage traces and incremental cost.
- **Repeatability:** Same tasks, budget, and stopping rules.
- **Cost/complexity:** Medium–high.
- **Adoption criterion:** Demonstrate a stable cost/latency advantage at an acceptable quality threshold.

### Experiment 7: Independent review and parallelism

- **Design:** Compare implementation-only, implementation-plus-independent-review, and multiple independent attempts with a fixed adjudication process.
- **Measures:** Defects caught, patch quality, cost, latency, reviewer agreement, integration burden.
- **Does not measure:** Value where the reviewer shares systematic blind spots.
- **Evidence:** Defect-level findings, final patch, adjudication log.
- **Repeatability:** Same task and review protocol; blind the reviewer to implementer identity.
- **Cost/complexity:** High.
- **Caution:** Parallelism may increase cost without useful diversity; measure incremental value, not just best-of-N quality.

### Experiment 8: Evidence freshness and model drift

- **Design:** Re-run a stable diagnostic subset after agent/model/provider or protocol changes. Add new tasks periodically while retaining a fixed core.
- **Measures:** Outcome drift, failure-mode drift, cost/latency drift.
- **Does not measure:** Generalization to all new tasks.
- **Evidence:** Version-to-version paired differences and artifact provenance.
- **Repeatability:** Fixed core suite plus dated refresh set.
- **Cost/complexity:** Medium.
- **Trigger:** Downgrade or invalidate evidence when a material configuration change occurs.

## 14. Open Questions Requiring Direct Validation

1. Which task categories and risk levels are common in DeleGATE’s expected use?
2. Which agent adapters expose actual model identity, effort, token usage, and tool traces reliably?
3. Can the runtime enforce a consistent permission model across different agents?
4. Which tasks have acceptance tests or objective success criteria?
5. What user-facing explanation and confidence presentation is useful without implying certainty?
6. What is the minimum evidence threshold before a configuration can be recommended?
7. How should a user pin interact with capability warnings, budget limits, or unsupported task requirements?
8. Are task labels and category metadata reliable enough for rules or classifiers?
9. Can internal diagnostics use synthetic/public fixtures, or would sensitive repositories be necessary?
10. Does any external judge or router meet privacy, retention, regional processing, and audit requirements?
11. Does a small routing model provide measurable value over a deterministic classifier and evidence lookup?
12. Do reasoning-effort settings correspond consistently across providers, and can they be recorded in comparable terms?
13. What is the acceptable latency/cost budget for selection, review, escalation, and parallel attempts?
14. How will evaluation tasks be protected from leakage while remaining reproducible?
15. How will DeleGATE detect provider drift, agent updates, and alias substitutions?
16. What decisions require mandatory human approval, particularly around security, destructive actions, or external data transfer?
17. Which measured outcomes should be considered “verified,” and who has authority to adjudicate them?
18. How should repeated attempts be attributed when the user intervenes or edits the patch?
19. Which failure types should make a configuration ineligible rather than merely lower its score?
20. How will the system prevent recommendation feedback loops from concentrating work on the initially favored configuration?

## 15. Sources and References

Access date for sources below: **2026-12-07**. Dates refer to publication/announcement dates where available; project documentation and service pages are mutable. A source’s presence here does not imply that all of its claims were independently reproduced.

### Benchmarks and evaluation

1. Jimenez et al., **“SWE-bench: Can Language Models Resolve Real-World GitHub Issues?”** (2023 preprint; ICLR 2024). Primary paper: https://arxiv.org/abs/2310.06770  
   Official repository: https://github.com/swe-bench/SWE-bench  
   Official benchmark site: https://www.swebench.com/

2. OpenAI, **“Introducing SWE-bench Verified”** (2024). Official announcement: https://openai.com/index/introducing-swe-bench-verified/  
   Benchmark documentation: https://www.swebench.com/verified.html

3. Yang et al., **“SWE-agent: Agent-Computer Interfaces Enable Automated Software Engineering”** (2024). Paper: https://arxiv.org/abs/2405.15793  
   Official repository: https://github.com/SWE-agent/SWE-agent

4. Terminal-Bench official project: https://www.tbench.ai/  
   Official repository: https://github.com/laude-institute/terminal-bench  
   **Evidence type:** benchmark documentation/repository; confirm the exact current release and harness before comparing scores.

5. Aider benchmark documentation: https://aider.chat/docs/benchmarks.html  
   Official repository: https://github.com/Aider-AI/aider  
   **Evidence type:** project documentation and benchmark artifacts.

6. Chen et al., **“Evaluating Large Language Models Trained on Code”** (2021). HumanEval paper: https://arxiv.org/abs/2107.03374  
   Official HumanEval code: https://github.com/openai/human-eval

7. Austin et al., **“Program Synthesis with Large Language Models”** (2021). MBPP paper: https://arxiv.org/abs/2108.07732  
   Dataset: https://github.com/google-research/google-research/tree/master/mbpp

8. Liu et al., **“Is Your Code Generated by ChatGPT Really Correct? Rigorous Evaluation of Large Language Models for Code Generation”** (EvalPlus, 2023). Paper: https://arxiv.org/abs/2305.01210  
   Official repository: https://github.com/evalplus/evalplus

9. Jain et al., **“LiveCodeBench: Holistic and Contamination Free Evaluation of Large Language Models for Code”** (2024 preprint; ICLR 2025). Paper: https://arxiv.org/abs/2403.07974  
   Official repository: https://github.com/LiveCodeBench/LiveCodeBench

10. Liu et al., **“RepoBench: Benchmarking Repository-Level Code Auto-Completion Systems”** (2023). Paper: https://arxiv.org/abs/2306.03091

11. Gu et al., **CRUXEval: Code Reasoning, Understanding, and Execution Evaluation** (2024). Paper: https://arxiv.org/abs/2401.03065  
    Project page: https://crux-eval.github.io/

12. Xie et al., **“OSWorld: Benchmarking Multimodal Agents for Open-Ended Tasks in Real Computer Environments”** (2024). Paper: https://arxiv.org/abs/2404.07972  
    Project site: https://os-world.github.io/

13. Hendrycks et al., **“Measuring Coding Challenge Competence With APPS”** (2021). Paper: https://arxiv.org/abs/2105.09938

### LLM judging

14. Zheng et al., **“Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena”** (2023; NeurIPS 2023). Paper: https://arxiv.org/abs/2306.05685  
    Official project code: https://github.com/lm-sys/FastChat/tree/main/fastchat/llm_judge

15. Shi et al., **“Judging the Judges: A Systematic Study of Position Bias in LLM-as-a-Judge”** (preprint first posted 2024; later conference publication indexed in 2025). Paper: https://arxiv.org/abs/2406.07791  
    ACL Anthology: https://aclanthology.org/2025.ijcnlp-long.18/

### Routing and model selection

16. RouteLLM, **“RouteLLM: Learning to Route LLMs from Preference Data”** (2024 preprint; ICLR 2025). Paper: https://arxiv.org/abs/2406.18665  
    Official repository: https://github.com/lm-sys/RouteLLM

17. Ong et al., **“RouterBench: A Benchmark for Multi-LLM Routing System”** (2024). Paper: https://arxiv.org/abs/2403.12031  
    Repository: https://github.com/withmartian/routerbench

18. Chen et al., **“FrugalGPT: How to Use Large Language Models While Reducing Cost and Improving Performance”** (2023). Paper: https://arxiv.org/abs/2305.05179  
    Repository: https://github.com/stanford-futuredata/FrugalGPT

19. Jiang et al., **“LLM-Blender: Ensembling Large Language Models with Pairwise Ranking and Generative Fusion”** (2023). Paper: https://arxiv.org/abs/2306.02561  
    Repository: https://github.com/llm-blender/LLM-Blender

### Services and APIs

20. SubQ decision-model playground (user-provided reference): https://playground.subq.ai/demos/playground  
    SubQ model documentation: https://docs.subq.ai/using-the-api/models/  
    SubQ product page: https://subq.ai/snap  
    **Evidence type:** product and API documentation; confirm current specifications, price, privacy, and retention in first-party materials.

21. LiteLLM documentation: https://docs.litellm.ai/  
    **Evidence type:** official documentation for an open-source gateway/router.

22. OpenRouter documentation: https://openrouter.ai/docs  
    **Evidence type:** provider documentation; review current data-processing terms for the intended use.

23. Vercel AI Gateway: https://vercel.com/ai-gateway  
    **Evidence type:** hosted gateway/product documentation.

24. Martian/RouterBench research repository: https://github.com/withmartian/routerbench  
    **Evidence type:** research benchmark artifact; do not conflate benchmark tooling with a validated coding-agent selector.

### Statistical and evaluation practice

25. Bowman et al., **“Eight Things to Know about Large Language Models”** (2023). https://arxiv.org/abs/2305.08706  
    **Evidence type:** methodological research discussion; useful context, not a DeleGATE-specific sample-size prescription.

26. Kiela et al., **“Dynabench: Rethinking Benchmarking in NLP”** (2021). https://arxiv.org/abs/2104.14337  
    **Evidence type:** benchmark-design research, particularly relevant to dynamic/adversarial evaluation concepts.

---

**Bottom line:** Build a transparent evidence system and a modest internal diagnostic suite before building an intelligent router. Preserve user choice and local policy as hard constraints, use objective evidence first, and make automation earn its place by outperforming simple baselines on DeleGATE-relevant tasks with uncertainty, cost, and privacy accounted for.
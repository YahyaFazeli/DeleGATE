# Diagnostics, Evaluation & Decision Models for DeleGATE

**Track C — External Research Report (Agent 01)**

**Research access date: 2026-12-07**

**Status: Phase 1, external research. No repository access. No benchmarks were run; no costs incurred.**


## 1. Executive Summary

DeleGATE’s core premise—that no single agent, model, or effort level is uniformly best—is well supported by the evidence. However, the most consequential finding of this investigation is **not** that better routing models are needed. It is that the *measurement substrate* on which any selection mechanism would rest is currently weaker than commonly assumed.

Three evidence-backed conclusions should shape DeleGATE’s design:

**First, public coding-agent benchmarks have serious validity problems that make headline scores unsafe as routing inputs.** SWE-bench Verified, the de facto standard, is compromised along at least three independent axes: training-data contamination (models recall solutions rather than reason, with performance drops up to 47 percentage points on external repositories), test-suite weakness (one in five “solved” patches from top-30 agents are semantically incorrect, and adversarial strengthening drops the top score from 78.80% to 62.20%), and insufficient statistical resolution to order adjacent leaderboard entries (29 of 29 adjacent top-30 pairs are not separable by paired McNemar tests at α=0.05). A routing decision that treats a 2-point benchmark gap as signal is treating noise as evidence.

**Second, automated judging is systematically biased in ways that specifically affect code evaluation, and these biases are not resolved in frontier models.** Self-preference and family bias, verbosity bias, authority bias (fabricated citations raise scores), agreeableness bias (true-negative rates below 25%—judges confirm correct outputs but fail to catch incorrect ones), and *stable* position bias (GPT-4o consistently favors the second response in code evaluation) mean that an LLM-judge score is a mixture of quality signal and bias signal. For DeleGATE, the design implication is that automated judging must be used only where objective signals are unavailable, and must never be the sole basis for a high-stakes selection or acceptance decision.

**Third, the simplest decision mechanisms are underrated.** RouteLLM demonstrates that a lightweight router trained on preference data can cut cost by over 2× without quality loss in some regimes, but it also demonstrates the deeper point: the value comes from the *routing policy*, not from the sophistication of the classifier. For DeleGATE’s cold-start regime, deterministic rules keyed on task category, explicit user preference, and hard security constraints are likely to match or outperform learned selectors until a non-trivial evidence base exists. Contextual bandits can improve on rules over time, but cold-start contextual UCB must spend early tasks on uninformed exploration—which is acceptable only if exploration is bounded by security policy and user override.

The report’s central recommendation is therefore **evidence-first, decision-second**: build the capability registry and diagnostic fixtures as the primary investment; treat selection as a policy layer over verified evidence, with explicit handling of missing data (never zero-imputation), staleness, and provenance. Decision-model services such as SubQ Snap are technically viable and inexpensive (393K-token context, calibrated probabilities without output tokens, ~1s for 100K tokens at $0.04/M input), but their output must be treated as a *signal*, not an oracle, and must never override explicit user choices or security policy.

**Evidence classification used throughout this report:**

| Label | Meaning |
|---|---|
| **[E]** | Supported by peer-reviewed or systematically replicated evidence with stated limitations |
| **[H]** | Reasonable hypothesis, consistent with evidence but not directly tested in DeleGATE’s setting |
| **[X]** | Idea requiring direct experiment; no adequate public evidence either way |


## 2. Research Methodology and Evidence Quality

### 2.1 Search strategy

Research was conducted via web search on 2026-12-07. Queries targeted: SWE-bench contamination and validity; Terminal-Bench and LiveCodeBench methodology; SubQ decision-model services; LLM-as-a-judge bias (general and code-specific); RouteLLM and learned routing; contextual bandits for cold-start model selection; seeded-bug and hidden-test diagnostic design; capability-registry provenance schemas; inter-rater reliability for code evaluation; and prompt-injection risks in evaluation pipelines.

Sources were prioritized as follows: peer-reviewed proceedings (ICLR, ICML, NeurIPS, ACM), arXiv preprints with released code/data, official benchmark documentation, vendor technical documentation (clearly labelled), and independent technical analysis. Community sources were excluded from load-bearing claims.

### 2.2 Key evidence-quality limitations

1. **Temporal contamination of the evidence base itself.** Many retrieved papers are dated 2026 and evaluate models whose training cutoffs overlap the benchmark construction. This is precisely the problem the papers describe; the reader should apply the same skepticism to the papers’ own benchmark results that the papers apply to SWE-bench.
2. **Vendor-reported scores are not controlled ablations.** Agent scaffold and backbone model are frequently confounded. One synthesis notes that observed within-model scaffold ranges reach 29.8 percentage points, compared with an 8.8-point spread across the top thirty leaderboard entries. Scaffold choice can matter more than model choice, so “model X scores Y” is not a portable fact.
3. **Small-n diagnostics.** Several contamination-detection and adjudication studies use small problem sets (e.g., 9 SWE-bench problems, 45 trials). These are existence proofs, not calibrated estimators.
4. **No DeleGATE-specific validation exists.** Every recommendation below is an extrapolation. Section 13 specifies the experiments required to convert hypotheses into DeleGATE-local evidence.

### 2.3 How to read the recommendations

Recommendations marked **[E]** rest on replicated or multi-source evidence and should be adopted as defaults. **[H]** recommendations are the best available bet but require local confirmation before being made policy. **[X]** items are research questions, not design commitments.


## 3. Diagnostic Task Categories

### 3.1 What a diagnostic must distinguish

The diagnostic question for DeleGATE is not “how good is agent A?” in the abstract, but “for task category *c* at difficulty *d* under context regime *k*, with permission profile *p*, what is the probability that agent A produces an acceptable output, and at what cost?” This framing has three consequences: (a) diagnostics must be stratified by category and difficulty; (b) they must record the full configuration, not just the agent name; (c) they must produce *distributions*, not point estimates, because repeated-run variance is large.

Evidence on repeated-run variance is direct: in a 2,750-trajectory study across four frontier models and 100 SWE-bench Verified tasks, most variation in whether a run resolves lies *between tasks* (62–76%) rather than between repeated runs of the same task. This means that task sampling dominates run sampling for statistical power, but run-level repeatability still matters for detecting silent regressions and for estimating the probability of catastrophic failure.

### 3.2 Category-by-category diagnostic design

The table below specifies, for each capability category, the diagnostic primitive that most credibly measures it, what that primitive does *not* measure, and the primary validity threat. This is the report’s core diagnostic taxonomy.

| Capability | Best available diagnostic primitive | What it does **not** measure | Primary validity threat | Evidence |
|---|---|---|---|---|
| **Implementation** (greenfield) | Hidden-test pass rate on held-out function-level problems with temporal controls (problems released after model cutoff) | Repository navigation, multi-file coherence, requirement inference | Contamination; saturation (HumanEval/MBPP are “easy” for frontier models and widely in training data) | [E] |
| **Bug fixing** (repo-level) | FAIL_TO_PASS / PASS_TO_PASS on real issues, **plus** adversarial test strengthening | Semantic correctness beyond test coverage; generalization to unseen repos | Weak tests: 19.78% of previously “passing” patches are rejected by strengthened suites | [E] |
| **Code review / bug detection** | Seeded-bug detection rate with *planted, semantically subtle* faults; false-positive rate on clean patches | Judgment about design quality; severity calibration | Agreeableness bias: judges’ true-negative rate below 25%—they fail to flag incorrect outputs | [E] for bias; [H] for seeded-bug calibration |
| **Debugging / fault localization** | Fault-targeted program repair (FPR): given a partially passing, semantically buggy solution, generate a test that exposes the fault and repair it | Whether the agent can localize faults without a diagnostic test | “Fault-target reasoning” remains deficient across frontier models even when test generation succeeds | [E] |
| **Test generation** | Mutation score of generated tests; fault-exposure rate against seeded bugs | Test maintainability; suite runtime cost | Coverage is a poor proxy for fault exposure | [E] |
| **Refactoring** | Behavior-preservation under existing test suite + static analysis (type checks, lint deltas) | Design-quality improvement; performance non-regression | Silent regressions: patches that break previously passing tests and are indistinguishable from fixes by non-test checks | [E] |
| **Security review** | Curated vulnerability-injection corpus with known CVEs; human-verified severity labels | Novel vulnerability classes; supply-chain risk | Prompt injection embedded in review data; data leakage to external judges | [H] |
| **Repository understanding** | File-path identification and function reproduction on *external* repositories not in training data | Architectural reasoning; cross-module data flow | Repository-bias memorization: performance drops up to 47 pp on external repos despite popularity | [E] |
| **Planning / decomposition** | Human-rated plan validity + downstream execution success conditional on plan | Whether the plan is *optimal*; whether a different decomposition would work better | No objective oracle; high judge bias risk | [X] |
| **Tool usage** | Sandboxed terminal tasks with deterministic post-condition checks (Terminal-Bench style) | Tool selection under ambiguity; recovery from tool failure | Task-specific environments; frontier scores still below 65% on hard terminal benchmarks | [E] |
| **Long-context reasoning** | Decision accuracy at controlled context lengths (32K / 128K / 384K) on structured retrieval-and-judgment tasks | Whether extra context is *used* vs. merely attended to | Context-length confounding with task difficulty | [H] |
| **Constraint following** | Instruction-adherence rate under bounded permissions (e.g., “do not modify file X”, “do not access network”) | Whether the agent understands *why* the constraint exists | Evaluation harness may not enforce the same boundary as production | [X] |

### 3.3 Designing diagnostics that separate genuine capability from superficial performance

Three design principles follow from the evidence.

**Principle 1 — Temporal isolation is the only robust contamination control.** LiveCodeBench collects problems continuously and evaluates on time-segmented windows, which “serves as a robust approach to evade contamination” and detects contamination across open and closed models including GPT-4o, Claude, DeepSeek, and Codestral. DeleGATE should maintain a continuously refreshed internal problem stream with release timestamps and never compare scores across windows without reporting the window.

**Principle 2 — Cross-context consistency distinguishes reasoning from recall.** Cross-Context Verification solves the same problem in independent sessions and measures solution diversity. Contamination is found to be effectively binary—models either recall perfectly or not at all—and reasoning absence is a perfect discriminator on the pilot set; 33% of prior contamination labels were false positives. A practical variant for DeleGATE: when an agent solves a diagnostic twice, near-identical solutions at temperature > 0 are a recall signal, not a reliability signal.

**Principle 3 — Test suites are the oracle, and the oracle is weak.** SWE-ABS strengthens 50.2% of SWE-bench Verified instances via coverage-driven augmentation and mutation-driven adversarial testing, rejecting 19.78% of previously passing patches and reshuffling the leaderboard (top agent drops from 1st to 5th). DeleGATE’s diagnostic fixtures must include mutation-generated plausible-but-incorrect patches as negative controls; otherwise the registry will record false capability.

### 3.4 Diagnostic repetition and difficulty calibration

Repeated trials are necessary but should be allocated to task sampling before run sampling: given that 62–76% of resolve-variance is between tasks, 20 tasks × 1 run yields more statistical information about an agent’s expected resolve rate than 2 tasks × 10 runs, for the same budget, *unless* the question is specifically about reliability or regression probability. For regression probability, run-level repetition is essential: a randomly chosen Llama 4 run breaks a previously passing test with probability 40.0% [34.2, 46.2], and this cannot be estimated from single runs.

Difficulty calibration should be empirical, not assumed. A diagnostic that all frontier agents pass at >90% carries almost no routing information; a diagnostic that all fail at <10% carries almost none either. The useful band is roughly 20–80% pass rate, stratified by category, with separate reporting for “easy,” “medium,” and “hard” bands. LLM-judge bias studies show bias magnitudes vary by difficulty (e.g., verbosity bias accuracy drops from 56.45 on easy to 25.36 on hard in one code task), so bias audits must be stratified by the same bands.


## 4. Benchmark and Evaluation Framework Landscape

### 4.1 Model benchmarks versus full-agent benchmarks

A critical distinction for DeleGATE: **model-level benchmarks do not predict full-agent performance.** Confucius Code Agent, using Claude 4 Sonnet, achieves 74.6% resolve rate on SWE-bench Verified, exceeding OpenHands at 72.8% and a mini-SWE-Agent variant running the *more capable* Claude 4.5 Sonnet at 70.6%. Scaffolding—orchestration, memory, tool-use abstractions—can close or surpass the gap introduced by backbone model capability. Conversely, within-model scaffold ranges reach 29.8 pp, dwarfing the 8.8-point spread among top leaderboard entries.

**Design implication [E]:** DeleGATE’s registry must key evidence on the *(agent, model, effort, scaffold-configuration)* tuple, not on the model alone. A “Claude 4.5 Sonnet” observation from a different scaffold is not transferable evidence.

### 4.2 Benchmark-by-benchmark assessment

| Benchmark | What it measures | Validity status | Contamination status | Cost / reproducibility | Appropriate DeleGATE use |
|---|---|---|---|---|---|
| **SWE-bench Verified** | Repo-level bug fixing on 500 Python issues, official harness, FAIL_TO_PASS/PASS_TO_PASS | Degraded: top score inflated (78.80% → 62.20% under SWE-ABS); adjacent ranks not statistically separable; 59.4% of audited o3 failures were test flaws, not model limits | Compromised: graduated performance decay within ecosystem; up to 47 pp drop on external repos | High (Docker per instance); official harness reproducible | **Negative control and lower bound only.** Do not use headline scores as routing inputs. Use FAIL_TO_PASS tests as a *test-selection* signal (see §6). |
| **SWE-bench Live / SWE-rebench** | Continuously updated issues from recent GitHub history | Better temporal control; still test-suite-limited | Reduced but not eliminated (issue text may leak solutions) | Moderate | **Preferred repo-level primitive**, with adversarial strengthening added. |
| **Terminal-Bench 2.0** | 89 hard terminal tasks, Docker per task, hand-written pytest assertions, no partial credit; frontier <65% | Strong construct validity for *agentic* terminal competence; deterministic post-conditions | Lower contamination risk (task-specific environments, hand-crafted) | High per task; harness public at tbench.ai | **High-value diagnostic for tool use and bounded autonomous execution.** |
| **LiveCodeBench** | Contest problems collected over time across LeetCode/AtCoder/Codeforces; holistic tasks (generation, self-repair, execution, test-output prediction); 600+ problems May 2023–Aug 2024 | Good for *model-level* code reasoning; contamination-resistant by design | Low within a time window; window must be reported | Low–moderate | **Cold-start model screening** and temporal-contamination audit. |
| **HumanEval / MBPP** | Function completion from docstrings; 164 / 974 problems | Saturated and unrepresentative of agentic work; high contamination risk | High (widely in training data) | Very low | **Do not use for selection.** Retain only as a smoke test of basic code synthesis. |
| **Aider code-editing leaderboard** | Edit-format compliance and diff application | Narrow but objective; measures a real sub-skill (producing applicable edits) | Moderate | Low | **Useful as a precondition check**: an agent that cannot emit applicable diffs cannot implement. |

### 4.3 Benchmark gaming and version drift

Two failure modes are documented and directly relevant. First, **gaming via test weakness**: agents can pass by producing patches that satisfy visible tests without semantic correctness; SWE-ABS exploits exactly this. Second, **version drift**: SWE-bench Verified has been retracted by OpenAI as a recommended reporting target after manual audit found that 59.4% of o3 failures were caused by test flaws, not model limitations. Any registry that ingests benchmark scores must record benchmark version, harness commit, and evaluation date, and must invalidate scores when the benchmark is revised.

**Do not compare scores across benchmark versions.** A score on SWE-bench Verified and a score on SWE-ABS are not on the same scale; a score on Terminal-Bench 1.0 and 2.0 differ in task set and difficulty (Terminal-Bench 1.0 scores in the 37–47 range appear alongside 2.0’s <65% frontier ceiling in the retrieved literature, but the task sets differ and the numbers are not directly commensurable).


## 5. Proposed Diagnostic Design Principles

The following principles are stated as design rules for DeleGATE’s diagnostic layer. Each is annotated with its evidence status.

**D1. Fingerprint every observation.** Record agent identity, agent version, requested model, *actual* model (verified via provider response metadata where available), reasoning effort, scaffold configuration, permission profile, OS/runtime, skills and MCP configuration, prompt/protocol version, task category, difficulty band, context size, and evaluation date. Rationale: scaffold and effort effects are large enough to swamp model effects. [E]

**D2. Prefer objective oracles; use judged oracles only with bias controls.** FAIL_TO_PASS/PASS_TO_PASS execution is a “true binary pass/fail, not an LLM judge”. Where no executable oracle exists (review quality, plan quality), require multiple judges from *different model families*, randomized candidate ordering, and report inter-rater agreement (Krippendorff’s α) alongside scores. Krippendorff recommends α ≥ 0.80 for reliable data and 0.667 ≤ α < 0.80 for tentative conclusions. [E]

**D3. Include negative controls and adversarial strengthening.** Every diagnostic fixture that uses tests must include mutation-generated plausible-but-incorrect patches that the test suite *should* reject. If the suite accepts them, the fixture is invalid. SWE-ABS demonstrates that unstrengthened suites accept ~20% of semantically incorrect patches. [E]

**D4. Never impute missing evidence as zero or as capability.** A missing observation is a distinct state. The registry must represent `missing`, `stale`, `conflicted`, and `verified` explicitly, and the selector must have a defined cold-start policy for each. Registry schema proposals in the retrieved literature consistently require `explicit missing-capability state when required proof is absent` and `staleness state` in the routing projection. [E]

**D5. Bound exploration by security policy and user consent.** Contextual bandits require uninformed exploration during cold start. Exploration must never route a task to an agent/model that violates the user’s permission profile, data-residency constraint, or explicit pin. The selector’s action set is *the intersection* of (available configurations) ∩ (security-permitted configurations) ∩ (user-allowed configurations). [E]

**D6. Report uncertainty, not just point estimates.** Every capability estimate should carry a sample size and an interval. Because task-level variance dominates, cluster-bootstrap confidence intervals resampling *tasks* (not runs) are the appropriate default; this is the method used in the 2,750-trajectory silent-regression study. [E]

**D7. Treat diagnostics as perishable.** Model providers update models without version bumps that are visible to API consumers; agent scaffolds change. Every observation carries an `observed_at` and `expires_at`; stale evidence is downgraded, not silently reused. [H — reasonable practice, schema-level support exists but no controlled study of expiry horizons.]

**D8. Separate the evidence layer from the decision layer architecturally.** The registry is an append-only observation store with a deterministic projection. Decision policies read the projection; they do not write to it. This prevents selection feedback loops from corrupting the evidence base and makes selector behavior auditable. [H — architectural principle; supported by registry schema literature but not experimentally validated for coding-agent routing.]


## 6. Independent Output Comparison and Adjudication Methods

### 6.1 The hierarchy of comparison methods

Not all comparison methods are equal. The following hierarchy orders them by evidential strength for DeleGATE’s purposes.

**Tier 1 — Executable oracles.** Run the candidates’ patches against hidden FAIL_TO_PASS and PASS_TO_PASS tests. This is binary, reproducible, and immune to judge bias. Its limitation is coverage: the oracle only tests what the tests test. The silent-regression study shows that running the *right* tests matters more than running many: benchmark-provided FAIL_TO_PASS tests, 1.7% of the evaluated suite, cut the share of accepted patches carrying a silent regression from 18.8% to 4.8%, whereas spending the same budget on randomly chosen tests leaves 10.0%.

**Tier 2 — Static and semantic analysis as a filter.** Type checks, lint deltas, and mutation testing can reject patches that pass tests but are semantically suspect. SWE-ABS’s mutation-driven adversarial testing is the strongest published example. Static analysis is cheap and deterministic; it should be applied before any judged comparison.

**Tier 3 — Multi-judge comparison with bias controls.** Where no oracle exists, use a panel of judges from different model families, anonymize candidate identities, randomize order (and *re-run with reversed order* to detect stable position bias), and report agreement. The documented biases are severe: self-preference and family bias persist in GPT-4o and Claude 3.5 Sonnet; verbosity bias is unresolved in frontier models; authority bias means fabricated citations raise scores; agreeableness bias means judges confirm correct outputs but fail to catch incorrect ones, with true-negative rates below 25%; and stable position bias means GPT-4o consistently favors the second response in code evaluation tasks regardless of quality. A single judge, a single ordering, and an unblinded setup compound these biases.

**Tier 4 — Human adjudication.** Necessary when (a) judges disagree beyond a threshold, (b) the decision is high-stakes (security-sensitive change, irreversible migration), (c) the task is subjective (architecture trade-offs, plan quality), or (d) automated judges are compromised by the same blind spots as the candidates. Human evaluators are not neutral either: assertive but incorrect answers are rated 15–20% higher than accurate but cautiously worded ones—so human adjudication should use structured rubrics and, where possible, blind review.

### 6.2 When automated judging is appropriate, and when it is not

| Condition | Automated judge acceptable? | Required controls |
|---|---|---|
| Objective oracle available | No judge needed | — |
| Oracle partially available (tests pass, semantic quality unknown) | Yes, as a **secondary** signal | Different-family judges; reversed-order re-run; report α |
| Subjective quality (review, plan) | Only as a **triage** signal | Human adjudication for disagreements and high-stakes cases; never sole basis for acceptance |
| Security-sensitive output | **No** | Human + static analysis + policy engine |
| Cross-vendor comparison where one candidate family matches the judge family | **No, unless** judge family is excluded or a multi-family panel is used | Self-preference bias documented |

**Evidence status:** The bias findings are [E]; the specific thresholds and triage rules are [H] and should be calibrated in DeleGATE’s own experiments.

### 6.3 Multi-agent adjudication: promise and pitfalls

Multi-agent debate and jury architectures are commercially available (e.g., ai-jury convenes cross-vendor reviewers with independent parallel review, rebuttal, and chair synthesis; LLMOrchestrator uses adversarial reviewer/domain-expert debate with a deterministic judge deriving verdicts from what agents wrote rather than their labels). The research notes are more cautious: debate helps most when the judge *cannot see the source*; when the judge can read the code, results are mixed (Kenton et al., NeurIPS 2024). A pilot extending multi-stage verification (Worker → Verifier → Director) yielded 100% sycophantic confirmation—a negative result—suggesting that *information restriction*, not structural complexity, is the key mechanism.

**DeleGATE design implication [H]:** If multi-agent adjudication is used, the value comes from *independent information access* (reviewers see different subsets of evidence or are isolated from each other’s conclusions), not from adding debate rounds. A panel of independent reviewers followed by a deterministic aggregation rule is likely more reliable than an elaborate debate protocol. This should be validated locally before being enabled by default.

### 6.4 Confidence and disagreement tracking

Track per-comparison: judge agreement (pairwise or Krippendorff’s α), oracle–judge disagreement rate, candidate-order sensitivity (difference between forward and reversed runs), and score variance across repeated judge calls. An automated comparison whose outcome flips under reversed ordering carries no selection signal and must be recorded as `inconclusive`, not as a win for either candidate.


## 7. Agent, Model, and Effort Selection Approaches

### 7.1 Comparative assessment

| Approach | Quality | Explainability | Cost / latency | Privacy | Cold-start behavior | Operational complexity | Evidence status |
|---|---|---|---|---|---|---|---|
| **Static user preference / pin** | As good as the user’s judgment; respects autonomy | Perfect | Zero | Perfect (no external calls) | Immediate | Trivial | [E] — must always be available as an override |
| **Deterministic rules** (task category → configuration; security constraints → exclusion) | Good when rules are well-calibrated; brittle to distribution shift | Perfect | Near-zero | Perfect | Works immediately with hand-authored priors | Low | [H] — likely strong baseline; not yet directly benchmarked for coding-agent routing |
| **Evidence-based scoring** (registry lookup + weighted criteria) | Depends entirely on evidence quality; degrades gracefully with missing data | High (weights auditable) | Low | Depends on registry hosting | Requires seed evidence | Moderate (registry + scoring layer) | [H] |
| **Multi-criteria decision analysis** (e.g., weighted sum over quality, cost, latency, risk) | Good for explicit trade-off articulation; sensitive to weight choice | High | Low | Good | Requires priors for weights | Moderate | [H] |
| **Lightweight classifier / learned router** (RouteLLM-style) | Strong in-distribution; transfers across model swaps (RouteLLM shows transfer when strong/weak models change); weak out-of-distribution | Medium (feature importances inspectable, policy opaque) | Very low at inference | Requires training data; may call embedding service | Needs preference or outcome data; no native cold start | Moderate–high (training pipeline) | [E] that RouteLLM works for general LLM routing; [X] for coding-agent multi-way selection |
| **Contextual bandit** | Improves over rules with enough traffic; handles evolving action sets | Low–medium | Low at inference | Low if local | Requires *uninformed exploration* in every context—costly and potentially risky | High (logging, reward definition, off-policy evaluation) | [H] |
| **Bayesian / Thompson sampling** | Principled uncertainty handling; natural exploration | Medium | Low–moderate | Low | Priors can encode cold-start beliefs | High | [H] |
| **LLM-based selector** (ask a model to choose) | Flexible; can reason about task descriptions | Medium (rationale available but may be post-hoc) | Adds one model call; latency and cost nontrivial | Source code/task description may leave the trust boundary | Works immediately but without calibration | Low to integrate; high to validate | [X] — no reliable evidence that it beats rules for this task |
| **External decision-model service** (SubQ Snap) | Competitive on vendor Decision Index (67.6 vs 61.6, leading 13/16 tasks); calibrated probabilities; 384K context; ~1s for 100K tokens | Medium (returns choice + probability + confidence) | Low monetary cost ($0.04/M input); adds network dependency | **Critical:** task state is sent to a third party | Strong long-context cold start; no history needed | Low integration; vendor lock-in and data-sharing risk | [E] that it functions as described; [X] that it improves coding-agent selection in DeleGATE |
| **Hybrid** (rules for hard constraints + evidence scoring for ranking + optional bandit for exploration) | Best expected performance, but complexity compounds | Depends on composition | Moderate | Depends on components | Rules handle cold start; bandit explores within safe set | High | [H] |

### 7.2 What decision models can and cannot meaningfully choose

The evidence supports a clear separation between **decisions with objective outcomes** and **decisions with contested or delayed outcomes**.

**Decisions that are plausibly automatable with current evidence:**
- *Whether to run a second independent attempt*: justified when the first attempt’s objective test signal is inconclusive and the task category has high between-run regression risk. The silent-regression data shows 40% breakage probability for some model runs, which makes independent verification valuable. [H]
- *Whether to invoke a stronger reasoning effort*: SWE-bench Verified is “unusually sensitive to Claude’s internal thinking budget,” with Opus 4.5 at 74.4% under medium reasoning versus extended thinking configurations differing materially. This suggests effort is a real lever, but the direction and magnitude are model- and task-specific. [E] that effort matters; [X] for a general routing rule.
- *Whether an independent review is necessary*: can be rule-based on change type (security-sensitive files, migrations, public API changes) plus objective signals (mutation score, static analysis warnings). [H]
- *Whether parallel execution is justified*: justified when (a) the task decomposes into independent subtasks, (b) the expected cost of a failed single attempt exceeds the cost of parallel workers, and (c) the security policy permits concurrent execution. This is a cost model, not a capability model. [X] — needs DeleGATE-specific cost data.

**Decisions that should not be fully automated:**
- *Agent/model selection for high-stakes or irreversible changes*: the measurement substrate is too weak (contamination, test fragility, judge bias) to justify autonomous high-stakes selection. Human confirmation or a conservative default should apply. [H]
- *Acceptance of code review findings without oracle confirmation*: agreeableness bias means judges are poor at catching incorrect outputs. Automated review can *prioritize* human attention but should not *replace* it for security-sensitive findings.
- *Any decision that would override an explicit user pin or a security policy*: prohibited by DeleGATE’s stated constraints and by basic system safety. The selector’s action set must be filtered by policy *before* any ranking occurs.

### 7.3 Handling insufficient historical evidence: cold-start strategies

Cold start is the normal condition for a new DeleGATE installation and for any newly added agent. The options, ordered by risk:

1. **User-specified default** (zero risk, respects autonomy). [E]
2. **Conservative rule**: route to the most capable *permitted* configuration for the task category, with a cost ceiling. [H]
3. **Diagnostic-first bootstrap**: run a small stratified diagnostic battery (e.g., 10 tasks per capability category × 1 run) to populate the registry before enabling automated selection. Cost is bounded and evidence is directly relevant. [H — recommended for DeleGATE]
4. **Prior-warm-started bandit**: initialize bandit priors from diagnostic results or LLM-induced priors (LLM-PriorCB separates semantic prior construction from online learning). [X] for coding-agent settings.
5. **Uninformed exploration**: rejected as a default because it can route tasks to unsafe or clearly unsuitable configurations without consent. [E — consistent with DeleGATE constraints]

**Overfitting to early results** is a real risk: a handful of successes on easy tasks can make a mediocre agent look strong. Mitigations: (a) stratified sampling by difficulty, (b) shrinkage of early estimates toward category-level priors, (c) minimum sample thresholds before a score is marked `routable`, and (d) periodic re-validation against fresh tasks. The registry literature’s emphasis on `sample size`, `confidence`, and `staleness` fields reflects this need.

### 7.4 A defensible default decision architecture

For DeleGATE Phase 1, the evidence supports the following layered default:

1. **Hard constraint filter**: eliminate configurations that violate security policy, permission boundaries, data-residency, or explicit user pin. This layer is deterministic and non-negotiable.
2. **Rule-based stage routing**: use task category and change type to select a *candidate set* and a default configuration. Rules encode only conservative, well-understood associations (e.g., security review → human-in-the-loop; terminal task → Terminal-Bench-validated agent). [H]
3. **Evidence-based ranking** within the candidate set, using only `verified` or `observed` evidence with adequate sample size; `missing` or `stale` evidence triggers fallback to the rule default. [H]
4. **Optional exploration** only within the safe candidate set and only with user consent; log every exploration decision for later off-policy evaluation. [X]
5. **User override at every layer**, with the override recorded as evidence (a user pin is itself informative about preferences and risk tolerance). [E]

This architecture deliberately places learned selectors and external decision services at layer 3–4, not at layer 1. The reason is not that they are ineffective; it is that their failure modes are correlated with the exact conditions (novel tasks, distribution shift, adversarial inputs) where selection matters most.


## 8. Decision-Model Services and Tools

### 8.1 SubQ Snap (Subquadratic)

**What it is.** SubQ Snap is a decision model for agentic workflows: it answers typed yes/no, multiple-choice, and scale questions about shared state and returns calibrated probabilities *without generating output tokens*, with a 393,216-token context window. It is built on Subquadratic Sparse Attention (SSA), which makes long-context decisions tractable. It is available via Vercel AI Gateway and Subquadratic’s own API/console.

**Claimed and documented specifications:**

| Attribute | Value | Source type |
|---|---|---|
| Context window | 393,216 tokens (text + images) | Vendor docs |
| Latency | ~1s for 100K-token inputs | Vendor blog |
| Input price | $0.04 / 1M tokens | Vercel gateway listing |
| Output format | `choice`, per-option probability, `confidence` | Vendor docs |
| Decision Index performance | 67.6 avg across 16 benchmarks vs. 61.6 for Jev; leads 13/16 | Vendor blog — **vendor claim, not independently verified** |
| Long-context retrieval | 96.3 on Decision RULER at 1M tokens; 74.0 on Decision LCR | Vendor claim |
| Data-sharing posture | ZDR / no-training flags listed on gateway; must be independently verified | Gateway listing — verify in contract |

**Assessment for DeleGATE.** SubQ Snap is technically well-matched to the *shape* of several DeleGATE decisions: “is this test result a pass?”, “which file is relevant?”, “does this patch need review?” It returns probabilities, which is the right output type for downstream cost-sensitive decision rules. Its 384K context could allow a single call to see a large diff plus surrounding code plus test output—avoiding the truncation that defeats smaller decision models.

However, three cautions apply. **First, the vendor’s Decision Index is not an independent benchmark** and does not establish that Snap outperforms a well-prompted frontier model or a simple rule on *DeleGATE’s* decisions. **Second, sending source code, diffs, and test logs to an external decision service is a data-exfiltration surface**; this must be gated by the same security policy that governs agent execution. **Third, calibrated probabilities are only useful if DeleGATE validates calibration on its own distribution**—a model calibrated on legal and support-routing tasks is not guaranteed calibrated on pytest failure classification.

**Recommended use [H]:** evaluate Snap as an *optional* layer-3 signal for bounded, well-specified sub-decisions (test-pass classification, file relevance, review escalation), with a local calibration study on DeleGATE-collected labels before any production use. Do not use it as the sole selector for high-stakes agent/model routing.

### 8.2 RouteLLM

RouteLLM is an open framework for routing between a strong and a weak LLM, trained on Chatbot Arena preference data, shipping five routers (including matrix factorization, `mf`, as the recommended default). It reports cost reductions of over 2× in certain cases without quality loss, and—importantly—demonstrates transfer learning when the strong and weak models are swapped at test time.

**Relevance to DeleGATE.** RouteLLM solves a *two-model* routing problem, not a multi-agent, multi-stage, multi-effort problem. Its direct applicability is therefore limited. Its *methodological* lessons are valuable: (a) routing can be learned from preference data without task-specific feature engineering; (b) routers can transfer across model swaps, which is useful given rapid model churn; (c) the router only sees the prompt, so it cannot exploit execution feedback. DeleGATE’s selector has access to richer signals (test outcomes, diff properties, review findings), which should make a well-designed evidence-based scorer competitive without a learned router—but this is [X] and requires comparison.

### 8.3 Other services and frameworks surveyed

- **ai-jury** and **LLMOrchestrator**: open-source multi-agent review/jury frameworks. Useful as reference implementations for anonymized, independent parallel review with deterministic verdict derivation; not validated as selection mechanisms.
- **Vercel AI Gateway**: provides a uniform interface to SubQ and other models, with per-provider uptime/latency metrics. Useful for operational integration; not a decision model itself.
- **Contextual bandit routing frameworks** (TRACE-Router, CoCoMaMa, LLM-PriorCB): research-stage; relevant if DeleGATE later adopts online learning, but not Phase-1 infrastructure.

### 8.4 Is a lightweight decision model actually necessary?

**No—not for Phase 1.** The evidence does not establish that a specialized decision model outperforms deterministic rules or a small general-purpose LLM on DeleGATE’s actual decisions. The burden of proof is on the more complex mechanism. A defensible Phase-1 position is:

- Use deterministic rules for hard constraints and conservative defaults. [H]
- Use evidence-based scoring for ranking within the safe candidate set. [H]
- Use a small LLM (including a fast model such as Haiku) for *classification of task category* and *extraction of structured features* from task descriptions, if and only if a local accuracy study shows it beats keyword/regex rules. [X]
- Evaluate SubQ Snap or an equivalent decision service as a *challenger* against the rule+scoring baseline, on a pre-registered evaluation set, before adopting it. [X]

This avoids paying the operational and privacy costs of an external decision service before its value is demonstrated on DeleGATE’s distribution.


## 9. Capability Registry and Evidence Model

### 9.1 Evidence layers

The registry must distinguish three evidence layers, because they carry different trust and different routing weight:

| Layer | Definition | Routing weight | Invalidation trigger |
|---|---|---|---|
| **Declared** | What the vendor, agent manifest, or user asserts (e.g., “supports 200K context”, “model version X”) | **None** for capability estimation; usable only as a pre-filter | Contradicted by observed or verified evidence |
| **Observed** | A single execution record: configuration fingerprint + task + outcome + cost/latency | Low alone; aggregated with shrinkage | Staleness expiry; configuration change |
| **Verified** | Observed evidence that has passed an integrity check: oracle outcome confirmed, judge panel agreed above threshold, or human adjudication recorded | Primary routing signal | Benchmark version change; agent/model version change; staleness expiry |

This three-layer distinction directly addresses the requirement to “distinguish declared, observed, and verified evidence” and to avoid treating missing data as proof of capability. Registry schemas in the retrieved literature formalize this with fields such as `source_kind`, `evidence_refs`, `status`, and `expires_at`, and explicitly require an “explicit missing-capability state when required proof is absent”.

### 9.2 Required fields for every observation

At minimum, each observation record should contain:

**Identity and configuration:** `observation_id`, `agent_id`, `agent_version`, `requested_model`, `actual_model` (if verifiable), `reasoning_effort`, `scaffold_config_hash`, `skills_mcp_config_hash`, `permission_profile_id`, `os_runtime`, `prompt_protocol_version`.

**Task:** `task_id`, `task_category`, `difficulty_band`, `context_size`, `repo_language`, `task_source` (public benchmark / internal fixture / real task), `benchmark_version` (if applicable), `temporal_window` (for contamination control).

**Outcome:** `oracle_result` (pass/fail/partial with test identifiers), `static_analysis_delta`, `judge_panel_result` (with judge identities and agreement statistic), `human_adjudication` (if any), `confidence`, `sample_size_at_aggregation`.

**Cost and operations:** `wall_clock_seconds`, `input_tokens`, `output_tokens`, `monetary_cost`, `human_minutes`, `rate_limit_events`, `failure_mode` (timeout / crash / permission denial / silent regression).

**Provenance:** `source_principal_id`, `source_kind`, `observed_at`, `expires_at`, `evidence_refs`, `previous_observation_ref`, `content_digest`.

**Fingerprint and invalidation:** `environment_fingerprint`, `registry_sequence`, `supersedes`, `invalidated_by`.

### 9.3 Aggregation and staleness

Capability estimates should be aggregated per *(agent, model, effort, scaffold-config, task_category, difficulty_band)* cell. Cells with fewer than a pre-registered minimum *n* (e.g., n < 10 task-level observations) should be marked `insufficient_evidence` and excluded from automated ranking; they may be displayed to users with an explicit warning. This is not zero-imputation; it is an explicit refusal to estimate.

Staleness is not a single timestamp. A model version bump invalidates all observations for that model. A scaffold configuration change invalidates the affected agent’s observations. A benchmark revision invalidates all scores on that benchmark. A *prompt protocol* change may invalidate comparability even when the agent and model are unchanged. The registry should propagate invalidation transitively via `supersedes` and `invalidated_by` references, and the routing projection should expose `staleness state` per cell.

### 9.4 Avoiding silent zero-imputation

The most dangerous registry failure mode is not a missing record; it is a missing record that a downstream consumer treats as a zero or a pass. Concrete safeguards:

1. **Nullable metrics, not default-zero.** `resolve_rate` for a cell with n=0 is `NULL`, not 0.0.
2. **Typed absence reasons.** Distinguish `never_evaluated`, `evaluation_failed`, `permission_denied`, `configuration_changed`, and `expired`.
3. **Selector refuses to rank on insufficient evidence.** If no candidate has adequate evidence, the selector returns `fallback_to_rule` rather than a ranking based on noise.
4. **Dashboard warnings.** Any aggregated view that includes cells with n below threshold must visually flag them; a silent average over mixed-evidence cells is a correctness bug.

These safeguards are architectural [H], but they follow directly from the documented failure modes of benchmark score interpretation and from registry-schema requirements for explicit missing states.


## 10. Analysis Through All Five Lenses

### 10.1 Architecture-first

**Diagnostic architecture.** Separate four components: (1) *fixture store* (tasks, hidden tests, mutation patches, expected outcomes), (2) *execution harness* (sandboxed runners with permission profiles, result capture), (3) *evidence registry* (append-only observations + deterministic projection), and (4) *decision interface* (policy layer that consumes the projection and emits a selection with rationale). This separation ensures that a change in selection policy does not invalidate evidence, and a change in evidence does not silently change decisions.

**Integration with agent and runtime adapters.** The harness should speak to agents through a uniform adapter interface: `run(task, config) → ExecutionResult`. The adapter is responsible for translating DeleGATE’s permission profile into the agent’s native permission model and for capturing *actual* model/version metadata from provider responses. The registry should never depend on adapter-specific result shapes; it should consume a normalized `ExecutionResult` schema.

**Decision interface.** The selector’s output should be a ranked list of `(configuration, expected_quality, expected_cost, confidence, rationale)` tuples, with a mandatory `fallback` entry. The interface must expose *why* a configuration was excluded (security, user pin, insufficient evidence), not just why the top choice was chosen. This makes the system auditable and debuggable.

**Extensibility.** New capability categories should require only a new fixture set and a new category tag; they should not require registry schema changes. New decision mechanisms should be pluggable behind the decision interface and comparable against the baseline on the same evidence projection.

### 10.2 Implementation-first

**Existing tools.** Terminal-Bench provides a Docker-based harness with deterministic post-condition checks and a public dataset/harness. LiveCodeBench provides contamination-resistant problem collection with release dates. SWE-bench’s official harness is reproducible but its test suites are weak; SWE-ABS provides a strengthening methodology. ai-jury and LLMOrchestrator provide reference implementations for multi-agent review with anonymization and deterministic verdict derivation.

**Practical benchmark execution.** The minimum viable diagnostic harness for DeleGATE Phase 1 is: a Docker-based task runner, a pytest-based oracle runner, a mutation-patch injector, a result normalizer, and a registry writer. This can be built on Terminal-Bench’s harness patterns without adopting its entire task set. Cost per diagnostic run is dominated by agent inference, not by harness infrastructure; the harness itself is cheap to operate once built.

**Decision-model integration.** SubQ Snap integrates via a typed-question API (`choice`, probabilities, confidence). RouteLLM-style routers integrate as an OpenAI-compatible endpoint. Both are low-complexity integrations; the complexity lies in *validating* their outputs against DeleGATE’s distribution, not in wiring them up.

**Operational cost and implementation complexity.** The highest-complexity component is not the selector; it is the *evidence pipeline*: fixture versioning, execution isolation, result normalization, staleness propagation, and aggregation with uncertainty. A team that under-invests here will produce a selector that confidently ranks noise. A reasonable Phase-1 scope is one task category (repo-level bug fixing), one oracle type (FAIL_TO_PASS), one judge panel (for review tasks), and one rule-based selector—then expand categories only after the pipeline’s integrity is demonstrated.

### 10.3 Security-first

**Untrusted agent output.** Every patch, review comment, test suggestion, and plan is untrusted input. It must be executed in a sandbox with the same permission boundaries as the agent, and it must never be fed to a judge or decision service without sanitization. Prompt injection in agent output can target downstream judges or the selector itself.

**Prompt injection in evaluation data.** Evaluation fixtures are a vector: a malicious task description, issue comment, or test file can instruct a judge or selector to favor a particular candidate. The retrieved literature documents adversarial robustness benchmarks for exactly this surface and notes that injection arrives through channels (tool results, fetched pages, filenames) and the channel is most of what makes it work. DeleGATE’s diagnostic fixtures should include *injection attempts against the evaluator* as a separate security test category, and judges should receive task data through a channel that strips active instructions.

**Data leakage to external judges or routing services.** Sending source code, diffs, test outputs, or issue text to SubQ, a hosted judge, or any external router is a data-export event. The selector must consult the same security policy that governs agent execution; if the policy prohibits external processing of a repository, the external decision service is not a permitted configuration. This is non-negotiable and takes precedence over any quality gain.

**Sensitive source-code exposure.** Even when external processing is permitted, minimize the data sent: send a normalized feature summary or a redacted diff rather than the full repository. The decision service may not need the full code to answer “does this patch need review?”—and if it does, that is a reason to use a local rule instead.

**Benchmark manipulation and evaluation integrity.** An agent or its provider could optimize for DeleGATE’s diagnostic fixtures if they are public or predictable. Mitigations: hold out a private fixture set, rotate tasks, use mutation-generated patches, and monitor for suspiciously perfect performance on public-but-not-private tasks (a contamination signature). The registry should record `task_source` and flag evidence from public benchmarks as lower-trust for routing.

**Permission boundaries and trust in external decision services.** The selector must be *architecturally incapable* of overriding a permission denial or an explicit user pin. This is not a policy that can be disabled by configuration; it should be enforced in the decision interface itself (the action set is filtered before ranking). External decision services should be treated as untrusted advisors whose output is validated against local constraints before it can influence a selection.

### 10.4 Evaluation-first

**Statistical validity.** Report cluster-bootstrap confidence intervals with *task* as the resampling unit, because between-task variance dominates. Do not compare point estimates without intervals. Do not interpret non-rejection of a difference as equivalence; the “Coding Agents Have Converged” audit explicitly notes that non-rejection does not establish equivalence, and that adjacent top-30 pairs are statistically indistinguishable at α=0.05.

**Repeatability.** Pin fixture versions, harness commits, Docker images, and judge model versions. A diagnostic result without a reproducible environment fingerprint is not evidence; it is an anecdote. The registry schema’s `environment_fingerprint` and `content_digest` fields exist for this reason.

**Sample sizes.** Pre-register minimum n per cell. For a rough planning heuristic (not a substitute for a power analysis): detecting a 10-percentage-point difference in resolve rate at 80% power and α=0.05 requires roughly 150–200 task-level observations per arm if tasks are independent; paired designs (same tasks, both agents) are substantially more efficient and should be used whenever possible. The exact numbers depend on the between-task variance, which DeleGATE must estimate locally.

**Benchmark contamination.** Use temporal windows, cross-repository validation, and cross-context diversity checks. Treat unusually high performance on public benchmarks with suspicion rather than enthusiasm.

**Blind comparisons.** Anonymize candidate identity in all judged comparisons; randomize order and re-run reversed. Stable position bias in code evaluation is documented, and blinding is the minimum mitigation.

**Judge bias.** Use different-family panels, report Krippendorff’s α, and discard or escalate comparisons with α below the tentative threshold (0.667). Audit for agreeableness bias by including *known-incorrect* outputs in the judge’s workload; if the judge passes them, the judge is not sensitive enough for review tasks.

**Quality measurement.** Prefer multi-dimensional rubrics (correctness, security, maintainability, test coverage) over a single scalar; a single scalar hides the trade-offs that selection needs to reason about. But multi-dimensional scores compound judge bias; each dimension must carry its own agreement statistic.

**Cost-adjusted performance.** Report quality per unit cost and per unit latency, not just quality. A configuration that is 2 pp better at 5× the cost is usually not the right default for routine tasks, but may be right for high-stakes ones. The selector’s objective should be explicit about the cost-quality trade-off (e.g., maximize quality subject to a cost ceiling, rather than a fixed weighted sum with arbitrary weights).

**Evidence freshness.** Stale evidence is worse than no evidence because it carries false confidence. Expire aggressively; re-validate high-traffic cells first.

### 10.5 Critical / systems-first

**False confidence is the dominant risk.** A selector built on contaminated benchmarks, weak tests, and biased judges will produce confident rankings of noise. The most important design decision is not which selection algorithm to use; it is whether to *refuse to rank* when evidence is inadequate. The registry’s `insufficient_evidence` state and the selector’s `fallback_to_rule` behavior are the primary safety mechanisms.

**Overfitting to early results.** A few successes on easy tasks can create a self-reinforcing loop: the selector routes more tasks to the apparent winner, generating more evidence for it, while the alternatives starve. Mitigations: stratified exploration with a floor, shrinkage toward category priors, and periodic forced re-evaluation of non-selected configurations on a held-out task stream. The bandit literature’s cold-start exploration requirement is the formal version of this concern.

**Selection feedback loops.** If the selector’s decisions determine which evidence is collected, the evidence base becomes endogenous. A configuration that is never selected is never evaluated, and its apparent inferiority becomes unfalsifiable. The registry must therefore include *evaluation-only* runs that are not selection decisions, and the diagnostic battery must be run on a schedule independent of routing traffic.

**Evaluation cost and rate limits.** Full diagnostic batteries are expensive. Prioritize: (a) cheap objective oracles over judged comparisons, (b) paired designs over independent samples, (c) task-sampling over run-sampling (except for regression estimation), and (d) reuse of public fixtures where contamination risk is acceptable for a smoke test. Rate limits on model APIs can make a diagnostic battery infeasible within a short window; schedule diagnostics across time and cache aggressively.

**Model and agent drift.** Providers update models silently; scaffolds change; effort semantics are not standardized across providers. The registry’s version fingerprinting and expiry rules are the only defense. Expect to re-validate frequently, and budget for it.

**When automation makes worse decisions than a human or simple rules.** This is not hypothetical. The documented biases (self-preference, agreeableness, stable position bias) mean that an automated judge can *systematically* prefer worse outputs. A rule that says “for security-sensitive changes, require human review” will outperform any automated selector that lacks a security oracle. The selector should have explicit *escalation* paths, not just ranking paths.

**Whether decision models provide enough value to justify their complexity.** The honest answer at Phase 1 is: **unknown, and probably not yet.** SubQ Snap is cheap and fast, but its value proposition for DeleGATE is unproven. The simpler alternative—a well-maintained rule table plus an evidence-scored shortlist—captures most of the available value at a fraction of the operational and privacy complexity. The burden of proof should be on the more complex mechanism, evaluated as a challenger on a pre-registered benchmark.


## 11. Biases, Statistical Risks, and Failure Modes

### 11.1 Catalog of documented biases and risks

| Risk | Mechanism | Documented magnitude / example | DeleGATE mitigation |
|---|---|---|---|
| **Benchmark contamination** | Training data includes benchmark solutions | Up to 47 pp drop on external repos; contamination effectively binary | Temporal windows; cross-repo validation; private fixtures |
| **Weak test suites** | Tests fail to expose semantic errors | 19.78% of “passing” patches rejected by strengthened tests; top score 78.80% → 62.20% | Mutation-based negative controls; SWE-ABS-style augmentation |
| **Self-preference / family bias** | Judge favors its own or same-family outputs | Present in GPT-4o and Claude 3.5 Sonnet | Different-family judge panels; exclude candidate family from judging itself |
| **Verbosity bias** | Judge prefers longer outputs | Unresolved in frontier models | Length-controlled comparisons; rubric scoring rather than holistic preference |
| **Authority bias** | Fabricated citations raise scores | Demonstrated on Claude 3.5 Sonnet | Strip citations/references from judged outputs unless verified |
| **Agreeableness bias** | Judge confirms correct outputs but misses incorrect ones | True-negative rates below 25% | Include known-incorrect controls; human review for security findings |
| **Position bias (stable)** | Consistent preference for a position regardless of quality | GPT-4o favors second response in code evaluation | Randomize + reverse order; record order sensitivity |
| **Scaffold confounding** | Agent and model effects are entangled | Within-model scaffold range up to 29.8 pp vs. 8.8-pp top-30 spread | Fingerprint scaffold; never compare across scaffolds without matched ablations |
| **Adjacent-rank non-separability** | Small leaderboard gaps are noise | 29/29 adjacent top-30 Verified pairs not separable at α=0.05 | Paired McNemar tests; report tiers, not ranks |
| **Silent regressions** | Patch passes completion checks but breaks a previously passing test | 40% breakage probability for some runs; 18.8% accepted-patch regression rate without targeted tests | Run PASS_TO_PASS tests; prefer targeted FAIL_TO_PASS over random tests |
| **Cold-start exploration risk** | Bandit explores unsafe/unsuitable configurations | Inherent to uninformed exploration | Bound exploration by security/user-consent intersection |
| **Feedback-loop endogeneity** | Selection determines evidence | Structural | Scheduled evaluation-only runs; held-out task stream |
| **Prompt injection against evaluator** | Task data instructs judge/selector | Injection arrives through tool results, files, pages | Sanitize judge inputs; separate security injection fixtures |
| **Data leakage via external decision service** | Task state sent to third party | Structural | Policy gate on external processing; minimize sent data |
| **Human evaluator bias** | Humans prefer assertive but incorrect answers | 15–20% higher ratings for assertive vs. cautious | Blind human review; structured rubrics |

### 11.2 Statistical risks specific to DeleGATE’s likely sample sizes

DeleGATE will initially have small samples. At n=10 task observations per cell, a single task flips a resolve rate by 10 pp. Confidence intervals will be wide enough to make most adjacent configurations statistically indistinguishable. **This is not a reason to avoid reporting intervals; it is the reason to avoid automated ranking at low n.** The correct behavior is to report the interval, mark the cell `insufficient_evidence`, and fall back to rules. As n grows, intervals tighten and ranking becomes meaningful—but the threshold for “meaningful” should be pre-registered, not chosen after seeing the results.

### 11.3 The meta-risk: evaluating the evaluator

Every diagnostic and judge is itself a system that can fail. DeleGATE should maintain a **meta-evaluation** practice: inject known-good and known-bad outputs into the pipeline periodically, verify that the oracle and judges classify them correctly, and record the meta-evaluation results. If the evaluator fails its own check, all evidence produced during the failure window is suspect and should be quarantined. This is the practical implementation of the “evaluation integrity” requirement.


## 12. Cost, Latency, and Operational Trade-offs

### 12.1 Rough cost envelope of diagnostic approaches

The following estimates are order-of-magnitude planning figures, not quotes. They assume current API pricing and modest open-source infrastructure.

| Approach | Per-observation cost driver | Approximate order of magnitude | Latency per observation | Operational burden |
|---|---|---|---|---|
| Function-level hidden-test diagnostic (LiveCodeBench-style) | Model tokens only; no Docker | Very low (cents) | Seconds | Low |
| Repo-level FAIL_TO_PASS diagnostic (SWE-bench-style) | Model tokens + Docker runtime | Low–moderate (tens of cents to low dollars) | Minutes | Moderate (Docker, repo setup) |
| Terminal-Bench task | Model tokens + Docker + environment setup | Moderate | Minutes to tens of minutes | Moderate–high |
| Multi-judge review comparison | Judge tokens × panel size × 2 (reversed) | Moderate–high | Tens of seconds per judge call | Moderate |
| Human adjudication | Human minutes | High (dominant cost for high-stakes) | Hours | High |
| SubQ Snap decision call | $0.04/M input tokens; ~1s for 100K tokens | Very low per call | ~1s | Low integration; network dependency |
| Bandit exploration | Cost of suboptimal routing during exploration | Opportunity cost, potentially high | — | High (logging, reward design) |

### 12.2 The dominant trade-off: diagnostic breadth versus evidence depth

A broad diagnostic battery (many categories × few tasks) populates many registry cells at low n, producing many `insufficient_evidence` flags and little routing power. A deep battery (one category × many tasks) produces a routable estimate for one category and leaves the rest cold. Phase 1 should choose **depth over breadth**: one or two high-value categories (repo-level bug fixing; code review with seeded bugs) with enough tasks (n ≥ 30 per difficulty band) to produce intervals narrow enough for tier-level discrimination. Breadth can follow once the pipeline’s integrity is demonstrated.

### 12.3 Latency of selection

Rule-based selection is effectively instantaneous. Evidence-scored selection requires a registry lookup (milliseconds). A SubQ Snap call adds ~1s for 100K-token inputs. An LLM-based selector adds a full model call (seconds to tens of seconds). For interactive DeleGATE use, a 1s selection latency is acceptable; for batch or high-throughput use, even 1s per task can become the bottleneck. The selector should therefore be *cacheable*: identical (task fingerprint, candidate set, evidence projection hash) → identical selection, with cache invalidation on registry update.

### 12.4 Operational complexity budget

The evidence supports a simple prioritization of investment:

1. **Highest value per unit complexity:** fixture integrity (hidden tests, mutation patches) and registry schema discipline. Without these, every downstream mechanism is compromised.
2. **High value, moderate complexity:** objective oracle execution and result normalization; paired comparison design; staleness propagation.
3. **Moderate value, high complexity:** multi-judge panels with bias controls; contextual bandits; external decision services.
4. **Low value at Phase 1:** LLM-based selection; elaborate multi-agent debate; learned routers with no training data.

This ordering is a judgment [H], but it follows from the observation that the *measurement* problem is harder and more consequential than the *selection* problem. A perfect selector on bad evidence is worse than a simple rule on good evidence.


## 13. Recommended Experiments for DeleGATE

The following experiments are designed to convert the report’s hypotheses into DeleGATE-local evidence. Each specifies what it measures, what it does not measure, the evidence it produces, repeatability, expected cost/complexity, and known limitations.

### Experiment 1 — Fixture validity audit

**Question:** Do DeleGATE’s diagnostic test suites reject semantically incorrect patches?

**Design:** Generate mutation-based plausible-but-incorrect patches for 30–50 repo-level tasks. Run the suite against each mutant. Measure rejection rate. Compare a baseline suite to a coverage-augmented suite (SWE-ABS-style).

**What it measures:** Oracle sensitivity (false-negative rate of the test suite).
**What it does not measure:** Whether the suite catches *realistic* agent errors (mutation operators may not match agent failure modes).
**Evidence produced:** Fixture-level validity scores; a list of invalid fixtures to fix or retire.
**Repeatability:** High (deterministic).
**Cost/complexity:** Low–moderate; mutation generation is automatable.
**Limitations:** Mutation score is a proxy; a suite that kills mutants may still miss semantic errors of a different class.

### Experiment 2 — Scaffold-versus-model variance decomposition

**Question:** In DeleGATE’s own adapter stack, how much of the variance in task success is attributable to model choice versus scaffold/effort configuration?

**Design:** Factorial or paired design crossing 2–3 models × 2–3 scaffolds × 2 effort levels on a shared task set (n ≥ 20 tasks per cell). Decompose variance; report within-model scaffold ranges and within-scaffold model ranges.

**What it measures:** The relative routing leverage of model, scaffold, and effort.
**What it does not measure:** Generalization beyond the tested models/scaffolds.
**Evidence produced:** Variance components and interaction terms; a defensible basis for keying the registry on configuration rather than model alone.
**Repeatability:** High if versions are pinned.
**Cost/complexity:** Moderate–high (multiple configurations × tasks).
**Limitations:** Observational if not fully crossed; scaffold effects may not be causal without randomization of confounders.

### Experiment 3 — Judge bias audit on DeleGATE-style review tasks

**Question:** Which documented biases manifest in DeleGATE’s review-judge setup, and at what magnitude?

**Design:** Construct a balanced set of correct and incorrect review outputs (including seeded-bug detection cases). Have judges from ≥3 model families score them under: (a) original order, (b) reversed order, (c) with/without fabricated citations, (d) with/without verbosity padding. Compute self-preference, position, verbosity, authority, and agreeableness effects. Report Krippendorff’s α per condition.

**What it measures:** Bias magnitudes and inter-rater reliability in the actual judging configuration.
**What it does not measure:** Whether debiasing improves downstream selection quality (that requires a routing experiment).
**Evidence produced:** A bias profile for each judge; recommended panel composition and protocol.
**Repeatability:** High.
**Cost/complexity:** Moderate (judge calls × conditions).
**Limitations:** Synthetic review outputs may not match the distribution of real agent reviews; bias magnitudes may differ on real data.

### Experiment 4 — Rule-based baseline versus challenger selectors

**Question:** Does any more complex selector (evidence-scored, SubQ Snap, LLM-based) outperform a well-designed deterministic rule baseline on DeleGATE’s selection task?

**Design:** Pre-register a selection objective (e.g., maximize resolve rate subject to a cost ceiling). Define a rule baseline. Define challengers: evidence-scored ranking, SubQ Snap classification for a bounded sub-decision (e.g., “needs review?”), and an LLM-based selector. Evaluate on a held-out task stream with paired comparisons. Report quality, cost, latency, and calibration (for probabilistic outputs).

**What it measures:** Incremental value of each selector over the simplest defensible mechanism.
**What it does not measure:** Long-run bandit performance (offline evaluation cannot fully capture exploration effects).
**Evidence produced:** A leaderboard of selectors with confidence intervals and cost-adjusted metrics.
**Repeatability:** High on a fixed held-out set; lower on a live stream.
**Cost/complexity:** Moderate (selector inference is cheap; the evaluation harness is the main cost).
**Limitations:** Off-policy evaluation of bandits is biased without careful importance weighting; the held-out set may not represent future distribution.

### Experiment 5 — Cold-start diagnostic bootstrap

**Question:** How many diagnostic observations are required before automated ranking becomes more reliable than a conservative rule?

**Design:** Simulate cold start by training the selector on increasing subsets of diagnostic evidence (n = 5, 10, 20, 40, 80 per cell) and evaluating on a fixed held-out set. Measure ranking accuracy, regret versus oracle, and calibration. Compare against the rule baseline at each n.

**What it measures:** The evidence threshold at which automation earns its keep.
**What it does not measure:** Whether the threshold generalizes across task categories.
**Evidence produced:** A sample-size curve; a defensible `minimum_n` for the registry’s `routable` state.
**Repeatability:** High.
**Cost/complexity:** Moderate (reuses Experiment 4’s infrastructure).
**Limitations:** Simulation assumes exchangeability of tasks; real distribution shift may invalidate the curve.

### Experiment 6 — Contamination and cross-context consistency check

**Question:** Do DeleGATE’s candidate agents show recall-like behavior on diagnostic tasks?

**Design:** For a subset of diagnostics, run each agent twice in isolated sessions at temperature > 0 (or with paraphrased prompts). Measure solution diversity. Flag near-identical solutions as potential recall. Cross-check against external-repo performance.

**What it measures:** A behavioral signature of memorization.
**What it does not measure:** Whether the recalled solution is correct or the result of genuine reasoning that converges on the same answer.
**Evidence produced:** A contamination-risk flag per agent × task cell.
**Repeatability:** High.
**Cost/complexity:** Low (2× diagnostic cost).
**Limitations:** Diversity is a noisy signal; deterministic tasks may legitimately produce identical solutions. Use as a flag, not a verdict.

### Experiment 7 — Silent-regression estimation

**Question:** What is the probability that an accepted patch from each configuration silently breaks a previously passing test?

**Design:** For each configuration, run n ≥ 10 tasks with 3–5 repeated runs. Apply the full PASS_TO_PASS suite. Classify accepted patches as fixes, no-ops, or silent regressions. Report probabilities with cluster-bootstrap intervals resampling tasks.

**What it measures:** Deployment risk of accepting an agent’s patch without full-suite verification.
**What it does not measure:** Regressions outside the test suite (runtime behavior, performance, security).
**Evidence produced:** Regression-risk estimates per configuration; justification for verification policy (full suite vs. targeted tests).
**Repeatability:** High.
**Cost/complexity:** Moderate–high (full suite execution per run).
**Limitations:** Test suite coverage bounds what can be detected; a “silent regression” relative to a weak suite may be invisible.

**Explicitly labelled as requiring experiment [X]:** Experiments 4 and 5 are the load-bearing tests of whether automated selection provides enough value to justify its complexity. Until they are run, DeleGATE should not default to automated selection.


## 14. Open Questions Requiring Direct Validation

The following questions cannot be answered from the public literature with adequate confidence. They require DeleGATE-local evidence or, in some cases, controlled studies that no public source has conducted.

1. **What is the minimal diagnostic battery that predicts real-task performance in DeleGATE’s deployment distribution?** Public benchmarks predict benchmark performance; their correlation with DeleGATE’s real tasks is unknown. [X]

2. **How quickly does evidence go stale?** No public study estimates the half-life of a coding-agent capability observation under realistic model-update cadence. DeleGATE must measure its own staleness curve. [X]

3. **Does SubQ Snap’s calibration transfer to code-review and test-classification decisions?** Vendor Decision Index results are not a calibration guarantee on DeleGATE’s distribution. A local calibration study (reliability diagram, expected calibration error) is required before probabilistic thresholds are trusted. [X]

4. **What is the cost of a false routing decision relative to the cost of a diagnostic observation?** If the downside of routing to a suboptimal agent is small (cheap retry), exploration is cheap and automation is less valuable. If the downside is large (irreversible change, security exposure), the optimal policy is conservative regardless of evidence strength. This is a DeleGATE-specific cost model. [X]

5. **Can independent-information multi-agent review outperform a single strong judge without the sycophancy failure mode?** The HCCA negative result (100% sycophantic confirmation in a Worker → Verifier → Director pilot) suggests that structural complexity alone does not help. The design space of *information restriction* protocols is underexplored. [X]

6. **What is the right unit of analysis for routing: task category, repository, file type, or change type?** Public benchmarks stratify by task category; DeleGATE’s routing may need finer or coarser strata. This is an empirical question about where capability variance lives. [X]

7. **Do effort levels have monotonic value within a model, or are there interaction effects with task difficulty?** The SWE-bench sensitivity to thinking budget suggests non-monotonic or at least non-uniform effects. A controlled effort × difficulty study is needed. [X]

8. **How should DeleGATE handle a configuration that is best on quality but worst on latency for interactive tasks?** The cost-quality trade-off is multi-objective and user-dependent. A single scalar objective will misroute for some users. [H] — preference elicitation may be required.


## 15. Sources and References

Sources are grouped by evidential role. Access date for all URLs: 2026-12-07.

### Primary research: benchmark validity, contamination, and evaluation methodology

1. “The SWE-Bench Illusion: When State-of-the-Art LLMs Remember Instead of Reason.” ACM, 2026. https://dl.acm.org/doi/10.1145/3786583.3786882 — Evidence of instance-specific and repository-bias memorization; up to 47 pp performance drop on external repos. [E]

2. “Cross-Context Verification: Hierarchical Detection of Benchmark Contamination through Session-Isolated Analysis.” arXiv:2603.21454, 2026. https://arxiv.org/html/2603.21454v1 — Binary contamination pattern; 33% of prior contamination labels false positives; sycophancy negative result in multi-stage verification. [E]

3. “SWE-ABS: Adversarial Benchmark Strengthening Exposes Inflated Success Rates on Test-based Benchmark.” ICML 2026. https://icml.cc/virtual/2026/poster/62669 — 19.78% of previously passing patches rejected; top score 78.80% → 62.20%. [E]

4. “Coding Agents Have Converged: Why the SWE-bench Leaderboard Can No Longer Order Its Top Entries, and What to Measure Instead.” arXiv:2609.17394. https://export.arxiv.org/pdf/2609.17394 — 29/29 adjacent top-30 pairs not separable by McNemar at α=0.05; scaffold variance up to 29.8 pp. [E]

5. “Silent Regressions: The Verification Gap in Coding Agents.” NeurIPS 2026. https://neurips.cc/virtual/2026/loc/atlanta/171452 — 40% breakage probability for some runs; targeted FAIL_TO_PASS tests reduce regression rate from 18.8% to 4.8%. [E]

6. “SWE-Bench Verified leaderboard and harness documentation.” (Official benchmark; accessed via the SWE-bench ecosystem.) — Referenced through the above audits rather than directly, because the benchmark’s own reporting is the object of critique.

7. “LiveCodeBench: Holistic and Contamination Free Evaluation of Large Language Models for Code.” ICLR 2025. https://proceedings.iclr.cc/paper_files/paper/2025/hash/94074dd5a072d28ff75a76dabed43767-Abstract-Conference.html — Time-segmented evaluation as contamination control; 600+ problems collected over time. [E]

8. “Terminal-Bench: Benchmarking Agents on Hard, Realistic Tasks in Command Line Interfaces.” ICLR 2026. https://proceedings.iclr.cc/paper_files/paper/2026/hash/444a3737adaee10d86ad2ef5f74468e6-Abstract-Conference.html — 89 hard terminal tasks; deterministic pytest post-conditions; frontier <65%. [E]

9. “Confucius Code Agent: Scalable Agent Scaffolding for Real-World Codebases.” arXiv:2512.10398v3, 2025. https://arxiv.org/html/2512.10398v3 — Scaffold effects: CCA 74.6% vs. mini-SWE-Agent 70.6% with a stronger backbone model; SWE-bench sensitivity to thinking budget. [E]

10. “VIBEPASS: Can Vibe Coders Really Pass the Vibe Check?” arXiv:2603.15921, 2026. — Fault-targeted program repair; fault-target reasoning deficit across frontier models. [E]

### LLM-as-a-judge bias and adjudication

11. Frank Chen. “Your LLM Judge Has Opinions. They’re Not About Quality.” Respan, April 2026 (updated October 2026). https://www.respan.ai/blog/llm-judge-systematic-errors — Documents self-preference, verbosity, authority, agreeableness, and stable position bias; true-negative rates below 25%. [E for bias documentation; independent analysis, not peer-reviewed]

12. “Bias in the Loop: Auditing LLM-as-a-Judge for Software Engineering.” arXiv:2604.16790, 2026. https://bytez.com/docs/arxiv/2604.16790/paper — Code-specific bias magnitudes across CodeGen and CodeRepair tasks; verbosity and sentiment effects. [E]

13. “Large language models as judges: recent advances in LLM-based evaluation, critique, preference modeling, and feedback.” Springer. https://link.springer.com — Survey documenting systematic biases and mitigations. [E]

14. “Multilingual Code Evaluation with LLM-as-a-Judge.” ACM, 2026. https://dl.acm.org — Krippendorff’s α often below 0.5 for open-ended code criteria; rubric-aligned guidance as a stabilizing scaffold. [E]

15. “Guidelines for empirical studies in software engineering involving large language models.” arXiv, 2026. https://arxiv.org — Krippendorff thresholds (α ≥ 0.8 reliable; 0.667 ≤ α < 0.80 tentative); high inter-model agreement can reflect shared bias rather than validity. [E]

16. Kenton et al. “On the surprising effectiveness of multi-agent debate.” NeurIPS 2024. https://arxiv.org/pdf/2407.04622 — Debate helps most when the judge cannot see the source. [E]

### Routing, decision models, and selection

17. “RouteLLM: Learning to Route LLMs with Preference Data.” arXiv:2406.18665 (v4, Feb 2025). https://arxiv.org/abs/2406.18665 — Cost reduction >2× in some cases; transfer across model swaps. [E]

18. “Introducing SubQ Snap: A Long-Context Decision Model for Enterprise Agents.” SubQ, October 2026. https://subq.ai/introducing-subq-snap — 384K context; ~1s for 100K tokens; Decision Index 67.6 vs. 61.6 (vendor claim). [Vendor documentation; specs verifiable, performance claims not independently verified]

19. “SubQ Snap 1.2 — API, Pricing & Playground.” Vercel AI Gateway, December 2026. https://vercel.com/ai-gateway/models/subquadratic/subq-snap-1.2 — $0.04/M input; typed decision API; ZDR/no-training flags. [Vendor/gateway documentation]

20. “TRACE-Router: Task-Consistent and Adaptive Online Routing for Agentic AI.” arXiv, 2026. https://arxiv.org — Cold-start contextual UCB requires uninformed exploration. [E for mechanism]

21. “LLM-PriorCB: Textual Contextual Bandits with LLM-Induced Priors.” ICML 2026. https://icml.cc — Separating semantic prior construction from online learning for cold-start bandits. [E for mechanism]

### Capability registry and provenance schemas

22. “Visible-Agent-Loop-Protocol — Installation Control Plane.” GitHub, 2026. https://github.com — Observation schema with `source_kind`, `evidence_refs`, `expires_at`, `staleness state`, and explicit missing-capability states. [Reference architecture; not peer-reviewed]

23. “Capability Cost Registry — Design Spec (MOVE-2).” GitHub, December 2026. https://github.com — Evidence timestamps and risk annotations in capability records. [Reference architecture]

### Security and evaluation integrity

24. “Malice in Agentland: Down the Rabbit Hole of Backdoors in the AI Supply Chain.” ACM Conference on AI and Agentic Systems, 2026. https://dl.acm.org — LLM-as-a-judge defense for backdoor detection; TPR/FPR reporting. [E]

25. “redharness.” PyPI, 2026. https://pypi.org — Standardized adversarial robustness benchmark spanning jailbreak, prompt injection, and data leakage. [Tool documentation]

26. “Datasheet — CrossNode-Bench artifact.” Zenodo, November 2026. https://zenodo.org — Prompt-injection and exfiltration failure modes in tool-using agents. [Dataset documentation]

### Coding-agent tooling and frameworks

27. “ai-jury.” PyPI, June 2026. https://pypi.org — Cross-vendor multi-agent review jury with independent parallel review and chair synthesis. [Tool documentation]

28. “LLMOrchestrator.” GitHub, October 2026. https://github.com/erickramer42/LLMOrchestrator — Adversarial reviewer/domain-expert debate with deterministic verdict derivation. [Tool documentation]

29. “Terminal-Bench core 0.1.1.” https://github.com/laude-institute/terminal-bench — Docker environments, human-verified solutions, pytest assertions, no partial credit. [Official benchmark repository]

30. “Aider coding benchmark / leaderboard.” (Referenced via benchmark-comparison sources.) — Edit-format compliance as a precondition diagnostic. [Official benchmark]


### Statement on evidence classification

Claims marked **[E]** in this report are supported by peer-reviewed or systematically replicated evidence, with the limitations stated in §2.2 and in the relevant sections. Claims marked **[H]** are reasonable hypotheses consistent with the evidence but not directly tested in DeleGATE’s setting. Claims marked **[X]** are ideas requiring direct experiment. Vendor claims (SubQ performance figures, RouteLLM’s reported cost savings) are labelled as such and should not be treated as independent measurements. No benchmark was run, and no paid service was used, in the preparation of this report.

---

**End of report.**
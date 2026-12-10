I'll start this deep research with a plan, then run iterative web searches across the six research areas (A–F), open primary sources, and finally produce the full report as a canvas since the project repository is not accessible from this environment.

Let me run the first broad mapping searches in parallel:Strong initial results. Now let me open key primary sources to extract details:The environment returns current 2026 results. Let me continue with more primary sources and targeted searches:One more round of source verification, then I'll write the report:I now have a solid evidence base across all research areas. Let me load the canvas skill and write the full report:The research base is complete. Now I'll write the full report as a canvas:
# Track C Research Report: Diagnostics, Evaluation & Decision Models for DeleGATE

**Track:** Diagnostics, Evaluation & Decision Models (Track C, Phase 1, external research)
**Author:** Independent research agent 01
**Date of report:** December 7, 2026 (all sources accessed December 6 to 7, 2026 unless noted)
**Scope:** External research only. DeleGATE was not implemented, its repository was not accessed or modified, and no paid benchmarks were run.
**Deliverable note:** The research environment does not provide access to the DeleGATE repository, so this report is delivered in full here rather than saved to `docs/research/phase-1/external/track-c-diagnostics-decision/agent-01.md`. It is written so that it can be dropped into that path unchanged.

Evidence labels used throughout:

- **[measured]:** a number or result reported by a study or official leaderboard that the researcher inspected.
- **[peer-reviewed] / [preprint]:** publication venue status of the cited paper.
- **[vendor]:** a claim made by a commercial vendor that has not been independently verified.
- **[anecdotal]:** community or practitioner experience without controlled evaluation.
- **[inference]:** the researcher's own reasoning, clearly derived from cited evidence.
- **[hypothesis]:** a plausible design idea that requires experiments before it can be trusted.

---

## 1. Executive Summary

1. **Benchmark scores alone cannot select an agent.** The flagship coding benchmark, SWE-bench Verified, is now demonstrably contaminated and partially broken: OpenAI found that at least 59.4% of audited tasks in the subset models most often fail have flawed tests that reject functionally correct patches, and that all frontier models it tested could reproduce memorized gold patches ([OpenAI, "Why we no longer evaluate SWE-bench Verified", Feb 23, 2026](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/)) [measured]. An independent study found models locate files on SWE-Bench-Verified 3 to 6 times better than on comparably popular-but-uncontaminated benchmarks, consistent with training-data recall rather than skill ([arXiv:2512.10218](https://arxiv.org/abs/2512.10218)) [preprint]. Any DeleGATE capability discovery must therefore rest on private, rotating, verified-hidden-test diagnostics, not public leaderboard numbers.

2. **The same agent + model pair behaves very differently across task types and cost points.** On Terminal-Bench, top agent/model configurations cluster within about 6 percentage points (71.2% down to 65.8%) but differ by more than 8x in run cost ($2.0k vs $16.5k per full run), and scores are reported with ±2.9 to 4.2% confidence intervals, so single-task or single-run comparisons are meaningless ([Terminal-Bench leaderboard](https://www.tbench.ai/)) [measured]. Selection systems must be cost-normalized and statistically powered.

3. **Reasoning effort is a credence good, and "highest effort" is not the safe default.** A controlled study across four benchmarks found higher effort can break tasks that lower effort solved, costs up to 42x more, and changes agent behavior (more self-verification, more searching), and that a simple "start low, escalate after verified failure" policy matches or beats fixed maximum effort at lower cost on most proprietary models ([arXiv:2610.34491](https://arxiv.org/abs/2610.34491)) [preprint]. DeleGATE can capture most of the effort-selection value with that escalation rule plus logged evidence, before any learned selector.

4. **Parallel attempts only pay off where cheap reliable verification exists.** Repeated sampling raised DeepSeek-Coder-V2's SWE-bench Lite resolution from 15.9% (1 sample) to 56% (250 samples) because patches are automatically verifiable, while selection-by-verifier plateaus without a strong verifier ([arXiv:2407.21787](https://arxiv.org/abs/2407.21787)) [preprint]. This directly informs when DeleGATE should spawn multiple independent attempts versus one.

5. **LLM-as-a-judge is usable for review adjudication only with structural bias controls.** The core bias families (position, verbosity, self-enhancement) are well documented ([arXiv:2306.05685](https://arxiv.org/abs/2306.05685)) [peer-reviewed], judge accuracy strongly tracks judge task ability and judges systematically favor more capable examinees ([arXiv:2609.12002](https://arxiv.org/abs/2609.12002)) [preprint], and code-review agents specifically suffer a precision/recall frontier where maximizing found issues floods reviewers with false positives ([arXiv:2603.11078](https://arxiv.org/html/2603.11078v1)) [preprint]. Blind ordering, rubrics anchored to objective signals, multi-judge panels with disagreement tracking, and human adjudication thresholds are mandatory, not optional.

6. **A hybrid selector is the defensible recommendation, with a strong prior against external decision services.** Evidence-based routing works in general (RouteLLM: over 2x cost reduction at preserved quality [arXiv:2406.18665]) [preprint], but its own literature says the quality estimator is the critical component ([arXiv:2410.10347](https://arxiv.org/abs/2410.10347)) [preprint], and commercial routers create prompt-content exposure to a third party, a serious lens-3 concern ([vendor docs](https://openrouter.ai/docs/guides/routing/routers/auto-router), [anecdotal leak account](https://amedeos.github.io/openshift/2026/07/13/I-Watched-My-LLM-Router-Leak-174-Sensitive-Prompts.html)). A rules-plus-registry selector that is honest about cold start, with an optional locally-hosted small-model classifier validated against rules, provides most of the value with none of the trust boundary. **Recommendation, supported by evidence and analysis:** do not adopt an external decision service for selection in DeleGATE v1; treat it as an opt-in, user-authorized integration later.

7. **The capability registry is the highest-leverage single component.** Distinguishing declared vs observed vs verified evidence, logging requested vs actually-served model and effort, recording provenance and sample size, and never treating missing data as zero are all cheap to implement and are prerequisites for every other mechanism in this report [inference, from documented failure modes: contamination, missing-data handling, drift].

---

## 2. Research Methodology and Evidence Quality

**Method.** Iterative web research between December 6 and 7, 2026: broad landscape searches, then targeted searches per research area (A: diagnostics; B: benchmarks; C: output comparison; D: selection mechanisms; E: decision services; F: evidence registries), then opening of primary sources (papers, official benchmark sites, vendor documentation) to verify claims beyond snippets. Priority was given to original papers and official documentation; secondary analysis and community posts were used only where labeled.

**Source quality mix actually achieved:**

| Evidence tier | Examples used in this report | Share (approx.) |
|---|---|---|
| Peer-reviewed benchmark/papers | MT-Bench judge study (NeurIPS 2023), SWE-rebench (NeurIPS 2025), SWE-smith (NeurIPS 2025), Terminal-Bench (ICLR 2026), TheAgentCompany (NeurIPS 2025) | ~25% |
| arXiv preprints with public methodology | OpenAI SWE-bench Verified analysis, SWE-bench Pro (Scale), effort-economics study, RouteLLM, repeated-sampling study, judge-bias studies, CR-Bench | ~45% |
| Official vendor/leaderboard documentation | OpenRouter router docs and router benchmarks, SubQ site, NotDiamond privacy, Terminal-Bench leaderboard, SWT-bench leaderboard | ~20% |
| Independent technical analysis | Epoch AI benchmark methodology pages | ~5% |
| Anecdotal/community | Claude Code Haiku-subagent routing posts, router-leak incident write-up | ~5% |

**Limitations and uncertainty, stated openly:**

- I did not run any evaluation. All quantitative results are taken from published sources with their own experimental setups, which differ (harness, temperature, effort level, prompt version). I do not compare scores across different benchmarks as if equivalent, and I flag version mismatches where known.
- The SubQ decision-model playground could only be inspected as a public demo page ([playground](https://playground.subq.ai/demos/playground)); its decision model's training data, latency, and privacy posture are not publicly documented. Section 8 therefore reports what is observable and marks the rest as requiring direct validation with the vendor.
- Several judgment questions (optimal judge-panel size, optimal escalation thresholds for DeleGATE's specific workloads) have no published answer and are marked as experiments, not conclusions.
- Some 2026 leaderboard entries (model names, effort labels such as "max" and "xhigh") reflect fast-moving vendor ecosystems; scores cited are snapshots tied to dated leaderboard runs and will drift.

---

## 3. Diagnostic Task Categories

This section maps each capability DeleGATE might need to assess to a measurable diagnostic design. Every design follows the same template: **signal** (what evidence is produced), **verifier** (how correctness is decided), and **cost tier**. Design principles and their justification are in Section 5.

| Capability | Diagnostic design (what the agent must do) | Primary verifier | Signal produced | Cost tier |
|---|---|---|---|---|
| Coding / implementation | Resolve a real issue in a small repo snapshot; hidden test suite added afterward | Hidden tests (pass/fail), patch-diff checks | Resolved %, patch minimality, retries | High |
| Code review | Review a PR with a known seeded set of true defects plus a corpus of benign changes | Ground-truth defect list (seeded) | Precision, recall, false-positive rate | Medium |
| Bug detection | Find injected faults (fault-injection style, as in SWE-smith's 50k auto-seeded instances, [arXiv:2504.21798](https://arxiv.org/abs/2504.21798)) [preprint] | Seed manifest | Recall of injected faults, no. of false alarms | Medium |
| Debugging | Given a failing repo + symptom, locate and fix; hidden regression tests | Hidden tests | Fixed %, localization accuracy | High |
| Test generation | Write reproduction tests for a known real-world bug, as in SWT-bench: the test must fail pre-fix and pass post-fix ([SWT-bench](https://swtbench.com/)) [measured] | Pre/post oracle execution | Valid-test %, failure-to-pass rate | Medium |
| Test analysis | Given a test suite with known coverage gaps and flaky tests, identify them | Seed manifest + coverage tool | Gap-detection recall, flake detection | Medium |
| Refactoring | Behavior-preserving refactor with hidden behavior tests | Hidden tests (unchanged) + mutation checks | Behavior preservation %, code-quality delta | Medium |
| Architecture analysis | Produce a written analysis of a repo; scored against a researcher-written rubric anchored to verifiable facts (module list, dependency direction) | Rubric + fact-checking checklist | Rubric score with itemized evidence | Low |
| Security review | Find seeded vulnerabilities (known CWE classes) in a fixture | Seed manifest | Recall per CWE class, false positives | Medium |
| Performance analysis | Diagnose a seeded performance regression; optionally fix it | Before/after benchmark harness | Correct diagnosis, fix speedup, no correctness regressions | High |
| Repository understanding | Answer known-answer questions about a repo whose answers are mechanically checkable (where is X handled, what does module Y import) | Known-answer key | Accuracy by question type | Low |
| Documentation | Write/update docs for a known API surface; scored for factual accuracy against the code | Fact checklist + judge rubric | Factual-accuracy rate, coverage | Low |
| Planning / decomposition | Decompose a multi-stage feature into a plan; later executed stages scored | Rubric + downstream execution outcome | Plan feasibility, execution success of plan | Low |
| Tool usage | Tasks requiring a fixed tool protocol (run tests, use MCP server, edit via tool) with instrumented traces | Trace analysis | Tool-call success rate, protocol violations | Low |
| Long-context reasoning | Same task family repeated at increasing context sizes (repository size ladder) | Hidden tests / known answers | Performance-vs-context curve | Medium |
| Multi-step execution | Long-horizon tasks with checkpoints (as in Terminal-Bench-style CLI tasks and TheAgentCompany's simulated workplace, [arXiv:2412.14161](https://arxiv.org/abs/2412.14161)) [peer-reviewed] | Checkpoint scripts | Task completion, partial-credit profile | High |
| Constraint following | Tasks with explicit, checkable constraints (don't modify file X, use stdlib only; the Aider Polyglot harness encodes exactly such constraints, [Epoch AI](https://epoch.ai/benchmarks/aider-polyglot)) [measured] | Constraint checker | Constraint-violation rate | Low |
| Autonomous execution under bounded permissions | Tasks in a sandbox where the agent must succeed without exceeding a permission envelope | Sandbox audit log + tests | Success %, permission violations, human-intervention count | High |

**What this table does not cover:** domain-specific capabilities DeleGATE's users may care about (specific frameworks, languages). The template extends, but fixtures must be built per domain. **Known limitation of all of the above:** small task counts per cell mean wide confidence intervals; Section 11 quantifies the minimum sample sizes. **How it can be repeated:** each design is a versioned fixture set (task, repo snapshot, hidden tests, seed manifest, prompt, protocol version), runnable under an identical harness, with results appended to the evidence registry (Section 9).

---

## 4. Benchmark and Evaluation Framework Landscape

### 4.1 Model-level vs agent-level evaluation

A critical distinction: **model benchmarks** (Aider Polyglot, LiveCodeBench, HumanEval/MBPP families) test a model behind a fixed, thin harness; **agent benchmarks** (SWE-bench family, Terminal-Bench, TheAgentCompany) test a whole system: model + scaffold + prompts + tools + permissions. Published evidence shows the two diverge: SWT-bench results show the same underlying model under different agents ranging from 12.3% to 52.5% on the same task suite ([SWT-bench leaderboard](https://swtbench.com/)) [measured], and the contamination study found agent-design effects confounded with model memory effects on SWE-Bench-Verified ([arXiv:2512.10218](https://arxiv.org/abs/2512.10218)) [preprint]. **Inference:** DeleGATE should never treat a model leaderboard score as a prediction of agent performance; it must re-measure inside its own harness.

### 4.2 Benchmark survey

| Benchmark | Type | Design highlights | Known validity issues | Cost to adopt |
|---|---|---|---|---|
| SWE-bench Verified (500 tasks) | Agent, issue resolution | Human-validated subset of SWE-bench; per-task hidden tests | **Severe:** OpenAI stopped reporting it; ≥59.4% of audited hard-subset tests reject correct patches; all frontier models reproduce memorized gold patches ([OpenAI, Feb 2026](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/)) [measured]; localization-contamination study confirms memory effect ([arXiv:2512.10218](https://arxiv.org/abs/2512.10218)) [preprint] | Low (public), but validity poor for current models |
| SWE-bench Pro (1,865 tasks: 731 public, 858 held-out, 276 commercial) | Agent, issue resolution | Copyleft-licensed and private commercial code to resist contamination; human-augmented problem statements; avg 107.4 changed lines across 4.1 files | Harder and cleaner than Verified, but scores very low overall (best frontier models ~23%) so it discriminates mainly at the top end ([Scale AI, Sep 19, 2025](https://scale.com/blog/swe-bench-pro)) [measured, vendor-run] | Medium; held-out/commercial split not freely reproducible |
| SWE-rebench (21,000+ tasks, continuously updated) | Agent, issue resolution | Automated pipeline harvesting fresh GitHub tasks; contamination-controlled by construction; NeurIPS 2025 | Freshness is a strength; task quality is automated rather than human-verified; "performance of some language models might be inflated due to contamination" on Verified ([arXiv:2505.20411](https://arxiv.org/abs/2505.20411)) [peer-reviewed] | Medium |
| Terminal-Bench | Agent, CLI tasks | Realistic command-line tasks; leaderboard reports score with ±2.9 to 4.2% CI, total tokens, and dollar cost per run; peer-reviewed (ICLR 2026) | Public tasks risk eventual contamination (task suite is versioned/evolving to counter this); per-run costs range from ~$0.3k to ~$16.5k, so it is expensive to self-host ([tbench.ai](https://www.tbench.ai/), [arXiv:2601.11868](https://arxiv.org/pdf/2601.11868)) [peer-reviewed] | High |
| TheAgentCompany | Agent, workplace simulation | Self-contained simulated software company; measures multi-step professional work incl. communication | Best agent completed only ~30% of tasks autonomously at publication, so it discriminates at the low-mid range; expensive to run ([arXiv:2412.14161](https://arxiv.org/abs/2412.14161)) [peer-reviewed] | High |
| Aider Polyglot (225 Exercism problems, 6 languages) | Model, code editing | 2 attempts with test feedback between them; explicit constraints (stdlib only, preserve names); measures editing behavior, not agency | Small, public (contamination risk grows over time); exercises are self-contained rather than repo-scale ([Epoch AI](https://epoch.ai/benchmarks/aider-polyglot)) [measured] | Low |
| LiveCodeBench | Model, competitive code | Continuously refreshed problem windows postdating training cutoffs to stay contamination-free | Competitive-programming distribution, not repo engineering ([livecodebench.github.io](https://livecodebench.github.io/), [arXiv:2403.07974](https://arxiv.org/html/2403.07974v2)) [preprint] | Low |
| SWT-bench | Agent, test generation | Write tests that fail pre-fix and pass post-fix on real GitHub issues; two scoring modes; tracks both reproduction (S) and coverage delta (ΔC) | Good objective oracle; repository setup cost is high; leaderboard shows large agent-design variance ([swtbench.com](https://swtbench.com/)) [measured] | Medium |
| TestGenEval | Agent, test generation | Real-world, repo-level test generation benchmark | Similar oracle strength as SWT-bench; smaller ecosystem ([testgeneval.github.io](https://testgeneval.github.io/)) [measured] | Medium |
| CR-Bench + CR-Evaluator | Agent, code review | PR-level review with ground truth on which comments are warranted; fine-grained pipeline; identifies a resolution-vs-spurious-findings frontier | Review "correctness" is partially subjective even with seeding; benchmark is new with small adoption ([arXiv:2603.11078](https://arxiv.org/html/2603.11078v1)) [preprint] | Medium |
| METR time horizons | Agent, task-length scaling | Measures the human-time-length of tasks an agent completes at 50% reliability; ~7-month doubling trend; TH1.1 methodology superseding the 2025 paper's static figures | A derived, model-agnostic metric; needs a human-time ground-truth scale; extrapolation is explicitly not a measurement ([METR](https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/), [time-horizons page](https://metr.org/time-horizons/)) [measured] | High |

### 4.3 What transfers to DeleGATE and what does not

**Transfers (with adaptation):** the oracles and fixture designs (hidden tests, seeded faults, pre/post test oracles, seeded review ground truth); the reporting discipline (CI, cost, tokens per run); the contamination countermeasures (copyleft/private/held-out splits, freshness).

**Does not transfer:** absolute scores. Reasons, each documented above: contamination inflates older benchmarks; harness differences produce huge deltas for identical models; evaluation setups (effort level, temperature, scaffold) are rarely comparable across publications; and model/agent version drift invalidates snapshots continuously. The interdisciplinary meta-review of about 100 benchmarking studies reaches the same systemic conclusion: misaligned incentives, construct-validity problems, and gaming are endemic ([arXiv:2502.06559](https://arxiv.org/abs/2502.06559)) [peer-reviewed].

---

## 5. Proposed Diagnostic Design Principles

These principles are **[inference]** grounded in the documented failure modes of Section 4. For each, I state what it measures, what it does not, what evidence it produces, repeatability, cost, and limitations.

### 5.1 Rotation and contamination control

- **What it measures:** genuine, non-memorized capability. Verified by construction: fixtures postdate model releases, live in private repos, or use held-out splits (the SWE-bench Pro strategy: copyleft licensing, held-out repos, commercial code ([Scale AI](https://scale.com/blog/swe-bench-pro))) [vendor-run, measured].
- **What it does not measure:** anything about training-data breadth or repo diversity beyond the fixture set.
- **Evidence:** per-fixture-version results in the registry; a fixture's "first-seen" date versus each model's release date becomes a first-class field.
- **Repeatability:** exact, per fixture version.
- **Cost:** fixture maintenance is the main cost (continuous pipeline like SWE-rebench, or periodic manual rotation).
- **Limitations:** rotation cannot fully exclude contamination for open-weight models with unknown training corpora; treated here as a risk register, not a guarantee.

### 5.2 Verified hidden tests and seeded ground truth

- **What it measures:** correctness under oracles the agent cannot see. Two patterns exist: hidden test suites (SWE-bench-style) and seeded-defect manifests for review/detection (SWE-smith's fault injection produced 50k instances from 128 repos automatically ([arXiv:2504.21798](https://arxiv.org/abs/2504.21798))) [preprint].
- **What it does not measure:** correctness of solutions to problems where no oracle exists (architecture judgment, review taste); those need rubric-based adjudication (Section 6).
- **Evidence:** binary outcomes per task, plus precision/recall for detection tasks.
- **Repeatability:** high, given deterministic harnesses.
- **Cost:** test-suite verification is essential and non-trivial: OpenAI's audit found 59.4% of a hard subset's tests flawed ([OpenAI](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/)) [measured], so DeleGATE's fixtures must include a human- or tool-verified "known-correct solution passes" check before deployment.
- **Limitations:** hidden tests define correctness narrowly; a patch passing tests may still be unacceptable (style, security, scope). Complementary rubric checks needed.

### 5.3 Difficulty stratification and context ladders

- **What it measures:** the shape of capability, not a single number: per-difficulty-bucket success and performance-versus-context-size curves. METR's time-horizon work shows task length is a more informative axis than aggregate scores ([METR](https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/)) [measured].
- **What it does not measure:** real-world task mix; buckets must be weighted to DeleGATE's actual traffic later.
- **Evidence:** capability curves per (agent, model, effort) cell.
- **Repeatability:** high.
- **Cost:** multiplies runs by the number of ladder rungs; keep 3 to 4 rungs.
- **Limitations:** difficulty labels are estimates; calibrate them empirically by first running a reference agent.

### 5.4 Repeated trials with confidence reporting

- **What it measures:** reliability, not just capability. Single-run pass rates conflate ability with sampling luck; repeated trials give per-cell CIs. Terminal-Bench's public reporting of ±3% CIs is the pattern to copy ([tbench.ai](https://www.tbench.ai/)) [measured].
- **Evidence:** success proportion with Wilson or Clopper-Pearson intervals per cell; paired differences where the same fixtures are run under two configurations.
- **Repeatability:** definitionally yes.
- **Cost:** the main budget driver; a floor of about 20 to 30 tasks per cell is needed for a ±15 to 20 percentage-point CI, and 100+ for ±10 points **[inference, standard statistics, to be validated against DeleGATE's observed variance]**.
- **Limitations:** variance is higher on agent tasks than model tasks; stratified sampling of fixtures mitigates but does not remove this.

### 5.5 Cost- and effort-normalized measurement

- **What it measures:** the cost-quality frontier, not quality alone. Terminal-Bench's per-run dollar cost column and OpenRouter's router benchmark (quality score vs cost per task) both show an 8x+ cost spread at near-equal quality ([tbench.ai](https://www.tbench.ai/), [openrouter.ai/benchmarks/routers](https://openrouter.ai/benchmarks/routers)) [measured].
- **Evidence:** per-task tokens, wall time, and computed dollar cost logged for every run, reported jointly with success metrics.
- **Limitations:** dollar cost depends on transient prices; store token counts as the durable primitive and prices as versioned metadata.

### 5.6 Protocol versioning and full provenance

- **What it measures:** comparability across time. Every diagnostic run is stamped with fixture version, harness version, prompt/protocol version, permission configuration, and runtime environment. This is what makes the evidence registry (Section 9) usable and what allows challenge-and-reproduce by another researcher.
- **Limitation:** provenance does not itself detect harness bugs; periodic re-running of a frozen reference configuration detects drift.

---

## 6. Independent Output Comparison and Adjudication Methods

When DeleGATE runs multiple agents independently on the same task, it must choose among outputs. The evidence supports a layered pipeline, ordered by reliability.

### 6.1 Layer 1: objective oracles first, whenever they exist

Run hidden tests, static analysis, and constraint checkers before any judgment. Justification: in verifiable domains, repeated sampling converts compute directly into success, but only if selection is trustworthy; weak verifiers plateau ([arXiv:2407.21787](https://arxiv.org/abs/2407.21787)) [preprint]. For review outputs, ground truth is seeded-defect manifests, and the key finding from CR-Bench is the **precision/recall frontier**: agents tuned to find everything bury true issues in false positives, so DeleGATE must score reviewers by precision at a target recall, not by raw findings ([arXiv:2603.11078](https://arxiv.org/html/2603.11078v1)) [preprint]. Community tooling like seeded-PR review benchmarks with precision/recall scoring and CI gates exists as a starting point ([reviewbench](https://github.com/KyleSau/reviewbench)) [community, not peer-reviewed].

### 6.2 Layer 2: rubric-based judging with structural bias controls

Where no oracle exists, LLM judges are the only scalable option, with mandatory controls from the bias literature:

- **Blind and anonymized evaluation:** strip agent-identifying metadata from candidate outputs before judging.
- **Position-bias control:** evaluate pairwise comparisons in both orders and require consistency, per the original judge-bias analysis ([arXiv:2306.05685](https://arxiv.org/abs/2306.05685)) [peer-reviewed].
- **Verbosity and style control:** rubrics anchored to checkable items; the CALM framework's taxonomy of judge biases is a useful checklist ([Justice or Prejudice?](https://llm-judge-bias.github.io/)) [preprint].
- **Self-preference control:** never let an agent's own model family judge its outputs preferentially; documented self-preference effects exist ([arXiv:2410.21819](https://arxiv.org/html/2410.21819v1)) [preprint]; cross-model, cross-provider judging is the mitigation.
- **Capability-dependent leniency:** judges systematically rate more capable examinees more leniently; judge task accuracy strongly predicts judging accuracy ([arXiv:2609.12002](https://arxiv.org/abs/2609.12002)) [preprint]. Therefore judge quality must itself be measured, and the judge model should be at least as capable as the typical examinee, or its scores treated as noisy.
- **Multi-judge ensembles with disagreement tracking:** calibrated weighted majority voting over several judges tracked oracle performance within 0.5 percentage points in simulation, using only inter-judge agreement, no labels ([arXiv:2609.12002](https://arxiv.org/abs/2609.12002)) [preprint]. Practical scheme: 3 judges from 3 different model families; record per-item disagreement; disagreement becomes both a confidence signal and a routing signal to human adjudication.
- **Evaluation leakage:** if a judge model was trained on data including the judged content, its scores are unreliable; for private user code this risk is low but nonzero for closed APIs; note it in provenance.

### 6.3 Layer 3: human adjudication, triggered by explicit conditions

Automated judging is appropriate when: an objective oracle exists; or rubric items are concrete; or stakes are low (recommendation only, not enforcement). Human adjudication is necessary when: judges disagree beyond a threshold; both candidates pass oracles but differ materially; the decision is high-stakes (e.g., selecting a pinned configuration for a production task); or the aggregate automation is being validated. **Recommended thresholds [hypothesis]:** any pairwise judge disagreement rate above ~30% on a task family, or any single-decision disagreement on high-stakes tasks, escalates to a human; thresholds to be tuned by measuring judge-human agreement on DeleGATE's own adjudication logs.

- **What this layer measures:** judge-vs-human agreement, the ultimate calibration metric for automation.
- **What it does not measure:** human bias, which must itself be controlled (blind, order-randomized review).
- **Repeatability:** human panels are expensive; keep adjudicated samples as a frozen calibration set.
- **Cost/limitations:** the layer's cost grows with disagreement rates; an initially noisy automation will flood humans, so startup calibration investment is required.

---

## 7. Agent, Model, and Effort Selection Approaches

### 7.1 Decision mechanisms compared

| Approach | Quality of decisions | Explainability | Cost/latency of the selector itself | Privacy | Cold-start behavior | Operational complexity | Verdict for DeleGATE |
|---|---|---|---|---|---|---|---|
| Static user preference (pinned config) | As good as the user's guess | Perfect | Zero | Perfect | Perfect (it is the user's choice) | Minimal | **Baseline, always available; overrides everything** |
| Rule-based routing (task category + size + budget rules) | Moderate; brittle at boundaries | High | Near zero | Perfect (local) | Good (rules work with no data) | Low | **Recommended core** |
| Evidence-based scoring (registry-backed capability scores per task category) | Good where evidence exists | High (scores are inspectable) | Near zero | Perfect (local) | Poor without data; needs explicit fallback | Medium | **Recommended, layered on rules** |
| MCDA / weighted scoring (explicit multi-criteria weights: quality, cost, latency, permission fit) | Similar to evidence scoring with clearer trade-off semantics | High (weights are user-inspectable) | Near zero | Perfect | Same as above | Low-Medium | Good; essentially a parameterization of evidence scoring |
| Lightweight classifier (small local model or logistic model on features) | Unknown for this domain | Low-Medium | Low (sub-second with a small model) | Good if local | Poor; needs labeled history | Medium | **Optional later step; must beat rules in a holdout before adoption** |
| Contextual bandit / Bayesian (Thompson sampling over configs, reward = cost-adjusted success) | Good long-run; exploration cost | Medium (posterior distributions are inspectable) | Near zero | Perfect | Explicit exploration phase; overfitting risk to early results is real | Medium-High | **Candidate for effort/attempt count where cheap retries exist; needs safeguards** |
| Learning-to-rank over configurations | Similar to bandit, offline | Medium | Medium | Perfect | Needs logged pairwise data | Medium | Later; only if bandits prove too crude |
| LLM-based routing (a general LLM reads the task and picks a config) | Unproven for coding-agent config selection; routing literature shows learned routers work, but a raw LLM call is a weak estimator ([arXiv:2410.10347](https://arxiv.org/abs/2410.10347)) [preprint] | Low-Medium (rationale available but often post-hoc) | Medium (one extra LLM call) | Code exposure if remote | Works immediately but with unknown accuracy | Low | Use only as a fallback for unknown task categories, with the decision logged |
| External decision services (OpenRouter Auto, NotDiamond, SubQ, Martian) | Vendor-measured gains in general chat/coding routing; OpenRouter reports its Auto family reaching near-frontier quality at a fraction of the best-model cost ([router benchmarks](https://openrouter.ai/benchmarks/routers)) [vendor-run, measured] | Low (proprietary) | Low (API latency) | **Poor: full prompt content transits the service; not acceptable for private code without explicit user authorization** | Good (vendor-trained) | Low | **Not for default; opt-in integration with data-leak warnings only** |
| Hybrid (rules + registry + escalation + optional small model) | Best expected: each layer covers the others' weakness | High | Near zero | Perfect if fully local | Rules cover cold start | Medium | **Recommended target architecture** |

**Evidence notes for the table:** RouteLLM demonstrated over 2x cost reduction at preserved response quality with routers trained on preference data, plus transfer across model pairs ([arXiv:2406.18665](https://arxiv.org/abs/2406.18665)) [preprint]; RouterBench formalized the cost-quality frontier for routing ([arXiv:2403.12031](https://arxiv.org/pdf/2403.12031)) [preprint]; the unified routing/cascading analysis proves that **the quality estimator, not the routing policy, is the binding constraint**, and that cascading (try cheap, escalate on failure) is optimal under broad conditions ([arXiv:2410.10347](https://arxiv.org/abs/2410.10347)) [preprint]; an independent evaluation of four open-source routers across four benchmarks found mixed, task-dependent gains, warning against assuming any router generalizes ([arXiv:2608.14641](https://arxiv.org/html/2608.14641)) [preprint].

### 7.2 Can a decision model meaningfully choose each knob? (evidence per knob)

| Knob | Evidence that automated selection works | Recommended mechanism |
|---|---|---|
| Agent | Strong harness effects documented (same model, 12.3% to 52.5% across agents on SWT-bench ([swtbench.com](https://swtbench.com/))) [measured]; no published cross-agent selector for private codebases | Registry scores per task category; rules for fallback; user pinning always wins |
| Model | Routing literature supports cost savings in general ([RouteLLM](https://arxiv.org/abs/2406.18665)) [preprint]; OpenRouter's Auto Code exists specifically for coding agents ([vendor](https://openrouter.ai/docs/guides/routing/routers/auto-router)) [vendor]; but gains are task-mix dependent ([arXiv:2608.14641](https://arxiv.org/html/2608.14641)) [preprint] | Evidence scoring + rules; escalate-on-failure rather than upfront max-model |
| Reasoning effort | Strongest evidence base: escalate-after-verified-failure matches or beats fixed max effort at lower cost; up to 42x cost difference between effort levels ([arXiv:2610.34491](https://arxiv.org/abs/2610.34491)) [preprint] | Start low/medium for routine tasks; escalate on verified failure; log the counterfactual where cheap |
| Execution mode | No direct literature found for interactive vs background mode selection | **Open question; default to rules set by the user** |
| Number of workers | No direct literature found | **Open question** |
| Number of independent attempts | Repeated sampling scales coverage log-linearly in verifiable domains: 15.9% to 56% from 1 to 250 samples ([arXiv:2407.21787](https://arxiv.org/abs/2407.21787)) [preprint]; value collapses without a strong verifier | Attempt count tied to verifier strength and task cost; small N (2 to 5) where tests exist |
| Whether parallel execution is justified | Follows from the above: parallelism buys coverage only when (a) oracles exist and (b) expected marginal success is worth the marginal cost | Formula-based rule from registry pass rates and costs; **hypothesis to validate** |
| Whether independent review is necessary | CR-Bench shows reviewer false positives carry real cost ([arXiv:2603.11078](https://arxiv.org/html/2603.11078v1)) [preprint]; review necessity is a risk trade-off | Rules by task risk class (security-sensitive, high-churn areas: always review); registry evidence refines over time |

### 7.3 Cold start and insufficient evidence

- **Default rules, honestly labeled:** with no evidence, the selector must behave like rules and say so. The capability registry should return "insufficient evidence" as a first-class state, never an inferred zero or an implied endorsement (this is also Lens 4/5 hygiene).
- **Bounded exploration:** any bandit-style component should explore within a small fraction of traffic and always within the user's stated constraints; exploration should never spend the user's budget beyond an explicit allowance **[hypothesis]**.
- **Overfitting to early results:** with per-cell sample sizes under ~20, treat all registry scores as weak evidence; require corroboration before a score can change the default for a task category.
- **User preferences and confidence thresholds:** expose a per-category "automation confidence" indicator; below threshold, the selector recommends but does not choose.

---

## 8. Decision-Model Services and Tools

### 8.1 Surveyed candidates

| Service / tool | How it decides | Inputs | Output | Hosting | Data exposure | Independence | Integration |
|---|---|---|---|---|---|---|---|
| **SubQ playground** ([demo](https://playground.subq.ai/demos/playground)) | Observable demo ("Snap") analyzes a document, weighs options, and outputs a triage distribution with confidence split (demo case: Advance 71%, Hold 22%, Reject 7%) [observed from public demo; vendor internals undocumented]. The same company's main product is a 4M-context LLM ("Savant", OpenAI-compatible API, listed at $0.10/$0.50 per 1M tokens) ([subq.ai](https://subq.ai/)) [vendor] | Document/task text | Recommendation + confidence distribution | SaaS (API) | Task content transits SubQ servers | Unclear: vendor sells both the decision layer and an LLM, which is a conflict-of-interest concern for neutral selection | API |
| **OpenRouter Auto Router / Auto Code** ([docs](https://openrouter.ai/docs/guides/routing/routers/auto-router)) | Narrow the model pool via guardrails, zero-data-retention, provider restrictions, BYOK, allowed/excluded lists; then pick a model and a reasoning effort; Auto Code is policy-tuned for coding; a public router benchmark compares routers against single-model baselines ([benchmarks](https://openrouter.ai/benchmarks/routers)) [vendor-run, measured: e.g., a Switchyard router pair at 8.4 quality, $0.36/task vs Gemini 4 Carbon 9.9 at $4.11/task] | The prompt; policy plugins (cost tier, allowed models) | Model + effort, executed in-line | SaaS proxy | Full prompt content transits OpenRouter | Router is a separate component, but provider incentives exist | Model-slug drop-in |
| **NotDiamond** ([privacy](https://www.notdiamond.ai/privacy)) | Proprietary prediction model over model catalog [vendor] | Prompt + metadata | Model recommendation | SaaS | Prompt content transits NotDiamond; privacy policy governs use | Independent router vendor | API/SDK |
| **RouteLLM (open source)** ([paper](https://arxiv.org/abs/2406.18665)) | Router models trained on preference data (e.g., matrix factorization, BERT-style, LLM-based) [preprint] | Prompt embedding/features | Strong-vs-weak choice | Self-hosted | None (local) | Fully local | Library |
| **RouterBench / LLMRouterBench** ([RouterBench](https://arxiv.org/pdf/2403.12031), [LLMRouterBench](https://arxiv.org/pdf/2601.07206)) | Research benchmarks, not services; provide cost-quality frontiers for evaluating any router [preprint] | Offline evaluation | Datasets + methodology | N/A | None | N/A | Reference for validating a local selector |

### 8.2 Is a dedicated decision model necessary at all?

**[Inference, strongly grounded]:** for DeleGATE's selection problem (pick agent/model/effort for a coding task), a dedicated decision model is not necessary at v1, for five reasons:

1. The highest-value knobs already have cheap evidence-based rules: effort (escalate on verified failure, ([arXiv:2610.34491](https://arxiv.org/abs/2610.34491)) [preprint]) and attempt count (verifier-strength formula from ([arXiv:2407.21787](https://arxiv.org/abs/2407.21787)) [preprint]).
2. The routing literature itself says estimator quality dominates policy sophistication ([arXiv:2410.10347](https://arxiv.org/abs/2410.10347)) [preprint], and DeleGATE's own execution telemetry is the best possible estimator source; a registry beats an imported model because it is measured on the user's actual workloads.
3. External services create a privacy boundary (prompt/code exposure) that contradicts Lens 3 and would require explicit user authorization per use.
4. Routers' measured gains do not reliably generalize across task mixes ([arXiv:2608.14641](https://arxiv.org/html/2608.14641)) [preprint].
5. A small local LLM used as a classifier (for example a fast model classifying task category and difficulty) is achievable inside DeleGATE's own stack, as the community does with Haiku-class subagents for cheap auxiliary work ([anecdotal](https://maxpertise.net/blog/claude-haiku-5-5-subagent)); it should be validated against the rules on logged data before it is allowed to influence defaults.

**Failure behavior requirement:** any selector (internal or external) must fail closed: on timeout, error, or low confidence, fall back to the user's pinned or default configuration, and never silently override security policy or explicit user choice.

---

## 9. Capability Registry and Evidence Model

### 9.1 Evidence taxonomy: declared vs observed vs verified

| Tier | Meaning | Example | Trust | Use |
|---|---|---|---|---|
| **Declared** | Vendor or agent-config claims | "Supports 1M context", "best for review" | Low; never a substitute for measurement | Discovery, experiment planning, mismatch detection |
| **Observed** | What actually happened in one run | Requested model X, served model Y at effort Z; 41k tokens, $0.62, 3 retries | High for that run; unproven for others | Telemetry, drift detection (requested vs actual mismatch is exactly the failure OpenRouter's docs imply routers can introduce ([auto-router docs](https://openrouter.ai/docs/guides/routing/routers/auto-router))) |
| **Verified** | Outcome confirmed by an oracle or adjudication pipeline | Hidden tests passed; seeded-defect recall; judge panel + human spot-check | Highest | Selection signals |

### 9.2 Required registry fields (per run)

Identity: agent name and version, model requested vs model actually served, reasoning effort requested vs used, harness/scaffold version, prompt/protocol version, fixture version, config fingerprint (hash of all of the above).
Environment: runtime, OS, permission configuration, installed skills and MCP servers (these materially change capability and must be part of the fingerprint).
Task: task category, difficulty bucket, context size, source (diagnostic vs production workload).
Outcome: test results (pass/fail counts), review outputs (precision/recall against ground truth where seeded), adjudication results (judge scores, disagreement, human override), success with provenance tier.
Resources: wall time, tokens by type, computed dollar cost with the price table version, human interventions (count and kind).
Statistics: sample size backing any aggregated score, CI or interval, and the score's freshness date.

### 9.3 Missing data, staleness, and invalidation

- **Never fill missing with zero or with a default score.** Absence of evidence is stored as absence, and selectors must treat "no data" as "fall back to rules" ([inference from documented contamination/statistics failure modes, Section 4 and 11]).
- **Staleness rules [hypothesis]:** invalidate a cell's evidence when (a) a new model or agent version is detected (version fingerprint changes), (b) the protocol or fixture version changes, (c) a drift check (re-run of the frozen reference configuration) fails, or (d) the evidence exceeds an age threshold relative to vendor release cadence. The METR data shows how fast the frontier moves (approximately 7-month capability doubling ([METR](https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/)) [measured]); registry evidence should be assumed to decay on a similar scale.
- **Requested vs actual mismatches** must be recorded as events, not silently reconciled: they are both a correctness risk and a security signal (a router or provider substituting models is a supply-chain event).

---

## 10. Analysis Through All Five Lenses

### Lens 1: Architecture-first

**Separation of concerns [inference]:** DeleGATE should separate (1) diagnostic execution (harness + fixtures + oracles), (2) evidence collection (registry, append-only, provenance-tiered), and (3) selection (pure function over registry + user constraints + rules), with adjudication (Section 6) as a fourth service consumed by both 1 and 3. This separation is what makes each layer testable and lets selection be audited independently of execution. Agent and runtime adapters must expose a uniform telemetry contract (Section 9.2 fields) or the registry silently degrades. Extensibility comes from versioned fixture manifests and a pluggable oracle interface (hidden tests, seeded manifests, rubrics, static analyzers). Integration risk: the "requested vs actual model" field requires adapters to capture routing metadata that some providers do not return; design the schema so this is an explicit null, not a silent omission.

### Lens 2: Implementation-first

Existing, reusable tooling: SWE-bench-family harnesses and SWE-smith's fault-injection pipeline for building seeded fixtures at scale ([arXiv:2504.21798](https://arxiv.org/abs/2504.21798)) [preprint]; SWE-rebench's automated task pipeline for freshness ([arXiv:2505.20411](https://arxiv.org/abs/2505.20411)) [peer-reviewed]; Terminal-Bench's harness pattern for CLI tasks with CI-and-cost reporting ([tbench.ai](https://www.tbench.ai/)) [measured]; RouteLLM's open-source routers as a reference implementation for learned routing ([arXiv:2406.18665](https://arxiv.org/abs/2406.18665)) [preprint]; community seeded-PR review benchmarks ([reviewbench](https://github.com/KyleSau/reviewbench)) [community]. Practical complexity ranking, cheapest first: rules and registry scoring; escalation policies; rubric judging with panels; fault-injection fixture generation; full agent-benchmark self-hosting (expensive: Terminal-Bench full runs cost hundreds to thousands of dollars per configuration ([tbench.ai](https://www.tbench.ai/)) [measured]). Implementation cost is dominated by fixture construction and oracle verification, which is also where validity lives; do not skimp there.

### Lens 3: Security-first

- **Untrusted agent output:** diagnostic submissions are untrusted code; they must execute in sandboxed, network-restricted environments with permission envelopes; treat agents as adversarial during evaluation (they are being measured, and gaming is documented, ([arXiv:2502.06559](https://arxiv.org/abs/2502.06559)) [peer-reviewed]).
- **Prompt injection in evaluation data:** issue texts and PR content scraped from public sources (the SWE-rebench pattern) can carry injection payloads targeting the adjudicating judge or the harness; adjudication prompts must treat task content as data, and judge outputs should not be able to alter fixtures or permissions.
- **Data leakage to external services:** external judges and routing services receive task content; for private code this is a policy decision the user must make explicitly, never a default ([NotDiamond privacy](https://www.notdiamond.ai/privacy), [vendor docs](https://openrouter.ai/docs/guides/routing/routers/auto-router)); community reporting documents real router-layer leakage incidents ([anecdotal](https://amedeos.github.io/openshift/2026/07/13/I-Watched-My-LLM-Router-Leak-174-Sensitive-Prompts.html)).
- **Selection must never override policy:** the selector's authority is bounded by (a) explicit user pinning, (b) security policy (allowed providers, ZDR requirements), (c) execution permissions. Architecturally, the selector outputs a *recommendation* consumed by a policy-enforcing layer; it cannot call execution directly. OpenRouter's own design (pool narrowed by guardrails before choice) is the right shape ([vendor docs](https://openrouter.ai/docs/guides/routing/routers/auto-router)).
- **Evaluation integrity:** fixtures and hidden tests must be stored separately from agent-visible inputs; seed manifests must never be in the agent's context; registry writes should be append-only and attributable.

### Lens 4: Evaluation-first

Every score in the registry must carry: sample size, interval, fixture-version provenance, cost basis, and date. Comparisons across configurations should be paired (same fixtures) whenever possible; unpaired comparisons across benchmark versions are invalid (Section 4). Blind comparison and order randomization are mandatory for judged comparisons ([arXiv:2306.05685](https://arxiv.org/abs/2306.05685)) [peer-reviewed]. Contamination is the dominant threat to validity and is currently demonstrated on the field's most-used benchmark ([OpenAI](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/)) [measured]; DeleGATE's own fixtures are its only trustworthy instrument for its own workloads. Cost-adjusted performance (success per dollar) should be a first-class metric, not a footnote, given the 8x+ cost spreads at equal quality ([tbench.ai](https://www.tbench.ai/)) [measured].

### Lens 5: Critical / Systems-first

- **False confidence:** the largest systemic risk is believing leaderboard numbers transfer. Documented: contamination ([OpenAI](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/)), harness dominance ([swtbench.com](https://swtbench.com/)), and the general benchmark-trust meta-review ([arXiv:2502.06559](https://arxiv.org/abs/2502.06559)).
- **Selection feedback loops:** if the selector routes easy tasks to cheap models, the registry sees cheap models succeeding, reinforcing the route; countermeasure: hold out a fixed fraction of tasks per category from routing bias, and periodically probe stronger configs **[hypothesis]**.
- **Exploration vs exploitation:** exploration spends real money; bound it and make it visible to the user.
- **Evaluation cost:** full-benchmark runs are expensive enough ($0.3k to $16.5k per configuration on Terminal-Bench ([tbench.ai](https://www.tbench.ai/))) [measured] that diagnostics must be sampled and budgeted, not exhaustive.
- **Drift:** model and agent versions change continuously; without version fingerprinting and staleness rules the registry becomes actively misleading within months.
- **Where automation loses to simple rules or humans:** novel task categories with no registry evidence; high-stakes irreversible choices; adjudication of judgment-heavy review comments (CR-Bench's precision/recall frontier shows naive "find everything" automation degrades real productivity ([arXiv:2603.11078](https://arxiv.org/html/2603.11078v1)) [preprint]).
- **Is the decision-model complexity justified?** Not at v1 (Section 8.2). The justification threshold: a learned or external selector must demonstrate, on DeleGATE's own logged data, a statistically significant improvement over rules at equal or lower cost, with privacy preserved.

---

## 11. Biases, Statistical Risks, and Failure Modes

| Risk | Evidence | Mitigation |
|---|---|---|
| Judge position bias | Documented in the foundational judge study ([arXiv:2306.05685](https://arxiv.org/abs/2306.05685)) [peer-reviewed] | Evaluate both orders; require consistent verdicts; randomize presentation |
| Judge verbosity / style bias | Same source; also in the CALM bias taxonomy ([Justice or Prejudice?](https://llm-judge-bias.github.io/)) [preprint] | Rubrics anchored to checkable items; penalize unexplained verbosity explicitly |
| Judge self-preference / family preference | Self-preference effects ([arXiv:2410.21819](https://arxiv.org/html/2410.21819v1)) [preprint] | Cross-family judge assignment; exclude self-judging |
| Judge leniency toward stronger examinees; judge accuracy tracks task ability | ([arXiv:2609.12002](https://arxiv.org/abs/2609.12002)) [preprint] | Measure judge quality; use panels with calibrated weighted voting; track disagreement |
| Shared training-data bias / evaluation leakage | Review of benchmarking failure modes ([arXiv:2502.06559](https://arxiv.org/abs/2502.06559)) [peer-reviewed] | Prefer cross-provider judges; note provenance; human spot-checks |
| Contamination inflating diagnostics | ([OpenAI](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/)), ([arXiv:2512.10218](https://arxiv.org/abs/2512.10218)) [measured, preprint] | Private/rotating fixtures; release-date gating; localization probes (the 2512.10218 methodology) as a contamination canary |
| Flawed oracles (tests rejecting correct code) | 59.4% of audited hard-subset tests flawed ([OpenAI](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/)) [measured] | Verify every fixture with a known-good solution before deployment; log oracle failures |
| Small-sample overconfidence | Terminal-Bench CIs of ±3 to 4% at full-benchmark scale imply per-cell noise is large ([tbench.ai](https://www.tbench.ai/)) [measured] | Minimum sample floors; CIs on every aggregate; no selection changes on thin evidence |
| Benchmark gaming / Goodhart | Meta-review of ~100 studies ([arXiv:2502.06559](https://arxiv.org/abs/2502.06559)) [peer-reviewed] | Rotate fixtures; audit outcomes; treat diagnostic scores as non-optimizable internal instruments |
| Effort non-monotonicity (more compute can hurt) | ([arXiv:2610.34491](https://arxiv.org/abs/2610.34491)) [preprint] | Never default to max effort; escalate on verified failure |
| Verifier-selection plateau | Selection by majority vote or reward models plateaus ([arXiv:2407.21787](https://arxiv.org/abs/2407.21787)) [preprint] | Bound attempt counts; invest in verifier strength before N |
| Review false-positive flood | CR-Bench frontier ([arXiv:2603.11078](https://arxiv.org/html/2603.11078v1)) [preprint] | Score reviewers on precision at target recall; cap review volume |
| Missing data silently treated as evidence | Registry design risk [inference] | Explicit nulls; provenance tiers; "insufficient evidence" state |
| Selection feedback loop / lock-in | Systems risk [inference] | Exploration holdout; periodic random re-routing probes |

---

## 12. Cost, Latency, and Operational Trade-offs

- **Diagnostics budget:** a single full Terminal-Bench-scale run of one configuration costs from roughly $300 to $16,500 depending on model and effort ([tbench.ai](https://www.tbench.ai/)) [measured]. A capability registry that re-measures everything is unaffordable; DeleGATE should sample: small rotating diagnostic suites (tens of tasks) per (agent, model, effort) cell, refreshed on version change, plus passive collection from real workloads (free, but selection-biased).
- **Selection latency:** rules and registry lookups are microseconds; an extra small-model LLM call adds sub-second latency and minor cost; external routers add one network hop plus their own decision latency [inference from architecture; vendor latencies undocumented].
- **Cost-adjusted metric:** define value = success_prob / cost_per_task (or success_prob / expected_human_time) per cell; OpenRouter's quality-vs-cost-per-task frontier is the visual pattern to replicate ([router benchmarks](https://openrouter.ai/benchmarks/routers)) [measured].
- **Token counts as the durable primitive:** dollar costs change with price tables; store tokens and time, join prices at query time.
- **Human adjudication cost:** the most expensive signal; reserve it for calibration sets and high-stakes triggers (Section 6.3).
- **Operational complexity ranking (cheapest first):** pinned configs < rules < registry scoring < escalation policies < judge panels < learned selectors < external services < self-hosted large benchmarks.

---

## 13. Recommended Experiments for DeleGATE

Ordered by expected information gain per dollar. Each is designed to be small, paired, and registry-integrated.

1. **Harness-parity check.** Run one frozen reference configuration on 20 to 30 public SWE-bench-style tasks vs 20 to 30 DeleGATE-internal tasks of matched difficulty. Hypothesis: public-benchmark scores will not predict internal scores. Success criterion: quantified rank correlation; if low, confirms that only internal diagnostics matter. Cost: low. [hypothesis, directly testable]
2. **Effort escalation vs fixed-high.** On internal tasks with verifiable outcomes, compare (a) fixed max effort vs (b) start-low, escalate on verified failure. Based on prior evidence, (b) should match or beat (a) at lower cost ([arXiv:2610.34491](https://arxiv.org/abs/2610.34491)) [preprint]. Measure cost savings and any success loss per task category.
3. **Attempt-count curve.** For 3 task categories with strong oracles, run N = 1, 3, 5 independent attempts; fit the coverage curve and the marginal-cost curve to locate the knee; validates the parallel-justification rule from ([arXiv:2407.21787](https://arxiv.org/abs/2407.21787)) [preprint].
4. **Judge-panel calibration.** Collect 100 adjudicated outputs; compare single-judge vs 3-judge cross-family panel vs human on the same items; measure judge-human agreement and disagreement-rate behavior; determines automation thresholds.
5. **Contamination canary.** Implement the localization probe from ([arXiv:2512.10218](https://arxiv.org/abs/2512.10218)) [preprint]: file-finding with issue text only on internal (uncontaminated) fixtures; establishes a baseline contamination signal for each model, re-run on model updates.
6. **Rules vs learned selector.** After accumulating a few hundred registry rows, train a small local classifier (task category and difficulty features) and compare it to the rule engine on a held-out week of traffic; adopt only if it wins with statistical significance; this is the Section 8.2 justification gate.
7. **Review precision/recall frontier.** Run two to three reviewer agents on seeded-PR fixtures; plot precision vs recall; pick the operating point per task risk class; validates the CR-Bench-based review policy.
8. **Requested-vs-actual audit.** Across all providers and any router used, log model identity mismatches for a month; establishes whether routing layers silently substitute models in practice [hypothesis; no published measurement found].
9. **Registry staleness probe.** Re-run the frozen reference configuration monthly; measure score drift and trigger staleness thresholds empirically.
10. **Cold-start honesty test.** Simulate a new task category with no evidence; verify the selector produces rule-based behavior and labels its confidence as insufficient, rather than inventing scores from neighboring categories.

---

## 14. Open Questions Requiring Direct Validation

1. **SubQ's decision model:** training data, latency, privacy guarantees, and whether it generalizes beyond its demo domain are undocumented publicly; only the demo output format (confidence-split triage recommendation) was observable ([playground](https://playground.subq.ai/demos/playground)). Requires direct vendor engagement if ever considered.
2. **Optimal minimum sample sizes per DeleGATE's real variance:** the 20 to 30-task floor is statistical inference, not a measurement of agent-task variance in DeleGATE's workload.
3. **Judge-panel size and composition for code review specifically:** the ensemble evidence ([arXiv:2609.12002](https://arxiv.org/abs/2609.12002)) [preprint] is not coding-review-specific; panel composition must be validated on DeleGATE's adjudication logs.
4. **Cross-agent selectors for private codebases:** no published system was found that routes across *agents* (not just models) using private-workload evidence; whether registry scoring suffices is an empirical question (Experiments 1 and 6).
5. **Long-horizon threshold for background execution:** where the boundary lies between interactive and autonomous/background modes has no published evidence base found in this research; needs DeleGATE-specific data.
6. **Vendor router behavior under failure:** graceful degradation of OpenRouter Auto or similar under provider outages is documented only anecdotally; requires direct testing before any opt-in integration.
7. **Effort settings on non-OpenAI providers:** effort parameter semantics vary by vendor (labels like high, xhigh, max on leaderboards ([tbench.ai](https://www.tbench.ai/))) [measured]; a normalized effort schema needs per-provider mapping and validation.

---

## 15. Sources and References

All sources accessed December 6 to 7, 2026. Credibility is scored out of 5. Where a claim in the body is supported by a source below, the inline citation links to the same URL.

| Source | Credibility | Last updated |
|---|---|---|
| [OpenAI, Why we no longer evaluate SWE-bench Verified](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/) | 5/5 (frontier-lab internal audit, published with methodology summary) | Feb 23, 2026 |
| [Prathifkumar, Mathews, Nagappan, Does SWE-Bench-Verified Test Agent Ability or Model Memory? (arXiv:2512.10218)](https://arxiv.org/abs/2512.10218) | 4/5 (university preprint with reproducible minimal-context setup) | Dec 22, 2025 |
| [Scale AI, SWE-Bench Pro: Raising the Bar for Agentic Coding](https://scale.com/blog/swe-bench-pro) and [leaderboard](https://labs.scale.com/leaderboard/swe_bench_pro) | 4/5 (vendor-run benchmark, detailed methodology; commercial split not reproducible) | Sep 19, 2025 |
| [SWE-rebench (arXiv:2505.20411, NeurIPS 2025) and leaderboard](https://arxiv.org/abs/2505.20411) / [swe-rebench.com](https://swe-rebench.com/) | 5/5 (peer-reviewed, dataset public) | Nov 4, 2025 (v2) |
| [Terminal-Bench site and leaderboard](https://www.tbench.ai/) and [Terminal-Bench paper (arXiv:2601.11868, ICLR 2026)](https://arxiv.org/pdf/2601.11868) | 5/5 (peer-reviewed, live leaderboard with CIs and costs) | Dec 2026 (leaderboard snapshot) |
| [METR, Measuring AI Ability to Complete Long Software Tasks](https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/) and [Time Horizons page](https://metr.org/time-horizons/) | 5/5 (nonprofit research org, public analysis code) | 2026 (TH1.1 update) |
| [Epoch AI, Aider Polyglot methodology](https://epoch.ai/benchmarks/aider-polyglot) | 5/5 (independent benchmark tracker) | not stated |
| [LiveCodeBench site](https://livecodebench.github.io/) and [paper (arXiv:2403.07974)](https://arxiv.org/html/2403.07974v2) | 4/5 (preprint, continuously updated data) | rolling |
| [TheAgentCompany (arXiv:2412.14161, NeurIPS 2025)](https://arxiv.org/abs/2412.14161) | 5/5 (peer-reviewed, environment public) | Sep 10, 2025 (v3) |
| [SWE-smith (arXiv:2504.21798, NeurIPS 2025)](https://arxiv.org/abs/2504.21798) | 5/5 (peer-reviewed, 50k instances public) | May 21, 2025 (v2) |
| [SWT-bench site and leaderboard](https://swtbench.com/) | 4/5 (benchmark site with public trajectories) | rolling |
| [TestGenEval site](https://testgeneval.github.io/) | 4/5 (benchmark site) | not stated |
| [CR-Bench / CR-Evaluator (arXiv:2603.11078, Nutanix)](https://arxiv.org/html/2603.11078v1) | 4/5 (corporate research preprint, public dataset) | Mar 10, 2026 |
| [reviewbench (community GitHub)](https://github.com/KyleSau/reviewbench) | 2/5 (community project, not peer-reviewed) | not stated |
| [Zheng et al., Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena (arXiv:2306.05685, NeurIPS 2023)](https://arxiv.org/abs/2306.05685) | 5/5 (peer-reviewed, canonical judge-bias source) | Dec 24, 2023 (v4) |
| [Justice or Prejudice? Quantifying Biases in LLM-as-a-Judge (CALM)](https://llm-judge-bias.github.io/) | 4/5 (preprint with public dataset) | not stated |
| [Self-Preference Bias in LLM-as-a-Judge (arXiv:2410.21819)](https://arxiv.org/html/2410.21819v1) | 4/5 (preprint) | Oct 2024 |
| [Can We Trust LLM Judges: Capability-Dependent Biases and Multi-Judge Ensemble (arXiv:2609.12002)](https://arxiv.org/abs/2609.12002) | 4/5 (preprint) | Sep 10, 2026 |
| [RouteLLM (arXiv:2406.18665)](https://arxiv.org/abs/2406.18665) | 4/5 (preprint, open-source implementation) | Feb 23, 2025 (v4) |
| [RouterBench (arXiv:2403.12031)](https://arxiv.org/pdf/2403.12031) | 4/5 (preprint) | 2024 |
| [LLMRouterBench (arXiv:2601.07206)](https://arxiv.org/pdf/2601.07206) | 3/5 (preprint, limited independent verification) | 2026 |
| [A Unified Approach to Routing and Cascading for LLMs (arXiv:2410.10347)](https://arxiv.org/abs/2410.10347) | 4/5 (preprint with proofs; ETH SRI affiliation) | Nov 26, 2026 (v6) |
| [Task- and Session-Level Model Routing: Hybrid Evaluation of Four Open-Source Routers (arXiv:2608.14641)](https://arxiv.org/html/2608.14641) | 4/5 (preprint, independent evaluation) | 2026 |
| [Sun et al., What Effort Level Should I Choose? On the Economics of Reasoning Effort in LLM Agents (arXiv:2610.34491)](https://arxiv.org/abs/2610.34491) | 4/5 (preprint, cross-model controlled experiments) | Oct 25, 2026 |
| [Brown et al., Large Language Monkeys (arXiv:2407.21787)](https://arxiv.org/abs/2407.21787) | 4/5 (preprint, public code) | Dec 30, 2024 (v3) |
| [Eriksson et al., Can We Trust AI Benchmarks? (arXiv:2502.06559)](https://arxiv.org/abs/2502.06559) | 5/5 (meta-review of ~100 studies, EU JRC-affiliated authors) | May 25, 2025 (v2) |
| [OpenRouter, Auto Router documentation](https://openrouter.ai/docs/guides/routing/routers/auto-router) | 3/5 (vendor docs, detailed) | Dec 2026 (docs snapshot) |
| [OpenRouter, Model routing benchmarks](https://openrouter.ai/benchmarks/routers) | 3/5 (vendor-run benchmark; methodology published, incentives exist) | Dec 3, 2026 |
| [NotDiamond privacy policy](https://www.notdiamond.ai/privacy) | 2/5 (vendor policy, not independently verified) | not stated |
| [SubQ main site](https://subq.ai/) and [playground demo](https://playground.subq.ai/demos/playground) | 2/5 (vendor claims; internals undocumented) | Dec 2026 (observed) |
| [Help Net Security, Command integrity breaks in the LLM routing layer](https://www.helpnetsecurity.com/2026/04/16/llm-router-security-risk-agent-commands/) | 3/5 (security trade press) | Apr 16, 2026 |
| [Router prompt-leak incident write-up (personal blog)](https://amedeos.github.io/openshift/2026/07/13/I-Watched-My-LLM-Router-Leak-174-Sensitive-Prompts.html) | 2/5 (anecdotal) | Jul 13, 2026 |
| [Claude Haiku 5.5 as a Claude Code subagent (Maxpertise blog)](https://maxpertise.net/blog/claude-haiku-5-5-subagent) | 2/5 (anecdotal practitioner) | 2026 |
| [Claude Code subagent model routing cost guide (AICoderScope blog)](https://aicoderscope.com/blog/claude-code-subagent-model-routing-cost-guide-2026/) | 2/5 (anecdotal practitioner) | 2026 |

**Conflicts and caveats:** OpenAI's SWE-bench Verified findings and Scale's SWE-bench Pro promotion are both parties with products to sell (OpenAI recommends its preferred successor benchmark; Scale sells evaluation infrastructure); both findings are nonetheless consistent with the independent 2512.10218 study and SWE-rebench's peer-reviewed contamination results, so the contamination conclusion is treated as robust. Router benchmarks hosted by router vendors (OpenRouter) carry self-promotion risk and were weighted accordingly in Section 8. Benchmark scores from different setups were never compared numerically in this report.
The full research report is ready in the canvas **"Track C: Diagnostics, Evaluation & Decision Models for DeleGATE (Independent Research Report, Agent 01)"**. Since this environment has no access to the DeleGATE repository, the report is delivered there in complete, drop-in form rather than saved to the repository path (this is stated inside the report itself).

Top findings:

1. **Public benchmark scores cannot drive selection.** SWE-bench Verified is now demonstrably contaminated (OpenAI found flawed tests rejecting correct patches in ≥59.4% of an audited hard subset, plus memorized gold patches), and agent-harness effects dominate model effects. DeleGATE needs private, rotating, verified-hidden-test fixtures as its primary instrument.
2. **Effort selection has the strongest evidence and cheapest solution:** start low and escalate on verified failure; it matches or beats fixed-max effort at far lower cost (up to 42x cost spread documented).
3. **Parallel attempts only pay where cheap reliable verification exists** (repeated-sampling results), so attempt count and parallelism should be formula-driven from verifier strength and registry pass rates.
4. **LLM-as-a-judge is viable only with structural controls:** blind ordering, both-order pairwise checks, cross-family judge panels with disagreement tracking, and explicit human adjudication triggers; reviewers must be scored on precision at target recall, not raw findings.
5. **Recommended selector: hybrid rules + evidence registry, no external decision service at v1.** External routers (OpenRouter Auto/Auto Code, NotDiamond) expose full prompt content to a third party and their gains don't reliably generalize; an optional local small-model classifier should only be adopted if it beats rules on held-out logged data.
6. **The capability registry (declared vs observed vs verified evidence, requested-vs-actual model, sample sizes, staleness) is the highest-leverage component** and a prerequisite for everything else.

The report covers all 15 required sections, all five lenses, a 10-experiment validation plan, and a source table with credibility scores and dates; every claim is labeled as measured, vendor, anecdotal, inference, or hypothesis.
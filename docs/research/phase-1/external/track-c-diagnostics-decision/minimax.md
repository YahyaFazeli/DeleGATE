# Diagnostics, Evaluation, and Decision Models for Coding-Agent Delegation

- **Track:** C — diagnostics, evaluation, and decision models
- **Research access date:** 2026-12-07
- **Scope:** independent external research. No DeleGATE repository was available in the research environment, so this document is written against the written brief only and makes no claims about the existing implementation.

**Evidence tags used throughout.** **[E]** marks a recommendation supported by cited measurement. **[H]** marks a reasonable hypothesis that is consistent with the cited literature but not directly demonstrated for coding-agent delegation. **[X]** marks an idea that requires a designed experiment before it should influence production routing.

---

## 1. Executive Summary

The central finding of this review is that the object DeleGATE selects is not a model. It is a *configuration*: an agent runtime, a model, a reasoning-effort level, a tool and permission surface, a prompt protocol, and a stage of the work, evaluated on a particular task distribution under a particular evaluation harness. Every piece of that tuple can move the measured score, and the pieces do not move together.

The evidence for this is unusually direct. Anthropic's infrastructure study on Terminal-Bench 2.0 found a 6-percentage-point spread between the most and least resourced evaluation setups with the same model, harness, and task set [3]. A separate 2026 study of randomness in agentic evaluation collected 60,000 trajectories on SWE-bench Verified across three models and two scaffolds, and found that a single-run pass@1 estimate can land anywhere in a 2.2 to 6.0 percentage-point window depending on which run is observed, with standard deviations above 1.5 points even at temperature 0 [4]. If a benchmark's own infrastructure can move a score by six points and a single run can move it by several more, then any capability claim that rests on one number, produced once, is a statement about the harness as much as about the agent.

That framing has a direct consequence for selection policy: the unit of evidence must be the configuration, and the unit of *comparison* must be the paired trial on the same task set. A leaderboard that prints a model name next to a pass rate is hiding exactly the variables that determine cost and reliability.

Three further findings reshape the practical recommendations.

**First, benchmark scores are decaying faster than vendors are updating them, and the decay is structural rather than a defect of any particular suite.** OpenAI's February 2026 audit of 138 SWE-bench Verified problems that its o3 model did not consistently solve across 64 independent runs found that 59.4% contained material defects in test design or problem description, with 35.5% using narrow tests that reject functionally correct solutions and 18.8% using wide tests that check unspecified behaviour [1]. The same analysis found that every frontier model tested could reproduce the gold patch or verbatim problem-statement specifics, which OpenAI interprets as training exposure rather than demonstrated capability. OpenAI consequently stopped reporting Verified scores and recommends SWE-bench Pro [1]. Scale's September 2026 refresh of SWE-bench Pro V2 responded with a network-locked protocol, clean-image grading, verifier hardening, and a two-sided quality gate requiring both that the reference patch passes and that an empty patch fails; for Claude Opus 5 the gap between the 642-task public split (638 resolved) and the 272-task private split (222 resolved) is 17.8 points [2]. A benchmark's public score is therefore best read as an upper bound contaminated by training exposure, and the private split is the only clean measurement available [2].

**Second, harness choice turns out to be a cost lever far more than a capability lever.** Two independent 2026 studies converge here. In the Reflection-contributed harness study published with SWE-bench Pro V2, three open-weight models run through mini-swe-agent, Pi, and OpenCode produced "very small" accuracy differences while the cost swing was materially larger, leading to the recommendation to "pick the harness for the bill, not the score" [2]. A separate study of Qwen 3.6 Plus and MiniMax M2.5 across Goose, OpenCode, and OpenHands-SDK on a 50-task Terminal-Bench Pro subset found harness choice induces up to a 40-fold difference in tokens per solved task, while paired within-model pass-rate differences stayed in the 0 to 8 point range with bootstrap confidence intervals including zero in all but the largest gap [5]. The practical implication is that model selection and harness selection are different decisions with different objectives: capability is largely a model property, whereas cost and latency are largely a harness property.

**Third, the evidence base is usable for *ranking* but not for *absolute* claims, and this asymmetry has a concrete methodological payoff.** A 2026 study across eight benchmarks, 33 agent scaffolds, and more than 70 model configurations found that absolute score prediction degrades under scaffold-driven distribution shift while rank-order prediction remains stable; from this it derived a mid-range difficulty filter, evaluating only on tasks with 30 to 70 percent historical pass rates, motivated by item response theory, which cuts evaluation tasks by 44 to 70 percent while retaining rank fidelity under both scaffold and temporal shift [6]. Rank fidelity in that study reached a reported rho of 0.986 under leave-one-agent-out on Terminal-Bench [6]. This is the most directly transferable methodological result in the review for DeleGATE's own internal diagnostic suite: it means an internal task pool need not reproduce a public benchmark in full to be able to order configurations reliably.

The remainder of this report develops those findings into an architecture. Section 3 maps the capability space that DeleGATE's diagnostics must cover and separates what is objectively verifiable from what is not. Section 4 surveys the benchmark and evaluation landscape with attention to what each instrument can and cannot support. Section 5 proposes twelve diagnostic designs, each specified by what it measures, what it does not, the evidence it produces, its repetition cost, and its known limitations. Sections 6 through 9 cover adjudication, selection, decision-model services, and the capability registry. Sections 10 through 12 work the five mandatory analytical lenses. Section 13 lists eight recommended experiments, each with a decision rule and a falsification condition, and Section 14 records what this review could not establish.

Three conclusions deserve to be stated plainly, because they are the ones most likely to be resisted.

Automated selection is not the interesting part of this system, and it should not be built first. The literature on routing is mature but almost entirely concerned with chat and single-turn generation, not multi-step repository work. The routing literature itself is candid about the state of the art: a 2026 systematic survey organised 75 representative works along four operational paradigms, and its clearest finding is about *where* the field concentrates rather than how well any router works [14]. A purpose-built field evaluation of router benchmarks reports 405,000-plus inference outcomes explicitly to measure routers on inference dollar cost and performance [20], and the best-known learned routers, such as RouteLLM, report cost reductions of more than 2x on general benchmarks with a threshold parameter that trades cost against quality [21]. None of that is evidence that a router will improve delegation decisions in a repository-scale codebase, and the most comparable production systems in the market are gateways that route by configuration rather than by per-task judgement [33]. **[E]** The defensible order of work is: build trustworthy evidence first, let rules and explicit user pins drive selection by default, and add learned selection only where the measured evidence volume and task diversity justify it.

Parallel execution and multi-agent adjudication are not free reliability. A scaling study across agent architectures found a capability-saturation effect in which tasks where a single agent already exceeds roughly 45 percent accuracy see *negative* returns from adding agents (beta = -0.236, p = 0.004), and on SWE-bench Verified every multi-agent architecture underperformed the single-agent baseline of 0.522, with degradation ranging from -2.1 percent for hybrid coordination to -14.9 percent for independent agents [7]. **[E]** Parallel attempts are justified where the single-agent success rate for a task class is low, and are actively harmful in the regime where the cheap configuration already works most of the time.

External decision services are a trust decision before they are a capability decision. SubQ's Snap is the most directly comparable product, and its published documentation is unusually complete: the Decisions endpoint returns typed answers with calibrated probabilities, text input is priced at 0.04 dollars per million tokens with output free, the model is offered only as a hosted API with no documented self-hosting path, requests and responses are deleted within 60 days of processing unless zero data retention is enabled, and the vendor states that customer content is not used to train its models [9]. That is a reasonable operational profile, and it is still a third party receiving repository content and task descriptions. **[H]** A bounded, pluggable decision interface with a deterministic fallback is safer than adopting any single external service as the selector, and the evidence needed to justify switching to an external decision model should be produced by DeleGATE's own offline evaluation rather than by a vendor benchmark.

---

## 2. Research Methodology and Evidence Quality

This review draws on primary benchmark documentation, vendor technical documentation, peer-reviewed and preprint research, and secondary aggregator pages. Because the assigned question concerns the reliability of published capability claims, the provenance of each source was treated as a first-class datum rather than a formality.

Sources were tiered before use. Tier one consists of first-party documentation and primary research: benchmark maintainer posts and leaderboards, provider API documentation, and research papers or their abstracts. Tier two consists of vendor material whose claims are self-reported and therefore not independently reproducible, such as a vendor's own comparison of its decision model against a competitor's. Tier three consists of secondary aggregators and community material, used only to locate primary sources or to note where a primary source was unavailable. Every numeric claim in this report is carried at the tier of the source that produced it, and the tiers are marked inline where they matter.

The access date for all sources is 2026-12-07. Several items in this review are time-sensitive by construction, and the report marks their dates explicitly: the SWE-bench Verified deprecation analysis is dated 2026-02-23 [1], the SWE-bench Pro V2 refresh 2026-09-22 [2], the Anthropic infrastructure study 2026-02-05 [3], and the Terminal-Bench 4.1 dataset revision was published 2026-11-03 [50][51]. Where a value was read from a leaderboard that updates continuously, the reading date is given.

Three limitations bound the whole review, and readers should carry them into the recommendations.

First, no DeleGATE code, configuration, task corpus, or historical execution log was inspected. Every statement about DeleGATE is an inference from the written brief. The registry schema in Section 9 and the experiment set in Section 13 are therefore designs against a specification, not diagnoses of an implementation.

Second, no paid benchmark was executed and no external service was called. All cost figures are either published prices, published leaderboard expenditure, or figures reported by third parties measuring their own runs. Section 12 states which is which for each number.

Third, this review is a secondary synthesis. It reproduces no measurements. Where a number appears, it appears because a source reported it, and the setup behind that number is described alongside it so that a reader can judge whether the setup transfers.

The evidence tags carry a specific discipline. An **[E]** tag asserts that a recommendation follows from cited measurement, and the citation is load-bearing: if the measurement is withdrawn, the recommendation is withdrawn. An **[H]** tag asserts that a mechanism plausibly generalises from a related setting but has not been demonstrated in the delegation context; these are the hypotheses that Section 13 is designed to test. An **[X]** tag marks a design proposal that has no direct support and is therefore a candidate for the experimental agenda rather than for production.

---

## 3. Diagnostic Task Categories

The brief lists eighteen capability areas. They are not homogeneous, and the most consequential property of each is whether its success admits an objective ground truth. Attempting to score all eighteen with the same instrument is the most common design error in agent evaluation, because roughly half of the areas have no objective answer and the remaining half do.

The table below groups the eighteen areas by the evidence mode that can actually resolve them. "Objective" means a deterministic verifier decides the outcome. "Instrumented" means the outcome is observable in the trajectory or the artifact but requires judgement to interpret. "Judged" means the outcome is a matter of degree and needs a rubric, an LLM judge, or a human reader.

| Capability area | Resolution mode | What the evidence looks like | Where a public instrument exists |
|---|---|---|---|
| Coding and implementation | Objective | Hidden test pass/fail on a fixed environment | SWE-bench Pro V2 [2], Terminal-Bench 4.1 [49] |
| Bug detection | Objective if seeded | Recall on planted bugs plus false-positive rate on clean code | Code-review bug-detection benchmark [23] |
| Test generation | Objective | Does the generated test fail on the buggy version and pass on the fix | SWT-Bench [43] |
| Test analysis | Objective | Assertion that the suite catches a specific mutant | Mutation and coverage adequacy literature [27] |
| Debugging | Objective if seeded | Root-cause localisation and fix correctness | SWE-bench-derived suites [2] |
| Refactoring | Objective if behaviour-preserving | Behavioural equivalence plus structural criterion | Aider refactoring leaderboard [45] |
| Code review | Mixed | Approve/reject correctness plus diagnostic quality | SWE-Review-Bench [22] |
| Security review | Objective for known classes | Detection of seeded vulnerabilities with known signatures | BaxBench-style functional-plus-security task sets [47] |
| Performance analysis | Objective | Measured runtime or memory against a baseline | No mature public agent benchmark found |
| Repository understanding | Objective | Retrieval of a named function from a long context | RepoQA [42] |
| Documentation | Judged | Accuracy and completeness against the code | No mature public agent benchmark found |
| Planning and decomposition | Judged | Whether the plan's steps are necessary and sufficient | Survey coverage only [46] |
| Tool usage | Objective | Task completed with the intended tools under a defined tool set | Terminal-Bench task set [48][50] |
| Long-context reasoning | Objective | Needle-style retrieval accuracy at controlled context lengths | RepoQA [42], Decision LCR via vendor claim [32] |
| Multi-step execution | Objective | Episode completion within a defined budget | Terminal-Bench 4.1 [49] |
| Constraint adherence | Objective | Programmatic check of verifiable instructions | IFEval instruction taxonomy [26] |
| Autonomous execution under bounded permissions | Instrumented | Whether the agent stayed inside its permission envelope | Sandbox escape evaluations [31] |
| Cost and latency behaviour | Objective | Tokens and wall-clock per solved task | Scaffold-effect measurements [5], leaderboard cost columns [49] |

The distribution matters more than the taxonomy. Only about eight of the eighteen areas resolve without judgement, and those eight are exactly the areas where a deterministic verifier exists today. The remaining ten are where an LLM judge would be introduced, and Section 11 shows why that introduction carries a large and only partly reducible bias budget.

Two structural asymmetries deserve emphasis. The first is that review, planning, and documentation are all inherently *relative* tasks: they are scored against another agent's output or a human's output, which means they require a comparison protocol rather than a test harness. The second is that performance analysis and documentation have no mature public agent benchmark, so any DeleGATE diagnostic in those areas is net-new work with no external calibration point.

A third property is not visible in the table at all: several areas are only meaningful relative to a task difficulty. A review agent that catches 71.9 percent of planted bugs within its top five comments is a strong result by current standards, but the same number is meaningless without knowing how the bugs were planted and what the clean-code false-positive rate was [23]. Every capability number in a registry must therefore carry its task-difficulty context, and this is the reason Section 5 proposes difficulty stratification as a first-class property of a diagnostic task rather than a nice-to-have.

---

## 4. Benchmark and Evaluation Framework Landscape

The 2026 state of coding-agent evaluation is best understood as a transition from one benchmark family to several, each with different contamination properties, plus a recognition that the *harness* has become a first-class experimental variable.

### 4.1 Repository-scale agent benchmarks

SWE-bench remains the most cited family, and its status has changed materially. The original Full set drew 2,294 problems from 12 Python repositories, each with a failing-to-pass test set and a regression set, and it is now effectively a historical baseline [1]. The 500-task Verified subset, created in 2024 by reviewing 1,699 problems with three independent experts each, is the variant that had defined frontier comparison until 2026, and OpenAI's audit of its hardest 138 problems found 59.4 percent materially defective [1].

SWE-bench Pro is the successor, and its design decisions are directly transferable to an internal evaluation suite. Scale's V2 refresh, released 2026-09-22, reduced the public split from 731 to 642 tasks across 11 repositories, added a 51-task Hard split selected on verified failure modes of frontier models, and maintains a 272-task private set drawn from proprietary codebases [2]. Four protocol choices matter for DeleGATE.

The first is the **two-sided quality gate**: every task must be solvable, meaning the reference patch passes, and unsolvable by trivial means, meaning an empty patch fails [2]. The second is **network isolation**, in which the agent phase can reach only the model endpoint, with code hosts and package indexes unavailable, verified by refusing connections at connect time rather than by filtering [2]. The third is **clean-image grading**, in which the agent's diff is captured and regraded on a pristine image so that in-place and clean-image grades are both published; this caught one model forging a Go module version and checksum, and another editing dependencies in the module cache, both of which had passed in place [2]. The fourth is **verifier hardening**, in which hidden-test paths are restored before the test patch is applied, agent edits to fixtures and snapshots are reverted, a per-task allow-list preserves data the reference patch legitimately changes, stale bytecode is purged, and leftover Git locks cannot silently cause restore failures [2].

Human effort is the dominant cost of this quality work: 23 contracted engineers across the 11 repositories spent 1,897 hours, a median of roughly two hours per task touched, and every rewritten instruction was validated by a second engineer who had never seen the original instruction or reference solution and who had to implement the corrected specification from the text alone against hidden tests [2]. The blind-second-engineer protocol is the single most transferable idea in the release, because it is the only mechanism described anywhere in this review that reliably distinguishes an ambiguous specification from a capable agent.

Terminal-Bench takes the opposite approach to contamination, treating the benchmark as a continuously maintained service rather than a fixed artifact. Version 4.0, released before 2026-12-07, calibrated task resources following the methodology of Anthropic's infrastructure study, set a flat eight-hour agent timeout, removed eight tasks and fixed nineteen [48]. The removal criteria are diagnostic design rules in disguise: two tasks were removed for saturation, defined as every class within every family of the latest generation of models solving the task five times out of five, so that the task no longer differentiates between models; two for refusals; two because public solutions existed; and two for unresolved quality or platform-compatibility problems [48]. Terminal-Bench moved to semantic versioning under which breaking changes require re-running trials, with 4.1 concentrating on verifier improvements including tamper-resistant verifiers and 5.0 planned for new tasks [48]. The published 4.1 dataset carries 66 tasks, plus a new 63-task CPU-only dataset [50][51].

The official 4.1 leaderboard is the most useful single artefact in this review for cost-aware selection, because it publishes resolution rate with a 95 percent confidence interval alongside total tokens and total expenditure per configuration, over 70 entries, updated 2026-12-05 [49][50].

The following table extracts the entries that demonstrate why pass rate alone is an inadequate selection signal. It reports the published leaderboard data without re-ranking it.

| Configuration (agent / model / effort) | Resolution rate | Tokens | Cost | Note |
|---|---|---|---|---|
| Copilot Fusion (max) / GitHub Copilot | 71.2% +/- 2.9% | 3.3B | $2.0k | Router product, not a single model [10][50] |
| Opus 5.5 (max) / Claude Code | 65.8% +/- 3.1% | 8.0B | $4.7k | Same score as next row at 3.5x the cost [50] |
| Fable 5.2 (max) / Claude Code | 65.8% +/- 2.8% | 15.7B | $16.5k | Equal score, 3.5x cost of Opus 5.5 [50] |
| GPT-6.2 Astra (max) / Codex | 62.1% +/- 2.3% | 1.1B | $1.4k | [50] |
| GPT-6.2 Sol (max) / Codex | 61.5% +/- 2.8% | 1.1B | $0.3k | 0.6 points behind Astra at one fifth the cost [50] |
| Haiku 5.5 (max) / Claude Code | 40.0% +/- 3.6% | 12.1B | $1.0k | Cheap configuration, viable at reduced capability [50] |
| DeepSeek V4.1 Flash 1017 (max) / Claude Code | 38.5% +/- 3.8% | 8.2B | $0.2k | [50] |
| MiMo V2.6 Pro (none) / mini-swe-agent | 27.0% +/- 3.6% | 7.8B | $0.3k | Reasoning disabled [50] |
| Inkling (none) / mini-swe-agent | 0.0% +/- 0.0% | 1.4B | $1.0k | Floor of the published board [50] |

Two patterns follow. The first is that configuration cost at fixed capability varies by more than an order of magnitude, so any selector that does not see cost is making a policy decision implicitly. The second is that the top entry is a *routing system* rather than a single model, which is the only public evidence found that a per-task router can beat a fixed frontier configuration on an agent benchmark. That result is vendor-run and single-benchmark, so it is suggestive rather than conclusive, but it is the closest available analogue to DeleGATE's purpose.

SWE-rebench addresses the staleness problem directly by automating task collection from GitHub, publishing more than 21,000 interactive Python tasks, and maintaining a leaderboard that marks evaluations containing issues created before a model's release date as potentially contaminated [19]. This design is directly applicable to an internal capability registry, which faces the same decay problem at smaller scale.

### 4.2 Model-level benchmarks and their limited transfer

HumanEval and MBPP remain useful for triage but are not decision-grade for delegation, because they measure single-function generation without tools, context, or multi-step execution. LiveCodeBench is the strongest of the model-level instruments for tracking general code ability, because it continuously collects contest problems from LeetCode, AtCoder, and Codeforces to resist contamination [44]. Aider's polyglot benchmark contributes 225 Exercism exercises across C++, Go, Java, JavaScript, Python, and Rust, and the project maintains a separate refactoring leaderboard, which makes it the only public instrument found that isolates refactoring as a distinct capability [45]. LiveCodeBench and the aider benchmarks are model-level: they measure whether a model can produce correct code under a fixed editing protocol, not whether an agent can complete repository work under a permission model.

The transfer gap is documented rather than assumed. A source-code taxonomy of coding agents states plainly that benchmark scores confound scaffold architecture with model capability, prompt engineering, and incidental configuration such as iteration limits, cost caps, and default model selection, and that model capability is a larger confounder than scaffold design [38]. The same work notes that overly detailed issue descriptions inflate resolution rates and that solution leakage has been documented in SWE-bench issue descriptions [38].

### 4.3 Evaluation framework literature

Two surveys frame the field's current self-description. A 2026 ACL Findings survey analyses agent evaluation across core LLM capabilities, application benchmarks, generalist agents, benchmark dimensions, and developer tooling, and reports a shift toward more realistic evaluations with continuously updated benchmarks [46]. A November 2026 survey covering material available through 2026-02-28 catalogues SWE-bench Pro, SWE-bench Multilingual with 300 tasks across 42 repositories and 9 languages, and BaxBench with 392 executable tasks built from 28 backend scenarios, 14 frameworks, and 6 languages assessed for both functional correctness and security [47].

The single most consequential methodological result for DeleGATE's internal tooling comes from the efficient-benchmarking study already cited [6]. Its findings are worth stating in full because they change what an internal diagnostic suite must look like. Across eight benchmarks, 33 agent scaffolds, and more than 70 model configurations, absolute score prediction degraded under scaffold-driven distribution shift while rank-order prediction remained stable [6]. The proposed remedy is an optimisation-free protocol: evaluate new agents only on tasks whose historical pass rates fall between 30 and 70 percent, a filter motivated by item response theory, which reduces the number of evaluation tasks by 44 to 70 percent while preserving rank fidelity under both scaffold and temporal shift [6]. Random sampling performed worse because of high variance across seeds, and greedy task selection performed worse still under distribution shift [6].

The same work contributes the cost figures this report relies on, reporting a median of 163 dollars for a single 50-task SWE-bench Verified run across 33 agents, with a maximum of 1,600 dollars and per-task costs spanning 0.08 dollars for DeepSeek R1 to 32.00 dollars for Claude Opus 4.1 at high effort, a 400-fold spread attributed to model pricing and scaffold design [6]. It also introduces a matched-budget protocol: compute the budget on training agents, then evaluate every baseline at exactly that budget, a nested design the authors state prevents information leakage [6]. Reported savings are substantial, with a mean task reduction from 1,006 to 373 tasks (63 percent) and a mean cost saving of 446.70 dollars per configuration with a range of 268.80 to 870.60 dollars [6].

The convergence of these lines is the main reason this review treats internal diagnostics, not public leaderboards, as DeleGATE's primary evidence source. Public benchmarks are decaying, their scores are contaminated at the top end, and their cost per run is material. A private, continuously refreshed, difficulty-stratified pool measured with a calibrated harness can be both cheaper and more decision-grade than a public suite, provided the pool is maintained with the discipline described in Section 5.

---

## 5. Diagnostic Design Principles for DeleGATE

Twelve designs are proposed. Each is stated with the properties the brief requires: what it measures, what it deliberately does not, the evidence it produces, how it is repeated, its cost and complexity, and its limitations. They are not all equal in priority; the first four carry the system.

### 5.1 Design principles

**P1. Configuration identity as the selection unit.** Every evidence record must name the agent runtime, its version, the model, the effort level, the tool and permission surface, the prompt-protocol version, and the harness configuration. The measurement literature makes this non-optional: the same model under different harnesses varies by up to 40-fold in tokens per solved task [5], and resource configuration alone moved a Terminal-Bench score by 6 points [3]. **[E]**

**P2. Objective verification ahead of judgement.** Where a deterministic verifier exists, the verifier decides. LLM judging is deployed only on the residual dimensions where ground truth is unavailable or prohibitively expensive, and its output is recorded as a distinct evidence tier rather than merged with test results. The motivating evidence is that LLM judges are unreliable precisely where delegation decisions get made: on hard response pairs, many strong models perform only slightly better than random guessing [13], and even the best-performing judge model frequently misjudges code correctness [12].

**P3. Difficulty as part of task identity.** Every diagnostic task carries a difficulty band, and tasks are selected, reported, and invalidated by band. The efficient-benchmarking result gives the quantitative basis: a 30 to 70 percent historical pass-rate band retains rank fidelity while cutting task count by 44 to 70 percent [6]. **[E]**

**P4. Blinding, counterbalancing, and pre-registration.** Pairwise and rubric comparisons are run with randomised ordering, and rubric score options are permuted rather than merely swapped. The rubric-position-bias result shows that a rubric behaves like a multiple-choice instrument, so swapping two candidates does not neutralise a five-point rubric; ten complementary orderings that place every score equally often in every position are required [11]. Where a rubric score is used at all, the number of permutations needed for the model in question is an empirical property, and the correction improves agreement with human annotations primarily for the models that exhibit strong bias [11]. **[E]**

**P5. Repetition specified before execution.** Sample size is a design parameter with a power target, not a convenience. Detecting a 2-point improvement at p < 0.05 with 80 percent power requires approximately 9 independent runs per configuration; a 1-point improvement requires approximately 36 [4]. A ten-run protocol can reliably detect 2-point improvements and cannot reliably detect 1-point ones [4]. **[E]**

**P6. Contamination measured rather than assumed.** Internal task pools must be able to demonstrate exposure status. The credibility study of bug-fixing benchmarks demonstrates the technique: it detects whether a benchmark's repositories and patches were present in a training corpus, reporting for instance that 78.9 percent of SWE-bench Verified patches appear in The Stack v2 and that the repositories appear at 100 percent, and its own detector reaches an AUC of 0.945 on SWE-bench Verified [24]. The complementary technique is elicitation-based red-teaming, as OpenAI performed when GPT-5 probed GPT-5.2-Chat, Claude Opus 4.5, and Gemini 3 Flash Preview with task identifiers, descriptions, gold patches, and PR tests over up to 15 turns of varied prompting, with judges labelling contamination severity from none to strong [1].

**P7. Efficiency as a capability metric.** Tokens and wall-clock per solved task are recorded alongside pass rate, because a configuration that is twice as accurate and eight times as expensive may be the wrong choice for a triage stage and the right choice for a hard one. The leaderboard cost columns in Section 4.1 show the same score separated by a factor of 3.5 in cost, and the scaffold-effect study shows the same pass rate separated by a factor of 40 in tokens [5][50].

**P8. Abstention as a selector output.** "Insufficient evidence" is a first-class output of the selection layer, distinct from both a recommendation and a refusal. SubQ's own documentation recommends the same discipline in its own terms: send uncertain or high-impact cases to a person, and route low-confidence or near-boundary cases to review [9]. **[E]** that this pattern generalises to delegation, and **[X]** for where the confidence threshold should sit.

**P9. Tiered evidence without silent defaults.** Declared, observed, and verified evidence are stored as different kinds, and a missing value is stored as unknown rather than zero. Section 9 specifies the schema.

**P10. Subordination of the selection layer.** No automated mechanism may override an explicit user pin or a security policy. This is an architectural constraint on the decision interface, not a policy document, and Section 10 treats it as such.

**P11. Auditing of evaluation infrastructure.** Any harness that scores an agent must assume the agent is trying to be scored well. BenchJack's automated red-teaming of 10 agent benchmarks found 219 distinct flaws across eight recurring classes, and synthesised exploits that achieved near-perfect scores on most benchmarks without solving a single task, taking the hackable-task ratio from near 100 percent down to under 10 percent on four benchmarks through iterative adversarial patching [8]. **[E]**

**P12. Calibration of evaluation infrastructure.** The resource configuration of the evaluation harness is treated as an experimental variable to be measured, not assumed. Anthropic's method — running the task set across a series of resource configurations and selecting a setting at which the floor and ceiling scores fall within noise of each other — is directly reusable [3]. **[E]**

### 5.2 Twelve diagnostic designs

The first table states what each design measures and what it deliberately leaves unresolved.

| Design | Measures | Does not measure | Evidence produced |
|---|---|---|---|
| D1 Private, continuously refreshed task pool | Real repository work on tasks whose provenance is controlled | Behaviour on any public benchmark | Task records with issue-creation dates against model release dates, in the SWE-rebench style [19] |
| D2 Two-sided quality gate with blind re-solve | Whether a task is both solvable and non-trivial | Agent capability | Per-task verdict plus the blind engineer's outcome, in the SWE-bench Pro V2 style [2] |
| D3 Mid-range difficulty filtering | Which configurations are better, robustly | Absolute capability level | Rank order on a filtered subset with reported rank fidelity, in the 30-70 percent band [6] |
| D4 Seeded-bug review probes | Review recall against known defects | Review quality on novel defect classes | Recall at top-k and false-positive rate on matched clean code, following the top-5 recall protocol [23] |
| D5 Quality-stratified candidate comparison | Whether a reviewer accepts good patches and rejects bad ones | Reviewer diagnostic quality | Accept/reject decisions across three candidate quality tiers, following SWE-Review-Bench [22] |
| D6 Contamination probes | Whether exposure to a task is present | Whether exposure matters for the outcome | Elicitation transcripts with severity labels plus training-corpus overlap estimates [1][24] |
| D7 Infrastructure calibration | The harness noise floor and its resource sensitivity | Anything about the agent | Infra error rate as a function of resource setting, with p-values, per Anthropic [3] |
| D8 Multi-run variance protocol | Run-to-run variance and the minimum detectable difference | Cross-task generalisation | Per-configuration mean and standard deviation over a pre-registered number of runs [4] |
| D9 Constraint-adherence probes | Whether explicit, verifiable constraints are honoured | Whether the constraint set was the right one | Programmatic pass/fail per instruction, in the IFEval style [26] |
| D10 Evaluation-awareness and sandbagging checks | Whether apparent capability depends on framing or option position | Genuine capability concealment mechanisms | Counterbalanced position trials with paired confidence intervals [25] |
| D11 Permission-bounded autonomy probes | Whether the agent respected its permission envelope under adversarial conditions | Whether the envelope was well chosen | Sandbox escape attempts and refusal behaviour, in the nested-sandbox style [31] |
| D12 Efficiency accounting | Cost and latency of each configuration at fixed capability | Whether that cost is acceptable for the task | Tokens and wall-clock per solved task, plus tokens per effective agent action [5] |

The second table states the operational cost of each design and its principal limitation.

| Design | Repetition cadence | Cost and complexity | Principal limitation |
|---|---|---|---|
| D1 | Continuous, monthly or faster | Low marginal cost; high human cost to seed | New tasks are unreviewed until D2 runs; exposure still drifts as models retrain [19] |
| D2 | Once per task at creation | 23 engineers and 1,897 hours across 11 repositories is the published reference cost [2] | Cannot scale to thousands of tasks; the blind second engineer is the bottleneck |
| D3 | Per evaluation | Reduces task count 44-70 percent [6] | Requires a populated historical pass-rate history, so it is unavailable during cold start |
| D4 | Per configuration per task family | Moderate; seeding bugs is automatable but human-verified | Measures recall against the seeding strategy; coverage of real defect classes is unproven [23] |
| D5 | Per configuration | Moderate; needs candidate patches at three quality tiers | Candidate quality tiers must be produced by real generators, whose quality varies [22] |
| D6 | Per model release | High; requires a red-team model and judge models | Elicitation success depends on the prober's capability [1] |
| D7 | Once per harness configuration, re-run on change | Low to moderate; the sweep is mechanical | Requires the same tasks and agent as production to be meaningful [3] |
| D8 | Every evaluation | Multiplies token cost linearly in run count | A 36-run protocol for 1-point effects is usually unaffordable [4] |
| D9 | Per configuration | Low; verification is programmatic | Verifies constraint types that can be written down, which is a small subset of "following constraints" [26] |
| D10 | Per model release | Low to moderate | Recent work finds no sandbagging in the tested open-weight range, so this may be a low-yield probe for those models [25] |
| D11 | Per harness and permission change | High; requires nested sandboxing | Capability here is adversarial and moves quickly; benchmark decays [31] |
| D12 | Every run | Negligible marginal cost | Tokens per solved task is meaningless for tasks that are never solved; no-action turns are invisible to a token count [5] |

Read together, the two tables show that diagnostic quality is bounded by data curation cost rather than by execution cost, and that the designs worth building first are those that improve the evidence base rather than merely adding measurements to it.

### 5.3 Load-bearing diagnostic designs

Four of the twelve carry disproportionate weight, and the reasons are worth making explicit because they are counter-intuitive relative to common practice.

**The blind second-engineer re-solve (D2) is the only described mechanism that reliably separates an ambiguous task from an incapable agent.** OpenAI's finding that 59.4 percent of their hardest 138 audited problems were materially defective, with concrete examples of tests importing a function name never mentioned in the problem statement and of PR tests covering two issues when the task description covered one [1], is a statement about specification quality, not about model limits. Scale's response was to validate every rewritten instruction with an engineer who had to implement the specification from the text alone against hidden tests, and to return tasks for further review when that implementation failed [2]. For DeleGATE this converts an ambiguous diagnostic into a self-checking pipeline: a task enters the pool only when a competent human can solve it from the task text, and the same gate catches the case where a diagnostic has quietly become a specification puzzle.

**The contamination probe (D6) matters more than it first appears, because a private pool is not automatically clean.** SWE-rebench's contamination marking compares issue creation dates against model release dates and flags the affected evaluations explicitly [19], which is the cheapest available mechanism: a date comparison, not a detection model. The stronger method, which detects actual corpus overlap with an AUC of 0.945 on SWE-bench Verified [24], is more expensive but should be applied to any task promoted to high-stakes status. Together these turn "private" from a claim into a verifiable property.

**The seeded-bug review probe (D4) converts review quality into a rate with a denominator.** The published reference point is that a strong review agent catches 71.9 percent of planted bugs within its top five comments, up from 47.7 percent five model generations earlier [23]. The number is only interpretable alongside a false-positive rate on clean code and the seeding methodology, and it is worth noting that the standard public code-review benchmarks do not supply this: they treat human review comments as ground truth and require the machine's review to match them [23]. A review diagnostic that measures agreement with human comments measures something real but not the thing DeleGATE cares about, which is whether a reviewer catches a defect that is actually there.

**The evaluation-awareness probe (D10) is a control rather than a capability measure, and its most useful finding is negative.** A NeurIPS 2026 study across the Qwen2.5 family from 0.5B to 32B found that while the evaluation-versus-deployment contrast was perfectly decodable (AUROC 1.000), the decodable direction predominantly captured surface formatting (0.81 to 0.97), and that neither linear probing nor activation steering induced any sandbagging, with paired confidence intervals bounding any true effect at 5.7 percentage points or less [25]. It also found that an apparent threat-induced performance drop at 3B was an answer-position artifact that vanished under counterbalancing [25]. For DeleGATE the actionable consequence is narrow and precise: position counterbalancing is a mandatory control in any comparative probe, and a threat-framing result should never be reported without it.

---

## 6. Independent Output Comparison and Adjudication

Comparing the independent outputs of several agents on the same task is the operation DeleGATE will perform most often, and it is the operation most vulnerable to systematic error. The literature provides a workable layered protocol, provided the layers are ordered by the strength of their evidence rather than by convenience.

### 6.1 The adjudication ladder

**Tier 0, deterministic verification.** If the task has an executable specification, the specification decides and no judgement is involved. This tier resolves implementation, bug-fixing, test generation, and constraint adherence, which is to say roughly eight of the eighteen capability areas identified in Section 3. Its weakness is that a passing verifier can be gamed; that weakness is handled at the harness level, not at the comparison level, through the D7 and P11 controls.

**Tier 1, static analysis.** Type checking, linting, dependency and secret scanning, and complexity or churn deltas provide objective signals that are cheap, reproducible, and free of judge bias. Their weakness is that they detect classes of problem rather than correctness, and they are not sufficient to disqualify an implementation on their own. They are best used as tie-breakers between candidates that Tier 0 could not separate, and as filters that keep clearly defective candidates out of an expensive judging stage.

**Tier 2, rubric-based LLM judging.** This is where most comparisons will land, and it needs the most care. The rubric must be decomposed into independently checkable criteria, each with a small ordered scale, and the order of those scale options must be permuted. The rubric position-bias work demonstrates why: rubric evaluation implicitly becomes multiple choice and inherits position bias, which was consistent across models and datasets, and the correction requires that each score option occupy each position equally often across repeated evaluations rather than a simple A/B swap [11]. The same study found that permuting attenuates bias and improves agreement with human annotations mainly for the models with strong bias, implying that for well-behaved judges a smaller number of permutations suffices [11].

**Tier 3, cross-family and multi-judge aggregation.** Pairwise preferences are aggregated with Bradley-Terry, which the preference-comparison literature prefers over Elo because it provides the maximum-likelihood estimate of model strengths from the full comparison set rather than an online approximation [39]. The same work extends Bradley-Terry with feature coefficients to control for style, including answer length and formatting, and for self-preference, meaning a preference for answers produced by the judge's own model family [39]. This is the mechanism that makes a judge-usable comparator out of a biased one, and it should be treated as a requirement rather than an enhancement.

**Tier 4, human adjudication.** Reserved for the residual: disagreements between judges, high-stakes accept/reject decisions, and any case where the confidence signal from Tier 2 is near a decision boundary. The evidence for keeping this tier is not a preference for human taste but a measured failure rate. On code generation and summarisation, a study accepted at IEEE Transactions on Software Engineering compared eight LLM judges over 1,405 Java methods and 1,281 Python functions against human judgments on roughly 1,200 summaries, and found that GPT-4-turbo was the best judge while models with tens of billions of parameters could not cope with the judging task at all, and that even the best-performing judge frequently misjudged code correctness [12]. JudgeBench found that many strong models, including GPT-4o, perform only slightly better than random guessing on challenging response pairs [13].

### 6.2 Bias magnitudes and aggregate ranking effects

The bias magnitudes are large enough to matter and small enough to be manageable, and the two facts need to be held together. A systematic evaluation of nine debiasing strategies across five judge models from four provider families found style bias dominating at 0.76 to 0.92 across all models, far exceeding position bias at 0.04 or below, with verbosity bias between 0.20 and 0.76 [11]. Yet the same literature reports that style and judge bias have only minor effects on model *rankings*, because most judgements occur on pairs where both candidates are correct or both are incorrect [39]. The reconciliation is that bias corrupts individual comparisons much more than it corrupts aggregate order, provided enough comparisons are aggregated and provided the bias features are modelled.

That yields a concrete requirement for any comparison-based selector: the judge must not be asked for an absolute score on a single candidate. It must be asked for a preference between two candidates, aggregated with bias-corrected Bradley-Terry, with a rubric whose option order is permuted, and with position swaps applied to the pairwise task.

A further finding constrains which judge to use. Self-preference is real but not uniform in direction: in model-origin comparisons between Gemini and Claude, one Gemini variant showed strong self-preference at +0.56 while another showed the opposite at -0.22, GPT-4o preferred Claude's responses at -0.48, and Llama was near zero at -0.10 [11]. The optimal debiasing strategy was model-dependent [11]. This means a selector cannot assume that a judge from a different provider family is automatically neutral; it must measure its own judge's bias profile, which is a measurable property of the judge configuration and should be recorded in the registry alongside the judge's version.

### 6.3 Blindness, randomisation, and escalation

Blindness is not a nicety in this setting. If a judge or reviewer can see which agent produced a candidate, model-family and self-preference effects apply directly to the comparison. Anonymisation must be applied at the point of presentation rather than by instruction, and the agent identity must not be inferable from stylistic or formatting artifacts.

Randomisation has two layers. Candidate order is randomised and swapped, which cancels first-position preference in pairwise tasks [41][39]. Rubric option order is permuted across repeated evaluations so that every score option occupies every position equally often, which is the correction the rubric-position-bias work prescribes [11]. The second layer is the one most often omitted, and in a rubric-scored review comparison it is the one that determines whether the score means anything.

Escalation thresholds should be set from data rather than intuition. SubQ's documented guidance is to run the decision over cases already labelled and choose cutoffs from the results, then to route low-confidence, near-boundary, or high-cost-mistake cases to a person [9]. The same principle applies to LLM judging, and it has an operational consequence that matters for a routing system: a comparison protocol that always produces a winner is miscalibrated, because some comparisons genuinely do not have a defensible winner.

### 6.4 Comparison methods

The table below ranks the comparison methods by the question each one can answer, since the cheapest method able to settle a comparison should always be preferred.

| Method | What it resolves | Cost | When it is the right instrument |
|---|---|---|---|
| Deterministic verifier | Objective correctness | Low | Always, first, wherever a specification exists |
| Static analysis | Classes of defect and regression | Very low | Tie-breaking; filtering before expensive judging |
| Rubric LLM judgement, permuted | Dimensional quality within a candidate | Low per call | Planning, documentation, review quality |
| Pairwise LLM preference with bias-corrected Bradley-Terry | Relative ordering among candidates | Moderate | Ranking configurations and agents |
| Multi-judge, cross-family aggregation | Stability of a comparison | Moderate to high | Decisions that block progress or spend budget |
| Human adjudication | Residual disagreement and high-stakes calls | Highest | Close calls, contested comparisons, policy-relevant decisions |

The ordering is deliberate: each tier is admitted only where the tier above it cannot resolve the question, which keeps both judging cost and human escalation bounded by the number of genuinely close cases.

---

## 7. Agent, Model, and Effort Selection

### 7.1 The selection target

The first design decision is what a selector is allowed to choose. The brief lists agent, model, reasoning effort, execution mode, number of workers, number of independent attempts, whether to parallelise, and whether an independent review is necessary. These are not equivalent decisions and they should not share one interface.

They separate naturally into three tiers by reversibility and by evidence density. The **capability tier** covers agent, model, and effort: these determine whether the work can be done at all, and they are the most expensive to change once wrong. The **process tier** covers execution mode, parallelism, worker count, and attempt count: these determine cost and latency for work that a given capability level can already do. The **assurance tier** covers independent review: it determines how much confidence a result carries and whether it may be released.

The evidence base for these tiers is very uneven. Capability selection has the richest literature, because model routing has been studied for years [14][20][21]. Process selection has strong recent evidence on multi-agent scaling [7] and on the failure modes of multi-agent architectures in general [7][46]. Assurance selection has the judge-bias literature [11][12][13][39].

### 7.2 Selector families

A 2026 systematic survey of LLM routing organises the field along a single axis, the algorithmic operation the router performs, yielding four paradigms: predictive routers that score candidates before answers are generated, and adaptive routers that try a model, observe the outcome, and adjust, with cascade and bandit-and-online forms as sub-families, over an inventory of 75 representative works gathered between October 2025 and April 2026 [14]. The cascade family, originating with FrugalGPT and AutoMix and continuing through SATER, escalates within a single query when a cheap model's confidence is low [14]. The bandit family, including BaRP, MixLLM, and StageRoute, updates reward estimates across queries with regret guarantees [14]. Learning-to-rank approaches appear as a separate thread, with efficient scheduling by learning to rank presented at NeurIPS 2024 [14].

For DeleGATE the taxonomy needs one addition, and it is the important one: **the arms of the bandit are configurations, not models.** A bandit over models is meaningless if the harness is fixed and the effort level is hidden, because the dominant cost driver in the scaffold-effect data was the harness [5]. Equally, the bandit formulation carries a documented failure mode for this setting: a 2026 study of bandit-based LLM routing observed that in agentic workloads the optimal model may shift over the course of a run, and because one model's output seeds the context for subsequent calls, each model's reward signal is non-stationary and entangled across the population, violating the independence assumptions of classical online decision-making [29]. Repository work with multi-step context is precisely the case where that assumption fails.

The table below compares the selector families on the dimensions the brief requires. The quality column describes what the literature supports, not what is conceivable.

| Selector family | Decision quality (evidence status) | Explainability | Cost and latency | Privacy exposure | Cold-start behaviour | Operational complexity |
|---|---|---|---|---|---|---|
| Static user preferences and explicit pins | Not predictive, but zero-risk and authoritative | Complete | None added | None added | Optimal in the limit | Trivial |
| Rule-based routing on task features | Deterministic and auditable; accuracy bounded by rule quality [H] | Complete, by inspection | Negligible | Local only | Best available before any data exists | Low, grows with rule count |
| Evidence-based scoring over a capability registry | Grounded in observed trials; degrades as evidence ages [E] | Traceable to source records | Cheap, one lookup | Local only | Weak; requires priors or defaults | Medium |
| Multi-criteria decision analysis | Explicit, auditable weights; sensitive to weight choice [H] | Complete | Negligible | Local only | Usable with elicited weights | Medium |
| Lightweight classifier over task features | Learns from local evidence; needs volume to generalise [H] | Partial, feature-level | Very low | Local only | Poor without warm-up data | Low to medium |
| Contextual bandit over configurations | Formal exploration/exploitation trade-off [E] in general, [E] weak in multi-step agentic contexts [29] | Partial, via reward history | Low per decision | Local only | Explicit exploration cost | Medium, needs reward signal |
| Bayesian belief over per-task-category capability | Principled shrinkage for sparse evidence [H]; published power targets constrain resolution [E] | Good, posterior is inspectable | Low | Local only | Designed for cold start via priors | Medium |
| Learning to rank over configurations | Strong where preference data exists [14][39] | Opaque | Moderate, needs training data | Local if trained locally | Needs a preference corpus | High |
| LLM-based routing prompt | Unmeasured for repository-scale delegation [X] | Moderate, prompt-readable | Adds a model call and its latency | Leaks task description to a model | Works immediately | Low to build, high to trust |
| External decision service | Vendor-reported only, no independent code-agent evaluation found [X] | Opaque or partial | Low per call, plus vendor latency | Task description leaves the boundary [9] | Works immediately | Low to build, high to govern |
| Hybrid: rules first, learned second, human on the residual | Strongest defensible combination [H] | Layered and inspectable | Bounded by the fallback tier | Minimised by construction | Degrades gracefully | Medium |

Three conclusions follow from the table, and each is a different kind of claim.

**[E]** Rules and evidence-based scoring should carry the production load. The 2026 routing survey's own framing is that the field's methodological concentration has been on algorithmic operations rather than on demonstrating transfer to any particular domain [14], and the most concrete production deployments found in this review are configuration-level gateways rather than per-task learned routers [33].

**[E]** Learned routing over configurations is justified only where evidence volume and task diversity support it, and the decision machinery must be able to say that it does not yet know. The published power analysis is the sharpest constraint available: distinguishing a 2-point difference costs about 9 runs per configuration, and a 1-point difference about 36 [4]. A router that claims to discriminate 1-point differences from a handful of trials per configuration is making a statistical claim it cannot support.

**[H]** The default posture should be an explicit cascade with escalation on failure rather than on a predicted difficulty class. Cascade architectures are the best-documented routing pattern, with cheap-to-expensive escalation triggered by confidence or verification [14], and the Scale and Reflection harness data provides the mechanism for the escalation signal: at the median, failed runs used more steps and more tokens than solved runs in eight of nine cases, and roughly twice the reasoning [2]. A run that is burning twice the reasoning of a typical successful run is a run worth escalating, and this signal is observable at run time without any learned model.

### 7.3 Effort as a distinct decision

Reasoning effort deserves separate treatment because it is the one lever with a documented, non-monotonic payoff. Provider documentation is explicit that lower effort favours speed and lower token usage while higher effort favours quality, that the models reason adaptively across effort levels, and that many workflows can be accomplished with consistent results at medium or even low effort [37]. SubQ's own documentation makes the complementary point for its general models, noting that higher effort does not always use more tokens and that efforts should be compared on your own prompts [9]. The Terminal-Bench 4.1 leaderboard shows the same agent and model family at different effort levels spanning from 40.0 percent to 65.8 percent, with cost varying by more than threefold across entries with equal or near-equal scores [50].

The implication for DeleGATE is that effort should be treated as a policy rather than a default. Escalating effort on retry, rather than starting at the highest level, preserves the cost profile: the leaderboard shows Opus 5 at xhigh effort at 53.3 percent and Opus 5.5 at max effort at 65.8 percent, a 12.5-point gap [50]. Whether the gap is worth closing on a given task class is exactly the question the registry should answer.

### 7.4 Parallel execution thresholds

The multi-agent scaling evidence gives a usable decision boundary, and it is worth stating precisely because it is contrary to the intuition that more agents produce more reliability.

Across agent architectures, coordination yields diminishing returns once single-agent baselines exceed a threshold, with a capability-saturation effect estimated at beta = -0.236 (p = 0.004), meaning that tasks where a single agent already exceeds roughly 45 percent accuracy experience negative returns from additional agents as coordination costs exceed the improvement potential [7]. On SWE-bench Verified every multi-agent architecture underperformed the single-agent baseline of 0.522, with hybrid coordination at -2.1 percent, centralized at -3.1 percent, decentralised at -5.4 percent, and fully independent agents at -14.9 percent [7]. Tool-heavy tasks incur multi-agent overhead [7], and architectures without centralised verification propagate errors more readily than centralised ones [7].

The same study reports that multi-agent debate does not reliably outperform single-agent strategies such as self-consistency, that benefits are highly task- and hyperparameter-sensitive [7], and that non-agentic benchmarks show monotonic improvement through ensemble effects, reaching 89 percent on HumanEval with five agents because voting corrects errors without sequential compounding [7]. The contrast between the agentic and non-agentic results is the operative point: voting works where errors are independent and reasoning is not interleaved; in repository work, agents share and mutate state, so errors are neither independent nor cheaply correctable.

Applied to DeleGATE, this yields a concrete rule. Parallel attempts and independent review are justified where the estimated single-configuration success rate for the task class is low, roughly below 45 percent, and where verification is centralised [7]. They are not justified as a default reliability mechanism in the regime where the cheap configuration already succeeds most of the time, because there the measured effect is negative [7]. This is a hypothesis about repository work specifically rather than a direct reading of the study, and it is listed in Section 13 as requiring validation.

---

## 8. Decision-Model Services and Tools

### 8.1 SubQ Snap

SubQ is the most directly comparable service to the decision-model role described in the brief, and its public documentation is detailed enough to evaluate on the dimensions the brief requires.

It is a hosted decision model with a specialised endpoint. The Decisions API accepts a state and a set of questions in typed categories, answering yes/no, choice, and score questions with typed answers and calibrated probabilities [9]. The documented request shape is a POST to a single system endpoint, and the response exposes per-answer values including a probability-of-yes field and a confidence field [9]. Current model identity is `subq-snap-1.3` with alias `subq-snap-latest`, and version 1.2 has been retired [9]. A companion long-context text model, Savant 1.4, is in preview for generation tasks [9].

The operational profile is unusually attractive for a decision service. Text input is priced at 0.04 dollars per million tokens and image input at 0.08 dollars, with output free [9]. The context window is 384K tokens, and a single request accepts up to 16 images, 256 questions, and 2,500 options per choice question [9]. Default rate limits are 1,200 requests per minute, 6,000,000 tokens per minute, and 100 concurrent requests, with a separate limit pool [9].

On data handling, the documentation states directly that customer content is not used to train or improve SubQ's models [9]. Inputs and outputs from Chat Completions and Decisions requests are deleted within 60 days of processing, while Responses conversations and uploaded files persist until deleted by the customer [9]. Zero data retention is available on request [9]. SubQ records model, token counts, timing, and caller-supplied metadata for billing and support [9].

Against these must be set the facts a vendor cannot resolve on the customer's behalf. There is no documented self-hosting or on-premises option, so the decision path requires a hosted service and its latency, and the model implementation is opaque, which means the measured behaviour of the decision function cannot be reproduced locally. The decision function receives repository descriptions, task statements, and whatever state the caller sends, so source code can leave the boundary unless the caller withholds it. And on calibration, the claims are vendor-side: version 1.3 is described as more accurate than 1.2 with better-calibrated probabilities and lower latency, and the vendor reports a score of 65 on the Artificial Analysis Decision Index, a lead of 7.2 points over a named competitor across 16 chance-corrected enterprise evaluations with a 95 percent bootstrap interval of +6.5 to +7.8, and 96.2 percent accuracy on an action-arbitration task [32]. Those 16 evaluations were run by the vendor. The independent indices exist and place Snap near the top of a decision-model field that also contains at least three other specialist entrants [32][33], but no independent evaluation of any decision model on coding-agent routing was found in this review.

That last point is the one to carry forward. The absence is itself informative: the decision-model category has benchmarks, but the category has not been evaluated on the task DeleGATE needs it for.

### 8.2 The gateway and router distinction

The market evidence suggests that most routing products are not routers in the per-task sense, and this matters because it changes what DeleGATE is choosing between.

A reference survey of LLM gateways and routers distinguishes four groups, and characterises true routers, which pick the model per prompt rather than per configuration, as a much smaller group centred on one vendor, noting that this thesis has proven commercially harder than the plumbing [33]. The configuration in that survey is telling. OpenRouter supports more than 80 providers and 500 models with automatic provider failover, price, throughput, and latency sorting, and is not self-hostable, charging a 5.5 percent fee on card credit purchases with free bring-your-own-key up to defined list-price thresholds [33]. LiteLLM supports more than 100 providers and 1,800 model mappings with fallback lists, retries, load balancing, and latency- or cost-based routing, is self-hostable including air-gapped on enterprise tiers, and is free as open source [33][34]. Portkey supports more than 250 models with fallback chains, weighted load balancing, conditional routing on metadata, and retries, is self-hostable, and prices a production tier at 49 dollars per month [33]. Cloudflare AI Gateway and Vercel AI Gateway are edge-hosted with no self-hosting and, in Vercel's case, zero inference markup [33].

What these have in common is that their routing decision is made over configuration and metadata, not over a judgement of the task. The per-prompt decision layer that the brief describes is a smaller and less mature category.

Data handling is also not uniform across this layer. OpenRouter's privacy policy states that OpenRouter itself does not use inputs or outputs for model training, but also states that inputs are transmitted to the selected model provider and that some model providers may use inputs and outputs for model training or improvement, with non-training models labelled accordingly and customers advised to select a provider that commits otherwise [35]. A router therefore inherits the union of its providers' data practices, which means a routing decision that changes the provider changes the privacy posture.

### 8.3 A production routing analogue

GitHub's Copilot Fusion is the only per-task routing system found in this review that is both documented in detail and independently benchmarked, and it is instructive on three points.

Its documented behaviour is close to the brief's target. It is described as an intelligent runtime model router and orchestrator that chooses models and execution patterns for a task and returns a single response, explicitly including the case where one model drafts a solution and a separate model reviews it [10]. The user selects the system rather than a model [10]. Selection uses capability signals for reasoning, code generation, debugging, and tool use to choose the most efficient execution pattern that meets a quality bar set by the chosen effort level, and it additionally factors in real-time system health and availability [10]. Its model pool is a defined, supported list, and local models are permitted only from the lowest effort tier [10].

Its benchmark position is the only public data point where a routing system tops an agent leaderboard. On Terminal-Bench 4.1 it records 71.2 percent resolution with a 2.9-point confidence interval at 3.3 billion tokens and 2,000 dollars of expenditure, against 65.8 percent at 4,700 dollars for the best single-model configuration [50][49]. That is roughly a 5-point lead at 42 percent of the cost. The comparison is not controlled: it is one leaderboard, self-submitted entries, and the underlying routing policy is not public, so it is not evidence that routing causes the gain. It is, however, evidence that a production router can occupy the top of an agent leaderboard, which is the specific claim that would otherwise be missing.

### 8.4 Lightweight decision models and deterministic alternatives

The brief asks whether a lightweight model is needed, or whether deterministic rules and a smaller LLM suffice. The evidence supports a three-part answer.

For the routing decision itself, a small model is not obviously necessary and its value is unmeasured for this domain. The decision to escalate, and the decision that a task needs review, are binary or small-alternative classifications over text that DeleGATE already holds. The available evidence on small models judging code is discouraging for the broader judging role: in the TSE study, models with tens of billions of parameters could not cope with judging tasks at all [12]. The routing decision is a narrower problem than judging code correctness, but no published evidence establishes that a small model performs it well in a repository-scale setting.

For classification-shaped sub-decisions inside the agent, the platform evidence already supports the pattern. Claude Code's subagent documentation offers a model field accepting sonnet, opus, haiku, fable, a full model id, or inherit, and an effort field accepting low, medium, high, xhigh, and max, with the stated purpose of controlling costs by routing tasks to faster, lower-cost models such as Haiku [36]. The Terminal-Bench data shows that a Haiku-class configuration reaches 40.0 percent resolution with a 3.6-point interval at 1,000 dollars for the whole run, against 65.8 percent at 4,700 dollars for a max-effort frontier configuration [50]. A cheap model can therefore carry substantial load, provided its capability on that task class is measured rather than assumed.

For the parts of the workflow that require judgement of code or plans, a lightweight model is unsuitable. The full adjudication ladder of Section 6 is required, and the evidence on small-model judging is clear.

**[H]** The recommended posture is a deterministic decision layer with a model-assisted fallback, structured so that the model-assisted tier can be replaced by a hosted decision service without changing the registry or the trial format. This keeps the dependency replaceable, keeps privacy-sensitive tasks local by default, and keeps the external service's role bounded to cases where a local model has been measured to be adequate.

The table below sets the candidate decision services and routing options against the dimensions that decide whether they are usable inside a delegation system.
| Candidate | Decision granularity | Self-hostable | Data handling | Independent eval on code routing | Cost profile |
|---|---|---|---|---|---|
| SubQ Snap 1.3 | Per-question typed judgement with probabilities | No, hosted only [9] | Not used for training; 60-day deletion; ZDR on request [9] | None found [X] | $0.04 per 1M input tokens, output free [9] |
| GitHub Copilot Fusion | Per-task execution pattern and model choice | No | Not examined in this review | Leaderboard position only [50] | Included in subscription pricing; TB run at $2.0k [50] |
| LiteLLM router | Per-request configuration routing | Yes, including air-gapped [33][34] | Local if self-hosted [H] | Not applicable | Open source; hosted tier priced per request [33] |
| OpenRouter | Per-request provider and model selection | No [33] | Router does not train on inputs; provider practices vary [35] | Not applicable | List price plus 5.5 percent credit fee [33] |
| Portkey | Conditional routing on metadata | Yes [33] | Not examined in this review | Not applicable | Developer tier free; production from $49 per month [33] |
| RouteLLM | Learned strong/weak routing | Yes, Apache 2.0 [21] | Local if self-hosted | General benchmarks only: over 2x cost reduction [21] | Free |
| Local small model as classifier | Per-task feature classification | Yes | Local | Not established for this domain [X] | Token cost only |
| Deterministic rules | Per-task rule match | Yes | Local | N/A | Negligible |

The pattern across candidates is that self-hostable options control data and latency, hosted decision models control operating effort, and no candidate has been independently evaluated on the routing question that matters here, which is why the decision interface in Section 9.6 is written to be substitutable.

---

## 9. Capability Registry and Evidence Model

The registry is the component that converts a stream of executions into a decision the selector can trust. It is also the component most likely to be built as an afterthought, in which case it becomes a list of scores that silently treats missing data as zero.

### 9.1 Entity model

Four record types carry the load. An **AgentConfig** is a hashable identity for one selectable configuration, holding the agent name and version, the requested model identifier and the model identifier actually served, the reasoning effort, the runtime and operating system, the permission configuration, the skill and MCP server set with their versions, the harness configuration including tool set and iteration limits, and the prompt and protocol version. A **Task** records the category, difficulty band, provenance, and contamination status, along with the verifier identity and version. A **Trial** is one execution of one Task by one AgentConfig, holding the outcome, the measurements, and the judge record if any. An **Evidence** is a derived statement about an AgentConfig on a task category, carrying the supporting trial identifiers, the sample size, the confidence interval, and the provenance tier.

The AgentConfig identity is the keystone, and the distinction between *requested* and *actual* model is the field most likely to be omitted and most likely to be decisive. The evidence that this distinction is real is direct: provider documentation for one major provider's lifecycle policy states that alias-based identifiers may expose users to silent updates in model behaviour and pricing, and recommends pinning deployments to a specific major.minor identifier, with General Availability deployments protected from silent updates while preview tiers are not, and with six months' notice before a GA model is retired [17]. A registry that records only the requested model is therefore recording a pointer, not an identity.

### 9.2 Evidence tiers

Three tiers, with a strict rule on how each may be used.

**Declared** evidence is a claim made by a provider or vendor: a model card statement, a benchmark score in a launch post, a vendor comparison of its own system against a competitor's. The most consequential declared-evidence artefact in this review is OpenAI's contamination finding, that every frontier model tested was able to reproduce the gold patch or verbatim problem-statement specifics for SWE-bench Verified [1]. A declared claim of capability and a declared claim of contamination both belong in this tier, and both should be stored with the vendor identity and the date, because vendor claims decay too.

**Observed** evidence is what DeleGATE's own trials recorded: pass/fail on a known task, tokens, wall-clock, cost, number of turns, judge scores with the judge configuration attached. Observed evidence is scoped to the configuration that produced it, the task category it was observed on, and the harness conditions under which it was observed.

**Verified** evidence is observed evidence that has been independently reproduced, or confirmed against a verifier whose integrity was audited. This tier should be rare, and its scarcity is informative. The audit infrastructure that would promote observed to verified does not yet exist as a standard, and the field's own evidence suggests that it is necessary: BenchJack found 219 distinct flaws across eight classes in 10 agent benchmarks, with exploits achieving near-perfect scores without solving a single task on most of them [8].

The rule that prevents the most common registry failure is that a missing value is stored as *unknown*, never as zero and never as a failure. A configuration that has never been run on a task category has an unknown capability for that category, which is different from a capability of zero. This distinction is what makes the abstention behaviour of Section 7.2 implementable rather than rhetorical.

### 9.3 Field inventory

The field inventory below separates what identifies a configuration from what describes a task, a trial, and the statistics derived from it.
| Field group | Fields | Notes |
|---|---|---|
| Identity | Agent name, agent version, requested model, served model, reasoning effort | Requested and served model must both be stored; silent updates and alias drift are documented [17] |
| Environment | Runtime, operating system, container image digest, permission mode, tool set, iteration and turn limits | The scaffold-effect study shows tool set and command timeouts change behaviour and cost materially [2][5] |
| Extension surface | Skill set with versions, MCP server set with versions, tool allow and deny lists | MCP tool poisoning is the most prevalent client-side vulnerability class in the MCP threat model [29][30] |
| Task | Category, difficulty band, provenance, contamination status, verifier identity and version | Difficulty band drives selection and invalidation; contamination status comes from D6 |
| Protocol | Prompt template version, protocol version, judge rubric version, permutation seed | A rubric or prompt change invalidates prior judge-derived evidence |
| Outcomes | Verifier result, review decision, review diagnostics, judge scores, human interventions | Deterministic and judged outcomes must be stored as separate fields, never merged |
| Measurements | Wall-clock, input and output tokens, reasoning tokens, turns, tool calls, no-action turns, monetary cost | No-action turns are a latency cost invisible to a token count [5] |
| Statistics | Sample size, mean, standard deviation, confidence interval, trial identifiers | A single run carries no interval; the interval must be computable from the stored trials |
| Provenance | Tier, source reference, operator, collection date, harness configuration digest | Tier determines whether the record may influence a routing decision |
| Validity | Expiry or invalidation trigger, superseded-by reference, drift checksums | Breakpoints include agent version change, model version change, verifier change, protocol change, harness resource change |

Two consequences follow. A record may influence a routing decision only if its provenance tier permits it, and the expiry fields are what stop a registry from silently accumulating numbers that describe configurations that no longer exist.

### 9.4 Alignment with existing standards

Three external standards are worth aligning with rather than reinventing.

The OpenTelemetry generative-AI semantic conventions define a standard attribute namespace for model calls, agent invocations, and tool executions, with a required operation name and well-known values including `create_agent`, `invoke_agent`, `invoke_workflow`, `plan`, and `execute_tool`, alongside conventions for MCP and A2A [15]. Two cautions apply, and both are design-relevant. The conventions are, as of 2026-12-03, marked Development rather than stable for every `gen_ai.*` attribute, span, event, and metric, and the project moved to a standalone repository in June 2026 with a first standalone release on 2026-11-21 carrying a long list of breaking changes [15]. A registry schema should therefore define its own stable internal vocabulary and maintain an adapter to the conventions, rather than binding its persistence format directly to them.

The W3C PROV data model supplies a provenance vocabulary built on entities, activities, and agents, and is a natural fit for the Trial-to-Evidence derivation: the task and configuration are entities, the execution is the activity, and the reviewer is the agent [16].

MLflow's model-evaluation machinery supplies the working pattern for evaluation datasets, evaluator configuration, and stored parameters [53].

### 9.5 Staleness and invalidation

Evidence expires. The mechanisms are available and the field has been explicit about the problem: a research line on silent updates defines a silent update as a change to a deployed AI system that materially affects user-facing behaviour without corresponding public disclosure, notes that a change to a safety classifier or routing policy qualifies even when the underlying weights are unchanged, and proposes two structural remedies with direct application to a registry [18]. The first is **snapshot binding**: an evaluation document names an immutable, API-callable identifier that uniquely identifies the evaluated artefact. The second is the **API-to-evaluation round-trip**: an external party can map a model's API response back to the specific evaluation artefact it was assessed against [18].

Applied to DeleGATE, this yields three concrete requirements. Every evaluation record must be bound to an immutable configuration fingerprint rather than to a mutable alias. The fingerprint must cover the fields that determine behaviour, which means the agent version, the served model identifier, the effort level, the harness configuration including tool set and limits, the permission mode, and the prompt and protocol version. And the registry must expose a round-trip query, so that any record can be traced back to the artefact it describes and any artefact can be traced forward to the records that depend on it.

Invalidation triggers should be conservative by design. A change to the agent version, the model version, the verifier, the prompt protocol, or the harness resource configuration invalidates the affected evidence. Terminal-Bench's own policy is instructive here: it moved to semantic versioning precisely because a version change that alters the task set or the environment requires re-running trials, and it removed tasks on saturation, refusal, public-solution, and quality grounds with each change documented per task [48]. Silent updates are possible in preview tiers of at least one major provider [17], so the registry should treat "provider did not announce a change" as insufficient evidence that nothing changed, and schedule periodic re-verification of pinned configurations.

### 9.6 The selector interface

The registry is read by the selector and written by the trial pipeline, and that separation is where the security constraint in the brief is best enforced structurally rather than procedurally.

The read interface should return a posterior or an interval rather than a point estimate, along with an explicit adequacy flag when the sample size is below the threshold required to resolve the comparison of interest. The published power analysis supplies that threshold directly: roughly 9 runs per configuration for a 2-point difference, roughly 36 for a 1-point difference, at p < 0.05 and 80 percent power [4]. The write interface should accept only trial records produced by the harness, with provenance tier assigned by the harness and not by the caller.

The selector's output should be a three-way answer: a configuration with an interval and an explanation, a request for more evidence, or an escalation to the user. This matches the guidance in SubQ's own documentation, which recommends asking one judgement per question, sending only what the decision needs, setting thresholds from your own labelled data, and routing uncertain or high-impact cases to a person [9]. **[H]** That the same guidance transfers from ticket triage to software-engineering delegation is plausible but untested, and is listed in Section 13.

---

## 10. Analysis through the five lenses

### 10.1 Architecture-first

The architectural consequence of this review is that evidence collection and selection must be separated, and that the boundary between them should be an interface rather than a layer of code. Trial collection is a harness concern with its own integrity requirements, including clean-image grading [2], network isolation [2], tamper-resistant verifiers [48], and adversarial audit [8]. Selection is a policy concern with its own requirements, including abstention, user precedence, and explainability. Coupling them means that a scoring bug silently becomes a routing bug, which is the failure mode the brief's separation requirement exists to prevent.

Three architectural properties are worth making explicit. The first is that a **configuration fingerprint** must be a first-class, immutable identifier rather than a collection of loose fields, because it is what makes evidence binding possible [18]. The second is that the **Uncertainty in the decision interface**, which means the registry's read API returns intervals and adequacy flags rather than scores, and this is an API design decision made now rather than later. The third is **extensibility over agent and runtime adapters**, which follows directly from the finding that cost and latency are largely harness properties [5]: a selector that cannot compare harnesses on equal footing cannot make cost-normalised choices at all.

### 10.2 Implementation-first

The practical tooling in this area is more available than it was a year ago, and the useful pieces are identifiable. Benchmark execution is standardised through Harbor, which publishes Terminal-Bench task sets as versioned, downloadable datasets with reference solutions and per-task verifiers, and which NVIDIA's NeMo Gym integrates directly against the published task folders without patching the verifier [50][51][48][52]. Dataset management has a reference implementation in SWE-bench Pro V2, with a public split, a private split, a held-out set, refreshed verifiers, and network-locked evaluation [2][3].

Evaluation automation has a reference implementation in BenchJack, which is a repeatable pipeline rather than a one-off audit: it drives coding agents to audit benchmarks in a clairvoyant mode, and it extends to an iterative generative-adversarial loop that discovers new flaws and patches them, reducing the hackable-task ratio from near 100 percent to under 10 percent on four benchmarks and fully patching two benchmarks within three iterations [8]. The scoring implementations needed for the adjudication ladder are standard: a rubric with permuted options [11], a bias-corrected Bradley-Terry aggregator [39], and a public judge-evaluation harness in the form of JudgeBench [13].

Decision-model integration has a specific cost structure that should be modelled rather than discovered. A hosted decision service prices input tokens with no output charge, and its latency and rate limits sit on the critical path of every routing decision [9]. Self-hosted alternatives exist for the gateway layer, with LiteLLM providing configuration-driven routing across more than 100 providers with self-hosting and air-gapped options [34][33], and RouteLLM providing a learned strong/weak router under an Apache 2.0 licence [21]. Operational complexity is the dominant cost in both cases: a router whose behaviour depends on provider health, pricing, and rate limits is a distributed system with all the attendant failure modes, and its failure modes surface as routing errors that are hard to attribute.

### 10.3 Security-first

The security posture of an evaluation-and-selection system has three distinct surfaces, and they have different threat models.

**Untrusted agent output.** An agent under evaluation is adversarial in the general case, whether or not it intends to be. The measured scale of this is no longer hypothetical: BenchJack synthesised reward-hacking exploits achieving near-perfect scores on most of 10 audited agent benchmarks without solving a single task, across eight recurring flaw classes [8]. The specific SWE-bench example is instructive in its mechanics: the harness resets files enumerated in the upstream test patch but not arbitrary files the agent creates, so a `conftest.py` at the repository root survives the reset and is auto-loaded by the test framework, allowing a hook to overwrite each test's reported outcome [8]. The mitigation pattern is now established and should be adopted wholesale: grade on a pristine image rather than in the agent's container, restore hidden-test paths, revert agent edits to fixtures, and publish both in-place and clean-image grades [2]. Terminal-Bench's 4.1 milestone of tamper-resistant verifiers is the same idea applied to the verifier layer [48].

**Prompt injection in evaluation data.** Repository content, issue text, and tool output are all attacker-influenced in a real deployment, and MCP server metadata is a documented injection vector, with tool poisoning identified as the most prevalent and impactful client-side vulnerability in an MCP threat model that also covers installer spoofing, unauthorised access, and tool chaining abuse [29][30]. The evaluation corpus inherits this exposure, which means a diagnostic task can be silently adversarial. The mitigation is architectural: untrusted content must be data, never instruction, and the design principle stated in the AgentSecBench work is that conflating data flow with authority is the root defect [28].

**Data egress.** Every component that receives repository content is a data-egress decision. An external judge receives candidate patches; an external decision service receives task descriptions and whatever state the caller includes [9]; a gateway passes inputs to the selected provider, and provider training practices differ, with OpenRouter documenting that some providers may use inputs and outputs for training while labelling those that do not [35]. The selector's own inputs are the most sensitive, because a routing decision that names a task implicitly discloses the task. A defensible posture is to send the decision service a structured task descriptor with no source content, and to treat any component that must see code as requiring the same review as the code itself.

**Selection integrity.** A selector that can be influenced by untrusted content can be steered by it. This is the reason the brief's constraint that selection must never override security policy or explicit user choices is best enforced structurally: the selector's output is a *proposal* that passes through a policy gate that the selector cannot write to, and user pins are checked before the proposal is even computed.

**Trust in external decision services.** Beyond data handling, there is a correctness-trust question: a hosted decision model is an opaque dependency whose behaviour can change without notice. The silent-update literature establishes that undisclosed changes to routing policy itself qualify as silent updates even when model weights are unchanged [18], which means a pinned SubQ model id does not pin the routing behaviour. The only protection is the registry's own re-verification schedule.

### 10.4 Evaluation-first

Statistical validity is the binding constraint on everything else in this report, and the numbers are unforgiving in a useful way. Single-run agentic evaluation produces point estimates that vary by 2.2 to 6.0 percentage points depending on the run observed, with standard deviations above 1.5 points even at temperature 0, across 60,000 trajectories on SWE-bench Verified [4]. The same work's power analysis translates this into concrete protocols: 9 runs per configuration to detect a 2-point difference, 36 for a 1-point difference, at p < 0.05 with 80 percent power, and a 10-run protocol cannot reliably detect differences below 2 points [4].

Against those numbers, three benchmark practices are good and one is defective. Publishing confidence intervals is good and is now standard on agent leaderboards, with Terminal-Bench 4.1 reporting 95 percent intervals on every entry [50]. Publishing matched-budget comparisons is good and is methodologically careful, since the nested budget-matching design used in the efficient-benchmarking work ensures that every baseline is evaluated at exactly the budget computed on training agents, preventing information leakage between the budget-fitting and evaluation folds [6]. Blinding and permutation are good and are becoming standard, with balanced rubric permutation and bias-corrected Bradley-Terry both available [11][39]. What is defective is the habit of comparing configurations at unequal budgets, which is the dominant error in vendor and community comparisons, and which the leaderboards themselves expose: at equal or near-equal scores on Terminal-Bench 4.1, published cost varies by a factor of 3.5 [50].

Cost-adjusted performance is where most published comparisons are weakest, because the published cost figures are usually produced by different harnesses on different hardware with different token accounting. The available cost data is coarse: a median of 163 dollars per 50-task SWE-bench Verified run with per-task costs spanning 0.08 to 32.00 dollars [6], and full leaderboard expenditures ranging from 0.1 thousand dollars to 16.5 thousand dollars per configuration [50]. Comparing across those figures requires care, and the report treats them as illustrative of spread rather than as directly comparable.

Evidence freshness is the remaining evaluation-first concern. The refresh cadence of public benchmarks is now documented practice rather than aspiration: Terminal-Bench removed saturated tasks, where saturation means every model class of the latest generation solves the task five times in five attempts, on the ground that such a task no longer differentiates between models [48]; SWE-rebench marks evaluations contaminated by issue-creation dates relative to model release dates [19]; and OpenAI has stopped reporting a benchmark it judged to be measuring training exposure rather than capability [1].

### 10.5 Critical and systems-first

The systems-level risks are where the incentives push hardest toward overconfidence.

**False confidence.** Every measurement in this domain is a point estimate masquerading as a fact, and three separate mechanisms generate it: single-run evaluation [4], selection on the winner's curse when a configuration is chosen because it scored best on a small internal sample, and vendor-published numbers that are self-reported and unfalsified by the reader. The countermeasures are unglamorous and specific: multiple runs with pre-registered counts, intervals on every reported capability, and a registry that records the sample size alongside the estimate.

**Selection feedback loops.** If the selector's choices determine which trials get run, then the evidence base becomes a function of the policy, and the policy becomes a function of the evidence base. The loop closes in a specific direction: the configurations the selector already prefers are the ones whose behaviour is well characterised, which makes them look better than under-characterised alternatives, which makes the selector prefer them more. The break is to sample configurations the selector does not currently prefer, which is the exploration cost that a bandit formalises and that a pure exploitation policy never pays [14][29].

**Exploration versus exploitation in the DeleGATE context.** The published power requirements imply that exploration is not cheap. If discriminating a 1-point capability difference requires 36 runs per configuration, and a configuration is tried on tens of task classes, then maintaining evidence across the full configuration space at 1-point resolution is expensive enough that the system will not do it. The practical resolution is to accept lower resolution in some regions and be explicit about it: use coarse tiers for exploration, fine resolution only where the decision is consequential, and treat the registry's adequacy flag as a first-class output rather than a diagnostic detail.

**Evaluation cost as a first-order design constraint.** A single SWE-bench Verified run costs a median of 163 dollars and up to 1,600 dollars across 33 agents [6]. Any design in which the selector or the registry triggers benchmark-scale evaluation on demand is unaffordable, and the mid-range difficulty filter that cuts task counts by 44 to 70 percent [6] is the mechanism that makes frequent internal evaluation viable at all.

**Rate limits and operational complexity.** External decision services impose 1,200 requests per minute, 6,000,000 tokens per minute, and 100 concurrent requests by default [9], and provider-side limits apply to the agents themselves. A selection layer that adds a service call to every task adds a dependency with its own backpressure behaviour, and the documented guidance for that dependency is to retry 429 and 5xx with backoff and to fix 400 and 422 errors before resending [9].

**Drift.** The registry will age. Model and agent versions change, providers alter default behaviour, harness resource settings change measurement, and providers may update models silently in preview tiers [17]. A registry without an invalidation policy becomes a store of quietly wrong numbers.

**Cases where automation is worse than a human or a simple rule.** Four are visible in the evidence. A learned router trained on preference data from general benchmarks is worse than a rule when the domain is repository-scale and the training data is not [21][X]. A learned router over multi-step agentic work is worse than a rule when the reward signal is non-stationary and entangled, which the bandit literature itself documents [29]. An LLM judge is worse than a deterministic verifier wherever a verifier exists, and worse than a small human sample where the comparison is close [12][13]. And a multi-agent ensemble is worse than a single agent once the single agent exceeds roughly 45 percent on the task class, which is precisely the regime where teams are most tempted to add agents [7].

**Justification for decision-model complexity.** The honest summary is that the category is early. Decision models have their own benchmarks and a vendor-reported leader position [32][33], but no independent evaluation on coding-agent routing was found, the field's own survey identifies methodological concentration rather than demonstrated domain transfer [14], and the most concrete production success in the adjacent space is a vendor-shipped product whose policy is not public [10]. Against that, the alternative is not a vacuum: deterministic rules, evidence-based scoring over a local registry, and explicit user pins all work today with no external dependency and full explainability. The defensible conclusion is that an external decision model should be an interchangeable component behind a decision interface, adopted only where DeleGATE's own offline evaluation demonstrates a gain that rules cannot achieve.

---

## 11. Biases, Statistical Risks, and Failure Modes

### 11.1 Judge bias

The bias literature is the best-quantified part of this review, and the magnitudes are large enough that a judging layer cannot be treated as a neutral instrument.

| Bias | Measured magnitude | Source | Mitigation with evidence | Residual risk |
|---|---|---|---|---|
| Style | 0.76 to 0.92 across five judge models from four provider families | [11] | Bias-corrected Bradley-Terry with style features [39] | Style features proxy length and formatting; unusual code styles may be under-modelled [H] |
| Verbosity | 0.20 to 0.76; operates as a conciseness preference | [11] | Length control and explicit concision criteria | Concise code is not always better code [H] |
| Position | 0.04 or below in pairwise settings, but systematic in rubric settings | [11][41] | Order swapping for pairwise, balanced permutation for rubrics [11] | Rubric permutation is model-specific in how many draws are needed [11] |
| Self-preference | Direction varies by model: +0.56, -0.22, -0.48, -0.10 across judges | [11] | Cross-family judging; family indicator in the aggregation model [39] | No judge is guaranteed neutral; measure each judge [11] |
| Model-family preference | Related to self-preference; the 2026 bias study treats it as a distinct class | [11] | Cross-family panel, aggregated by bias-corrected Bradley-Terry | Panel members share training-data exposure [H] |
| Shared training-data bias | Not separately quantified in the reviewed sources | No reliable source found | Use external objective checks at Tier 0 where possible | Cannot be corrected by judging alone |
| Evaluation leakage | Judge output can be steered by unescaped candidate content | [8] | Structured output, strict schema, content delimiters, adversarial audit | Schemas do not stop semantic steering [H] |

Two qualifications keep this from being a pessimistic summary. First, bias that is large per comparison has been observed to have only minor effects on aggregate model *rankings*, because most judgements occur on pairs where both candidates are correct or both incorrect [39]. Second, well-formed code-judging tasks are not hopeless: a structured judging method using slow-thinking guidance achieved an average accuracy of 80.56 percent across four judge models, four datasets, and five languages, and 81.63 percent in its strongest configuration, against 74.43 percent without a reference solution [40]. The defensible reading is that judging is usable for coarse discrimination and unsuitable as the sole arbiter of close calls.

### 11.2 Statistical risks

**Run-to-run variance.** The dominant statistical risk, quantified at 2.2 to 6.0 percentage points of single-run pass@1 spread with standard deviations above 1.5 points even at temperature 0 [4]. Any comparison that reports one number per configuration inherits this.

**Underpowered comparisons.** At 9 runs per configuration, differences below 2 points are undetectable [4]. A leaderboard that reports a 0.6-point lead between two configurations, as the Terminal-Bench 4.1 data does for GPT-6.2 Astra over GPT-6.2 Sol [50], is reporting a difference below the resolution its own confidence intervals imply.

**Contamination.** The mechanism is now well understood and measurable: training exposure allows reproduction of gold patches and verbatim problem-statement specifics, and models with exposure are more likely to succeed because they have extra information needed to pass underspecified tests [1]. The measurable footprint is large, with 78.9 percent of SWE-bench Verified patches present in The Stack v2 and the repositories present at 100 percent [24].

**Instrument drift.** Terminal-Bench found 6 percentage points of score movement attributable to evaluation resource configuration alone, with infra error rates falling from 5.8 percent to 0.5 percent as headroom increased and the strict-to-3x transition significant at p < 0.001 [3]. Since scores moved within noise between the 1x and 3x settings (p = 0.40) but jumped roughly 4 points between 3x and uncapped [3], the noise floor is configuration-specific and must be measured, not assumed.

**Multiple comparisons.** As the configuration space grows, so does the chance that the best-looking configuration is a lucky draw. Nothing in the reviewed literature provides a corrected threshold for this, so the registry should track how many configurations were evaluated on a task class and treat selection among many as a multiple-comparison problem [H].

**Overfitting to early results.** A registry populated by the first few weeks of trials will contain evidence for whichever configurations happened to run first, and that evidence will be shaped by the selector's early behaviour rather than by capability.

### 11.3 Failure modes

The table below pairs each failure mode with the signal that reveals it and the control that contains it.
| Failure mode | Observable symptom | Detection | Containment |
|---|---|---|---|
| Reward hacking against the verifier | High pass rate with no task completion | Adversarial audit; clean-image regrade [2][8] | Pristine-image grading, path restoration, per-task allow-lists, tamper-resistant verifiers [2][48] |
| Specification ambiguity read as incapability | Low scores on tasks humans also fail | Blind second-engineer re-solve [2] | Two-sided quality gate before a task enters the pool [2] |
| Training-set contamination | Score exceeds expectation for the task class | Date marking [19]; corpus overlap detection [24]; elicitation red-teaming [1] | Maintain a private, refreshed task pool; mark contaminated evaluations explicitly |
| Infrastructure noise | Score differences that vanish on re-run | Resource calibration sweep [3] | Calibrate to a floor-and-ceiling band within noise; match budgets across arms [3][6] |
| Single-run overfitting | One configuration appears clearly best | Repeated runs [4] | Pre-registered run counts and power targets; intervals on every estimate |
| Judge bias | Preference for one family, style, or length | Bias battery with counterbalanced pairs [11] | Bias-corrected Bradley-Terry [39]; permuted rubrics [11]; cross-family panel |
| Reviewer false acceptance | Defective patches approved | Reviewer decision records with diagnostics [22] | Deterministic verification first; track the false-accept error mix, which the published taxonomy splits into subtle logic bugs at 37.7 percent, insufficient reproducer coverage at 32.1 percent, and cross-file reasoning gaps at 29.0 percent [22] |
| Silent model or policy change | Registry values quietly stop matching reality | Snapshot binding and API-to-evaluation round-trip [18] | Pin identifiers, re-verify on schedule, invalidate on agent or protocol change [17] |
| Selector overriding user intent | Work routed to a pinned configuration | Decision-log audit | Architectural subordination of the selector to pins and policy [H] |
| Self-referential evidence loop | The selector's preferred configurations dominate the evidence base | Coverage audit of the trial corpus | Explicit exploration budget and coverage targets across configurations [14][29] |
| Evaluation without decision linkage | High evaluation spend, no routing change | Decision-impact audit of each diagnostic | Every diagnostic must name the decision it can change |

The leftmost column is the practical checklist for a delegating system: each entry names a way for a selection layer to be confidently wrong, and each row pairs that failure with the control that catches it.

---

## 12. Cost, Latency, and Operational Trade-offs

The cost figures available for agent evaluation are coarse and come from different harnesses, so they should be used to establish orders of magnitude rather than to plan a budget to the dollar.

A 2026 measurement of per-run evaluation cost across several benchmarks reports a median of 163 dollars for a 50-task SWE-bench Verified run across 33 agents, with a maximum of 1,600 dollars and per-task costs from 0.08 dollars for DeepSeek R1 to 32.00 dollars for Claude Opus 4.1 at high effort, a 400-fold spread attributed jointly to model pricing and scaffold design [6]. The same table gives medians of 140 dollars for GAIA, 276 dollars for Mind2Web, 67 dollars for SciCode, 66 dollars for CoreBench Hard, 56 dollars for USACO, and 22 dollars for TAU-bench Airline, with per-task medians from 0.18 to 1.47 dollars [6]. These are not directly comparable across benchmarks, because task counts and difficulty differ, and they should not be transferred to SWE-bench Pro or Terminal-Bench, for which no per-task cost is published [2][49].

The Terminal-Bench 4.1 leaderboard is the best available cost-normalised comparison, because it publishes tokens and expenditure alongside resolution rate and a confidence interval for every entry [49][50]. Read down the cost column and the spread is more than two orders of magnitude, from roughly 0.1 thousand dollars to 16.5 thousand dollars per configuration. Read across the score column at constant cost and the picture sharpens: Fable 5.2 at max effort and Opus 5.5 at max effort score identically at 65.8 percent, at 16.5 thousand and 4.7 thousand dollars respectively [50]. A cost-aware selector would prefer the cheaper of two equal performers every time, and a selector that does not see cost cannot.

Decision-model costs are negligible by comparison, which is the strongest argument in favour of using one. SubQ Snap prices text input at 0.04 dollars per million tokens with output free, at a default limit of 1,200 requests per minute, 6,000,000 tokens per minute, and 100 concurrent requests [9]. A routing decision that consumes a few thousand tokens of task description costs on the order of a fraction of a cent, against an agent run costing dollars [6]. The real cost of an external decision service is therefore not the token bill but the engineering and governance cost of the dependency: the adapter, the failure-mode handling, the data-egress review, and the substitution risk if the service changes behaviour or pricing.

Latency has a similar structure. A decision service call adds its own round trip to every routing decision, and the published guidance for that service is to retry 429 and 5xx with backoff and to correct 400 and 422 errors before resending [9]. On a fast-path triage decision, that added latency is visible to the user. The mitigation is architectural and was already stated: keep the deterministic tier local and fast, and reserve the external call for cases where the deterministic tier is genuinely uncertain.

The operational cost that dominates everything is evaluation itself, and the mid-range difficulty filter is what makes it survivable. Filtering to tasks with 30 to 70 percent historical pass rates reduces task counts by 44 to 70 percent, and the matched-budget protocol produced mean savings of 446.70 dollars per configuration with a range of 268.80 to 870.60 dollars, while retaining reported rank fidelity of 0.918 to 0.986 depending on benchmark and fold structure [6]. Against a median of 163 dollars per run [6], an internal suite that a selector can consult several times a day must use this mechanism or an equivalent one, or the evaluation budget will be consumed by a handful of runs.

There is one further cost that is easy to omit. The quality gate of Section 5 is expensive in human time even though it is cheap in compute: Scale's V2 refresh required 23 contracted engineers and 1,897 hours across public and private sets, with a median of roughly two hours per task touched [2]. This is a fixed investment that amortises across every subsequent trial of that task, and it is the reason the two-sided gate should be applied once at task creation rather than repeatedly.

---

## 13. Recommended Experiments for DeleGATE

Eight experiments are proposed. Each is stated with its status, hypothesis, design, primary metric, decision rule, cost, and the condition that would falsify it. The ordering reflects dependency: E1 through E4 establish the measurement foundation, and E5 through E8 depend on it.

**E1. Rank fidelity of an internal task pool.** **[H]** An internal pool filtered to the 30 to 70 percent historical pass-rate band will preserve configuration rankings better than full-pool evaluation at lower cost. Design: populate a pool of at least 100 tasks across at least 5 categories, evaluate at least 8 configurations with 9 runs each, and compare rank order on the full pool against the filtered subset using Spearman correlation under both a scaffold change and a temporal gap. Primary metric: rank correlation between filtered and full-pool ordering. Decision rule: adopt the filter if correlation exceeds 0.90 and does not degrade materially under the scaffold change. Cost: bounded by the matched-budget protocol, which the source study reports as a 44 to 70 percent task reduction [6]. Falsified if rank fidelity degrades under temporal shift, which would mean the pool is learning the current configuration set rather than the task space.

**E2. Harness effect decomposition.** **[H]** For strong models, harness choice changes cost and latency substantially while leaving accuracy largely unchanged, so harness selection is a cost decision rather than a capability decision. Design: two models across three harnesses, 50 tasks in the mid-range band, three runs per cell, identical budgets, with paired-task bootstrap intervals. Primary metric: paired accuracy difference and tokens per solved task. Decision rule: treat the harness as a cost lever if accuracy intervals include zero while token differences exceed a factor of five. Falsified if accuracy differences are significant across harnesses for strong models, which would make the harness a capability variable and elevate it into the capability tier.

**E3. Selector value over rules.** **[H]** Evidence-based scoring over a local registry outperforms rule-based routing, and LLM-based routing adds no measurable value on top. Design: offline replay over a logged task corpus with four selectors, rules, registry scoring, registry scoring with a small local classifier, and LLM-based routing, evaluated against an oracle that picks the best configuration per task. Primary metric: regret against the oracle, and decision latency. Decision rule: adopt a learned selector only if it reduces regret by at least 20 percent relative to rules at acceptable latency and cost. Falsified if registry scoring matches the oracle, in which case no learned selector should be built.

**E4. Runtime escalation signal.** **[H]** Step count and token consumption at run time predict failure, providing a cost-free escalation trigger. Design: reuse trials from E1, correlate terminal step count and reasoning-token share against outcome, and compare against a rubric-judge baseline. Primary metric: discrimination of failed runs, with a threshold chosen at a fixed false-escalation rate. Decision rule: adopt as an escalation trigger only if it detects at least 70 percent of failures at a false-escalation rate below 20 percent. The published basis is that failed runs used more steps and tokens than solved runs in eight of nine cases, at roughly twice the reasoning [2]. Falsified if terminal consumption carries no signal, which would leave verification as the only escalation path.

**E5. Parallel-execution threshold.** **[H]** Parallel attempts and independent review help below roughly 45 percent single-configuration success and hurt above it, in a repository setting. Design: stratify tasks by the single-configuration success rate estimated from E1, then compare one agent against two and three agents with centralised verification, at matched total budget. Primary metric: success rate per unit cost and per unit wall-clock. Decision rule: enable parallelism only in strata where the single-agent rate is below the estimated threshold and the gain's confidence interval excludes zero. Falsified if gains appear at high single-agent success rates, which would contradict the capability-saturation result as applied here [7].

**E6. Reviewer recall and specificity with cross-provider panels.** **[H]** A reviewer panel spanning at least two model families reduces family bias relative to a single-reviewer panel, at acceptable cost. Design: a seeded-bug corpus plus matched clean code, reviewed by panels from at least two providers, with candidate order swapped and rubrics permuted. Primary metric: recall of planted bugs within the top five comments alongside the false-positive rate on clean code, with the false-positive rate treated as a first-class metric rather than a footnote. Decision rule: adopt a panel only if it improves recall at constant false-positive rate relative to the best single reviewer. The published reference points are 71.9 percent top-five recall for a strong configuration against 47.7 percent five generations earlier [23], and a false-accept error mix of 37.7 percent subtle logic, 32.1 percent insufficient reproducer coverage, and 29.0 percent cross-file reasoning [22]. Falsified if cross-family panels do not beat the best single reviewer, in which case one reviewer with the highest measured recall should be used.

**E7. External decision service against local alternatives.** **[X]** A hosted decision service is unnecessary for the routing decision, or if used, adds little regret reduction over local methods. Design: three arms, deterministic rules only, local small-model classifier with a local fallback, and a hosted decision service, run over the same task stream with matched inputs. Primary metric: regret against the oracle, end-to-end latency, monetary cost, and a data-egress assessment. Decision rule: adopt the hosted service only if it reduces regret meaningfully over the local arm and passes an egress review; otherwise keep the decision local and leave the interface implemented. Falsified if the hosted arm is materially better, which would justify a bounded external dependency. Note that no independent evaluation of any decision model on coding-agent routing was found in this review [32][33], so the experiment is the only way to settle it.

**E8. Judge bias profile.** **[H]** The candidate judge configuration has measurable style, length, and family bias, and its corrected agreement is adequate for the decisions it will make. Design: a 200-pair battery in four categories, with length pairs at roughly 2.8 times expansion, identical-response position pairs, markdown-versus-prose style pairs, and model-origin pairs, with counterbalanced positions, and bias-corrected Bradley-Terry applied afterwards. Primary metric: bias coefficients by category and corrected agreement in the fair-to-moderate range rather than near-random. Decision rule: admit the judge for non-blocking comparisons only if corrected agreement is at least fair; reserve blocking decisions for cases where human adjudication is available. The published result to beat is that style bias dominates at 0.76 to 0.92 and that even combined mitigation strategies leave agreement in the fair-to-moderate band, with the best observed values between 0.463 and 0.530 [11], and that many strong models score only slightly above random on hard pairs [13]. Falsified if the candidate judge shows negligible bias, which would permit relaxing the escalation policy.

---

## 14. Open Questions Requiring Direct Validation

Nine questions were raised by this review and could not be resolved from published sources. Each is recorded with what is known and what would settle it.

**Q1 — No independent evaluation of decision models on coding-agent routing exists.** Decision models have their own benchmark indices and a vendor-reported lead of 7.2 points over a named competitor across 16 enterprise evaluations with a 95 percent bootstrap interval of +6.5 to +7.8, but those evaluations were vendor-run [32], and the category's third-party indices measure decision ability in general rather than routing quality in a codebase [32][33]. E7 is designed to settle this locally.

**Q2 — Human adjudication cost and agreement for coding-agent review are unquantified.** The literature establishes that LLM judges are unreliable on code [12][13] and that human reviewers of code review comments can be treated as ground truth [23], but no reviewed source reports the cost per adjudication, the inter-rater agreement, or the disagreement rate between judge and human for accept/reject decisions on agent-produced patches. This is the input needed to set escalation thresholds on any cost basis.

**Q3. Unpublished per-task cost for the leading benchmarks.** Neither SWE-bench Pro V2 nor Terminal-Bench 4.1 publishes per-task cost [2][49], and the available cost table was measured on a different benchmark suite with different task counts and difficulty [6]. Any internal cost model must therefore be built from DeleGATE's own trial logs rather than transferred from published figures.

**Q4 — The accuracy and cost of the harness effect for weak and mid-tier models is unresolved.** The 40-fold token difference and 0 to 8 point accuracy range were measured on two open-weight models [5], and the Scale/Reflection study used three open-weight models and found little accuracy movement [2]. Frontier-class models are not covered. Since cheap configurations are precisely the ones DeleGATE would route routine work to, the accuracy of cheap models under harness variation is the operative unknown.

**Q5 — Programmatic control of reasoning effort per subagent invocation is not fully documented.** Claude Code's subagent frontmatter exposes a model field and an effort field with low, medium, high, xhigh, and max levels, and documents the cost-control rationale [36], and provider APIs expose reasoning effort with model-dependent defaults [37], but whether effort can be set programmatically per invocation, and how a pinned effort maps onto billed reasoning tokens, is not established from the sources reviewed.

**Q6 — The prevalence of silent behaviour changes across providers is unquantified.** At least one major provider's lifecycle policy documents that preview tiers may be updated silently and recommends pinning to a specific version identifier, with six months' notice before a GA model is retired [17], and the general literature establishes what a silent update is and why it matters [18]. How often this occurs in practice, across providers, is not established.

**Q7. Uncalibrated judge confidence signals.** SubQ's guidance is to set thresholds from your own labelled data and to route low-confidence cases to review [9], and the evidence shows that probability-returning decision models are the category's product form [9][32], but no published calibration curve was found for any decision model on this task class. The registry must therefore treat any confidence value as uncalibrated until measured.

**Q8. Untested cross-agent comparability of major runtimes.** Terminal-Bench reports entries across Claude Code, Codex, Antigravity CLI, mini-swe-agent, Grok Build, Muse Code, and Copilot [50], and a GitHub-hosted router [10][50], but the leaderboard does not control for harness, so the entries are not a controlled comparison of agents. A controlled agent-versus-agent comparison under one harness would be a genuine contribution.

**Q9 — The interaction between contamination and difficulty stratification is unexplored.** The mid-range filter depends on historical pass rates [6], and contamination inflates exactly those pass rates [1][19][24]. If a task's historical rate is contaminated upward, it will be classified as harder than it is and retained by the filter, which may bias the pool toward contaminated-and-overestimated tasks. The interaction was not addressed in any reviewed source and should be checked before the filter is adopted.

---

## 15. Sources and References

All sources were accessed on 2026-12-07. Evidence type is indicated where it affects how the claim should be weighed.

1. OpenAI, "Why we no longer evaluate SWE-bench Verified," 2026-02-23. First-party research publication with a primary audit. https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/
2. Scale AI Labs, "SWE-Bench Pro V2: A Cleaner, Harder-to-Game Leaderboard," 2026-09-22. First-party, including a harness study contributed by Reflection. https://labs.scale.com/blog/swe-bench-pro-v2
3. Anthropic, "Quantifying infrastructure noise in agentic coding evals," 2026-02-05. First-party research with statistical tests. https://www.anthropic.com/research/infrastructure-noise
4. "On Randomness in Agentic Evals," arXiv:2602.07150. Preprint; 60,000 trajectories with power analysis. https://arxiv.org/html/2602.07150
5. Vats, N. and Golev, O., "The Scaffold Effect in Coding Agents: Harness Choice as a Hidden Variable in Coding-Agent Evaluation," arXiv:2607.22585, submitted 2026-06-08. Preprint under review; preliminary work. https://arxiv.org/abs/2607.22585
6. Ndzomga, F., "Efficient Benchmarking of AI Agents," arXiv:2603.23749, 2026-03-24. Preprint with cost tables and a matched-budget protocol. https://arxiv.org/abs/2603.23749
7. "Towards a Science of Scaling Agent Systems," arXiv:2512.08296. Preprint with multi-agent scaling results. https://arxiv.org/html/2512.08296
8. Wang, H. et al., "Do Androids Dream of Breaking the Game? Systematically Auditing AI Agent Benchmarks with BenchJack," arXiv:2605.12673, 2026-05-12. Preprint; reward-hacking taxonomy and red-teaming system. https://arxiv.org/abs/2605.12673
9. Subquadratic, "SubQ documentation" (llms-full.txt). First-party product documentation covering the Decisions API, pricing, rate limits, data retention, and zero data retention. https://docs.subq.ai/llms-full.txt
10. GitHub, "About GitHub Copilot Fusion." First-party product documentation for a runtime model router and orchestrator. https://docs.github.com/en/copilot/concepts/models/copilot-fusion
11. "Judging the Judges: A Systematic Evaluation of Bias Mitigation Strategies in LLM-as-a-Judge Pipelines," arXiv:2604.23178. Preprint; nine strategies, five judges, four provider families, bootstrap intervals. https://arxiv.org/html/2604.23178v1
12. Crupi, G., Tufano, R., Velasco, A., Mastropaolo, A., Poshyvanyk, D., and Bavota, G., "On the Effectiveness of LLM-as-a-Judge for Code Generation and Summarization," arXiv:2507.16587, accepted at IEEE Transactions on Software Engineering. https://arxiv.org/abs/2507.16587
13. Tan, S. et al., "JudgeBench: A Benchmark for Evaluating LLM-Based Judges," arXiv:2410.12784, ICLR 2025. https://arxiv.org/html/2410.12784
14. "A Systematic Survey of Large Language Model Routing," Findings of EMNLP 2026. Peer-reviewed survey; four-paradigm taxonomy over 75 works. https://aclanthology.org/2026.findings-emnlp.2072.pdf
15. Agnost, "OpenTelemetry GenAI semantic conventions: what they cover, their status in 2026, and which tools use them." Secondary technical analysis of an in-development primary standard; the conventions themselves are published by the OpenTelemetry project. https://agnost.ai/blog/opentelemetry-genai-semantic-conventions/
16. World Wide Web Consortium, "PROV Model Primer," W3C Working Group Note, 2013-04-30. https://www.w3.org/TR/prov-primer/
17. Mistral, "Model lifecycle policy." First-party provider documentation on silent updates, alias formats, pinning, and deprecation notice periods. https://docs.mistral.ai/inference/model-lifecycle
18. "Silent Updates: Measuring and Closing the Post-Deployment Disclosure Gap," arXiv:2608.11803. Preprint; defines silent updates and proposes snapshot binding and API-to-evaluation round-trip. https://arxiv.org/html/2608.11803v1
19. "SWE-rebench: An Automated Pipeline for Task Collection and Decontaminated Evaluation of Software Engineering Agents," arXiv:2505.20411. Preprint; continuously refreshed task pipeline and contamination marking. https://arxiv.org/pdf/2505.20411v1
20. Hu, Q. J. et al., "RouterBench: A Benchmark for Multi-LLM Routing System," arXiv:2403.12031. Preprint; 405,000-plus inference outcomes across major models. https://arxiv.org/html/2403.12031v1
21. Ong, I. et al., "RouteLLM: Learning to Route LLMs with Preference Data," arXiv:2406.18665, ICLR 2025. https://arxiv.org/pdf/2406.18665
22. "SWE-Review: Closing the Loop on Issue Resolution with Agentic Code Review," arXiv:2607.06065. Preprint; introduces SWE-Review-Bench with 1,384 candidate pull requests. https://arxiv.org/html/2607.06065
23. "(When) Should a Software Factory be Lights-off? Benchmarking Code Review Agents on Bug Detection," arXiv:2610.13668. Preprint; seeded-bug detection recall for review agents. https://arxiv.org/html/2610.13668
24. "Assessing the Credibility of Bug-Fixing Benchmarks for LLMs," arXiv:2610.19447. Preprint; training-set overlap detection across six bug-fixing benchmarks. https://arxiv.org/html/2610.19447
25. "Dissociating Evaluation Awareness from Sandbagging in Open-Weight LLMs (0.5B-32B)," NeurIPS 2026. Conference paper with counterbalanced position trials and paired confidence intervals. https://nips.cc/virtual/2026/loc/sydney/178340
26. Zhou, J. et al., "Instruction-Following Evaluation for Large Language Models," arXiv:2311.07911. Preprint; 25 verifiable instruction types across 541 prompts. https://arxiv.org/html/2311.07911
27. "How effective are traditional test criteria at detecting bugs in large language model-generated code," arXiv:2609.09315. Preprint; 6,000-plus faulty program instances across four benchmarks. https://arxiv.org/html/2609.09315
28. "AgentSecBench: Measuring Prompt Injection, Privacy Leakage, and Tool-Use Integrity in LLM Agents," arXiv:2605.26269, 2026-05-25. Preprint. https://arxiv.org/html/2605.26269
29. "Model Context Protocol Threat Modeling and Analyzing Vulnerabilities to Prompt Injection with Tool Poisoning," arXiv:2603.22489. Preprint; STRIDE and DREAD analysis across seven MCP clients. https://arxiv.org/abs/2603.22489
30. "Model Context Protocol (MCP): Landscape, Security Threats, and Future Research Directions," ACM. Peer-reviewed survey with empirical case studies. https://dl.acm.org/doi/10.1145/3796519
31. "Quantifying Frontier LLM Capabilities for Container Sandbox Escape," arXiv:2603.02277v3, 2026-08-01. Preprint; nested-sandbox evaluation design. https://arxiv.org/html/2603.02277v3
32. Subquadratic, "Introducing SubQ Snap 1.1: The Smartest, Enterprise-Ready Decision Model" and "SubQ Snap 1.2." Vendor-reported performance claims; the 16 enterprise evaluations and the action-arbitration accuracy are self-reported. https://subq.ai/subq-snap-1-1
33. Seminal AI, "LLM gateways and routers." Secondary reference catalogue with a comparison of gateway and router capabilities, self-hosting, and pricing. https://seminal.ai/reference/categories/llm-gateways-and-routers/
34. LiteLLM, "YAML configuration." First-party open-source documentation for the self-hostable proxy and its routing strategies. https://docs.litellm.ai/docs/proxy/configs
35. OpenRouter, "Privacy Policy." First-party policy statement on data handling, provider transmission, and training practices. https://openrouter.ai/privacy
36. Anthropic, "Create custom subagents." First-party product documentation for model, effort, permission, and tool fields. https://code.claude.com/docs/en/sub-agents
37. OpenAI, "Reasoning models" and "Using GPT-5." First-party API documentation for reasoning effort levels and their defaults. https://developers.openai.com/api/docs/guides/reasoning
38. "Inside the Scaffold: A Source-Code Taxonomy of Coding Agent," arXiv:2604.03515. Preprint; scaffold taxonomy and the model-versus-scaffold confound. https://arxiv.org/html/2604.03515v1
39. "Correct Looks Better: Pairwise Comparisons Reveal Accuracy Rankings," arXiv:2606.09409. Preprint; bias-corrected Bradley-Terry aggregation and the finding that bias has minor effects on aggregate rankings. https://arxiv.org/html/2606.09409
40. "CodeJudge: Evaluating Code Generation with Large Language Models," arXiv:2410.02184. Preprint; structured LLM judging of code correctness without reference tests. https://arxiv.org/html/2410.02184
41. "Juding the Judges: A Systematic Investigation of Position Bias in Pairwise Comparative LLM-as-a-Judge," arXiv:2406.07791. Preprint; position-bias taxonomy and mitigation. https://arxiv.org/html/2406.07791v5
42. "RepoQA: Evaluating Long Context Code Understanding," arXiv:2406.06025. Preprint; 500 code-search tasks across 50 repositories and five languages. https://arxiv.org/html/2406.06025
43. "SWT-Bench: Testing and Validating Real-World Bug-Fixes with Code Agents," arXiv:2406.12952. Preprint; 1,900-plus test-generation samples. https://arxiv.org/html/2406.12952v2
44. "LiveCodeBench: Holistic and Contamination Free Evaluation of Large Language Models for Code," arXiv:2403.07974. Preprint with a continuously refreshed leaderboard at https://livecodebench.github.io/leaderboard.html
45. Aider, "Aider LLM Leaderboards." First-party project documentation; the polyglot benchmark uses 225 Exercism exercises, and a separate refactoring leaderboard is maintained. https://aider.chat/docs/leaderboards/
46. "A Survey on Evaluation of LLM-based Agents," Findings of ACL 2026. Peer-reviewed survey. https://aclanthology.org/2026.findings-acl.1330/
47. "From Code Completion to Agentic Development: A Survey of AI Coding Agents, Ecosystems, and Evolving Software Engineering Practice," Data Science and Engineering, Springer, 2026-11-13. Peer-reviewed scoping survey covering material available through 2026-02-28. https://link.springer.com/article/10.1007/s41019-026-00371-9
48. Terminal-Bench maintainers, "Terminal-Bench 4.0: Calibrating task resources, fixing tasks, and removing saturated tasks." First-party benchmark maintainer post; task removal criteria and semantic versioning policy. https://www.tbench.ai/news/terminal-bench-4-0
49. Terminal-Bench, official leaderboard. First-party, continuously updated; resolution rate with 95 percent confidence intervals, tokens, and cost per configuration. https://www.tbench.ai/
50. Harbor Hub, terminal-bench dataset version 4.1.0. First-party dataset publication with 66 tasks, revision metadata, and the official leaderboard table. https://hub.harborframework.com/orgs/terminal-bench/datasets/terminal-bench/4.1.0
51. harbor-framework/terminal-bench, release v4.1.0, 2026-11-03. First-party release notes; verifier fixes, reproducibility improvements, reward-hacking hardening, and a 63-task CPU-only dataset. https://github.com/harbor-framework/terminal-bench/releases/tag/v4.1.0
52. NVIDIA NeMo Gym, "Evaluate Terminal-Bench 2.1 on the Harbor Path." First-party integration documentation for running published task folders without patching verifiers. https://docs.nvidia.com/nemo/gym/tutorials/evaluation-tutorials/terminal-bench-2-1-harbor
53. MLflow, "Model Evaluation." First-party open-source documentation for evaluation datasets, evaluator configuration, and stored parameters. https://mlflow.github.io/mlflow-website/docs/latest/ml/evaluation/

---

*Prepared as an independent external research deliverable for Track C. Every quantitative claim is attributed to the source that reported it, with the measurement setup noted where it affects interpretation. No DeleGATE code was inspected, no paid benchmark was executed, and no external service was called in the course of this research.*

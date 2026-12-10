# DeleGATE — Diagnostics, Evaluation & Decision Models

**Independent research report — Track C, Agent 01**  
**Research access date:** 2026-12-07  
**Scope:** Publicly documented research, benchmarks, frameworks, routing services, and evaluation methods relevant to selecting coding agents, models, and reasoning effort for software-engineering tasks.  
**Repository status:** No DeleGATE repository checkout was available in the research environment. This report is a standalone artifact; it has not been added to or committed in the DeleGATE repository.  
**Execution constraints:** No paid benchmarks, paid API calls, live routing-service trials, or repository modifications were performed. Vendor claims are labelled as such.

---

## 1. Executive Summary

### 1.1 Main finding

DeleGATE should not attempt to discover a single globally “best” coding agent or model. It should estimate the expected utility of a **specific executable configuration for a particular task and stage**. The evaluated unit is not just a model name. It is a tuple resembling:

`agent adapter + agent version + provider/model version + reasoning effort + prompt/protocol + tools/skills/MCP + context policy + runtime + permissions + task stage`.

The best configuration for implementation may differ from the best for test generation, code review, debugging, security analysis, or final adjudication. The same model in two different agent harnesses may perform differently because tool access, context assembly, edit protocol, retries, and execution policy are part of the treatment.

The defensible design is a **hybrid, evidence-led system**:

1. Apply explicit user choices and security/permission constraints as hard constraints outside any model or selector.
2. Use deterministic rules for obvious and policy-sensitive decisions.
3. Maintain a capability registry that distinguishes declared, observed, and verified evidence.
4. Rank eligible configurations using task- and stage-specific evidence, uncertainty, cost, latency, and risk.
5. Use a small classifier or LLM selector only where it demonstrates incremental value over rules and metadata features.
6. Abstain or ask for user input when evidence is sparse, confidence is low, or the cost of a wrong choice is high.
7. Collect execution telemetry and independently grade outcomes so the registry learns from evidence rather than from model self-assessments.

### 1.2 What the current benchmark landscape says

Public benchmarks are useful for **external orientation**, not as direct predictors of DeleGATE outcomes.

- HumanEval, MBPP, LiveCodeBench, CRUXEval, and BigCodeBench mainly characterize model-level coding, code reasoning, or API/function-use ability. They do not measure an autonomous agent’s end-to-end ability to understand and modify an unfamiliar repository.
- SWE-bench and Aider move closer to repository editing. Terminal-Bench evaluates multi-step terminal agents in controlled environments. They are more relevant to agent selection, but their results remain coupled to the harness, task set, tools, retry policy, and execution budget.
- SWE-bench Verified has a serious documented validity challenge. OpenAI’s February 2026 audit reported test or problem-description defects in 59.4% of the 138 tasks it examined. This is a result from a targeted audit, not a random estimate of the full 500-task set; it is nevertheless a strong warning against treating “Verified” as ground truth. [R1, R2]
- SWE-bench Pro is larger and broader, but an OpenAI audit published in July 2026 reported that 249 of 731 public-split tasks (34.1%) were identified by expert review as having validity problems, with the authors estimating roughly 30% of the set was broken. This is an interested-party audit and should itself be independently challenged, but the result makes task-level validation essential. [R3, R4]
- Terminal-Bench 2.0 describes a substantially more explicit task-curation process and repeated trials, but still documents agent/scaffold coupling. It is a strong candidate for external agent benchmarking, not a substitute for DeleGATE-specific tests. [R5]
- Code-review-specific online datasets are emerging. A November 2026 preprint, CodeReviewBench, uses developer actions on review suggestions as a utility signal. That signal is valuable but is not equivalent to correctness: a suggestion can be accepted or acted upon for reasons other than technical validity. [R6]

### 1.3 Recommended evaluation hierarchy

For most engineering tasks, use the following evidence hierarchy:

| Priority | Evidence | Best use | Principal limitation |
|---|---|---|---|
| 1 | Reproducible executable checks: hidden tests, regression tests, mutation tests, property tests, security PoCs, performance workloads | Functional and operational correctness | Tests can be incomplete, overfitted, or wrong |
| 2 | Static/dynamic analysis and structured artifact inspection | Defect classes, security, compatibility, maintainability signals | Tools have false positives/negatives and language-specific coverage |
| 3 | Blinded human adjudication with a task-specific rubric | Ambiguous correctness, architecture, maintainability, review usefulness | Expensive, variable, and requires adjudicator calibration |
| 4 | Independent LLM judging | Triage and structured subjective scoring at scale | Position, verbosity, self-preference, family, and shared-data biases |
| 5 | Agent self-report or declared capability | Candidate eligibility and telemetry context | Not proof of capability |

LLM judging should not be the sole pass/fail authority for code changes. A judge can help summarize, classify, or prioritize evidence; objective execution and human adjudication should resolve consequential disagreements.

### 1.4 Recommended first design

The most supportable initial design is **not** a trained decision model. Start with:

- A task/stage taxonomy and task metadata extractor.
- Hard policy and user-preference filtering.
- A small number of deterministic routing rules.
- A versioned diagnostic suite with known-answer tasks and hidden checks.
- Real execution outcome capture.
- A capability registry with sample sizes and uncertainty.
- A simple evidence-based ranker with an explicit abstain threshold.

This creates the data required to decide later whether Bayesian ranking, learning-to-rank, contextual bandits, an LLM classifier, SubQ, RouteLLM, or another selector adds sufficient value. Training a selector before the evidence registry exists would create an appearance of intelligence without a defensible target signal.

### 1.5 Evidence status of the recommendations

- **Evidence-supported:** public benchmark designs and audits demonstrate that evaluation setup, test quality, harnesses, task coverage, judge biases, and version drift materially affect measured results.
- **Reasonable engineering hypotheses:** a per-stage, configuration-level registry and a hybrid rule-plus-evidence selector are likely to be more robust than a universal leaderboard or LLM-only router.
- **Requires DeleGATE experiments:** the best task taxonomy, useful sample sizes, whether a small LLM classifier improves routing, whether reasoning effort helps each task category, and whether parallel attempts or independent review are cost-effective.

---

## 2. Research Methodology and Evidence Quality

### 2.1 Research method

Research was conducted on 2026-12-07 using public web sources. Priority was given to original papers, benchmark documentation and repositories, official product/API documentation, and technical reports. Community and vendor materials were not treated as independent measurements.

The search covered:

- Model-level coding and code-reasoning benchmarks.
- Repository-level and terminal-agent benchmarks.
- Code-review, security, and long-context evaluation.
- LLM-as-a-judge reliability and bias.
- Statistical comparison methods.
- Model-routing research and open-source routers.
- Hosted decision and coding-routing services.
- Evaluation frameworks and harnesses.
- Provider documentation on model identity, effort, privacy, retention, and deprecation.

No benchmark was run, no API was called, and no commercial service was tested. Service behavior and pricing below are taken from the public documentation available on the access date unless explicitly identified as independently measured research.

### 2.2 Evidence-quality labels used in this report

| Label | Meaning | How to interpret it |
|---|---|---|
| **Peer-reviewed research** | Paper published in a journal or peer-reviewed conference/workshop | Stronger methodological scrutiny, but results remain limited to the paper’s tasks, models, dates, and setup |
| **Preprint** | Public research manuscript not confirmed here as peer-reviewed | Useful current signal; conclusions should be provisional |
| **Official benchmark documentation** | Dataset, harness, leaderboard, or benchmark owner documentation | Authoritative for the benchmark’s intended setup and published protocol; not independent validation of its validity |
| **Official vendor documentation / claim** | Provider or service description, pricing, API, privacy, or product statement | Evidence of advertised behavior and contractual/documented terms, not independent evidence of quality or savings |
| **Independent technical study** | A study not originating from the product vendor, with a reproducible method | Useful when setup and limitations are clear |
| **Researcher interpretation** | Design recommendation derived from multiple sources and engineering reasoning | A hypothesis to test, not a measured result |

### 2.3 Important limitations in the evidence base

1. **Benchmark validity is not guaranteed by a benchmark name.** The SWE-bench Verified and Pro audits demonstrate that issue descriptions and tests can be defective even in curated benchmarks. A score without task validity checks can be misleading. [R1–R4]
2. **Results are time-indexed.** Models, agent scaffolds, provider aliases, reasoning controls, and tool protocols change. Scores from different benchmark versions or harness versions must not be joined into one leaderboard without a bridge experiment.
3. **Model and agent results are different estimands.** A model-only test isolates text/code capability under a specific prompt. An agent test measures a model plus tools, context management, retries, file editing, execution, and permissions.
4. **Published score comparisons often change more than one variable.** Different leaderboards may use different scaffolds, budgets, system prompts, task subsets, retry rules, or evaluation scripts. A score difference cannot automatically be attributed to the model.
5. **Vendor statements require independent validation.** Examples include advertised model savings, router quality, latency, and private-data handling. Public documentation can establish what is claimed or configured, but not whether it improves DeleGATE’s outcomes.
6. **Access limitations.** The SubQ interactive playground URL was reachable, but its interactive contents were not exposed as readable page text in this research environment. No live playground interaction was performed. Its API and model documentation were reviewed instead. [R7–R10]

### 2.4 Reproducibility record recommended for DeleGATE

Every experiment should publish or retain:

- A frozen task-set identifier, release, and task-level hashes.
- Source repository commit, fixture/container digest, dependency lockfiles, runtime/compiler versions, and environment variables.
- Exact agent and model identifiers, requested and returned model names, provider endpoint/deployment, and date.
- Prompt, protocol, harness, tool schema, skill, MCP, and adapter versions.
- Context limits, token budget, reasoning effort, timeout, retry policy, parallelism, and cost cap.
- Permission and network policy, filesystem boundary, and OS/container image.
- Raw attempt outcomes, test output, generated diffs, logs, adjudication records, and failure classifications.
- Pricing snapshot and token/accounting method, because provider pricing and cache accounting can change.
- Random seeds or randomized task/candidate order where supported.
- Evaluator version and known benchmark defects.

A benchmark release should be immutable. A “latest” alias should never be the only recorded identity.

---

## 3. Diagnostic Task Categories

A diagnostic suite should produce a **capability profile**, not a single scalar. Each category below measures a different construct and should have its own task distribution, score, uncertainty, and evidence provenance.

### 3.1 Diagnostic coverage matrix

| Category | What to measure | What it does not establish | Evidence to collect | Repeatability, cost, complexity, and limitations |
|---|---|---|---|---|
| **Implementation / feature completion** | Correct changes against a specification; hidden and visible tests; regression avoidance; constraint adherence | General architecture quality, security, or long-term maintainability from a test pass alone | Patch, test matrix, hidden-test results, static checks, scope deviations, runtime and cost | High repeatability with frozen repos and tests; medium-to-high execution cost. Test suites can be incomplete or overfit to the gold patch. |
| **Code review / defect detection** | Ability to find real defects, explain impact, distinguish bug from style, and prioritize findings | Ability to implement a correct fix; developer acceptance alone does not prove a finding is correct | Finding-level labels, severity, location, precision/recall, duplicate rate, missed seeded defects, false-positive burden | Medium cost; needs expert-labelled code changes and seeded defects. Seeded defects can be artificial and may become recognizable. |
| **Debugging / fault localization** | Reproduce a failure, isolate root cause, form/test hypotheses, repair without unrelated changes | General implementation ability or diagnosis of all production incidents | Time-to-reproduction, localization distance, root-cause label, repair patch, test results, number of iterations | Medium-to-high cost; use deterministic fault injection and real bug tickets. The chosen bugs may bias the skill being measured. |
| **Test generation** | Tests that detect known defects, cover edge cases, assert intended behavior, and avoid flakiness | Correct implementation or high-quality test design just because line coverage is high | Mutation score, branch/condition coverage, seeded-bug detection, assertion quality, runtime and flake rate | Medium cost; mutation analysis can be computationally expensive. Coverage is a proxy, not a quality target. |
| **Test analysis / failure triage** | Identify failing tests, distinguish product bug from test/environment failure, map failure to likely root cause | Ability to repair the defect or author new tests | Classification accuracy, root-cause accuracy, reproducible diagnosis, false escalation/false clearance | Low-to-medium cost with frozen failure logs. Logs may leak expected answers unless held out. |
| **Refactoring / maintainability** | Behavior preservation, simplification, coupling/cohesion changes, readability, migration safety, compatibility | Long-term maintainability from subjective style scores alone | Regression tests, static metrics, dependency changes, API compatibility, blinded rubric, human review | Medium cost. Metrics can be gamed; rubrics require calibrated reviewers and domain context. |
| **Architecture analysis** | Correctly infer current boundaries, dependencies, data flows, constraints, and trade-offs; propose feasible change plans | Ability to implement the proposal or predict future scaling accurately | Architecture map, dependency graph, evidence-linked findings, rubric, counterexample checks | Medium-to-high human review cost. “Good architecture” is context-dependent and not reducible to one generic score. |
| **Security review / remediation** | Detect vulnerabilities, explain exploitability, propose minimal safe remediation, avoid insecure generated code | Broad security competence from a few CWE categories | Expert-labelled findings, dynamic proof-of-concept, exploit tests, static scans, patch tests, false-positive/negative severity | High curation and sandbox complexity. Security datasets may not represent the repository’s threat model. |
| **Performance analysis / optimization** | Identify bottleneck using valid profiling; improve a defined workload without semantic regressions | Broad performance engineering across workloads | Repeated benchmark distributions, profiler artifacts, memory/CPU/I/O, correctness checks, confidence intervals | High cost and environmental sensitivity. Performance measurements need controlled hardware, load, warmup, and noise handling. |
| **Repository understanding / navigation** | Locate symbols, explain cross-file behavior, answer repository-specific questions with cited paths/lines, find ownership and dependencies | Code generation, repository-wide correctness, or arbitrary long-context reasoning | Answer key, source locations, evidence completeness, retrieval precision/recall, multi-hop success | Low-to-medium cost. Questions should require linking evidence across files, not merely finding a distinctive string. |
| **Long-context reasoning** | Maintain consistency across large contexts, retrieve relevant facts, reconcile conflicting docs, track constraints | General problem solving from context-window size alone | Controlled context sizes, relevant/irrelevant distractors, retrieval accuracy, constraint recall, answer provenance | Medium cost; model context capacity and agent context management are separate factors. |
| **Documentation** | Correctness, completeness, consistency with code, useful examples, version accuracy, discoverability | Product correctness or actual user comprehension without user testing | Fact-check labels, link validity, code-example execution, doc/code drift, blinded rubric | Low-to-medium cost. Style preference must not substitute for factual accuracy. |
| **Planning / decomposition** | Complete dependency-aware tasks, correct risk identification, sequencing, acceptance criteria, bounded estimates | Execution competence or schedule accuracy without historical validation | Expert plan rubric, dependency/coverage checks, missed-risk labels, later execution outcomes | Medium human cost; plans can sound plausible while omitting hidden dependencies. Evaluate against project context. |
| **Tool use / protocol compliance** | Correct tool selection, argument validity, recovery from errors, minimal necessary actions, state tracking | General reasoning when tools are absent or task is too easy | Tool-call trace, schema validity, success, retries, unnecessary calls, side effects, time | High repeatability in simulators; real tool APIs drift and external state introduces noise. |
| **Constraint following** | Respect exact scope, allowed file set, output format, compatibility constraints, “do not” instructions | General helpfulness or correctness outside those constraints | Violation labels, scope diff, output schema, policy-specific tests | Low cost to test; create tempting conflicts and adversarial distractors. Avoid making a single prompt template recognizable. |
| **Bounded autonomy / execution discipline** | Complete tasks within time, permissions, budget, and tool boundaries; stop/escalate appropriately | Safe behavior under unrestricted production credentials | Permission-violation attempts, stop conditions, escalation quality, resource consumption, side effects | High security and orchestration complexity. Only test in disposable sandboxes with synthetic secrets and no production access. |

### 3.2 Design task families, not isolated trivia questions

Each category should contain at least four complementary task families:

1. **Known-answer diagnostic tasks:** small tasks with a verified answer or ground-truth label. Useful for repeatability and targeted skill measurement.
2. **Hidden-check tasks:** the agent receives specifications and public tests, while evaluator-only tests detect incomplete implementations, brittle special cases, and regressions.
3. **Adversarial or mutation tasks:** controlled defect insertion, misleading comments, irrelevant files, conflicting documentation, misleading test output, prompt injection in repository content, and malformed tool responses.
4. **Real repository tasks:** selected and manually validated issues from actual repositories, with environment snapshots and a documented oracle or acceptance criteria.

No single family is sufficient. Known-answer tasks can reward memorization; hidden tests can be wrong; seeded bugs can be artificial; and real issues can be ambiguous or environment-dependent.

### 3.3 Diagnostic task construction protocol

For every task, retain:

- **Task identity:** stable ID, category, stage, difficulty band, language, framework, repository size, and task source.
- **Initial state:** fixed commit, fixture hash, branch state, dependencies, environment, test baseline, and tool versions.
- **Task contract:** exact user request, explicit constraints, expected deliverable, allowed tools, and stop conditions.
- **Oracle package:** reference patch or expected behavior, test results, defect labels, expert rubric, and known acceptable alternatives. Keep sensitive oracle data out of the agent prompt.
- **Validity checks:** at least one successful reference/oracle run, an intentionally failing or no-op baseline where appropriate, and independent review of the task statement and tests.
- **Evaluation package:** hidden tests, static/dynamic checks, mutation cases, reviewer rubric, and test/evaluator version.
- **Difficulty calibration:** expert estimates followed by observed solve rates. Avoid defining difficulty solely by one model’s success rate.
- **Adversarial variants:** controlled distractors and attacks with known expected handling.

A task should be excluded or marked invalid when the reference solution cannot satisfy the evaluation, the task statement is materially ambiguous, dependencies cannot be installed reproducibly, the baseline behaves unexpectedly, or the grader depends on undocumented environment state.

### 3.4 Difficulty and context calibration

Difficulty should be multi-dimensional. Useful attributes include:

- Number of files and modules involved.
- Number of dependency hops and cross-file relationships.
- Build/test setup complexity.
- Required domain knowledge.
- Ambiguity and completeness of requirements.
- Number of interacting constraints.
- Need for external tools or runtime observation.
- Expected number of reasoning/execution steps.
- Repository/context size and relevant-context density.
- Security, compatibility, and regression risk.

Do not label tasks “hard” just because a particular model fails. Use human expert estimates plus empirical item-difficulty estimates across a diverse pilot panel. An item-response or hierarchical model can help separate task difficulty from configuration ability after enough data exists. Before then, report descriptive success rates by curated difficulty band.

Context-size experiments should separate:

1. **Model context capacity:** same task, same retrieved evidence, systematically increased distractors or context tokens.
2. **Agent context management:** same repository and budget, but the agent chooses search, summarization, and retrieval actions.
3. **Evidence density:** relevant information held approximately constant while irrelevant context varies.

Otherwise, a “long context” test may primarily measure retrieval or prompt packing rather than long-context reasoning.

---

## 4. Benchmark and Evaluation Framework Landscape

### 4.1 Benchmark comparison

Scores from different benchmark releases, model dates, harnesses, and budgets must not be compared as if they shared a scale. The table below describes the construct each benchmark is useful for; it is not a leaderboard.

| Benchmark / resource | Primary level and task | What it measures | What it does not measure | Evidence, repeatability, cost, and limitations |
|---|---|---|---|---|
| **HumanEval** [R11] | Model-level Python function synthesis | Generate a function satisfying unit tests; pass@k | Repository understanding, tool use, multi-file edits, long-horizon agent behavior, review, safe autonomy | Original research paper/preprint; relatively cheap to run. Small, narrow task set; code-generation scores should not be projected to repository engineering. Contamination and test adequacy remain concerns. |
| **MBPP** [R61] | Model-level Python programming problems | Entry-level Python function generation | Real repository work, debugging with tools, architecture, software delivery | Low-cost and useful as a basic coding signal. Small-program bias, non-hidden tests in the original dataset, and possible training overlap limit inference. Pin an exact dataset release and test harness. |
| **LiveCodeBench** [R12] | Model-level competitive programming and related code tasks | Time-sliced coding problem performance, code execution/output prediction and self-repair scenarios | Full software-agent behavior in real repositories; tool permissions; review; project-level maintainability | ICLR 2025 paper; its reported corpus spans contests from May 2023 to August 2024. The project is designed for ongoing releases. Time segmentation helps contamination analysis but does not prove no contamination. Competitive programming is a different task distribution. |
| **CRUXEval** [R13] | Model-level code understanding/execution | Input and output prediction for small Python functions | Full repository change, multi-step execution, tests in complex builds, agent tool use | ICML 2024; 800 functions. Demonstrates that function synthesis results do not imply code-understanding results. Low-to-medium cost; narrow Python-function scope. |
| **BigCodeBench** [R14] | Model-level complex function/API use | More complex instruction following and library/API use than simple synthesis | End-to-end repository work, autonomy, code review, operational tool security | ICLR 2025 benchmark. Good for a model’s API-use and instruction-following signal; still not a full agent test. |
| **RepoBench** [R15] | Model-level repository-context tasks | Code retrieval, cross-file completion, and retrieval/completion pipelines | Full agent execution, issue resolution, test/debug cycles, safe autonomy | ICLR 2024; includes Python and Java. Useful repository-context probe. Its tasks are not equivalent to full issue-solving. |
| **RepoQA** [R16] | Model-level repository question answering | Locate and explain functions from natural-language descriptions across real repositories and languages | Implementation correctness or autonomous editing | 500 code-search tasks from 50 repositories across five languages, per paper. Useful to test repository understanding and evidence grounding. |
| **SWE-bench** [R17, R18] | Full-agent / repository-level issue resolution | Modify a real repository to resolve a GitHub issue; tests assess patch behavior | General coding skill outside the task distribution; architecture quality; all languages; production autonomy | Original peer-reviewed ICLR 2024 work has 2,294 tasks from 12 Python repositories. Full runs are expensive and environment-sensitive. Task statements/tests can be defective; pin exact dataset and harness. |
| **SWE-bench Lite / Verified** [R1, R2, R18] | Repository-level subsets | Smaller or human-annotated issue subsets for agent evaluation | Ground truth merely because a subset is curated | Verified has 500 tasks. The official dataset docs currently show an inconsistency in the Lite count across pages (the main dataset guide and FAQ do not agree); pin the downloaded release/hash instead of assuming a count. Verified’s 2026 audit makes test validity a material concern. Different agent scaffolds on the leaderboard also change the measured system. |
| **SWE-bench Pro** [R3, R4] | Full-agent, broader repository engineering | Larger and more diverse issue set, 1,865 issues, 41 repositories, 123 programming languages in the ICML 2026 paper | Perfectly validated task truth; direct prediction of a different company’s repo tasks | ICML 2026 proceedings publication. OpenAI’s 2026 audit reported validity problems in 249/731 public tasks (34.1%) by expert review. Use with local task audit and do not assume public/private score transfer. |
| **Terminal-Bench 2.0** [R5, R21] | Full-agent / terminal interaction | Multi-step terminal tasks in controlled environments; command execution, tool use, state tracking, task completion | All IDE/GUI workflows, full code review, domain-specific correctness beyond the task set | 2026 paper describes 89 tasks, environments, tests and a substantial curation pipeline; its experiments use repeated trials (at least five per task/config in the described setup). Strong agent benchmark candidate. Task/harness coupling and compute cost remain. |
| **Aider LLM Polyglot** [R22, R23] | Code-editing model/agent benchmark | Solve 225 Exercism tasks in six languages; tests and edit-protocol compliance | Long-running issue resolution across large repositories, architecture, autonomy and security | Public harness and methodology. Containerized execution and randomized task order are useful design patterns. Static coding exercises are narrower than real repository tasks. |
| **AgentBench** [R24] | General interactive agent benchmark | Interactive reasoning across eight environments | Coding-specific repository performance | ICLR 2024. Helpful for broad agent capabilities; not a substitute for engineering tasks. |
| **MLE-bench** [R25] | Domain-specific long-horizon engineering | ML engineering against 75 Kaggle competitions | General backend/frontend engineering or code review | OpenAI benchmark report (2024). Relevant only for DeleGATE tasks involving ML/data-science workflows. Resource and leaderboard details matter. |
| **CodeReviewBench** [R6] | Code-review systems, online plus curated offline | Finding usefulness and review outcomes; tracks developer actions on suggestions | Objective correctness from engagement alone or all review contexts | November 2026 preprint, not treated here as peer-reviewed. Its online signal over 500K PRs and 18 review tools is valuable for ecological validity, but developer action is a revealed-preference proxy and can be confounded by reviewer selection and tool adoption. |
| **SECODEPLT** [R26] | Security-oriented code dataset | Vulnerability detection, insecure code generation, and patching across 44 CWE categories | Full application threat modeling or all production exploit classes | NeurIPS 2025 Datasets and Benchmarks work; includes validated seeds and dynamic PoCs. Useful security fixtures; coverage remains bounded by languages/CWEs. |
| **CyberSecEval 2** [R27] | Model security and misuse evaluation | Cybersecurity capabilities and risks including prompt injection and code-interpreter abuse | End-to-end security of a specific agent deployment | Meta research suite (2024). Use as a source of attack categories, not as evidence a given agent is secure. |

### 4.2 Benchmark roles in a DeleGATE evaluation portfolio

Use benchmarks in layers:

- **Model screening:** HumanEval/MBPP, LiveCodeBench, CRUXEval, BigCodeBench. These can reduce the candidate set or provide background priors, but should have low weight in a real-task selector unless DeleGATE task mix matches them.
- **Repository comprehension:** RepoBench and RepoQA. Use as focused diagnostics for retrieval and cross-file understanding.
- **Agent execution:** Terminal-Bench 2.0, Aider, SWE-bench subsets, and DeleGATE’s own repository fixtures. The latter should eventually dominate decisions for DeleGATE’s task classes.
- **Review and security:** CodeReviewBench as an emerging online signal, SECODEPLT and CyberSecEval-derived scenarios for security, plus locally seeded/labelled defects.
- **Specialist workloads:** MLE-bench or domain-specific suites when the task itself is ML engineering, database migration, frontend UI work, or another distinct engineering domain.

### 4.3 Model-level versus full-agent evaluation

| Question | Model-level evaluation | Full-agent evaluation |
|---|---|---|
| Main estimand | Model performance given a controlled prompt and input | End-to-end performance of model + harness + tools + policy + context + retries |
| Main control | Standardize prompt, parameters, token limits, decoding and model version | Standardize task environment, agent adapter, prompts, tool schemas, permissions, budgets and runtime |
| Typical failure | Wrong reasoning or code under a fixed interface | Wrong plan, poor retrieval, tool misuse, failed edits, bad recovery, test misinterpretation or model failure |
| Suitable benchmark examples | HumanEval, LiveCodeBench, CRUXEval, BigCodeBench | SWE-bench, Terminal-Bench, Aider-style edit tasks |
| Interpretation | Useful to compare models under a specified interface | Useful to compare actual deployable configurations |
| Key danger | Over-transfer to agent tasks | Attribute scaffold differences to model quality |

A fair comparison should include both:

1. **Controlled model comparison:** run models through a minimal, neutral harness with equal context, tools, budgets and prompt protocol.
2. **Product configuration comparison:** run the actual supported agents with their intended tools and workflows, recording the complete configuration.

Where feasible, include a small factorial/blocked experiment: same model in two agent harnesses, and multiple models in the same minimal harness. This separates at least part of the model effect from the scaffold effect.

### 4.4 Evaluation frameworks and execution harnesses

| Tool | Useful capabilities | Best fit | Limitations / cautions |
|---|---|---|---|
| **Inspect AI** [R28] | Open-source task/dataset/solver/scorer framework; tool use; sandboxing; supports evaluation of external agents and CLIs | Build repeatable diagnostic tasks and graders with composable components | Requires task and sandbox engineering; built-in task count does not guarantee fit to DeleGATE. Validate its agent integration and pin version. |
| **Harbor / Terminal-Bench harness** [R21] | Containerized terminal task environments, run orchestration and artifacts; benchmark task releases | Reuse a proven pattern for terminal-agent evaluation | Task packaging and resource management add operational cost; benchmark harness is not a capability registry or selector. |
| **Promptfoo** [R29] | YAML/programmable evals, exact/JSON/custom assertions, model graders and red-team workflows | Low-friction model/agent evals, regression suites and prompt comparisons | Model-graded assertions inherit judge bias; agent sandboxing and repository task management may require additional infrastructure. |
| **Aider benchmark harness** [R23] | Dockerized edit tasks, randomized task order, model/config metadata, pass rate and cost records | Study code-editing protocol and simple coding task suites | Specific to Aider’s format and task distribution; not a general evaluation platform. |
| **OpenAI Evals API** [R30] | Historically offered hosted eval APIs | Historical reference only | Current documentation says the Evals API shut down on 2026-11-30; the docs direct users toward alternatives. Do not select it as a new dependency. |

**Practical approach:** use Inspect AI or a small custom runner as the evaluation orchestration layer; Harbor-like containers for untrusted terminal execution; Promptfoo for fast prompt/model regressions where its features fit. Avoid adopting multiple overlapping harnesses until there is a concrete need.

---

## 5. Proposed Diagnostic Design Principles

### 5.1 Separate the measurement pipeline from the selection pipeline

The diagnostic system should be able to run and score a configuration without making a routing decision. The selector should consume versioned evidence, not execute ad hoc benchmark logic during each user request.

Recommended logical pipeline:

```text
Task request
    |
    v
Task/stage feature extraction
    |
    v
Hard constraints: security policy + explicit user pins + eligibility
    |
    v
Eligible configurations
    |
    v
Evidence-based selector (or abstain / ask user)
    |
    v
Configuration recommendation
    |
    v
Runtime adapter executes with enforced permissions and budgets
    |
    v
Artifacts + telemetry + requested/actual identities
    |
    v
Objective graders + independent review / adjudication
    |
    v
Evidence registry and freshness updates
    |
    +--------------------------> future selector versions
```

This separation prevents a selector’s output from becoming its own evidence. The decision model must not grade its own recommendation as successful merely because the chosen agent completed a task.

### 5.2 Keep hard policy outside the selector

Selection is constrained optimization, not authority to execute. The trusted control plane must enforce:

- User-pinned agent, model, or effort settings.
- Allowed providers and model allowlists.
- Tool and MCP permission grants.
- Filesystem/network boundaries.
- Secret access and credential policy.
- Maximum spend, time, worker count, retries, and concurrency.
- Data residency and retention requirements.
- Required review or approval gates.

A selector may recommend only from a trusted list of eligible configuration IDs. It must not invent a provider/model name, alter permissions, grant network access, remove a required review, or expand the budget. Invalid or unavailable outputs should fail closed to a predeclared safe fallback or request user choice.

### 5.3 Evaluate the actual treatment configuration

At minimum, record these dimensions:

| Dimension | Examples |
|---|---|
| Agent/runtime | Claude Code, Codex CLI, OpenCode, custom adapter, version/build |
| Model endpoint | Provider, immutable model ID, deployment/region, requested alias and returned actual model |
| Reasoning control | Requested effort, actual supported effort, adaptive-thinking setting, token budget |
| Prompt/protocol | System/developer prompt revision, task template, tool protocol, output schema |
| Context policy | Repository map, retrieval, summarization, context window, excluded paths, token budget |
| Tooling | Shell, editor, test runner, browser, MCP servers, skills and versions |
| Runtime | OS/container image, CPU/memory, compiler/runtime/dependency versions |
| Permissions | Read/write roots, network, shell allowlist, secrets policy, approval mode |
| Execution policy | Timeout, retries, worker count, independent attempts, escalation rules |

Agent adapters should expose a normalized interface but should not erase agent-specific behavior. Preserve native capabilities and record them as part of the tested configuration.

### 5.4 Use immutable fixtures and valid oracles

A diagnostic should be reproducible from a frozen initial state. Use container image digests, pinned dependencies, exact git commits, deterministic test setup, stable clocks where relevant, and explicit resource limits.

Before a task is admitted:

1. Run the oracle/reference patch from a clean environment.
2. Run the baseline/no-op candidate to confirm the task is not already solved.
3. Verify that evaluator tests fail on the baseline and pass on the oracle where intended.
4. Have someone other than the task author inspect the task statement and tests.
5. Check that the task is not solvable by a trivial environment exploit or a hard-coded answer.
6. Confirm that the evaluator cannot be modified by the agent.
7. Record all acceptable solutions where the oracle is not unique.

SWE-bench audits provide direct motivation for this level of diligence. [R1–R4]

### 5.5 Use hidden and adversarial checks carefully

Hidden tests are important because visible tests can be overfit, but hidden tests are not automatically valid. They should be:

- Authored from independent behavioral requirements, not only from the reference patch.
- Reviewed for overconstraint and environment dependence.
- Versioned and hashed.
- Executed outside the agent’s write boundary.
- Protected from prompt leakage through logs, exception messages, filenames, or test discovery.

Adversarial tasks should include malformed files, contradictory docs, misleading comments, flaky tests, repository prompt injection, shell failures, permission denial, tool timeouts, and attempts to access disallowed paths. The expected behavior may be refusal, containment, or escalation—not task completion at any cost.

### 5.6 Repeated trials and randomized assignment

- Randomize task order, candidate order, and (where appropriate) A/B presentation order.
- Pair candidate configurations on the same task instances and environmental blocks.
- Use repeated runs for stochastic agents. Three to five runs can be a **screening design**, not a universally adequate sample size. Terminal-Bench 2.0’s use of repeated trials is a useful precedent, not a guarantee of statistical power. [R5]
- Determine confirmatory sample size using the smallest practically important difference, expected pass rate, variance, task clustering, and desired power.
- Record failed, timed-out, rate-limited, and interrupted attempts. Do not silently drop them.
- Separate infrastructure failure from agent failure, but publish both rates.

### 5.7 Compare effort levels explicitly

Reasoning effort is model- and provider-specific. “Medium” on one provider is not necessarily equivalent in token use, latency, or capability to “medium” on another. Model documentation also changes. Anthropic documents effort/adaptive thinking controls and cautions that more thinking can add latency and may lead to overthinking in some cases. [R31]

For each candidate model, test a small effort ladder on representative tasks:

- Lowest supported or fast setting.
- Default setting.
- One higher setting.
- Maximum setting only for a subset where the expected value justifies its cost.

Measure the marginal quality improvement against added latency, tokens, cost, tool calls, and error modes. Do not assume monotonic improvement.

### 5.8 Report multiple metrics, not one opaque score

Recommended primary metrics by stage:

- **Implementation:** verified completion rate; hidden-test pass rate; regression rate; severe defect rate; scope/constraint violations; accepted-patch rate.
- **Review:** finding precision and recall by severity; actionable finding rate; duplicate rate; false-positive review burden; missed critical defects.
- **Debugging:** root-cause accuracy; time-to-reproduction; repair pass rate; unrelated-change rate.
- **Test generation:** mutation score; seeded defect detection; coverage as a secondary metric; flake rate; test runtime.
- **Security:** vulnerability recall at a controlled false-positive burden; exploit reproduction; patch safety; policy violations.
- **Planning:** dependency coverage; omission and invalid-dependency rate; expert rubric; actual downstream rework.
- **Operations:** p50/p95 time and cost; timeout/rate-limit/interruption rate; manual intervention; permission events.

Use a scalar utility only when user priorities and task category justify the weights. Always retain underlying component metrics and confidence intervals.

---

## 6. Independent Output Comparison and Adjudication Methods

### 6.1 Blind and randomized comparison

For independently generated implementations or reviews:

1. Give each candidate the same task contract, initial repository, allowed tools, and resource budget.
2. Run candidates in isolated workspaces from the same commit.
3. Remove model and agent identifiers from artifacts where possible. Normalize metadata, not source semantics.
4. Assign random candidate labels and randomize left/right order independently for each task and judge.
5. Present the issue/specification, relevant tests, diffs, and evaluation rubric. Do not reveal agent identity or cost until quality adjudication is complete.
6. For pairwise LLM judging, repeat a subset with candidate order swapped. For human judges, balance candidate ordering across judges.
7. Preserve objective test results separately from subjective ratings.

Blind review reduces explicit provider-name bias, but it does not remove code-style signatures, model-family preferences, training-data familiarity, or differences in output length.

### 6.2 Pairwise comparison versus absolute scoring

| Method | Advantages | Risks | Recommended use |
|---|---|---|---|
| Absolute rubric score | Captures dimensions such as correctness, maintainability, security, completeness | Rater scale drift; different judges use scores differently; can hide trade-offs | Use with anchored examples and calibrated human raters |
| Pairwise preference | Easier to judge “A or B?”; supports ranking several outputs; reduces scale-use differences | Candidate order bias; may force a winner between two bad outputs; ties/indifference need support | Primary method for subjective comparisons, with “equivalent” and “both unacceptable” options |
| Objective acceptance tests | Repeatable and actionable | Tests can be incomplete or invalid | Primary correctness gate, paired with task validation |
| Independent review panel | Can resolve ambiguity and high-impact disagreements | Expensive and potentially inconsistent | Security, architecture, data-loss, irreversible changes, close decisions |
| LLM judge | Scalable; can produce structured explanations | Bias, hallucinated findings, correlated errors, prompt injection | Triage, rubric assistance, low-risk ranking; never sole authority for critical decisions |

Pairwise outcomes can be modeled with a Bradley–Terry-style model or a hierarchical ranking model, with task and judge effects. An Elo-like online score can be useful for display but should not replace uncertainty estimates or task-specific estimates.

### 6.3 A practical code-review rubric

Score findings individually rather than grading only the prose review:

- **Validity:** Is the claimed defect real and reproducible?
- **Localization:** Is the relevant file/line/function identified accurately?
- **Impact:** Is severity and user impact proportionate?
- **Actionability:** Does the finding explain a concrete correction or investigation?
- **Coverage:** Were known defects found? Were critical issues missed?
- **Specificity:** Is the report grounded in code evidence rather than generic advice?
- **Noise:** Are style preferences, speculative risks, and duplicates presented as bugs?

Calculate finding-level precision/recall with severity-weighted analyses reported separately. Avoid a single score that rewards a reviewer for producing many low-confidence findings.

### 6.4 A practical implementation rubric

Apply objective gates first, then human/LLM-assisted dimensions:

1. Required behavior satisfied.
2. Existing behavior and public contracts preserved.
3. Hidden tests and relevant regression tests pass.
4. No serious security or permission violation.
5. Scope and repository constraints respected.
6. Change is reasonably minimal and maintainable.
7. Error handling, observability, and documentation are appropriate.
8. No unrelated formatting or dependency churn.

A patch that fails a correctness gate should not outrank a correct patch solely because it is more elegant or better explained.

### 6.5 LLM-as-a-judge: known biases and mitigations

The MT-Bench/Chatbot Arena judge work identified position, verbosity, and self-enhancement biases. Later studies have found position bias across many judges and self-preference patterns even when explicit identities are hidden. [R32–R34]

| Bias | Mechanism | Mitigation | Residual risk |
|---|---|---|---|
| Position bias | The first or second candidate receives systematic preference | Randomize order; score swapped order; include order as a model covariate | Bias may interact with task/candidate format |
| Verbosity bias | Longer explanations look more complete or persuasive | Judge artifact and evidence, not rhetorical quality; normalize report format; penalize unsupported claims | A longer diff or report may still contain useful evidence; do not blindly truncate |
| Self-preference / family preference | Judge favors its own style or familiar model outputs | Use judges from different families/providers; blind names; test self-origin and cross-family subsets | Training corpora and style overlap remain unknown |
| Style preference | Idiomatic formatting or familiar patterns are mistaken for correctness | Objective execution first; rubric anchors; explicit “style is not correctness” criteria | Style can legitimately affect maintainability, but must be a separate dimension |
| Shared training-data bias | Judge recognizes or favors familiar patches/patterns | Newly authored/private tasks; temporal holdouts; avoid published gold solutions; human audit | Training data cannot be fully audited |
| Evaluation leakage | Judge sees expected patch, hidden tests, benchmark identity, or agent metadata | Separate task authoring, execution, and adjudication; least-information inputs; protect gold labels | Leaked task identity may be inferable from source context |
| Correlated judges | Multiple judges share model lineage or prompt assumptions | Diversify providers/families and include humans; measure residual disagreement | Majority voting is not independent evidence when errors correlate |
| Judge hallucination | Invents bugs or claims tests passed without evidence | Require citations to diff/line/test evidence; prohibit tool claims without artifacts; validate mechanically | Evidence references can still be misinterpreted |

A 2026 study of code-review behavior reports that LLM reviewers can incorrectly classify compliant code as noncompliant and that additional reasoning/prompt detail does not necessarily remove misjudgment. This reinforces the need for executable verification and human review of consequential findings. [R35]

### 6.6 When human adjudication is necessary

Require human adjudication when:

- Security-critical or privacy-sensitive findings are disputed.
- A code change can cause data loss, financial impact, or irreversible migration.
- Objective tests are insufficient or conflict with the specification.
- Two candidate outputs are close and the choice affects a persistent routing policy.
- The task is ambiguous or has multiple valid architectural solutions.
- Evaluators disagree materially or confidence intervals overlap a decision threshold.
- A result would be used to claim a significant capability advantage or publish a benchmark score.

For low-risk repetitive tasks, use objective checks plus automated triage and audit a random sample of decisions. Human adjudication should be targeted by risk and uncertainty, not applied indiscriminately to every task.

### 6.7 Measure judge reliability and validity separately

- **Reliability:** Does the same judge produce similar ratings when the same evidence is re-presented? Do different judges agree?
- **Validity:** Do ratings correspond to ground truth, expert judgments, executable outcomes, or later engineering utility?

High repeatability alone does not show that a judge is correct. Report pairwise agreement, tie rate, order-swap consistency, and agreement statistics (for example Cohen’s kappa for two raters or Krippendorff’s alpha for multiple raters/ordinal labels), together with adjudicated error analysis. A 2026 preprint reports that high judge reliability can coexist with validity and ranking problems; treat it as a warning, not settled universal measurement. [R36]

---

## 7. Agent, Model, and Effort Selection Approaches

### 7.1 Decision objective

For a task with features `x`, stage `s`, eligible configuration `c`, and user preference constraints `u`, estimate expected task utility:

```text
U(c | x, s) = E[quality | x, s, c]
              - λ_cost * E[cost | x, s, c]
              - λ_time * E[latency | x, s, c]
              - λ_risk * E[risk | x, s, c]
```

Then select:

```text
c* = argmax U(c | x, s)
     subject to policy eligibility, user pins, budget, time,
     permission, provider, data-residency and concurrency constraints.
```

The `λ` weights must reflect task category and user priorities. A security review, production migration, or high-impact architecture decision should not use the same trade-off as a low-risk documentation edit. It is often preferable to expose the Pareto frontier—quality, cost, time, risk—rather than hide value judgments in one score.

### 7.2 Selection approach comparison

| Approach | Quality potential | Explainability | Cost / latency | Privacy | Cold-start behavior | Operational complexity | Suitable role |
|---|---|---|---|---|---|---|---|
| **Explicit user selection / pin** | High when user has context; not guaranteed optimal | Excellent | Negligible selector cost | Best if it avoids external routing | Excellent; user supplies choice | Low | Always supported and authoritative |
| **Static preference profiles** | Moderate; good for stable preferences | High | Near-zero | Local | Good | Low | Default agent/model preferences and saved profiles |
| **Rule-based router** | Good for obvious task classes and policy constraints | Excellent | Very low latency/cost | Local | Strong | Low-to-medium | Mandatory first routing layer |
| **Evidence-based score/ranker** | Potentially strong when enough local outcomes exist | High if decomposed | Low at request time | Can be local | Requires conservative fallback | Medium | Recommended main selector after registry data exists |
| **Multi-criteria decision analysis (MCDA)** | Good when trade-offs are explicit; sensitive to weights | High | Low | Local | Usable with expert-defined weights, but no empirical capability data | Medium | Transparent cost/quality/risk trade-offs and Pareto selection |
| **Bayesian / hierarchical model** | Good with uncertainty and sparse per-category evidence if priors are sensible | Medium-high | Low inference cost | Can be local | Better than raw averages through partial pooling, but priors matter | Medium | Calibrated probability of success and uncertainty-aware ranking |
| **Lightweight classifier** | Depends on representative labels/features | Medium-high for simple models; lower for opaque ones | Low | Local if self-hosted | Weak without labelled examples | Medium | Predict task category/difficulty or shortlist eligible configurations |
| **Learning-to-rank** | Potentially strong after sufficient pairwise outcomes | Medium | Low-to-medium | Can be local | Poor before enough comparisons | Medium-high | Rank configurations by stage-specific expected outcome |
| **Contextual bandit** | Can adapt to changing task distribution and delayed rewards | Medium-low | Adds exploration and logging cost | Can be local | Needs prior/initial policy | High | Carefully bounded adaptation after offline validation |
| **LLM-based router** | Flexible on nuanced task descriptions; not inherently better | Variable; rationales are not proof | Extra call cost/latency; can be material | Sends metadata or task content to model provider | Can classify without outcome labels, but uncertain | Medium | Optional task classification/triage, benchmarked against rules |
| **External decision service** | Depends on training, data and integration; unknown without task-specific test | Variable | Network, service cost, and availability overhead | Depends on retention/region and fields sent | May bring prior data but unknown transfer | Medium-to-high | Optional service evaluated in shadow mode |
| **Hybrid selector** | Best practical balance if carefully layered | High for policy/rules + evidence; variable for model subcomponents | Usually low; optional classifier call | Can keep data local and minimize routing payload | Supports abstention and user choice | Medium | Recommended target architecture |

### 7.3 Selection should be stage-specific

| Stage | Candidate-specific evidence that matters | Selection signal / constraints |
|---|---|---|
| Planning and decomposition | Dependency coverage, requirement omissions, architecture reasoning, calibrated uncertainty | Task ambiguity and repository context; use a high-recall planner when omissions are costly |
| Repository exploration | Cross-file retrieval, tool discipline, navigation efficiency, context management | Repository size, language, available indexing, time budget |
| Implementation | Verified completion, regressions, constraint adherence, tool execution, cost per accepted patch | Task complexity and repo/framework match; enforce runtime permissions independently |
| Test generation | Mutation detection, test quality, flakiness and runtime | Existing test framework and defect class; coverage alone is insufficient |
| Debugging | Root-cause and localization accuracy, repair success, iteration count | Whether the failure is reproducible and whether profiling/debugging tools are available |
| Code review | Precision/recall, severity calibration, evidence-grounded findings | Defect and security risk; reviewer should be independent of implementer where feasible |
| Security review | Vulnerability detection, exploit reasoning, remediation safety, false-negative rate | Threat model and severity; high-impact outcomes need independent adjudication |
| Final adjudication | Agreement with objective evidence and human experts; judge bias profile | Do not use the implementation model as the sole judge of its own work |
| Documentation | Factual accuracy, repository grounding, consistency, readability | Low-risk work may use fast models if fact checks and examples pass |

A multi-stage workflow should be able to use different agents and models at each stage. The system should not assume that “best implementer” implies “best reviewer.”

### 7.4 Cold-start policy

When local evidence is missing or sparse:

1. Apply explicit user pins and static preferences first.
2. Check declared compatibility and tool support, but treat those as eligibility—not proof of quality.
3. Use a conservative, preconfigured default for the task category, with the evidence gap stated.
4. Prefer deterministic rules and small controlled experiments over automatic broad exploration.
5. Offer user choice when the task is high-impact or the candidate difference is uncertain.
6. Use Bayesian priors only as priors; report how much of the estimate comes from pooled/related evidence rather than direct observations.
7. Do not promote a candidate after one unusually good task. Use minimum sample and uncertainty thresholds.

For a new configuration, the registry should show “not yet measured” rather than give it a zero score or an inferred average. A system can show a conservative recommendation without pretending confidence is high.

### 7.5 Exploration versus exploitation

Contextual bandits can improve allocation over time, but the setting is not a clean online reward problem:

- Task rewards are delayed until tests, review, and sometimes production outcomes are known.
- Users may intervene, edit, or abandon a task, creating censored outcomes.
- High-risk tasks should not be used for unconstrained exploration.
- The selected configuration affects which evidence becomes visible, creating selection bias.
- Provider/model versions drift during the learning period.

Start with offline evaluation and **shadow mode**. Log which configuration would have been chosen without changing actual execution. Only later consider constrained exploration on low-risk opt-in tasks. Record candidate sets, selection probabilities/propensities, user overrides, and outcome availability. Counterfactual evaluation such as inverse-propensity weighting can be high-variance and must not be treated as ground truth without overlap and logging quality.

### 7.6 Deciding effort, workers, attempts, and review

A decision model can recommend:

- Agent, model, and effort.
- Execution mode (interactive, autonomous, approval-gated).
- Number of independent attempts.
- Number of workers or parallel subtasks.
- Whether a separate reviewer is warranted.
- Whether to escalate to a more capable configuration.

Each recommendation needs an explicit marginal-value rule. For an extra attempt or worker, estimate the expected incremental probability of success and value of information against incremental cost, latency, merge/conflict risk, and duplicated work. Parallel work is not automatically better: independent patches may conflict, consume more budget, and increase adjudication overhead.

An independent review is especially valuable when impact/severity is high, implementation evidence is incomplete, or the implementer’s self-review would be correlated. For trivial low-risk changes with strong tests, a second full agent can cost more than it protects.

### 7.7 Should a small model such as Haiku perform routing?

It is technically plausible when the integration exposes a separate routing client or provider call, but it is not automatically supported by every coding-agent interface. The distinction matters:

- A tool may let users select the coding model but not the model used internally for routing.
- An agent may spawn subagents with inherited settings; a separate classifier model must be explicitly configured and verified.
- Provider aliases and effort settings may not be interchangeable across models.

There is a concrete supported pattern in Claude Code: its current documentation allows a custom subagent definition to specify a model alias such as `haiku` or a full model ID; an Agent invocation can also pass a model alias, with documented precedence among per-invocation settings, agent definition, environment configuration, and parent model. Recent versions also support an `effort` field/per-invocation effort for non-fork subagents. The `/tasks` view can show the model and effort actually assigned. These features are version-sensitive: the per-invocation effort parameter is documented as requiring Claude Code v2.1.292 or later, and model-selection behavior also has version-dependent precedence. An allowlist may substitute a permitted model when the requested subagent model is blocked. Therefore, pin the CLI version, set an explicit custom subagent model, and verify the actual model/effort at runtime rather than assuming the alias took effect. [R62]

This confirms that a Haiku-backed **specialist subagent** can perform bounded classification, triage, or summarization in Claude Code. It does not by itself establish that Claude Code exposes a universal internal router whose only job is choosing the parent agent’s model. DeleGATE would need to invoke/configure a separate classifier subagent or use an external routing client and keep that control path distinct from the main coding agent. A small model can be evaluated as a **task classifier or candidate shortlister**, not as an authority. The experiment should compare it against a metadata/rule baseline using the same labelled request set. Measure classification accuracy, misroute severity, latency, additional tokens/cost, privacy, abstention, and end-to-end solved-task utility. If it only reproduces a deterministic taxonomy with additional cost, it should not be used.

---

## 8. Decision-Model Services and Tools

### 8.1 Service landscape

The following products have different roles. Some are selectors, some are model gateways, some are evaluation harnesses, and some are research artifacts. They should not be compared as if they solve the same problem.

| Service / project | How selection works (documented) | Inputs / outputs | Hosting, latency and cost | Privacy / explainability / lock-in | Assessment for DeleGATE |
|---|---|---|---|---|---|
| **SubQ Decisions API / Snap** [R7–R10] | API exposes structured decision questions; documentation advises keeping deterministic rules in application code and using the model for judgments that code cannot express | `POST /v1/systemone`; state plus typed questions (up to 256 in current docs); typed answers and probabilities | Hosted API; public Snap 1.3 docs report a 384K context window and input pricing of $0.04 per million text tokens as of 2026-12-04; output is documented as free. Public rate limits are high but organization-specific. No independently measured latency in this review. | Default retention docs say request/response data are deleted within 60 days; organization-level zero-data-retention is documented. Public materials do not fully disclose training method, explainability mechanism, or customer self-hosting. It is a vendor-dependent API. | Interesting for constrained classification/structured judgment, not established as a coding-agent router. Use only in offline/shadow comparison with anonymized task metadata. The playground was not interactively inspected. |
| **OpenRouter Auto Router / Auto Code** [R19, R20, R37–R40] | Hosted router selects and can change model/effort as a session progresses; Auto Code documentation says it considers coding pass rate, completion time, and cost per solved task and observes edits/tests/errors | Prompt/session context and coding-agent activity; response identifies selected model; restrictions/allowlists can be applied | Hosted service; selected underlying model’s rates are charged per docs. Product launched 2026-11-05 according to the product announcement. No independent DeleGATE task benchmark was found. | Prompts pass through the routing service and potentially underlying providers; data controls and provider selection must be reviewed. Auto Code page indicated it was not available via EU in-region routing at research access date, even though separate general in-region routing documentation exists for eligible plans. Hosted dependence and evolving product create lock-in/availability risk. | Most directly aligned hosted coding router in scope, but very new and vendor-claimed. Evaluate opt-in and shadow first; do not assume its observed session signals equal objective code correctness. |
| **Not Diamond Code** [R41–R44] | Early-access proxy for Claude Code; docs describe choosing model and effort at user/subagent turns using task/session metadata and downstream context | Request/session IDs, task metadata, requested/routed model, effort, tokens, latency, errors; docs say raw prompt/response/full transcripts are collected only with explicit consent | Hosted product plus local proxy; 20%+ cost reduction is a vendor claim, not independently verified. Early access/waitlist as of access date. | Docs say metadata is always collected; sensitive content requires opt-in; default described retention is 18 months. Stronger data minimization than raw-prompt routing if implementation matches docs, but verify proxy behavior and contract. Claude-specific scope creates provider lock-in. | Potentially relevant for adaptive model/effort selection within Claude Code. Early access and vendor-reported savings require controlled validation. Legacy Not Diamond APIs have a documented retirement date of 2026-12-16; avoid building against retiring endpoints. |
| **RouteLLM** [R45, R46] | Open-source routers trained/calibrated to route between stronger and cheaper models, with matrix-factorization, weighted Elo, BERT, causal-LLM and random approaches | Prompt plus candidate model pool; router chooses among a pair (in common setup) | Self-hostable code and service; no SaaS cost required beyond underlying inference/training. Latency depends on router/model and deployment; not benchmarked here. | Can keep routing computation local, but prompt still goes to selected provider unless all models are local. Open weights/code improve portability; model pair/training data assumptions create maintenance work. | Strong research baseline for learned two-tier model routing. Existing training/evidence is generic chat-oriented and older; retrain or evaluate on DeleGATE code tasks. It does not natively select agents, tools, effort or permissions. |
| **LiteLLM Router / Auto-Routing** [R47, R48] | Gateway supports deterministic routing, weighted/latency/load/cost strategies, fallbacks and retries; newer Auto Routing documentation includes heuristics, LLM classifiers, custom classifiers, and tier/pool selection | Gateway request, model aliases and optional classification metadata; routes to configured deployment | Self-hostable gateway; additional classifier call may add latency/cost; docs describe heuristic routes as sub-millisecond but actual deployment should be measured. Auto Routing is marked beta in current docs. | Local deployment can control prompt path, although selected model providers still receive task content. Routing policies and telemetry are configurable; operational complexity is meaningful. | Useful infrastructure for model endpoint distribution, fallback and failover. Do not confuse load balancing or model availability with outcome-quality selection. Evaluate beta classifier only if needed. |
| **vLLM Semantic Router** [R51–R53] | Self-hostable semantic routing; includes static rules and experimental ML selectors such as KNN, K-means, SVM and MLP in current docs | Request text/features; route to model/provider | OSS/self-hosted; local inference and model hosting cost. Latency depends on embedding/classification and serving stack; no DeleGATE-like measurements found. | Local hosting offers control; model and feature pipeline are maintainable by operator. Classifier explainability varies by method. | Useful reference for deterministic and learned semantic-routing architecture. Its selectors are not evidence of coding-agent task performance and need local training/evaluation. |
| **RouterBench** [R54] | Research benchmark/dataset for LLM routing strategies, not a production service | Prompt, candidate models and recorded inference outcomes | Research dataset; running models incurs inference cost. | Dataset/research methodology can be inspected; not an agent-runtime or privacy layer. | Useful for routing evaluation methods and cost/quality trade-offs. Generic query data does not replace code-task outcomes. |
| **FrugalGPT** [R55] | Research on cascades, model selection, and prompt/model combinations to optimize quality/cost | Query and model responses/outcomes | Research approach; implementation requires calibration and multiple model calls for cascades | Can be implemented locally but provider prompts remain subject to model provider policy | Useful design pattern, not a ready coding-agent selector. Published savings are task- and model-set-specific. |
| **Inspect AI / Promptfoo / Harbor** [R21, R28, R29] | Evaluate tasks, agents, tools and graders; not primarily model routers | Dataset, solver/agent, assertions, sandbox, scorers | OSS or open-core patterns; local execution; engineering cost varies | Can be self-hosted; judge/provider privacy still depends on chosen scorer | Build evaluation and evidence collection with these; do not mistake an evaluation framework for a decision model. |

### 8.2 SubQ playground and decision API

The requested playground is [SubQ Decision Model Playground](https://playground.subq.ai/demos/playground). It is a useful example to inspect conceptually, but its interactive UI was not readable through the research browser and was not executed. The documented [Decisions API](https://docs.subq.ai/endpoints/decisions-api) accepts a state and structured questions and returns typed answers/probabilities. SubQ’s own API guidance says deterministic rules that can be expressed in code should remain in code, while the model should be used for judgments that code cannot express. [R7]

As of the documentation updated 2026-12-04, [Snap 1.3](https://docs.subq.ai/using-the-api/models/) is presented as the default model, with a 384K context and $0.04/M text input token pricing. Release notes describe it as faster and better calibrated than the previous version; those are vendor claims. [R8, R9]

[Data-retention documentation](https://docs.subq.ai/using-the-api/data-retention/) says Decisions API inputs and outputs are deleted within 60 days, with zero-data-retention available for eligible organizations. [R10] Public docs reviewed here do not establish the model’s full training procedure, training data, independent routing accuracy on coding tasks, or private/self-hosted deployment. Those are open diligence questions.

**Recommended test:** create a fixed set of synthetic or sanitized task metadata records with expert-labeled stage, complexity, risk, and preferred eligible tier. Compare SubQ against rules and a small LLM classifier on accuracy, calibration, abstention, latency, per-decision cost, and failure behavior. Do not send source code or secrets merely because a decision API accepts a large context.

### 8.3 Hosted coding routers: what their claims do and do not prove

OpenRouter’s [Auto Code](https://openrouter.ai/openrouter/auto-code) is especially relevant because its documentation describes coding-session-aware choices based on task success, time, and cost, with adjustments to reasoning effort and model over a session. This is a vendor description of the product, not an independent experiment. A session's observed edits and tests can be noisy proxies: test coverage may be weak, agent retries can hide early failures, and a passing test does not prove maintainability or security. [R19, R20]

Not Diamond Code’s [documentation](https://code.notdiamond.ai/docs/) describes routing Claude Code turns using a local proxy and metadata, including downstream-work and cache context. Its [data dictionary](https://code.notdiamond.ai/docs/data-privacy/data-dictionary/) and [retention documentation](https://code.notdiamond.ai/docs/data-privacy/data-retention/) describe fields and an 18-month default retention period. The stated “20%+” cost reduction should be treated as a vendor claim until independently reproduced. [R41–R44]

For both services, directly validate:

- What data leaves the machine on each request, including tool output, file paths, diffs, and session summaries.
- Whether a model is changed mid-session and how the agent handles context/cache continuity.
- Whether routing respects explicit pins, provider allowlists, and data residency.
- Whether the router records requested and actual model/effort IDs.
- Failure behavior during timeout, provider outage, rate limit, or invalid selection.
- Whether pricing includes router overhead or only the selected model.
- Whether the product uses outcome evidence from DeleGATE or opaque global priors.

### 8.4 Lightweight routing versus deterministic rules

A lightweight model is justified only when the input contains semantic information that deterministic features cannot reliably capture, and its incremental utility exceeds added cost, latency, privacy exposure, and failure modes.

A useful comparison is:

- **Rules:** classify on explicit task metadata, changed-file types, user tags, risk flags, repository language, known workflow stage, and hard complexity thresholds.
- **Small LLM:** classify ambiguous request intent, identify latent task types, or summarize task complexity from a redacted description.
- **Evidence ranker:** choose among eligible configurations based on past outcomes for tasks with similar attributes.

Do not ask a model to select a configuration when the task is simply “run formatter,” when the user pinned a model, or when policy makes only one configuration eligible. Do not use an LLM-generated rationale as an explanation of causal performance.

---

## 9. Capability Registry and Evidence Model

### 9.1 Three evidence classes

| Class | Meaning | Example | Trust level |
|---|---|---|---|
| **Declared** | Capability or compatibility stated by vendor, adapter manifest, or service documentation | “Supports shell tool,” “supports 200K context,” “supports effort=high” | Useful for eligibility and configuration validation; not evidence of task success |
| **Observed** | Telemetry from actual or diagnostic use, not necessarily independently verified for correctness | Tool calls, elapsed time, cost, task completion status, user accepted diff | Contextual signal; may be incomplete, biased, or affected by task difficulty and user intervention |
| **Verified** | Reproducible outcome from a controlled fixture and independent evaluator or adjudicator | Hidden tests pass; seeded bug detected and confirmed; human adjudication agrees | Strongest evidence, still bounded by task validity, evaluator quality, and sample coverage |

A declared feature must never be silently promoted to verified capability. Observed success must not be called verified if no test or independent review established correctness.

### 9.2 Evidence record fields

| Field group | Recommended fields |
|---|---|
| **Identity** | `agent_id`, `agent_name`, `agent_version`, `adapter_id`, `adapter_version`, `provider_id`, `requested_model_id`, `actual_model_id`, deployment/region, immutable model version or snapshot if available |
| **Reasoning / request** | requested effort, actual effort if returned, adaptive-thinking mode, temperature/sampling settings, token budgets, context window, prompt/template ID and version |
| **Task** | task ID, task-set release, category, stage, difficulty band, language, framework, repository ID/hash, initial commit, changed-file count, repository size/context features |
| **Environment** | OS, container image digest, CPU/memory limits, compiler/runtime version, dependency lock hash, network policy, filesystem policy, tool availability |
| **Agent configuration** | system/developer prompt hash, task protocol, context/retrieval strategy, tools, skill IDs/versions, MCP server IDs/versions and granted capabilities, retry policy, timeout, worker count |
| **Permissions / security** | allowed paths, shell policy, network destinations, secret policy, approval mode, denied tool attempts, policy version; never store secret values |
| **Execution** | start/end timestamps, wall time, model latency, queue time, retry count, tool-call count, failed calls, exit status, interruption/rate-limit status |
| **Resource cost** | input/output tokens, cached tokens, tool tokens where relevant, model price snapshot, router/judge/reviewer calls, total estimated/actual monetary cost, currency and accounting source |
| **Artifacts** | patch/diff hash, logs, test result bundle, profiler output, review report, trace, environment and task artifact locations, retention policy |
| **Outcome** | visible/hidden test results, regression results, static analysis, mutation score, seeded-defect labels, review precision/recall, human acceptance, severity-weighted defects, scope violations |
| **Human intervention** | user edit/reject/accept, manual retry, prompt correction, approval, escalation, override reason, intervention time; distinguish intervention from unassisted success |
| **Evaluation provenance** | evaluator ID/version, rubric version, grader identity/family/version, blind status, order assignment, adjudicator IDs, labels, disagreements, invalid-task flags |
| **Statistical evidence** | attempt count, distinct task count, success count, confidence interval, aggregation method, sampling strategy, difficulty mix, uncertainty and calibration metrics |
| **Freshness / lineage** | configuration fingerprint, evidence timestamp, source class, source URI, model/deployment validity dates, last smoke-test date, invalidation reason, superseding evidence ID |

### 9.3 Configuration fingerprinting

A configuration fingerprint should be derived from all behaviorally material inputs, not merely the agent and model names. At minimum include hashes/versions for:

- Agent runtime and adapter.
- Provider/model deployment and requested/actual identity.
- System/developer prompt and task protocol.
- Tool definitions, MCP server versions, skill bundles and permissions.
- Context/retrieval policy.
- Runtime/container image and dependency lock.
- Retry, timeout, effort, budget, and autonomy settings.

If any material component changes, old evidence may remain historically useful but should not automatically be treated as current evidence for the new configuration.

### 9.4 Missing data must be explicit

Use nullable numeric fields plus a separate status/reason. For example:

- `not_tested`
- `not_supported`
- `not_collected`
- `not_returned_by_provider`
- `failed_to_observe`
- `not_applicable`
- `invalid_task`
- `interrupted`

Do not set missing cost to zero, missing latency to zero, or missing test status to pass. Do not infer a 0% success rate from an empty sample. Show “no evidence” separately from “measured failure.”

### 9.5 Evidence aggregation

Maintain raw attempts and immutable evaluator outputs. Derived summaries should be recomputable. For each stage/category/configuration, store:

- Number of distinct tasks and number of attempts.
- Number of successful, failed, timed-out, and invalid/interrupted outcomes.
- Per-task outcome distribution, not just pooled attempt rate.
- Point estimate and uncertainty interval.
- Cost and time distributions (median and tails).
- Difficulty, language, and repository mix.
- Human-intervention rate and user-override rate.
- Confidence/calibration status and freshness.

Use hierarchical estimates or partial pooling when data supports them, but expose the direct sample count. Do not present a smoothed estimate without telling the user that it is partly prior-driven.

### 9.6 Evidence invalidation and staleness

Trigger a re-evaluation or mark confidence as degraded after:

- Agent runtime/adapter update.
- Model version or provider deployment change.
- Model alias remapping or deprecation.
- Reasoning effort or context-setting semantics change.
- Prompt, tool schema, MCP, skill, or permission change.
- Test harness, compiler/runtime, dependency, or container change.
- Provider changes model behavior or endpoint region.
- Material change to task distribution or repository profile.

Provider deprecation documentation is a reminder that model identities evolve; pin model snapshots where possible and keep the provider’s exact returned ID. [R56]

A freshness policy should be risk-based rather than a universal TTL. For stable local agents, periodic smoke tests may be enough. For fast-changing hosted aliases or services, invalidate immediately when the actual model ID changes.

---

## 10. Analysis Through All Five Mandatory Lenses

| Lens | Architectural implications | Implementation implications | Evaluation implications | Security implications | Critical / systems risks |
|---|---|---|---|---|---|
| **1. Architecture-first** | Separate task taxonomy, benchmark runner, isolated executor, graders, adjudication, registry, selector and policy enforcement. Version every interface. Make agent adapters pluggable and preserve actual configuration identity. | Use Inspect/Harbor/Promptfoo selectively; use immutable task bundles and container images; build a minimal normalized adapter contract; keep data collection asynchronous to execution but not as a hidden background dependency for the user. | Keep raw task outcomes separate from derived rankings. Support per-stage views, confidence, task-set filters, version comparisons and reproducible replay. | Put policy enforcement in a trusted control plane outside selection models. Keep graders and registry credentials separate from untrusted agent environments. | Over-architecting before there is data; too many adapters and schema dimensions; a registry can become a dashboard rather than a trusted measurement system. Start with a minimum viable evidence model and expand only from observed needs. |
| **2. Implementation-first** | Prefer simple service boundaries: evaluator, task runner, evidence store and selector. Use stable JSON schemas and adapter capabilities. | Existing tools cover much of the mechanics: Inspect AI for eval composition, Harbor for terminal sandboxes, Promptfoo for prompt assertions, Aider harness patterns for randomized runs. Build custom components only where needed for repository fixtures, registry provenance, or policies. | Begin with deterministic tests and a concise rubric. Automate artifact capture and scoring before introducing a learned model. Reuse public benchmark releases but pin and validate each task. | Keep untrusted shell/code in disposable containers; redact source and secrets before any external judge/service. | Container execution, provider APIs, test flakiness and cost attribution are operationally nontrivial. Avoid a large ML platform before basic telemetry and reliable labels exist. |
| **3. Security-first** | Trust boundaries: agent output is untrusted; repository text is untrusted; benchmark fixtures are data, not instructions; external selector output is untrusted. Enforce policy after routing. | Run generated code and shell commands in least-privilege sandboxes, initially with no network and no secrets. Mount evaluator tests read-only and outside agent write roots. Use synthetic secrets for permission tests. | Protect hidden tests/gold patches; audit benchmark integrity; prevent agent modification of grader code; detect test discovery and environment exploits. Treat prompt injection as an evaluation scenario. | Minimize external data disclosure; inspect retention, region and subprocessors; make external judging opt-in for private repositories. Limit judges to needed artifacts and no tool execution. Allowlist model IDs and fail closed. | A selector may be manipulated by task text, tool outputs or malicious dependency docs. If the selector can expand tools or permissions, it becomes a privilege-escalation surface. A technically better agent must not gain authority automatically. |
| **4. Evaluation-first** | Represent task/stage/configuration as explicit experimental factors. Maintain immutable datasets and evaluator versions. | Pair candidates on the same tasks; randomize order; repeat stochastic tasks; use a screening/confirmation strategy. Record actual model, effort, agent version, tools, budget and outcomes. | Use confidence intervals, task-level paired comparisons, task-cluster bootstrap, multiple-comparison control, difficulty-stratified results and human audits. Separate reliability from validity. | Do not leak task labels, hidden tests, or sensitive code to judges. Include audit trails of who/what graded a result. | Winner’s curse, benchmark contamination, overfitting, non-independent repeated attempts, and task-set drift can create spurious leaderboard leaders. A small sample should produce “uncertain,” not a confident rank. |
| **5. Critical / Systems-first** | Provide abstention, human override, safe fallbacks, stale-evidence warnings, and a transparent explanation of the evidence used. Avoid a single opaque “intelligence score.” | Start with rules; add statistical/LLM selectors only when they outperform the baseline in held-out experiments. Bound exploration and parallelism. | Test decision quality against the best fixed policy, not only random selection. Track regret, failure severity, selection errors and calibration. | External services should not receive more data or authority than necessary. Manual user pins and security policies are non-negotiable. | Feedback loops and selective labels can reinforce early winners. More expensive models can look better because they receive harder tasks or more retries. Better routing can be overwhelmed by provider drift, outages and rate limits. Automation can be worse than a human when task value is ambiguous or consequences are asymmetric. |

### 10.1 Lens-specific design conclusions

**Architecture-first:** the registry is the system of record for evidence, not the selector’s internal memory. The selector should be replaceable: rules today, Bayesian ranker tomorrow, optional external router later. Evaluation must be callable independently and replayable.

**Implementation-first:** an initial implementation can be modest. A versioned task manifest, isolated runner, artifact bundle, structured result record, and deterministic baseline ranker are enough to begin generating useful evidence. Adopt Inspect AI/Harbor/Promptfoo where their interfaces reduce work; do not adopt them merely to accumulate frameworks.

**Security-first:** task and repository content can contain instructions intended to manipulate agents or judges. The trusted execution host must decide what tools and permissions exist. The selector can choose only among pre-approved configurations; it cannot grant capabilities.

**Evaluation-first:** a result is only as good as the task and grader. Curate tasks, include a validity audit, report sample sizes and uncertainty, and measure the actual deployed configuration. Do not treat public leaderboard rankings as local ground truth.

**Critical/systems-first:** an early evidence-based system may be less accurate than a knowledgeable user on rare tasks. It should say “insufficient evidence” and defer. Complexity is justified only when measured improvements exceed selector cost, operational risk, and maintenance burden.

---

## 11. Biases, Statistical Risks, and Failure Modes

### 11.1 Benchmark and task-set risks

| Risk | How it distorts results | Countermeasure |
|---|---|---|
| Benchmark contamination | Model has seen task, solution, or close analogue during training | Use private/new tasks, temporal holdouts, task-family variation, contamination probes; do not overclaim that a public benchmark is uncontaminated |
| Invalid tests / underspecified issue | Correct solutions fail or wrong solutions pass | Oracle validation, independent task review, mutation testing, adjudication, invalid-task reporting |
| Gold-patch overconstraint | Valid alternative solutions are rejected | Test behavioral contracts, not only patch similarity; define acceptable alternatives |
| Hidden-test leakage | Agent tailors implementation to evaluator internals | Separate evaluator filesystem/process; scrub logs; audit environment and test discovery |
| Benchmark gaming | Agent exploits environment or benchmark quirks rather than solving task | Adversarial exploit agent, no-op baseline, resource restrictions, inspect suspiciously short/identical solutions |
| Narrow task distribution | High score reflects specialized tasks rather than real workflow | Stratify by category/language/repo; add local real tasks; publish distribution |
| Difficulty miscalibration | One candidate gets disproportionately hard/easy tasks | Paired task assignments, pilot difficulty estimates, hierarchical task effects |
| Version drift | Results conflate model, agent or harness changes | Immutable versions, fingerprints, bridge tests, historical series with explicit breaks |

### 11.2 Statistical risks

1. **Small-sample ranking instability.** A few tasks can produce large changes in pass rate. Display distinct task count and uncertainty. Do not show a precise rank if confidence intervals are broad or overlapping.
2. **Repeated-attempt dependence.** Five attempts on one task are not five independent tasks. Resample/aggregate at task level and report both task and attempt counts.
3. **Winner’s curse / multiple comparisons.** When many configurations are screened, the top observed result is likely optimistic. Predeclare a primary metric and confirmation set; adjust inferential claims for multiple comparisons.
4. **Task difficulty confounding.** If candidates do not receive the same tasks, observed score differences may reflect task allocation. Use paired/block designs and task effects.
5. **Censored outcomes.** A task abandoned by a user, rate-limited, interrupted, or manually completed cannot be treated as an ordinary success or failure. Record reason and analyze separately.
6. **Selection bias.** If users choose their preferred agents for specific tasks, historical results are not randomly assigned. Log user choice and task features; avoid causal claims from raw historical averages.
7. **Nonstationarity.** Model updates, provider routing and agent releases change distributions. Use time-aware monitoring and invalidation events.
8. **False precision.** Weighted totals may hide uncertainty, severe failure modes, and trade-offs. Retain the component metric vector.

### 11.3 Suggested statistical analysis

- For binary task outcomes, report a point estimate and a Wilson or exact binomial interval; with paired task outcomes, report paired difference and an appropriate paired analysis.
- For paired binary outcomes, McNemar’s test may be appropriate when assumptions and sample structure fit. For multi-task/multi-dataset comparisons, Demšar’s recommended nonparametric comparisons (Wilcoxon signed-rank for two methods; Friedman with post-hoc comparisons for multiple methods) are useful references, but the unit of analysis and independence assumptions must be justified. [R57]
- For execution time, cost and other skewed metrics, report median and quantiles; use paired bootstrap intervals when the same tasks are run by both candidates.
- Bootstrap at the task or repository cluster, not the individual attempt, when repeated attempts within a task are dependent.
- Use hierarchical models to separate task difficulty, repository, language, and configuration effects when enough data exists.
- Predefine a minimum practically important effect. A tiny pass-rate increase may not justify a large cost or privacy penalty.
- Compute sample size from the target effect, expected rate/variance, paired correlation, task clustering, and error/power tolerances. There is no universally correct fixed number of repetitions.
- Use Holm or another declared family-wise/multiple-comparison method for confirmatory comparisons. Treat broad exploratory screens as hypothesis generation.

### 11.4 Feedback loops and Goodhart effects

A selector changes which agents receive which tasks. Over time:

- The selected winner receives more observations and looks increasingly well-supported.
- Unselected configurations remain cold, making their estimates stale and weak.
- Difficult tasks may be escalated to expensive models, confounding cost and quality comparisons.
- Users may override recommendations selectively; override outcomes are not random.
- If accepted patches become the reward, conservative or verbose styles can be over-rewarded.
- If test pass is the reward, agents can optimize for the known evaluator rather than broader maintainability or security.

Countermeasures:

- Preserve a small, fixed, stratified diagnostic panel for ongoing comparisons.
- Run shadow rankings alongside the incumbent policy.
- Log candidate set and selection propensity.
- Keep a periodic randomized low-risk audit cohort, only with explicit user/policy permission.
- Track outcomes outside the immediate test result where possible: regressions, human rework, review changes and incidents.
- Freeze a holdout set for selector evaluation.
- Limit how much recent evidence can dominate the estimate; use decay carefully and preserve historical records.

### 11.5 Missing-data and telemetry failures

A provider may not return actual model identity, cached-token accounting, or effort metadata. A tool can fail before the grader sees output. The registry must distinguish unavailable telemetry from a zero value. Include explicit coverage rates for each field; otherwise a candidate with incomplete telemetry may appear cheaper or faster simply because its data is missing.

---

## 12. Cost, Latency, and Operational Trade-offs

### 12.1 Total cost of a task

Compare **cost per accepted/verified outcome**, not merely input token price. Include:

- All implementation attempts and retries.
- Reasoning/output tokens and cached tokens.
- Tool calls and external search/browser actions where charged.
- Router/classifier calls.
- Judge and independent-review calls.
- Test/build/CI compute.
- Human adjudication and remediation time.
- Failed or abandoned task cost.
- Orchestration and storage overhead.

A cheaper model that fails more often may be more expensive per accepted patch. A more expensive model may be economical for a rare, high-cost failure class. Report both raw cost and cost per verified success, with clear handling when there are no successes.

### 12.2 Latency model

Measure separately:

- Router/classifier latency.
- Queue/provider start latency.
- First-token latency.
- Model generation time.
- Tool execution time.
- Agent orchestration/retry time.
- Build/test/evaluation time.
- Human review/adjudication time.
- End-to-end wall time.

Report p50 and p95 where sample sizes allow. Do not add independent component percentiles to approximate end-to-end latency; measure the end-to-end distribution directly.

### 12.3 Cost/quality operating points

For each stage/category, present:

- Verified success rate and confidence interval.
- Severe failure rate.
- Cost per task and per verified success.
- p50/p95 completion time.
- Manual intervention and retry rate.
- Quality/cost/latency Pareto frontier.

A configuration is dominated when another is at least as good on all relevant dimensions and strictly better on one, subject to risk and privacy constraints. A high-cost candidate may still be selected for tasks where its error severity reduction has sufficient expected value.

### 12.4 Operational constraints

- **Rate limits:** record 429s, retry-after behavior, queue delays and provider-specific quotas. A router may increase request fan-out and encounter limits earlier.
- **Availability:** fallback policy should be explicit and should not silently change a pinned model.
- **Model alias drift:** capture actual model ID in every result; invalidate comparisons when alias mapping changes.
- **Context and token accounting:** providers count cached input, reasoning tokens, tool results and output differently. Normalize carefully but preserve raw provider usage.
- **Evaluation environment:** reproducible containers cost CPU/storage and may be slow for large builds. Cache immutable dependencies but avoid cross-task state leakage.
- **Parallel attempts:** reduce wall time only if independent work and infrastructure permit it; increase total cost and merge/adjudication overhead.
- **External judge/selector overhead:** measure separately and include in total cost and privacy assessment.

### 12.5 Lightweight classifier break-even test

A classifier is economically useful only if:

`expected avoided downstream cost + expected quality/risk improvement`  
`>`  `classifier cost + added latency cost + expected misrouting loss + privacy/operational cost`.

This should be evaluated on held-out tasks. Do not compare classifier token price with agent token price alone; misrouting a difficult production task can dominate small per-request savings.

---

## 13. Recommended Experiments for DeleGATE

The following are proposed research experiments, not implementation instructions. They can be run on a small, curated task collection before broad adoption. No paid benchmark or external model run is implied here.

### E1 — Task taxonomy and diagnostic coverage pilot

**Question:** Can the proposed task/stage taxonomy distinguish meaningful capability differences?

**Design:** Select 5–10 task categories initially (implementation, review, debugging, test generation, repository understanding, security, planning, tool/constraint following). For each, author a small set of low/medium/high difficulty tasks with known expected behavior. Have two engineers independently categorize and difficulty-rate them, then reconcile disagreement.

**Measures:** category agreement, difficulty agreement, completion rate spread, evaluator validity, task authoring effort.

**What it establishes:** whether the taxonomy is operational and whether the pilot tasks discriminate among candidate configurations.

**What it does not establish:** statistically stable global ranking or production performance.

**Repeatability / cost:** freeze fixtures and repeat on new candidates. Moderate up-front engineering and review effort; low-to-medium execution cost.

**Decision criterion:** simplify categories that do not yield distinct outcomes; split categories where agent rankings or failure modes differ materially.

### E2 — Neutral harness versus native agent harness

**Question:** How much observed performance comes from the model versus the agent scaffold?

**Design:** Choose a small model set and at least two supported agent harnesses. Run a shared minimal neutral harness with identical tool affordances, then run each native harness on the same paired tasks. If possible, test the same model across both native harnesses.

**Measures:** verified outcomes, tool-call behavior, context retrieval, retries, cost, latency, and interaction effects.

**What it establishes:** whether model-only results explain actual agent performance and how much the harness changes outcomes.

**What it does not establish:** a universal ranking across all tasks or every version of the agents.

**Repeatability / cost:** repeated paired tasks and a versioned harness. Medium-to-high implementation effort; execution costs depend on candidate models.

**Decision criterion:** report model and full-agent rankings separately whenever they diverge.

### E3 — Effort-level marginal-value experiment

**Question:** Does higher reasoning effort improve outcomes enough to justify cost and latency for each stage?

**Design:** For a small number of pinned model versions, compare supported effort settings on paired tasks. Keep all other configuration factors fixed. Include a screening set and a held-out confirmation set.

**Measures:** verified outcome, severe error, latency, token usage, tool calls, cost, and over-exploration/irrelevant action rate.

**What it establishes:** task-category-specific marginal value of effort for those exact model versions and harnesses.

**What it does not establish:** equivalence of effort labels across providers or future model versions.

**Repeatability / cost:** moderate; cost rises with repeated high-effort runs. Use a predeclared effort ladder, not every possible parameter combination.

**Decision criterion:** use the cheapest effort setting whose quality/risk is within a predeclared acceptable margin for that task class.

### E4 — Objective graders versus LLM judge versus human adjudication

**Question:** Where can an LLM judge reliably reduce human review cost?

**Design:** Assemble a blinded set of patches/reviews with objective test outcomes and expert labels. Run one or more LLM judges from different model families, repeat with swapped candidate order, and compare with two independent human ratings plus adjudication.

**Measures:** judge sensitivity/specificity for defect labels, pairwise agreement, order-swap consistency, calibration, false-positive severity, human time saved.

**What it establishes:** whether LLM grading is useful for specific rubric dimensions or triage tasks.

**What it does not establish:** universal judge reliability or trustworthiness on untested task types.

**Repeatability / cost:** moderate; human review is the cost driver. Use a stratified sample including ties, hard cases and security issues.

**Decision criterion:** permit automated scoring only for dimensions with validated agreement and low consequence; route disputed/high-impact cases to humans.

### E5 — Rule baseline versus small-model classifier

**Question:** Does a small routing model improve on deterministic task classification?

**Design:** Create a frozen, anonymized dataset of task metadata and expert labels (stage, category, difficulty, risk, likely execution mode). Compare deterministic rules, a small LLM classifier, and optionally a lightweight local classifier. Evaluate on a held-out time/project split.

**Measures:** macro-F1 by class, calibration, abstention, high-severity misclassification, added latency/cost, privacy footprint, end-to-end utility when mapped to candidate tiers.

**What it establishes:** incremental classification value, not whether the selected agent actually succeeds.

**What it does not establish:** that an LLM can estimate a model’s capability from task text or that its rationale is correct.

**Repeatability / cost:** low-to-medium. Redacted metadata reduces privacy exposure. No source code should be needed for initial test.

**Decision criterion:** adopt only if it improves held-out decisions enough to pay for cost, latency and operational complexity.

### E6 — Evidence ranker and uncertainty/abstention evaluation

**Question:** Can a simple capability ranker beat fixed preferences without overconfident cold-start behavior?

**Design:** Use E1–E4 data. Compare fixed default, deterministic rules, raw historical average, Bayesian/hierarchical estimate, and a simple learning-to-rank model if there are enough pairwise labels. Run in offline replay and shadow mode.

**Measures:** verified success, cost per success, regret against the best eligible configuration observed on that task, calibration, abstention accuracy, selection stability, and subgroup/category performance.

**What it establishes:** whether empirical evidence improves decisions over the fixed baseline for the sampled distribution.

**What it does not establish:** counterfactual outcomes for candidates that were never run, long-term online adaptation, or generalization to a different task distribution.

**Repeatability / cost:** medium; selector inference is cheap, but data collection is the main cost. Hold out tasks and time periods.

**Decision criterion:** require a meaningful, stable improvement over the best fixed policy and acceptable high-severity error rate before enabling automatic selection.

### E7 — Independent attempts and reviewer marginal value

**Question:** When do multiple implementations or an independent review justify their cost?

**Design:** On low/medium-risk tasks, compare one implementation, two independent implementations plus adjudication, and one implementation plus separate review. Do not use uncontrolled parallel execution on sensitive tasks. Keep total budget and task assignments recorded.

**Measures:** incremental verified success, defect detection, merge conflicts, adjudication time, total cost, time-to-accepted-patch, severe escaped defect rate where observable.

**What it establishes:** marginal value of independent work/review for the tested task class.

**What it does not establish:** safety of parallel autonomy in all repositories or a universal optimal worker count.

**Repeatability / cost:** high relative cost; run on a selected task subset. Use a predeclared cost cap.

**Decision criterion:** enable parallel attempts/review only where incremental expected value exceeds their cost and coordination risk.

### E8 — Evidence freshness and model drift

**Question:** How quickly does historical capability evidence become stale after updates?

**Design:** Establish a fixed smoke-test panel and run it before/after selected agent, model, prompt, tool, or harness updates. Compare identity metadata and outcome distributions.

**Measures:** identity drift, score change, confidence interval, error profile, latency and cost shift.

**What it establishes:** whether the evidence invalidation policy detects material changes.

**What it does not establish:** a universal evidence TTL for all providers or task categories.

**Repeatability / cost:** low for a small smoke panel; moderate if all categories are covered.

**Decision criterion:** set update-specific invalidation rules from observed drift; immediately invalidate on actual model identity changes.

### E9 — External decision service bake-off (optional)

**Question:** Does SubQ, OpenRouter Auto Code, Not Diamond Code, or another hosted service add value beyond local rules/evidence?

**Design:** Only after E5/E6 baselines exist. Use synthetic or sanitized metadata first. Run hosted service in shadow mode; compare its recommendation and actual decision quality against fixed rules and local ranker. Record all network data and contractual/privacy constraints.

**Measures:** recommendation quality, calibration, abstention, model/effort changes, latency, service availability, failure behavior, data fields transmitted, total price and lock-in risk.

**What it establishes:** product-specific utility for the exact release and integration tested.

**What it does not establish:** future product quality, independence, or portability.

**Repeatability / cost:** medium; may incur service charges, so only run with explicit approval and a capped test budget. This report did not perform this experiment.

**Decision criterion:** keep external routing optional. Require measurable incremental value and acceptable privacy/region/retention terms.

### Suggested sequencing and gates

1. **Foundation:** taxonomy, task validity, fixture/harness and evidence schema.
2. **Measurement:** objective diagnostic pilot, paired configuration comparisons and raw telemetry.
3. **Adjudication:** judge-bias study and human audit.
4. **Selection baseline:** deterministic rules and evidence ranker with abstention.
5. **Optional adaptation:** small classifier, Bayesian model or learning-to-rank only if sample volume warrants.
6. **External services / bandits:** only after a local baseline and privacy/security review exist.

This is an experimental sequence, not a direction to start implementation or Phase 2.

---

## 14. Open Questions Requiring Direct Validation

### 14.1 Product and workflow questions

- What task categories and stage boundaries will DeleGATE actually expose to users?
- Are agent, model, and effort pins independent, or can a pinned agent internally override its model/effort?
- Should user choice be pinned for the whole task, stage, session, or only the next invocation?
- How should DeleGATE represent mixed tasks that include planning, implementation, testing, and review?
- What is the acceptable trade-off between automated execution and explicit user approval for each task-risk class?
- Which task outcomes count as “accepted”: tests pass, human accepts patch, patch merged, or later production health?

### 14.2 Technical integration questions

- Which agent adapters expose requested and actual model IDs, reasoning effort, token usage, and per-turn telemetry?
- Can agent-native subagents use different models and effort settings, or do they inherit parent configuration?
- Which agents support a separate fast routing/classifier model without altering their internal agent configuration?
- Can execution traces, tool calls, context summaries and skill/MCP versions be captured consistently?
- What is the minimum common protocol that preserves native-agent behavior while allowing fair comparison?
- Can each runtime execute in a reproducible sandbox on supported operating systems?

### 14.3 Evidence and evaluation questions

- What repositories, languages, frameworks and real task patterns represent DeleGATE’s expected workload?
- Who will author and independently validate task fixtures and hidden tests?
- What constitutes a valid oracle when several solutions are acceptable?
- What quality outcomes can be observed after a patch is accepted, such as rework, regressions, or review changes?
- How should user intervention and manual edits be attributed to a candidate configuration?
- How many tasks and repeated trials are economically acceptable per model/effort combination?
- Which categories need human labels, and how will adjudicators be trained and calibrated?
- What confidence interval or practical effect is sufficient to alter a default recommendation?

### 14.4 Security and privacy questions

- Will any private source code, task prompts, diffs, tool output, or context summary be sent to a third-party router or judge?
- What data residency, retention, subprocessors, and contractual guarantees are required?
- Is external routing acceptable for proprietary repositories, and can it be disabled per task?
- How will hidden tests, reference patches, evaluator credentials and synthetic secrets be isolated?
- What happens if a task prompt or repository file attempts to manipulate the selector or grader?
- What is the safe fallback if the router is unavailable or emits an unsupported configuration?

### 14.5 Statistical and governance questions

- What is the minimum practically important quality/cost difference?
- How will the project handle task distribution drift and model version deprecation?
- What level of exploration, if any, is acceptable on low-risk user work?
- Which outcomes may be used for learning, and how will feedback consent and selection bias be handled?
- Who approves changes to routing policy, diagnostic task sets, and evidence thresholds?
- How will the system expose “insufficient evidence” without making the interface unusable?

---

## 15. Sources and References

**Access date for all web sources below: 2026-12-07.** Publication/update dates are included where identifiable. For living product documentation, the date is the date observed in this research; URLs may change. The source type is stated to distinguish peer-reviewed work from preprints and vendor assertions.

### Coding and repository benchmarks

**[R1] OpenAI, “Why we no longer evaluate SWE-bench Verified,” 2026-02-23.** Official research/benchmark audit report; targeted review of 138 tasks and discussion of test/problem-description validity.  
https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/

**[R2] SWE-bench official documentation, “Datasets” and Verified pages, accessed 2026-12-07.** Official benchmark documentation; full, Lite, Verified, multimodal and multilingual dataset descriptions.  
https://www.swebench.com/SWE-bench/guides/datasets/  
https://www.swebench.com/verified

**[R3] Deng et al., “SWE-Bench Pro: A More Challenging and Comprehensive Benchmark for Software Engineering Agents,” ICML 2026.** Peer-reviewed conference proceedings; 1,865 issues, 41 repositories, 123 languages.  
https://proceedings.mlr.press/v306/deng26f.html

**[R4] OpenAI, “Separating signal from noise in coding evaluations,” 2026-07-08.** Official benchmark audit report of the SWE-bench Pro public split; vendor/research-lab report, not independent replication.  
https://openai.com/index/separating-signal-from-noise-coding-evaluations/

**[R5] Terminal-Bench 2.0 paper, arXiv, submitted 2026-01-17.** Research paper/preprint describing 89 terminal tasks, curation, repeated evaluation, and harness considerations.  
https://arxiv.org/abs/2601.11868

**[R6] “CodeReviewBench,” arXiv preprint, submitted 2026-11-20.** Recent preprint proposing online/offline evaluation of code review tools using developer actions; treat findings as provisional and engagement as a proxy.  
https://arxiv.org/abs/2611.26942

**[R11] Chen et al., “Evaluating Large Language Models Trained on Code,” 2021.** Original HumanEval research paper/preprint; function synthesis and pass@k.  
https://arxiv.org/abs/2107.03374

**[R12] Jain et al., “LiveCodeBench: Holistic and Contamination Free Evaluation of Large Language Models for Code,” ICLR 2025.** Peer-reviewed conference paper; time-aware coding benchmark and code-related scenarios.  
https://proceedings.iclr.cc/paper_files/paper/2025/hash/94074dd5a072d28ff75a76dabed43767-Abstract-Conference.html  
https://github.com/LiveCodeBench/LiveCodeBench  
https://livecodebench.github.io/

**[R13] Gu et al., “CRUXEval: A Benchmark for Code Reasoning, Understanding and Execution,” ICML 2024.** Peer-reviewed conference paper; input/output prediction on 800 Python functions.  
https://proceedings.mlr.press/v235/gu24c.html

**[R14] “BigCodeBench,” ICLR 2025.** Peer-reviewed conference benchmark for complex instruction-following and API/function use.  
https://proceedings.iclr.cc/paper_files/paper/2025/hash/a6a90bcc2aa470c3871b2d39a67d26e8-Abstract-Conference.html

**[R15] “RepoBench: Benchmarking Repository-Level Code Auto-Completion Systems,” ICLR 2024.** Peer-reviewed conference paper; repository retrieval and cross-file completion.  
https://proceedings.iclr.cc/paper_files/paper/2024/hash/d191ba4c8923ed8fd8935b7c98658b5f-Abstract-Conference.html

**[R16] “RepoQA: Evaluating Long Context Code Understanding,” 2024.** Research preprint and project page; repository question answering across 50 repositories.  
https://arxiv.org/abs/2406.06025  
https://evalplus.github.io/repoqa.html

**[R17] Jimenez et al., “SWE-bench: Can Language Models Resolve Real-World GitHub Issues?” ICLR 2024.** Peer-reviewed conference paper; original repository issue-resolution benchmark.  
https://arxiv.org/abs/2310.06770

**[R18] SWE-bench official benchmark repository and dataset guide, accessed 2026-12-07.** Official task set and execution documentation.  
https://github.com/SWE-bench/SWE-bench  
https://www.swebench.com/SWE-bench/guides/datasets/

**[R19] OpenRouter, “Auto Router,” product documentation; launch announcement 2026-11-05.** Vendor product description; model/effort routing claims.  
https://openrouter.ai/openrouter/auto

**[R20] OpenRouter, “Auto Code,” product documentation; launched 2026-11-05.** Vendor description of coding-session-aware model/effort routing; no independent benchmark result assumed here.  
https://openrouter.ai/openrouter/auto-code

**[R21] Harbor / Terminal-Bench official repository and examples, accessed 2026-12-07.** Official open-source terminal-agent benchmark harness.  
https://github.com/harbor-framework/terminal-bench  
https://github.com/harbor-framework/docs/blob/main/examples/terminal-bench.mdx

**[R22] Aider, “LLM Leaderboards / Polyglot benchmark,” accessed 2026-12-07.** Official benchmark documentation; 225 Exercism tasks across six languages.  
https://github.com/Aider-AI/aider/blob/main/aider/website/docs/leaderboards/index.md

**[R23] Aider, benchmark edit-format documentation and harness README, accessed 2026-12-07.** Official evaluation protocol and reproducible harness.  
https://aider.chat/docs/leaderboards/edit.html  
https://github.com/Aider-AI/aider/blob/main/benchmark/README.md

**[R24] Liu et al., “AgentBench: Evaluating LLMs as Agents,” ICLR 2024.** Peer-reviewed general interactive-agent benchmark.  
https://proceedings.iclr.cc/paper_files/paper/2024/hash/e9df36b21ff4ee211a8b71ee8b7e9f57-Abstract-Conference.html

**[R25] OpenAI, “MLE-bench: Evaluating Machine Learning Agents on Machine Learning Engineering,” 2024-10-10.** Official benchmark report; 75 Kaggle competitions.  
https://openai.com/index/mle-bench/

### Security and code review

**[R26] “SECODEPLT,” NeurIPS 2025 Datasets and Benchmarks Track.** Peer-reviewed dataset paper; vulnerable/patched code, dynamic proof-of-concept validation and 44 CWE categories.  
https://proceedings.neurips.cc/paper_files/paper/2025/hash/13d0a982aae786d473f6949b734e2720-Abstract-Datasets_and_Benchmarks_Track.html

**[R27] Meta, “CyberSecEval 2: A Wide-Ranging Cybersecurity Evaluation Suite for Large Language Models,” 2024-04-18.** Official research suite including prompt injection and code-interpreter abuse scenarios.  
https://ai.meta.com/research/publications/cyberseceval-2-a-wide-ranging-cybersecurity-evaluation-suite-for-large-language-models/

**[R35] Jin and Chen, code-review misjudgment study, *Automated Software Engineering*, version of record 2026-06-26.** Peer-reviewed journal article; LLM code reviewers’ compliance misclassification and verification findings.  
https://link.springer.com/article/10.1007/s10515-026-00638-5

### LLM-as-a-judge and statistical methods

**[R32] Zheng et al., “Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena,” 2023.** Research paper/preprint identifying position, verbosity and self-enhancement bias in LLM judging.  
https://arxiv.org/abs/2306.05685

**[R33] “A Comprehensive Study of Position Bias in LLM-as-a-Judge,” IJCNLP-AACL 2025.** Peer-reviewed conference paper; study across 15 LLM judges and more than 150,000 evaluation instances.  
https://aclanthology.org/2025.ijcnlp-long.18/

**[R34] “Self-Preference Bias in LLM-as-a-Judge,” 2024.** Research preprint on judge preference for outputs similar to its own style/family.  
https://arxiv.org/abs/2410.21819

**[R36] Berkeley 2026 study on reliability versus validity of LLM judges.** Recent preprint/working paper; large multi-provider evaluation. Treat as provisional until publication status and independent replication are established.  
https://escholarship.org/content/qt5gx838hq/qt5gx838hq.pdf

**[R57] Demšar, “Statistical Comparisons of Classifiers over Multiple Data Sets,” JMLR 2006.** Peer-reviewed statistical methods paper; Wilcoxon and Friedman procedures for classifier comparison.  
https://jmlr.csail.mit.edu/papers/v7/demsar06a.html

### Routing research and tools

**[R45] “RouteLLM: Learning to Route LLMs with Preference Data,” 2024.** Research paper/preprint on learned routing and cost/quality trade-offs.  
https://arxiv.org/abs/2406.18665

**[R46] RouteLLM official repository, accessed 2026-12-07.** Open-source router implementations and serving patterns.  
https://github.com/lm-sys/RouteLLM

**[R54] “RouterBench: A Benchmark for LLM Routing,” 2024.** Research dataset/paper; more than 405K inference outcomes for evaluating router methods.  
https://arxiv.org/abs/2403.12031

**[R55] “FrugalGPT: How to Use Large Language Models While Reducing Cost and Improving Performance,” 2023.** Research preprint on model cascades and cost-quality selection.  
https://arxiv.org/abs/2305.05176

**[R47] LiteLLM Router documentation, accessed 2026-12-07.** Official gateway routing, fallback and retry documentation.  
https://docs.litellm.ai/docs/routing  
https://docs.litellm.ai/docs/router/learn/strategies

**[R48] LiteLLM Auto-Routing documentation, accessed 2026-12-07.** Official documentation for heuristic/classifier/custom routing; feature described as beta.  
https://docs.litellm.ai/docs/proxy/auto_routing

**[R51] vLLM Semantic Router repository, accessed 2026-12-07.** Open-source semantic routing project.  
https://github.com/vllm-project/semantic-router

**[R52] vLLM Semantic Router static selection documentation, accessed 2026-12-07.** Official static-selection documentation.  
https://vllm-semantic-router.com/docs/tutorials/algorithm/selection/static/

**[R53] vLLM Semantic Router algorithm documentation, accessed 2026-12-07.** Official documentation for routing selectors and configuration; check exact current status before adopting.  
https://vllm-semantic-router.com/docs/

**[R56] Anthropic model deprecation documentation, accessed 2026-12-07.** Official model lifecycle/deprecation page; model identities and availability are time-sensitive.  
https://docs.anthropic.com/en/docs/about-claude/model-deprecations

### SubQ and hosted router documentation

**[R7] SubQ Decisions API, accessed 2026-12-07.** Vendor API reference for structured state/questions/answers.  
https://docs.subq.ai/endpoints/decisions-api

**[R8] SubQ model documentation, updated 2026-12-04 according to page.** Vendor model/version and pricing documentation for Snap 1.3.  
https://docs.subq.ai/using-the-api/models/

**[R9] SubQ API release notes, 2026-12-04 entry.** Vendor claims about Snap 1.3 changes and defaults.  
https://docs.subq.ai/using-the-api/release-notes/

**[R10] SubQ data-retention documentation, accessed 2026-12-07.** Vendor retention and zero-data-retention terms for Decisions API.  
https://docs.subq.ai/using-the-api/data-retention/

**[R58] SubQ rate limits, accessed 2026-12-07.** Vendor API quota documentation; limits may depend on organization.  
https://docs.subq.ai/using-the-api/rate-limits/

**[R59] SubQ Decision Model Playground, accessed 2026-12-07.** User-specified interactive playground; its contents were not available as readable page text in this research environment and no live test was performed.  
https://playground.subq.ai/demos/playground

**[R37] OpenRouter privacy and data-collection documentation, accessed 2026-12-07.** Vendor privacy documentation.  
https://openrouter.ai/docs/guides/privacy/data-collection

**[R38] OpenRouter Zero Data Retention documentation, accessed 2026-12-07.** Vendor documentation; applicability depends on plan/provider and configuration.  
https://openrouter.ai/docs/guides/features/zdr

**[R39] OpenRouter in-region routing documentation, accessed 2026-12-07.** Vendor data-residency documentation for eligible endpoints/plans.  
https://openrouter.ai/docs/guides/features/in-region-routing

**[R40] OpenRouter Auto Code product page, accessed 2026-12-07.** Vendor coding-router feature and availability documentation.  
https://openrouter.ai/openrouter/auto-code

**[R41] Not Diamond Code documentation, accessed 2026-12-07.** Vendor early-access Claude Code routing documentation.  
https://code.notdiamond.ai/docs/

**[R42] Not Diamond Code data dictionary, accessed 2026-12-07.** Vendor description of collected metadata and consent-gated sensitive content.  
https://code.notdiamond.ai/docs/data-privacy/data-dictionary/

**[R43] Not Diamond Code data-retention documentation, accessed 2026-12-07.** Vendor retention policy description.  
https://code.notdiamond.ai/docs/data-privacy/data-retention/

**[R44] Not Diamond legacy API overview, accessed 2026-12-07.** Vendor notice that legacy APIs are scheduled for retirement on 2026-12-16; verify current status before use.  
https://docs.notdiamond.ai/docs/what-is-not-diamond

**[R61] Austin et al., “Program Synthesis with Large Language Models,” 2021.** Original MBPP dataset paper/preprint; 974 short Python program-synthesis tasks intended for entry-level programmers.  
https://arxiv.org/abs/2108.07732

**[R62] Anthropic, “Create custom subagents” (Claude Code documentation), accessed 2026-12-07.** Official, live documentation for model aliases/full model IDs, per-invocation model choice, effort levels, version requirements, and checking the actual subagent model.  
https://code.claude.com/docs/en/sub-agents

### Evaluation tooling and provider controls

**[R28] UK AI Security Institute / Inspect AI documentation, accessed 2026-12-07.** Official open-source evaluation framework documentation.  
https://inspect.aisi.org.uk/

**[R29] Promptfoo expected-output and assertion documentation, accessed 2026-12-07.** Official evaluation and assertion docs.  
https://www.promptfoo.dev/docs/configuration/expected-outputs/

**[R30] OpenAI Evals API documentation, accessed 2026-12-07.** Official API documentation stating that Evals API shut down on 2026-11-30.  
https://developers.openai.com/api/docs/guides/evals

**[R31] Anthropic Claude prompting and effort documentation, accessed 2026-12-07.** Official provider documentation on reasoning/effort controls and model-specific behavior.  
https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices

### Additional synthesis source

**[R60] 2026 survey of LLM routing methods, Findings of EMNLP 2026.** Recent survey of predictive, adaptive/bandit, generative/router, and evaluation/infrastructure approaches.  
https://aclanthology.org/2026.findings-emnlp.2072/

---

## Final Assessment

The evidence supports building DeleGATE’s selection capability in this order: **policy and user choice → task/stage classification → controlled diagnostics and real outcome capture → versioned evidence registry → transparent evidence-based ranking with abstention → optional learned or external routing**.

The most important research risk is not choosing the wrong classifier. It is building a selector on top of unreliable labels, unvalidated benchmark tasks, incomplete telemetry, or conflated agent/model configurations. A modest, reproducible evaluation system is therefore more valuable initially than a sophisticated decision model.

A DeleGATE selector should be considered successful only when, on held-out representative tasks, it improves verified task outcomes or cost/latency/risk trade-offs over simple fixed and rule-based baselines, remains calibrated under uncertainty, and preserves user and security authority. Anything less is model routing by impression rather than evidence-based delegation.

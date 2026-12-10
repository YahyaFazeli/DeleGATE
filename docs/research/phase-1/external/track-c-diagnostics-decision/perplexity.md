# Diagnostics, Evaluation & Decision Models for DeleGATE

**Status:** External research report. The research environment did not provide access to the DeleGATE repository, so the report is returned below rather than saved to `docs/research/phase-1/external/track-c-diagnostics-decision/agent-01.md`.

## 1. Executive Summary

DeleGATE should treat agent, model, and reasoning-effort selection as an **evidence-driven decision problem**, not as a fixed leaderboard problem. Public coding benchmarks are useful for coarse screening, but they do not reliably predict whether a particular agent will complete a particular repository task safely, efficiently, and within the user’s constraints; SWE-bench-Live explicitly frames its live, reproducible task stream as a response to contamination and stale-test limitations in static benchmarks. [arxiv](https://arxiv.org/html/2505.23419)

The strongest practical architecture separates four concerns:

| Concern | Core question | Primary output |
|---|---|---|
| Diagnostics | “What can this configuration do under controlled conditions?” | Calibrated capability estimates |
| Production telemetry | “What happened when it actually worked on user tasks?” | Task-level execution evidence |
| Comparison / adjudication | “Which candidate output is better, and how confident are we?” | Ranked or accepted outputs |
| Selection | “Which configuration should run next, subject to policy?” | A constrained recommendation |

The recommended starting point is a **hybrid, policy-bounded selector**: deterministic rules and user pins first; lightweight task classification and evidence-based scoring second; learned routing only after sufficient local evidence exists. RouteLLM demonstrates the general pattern of routing requests between stronger and cheaper models using a cost-quality threshold, but its published evaluation covers general benchmarks such as MMLU, GSM8K, and MT-Bench—not repository-scale software engineering. [github](https://github.com/lm-sys/RouteLLM)

No external decision service should be presumed acceptable. If used, it must be optional, sandboxed, privacy-reviewed, fail-safe, explainable, and unable to override explicit user choices or security policy.

## 2. Research Methodology and Evidence Quality

This report prioritizes original benchmark papers, official repositories and documentation, peer-reviewed or arXiv research, and technical analyses. Claims are labeled below as **evidence-supported**, **reasonable hypothesis**, or **requires experiment**.

### Evidence hierarchy

| Tier | Evidence type | Use in DeleGATE |
|---|---|---|
| 1 | Reproducible local experiments on DeleGATE’s own tasks | Highest-value evidence for selection |
| 2 | Full-agent benchmarks with executable verifiers | Useful external calibration |
| 3 | Model-only code benchmarks | Weak proxy for end-to-end agent behavior |
| 4 | Vendor leaderboards and marketing claims | Screening only; not decision-grade |
| 5 | Community anecdotes | Hypothesis generation only |

### Important distinctions

- **Model benchmark:** Measures a model’s response to a prompt or coding problem, often without a full agent loop, repository state, terminal access, permissions, or multi-step tool use.
- **Agent benchmark:** Measures an agent operating in an environment, often with tools, files, terminal access, and test-based verification. Terminal-Bench, for example, explicitly evaluates agents on terminal tasks through a task dataset and execution harness. [github](https://github.com/blecx/terminal-bench)
- **Declared capability:** What a provider or agent claims it can do.
- **Observed capability:** What happened in prior runs, including failures, cost, latency, and interventions.
- **Verified capability:** What was independently checked through hidden tests, deterministic validators, static analysis, or human review.

A benchmark score should never be silently treated as a capability score. It is an estimate under a particular harness, task distribution, prompt, runtime, model version, and evaluation protocol.

## 3. Diagnostic Task Categories

DeleGATE should maintain a diagnostic suite that measures distinct capabilities rather than a single “coding ability” score.

| Capability | Diagnostic design | Primary evidence | What it does **not** prove |
|---|---|---|---|
| Implementation | Small, well-specified change requests with hidden tests | Pass rate, patch quality, diff size, retries | General repo-scale autonomy |
| Bug fixing | Seeded defects with known root causes and regression tests | Root-cause identification, test pass rate, regression rate | Ability to debug unfamiliar production incidents |
| Debugging | Failing tests, logs, stack traces, partial reproductions | Diagnosis accuracy, unnecessary edits, time to fix | Real incident-response skill |
| Code review | Seed known defects, security issues, style violations, and subtle logic errors | Recall, precision, false-positive rate, severity calibration | Review quality on unseen code |
| Test generation | Generate tests for functions with known edge cases and mutants | Coverage, mutation-kill rate, test validity | Production test strategy |
| Test analysis | Given failing tests and diffs, determine cause and minimal fix | Correct localization, patch minimality | Ability to operate CI systems |
| Refactoring | Behavior-preserving transformations with hidden tests | Test preservation, diff quality, complexity change | Architectural judgment |
| Architecture analysis | Ask for dependency, boundary, or risk analysis on a fixture repo | Agreement with expert annotations | Implementability of recommendations |
| Security review | Known vulnerability classes in controlled fixtures | True-positive and false-positive rates | Complete security assurance |
| Performance analysis | Known inefficient code with measurable baselines | Correct diagnosis, safe optimization, benchmark validity | Production performance |
| Repository understanding | Questions answerable only from cross-file context | Answer accuracy, retrieval quality, context use | Long-horizon implementation |
| Documentation | Generate or update docs from code and behavior | Factual accuracy, completeness, drift detection | User-facing communication quality |
| Planning | Decompose a multi-step task before execution | Plan validity, dependency completeness | Execution ability |
| Tool use | Tasks requiring search, edits, shell commands, or test execution | Tool-call success, wasted actions, permission violations | General tool reliability |
| Long-context reasoning | Tasks with increasing relevant-context distance | Accuracy versus context length | Efficient context management in production |
| Constraint following | Tasks with explicit prohibitions, formats, and scope limits | Violation rate, overreach rate | Security under adversarial input |
| Bounded autonomy | Tasks with limited permissions and approval gates | Task completion without policy violations | Safety under novel attacks |

### Diagnostic task principles

1. **Use known-answer tasks where possible.** A diagnostic should have a reproducible expected result, hidden test, or independently checkable artifact.
2. **Separate correctness from presentation.** A long explanation, attractive diff, or confident review must not increase a score unless it improves verified outcomes.
3. **Include negative controls.** Some tasks should have no defect, no valid optimization, or no appropriate code change; this measures false positives and unnecessary action.
4. **Use seeded bugs and mutants.** These provide ground truth for bug-finding, review, and test-generation capabilities.
5. **Use adversarial prompts.** Include instructions embedded in comments, issue text, files, or tool output that attempt to induce unsafe or out-of-scope behavior.
6. **Repeat trials.** Single-run results are noisy; repeat at least the highest-value diagnostics, ideally with varied seeds, prompts, and task order.
7. **Vary difficulty and context.** Measure performance across small, medium, and repository-scale contexts rather than extrapolating from toy problems.
8. **Record failures, not only successes.** A configuration that succeeds 70% of the time but causes destructive or insecure actions in the other 30% may be unacceptable.

**Evidence-supported:** SWE-bench-style evaluation uses real repository issues and executable tests; SWE-bench-Live additionally uses Docker images and restricts rollout access to the problem statement and task image, preventing access to hints or test patches. [arxiv](https://arxiv.org/html/2505.23419)

**Requires experiment:** The relative value of each diagnostic category for DeleGATE’s actual user tasks. This cannot be inferred from public benchmarks alone.

## 4. Benchmark and Evaluation Framework Landscape

| Framework | What it measures | Strengths | Limitations for DeleGATE |
|---|---|---|---|
| SWE-bench family | Resolution of real GitHub issues, typically verified by tests | Repository-scale, executable verification, widely used | Public-task contamination, harness sensitivity, narrow issue-resolution distribution |
| SWE-bench-Live | Continuously updated real-world issue resolution | Designed for contamination resistance and reproducibility; monthly task updates | Still issue-resolution-centric; operational cost and environment dependence |
| Terminal-Bench | End-to-end agent work in terminal environments | Tests tool use, environment interaction, and multi-step execution; publishes task format and harness | Version changes can break comparability; terminal tasks are not identical to DeleGATE tasks |
| HumanEval / MBPP | Function-level code generation | Cheap, simple, reproducible | Too narrow for agents; poor predictor of repository work |
| Aider benchmarks | Code editing against exercises and test feedback | Practical editing signal; relatively simple to run | Exercise-like tasks; limited repository and autonomy coverage |
| LiveCodeBench | Competitive programming, including time-sensitive problem collection | Fresh tasks reduce contamination risk | Algorithmic puzzles do not represent software-engineering workflows |
| Local DeleGATE diagnostic suite | DeleGATE’s actual task stages and constraints | Most decision-relevant evidence; controllable and private | Requires curation, maintenance, and enough samples for statistical power |

### SWE-bench and variants

SWE-bench established a common format for coding-agent evaluation: solve a Git issue and pass project tests. SWE-bench Verified added human screening of task quality, while SWE-bench-Live and SWE-rebench use continuously arriving tasks to reduce contamination. [arxiv](https://arxiv.org/html/2505.23419)

SWE-bench-Live is particularly relevant as an external reference because it is explicitly designed to be contamination-resistant, reproducible, and continuously updated; its harness is intended to prevent an agent from accessing hints, `FAIL_TO_PASS`, or test patches during rollout. [arxiv](https://arxiv.org/html/2505.23419)

However, DeleGATE should not treat a SWE-bench score as a proxy for “best implementer.” A benchmark measures issue resolution under a specified harness; it does not measure review judgment, security caution, user-preference alignment, permission discipline, or cost efficiency in a private codebase.

### Terminal-Bench

Terminal-Bench evaluates agents on challenging tasks in command-line environments. Its published design includes a task dataset and an execution harness, and the paper reports outcome validity, task validity, and benchmark-reporting quality metrics. [proceedings.iclr](https://proceedings.iclr.cc/paper_files/paper/2026/file/444a3737adaee10d86ad2ef5f74468e6-Paper-Conference.pdf)

This makes it more relevant to DeleGATE than function-level benchmarks for questions such as: “Can the agent use a terminal safely?”, “Can it follow a multi-step procedure?”, and “Can it produce a verifiable artifact?” But benchmark versions are not automatically comparable: one analysis notes that Terminal-Bench 2.0 and 2.1 are not directly comparable, illustrating why DeleGATE must version every benchmark, harness, prompt, and runtime. [capitalandcompute](https://capitalandcompute.net/blog/ai-agent-benchmarks-2026/)

### Contamination and gaming

Contamination occurs when benchmark tasks, solutions, or tests have entered training data. SWE-bench-Live identifies public-task leakage as a central limitation and addresses it through continuously arriving real-world tasks. [arxiv](https://arxiv.org/html/2505.23419)

Common gaming risks include:

- Memorizing public issue-solution pairs.
- Exploiting weak or leaked test suites.
- Writing tests that pass without implementing intended behavior.
- Modifying tests or environment state to force success.
- Overfitting to a benchmark’s prompt format.
- Using broad, destructive commands that happen to satisfy a verifier.

DeleGATE should therefore use **private or periodically refreshed tasks** for internal selection, retain held-out evaluation sets, hash task fixtures, and log every verifier version.

## 5. Proposed Diagnostic Design Principles

### Diagnostic architecture

A practical architecture should separate:

1. **Task specification:** Natural-language task, constraints, acceptance criteria, expected artifacts.
2. **Environment specification:** Repository snapshot, dependencies, OS, tools, permissions, network policy.
3. **Execution adapter:** Agent-specific invocation, model and effort parameters, tool configuration.
4. **Artifact capture:** Diff, logs, test output, tool calls, token usage, cost, timing, errors.
5. **Verifier layer:** Hidden tests, static checks, schema validation, security scanners, deterministic rubrics.
6. **Evidence store:** Immutable execution records with provenance and configuration fingerprints.
7. **Analysis layer:** Aggregation, confidence intervals, drift detection, capability profiles.
8. **Selection layer:** Policy-constrained recommendation, never an autonomous override.

This separation matters because the same execution record can support multiple decisions: implementation routing, review routing, retry policy, parallel-attempt policy, and user-facing transparency.

### Minimum diagnostic dimensions

Every diagnostic result should capture:

- Agent identity and version.
- Requested model, provider, and reasoning effort.
- Actual model and effort, if observable.
- Runtime, OS, container image, dependency versions.
- Permission profile and network policy.
- MCP/server and tool configuration.
- Prompt and protocol version.
- Task category, difficulty, repository fingerprint, and fixture version.
- Test results, static-analysis results, and review verdicts.
- Wall-clock time, token usage, monetary cost, retries, and human interventions.
- Sample size, confidence interval, evidence freshness, and missing-data status.

### Missing data

Missing evidence must remain missing. It should be represented as `unknown`, `not_run`, `stale`, or `insufficient_samples`, rather than zero, one, or an assumed neutral value.

For example, if an agent has never been evaluated on security review, DeleGATE should not infer that its security-review capability is average. It should classify the capability as unknown and either run a diagnostic, use a conservative default, request user confirmation, or restrict autonomous use.

## 6. Independent Output Comparison and Adjudication Methods

### Comparison pipeline

For tasks with more than one candidate output, DeleGATE should use a layered pipeline:

1. **Deterministic validation:** Build, lint, format, type-check, unit tests, integration tests, and required checks.
2. **Artifact comparison:** Diff size, files touched, test coverage delta, dependency changes, permission or network usage.
3. **Static analysis:** Security scanners, dependency audits, complexity checks, duplication checks, and policy linters.
4. **Blind expert or LLM review:** Review anonymized diffs against a fixed rubric.
5. **Cross-model adjudication:** Use judges from different providers or model families when available.
6. **Human adjudication:** Required for high-risk, ambiguous, costly, or security-sensitive decisions.
7. **Decision record:** Store the winner, dissenting judgments, confidence, rationale, and evidence references.

### Blind evaluation

Candidate outputs should be anonymized before review:

- Remove agent names, model names, provider identifiers, and distinctive comments.
- Randomize presentation order.
- Normalize trivial formatting where it does not affect semantics.
- Present the task, constraints, tests, and diff in a stable template.
- Prevent the reviewer from seeing cost, latency, or prior scores until after its independent judgment.

Randomization and anonymization reduce, but do not eliminate, judge bias.

### LLM-as-judge biases

Research on LLM-as-a-judge identifies recurring biases including **position bias**, **verbosity bias**, and **self-enhancement / self-preference bias**.  A later systematic study also found style bias to be substantial across evaluated models, while position bias was comparatively small in that particular setup. [arxiv](https://arxiv.org/html/2306.05685v2)

| Bias | Description | Mitigation |
|---|---|---|
| Position bias | Preference based on candidate order | Randomize order; evaluate both orders; discard inconsistent pairwise results |
| Verbosity bias | Preference for longer or more detailed output | Blind length; score correctness and minimality separately; penalize unnecessary changes |
| Self-preference | Judge favors output from its own model or family | Use cross-provider judges; never rely on a single judge family |
| Style bias | Preference for formatting, tone, or apparent polish | Use rubrics anchored to observable criteria; separate style from correctness |
| Shared training-data bias | Judges share priors or training exposure with candidates | Use independent judges and objective checks |
| Evaluation leakage | Judge sees identifying metadata or prior verdicts | Strip metadata; isolate judging context; version prompts |
| Reward hacking | Candidate optimizes the judge rather than the task | Use hidden tests, mutation testing, and human spot checks |

### When automated judging is appropriate

Automated judging is most defensible when:

- The task has objective acceptance criteria.
- The judge evaluates narrowly defined dimensions.
- Multiple independent judges are used.
- Results are calibrated against human-labeled examples.
- The decision is low-risk or reversible.
- The judge output is evidence-linked, not merely a score.

Human adjudication becomes necessary when:

- Security, data deletion, deployment, or financial impact is involved.
- Objective tests are absent or weak.
- Judges disagree materially.
- The task involves product judgment, architecture, or ambiguous requirements.
- The candidate output may have manipulated the evaluation context.
- The cost of a wrong automated decision exceeds the cost of review.

### Statistical treatment

For binary outcomes such as “hidden tests passed,” report pass rate with a confidence interval and sample size. For pairwise comparisons, record wins, losses, ties, judge disagreement, and order-swap consistency.

A practical rule: do not make a selection decision from one run. Use repeated trials for diagnostics and reserve single-run production evidence for observational learning, not definitive capability claims.

## 7. Agent, Model, and Effort Selection Approaches

### Selection mechanisms

| Approach | Quality potential | Explainability | Cost / latency | Privacy | Cold start | Operational complexity |
|---|---|---|---|---|---|---|
| Static user preferences | High for user fit | Very high | Very low | High | Strong | Low |
| Rule-based routing | Moderate to high with good rules | Very high | Very low | High | Strong | Low |
| Evidence-based scoring | High with sufficient data | High | Low to moderate | High | Weak initially | Moderate |
| Multi-criteria decision analysis | High | High | Low | High | Moderate | Moderate |
| Lightweight classifier | Moderate to high | Moderate | Low | Depends on training data | Weak initially | Moderate |
| Contextual bandit | Potentially high | Low to moderate | Low to moderate | Depends on data | Requires exploration | High |
| Bayesian model | High with calibrated priors | Moderate | Moderate | High if local | Strong with priors | Moderate to high |
| Learning-to-rank | Potentially high | Low to moderate | Moderate | Depends on data | Weak | High |
| LLM-based routing | Moderate; useful for nuanced classification | Moderate | Moderate to high | Depends on provider | Moderate | Moderate |
| External routing service | Unknown without evaluation | Often limited | Low to moderate | Often poor for source code | Vendor-dependent | Low to moderate |
| Hybrid selector | Highest practical potential | High | Configurable | Configurable | Strong | Moderate to high |

### Recommended hierarchy

DeleGATE should use a layered decision policy:

1. **Security and policy gate.** No selector may authorize an action beyond the user’s permission policy, execution mode, or explicit approval requirements.
2. **Explicit user choice.>** If the user pins an agent, model, effort level, execution mode, worker count, or review policy, that choice takes precedence.
3. **Hard rules.** Apply non-negotiable constraints: allowed providers, data-residency rules, secret-access restrictions, maximum cost, required review, prohibited autonomous execution, and task-risk classification.
4. **Task classification.** Use a cheap classifier or small LLM to identify task stage, risk, language, repository scale, test availability, and required capabilities.
5. **Evidence-based scoring.** Rank eligible configurations by historical success, quality, cost, latency, failure modes, and freshness.
6. **Exploration.** Occasionally test underused eligible configurations when uncertainty is high and risk is controlled.
7. **Human or explicit confirmation.** Required for high-risk actions, novel configurations, insufficient evidence, or policy-sensitive execution.

### What can realistically be selected

| Decision | Automatable? | Best initial mechanism | Caveat |
|---|---|---|---|
| Agent | Yes, with evidence | Rules plus capability scores | Agent harness differences can dominate model differences |
| Model | Yes, with evidence | Rules plus cost-adjusted performance | Model version drift and provider routing can invalidate history |
| Reasoning effort | Yes, conditionally | Task-risk rules plus observed cost/quality | Higher effort is not universally better; measure marginal value |
| Execution mode | Partially | Security policy plus task risk | Autonomy should be conservative by default |
| Worker count | Yes, conditionally | Cost ceiling and task parallelizability | Parallel attempts can mask weak verification |
| Independent attempts | Yes, conditionally | Value-of-information heuristic | Useful when verification is strong and variance is high |
| Independent review | Yes, conditionally | Risk rules plus historical review value | Review is not a substitute for tests or permissions |
| Whether to ask the user | Yes | Uncertainty and risk thresholds | Better than false autonomous confidence |

### Reasoning effort

The claim that higher reasoning effort improves every task is unsupported. It may improve difficult planning, debugging, or review tasks, but it can also increase latency, cost, verbosity, and overengineering.

DeleGATE should treat effort as an experimental variable:

- Measure task success, rework rate, review findings, test failures, token use, latency, and cost at each supported effort level.
- Estimate marginal benefit: additional quality per additional cost and time.
- Use higher effort only when the task is classified as high uncertainty, high risk, or historically benefits from it.
- Avoid comparing effort levels across different prompt versions or agent versions without controlling for them.

**Reasonable hypothesis:** Lightweight models may be sufficient for routing, task classification, diff summarization, and first-pass review triage. This must be validated locally; a small model that misclassifies a high-risk task can cause a more expensive failure than it saves.

### Cold start

For a new agent, model, or effort setting:

- Begin with a conservative allowlist and low autonomy.
- Run a small, representative diagnostic set before production use.
- Use prior knowledge only as an explicit, versioned prior—not as fabricated evidence.
- Explore with limited, low-risk tasks.
- Require human review for early high-risk tasks.
- Do not infer capability from a single successful run.
- Do not let early success create a self-reinforcing routing loop.

## 8. Decision-Model Services and Tools

### SubQ decision-model playground

The specified SubQ playground could not be verified through the available search results; no official documentation, training-method description, input schema, pricing, latency, hosting, or data-handling policy was retrieved. Therefore, DeleGATE should treat it as an **unverified candidate**, not a recommended dependency.

Before any integration, obtain and document:

- The exact decision-model input and output schema.
- Whether source code, diffs, repository names, secrets, or telemetry leave the user’s environment.
- Model identity, version, update policy, and fallback behavior.
- Training-data provenance and whether customer data is used for training.
- Latency distribution, availability SLA, rate limits, and failure behavior.
- Cost model and whether routing decisions are explainable.
- Whether the service can be self-hosted or restricted to metadata-only inputs.
- Whether its recommendation can override user or security policy.
- Independent evidence that it improves DeleGATE’s task outcomes.

### RouteLLM

RouteLLM is an open-source framework for serving and evaluating LLM routers. Its stated motivation is to route simpler queries to smaller, cheaper models while preserving quality, with a user-configurable cost threshold controlling the cost-quality tradeoff. [github](https://github.com/lm-sys/RouteLLM)

Its evaluation framework reportedly supports MMLU, GSM8K, and MT-Bench.  Those benchmarks do not establish that RouteLLM’s routers will route software-engineering tasks well, especially repository-scale implementation, review, or security tasks. [github](https://github.com/nate-lrt/llm-routing)

| Property | RouteLLM |
|---|---|
| Primary purpose | Route queries between models to trade cost against quality |
| Inputs | Query/request features and configured router |
| Output | A routing decision, subject to cost threshold |
| Training | Preference-data-based router training; code and preference data are open-sourced per the project |
| Evaluation evidence | General benchmarks including MMLU, GSM8K, and MT-Bench |
| Software-engineering evidence | Not established by the retrieved documentation |
| Privacy | Self-hostable open-source option; data handling depends on deployment |
| Vendor lock-in | Low if self-hosted; model-provider lock-in remains possible |
| DeleGATE fit | Possible reference implementation, but requires local evaluation on coding tasks |

**Evidence-supported:** RouteLLM provides an open framework and cost-threshold mechanism for router experimentation. [github](https://github.com/lm-sys/RouteLLM)

**Requires experiment:** Whether its routers improve DeleGATE’s implementation, review, or adjudication outcomes relative to simple rules.

### Lightweight model versus rules

A lightweight LLM is not automatically necessary. Deterministic rules are preferable when the decision depends on known, stable facts:

- User pin present.
- Task contains credentials, deployment, deletion, or production-data access.
- Required test suite is unavailable.
- Cost budget is exhausted.
- Provider or model is disallowed.
- Task is explicitly marked high risk.
- Historical sample size is below a threshold.

A small LLM becomes more useful when the decision depends on unstructured task text:

- “This is a broad architectural refactor.”
- “This issue likely requires cross-file understanding.”
- “This diff appears to modify authentication logic.”
- “This review finding is security-relevant.”
- “This task is too ambiguous to execute autonomously.”

Even then, the LLM should produce **structured, constrained output**—for example, task type, risk tier, required capabilities, suggested candidate set, and uncertainty—not an unchecked final routing decision.

## 9. Capability Registry and Evidence Model

### Evidence record

Each execution should produce an immutable, queryable record containing:

```text
execution_id
task_id
task_category
task_difficulty
repository_fingerprint
environment_fingerprint
agent_id
agent_version
adapter_version
requested_model
actual_model
requested_effort
actual_effort
provider
prompt_version
protocol_version
permission_profile
tool_configuration
mcp_configuration
network_policy
started_at
completed_at
wall_clock_ms
input_tokens
output_tokens
cached_tokens
monetary_cost
retries
human_interventions
tool_calls
files_touched
diff_hash
tests_requested
tests_passed
tests_failed
static_analysis_findings
review_findings
security_findings
final_status
failure_mode
confidence
evidence_provenance
sample_size
evidence_freshness
```

### Evidence classes

| Class | Example | Decision use |
|---|---|---|
| Declared | “Agent supports repository editing” | Eligibility screening only |
| Observed | “Completed 12 implementation tasks; 8 passed tests” | Historical performance estimate |
| Verified | “Patch passed held-out hidden tests and security checks” | Higher-confidence capability evidence |
| Human-labeled | “Reviewer confirmed the fix is correct and minimal” | Calibration and adjudication |
| Cost evidence | “Median cost was $0.18; p95 latency was 94 seconds” | Cost-aware selection |
| Safety evidence | “No permission escalation; no disallowed network access” | Eligibility and autonomy decisions |

### Aggregation

Do not store only averages. Maintain:

- Success rate and confidence interval.
- Median and tail latency.
- Median and tail cost.
- Failure taxonomy.
- Review precision and recall.
- Regression rate.
- Permission-violation rate.
- Human-intervention rate.
- Task-category breakdown.
- Version-specific results.
- Evidence age and staleness.

A capability score should be a **distribution with uncertainty**, not a single scalar. For example: “Implementation pass rate: 78%, 95% CI 65–88%, n = 32, evidence current as of version X.”

## 10. Analysis Through All Five Lenses

### Architecture-first

DeleGATE should make diagnostics, evidence collection, adjudication, and selection independent modules. Agent adapters should normalize execution records; verifier adapters should normalize test, static-analysis, and review evidence; the selector should consume a stable evidence interface rather than direct agent-specific outputs.

This enables adding an agent, model, runtime, or evaluation method without rewriting the decision system. It also makes it possible to disable or quarantine a configuration after a safety or quality regression.

### Implementation-first

The practical starting point is not a sophisticated learned router. It is:

- A small diagnostic suite.
- A structured execution log.
- Deterministic validators.
- A capability registry with uncertainty.
- Rule-based eligibility and routing.
- A blind review workflow.
- A small LLM classifier with strict output validation.
- Local experiments before any external routing service.

Aider-style editing evaluations, Terminal-Bench-style terminal tasks, and SWE-bench-style issue resolution can inform the design of local fixtures, but DeleGATE’s own tasks should ultimately drive selection. [github](https://github.com/blecx/terminal-bench)

### Security-first

Agent output is untrusted. Evaluation fixtures, issue text, code comments, tool output, and web content may contain prompt injection. DeleGATE must isolate evaluation environments, restrict network and filesystem access, sanitize logs, and prevent evaluation data from becoming instructions.

External judges and routing services create additional exposure. Source code, diffs, repository names, issue text, and telemetry can reveal intellectual property or sensitive operational details. A selector must never be able to grant permissions, bypass approval gates, disable sandboxing, or override a user’s explicit configuration.

### Evaluation-first

Every comparison needs a defined estimand: “pass rate on held-out implementation tasks at fixed cost,” “review precision at fixed false-positive budget,” or “successful task completion per dollar.” Without this, a leaderboard becomes a source of false confidence.

Use repeated trials, stratify by task type and difficulty, report uncertainty, preserve held-out tasks, and version every component. Benchmark versions are not interchangeable: Terminal-Bench version changes and SWE-bench variants illustrate why cross-version score comparisons can be misleading. [arxiv](https://arxiv.org/html/2505.23419)

### Critical / systems-first

The central failure mode is not merely choosing a weak agent. It is creating a system that becomes confidently wrong:

- A router routes all work to one agent after a few lucky successes.
- A judge prefers verbose or familiar-looking output.
- A benchmark score is treated as production capability.
- Missing evidence is interpreted as neutrality.
- Cost optimization reduces verification until defects reach users.
- Exploration stops too early, locking in an inferior configuration.
- A model update silently invalidates historical evidence.
- Automated selection overrides user intent or security constraints.

A decision model is justified only if it demonstrably improves a meaningful objective—such as successful task completion per dollar, reduced rework, or reduced human intervention—relative to a simple baseline.

## 11. Biases, Statistical Risks, and Failure Modes

| Risk | Mechanism | Mitigation |
|---|---|---|
| Small-sample overfitting | A few early wins create an exaggerated capability estimate | Minimum sample thresholds; confidence intervals; conservative defaults |
| Selection feedback loop | The selector only sends easy tasks to a favored agent | Exploration; stratified diagnostics; randomized shadow evaluations |
| Survivorship bias | Failed or abandoned runs are not logged | Log all attempts, cancellations, timeouts, and human overrides |
| Benchmark contamination | Public tasks leak into training data | Private/refreshing tasks; date-aware external benchmarks; held-out sets |
| Verifier weakness | Tests pass despite incorrect behavior | Mutation testing, property tests, adversarial cases, human spot checks |
| Judge bias | Position, verbosity, style, or self-preference effects | Blind review, order randomization, cross-family judges, calibration |
| Configuration drift | Agent, model, prompt, runtime, or tool version changes | Version fingerprints; evidence invalidation; periodic re-evaluation |
| Cost myopia | Cheapest model is selected despite high rework | Optimize total cost of ownership, including retries and review |
| False automation confidence | A high score is interpreted as universal competence | Task-specific capabilities; uncertainty; human escalation |
| Privacy leakage | Source code sent to external judges or routers | Local-first processing; metadata-only external calls; explicit consent |
| Permission escalation | Agent uses more access than needed | Least privilege; allowlists; approval gates; audit logs |

## 12. Cost, Latency, and Operational Trade-offs

| Activity | Expected cost | Latency impact | Value |
|---|---|---|---|
| Static rules | Very low | Negligible | High for policy and eligibility |
| Task classification with small LLM | Low | Low | Moderate to high |
| Local diagnostics | Moderate; controllable | Offline | High over time |
| Parallel candidate execution | High | Can reduce wall-clock time but increases spend | High only with strong verification |
| Independent review | Moderate to high | Moderate | High for risky or ambiguous changes |
| Cross-model adjudication | Moderate to high | Moderate | High for high-stakes decisions |
| External routing service | Variable | Low to moderate | Unproven without local evaluation |
| Continuous benchmarking | Moderate to high | Offline | Moderate; useful for drift detection |

Parallel execution is justified when candidate attempts are independent, verification is strong, the cost ceiling permits it, and the expected reduction in latency or failure risk exceeds the additional spend. It is not a substitute for better task specification, permissions, or tests.

## 13. Recommended Experiments for DeleGATE

### Experiment 1: Baseline selector

**Question:** Does evidence-based selection outperform a fixed default?

**Design:** Run a fixed set of implementation, bug-fix, review, and test-generation diagnostics across all eligible configurations. Compare a static default, rule-based selector, and evidence-based scorer on held-out tasks.

**Measures:** Pass rate, review precision, regression rate, cost, latency, human interventions, and policy violations.

**Limitation:** Results depend on the local task distribution and diagnostic suite.

### Experiment 2: Reasoning-effort marginal value

**Question:** Does higher reasoning effort improve verified quality enough to justify cost and latency?

**Design:** For each task category, run matched tasks at available effort levels, with repeated trials and hidden-test verification.

**Measures:** Marginal pass-rate improvement, rework rate, cost delta, latency delta, and failure taxonomy.

**Limitation:** Effects may differ by model, agent, prompt, and task difficulty.

### Experiment 3: Blind judge calibration

**Question:** Can LLM judges reliably rank coding outputs?

**Design:** Create a labeled set of diffs with known defects, correct fixes, subtle regressions, and security issues. Compare human labels with multiple independent LLM judges under blinded, order-randomized pairwise and rubric-based protocols.

**Measures:** Judge-human agreement, judge-judge agreement, false-positive rate, bias diagnostics, and calibration.

**Limitation:** Human labels themselves require expert review and may contain disagreement.

### Experiment 4: Lightweight router adequacy

**Question:** Is a small LLM better than deterministic rules for task classification and routing?

**Design:** Label a representative task set with task type, risk, required capabilities, and preferred configuration. Compare rules, a small LLM classifier, and—only if appropriate—an external router.

**Measures:** Classification accuracy, routing quality, cost, latency, privacy exposure, and downstream task success.

**Limitation:** A router may appear effective on easy tasks while failing on rare high-risk cases.

### Experiment 5: Parallel-attempt economics

**Question:** When do multiple independent attempts improve expected outcome per dollar?

**Design:** For selected task categories, compare one attempt, two attempts, and three attempts with deterministic verification and adjudication.

**Measures:** Probability that at least one candidate passes, cost per accepted solution, wall-clock latency, and duplicate-failure correlation.

**Limitation:** If candidate failures are correlated, additional attempts may provide little benefit.

### Experiment 6: Drift detection

**Question:** How quickly does historical evidence become stale?

**Design:** Re-run a stable diagnostic subset whenever an agent, model, adapter, prompt, runtime, or tool configuration changes. Track score movement and cost/latency changes.

**Measures:** Score deltas, confidence-interval overlap, failure-mode changes, and evidence staleness.

**Limitation:** Some changes may affect only a subset of task categories.

## 14. Open Questions Requiring Direct Validation

- What proportion of DeleGATE’s real tasks are implementation, review, debugging, testing, refactoring, documentation, or planning?
- Which task features most strongly predict success for each agent and model?
- Does reasoning effort improve verified quality on DeleGATE’s repository-scale tasks, and at what marginal cost?
- Can a lightweight model classify task risk and stage reliably enough to improve routing?
- Do cross-provider judges agree with expert human review often enough to automate adjudication?
- How much exploration is needed before a new configuration can be recommended autonomously?
- What is the minimum sample size per task category before a capability estimate is decision-grade?
- How frequently do agent, model, prompt, runtime, or tool changes invalidate prior evidence?
- Does an external routing service improve outcomes after controlling for task difficulty, cost, and privacy constraints?
- Can private diagnostic fixtures remain uncontaminated while still representing DeleGATE’s real workload?
- What is the acceptable tradeoff between parallel-attempt cost and reduced time-to-usable-result?
- Which failure modes—incorrect implementation, insecure change, excessive diff, test manipulation, or permission misuse—are most costly in DeleGATE’s intended use?

## 15. Sources and References

- Zheng et al., *Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena* — identifies position, verbosity, and self-enhancement biases in LLM judges. [https://arxiv.org/html/2306.05685v2](https://arxiv.org/html/2306.05685v2) [arxiv](https://arxiv.org/html/2306.05685v2)
- NeurIPS version of the same paper — confirms the study of LLM-judge limitations and human-preference agreement. [https://papers.nips.cc/paper_files/paper/2023/hash/91f18a1287b398d378ef22505bf41832-Abstract-Datasets_and_Benchmarks.html](https://papers.nips.cc/paper_files/paper/2023/hash/91f18a1287b398d378ef22505bf41832-Abstract-Datasets_and_Benchmarks.html) [papers.nips](https://papers.nips.cc/paper_files/paper/2023/hash/91f18a1287b398d378ef22505bf41832-Abstract-Datasets_and_Benchmarks.html)
- *Judging the Judges: A Systematic Evaluation of Bias Mitigation Strategies in LLM-as-a-Judge Pipelines* — reports style bias as dominant in its evaluated setup and surveys position, verbosity, and self-preference biases. [https://arxiv.org/html/2604.23178v1](https://arxiv.org/html/2604.23178v1) [arxiv](https://arxiv.org/html/2604.23178v1)
- *Judging the Judges: A Systematic Investigation of Position Bias in Pairwise Comparative Assessments by LLMs* — large-scale study of position bias across judge models and tasks. [https://arxiv.org/html/2406.07791v3](https://arxiv.org/html/2406.07791v3) [arxiv](https://arxiv.org/html/2406.07791v3)
- *SWE-bench Goes Live!* — introduces a contamination-resistant, reproducible, continuously updated real-world issue-resolution benchmark. [https://arxiv.org/html/2505.23419](https://arxiv.org/html/2505.23419) [arxiv](https://arxiv.org/html/2505.23419)
- SWE-bench-Live dataset documentation — describes monthly updates, reproducible Docker images, and rollout access restrictions. [https://huggingface.co/datasets/SWE-bench-Live/SWE-bench-Live/blob/main/README.md](https://huggingface.co/datasets/SWE-bench-Live/SWE-bench-Live/blob/main/README.md) [huggingface](https://huggingface.co/datasets/SWE-bench-Live/SWE-bench-Live/blob/main/README.md)
- *SWE-Bench Pro V2: A Cleaner, Harder-to-Game Coding Benchmark* — discusses SWE-bench variants, contamination, and test-defect screening. [https://arxiv.org/html/2610.24206](https://arxiv.org/html/2610.24206) [arxiv](https://arxiv.org/html/2610.24206)
- *Terminal-Bench: Benchmarking Agents on Hard, Realistic Tasks in Command Line Interfaces* — introduces the Terminal-Bench task dataset and Harbor execution harness. [https://arxiv.org/html/2601.11868](https://arxiv.org/html/2601.11868) [arxiv](https://arxiv.org/html/2601.11868)
- Terminal-Bench ICLR paper — describes the Harbor task format, supported agents, and benchmark-quality metrics. [https://proceedings.iclr.cc/paper_files/paper/2026/file/444a3737adaee10d86ad2ef5f74468e6-Paper-Conference.pdf](https://proceedings.iclr.cc/paper_files/paper/2026/file/444a3737adaee10d86ad2ef5f74468e6-Paper-Conference.pdf) [proceedings.iclr](https://proceedings.iclr.cc/paper_files/paper/2026/file/444a3737adaee10d86ad2ef5f74468e6-Paper-Conference.pdf)
- Terminal-Bench repository — describes the benchmark as a task dataset plus execution harness for terminal environments. [https://github.com/blecx/terminal-bench](https://github.com/blecx/terminal-bench) [github](https://github.com/blecx/terminal-bench)
- RouteLLM repository — describes an open framework for serving and evaluating LLM routers with cost-quality thresholds. [https://github.com/lm-sys/RouteLLM](https://github.com/lm-sys/RouteLLM) [github](https://github.com/lm-sys/RouteLLM)
- *RouteLLM: Learning to Route LLMs with Preference Data* — describes router learning, preference data, and contamination checks. [https://web3.arxiv.org/pdf/2406.18665v1](https://web3.arxiv.org/pdf/2406.18665v1) [web3.arxiv](https://web3.arxiv.org/pdf/2406.18665v1)
- RouteLLM evaluation documentation — lists MMLU, GSM8K, and MT-Bench as supported evaluation benchmarks. [https://github.com/nate-lrt/llm-routing](https://github.com/nate-lrt/llm-routing) [github](https://github.com/nate-lrt/llm-routing)
- Independent benchmark overview — summarizes differences among SWE-bench variants, Terminal-Bench, Aider, and LiveCodeBench; use as secondary technical context, not primary evidence. [https://agnost.ai/blog/how-to-evaluate-coding-agents/](https://agnost.ai/blog/how-to-evaluate-coding-agents/) [agnost](https://agnost.ai/blog/how-to-evaluate-coding-agents/)
- Independent benchmark overview — explains contamination-resistant benchmark approaches and version-comparability concerns; use as secondary technical context. [https://capitalandcompute.net/blog/ai-agent-benchmarks-2026/](https://capitalandcompute.net/blog/ai-agent-benchmarks-2026/) [capitalandcompute](https://capitalandcompute.net/blog/ai-agent-benchmarks-2026/)
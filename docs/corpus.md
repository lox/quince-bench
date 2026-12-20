# Corpus acceptance criteria

These are the requirements for including a case in a published comparison. The [ReviewBench audit](../corpus/) records provisional decisions. Even a successful replay still needs independent review and rights clearance. See the [methodology](methodology.md) for how admitted cases affect scores.

## Verify what changed

Check each proposed defect against the pinned base, head, relevant callers and tests. Explain the trigger, introducing change and consequence using evidence available at review time. An unchanged file can reveal a problem introduced by a new caller. A later fix alone cannot establish a regression. Group symptoms eliminated by one causal repair; separate failures that can persist independently.

Record the strongest evidence available for each cause:

| Evidence | What it establishes |
| --- | --- |
| `source` | A concrete input follows a reachable path to a contract violation. Cite the code and contract. |
| `probe` | A narrower check exercises the mechanism. Record its input, result, control and limits, including stand-ins or lack of a comparable base. |
| `reproduced` | The same behavior check passes on base, fails on head for the stated reason and passes after a repair. Record the command, environment and observations. |

Confidence concerns the **specific claim**, independent of severity. Use `high` when the evidence establishes the trigger and consequence without a disputed assumption. Use `medium` when the mechanism is supported but its scope or impact needs confirmation. Defer failures that depend on an unproven trigger or contract. Exclude non-defects, unchanged pre-existing behavior and unrelated failures. A flaky check cannot verify a cause.

Only high-confidence causes can advance. A direct source trace may suffice, especially for new functionality with no comparable base. If runtime behavior is in dispute, require a check that resolves it. Two curators independently assess the trigger, cause, severity with rationale, affected paths and repair before seeing reviewer claims. Resolve differences and clear rights before freezing a version. Withhold unresolved causes from scoring. Report counts by evidence type and keep stress PRs separate.

Match controls by project, change size and risk. Include plausible traps, such as a safe implementation of the same operation. Require passing targeted checks and two independent reviews finding no introduced defect in scope. Record what was checked. An absence of upstream complaints is insufficient.

## Keep answers out of the review

Treat the public corpus as exposed. Flag repositories shared with calibration and never claim an unseen evaluation on public cases. Defer a private holdout until permissioned unpublished changes and controls are available. Reserve those before tuning, exclude calibration overlaps and keep projects, forks, related fixes and near-duplicates together. Record dates and known exposure.

Keep active holdouts out of public plaintext. Only store an [encrypted archive](results.md) here if you have permission to distribute the ciphertext. Limit submissions, return aggregate results only and replace cases before releasing them. Never tune on holdout feedback and then claim the same set is unseen.

## Make runs replayable

Give each reviewer an isolated checkout with the base and head content, the diff and frozen PR title and body. Exclude later history, issue discussions, reference labels, repair patches and hidden checks. Restrict network access to declared model endpoints. Collect published findings as JSON and accept a separate optional candidate stream.

Pin snapshot hashes, environment and reviewer image digests, model revisions, prompts, settings, budgets, retry policy, rubric and judge version. Save raw outputs, selection records, timings, costs and adjudications. Replaying saved decisions should reproduce the exact totals. A fresh model run can differ.

## Clear rights per case

Record provenance, license, attribution and redistribution permission separately for source, patches, tests, discussions and annotations. Remove personal data and secrets. Publish only cleared material. Where permitted, provide a fetch recipe pinned by hash instead of redistributing source. Otherwise omit the case.

The [ReviewBench MIT notice](../corpus/REVIEWBENCH-LICENSE) covers ReviewBench material. It does not relicense the projects under review. MIT for the Quince Bench harness and CC BY 4.0 for original labels are proposals only. Neither license has been granted here.

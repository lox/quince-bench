# Corpus acceptance criteria

The [ReviewBench audit](../corpus/) supplies references for comparing Quince releases. Select them by the evidence below, before running Quince. See the [methodology](methodology.md) for how references affect scores.

## Verify what changed

Check each proposed defect against the pinned base, head, relevant callers and tests. Explain the trigger, introducing change and consequence using evidence available at review time. An unchanged file can reveal a problem introduced by a new caller. A later fix alone cannot establish a regression. Group symptoms eliminated by one causal repair; separate failures that can persist independently.

Record the strongest evidence available for each cause:

| Evidence | What it establishes |
| --- | --- |
| `source` | A concrete input follows a reachable path to a contract violation. Cite the code and contract. |
| `probe` | A narrower check exercises the mechanism. Record its input, result, control and limits, including stand-ins or lack of a comparable base. |
| `reproduced` | The same behavior check passes on base, fails on head for the stated reason and passes after a repair. Record the command, environment and observations. |

Confidence concerns the **specific claim**, independent of severity. Use `high` when the evidence establishes the trigger and consequence without a disputed assumption. Use `medium` when the mechanism is supported but its scope or impact needs confirmation. Defer failures that depend on an unproven trigger or contract. Exclude non-defects, unchanged pre-existing behavior and unrelated failures. A flaky check cannot verify a cause.

Include only high-confidence causes. A direct source trace may suffice, especially for new functionality with no comparable base. If runtime behavior is in dispute, require a check that resolves it. Withhold unresolved causes. Report counts by evidence type and keep stress PRs separate.

Freeze a manifest with the PR, both commit IDs and each cause's ID, description, severity and evidence type. Record its hash. Never add a defect from a release's own comments to its recall denominator. Keep discoveries as regression checks or include them in a new corpus version and rescore both releases.

Clean controls are optional. Match them by project, change size and risk. Require passing targeted checks and a source trace showing why the suspected failure cannot occur. Record what was checked. An absence of upstream complaints is insufficient.

## Keep answers out of the review

Treat the public corpus as exposed. Record overlap with calibration and earlier runs. Repeated use is intentional for tracking changes on the same inputs. It cannot establish performance on unseen projects.

## Make runs replayable

Give each reviewer an isolated checkout with the base and head content, the diff and frozen PR title and body. Exclude later history, issue discussions, reference labels, repair patches and hidden checks. Restrict network access to declared model endpoints. Collect published findings as JSON and accept a separate optional candidate stream.

Pin snapshot hashes, environment and reviewer image digests, model revisions, prompts, settings, budgets, retry policy, rubric and judge versions. Save raw outputs, claim splits, selection records, timings, costs and both sets of decisions. Replaying saved decisions should reproduce the exact totals. A fresh model run can differ.

## What we share

Publish our method, settings and aggregate scores. Keep [case evidence private](results.md). Follow the applicable licences and provider terms when processing source. If sharing code, patches, tests or review text, check redistribution rights and retain required attribution. Encryption does not grant redistribution rights.

The [ReviewBench MIT notice](../corpus/REVIEWBENCH-LICENSE) covers ReviewBench material. It does not relicense the projects under review. MIT for the Quince Bench harness and CC BY 4.0 for original labels are proposals only. Neither license has been granted here.

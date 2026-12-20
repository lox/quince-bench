# Corpus acceptance criteria

Start with 20 real regressions and 10 comparable clean changes, independent of the [calibration sample](calibration.md). Select cases before looking at reviewer output. Vary language, project, change size and risk. Flag unusually large changes in advance rather than after seeing results.

## Verify what changed

Use reverts, follow-up fixes and human review discussions to find candidates. Trace the failure to the exact change that introduced it. A later edit alone does not establish a bug.

Curators must be able to explain the regression using only evidence available at review time. Keep that explanation hidden from the reviewer. Run the same pinned behavioral check on three revisions:

1. The base passes.
2. The proposed head fails for the stated reason.
3. The repaired head passes.

Save the command, environment, expected behavior and observed outputs. Reject unrelated build failures, flaky reproductions and unchanged pre-existing behavior. Two curators independently record the trigger, cause, impact, severity with rationale, affected paths and repair evidence. Resolve disagreements before admission. Group symptoms eliminated by one causal repair; separate failures that can persist independently.

Match controls by project, change size and risk. Include plausible traps, such as a safe implementation of the same operation. Require passing targeted checks and two independent reviews finding no introduced defect in scope. Record what was checked. An absence of upstream complaints is insufficient.

## Keep answers out of the review

Reserve 10 of the 30 cases, including controls, before tuning. Keep projects, forks, related fixes and near-duplicates in the same split. Exclude calibration overlaps. Prefer recent, permissioned unpublished changes for the private holdout. Record dates and known exposure: hiding labels cannot undo model training on public code.

Keep active holdouts outside the public repository. Limit submissions, return aggregate results only and replace cases before releasing them. Never tune on holdout feedback and then claim the same set is unseen.

## Make runs replayable

Give each reviewer an isolated checkout with only base and head content and the diff. Exclude later history, issue discussions, reference labels, repair patches and hidden checks. Restrict network access to declared model endpoints. Collect published findings as JSON and accept a separate optional candidate stream.

Pin snapshot hashes, environment and reviewer image digests, model revisions, prompts, settings, budgets, retry policy, rubric and judge version. Save raw outputs, selection records, timings, costs and adjudications. Replaying saved decisions should reproduce the exact totals. A fresh model run can differ.

## Clear rights per case

Record provenance, license, attribution and redistribution permission separately for source, patches, tests, discussions and annotations. Remove personal data and secrets. Publish only cleared material. Where permitted, provide a fetch recipe pinned by hash instead of redistributing source. Otherwise omit the case.

Proposed licenses are MIT for the harness and CC BY 4.0 for original labels. Neither would relicense upstream material.

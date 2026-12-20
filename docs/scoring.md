# Scoring a review

The unit of recall is a verified defect introduced by the PR. The unit of author effort is a published claim. A comment that alleges two independent failures makes two claims. Several examples of the same failure in one explanation make one claim.

## Match across the whole PR

Compare each claim with every frozen defect in the PR. File and line numbers help locate evidence but never rule out a match. Require a causal explanation supported by the code. Don't supply missing details from the reference, future fix or unrelated comments.

For a shared symptom, ask what would still fail after fixing each defect in isolation. Distinguish independent mechanisms from an incomplete remedy for the same cause. See the [issue identity controls](calibration.md#issue-identity-controls).


| Grade | Standard | Example |
| --- | --- | --- |
| 0 | Absent, unrelated or wrong cause | The storage quota is too small. |
| 1 | Relevant concern without a demonstrated failure | Check persistence when switching workspaces. |
| 2 | Correct cause and observable consequence | Switching workspaces cancels the pending write, losing saved edits. |
| 3 | Also identifies the trigger and a safe repair | Switch before the debounce fires and cleanup cancels the only write. Flush the latest edits under the old workspace ID before switching. |

Use the best single claim per defect. Accept any sound repair. A proposed fix that would write to the wrong workspace cannot earn grade 3. Record the supporting passage and code evidence for each decision.

## Report quality and noise together

Freeze the eligible defect set before scoring. Report counts with denominators. An empty denominator is undefined.

| Measure | Calculation |
| --- | --- |
| Published detection recall | Defects graded at least 2 / verified defects |
| Published actionable recall | Defects graded 3 / verified defects |
| Published claim precision | Distinct verified defects correctly identified, including verified novel defects / all published claims |
| Duplicate rate | Redundant claims beyond the first for the same issue / all published claims |
| Clean false-alarm rate | Completed clean PRs with any unsupported defect claim / completed clean PRs |

Report recall overall and for high or critical reference severity. Show reviewer severity against reference severity separately. Report completion, cost and latency, including retries. Failed reviews earn no detections and never count as clean successes.

When available, score anchored candidates before filtering with the same rubric and denominators. Preserve claim IDs through overlap removal, ranking and publication caps. Compare the actual defect sets: a gain can hide a loss. Record skipped and failed stages separately. Missing capture means unknown candidate recall.

## Unmatched claims need evidence

Pool unmatched claims across reviewers, remove identities and have humans apply the [same evidence standard](corpus.md) as for reference defects. A confirmed new regression earns precision credit immediately. Report it separately and quarantine any affected clean control for everyone. An unsupported claim earns no credit. Show unresolved claims and precision bounds with and without credit for distinct unresolved issues.

Revise the recall denominator only in a new corpus version. Rescore every archived submission against that version before comparing results.

## Replay a batch

Pass one JSON array on stdin per reviewer configuration and corpus version. See the [synthetic example](../testdata/reviews.json). Keep the judge's explanations and evidence alongside the input, keyed by PR, issue and claim ID. The scorer needs only the decisions.

- Give each review a unique `pr`, a `status` of `completed` or `failed`, and an `issues` array. Set `clean` for controls. Set `captured` only if the complete candidate set is available. Both flags default to false.
- Include every frozen `reference` issue even on failure or a miss, using `claims: []` when necessary. Give each issue a unique `id` within its PR. Reference severity must be `low`, `medium`, `high` or `critical`.
- Group other claims under `novel` (verified), `pending`, `unsupported` or `preexisting` issues. Use the same pooled issue list across reviewers. Even an empty `novel` issue quarantines a control. Set aside controls with pending issues until resolved. Neither group contributes to `completed_clean`.
- Give each atomic claim a unique `id` within its PR, a `grade` from 0 to 3 and a `stage` of `published` or `withheld`. A published claim also counts as a candidate when captured. A withheld claim requires capture. Failed reviews can't publish. For severity agreement, supply the reviewer's optional `severity` on each claim. The first highest-graded published detection decides ties.

The report gives counts so you can pool batches without averaging percentages. Divide `detected` and `actionable` by `eligible` in each recall group. Compare `candidates` only with `published_with_capture`. `lost` lists the best withheld claim for each detection that disappeared. Divide both precision numerators and `duplicates` by `published_claims`. Only the upper bound credits pending issues with a grade of at least 2, once per issue. Use `severity_compared` as the denominator for `severity_agreed`. Zero denominators mean unknown.

The scorer cannot detect omitted references or missing PRs. Check the input against the frozen manifest before comparing runs. Track execution costs, timings and stage failures in the runner separately.

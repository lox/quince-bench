# Score saved judgments

The [Go scorer](../score.go) reads decisions and prints JSON counts. It never calls a model or infers matches from review text. Run it separately for each [judge](judge.md) and release. See the [methodology](methodology.md) for grading rules and metric definitions.

After [setup](../README.md#try-the-scorer-offline), run from the repository root:

```sh
mise run score < testdata/reviews.json
```

## Read the example report

The [synthetic review](../testdata/reviews.json) has two reference defects. It contains six published claims and one withheld claim:

| Issue | Claims | Result |
| --- | --- | --- |
| `cancelled-write` | Four published claims, grades 3, 2, 2, 2 | One actionable detection and three duplicates. The best claim calls this medium severity; the reference says high. |
| `credential-fields` | Published `vague` (1), withheld `adapter` (2) | Detected before filtering only. `lost` identifies `adapter`. |
| `new-report` | One published claim (2), pending investigation | A possible new defect. It cannot change recall. |
| `old-behavior` | No claims | No effect. |

Detection falls from **2/2 to 1/2** after filtering. Actionable recall stays at **1/2**. Precision is between **1/6 and 2/6** depending on the pending claim. Duplicates account for **3/6**. There are no clean controls, so the false-alarm rate is unknown.

## Count whole comments

`duplicates` counts extra claims. To measure [redundant comments](methodology.md#5-count-detections-and-noise), join each published claim to its original comment and publication position outside the scorer. Without that mapping, as in the example above, report the comment rate as unknown.

Check the result by removing every flagged comment together, holding grades and groups fixed. The best published grade for every issue, including pending ones, must stay the same. This checks the arithmetic. Check the grouping separately: if fixing the earlier failure leaves another failure intact, the later comment may be useful even when both judges call it a repeat.

## An actionable claim can earn no credit

In the [order export case](../testdata/calibration/export.json), both proposed fixes deserve grade 3. Only the missing date is new. The comma bug counts towards the two published claims but earns no credit, even in the upper bound. That gives **1/1 actionable recall and 1/2 precision**. Counting both fixes as regressions would double the precision numerator.

## Replay a batch

Pass one JSON array on stdin per reviewer configuration, corpus version, judging protocol and run. The offline scorer accepts earlier saved decisions and human judgments without repository metadata. Keep those separate from [repository-backed judgments](judge.md).

- Give each review a unique `pr`, a `status` of `completed` or `failed`, and an `issues` array. Set `clean` for controls. Set `captured` only if the complete candidate set is available. Both flags default to false.
- Include every frozen `reference` issue even on failure or a miss, using `claims: []` when necessary. Give each issue a unique `id` within its PR. Reference severity must be `low`, `medium`, `high` or `critical`.
- Group other claims under `novel` (verified), `pending`, `unsupported` or `preexisting` issues. Use the same pooled issue list across reviewers. Even an empty `novel` issue quarantines a control. Set aside controls with pending issues until resolved. Neither group contributes to `completed_clean`.
- For judgments with `base` and `head`, retain each claim's `sources` comparison, attribution and citations. Only `introduced` can belong to `reference` or `novel`. Resolve `uncertain` claims before awarding credit. The judge checks quotes against Git; offline scoring checks attribution against issue kind without reopening the repository.
- Give each atomic claim a unique `id` within its PR, a `grade` from 0 to 3 and a `stage` of `published` or `withheld`. A published claim also counts as a candidate when captured. A withheld claim requires capture. Failed reviews can't publish. For severity agreement, supply the reviewer's optional `severity` on each claim. The first highest-graded published detection decides ties.

The scorer cannot detect omitted references or missing PRs. Check the input against the frozen manifest before comparing runs. Track execution costs, timings and stage failures in the runner separately.

## Read the JSON fields

Pool counts across disjoint batches before dividing. A zero denominator means unknown.

| Output | How to use it |
| --- | --- |
| `reviews`, `completed`, `captured_reviews` | Report how many reviews finished and how many had complete candidate capture, each out of all reviews. |
| `published`, `published_high_or_critical` | Divide `detected` and `actionable` by `eligible` in each group. The second group uses reference severity. |
| `candidates`, `published_with_capture`, `lost` | Compare just these two recall groups to isolate filtering. `lost` lists the best withheld claim for each detection that disappeared. |
| `precision_numerator_min`, `precision_numerator_max`, `duplicates` | Divide each by `published_claims`. Only the upper bound credits distinct pending issues graded at least 2. |
| `pending_claims`, `novel_detections` | Count unresolved published claims and distinct verified new issues detected, respectively. |
| `severity_agreed`, `severity_compared` | Divide exact matches by reference detections with a reviewer severity on the best published claim. |
| `clean_with_false_alarm`, `completed_clean` | Divide the first by the second. Report `pending_controls` and `quarantined_controls` separately. |

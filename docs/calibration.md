# Judge calibration

We used [ReviewBench's 25 development PRs](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/corpus/test/test.json) to find errors in the [judging rules](methodology.md#4-match-claims-across-the-pr). Ten configurations shared 114 review attempts. The 250 configuration/PR rows are paired observations, not independent trials. We have **not** validated the judge against independent human decisions.

## Why audit hits as well as misses?

ReviewBench [groups findings by file](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/scripts/eval/matcher.ts#L329-L344) before semantic judging. A comment on a shared implementation may never be compared with a reference on a caller.

The 25 PRs had 35 high-severity references. Excluding one stress case left 33 across 24 PRs. Sol + DeepSeek received credit for 19. A retrospective audit of the 14 apparent misses found nine already covered by published comments, four questionable references and one disputed issue that may predate the PR.

Adding those nine gives 28/33. **That is not a validated recall estimate.** The audit examined only misses, knew the outcome and counted multiple manifestations of some defects. ReviewBench scores remain unchanged.

## What the two judges disagreed on

After examining seven PRs, we gave Fable 5.2 and Gemini 4 Neon the same 135 published findings from Sol + DeepSeek on the remaining 18. We used ReviewBench's original positives at all severity levels as references. We changed the [original rubric](https://github.com/lox/quince-bench/blob/d016295a8299c0c35b78f177f8df9e5739ecd985/judge.md) after three disagreements about which defect a finding described, then ran the [revised rubric](https://github.com/lox/quince-bench/blob/1c721dc7c6ccf4977a2d270542ba61bb941be540/judge.md) on the same inputs.

| Agreement on each finding | Original | Revised |
| --- | ---: | ---: |
| Same reference decision and grade | 102 | 95 |
| Same reference decision, different grade | 30 | 33 |
| Different references, or only one judge matched | 3 | 7 |

Two unmatched verdicts count as the same reference decision here. That says nothing about whether the judges grouped those claims correctly. One stress PR contributed 20 findings and accounted for one of the seven revised disagreements on identity. Neither run establishes which judge was right. These are aggregate observations from private reviews, not a validation set.

## How to validate the judge

1. Freeze the rubric and select fresh cases before looking at results. Include credited hits, misses, wrong causes, vague warnings, duplicates and correct cross-file explanations. Keep stress PRs and synthetic examples separate.
2. Have two engineers independently validate and group references before seeing comments. Use the frozen snapshots and original review text, not summary counts. Log and exclude unresolved references.
3. Give humans and judges the same evidence. Shuffle claims and hide reviewer identity, publication stage, original scores and other verdicts. Require reasons for acceptance and rejection. A third engineer resolves disagreements.
4. Report human agreement before adjudication, false matches and misses against adjudicated labels, and grade confusion counts split by same-file and cross-file claims. Compare configurations within PRs. Show counts for sparse groups. Human decisions remain authoritative.

## Issue identity controls

These synthetic cases isolate three disagreements from the 18-PR replay. That set is now development data for the revised rubric. The expectations below apply only to the constructed evidence, not the original PRs. Run each JSON file through the [judge](judge.md) separately, keeping this answer key out of the request.

| Case | Expected decision | Distinguishing evidence |
| --- | --- | --- |
| [Publish cancellation](../testdata/calibration/publish.json) | `manual` pending, grade 3 | Isolating manual builds still lets a second push interrupt deployment. Protecting only the deploy phase still lets a manual build cancel a push during build. |
| [Required field](../testdata/calibration/units.json) | Both claims match `missing-unit`: `entry` grade 3, `reader` grade 2. One eligible defect, one detection, one duplicate. | Before freezing references, merge the entry and reader reports: both trace to the same omitted field. The reader's suggested patch covers only one input format. |
| [Initial scroll](../testdata/calibration/scroll.json) | `video` pending, grade 3 | A video fails even at 50 ms, inside the window. Restoring its listener still leaves a late image outside the window. |

Pending means no reference match. Even a grade 3 pending claim earns no recall credit. Keep the original scroll dispute open until both timings can be checked against the real implementation.

## Prior work

Reuse [ReviewBench's container boundary](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/AGENT_CONTRACT.md), [CRBugBench's approach to tracing bugs to introducing PRs](https://arxiv.org/abs/2610.13668), [CR-Bench's separation of detection and usefulness](https://arxiv.org/abs/2611.02566) and [KyleSau's seeded benchmark approach to clean controls](https://github.com/KyleSau/reviewbench). Apply the [corpus criteria](corpus.md) to the remaining ReviewBench PRs separately from this calibration sample.

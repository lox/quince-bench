# Calibrate the judge before comparing reviewers

Start with saved reviews of the 25 development PRs from [ReviewBench](https://github.com/review-bench/ReviewBench/tree/4055596a2bfa9e933a086e5311116f8b1c2b118a). Keep its official scores unchanged. Its [matcher groups findings by file](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/scripts/eval/matcher.ts#L329-L344) before semantic judging. A comment on a shared implementation may never be compared with a reference on a caller.

## Why audit hits as well as misses?

In a development replay, Sol + DeepSeek received credit for 19 of 33 known high-severity references across 24 PRs, excluding one stress case. A retrospective audit of the 14 apparent misses found nine already covered by published comments, four questionable references and one disputed issue that may predate the PR.

Adding those nine gives 28/33. **That is not a validated recall estimate.** The audit examined only misses, knew the outcome and counted multiple manifestations of some defects. The [worked examples](scoring.md) illustrate the proposed rubric, not independent validation.

## First calibration pass

1. Recover the frozen snapshots, reference evidence, candidate text, published comments and selection records. The summary CSV alone cannot support semantic grading. Ten configurations across 25 PRs share 114 reviews. Treat the 250 rows as paired observations, never independent trials.
2. Start with all 35 high-severity references for Sol + DeepSeek, including credited hits. Report the stress PR separately. Include Astra + DeepSeek as a selection check: outside stress, three additional high references appeared in candidates but only one survived publication.
3. Refine the rubric on the seven PRs already examined. Freeze it before opening the remaining 18 for judge evaluation. Include wrong-cause, vague, duplicate and correct cross-file examples. Keep constructed examples separate from real review scores.
4. Have two engineers independently validate and group references before seeing comments. Then shuffle claims and hide reviewer identity, publication stage, original scores and other verdicts. Give humans and the judge the same code and reference evidence. Require reasons for acceptance and rejection. A third engineer resolves disagreements. Log and exclude unresolved references.
5. Publish human agreement before adjudication, judge false matches and misses against adjudicated labels, and grade confusion counts split by same-file and cross-file claims. Compare configurations within PRs. Report sparse groups explicitly. A repeated claim must never increase recall, and a vague or wrong-cause comment must never earn detection credit.

Keep human decisions authoritative until the rubric holds up on fresh cases. This sample is for finding scoring errors, not ranking models.

## Prior work

Reuse [ReviewBench's container boundary](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/AGENT_CONTRACT.md), [CRBugBench's approach to tracing bugs to introducing PRs](https://arxiv.org/abs/2610.13668), [CR-Bench's separation of detection and usefulness](https://arxiv.org/abs/2611.02566) and [KyleSau's seeded benchmark approach to clean controls](https://github.com/KyleSau/reviewbench). Build the [independent corpus](corpus.md) from newly verified cases.

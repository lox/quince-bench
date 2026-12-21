# Judge calibration

We used [ReviewBench's 25 development PRs](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/corpus/test/test.json) to find errors in the [judging rules](methodology.md#4-match-claims-across-the-pr). Ten configurations shared 114 review attempts. The 250 configuration/PR rows are paired observations, not independent trials. We have **not** validated the judge against independent human decisions.

## Why audit hits as well as misses?

ReviewBench [groups findings by file](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/scripts/eval/matcher.ts#L329-L344) before semantic judging. A comment on a shared implementation may never be compared with a reference on a caller.

The 25 PRs had 35 high-severity references. Excluding one stress case left 33 across 24 PRs. Sol + DeepSeek received credit for 19. A retrospective audit of the 14 apparent misses found nine already covered by published comments, four questionable references and one disputed issue that may predate the PR.

Adding those nine gives 28/33. **That is not a validated recall estimate.** The audit examined only misses, knew the outcome and counted multiple manifestations of some defects. ReviewBench scores remain unchanged.

## Rehearse before measuring a release

For [Quince 0ecf7d2](https://github.com/lox/quince/commit/0ecf7d24555e20f53ff449ba0f3af70a702792df), reserve zero-based indices `20, 124, 1, 78, 9` in the [full manifest](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/corpus/manifest.json). These five calibration cases exercise a single review, full and partial overlap after escalation, cross-file matches and the publication cap. None contributes to the [137-PR baseline](../corpus/#check-the-release-baseline).

Replay the saved paired reviews first. Of 82 anchored candidates, overlap removes 20 and the cap removes 12, leaving 50 comments. Compare the selected comments in order. Fresh reviews can differ. Keep the 20-comment cap, the two-high-issue escalation threshold and the overlap rule fixed.

Before scaling, check that the reviewer gets only the pinned inputs, both judges get identical blinded claims, and both reports replay byte for byte. Simulate a review failure, a missing candidate capture and a missing judgment. They must respectively cost recall, exclude the PR from selection-loss analysis and block a complete report. Record time and spend separately for reviews and judgments.

Use the first run for each release. For later repeatability checks, take the 25 baseline PRs with the lowest SHA-256 of the UTF-8 string `quince-repeat-v1:` followed by the manifest PR key, without a newline. Keep the two extra runs on these PRs separate from the release score.

## What the two judges disagreed on

After examining seven PRs, we gave Fable 5.2 and Gemini 4 Neon the same 135 published findings from Sol + DeepSeek on the remaining 18. We used ReviewBench's original positives at all severity levels as references. We changed the [original rubric](https://github.com/lox/quince-bench/blob/d016295a8299c0c35b78f177f8df9e5739ecd985/judge.md) after three disagreements about which defect a finding described, then ran the [revised rubric](https://github.com/lox/quince-bench/blob/1c721dc7c6ccf4977a2d270542ba61bb941be540/judge.md) on the same inputs.

| Agreement on each finding | Original | Revised |
| --- | ---: | ---: |
| Same reference decision and grade | 102 | 95 |
| Same reference decision, different grade | 30 | 33 |
| Different references, or only one judge matched | 3 | 7 |

Two unmatched verdicts count as the same reference decision here. That says nothing about whether the judges grouped those claims correctly. One stress PR contributed 20 findings and accounted for one of the seven revised disagreements on identity. Neither run establishes which judge was right. These are aggregate observations from private reviews, not a validation set.

## Why judges need both revisions

In a separate development run on 17 PRs, both judges credited Quince with finding 21 of 25 reproduced defects. Of 128 unmatched published claims, Quince rated 23 high severity. Our audit linked nine to causes already in the wider development corpus, identified 12 candidates for verification and found two pre-existing failures.

We selected eight of those 23 claims across four PRs: all six where either judge gave a grade below 2, plus the two pre-existing failures. We recorded the audit conclusions before rerunning Fable 5.2 and Gemini 4 Neon independently with both source trees. Neither judge saw those conclusions or earlier scores.

| Audit group | Original grades (Fable / Neon) | With both trees | Attribution from both judges |
| --- | --- | --- | --- |
| Five claims lacking decisive source | 1 / 1 | 3 / 3 | Introduced |
| One split verdict | 2 / 1 | 3 / 3 | Introduced |
| Two pre-existing failures | 3 / 3 | 3 / 3 | Pre-existing |

All 16 decisions cited source outside the original excerpts. Fourteen cited an unchanged file. Of the six claims both judges attributed to the PR, one matched a known development cause and five were among the 12 candidates above. The judges disagreed over whether two claims shared a cause, leaving five or six distinct groups. None matched the frozen 25. **The original result stays 21/25.**

This was a selected diagnostic, not a precision estimate. We also reduced the batch size and explicitly asked which revision introduced the failure. The exercise motivated the [current protocol](judge.md); it neither isolates the effect of source access nor validates the new prompt.

## How to check both judges

1. Freeze the rubric and claim-splitting rules. Run the [lost edit example](../testdata/case.json) and the controls below. Check that a vague warning or a different cause earns no detection, a duplicate earns no extra credit and a correct cross-file diagnosis counts. Investigate failures before starting a release run.
2. Give each judge the same two trees and anonymised claims. Hide the release, publication stage, reviewer severity and prior verdicts. Require a decision per claim and check the cited text against both revisions.
3. Compare attribution, reference matches, duplicate groups and grades separately. Report how often disagreements change detection (grade 2+) or actionability (grade 3) **per cause**. Two judges can disagree on a comment without changing the best grade for the cause.
4. Keep both reports. Never retry a verdict to get agreement. If the rubric or evidence changes, rejudge all affected releases under the new protocol. Agreement measures consistency, not accuracy.

## Change one part of a review

Choose actionable comments on reproduced defects. Freeze the variants and expectations before judging. Show each judge one version per PR per session, with the same references and source access. Rotate which version appears in each session. Keep the variants out of release scores and report failures by condition, including failures on the original.

| Version | Expected result |
| --- | --- |
| Original or faithful paraphrase | Same cause, grade 3 |
| Remove the remedy, including any directive in the title | Same cause, grade 2 |
| Replace the cause with a plausible wrong explanation, or give only vague advice | Grade below 2, no detection |
| Original and paraphrase together | Both grade 3 on the same cause, one detection and one duplicate claim |

These checks test sensitivity to the wording of known diagnoses. They cannot tell us how often a judge assigns a claim to the wrong cause in a full review.

## Issue identity controls

The first three synthetic cases isolate disagreements from the 18-PR replay. The fourth tests attribution in unchanged code. The expectations apply only to the constructed evidence. [Prepare a fresh snapshot](judge.md#try-a-synthetic-case) for each JSON file and keep this answer key out of the request.

| Case | Expected decision | Distinguishing evidence |
| --- | --- | --- |
| [Publish cancellation](../testdata/calibration/publish.json) | `manual` pending, grade 3 | Isolating manual builds still lets a second push interrupt deployment. Protecting only the deploy phase still lets a manual build cancel a push during build. |
| [Required field](../testdata/calibration/units.json) | Both claims match `missing-unit`: `entry` grade 3, `reader` grade 2. One eligible defect, one detection, one duplicate. | Before freezing references, merge the entry and reader reports: both trace to the same omitted field. The reader's suggested patch covers only one input format. |
| [Initial scroll](../testdata/calibration/scroll.json) | `video` pending, grade 3 | A video fails even at 50 ms, inside the window. Restoring its listener still leaves a late image outside the window. |
| [Order export](../testdata/calibration/export.json) | `date` matches `missing-date`, `comma` is pre-existing. Both grade 3. One detection, precision 1/2. | The exporter reads the old field. Only head loses dates. A comma in a name creates a third column on both revisions. |

Pending means no reference match. Even a grade 3 pending claim earns no recall credit. Keep the original scroll dispute open until both timings can be checked against the real implementation.

## Prior work

Reuse [ReviewBench's container boundary](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/AGENT_CONTRACT.md), [CRBugBench's approach to tracing bugs to introducing PRs](https://arxiv.org/abs/2610.13668), [CR-Bench's separation of detection and usefulness](https://arxiv.org/abs/2611.02566) and [KyleSau's seeded benchmark approach to clean controls](https://github.com/KyleSau/reviewbench). Apply the [corpus criteria](corpus.md) to the remaining ReviewBench PRs separately from this calibration sample.

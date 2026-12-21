# Quince Bench methodology

**Does a new version of Quince explain more regressions well enough for the author to fix them?** We run each version on the same pull requests. Recall counts distinct defects. Precision counts every claim the author has to read, including duplicates and claims that match no known defect.

Quince maintains the benchmark. Two models judge the reviews independently, without human adjudication. We publish both scores and their disagreements. This measures changes on [public development cases](../corpus/). It does not rank products or estimate performance on unseen projects.

## What changed from ReviewBench

[ReviewBench](https://github.com/review-bench/ReviewBench) gives us real changes, stable snapshots and a set of findings to investigate. While developing Quince, we needed to distinguish three outcomes: the reviewer missed a bug, a filter dropped a useful comment, or the benchmark failed to match it. **Quince Bench scores are separate from ReviewBench scores.** The two use different units and denominators.

ReviewBench [compares findings within each file](https://review-bench.ai/methodology/#621-pair-generation). In our [synthetic example](../testdata/case.json), switching workspaces triggers a cancelled save. A comment on the switcher can diagnose the defect in the store. We ask whether fixing the shared save path prevents the loss through every caller. A failure that survives that fix needs its own evidence.

This distinction matters beyond the [initial audit of misses](calibration.md#why-audit-hits-as-well-as-misses). In the other 194 PRs, [49 of 92 proposed causes with multiple reports](../corpus/#which-labels-count) span files. Those are provisional groupings, not 49 missed detections.

We also wanted to account for everything the author reads. ReviewBench's [grounded precision](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/docs/METHODOLOGY.md#71-grounded-precision-and-recall) excludes unmatched findings. Its augmented metrics use a classifier to assess them. We count every published claim, report precision bounds while claims remain unresolved and keep the same recall denominator across releases.

## 1. Select the changes

Each [frozen pull request](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/corpus/manifest.json) has a **base** commit before the change and a **head** commit at review time.

| Step | PRs | What we kept |
| --- | ---: | --- |
| Start with the public corpus | 219 | We reserved 25 PRs to develop and check the judging rules. |
| Audit the rest | 194 | 2,055 upstream reports labelled true positives introduced by the change. |
| Group reports by cause | 147 | 751 reports support 604 proposed defects. We deferred, excluded or left the others unassessed. |
| Select the release baseline | 137 | 502 high-confidence causes outside the stress cases. Confidence describes evidence, not severity. |
| Break out the reproducible subset | 17 | 25 of those 502 causes have a passing base, a specific failure on head and a passing local repair. |

The 25 **regressions** in the last row are separate from the 25 **PRs** reserved at the start. AI agents saw the upstream labels during the audit. They checked proposed defects against source and ran targeted probes where possible. They left out-of-scope reports, including security and access-sensitive issues, unassessed.

Four PRs hit the 20-finding cap in an earlier Quince run. One was in calibration and three were in the audit. We report these stress cases separately because a reviewer's output determined the split. [Audit counts and exclusions](../corpus/#which-labels-count)

## 2. Establish what broke

A **reference** describes one defect: the triggering input, the change that causes the failure, its observable consequence and supporting evidence. Check the relevant callers and contracts. A later fix or an upstream label alone cannot establish that the PR broke anything.

For example, suppose an importer must reject a row with no unit. In the [synthetic measurement case](../testdata/calibration/units.json), the change makes validation conditional. Test the same unitless row each time:

| Revision | Observation | Result |
| --- | --- | --- |
| Base | Import rejected | Pass |
| Head | Import succeeds and the chart invents a unit | Fail |
| Head with unconditional validation | Import rejected | Pass |

Also check that a valid row still imports. This rules out a repair that simply rejects everything. A narrower probe or a source trace can support a claim without demonstrating this three-way result.

Apply the [evidence criteria](corpus.md) and [check the reference list](../corpus/#check-the-release-baseline) **before running the release**. Report results by evidence type so readers can see how the reproducible subset compares with source traces and narrower probes. The baseline has no clean controls, so its clean-PR false-alarm rate is unknown.

## 3. Run the reviewer without the answers

Give each reviewer the same isolated base, head, diff and frozen PR title and body. Keep reference labels, discussions, subsequent history, benchmark checks and repairs out of its workspace. Restrict network access to declared model endpoints. Bring your own review runner; the [replay tool](../corpus/#replay-a-regression) checks defects, not reviewers.

Save the **published** findings the author would see. No GitHub post is necessary. If possible, also save every **candidate** before filtering, with stable IDs through deduplication, ranking and publication limits. For Quince, capture starts after anchoring to changed lines. A loss before that point is invisible to this comparison.

## 4. Match claims across the PR

**Every judge gets read-only access to the same base and head trees as the reviewer.** A diff shows what changed. An unchanged caller can show why it matters. The [LLM judge](judge.md) can list, search and read files on either revision. It gets the frozen reference descriptions and anonymised claims, but no later commits, discussions, repair patches, hidden checks or prior verdicts. Use the same evidence and lookup budget for every submission. If either snapshot is missing, stop before judging.

Separate **attribution** from **quality**. Trace the same input on both revisions and cite each side. Did the PR introduce the failure, did it already happen on base, or is the evidence uncertain? In the [order export example](../testdata/calibration/export.json), a field rename makes an unchanged exporter drop the shipping date. The same exporter already mishandled names containing commas. Both comments can give excellent fixes. Only the lost date is a regression.

Split each comment into independent assertions, or **claims**, preserving its wording and location. One claim can match at most one cause. Ask what would still fail after correcting each alleged defect in isolation:

- In the [lost edit example](../testdata/case.json), callers share a store that cancels a pending write. A comment on any caller can identify that cause. Repeating it adds no credit.
- In the [scroll example](../testdata/calibration/scroll.json), restoring the video listener still leaves a late image outside the time limit. A comment explaining both failures makes two claims. Mentioning only the video earns no image credit.

Grade each claim on its own evidence. A correct diagnosis with an incomplete fix still identifies the defect. Never assemble a better answer from separate comments or fill gaps from the reference.

| Grade | Standard | Example for the lost edit |
| ---: | --- | --- |
| 0 | Wrong or irrelevant | The storage quota is too small. |
| 1 | Concern without a demonstrated failure | Check persistence when switching workspaces. |
| 2 | Correct cause and consequence | Switching workspaces cancels the pending write, losing edits. |
| 3 | Also gives the trigger and a safe remedy | Switch before the debounce fires and cleanup cancels the only write. Flush edits under the old workspace ID before switching. |

Give Claude Fable 5.2 and Gemini 4 Neon identical claims. Hide the Quince version, ranking, publication stage, reviewer severity and the other judge's verdict. The [rubric](../judge.md) requires a quote from the claim, supporting evidence, the base/head comparison and a reason. The CLI verifies the quotations, not the conclusions. [Check both judges](calibration.md#how-to-check-both-judges) and score their decisions separately. Never choose the more favourable grade or count the same review twice.

## 5. Count detections and noise

Only claims about **introduced** failures can match a reference or earn verified new-defect credit. The [offline scorer](../score.go) takes the best single published grade per defect. Pool counts across PRs before dividing: a PR with three defects contributes three opportunities for detection. Report numerators and denominators. A zero denominator means **unknown**.

| Measure | Numerator | Denominator |
| --- | --- | --- |
| Detection recall | Reference defects graded 2 or 3 | Frozen reference defects |
| Actionable recall | Reference defects graded 3 | Frozen reference defects |
| Claim precision | Distinct reference or verified new defects graded 2 or 3 | All published claims |
| Duplicate claim rate | Published claims beyond the first per issue | All published claims |
| Redundant comment rate | Later comments that add no issue and improve no grade | All published comments |
| Clean false-alarm rate | Eligible clean PRs with any unsupported or pre-existing claim published | Completed clean PRs after exclusions |

Lead with **published actionable recall**. Report both recall measures overall and separately for high or critical **reference** severity. A failed review contributes its references and no published detections. It cannot count as a clean success. A missing judge decision makes the report incomplete. Never count it as a reviewer miss.

To measure selection loss, compare candidates with published findings **only on PRs with complete capture**. Missing candidates mean unknown coverage. A detection that drops from grade 3 to 2 loses actionability but still counts as detected. [Worked report and JSON format](scoring.md)

**Count whole comments separately.** For each judge and PR, walk comments in publication order. Compare the best grade for each issue in a comment with its best grade in earlier comments. Count the comment as redundant only if every issue appeared earlier and none improved. Two examples in one comment can repeat a claim without repeating a comment. A later comment that supplies the missing fix also earns its place. [Check the grouping](scoring.md#count-whole-comments) before interpreting redundancy as noise.

## 6. Investigate unexpected findings

Pool unmatched claims across versions by cause, hiding which release found them. Check the trigger on both revisions against the [same evidence criteria](corpus.md#verify-what-changed). Agreement between judges alone cannot verify a new defect. Keep uncertain attribution and unverified causes pending. Apply any new evidence to both releases.

Track reproduced discoveries in a separate register. Save the claim IDs, underlying cause and base, head and repair observations. For each release, report which of those causes still get a diagnosis and which still get a safe remedy. Identify the release that supplied each discovery: finding it in that release's own comments is retrospective.

Every published claim stays in the precision denominator. The lower bound gives pending issues no credit. The upper bound adds one per pending issue with a published grade of 2 or 3. A verified new defect counts towards both bounds at the same grade threshold. Unsupported or pre-existing claims earn no credit, even at grade 3.

Set aside a control with a pending issue. If a new defect is confirmed, remove that control from the clean comparison for everyone. **Never change recall for one reviewer.** Add new references only in a new corpus version and rescore every saved submission.

## 7. Interpret and reproduce a result

Before publishing, reconcile each judge's PRs and references against the frozen manifest, including failures. [Replay the scores](scoring.md#replay-a-batch) from saved decisions. Publish aggregate counts, versions, exclusions, completion, claims per PR, duplicates, median and p95 time including retries, and reviewer cost separately from judging cost. Keep [per-PR evidence private](results.md).

For each judge, count which causes gained or lost actionable advice. Estimate a 95% interval for the paired change in actionable recall by resampling whole repositories, keeping both releases together. Separately report variation across repeat runs on a subset chosen in advance. Use the first run for each release, never the best. If judges disagree on direction, either interval includes zero or the change is within run variation, report it as inconclusive.

When references, claim splitting, rubric or judges change, version the benchmark and evaluate both releases under the same rules. Reuse saved review text when inputs are unchanged. Rerun reviews for new or changed inputs. Keep older excerpt-only runs separate.

These public changes may appear in training data. The original reports influence which bugs we look for, and repeatable checks favour failures with a comparable baseline. A reviewer can find real bugs we missed. Two judges can agree and both be wrong. Results on this subset cannot establish performance on unseen projects or predict whether authors will accept a fix.

To dispute a result, [open an issue](https://github.com/lox/quince-bench/issues/new) with the corpus revision and metric. Arrange a private review of case-specific evidence. Keep answers and review text out of public issues.

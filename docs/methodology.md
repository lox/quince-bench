# Quince Bench methodology

We measure whether an AI reviewer explains a regression well enough for a pull request author to fix it. **Recall counts distinct defects. Precision counts every claim the author has to read**, including duplicates and claims that match no known defect.

The [public PRs](../corpus/) are development data. Anyone can score saved decisions. Reproducing specific regressions requires [access to the encrypted evidence](results.md). We have no independently approved reference set, clean controls or validated reviewer rankings yet.

## What changed from ReviewBench

[ReviewBench](https://github.com/review-bench/ReviewBench) gives us real changes, stable snapshots and a set of findings to investigate. While developing Quince, we needed to distinguish three outcomes: the reviewer missed a bug, a filter dropped a useful comment, or the benchmark failed to match it. **Quince Bench scores are separate from ReviewBench scores.** The two use different units and denominators.

ReviewBench [compares findings within each file](https://review-bench.ai/methodology/#621-pair-generation). In our [synthetic example](../testdata/case.json), switching workspaces triggers a cancelled save. A comment on the switcher can diagnose the defect in the store. We ask whether fixing the shared save path prevents the loss through every caller. A failure that survives that fix needs its own evidence.

This distinction matters beyond the [initial audit of misses](calibration.md#why-audit-hits-as-well-as-misses). In the other 194 PRs, [49 of 92 proposed causes with multiple reports](../corpus/#which-labels-count) span files. Those are provisional groupings, not 49 missed detections.

We also wanted to account for everything the author reads. ReviewBench's [grounded precision](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/docs/METHODOLOGY.md#71-grounded-precision-and-recall) excludes unmatched findings. Its augmented metrics use a classifier to assess them. We count every published claim, report precision bounds while new claims await human review and keep the same recall denominator for every reviewer.

## 1. Select the changes

Each [frozen pull request](https://github.com/review-bench/ReviewBench/blob/4055596a2bfa9e933a086e5311116f8b1c2b118a/corpus/manifest.json) has a **base** commit before the change and a **head** commit at review time.

| Step | PRs | What we kept |
| --- | ---: | --- |
| Start with the public corpus | 219 | We reserved 25 PRs to develop and check the judging rules. |
| Audit the rest | 194 | 2,055 upstream reports labelled true positives introduced by the change. |
| Group reports by cause | 147 | 751 reports support 604 proposed defects. We deferred, excluded or left the others unassessed. |
| Select development cases | 137 | 502 high-confidence causes outside the stress cases. Confidence describes evidence, not severity. |
| Select cases with repeatable checks | 17 | 25 of those 502 causes have a passing base, a specific failure on head and a passing local repair. |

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

To admit a reference, two human curators independently assess the cause, evidence, severity and repair **before seeing reviewer output**. Resolve differences, clear rights and freeze the reference list. Withhold disputed cases. A **clean control** needs targeted checks and two independent reviews finding no introduced defect in scope. An empty list of upstream reports is insufficient. [Corpus acceptance criteria](corpus.md)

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

The [rubric](../judge.md) requires a quote from the claim, supporting evidence, the base/head comparison and a reason. Hide reviewer identity, ranking, publication stage and severity. The CLI verifies that the quotes exist in the named sources. Humans decide whether they support the conclusion and resolve disputes over attribution, matching and duplicates. [Why we changed the evidence judges see](calibration.md#why-judges-need-both-revisions)

## 5. Count detections and noise

Only claims about **introduced** failures can match a reference or earn verified new-defect credit. The [offline scorer](../score.go) takes the best single published grade per defect. Pool counts across PRs before dividing: a PR with three defects contributes three opportunities for detection. Report numerators and denominators. A zero denominator means **unknown**.

| Measure | Numerator | Denominator |
| --- | --- | --- |
| Detection recall | Reference defects graded 2 or 3 | Frozen reference defects |
| Actionable recall | Reference defects graded 3 | Frozen reference defects |
| Claim precision | Distinct reference or verified new defects graded 2 or 3 | All published claims |
| Duplicate rate | Published claims beyond the first per issue | All published claims |
| Clean false-alarm rate | Eligible clean PRs with any unsupported or pre-existing claim published | Completed clean PRs after exclusions |

Report recall overall and separately for high or critical **reference** severity. A failed review contributes its references and no published detections. It cannot count as a clean success. Report completion, cost and elapsed time including retries separately.

To measure selection loss, compare candidates with published findings **only on PRs with complete capture**. Missing candidates mean unknown coverage. A detection that drops from grade 3 to 2 loses actionability but still counts as detected. [Worked report and JSON format](scoring.md)

## 6. Investigate unexpected findings

Pool unmatched claims across reviewers by cause, remove identities and have humans check the evidence. Leave uncertain attribution and unverified new causes pending. Every published claim stays in the precision denominator. The lower bound gives pending issues no credit. The upper bound adds one per pending issue with a published grade of 2 or 3. Once humans verify an introduced defect, it counts towards both bounds at the same grade threshold. Unsupported or pre-existing claims earn no credit, even at grade 3.

Set aside a control with a pending issue. If a new defect is confirmed, remove that control from the clean comparison for everyone. **Never change recall for one reviewer.** Add new references only in a new corpus version and rescore every saved submission.

## 7. Interpret and reproduce a result

Record the corpus and code revisions, reviewer and judge models, prompts, evidence access, budgets, retries and environment. Preserve inputs, raw outputs, selection decisions, human rulings and per-PR results subject to [sharing permissions](corpus.md#clear-rights-per-case). Replay saved decisions to reproduce totals. Fresh model calls can differ. Compare configurations on the same PRs. Report older excerpt-only runs separately. Never replace selected verdicts in a frozen run with a more informed second pass.

These public changes may appear in training data. The original reports influence which bugs we look for, and repeatable checks favour failures with a comparable baseline. A reviewer can find real bugs we missed. Two judges can agree and both be wrong. Results on this subset cannot establish performance on unseen projects or predict whether authors will accept a fix.

To dispute a result, [open an issue](https://github.com/lox/quince-bench/issues/new) with the corpus revision and metric. Arrange a private review of case-specific evidence. Keep answers and review text out of public issues.

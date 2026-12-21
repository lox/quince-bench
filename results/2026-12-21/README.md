# Quince Bench · 21 December 2026

Quince suggested actionable fixes for **36 of 40 known high-severity bugs** according to each judge. They agreed on 35 of them. Across all severities, Claude Fable 5.2 credited 315 of 502 bugs (62.7%) and Gemini 4 Neon credited 311 (62.0%).

This is our first release baseline. We maintain the benchmark to track Quince on the same public changes over time. These numbers use our [methodology](../../docs/methodology.md), not ReviewBench’s scoring or leaderboard.

[Aggregate data (JSON)](summary.json) · [Quince 0ecf7d2](https://github.com/lox/quince/tree/0ecf7d24555e20f53ff449ba0f3af70a702792df) · [Quince Bench 14427b7](https://github.com/lox/quince-bench/tree/14427b75d7a0475c82ce23c804ebe49e336a9075) · [Frozen reference set](../../corpus/#check-the-release-baseline)

## A second reviewer added 21–23 actionable fixes

GPT-6.2 Sol (medium effort) reviewed each change. When it flagged at least two high or critical issues on changed lines, DeepSeek V4.1 Flash (high effort) reviewed the change independently. That happened on 43 PRs. Replaying the same Sol reviews without DeepSeek reduced the comment count from 963 to 807. No Sol comment was displaced.

| Reviewers | Judge | Actionable | Detected | High: actionable | High: detected |
| --- | --- | ---: | ---: | ---: | ---: |
| Sol + DeepSeek | Fable | 315/502 | 320/502 | 36/40 | 37/40 |
| Sol + DeepSeek | Neon | 311/502 | 315/502 | 36/40 | 36/40 |
| Sol replay | Fable | 292/502 | 297/502 | 35/40 | 36/40 |
| Sol replay | Neon | 290/502 | 293/502 | 35/40 | 35/40 |

We counted each known cause once across files, using the best single comment an author would see after filtering. Detection requires a correct cause and consequence. Actionable advice also identifies the trigger and gives a safe remedy. We did not post to GitHub. The judges graded the same 1,334 anonymised claims against both revisions, without seeing reviewer identity, severity, publication status or each other’s decisions. No human adjudicated the scores.

Both judges credited 308 actionable fixes. Fable alone credited seven and Neon alone three. With DeepSeek, actionable recall rose 4.6 percentage points for Fable and 4.2 for Neon. The paired 95% bootstrap intervals were +2.5 to +7.0 and +2.2 to +6.5 points respectively. We resampled 123 repositories with replacement 20,000 times, keeping each repository’s PRs and both configurations together. The `ci` values in the JSON are the separate recall intervals in percent. These intervals reflect the mix of repositories, not variation between model runs.

## What the review missed

Quince completed 136 of 137 reviews. One setup failure counted as 13 misses. On the 489 causes with complete reviews, filtering reduced actionable fixes from 325 to 315 for Fable and 321 to 311 for Neon. Of 1,166 comments anchored to changed lines, overlap removed 182 and the 20-comment cap removed 21.

| Evidence for the reference | Actionable · Fable | Actionable · Neon |
| --- | ---: | ---: |
| Source trace | 171/287 | 167/287 |
| Targeted probe | 127/190 | 127/190 |
| Passed on base, failed on head, passed after repair | 17/25 | 17/25 |

Of 1,102 claims in the final comments, Fable counted 75 duplicates and Neon counted 62. They identified 40 and 41 whole comments respectively that added no issue or better advice. Findings outside the frozen references earned no recall credit.

Before the separate blocking audit, Fable left 707 published claims unresolved and Neon left 727. Counting only distinct known diagnoses gives 320/1,102 and 315/1,102. Crediting every distinct pending diagnosis graded 2 or 3 raises those counts to 910 and 939. These are [precision bounds](../../docs/scoring.md), not estimates of how often Quince is right.

## A real bug did not always justify a failed check

A separate audit examined all 188 claims in 166 high or critical comments. One GPT-6.3 Astra assessor per PR checked both revisions without the original labels or grades. We revisited six cases after unblinding, including five dependency questions. We counted distinct diagnoses once per PR and kept duplicates and unresolved claims in the denominator.

| Blocking audit | Result |
| --- | ---: |
| Distinct correct diagnoses per claim | 167/188 (88.8%) |
| Distinct reasons to block per claim | 113/188 (60.1%) |
| Failed checks with at least one reason to block | 55/67 (82.1%) |
| Same check, retaining reference severity where available | 51/67 (76.1%) |

The audit counted 113 blockers, 54 advisory defects, 11 repeats, four unsupported claims, three pre-existing issues and three unknowns. Ten PRs warranted advice only and two remained uncertain. Conversely, each original judge credited actionable **blocking** comments for only 25 of the 40 known high-severity bugs. Both found the same 11 with actionable advice only as warnings.

We did not audit the other 914 advisory claims. Overall precision remains unknown. This run included no clean PRs, so we cannot estimate how often Quince blocks one. These public cases may already be in model training data.

## How to interpret the run

We used static functional and maintainability reviews in Amp threads, excluding security and access-sensitive issues. The checkout was read-only and offline. The outer agent followed instructions rather than an enforced network boundary. Production deadlines did not apply. Eleven second reviews exceeded seven minutes including setup. Discarding those reviews in a replay gives 307/502 and 303/502 actionable fixes, still 36/40 high for each judge. That replay cannot predict production timeouts.

Summing reviewer thread durations per PR, including setup and retries, gives a median of 2m 09s and a 95th percentile of 12m 09s (nearest rank). Amp recorded $5.55 for reviewers, $4.49 for Fable and $68.18 for Neon. These totals exclude subscriptions, infrastructure, rehearsal and coordination. Neither timing nor cost is a production estimate.

To [request private evidence](../../README.md#how-to-request-results), cite this run and the metric. With the saved decisions, run `mise run score < run/release-fable.json` and repeat for `release-neon.json` at the pinned benchmark revision. Compare each output with its corresponding `-report.json` file. Both reports replayed byte for byte. The aggregate JSON alone cannot reproduce individual judgments.

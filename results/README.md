# Quince Bench experiment log

We compare changes against the [21 December 2026 release baseline](2026-12-21/) without changing its scores. [Request private evidence](../README.md#how-to-request-results) by date and experiment name.

Claude Fable 5.2 and Gemini 4 Neon independently count bugs for which a published comment explains the cause, consequence, trigger and a safe fix. We ran each configuration once. The [paired 95% intervals](../docs/methodology.md#7-interpret-and-reproduce-a-result) reflect the mix of projects across 20,000 resamples of whole repositories. They cannot estimate variation between model runs.

## 27 December 2026 · Replay: keep the more severe comment when reviews overlap

**Two more high-severity bugs now block the PR.** When both reviewers commented on the same lines, Quince always kept the first reviewer’s version. DeepSeek had rated both bugs high, but Quince published only Sol’s medium-rated comments. [Quince e9602fa](https://github.com/lox/quince/commit/e9602fab4814e38d37a8235c892f7ccd9e21efb3) also keeps an overlapping second comment if it is more severe than every first-review comment it overlaps.

| Sol + DeepSeek | Fable fixes | Neon fixes | High fixes, each | High bugs in blocking comments, each | Comments | Failed checks |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Before | 316/502 | 312/502 | 36/40 | 25/40 | 966 | 67 |
| After | 316/502 | 312/502 | 36/40 | 27/40 | 977 | 67 |

The new rule publishes 13 more blocking comments across 11 PRs. Eleven repeat a problem Sol had already raised at a lower severity, and two describe a different one. **We have not audited whether all 13 deserve to block.** Two medium comments lost their place under the 20-comment cap. Both judges had accepted them as actionable, but neither matches one of the 502 known bugs. No check outcome could change, because DeepSeek runs only after Sol finds two high or critical issues.

We found the flaw while examining the 11 high-severity bugs that Quince published only as warnings, so the gain comes from the same PRs that prompted the fix. For the other nine, every reviewer that reported the bug rated it medium. The PRs behind ten of the 11 already failed for another reason that our audit considered worth blocking.

We replayed the saved GPT-6.2 Sol and DeepSeek V4.1 Flash reviews from 136 completed PRs through the old and new Go code, both with the 23 December anchoring fix. We reused both judges’ saved grades and ran no models. The 13 misses on the failed setup still count.

## 27 December 2026 · Impact list replay: find affected files with code search

**Don't build it.** We wanted Quince to list the unchanged files a PR might affect, so reviewers would check code they otherwise miss. On saved PRs, the list was no better than picking the nearest files by directory.

The generator used only the diff and head snapshot, with no model. It ranked unchanged files by the rare names they share with the change. It ranked first any file that mentions at least half of a new file’s siblings but not the new file. We fixed the rules, the ten-file limit and the pass mark before scoring 136 completed PRs. The pass mark was at least half of the primary bugs, and at least 1.5 times the hits of the nearest-files list.

| Bugs citing unchanged files | Bugs | Impact list, top 10 | Nearest files, top 10 |
| --- | ---: | ---: | ---: |
| **Primary:** reviewers never saw a cited passage | 17 | 2 | 2 |
| All | 152 | 67 | 21 |

Both rows exclude the three PRs that inspired the idea. A hit means the list names at least one cited file; in the primary row, it must be one whose cited passage no reviewer saw. The list mostly recovered files the reviewers had already found. The sibling rule found the unregistered test entry point that inspired it, but none of the 17 primary bugs. It produced 135 leads across 58 PRs.

A median of seven of the ten files per PR never appeared by name in the reviewers' saved records, so checking the list would add work. The primary set is small, and each bug's evidence may not cite every useful file. This tested only whether search finds the files, not whether a reviewer would then find the bug.

## 26 December 2026 · Quince Bench 25: ten models as the only reviewer

**No model found clearly more bugs than GPT-6.2 Sol.** GPT-6.3 Astra and Gemini 4 Neon scored about the same at roughly three and four times the cost. The other seven found fewer.

| Reviewer | Effort | Fixes /84 | High /10 | Change from Sol, 95% interval | Comments | Weak claims | Cost/PR |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Gemini 4 Neon | high | 60–62 | 9 | −5.6 to +10.3 | 197 | 18–21% | $1.78 |
| GPT-6.3 Astra | medium | 60 | 8 | −9.7 to +8.7 | 153 | 2–7% | $1.11 |
| GPT-6.2 Sol | medium | 59 | 9 | baseline | 157 | 1–5% | $0.40 |
| Claude Opus 5.6 | medium | 49–51 | 9 | −18.2 to −1.9 | 170 | 5–9% | $1.03 |
| Gemini 4 Hydrogen | high | 47 | 8 | −21.0 to −7.1 | 126 | 11–19% | $0.84 |
| Claude Sonnet 5.6 | high | 46 | 9 | −21.6 to −9.1 | 125 | 4–5% | $0.52 |
| DeepSeek V4.1 Flash | high | 46 | 8 | −26.7 to −4.4 | 140 | 21–23% | $0.11 |
| Claude Opus 5.5 | medium | 33 | 9 | −40.4 to −21.5 | 80 | 11–19% | $0.76 |
| GLM 5.3 Flash | high | 19–21 | 4 | −59.5 to −33.7 | 82 | 20–31% | $0.08 |
| Grok 4.7 | high | 7–9 | 2–3 | −72.6 to −50.0 | 50 | 46–47% | $1.68 |

Ranges in the score columns show the two judges. Intervals are percentage points of actionable recall and span both judges. Weak claims are those a judge graded 0 or 1: wrong, irrelevant or without a demonstrated failure. Every model missed the same high-severity bug. The ten reviewers together covered 76 of 84.

**These scores are not comparable with the 137-PR table.** We took 25 PRs from 25 different owners in a fixed hash order, choosing eight with high-severity bugs. They contain 84 known bugs: ten high, 40 medium and 34 low. We ran seven models once each on the same prompt and snapshots, and reused saved Sol, Sonnet and DeepSeek reviews and grades. Effort settings are each model’s default, so they differ. The Opus threads did not record theirs. The sample is too small to separate models a few fixes apart.

Fable and Neon each graded all 1,070 new claims blind. They agreed on the matching bug for 1,055, and on whether the claim was fully actionable for 896. Neon also judged its own reviews: it credited them with 62 fixes and Fable with 60.

Neon judged the new claims through Antigravity; the reused grades came from its earlier route. In a five-PR pilot, that route matched 44 of 44 earlier grades and 43 of 44 bug matches. We rejected four of its first 12 ballots: two had inexact quotes, one cited the wrong file and one contained an extra entry. We then added a tool that lets the judge check citations and format before answering, and reran those four in full. It never assesses verdicts. The eight ballots accepted before the change stand. Across the 40 later ballots, one claim’s verdict changed between drafts.

Costs apply December 2026 API list prices to recorded tokens, except DeepSeek, which uses recorded Amp charges. They exclude judging. A SQL recount from the raw judge answers matched every count for the seven new models.

## 23 December 2026 · Replay: anchor comments that start one line early

**Sol + DeepSeek recovered one actionable fix.** Both reviewers had diagnosed the same medium-severity bug, but Quince discarded both comments because their ranges started one line before the change. [Quince d79e996](https://github.com/lox/quince/commit/d79e9968238775b45a21ee115249f6ce6bdc56a6) trims that line only if the next line changed and falls inside the reported range. One comment survived overlap filtering. The default pair gained 0.20 percentage points of actionable recall (paired 95% interval 0.00 to 0.67). High-severity coverage and pass/fail decisions stayed the same in every row.

| Reviewers | Fable fixes | Neon fixes | Change per judge | High fixes, each | Comments | Justified / failed checks |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Sol + DeepSeek | 316/502 | 312/502 | +1 | 36/40 | 966 | 55/67 |
| Sol + Sonnet | 303/502 | 301/502 | 0 | 36/40 | 971 | 56/67 |
| Sol alone | 293/502 | 291/502 | +1 | 35/40 | 809 | 55/67 |
| Sonnet + DeepSeek | 278/502 | 276/502 | +1 | 36/40 | 861 | 50/63 |
| Sonnet alone | 261/502 | 261/502 | 0 | 36/40 | 740 | 49/63 |

Sol + Sonnet gained the same fix but lost a different one at the 20-comment cap. For the default pair, Quince kept all 963 original comments and added three. GPT-6.3 Astra assessed the two new blocking claims across all configurations: one warranted advice and one fell outside the audit scope. The latter stayed in the default pair’s denominator. Distinct reasons to block went from 113/188 to 113/189 claims. Overall precision remains unknown.

We replayed the saved GPT-6.2 Sol, DeepSeek V4.1 Flash and Claude Sonnet 5.6 reviews from the release and Experiments 1, 4 and 5. The original escalation rule still triggered on 43 PRs for Sol and 42 for Sonnet. Fable and Neon independently judged just the five recovered comments on four PRs, blind, with both source revisions. We kept prior grades, including for displaced comments, and counted the 13 misses on the failed setup. The [aggregate JSON](2026-12-23/summary.json) gives detection, recall and intervals. `reviewedAt` identifies the original reviewer code and `quince` identifies the replay. Times and costs come from the original reviews.

## 23 December 2026 · Experiment 5: Claude Sonnet 5.6 as second reviewer

**Keep DeepSeek V4.1 Flash as the second reviewer.** On the same 43 escalations, Sonnet added 11 actionable fixes beyond GPT-6.2 Sol alone. DeepSeek added 23 for Fable and 21 for Neon. Eight of Sonnet’s 11 were also in DeepSeek’s reviews. Each judge credited both pairings with the same 36 high-severity fixes.

Sol (medium effort) triggered a second review when it flagged at least two high or critical issues on changed lines. We compared DeepSeek and Sonnet at high effort using saved reviews from the release and Experiments 1 and 4. We reran Quince’s publication rules and reused both judges’ blinded decisions and the GPT-6.3 Astra blocking assessments. The replay required no new inference. One failed setup still counts as 13 misses across 137 PRs.

| Second reviewer after Sol | Fable fixes | Neon fixes | High fixes, each | High fixes in blockers, each | Comments | Justified / failed checks |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| None | 292/502 | 290/502 | 35/40 | 25/40 | 807 | 55/67 |
| DeepSeek, 43 PRs (release) | 315/502 | 311/502 | 36/40 | 25/40 | 963 | 55/67 |
| Sonnet, 43 PRs | 303/502 | 301/502 | 36/40 | 25/40 | 969 | 56/67 |
| DeepSeek, all 136 completed PRs | 328/502 | 325/502 | 36/40 | 25/40 | 1,120 | 55/71 |
| Sonnet, all 136 completed PRs | 319/502 | 318/502 | 36/40 | 26/40 | 1,099 | 57/75 |

Replacing DeepSeek on the 43 PRs gained three fixes and lost 15 for Fable (−2.39 percentage points, 95% interval −4.26 to −0.63). Neon gained the same three and lost 13 (−1.99 points, −3.69 to −0.40). Counting diagnoses without requiring a fix, Fable went from 320 to 309 and Neon from 315 to 304. High-severity detections held at 37 and 36 respectively.

**Why only three new fixes?** The 35 gains both judges credited in Experiment 4 came from Sonnet *plus DeepSeek*. Sol did not request a second review on the PRs containing 21 of them. Of the remaining 14, DeepSeek alone supplied one. Quince filtered out ten of Sonnet’s 13 fixes: seven because their lines overlapped Sol’s, two at the 20-comment cap and one with separate comments lost to both rules. Only three made the final list.

On the 489 bugs with captured reviews, actionable coverage before filtering fell from 325 to 318 for Fable and 321 to 316 for Neon. Both judges counted 37 high-severity fixes before filtering with Sonnet. Overlap hid one for each judge, on different bugs.

At the current threshold, both pairings failed the same 67 PRs. Sonnet supplied a valid reason to block one PR that previously warranted only advice. Nine failures still warranted advice only and two remained unresolved. We did not measure overall precision.

- At equal comment counts per PR (930 each), Sonnet trailed by seven fixes for Fable and five for Neon. Both intervals included zero.
- Falling back to Sol after seven minutes dropped 11 DeepSeek reviews and no Sonnet reviews. The gap narrowed to four and two fixes. Both intervals included zero. Summing reviewer times including setup, the median stayed at 2m 09s and the 95th percentile fell from 12m 09s to 7m 33s. These timings cannot predict production timeouts.
- Running Sonnet on all 136 completed PRs instead of 43 added 130 comments. One more high-severity fix appeared in a blocking comment, but total high-severity coverage stayed at 36. Of eight newly failed checks, one warranted blocking, three warranted advice and four remained unresolved.

## 23 December 2026 · Experiment 4: Claude Sonnet 5.6 as primary reviewer

**Keep GPT-6.2 Sol as primary.** Switching to Sonnet cut 104 comments. Fable counted 38 fewer actionable fixes and Neon counted 36 fewer. Both configurations covered 36 of 40 high-severity bugs per judge.

We gave Sonnet the same prompt and snapshots as Sol on 136 PRs. One setup failure still counts as 13 misses. We compared Sonnet at its default high effort with Sol at medium, so the reasoning budgets differ. Both judges independently graded all 849 new claims blind. We reused the saved Sol and DeepSeek V4.1 Flash reviews and grades.

Quince calls DeepSeek when the primary flags at least two high or critical issues on changed lines. Sonnet triggered 42 second reviews and Sol triggered 43, with 31 PRs in common. We kept the overlap rule and 20-comment cap unchanged.

| Reviewers | Fable fixes | Neon fixes | High fixes, each | High fixes in blockers, each | Comments | Justified / failed checks |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Sol + DeepSeek (release) | 315/502 | 311/502 | 36/40 | 25/40 | 963 | 55/67 |
| Sonnet + DeepSeek | 277/502 | 275/502 | 36/40 | 27/40 | 859 | 50/63 |
| Sol alone | 292/502 | 290/502 | 35/40 | 25/40 | 807 | 55/67 |
| Sonnet alone | 261/502 | 261/502 | 36/40 | 27/40 | 739 | 49/63 |

With the usual second-review rule, Fable counted 38 gains and 76 losses, a change of −7.57 percentage points in actionable recall (95% interval −11.95 to −3.34). Neon counted 37 gains and 73 losses, a change of −7.17 points (−11.57 to −2.94). The judges agreed on 35 gains and 71 losses. Counting diagnoses even without a safe fix, Fable went from 320 to 286 and Neon from 315 to 282. High-severity detections held at 37 for Fable and rose from 36 to 37 for Neon.

**The gap was already present before filtering.** On the 489 bugs with captured reviews, Sol plus DeepSeek had 325 actionable fixes for Fable and 321 for Neon. Sonnet plus DeepSeek had 287 and 284. Both judges credited Sonnet plus DeepSeek with 37 high-severity fixes before publication. Quince hid one of those fixes because DeepSeek’s comment overlapped Sonnet’s on the same lines. Both judges said the surviving comment diagnosed the bug without giving an actionable fix.

**Sonnet blocked fewer PRs for a valid reason.** Each judge credited five new high-severity fixes in blocking comments and lost three, with both intervals spanning zero. But of the 55 PRs the release justifiably blocked, Sonnet passed nine and blocked three without a confirmed reason. Seven other PRs gained a confirmed reason to block. Of Sonnet’s 63 failures, seven warranted only advice and six remained unresolved.

GPT-6.3 Astra checked 173 new blocking claims against both revisions and agreed with the earlier block or no-block decision on 45 of 52 masked repeats. We kept the original decisions on repeats. The published comments contained 1,102 claims with Sol and 980 with Sonnet. We did not measure overall precision.

- To compare **equal comment counts per PR**, we trimmed each longer list to match the shorter one in publication order (784 comments per configuration). The difference was inconclusive: Fable went from 274 to 265 fixes (−1.79 points, −5.52 to +1.88) and Neon from 271 to 263 (−1.59 points, −5.22 to +1.99).
- Falling back to the primary when a second review exceeded seven minutes dropped 11 second reviews for Sol and seven for Sonnet. Fable went from 307 to 275 fixes and Neon from 303 to 273.

Summing reviewer times per PR including setup, the median rose from 2m 09s to 2m 50s and the 95th percentile fell from 12m 09s to 11m 57s. Sonnet used subscription quota. Replaying DeepSeek incurred no new charge. Amp charged $95.32 for Neon judging. Fable used subscription quota for 547 decisions. The remaining 302 cost an estimated $84.94 at Anthropic list prices. These are experiment costs and timings, not production estimates.

## 22 December 2026 · Experiment 3b: verify with Claude Opus 5.6

**Keep the release behaviour.** Opus cut 86 comments and raised the share of justified failures from 82% to 88%. It also let 18 PRs through that warranted blocking. All three PRs it newly blocked warranted advice only.

We replaced GPT-6.1 Terra with Opus as the verifier in Experiment 3. Both saw the same 36 blinded batches: 1,158 candidates and both revisions of 136 PRs. We kept eight candidates outside the trial unchanged. We reused the Sol and DeepSeek reviews, Quince’s publication rules and both judges’ saved grades on 1,334 claims. The one failed setup still counts as 13 misses.

| Configuration | Fable fixes | Neon fixes | High fixes (Fable, Neon) | High fixes in blockers (Fable, Neon) | Comments | Justified / failed checks |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Release | 315/502 | 311/502 | 36/40, 36/40 | 25/40, 25/40 | 963 | 55/67 |
| Terra | 309/502 | 305/502 | 35/40, 35/40 | 21/40, 20/40 | 911 | 49/62 |
| Opus 5.6 | 307/502 | 304/502 | 36/40, 36/40 | 17/40, 16/40 | 877 | 37/42 |
| Opus, severity only | 315/502 | 311/502 | 36/40, 36/40 | 17/40, 16/40 | 963 | 37/42 |
| Opus, demotions only | 315/502 | 311/502 | 36/40, 36/40 | 16/40, 15/40 | 963 | 36/38 |
| Opus, no duplicate removal | 312/502 | 308/502 | 36/40, 36/40 | 17/40, 16/40 | 923 | 37/42 |
| Opus, rejections only | 312/502 | 308/502 | 36/40, 36/40 | 25/40, 25/40 | 921 | 55/67 |

**Severity changes alone explain the lost blocks.** Each judge still credited the same 36 high-severity fixes as in the release. Opus moved nine of Fable’s and ten of Neon’s from blocking to advisory, and promoted one for each. Of 55 previously justified failures, 36 kept a valid reason to block, 18 passed and one still failed for the wrong reason. One previously unjustified failure gained a valid reason. Of the 42 failures with Opus, four warranted advice only and one remained uncertain.

**Duplicate removal cost five to six fixes.** Opus rejected 47 candidates and we removed 206 more as duplicates before publication. Comments that added no new issue or better advice fell from 40 to five for Fable and 41 to four for Neon. Both judges credited one new medium-severity fix. Fable lost nine fixes and Neon lost eight. Keeping duplicates restored six and five respectively. In some cases the surviving comment discussed multiple problems, but the original judges credited only one. We kept those grades unchanged.

Applying only outright rejections to the release list removed 42 comments and cost three fixes per judge. A separate source audit classified their 44 claims as 13 valid advisory issues, 13 unsupported, 12 pre-existing, four uncertain and two out of scope.

We reused earlier source assessments. Without seeing Opus’s decisions, GPT-6.3 Astra checked 29 additional rejected claims and ten potential blockers. It repeated the earlier block or no-block outcome on 31 of 34 masked repeats (27 of 30 excluding uncertain and out-of-scope cases). We did not measure overall precision.

Against the release, actionable recall fell 1.59 percentage points for Fable (95% interval −2.89 to −0.42) and 1.39 for Neon (−2.63 to −0.36). At equal comment counts per PR, 877 per configuration, Opus led by two and four fixes. Against Terra at full volume it trailed by two and one. All four of those comparisons had intervals spanning zero.

Opus used Claude subscription quota with no additional Amp charge. All 36 batches finished without a restart, taking a median of 4m 54s including setup. We used each model’s default effort (medium for Opus, low for Terra). These timings do not predict production latency.

## 22 December 2026 · Experiment 3: verify findings before publication

**Keep the release behaviour.** Verification cut 52 comments, but the share of failed checks with a valid reason to block fell from 82% to 79%. Both judges counted six fewer actionable fixes, including the same high-severity bug.

We reused the release reviews from GPT-6.2 Sol and the 43 DeepSeek V4.1 Flash escalations. The 136 completed PRs yielded 1,166 candidate comments. The one setup failure still counts as 13 misses. We replayed both judges’ saved grades on all 1,334 claims because no comment text changed.

GPT-6.1 Terra received 1,158 candidates and both revisions, without reviewer names, severity, publication status or reference answers. We limited verification to functional and maintenance issues. We withheld eight candidates from Terra and it excluded eight more. All 16 kept their original severity.

Full verification rejected 22 candidates, treated 46 uncertain findings as advisory and removed 174 candidates as duplicates before Quince applied its overlap rule and 20-comment cap. When Terra judged that one repair would resolve multiple comments, we kept the strongest verdict, breaking ties by quality of the suggested fix and then original order. The two severity checks kept the original published comments. One allowed promotions and demotions, the other only demotions.

| Configuration | Fable fixes | Neon fixes | High fixes, each | High fixes in blockers, Fable | High fixes in blockers, Neon | Comments | Justified / failed checks |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Release | 315/502 | 311/502 | 36/40 | 25/40 | 25/40 | 963 | 55/67 |
| Full verification | 309/502 | 305/502 | 35/40 | 21/40 | 20/40 | 911 | 49/62 |
| Severity only | 315/502 | 311/502 | 36/40 | 21/40 | 20/40 | 963 | 49/61 |
| Demotions only | 315/502 | 311/502 | 36/40 | 20/40 | 19/40 | 963 | 42/47 |

**Quince stopped blocking seven PRs that warranted it.** Four more still failed, but no longer for a valid reason. Five PRs gained a valid reason to block. Of the 62 failures, 11 warranted advice only, one had no supported diagnosis and one remained uncertain. Demotions alone raised the justified share to 89% but lost 13 of the 55 previously justified failures.

We kept the original 188 blocking assessments. GPT-6.3 Astra checked 60 additional claims that could now block a merge, without seeing Terra’s verdicts. It agreed with the earlier decision on whether to block for 46 of 51 repeated claims. We did not measure overall precision.

Actionable recall fell 1.20 percentage points for each judge (95% intervals −2.09 to −0.40 for Fable and −2.09 to −0.41 for Neon). At equal comment counts per PR, 911 per configuration, the verifier trailed by one fix per judge. Both intervals included zero.

**Duplicate removal caused all six losses per judge.** The judges agreed on five of those losses. Neither credited a new fix. Comments that added no new issue or better advice fell from 40 to 11 for Fable and 41 to 11 for Neon. For the lost high-severity bug, the verifier discarded Sol’s comment in favour of DeepSeek’s. Quince then hid DeepSeek’s comment because its lines overlapped a different Sol finding. A follow-up replay without duplicate removal restored every lost fix, with 944 comments.

In a second follow-up, applying only Terra’s outright rejections to the published list removed 19 comments without changing any known actionable fix or failed check. A separate source audit found that nine lacked support and five described pre-existing problems. Three raised valid advisory issues outside the reference set. One remained unresolved and one fell outside scope.

Terra used ChatGPT subscription quota with no additional Amp charge. Twelve of 36 batches needed a continuation. Batches covered one to four PRs and took a median of 3m 17s including setup and pauses. These timings do not predict production latency.

## 22 December 2026 · Experiment 2: specialise DeepSeek in downstream failures

**Keep the current threshold and test the specialist on fresh PRs.** Replacing the second generalist with a specialist recovered two high-severity fixes even at the current threshold. Both came from PRs that inspired the change. Quince marked both findings advisory, so actionable blocking comments still covered 25 of 40 high-severity bugs.

We kept Experiment 1’s GPT-6.2 Sol reviews, grades and publication rules. We changed only DeepSeek V4.1 Flash’s instructions: trace changed behaviour through consumers, test discovery and generated files. We ran it independently on all 136 completed PRs. Both judges scored the same 712 new claims blind. One setup failure still counts as 13 misses. We also replayed the current rule: call DeepSeek only when Sol flags at least two high or critical issues on changed lines.

| When DeepSeek runs | Role | Fable | Neon | High, each judge | Comments | Justified / failed checks |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Every completed PR | Generalist | 328/502 | 325/502 | 36/40 | 1,120 | 55/71 |
| Every completed PR | Specialist | 327/502 | 324/502 | 38/40 | 1,055 | 56/70 |
| Current threshold (43 PRs) | Generalist | 315/502 | 311/502 | 36/40 | 963 | 55/67 |
| Current threshold (43 PRs) | Specialist | 314/502 | 310/502 | 38/40 | 941 | 56/67 |

With both reviewers on every completed PR, the specialist produced **65 fewer comments**. Fable gained 17 fixes and lost 18. Neon gained 16 fixes and lost 17. Both changes were −0.20 percentage points (95% intervals −2.71 to +2.13 and −2.64 to +2.07 respectively).

The judges agreed on 37 high-severity fixes and each credited a different 38th. Excluding the three motivating PRs after the run left both roles tied: 312/476 for Fable, 309/476 for Neon and 33/34 high for each.

- To compare **equal comment counts per PR**, we trimmed each longer list to match the shorter one, keeping the highest-ranked comments (1,015 per configuration). Fable rose from 316 to 323 fixes and Neon from 314 to 320. Both intervals included zero (+1.39 points, −0.60 to +3.29; +1.20 points, −0.75 to +3.06).
- A separate source audit found a valid reason to block one PR that Quince had already failed for the wrong reason. Of the two PRs only the specialist failed, one warranted advice and one was a false alarm. Three failed checks remained unresolved in each always-on configuration. We did not measure overall precision.

Amp charged $18.05 for the 136 specialist reviews and $94.92 for Neon judging. Fable used subscription quota. Median combined reviewer time including setup rose from 6m 22s to 7m 15s. These are experiment timings, not production latency.

## 22 December 2026 · Experiment 1: run DeepSeek on every PR

**Keep the escalation threshold.** The judges agreed on 13 additional actionable fixes: six medium and seven low severity. Neon credited one more low-severity fix. Quince would publish 157 more comments without catching another high-severity bug.

We reused the GPT-6.2 Sol reviews from [Quince 0ecf7d2](https://github.com/lox/quince/tree/0ecf7d24555e20f53ff449ba0f3af70a702792df). The baseline called DeepSeek V4.1 Flash when Sol flagged at least two high or critical issues on changed lines. We kept those 43 second reviews and all prior grades, then ran DeepSeek independently on the other 93 completed PRs. Both judges scored the same 451 new claims blind. One setup failure still counts as 13 misses across the 137 PRs.

| Second review | Fable | Neon | High, each judge | Comments | Justified / failed checks |
| --- | ---: | ---: | ---: | ---: | ---: |
| At least two high or critical findings | 315/502 | 311/502 | 36/40 | 963 | 55/67 |
| Every completed PR | 328/502 | 325/502 | 36/40 | 1,120 | 55/71 |

Published actionable recall rose **2.59 percentage points** for Fable (95% interval +1.11 to +4.48) and **2.79** for Neon (+1.27 to +4.72). Neither lost a baseline fix. Only six high-severity bugs were on the 93 affected PRs. Sol already covered five, leaving just one opportunity to improve.

- A separate audit found two false alarms, one advisory issue and one unresolved case among the four new failed checks. We did not measure overall precision.
- Before filtering, actionable coverage on the 489 bugs with captured reviews rose from 325 to 346 for Fable and 321 to 341 for Neon. Line overlap hid seven and five new fixes respectively. The 20-comment cap hid one more for each judge.
- Keeping only the top-ranked comments up to each PR’s original count gained no fixes and lost the same three for both judges (312 for Fable, 308 for Neon).
- Falling back to Sol whenever a second review exceeded seven minutes reduced the gain to nine fixes for Fable (307 → 316) and ten for Neon (303 → 313).

Amp charged $9.52 for the extra reviews and about $69.25 for Neon judging. Fable used subscription quota. Summing reviewer times per PR including setup, the median rose from 2m 09s to 6m 22s. Production costs and latency may differ.

## 22 December 2026 · Prompt trial: trace downstream effects

**Keep the original prompt.** Asking reviewers to trace changed values and new files through their consumers helped on the examples that motivated the edit. The wider comparison was inconclusive.

In 12 fresh Sol-only reviews, the original prompt caught one of three targeted bugs and the revision caught all three. Neither reported the target after its repair. We graded these cases blind before revealing the prompt, without the two benchmark judges. The repairs addressed only the targets, so these were not clean PRs.

We compared the saved baseline with the revised prompt (local Quince revision `08700ca`) on [25 preselected baseline PRs](../docs/calibration.md#rehearse-before-measuring-a-release) from 24 repositories. This sample excluded the three examples above and the 25 judge calibration PRs. Both configurations triggered six second reviews under the usual threshold.

| Prompt | Fable | Neon | High, each judge | Comments | Failed checks |
| --- | ---: | ---: | ---: | ---: | ---: |
| Original | 53/77 | 53/77 | 3/3 | 159 | 11 |
| Revised | 53/77 | 51/77 | 3/3 | 151 | 12 |

Fable gained five fixes and lost five (95% interval −10.87 to +8.05 percentage points). Neon gained five and lost seven (−13.11 to +5.06). Both intervals include zero.

## Adding a result

Add the newest experiment first. Record the date, decision, versions, sample, what changed and what stayed fixed. Include both judges’ counts, trade-offs and limitations. Keep [per-PR evidence private](../docs/results.md).

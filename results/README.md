# Quince Bench experiment log

We compare changes against the [21 December 2026 release baseline](2026-12-21/) without changing its scores. [Request private evidence](../README.md#how-to-request-results) by date and experiment name.

Claude Fable 5.2 and Gemini 4 Neon independently count bugs for which a published comment explains the cause, consequence, trigger and a safe fix. We ran each configuration once. The [paired 95% intervals](../docs/methodology.md#7-interpret-and-reproduce-a-result) reflect the mix of projects across 20,000 resamples of whole repositories. They cannot estimate variation between model runs.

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

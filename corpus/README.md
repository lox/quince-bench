# ReviewBench development corpus

We use [ReviewBench's frozen changes](https://github.com/review-bench/ReviewBench/tree/4055596a2bfa9e933a086e5311116f8b1c2b118a) and keep its official scores separate. We reserved 25 PRs for [calibration](../docs/calibration.md) and audited the other 194. Agents saw upstream labels, checked them against pinned source and ran probes where possible. **These are development cases.** None has passed the [admission criteria](../docs/corpus.md).

## Which labels count?

Of 3,994 upstream reports, we considered 2,055 marked true positive and introduced by the PR. We set aside 1,745 false positives, 149 pre-existing defects and 45 exacerbated defects. An empty report list cannot establish that a PR is clean.

| Label decision | 191 non-stress PRs | 3 stress PRs | Total |
| --- | ---: | ---: | ---: |
| Supported by evidence | 676 | 75 | 751 |
| Needs confirmation | 210 | 6 | 216 |
| Excluded | 720 | 13 | 733 |
| Outside audit scope | 346 | 9 | 355 |
| Total | 1,952 | 103 | 2,055 |

Grouping by common repair gives **604 proposed causes across 147 PRs**. Of 92 groups with multiple reports, 49 span files. The high-confidence, non-stress subset contains 502 causes across 137 PRs: 287 source traces, 190 narrower probes and 25 reproducible regressions. See [how we count detections](../docs/methodology.md).

## Replay a regression

The [encrypted archive](reviewbench.tar.age) contains per-PR decisions, evidence and replay code, including local repairs. You can [request per-PR results by email](../README.md#how-to-request-results). If you have the key, [verify and decrypt the archive](../docs/results.md#open-an-archive) with the 1Password CLI or a local identity file.

Read `corpus/reviewbench/replay/README.md` for Linux prerequisites. Inspect the restored code before running `mise run replay-setup` and `mise run replay` on a disposable host. The 25 checks across 17 PRs require a passing base, the specific expected failure on head and a passing repair. Keep the output private.

## Prepare a review

Use `corpus/reviewbench/README.md` after decryption to extract references and locate the exact base and head. Give the reviewer a separate checkout without these files, keys or later history. For the [judge](../docs/judge.md#prepare-the-evidence-before-judging), include both commit IDs as `base` and `head` in each case and point `QUINCE_BENCH_REPO` at the same two snapshots. The CLI derives the diff. You can supply your own references without decrypting anything.

The [ReviewBench MIT notice](REVIEWBENCH-LICENSE) covers upstream benchmark material. Check rights separately for each project's code, reviews and annotations.

# Quince Bench

Quince Bench tracks how [Quince](https://quince.sh/) changes from release to release on the same pull requests. Which bugs did it catch or miss this time? Could the author fix them from the comments? How much noise did they have to read?

**[Methodology](docs/methodology.md)** · [Experiment log](results/) · [ReviewBench corpus](corpus/) · [Judge](docs/judge.md) · [Scorer](docs/scoring.md) · [Encrypted evidence](docs/results.md)

## [First baseline · 21 December 2026](results/2026-12-21/)

Both judges credited Quince with actionable fixes for **36 of 40 high-severity bugs**. Across all 502 known bugs, Claude Fable 5.2 credited 315 fixes and Gemini 4 Neon credited 311. A separate audit found a reason to block on 55 of the 67 PRs that would have failed the check. [Results and limitations](results/2026-12-21/) · [Aggregate JSON](results/2026-12-21/summary.json)

## Why a separate benchmark?

We started by testing Quince on [ReviewBench](https://review-bench.ai/). When we [checked the apparent misses](docs/calibration.md#why-audit-hits-as-well-as-misses), we found bugs the reviewer had already explained in another file.

Suppose two buttons call the same broken save function. ReviewBench compares findings within each file. If the reference points at a button, the matcher can miss a correct diagnosis on the shared function.

We kept ReviewBench's frozen PRs and built a separate scorer. **One root cause earns one detection anywhere in the PR.** Repeating the diagnosis at both call sites adds two duplicates. We also measure whether the comment gives the author a safe fix and whether it survives filtering. [How the scores differ](docs/methodology.md#what-changed-from-reviewbench)

## Try the scorer offline

Use Git 2.45+, Python 3.12+ and [mise](https://mise.jdx.dev/getting-started.html). From the repository root, inspect [mise.toml](mise.toml), then run:

```sh
mise trust
mise install
mise run check
mise run score < testdata/reviews.json
```

This installs Go and age, checks the staged files, runs the tests and scores [saved synthetic judgments](testdata/reviews.json). No private key or model call is needed. The report shows where a useful finding disappeared:

| Stage | Defects detected | Actionable fixes |
| --- | ---: | ---: |
| `candidates` · before filtering | 2/2 | 1/2 |
| `published_with_capture` · shown to the author | 1/2 | 1/2 |

`lost` names the withheld claim (`adapter`) that explained the second defect. The author saw a vague warning about it, four claims about the first defect and one possible new bug. [Work through all six published claims](docs/scoring.md#read-the-example-report).

## What you can run

Run `mise tasks` to list the commands. Only `mise run judge` calls a model.

| Task | What it does |
| --- | --- |
| [Replay a regression](corpus/#replay-a-regression) | Check the same behaviour before a PR, after the change and after a local repair. Requires an archive key, Linux and extra tools. |
| [Prepare a review](corpus/#prepare-a-review) | Select the reference defects. Run your own reviewer separately, without showing it the answers. |
| [Judge the claims](docs/judge.md) | The LLM reads the pinned base and head, including unchanged files. It judges whether the PR introduced each failure separately from the quality of the advice. This can cost money. |
| [Score the decisions](docs/scoring.md) | The offline Go scorer counts detections, actionable fixes, duplicates, possible new bugs and selection losses. |

## How to request results

The methodology, synthetic cases and aggregate results are public. We [encrypt the answer keys, replay checks and per-PR results](docs/results.md) to reduce the risk that models learn the answers during training. Previously public cases may already be in model weights.

To request per-PR results, use the **Email** link on [Lachlan Donald’s site](https://lachlan.me/). Include the PR or run you want to check.

## What the data supports

We reserved 25 of ReviewBench's 219 public PRs for [judge calibration](docs/calibration.md). Our [release baseline](corpus/) uses **502 reference causes across 137 PRs** from the remaining 194. Of these, **25 regressions across 17 PRs** have repeatable checks. Source traces and narrower probes support the rest.

We maintain the references and report both LLM judges' scores without human verification. These public cases measure progress on known changes. They cannot tell us how Quince performs on unseen projects or how often it raises alarms on clean PRs. Bring your own review runner. This repository provides the judge and scorer.

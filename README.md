# Quince Bench

An open benchmark for AI code review. Does the reviewer catch regressions introduced by a pull request, explain how to fix them, and know when to say nothing?

Suppose switching workspaces cancels a pending save. Three buttons call the same faulty code. One comment on the shared store can tell the author exactly what to fix. Posting the same warning on all three buttons shouldn't earn a better score.

Quince Bench counts **one detection per verified root cause** anywhere in the review. It scores what the author actually sees. Reviewers that also record unpublished candidates can measure what they lost during selection.

## Current status

This is a draft methodology. There is no runner, released dataset or leaderboard yet. Any reviewer that can review a frozen change and return its comments should be able to participate without depending on Quince.

- [Scoring and worked examples](docs/scoring.md): what earns credit, how to count noise and how to handle unexpected findings.
- [Corpus acceptance criteria](docs/corpus.md): evidence required for regressions and clean controls, held-out cases and reproducibility.
- [Calibration plan](docs/calibration.md): how to check the judge against independent human decisions before comparing reviewers.

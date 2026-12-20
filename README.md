# Quince Bench

An open benchmark for AI code review. Does the reviewer catch regressions introduced by a pull request, explain how to fix them, and know when to say nothing?

Suppose switching workspaces cancels a pending save. Three buttons call the same faulty code. One comment on the shared store can tell the author exactly what to fix. Posting the same warning on all three buttons shouldn't earn a better score.

Quince Bench counts **one detection per verified root cause** anywhere in the review. It scores what the author actually sees. Reviewers that also record unpublished candidates can measure what they lost during selection.

## Score saved judgments

With Go 1.24 or later, run the synthetic example:

```sh
go run . < testdata/reviews.json
```

The candidates detect both defects. Only one reaches the author, despite four comments about the cancelled write. The JSON report identifies the lost claim and counts three duplicates.

Scoring runs offline. The separate [LLM judge](docs/judge.md) can propose groups and grades from a diff and anonymised claims. It hasn't been calibrated against independent human judgments yet. The review runner is still planned.

We reserved 25 of ReviewBench's frozen PRs for calibration. The first pass over the other 194 yielded **502 provisional root causes across 137 PRs** for development. For a small reviewer trial, start with [25 replayable regressions across 17 PRs](corpus/reviewbench.tar.age). None count toward verified recall yet.

- [Scoring and worked examples](docs/scoring.md): what earns credit, how to count noise and how to handle unexpected findings.
- [Corpus acceptance criteria](docs/corpus.md): evidence required for regressions and clean controls, held-out cases and reproducibility.
- [Calibration plan](docs/calibration.md): how to check the judge against independent human decisions before comparing reviewers.
- [ReviewBench development cases](corpus/reviewbench.tar.age): audit decisions, evidence and provisional judge inputs across severity levels.

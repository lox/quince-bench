# Judge one review

The [judge](../judge.go) asks an LLM to match claims to causes and grade them using the [embedded rubric](../judge.md). It reads one completed review and returns a JSON array containing one set of proposed decisions. You can skip this step if you already have [saved judgments](scoring.md).

**This can cost money.** The endpoint receives the entire diff, context, reference descriptions and claim text. Only send material cleared for that provider. Keep inputs and verdicts private unless you have permission to share them.

## Try a synthetic case

After [setup](../README.md#try-the-scorer-offline), export `MODEL` (a pinned model ID) and `ENDPOINT` (the full Chat Completions URL). The endpoint must support JSON object mode over HTTPS or local HTTP. If it needs a bearer token, supply `QUINCE_BENCH_API_KEY` through your environment. From the repository root:

```sh
mise run judge < testdata/case.json > judgments.json &&
mise run score < judgments.json
```

Inspect `judgments.json` before interpreting the scores. [This example](../testdata/case.json) asks about one lost write and three claims. It is a different example from the [two-defect scorer fixture](../testdata/reviews.json). A model can return different decisions on successive calls.

## Prepare the evidence before judging

Start with a `pr` key and a [list of references](../corpus/#prepare-a-review). Add the full `diff`, relevant source excerpts in `context` and the reviewer's `claims`. The CLI never fetches additional context or truncates the change. Check the model's context budget first. For real reviews, save inputs and decisions in an [ignored run directory](results.md#save-a-run).

- Freeze one reference per [verified cause](corpus.md). Put the trigger, cause, consequence and supporting evidence in `description`. Use unique IDs outside the reserved `pending:` prefix. Only clean controls have `clean: true` and an empty reference list.
- Split independent claims first. Include the original text and location in `text`. Remove reviewer signatures, severity prefixes and prior verdicts from free text. The CLI hides structured IDs, stage and severity, and orders aliases by text hash. It cannot anonymise prose.
- Keep claim IDs unique within the PR. Mark published claims `published`. Include `withheld` claims only with complete capture and `captured: true`. Use `claims: []` for a silent review, which needs no model call. Record failed reviews directly in the [scorer format](scoring.md).

## Inspect decisions before comparing reviewers

The [rubric](../judge.md) asks for one verdict per claim across all references. The CLI checks that quotes and evidence occur in the supplied text. A real quotation can still support a wrong conclusion. Missing, repeated, truncated or invalid verdicts stop the run without a score. There are no automatic retries.

Keep the case, CLI commit, endpoint, model settings and output together. Each model-backed review includes the requested model and a hash of the request body. The output is a one-review array. Combine arrays for the same configuration and corpus with `jq -s 'add'` before scoring.

Unmatched groups stay `pending`. Their IDs are local to a single judgment. Pool and reconcile these groups across reviewers by cause before adjudication. Apply confirmed control exclusions to every reviewer. Follow the [calibration plan](calibration.md) with separate blinded runs and independent human labels before drawing conclusions from scores.

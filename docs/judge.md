# Judge one review

The judge proposes decisions for human review. It sends the entire diff, context, reference descriptions and claim text to the endpoint you choose. Only send material cleared for that provider. A remote call can cost money. Running the scorer alone makes no requests.

Use a Chat Completions endpoint that supports JSON object mode. Set `MODEL` to a pinned model ID, `ENDPOINT` to the full HTTPS URL (local HTTP also works), and `QUINCE_BENCH_API_KEY` to the optional bearer credential for that endpoint. With Go 1.24 or later:

```sh
go run . -judge "$MODEL" -endpoint "$ENDPOINT" < testdata/case.json > judgments.json &&
go run . < judgments.json
```

## Prepare the evidence before judging

Start from [the synthetic case](../testdata/case.json). Supply one completed PR review, including its `diff` and any relevant source excerpts in `context`. Include enough surrounding code to test causal claims. The CLI never fetches additional context or truncates the change. Check the model's context budget first.

- Freeze one reference per [verified cause](corpus.md). Put the trigger, cause, consequence and supporting evidence in `description`. Use unique IDs outside the reserved `pending:` prefix. Only clean controls have `clean: true` and an empty reference list.
- Split independent claims first. Include the original text and location in `text`. Remove reviewer signatures, severity prefixes and prior verdicts from free text. The CLI hides structured IDs, stage and severity, and orders aliases by text hash. It cannot anonymise prose.
- Keep claim IDs unique within the PR. Mark published claims `published`. Include `withheld` claims only with complete capture and `captured: true`. Use `claims: []` for a silent review, which needs no model call. Record failed reviews directly in the [scorer format](scoring.md).

## Inspect decisions before comparing reviewers

The [rubric](../judge.md) asks for one verdict per claim across all references. The CLI checks that quotes and evidence occur in the supplied text. A real quotation can still support a wrong conclusion. Missing, repeated, truncated or invalid verdicts stop the run without a score. There are no automatic retries.

Keep the case, CLI commit, endpoint, model settings and output together. Each model-backed review includes the requested model and a hash of the request body. The output is a one-review array. Combine arrays for the same configuration and corpus with `jq -s 'add'` before scoring.

Unmatched groups stay `pending`. Their IDs are local to a single judgment. Pool and reconcile these groups across reviewers by cause before adjudication. Apply confirmed control exclusions to every reviewer. Follow the [calibration plan](calibration.md) with separate blinded runs and independent human labels before drawing conclusions from scores.

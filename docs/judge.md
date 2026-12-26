# Judge one review

The [judge](../judge.go) asks an LLM to compare each claim against the PR's **base and head**, match it to a cause and grade it using the [embedded rubric](../judge.md). The judge can inspect unchanged files on both revisions. Already have [saved judgments](scoring.md)? Score them offline without Git access or inference.

**This can cost money and disclose source.** The endpoint receives the full diff, context, reference descriptions and claim text, then any source it requests. Clear both trees for that provider. Each additional turn resends the conversation. Budget for up to 12 lookup rounds and one final response per review. There are no automatic retries.

## Try a synthetic case

After [setup](../README.md#try-the-scorer-offline), export `MODEL` (a pinned model ID) and `ENDPOINT` (the full Chat Completions URL). The endpoint must support JSON object mode over HTTPS or local HTTP. If it needs a bearer token, supply `QUINCE_BENCH_API_KEY` through your environment. From the repository root:

```sh
mkdir -p runs
trial=$(mktemp -d "$PWD/runs/example-XXXXXXXX")
export QUINCE_BENCH_REPO="$trial/snapshot.git"
python3 testdata/prepare.py "$QUINCE_BENCH_REPO" < testdata/case.json > "$trial/case.json" &&
mise run judge < "$trial/case.json" > "$trial/judgments.json" &&
mise run score < "$trial/judgments.json"
```

The [example builder](../testdata/prepare.py) turns each pair in `files` into base and head content in a fresh bare Git repository. It writes a judge case with both commit IDs. Inspect `case.json` and `judgments.json` in `$trial`. [This example](../testdata/case.json) has three claims about one lost write. Substitute any [calibration fixture](calibration.md#issue-identity-controls) for `testdata/case.json` and repeat with a new directory.

## Prepare the evidence before judging

For a real review, use the same pinned commits the reviewer saw. Set `QUINCE_BENCH_REPO` to the absolute path of a trusted local bare repository or its `.git` directory. Keep it separate from the [private run directory](results.md#save-a-run). No checkout or GitHub credentials are needed during judging.

Start with `pr`, `references` and `claims`. Add `base` and `head` as full lowercase commit IDs from the frozen manifest. The CLI checks that both trees are available locally and computes their diff. If you supply `diff`, it must match. There is no excerpt-only fallback. Optional `context` can explain review-time contracts. Exclude subsequent commits, discussions, repair patches, hidden checks and prior results.

- Freeze one reference per [verified cause](corpus.md). Put the trigger, cause, consequence and supporting evidence in `description`. Use unique IDs outside the reserved `pending:` prefix. Only clean controls have `clean: true` and an empty reference list.
- Split independent claims first. Include the original text and location in `text`. Remove reviewer signatures, severity prefixes and prior verdicts from free text. The CLI hides structured IDs, stage and severity, and orders aliases by text hash. It cannot anonymise prose.
- Keep claim IDs unique within the PR. Mark published claims `published`. Include `withheld` claims only with complete capture and `captured: true`. Use `claims: []` for a silent review, which needs neither a model call nor a repository. Record failed reviews directly in the [scorer format](scoring.md).

## How source lookup works

The model requests files through JSON messages. The [local reader](../snapshot.go) accepts only `base` or `head`. It can list tracked paths, search for literal text or read a named file. It exposes no shell, working tree, history or network fetch. Each round accepts up to eight requests. Results include at most 8 KiB each and a continuation offset when more is available. Searches skip binary files. Git links and LFS pointers do not bring in external content.

### Connect a judge through MCP

If your judge runs in a separate agent, `mise run lookup` serves the same reader without calling a model. Use a trusted, isolated machine. Any local process can read the two trees while the server is running. Never forward the port. With `QUINCE_BENCH_REPO` and `$trial/case.json` from the synthetic example, run:

```sh
umask 077
mise run lookup < "$trial/case.json" > "$trial/turns.jsonl"
```

Allow only the `lookup` and `check` tools at `http://127.0.0.1:4100/mcp` (`LOOKUP_PORT` overrides the port). The server accepts JSON POST requests over Streamable HTTP. For example, a client can call `lookup` with `{"lookups":[{"revision":"base","path":"store.ts"},{"revision":"head","search":"clearTimeout"}]}`. The text result contains `results` and `rounds_left`.

Give the agent the rubric and **only the blinded packet**: diff, context, reference descriptions and claim text under aliases. Have it call `lookup` instead of returning lookup messages. The private case stays with the operator. All clients share 12 rounds. Stop the server after each case and start a fresh one with a new journal for the next case.

Have the agent pass its complete draft to `check` before answering, as `{"decisions":[...]}` with each claim's source comparison nested under `source`. The tool applies the same rules as the built-in judge and lists every missing claim, inconsistent match and inexact quotation by alias. It never assesses a verdict or uses a lookup round.

The [server](../lookup.go) writes one JSON line per successful call: `queries` and `reply` for a lookup round, `check` and `reply` for a draft. Both include source text, and drafts include verdicts. [Protect the journal](results.md) like the case. Compare drafts to see whether a verdict changed while its citations were being fixed. Save the agent's final response separately and replay the lookup rounds and verdict through the judge checks before scoring. An agent can skip or ignore `check`.

## Inspect decisions before comparing releases

Each verdict has a grade and a separate `sources` comparison. The CLI checks quotations against the claim, the diff or context, and the named file on **each** revision. A real quotation can still support a wrong conclusion. Missing, repeated, truncated or invalid verdicts stop the run without a score.

| Attribution | Proposed treatment |
| --- | --- |
| `introduced` | Match the same reference cause or leave the issue `pending` for verification. |
| `pre-existing` | Keep the grade and mark the issue `preexisting`. It earns no credit. |
| `uncertain` | Leave the issue `pending` unless evidence establishes attribution. |

Unmatched IDs are local to a single judgment. Compare groups by the claims they contain, not their IDs. [Check both judges](calibration.md#how-to-check-both-judges) and score each separately. Pool [possible new defects](methodology.md#6-investigate-unexpected-findings) by cause across releases before awarding credit.

Keep the case, CLI commit, endpoint, model settings and output together. Each model-backed review includes both revisions, the requested model and a hash of the final request body including prior lookup turns. Combine one-review arrays for the same configuration, judge protocol and corpus with `jq -s 'add'` before scoring.

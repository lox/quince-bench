# Keep evaluation evidence private

Looking for per-PR results? [Request them by email](../README.md#how-to-request-results).

Publish the method, settings, synthetic examples and aggregate counts. Keep answer keys, replay probes, raw reviews, judge decisions, human rulings and per-PR results in [age](https://age-encryption.org/) archives. Even a score report can identify a missed defect in `lost`.

## Open an archive

The current corpus uses a dedicated [age recipient](../recipients.txt). Only use a trusted checkout. Inspect [the archive helper](../results.py) and [mise tasks](../mise.toml) before passing them a private key. Earlier archives encrypted to the SSH key still require that key.

After [setup](../README.md#try-the-scorer-offline), set `VAULT` to the name of the 1Password vault containing the **Quince Bench** document. Pipe the identity directly from the [1Password CLI](https://developer.1password.com/docs/cli/reference/management-commands/document/) so the key stays off disk:

```sh
op document get 'Quince Bench' --vault "$VAULT" | AGE_IDENTITY=- mise run results:verify corpus/reviewbench
op document get 'Quince Bench' --vault "$VAULT" | AGE_IDENTITY=- mise run results:decrypt corpus/reviewbench
```

With age 1.4.0 and Python 3.12+ on `PATH`, you can replace `mise run results:verify` with `python3 results.py verify` and `mise run results:decrypt` with `python3 results.py decrypt`. For a local identity file, omit the `op` pipeline and set `AGE_IDENTITY` to its path outside the checkout.

Verification authenticates the archive without writing the contents. Decryption restores an ignored directory and refuses to overwrite one. Anyone with a public recipient can create an archive. Check its Git provenance before running any restored code. Never give a reviewer access to this checkout or identity.

## Save a run

Choose a new, opaque run name using letters, digits, `_` or `-`, starting with a letter or digit. Collect only cleared files under `runs/<name>/`. This example uses synthetic data:

```sh
mkdir -p runs/trial-01
cp testdata/reviews.json runs/trial-01/judgments.json
mise run score < runs/trial-01/judgments.json > runs/trial-01/report.json
mise run results:encrypt runs/trial-01
git add runs/trial-01.tar.age
mise run check
```

Encryption needs only the public recipients. It replaces the sibling archive, leaving the working directory in place. It skips `node_modules`, `.deps` and `__pycache__`. Keep inputs small enough to fit in memory. Remove local plaintext after a recipient verifies recovery. Use `corpus/<name>` for a reference set. Keep private logs and source snapshots out of public CI.

`mise run check` rejects staged plaintext paths in `runs/` and `corpus/` except the public corpus README and license. It checks age headers, not the encrypted contents. Review staged changes elsewhere yourself. Verify a new recipient's key out of band and test recovery before dropping an old key. Removing a recipient cannot revoke access to old ciphertext. Losing every private key loses the evidence.

## Exposure and rights

Archive names, sizes and history are public. [Clear redistribution rights](corpus.md#clear-rights-per-case) even for ciphertext. Keep anything else off GitHub. Check provider retention and training terms before sending evidence for inference. Rewriting history reduces exposure in new clones. It cannot recall old clones, cached commits or training data, or make the public ReviewBench cases a fresh holdout.

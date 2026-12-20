# Keep evaluation evidence private

Publish the method, settings, synthetic examples and aggregate counts. Keep answer keys, replay probes, raw reviews, judge decisions, human rulings and per-PR results in [age](https://age-encryption.org/) archives. Even a score report can identify a missed defect in `lost`.

## Open an archive

After [setup](../README.md#try-the-scorer-offline), point `AGE_IDENTITY` at the private key file matching a [recipient](../recipients.txt). Keep it outside the repository. For the current SSH recipient, age needs the actual private key file, not just an SSH agent.

```sh
export AGE_IDENTITY="$HOME/.ssh/id_ed25519"
mise run results:verify corpus/reviewbench
mise run results:decrypt corpus/reviewbench
```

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

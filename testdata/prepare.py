"""Turn a synthetic case's file pairs into two reproducible Git commits."""

import json
import os
import subprocess
import sys
from pathlib import Path


def git(*args, data=""):
    return subprocess.check_output(["git", *args], cwd=repo, env=env, input=data, text=True).strip()


case = json.load(sys.stdin)
files = case.pop("files")
repo = Path(sys.argv[1])
repo.mkdir()
env = {"PATH": os.environ["PATH"]}
for role in ("AUTHOR", "COMMITTER"):
    env[f"GIT_{role}_NAME"] = "Example"
    env[f"GIT_{role}_EMAIL"] = "example@example.invalid"
    env[f"GIT_{role}_DATE"] = "2000-01-01T00:00:00Z"
git("init", "-q", "--bare", "--object-format=sha1")
for index, revision in enumerate(("base", "head")):
    entries = []
    for path, versions in files.items():
        blob = git("hash-object", "-w", "--stdin", data=versions[index] + "\n")
        entries.append(f"100644 blob {blob}\t{path}\n")
    tree = git("mktree", data="".join(entries))
    parent = ["-p", case["base"]] if index else []
    case[revision] = git("commit-tree", tree, *parent, "-m", revision)
git("update-ref", "HEAD", case["head"])
json.dump(case, sys.stdout, indent=2)

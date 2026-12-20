"""Keep real review evidence out of the public Git tree."""

import io
import os
import re
import subprocess
import sys
import tarfile
import tempfile
from pathlib import Path


NAME = r"(?:corpus|runs)/[a-zA-Z0-9][a-zA-Z0-9_-]*"


def check_index():
    # Inspect the index, even when the working copy has since been re-encrypted.
    paths = subprocess.check_output(["git", "ls-files", "-z", "corpus/", "runs/", "judgments.json", "*.agekey"])
    for name in os.fsdecode(paths).split("\0"):
        if name in ("", "corpus/README.md", "corpus/REVIEWBENCH-LICENSE"):
            continue
        if not re.fullmatch(NAME + r"\.tar\.age", name):
            sys.exit(f"Refusing plaintext in Git: {name}")
        blob = subprocess.check_output(["git", "cat-file", "blob", f":{name}"])
        # age-inspect includes the first bytes of invalid input in its diagnostics.
        if subprocess.run(["age-inspect"], input=blob, capture_output=True).returncode:
            sys.exit(f"age-inspect rejected the staged archive: {name}")


def encrypt(folder, archive):
    def include(entry):
        if Path(entry.name).name in (".deps", "node_modules", "__pycache__"):
            return None
        if not (entry.isfile() or entry.isdir()) or Path(entry.name).name == ".git":
            sys.exit(f"Refusing to archive {entry.name}")
        return entry

    data = io.BytesIO()
    with tarfile.open(fileobj=data, mode="w") as bundle:
        bundle.add(folder, arcname=".", filter=include)
        if not any(m.isfile() for m in bundle.getmembers()):
            sys.exit(f"No files to encrypt in {folder}")
    with tempfile.TemporaryDirectory(dir=folder.parent) as tmp:
        output = Path(tmp) / "encrypted"
        subprocess.run(["age", "-R", "recipients.txt", "-o", output], input=data.getbuffer(), check=True)
        output.replace(archive)
    print(f"Encrypted {archive}")


def open_archive(folder, archive, extract):
    identity = os.getenv("AGE_IDENTITY")
    if not identity:
        sys.exit("Set AGE_IDENTITY to a private key file outside the checkout")
    if extract and folder.exists():
        sys.exit(f"Refusing to overwrite {folder}")
    # Wait for age to authenticate the entire stream before unpacking any files.
    data = subprocess.check_output(["age", "-d", "-i", identity, archive])
    with tarfile.open(fileobj=io.BytesIO(data), mode="r:") as bundle:
        for member in bundle:
            path = Path(member.name)
            if path.is_absolute() or {"..", ".git"}.intersection(path.parts) or not (member.isdir() or member.isfile()):
                sys.exit("Unsafe archive member")
        if not any(m.isfile() for m in bundle.getmembers()):
            sys.exit("Empty archive")
        if extract:
            with tempfile.TemporaryDirectory(dir=folder.parent) as tmp:
                bundle.extractall(tmp, filter="data")
                Path(tmp).rename(folder)
    print(f"Restored {folder}" if extract else f"Verified {archive}")


def main(args):
    os.umask(0o077)
    if args == ["check"]:
        return check_index()
    if len(args) != 2 or args[0] not in ("encrypt", "decrypt", "verify") or not re.fullmatch(NAME, args[1]):
        sys.exit("Usage: mise run results:{encrypt,decrypt,verify} {corpus,runs}/NAME")
    action, name = args
    folder, archive = Path(name), Path(name + ".tar.age")
    if folder.parent.is_symlink() or folder.is_symlink() or (action == "encrypt" and not folder.is_dir()):
        sys.exit("Expected a local directory")
    if action == "encrypt":
        encrypt(folder, archive)
    else:
        open_archive(folder, archive, action == "decrypt")


if __name__ == "__main__":
    try:
        main(sys.argv[1:])
    except (OSError, tarfile.TarError, subprocess.CalledProcessError) as error:
        sys.exit(str(error))

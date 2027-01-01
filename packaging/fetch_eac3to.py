#!/usr/bin/env python3
"""Download an unmodified eac3to package and extract it without deleting files.

The eac3to license allows redistribution only when the package is left intact.
"""

import argparse
import hashlib
import shutil
import subprocess
import sys
import tarfile
import urllib.request
from pathlib import Path

PACKAGES = {
    "windows": {
        "url": "https://softaro.online/files/e/eac3to_4.05.rar",
        "sha256": "4b096d6bfab570b03eb78585212a297d4d01b7cc34508c80682c99096d3c8b6d",
        "name": "eac3to_4.05.rar",
    },
    "linux": {
        "url": "https://softaro.online/files/e/eac3to_4.02_linux.tar.gz",
        "sha256": "1af3712d1f4bb85d240364d61a79fc8e1197b085dc67c072bb798d122eec1dea",
        "name": "eac3to_4.02_linux.tar.gz",
    },
}


def sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def download(url: str, dest: Path) -> None:
    request = urllib.request.Request(url, headers={"User-Agent": "muKsMaTT-packaging"})
    with urllib.request.urlopen(request, timeout=180) as response, dest.open("wb") as out:
        shutil.copyfileobj(response, out)


def extract_tar(archive: Path, dest: Path) -> None:
    with tarfile.open(archive, "r:gz") as tar:
        base = dest.resolve()
        for member in tar.getmembers():
            target = (dest / member.name).resolve()
            if target != base and base not in target.parents:
                raise SystemExit(f"refusing path outside destination: {member.name}")
        tar.extractall(dest)


def extract_rar(archive: Path, dest: Path) -> None:
    seven = shutil.which("7z") or shutil.which("7zz")
    if seven is None:
        for candidate in (
            r"C:\Program Files\7-Zip\7z.exe",
            r"C:\Program Files\7-Zip\7za.exe",
        ):
            if Path(candidate).is_file():
                seven = candidate
                break
    if seven is None:
        raise SystemExit("7-Zip is required to extract the Windows eac3to package")
    subprocess.run([seven, "x", "-y", f"-o{dest}", str(archive)], check=True)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--platform", choices=sorted(PACKAGES), required=True)
    parser.add_argument("--dest", type=Path, required=True)
    args = parser.parse_args()
    spec = PACKAGES[args.platform]
    work = args.dest.parent / f".eac3to-fetch-{args.platform}"
    if work.exists():
        shutil.rmtree(work)
    work.mkdir(parents=True)
    archive = work / spec["name"]
    download(spec["url"], archive)
    got = sha256(archive)
    if got != spec["sha256"]:
        raise SystemExit(f"SHA-256 mismatch for {spec['name']}\nexpected {spec['sha256']}\ngot      {got}")
    if args.dest.exists():
        shutil.rmtree(args.dest)
    args.dest.mkdir(parents=True)
    if args.platform == "linux":
        extract_tar(archive, args.dest)
        nested = args.dest / "eac3to_4.02_linux_test"
        if not (nested / "eac3to").is_file() and not (args.dest / "eac3to").is_file():
            raise SystemExit("linux eac3to package did not contain the eac3to binary")
    else:
        extract_rar(archive, args.dest)
        if not (args.dest / "eac3to.exe").is_file() or not (args.dest / "license.txt").is_file():
            raise SystemExit("windows eac3to package is incomplete")
    print(f"staged unmodified eac3to {args.platform} package at {args.dest}")


if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        print(exc, file=sys.stderr)
        sys.exit(1)

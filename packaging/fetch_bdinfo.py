#!/usr/bin/env python3
"""Download the pinned bdinfo-rs release and keep its license files beside the binary."""

import argparse
import hashlib
import shutil
import tarfile
import urllib.request
import zipfile
from pathlib import Path

PACKAGES = {
    "windows": {
        "url": "https://github.com/agentjp/bdinfo-rs/releases/download/v5.0.0/bdinfo-rs-x86_64-pc-windows-msvc.zip",
        "sha256": "a791bf8de42a6717f44c63bacebf4edd346f050012e45ddc9a56b20a022eaac9",
        "name": "bdinfo-rs-x86_64-pc-windows-msvc.zip",
        "binary": "bdinfo-rs.exe",
    },
    "linux": {
        "url": "https://github.com/agentjp/bdinfo-rs/releases/download/v5.0.0/bdinfo-rs-x86_64-unknown-linux-musl.tar.gz",
        "sha256": "1533c1abdc88fc557b50a6cee6255d1769b7d5998581a64a2417f3f1a8a0c184",
        "name": "bdinfo-rs-x86_64-unknown-linux-musl.tar.gz",
        "binary": "bdinfo-rs",
    },
}

KEEP = ("LICENSE", "README.md", "CHANGELOG.md", "bdinfo-rs.1")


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


def members_from_tar(archive: Path):
    with tarfile.open(archive, "r:gz") as tar:
        for member in tar.getmembers():
            if not member.isfile():
                continue
            yield Path(member.name).name, tar.extractfile(member).read()


def members_from_zip(archive: Path):
    with zipfile.ZipFile(archive) as bundle:
        for info in bundle.infolist():
            if info.is_dir():
                continue
            yield Path(info.filename).name, bundle.read(info)


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--platform", choices=sorted(PACKAGES), required=True)
    parser.add_argument("--dest", type=Path, required=True)
    args = parser.parse_args()
    spec = PACKAGES[args.platform]
    work = args.dest.parent / f".bdinfo-fetch-{args.platform}"
    if work.exists():
        shutil.rmtree(work)
    work.mkdir(parents=True)
    archive = work / spec["name"]
    download(spec["url"], archive)
    got = sha256(archive)
    if got != spec["sha256"]:
        raise SystemExit(f"SHA-256 mismatch for {archive.name}\nExpected: {spec['sha256']}\nActual:   {got}")
    if args.dest.exists():
        shutil.rmtree(args.dest)
    args.dest.mkdir(parents=True)
    reader = members_from_zip if archive.suffix == ".zip" else members_from_tar
    wanted = {spec["binary"], *KEEP}
    found = set()
    for name, data in reader(archive):
        if name not in wanted:
            continue
        target = args.dest / name
        target.write_bytes(data)
        if name == spec["binary"]:
            target.chmod(0o755)
        found.add(name)
    missing = wanted - found
    if missing:
        raise SystemExit(f"bdinfo-rs package is missing {', '.join(sorted(missing))}")
    (args.dest / "SOURCE.txt").write_text(
        "bdinfo-rs 5.0.0\n"
        "License: LGPL-2.1-or-later (see LICENSE)\n"
        "Source: https://github.com/agentjp/bdinfo-rs/releases/tag/v5.0.0\n",
        encoding="utf-8",
    )


if __name__ == "__main__":
    main()

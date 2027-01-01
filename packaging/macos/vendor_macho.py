#!/usr/bin/env python3
"""Copy a Mach-O tool and rewrite its Homebrew dependencies to @loader_path/lib.

The result runs from the release folder without a Homebrew install. System
libraries under /usr/lib and /System are left alone.
"""

import argparse
import os
import shutil
import stat
import subprocess
import sys
from pathlib import Path

SYSTEM_PREFIXES = ("/usr/lib/", "/System/")


def run(args):
    subprocess.check_call(args)


def otool_deps(path: Path):
    out = subprocess.check_output(["otool", "-L", str(path)], text=True)
    deps = []
    for line in out.splitlines()[1:]:
        line = line.strip()
        if not line:
            continue
        deps.append(line.split(" (", 1)[0].strip())
    return deps


def rpaths(path: Path):
    out = subprocess.check_output(["otool", "-l", str(path)], text=True)
    found = []
    lines = out.splitlines()
    for index, line in enumerate(lines):
        if line.strip() != "cmd LC_RPATH":
            continue
        for nxt in lines[index : index + 6]:
            nxt = nxt.strip()
            if nxt.startswith("path "):
                found.append(nxt.split()[1])
                break
    return found


def is_system(dep: str) -> bool:
    return dep.startswith(SYSTEM_PREFIXES)


def resolve_dep(dep: str, origin: Path):
    if dep.startswith("@loader_path/"):
        candidate = (origin.parent / dep.removeprefix("@loader_path/")).resolve()
        return candidate if candidate.is_file() else None
    if dep.startswith("@rpath/"):
        name = dep.removeprefix("@rpath/")
        candidates = [origin.parent / name]
        candidates.extend(Path(item) / name for item in rpaths(origin))
        brew = Path(os.environ.get("HOMEBREW_PREFIX", "/opt/homebrew"))
        candidates.append(brew / "lib" / Path(name).name)
        for candidate in candidates:
            if candidate.is_file():
                return candidate.resolve()
        return None
    candidate = Path(dep)
    if candidate.is_file():
        return candidate.resolve()
    return None


def make_writable(path: Path) -> None:
    path.chmod(path.stat().st_mode | stat.S_IWUSR)


def add_rpath(path: Path, rpath: str) -> None:
    if rpath in rpaths(path):
        return
    subprocess.call(
        ["install_name_tool", "-add_rpath", rpath, str(path)],
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--bin", type=Path, required=True)
    parser.add_argument("--libdir", type=Path, required=True)
    args = parser.parse_args()
    binary = args.bin.resolve()
    libdir = args.libdir.resolve()
    if not binary.is_file():
        raise SystemExit(f"missing binary: {binary}")
    libdir.mkdir(parents=True, exist_ok=True)
    make_writable(binary)

    copied = {}
    queue = [binary]
    while queue:
        current = queue.pop(0)
        for dep in otool_deps(current):
            if is_system(dep) or dep.startswith(("@loader_path/", "@executable_path/")):
                continue
            source = resolve_dep(dep, current)
            if source is None:
                raise SystemExit(f"cannot resolve {dep} required by {current}")
            if source == current:
                continue
            name = source.name
            previous = copied.get(name)
            dest = libdir / name
            if previous is None:
                shutil.copy2(source, dest)
                make_writable(dest)
                copied[name] = source
                queue.append(dest)
            elif previous != source:
                raise SystemExit(f"two libraries share the name {name}: {previous} and {source}")
            new = f"@loader_path/{name}" if current.parent == libdir else f"@loader_path/lib/{name}"
            if dep != new:
                run(["install_name_tool", "-change", dep, new, str(current)])

    for name in copied:
        dest = libdir / name
        run(["install_name_tool", "-id", f"@loader_path/{name}", str(dest)])
        add_rpath(dest, "@loader_path")
    add_rpath(binary, "@loader_path/lib")
    add_rpath(binary, "@loader_path")

    for path in [binary, *[libdir / name for name in copied]]:
        run(["codesign", "--force", "--sign", "-", str(path)])
        for dep in otool_deps(path):
            if dep.startswith(("/opt/homebrew/", "/usr/local/")):
                raise SystemExit(f"{path} still links {dep}")
    print(f"vendored {len(copied)} libraries for {binary.name} into {libdir}")


if __name__ == "__main__":
    try:
        main()
    except subprocess.CalledProcessError as exc:
        print(exc, file=sys.stderr)
        sys.exit(1)

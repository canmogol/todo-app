#!/usr/bin/env python3
"""Fails when a dependency manifest has no lockfile next to it, or names a version that can float.

| Manifest | Needs |
| --- | --- |
| package.json | package-lock.json, npm-shrinkwrap.json, pnpm-lock.yaml, yarn.lock or bun.lock, here or above |
| go.mod with a require | go.sum in the same folder |
| Cargo.toml | Cargo.lock here or in a folder above (the workspace root) |
| pom.xml | no version ranges ([1.0,2.0) and the like), no LATEST or RELEASE |

A lockfile fixes every transitive version, so a build today and a build next month resolve the same code.
Folders that hold downloaded or built files (node_modules, target, dist, build, vendor, .git, .venv) are skipped.

Usage: python3 -I scripts/check_lockfiles.py [ROOT]
"""
import os
import re
import sys

SKIP = {".git", "node_modules", "target", "dist", "build", "vendor", ".venv", "__pycache__", ".gradle"}
NPM_LOCKS = ("package-lock.json", "npm-shrinkwrap.json", "pnpm-lock.yaml", "yarn.lock", "bun.lock")
MAVEN_FLOAT = re.compile(r"<version>\s*(?:[\[(][^<]*|LATEST|RELEASE)\s*</version>")


def lock_above(root, folder, names):
    """Whether one of names is in folder or any folder above it, up to root."""
    root = os.path.abspath(root)
    folder = os.path.abspath(folder)
    while True:
        if any(os.path.isfile(os.path.join(folder, n)) for n in names):
            return True
        if folder == root or os.path.dirname(folder) == folder:
            return False
        folder = os.path.dirname(folder)


def problems(root):
    found = []
    for folder, dirs, names in os.walk(root):
        dirs[:] = sorted(d for d in dirs if d not in SKIP)
        rel = os.path.relpath(folder, root)

        def where(name, rel=rel):
            return name if rel == "." else os.path.join(rel, name)

        if "package.json" in names and not lock_above(root, folder, NPM_LOCKS):
            found.append(f"{where('package.json')}: no lockfile ({', '.join(NPM_LOCKS)}) here or above")
        if "go.mod" in names and "go.sum" not in names:
            with open(os.path.join(folder, "go.mod"), encoding="utf-8") as f:
                if re.search(r"^require\b", f.read(), re.MULTILINE):
                    found.append(f"{where('go.mod')}: has requirements but no go.sum")
        if "Cargo.toml" in names and not lock_above(root, folder, ("Cargo.lock",)):
            found.append(f"{where('Cargo.toml')}: no Cargo.lock here or above")
        if "pom.xml" in names:
            with open(os.path.join(folder, "pom.xml"), encoding="utf-8") as f:
                for n, line in enumerate(f, 1):
                    if MAVEN_FLOAT.search(line):
                        found.append(f"{where('pom.xml')}:{n}: a version range or LATEST/RELEASE can float")
    return found


def main(argv):
    root = argv[1] if len(argv) > 1 else "."
    found = problems(root)
    for p in found:
        print(p)
    if found:
        print(f"check_lockfiles: {len(found)} problems; commit the lockfile, pin the version", file=sys.stderr)
        return 1
    print("check_lockfiles: every manifest has its lockfile and fixed versions")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))

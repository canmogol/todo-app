#!/usr/bin/env python3
"""Fails when `.github/required-checks` names a check that no pull-request workflow runs.

Branch protection (`scripts/protect_branch.py`) requires every name in that file. A name GitHub never reports keeps
every pull request waiting, so each name must be a job's `name:` (or its id, when it has no name) in a workflow under
`.github/workflows/` that runs on `pull_request` with no `paths:` or `paths-ignore:` under `on.pull_request` (a
step's `paths:` or a `push:` filter doesn't count). Job names built from `${{ }}` expressions are skipped: their
checks carry the expanded name.

Usage: python3 -I scripts/check_required_checks.py [ROOT]
"""
import os
import re
import sys

JOB = re.compile(r"^  ([A-Za-z0-9_-]+):\s*$")
NAME = re.compile(r"^    name:\s*(.+?)\s*$")


def job_names(text):
    names, in_jobs, job, named = [], False, None, False
    for line in text.splitlines():
        if re.match(r"^\S", line):
            if job and not named:
                names.append(job)
            in_jobs, job, named = line.rstrip() == "jobs:", None, False
            continue
        if not in_jobs:
            continue
        m = JOB.match(line)
        if m:
            if job and not named:
                names.append(job)
            job, named = m.group(1), False
            continue
        m = NAME.match(line)
        if job and m and not named:
            named = True
            names.append(m.group(1).strip("'\""))
    if job and not named:
        names.append(job)
    return [n for n in names if "${{" not in n]


def triggers(text):
    """The workflow's top-level `on:` block, without the rest (a step's `paths:` is no trigger filter)."""
    m = re.search(r"^[\"']?on[\"']?\s*:(.*?)(?=^[^\s#]|\Z)", text, re.MULTILINE | re.DOTALL)
    return m.group(1) if m else ""


def pr_filtered(on):
    """Whether the `pull_request` trigger in an `on:` block has a paths filter (one under `push:` doesn't count)."""
    m = re.search(r"^( *)pull_request\s*:[^\n]*\n((?:\1 +\S[^\n]*\n|\s*\n)*)", on + "\n", re.MULTILINE)
    return bool(m and re.search(r"^\s*paths(-ignore)?\s*:", m.group(2), re.MULTILINE))


def pr_checks(root):
    folder = os.path.join(root, ".github", "workflows")
    found = set()
    for name in sorted(os.listdir(folder)) if os.path.isdir(folder) else []:
        if not name.endswith((".yml", ".yaml")):
            continue
        with open(os.path.join(folder, name), encoding="utf-8") as f:
            text = f.read()
        on = triggers(text)
        if re.search(r"^\s*pull_request\s*:", on, re.MULTILINE) and not pr_filtered(on):
            found.update(job_names(text))
    return found


def problems(root):
    path = os.path.join(root, ".github", "required-checks")
    try:
        with open(path, encoding="utf-8") as f:
            wanted = [s.strip() for s in f if s.strip() and not s.lstrip().startswith("#")]
    except OSError:
        return [".github/required-checks: missing"]
    if not wanted:
        return [".github/required-checks: names no checks"]
    have = pr_checks(root)
    return [f".github/required-checks: {n!r} is no job of a pull-request workflow without a paths filter"
            for n in wanted if n not in have]


def main(argv):
    root = argv[1] if len(argv) > 1 else "."
    found = problems(root)
    for p in found:
        print(p)
    if found:
        print(f"check_required_checks: {len(found)} problems", file=sys.stderr)
        return 1
    print("check_required_checks: every required check is a pull-request job")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))

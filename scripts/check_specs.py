#!/usr/bin/env python3
"""Checks every spec folder against the spec flow in AGENTS.md, so a broken trace is found by a tool, not a reviewer.

For each specs/NNN-<slug>/ (000-template is checked for its files only):

1. spec.md, plan.md and tasks.md exist, and the number is used once.
2. spec.md has a `Status: <value> · ...` line and at least one acceptance criterion row (`| AC-NN | ... |`).
3. Every AC is named by a task line (`- [ ] T### ... (AC-NN)`) and by a row of the Traceability table; tasks and the
   table name no AC the spec lacks. `AC-01 to AC-04` counts as AC-01, AC-02, AC-03 and AC-04.
4. plan.md has a `## Constitution check` table with a row for every article in product/constitution.md's check
   table, and every row's last cell is filled and isn't `No`.
5. A spec whose status is Done has no open task but "CI green", which is ticked once CI has passed on the PR.

Usage: python3 -I scripts/check_specs.py [ROOT]
"""
import os
import re
import sys

FOLDER = re.compile(r"^(\d{3})-[a-z0-9]+(?:-[a-z0-9]+)*$")
STATUS = re.compile(r"^Status:\s*([^·]+?)\s*(?:·|$)", re.MULTILINE)
AC_ROW = re.compile(r"^\|\s*(AC-\d+)\s*\|", re.MULTILINE)
TASK = re.compile(r"^- \[([ xX])\] (T\d{3})\b(.*)$", re.MULTILINE)
AC_RANGE = re.compile(r"AC-(\d+)\s*(?:to|\u2013|-|\.\.)\s*AC-(\d+)")
AC_REF = re.compile(r"AC-(\d+)")
FILES = ("spec.md", "plan.md", "tasks.md")


def read(path):
    with open(path, encoding="utf-8") as f:
        return f.read()


def section(text, title):
    """The lines under `## title` up to the next `## ` heading."""
    out, inside = [], False
    for line in text.splitlines():
        if line.startswith("## "):
            inside = line[3:].strip().lower() == title.lower()
            continue
        if inside:
            out.append(line)
    return out


def table_rows(lines):
    """Data rows of the first Markdown table in lines, as lists of stripped cells."""
    rows, seen_header = [], False
    for line in lines:
        s = line.strip()
        if not s.startswith("|"):
            if rows or seen_header:
                break
            continue
        cells = [c.strip() for c in s.strip("|").split("|")]
        if not seen_header:
            seen_header = True
            continue
        if all(re.fullmatch(r":?-{3,}:?", c) for c in cells if c):
            continue
        rows.append(cells)
    return rows


def width(n):
    return f"AC-{n:02d}"


def ac_refs(text):
    refs = set()
    for a, b in AC_RANGE.findall(text):
        refs.update(width(n) for n in range(int(a), int(b) + 1))
    refs.update(width(int(n)) for n in AC_REF.findall(text))
    return refs


def articles(root):
    path = os.path.join(root, "product", "constitution.md")
    if not os.path.isfile(path):
        return None
    return [row[0].split()[0] for row in table_rows(section(read(path), "Constitution check")) if row and row[0]]


def check_spec(folder, name, required):
    errors = []
    spec, plan, tasks = (read(os.path.join(folder, f)) for f in FILES)

    status = STATUS.search(spec)
    if not status:
        errors.append(f"{name}/spec.md: no `Status: <value> · ...` line")
    acs = [width(int(a[3:])) for a in AC_ROW.findall("\n".join(section(spec, "Acceptance criteria")))]
    if not acs:
        errors.append(f"{name}/spec.md: no acceptance criteria rows (| AC-NN | ... |)")
    if len(acs) != len(set(acs)):
        errors.append(f"{name}/spec.md: an acceptance criterion ID is used twice")
    acs = set(acs)

    task_lines = TASK.findall(tasks)
    ids = [t[1] for t in task_lines]
    if not task_lines:
        errors.append(f"{name}/tasks.md: no tasks (- [ ] T### ... (AC-NN))")
    if len(ids) != len(set(ids)):
        errors.append(f"{name}/tasks.md: a task ID is used twice")
    in_tasks = set()
    for _, tid, text in task_lines:
        refs = ac_refs(text)
        if not refs:
            errors.append(f"{name}/tasks.md: {tid} names no acceptance criterion")
        in_tasks |= refs
    trace = set()
    for row in table_rows(section(tasks, "Traceability")):
        trace |= ac_refs(row[0])
    for ac in sorted(acs - in_tasks):
        errors.append(f"{name}: {ac} is not named by any task")
    for ac in sorted(acs - trace):
        errors.append(f"{name}: {ac} is missing from the Traceability table")
    for ac in sorted((in_tasks | trace) - acs):
        errors.append(f"{name}: tasks name {ac}, which spec.md doesn't have")

    rows = table_rows(section(plan, "Constitution check"))
    if not rows:
        errors.append(f"{name}/plan.md: no `## Constitution check` table")
    answered = {}
    for row in rows:
        if row and row[0]:
            answered[row[0].split()[0]] = row[-1] if len(row) > 1 else ""
    for article in required or []:
        if article not in answered:
            errors.append(f"{name}/plan.md: constitution article {article} is not answered")
    for article, verdict in answered.items():
        if not verdict:
            errors.append(f"{name}/plan.md: constitution article {article} has no Pass value")
        elif verdict.lower().startswith("no"):
            errors.append(f"{name}/plan.md: constitution article {article} fails ({verdict}); raise it with the user")

    if status and status.group(1).strip().lower() == "done":
        for mark, tid, text in task_lines:
            if mark == " " and not text.strip().lower().startswith("ci green"):
                errors.append(f"{name}: status is Done but {tid} is open")
    return errors


def main(argv):
    root = argv[1] if len(argv) > 1 else "."
    specs = os.path.join(root, "specs")
    if not os.path.isdir(specs):
        print(f"check_specs: no specs/ folder under {root}", file=sys.stderr)
        return 2
    required = articles(root)
    errors = []
    if required is None:
        errors.append("product/constitution.md is missing")
    elif not required:
        errors.append("product/constitution.md: no `## Constitution check` table")
    numbers = {}
    checked = 0
    for name in sorted(os.listdir(specs)):
        folder = os.path.join(specs, name)
        if not os.path.isdir(folder):
            continue
        m = FOLDER.match(name)
        if not m:
            errors.append(f"specs/{name}: folder name is not NNN-<slug> (lower case, digits and dashes)")
            continue
        if m.group(1) in numbers:
            errors.append(f"specs/{name}: number {m.group(1)} is also used by specs/{numbers[m.group(1)]}")
        numbers[m.group(1)] = name
        missing = [f for f in FILES if not os.path.isfile(os.path.join(folder, f))]
        if missing:
            errors.append(f"specs/{name}: missing {', '.join(missing)}")
            continue
        if m.group(1) != "000":
            errors += check_spec(folder, f"specs/{name}", required)
            checked += 1
    for e in errors:
        print(e)
    if errors:
        print(f"check_specs: {len(errors)} problems; see AGENTS.md (The spec flow)", file=sys.stderr)
        return 1
    print(f"check_specs: {checked} specs trace every acceptance criterion and pass the constitution check")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))

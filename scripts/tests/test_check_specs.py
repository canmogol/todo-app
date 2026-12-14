"""Cases for scripts/check_specs.py."""
import tempfile
import unittest

from support import run_script, write_tree

CONSTITUTION = """# X — Constitution

## Constitution check

| Article | Question | Pass? |
| --- | --- | --- |
| I | Spec first? | |
| II | Tested? | |
"""

SPEC = """# Spec 001 — Thing

Status: {status} · Phase: 1 · Created: 2026-01-01

## Acceptance criteria

| ID | Criterion |
| --- | --- |
| AC-01 | One |
| AC-02 | Two |
| AC-03 | Three |
"""

PLAN = """# Plan 001 — Thing

## Constitution check

| Article | Answer | Pass |
| --- | --- | --- |
| I Spec first | This spec | {one} |
| II Tested | Unit tests | Yes |
"""

TASKS = """# Tasks 001 — Thing

## Group 1 — All
- [x] T001 First (AC-01)
- [{open}] T002 Rest (AC-02 to AC-03)

## Traceability

| AC | Tasks |
| --- | --- |
| AC-01 | T001 |
| AC-02 to AC-03 | T002 |
"""


def tree(status="Draft", one="Yes", open_mark=" ", spec=None, plan=None, tasks=None):
    return {
        "product/constitution.md": CONSTITUTION,
        "specs/000-template/spec.md": "x", "specs/000-template/plan.md": "x", "specs/000-template/tasks.md": "x",
        "specs/001-thing/spec.md": spec or SPEC.format(status=status),
        "specs/001-thing/plan.md": plan or PLAN.format(one=one),
        "specs/001-thing/tasks.md": tasks or TASKS.format(open=open_mark),
    }


def run(files):
    with tempfile.TemporaryDirectory() as root:
        write_tree(root, files)
        return run_script("check_specs.py", [root])


class CheckSpecsTest(unittest.TestCase):
    def test_a_traced_spec_passes(self):
        code, out = run(tree())
        self.assertEqual(0, code, out)
        self.assertIn("1 specs", out)

    def test_an_ac_without_a_task_fails(self):
        code, out = run(tree(tasks=TASKS.format(open=" ").replace("(AC-02 to AC-03)", "(AC-02)")))
        self.assertEqual(1, code, out)
        self.assertIn("AC-03 is not named by any task", out)

    def test_an_ac_missing_from_the_traceability_table_fails(self):
        code, out = run(tree(tasks=TASKS.format(open=" ").replace("| AC-01 | T001 |\n", "")))
        self.assertEqual(1, code, out)
        self.assertIn("AC-01 is missing from the Traceability table", out)

    def test_a_task_naming_an_unknown_ac_fails(self):
        code, out = run(tree(tasks=TASKS.format(open=" ").replace("First (AC-01)", "First (AC-01, AC-09)")))
        self.assertEqual(1, code, out)
        self.assertIn("AC-09, which spec.md doesn't have", out)

    def test_a_task_without_an_ac_fails(self):
        code, out = run(tree(tasks=TASKS.format(open=" ").replace("First (AC-01)", "First")))
        self.assertEqual(1, code, out)
        self.assertIn("T001 names no acceptance criterion", out)

    def test_an_unanswered_or_failing_article_fails(self):
        code, out = run(tree(status="In progress", one=""))
        self.assertEqual(1, code, out)
        self.assertIn("article I has no Pass value", out)
        code, out = run(tree(one="No"))
        self.assertIn("article I fails", out)
        code, out = run(tree(plan=PLAN.format(one="Yes").replace("| II Tested | Unit tests | Yes |\n", "")))
        self.assertIn("article II is not answered", out)

    def test_only_yes_a_dash_or_an_exception_passes_past_draft(self):
        for good in ("Yes", "\u2014", "Exception (no network in CI)"):
            with self.subTest(good=good):
                code, out = run(tree(status="In progress", one=good))
                self.assertEqual(0, code, out)
        for bad in ("Pending", "TBD", "?", "Maybe", "Exception", "Exception ()"):
            with self.subTest(bad=bad):
                code, out = run(tree(status="In progress", one=bad))
                self.assertEqual(1, code, out)
                self.assertIn(f"article I has Pass {bad!r}; want Yes", out)

    def test_a_draft_may_leave_a_pass_open_but_not_fail(self):
        for open_value in ("", "Pending", "TBD"):
            with self.subTest(value=open_value):
                code, out = run(tree(status="Draft", one=open_value))
                self.assertEqual(0, code, out)
        code, out = run(tree(status="Draft", one="No"))
        self.assertEqual(1, code, out)
        self.assertIn("article I fails", out)

    def test_a_draft_needs_only_its_spec(self):
        files = tree(status="Draft")
        del files["specs/001-thing/plan.md"]
        del files["specs/001-thing/tasks.md"]
        code, out = run(files)
        self.assertEqual(0, code, out)
        self.assertIn("1 specs", out)
        files["specs/001-thing/spec.md"] = "# Spec 001\n\nStatus: Draft\n\n## Acceptance criteria\n\nNone yet.\n"
        code, out = run(files)
        self.assertEqual(1, code, out)
        self.assertIn("no acceptance criteria rows", out)
        files["specs/001-thing/spec.md"] = SPEC.format(status="In progress")
        code, out = run(files)
        self.assertEqual(1, code, out)
        self.assertIn("specs/001-thing: missing plan.md, tasks.md", out)

    def test_ready_needs_only_its_spec_like_a_draft(self):
        files = tree(status="Ready")
        del files["specs/001-thing/plan.md"]
        del files["specs/001-thing/tasks.md"]
        code, out = run(files)
        self.assertEqual(0, code, out)
        code, out = run(tree(status="Ready", one="Pending"))
        self.assertEqual(0, code, out)
        code, out = run(tree(status="Ready", one="No"))
        self.assertEqual(1, code, out)
        self.assertIn("article I fails", out)

    def test_only_the_four_statuses_are_accepted(self):
        for good in ("Draft", "Ready", "In progress", "Done", "in progress"):
            with self.subTest(good=good):
                code, out = run(tree(status=good, open_mark="x"))
                self.assertEqual(0, code, out)
        for bad in ("Dnoe", "Finished", "In Review", "Ready?", "Draft-ish"):
            with self.subTest(bad=bad):
                files = tree(status=bad, open_mark="x")
                del files["specs/001-thing/plan.md"]
                code, out = run(files)
                self.assertEqual(1, code, out)
                self.assertIn(f"status {bad!r} is not Draft, Ready, In progress or Done", out)

    def test_done_with_an_open_task_fails(self):
        code, out = run(tree(status="Done"))
        self.assertEqual(1, code, out)
        self.assertIn("status is Done but T002 is open", out)
        self.assertEqual(0, run(tree(status="Done", open_mark="x"))[0])

    def test_done_with_only_ci_green_open_passes(self):
        tasks = TASKS.format(open="x") + "- [ ] T003 CI green (AC-01)\n"
        code, out = run(tree(status="Done", tasks=tasks))
        self.assertEqual(0, code, out)

    def test_missing_files_names_and_numbers_fail(self):
        files = tree(status="Done")
        del files["specs/001-thing/plan.md"]
        files["specs/Bad_Name/spec.md"] = "x"
        files["specs/000-other/spec.md"] = "x"
        files["specs/000-other/plan.md"] = "x"
        files["specs/000-other/tasks.md"] = "x"
        code, out = run(files)
        self.assertEqual(1, code, out)
        self.assertIn("specs/001-thing: missing plan.md", out)
        self.assertIn("specs/Bad_Name: folder name", out)
        self.assertIn("number 000 is also used", out)

    def test_no_status_line_or_acs_fails(self):
        code, out = run(tree(spec="# Spec 001\n\n## Acceptance criteria\n\nNone yet.\n"))
        self.assertEqual(1, code, out)
        self.assertIn("no `Status:", out)
        self.assertIn("no acceptance criteria rows", out)

    def test_no_constitution_fails(self):
        files = tree()
        del files["product/constitution.md"]
        code, out = run(files)
        self.assertEqual(1, code, out)
        self.assertIn("product/constitution.md is missing", out)


if __name__ == "__main__":
    unittest.main()

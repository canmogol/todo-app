"""Cases for scripts/protect_branch.py, run against a stand-in `gh` that records its arguments and input."""
import json
import os
import shutil
import subprocess
import sys
import tempfile
import unittest

from support import SCRIPTS, write_tree

FAKE_GH = """#!/bin/sh
printf '%s\\n' "$*" >> "$GH_LOG"
if [ "$2" = "--method" ]; then cat > "$GH_BODY"; exit "${GH_EXIT:-0}"; fi
echo '{"checks":["common","backend"]}'
"""


class ProtectBranchTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.mkdtemp()
        self.project = os.path.join(self.tmp, "project")
        bin_dir = os.path.join(self.tmp, "bin")
        write_tree(self.project, {".github/required-checks": "# comment\ncommon\n\nbackend\ncommon\n"})
        os.makedirs(os.path.join(self.project, "scripts"))
        shutil.copy2(os.path.join(SCRIPTS, "protect_branch.py"), os.path.join(self.project, "scripts"))
        write_tree(bin_dir, {"gh": FAKE_GH})
        os.chmod(os.path.join(bin_dir, "gh"), 0o755)
        self.log = os.path.join(self.tmp, "gh.log")
        self.body = os.path.join(self.tmp, "body.json")
        self.env = {"PATH": bin_dir + os.pathsep + os.environ.get("PATH", ""), "GH_LOG": self.log,
                    "GH_BODY": self.body}

    def tearDown(self):
        shutil.rmtree(self.tmp)

    def run_it(self, *args, **env):
        p = subprocess.run([sys.executable, "-I", os.path.join(self.project, "scripts", "protect_branch.py"), *args],
                           capture_output=True, text=True, check=False, env={**self.env, **env})
        return p.returncode, p.stdout + p.stderr

    def calls(self):
        if not os.path.exists(self.log):
            return []
        with open(self.log, encoding="utf-8") as f:
            return f.read().splitlines()

    def test_it_requires_a_pr_the_checks_and_no_force_push_or_deletion(self):
        code, out = self.run_it("--branch", "master")
        self.assertEqual(0, code, out)
        calls = self.calls()
        self.assertEqual(2, len(calls), calls)
        self.assertTrue(calls[0].startswith("api --method PUT -H Accept: application/vnd.github+json "
                                            "repos/{owner}/{repo}/branches/master/protection --input -"), calls[0])
        self.assertTrue(calls[1].startswith("api repos/{owner}/{repo}/branches/master/protection --jq"), calls[1])
        with open(self.body, encoding="utf-8") as f:
            sent = json.load(f)
        self.assertEqual([{"context": "common"}, {"context": "backend"}], sent["required_status_checks"]["checks"])
        self.assertFalse(sent["required_status_checks"]["strict"])
        self.assertEqual(0, sent["required_pull_request_reviews"]["required_approving_review_count"])
        self.assertIs(False, sent["allow_force_pushes"])
        self.assertIs(False, sent["allow_deletions"])
        self.assertIs(True, sent["enforce_admins"])
        self.assertIn('"backend"', out)

    def test_repo_and_approvals_are_passed_on(self):
        self.assertEqual(0, self.run_it("--repo", "acme/todo", "--branch", "main", "--approvals", "1")[0])
        self.assertIn("repos/acme/todo/branches/main/protection", self.calls()[0])
        with open(self.body, encoding="utf-8") as f:
            self.assertEqual(1, json.load(f)["required_pull_request_reviews"]["required_approving_review_count"])

    def test_dry_run_prints_the_calls_and_calls_nothing(self):
        code, out = self.run_it("--branch", "master", "--dry-run")
        self.assertEqual(0, code, out)
        self.assertEqual([], self.calls())
        self.assertIn("gh api --method PUT", out)
        self.assertIn("'repos/{owner}/{repo}/branches/master/protection' --input - <<'JSON'", out)
        self.assertIn('"allow_force_pushes": false', out)
        self.assertIn('"context": "backend"', out)

    def test_a_refusal_from_github_stops_it(self):
        code, out = self.run_it("--branch", "master", GH_EXIT="1")
        self.assertEqual(1, code, out)
        self.assertEqual(1, len(self.calls()))
        self.assertIn("GitHub refused", out)

    def test_bad_input_is_refused_before_any_call(self):
        for args in (["--repo", "not a repo"], ["--branch", "a b"], ["--branch", "x/../y"]):
            self.assertEqual(2, self.run_it(*args)[0], args)
        write_tree(self.project, {".github/required-checks": "# none\n"})
        code, out = self.run_it("--branch", "master")
        self.assertEqual(2, code)
        self.assertIn("names no checks", out)
        os.remove(os.path.join(self.project, ".github", "required-checks"))
        self.assertEqual(2, self.run_it("--branch", "master")[0])
        self.assertEqual([], self.calls())

    def test_the_header_says_a_developer_runs_it(self):
        with open(os.path.join(SCRIPTS, "protect_branch.py"), encoding="utf-8") as f:
            self.assertIn("A developer runs this, never an agent", f.read())


if __name__ == "__main__":
    unittest.main()

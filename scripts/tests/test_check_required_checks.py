"""Cases for scripts/check_required_checks.py."""
import tempfile
import unittest

from support import run_script, write_tree

CI = """name: ci
on:
  pull_request:
jobs:
  common:
    name: common
    runs-on: ubuntu-24.04
    steps:
      - name: not a job
        run: "true"
  lint:
    runs-on: ubuntu-24.04
  build:
    name: build (${{ matrix.x }})
    runs-on: ubuntu-24.04
"""
NIGHTLY = """name: nightly
on:
  schedule:
    - cron: "0 3 * * *"
  pull_request:
    paths: ["go.sum"]
jobs:
  deps:
    name: deps
"""

# A step's paths: (here a CodeQL config) is no trigger filter.
STEP_PATHS = """name: web
on:
  pull_request:
jobs:
  web:
    name: web
    steps:
      - uses: github/codeql-action/init@0000000000000000000000000000000000000000 # v1.0.0
        with:
          config: |
            paths:
              - web
"""

# A paths filter on push leaves pull requests unfiltered; one on pull_request filters them.
PUSH_PATHS = """name: build
on:
  push:
    paths: ["src/**"]
  pull_request:
    types: [opened]
  schedule:
    - cron: "0 3 * * *"
jobs:
  build:
    name: build
"""


def check(tree):
    with tempfile.TemporaryDirectory() as root:
        write_tree(root, tree)
        return run_script("check_required_checks.py", [root])


class CheckRequiredChecksTest(unittest.TestCase):
    def test_names_and_ids_of_pull_request_jobs_pass(self):
        code, out = check({".github/workflows/ci.yml": CI, ".github/required-checks": "# x\ncommon\nlint\n"})
        self.assertEqual(0, code, out)

    def test_unknown_step_matrix_and_filtered_names_fail(self):
        code, out = check({".github/workflows/ci.yml": CI, ".github/workflows/nightly.yml": NIGHTLY,
                           ".github/required-checks": "common\nnot a job\nbuild (${{ matrix.x }})\ndeps\n"})
        self.assertEqual(1, code, out)
        for name in ("'not a job'", "'deps'", "matrix"):
            self.assertIn(name, out)
        self.assertNotIn("'common'", out)

    def test_a_paths_key_outside_the_triggers_is_no_filter(self):
        code, out = check({".github/workflows/web.yml": STEP_PATHS, ".github/required-checks": "web\n"})
        self.assertEqual(0, code, out)

    def test_only_a_pull_request_paths_filter_counts(self):
        code, out = check({".github/workflows/build.yml": PUSH_PATHS, ".github/required-checks": "build\n"})
        self.assertEqual(0, code, out)
        filtered = PUSH_PATHS.replace("    types: [opened]", "    paths-ignore: [docs/**]")
        code, out = check({".github/workflows/build.yml": filtered, ".github/required-checks": "build\n"})
        self.assertEqual(1, code, out)

    def test_a_missing_or_empty_file_fails(self):
        self.assertIn("missing", check({".github/workflows/ci.yml": CI})[1])
        self.assertIn("names no checks", check({".github/workflows/ci.yml": CI, ".github/required-checks": "#\n"})[1])


if __name__ == "__main__":
    unittest.main()

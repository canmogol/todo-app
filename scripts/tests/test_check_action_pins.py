"""Cases for scripts/check_action_pins.py."""
import tempfile
import unittest

from support import run_script, write_tree

SHA = "3d3c42e5aac5ba805825da76410c181273ba90b1"


def run(tree):
    with tempfile.TemporaryDirectory() as root:
        write_tree(root, tree)
        return run_script("check_action_pins.py", [root])


def steps(*uses):
    return "jobs:\n  a:\n    steps:\n" + "".join(f"      - uses: {u}\n" for u in uses)


class CheckActionPinsTest(unittest.TestCase):
    def test_a_sha_with_a_version_comment_passes(self):
        code, out = run({".github/workflows/ci.yml": steps(f"actions/checkout@{SHA} # v7.0.1")})
        self.assertEqual(0, code, out)

    def test_local_actions_and_reusable_workflows_are_exempt(self):
        code, out = run({".github/workflows/ci.yml": steps("./.github/actions/setup")
                         + "  b:\n    uses: ./.github/workflows/build.yml\n"})
        self.assertEqual(0, code, out)

    def test_a_tag_fails_with_file_and_line(self):
        code, out = run({".github/workflows/ci.yml": steps(f"actions/checkout@{SHA} # v7.0.1", "actions/cache@v4")})
        self.assertEqual(1, code, out)
        self.assertIn(".github/workflows/ci.yml:5: actions/cache@v4 is not pinned", out)

    def test_short_upper_case_and_missing_refs_fail(self):
        code, out = run({".github/workflows/ci.yml": steps(
            "actions/checkout@3d3c42e # v7.0.1", f"actions/checkout@{SHA.upper()} # v7.0.1", "actions/checkout # v7")})
        self.assertEqual(1, code, out)
        self.assertEqual(3, out.count("is not pinned"), out)

    def test_a_missing_or_wrong_release_comment_fails(self):
        workflow = steps(f"actions/checkout@{SHA}", f"actions/checkout@{SHA} # main")
        code, out = run({".github/workflows/ci.yml": workflow})
        self.assertEqual(1, code, out)
        self.assertEqual(2, out.count("needs its release as a comment"), out)

    def test_composite_actions_and_yaml_files_are_read(self):
        code, out = run({
            ".github/workflows/ci.yaml": steps("actions/setup-go@v5"),
            ".github/actions/setup/action.yml": "runs:\n  using: composite\n  steps:\n    - uses: actions/cache@v4\n",
        })
        self.assertEqual(1, code, out)
        self.assertIn("ci.yaml:4", out)
        self.assertIn("action.yml:4", out)

    def test_docker_images_need_a_digest(self):
        code, out = run({".github/workflows/ci.yml": steps("docker://alpine:3", "docker://alpine@sha256:" + "a" * 64)})
        self.assertEqual(1, code, out)
        self.assertEqual(1, out.count("image digest"), out)

    def test_no_workflows_is_an_error(self):
        code, out = run({"README.md": "x\n"})
        self.assertEqual(2, code, out)


if __name__ == "__main__":
    unittest.main()

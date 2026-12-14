"""Cases for scripts/check_lockfiles.py."""
import tempfile
import unittest

from support import run_script, write_tree


def run(tree):
    with tempfile.TemporaryDirectory() as root:
        write_tree(root, tree)
        return run_script("check_lockfiles.py", [root])


class CheckLockfilesTest(unittest.TestCase):
    def test_no_manifests_passes(self):
        self.assertEqual(0, run({"README.md": "x\n"})[0])

    def test_package_json_needs_a_lockfile(self):
        code, out = run({"frontend/package.json": "{}"})
        self.assertEqual(1, code, out)
        self.assertIn("frontend/package.json: no lockfile", out)
        self.assertEqual(0, run({"frontend/package.json": "{}", "frontend/package-lock.json": "{}"})[0])

    def test_a_workspace_lockfile_above_counts(self):
        code, out = run({"package.json": "{}", "pnpm-lock.yaml": "", "packages/a/package.json": "{}"})
        self.assertEqual(0, code, out)

    def test_node_modules_is_skipped(self):
        code, out = run({"package.json": "{}", "package-lock.json": "{}", "node_modules/x/package.json": "{}"})
        self.assertEqual(0, code, out)

    def test_go_mod_with_requirements_needs_go_sum(self):
        self.assertEqual(0, run({"cli/go.mod": "module x\n\ngo 1.24\n"})[0])
        code, out = run({"cli/go.mod": "module x\n\nrequire example.com/y v1.0.0\n"})
        self.assertEqual(1, code, out)
        self.assertIn("cli/go.mod: has requirements but no go.sum", out)
        self.assertEqual(0, run({"cli/go.mod": "module x\nrequire (\n)\n", "cli/go.sum": ""})[0])

    def test_cargo_needs_a_lock_here_or_in_the_workspace(self):
        code, out = run({"cli/Cargo.toml": "[package]\n"})
        self.assertEqual(1, code, out)
        self.assertEqual(0, run({"Cargo.toml": "[workspace]\n", "Cargo.lock": "", "cli/Cargo.toml": "[package]\n"})[0])

    def test_maven_version_ranges_and_latest_fail(self):
        pom = ("<project>\n<version>1.0.0-SNAPSHOT</version>\n<version>[1.0,2.0)</version>\n"
               "<version>LATEST</version>\n</project>\n")
        code, out = run({"backend/pom.xml": pom})
        self.assertEqual(1, code, out)
        self.assertIn("backend/pom.xml:3:", out)
        self.assertIn("backend/pom.xml:4:", out)
        self.assertNotIn("pom.xml:2:", out)


if __name__ == "__main__":
    unittest.main()

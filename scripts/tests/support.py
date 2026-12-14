"""Helpers shared by the script tests: build a small tree in a temp folder and run a script on it as a process."""
import os
import subprocess
import sys

SCRIPTS = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def write_tree(root, tree):
    for name, text in tree.items():
        path = os.path.join(root, name)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "w", encoding="utf-8") as f:
            f.write(text)


def run_script(script, args, cwd=None, stdin=None, env=None):
    p = subprocess.run(
        [sys.executable, "-I", os.path.join(SCRIPTS, script), *args],
        capture_output=True, text=True, check=False, cwd=cwd, input=stdin, env=env,
    )
    return p.returncode, p.stdout + p.stderr


def git(cwd, *args):
    subprocess.run(["git", *args], cwd=cwd, check=True, capture_output=True, text=True)


def git_repo(root, branch="main"):
    git(root, "init", "-q", "-b", branch)
    git(root, "config", "user.name", "Test")
    git(root, "config", "user.email", "test@example.invalid")
    git(root, "config", "commit.gpgsign", "false")

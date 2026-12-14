package main

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// These tests build the binary once and run it, so they see what a user sees: the help texts (golden files in
// testdata/golden/), the version, and the exit codes. `go test . -update` rewrites the golden files.
var update = flag.Bool("update", false, "rewrite the golden files")

var binary string

func TestMain(m *testing.M) {
	flag.Parse()
	dir, err := os.MkdirTemp("", "cli-test")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, name)
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

func runBinary(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := exec.Command(binary, args...)
	cmd.Stdout, cmd.Stderr = &out, &errOut
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0, out.String(), errOut.String()
	case errors.As(err, &exit):
		return exit.ExitCode(), out.String(), errOut.String()
	default:
		t.Fatal(err)
		return 0, "", ""
	}
}

func TestHelpMatchesTheGoldenFiles(t *testing.T) {
	for file, args := range map[string][]string{"help.txt": {"--help"}, "hello-help.txt": {"hello", "--help"}} {
		code, out, _ := runBinary(t, args...)
		path := filepath.Join("testdata", "golden", file)
		if *update {
			if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if code != 0 || out != string(want) {
			t.Errorf("%q: exit %d, output differs from %s:\n%s", args, code, path, out)
		}
	}
}

func TestVersionComesFromTheVersionFile(t *testing.T) {
	code, out, _ := runBinary(t, "--version")
	if want := name + " " + strings.TrimSpace(version) + "\n"; code != 0 || out != want {
		t.Fatalf("got %d %q, want %q", code, out, want)
	}
}

func TestExitCodes(t *testing.T) {
	for _, c := range []struct {
		code int
		args []string
	}{
		{0, []string{"hello", "--name", "Ada"}},
		{2, []string{}},
		{2, []string{"hello"}},
		{2, []string{"--no-such-flag"}},
		{2, []string{"no-such-command"}},
	} {
		if code, _, _ := runBinary(t, c.args...); code != c.code {
			t.Errorf("%q: exit %d, want %d", c.args, code, c.code)
		}
	}
}

func TestAnUnwritableStdoutExitsOne(t *testing.T) {
	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Skip("no /dev/full here")
	}
	defer full.Close()
	cmd := exec.Command(binary, "hello", "--name", "Ada")
	cmd.Stdout = full
	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("got %v, want exit 1", err)
	}
}

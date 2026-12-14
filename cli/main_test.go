package main

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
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

// helpFiles are the golden help texts: the root's and each command's.
var helpFiles = map[string][]string{
	"help.txt": {"--help"}, "add-help.txt": {"add", "--help"}, "list-help.txt": {"list", "--help"},
	"done-help.txt": {"done", "--help"}, "undo-help.txt": {"undo", "--help"}, "rm-help.txt": {"rm", "--help"},
}

func TestHelpMatchesTheGoldenFiles(t *testing.T) {
	for file, args := range helpFiles {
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
	files, _ := filepath.Glob(filepath.Join("testdata", "golden", "*.txt"))
	if len(files) != len(helpFiles) {
		t.Errorf("testdata/golden has %d files, the test checks %d: remove the stale ones", len(files), len(helpFiles))
	}
}

func TestVersionComesFromTheVersionFile(t *testing.T) {
	code, out, _ := runBinary(t, "--version")
	if want := name + " " + strings.TrimSpace(version) + "\n"; code != 0 || out != want {
		t.Fatalf("got %d %q, want %q", code, out, want)
	}
}

// api answers every list request with one to-do, as the contract says.
func api(t *testing.T) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"todos":[{"id":"1","title":"Buy milk","done":false,"createdAt":"2026-12-14T09:00:00Z"}]}`)
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestExitCodes(t *testing.T) {
	url := api(t)
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	for _, c := range []struct {
		code int
		args []string
	}{
		{0, []string{"--api-url", url, "list"}},
		{0, []string{"--api-url", url, "--json", "list"}},
		{1, []string{"--api-url", closed.URL, "list"}},
		{2, []string{}},
		{2, []string{"add"}},
		{2, []string{"add", ""}},
		{2, []string{"done"}},
		{2, []string{"rm", "1", "2"}},
		{2, []string{"--no-such-flag"}},
		{2, []string{"no-such-command"}},
		{2, []string{"--api-url", "http://192.0.2.1", "list"}},
	} {
		if code, _, _ := runBinary(t, c.args...); code != c.code {
			t.Errorf("%q: exit %d, want %d", c.args, code, c.code)
		}
	}
}

func TestTheEnvironmentSetsTheAPIURL(t *testing.T) {
	cmd := exec.Command(binary, "list")
	cmd.Env = append(os.Environ(), "TODO_API_URL="+api(t))
	out, err := cmd.Output()
	if err != nil || string(out) != "[ ] 1  Buy milk\n" {
		t.Fatalf("got %v %q", err, out)
	}
}

func TestAnUnwritableStdoutExitsOne(t *testing.T) {
	full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Skip("no /dev/full here")
	}
	defer full.Close()
	cmd := exec.Command(binary, "--api-url", api(t), "list")
	cmd.Stdout = full
	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("got %v, want exit 1", err)
	}
}

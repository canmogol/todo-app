package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func run(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Run("demo", "1.2.3", args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestHelloGreets(t *testing.T) {
	code, out, _ := run("hello", "--name", "Ada")
	if code != ExitOK || out != "Hello, Ada!\n" {
		t.Fatalf("got %d %q", code, out)
	}
}

func TestHelloJSON(t *testing.T) {
	code, out, _ := run("hello", "--name", `Ada "the first"`, "--json")
	var got struct{ Greeting string }
	if code != ExitOK || json.Unmarshal([]byte(out), &got) != nil || got.Greeting != `Hello, Ada "the first"!` {
		t.Fatalf("got %d %q", code, out)
	}
}

func TestVersion(t *testing.T) {
	code, out, _ := run("--version")
	if code != ExitOK || out != "demo 1.2.3\n" {
		t.Fatalf("got %d %q", code, out)
	}
}

func TestUsageErrorsExitTwoWithAMessage(t *testing.T) {
	for _, args := range [][]string{
		{}, {"hello"}, {"hello", "--name", ""}, {"hello", "--name", "  "}, {"hello", "--name", "Ada", "extra"},
		{"--no-such-flag"}, {"no-such-command"},
	} {
		code, out, errOut := run(args...)
		if code != ExitUsage || out != "" || !strings.Contains(errOut, "--help") {
			t.Errorf("%q: got %d, stdout %q, stderr %q", args, code, out, errOut)
		}
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestAFailedWriteExitsOne(t *testing.T) {
	var errOut bytes.Buffer
	code := Run("demo", "1.2.3", []string{"hello", "--name", "Ada"}, brokenWriter{}, &errOut)
	if code != ExitFailure || !strings.Contains(errOut.String(), "disk full") {
		t.Fatalf("got %d %q", code, errOut.String())
	}
}

// FuzzHelloJSON: for any name the command accepts, --json prints one line of valid JSON holding the greeting.
// `go test` runs the seeds; the nightly job fuzzes it.
func FuzzHelloJSON(f *testing.F) {
	for _, seed := range []string{"Ada", `"quoted"`, "back\\slash", "tab\tand\nnewline", "<html>&", "\x00", "ünïcødé", "\xbd\xbf"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		code, out, _ := run("hello", "--name", name, "--json")
		if strings.TrimSpace(name) == "" || strings.HasPrefix(name, "-") {
			return
		}
		if code != ExitOK {
			t.Fatalf("%q: exit %d", name, code)
		}
		var got struct{ Greeting string }
		if err := json.Unmarshal([]byte(out), &got); err != nil || !strings.HasSuffix(out, "\n") ||
			strings.Count(out, "\n") != 1 {
			t.Fatalf("%q: not one line of JSON: %q", name, out)
		}
		// encoding/json writes U+FFFD for each byte of invalid UTF-8, as a []rune conversion does.
		if want := Greeting(string([]rune(name))); got.Greeting != want {
			t.Fatalf("%q: greeting %q, want %q", name, got.Greeting, want)
		}
	})
}

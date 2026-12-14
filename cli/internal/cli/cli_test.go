package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"to-do/cli/internal/client"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata/")

// api is a test server that follows the contract for the requests the commands send, and records them.
type api struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string // "METHOD /path body"
	todos    []client.Todo
	answer   func(w http.ResponseWriter, r *http.Request) bool // answers instead when it returns true
}

func newAPI(t *testing.T, todos ...client.Todo) *api {
	t.Helper()
	a := &api{todos: todos}
	a.Server = httptest.NewServer(http.HandlerFunc(a.serve))
	t.Cleanup(a.Close)
	return a
}

func (a *api) seen() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.requests...)
}

func (a *api) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	a.mu.Lock()
	defer a.mu.Unlock()
	line := r.Method + " " + r.URL.EscapedPath()
	if len(body) > 0 {
		line += " " + string(body) + " " + r.Header.Get("Content-Type")
	}
	a.requests = append(a.requests, line)
	if a.answer != nil && a.answer(w, r) {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	write := func(status int, v any) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	notFound := map[string]any{"error": map[string]string{"code": "not_found", "message": "There is no to-do with that id."}}
	id, item := strings.CutPrefix(r.URL.Path, "/api/todos/")
	find := func() int {
		for i, t := range a.todos {
			if t.ID == id {
				return i
			}
		}
		return -1
	}
	switch {
	case r.Method == "GET" && r.URL.Path == "/api/todos":
		write(200, map[string]any{"todos": append([]client.Todo{}, a.todos...)})
	case r.Method == "POST" && r.URL.Path == "/api/todos":
		var in struct{ Title string }
		_ = json.Unmarshal(body, &in)
		t := client.Todo{ID: "7", Title: strings.TrimSpace(in.Title), CreatedAt: "2026-12-14T09:00:00Z"}
		a.todos = append(a.todos, t)
		write(201, t)
	case r.Method == "PATCH" && item:
		i := find()
		if i < 0 {
			write(404, notFound)
			return
		}
		var in struct{ Done bool }
		_ = json.Unmarshal(body, &in)
		a.todos[i].Done = in.Done
		write(200, a.todos[i])
	case r.Method == "DELETE" && item:
		i := find()
		if i < 0 {
			write(404, notFound)
			return
		}
		a.todos = append(a.todos[:i], a.todos[i+1:]...)
		w.WriteHeader(204)
	default:
		write(404, map[string]any{"error": map[string]string{"code": "not_found", "message": "There is nothing at this path."}})
	}
}

func noEnv(string) string { return "" }

func runEnv(env map[string]string, args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Run("todo", "1.2.3", args, func(k string) string { return env[k] }, &out, &errOut)
	return code, out.String(), errOut.String()
}

// on runs the program against a's URL.
func (a *api) run(args ...string) (int, string, string) {
	return runEnv(nil, append([]string{"--api-url", a.URL}, args...)...)
}

var milk = client.Todo{ID: "7", Title: "Buy milk", CreatedAt: "2026-12-14T09:00:00Z"}

func TestCommandsSendTheirRequestAndPrintText(t *testing.T) {
	for _, c := range []struct {
		args    []string
		request string
		out     string
	}{
		{[]string{"add", "Buy", "milk"}, `POST /api/todos {"title":"Buy milk"} application/json`, "added 7: Buy milk\n"},
		{[]string{"add", "  Buy milk  "}, `POST /api/todos {"title":"  Buy milk  "} application/json`, "added 7: Buy milk\n"},
		{[]string{"list"}, "GET /api/todos", "[ ] 7  Buy milk\n"},
		{[]string{"done", "7"}, `PATCH /api/todos/7 {"done":true} application/json`, "done 7: Buy milk\n"},
		{[]string{"undo", "7"}, `PATCH /api/todos/7 {"done":false} application/json`, "open 7: Buy milk\n"},
		{[]string{"rm", "7"}, "DELETE /api/todos/7", "removed 7\n"},
	} {
		a := newAPI(t, milk)
		if c.args[0] == "add" {
			a.todos = nil
		}
		code, out, errOut := a.run(c.args...)
		if code != ExitOK || out != c.out || errOut != "" {
			t.Errorf("%q: got %d %q %q, want 0 %q", c.args, code, out, errOut, c.out)
		}
		if got := a.seen(); len(got) != 1 || got[0] != c.request {
			t.Errorf("%q: sent %q, want %q", c.args, got, c.request)
		}
	}
}

func TestListShowsDoneItemsAndAnEmptyList(t *testing.T) {
	if code, out, _ := newAPI(t).run("list"); code != ExitOK || out != "no to-dos\n" {
		t.Errorf("empty: %d %q", code, out)
	}
	done := milk
	done.Done = true
	if code, out, _ := newAPI(t, done).run("list"); code != ExitOK || out != "[x] 7  Buy milk\n" {
		t.Errorf("done: %d %q", code, out)
	}
}

func TestAnIDIsPathEscaped(t *testing.T) {
	a := newAPI(t)
	if code, _, errOut := a.run("rm", "a/b c"); code != ExitFailure || !strings.Contains(errOut, "There is no to-do") {
		t.Errorf("got %d %q", code, errOut)
	}
	if got := a.seen(); len(got) != 1 || got[0] != "DELETE /api/todos/a%2Fb%20c" {
		t.Errorf("sent %q", got)
	}
}

// TestListGolden: the text list for a mixed list, hostile titles included, matches testdata/list.golden.
func TestListGolden(t *testing.T) {
	todos := []client.Todo{
		{ID: "1", Title: "Buy milk", CreatedAt: "2026-12-14T09:00:00Z"},
		{ID: "2", Title: "Water the plants", Done: true, CreatedAt: "2026-12-14T09:01:00Z"},
		{ID: "10", Title: "Café ☕ 名前", CreatedAt: "2026-12-14T09:02:00Z"},
		{ID: "11", Title: "red \x1b[31mtext\x1b[0m and \u202ereversed", CreatedAt: "2026-12-14T09:03:00Z"},
		{ID: "12", Title: "two\nlines\u2028here\x00", Done: true, CreatedAt: "2026-12-14T09:04:00Z"},
	}
	code, out, _ := newAPI(t, todos...).run("list")
	path := filepath.Join("testdata", "list.golden")
	if *update {
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if code != ExitOK || out != string(want) {
		t.Fatalf("exit %d, output differs from %s:\n%s", code, path, out)
	}
	for _, bad := range []string{"\x1b", "\u202e", "\u2028", "\x00"} {
		if strings.Contains(out, bad) {
			t.Errorf("the output holds %q", bad)
		}
	}
}

func TestSafe(t *testing.T) {
	for in, want := range map[string]string{
		"plain":            "plain",
		"Café ☕ 名前":        "Café ☕ 名前",
		"a\x1b[2Jb":        `a\u001b[2Jb`,
		"a\tb\r\n":         `a\u0009b\u000d\u000a`,
		"\u202eabc\u2066":  `\u202eabc\u2066`,
		"zero\u200bwidth":  `zero\u200bwidth`,
		"\x7f\u0085":       `\u007f\u0085`,
		"tag\U000E0041":    `tag\U000e0041`,
		"line\u2028\u2029": `line\u2028\u2029`,
	} {
		if got := Safe(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestJSONPrintsOneLine(t *testing.T) {
	done := milk
	done.Done = true
	for _, c := range []struct {
		args []string
		want any
	}{
		{[]string{"add", "Buy milk"}, milk},
		{[]string{"list"}, map[string][]client.Todo{"todos": {milk}}},
		{[]string{"done", "7"}, done},
		{[]string{"undo", "7"}, milk},
		{[]string{"rm", "7"}, map[string]string{"removed": "7"}},
	} {
		a := newAPI(t, milk)
		if c.args[0] == "add" {
			a.todos = nil
		}
		code, out, _ := a.run(append([]string{"--json"}, c.args...)...)
		if code != ExitOK || strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
			t.Errorf("%q: got %d %q", c.args, code, out)
			continue
		}
		want, _ := json.Marshal(c.want)
		var got, wantValue any
		if json.Unmarshal([]byte(out), &got) != nil || json.Unmarshal(want, &wantValue) != nil ||
			!jsonEqual(got, wantValue) {
			t.Errorf("%q: got %s, want %s", c.args, out, want)
		}
	}
	// An empty list is an empty array, not null; the flag works after the command too.
	if code, out, _ := newAPI(t).run("list", "--json"); code != ExitOK || out != `{"todos":[]}`+"\n" {
		t.Errorf("empty list: %d %q", code, out)
	}
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

func TestTheAPIURLComesFromTheFlagThenTheEnvironmentThenTheDefault(t *testing.T) {
	flagAPI, envAPI := newAPI(t), newAPI(t)
	env := map[string]string{EnvAPIURL: envAPI.URL}
	if code, _, _ := runEnv(env, "--api-url", flagAPI.URL, "list"); code != ExitOK || len(flagAPI.seen()) != 1 || len(envAPI.seen()) != 0 {
		t.Errorf("flag and env: exit %d, flag server %d, env server %d", code, len(flagAPI.seen()), len(envAPI.seen()))
	}
	if code, _, _ := runEnv(env, "list"); code != ExitOK || len(envAPI.seen()) != 1 {
		t.Errorf("env: exit %d, env server %d", code, len(envAPI.seen()))
	}
	// The default, and which setting each value came from, without reaching any server.
	root := newRoot("todo", "1", noEnv, io.Discard)
	list, _, _ := root.Find([]string{"list"})
	r := runner{getenv: noEnv, s: &settings{}}
	if raw, from := r.apiURL(list); raw != DefaultAPIURL || from != "the default" {
		t.Errorf("default: %q from %s", raw, from)
	}
	r.getenv = func(string) string { return "https://env.example.invalid" }
	if raw, from := r.apiURL(list); raw != "https://env.example.invalid" || from != EnvAPIURL {
		t.Errorf("env: %q from %s", raw, from)
	}
	r.s = &settings{}
	if err := list.ParseFlags([]string{"--api-url", "https://flag.example.invalid"}); err != nil {
		t.Fatal(err)
	}
	r.s.apiURL, _ = list.Flags().GetString("api-url")
	if raw, from := r.apiURL(list); raw != "https://flag.example.invalid" || from != "--api-url" {
		t.Errorf("flag: %q from %s", raw, from)
	}
}

func TestBadURLsAndTimeoutsAreUsageErrorsBeforeAnyRequest(t *testing.T) {
	a := newAPI(t, milk)
	for _, c := range []struct {
		env  string
		args []string
		why  string
	}{
		{"", []string{"--api-url", "", "list"}, "empty (from --api-url)"},
		{"", []string{"--api-url", "ftp://127.0.0.1", "list"}, "absolute"},
		{"", []string{"--api-url", "http://u:p@127.0.0.1", "rm", "7"}, "credentials"},
		{"", []string{"--api-url", a.URL + "/?q=1", "add", "x"}, "query"},
		{"", []string{"--api-url", a.URL + "#f", "done", "7"}, "fragment"},
		{"", []string{"--api-url", "http://192.0.2.10:8080", "list"}, "isn't this machine"},
		{"", []string{"--api-url", "http://example.invalid", "--json", "list"}, "--insecure"},
		{"not a url", []string{"list"}, "(from TODO_API_URL)"},
		{"http://192.0.2.10", []string{"undo", "7"}, "(from TODO_API_URL)"},
		{"", []string{"--api-url", a.URL, "--timeout", "0s", "list"}, "--timeout 0s"},
		{"", []string{"--api-url", a.URL, "--timeout", "999ms", "list"}, "outside 1s to 60s"},
		{"", []string{"--api-url", a.URL, "--timeout", "61s", "list"}, "outside 1s to 60s"},
		{"", []string{"--api-url", a.URL, "--timeout", "soon", "list"}, "invalid argument"},
	} {
		code, out, errOut := runEnv(map[string]string{EnvAPIURL: c.env}, c.args...)
		if code != ExitUsage || out != "" || !strings.Contains(errOut, c.why) || !strings.Contains(errOut, "Usage:") {
			t.Errorf("%q %q: got %d %q %q", c.env, c.args, code, out, errOut)
		}
	}
	if got := a.seen(); len(got) != 0 {
		t.Fatalf("requests were sent: %q", got)
	}
	for _, timeout := range []string{"1s", "60s"} {
		if code, _, errOut := a.run("--timeout", timeout, "list"); code != ExitOK {
			t.Errorf("--timeout %s: %d %q", timeout, code, errOut)
		}
	}
}

func TestAPIErrorsPrintTheMessageAndExitOne(t *testing.T) {
	for _, c := range []struct {
		status int
		body   string
		args   []string
		want   string
	}{
		{404, `{"error":{"code":"not_found","message":"There is no to-do with that id."}}`, []string{"done", "9"},
			"todo: There is no to-do with that id.\n"},
		{400, `{"error":{"code":"invalid_field","message":"The title must be 1 to 200 characters.","field":"title"}}`,
			[]string{"add", "x"}, "todo: The title must be 1 to 200 characters.\n"},
		{409, `{"error":{"code":"limit_reached","message":"The list already holds 1 to-dos, the most allowed."}}`,
			[]string{"--json", "add", "x"}, "todo: The list already holds 1 to-dos, the most allowed.\n"},
		{503, `{"error":{"code":"maintenance","message":"Back soon \u001b[5mblink"}}`, []string{"list"},
			`todo: Back soon \u001b[5mblink` + "\n"},
	} {
		a := newAPI(t)
		a.answer = func(w http.ResponseWriter, _ *http.Request) bool {
			w.WriteHeader(c.status)
			_, _ = io.WriteString(w, c.body)
			return true
		}
		code, out, errOut := a.run(c.args...)
		if code != ExitFailure || out != "" || errOut != c.want {
			t.Errorf("%d %q: got %d %q %q, want %q", c.status, c.args, code, out, errOut, c.want)
		}
	}
}

// oneLine checks a request failure: exit 1, no stdout, one stderr line naming method and URL with the reason.
func oneLine(t *testing.T, code int, out, errOut, method, url, why string) {
	t.Helper()
	if code != ExitFailure || out != "" || strings.Count(errOut, "\n") != 1 ||
		!strings.HasPrefix(errOut, "todo: "+method+" "+url+": ") || !strings.Contains(errOut, why) {
		t.Errorf("got %d %q %q, want one line naming %s %s and %q", code, out, errOut, method, url, why)
	}
}

func TestUnreachableSlowRedirectingAndOffContractAPIsExitOne(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	code, out, errOut := runEnv(nil, "--api-url", closed.URL, "list")
	oneLine(t, code, out, errOut, "GET", closed.URL+"/api/todos", "can't reach the API")

	slow := newAPI(t)
	release := make(chan struct{})
	defer close(release)
	slow.answer = func(http.ResponseWriter, *http.Request) bool { <-release; return true }
	start := time.Now()
	code, out, errOut = slow.run("--timeout", "1s", "add", "x")
	oneLine(t, code, out, errOut, "POST", slow.URL+"/api/todos", "no complete answer within 1s")
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("the timeout took %s", took)
	}

	moved := newAPI(t)
	moved.answer = func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path == "/new/api/todos/7" {
			return false
		}
		http.Redirect(w, r, "/new/api/todos/7", http.StatusMovedPermanently)
		return true
	}
	code, out, errOut = moved.run("rm", "7")
	oneLine(t, code, out, errOut, "DELETE", moved.URL+"/api/todos/7", "redirected (301)")
	if got := moved.seen(); len(got) != 1 {
		t.Errorf("followed the redirect: %q", got)
	}

	wrong := newAPI(t)
	wrong.answer = func(w http.ResponseWriter, _ *http.Request) bool {
		_, _ = io.WriteString(w, `{"todos":[{"id":"1"}]}`)
		return true
	}
	code, out, errOut = wrong.run("list")
	oneLine(t, code, out, errOut, "GET", wrong.URL+"/api/todos", "outside the API contract")
}

func TestUsageErrorsExitTwoWithoutARequest(t *testing.T) {
	a := newAPI(t, milk)
	for _, args := range [][]string{
		{}, {"add"}, {"add", ""}, {"add", "  ", " "}, {"list", "extra"}, {"done"}, {"done", "7", "8"}, {"done", ""},
		{"undo"}, {"undo", " "}, {"rm"}, {"rm", "7", "8"}, {"--no-such-flag", "list"}, {"list", "--no-such-flag"},
		{"no-such-command"}, {"hello", "--name", "Ada"}, {"--json=maybe", "list"},
	} {
		code, out, errOut := a.run(args...)
		if code != ExitUsage || out != "" || !strings.HasPrefix(errOut, "todo: ") || !strings.Contains(errOut, "Usage:") {
			t.Errorf("%q: got %d, stdout %q, stderr %q", args, code, out, errOut)
		}
	}
	if got := a.seen(); len(got) != 0 {
		t.Fatalf("requests were sent: %q", got)
	}
}

func TestVersion(t *testing.T) {
	code, out, _ := runEnv(nil, "--version")
	if code != ExitOK || out != "todo 1.2.3\n" {
		t.Fatalf("got %d %q", code, out)
	}
}

func TestTheUserAgentNamesTheProgram(t *testing.T) {
	a := newAPI(t)
	var ua string
	a.answer = func(_ http.ResponseWriter, r *http.Request) bool { ua = r.Header.Get("User-Agent"); return false }
	if code, _, _ := a.run("list"); code != ExitOK || ua != "todo/1.2.3" {
		t.Fatalf("got %d %q", code, ua)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestAFailedWriteExitsOne(t *testing.T) {
	a := newAPI(t, milk, client.Todo{ID: "8", Title: "x", CreatedAt: "2026-12-14T09:00:00Z"})
	var errOut bytes.Buffer
	for _, args := range [][]string{{"--api-url", a.URL, "list"}, {"--api-url", a.URL, "--json", "rm", "7"},
		{"--version"}, {"--help"}, {"add", "--help"}} {
		errOut.Reset()
		code := Run("todo", "1.2.3", args, noEnv, brokenWriter{}, &errOut)
		if code != ExitFailure || !strings.HasPrefix(errOut.String(), "todo: writing the output: disk full\n") ||
			strings.Contains(errOut.String(), "Usage:") {
			t.Errorf("%q: got %d %q", args, code, errOut.String())
		}
	}
}

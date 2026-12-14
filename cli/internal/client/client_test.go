package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestParseBaseURLAccepts(t *testing.T) {
	for raw, want := range map[string]string{
		"http://127.0.0.1:8080":         "http://127.0.0.1:8080",
		"http://127.0.0.1:8080/":        "http://127.0.0.1:8080",
		"HTTP://localhost:9000":         "http://localhost:9000",
		"http://LocalHost":              "http://LocalHost",
		"http://127.1.2.3":              "http://127.1.2.3",
		"http://[::1]:8080":             "http://[::1]:8080",
		"https://todo.example.invalid":  "https://todo.example.invalid",
		"https://example.invalid/todo/": "https://example.invalid/todo",
		"https://10.0.0.5:8443":         "https://10.0.0.5:8443",
	} {
		u, err := ParseBaseURL(raw, false)
		if err != nil || u.String() != want {
			t.Errorf("%q: got %v %v, want %q", raw, u, err, want)
		}
	}
}

func TestParseBaseURLRefuses(t *testing.T) {
	for raw, why := range map[string]string{
		"":                                   "empty",
		"   ":                                "empty",
		"127.0.0.1:8080":                     "isn't a URL",
		"/api":                               "absolute",
		"ftp://127.0.0.1":                    "absolute",
		"file:///tmp/x":                      "absolute",
		"http://":                            "absolute",
		"http://:8080":                       "absolute",
		"mailto:a@example.invalid":           "absolute",
		"http://user:pw@127.0.0.1:8080":      "credentials",
		"https://user@example.invalid":       "credentials",
		"http://127.0.0.1:8080/?x=1":         "query",
		"http://127.0.0.1:8080?":             "query",
		"http://127.0.0.1:8080/#top":         "fragment",
		"http://127.0.0.1:8080#":             "fragment",
		"http://%zz":                         "isn't a URL",
		"http://example.invalid:8080":        "plain http://",
		"http://10.0.0.5:8080":               "plain http://",
		"http://128.0.0.1":                   "plain http://",
		"http://localhost.example.invalid":   "plain http://",
		"http://[::2]:8080":                  "plain http://",
		"http://127.0.0.1.example.invalid":   "plain http://",
		"http://0.0.0.0:8080":                "plain http://",
		"http://[::ffff:10.0.0.1]:8080":      "plain http://",
		"http://localhost:8080:9090":         "isn't a URL",
		"https://example.invalid:notaport/x": "isn't a URL",
	} {
		_, err := ParseBaseURL(raw, false)
		if err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%q: got %v, want an error about %q", raw, err, why)
		}
	}
}

func TestParseBaseURLNeverQuotesAPassword(t *testing.T) {
	for _, raw := range []string{"http://u:secret@%zz", "http://u:secret@127.0.0.1/?q", "https://u:secret@host:x/",
		"http://u:secret@127.0.0.1"} {
		_, err := ParseBaseURL(raw, false)
		if err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("%q: got %v", raw, err)
		}
	}
}

func TestInsecureAllowsPlainHTTPOnly(t *testing.T) {
	if u, err := ParseBaseURL("http://10.0.0.5:8080", true); err != nil || u.String() != "http://10.0.0.5:8080" {
		t.Fatalf("got %v %v", u, err)
	}
	for _, raw := range []string{"http://user:pw@10.0.0.5", "http://10.0.0.5/?q", "ftp://10.0.0.5"} {
		if _, err := ParseBaseURL(raw, true); err == nil {
			t.Errorf("%q with insecure: accepted", raw)
		}
	}
}

func TestIsLoopback(t *testing.T) {
	for host, want := range map[string]bool{
		"localhost": true, "LOCALHOST": true, "127.0.0.1": true, "127.255.255.254": true, "::1": true,
		"::ffff:127.0.0.1": true, "0.0.0.0": false, "::": false, "10.0.0.1": false, "localhost.": false,
		"example.invalid": false, "": false,
	} {
		if got := IsLoopback(host); got != want {
			t.Errorf("%q: %v, want %v", host, got, want)
		}
	}
}

func TestBuild(t *testing.T) {
	for _, c := range []struct {
		call         Call
		method, path string
		body         string
	}{
		{Call{Op: OpList}, "GET", "/api/todos", ""},
		{Call{Op: OpAdd, Title: `Buy "milk" now`}, "POST", "/api/todos", `{"title":"Buy \"milk\" now"}`},
		{Call{Op: OpSetDone, ID: "7", Done: true}, "PATCH", "/api/todos/7", `{"done":true}`},
		{Call{Op: OpSetDone, ID: "7"}, "PATCH", "/api/todos/7", `{"done":false}`},
		{Call{Op: OpRemove, ID: "a/b?c"}, "DELETE", "/api/todos/a%2Fb%3Fc", ""},
	} {
		r, err := Build(c.call)
		if err != nil || r.Method != c.method || r.Path != c.path || string(r.Body) != c.body {
			t.Errorf("%+v: got %s %s %q %v", c.call, r.Method, r.Path, r.Body, err)
		}
	}
	if _, err := Build(Call{Op: Op(9)}); err == nil {
		t.Error("unknown op: no error")
	}
}

const todoJSON = `{"id":"1","title":"Buy milk","done":false,"createdAt":"2026-12-14T09:00:00Z"}`

func TestParseAnswerSuccess(t *testing.T) {
	want := Todo{ID: "1", Title: "Buy milk", CreatedAt: "2026-12-14T09:00:00Z"}
	if a, err := ParseAnswer(OpAdd, 201, []byte(todoJSON)); err != nil || a.Todo != want {
		t.Errorf("add: %+v %v", a, err)
	}
	if a, err := ParseAnswer(OpSetDone, 200, []byte(`{"id":"1","title":"Buy milk","done":true,`+
		`"createdAt":"2026-12-14T09:00:00Z","extra":1}`)); err != nil || !a.Todo.Done {
		t.Errorf("patch, unknown field ignored: %+v %v", a, err)
	}
	if a, err := ParseAnswer(OpList, 200, []byte(`{"todos":[`+todoJSON+`,`+todoJSON+`]}`)); err != nil ||
		len(a.Todos) != 2 || a.Todos[1] != want {
		t.Errorf("list: %+v %v", a, err)
	}
	if a, err := ParseAnswer(OpList, 200, []byte(`{"todos":[]}`)); err != nil || a.Todos == nil || len(a.Todos) != 0 {
		t.Errorf("empty list: %+v %v", a, err)
	}
	if _, err := ParseAnswer(OpRemove, 204, nil); err != nil {
		t.Errorf("remove: %v", err)
	}
}

func TestParseAnswerErrorShape(t *testing.T) {
	for _, c := range []struct {
		status int
		body   string
		want   APIError
	}{
		{404, `{"error":{"code":"not_found","message":"There is no to-do with that id."}}`,
			APIError{404, "not_found", "There is no to-do with that id.", ""}},
		{400, `{"error":{"code":"invalid_field","message":"Bad title.","field":"title"}}`,
			APIError{400, "invalid_field", "Bad title.", "title"}},
		{409, `{"error":{"code":"limit_reached","message":"Full."}}`, APIError{409, "limit_reached", "Full.", ""}},
		{503, `{"error":{"code":"some_new_code","message":"Later."}}`, APIError{503, "some_new_code", "Later.", ""}},
	} {
		for _, op := range []Op{OpList, OpAdd, OpSetDone, OpRemove} {
			_, err := ParseAnswer(op, c.status, []byte(c.body))
			var got *APIError
			if !errors.As(err, &got) || *got != c.want {
				t.Errorf("op %d %d %s: got %v", op, c.status, c.body, err)
			}
		}
	}
}

func TestParseAnswerOutsideTheContract(t *testing.T) {
	for _, c := range []struct {
		op     Op
		status int
		body   string
	}{
		{OpAdd, 200, todoJSON},
		{OpAdd, 201, `{"id":"","title":"x","done":false,"createdAt":"2026-12-14T09:00:00Z"}`},
		{OpAdd, 201, `{"id":"1","title":"","done":false,"createdAt":"2026-12-14T09:00:00Z"}`},
		{OpAdd, 201, `{"id":"1","title":"x","createdAt":"2026-12-14T09:00:00Z"}`},
		{OpAdd, 201, `{"id":"1","title":"x","done":"no","createdAt":"2026-12-14T09:00:00Z"}`},
		{OpAdd, 201, `{"id":"1","title":"x","done":false,"createdAt":"yesterday"}`},
		{OpAdd, 201, `{"id":"1","title":"x","done":false}`},
		{OpAdd, 201, `{"id":1,"title":"x","done":false,"createdAt":"2026-12-14T09:00:00Z"}`},
		{OpAdd, 201, todoJSON + `{}`},
		{OpAdd, 201, `[` + todoJSON + `]`},
		{OpAdd, 201, ``},
		{OpAdd, 201, `null`},
		{OpList, 200, `{}`},
		{OpList, 200, `{"todos":null}`},
		{OpList, 200, `{"todos":[{}]}`},
		{OpList, 200, `[]`},
		{OpList, 200, `<html>`},
		{OpRemove, 204, `{}`},
		{OpRemove, 200, ``},
		{OpList, 302, ``},
		{OpList, 100, ``},
		{OpList, 404, `Not Found`},
		{OpList, 500, `{"error":"boom"}`},
		{OpList, 500, `{"error":{"code":"","message":"x"}}`},
		{OpList, 500, `{"error":{"code":"x","message":""}}`},
		{OpList, 500, `{"error":{"code":"x"}}`},
		{Op(9), 200, `{}`},
	} {
		_, err := ParseAnswer(c.op, c.status, []byte(c.body))
		var ce *ContractError
		if !errors.As(err, &ce) {
			t.Errorf("op %d %d %q: got %v, want a ContractError", c.op, c.status, c.body, err)
		}
	}
}

// FuzzParseAnswer: whatever the status and bytes, ParseAnswer returns a checked value or one of its two error kinds,
// and never panics. `go test` runs the seeds; the nightly job fuzzes it.
func FuzzParseAnswer(f *testing.F) {
	for _, seed := range []struct {
		op     uint8
		status int
		body   string
	}{
		{0, 200, `{"todos":[` + todoJSON + `]}`}, {1, 201, todoJSON}, {2, 200, todoJSON}, {3, 204, ""},
		{1, 409, `{"error":{"code":"limit_reached","message":"Full."}}`}, {0, 200, `{"todos":[{"id":null}]}`},
		{1, 201, "\xff\xfe"}, {2, 200, `{"id":"1","title":"\u001b[2J","done":true,"createdAt":"2026-12-14T09:00:00Z"}`},
		{0, 200, strings.Repeat("[", 10000)}, {3, 404, `{"error":{"code":"not_found","message":"x","field":7}}`},
	} {
		f.Add(seed.op, seed.status, []byte(seed.body))
	}
	f.Fuzz(func(t *testing.T, op uint8, status int, body []byte) {
		o := Op(op % 4)
		a, err := ParseAnswer(o, status, body)
		var apiErr *APIError
		var ce *ContractError
		switch {
		case err == nil:
			if status != success[o] {
				t.Fatalf("op %d: accepted status %d", o, status)
			}
			todos := a.Todos
			if o == OpAdd || o == OpSetDone {
				todos = []Todo{a.Todo}
			}
			for _, td := range todos {
				if td.ID == "" || td.Title == "" {
					t.Fatalf("accepted a to-do without an id or title: %+v", td)
				}
				if _, err := time.Parse(time.RFC3339, td.CreatedAt); err != nil {
					t.Fatalf("accepted createdAt %q", td.CreatedAt)
				}
			}
		case errors.As(err, &apiErr):
			if status < 400 || status > 599 || apiErr.Code == "" || apiErr.Message == "" {
				t.Fatalf("an APIError for status %d: %+v", status, apiErr)
			}
		case !errors.As(err, &ce):
			t.Fatalf("an error of another kind: %T %v", err, err)
		}
	})
}

func newClient(t *testing.T, h http.HandlerFunc, timeout time.Duration) *Client {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	base, err := ParseBaseURL(server.URL, false)
	if err != nil {
		t.Fatal(err)
	}
	return New(base, timeout, "todo-test/1.0")
}

func TestDoSendsTheContractRequests(t *testing.T) {
	type seen struct{ method, path, contentType, userAgent, body string }
	var got seen
	cl := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = seen{r.Method, r.URL.EscapedPath(), r.Header.Get("Content-Type"), r.Header.Get("User-Agent"), string(body)}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case "GET":
			_, _ = io.WriteString(w, `{"todos":[`+todoJSON+`]}`)
		case "POST":
			w.WriteHeader(201)
			_, _ = io.WriteString(w, todoJSON)
		case "PATCH":
			_, _ = io.WriteString(w, todoJSON)
		case "DELETE":
			w.WriteHeader(204)
		}
	}, 5*time.Second)
	for _, c := range []struct {
		call Call
		want seen
	}{
		{Call{Op: OpList}, seen{"GET", "/api/todos", "", "todo-test/1.0", ""}},
		{Call{Op: OpAdd, Title: "Buy milk"}, seen{"POST", "/api/todos", "application/json", "todo-test/1.0", `{"title":"Buy milk"}`}},
		{Call{Op: OpSetDone, ID: "1", Done: true}, seen{"PATCH", "/api/todos/1", "application/json", "todo-test/1.0", `{"done":true}`}},
		{Call{Op: OpRemove, ID: "1"}, seen{"DELETE", "/api/todos/1", "", "todo-test/1.0", ""}},
	} {
		if _, err := cl.Do(context.Background(), c.call); err != nil {
			t.Errorf("%+v: %v", c.call, err)
		}
		if got != c.want {
			t.Errorf("%+v: sent %+v, want %+v", c.call, got, c.want)
		}
	}
}

func TestDoKeepsABasePathPrefix(t *testing.T) {
	var path string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_, _ = io.WriteString(w, `{"todos":[]}`)
	}))
	defer server.Close()
	base, _ := ParseBaseURL(server.URL+"/prefix/", false)
	if _, err := New(base, time.Second, "t").Do(context.Background(), Call{Op: OpList}); err != nil || path != "/prefix/api/todos" {
		t.Fatalf("path %q, %v", path, err)
	}
}

func TestDoReturnsAPIErrors(t *testing.T) {
	cl := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(404)
		_, _ = io.WriteString(w, `{"error":{"code":"not_found","message":"There is no to-do with that id."}}`)
	}, time.Second)
	_, err := cl.Do(context.Background(), Call{Op: OpRemove, ID: "9"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "not_found" || err.Error() != "There is no to-do with that id." {
		t.Fatalf("got %v", err)
	}
}

// requestError checks that err is a RequestError naming method and url and saying why.
func requestError(t *testing.T, err error, method, url, why string) {
	t.Helper()
	var re *RequestError
	if !errors.As(err, &re) || re.Method != method || re.URL != url || !strings.Contains(err.Error(), method+" "+url+": ") ||
		!strings.Contains(err.Error(), why) || strings.Contains(err.Error(), "\n") {
		t.Fatalf("got %v, want one line naming %s %s and %q", err, method, url, why)
	}
}

func TestDoUnreachable(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close() // nothing listens there now
	base, _ := ParseBaseURL(url, false)
	_, err := New(base, time.Second, "t").Do(context.Background(), Call{Op: OpList})
	requestError(t, err, "GET", url+"/api/todos", "can't reach the API")
}

func TestDoTimesOut(t *testing.T) {
	release := make(chan struct{})
	cl := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
		<-release
	}, 100*time.Millisecond)
	defer close(release)
	start := time.Now()
	_, err := cl.Do(context.Background(), Call{Op: OpList})
	requestError(t, err, "GET", cl.base+"/api/todos", "no complete answer within 100ms")
	if time.Since(start) > 3*time.Second {
		t.Fatalf("took %s", time.Since(start))
	}
}

func TestDoTimesOutOnASlowBody(t *testing.T) {
	release := make(chan struct{})
	cl := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"todos":[`)
		w.(http.Flusher).Flush()
		<-release
	}, 100*time.Millisecond)
	defer close(release)
	_, err := cl.Do(context.Background(), Call{Op: OpList})
	requestError(t, err, "GET", cl.base+"/api/todos", "no complete answer within 100ms")
}

func TestDoFollowsNoRedirect(t *testing.T) {
	var followed atomic.Bool
	cl := newClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			followed.Store(true)
			_, _ = io.WriteString(w, `{"todos":[]}`)
			return
		}
		http.Redirect(w, r, "/elsewhere", http.StatusTemporaryRedirect)
	}, time.Second)
	for _, call := range []Call{{Op: OpList}, {Op: OpAdd, Title: "x"}} {
		_, err := cl.Do(context.Background(), call)
		r, _ := Build(call)
		requestError(t, err, r.Method, cl.base+"/api/todos", `redirected (307) to "/elsewhere"`)
	}
	if followed.Load() {
		t.Fatal("followed a redirect")
	}
}

func TestDoRefusesALargeAnswer(t *testing.T) {
	cl := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"todos":[], "pad":"`+strings.Repeat("x", MaxAnswerBytes)+`"}`)
	}, 5*time.Second)
	_, err := cl.Do(context.Background(), Call{Op: OpList})
	requestError(t, err, "GET", cl.base+"/api/todos", "larger than 1048576 bytes")
}

func TestDoRefusesLargeHeaders(t *testing.T) {
	cl := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Pad", strings.Repeat("x", MaxHeaderBytes+1))
		_, _ = io.WriteString(w, `{"todos":[]}`)
	}, 5*time.Second)
	_, err := cl.Do(context.Background(), Call{Op: OpList})
	requestError(t, err, "GET", cl.base+"/api/todos", "can't reach the API")
}

func TestDoNamesTheURLForAnAnswerOutsideTheContract(t *testing.T) {
	cl := newClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `<html>hello</html>`)
	}, time.Second)
	_, err := cl.Do(context.Background(), Call{Op: OpSetDone, ID: "3", Done: true})
	requestError(t, err, "PATCH", cl.base+"/api/todos/3", "outside the API contract")
}

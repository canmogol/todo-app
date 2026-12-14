package api

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/store"
)

var defaults = config.Limits{MaxTitleLength: 200, MaxBodyBytes: 4096, MaxTodos: 1000}

func clock() time.Time { return time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC) }

func newHandler(limits config.Limits, origins ...string) http.Handler {
	return New(Options{Store: store.NewMemory(limits.MaxTodos, clock), Limits: limits, AllowedOrigins: origins,
		AllowedHosts: []string{"127.0.0.1"}})
}

type answer struct {
	status int
	header http.Header
	body   []byte
}

// do sends one request through a real HTTP server (httptest), so the answer is what a client sees on the wire.
func do(t *testing.T, server *httptest.Server, method, path, contentType, body string, headers ...string) answer {
	t.Helper()
	req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return answer{res.StatusCode, res.Header, data}
}

func decode[T any](t *testing.T, a answer) T {
	t.Helper()
	if got := a.header.Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type %q for %d %s", got, a.status, a.body)
	}
	var v T
	if err := json.Unmarshal(a.body, &v); err != nil {
		t.Fatalf("%v: %s", err, a.body)
	}
	return v
}

type errorBody struct {
	Error struct {
		Code    string  `json:"code"`
		Message string  `json:"message"`
		Field   *string `json:"field"`
	} `json:"error"`
}

func wantError(t *testing.T, a answer, status int, code, field string) {
	t.Helper()
	if a.status != status {
		t.Fatalf("status %d, want %d: %s", a.status, status, a.body)
	}
	e := decode[errorBody](t, a)
	if e.Error.Code != code || e.Error.Message == "" {
		t.Fatalf("got %s, want code %s", a.body, code)
	}
	if (field == "") != (e.Error.Field == nil) || (field != "" && *e.Error.Field != field) {
		t.Fatalf("got %s, want field %q", a.body, field)
	}
}

func list(t *testing.T, server *httptest.Server) []todoJSON {
	t.Helper()
	a := do(t, server, "GET", "/api/todos", "", "")
	if a.status != http.StatusOK {
		t.Fatalf("list: %d %s", a.status, a.body)
	}
	return decode[map[string][]todoJSON](t, a)["todos"]
}

func create(t *testing.T, server *httptest.Server, title string) todoJSON {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"title": title})
	a := do(t, server, "POST", "/api/todos", "application/json", string(body))
	if a.status != http.StatusCreated {
		t.Fatalf("create %q: %d %s", title, a.status, a.body)
	}
	todo := decode[todoJSON](t, a)
	if a.header.Get("Location") != "/api/todos/"+todo.ID {
		t.Fatalf("Location %q for %+v", a.header.Get("Location"), todo)
	}
	return todo
}

func TestHealth(t *testing.T) {
	server := httptest.NewServer(newHandler(defaults))
	defer server.Close()
	a := do(t, server, "GET", "/health", "", "")
	if a.status != http.StatusOK || decode[map[string]string](t, a)["status"] != "ok" {
		t.Fatalf("%d %s", a.status, a.body)
	}
}

// AC-01
func TestCreate(t *testing.T) {
	server := httptest.NewServer(newHandler(defaults))
	defer server.Close()
	todo := create(t, server, " \t Buy milk \n")
	want := todoJSON{ID: todo.ID, Title: "Buy milk", Done: false, CreatedAt: "2026-12-14T09:00:00Z"}
	if todo.ID == "" || todo != want {
		t.Fatalf("got %+v, want %+v", todo, want)
	}
	if other := create(t, server, "Buy bread"); other.ID == todo.ID {
		t.Fatalf("two to-dos share id %s", todo.ID)
	}
}

// AC-02
func TestCreateRefusesBadTitles(t *testing.T) {
	server := httptest.NewServer(newHandler(config.Limits{MaxTitleLength: 5, MaxBodyBytes: 4096, MaxTodos: 10}))
	defer server.Close()
	for _, body := range []string{
		`{"title": ""}`, `{"title": "   "}`, `{"title": "\t\n"}`, `{"title": "toolong"}`, `{"title": "ab` + "\xff" + `"}`,
		`{"title": "a\u0000b"}`, `{"title": "a\u001bb"}`, `{"title": "a\u007fb"}`, `{"title": "a\u0085b"}`,
		`{"title": "a\u2028b"}`, `{"title": "a\u202eb"}`, `{"title": "a\u2066b"}`, `{"title": "a\nb"}`,
		`{}`, `{"title": null}`, `{"title": 1}`, `{"title": true}`, `{"title": ["a"]}`, `{"title": {"a": 1}}`,
	} {
		t.Run(body, func(t *testing.T) {
			wantError(t, do(t, server, "POST", "/api/todos", "application/json", body), 400, "invalid_field", "title")
		})
	}
	if got := list(t, server); len(got) != 0 {
		t.Fatalf("refused titles were stored: %+v", got)
	}
	if todo := create(t, server, "ééééé"); todo.Title != "ééééé" {
		t.Fatalf("five characters at a limit of five: %+v", todo)
	}
}

// AC-03
func TestCreateRefusesBadBodies(t *testing.T) {
	server := httptest.NewServer(newHandler(config.Limits{MaxTitleLength: 200, MaxBodyBytes: 256, MaxTodos: 10}))
	defer server.Close()
	cases := []struct {
		name, contentType, body string
		status                  int
		code, field             string
	}{
		{"not JSON", "application/json", "title=a", 400, "invalid_json", ""},
		{"empty", "application/json", "", 400, "invalid_json", ""},
		{"cut off", "application/json", `{"title": "a"`, 400, "invalid_json", ""},
		{"trailing data", "application/json", `{"title": "a"}x`, 400, "invalid_json", ""},
		{"second value", "application/json", `{"title": "a"}{"title": "b"}`, 400, "invalid_json", ""},
		{"array", "application/json", `[{"title": "a"}]`, 400, "invalid_json", ""},
		{"string", "application/json", `"a"`, 400, "invalid_json", ""},
		{"null", "application/json", `null`, 400, "invalid_json", ""},
		{"unknown field", "application/json", `{"title": "a", "done": true}`, 400, "unknown_field", "done"},
		{"too large", "application/json", `{"title": "` + strings.Repeat("a", 300) + `"}`, 413, "body_too_large", ""},
		{"too large, not JSON", "application/json", strings.Repeat("x", 257), 413, "body_too_large", ""},
		{"no Content-Type", "", `{"title": "a"}`, 415, "unsupported_media_type", ""},
		{"text/plain", "text/plain", `{"title": "a"}`, 415, "unsupported_media_type", ""},
		{"form", "application/x-www-form-urlencoded", `{"title": "a"}`, 415, "unsupported_media_type", ""},
		{"other charset", "application/json; charset=utf-16", `{"title": "a"}`, 415, "unsupported_media_type", ""},
		{"malformed type", "application/json; =", `{"title": "a"}`, 415, "unsupported_media_type", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantError(t, do(t, server, "POST", "/api/todos", c.contentType, c.body), c.status, c.code, c.field)
		})
	}
	if got := list(t, server); len(got) != 0 {
		t.Fatalf("refused bodies were stored: %+v", got)
	}
	exact := `{"title": "` + strings.Repeat("a", 256-len(`{"title": ""}`)) + `"}`
	if a := do(t, server, "POST", "/api/todos", "Application/JSON; charset=UTF-8", exact); a.status != 400 && a.status != 201 {
		t.Fatalf("a body of exactly MAX_BODY_BYTES: %d %s", a.status, a.body)
	}
}

// AC-04
func TestListInCreationOrder(t *testing.T) {
	server := httptest.NewServer(newHandler(defaults))
	defer server.Close()
	if a := do(t, server, "GET", "/api/todos", "", ""); string(a.body) != "{\"todos\":[]}\n" {
		t.Fatalf("empty list: %s", a.body)
	}
	var want []todoJSON
	for _, title := range []string{"c", "a", "b"} {
		want = append(want, create(t, server, title))
	}
	if got := list(t, server); !slices.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// AC-05
func TestPatchDone(t *testing.T) {
	server := httptest.NewServer(newHandler(defaults))
	defer server.Close()
	todo := create(t, server, "a")
	for _, done := range []bool{true, true, false} {
		body := `{"done": false}`
		if done {
			body = `{"done": true}`
		}
		a := do(t, server, "PATCH", "/api/todos/"+todo.ID, "application/json", body)
		if a.status != http.StatusOK || decode[todoJSON](t, a).Done != done {
			t.Fatalf("done=%v: %d %s", done, a.status, a.body)
		}
		if got := list(t, server); len(got) != 1 || got[0].Done != done {
			t.Fatalf("list after done=%v: %+v", done, got)
		}
	}
	wantError(t, do(t, server, "PATCH", "/api/todos/999", "application/json", `{"done": true}`), 404, "not_found", "")
	for _, body := range []string{`{}`, `{"done": "true"}`, `{"done": 1}`, `{"done": null}`} {
		wantError(t, do(t, server, "PATCH", "/api/todos/"+todo.ID, "application/json", body), 400, "invalid_field", "done")
	}
	wantError(t, do(t, server, "PATCH", "/api/todos/"+todo.ID, "application/json", `{"done": true, "x": 1}`), 400,
		"unknown_field", "x")
	wantError(t, do(t, server, "PATCH", "/api/todos/"+todo.ID, "text/plain", `{"done": true}`), 415,
		"unsupported_media_type", "")
	wantError(t, do(t, server, "PATCH", "/api/todos/"+todo.ID, "application/json", strings.Repeat(" ", 5000)), 413,
		"body_too_large", "")
}

// AC-06
func TestDelete(t *testing.T) {
	server := httptest.NewServer(newHandler(defaults))
	defer server.Close()
	a, b := create(t, server, "a"), create(t, server, "b")
	res := do(t, server, "DELETE", "/api/todos/"+a.ID, "", "")
	if res.status != http.StatusNoContent || len(res.body) != 0 {
		t.Fatalf("%d %q", res.status, res.body)
	}
	if got := list(t, server); len(got) != 1 || got[0] != b {
		t.Fatalf("%+v", got)
	}
	wantError(t, do(t, server, "DELETE", "/api/todos/"+a.ID, "", ""), 404, "not_found", "")
	wantError(t, do(t, server, "DELETE", "/api/todos/%2Fx", "", ""), 404, "not_found", "")
}

// AC-07
func TestLimitReached(t *testing.T) {
	server := httptest.NewServer(newHandler(config.Limits{MaxTitleLength: 200, MaxBodyBytes: 4096, MaxTodos: 2}))
	defer server.Close()
	first := create(t, server, "a")
	create(t, server, "b")
	wantError(t, do(t, server, "POST", "/api/todos", "application/json", `{"title": "c"}`), 409, "limit_reached", "")
	if got := list(t, server); len(got) != 2 {
		t.Fatalf("%+v", got)
	}
	do(t, server, "DELETE", "/api/todos/"+first.ID, "", "")
	create(t, server, "c")
}

// AC-08
func TestUnknownPathsAndMethods(t *testing.T) {
	server := httptest.NewServer(newHandler(defaults))
	defer server.Close()
	for _, path := range []string{"/", "/api", "/api/", "/api/todos/", "/api/todos/1/x", "/api/hello", "/api//todos",
		"/api/x/../todos", "/favicon.ico"} {
		t.Run(path, func(t *testing.T) {
			wantError(t, do(t, server, "GET", path, "", ""), 404, "not_found", "")
		})
	}
	for _, c := range []struct{ method, path, allow string }{
		{"PUT", "/api/todos", "GET, POST"}, {"DELETE", "/api/todos", "GET, POST"}, {"HEAD", "/api/todos", "GET, POST"},
		{"GET", "/api/todos/1", "PATCH, DELETE"}, {"POST", "/api/todos/1", "PATCH, DELETE"},
		{"OPTIONS", "/api/todos", "GET, POST"}, {"POST", "/health", "GET"},
	} {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			a := do(t, server, c.method, c.path, "", "")
			if a.header.Get("Allow") != c.allow {
				t.Fatalf("Allow %q, want %q", a.header.Get("Allow"), c.allow)
			}
			if c.method == "HEAD" {
				if a.status != 405 {
					t.Fatalf("%d", a.status)
				}
				return
			}
			wantError(t, a, 405, "method_not_allowed", "")
		})
	}
}

// AC-16
func TestCORS(t *testing.T) {
	const dev, preview, evil = "http://localhost:5173", "http://localhost:4173", "https://evil.example.invalid"
	server := httptest.NewServer(newHandler(defaults, dev, preview))
	defer server.Close()
	for _, origin := range []string{dev, preview} {
		a := do(t, server, "OPTIONS", "/api/todos/1", "", "", "Origin", origin, "Access-Control-Request-Method", "PATCH",
			"Access-Control-Request-Headers", "content-type")
		if a.status != 204 || a.header.Get("Access-Control-Allow-Origin") != origin ||
			a.header.Get("Access-Control-Allow-Methods") != "GET, POST, PATCH, DELETE" ||
			a.header.Get("Access-Control-Allow-Headers") != "Content-Type" || a.header.Get("Vary") != "Origin" {
			t.Fatalf("preflight from %s: %d %v", origin, a.status, a.header)
		}
		a = do(t, server, "POST", "/api/todos", "application/json", `{"title": "a"}`, "Origin", origin)
		if a.status != 201 || a.header.Get("Access-Control-Allow-Origin") != origin ||
			a.header.Get("Access-Control-Expose-Headers") != "Location" {
			t.Fatalf("POST from %s: %d %v", origin, a.status, a.header)
		}
		a = do(t, server, "GET", "/api/nothing", "", "", "Origin", origin)
		if a.status != 404 || a.header.Get("Access-Control-Allow-Origin") != origin {
			t.Fatalf("an error from %s must be readable too: %d %v", origin, a.status, a.header)
		}
	}
	for _, origin := range []string{evil, "null", dev + "/", "http://localhost:5174", "HTTP://localhost:5173", ""} {
		for _, a := range []answer{
			do(t, server, "OPTIONS", "/api/todos", "", "", "Origin", origin, "Access-Control-Request-Method", "POST"),
			do(t, server, "GET", "/api/todos", "", "", "Origin", origin),
		} {
			for k := range a.header {
				if strings.HasPrefix(k, "Access-Control-") {
					t.Errorf("origin %q got %s", origin, k)
				}
			}
		}
	}
	none := httptest.NewServer(newHandler(defaults))
	defer none.Close()
	if a := do(t, none, "GET", "/api/todos", "", "", "Origin", dev); a.header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("ALLOWED_ORIGINS=none still answered CORS: %v", a.header)
	}
}

// AC-07: the Host header must name an allowed host, against DNS rebinding.
func TestHostHeader(t *testing.T) {
	server := httptest.NewServer(New(Options{Store: store.NewMemory(10, clock), Limits: defaults,
		AllowedOrigins: []string{"http://localhost:5173"}, AllowedHosts: []string{"localhost", "127.0.0.1", "::1",
			"Todo.Example.invalid"}}))
	defer server.Close()
	_, port, _ := net.SplitHostPort(server.Listener.Addr().String())
	for _, host := range []string{"localhost", "localhost:" + port, "LOCALHOST:1", "127.0.0.1", "127.0.0.1:" + port,
		"[::1]:" + port, "[::1]", "todo.example.invalid", "TODO.example.invalid:80"} {
		if a := doHost(t, server, "GET", "/api/todos", host); a.status != 200 {
			t.Errorf("Host %q: %d %s", host, a.status, a.body)
		}
	}
	for _, host := range []string{"rebind.example.invalid", "rebind.example.invalid:" + port, "localhost.",
		"127.0.0.2", "[::ffff:127.0.0.1]", "0.0.0.0", "[fe80::1%25lo]", "todo.example.invalid.", "127.0.0.1.nip.io",
		"localhost.rebind.example.invalid"} {
		for _, req := range [][2]string{{"GET", "/api/todos"}, {"POST", "/api/todos"}, {"GET", "/health"},
			{"OPTIONS", "/api/todos"}, {"DELETE", "/api/todos/1"}, {"GET", "/nothing"}} {
			a := doHost(t, server, req[0], req[1], host, "Origin", "http://localhost:5173",
				"Access-Control-Request-Method", "POST")
			wantError(t, a, 421, "host_not_allowed", "")
			if a.header.Get("Access-Control-Allow-Origin") != "" {
				t.Errorf("Host %q %s %s got CORS headers", host, req[0], req[1])
			}
		}
	}
	if got := list(t, server); len(got) != 0 {
		t.Fatalf("a refused request changed the list: %v", got)
	}
	none := httptest.NewServer(New(Options{Store: store.NewMemory(10, clock), Limits: defaults}))
	defer none.Close()
	wantError(t, doHost(t, none, "GET", "/health", "127.0.0.1"), 421, "host_not_allowed", "")
}

// doHost sends one request with the given Host header and header pairs.
func doHost(t *testing.T, server *httptest.Server, method, path, host string, headers ...string) answer {
	t.Helper()
	req, err := http.NewRequest(method, server.URL+path, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = host
	if method == "POST" {
		req.Header.Set("Content-Type", "application/json")
		req.Body = io.NopCloser(strings.NewReader(`{"title": "x"}`))
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return answer{res.StatusCode, res.Header, data}
}

// AC-02: a change the store couldn't save is a 500 in the error shape, and the list is as it was.
func TestAFailedSaveIs500AndChangesNothing(t *testing.T) {
	fail := false
	st, err := store.NewSaved(10, clock, store.State{}, func(store.State) error {
		if fail {
			return errors.New("disk full")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(New(Options{Store: st, Limits: defaults, AllowedHosts: []string{"127.0.0.1"}}))
	defer server.Close()
	kept := create(t, server, "kept")
	fail = true
	wantError(t, do(t, server, "POST", "/api/todos", "application/json", `{"title": "lost"}`), 500, "internal", "")
	wantError(t, do(t, server, "PATCH", "/api/todos/"+kept.ID, "application/json", `{"done": true}`), 500, "internal", "")
	wantError(t, do(t, server, "DELETE", "/api/todos/"+kept.ID, "", ""), 500, "internal", "")
	if got := list(t, server); len(got) != 1 || got[0] != kept {
		t.Fatalf("a failed save changed the list: %+v", got)
	}
}

func TestCommonHeaders(t *testing.T) {
	server := httptest.NewServer(newHandler(defaults))
	defer server.Close()
	for _, a := range []answer{do(t, server, "GET", "/api/todos", "", ""), do(t, server, "GET", "/x", "", "")} {
		if a.header.Get("X-Content-Type-Options") != "nosniff" || a.header.Get("Cache-Control") != "no-store" {
			t.Fatalf("%v", a.header)
		}
	}
}

// FuzzCreateTodo (AC-13) runs its seeds (and testdata/fuzz/FuzzCreateTodo) in every go test; the nightly workflow
// fuzzes it. Any body gets a documented status with a Todo or an error-shaped body, never a panic.
func FuzzCreateTodo(f *testing.F) {
	for _, seed := range []string{
		`{"title": "Buy milk"}`, `{"title": ""}`, `{"title": "a\u0000"}`, `{"title": "` + "\xff" + `"}`, `{}`, `[]`,
		`null`, `{"title": "a"} {}`, `{"title": "a", "title": "b"}`, `{"title": 1}`, `{"x": 1}`, "", "{", `"\ud800"`,
		`{"title": "\ud800"}`, strings.Repeat(`{"title": "x"}`, 300), `{"title": "` + strings.Repeat("é", 201) + `"}`,
	} {
		f.Add([]byte(seed))
	}
	limits := config.Limits{MaxTitleLength: 200, MaxBodyBytes: 4096, MaxTodos: 3}
	f.Fuzz(func(t *testing.T, body []byte) {
		h := newHandler(limits)
		for range 4 { // the fourth create of a valid title meets the limit
			req := httptest.NewRequest("POST", "http://127.0.0.1:8080/api/todos", strings.NewReader(string(body)))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			checkCreateAnswer(t, body, rec.Code, rec.Body.Bytes(), limits)
		}
	})
}

func checkCreateAnswer(t *testing.T, body []byte, status int, got []byte, limits config.Limits) {
	t.Helper()
	switch status {
	case http.StatusCreated:
		var todo todoJSON
		dec := json.NewDecoder(strings.NewReader(string(got)))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&todo); err != nil || todo.ID == "" || todo.Done || todo.CreatedAt == "" {
			t.Fatalf("%q: 201 with %s", body, got)
		}
		if !store.ValidTitle(todo.Title, limits.MaxTitleLength) {
			t.Fatalf("%q: stored a bad title %q", body, todo.Title)
		}
	case http.StatusBadRequest, http.StatusConflict, http.StatusRequestEntityTooLarge:
		var e errorBody
		if err := json.Unmarshal(got, &e); err != nil || e.Error.Message == "" {
			t.Fatalf("%q: %d with %s", body, status, got)
		}
		known := map[int][]string{400: {"invalid_json", "invalid_field", "unknown_field"}, 409: {"limit_reached"},
			413: {"body_too_large"}}
		if !slices.Contains(known[status], e.Error.Code) {
			t.Fatalf("%q: %d with code %q", body, status, e.Error.Code)
		}
	default:
		t.Fatalf("%q: undocumented status %d: %s", body, status, got)
	}
}

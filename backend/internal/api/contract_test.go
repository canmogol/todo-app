package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"backend/internal/config"
	"backend/internal/store"
)

// The contract (contract/README.md, D-004): every example step is replayed against the real handler, served over
// HTTP on a loopback port.

const contractDir = "../../../contract"

type example struct {
	Description string            `json:"description"`
	Settings    map[string]string `json:"settings"`
	Steps       []step            `json:"steps"`
}

type step struct {
	Request struct {
		Method  string            `json:"method"`
		Path    string            `json:"path"`
		Headers map[string]string `json:"headers"`
		Body    json.RawMessage   `json:"body"`
		RawBody *string           `json:"rawBody"`
	} `json:"request"`
	Response struct {
		Status  int                `json:"status"`
		Headers map[string]*string `json:"headers"`
		Body    json.RawMessage    `json:"body"`
	} `json:"response"`
}

func loadExamples(t *testing.T) map[string]example {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(contractDir, "examples", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no examples in %s: %v", contractDir, err)
	}
	out := map[string]example{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var ex example
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&ex); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if ex.Description == "" || len(ex.Steps) == 0 {
			t.Fatalf("%s: needs a description and steps", file)
		}
		out[filepath.Base(file)] = ex
	}
	return out
}

func TestContractExamples(t *testing.T) {
	for name, ex := range loadExamples(t) {
		t.Run(name, func(t *testing.T) {
			// The example's settings, the rest unset (defaults); the to-dos stay in memory.
			cfg, err := config.Load(func(k string) (string, bool) {
				if k == "DATA_FILE" {
					return config.NoDataFile, true
				}
				v, ok := ex.Settings[k]
				return v, ok
			})
			if err != nil {
				t.Fatal(err)
			}
			now := func() time.Time { return time.Date(2026, 12, 14, 10, 30, 0, 123, time.UTC) }
			// A real HTTP server on a loopback port, so the answers are what a client gets on the wire.
			server := httptest.NewServer(New(Options{Store: store.NewMemory(cfg.Limits.MaxTodos, now),
				Limits: cfg.Limits, AllowedOrigins: cfg.AllowedOrigins, AllowedHosts: cfg.AllowedHosts}))
			defer server.Close()
			ids := map[string]string{} // example id -> id the server gave
			for i, s := range ex.Steps {
				replay(t, server, i+1, s, ids)
			}
		})
	}
}

func replay(t *testing.T, server *httptest.Server, n int, s step, ids map[string]string) {
	t.Helper()
	var body io.Reader = http.NoBody
	switch {
	case s.Request.RawBody != nil:
		body = strings.NewReader(*s.Request.RawBody)
	case s.Request.Body != nil:
		body = strings.NewReader(swapIDs(string(s.Request.Body), ids))
	}
	req, err := http.NewRequest(s.Request.Method, server.URL+swapIDs(s.Request.Path, ids), body)
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range s.Request.Headers {
		if http.CanonicalHeaderKey(k) == "Host" {
			req.Host = v // Go sends req.Host, never a Host in req.Header
			continue
		}
		req.Header.Set(k, v)
	}
	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	got, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	where := "step " + strconv.Itoa(n) + " " + s.Request.Method + " " + s.Request.Path
	if res.StatusCode != s.Response.Status {
		t.Fatalf("%s: status %d, want %d; body %s", where, res.StatusCode, s.Response.Status, got)
	}
	if len(s.Response.Body) == 0 {
		if len(got) != 0 {
			t.Fatalf("%s: want no body, got %s", where, got)
		}
	} else {
		var want, have any
		if err := json.Unmarshal(s.Response.Body, &want); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(got, &have); err != nil {
			t.Fatalf("%s: body is not JSON: %s", where, got)
		}
		if err := match(want, have, ids); err != "" {
			t.Fatalf("%s: %s\n got  %s\n want %s", where, err, got, s.Response.Body)
		}
	}
	for k, v := range s.Response.Headers {
		values := res.Header.Values(k)
		switch {
		case v == nil && len(values) != 0:
			t.Errorf("%s: header %s is %q, want it absent", where, k, values)
		case v != nil && !slices.Contains(values, swapIDs(*v, ids)):
			t.Errorf("%s: header %s is %q, want %q", where, k, values, swapIDs(*v, ids))
		}
	}
}

var utcTime = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$`)

// match compares JSON values; "id" strings match any non-empty string (and are remembered), "createdAt" any UTC
// RFC 3339 time.
func match(want, have any, ids map[string]string) string {
	switch w := want.(type) {
	case map[string]any:
		h, ok := have.(map[string]any)
		if !ok || len(h) != len(w) {
			return "object keys differ"
		}
		for k, wv := range w {
			hv, ok := h[k]
			if !ok {
				return "missing key " + k
			}
			ws, wIsString := wv.(string)
			hs, hIsString := hv.(string)
			switch {
			case k == "id" && wIsString:
				if !hIsString || hs == "" {
					return "id is not a non-empty string"
				}
				if prior, seen := ids[ws]; seen && prior != hs {
					return "id " + ws + " was " + prior + ", now " + hs
				}
				ids[ws] = hs
			case k == "createdAt" && wIsString:
				if !hIsString || !utcTime.MatchString(hs) {
					return "createdAt is not an RFC 3339 UTC time"
				}
				if _, err := time.Parse(time.RFC3339Nano, hs); err != nil {
					return "createdAt: " + err.Error()
				}
			default:
				if err := match(wv, hv, ids); err != "" {
					return k + ": " + err
				}
			}
		}
		return ""
	case []any:
		h, ok := have.([]any)
		if !ok || len(h) != len(w) {
			return "array lengths differ"
		}
		for i := range w {
			if err := match(w[i], h[i], ids); err != "" {
				return "[" + strconv.Itoa(i) + "]: " + err
			}
		}
		return ""
	default:
		if !reflect.DeepEqual(want, have) {
			return "values differ"
		}
		return ""
	}
}

var idInPath = regexp.MustCompile(`/api/todos/([^/"]+)`)

// swapIDs puts the server's ids into a path, header or body written with the example's ids.
func swapIDs(s string, ids map[string]string) string {
	return idInPath.ReplaceAllStringFunc(s, func(m string) string {
		id := strings.TrimPrefix(m, "/api/todos/")
		if real, ok := ids[id]; ok {
			return "/api/todos/" + real
		}
		return m
	})
}

// operation is a path, method and status the contract names.
type operation struct{ path, method, status string }

// openAPIOperations reads the paths, methods and statuses from openapi.yaml by its layout (see its header).
func openAPIOperations(t *testing.T) map[operation]bool {
	t.Helper()
	f, err := os.Open(filepath.Join(contractDir, "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	pathLine := regexp.MustCompile(`^  (/\S*):$`)
	methodLine := regexp.MustCompile(`^    (get|post|put|patch|delete|options|head):$`)
	statusLine := regexp.MustCompile(`^        "(\d{3})":$`)
	ops := map[operation]bool{}
	inPaths, path, method := false, "", ""
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" && line[0] != ' ' && line[0] != '#' {
			inPaths = line == "paths:"
			continue
		}
		if !inPaths {
			continue
		}
		if m := pathLine.FindStringSubmatch(line); m != nil {
			path, method = m[1], ""
		} else if m := methodLine.FindStringSubmatch(line); m != nil {
			method = strings.ToUpper(m[1])
		} else if strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "     ") {
			method = "" // a path-level key such as parameters:
		} else if m := statusLine.FindStringSubmatch(line); m != nil && method != "" {
			ops[operation{path, method, m[1]}] = true
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(ops) == 0 {
		t.Fatal("found no operations in openapi.yaml; is its layout as its header says?")
	}
	return ops
}

// template turns /api/todos/{id} into a pattern for concrete paths.
func template(path string) *regexp.Regexp {
	return regexp.MustCompile("^" + regexp.MustCompile(`\\\{[^}]+\\\}`).ReplaceAllString(regexp.QuoteMeta(path), `[^/]+`) + "$")
}

func TestOpenAPIAndExamplesNameTheSameOperations(t *testing.T) {
	ops := openAPIOperations(t)
	paths := map[string]bool{}
	for op := range ops {
		paths[op.path] = true
	}
	used := map[operation]bool{}
	for name, ex := range loadExamples(t) {
		for i, s := range ex.Steps {
			where := name + " step " + strconv.Itoa(i+1)
			status := strconv.Itoa(s.Response.Status)
			matched := ""
			for p := range paths {
				if template(p).MatchString(s.Request.Path) {
					matched = p
				}
			}
			methodKnown := false
			for op := range ops {
				if op.path == matched && op.method == s.Request.Method {
					methodKnown = true
				}
			}
			switch {
			case matched == "":
				if status != "404" {
					t.Errorf("%s: %s is no path in openapi.yaml, so it must be 404", where, s.Request.Path)
				}
			case !methodKnown:
				if status != "405" {
					t.Errorf("%s: %s %s is no operation in openapi.yaml, so it must be 405", where, s.Request.Method, matched)
				}
			default:
				op := operation{matched, s.Request.Method, status}
				if !ops[op] {
					t.Errorf("%s: openapi.yaml has no %s %s answering %s", where, op.method, op.path, op.status)
				}
				used[op] = true
			}
		}
	}
	for op := range ops {
		if !used[op] {
			t.Errorf("openapi.yaml's %s %s %s has no example", op.method, op.path, op.status)
		}
	}
}

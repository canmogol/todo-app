package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The contract (contract/README.md, D-004), from the CLI's side: a test server answers each example step with the
// example's answer. A step the CLI can send is sent through the client, and the server checks that the request
// matches the example's method, path and body; every answer, sent or not, is parsed with ParseAnswer and must give
// the example's value or error.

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
		out[filepath.Base(file)] = ex
	}
	return out
}

// opFor names the operation whose answer a step's request gets, by method and path; ok is false for requests no
// command makes a request like (preflights, /health, wrong methods, unknown paths).
func opFor(s step) (op Op, id string, ok bool) {
	path := s.Request.Path
	rest, item := strings.CutPrefix(path, "/api/todos/")
	switch {
	case path == "/api/todos" && s.Request.Method == "GET":
		return OpList, "", true
	case path == "/api/todos" && s.Request.Method == "POST":
		return OpAdd, "", true
	case item && rest != "" && !strings.Contains(rest, "/") && s.Request.Method == "PATCH":
		return OpSetDone, rest, true
	case item && rest != "" && !strings.Contains(rest, "/") && s.Request.Method == "DELETE":
		return OpRemove, rest, true
	}
	return 0, "", false
}

// callFor gives the call that sends exactly this step's request, if the CLI can send it: the JSON body the client
// builds, Content-Type: application/json on a body and no other header.
func callFor(s step) (Call, bool) {
	op, id, ok := opFor(s)
	if !ok || s.Request.RawBody != nil {
		return Call{}, false
	}
	headers := map[string]string{}
	if s.Request.Body != nil {
		headers["Content-Type"] = "application/json"
	}
	if !reflect.DeepEqual(s.Request.Headers, headers) && !(len(s.Request.Headers) == 0 && len(headers) == 0) {
		return Call{}, false
	}
	c := Call{Op: op, ID: id}
	switch op {
	case OpAdd:
		var b struct {
			Title *string `json:"title"`
		}
		if decodeStrict(s.Request.Body, &b) != nil || b.Title == nil {
			return Call{}, false
		}
		c.Title = *b.Title
	case OpSetDone:
		var b struct {
			Done *bool `json:"done"`
		}
		if decodeStrict(s.Request.Body, &b) != nil || b.Done == nil {
			return Call{}, false
		}
		c.Done = *b.Done
	default:
		if s.Request.Body != nil {
			return Call{}, false
		}
	}
	return c, true
}

func decodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// notCLIRequests are the requests in the examples that no command sends, with their answers' statuses: a new kind of
// step must be added here or replayed, so the test can't skip it silently.
var notCLIRequests = map[string]bool{"OPTIONS /api/todos 204": true, "OPTIONS /api/todos/1 204": true,
	"GET /health 200": true}

func TestContractExamples(t *testing.T) {
	sent, parsed := 0, 0
	for name, ex := range loadExamples(t) {
		t.Run(name, func(t *testing.T) {
			for i, s := range ex.Steps {
				where := name + " step " + strconv.Itoa(i+1) + " " + s.Request.Method + " " + s.Request.Path
				op, _, known := opFor(s)
				key := s.Request.Method + " " + s.Request.Path + " " + strconv.Itoa(s.Response.Status)
				if !known && s.Response.Status < 400 {
					if !notCLIRequests[key] {
						t.Errorf("%s: a request the CLI test neither replays nor lists in notCLIRequests", where)
					}
					continue
				}
				if !known {
					op = OpList // an error answer parses the same for every operation
				}
				checkAnswer(t, where, op, s)
				parsed++
				if call, ok := callFor(s); ok {
					replay(t, where, call, s)
					sent++
				}
			}
		})
	}
	// Every kind of request the CLI makes, and some of each answer kind, came from the examples.
	if sent < 15 || parsed < 40 {
		t.Fatalf("replayed %d requests and parsed %d answers; the examples shrank or the classifier broke", sent, parsed)
	}
}

// checkAnswer parses the example's answer and compares it with the example's body.
func checkAnswer(t *testing.T, where string, op Op, s step) {
	t.Helper()
	answer, err := ParseAnswer(op, s.Response.Status, s.Response.Body)
	if s.Response.Status >= 400 {
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Errorf("%s: got %v, want an APIError", where, err)
			return
		}
		var want struct {
			Error struct{ Code, Message, Field string }
		}
		if err := json.Unmarshal(s.Response.Body, &want); err != nil {
			t.Fatal(err)
		}
		if apiErr.Code != want.Error.Code || apiErr.Message != want.Error.Message || apiErr.Field != want.Error.Field ||
			apiErr.Status != s.Response.Status {
			t.Errorf("%s: got %+v, want %+v", where, apiErr, want.Error)
		}
		return
	}
	if err != nil {
		t.Errorf("%s: %v", where, err)
		return
	}
	var got any = answer.Todo
	switch op {
	case OpList:
		got = struct {
			Todos []Todo `json:"todos"`
		}{answer.Todos}
	case OpRemove:
		if len(s.Response.Body) != 0 {
			t.Errorf("%s: the example has a body on %d", where, s.Response.Status)
		}
		return
	}
	if !sameJSON(t, got, s.Response.Body) {
		t.Errorf("%s: parsed %+v, want %s", where, got, s.Response.Body)
	}
}

func sameJSON(t *testing.T, v any, want []byte) bool {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var a, b any
	return json.Unmarshal(data, &a) == nil && json.Unmarshal(want, &b) == nil && reflect.DeepEqual(a, b)
}

// replay sends call through the client to a server that answers with the example's answer, and checks the request.
func replay(t *testing.T, where string, call Call, s step) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != s.Request.Method || r.URL.EscapedPath() != s.Request.Path || r.URL.RawQuery != "" {
			t.Errorf("%s: sent %s %s", where, r.Method, r.URL)
		}
		if s.Request.Body == nil {
			if len(body) != 0 {
				t.Errorf("%s: sent a body %s", where, body)
			}
		} else {
			var got, want any
			if json.Unmarshal(body, &got) != nil || json.Unmarshal(s.Request.Body, &want) != nil ||
				!reflect.DeepEqual(got, want) {
				t.Errorf("%s: sent %s, want %s", where, body, s.Request.Body)
			}
			if ct := r.Header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("%s: Content-Type %q", where, ct)
			}
		}
		for k, v := range s.Response.Headers {
			if v != nil {
				w.Header().Set(k, *v)
			}
		}
		w.WriteHeader(s.Response.Status)
		_, _ = w.Write(s.Response.Body)
	}))
	defer server.Close()
	base, err := ParseBaseURL(server.URL, false)
	if err != nil {
		t.Fatal(err)
	}
	answer, err := New(base, 5*time.Second, "todo-test").Do(context.Background(), call)
	want, wantErr := ParseAnswer(call.Op, s.Response.Status, s.Response.Body)
	if !reflect.DeepEqual(answer, want) || (err == nil) != (wantErr == nil) ||
		(err != nil && err.Error() != wantErr.Error()) {
		t.Errorf("%s: Do gave %+v %v, ParseAnswer %+v %v", where, answer, err, want, wantErr)
	}
}

// Package client is the CLI's one way to the network: it checks the API URL, builds the requests the commands need,
// sends them, and parses the answers against the contract (contract/, D-004). No other package of the CLI imports
// net or net/http (internal/cli/architecture_test.go checks it).
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// Limits on what the client reads, so a wrong or hostile server can't fill memory.
const (
	MaxAnswerBytes = 1 << 20  // the body of one answer
	MaxHeaderBytes = 64 << 10 // the headers of one answer
)

// Op is one of the API operations the CLI calls.
type Op int

// The operations, with the method, path and success status each one has in the contract.
const (
	OpList    Op = iota // GET /api/todos, 200
	OpAdd               // POST /api/todos, 201
	OpSetDone           // PATCH /api/todos/{id}, 200
	OpRemove            // DELETE /api/todos/{id}, 204
)

// Todo is the contract's Todo. CreatedAt is kept as the API wrote it.
type Todo struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"createdAt"`
}

// Answer is a parsed success: Todo for OpAdd and OpSetDone, Todos for OpList, nothing for OpRemove.
type Answer struct {
	Todo  Todo
	Todos []Todo
}

// APIError is an answer in the contract's error shape: the API refused the request.
type APIError struct {
	Status  int
	Code    string
	Message string
	Field   string
}

func (e *APIError) Error() string { return e.Message }

// ContractError is an answer the contract doesn't allow for the request.
type ContractError struct{ Reason string }

func (e *ContractError) Error() string { return "an answer outside the API contract: " + e.Reason }

// RequestError is a request that got no usable answer: the server was unreachable or slow, redirected, or answered
// outside the contract. Its text names the method and the URL.
type RequestError struct {
	Method, URL string
	Err         error
}

func (e *RequestError) Error() string { return e.Method + " " + e.URL + ": " + e.Err.Error() }
func (e *RequestError) Unwrap() error { return e.Err }

// ParseBaseURL checks the API URL: an absolute http or https URL with a host, without credentials, a query or a
// fragment. Plain http is allowed only to a loopback host (localhost, 127.0.0.0/8, ::1) unless insecure is set (D-011).
// A trailing slash is dropped; a path prefix is kept.
func ParseBaseURL(raw string, insecure bool) (*url.URL, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("the API URL is empty")
	}
	u, err := url.Parse(raw)
	raw = redact(raw)
	if err != nil {
		return nil, fmt.Errorf("the API URL %q isn't a URL", raw)
	}
	scheme := strings.ToLower(u.Scheme)
	switch {
	case (scheme != "http" && scheme != "https") || u.Opaque != "" || u.Hostname() == "":
		return nil, fmt.Errorf("the API URL %q isn't an absolute http:// or https:// URL with a host", raw)
	case u.User != nil:
		return nil, fmt.Errorf("the API URL must not hold credentials (user:password@)")
	case u.RawQuery != "" || u.ForceQuery:
		return nil, fmt.Errorf("the API URL %q must not have a query (?...)", raw)
	case u.Fragment != "" || strings.Contains(raw, "#"):
		return nil, fmt.Errorf("the API URL %q must not have a fragment (#...)", raw)
	case scheme == "http" && !insecure && !IsLoopback(u.Hostname()):
		return nil, fmt.Errorf("the API URL %q is plain http:// to %s, which isn't this machine: the list would cross "+
			"the network unencrypted; use https://, or --insecure if you mean it", raw, u.Hostname())
	}
	out := *u
	out.Scheme = scheme
	out.Path = strings.TrimRight(out.Path, "/")
	out.RawPath = strings.TrimRight(out.RawPath, "/")
	return &out, nil
}

// redact hides user info in a URL that is quoted in an error, so a password doesn't reach the terminal or a log.
func redact(raw string) string {
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok {
		return raw
	}
	authority, path, slash := strings.Cut(rest, "/")
	at := strings.LastIndex(authority, "@")
	if at < 0 {
		return raw
	}
	out := scheme + "://***@" + authority[at+1:]
	if slash {
		out += "/" + path
	}
	return out
}

// IsLoopback reports whether host names this machine: localhost, an address in 127.0.0.0/8, or ::1.
func IsLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.Unmap().IsLoopback()
}

// Call is one request the CLI makes.
type Call struct {
	Op    Op
	ID    string // OpSetDone, OpRemove
	Title string // OpAdd
	Done  bool   // OpSetDone
}

// Request is the method, path (below the base URL) and JSON body of a call; Body is nil when there is none.
type Request struct {
	Method, Path string
	Body         []byte
}

// Build gives the request for c, as the contract names it.
func Build(c Call) (Request, error) {
	item := "/api/todos/" + url.PathEscape(c.ID)
	switch c.Op {
	case OpList:
		return Request{Method: http.MethodGet, Path: "/api/todos"}, nil
	case OpAdd:
		body, err := json.Marshal(struct {
			Title string `json:"title"`
		}{c.Title})
		return Request{Method: http.MethodPost, Path: "/api/todos", Body: body}, err
	case OpSetDone:
		body, err := json.Marshal(struct {
			Done bool `json:"done"`
		}{c.Done})
		return Request{Method: http.MethodPatch, Path: item, Body: body}, err
	case OpRemove:
		return Request{Method: http.MethodDelete, Path: item}, nil
	}
	return Request{}, fmt.Errorf("unknown operation %d", c.Op)
}

// success is the status each operation answers when it worked.
var success = map[Op]int{OpList: http.StatusOK, OpAdd: http.StatusCreated, OpSetDone: http.StatusOK,
	OpRemove: http.StatusNoContent}

// ParseAnswer reads an answer to op: its success value, an *APIError for an answer in the error shape, or a
// *ContractError for anything else. It never panics, whatever the bytes (FuzzParseAnswer).
func ParseAnswer(op Op, status int, body []byte) (Answer, error) {
	want, known := success[op]
	if !known {
		return Answer{}, &ContractError{fmt.Sprintf("unknown operation %d", op)}
	}
	if status == want {
		return parseSuccess(op, body)
	}
	if status >= 400 && status <= 599 {
		return Answer{}, parseError(status, body)
	}
	return Answer{}, &ContractError{fmt.Sprintf("status %d, expected %d or an error", status, want)}
}

func parseSuccess(op Op, body []byte) (Answer, error) {
	switch op {
	case OpRemove:
		if len(bytes.TrimSpace(body)) != 0 {
			return Answer{}, &ContractError{"a body on 204 No Content"}
		}
		return Answer{}, nil
	case OpList:
		var list struct {
			Todos *[]json.RawMessage `json:"todos"`
		}
		if err := decodeOne(body, &list); err != nil || list.Todos == nil {
			return Answer{}, &ContractError{"the list isn't {\"todos\": [...]}"}
		}
		todos := make([]Todo, 0, len(*list.Todos))
		for i, raw := range *list.Todos {
			t, err := parseTodo(raw)
			if err != nil {
				return Answer{}, &ContractError{fmt.Sprintf("to-do %d of the list: %s", i+1, err.Reason)}
			}
			todos = append(todos, t)
		}
		return Answer{Todos: todos}, nil
	default:
		t, err := parseTodo(body)
		if err != nil {
			return Answer{}, err
		}
		return Answer{Todo: t}, nil
	}
}

func parseTodo(body []byte) (Todo, *ContractError) {
	var t struct {
		ID        *string `json:"id"`
		Title     *string `json:"title"`
		Done      *bool   `json:"done"`
		CreatedAt *string `json:"createdAt"`
	}
	if err := decodeOne(body, &t); err != nil {
		return Todo{}, &ContractError{"a to-do that isn't one JSON object with the contract's fields"}
	}
	switch {
	case t.ID == nil || *t.ID == "":
		return Todo{}, &ContractError{"a to-do without an id"}
	case t.Title == nil || *t.Title == "":
		return Todo{}, &ContractError{"a to-do without a title"}
	case t.Done == nil:
		return Todo{}, &ContractError{"a to-do without done"}
	case t.CreatedAt == nil:
		return Todo{}, &ContractError{"a to-do without createdAt"}
	}
	if _, err := time.Parse(time.RFC3339, *t.CreatedAt); err != nil {
		return Todo{}, &ContractError{"a to-do whose createdAt isn't an RFC 3339 time"}
	}
	return Todo{ID: *t.ID, Title: *t.Title, Done: *t.Done, CreatedAt: *t.CreatedAt}, nil
}

func parseError(status int, body []byte) error {
	var shape struct {
		Error *struct {
			Code    *string `json:"code"`
			Message *string `json:"message"`
			Field   *string `json:"field"`
		} `json:"error"`
	}
	if err := decodeOne(body, &shape); err != nil || shape.Error == nil || shape.Error.Code == nil ||
		*shape.Error.Code == "" || shape.Error.Message == nil || *shape.Error.Message == "" {
		return &ContractError{fmt.Sprintf("status %d without the error shape", status)}
	}
	e := &APIError{Status: status, Code: *shape.Error.Code, Message: *shape.Error.Message}
	if shape.Error.Field != nil {
		e.Field = *shape.Error.Field
	}
	return e
}

// decodeOne decodes exactly one JSON value from body into v; unknown fields are ignored.
func decodeOne(body []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(body))
	if err := dec.Decode(v); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("data after the JSON value")
	}
	return nil
}

// Client sends calls to one API.
type Client struct {
	base      string
	userAgent string
	http      *http.Client
}

// New gives a client for the base URL from ParseBaseURL. Each request, answer included, must finish within timeout;
// redirects are never followed.
func New(base *url.URL, timeout time.Duration, userAgent string) *Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxResponseHeaderBytes = MaxHeaderBytes
	return &Client{
		base:      base.String(),
		userAgent: userAgent,
		http: &http.Client{
			Timeout:   timeout,
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Do sends c and parses its answer. A refusal in the error shape is an *APIError; every other failure is a
// *RequestError naming the method and URL.
func (cl *Client) Do(ctx context.Context, c Call) (Answer, error) {
	r, err := Build(c)
	if err != nil {
		return Answer{}, err
	}
	target := cl.base + r.Path
	fail := func(err error) (Answer, error) {
		return Answer{}, &RequestError{Method: r.Method, URL: target, Err: err}
	}
	var body io.Reader = http.NoBody
	if r.Body != nil {
		body = bytes.NewReader(r.Body)
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, target, body)
	if err != nil {
		return fail(err)
	}
	if r.Body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", cl.userAgent)
	res, err := cl.http.Do(req)
	if err != nil {
		return fail(transportReason(err, cl.http.Timeout))
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode >= 300 && res.StatusCode <= 399 {
		return fail(fmt.Errorf("redirected (%d) to %q; the CLI follows no redirects, so use the final URL",
			res.StatusCode, res.Header.Get("Location")))
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, MaxAnswerBytes+1))
	if err != nil {
		return fail(transportReason(err, cl.http.Timeout))
	}
	if len(data) > MaxAnswerBytes {
		return fail(fmt.Errorf("the answer is larger than %d bytes", MaxAnswerBytes))
	}
	answer, err := ParseAnswer(c.Op, res.StatusCode, data)
	var apiErr *APIError
	if err != nil && !errors.As(err, &apiErr) {
		return fail(err)
	}
	return answer, err
}

// transportReason says why a request got no answer, without repeating the URL.
func transportReason(err error, timeout time.Duration) error {
	var t interface{ Timeout() bool }
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &t) && t.Timeout()) {
		return fmt.Errorf("no complete answer within %s", timeout)
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	return fmt.Errorf("can't reach the API: %w", err)
}

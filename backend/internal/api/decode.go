package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// apiError is the body of every error answer: {"error": {"code", "message", "field"?}} (D-003).
type apiError struct {
	status  int
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func badRequest(code, message, field string) *apiError {
	return &apiError{status: http.StatusBadRequest, Code: code, Message: message, Field: field}
}

// readBody checks the media type and reads at most limit bytes of the body.
func readBody(w http.ResponseWriter, r *http.Request, limit int64) ([]byte, *apiError) {
	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if charset, ok := params["charset"]; err != nil || mediaType != "application/json" ||
		(ok && !strings.EqualFold(charset, "utf-8")) {
		return nil, &apiError{status: http.StatusUnsupportedMediaType, Code: "unsupported_media_type",
			Message: "Send the body as Content-Type: application/json."}
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return nil, &apiError{status: http.StatusRequestEntityTooLarge, Code: "body_too_large",
			Message: "The body is larger than " + strconv.FormatInt(limit, 10) + " bytes."}
	}
	if err != nil {
		return nil, badRequest("invalid_json", "The body could not be read.", "")
	}
	return body, nil
}

// object decodes body as exactly one JSON object whose keys are all in allowed.
func object(body []byte, allowed ...string) (map[string]json.RawMessage, *apiError) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var obj map[string]json.RawMessage
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return nil, badRequest("invalid_json", "The body must be one JSON object.", "")
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, badRequest("invalid_json", "The body must be one JSON object.", "")
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if !slices.Contains(allowed, k) {
			return nil, badRequest("unknown_field", "The body has a field this request doesn't take.", k)
		}
	}
	return obj, nil
}

// parseCreate returns the trimmed title from a POST /api/todos body, or the error to answer.
func parseCreate(body []byte, maxTitleLength int) (string, *apiError) {
	obj, bad := object(body, "title")
	if bad != nil {
		return "", bad
	}
	invalid := badRequest("invalid_field", "The title must be 1 to "+strconv.Itoa(maxTitleLength)+
		" characters of text, with no control characters.", "title")
	raw, ok := obj["title"]
	var title string
	if !ok || !utf8.Valid(raw) || bytes.Equal(raw, []byte("null")) || json.Unmarshal(raw, &title) != nil {
		return "", invalid
	}
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > maxTitleLength || strings.IndexFunc(title, forbidden) >= 0 {
		return "", invalid
	}
	return title, nil
}

// parsePatch returns the done state from a PATCH /api/todos/{id} body, or the error to answer.
func parsePatch(body []byte) (bool, *apiError) {
	obj, bad := object(body, "done")
	if bad != nil {
		return false, bad
	}
	switch string(obj["done"]) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	}
	return false, badRequest("invalid_field", "done must be true or false.", "done")
}

// forbidden reports the characters a title may not hold: control characters (which include terminal escapes), line
// and paragraph separators, and bidirectional controls, which can make a title read differently from what it is.
func forbidden(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
		(r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069') || r == '\u200e' || r == '\u200f' ||
		r == '\u061c'
}

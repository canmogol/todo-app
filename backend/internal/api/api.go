// Package api is the HTTP API: GET /health and GET /api/hello?name=X, both answering JSON.
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrBadName is returned for a name that is too long or holds control characters.
var ErrBadName = errors.New("name must be 1 to the configured number of printable characters")

// Greeting returns the greeting for name ("world" when it is empty), or ErrBadName.
func Greeting(name string, maxLength int) (string, error) {
	if name == "" {
		name = "world"
	}
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > maxLength {
		return "", ErrBadName
	}
	if strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
		return "", ErrBadName
	}
	return "Hello, " + name + "!", nil
}

// New returns the API's handler.
func New(maxNameLength int) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/hello", func(w http.ResponseWriter, r *http.Request) {
		message, err := Greeting(r.URL.Query().Get("name"), maxNameLength)
		if err != nil {
			write(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		write(w, http.StatusOK, map[string]string{"message": message})
	})
	return mux
}

func write(w http.ResponseWriter, status int, body map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The client may have gone; there is nobody left to tell.
	_ = json.NewEncoder(w).Encode(body)
}

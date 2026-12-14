// Package api is the HTTP API: the to-do routes under /api/todos and GET /health, all answering JSON, with one error
// shape and CORS for the allowed browser origins (spec 002). It reaches the to-dos only through store.Store.
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"path"
	"strconv"
	"time"

	"backend/internal/config"
	"backend/internal/store"
)

// Options are what the handler needs.
type Options struct {
	Store          store.Store
	Limits         config.Limits
	AllowedOrigins []string
}

// todoJSON is a Todo as the contract writes it.
type todoJSON struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"createdAt"`
}

func toJSON(t store.Todo) todoJSON {
	return todoJSON{ID: t.ID, Title: t.Title, Done: t.Done, CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339Nano)}
}

// New returns the API's handler.
func New(o Options) http.Handler {
	h := &handler{store: o.Store, limits: o.Limits}
	mux := http.NewServeMux()
	mux.Handle("/health", route{{http.MethodGet, h.health}})
	mux.Handle("/api/todos", route{{http.MethodGet, h.list}, {http.MethodPost, h.create}})
	mux.Handle("/api/todos/{id}", route{{http.MethodPatch, h.patch}, {http.MethodDelete, h.delete}})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, apiError{Code: "not_found", Message: "There is nothing at this path."})
	})
	allowed := map[string]bool{}
	for _, origin := range o.AllowedOrigins {
		allowed[origin] = true
	}
	return cors(allowed, clean(mux))
}

type handler struct {
	store  store.Store
	limits config.Limits
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handler) list(w http.ResponseWriter, _ *http.Request) {
	todos := h.store.List()
	out := make([]todoJSON, len(todos))
	for i, t := range todos {
		out[i] = toJSON(t)
	}
	writeJSON(w, http.StatusOK, map[string][]todoJSON{"todos": out})
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	body, bad := readBody(w, r, h.limits.MaxBodyBytes)
	if bad != nil {
		writeError(w, bad.status, *bad)
		return
	}
	title, bad := parseCreate(body, h.limits.MaxTitleLength)
	if bad != nil {
		writeError(w, bad.status, *bad)
		return
	}
	todo, err := h.store.Create(title)
	if errors.Is(err, store.ErrFull) {
		writeError(w, http.StatusConflict, apiError{Code: "limit_reached",
			Message: "The list already holds " + strconv.Itoa(h.limits.MaxTodos) + " to-dos, the most allowed."})
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, apiError{Code: "internal", Message: "The server failed."})
		return
	}
	w.Header().Set("Location", "/api/todos/"+todo.ID)
	writeJSON(w, http.StatusCreated, toJSON(todo))
}

func (h *handler) patch(w http.ResponseWriter, r *http.Request) {
	body, bad := readBody(w, r, h.limits.MaxBodyBytes)
	if bad != nil {
		writeError(w, bad.status, *bad)
		return
	}
	done, bad := parsePatch(body)
	if bad != nil {
		writeError(w, bad.status, *bad)
		return
	}
	todo, err := h.store.SetDone(r.PathValue("id"), done)
	if err != nil {
		h.storeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toJSON(todo))
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := h.store.Delete(r.PathValue("id")); err != nil {
		h.storeError(w, err)
		return
	}
	setCommonHeaders(w)
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) storeError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, apiError{Code: "not_found", Message: "There is no to-do with that id."})
		return
	}
	writeError(w, http.StatusInternalServerError, apiError{Code: "internal", Message: "The server failed."})
}

// route sends a request to the handler for its method, or answers 405 with Allow in the error shape.
type route []struct {
	method string
	handle http.HandlerFunc
}

func (rt route) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	allow := ""
	for _, m := range rt {
		if m.method == r.Method {
			m.handle(w, r)
			return
		}
		if allow != "" {
			allow += ", "
		}
		allow += m.method
	}
	w.Header().Set("Allow", allow)
	writeError(w, http.StatusMethodNotAllowed, apiError{Code: "method_not_allowed",
		Message: "This path takes only " + allow + "."})
}

// clean answers 404 for a path that isn't in clean form, where ServeMux would answer a plain-text redirect.
func clean(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == "" || p[0] != '/' || (path.Clean(p) != p && path.Clean(p)+"/" != p) {
			writeError(w, http.StatusNotFound, apiError{Code: "not_found", Message: "There is nothing at this path."})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// cors adds CORS headers for an allowed origin and answers preflights (D-009). Other origins get no CORS header, so
// the browser keeps their pages from reading the answer.
func cors(allowed map[string]bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		ok := origin != "" && allowed[origin]
		w.Header().Add("Vary", "Origin")
		if ok {
			w.Header().Set("Access-Control-Allow-Origin", origin)
		}
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			if ok {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				w.Header().Set("Access-Control-Max-Age", "600")
			}
			setCommonHeaders(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if ok {
			w.Header().Set("Access-Control-Expose-Headers", "Location")
		}
		next.ServeHTTP(w, r)
	})
}

func setCommonHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	setCommonHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The client may have gone; there is nobody left to tell.
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, e apiError) {
	writeJSON(w, status, map[string]apiError{"error": e})
}

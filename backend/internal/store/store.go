// Package store keeps the to-dos. The handlers see only the Store interface. Memory holds the list; with a save
// function (NewSaved) it hands every change to it before the change counts, which is how internal/filestore keeps the
// list across restarts (spec 005). It knows nothing of HTTP, JSON or files.
package store

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// Todo is one item on the list.
type Todo struct {
	ID        string
	Title     string
	Done      bool
	CreatedAt time.Time
}

// ErrNotFound is returned for an ID the store doesn't hold.
var ErrNotFound = errors.New("no to-do with that id")

// ErrFull is returned by Create when the store holds its maximum number of to-dos.
var ErrFull = errors.New("the list holds the most to-dos allowed")

// ErrNotSaved is returned when the save function refused a change; the store keeps its state from before it.
var ErrNotSaved = errors.New("the change could not be saved")

// State is the whole list: what a save function writes and NewSaved starts from.
type State struct {
	// Last is the highest ID ever given; the next to-do gets Last+1, so an ID is never reused (D-005).
	Last uint64
	// Items are the to-dos in creation order.
	Items []Todo
}

// Store is what the API needs from the list. Every method is safe to call from many goroutines.
type Store interface {
	// List returns every to-do in creation order.
	List() []Todo
	// Create adds a to-do with the given title, not done, or returns ErrFull.
	Create(title string) (Todo, error)
	// SetDone marks a to-do done or not done and returns it, or returns ErrNotFound.
	SetDone(id string, done bool) (Todo, error)
	// Delete removes a to-do, or returns ErrNotFound.
	Delete(id string) error
}

// Memory is a Store in memory. Without a save function everything is lost when the process stops.
type Memory struct {
	mu    sync.Mutex
	max   int
	now   func() time.Time
	save  func(State) error // nil: memory only
	last  uint64
	items []Todo // creation order
}

var _ Store = (*Memory)(nil)

// NewMemory returns an empty store that holds at most max to-dos and stamps them with now.
func NewMemory(max int, now func() time.Time) *Memory {
	return &Memory{max: max, now: now}
}

// NewSaved returns a store that starts from state and calls save with the new state under its lock before each
// change counts; when save fails, the change is dropped and the method returns ErrNotSaved. The state must hold at
// most max to-dos with distinct decimal IDs from 1 to state.Last.
func NewSaved(max int, now func() time.Time, state State, save func(State) error) (*Memory, error) {
	if len(state.Items) > max {
		return nil, fmt.Errorf("%d to-dos, more than the %d allowed", len(state.Items), max)
	}
	seen := map[string]bool{}
	for _, t := range state.Items {
		n, err := strconv.ParseUint(t.ID, 10, 64)
		if err != nil || n == 0 || n > state.Last || strconv.FormatUint(n, 10) != t.ID || seen[t.ID] {
			return nil, fmt.Errorf("to-do id %q: want distinct numbers from 1 to %d", t.ID, state.Last)
		}
		seen[t.ID] = true
	}
	return &Memory{max: max, now: now, save: save, last: state.Last, items: slices.Clone(state.Items)}, nil
}

// commit makes last and items the store's state once save has kept them. The caller holds the lock.
func (m *Memory) commit(last uint64, items []Todo) error {
	if m.save != nil {
		if err := m.save(State{Last: last, Items: slices.Clone(items)}); err != nil {
			return fmt.Errorf("%w: %w", ErrNotSaved, err)
		}
	}
	m.last, m.items = last, items
	return nil
}

// List returns a copy of every to-do in creation order.
func (m *Memory) List() []Todo {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Todo, len(m.items))
	copy(out, m.items)
	return out
}

// Create adds a to-do. IDs count up from 1 and are never reused while the process runs (D-005).
func (m *Memory) Create(title string) (Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.items) >= m.max {
		return Todo{}, ErrFull
	}
	last := m.last + 1
	todo := Todo{ID: strconv.FormatUint(last, 10), Title: title, CreatedAt: m.now().UTC()}
	if err := m.commit(last, append(slices.Clone(m.items), todo)); err != nil {
		return Todo{}, err
	}
	return todo, nil
}

// SetDone changes a to-do's done state.
func (m *Memory) SetDone(id string, done bool) (Todo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.find(id)
	if i < 0 {
		return Todo{}, ErrNotFound
	}
	items := slices.Clone(m.items)
	items[i].Done = done
	if err := m.commit(m.last, items); err != nil {
		return Todo{}, err
	}
	return items[i], nil
}

// Delete removes a to-do.
func (m *Memory) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.find(id)
	if i < 0 {
		return ErrNotFound
	}
	return m.commit(m.last, slices.Delete(slices.Clone(m.items), i, i+1))
}

// find is a linear search: the list is bounded by MAX_TODOS (at most 100000).
func (m *Memory) find(id string) int {
	for i := range m.items {
		if m.items[i].ID == id {
			return i
		}
	}
	return -1
}

// ValidTitle reports whether title is a title the list may hold: valid UTF-8, trimmed, 1 to max characters, with
// none of the forbidden characters.
func ValidTitle(title string, max int) bool {
	return utf8.ValidString(title) && title != "" && title == strings.TrimSpace(title) &&
		utf8.RuneCountInString(title) <= max && strings.IndexFunc(title, forbidden) < 0
}

// forbidden reports the characters a title may not hold: control characters (which include terminal escapes), line
// and paragraph separators, and bidirectional controls, which can make a title read differently from what it is.
func forbidden(r rune) bool {
	return unicode.IsControl(r) || r == '\u2028' || r == '\u2029' ||
		(r >= '\u202a' && r <= '\u202e') || (r >= '\u2066' && r <= '\u2069') || r == '\u200e' || r == '\u200f' ||
		r == '\u061c'
}

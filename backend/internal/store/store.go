// Package store keeps the to-dos. The handlers see only the Store interface, so a file-backed store (Phase 4) can
// replace Memory without touching them. It knows nothing of HTTP or JSON.
package store

import (
	"errors"
	"strconv"
	"sync"
	"time"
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

// Memory is a Store in memory; everything is lost when the process stops.
type Memory struct {
	mu    sync.Mutex
	max   int
	now   func() time.Time
	last  uint64
	items []Todo // creation order
}

var _ Store = (*Memory)(nil)

// NewMemory returns an empty store that holds at most max to-dos and stamps them with now.
func NewMemory(max int, now func() time.Time) *Memory {
	return &Memory{max: max, now: now}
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
	m.last++
	todo := Todo{ID: strconv.FormatUint(m.last, 10), Title: title, CreatedAt: m.now().UTC()}
	m.items = append(m.items, todo)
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
	m.items[i].Done = done
	return m.items[i], nil
}

// Delete removes a to-do.
func (m *Memory) Delete(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	i := m.find(id)
	if i < 0 {
		return ErrNotFound
	}
	m.items = append(m.items[:i], m.items[i+1:]...)
	return nil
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

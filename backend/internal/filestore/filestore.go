// Package filestore keeps the to-do list in one JSON file, so it survives a restart (spec 005). Every change rewrites
// the whole file: a temporary file in the same folder is written, flushed to disk and renamed over the old one, so a
// crash leaves the old list or the new one, never half of either. The file is the user's own: mode 0600, never a
// symbolic link, and one server at a time (a lock file next to it). It knows nothing of HTTP.
package filestore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"backend/internal/store"
)

// Version is the file format's version; a file with another one is refused.
const Version = 1

// fileJSON is the file's layout.
type fileJSON struct {
	Version int        `json:"version"`
	Last    uint64     `json:"last"`
	Todos   []todoJSON `json:"todos"`
}

type todoJSON struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Done      bool   `json:"done"`
	CreatedAt string `json:"createdAt"`
}

// Limits bound what a file may hold: the API's own limits, so a file can't hold what the API would refuse.
type Limits struct {
	MaxTodos       int
	MaxTitleLength int
}

// maxBytes is the largest file that limits allow, with room for the JSON around the titles (a title character is at
// most 4 bytes, or 2 for an escaped quote or backslash; Save writes no other escapes).
func (l Limits) maxBytes() int64 {
	return int64(l.MaxTodos)*(int64(l.MaxTitleLength)*4+256) + 1024
}

// File is an open data file.
type File struct {
	path string
	lock *os.File
}

// Open takes the data file at path for this process and returns the list it holds. A missing file (and its folder,
// mode 0700) is created with an empty list, so a folder that can't be written stops the server at start, not at the
// first change. Open refuses a symbolic link, anything but a regular file, a file that others may read or write, a
// file another server holds, and a file whose content isn't a list the limits allow.
func Open(path string, limits Limits) (*File, store.State, error) {
	if !filepath.IsAbs(path) {
		return nil, store.State{}, fmt.Errorf("data file %q: want an absolute path", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, store.State{}, fmt.Errorf("data file folder: %w", err)
	}
	lock, err := takeLock(path + ".lock")
	if err != nil {
		return nil, store.State{}, err
	}
	f := &File{path: path, lock: lock}
	state, err := f.read(limits)
	if errors.Is(err, fs.ErrNotExist) {
		err = f.Save(store.State{})
	}
	if err != nil {
		_ = f.Close()
		return nil, store.State{}, err
	}
	return f, state, nil
}

// takeLock holds an exclusive lock on the lock file at path until the process ends or Close, so two servers can't
// overwrite each other's changes.
func takeLock(path string) (*os.File, error) {
	lock, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, fmt.Errorf("data file lock %s: %w", path, err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = lock.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("data file lock %s: another server is using this data file", path)
		}
		return nil, fmt.Errorf("data file lock %s: %w", path, err)
	}
	return lock, nil
}

// Close lets another process take the data file.
func (f *File) Close() error {
	return f.lock.Close()
}

// read returns the list in the file, or an error that wraps fs.ErrNotExist when there is no file.
func (f *File) read(limits Limits) (store.State, error) {
	// O_NOFOLLOW: a symbolic link fails to open (ELOOP), so the check and the read are one step.
	file, err := os.OpenFile(f.path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) {
		return store.State{}, fmt.Errorf("data file %s is a symbolic link; give the real path in DATA_FILE", f.path)
	}
	if err != nil {
		return store.State{}, fmt.Errorf("data file: %w", err)
	}
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	if err != nil {
		return store.State{}, fmt.Errorf("data file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return store.State{}, fmt.Errorf("data file %s is not a regular file", f.path)
	}
	if perm := info.Mode().Perm(); perm&0o077 != 0 {
		return store.State{}, fmt.Errorf("data file %s has mode %04o: others may read or change it; chmod 600 it",
			f.path, perm)
	}
	data, err := io.ReadAll(io.LimitReader(file, limits.maxBytes()+1))
	if err != nil {
		return store.State{}, fmt.Errorf("data file: %w", err)
	}
	if int64(len(data)) > limits.maxBytes() {
		return store.State{}, fmt.Errorf("data file %s is larger than %d bytes, more than MAX_TODOS and "+
			"MAX_TITLE_LENGTH allow", f.path, limits.maxBytes())
	}
	state, err := Decode(data, limits)
	if err != nil {
		return store.State{}, fmt.Errorf("data file %s: %w; nothing was changed", f.path, err)
	}
	return state, nil
}

// Decode reads a data file's bytes: one JSON object of this format's version, no unknown field, every to-do one the
// API could have stored under limits.
func Decode(data []byte, limits Limits) (store.State, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var file fileJSON
	if err := dec.Decode(&file); err != nil {
		return store.State{}, fmt.Errorf("not a to-do list: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return store.State{}, errors.New("not a to-do list: data after the list")
	}
	if file.Version != Version {
		return store.State{}, fmt.Errorf("format version %d; this server reads version %d", file.Version, Version)
	}
	if len(file.Todos) > limits.MaxTodos {
		return store.State{}, fmt.Errorf("%d to-dos, more than MAX_TODOS (%d)", len(file.Todos), limits.MaxTodos)
	}
	state := store.State{Last: file.Last, Items: make([]store.Todo, 0, len(file.Todos))}
	for i, t := range file.Todos {
		created, err := time.Parse(time.RFC3339Nano, t.CreatedAt)
		if err != nil {
			return store.State{}, fmt.Errorf("to-do %d: createdAt %q: want an RFC 3339 time", i+1, t.CreatedAt)
		}
		if !store.ValidTitle(t.Title, limits.MaxTitleLength) {
			return store.State{}, fmt.Errorf("to-do %d: a title the API would refuse (MAX_TITLE_LENGTH is %d)", i+1,
				limits.MaxTitleLength)
		}
		state.Items = append(state.Items, store.Todo{ID: t.ID, Title: t.Title, Done: t.Done, CreatedAt: created.UTC()})
	}
	return state, nil
}

// Encode writes state in the file's format: indented, so a person can read it, and with no HTML escapes.
func Encode(state store.State) ([]byte, error) {
	file := fileJSON{Version: Version, Last: state.Last, Todos: make([]todoJSON, 0, len(state.Items))}
	for _, t := range state.Items {
		file.Todos = append(file.Todos, todoJSON{ID: t.ID, Title: t.Title, Done: t.Done,
			CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339Nano)})
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(file); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Save replaces the file with state: a new file (mode 0600) in the same folder, written and flushed, renamed over the
// old one, then the folder flushed so the rename lasts. On any error the old file is left as it was.
func (f *File) Save(state store.State) (err error) {
	data, err := Encode(state)
	if err != nil {
		return err
	}
	dir := filepath.Dir(f.path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(f.path)+".*.tmp") // mode 0600
	if err != nil {
		return fmt.Errorf("data file: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(data); err != nil {
		return fmt.Errorf("data file: %w", err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("data file: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("data file: %w", err)
	}
	if err = os.Rename(tmp.Name(), f.path); err != nil {
		return fmt.Errorf("data file: %w", err)
	}
	// The new file is in place; if the folder can't be flushed the change is reported as not saved, though a restart
	// may still find it.
	return syncDir(dir)
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("data file folder: %w", err)
	}
	defer func() { _ = d.Close() }()
	if err := d.Sync(); err != nil {
		return fmt.Errorf("data file folder: %w", err)
	}
	return nil
}

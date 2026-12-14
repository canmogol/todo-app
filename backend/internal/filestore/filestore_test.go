package filestore

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"backend/internal/store"
)

var limits = Limits{MaxTodos: 3, MaxTitleLength: 10}

func clock() time.Time { return time.Date(2026, 12, 14, 9, 0, 0, 123, time.UTC) }

// open opens path and wraps it in a store, as cmd/server does.
func open(t *testing.T, path string) (*File, *store.Memory) {
	t.Helper()
	f, state, err := Open(path, limits)
	if err != nil {
		t.Fatal(err)
	}
	m, err := store.NewSaved(limits.MaxTodos, clock, state, f.Save)
	if err != nil {
		t.Fatal(err)
	}
	return f, m
}

func mode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode()
}

// AC-01: the list survives a restart, and IDs are never reused across one.
func TestTheListSurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "folder", "todos.json")
	f, m := open(t, path)
	if mode(t, path).Perm() != 0o600 || mode(t, filepath.Dir(path)).Perm() != 0o700 {
		t.Fatalf("modes %v %v, want 0600 and 0700", mode(t, path), mode(t, filepath.Dir(path)))
	}
	a, _ := m.Create("a")
	b, _ := m.Create("b <&> \"q\"")
	if _, err := m.SetDone(a.ID, true); err != nil {
		t.Fatal(err)
	}
	c, _ := m.Create("c")
	if err := m.Delete(c.ID); err != nil {
		t.Fatal(err)
	}
	want := m.List()
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	f, m = open(t, path)
	defer func() { _ = f.Close() }()
	if got := m.List(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after a restart %+v, want %+v", got, want)
	}
	d, _ := m.Create("d")
	if d.ID != "4" {
		t.Fatalf("an id was reused after a restart: %+v (b was %s, c was %s)", d, b.ID, c.ID)
	}
	if mode(t, path).Perm() != 0o600 {
		t.Fatalf("mode after a save %v", mode(t, path))
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 2 { // todos.json and todos.json.lock, no temporary file left
		t.Fatalf("folder holds %v", entries)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `"b <&> \"q\""`) || !strings.Contains(string(data), `"version": 1`) {
		t.Fatalf("file:\n%s", data)
	}
}

// AC-03: one server at a time.
func TestASecondServerIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	f, _ := open(t, path)
	if _, _, err := Open(path, limits); err == nil || !strings.Contains(err.Error(), "another server") {
		t.Fatalf("second Open: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	g, _ := open(t, path)
	_ = g.Close()
}

// AC-03: the data file is the user's own regular file.
func TestUnsafeFilesAreRefused(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "real.json")
	f, _ := open(t, real)
	_ = f.Close()

	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	wide := filepath.Join(dir, "wide.json")
	if err := os.WriteFile(wide, []byte(`{"version":1,"last":0,"todos":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(wide, 0o644); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, "folder.json")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(dir, "fifo.json")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	linkedLock := filepath.Join(dir, "lock.json")
	if err := os.Symlink(filepath.Join(dir, "elsewhere"), linkedLock+".lock"); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		link: "symbolic link", wide: "chmod 600", folder: "not a regular file", fifo: "not a regular file",
		linkedLock: "lock", "relative.json": "absolute path",
	} {
		if _, _, err := Open(path, limits); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", filepath.Base(path), err, want)
		}
	}
	if data, _ := os.ReadFile(real); !strings.Contains(string(data), `"todos": []`) {
		t.Fatalf("the link's target changed: %s", data)
	}
	if _, err := os.Lstat(filepath.Join(dir, "elsewhere")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the lock link was followed: %v", err)
	}
}

// AC-03: a file that isn't a list the limits allow stops the server at start and is left as it is.
func TestBadContentIsRefusedAndKept(t *testing.T) {
	long := strings.Repeat("x", limits.MaxTitleLength+1)
	for name, content := range map[string]string{
		"empty":         ``,
		"not JSON":      `todo`,
		"trailing data": `{"version":1,"last":0,"todos":[]} {}`,
		"unknown field": `{"version":1,"last":0,"todos":[],"owner":"x"}`,
		"version 2":     `{"version":2,"last":0,"todos":[]}`,
		"no version":    `{"last":0,"todos":[]}`,
		"negative last": `{"version":1,"last":-1,"todos":[]}`,
		"too many":      `{"version":1,"last":4,"todos":[` + todo("1", "a") + `,` + todo("2", "b") + `,` + todo("3", "c") + `,` + todo("4", "d") + `]}`,
		"long title":    `{"version":1,"last":1,"todos":[` + todo("1", long) + `]}`,
		"escape title":  `{"version":1,"last":1,"todos":[` + todo("1", `a\u001b[2J`) + `]}`,
		"blank title":   `{"version":1,"last":1,"todos":[` + todo("1", " ") + `]}`,
		"bad time":      `{"version":1,"last":1,"todos":[{"id":"1","title":"a","done":false,"createdAt":"today"}]}`,
		"too large":     `{"version":1,"last":0,"todos":[]}` + strings.Repeat(" ", int(limits.maxBytes())),
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "todos.json")
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, _, err := Open(path, limits); err == nil {
				t.Fatal("accepted")
			}
			if data, _ := os.ReadFile(path); string(data) != content {
				t.Fatal("the file was changed")
			}
		})
	}
	// IDs are the store's to check.
	for name, content := range map[string]string{
		"duplicate id":    `{"version":1,"last":2,"todos":[` + todo("1", "a") + `,` + todo("1", "b") + `]}`,
		"id past last":    `{"version":1,"last":1,"todos":[` + todo("2", "a") + `]}`,
		"id not a number": `{"version":1,"last":1,"todos":[` + todo("x", "a") + `]}`,
	} {
		state, err := Decode([]byte(content), limits)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := store.NewSaved(limits.MaxTodos, clock, state, nil); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func todo(id, title string) string {
	return `{"id":"` + id + `","title":"` + title + `","done":false,"createdAt":"2026-12-14T09:00:00Z"}`
}

// AC-02: a save that fails leaves the old file and the old list.
func TestAFailedSaveKeepsTheOldFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes into a read-only folder")
	}
	dir := filepath.Join(t.TempDir(), "data")
	path := filepath.Join(dir, "todos.json")
	f, m := open(t, path)
	defer func() { _ = f.Close() }()
	if _, err := m.Create("kept"); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chmod(dir, 0o700) }()
	if _, err := m.Create("lost"); !errors.Is(err, store.ErrNotSaved) {
		t.Fatalf("Create in a read-only folder: %v", err)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatalf("the file changed:\n%s", after)
	}
	if got := m.List(); len(got) != 1 || got[0].Title != "kept" {
		t.Fatalf("the list changed: %+v", got)
	}
}

// A temporary file left by a crash mid-save doesn't change what is read.
func TestALeftoverTemporaryFileIsIgnored(t *testing.T) {
	path := filepath.Join(t.TempDir(), "todos.json")
	f, m := open(t, path)
	_, _ = m.Create("a")
	_ = f.Close()
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), ".todos.json.123.tmp"), []byte("{half"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, m = open(t, path)
	defer func() { _ = f.Close() }()
	if got := m.List(); len(got) != 1 {
		t.Fatalf("%+v", got)
	}
}

// FuzzDecode: any bytes give a list or an error, never a panic; a list that decodes encodes to one that decodes the
// same.
func FuzzDecode(f *testing.F) {
	for _, seed := range []string{
		`{"version":1,"last":0,"todos":[]}`,
		`{"version":1,"last":2,"todos":[` + todo("2", "a") + `]}`,
		`{"version":1,"last":18446744073709551615,"todos":[]}`,
		`{"version":1,"last":1e3,"todos":[]}`, `{"version":1}`, `null`, `[]`, `{`, ``,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		state, err := Decode(data, limits)
		if err != nil {
			return
		}
		again, err := Encode(state)
		if err != nil {
			t.Fatal(err)
		}
		back, err := Decode(again, limits)
		if err != nil || !reflect.DeepEqual(back, state) {
			t.Fatalf("%q: encoded %q decodes to %+v %v", data, again, back, err)
		}
	})
}

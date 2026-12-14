package store

import (
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"
)

var clock = func() time.Time { return time.Date(2026, 12, 14, 9, 0, 0, 0, time.FixedZone("x", 3600)) }

func TestCreateListSetDoneDelete(t *testing.T) {
	m := NewMemory(10, clock)
	if got := m.List(); len(got) != 0 {
		t.Fatalf("new store lists %v", got)
	}
	a, _ := m.Create("a")
	b, _ := m.Create("b")
	if a.ID != "1" || b.ID != "2" || a.Done || !a.CreatedAt.Equal(clock()) || a.CreatedAt.Location() != time.UTC {
		t.Fatalf("%+v %+v", a, b)
	}
	if got, err := m.SetDone("1", true); err != nil || !got.Done {
		t.Fatalf("%+v %v", got, err)
	}
	if err := m.Delete("1"); err != nil {
		t.Fatal(err)
	}
	c, _ := m.Create("c")
	if c.ID != "3" {
		t.Fatalf("an id was reused: %+v", c)
	}
	got := m.List()
	if len(got) != 2 || got[0].ID != "2" || got[1].ID != "3" {
		t.Fatalf("%+v", got)
	}
	got[0].Title = "changed"
	if m.List()[0].Title != "b" {
		t.Fatal("List returned the store's own slice")
	}
}

func TestErrors(t *testing.T) {
	m := NewMemory(1, clock)
	if _, err := m.SetDone("1", true); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := m.Delete("1"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := m.Create("a"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Create("b"); !errors.Is(err, ErrFull) {
		t.Fatal(err)
	}
	if err := m.Delete("1"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Create("b"); err != nil {
		t.Fatalf("after a delete there is room again: %v", err)
	}
}

// TestConcurrentUse is meant for go test -race: writers and readers at once, then every survivor listed once.
func TestConcurrentUse(t *testing.T) {
	const workers, each = 8, 50
	m := NewMemory(workers*each, clock)
	var wg sync.WaitGroup
	kept := make([][]string, workers)
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range each {
				todo, err := m.Create(strconv.Itoa(w) + "-" + strconv.Itoa(i))
				if err != nil {
					t.Error(err)
					return
				}
				if _, err := m.SetDone(todo.ID, i%2 == 0); err != nil {
					t.Error(err)
				}
				_ = m.List()
				if i%3 == 0 {
					if err := m.Delete(todo.ID); err != nil {
						t.Error(err)
					}
					continue
				}
				kept[w] = append(kept[w], todo.ID)
			}
		}()
	}
	wg.Wait()
	seen := map[string]int{}
	for _, todo := range m.List() {
		seen[todo.ID]++
	}
	want := 0
	for _, ids := range kept {
		for _, id := range ids {
			want++
			if seen[id] != 1 {
				t.Errorf("id %s listed %d times", id, seen[id])
			}
		}
	}
	if len(seen) != want {
		t.Errorf("listed %d, want %d", len(seen), want)
	}
}

// AC-02: a saved store hands every change to save before it counts, and drops a change save refuses.
func TestSavedStore(t *testing.T) {
	var saved []State
	fail := false
	start := State{Last: 7, Items: []Todo{{ID: "3", Title: "c", CreatedAt: clock()}}}
	m, err := NewSaved(3, clock, start, func(s State) error {
		if fail {
			return errors.New("disk full")
		}
		saved = append(saved, s)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	start.Items[0].Title = "changed"
	if m.List()[0].Title != "c" {
		t.Fatal("NewSaved kept the caller's slice")
	}
	a, err := m.Create("a")
	if err != nil || a.ID != "8" {
		t.Fatalf("%+v %v: the next id follows Last", a, err)
	}
	if _, err := m.SetDone("3", true); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete("8"); err != nil {
		t.Fatal(err)
	}
	if len(saved) != 3 || saved[0].Last != 8 || len(saved[0].Items) != 2 || !saved[1].Items[0].Done ||
		len(saved[2].Items) != 1 {
		t.Fatalf("saves %+v", saved)
	}
	before := m.List()
	fail = true
	if _, err := m.Create("x"); !errors.Is(err, ErrNotSaved) {
		t.Fatal(err)
	}
	if _, err := m.SetDone("3", false); !errors.Is(err, ErrNotSaved) {
		t.Fatal(err)
	}
	if err := m.Delete("3"); !errors.Is(err, ErrNotSaved) {
		t.Fatal(err)
	}
	if got := m.List(); len(got) != 1 || got[0] != before[0] {
		t.Fatalf("a refused save changed the list: %+v", got)
	}
	fail = false
	if b, _ := m.Create("b"); b.ID != "9" {
		t.Fatalf("a refused create used up an id or reused one: %+v", b)
	}
}

func TestNewSavedRefusesABadState(t *testing.T) {
	todo := func(id string) Todo { return Todo{ID: id, Title: "t", CreatedAt: clock()} }
	for name, s := range map[string]State{
		"too many":   {Last: 3, Items: []Todo{todo("1"), todo("2"), todo("3")}},
		"duplicate":  {Last: 2, Items: []Todo{todo("1"), todo("1")}},
		"past last":  {Last: 1, Items: []Todo{todo("2")}},
		"zero":       {Last: 1, Items: []Todo{todo("0")}},
		"not number": {Last: 1, Items: []Todo{todo("a")}},
		"leading 0":  {Last: 10, Items: []Todo{todo("01")}},
	} {
		if _, err := NewSaved(2, clock, s, nil); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestValidTitle(t *testing.T) {
	for title, want := range map[string]bool{
		"Buy m": true, "é": true, "": false, " a": false, "a ": false, "abcdef": false, "a\x1b[2J": false,
		"a\u202eb": false, "a\u2028b": false, "\xff": false, "a\tb": false,
	} {
		if got := ValidTitle(title, 5); got != want {
			t.Errorf("%q: %v, want %v", title, got, want)
		}
	}
}

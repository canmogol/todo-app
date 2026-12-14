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

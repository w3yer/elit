package main

import (
	"bufio"
	"errors"
	"strings"
	"testing"
)

func TestMemoryStoreOperations(t *testing.T) {
	s := NewMemoryStore()
	if got := s.List(); len(got) != 0 {
		t.Fatalf("new store should be empty")
	}
	if _, err := s.Add("   ", 2); !errors.Is(err, ErrInvalid) {
		t.Fatalf("blank title: %v", err)
	}
	if _, err := s.Add("bad priority", 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("priority 0: %v", err)
	}
	if _, err := s.Add("bad priority", 4); !errors.Is(err, ErrInvalid) {
		t.Fatalf("priority 4: %v", err)
	}
	first, err := s.Add("Изучить Go", 2)
	if err != nil || first.ID != 1 || first.Status != "new" {
		t.Fatalf("first add: %+v, %v", first, err)
	}
	second, err := s.Add("Написать API", 3)
	if err != nil || second.ID != 2 {
		t.Fatalf("second add: %+v, %v", second, err)
	}
	if err := s.Complete(1); err != nil {
		t.Fatal(err)
	}
	if err := s.Complete(1); err != nil {
		t.Fatal(err)
	}
	got, err := s.Get(1)
	if err != nil || got.Status != "done" {
		t.Fatalf("complete: %+v, %v", got, err)
	}
	if _, err := s.Get(999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing Get: %v", err)
	}
	if err := s.Complete(99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing Complete: %v", err)
	}
	if err := s.Delete(1); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second Delete: %v", err)
	}
	third, err := s.Add("Третья задача", 1)
	if err != nil || third.ID != 3 {
		t.Fatalf("deleted ID was reused: %+v, %v", third, err)
	}
	copyList := s.List()
	copyList[0].Title = "изменено снаружи"
	if s.List()[0].Title != "Написать API" {
		t.Fatal("List exposed internal slice")
	}
}

func TestRunHandlesCommandsAndEOF(t *testing.T) {
	input := "2\n1\nИзучить Go\n2\n2\n3\n1\n3\n1\n4\n1\n4\n1\n5\n99\n6\nnew\nunknown\n0\n"
	var store TaskStore = NewMemoryStore()
	run(store, bufio.NewScanner(strings.NewReader(input)))
	if len(store.List()) != 0 {
		t.Fatalf("expected no tasks after delete, got %+v", store.List())
	}
}

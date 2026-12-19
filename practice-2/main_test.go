package main

import "testing"

func TestStatusLabel(t *testing.T) {
	cases := map[string]string{"new": "Новая", "in_progress": "В работе", "done": "Завершена", "blocked": "Неизвестный статус", "": "Неизвестный статус"}
	for input, want := range cases {
		if got := statusLabel(input); got != want {
			t.Errorf("statusLabel(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestCountStatus(t *testing.T) {
	if got := countStatus([]string{"done", "new", "done"}, "done"); got != 2 {
		t.Fatalf("got %d, want 2", got)
	}
	if got := countStatus([]string{}, "done"); got != 0 {
		t.Fatalf("empty slice: got %d, want 0", got)
	}
	if got := countStatus([]string{"new"}, "done"); got != 0 {
		t.Fatalf("missing status: got %d, want 0", got)
	}
}

func TestFindAndPercent(t *testing.T) {
	statuses := []string{"new", "done", "done"}
	if got := findStatus(statuses, "done"); got != 1 {
		t.Fatalf("findStatus = %d, want 1", got)
	}
	if got := findStatus(statuses, "missing"); got != -1 {
		t.Fatalf("missing status = %d, want -1", got)
	}
	if got := completionPercent(statuses); got != 200.0/3 {
		t.Fatalf("completionPercent = %v", got)
	}
	if got := completionPercent([]string{}); got != 0 {
		t.Fatalf("empty percent = %v, want 0", got)
	}
}

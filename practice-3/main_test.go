package main

import "testing"

func TestTaskMethodsAndFind(t *testing.T) {
	tasks := []Task{{ID: 1, Title: "one", Status: "new", Priority: 1}, {ID: 2, Title: "two", Status: "in_progress", Priority: 2}}
	found := findTaskByID(tasks, 2)
	if found == nil {
		t.Fatal("expected task")
	}
	found.Complete()
	if !found.SetPriority(3) {
		t.Fatal("priority 3 should be accepted")
	}
	if tasks[1].Status != "done" || tasks[1].Priority != 3 {
		t.Fatalf("changes not applied to source slice: %+v", tasks[1])
	}
	if found.SetPriority(0) || found.SetPriority(4) {
		t.Fatal("invalid priority accepted")
	}
	if tasks[1].Priority != 3 {
		t.Fatal("invalid priority changed task")
	}
	if findTaskByID(tasks, 99) != nil || findTaskByID([]Task{}, 1) != nil {
		t.Fatal("missing task should return nil")
	}
}

func TestSummaryAndFilter(t *testing.T) {
	task := Task{ID: 2, Title: "Освоить функции", Status: "in_progress", Priority: 2}
	if got := task.Summary(); got != "#2 Освоить функции [in_progress], приоритет 2" {
		t.Fatalf("unexpected summary: %s", got)
	}
	filtered := tasksByStatus([]Task{task, {ID: 3, Status: "done"}}, "done")
	if len(filtered) != 1 || filtered[0].ID != 3 {
		t.Fatalf("unexpected filter: %+v", filtered)
	}
	if got := tasksByStatus([]Task{task}, "missing"); len(got) != 0 {
		t.Fatalf("expected empty filter, got %+v", got)
	}
	if (Task{}).ID != 0 || (Task{}).Title != "" {
		t.Fatal("unexpected zero values")
	}
}

package todo

import (
	"fmt"
	"testing"
	"time"
)

// memStore is a simple in-memory implementation of Store for testing Service.
type memStore struct {
	tasks  []Task
	nextID int
}

func newMemStore() *memStore {
	return &memStore{
		tasks:  []Task{},
		nextID: 0, // first ID will be 0
	}
}

func (m *memStore) Create(desc string) (Task, error) {
	t := Task{
		ID:          m.nextID,
		Description: desc,
		CreatedAt:   time.Now(),
		IsCompleted: false,
		IsDeleted:   false,
	}
	m.nextID++
	m.tasks = append(m.tasks, t)
	return t, nil
}

func (m *memStore) GetByID(id int) (Task, error) {
	if id < 0 || id >= len(m.tasks) {
		return Task{}, fmt.Errorf("not found")
	}
	return m.tasks[id], nil
}

func (m *memStore) GetAll() ([]Task, error) {
	out := make([]Task, len(m.tasks))
	copy(out, m.tasks)
	return out, nil
}

func (m *memStore) Update(id int, u TaskUpdate) error {
	if id < 0 || id >= len(m.tasks) {
		return fmt.Errorf("not found")
	}
	t := m.tasks[id]
	if u.Description != "" {
		t.Description = u.Description
	}
	if u.IsCompleted {
		t.IsCompleted = true
	}
	if u.IsDeleted {
		t.IsDeleted = true
	}
	m.tasks[id] = t
	return nil
}

func (m *memStore) Close() error { return nil }

func TestService_AddAndGetAndList(t *testing.T) {
	ms := newMemStore()
	svc := NewService(ms)

	t1, err := svc.AddTask("first task")
	if err != nil {
		t.Fatalf("AddTask error: %v", err)
	}
	if t1.ID != 0 {
		t.Fatalf("expected first task ID=0, got %d", t1.ID)
	}

	t2, err := svc.AddTask("second task")
	if err != nil {
		t.Fatalf("AddTask error: %v", err)
	}
	if t2.ID != 1 {
		t.Fatalf("expected second task ID=1, got %d", t2.ID)
	}

	got1, err := svc.GetTaskByID(0)
	if err != nil {
		t.Fatalf("GetTaskByID(0) error: %v", err)
	}
	if got1.Description != "first task" {
		t.Fatalf("unexpected first task: %#v", got1)
	}

	all, err := svc.GetAllTasks()
	if err != nil {
		t.Fatalf("GetAllTasks error: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(all))
	}
}

func TestService_CompleteAndDelete(t *testing.T) {
	ms := newMemStore()
	svc := NewService(ms)

	task, err := svc.AddTask("some task")
	if err != nil {
		t.Fatalf("AddTask error: %v", err)
	}

	if err := svc.CompleteTask(task.ID); err != nil {
		t.Fatalf("CompleteTask error: %v", err)
	}
	if err := svc.DeleteTask(task.ID); err != nil {
		t.Fatalf("DeleteTask error: %v", err)
	}

	got, err := svc.GetTaskByID(task.ID)
	if err != nil {
		t.Fatalf("GetTaskByID error: %v", err)
	}

	if !got.IsCompleted {
		t.Fatalf("expected task to be completed, got %#v", got)
	}
	if !got.IsDeleted {
		t.Fatalf("expected task to be deleted, got %#v", got)
	}
}

func TestService_UpdateDescription(t *testing.T) {
	ms := newMemStore()
	svc := NewService(ms)

	task, err := svc.AddTask("old desc")
	if err != nil {
		t.Fatalf("AddTask error: %v", err)
	}

	if err := svc.UpdateDescription(task.ID, "new desc"); err != nil {
		t.Fatalf("UpdateDescription error: %v", err)
	}

	got, err := svc.GetTaskByID(task.ID)
	if err != nil {
		t.Fatalf("GetTaskByID error: %v", err)
	}

	if got.Description != "new desc" {
		t.Fatalf("expected description 'new desc', got %q", got.Description)
	}
}

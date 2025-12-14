package todo

import (
	"os"
	"path/filepath"
	"testing"
)

// helper to create a temporary path without pre-populating the file
func tmpFilePath(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	return filepath.Join(dir, "tasks.csv")
}

func TestNewCSVStore_EmptyFile(t *testing.T) {
	path := tmpFilePath(t)

	// NewCSVStore should create/open the file and see no tasks.
	store, err := NewCSVStore(path)
	if err != nil {
		t.Fatalf("NewCSVStore error: %v", err)
	}
	defer store.Close()

	if len(store.tasks) != 0 {
		t.Fatalf("expected 0 tasks, got %d", len(store.tasks))
	}

	// With empty file, nextID should be 0 (first task gets ID 0).
	if store.nextID != 0 {
		t.Fatalf("expected nextID=0, got %d", store.nextID)
	}
}

func TestCSVStore_CreateAndPersistAndReload(t *testing.T) {
	path := tmpFilePath(t)

	// First store: create tasks and persist
	store, err := NewCSVStore(path)
	if err != nil {
		t.Fatalf("NewCSVStore error: %v", err)
	}

	task1, err := store.Create("first task")
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if task1.ID != 0 {
		t.Fatalf("expected first task ID=0, got %d", task1.ID)
	}

	task2, err := store.Create("second task")
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}
	if task2.ID != 1 {
		t.Fatalf("expected second task ID=1, got %d", task2.ID)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}

	// Re-open store on same file, tasks should be loaded back with same IDs.
	store2, err := NewCSVStore(path)
	if err != nil {
		t.Fatalf("NewCSVStore (reload) error: %v", err)
	}
	defer store2.Close()

	all, err := store2.GetAll()
	if err != nil {
		t.Fatalf("GetAll error: %v", err)
	}

	if len(all) != 2 {
		t.Fatalf("expected 2 tasks after reload, got %d", len(all))
	}

	if all[0].ID != 0 || all[0].Description != "first task" {
		t.Fatalf("unexpected first task after reload: %#v", all[0])
	}
	if all[1].ID != 1 || all[1].Description != "second task" {
		t.Fatalf("unexpected second task after reload: %#v", all[1])
	}

	// nextID should be len(tasks) == 2, so next Create gets ID=2
	task3, err := store2.Create("third task")
	if err != nil {
		t.Fatalf("Create third task error: %v", err)
	}
	if task3.ID != 2 {
		t.Fatalf("expected third task ID=2, got %d", task3.ID)
	}
}

func TestCSVStore_UpdateAndGetByID(t *testing.T) {
	path := tmpFilePath(t)

	store, err := NewCSVStore(path)
	if err != nil {
		t.Fatalf("NewCSVStore error: %v", err)
	}
	defer store.Close()

	task, err := store.Create("to be updated")
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	// Sleep a tiny bit to make sure CreatedAt is not exactly "now" but we
	// won't assert on it; just ensure it remains non-zero.
	if task.CreatedAt.IsZero() {
		t.Fatalf("expected CreatedAt to be set, got zero value")
	}

	// Mark as completed and deleted
	err = store.Update(task.ID, TaskUpdate{
		IsCompleted: true,
		IsDeleted:   true,
	})
	if err != nil {
		t.Fatalf("Update error: %v", err)
	}

	got, err := store.GetByID(task.ID)
	if err != nil {
		t.Fatalf("GetByID error: %v", err)
	}

	if got.Description != "to be updated" {
		t.Fatalf("expected Description to remain unchanged, got %q", got.Description)
	}
	if !got.IsCompleted {
		t.Fatalf("expected IsCompleted=true, got false")
	}
	if !got.IsDeleted {
		t.Fatalf("expected IsDeleted=true, got false")
	}
}

func TestCSVStore_GetByID_OutOfRange(t *testing.T) {
	path := tmpFilePath(t)

	store, err := NewCSVStore(path)
	if err != nil {
		t.Fatalf("NewCSVStore error: %v", err)
	}
	defer store.Close()

	_, err = store.GetByID(0)
	if err == nil {
		t.Fatalf("expected error getting non-existent task ID 0, got nil")
	}

	// Add one task, valid ID is 0
	_, err = store.Create("only task")
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	// ID 1 should now be out of range (we only have index 0)
	_, err = store.GetByID(1)
	if err == nil {
		t.Fatalf("expected error for out-of-range id 1, got nil")
	}
}

func TestCSVStore_PersistFormat(t *testing.T) {
	path := tmpFilePath(t)

	store, err := NewCSVStore(path)
	if err != nil {
		t.Fatalf("NewCSVStore error: %v", err)
	}

	_, err = store.Create("check format")
	if err != nil {
		t.Fatalf("Create error: %v", err)
	}

	if err := store.Close(); err != nil {
		t.Fatalf("Close error: %v", err)
	}

	// Read raw file content just to ensure it is non-empty.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile error: %v", err)
	}
	if len(data) == 0 {
		t.Fatalf("expected persisted file to be non-empty")
	}
}

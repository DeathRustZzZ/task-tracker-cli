package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DeathRustZzZ/task-tracker-cli/internal/task"
)

func TestTaskStorageRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	want := task.NewTask("Купить хлеб")
	want.Status = task.StatusInProgress
	want.CreatedAt = time.Date(2026, time.December, 31, 12, 0, 0, 123456789, time.UTC)
	want.UpdatedAt = want.CreatedAt.Add(5 * time.Minute)

	if err := SaveTasks(path, []task.Task{want}); err != nil {
		t.Fatal(err)
	}
	tasks, err := LoadTasks(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 {
		t.Fatalf("loaded %d tasks, want 1", len(tasks))
	}

	got := tasks[0]
	if got.ID != want.ID || got.Description != want.Description || got.Status != want.Status ||
		!got.CreatedAt.Equal(want.CreatedAt) || !got.UpdatedAt.Equal(want.UpdatedAt) {
		t.Errorf("loaded task = %+v, want %+v", got, want)
	}
}

func TestSaveTasksReplaceFailure(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tasks.json")
	// Каталог на месте файла заставляет переименование завершиться ошибкой даже под root.
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(path, "existing")
	if err := os.WriteFile(marker, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}

	err := SaveTasks(path, []task.Task{task.NewTask("Купить хлеб")})
	var renameErr *os.LinkError
	if !errors.As(err, &renameErr) || renameErr.Op != "rename" || renameErr.New != path {
		t.Fatalf("SaveTasks error = %v, want rename error for %s", err, path)
	}
	data, err := os.ReadFile(marker)
	if err != nil || string(data) != "keep" {
		t.Fatalf("existing contents changed: data=%q, err=%v", data, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "tasks.json" {
		t.Errorf("directory after failed save = %v, want only tasks.json", entries)
	}
}

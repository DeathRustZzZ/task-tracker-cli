package main

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestNewTask проверяет значения полей сразу после создания задачи.
func TestNewTask(t *testing.T) {
	description := "Купить молоко"
	// Замеряем время до и после вызова, чтобы проверить, что CreatedAt попал в этот интервал.
	before := time.Now()
	task := NewTask(description)
	after := time.Now()

	if task.Description != description {
		t.Errorf("Description = %q, want %q", task.Description, description)
	}

	if task.Status != StatusTodo {
		t.Errorf("Status = %q, want %q", task.Status, StatusTodo)
	}

	if task.ID == uuid.Nil {
		t.Error("ID is the nil UUID")
	}

	if task.CreatedAt.Before(before) || task.CreatedAt.After(after) {
		t.Errorf("CreatedAt = %v, want a time between %v and %v", task.CreatedAt, before, after)
	}

	// При создании задачи обе метки обозначают один и тот же момент.
	if !task.UpdatedAt.Equal(task.CreatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", task.UpdatedAt, task.CreatedAt)
	}
}

// TestNewTaskUniqueIDs проверяет, что две задачи с одинаковым описанием получают разные UUID.
func TestNewTaskUniqueIDs(t *testing.T) {
	first := NewTask("Купить молоко")
	second := NewTask("Купить молоко")

	if first.ID == second.ID {
		t.Errorf("NewTask returned the same ID twice: %s", first.ID)
	}
}

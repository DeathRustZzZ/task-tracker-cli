package task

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

func TestFindTaskIndex(t *testing.T) {
	const firstID = "73c24593-041f-47f3-9f12-6671501bf539"
	tasks := [...]Task{
		{ID: uuid.MustParse(firstID)},
		{ID: uuid.MustParse("73c24598-12ab-4c12-8f12-6671501bf111")},
		{ID: uuid.MustParse("fb8f15d6-96fa-4b86-ba51-ce6dbe263dd4")},
	}

	tests := []struct {
		name      string
		prefix    string
		wantIndex int
		wantError string
	}{
		{"full UUID", firstID, 0, ""},
		{"first task prefix", "73c24593", 0, ""},
		{"second task prefix", "73c24598", 1, ""},
		{"short prefix", "fb8f", 2, ""},
		{"uppercase prefix", "FB8F", 2, ""},
		{"surrounding whitespace", " \tFB8F\n", 2, ""},
		{"ambiguous prefix", "73c245", -1, "ambiguous task ID"},
		{"unknown prefix", "abc123", -1, "task not found"},
		{"empty prefix", "", -1, "task ID is required"},
		{"whitespace only", " \t\n", -1, "task ID is required"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := tasks
			index, err := FindTaskIndex(input[:], tt.prefix)

			if index != tt.wantIndex {
				t.Errorf("index = %d, want %d", index, tt.wantIndex)
			}
			if tt.wantError == "" {
				if err != nil {
					t.Errorf("error = %v, want nil", err)
				}
			} else if err == nil || err.Error() != tt.wantError {
				t.Errorf("error = %v, want %q", err, tt.wantError)
			}
			if input != tasks {
				t.Error("FindTaskIndex modified the input tasks")
			}
		})
	}
}

func TestFindTaskID(t *testing.T) {
	firstID := uuid.MustParse("73c24593-041f-47f3-9f12-6671501bf539")
	secondID := uuid.MustParse("73c24598-12ab-4c12-8f12-6671501bf111")
	tasks := []Task{{ID: firstID}, {ID: secondID}}

	tests := []struct {
		name    string
		prefix  string
		wantID  uuid.UUID
		wantErr error
	}{
		{"full UUID", firstID.String(), firstID, nil},
		{"unique prefix", " \t73C24598\n", secondID, nil},
		{"unknown prefix", "abc123", uuid.Nil, ErrTaskNotFound},
		{"ambiguous prefix", "73c245", uuid.Nil, ErrAmbiguousTaskID},
		{"empty prefix", "", uuid.Nil, ErrTaskIDRequired},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := FindTaskID(tasks, tt.prefix)
			if id != tt.wantID {
				t.Errorf("ID = %s, want %s", id, tt.wantID)
			}
			if err != tt.wantErr {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

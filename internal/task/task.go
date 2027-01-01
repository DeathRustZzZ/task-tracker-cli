package task

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Status обозначает этап выполнения задачи. В JSON статус записывается строкой.
type Status string

var (
	ErrTaskNotFound    = errors.New("task not found")
	ErrAmbiguousTaskID = errors.New("ambiguous task ID")
	ErrTaskIDRequired  = errors.New("task ID is required")
)

// Допустимые статусы задачи в порядке её выполнения.
const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in-progress"
	StatusDone       Status = "done"
)

// Task хранит данные задачи. Теги json задают имена полей при сериализации.
type Task struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// NewTask создаёт задачу с новым UUID и начальным статусом todo.
func NewTask(description string) Task {
	// Для новой задачи время создания и время последнего обновления совпадают.
	now := time.Now()
	return Task{
		ID:          uuid.New(),
		Description: description,
		Status:      StatusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// FindTaskIndex возвращает индекс задачи с единственным совпадением по префиксу UUID.
func FindTaskIndex(tasks []Task, prefix string) (int, error) {
	prefix = strings.ToLower(strings.TrimSpace(prefix))
	if prefix == "" {
		return -1, ErrTaskIDRequired
	}

	foundIndex := -1
	for i, task := range tasks {
		if !strings.HasPrefix(task.ID.String(), prefix) {
			continue
		}
		if foundIndex != -1 {
			return -1, ErrAmbiguousTaskID
		}
		foundIndex = i
	}

	if foundIndex == -1 {
		return -1, ErrTaskNotFound
	}
	return foundIndex, nil
}

// FindTaskID возвращает UUID задачи с единственным совпадением по префиксу.
func FindTaskID(tasks []Task, prefix string) (uuid.UUID, error) {
	index, err := FindTaskIndex(tasks, prefix)
	if err != nil {
		return uuid.Nil, err
	}
	return tasks[index].ID, nil
}

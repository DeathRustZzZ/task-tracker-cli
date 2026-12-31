package task

import (
	"time"

	"github.com/google/uuid"
)

// Status обозначает этап выполнения задачи. В JSON статус записывается строкой.
type Status string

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

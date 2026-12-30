package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

func main() {
	// Пишем диагностику в stderr, чтобы stdout можно было перенаправить отдельно.
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	slog.SetDefault(slog.New(handler))
	slog.Info("Start application")

	// os.Args[0] содержит имя программы, за ним идут команда и её аргументы.
	userArg := os.Args
	if len(userArg) < 2 {
		slog.Info("No command provided")
		return
	}
	command := userArg[1]
	slog.Debug("Command received", "command", command)

	switch command {
	case "add":
		{
			// Проверяем длину до чтения os.Args[2], чтобы избежать паники при вызове add без описания.
			if len(userArg) < 3 {
				slog.Info("Error: task description is required")
				return
			}
			description := userArg[2]
			// TrimSpace нужен для проверки пустого ввода. В задачу передаём исходный текст.
			if strings.TrimSpace(description) == "" {
				slog.Info("Error: task description cannot be empty")
				return
			}
			// Создаём задачу в памяти и выводим её в stdout.
			task := NewTask(description)
			slog.Debug("Task created", "taskID", task.ID)
			fmt.Printf("%+v\n", task)
		}
	// Остальные команды пока только сообщают о выбранном действии.
	case "update":
		slog.Info("Updating task ...")
	case "delete":
		slog.Info("Deleting task ...")
	case "mark-in-progress":
		slog.Info("Marking task as in progress ...")
	case "mark-done":
		slog.Info("Marking task as done ...")
	case "list":
		slog.Info("Listing tasks ...")
	default:
		// Сообщение пользователю видно при любом уровне логирования.
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		slog.Debug("Unknown command", "command", command)
	}
}

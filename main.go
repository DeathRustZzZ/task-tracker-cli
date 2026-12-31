package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/DeathRustZzZ/task-tracker-cli/internal/storage"
	"github.com/DeathRustZzZ/task-tracker-cli/internal/task"
)

const taskFile = "tasks.json"

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	// Пишем диагностику в stderr, чтобы stdout можно было перенаправить отдельно.
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	slog.SetDefault(slog.New(handler))
	slog.Info("Start application")

	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "No command provided. Usage: task-cli <command> [arguments]")
		return 1
	}
	command := args[0]
	slog.Debug("Command received", "command", command)

	switch command {
	case "add":
		if len(args) == 1 {
			fmt.Fprintln(os.Stderr, "A task description is required. Usage: task-cli add \"description\"")
			return 1
		}
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "add expects exactly one description argument. Quote descriptions with spaces.")
			return 1
		}
		description := args[1]
		if strings.TrimSpace(description) == "" {
			fmt.Fprintln(os.Stderr, "Task description cannot be empty.")
			return 1
		}
		tasks, err := storage.LoadTasks(taskFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		created := task.NewTask(description)
		if err := storage.SaveTasks(taskFile, append(tasks, created)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		slog.Debug("Task created", "taskID", created.ID)
		fmt.Printf("%+v\n", created)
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
		tasks, err := storage.LoadTasks(taskFile)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		for _, task := range tasks {
			fmt.Printf("%+v\n", task)
		}
	default:
		// Сообщение пользователю видно при любом уровне логирования.
		fmt.Fprintf(os.Stderr, "Unknown command: %q. Available commands: add, update, delete, mark-in-progress, mark-done, list.\n", command)
		return 1
	}
	return 0
}

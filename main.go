package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

func main() {
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	slog.SetDefault(slog.New(handler))
	slog.Info("Start application")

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
			if len(userArg) < 3 {
				slog.Info("Error: task description is required")
				return
			}
			description := userArg[2]
			if strings.TrimSpace(description) == "" {
				slog.Info("Error: task description cannot be empty")
				return
			}
			task := NewTask(description)
			slog.Debug("Task created", "taskID", task.ID)
			fmt.Printf("%+v\n", task)
		}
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
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		slog.Debug("Unknown command", "command", command)
	}
}

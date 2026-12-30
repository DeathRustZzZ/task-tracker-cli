package main

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
)

func main() {
	slog.Info("Start application")
	userArg := os.Args
	if len(userArg) < 2 {
		fmt.Println("No command provided")
		return
	}
	command := userArg[1]

	switch command {
	case "add":
		{
			if len(userArg) < 3 {
				fmt.Println("Error: task description is required")
				return
			}
			description := userArg[2]
			if strings.TrimSpace(description) == "" {
				fmt.Println("Error: task description cannot be empty")
				return
			}
			task := NewTask(description)
			fmt.Printf("%+v\n", task)
		}
	case "update":
		fmt.Println("Updating task ...")
	case "delete":
		fmt.Println("Deleting task ...")
	case "mark-in-progress":
		fmt.Println("Marking task as in progress ...")
	case "mark-done":
		fmt.Println("Marking task as done ...")
	case "list":
		fmt.Println("Listing tasks ...")
	default:
		fmt.Printf("Unknown command: %s\n", command)
	}
}

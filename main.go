package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Start application")
	userArg := os.Args
	if len(userArg) < 2 {
		fmt.Println("No command provided")
		return
	}
	command := userArg[1]

	switch command {
	case "add":
		fmt.Println("Adding task ...")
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

	fmt.Printf("Command: %s ", command)
}

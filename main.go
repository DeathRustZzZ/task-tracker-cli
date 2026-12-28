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
	fmt.Printf("Command: %s \nDescription: %s \n", userArg[1], userArg[2])
}

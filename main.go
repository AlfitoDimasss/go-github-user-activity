package main

import (
	"bufio"
	"fmt"
	"go-github-user-activity/internal/handler"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("=== Go GitHub User Activity ===")
	fmt.Println("Type 'help' to see command")
	fmt.Println("Type 'exit' to close")
	fmt.Println("=================================")

	for {
		fmt.Print("\ngithub-activity ")

		input, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading command: ", err)
			continue
		}

		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}

		if len(parts) > 1 {
			fmt.Println("Too much arguments")
			continue
		}

		switch parts[0] {
		case "help":
			fmt.Println("Commands:")
			fmt.Println("help                Show help")
			fmt.Println("exit                Exit application")
			fmt.Println("<github-username>   Show user activity")
		case "exit":
			fmt.Println("Exit")
			return
		default:
			if err := handler.PrintUserActivity(parts[0]); err != nil {
				fmt.Println("Error:", err)
			}
		}
	}
}

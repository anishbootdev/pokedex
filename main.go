package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	cfg := newConfig()
	commands := getCommands()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()

		words := cleanInput(input)
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		args := []string{}
		if len(words) > 0 {
			args = words[1:]
		}
		command, exists := commands[commandName]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(cfg, args); err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}
}

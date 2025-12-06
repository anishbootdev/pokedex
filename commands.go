package main

import (
	"fmt"
	"os"
)

// getCommands returns a map of all supported CLI commands
func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Show this help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Show next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show previous 20 location areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Show details about this location area",
			callback:    commandExplore,
		},
	}
}

// commandHelp displays all available commands
func commandHelp(cfg *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("\nUsage:")
	fmt.Println()

	commands := getCommands()
	for _, command := range commands {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}

// commandExit exits the application
func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

// commandMap fetches and displays the next page of location areas
func commandMap(cfg *config, args []string) error {
	areas, err := fetchLocationAreas(cfg, cfg.nextURL)
	if err != nil {
		return err
	}

	for _, area := range areas.Results {
		fmt.Println(area.Name)
	}

	cfg.nextURL = areas.Next
	cfg.previousURL = areas.Previous
	return nil
}

// commandMapb fetches and displays the previous page of location areas
func commandMapb(cfg *config, args []string) error {
	if cfg.previousURL == nil {
		return fmt.Errorf("you're on the first page")
	}

	areas, err := fetchLocationAreas(cfg, cfg.previousURL)
	if err != nil {
		return err
	}

	for _, area := range areas.Results {
		fmt.Println(area.Name)
	}

	cfg.nextURL = areas.Next
	cfg.previousURL = areas.Previous
	return nil
}

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("need to pass the area name")
	}
	area, err := fetchLocationArea(cfg, args[0])
	if err != nil {
		return fmt.Errorf("error in calling the api")
	}
	fmt.Printf("Exploring %s...\n", args[0])
	for _, pokemonEncounters := range area.PokemonEncounters {
		fmt.Println("-" + pokemonEncounters.Pokemon.Name)
	}
	return nil
}

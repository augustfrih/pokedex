package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/augustfrih/pokedex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(config *pokeapi.Config, args[]string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous 20 locations",
			callback:    commandMapb,
		},
		"explore": {
			name:				 "explore",
			description: "Displays a list of the pokemon located in an area",
			callback:		 commandExplore,
		},
	}
}

func cleanInput(text string) []string {
	words := strings.Fields(text)

	for i := range words {
		words[i] = strings.ToLower(words[i])
	}
	return words
}

func commandExit(config *pokeapi.Config, args[]string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandExplore(config *pokeapi.Config, args[]string) error {
	url := "https://pokeapi.co/api/v2/location-area/" + args[1]
	pokemon, err := pokeapi.GetPokemon(config, url)
	if err != nil {
		return fmt.Errorf("GetPokemon failed with error: %v", err)
	}
	for _, pokemon := range pokemon {
		fmt.Println(pokemon)
	}
	return nil
}

func commandHelp(config *pokeapi.Config, args[]string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for _, command := range getCommands() {
		fmt.Println(command.name, ": ", command.description)
	}
	return nil
}

func commandMap(config *pokeapi.Config, args[]string) error {
	locations, err := pokeapi.GetLocations(config, config.Next)
	if err != nil {
		return fmt.Errorf("GetLocations failed with error: %v", err)
	}
	for _, location := range locations {
		fmt.Println(location)
	}
	err = pokeapi.GetLinks(config, config.Next)
	return nil
}

func commandMapb(config *pokeapi.Config, args[]string) error {
	if config.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	locations, err := pokeapi.GetLocations(config, config.Previous)
	if err != nil {
		return fmt.Errorf("GetLocations failed with error: %v", err)
	}
	for _, location := range locations {
		fmt.Println(location)
	}
	err = pokeapi.GetLinks(config, config.Previous)
	if err != nil {
		return fmt.Errorf("GetLinks failed with error: %v", err)
	}
	return nil
}

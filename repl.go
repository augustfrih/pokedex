package main

import (
	"fmt"
	"os"
	"strings"
	"pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name: 			 "help",
			description: "Displays a help message",
			callback:		 commandHelp,
		},
		"map": {
			name:				 "map",
			description: "Displays next 20 locations",
			callback: 	 commandMap,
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

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")
	for _, command := range getCommands() {
		fmt.Println(command.name, ": ", command.description)
	}
	return nil
}

func commandMap(config) error {
	locations := getLocations(*config)
	// TODO update next and previous conf
	return nil
}

package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/augustfrih/pokedex/internal/pokeapi"
)


func main() {
	scanner := bufio.NewScanner(os.Stdin)
	config := pokeapi.Config{
		Next: 			"https://pokeapi.co/api/v2/location-area/?limit=20&offset=0",
		Previous:		"",
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		command := cleanInput(input)[0]
		realCommand, ok := getCommands()[command]
		if ok {
			realCommand.callback(&config)
		} else {
			fmt.Println("Unknown command")
		}
	}
}

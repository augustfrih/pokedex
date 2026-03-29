package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/augustfrih/pokedex/internal/pokeapi"
	"github.com/augustfrih/pokedex/internal/pokecache"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	config := pokeapi.Config{
		Next:     "https://pokeapi.co/api/v2/location-area/?limit=20&offset=0",
		Previous: "",
		Cache:    pokecache.NewCache(5 * time.Second),
	}
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		command := cleanInput(scanner.Text())
		realCommand, ok := getCommands()[command[0]]
		if ok {
			realCommand.callback(&config, command)
		} else {
			fmt.Println("Unknown command")
		}
	}
}

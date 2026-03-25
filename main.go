package main

import (
	"bufio"
	"fmt"
	"os"
)


func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := scanner.Text()
		command := cleanInput(input)[0]
		realCommand, ok := getCommands()[command]
		if ok {
			realCommand.callback()
		} else {
			fmt.Println("Unknown command")
		}
	}
}

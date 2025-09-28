package main

import (
	"fmt"
)


func commandHelp() error {
	fmt.Print("Pokedex CLI - available commands:\n\n")
	for _, v := range getCommands() {
		fmt.Printf("%s		%s\n", v.name, v.description)
	}
	fmt.Println()
	return nil
}

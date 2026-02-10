package main

import "fmt"

func commandHelp(cfg *config, args ...string) error {
	fmt.Print("Welcome to the Pokedex! \n")
	fmt.Print("Usage: \n")
	for _, command := range getCommands() {
		fmt.Printf("%s: %s \n", command.name, command.description)
	}
	return nil
}

package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")
	if len(cfg.pokedex) < 1 {
		fmt.Println("There is no pokemon in your Pokedex")
		return nil
	}
	for k := range cfg.pokedex {
		fmt.Printf("	- %s", k)
	}
	return nil
}

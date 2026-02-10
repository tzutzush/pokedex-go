package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("Argument missing")
	}
	if len(cfg.pokedex) < 1 {
		return errors.New("There is no pokemon in your Pokedex")
	}
	pokemonToInspect := args[0]

	for k, v := range cfg.pokedex {
		if k == pokemonToInspect {
			fmt.Printf("Name: %s \n", v.Name)
			fmt.Printf("Height: %v \n", v.Height)
			fmt.Printf("Weight: %v \n", v.Weight)
			fmt.Printf("Stats:\n")
			for _, stat := range v.Stats {
				fmt.Printf("		-%s: %d\n", stat.Stat.Name, stat.BaseStat)
			}
			fmt.Printf("Types:\n")
			for _, pokemontype := range v.Types {
				fmt.Printf("		- %s\n", pokemontype.Type.Name)
			}
		} else {
			fmt.Println("Pokemon is not in your Pokedex")
		}
	}
	return nil
}

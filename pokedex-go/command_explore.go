package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("Area argument missing")
	}

	data, err := cfg.pokeapiClient.ListPokemonsByArea(args[0])
	if err != nil {
		return err
	}
	for _, pokemon := range data.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name + "\n")
	}
	return nil
}

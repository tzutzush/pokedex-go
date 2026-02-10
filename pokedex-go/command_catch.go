package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) == 0 {
		return errors.New("Area argument missing")
	}
	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	pokemonData, err := cfg.pokeapiClient.GetPokemonData(pokemonName)
	if err != nil {
		return err
	}
	baseExperience := pokemonData.BaseExperience
	chanceToCatch := baseExperience / 10 * (rand.IntN(5) + 1)
	if chanceToCatch < 75 {
		cfg.pokedex[pokemonName] = pokemonData
		fmt.Printf("%s was caught!\n", pokemonName)
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}
	return nil
}

package pokeapi

import (
	"encoding/json"
	"io"
)

func (c *Client) GetPokemonData(name string) (PokemonEntity, error) {
	url := baseURL + "/pokemon/" + name

	if data, ok := c.pokeCache.Get(url); ok {
		pokemonData := PokemonEntity{}
		err := json.Unmarshal(data, &pokemonData)
		if err != nil {
			return PokemonEntity{}, err
		}
		return pokemonData, nil
	}
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return PokemonEntity{}, err
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokemonEntity{}, err
	}
	defer resp.Body.Close()

	pokemonData := PokemonEntity{}
	err = json.Unmarshal(data, &pokemonData)
	if err != nil {
		return PokemonEntity{}, err
	}

	c.pokeCache.Add(url, data)
	return pokemonData, nil
}

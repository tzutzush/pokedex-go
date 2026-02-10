package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

func (c *Client) ListPokemonsByArea(area string) (RespShallowPokemons, error) {
	var pokemons RespShallowPokemons
	url := baseURL + "/location-area/" + area
	fmt.Println(url)

	if data, ok := c.pokeCache.Get(url); ok {
		err := json.Unmarshal(data, &pokemons)
		if err != nil {
			return pokemons, err
		}
		return pokemons, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return pokemons, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return pokemons, err
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return pokemons, err
	}

	err = json.Unmarshal(data, &pokemons)
	if err != nil {
		log.Fatal(err)
		return pokemons, err
	}

	c.pokeCache.Add(url, data)
	return pokemons, nil
}

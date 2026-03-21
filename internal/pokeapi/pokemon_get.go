package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
)

func (c *Client) PokemonInfoGet(pokemonName string) (Pokemon, error) {
	if pokemonName == "" {
		return Pokemon{}, fmt.Errorf("Pokemon name empty")
	}
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName + "/"

	var pokemon_info Pokemon

	val, ok := c.cache.Get(url)
	if ok {
		err := json.Unmarshal(val, &pokemon_info)
		if err != nil {
			return Pokemon{}, fmt.Errorf("Data error")
		}
		return pokemon_info, nil
	}

	res, err := c.httpClient.Get(url)
	if err != nil {
		return Pokemon{}, fmt.Errorf("Url error")
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, fmt.Errorf("Reading Error")
	}

	c.cache.Add(url, body)

	err = json.Unmarshal(body, &pokemon_info)
	if err != nil {
		return Pokemon{}, fmt.Errorf("Data error")
	}
	return pokemon_info, nil
}

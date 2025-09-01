package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"fmt"
)

func (c *Client) ListPokemons(locationName string) (PokemonAreaResponse, error) {
	url := baseURL + "/location-area/" + locationName
	

	if val, ok := c.cache.Get(url); ok {
		pokemonAreaResp := PokemonAreaResponse{}
		err := json.Unmarshal(val, &pokemonAreaResp)
		if err != nil {
			return PokemonAreaResponse{}, err
		}

		fmt.Println("Cache hit for URL:", url)

		return pokemonAreaResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonAreaResponse{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonAreaResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return PokemonAreaResponse{}, fmt.Errorf("Error: %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokemonAreaResponse{}, err
	}

	pokemonAreaResp := PokemonAreaResponse{}
	err = json.Unmarshal(data, &pokemonAreaResp)
	if err != nil {
		return PokemonAreaResponse{}, err
	}

	c.cache.Add(url, data)

	return pokemonAreaResp, nil
}
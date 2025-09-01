package main

import (
	"fmt"
)

func commandExplore(cfg *config, args ...string) error {

	if len(args) != 1 {
		return fmt.Errorf("please provide a location name. Usage: explore <location-name>")
	}

	locationAreName := args[0]

	pokemonResp, err := cfg.pokeapiClient.ListPokemons(locationAreName)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", pokemonResp.Name)
	fmt.Println("Found Pokemon: ")

	for _, pokemon := range pokemonResp.PokemonEncounters {
		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}

	return nil
}

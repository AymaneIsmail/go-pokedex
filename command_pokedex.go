package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {

	pokemons := cfg.caughtPokemon

	if len(pokemons) == 0 {
		fmt.Println("You haven't caught any pokemons yet.")
		return nil
	}

	for _, pokemon := range pokemons {
		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %d\n", pokemon.Height)
		fmt.Printf("Weight: %d\n", pokemon.Weight)
		fmt.Printf("Stats: \n")
		for _, stat := range pokemon.Stats {
			fmt.Printf("  - %s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Printf("Types: \n")
		for _, t := range pokemon.Types {
			fmt.Printf("  - %s\n", t.Type.Name)
		}

	}
	
	return nil
}

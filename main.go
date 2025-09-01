package main

import (
	"time"

	"github.com/AymaneIsmail/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(120*time.Second, time.Minute*5)

	cfg := &config{
		caughtPokemon: map[string]pokeapi.PokemonResponse{},
		pokeapiClient: pokeClient,
	}

	startRepl(cfg)
}

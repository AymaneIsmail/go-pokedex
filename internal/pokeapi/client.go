package pokeapi

import (
	"time"
	"net/http"
	
	"github.com/AymaneIsmail/pokedexcli/internal/pokecache"
)

type Client struct {
	cache pokecache.Cache
	pokedex pokecache.Pokedex
	httpClient http.Client
}

func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		pokedex: pokecache.NewPokedex(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
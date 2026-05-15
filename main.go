package main

import (
	"time"

	"github.com/specialkapa/pokedexcli/internal/pokeapi"
)

const (
	httpClientTimeout = 5 * time.Second
	cacheInterval     = time.Minute * 5
)

func main() {
	pokeClient := pokeapi.NewClient(httpClientTimeout, cacheInterval)
	c := &config{
		pokeapiClient: pokeClient,
	}

	startRepl(c)
}

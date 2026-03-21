package main

import (
	"github.com/NazarM11/pokedexcli/internal/pokeapi"
	"time"
)

func main() {
	client := pokeapi.NewClient(5 * time.Second, 5 * time.Second)
    cfg := &config{
        pokeapiClient: client,
        caughtPokemon: make(map[string]pokeapi.Pokemon),
    }
    repl(cfg)
}

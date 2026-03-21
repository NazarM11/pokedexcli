package main

import "github.com/NazarM11/pokedexcli/internal/pokeapi"

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Prints help text",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Prints all pokemons from selected region",
			callback:    commandExplore,
		},
		"catch": {
			name: "catch",
			description: "Throws a pokeball with a chance to catch it",
			callback: catchPokemon,
		},
		"inspect": {
			name: "inspect",
			description: "Prints chosen pokemon info(if they are caught)",
			callback: inspectPokemon,
		},
		"pokedex": {
			name: "pokedex",
			description: "Prints all pokemons you have caught",
			callback: pokedex,
		},
	}
}

type config struct {
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	caughtPokemon map[string]pokeapi.Pokemon
}

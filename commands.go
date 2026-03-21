package main

import (
	"fmt"
	"math/rand"
	"os"
)

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("help: Displays a help message")
	fmt.Println("exit: Exit the Pokedex")
	fmt.Println("map: Get the next page of locations")
	fmt.Println("mapb: Get the previous page of locations")
	fmt.Println("explore: Prints all pokemons from selected region")
	fmt.Println("catch: Throws a pokeball with a chance to catch it")
	fmt.Println("inspect: Prints chosen pokemon info(if they are caught)")
	fmt.Println("pokedex: Prints all pokemons you have caught)")
	return nil
}

func commandMapf(cfg *config, args []string) error {
	res, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}
	for _, location := range res.Results {
		fmt.Println(location.Name)
	}
	cfg.nextLocationsURL = res.Next
	cfg.prevLocationsURL = res.Previous
	return nil
}

func commandMapb(cfg *config, args []string) error {
	if cfg.prevLocationsURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}
	res, err := cfg.pokeapiClient.ListLocations(cfg.prevLocationsURL)
	if err != nil {
		return err
	}
	for _, location := range res.Results {
		fmt.Println(location.Name)
	}
	cfg.nextLocationsURL = res.Next
	cfg.prevLocationsURL = res.Previous
	return nil
}

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("arg error")
	}
	res, err := cfg.pokeapiClient.LocationAreaGet(args[0])
	if err != nil {
		return err
	}
	for _, data := range res.PokemonEncounters {
		fmt.Println(data.Pokemon.Name)
	}
	return nil
}

func catchPokemon(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("arg error")
	}
	res, err := cfg.pokeapiClient.PokemonInfoGet(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", res.Name)
	dice_roll := rand.Intn(res.BaseExperience)
	if dice_roll < 40 {
		fmt.Printf("%s was caught!\n", res.Name)
		fmt.Println("You may now inspect it with the inspect command.")
		cfg.caughtPokemon[res.Name] = res
	} else {
		fmt.Printf("%s escaped!\n", res.Name)
	}
	return nil
}

func inspectPokemon(cfg *config, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("arg error")
	}
	pokemon, ok := cfg.caughtPokemon[args[0]]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")
	for _, s := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}
	return nil
}

func pokedex(cfg *config, args []string) error {
	fmt.Println("Your Pokedex:")
	for _, data := range cfg.caughtPokemon {
		fmt.Printf("  - %s\n", data.Name)
	}
	return nil
}
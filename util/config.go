package util

import "github.com/octavio-js/pokedex/api"

type Config struct {
	Commands    map[string]CliCommand
	NextURL     string
	PreviousURL *string
	Argument    string
	Pokedex     map[string]api.PokemonResult
}

var Con Config

func init() {
	Con = Config{
		Commands: map[string]CliCommand{
			"exit": {
				Name:        "exit",
				Description: "Exit the Pokedex",
				Callback:    CommandExit,
			},
			"help": {
				Name:        "help",
				Description: "Display a help message",
				Callback:    CommandHelp,
			},
			"map": {
				Name:        "map",
				Description: "Display 20 location areas",
				Callback:    Map,
			},
			"mapb": {
				Name:        "mapb",
				Description: "Display the previous 20 location areas",
				Callback:    MapB,
			},
			"explore": {
				Name:        "explore <area_name>",
				Description: "List all the Pokemon in an area",
				Callback:    Explore,
			},
			"catch": {
				Name:        "catch <pokemon_name>",
				Description: "Catch a Pokemon",
				Callback:    Catch,
			},
			"inspect": {
				Name: "inspect <pokemon_name>",
				Description: "Inspect a Pokemon from your Pokedex",
				Callback: Inspect,
			},
			"pokedex": {
				Name: "pokedex",
				Description: "View all the Pokemons you have caught",
				Callback: Pokedex,
			},
		},
		Pokedex: map[string]api.PokemonResult{},
	}
}

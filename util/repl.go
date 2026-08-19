package util

import (
	"fmt"
	"github.com/octavio-js/pokedex/api"
	"math/rand"
	"os"
	"strings"
)

func CleanInput(text string) []string {
	text = strings.ToLower(strings.Trim(text, " "))
	arr := strings.Split(text, " ")
	var newArr []string

	for _, str := range arr {
		if str == "" {
			continue
		}
		newArr = append(newArr, str)
	}

	return newArr
}

func CommandExit(config *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func CommandHelp(config *Config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage:\n\n")
	for _, val := range config.Commands {
		fmt.Printf("%s: %s\n", val.Name, val.Description)
	}

	return nil
}

func Map(config *Config) error {
	url := config.NextURL
	if config.NextURL == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	maps, err := api.GetMaps(url)
	if err != nil {
		return err
	}

	config.NextURL = maps.Next
	config.PreviousURL = maps.Previous

	for _, loc := range maps.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func MapB(config *Config) error {
	if config.PreviousURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	maps, err := api.GetMaps(*config.PreviousURL)
	if err != nil {
		return err
	}

	config.NextURL = maps.Next
	config.PreviousURL = maps.Previous

	for _, loc := range maps.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func Explore(config *Config) error {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", config.Argument)

	pokemons, err := api.GetLocationInfo(url)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", config.Argument)
	fmt.Println("Found Pokemon:")
	for _, pokemon := range pokemons.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name)
	}

	return nil
}

func Catch(config *Config) error {
	if _, exists := config.Pokedex[config.Argument]; exists {
		fmt.Printf("You have already caught '%s'!\n", config.Argument)
		return nil
	}

	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", config.Argument)

	pokemon, err := api.GetPokemon(url)
	if err != nil {
		return err
	}

	baseCatchChance := 40.0
	probability := baseCatchChance / (baseCatchChance + float64(pokemon.BaseExperience))
	chance := rand.Float64()

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	if chance < probability {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		config.Pokedex[pokemon.Name] = pokemon
		return nil
	}

	fmt.Printf("%s ran away!\n", pokemon.Name)
	return nil
}

func Inspect(config *Config) error {
	if _, exists := config.Pokedex[config.Argument]; !exists {
		fmt.Println("you have not caught that pokemon yet!")
		return nil
	}

	pokemon := config.Pokedex[config.Argument]

	fmt.Println("===========================")
	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("===========================")

	return nil
}

func Pokedex(config *Config) error {
	fmt.Println("Your Pokedex:")
	fmt.Println("===========================")
	for _, pokemon := range config.Pokedex {
		fmt.Println("  - ", pokemon.Name)
	}
	fmt.Println("===========================")
	return nil
}

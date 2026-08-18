package util

import (
	"fmt"
	"os"
	"strings"
	"github.com/octavio-js/pokedex/api"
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

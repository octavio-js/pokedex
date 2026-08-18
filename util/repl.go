package util

import (
	"fmt"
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

func CommandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func CommandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Printf("Usage:\n\n")
	for _, val := range Commands {
		fmt.Printf("%s: %s\n", val.Name, val.Description)
	}

	return nil
}

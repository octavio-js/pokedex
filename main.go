package main

import (
	"bufio"
	"fmt"
	"os"
	"github.com/octavio-js/pokedex/util"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		command := util.CleanInput(scanner.Text())[0]

		if val, ok := util.Con.Commands[command]; ok {
			err := val.Callback(&util.Con)
			if err != nil {
				fmt.Printf("error: %v", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

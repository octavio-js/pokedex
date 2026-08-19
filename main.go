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
		command := util.CleanInput(scanner.Text())

		if val, ok := util.Con.Commands[command[0]]; ok {
			if len(command) > 1 {
				util.Con.Argument = command[1]
			}
			err := val.Callback(&util.Con)
			if err != nil {
				fmt.Printf("error: %v\n", err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

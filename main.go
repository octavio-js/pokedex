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
		str := util.CleanInput(scanner.Text())
		fmt.Printf("Your command was: %s\n", str[0])
	}
}

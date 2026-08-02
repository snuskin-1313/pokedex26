package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/snuskin-1313/pokedex26/internal/pokeapi"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	pokeapi.CMDList = pokeapi.FillCmdList()
	pokeapi.PokemonStorage.Caught = make(map[string]pokeapi.PokemonData)
	conf := pokeapi.Config{}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		if scanner.Err() != nil {
			continue
		}
		userInput := pokeapi.CleanInput(scanner.Text())
		var usercmd string
		var userparam string

		if len(userInput) == 0 {
			fmt.Printf("Retard\n")
		} else if len(userInput) == 1 {
			usercmd = userInput[0]
			userparam = ""
		} else {
			usercmd = userInput[0]
			userparam = userInput[1]
		}

		cmd, exists := pokeapi.CMDList[usercmd]
		if exists {
			cmd.Callback(&conf, userparam)
		}
	}
}

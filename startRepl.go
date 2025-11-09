package main

import (
	"bufio"
	"fmt"
	"os"

	"szkieb/pokedex/internal/api"
)

type config struct {
	client      api.Client
	nextURL     *string
	previousURL *string
	pokedex     map[string]api.PokemonResponse
}

// REPL Read Eval Print Loop
func startRepl(config *config) {
	commands := initializeCommands()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scan := scanner.Scan()
		if !scan {
			break
		}
		userText := cleanInput(scanner.Text())

		if command, ok := commands[userText[0]]; ok == true {
			param := ""
			if len(userText) >= 2 {
				param = userText[1]
			}
			err := command.callback(config, param)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}

	}
}

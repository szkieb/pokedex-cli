package main

import (
	"bufio"
	"fmt"
	"os"
)

// REPL Read Eval Print Loop
func startRepl() {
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

			err := command.callback(command.config)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}

	}
}

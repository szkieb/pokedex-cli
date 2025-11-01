package main

import (
	"errors"
	"fmt"
)

// returns list of  commands
func commandHelp(config *config, _ string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, c := range initializeCommands() {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}

	if len(initializeCommands()) == 0 {
		return errors.New("error getting help")
	}

	return nil
}

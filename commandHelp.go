package main

import (
	"errors"
	"fmt"
)

// returns list of  commands
func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, c := range commands {
		fmt.Printf("%s: %s\n", c.name, c.description)
	}

	if len(commands) == 0 {
		return errors.New("error getting help")
	}

	return nil
}

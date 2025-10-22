package main

import (
	"errors"
	"fmt"
)

// returns list of  commands
func commandHelp() error {
	list := "Welcome to the Pokedex!\nUsage:\n"
	for _, c := range commands {
		list += fmt.Sprintf("%s: %s\n", c.name, c.description)
	}

	if len(list) == 0 || len(commands) == 0 {
		return errors.New("error getting help")
	}

	fmt.Println(list)
	return nil
}

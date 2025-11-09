package main

import "fmt"

func commandPokedex(cfg *config, _ string) error {
	fmt.Println("Your pokedex:")
	for pkmn := range cfg.pokedex {
		fmt.Println(" -", pkmn)
	}

	return nil
}

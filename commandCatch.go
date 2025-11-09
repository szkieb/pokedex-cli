package main

import (
	"fmt"
	"math/rand"
)

func commandCatch(config *config, pokemon string) error {
	if len(pokemon) == 0 {
		fmt.Println("No Pokemon specified.")
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", pokemon)

	pokemonDetails, err := config.client.GetPokemon(pokemon)
	if err != nil {
		return err
	}

	success := makeCatchAttempt(pokemonDetails.BaseExperience)

	if !success {
		fmt.Printf("%v escaped!\n", pokemon)
	} else {
		fmt.Printf("%v was caught!\n", pokemon)
		// save to pokedex
		config.pokedex[pokemon] = pokemonDetails
	}

	return nil
}

func makeCatchAttempt(pokemonCatchDifficulty int) bool {
	rnd := rand.Intn(pokemonCatchDifficulty)
	if rnd <= 30 {
		return true
	}
	return false

}

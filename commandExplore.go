package main

import "fmt"

func commandExplore(config *config, areaName string) error {

	if len(areaName) == 0 {
		fmt.Println("No location specified.")
	}

	fmt.Printf("Exploring %v...\n", areaName)

	locationDetail, err := config.client.GetLocationDetails(areaName)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, pokemon := range locationDetail.PokemonEncounters {
		fmt.Println("-", pokemon.Pokemon.Name)
	}

	return nil
}

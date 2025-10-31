package main

import (
	"fmt"
	"szkieb/pokedex/internal/api"
)

func commandMapBack(config *config) error {
	getUrl := "https://pokeapi.co/api/v2/location-area/"
	if config.previous != nil {
		getUrl = *config.previous
	}
	mapResponse, err := api.GetMap(getUrl)
	if err != nil {
		return err
	}

	for i := range mapResponse.Results {
		fmt.Println(mapResponse.Results[i].Name)
	}

	config.previous = mapResponse.Previous

	config.next = mapResponse.Next

	return nil
}

package main

import (
	"fmt"
	"szkieb/pokedex/internal/api"
)

func commandMapBack(config *config) error {
	getUrl := "https://pokeapi.co/api/v2/location-area/"
	if config.previousURL != nil {
		getUrl = *config.previousURL
	}
	mapResponse, err := api.GetMap(getUrl)
	if err != nil {
		return err
	}

	for i := range mapResponse.Results {
		fmt.Println(mapResponse.Results[i].Name)
	}

	config.previousURL = mapResponse.Previous

	config.nextURL = mapResponse.Next

	return nil
}

package main

import "fmt"

func commandMapBack(config *config) error {
	getUrl := "https://pokeapi.co/api/v2/location-area/"
	if len(config.previous) != 0 {
		getUrl = config.previous
	}

	mapResponse, err := getMap(getUrl)
	if err != nil {
		return err
	}

	for i := range mapResponse.Results {
		fmt.Println(mapResponse.Results[i].Name)
	}

	if mapResponse.Previous != nil {
		config.previous = *mapResponse.Previous
	} else {
		config.previous = ""
	}
	if mapResponse.Next != nil {
		config.next = *mapResponse.Next
	} else {
		config.previous = ""
	}
	return nil
}

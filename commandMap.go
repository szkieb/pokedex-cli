package main

import (
	"fmt"
)

type mapResponse struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(config *config) error {
	getUrl := "https://pokeapi.co/api/v2/location-area/"
	if len(config.next) != 0 {
		getUrl = config.next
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

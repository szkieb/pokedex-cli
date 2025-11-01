package main

import (
	"fmt"
)

func commandMapBack(config *config, _ string) error {

	mapResponse, err := config.client.GetMap(config.previousURL)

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

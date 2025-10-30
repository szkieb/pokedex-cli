package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

func getMap(url string) (mapResponse, error) {
	res, err := http.Get(url)
	if err != nil {
		return mapResponse{}, errors.New("error getting map locations: " + err.Error())
	}
	defer res.Body.Close()
	if res.StatusCode > 299 {
		return mapResponse{}, errors.New("Getting map locations failed with response code: " + strconv.Itoa(res.StatusCode))
	}

	var mapData mapResponse
	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&mapData); err != nil {
		return mapResponse{}, errors.New("error decoding map response: " + err.Error())
	}

	return mapData, nil

}

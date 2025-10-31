package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

const (
	baseURL = "https://pokeapi.co/api/v2/location-area/"
)

func (c *Client) GetMap(url *string) (mapResponse, error) {
	getURL := baseURL
	if url != nil {
		getURL = *url
	}

	req, err := http.NewRequest("GET", getURL, nil)
	if err != nil {
		return mapResponse{}, errors.New("error creating map request: " + err.Error())
	}

	res, err := c.httpClient.Do(req)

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

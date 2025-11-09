package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

const mapBaseURL = "https://pokeapi.co/api/v2/location-area/"

func (c *Client) GetMap(url *string) (mapResponse, error) {
	getURL := mapBaseURL
	if url != nil {
		getURL = *url
	}

	var mapData mapResponse

	if cached, ok := c.cache.Get(getURL); ok == true {
		json.Unmarshal(cached, &mapData)
		return mapData, nil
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

	decoder := json.NewDecoder(res.Body)
	if err := decoder.Decode(&mapData); err != nil {
		return mapResponse{}, errors.New("error decoding map response: " + err.Error())
	}

	if jsoned, err := json.Marshal(mapData); err == nil {
		c.cache.Add(getURL, jsoned)
	} else {
		fmt.Println("error saving map data to cache:" + err.Error())
	}

	return mapData, nil

}

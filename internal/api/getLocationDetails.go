package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

func (c *Client) GetLocationDetails(areaName string) (LocationDetailsResponse, error) {
	if len(areaName) == 0 {
		return LocationDetailsResponse{}, errors.New("No location url provided. Get request aborted.")
	}

	getUrl := mapBaseURL + areaName

	locationResponse := LocationDetailsResponse{}
	if cachedlocationResponse, ok := c.cache.Get(areaName); ok == true {
		json.Unmarshal(cachedlocationResponse, &locationResponse)
		return locationResponse, nil
	}

	req, err := http.NewRequest("GET", getUrl, nil)
	if err != nil {
		return LocationDetailsResponse{}, errors.New("Error creating location details request.")
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return LocationDetailsResponse{}, errors.New("Error creating location details response.")
	}
	if res.StatusCode > 299 {
		return LocationDetailsResponse{}, errors.New("Location details response returned unsuccessful status code:" + strconv.Itoa(res.StatusCode))
	}

	decoder := json.NewDecoder(res.Body)

	if err := decoder.Decode(&locationResponse); err != nil {
		return LocationDetailsResponse{}, errors.New("Error decoding location details response.")
	}

	if cached, err := json.Marshal(locationResponse); err == nil {
		c.cache.Add(areaName, cached)
	} else {
		fmt.Println("Error saving location details response to cache." + err.Error())
	}

	return locationResponse, nil

}

package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

const pokemonBaseURL = "https://pokeapi.co/api/v2/pokemon/"

func (c *Client) GetPokemon(pokemonName string) (PokemonResponse, error) {
	getURL := pokemonBaseURL + pokemonName

	req, err := http.NewRequest("GET", getURL, nil)
	if err != nil {
		return PokemonResponse{}, errors.New("error creating pokemon request: " + err.Error())
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonResponse{}, errors.New("error making pokemon request: " + err.Error())
	}
	if res.StatusCode > 299 {
		return PokemonResponse{}, errors.New("Pokemon response returned bad status code: " + strconv.Itoa(res.StatusCode))
	}

	decoder := json.NewDecoder(res.Body)

	var pokemonData PokemonResponse

	if err := decoder.Decode(&pokemonData); err != nil {
		return PokemonResponse{}, errors.New("error decoding pokemon response: " + err.Error())
	}

	return pokemonData, nil

}

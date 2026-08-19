package api

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/octavio-js/pokedex/cache"
)

var c = cache.NewCache(5 * time.Second)

func GetMaps(url string) (result MapsResult, err error) {
	if val, found := c.Get(url); found {
		var cachedData MapsResult
		cachedErr := json.Unmarshal(val, &cachedData)
		if cachedErr != nil {
			return MapsResult{}, cachedErr
		}

		return cachedData, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return MapsResult{}, err
	}
	defer res.Body.Close()

	var data MapsResult

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return MapsResult{}, err
	}

	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return MapsResult{}, err
	}

	c.Add(url, bytes)

	return data, nil
}

func GetLocationInfo(url string) (result LocationResult, err error) {
	if val, found := c.Get(url); found {
		var cachedData LocationResult
		cachedErr := json.Unmarshal(val, &cachedData)
		if cachedErr != nil {
			return LocationResult{}, cachedErr
		}

		return cachedData, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationResult{}, err
	}
	defer res.Body.Close()

	var data LocationResult

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationResult{}, err
	}

	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return LocationResult{}, err
	}

	c.Add(url, bytes)

	return data, nil
}

func GetPokemon(url string) (result PokemonResult, err error) {
	if val, found := c.Get(url); found {
		var cachedData PokemonResult
		cachedErr := json.Unmarshal(val, &cachedData)
		if cachedErr != nil {
			return PokemonResult{}, cachedErr
		}

		return cachedData, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return PokemonResult{}, err
	}
	defer res.Body.Close()

	var data PokemonResult

	bytes, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonResult{}, err
	}

	err = json.Unmarshal(bytes, &data)
	if err != nil {
		return PokemonResult{}, err
	}

	c.Add(url, bytes)

	return data, nil
}

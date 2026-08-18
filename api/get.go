package api

import (
	"net/http"
	"encoding/json"
)

func GetMaps(url string) (result MapsResult, err error) {
	res, err := http.Get(url)
	if err != nil {
		return MapsResult{}, err
	}
	defer res.Body.Close()

	var data MapsResult

	err = json.NewDecoder(res.Body).Decode(&data)
	if err != nil {
		return MapsResult{}, err
	}

	return data, nil
}

package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Config struct {
	Next     string
	Previous string
}

type LocationList struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func GetLocations(url string) ([]string, error) {
	res, err := http.Get(url)
	if err != nil {
		return []string{}, fmt.Errorf("couldnt get url: %v. error: %v", url, err)
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return []string{}, fmt.Errorf("couldnt read body. error: %v", err)
	}
	if res.StatusCode > 299 {
		return []string{}, fmt.Errorf("response failed with statuscode: %v", res.StatusCode)
	}

	locations := LocationList{}
	err = json.Unmarshal(body, &locations)
	if err != nil {
		return []string{}, fmt.Errorf("couldnt unmarshal body. error: %v", err)
	}
	locationSlice := []string{}

	for _, location := range locations.Results {
		locationSlice = append(locationSlice, location.Name)
	}
	return locationSlice, nil
}

func GetLinks(config *Config, url string) error {
	res, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("couldnt get url: %v. error: %v", url, err)
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return fmt.Errorf("couldnt read body. error: %v", err)
	}
	if res.StatusCode > 299 {
		return fmt.Errorf("response failed with statuscode: %v", res.StatusCode)
	}
	data := LocationList{}
	err = json.Unmarshal(body, &data)
	if err != nil {
		return fmt.Errorf("couldnt unmarshal body. error: %v", err)
	}
	config.Next = data.Next
	config.Previous = data.Previous
	return nil
}

package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/augustfrih/pokedex/internal/pokecache"
)

type Config struct {
	Next     string
	Previous string
	Cache    *pokecache.Cache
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

type PokemonList struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func (config *Config)getData(url string) ([]byte, error) {

	body := []byte{}
	val, ok := config.Cache.Get(url)
	if ok {
		body = val
	} else {
		res, err := http.Get(url)
		if err != nil {
			return []byte{}, fmt.Errorf("couldnt get url: %v. error: %v", url, err)
		}
		body, err = io.ReadAll(res.Body)
		res.Body.Close()

		if err != nil {
			return []byte{}, fmt.Errorf("couldnt read body. error: %v", err)
		}
		if res.StatusCode > 299 {
			return []byte{}, fmt.Errorf("response failed with statuscode: %v", res.StatusCode)
		}

		config.Cache.Add(url, body)
	}


	return body, nil
}


func GetLocations(config *Config, url string) ([]string, error) {
	data, err := config.getData(url)
	if err != nil {
		return []string{}, err
	}
	locations := LocationList{}
	json.Unmarshal(data, &locations)

	locationSlice := []string{}
	for _, location := range locations.Results {
		locationSlice = append(locationSlice, location.Name)
	}
	return locationSlice, nil
}

func GetLinks(config *Config, url string) error {
	data, err := config.getData(url)
	if err != nil {
		return err
	}
	locations := LocationList{}
	json.Unmarshal(data, &locations)

	config.Next = locations.Next
	config.Previous = locations.Previous
	return nil
}

func GetPokemon(config *Config, url string) ([]string, error) {
	data, err := config.getData(url)
	if err != nil {
		return []string{}, err
	}
	pokemonList := PokemonList{}
	json.Unmarshal(data, &pokemonList)
	pokemon := []string{}
	for _, entry := range pokemonList.PokemonEncounters {
		pokemon = append(pokemon, entry.Pokemon.Name)
	}
	return pokemon, nil
}

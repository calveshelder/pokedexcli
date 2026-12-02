package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)


// RespShallowLocations -
type RespShallowLocations struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(conf *config) error {
	//res, err := http.Get("https://pokeapi.co/api/v2/location-area/{id or name}/")
	url := "https://pokeapi.co/api/v2/location-area"
	if conf.nextUrl != nil {
		url = *conf.nextUrl
	}

	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()

	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
	}

	if err != nil {
		log.Fatal(err)
	}

	locationsResp := RespShallowLocations{}

	err = json.Unmarshal(body, &locationsResp)
	if err != nil {
		fmt.Println(err)
	}

	conf.nextUrl = locationsResp.Next
	conf.prevUrl = locationsResp.Previous

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}

	return err
}

func commandMapB(conf *config) error {
	//res, err := http.Get("https://pokeapi.co/api/v2/location-area/{id or name}/")
	url := "https://pokeapi.co/api/v2/location-area"
	if conf.prevUrl != nil {
		url = *conf.prevUrl
	}

	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()

	if res.StatusCode > 299 {
		log.Fatalf("Response failed with status code: %d and \nbody: %s\n", res.StatusCode, body)
	}

	if err != nil {
		log.Fatal(err)
	}

	locationsResp := RespShallowLocations{}

	err = json.Unmarshal(body, &locationsResp)
	if err != nil {
		fmt.Println(err)
	}

	conf.nextUrl = locationsResp.Next
	conf.prevUrl = locationsResp.Previous

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}

	if conf.prevUrl == nil {
		fmt.Println("you're on the first page")
	}

	return err
}


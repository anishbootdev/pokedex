package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const baseURL = "https://pokeapi.co/api/v2"

// fetchLocationAreas fetches location areas from the PokeAPI
// If url is nil, it fetches the first page
func fetchLocationAreas(cfg *config, url *string) (*locationAreasResponse, error) {
	endpoint := baseURL + "/location-area?limit=20"
	if url != nil {
		endpoint = *url
	}
	// Check cache first
	if cachedData, ok := cfg.cache.Get(endpoint); ok {
		var areasResp locationAreasResponse
		if err := json.Unmarshal(cachedData, &areasResp); err == nil {
			return &areasResp, nil
		}
	}

	res, err := cfg.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	cfg.cache.Add(endpoint, body)

	var areasResp locationAreasResponse
	if err := json.Unmarshal(body, &areasResp); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return &areasResp, nil
}

func fetchLocationArea(cfg *config, area string) (*locationAreaResponse, error) {
	if area == "" {
		return nil, errors.New("area is nil")
	}
	endpoint := baseURL + "/location-area/" + area
	// Check cache first
	if cachedData, ok := cfg.cache.Get(endpoint); ok {
		var areasResp locationAreaResponse
		if err := json.Unmarshal(cachedData, &areasResp); err == nil {
			return &areasResp, nil
		}
	}

	res, err := cfg.httpClient.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("error making request: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", res.StatusCode)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	cfg.cache.Add(endpoint, body)

	var areasResp locationAreaResponse
	if err := json.Unmarshal(body, &areasResp); err != nil {
		return nil, fmt.Errorf("error decoding response: %w", err)
	}

	return &areasResp, nil
}

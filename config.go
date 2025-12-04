package main

import (
	"net/http"
	"time"

	pokecache "example.com/anishsurendra/pokedex/internal"
)

// config holds the application configuration including pagination state
type config struct {
	nextURL     *string
	previousURL *string
	httpClient  *http.Client
	cache       pokecache.Cache
}

// newConfig creates a new config with default values
func newConfig() *config {
	return &config{
		httpClient: &http.Client{},
		cache:      pokecache.NewCache(5 * time.Second),
	}
}

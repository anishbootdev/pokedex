package main

// cliCommand represents a CLI command with its name, description, and callback function
type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

// locationArea represents a Pokemon location area from the PokeAPI
type locationArea struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

// locationAreasResponse represents the paginated response from the PokeAPI
type locationAreasResponse struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []locationArea `json:"results"`
}

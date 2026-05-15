// Package pokeapi provides interactions with the pokeapi.co API
//
// TODO: test this package
package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/specialkapa/pokedexcli/internal/pokecache"
)

const baseURL = "https://pokeapi.co/api/v2"

// Client is a struct that encapsulates the cache and HTTP client for
// interacting with the pokeapi.co API. It provides methods for making API
// requests while utilizing caching to improve performance and reduce redundant
// network calls.
type Client struct {
	cache      pokecache.Cache
	httpClient http.Client
}

// NewClient creates a new instance of the Client struct with the specified
// timeout for HTTP requests and cache interval for the in-memory cache.
func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}

// ListLocations retrieves location areas from the pokeapi.co API given a query string.
// It returns a mapPayLoad and an error if the request or decoding fails.
func (c *Client) ListLocations(query string) (mapPayload, error) {
	var payload mapPayload
	fullURL := baseURL + "/location-area/" + query

	if entry, exists := c.cache.Get(fullURL); exists {
		err := json.Unmarshal(entry, &payload)
		if err != nil {
			return mapPayload{}, err
		}

		return payload, nil
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return mapPayload{}, fmt.Errorf("request failed: %w", err)
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return mapPayload{}, fmt.Errorf("request failed: %w", err)
	}
	if res.StatusCode >= 299 {
		return mapPayload{}, fmt.Errorf("request failed with status code: %d", res.StatusCode)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return mapPayload{}, fmt.Errorf("reading response payload failed: %w", err)
	}

	if err := json.Unmarshal(data, &payload); err != nil {
		return mapPayload{}, fmt.Errorf("decoding response payload failed: %w", err)
	}

	c.cache.Add(fullURL, data)

	return payload, nil
}

func (c *Client) ListLocationPokemon(location string) ([]string, error) {
	var pokemon []string
	var payload explorePayload
	fullURL := baseURL + "/location-area/" + location

	if entry, exists := c.cache.Get(fullURL); exists {
		err := json.Unmarshal(entry, &payload)
		if err != nil {
			return []string{}, err
		}
	}

	if payload.GameIndex == (explorePayload{}.GameIndex) {
		req, err := http.NewRequest("GET", fullURL, nil)
		if err != nil {
			return []string{}, fmt.Errorf("request failed: %w", err)
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			return []string{}, fmt.Errorf("request failed: %w", err)
		}
		if res.StatusCode >= 299 {
			return []string{}, fmt.Errorf("request failed with status code: %d", res.StatusCode)
		}
		defer res.Body.Close()

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return []string{}, fmt.Errorf("reading response payload failed: %w", err)
		}

		if err := json.Unmarshal(data, &payload); err != nil {
			return []string{}, fmt.Errorf("decoding response payload failed: %w", err)
		}

		c.cache.Add(fullURL, data)
	}

	for _, encounter := range payload.PokemonEncounters {
		pokemon = append(pokemon, encounter.Pokemon.Name)
	}

	return pokemon, nil
}

func (c *Client) ScoutPokemon(pokemon string) (Pokemon, error) {
	var payload Pokemon
	fullURL := baseURL + "/pokemon/" + pokemon

	if entry, exists := c.cache.Get(fullURL); exists {
		err := json.Unmarshal(entry, &payload)
		if err != nil {
			return payload, err
		}
	}

	if payload.BaseExperience == (Pokemon{}.BaseExperience) {
		req, err := http.NewRequest("GET", fullURL, nil)
		if err != nil {
			return Pokemon{}, fmt.Errorf("request failed: %w", err)
		}

		res, err := c.httpClient.Do(req)
		if err != nil {
			return Pokemon{}, fmt.Errorf("request failed: %w", err)
		}
		if res.StatusCode >= 299 {
			return Pokemon{}, fmt.Errorf("request failed with status code: %d", res.StatusCode)
		}
		defer res.Body.Close()

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return Pokemon{}, fmt.Errorf("reading response payload failed: %w", err)
		}

		if err := json.Unmarshal(data, &payload); err != nil {
			return Pokemon{}, fmt.Errorf("decoding response payload failed: %w", err)
		}

		c.cache.Add(fullURL, data)
	}

	return payload, nil
}

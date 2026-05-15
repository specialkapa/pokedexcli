package main

import (
	"fmt"
	"math/rand"
	"net/url"
	"os"

	"github.com/specialkapa/pokedexcli/internal/pokeapi"
)

// getPaginationQuery constructs the query string for the API request based on the pagination state.
// If backwards is true, it uses the Previous URL; otherwise, it uses the Next URL.
// It returns the query string and an error if the URLs are invalid or if there are no more pages
// to display.
func (c *config) getPaginationQuery(backwards bool) (string, error) {
	if backwards {
		if c.Previous == "" {
			return "", fmt.Errorf("hold your mudscales, still on page 1, nothing to see before that")
		}
		parsedURL, err := url.Parse(c.Previous)
		if err != nil {
			return "", fmt.Errorf("invalid previous URL: %w", err)
		}
		return "?" + parsedURL.RawQuery, nil
	}

	if c.Next == "" && c.Previous == "" {
		return "?offset=0&limit=20", nil
	} else if c.Next == "" {
		return "", fmt.Errorf("no more location areas to display")
	}

	parsedURL, err := url.Parse(c.Next)
	if err != nil {
		return "", fmt.Errorf("invalid next URL: %w", err)
	}
	return "?" + parsedURL.RawQuery, nil
}

// cmdHelp displays the available commands and their descriptions to the user.
func cmdHelp(c *config, args ...string) error {
	fmt.Println()
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()
	for _, cmd := range getCmds() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

// cmdExit terminates the program with a goodbye message.
func cmdExit(c *config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func cmdExplore(c *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("explore requires a location name or id")
	}
	location := args[0]
	pokemon, err := c.pokeapiClient.ListLocationPokemon(location)
	if err != nil {
		return err
	}
	for _, p := range pokemon {
		fmt.Println(p)
	}
	return nil
}

var pokedex = make(map[string]pokeapi.Pokemon)

func cmdCatch(c *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("catch requires a pokemon name or id")
	}
	nameOrID := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", nameOrID)
	pokemon, err := c.pokeapiClient.ScoutPokemon(nameOrID)
	if err != nil {
		return err
	}

	randint := rand.Intn(300)
	if captured := pokemon.BaseExperience > randint; captured {
		pokedex[pokemon.Name] = pokemon
		fmt.Printf("%s captured!\n", pokemon.Name)
		fmt.Println("You may now inspect it with the inspect command\n")
		return nil
	}
	fmt.Printf("%s escaped!\n", pokemon.Name)
	return nil
}

func cmdInspect(c *config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("inspect requires a pokemon name")
	}
	name := args[0]

	pokemon, caught := pokedex[name]
	if !caught {
		fmt.Printf("cannot inspect %s. You need to capture it first!\n", name)
		return nil
	}
	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)
	fmt.Println("Stats:")

	for _, s := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}

	fmt.Println("Types:")

	for _, t := range pokemon.Types {
		fmt.Printf("  -%s\n", t.Type.Name)
	}
	return nil
}

func cmdPokedex(c *config, args ...string) error {
	if len(pokedex) == 0 {
		fmt.Println("Your Pokedex is empty champ!")
	}
	fmt.Println("Your Pokedex:")
	for name := range pokedex {
		fmt.Printf("  - %s\n", name)
	}
	return nil
}

// command is a type that represents a function which takes a pointer to a config and returns an
// error.
type command func(*config, ...string) error

// makeMapCommand returns a command function that retrieves and displays a list of location areas
// from the pokeapi.co API. The back parameter determines whether to use the Next or Previous URL
// for pagination. The returned command function updates the config with the new Next and Previous
// URLs for subsequent calls and handles any errors that may occur during the API request or decoding.
func makeMapCommand(back bool) command {
	return func(c *config, args ...string) error {
		query, err := c.getPaginationQuery(back)
		if err != nil {
			return fmt.Errorf(
				"could not get pagination query: %w",
				err,
			)
		}

		payload, err := c.pokeapiClient.ListLocations(query)
		if err != nil {
			return err
		}

		(*c).Next = payload.Next
		(*c).Previous = payload.Previous

		for _, r := range payload.Results {
			fmt.Println(r.Name)
		}

		return nil
	}
}

// // cmdMap retrieves and displays a list of location areas from the pokeapi.co API.
// // It handles pagination by using the Next and Previous URLs provided in the API response.
// // If there are no more location areas to display, it informs the user accordingly.
// // The function updates the config with the new Next and Previous URLs for subsequent calls.
// // If an error occurs during the API request or decoding, it returns the error.
// func cmdMap(c *config) error {
// 	query, err := c.getPaginationQuery(false)
// 	if err != nil {
// 		return fmt.Errorf("could not get pagination query: %w", err)
// 	}
// 	payload, err := pokeapi.ListLocations(query)
// 	if err != nil {
// 		return err
// 	}
//
// 	(*c).Next = payload.Next
// 	(*c).Previous = payload.Previous
//
// 	for _, r := range payload.Results {
// 		fmt.Println(r.Name)
// 	}
// 	return nil
// }
//
// // cmdMapBack retrieves and displays a list of location areas from the pokeapi.co API.
// // It handles pagination by using the Next and Previous URLs provided in the API response.
// // If there are no more location areas to display, it informs the user accordingly.
// // The function updates the config with the new Next and Previous URLs for subsequent calls.
// // If an error occurs during the API request or decoding, it returns the error.
// func cmdMapBack(c *config) error {
// 	query, err := c.getPaginationQuery(true)
// 	if err != nil {
// 		return fmt.Errorf("could not get pagination query: %w", err)
// 	}
// 	payload, err := pokeapi.ListLocations(query)
// 	if err != nil {
// 		return err
// 	}
//
// 	(*c).Next = payload.Next
// 	(*c).Previous = payload.Previous
//
// 	for _, r := range payload.Results {
// 		fmt.Println(r.Name)
// 	}
// 	return nil
// }

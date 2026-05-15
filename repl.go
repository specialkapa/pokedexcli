package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/specialkapa/pokedexcli/internal/pokeapi"
)

// config is a struct that holds the state of the Pokedex application,
// including the pokeapi client and pagination information.
type config struct {
	pokeapiClient pokeapi.Client
	Next          string
	Previous      string
}

// startRepl initializes the Read-Eval-Print Loop (REPL) for the Pokedex
// application. It continuously prompts the user for input, processes commands,
// and executes the corresponding actions based on the user's input. The REPL
// will run indefinitely until the user issues the "exit" command.
func startRepl(c *config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		cmd, exists := getCmds()[words[0]]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}
		if exists {
			err := cmd.callback(c, args...)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
		}
	}
}

// cleanInput takes a string input, converts it to lowercase, trims leading
// and trailing whitespace, and splits it into a slice of words based on spaces.
func cleanInput(text string) []string {
	text = strings.ToLower(text)
	text = strings.TrimSpace(text)
	return strings.Split(text, " ")
}

// cliCmd represents a command in the command-line interface (CLI) of the
// Pokedex application. It contains the name of the command, a description of
// what the command does, and a callback function that executes the command's
// logic when invoked.
type cliCmd struct {
	name        string
	description string
	callback    func(c *config, args ...string) error
}

// getCmds returns a map of command names to their corresponding cliCmd structs.
// This map defines the available commands in the Pokedex application, including
// their names, descriptions, and the functions that should be called when each
// command is executed.
func getCmds() map[string]cliCmd {
	return map[string]cliCmd{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    cmdHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    cmdExit,
		},
		"map": {
			name:        "map",
			description: "Display the next 20 location areas",
			callback:    makeMapCommand(false),
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous 20 location areas",
			callback:    makeMapCommand(true),
		},
		"explore": {
			name:        "explore",
			description: "Display pokemon in specific location",
			callback:    cmdExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a pokemon",
			callback:    cmdCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a pokemon",
			callback:    cmdInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all captured pokemon",
			callback:    cmdPokedex,
		},
	}
}

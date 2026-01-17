package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/314r/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	prevUrl string
	nextUrl string
	cache   *pokecache.Cache
}

type ApiLocation struct {
	Count    int     `json:"count"`
	Next     string  `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func allCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 location areas",
			callback:    commandMapb,
		},
	}
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, cmd := range allCommands() {
		fmt.Println(cmd.description)
	}
	return nil
}

func commandMap(cfg *config) error {

	var body []byte

	body, exist := cfg.cache.Get(cfg.nextUrl)
	if exist {
		fmt.Println("cache ok")
	} else {
		res, err := http.Get(cfg.nextUrl)
		if err != nil {
			log.Fatal(err)
		}
		defer res.Body.Close()

		body, err = io.ReadAll(res.Body)
		if err != nil {
			log.Fatal(err)
		}
		//add to cache
		cfg.cache.Add(cfg.nextUrl, body)
	}

	var apiLocation ApiLocation
	if err := json.Unmarshal(body, &apiLocation); err != nil {
		log.Fatalf("Error unmarshalling JSON: %v", err)
	}
	for _, loc := range apiLocation.Results {
		fmt.Println(loc.Name)
	}

	cfg.nextUrl = apiLocation.Next
	if apiLocation.Previous != nil {
		cfg.prevUrl = *apiLocation.Previous
	} else {
		cfg.prevUrl = "https://pokeapi.co/api/v2/location-area/"

	}
	return nil
}

func commandMapb(cfg *config) error {

	if cfg.prevUrl == "https://pokeapi.co/api/v2/location-area/" {
		fmt.Println("you're on the first page")
	} else {
		var body []byte
		// check cache
		body, exist := cfg.cache.Get(cfg.prevUrl)
		if exist {
			fmt.Println("cache ok")
		} else {
			res, err := http.Get(cfg.prevUrl)
			if err != nil {
				log.Fatal(err)
			}
			defer res.Body.Close()

			body, err = io.ReadAll(res.Body)
			if err != nil {
				log.Fatal(err)
			}
			cfg.cache.Add(cfg.prevUrl, body)
		}

		var apiLocation ApiLocation
		if err := json.Unmarshal(body, &apiLocation); err != nil {
			log.Fatalf("Error unmarshalling JSON: %v", err)
		}
		for _, loc := range apiLocation.Results {
			fmt.Println(loc.Name)
		}
		cfg.nextUrl = apiLocation.Next
		if apiLocation.Previous != nil {
			cfg.prevUrl = *apiLocation.Previous
		} else {
			cfg.prevUrl = "https://pokeapi.co/api/v2/location-area/"

		}
	}

	return nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cfg := config{
		prevUrl: "https://pokeapi.co/api/v2/location-area/",
		nextUrl: "https://pokeapi.co/api/v2/location-area/",
		cache:   pokecache.NewCache(5 * time.Second),
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := strings.ToLower(scanner.Text())
		textFields := strings.Fields(text)
		// msg := fmt.Sprintf("Your command was: %s", textFields[0])
		// fmt.Println(msg)
		cmd, exists := allCommands()[textFields[0]]
		if exists {
			cmd.callback(&cfg)
		} else {
			fmt.Println("Unknown command")
		}
	}
}

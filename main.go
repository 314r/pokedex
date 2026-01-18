package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/314r/pokedexcli/internal/models"
	"github.com/314r/pokedexcli/internal/pokecache"
	"github.com/314r/pokedexcli/internal/pokedex"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

type config struct {
	prevUrl string
	nextUrl string
	cache   *pokecache.Cache
	pokedex *pokedex.Pokedex
}

type Pokemon struct {
	name string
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

type ApiListPoke struct {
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
		"explore": {
			name:        "explore",
			description: "List all Pokemons at this location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "catch them all !",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect your Pokemons",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "explore your pokedex",
			callback:    commandPokedex,
		},
	}
}

func commandExit(cfg *config, param string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, param string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, cmd := range allCommands() {
		fmt.Println(cmd.description)
	}
	return nil
}

func commandMap(cfg *config, param string) error {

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

func commandMapb(cfg *config, param string) error {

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

func commandExplore(cfg *config, param string) error {
	var body []byte
	body, exist := cfg.cache.Get(param)
	if !exist {
		res, err := http.Get("https://pokeapi.co/api/v2/location-area/" + param)
		if err != nil {
			fmt.Println("mmmh... nothing found here")
		}
		defer res.Body.Close()

		body, err = io.ReadAll(res.Body)
		if err != nil {
			log.Fatal(err)
		}
	}

	var apiListPoke ApiListPoke
	if err := json.Unmarshal(body, &apiListPoke); err != nil {
		log.Fatalf("Error unmarshalling JSON: %v", err)
	}
	cfg.cache.Add(param, body)

	for _, pokemon := range apiListPoke.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, param string) error {
	fmt.Println("Throwing a Pokeball at " + param + "...")
	res, err := http.Get("https://pokeapi.co/api/v2/pokemon/" + param)
	if err != nil {
		fmt.Println("mmh... no")
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		log.Fatal(err)
	}
	var apiPokemon models.ApiPokemon
	if err := json.Unmarshal(data, &apiPokemon); err != nil {
		log.Fatalf("Error unmarshalling JSON: %v", err)
	}
	proba := float64(rand.Intn(10)) * (100 / float64(apiPokemon.BaseExperience))
	if proba > 5 {
		fmt.Println(param + " was caught!")
		cfg.pokedex.AddToPokedex(apiPokemon)
	} else {
		fmt.Println(param + " escaped!")
	}

	return nil
}

func commandInspect(cfg *config, param string) error {
	cfg.pokedex.Inspect(param)
	return nil
}

func commandPokedex(cfg *config, param string) error {
	cfg.pokedex.ListAll()
	return nil
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	cfg := config{
		prevUrl: "https://pokeapi.co/api/v2/location-area/",
		nextUrl: "https://pokeapi.co/api/v2/location-area/",
		cache:   pokecache.NewCache(5 * time.Second),
		pokedex: pokedex.NewPokedex(),
	}

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := strings.ToLower(scanner.Text())
		textFields := strings.Fields(text)
		// msg := fmt.Sprintf("Your command was: %s", textFields[0])
		// fmt.Println(msg)
		cmd, exists := allCommands()[textFields[0]]
		param := ""
		if len(textFields) > 1 {
			param = textFields[1]
		}
		if exists {
			cmd.callback(&cfg, param)
		} else {
			fmt.Println("Unknown command")
		}
	}
}

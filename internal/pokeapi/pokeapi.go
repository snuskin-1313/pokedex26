package pokeapi

// Package pokeapi -  packge for logic and get requests
import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"

	"github.com/snuskin-1313/pokedex26/internal/pokecache"
)

var cache *pokecache.Cache = pokecache.NewCache(5)

type CliCommand struct {
	Name        string
	Description string
	Callback    func(*Config, string) error
}

type Config struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous any    `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type PokemonData struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}
	}
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		}
	}
}

var PokemonStorage struct {
	Caught map[string]PokemonData
}

var CMDList map[string]CliCommand

func CleanInput(text string) []string {
	trimmedS := strings.Trim(strings.ToLower(text), " ")
	splitS := strings.Split(trimmedS, " ")
	return splitS
}

func commandExit(c *Config, param string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *Config, param string) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	for _, cmd := range CMDList {
		fmt.Printf("%s: %s\n", cmd.Name, cmd.Description)
	}
	return nil
}

func commandMap(c *Config, param string) error {
	var getURL string
	newConfig := Config{}
	// Initial case
	if c.Next == "" && c.Previous == nil {
		getURL = "https://pokeapi.co/api/v2/location-area/"
	} else {
		getURL = c.Next
	}

	val, exists := cache.Get(getURL)
	if exists {
		err2 := json.Unmarshal(val, &newConfig)
		if err2 != nil {
			fmt.Printf("error: parsing json \n")
			return err2
		}
	} else {
		res, err := http.Get(getURL)
		if err != nil {
			fmt.Printf("error: getting URL \n")
			return err
		}
		dat, err3 := io.ReadAll(res.Body)
		fmt.Printf("err3: %v \n", err3)
		if err3 != nil {
			return err3
		}

		cache.Add(getURL, dat)
		err2 := json.Unmarshal(dat, &newConfig)
		if err2 != nil {
			fmt.Printf("error: parsing json \n")
			return err2
		}
	}

	for _, line := range newConfig.Results {
		fmt.Printf("%s \n", line.Name)
	}

	*c = newConfig
	return nil
}

func commandMapb(c *Config, param string) error {
	var getURL string
	if c.Previous == nil {
		fmt.Println("you're on the first page")
	} else {
		getURL = c.Previous.(string)
	}

	res, err := http.Get(getURL)
	if err != nil {
		return err
	}

	newConfig := Config{}
	decoder := json.NewDecoder(res.Body)
	err2 := decoder.Decode(&newConfig)
	if err2 != nil {
		return err2
	}

	for _, line := range newConfig.Results {
		fmt.Printf("%s \n", line.Name)
	}

	*c = newConfig
	return nil
}

func commandExplore(c *Config, param string) error {
	getURL := "https://pokeapi.co/api/v2/location-area/" + param + "/"
	entry := pokecache.PokeEncounter{}

	val, exists := cache.Get(getURL)
	if exists {
		err2 := json.Unmarshal(val, &entry)
		if err2 != nil {
			fmt.Printf("error: parsing json \n")
			return err2
		}
	} else {
		res, err := http.Get(getURL)
		if err != nil {
			fmt.Printf("error: getting URL \n")
			return err
		}
		dat, err3 := io.ReadAll(res.Body)
		if err3 != nil {
			return err3
		}

		cache.Add(getURL, dat)
		err2 := json.Unmarshal(dat, &entry)
		if err2 != nil {
			fmt.Printf("error: parsing json \n")
			return err2
		}
	}
	fmt.Printf("Exploring %s...\nFound Pokemon:\n", param)

	for _, pokemon := range entry.PokemonEncounters {
		fmt.Printf(" - %s\n", pokemon.Pokemon.Name)
	}
	return nil
}

func commandCatch(c *Config, param string) error {
	getURL := "https://pokeapi.co/api/v2/pokemon/" + param + "/"
	pokemon := PokemonData{}
	var pokechance int
	res, err := http.Get(getURL)
	if err != nil {
		return err
	}

	dat, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(dat, &pokemon); err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	if pokemon.BaseExperience < 100 {
		pokechance = rand.Intn(2)
	} else if pokemon.BaseExperience < 200 {
		pokechance = rand.Intn(4)
	} else if pokemon.BaseExperience < 300 {
		pokechance = rand.Intn(8)
	} else {
		pokechance = rand.Intn(16)
	}

	if pokechance == 0 {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		PokemonStorage.Caught[pokemon.Name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}
	return nil
}

func commandInspect(c *Config, param string) error {
	data, exists := PokemonStorage.Caught[param]
	if !exists {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name:%s\n", data.Name)
	fmt.Printf("Height:%d\n", data.Height)
	fmt.Printf("Weight:%d\n", data.Weight)
	fmt.Printf("Stats:\n")
	for _, entry := range data.Stats {
		fmt.Printf("	-%s: %d\n", entry.Stat.Name, entry.BaseStat)
	}
	fmt.Printf("Types:\n")
	for _, entry := range data.Types {
		fmt.Printf("	- %s\n", entry.Type.Name)
	}

	return nil
}

func commandPokedex(c *Config, param string) error {
	if len(PokemonStorage.Caught) == 0 {
		fmt.Printf("You haven't caught any pokemon, yet\n")
	} else {
		fmt.Println("Your Pokedex:")
		for _, p := range PokemonStorage.Caught {
			fmt.Printf("	- %s\n", p.Name)
		}
	}
	return nil
}

func FillCmdList() map[string]CliCommand {
	return map[string]CliCommand{
		"help": {
			Name:        "help",
			Description: "You're looking at it",
			Callback:    commandHelp,
		},
		"exit": {
			Name:        "exit",
			Description: "Quit to desktop",
			Callback:    commandExit,
		},
		"map": {
			Name:        "map",
			Description: "Get the next set of locations",
			Callback:    commandMap,
		},
		"mapb": {
			Name:        "mapb",
			Description: "Get the previous set of locations",
			Callback:    commandMapb,
		},
		"explore": {
			Name:        "explore",
			Description: "Format: explore <location>",
			Callback:    commandExplore,
		},
		"catch": {
			Name:        "catch",
			Description: "'Gotta catch em all' catch <pokemon>",
			Callback:    commandCatch,
		},
		"inspect": {
			Name:        "inspect",
			Description: "View information about a pokemon you have caught, inspect <pokemon>",
			Callback:    commandInspect,
		},
		"pokedex": {
			Name:        "pokedex",
			Description: "Complete list of all pokemon stored in pokedex",
			Callback:    commandPokedex,
		},
	}
}

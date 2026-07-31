package main

import (
	"fmt"
	"os"
	"sort"
	"io"
	"time"
	"math/rand"
	"net/http"
	"encoding/json"
	"github.com/Chewynator76/pokedex/internal/pokecache"
)

const interval = 5 * time.Second

type cliCommand struct {
	name	string
	description	string
	callback	func(c *config, s string) error
}

type config struct {
	Count	int		`json:"count"`
	Previous	string		`json:"previous"`
	Next	string		`json:"next"`
	Results []Location		`json:"results"`
	Cache *pokecache.Cache		`json:"-"`
	CaughtPokemon		map[string]pokemon		`json:"-"`
}

type Location struct {
	Name	string		`json:"name"`
	Url		string		`json:"url"`
}

type locationResponse struct {
	PokemonEncounters []pokemon_entry	`json:"pokemon_encounters"`
}

type pokemon_entry struct {
	Pokemon		Location		`json:"pokemon"`
}

type pokemon struct {
	Name	string	`json:"name"`
	BaseExperience	int		`json:"base_experience"`
	Height	int		`json:"height"`
	Weight	int		`json:"weight"`
	Stats	[]stats		`json:"stats"`
	Types	[]types		`json:"types"`
}

type stats struct {
	BaseStat	int		`json:"base_stat"`
	Effort		int		`json:"effort"`
	Stat		Location	`json:"stat"`		
}

type types struct {
	Slot		int		`json:"slot"`
	Type		Location	`json:"type"`
}

var supportedCommands map[string]cliCommand
var cliConfig config

func commandExit(c *config, s string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, s string) error {
	fmt.Printf("Welcome to the Pokedex!\nUsage:\n\n")
	keys := make([]string, 0, len(supportedCommands))
	for _, k := range supportedCommands {
		keys = append(keys, k.name)
	}
	sort.Strings(keys)
	for _, command := range keys {
		fmt.Println(supportedCommands[command].name + ": " + supportedCommands[command].description)
	}
	return nil
}

func commandMap(c *config, s string) error {
	requestedUrl := c.Next
	value, ok := c.Cache.Get(requestedUrl)
	if ok {
		if err := json.Unmarshal(value, c); err != nil {
			return err
		}
		for _, location := range c.Results {
			fmt.Println(location.Name)
		}
		return nil
	}

	res, err := http.Get(requestedUrl)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode > 299 {
		return fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		return err
	}

	c.Cache.Add(requestedUrl, body)
	
	if err := json.Unmarshal(body, c); err != nil {
		return err
	}
	for _, location := range c.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func commandMapb(c *config, s string) error {
	requestedUrl := c.Previous

	if requestedUrl == "null" {
		return fmt.Errorf("No previous map for mapb to access")
	}
	value, ok := c.Cache.Get(requestedUrl)
	if ok {
		if err := json.Unmarshal(value, c); err != nil {
			return err
		}
		for _, location := range c.Results {
			fmt.Println(location.Name)
		}
		return nil
	}

	res, err := http.Get(requestedUrl)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode > 299 {
		return fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		return err
	}

	c.Cache.Add(requestedUrl, body)
	
	if err := json.Unmarshal(body, c); err != nil {
		return err
	}
	for _, location := range c.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func commandExplore(c *config, s string) error {
	if s == "" {
		return fmt.Errorf("Explore is missing an area to explore")
	}

	requestedUrl := "https://pokeapi.co/api/v2/location-area/" + s + "/"
	pokemonList := locationResponse {make([]pokemon_entry, 0)}

	value, ok := c.Cache.Get(requestedUrl)
	if ok {
		if err := json.Unmarshal(value, &pokemonList); err != nil {
			return err
		}
		for _, mon := range pokemonList.PokemonEncounters {
			fmt.Printf("- %s\n", mon.Pokemon.Name)
		}
		return nil
	}

	res, err := http.Get(requestedUrl)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode > 299 {
		return fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		return err
	}

	c.Cache.Add(requestedUrl, body)
	
	if err := json.Unmarshal(body, &pokemonList); err != nil {
		return err
	}
	for _, mon := range pokemonList.PokemonEncounters {
		fmt.Printf("- %s\n", mon.Pokemon.Name)
	}

	return nil
}

func commandCatch(c *config, s string) error {
	if s == "" {
		return fmt.Errorf("Catch is missing a pokemon to catch")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", s)
	requestedUrl := "https://pokeapi.co/api/v2/pokemon/" + s + "/"
	pokemonList := pokemon{}

	value, ok := c.Cache.Get(requestedUrl)
	if ok {
		if err := json.Unmarshal(value, &pokemonList); err != nil {
			return err
		}
		chance := rand.Intn(pokemonList.BaseExperience)
		if chance <= 40 {
			fmt.Printf("%s was caught!\nYou may now inspect it with the inspect command.\n", s)
			c.CaughtPokemon[s] = pokemonList
		} else {
			fmt.Printf("%s escaped!\n", s)
		}

		return nil
	}

	res, err := http.Get(requestedUrl)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	if res.StatusCode > 299 {
		return fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		return err
	}

	c.Cache.Add(requestedUrl, body)
	
	if err := json.Unmarshal(body, &pokemonList); err != nil {
		return err
	}
	chance := rand.Intn(pokemonList.BaseExperience)
	if chance <= 40 {
		fmt.Printf("%s was caught!\nYou may now inspect it with the inspect command.\n", s)
		c.CaughtPokemon[s] = pokemonList
	} else {
		fmt.Printf("%s escaped!\n", s)
	}

	return nil
}

func commandInspect(c *config, s string) error {
	_, ok := c.CaughtPokemon[s]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\nStats:\n", c.CaughtPokemon[s].Name, c.CaughtPokemon[s].Height, c.CaughtPokemon[s].Weight)
	for _, stat := range c.CaughtPokemon[s].Stats {
		fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:")

	for _, typey := range c.CaughtPokemon[s].Types {
		fmt.Printf("  -%s\n", typey.Type.Name)
	}

	return nil
}

func commandPokedex(c *config, s string) error {
	fmt.Println("Your Pokedex:")
	for _, name := range c.CaughtPokemon {
		fmt.Printf("  - %s\n", name.Name)
	}
	return nil
}
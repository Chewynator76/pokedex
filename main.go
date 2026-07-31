package main

import (
	"fmt"
	"bufio"
	"os"
	"github.com/Chewynator76/pokedex/internal/pokecache"
)

func main() {
	supportedCommands = map[string]cliCommand{
	"exit": {
		name:	"exit",
		description:	"Exit the Pokedex",
		callback:	commandExit,
	},
	"help": {
		name:	"help",
		description:	"Displays a help message",
		callback:	commandHelp,
	},
	"map": {
		name:	"map",
		description:	"Displays the next 20 locations",
		callback:	commandMap,
	},
	"mapb": {
		name:	"mapb",
		description:	"Displays the last 20 locations",
		callback:	commandMapb,
	},
	"explore": {
		name:		"explore",
		description:		"Diplays all of the pokemon at a given location",
		callback:		commandExplore,
	},
	"catch": {
		name:		"catch",
		description:		"Attempts to catch a given pokemon",
		callback:		commandCatch,
	},
	"inspect": {
		name:		"inspect",
		description:		"Displays the information of a given, caught pokemon",
		callback:		commandInspect,
	},
	"pokedex": {
		name:		"pokedex",
		description:		"Displays all caught pokemon",
		callback:		commandPokedex,
	},
}

	cliConfig = config {
		Count:	0,
		Previous:	"",
		Next:	"https://pokeapi.co/api/v2/location-area/?limit=20&offset=0",
		Results:	nil,
		Cache:		pokecache.NewCache(interval),
		CaughtPokemon:	map[string]pokemon{},
}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		value := scanner.Scan()
		if !value {
			if scanner.Err() != nil {
				fmt.Printf("Error ...: %v\n", scanner.Err())
			}
			return
		}

		command := ""
		str := ""
		input := scanner.Text()
		cleanedInput := cleanInput(input)
		if len(cleanedInput) > 0{
			command = cleanedInput[0]
			if len(cleanedInput) > 1 {
				str = cleanedInput[1]
			}
		}

		if value, exists := supportedCommands[command]; exists {
			err := value.callback(&cliConfig, str)
			if err != nil {
				fmt.Printf("Failed to run command error: %v\n", err )
				return 
			}
		} else {
			fmt.Println("Unknown command")
		}

	}
}

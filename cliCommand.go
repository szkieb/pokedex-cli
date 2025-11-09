package main

type cliCommand struct {
	name        string
	description string
	callback    func(*config, string) error
}

func initializeCommands() map[string]cliCommand {

	return map[string]cliCommand{
		"catch": {
			name:        "catch",
			description: "Catch a Pokemon",
			callback:    commandCatch,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"explore": {
			name:        "explore <area_name>",
			description: "Explore the Pokemon in a given location",
			callback:    commandExplore,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a Pokemon",
			callback:    commandInspect,
		},
		"map": {
			name:        "map",
			description: " Displays the names of 20 location areas in the Pokemon world.",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: " Displays the names of the 20 previous location areas in the Pokemon world.",
			callback:    commandMapBack,
		},
		"pokedex": {
			name:        "pokedex",
			description: " Displays the names of all caught Pokemon.",
			callback:    commandPokedex,
		},
	}
}

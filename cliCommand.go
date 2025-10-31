package main

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
	config      *config
}

type config struct {
	next     *string
	previous *string
}

func initializeCommands() map[string]cliCommand {
	config := config{
		// url
		next: nil,
		// url
		previous: nil,
	}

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
			description: " Displays the names of 20 location areas in the Pokemon world.",
			callback:    commandMap,
			config:      &config,
		},
		"mapb": {
			name:        "mapb",
			description: " Displays the names of the 20 previous location areas in the Pokemon world.",
			callback:    commandMapBack,
			config:      &config,
		},
	}
}

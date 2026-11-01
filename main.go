package main

type config struct {
	command		map[string]cliCommand 	
	nextUrl		*string
	prevUrl		*string
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:		"exit",
			description:	"Exit the Pokedex",
			callback:	commandExit,
		},
		"help": {
			name:		"help",
			description:	"Displays a help message",
			callback:	commandHelp,
		},
		"map": {
			name:		"map",
			description:	"get the location areas",
			callback:	commandMap,
		},
		"mapb": {
			name:		"mapb",
			description:	"get the previous location areas",
			callback:	commandMapB,
		},
	}
}

func main() {
	conf := &config{
		command: getCommands(),
	}

	startRepl(conf)
}

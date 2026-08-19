package util

type Config struct {
	Commands    map[string]CliCommand
	NextURL     string
	PreviousURL *string
	Argument    string
}

var Con Config

func init() {
	Con = Config{
		Commands: map[string]CliCommand{
			"exit": {
				Name:        "exit",
				Description: "Exit the Pokedex",
				Callback:    CommandExit,
			},
			"help": {
				Name:        "help",
				Description: "Display a help message",
				Callback:    CommandHelp,
			},
			"map": {
				Name:        "map",
				Description: "Display 20 location areas",
				Callback:    Map,
			},
			"mapb": {
				Name:        "mapb",
				Description: "Display the previous 20 location areas",
				Callback:    MapB,
			},
			"explore": {
				Name:        "explore <area_name>",
				Description: "List all the Pokemon in an area",
				Callback:    Explore,
			},
		},
	}
}

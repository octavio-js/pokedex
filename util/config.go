package util

type Config struct {
	Commands map[string]CliCommand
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
		},
	}
}

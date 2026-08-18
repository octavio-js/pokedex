package util

type CliCommand struct {
	Name        string
	Description string
	Callback    func() error
}

var Commands map[string]CliCommand

func init() {
	Commands = map[string]CliCommand{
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
	}
}

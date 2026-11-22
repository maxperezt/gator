package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/maxpt95/gator/internal/config"
)

type state struct {
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	s := state{&cfg}

	commandsHandlers := make(map[string]func(*state, command) error)
	commands := commands{commandsHandlers}
	commands.register("login", handlerLogin)

	if len(os.Args) < 2 {
		fmt.Println(errors.New("at least one command is needed"))
		os.Exit(1)
	}

	cmd := command{os.Args[1], os.Args[2:]}
	if err := commands.run(&s, cmd); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

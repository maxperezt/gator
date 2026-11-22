package main

import (
	"fmt"
)

type command struct {
	name string
	args []string
}

type commands struct {
	commandsHandlers map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {

	handler, ok := c.commandsHandlers[cmd.name]
	if !ok {
		return fmt.Errorf("Command %s isn't recognized", cmd.name)
	}
	return handler(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commandsHandlers[name] = f
}

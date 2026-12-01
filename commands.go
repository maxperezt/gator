package main

import (
	"fmt"
)

type command struct {
	name string
	args []string
}

type commands struct {
	registeredCommands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {

	handlerr, ok := c.registeredCommands[cmd.name]
	if !ok {
		return fmt.Errorf("unrecognized command %q", cmd.name)
	}
	return handlerr(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registeredCommands[name] = f
}

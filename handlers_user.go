package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("missing username")
	}

	userName := cmd.args[0]
	if err := s.cfg.SetUser(userName); err != nil {
		return err
	}

	fmt.Printf("User %s has been set", userName)

	return nil
}

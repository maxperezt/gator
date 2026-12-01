package main

import (
	"context"
	"errors"
	"fmt"
)

func handlerReset(s *state, cmd command) error {
	if len(cmd.args) > 0 {
		return errors.New("expected no arguments")
	}

	if err := s.db.DeleteUsers(context.Background()); err != nil {
		return err
	}
	fmt.Println("Database has been successfully reseted")

	return nil
}

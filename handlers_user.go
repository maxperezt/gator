package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/maxpt95/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: %s <name>", cmd.name)
	}

	userName := cmd.args[0]
	user, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		return fmt.Errorf("error looking for user %v: %v", userName, err)
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return fmt.Errorf("couldn't set current user: %w", err)
	}

	fmt.Printf("User %s has been set", userName)

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("usage: %v <name>", cmd.name)
	}

	userName := cmd.args[0]
	userParams := database.CreateUserParams{Name: userName, ID: uuid.New(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	user, err := s.db.CreateUser(context.Background(), userParams)
	if err != nil {
		return fmt.Errorf("error registering user %v: %v", userName, err)
	}

	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Printf("User succesfully registered: \n %v", user)

	return nil
}

func handleReset(s *state, cmd command) error {
	if len(cmd.args) > 0 {
		return errors.New("expected no arguments")
	}

	if err := s.db.DeleteUsers(context.Background()); err != nil {
		return err
	}
	fmt.Println("Database has been successfully reseted")

	return nil
}

func handleUsers(s *state, cmd command) error {
	if len(cmd.args) > 0 {
		return errors.New("expected no arguments")
	}

	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error looking up users: %v", err)
	}

	for _, user := range users {

		if user.Name == s.cfg.CurrentUserName {
			fmt.Println("* " + user.Name + " (current)")
		} else {
			fmt.Println("* " + user.Name)
		}
	}

	return nil
}

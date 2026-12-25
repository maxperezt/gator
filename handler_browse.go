package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/maxpt95/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2

	if len(cmd.args) > 1 {
		return fmt.Errorf("usage %s [limit] limit defaults to %d", cmd.name, limit)
	} else if len(cmd.args) == 1 {
		limit, err := strconv.Atoi(cmd.args[1])
		if err != nil {
			return fmt.Errorf("couldn't convert limit %s into an integer: %v", limit, err)
		}
	}

	posts, err := s.db.GetPostsForUser(
		context.Background(),
		database.GetPostsForUserParams{
			UserID: user.ID,
			Limit:  int32(limit),
		},
	)
	if err != nil {
		return fmt.Errorf("couldn't retrieve posts from feeds: %v", err)
	}

	for _, post := range posts {
		printPost(post)
	}

	return nil
}

func printPost(post database.Post) {
	fmt.Printf("* %s\n", post.Title)
	fmt.Printf("  %s\n", post.Url)
	fmt.Printf("  %s\n", post.PublishedAt)
}

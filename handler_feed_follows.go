package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/maxpt95/gator/internal/database"
)

func handlerFollow(s *state, cmd command) error {
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <feed_url>", cmd.name)
	}

	url := cmd.args[0]
	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return err
	}

	_, err = s.db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID:        uuid.New(),
			CreatedAt: time.Now().UTC(),
			UpdatedAt: time.Now().UTC(),
			FeedID:    feed.ID,
			UserID:    user.ID,
		},
	)
	if err != nil {
		return fmt.Errorf("couldn't follow feed %s with user %s: %v", url, user.Name, err)
	}

	printFeedFollow(user.Name, feed.Name)

	return nil
}

func handlerListFeedFollows(s *state, cmd command) error {
	user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return err
	}

	follows, err := s.db.GetFeedsFollowForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	fmt.Printf("following: got %d rows\n", len(follows))
	for _, follow := range follows {
		fmt.Printf("* %v\n", follow.FeedName)
	}

	return nil
}

func printFeedFollow(userName, feedName string) {
	fmt.Printf("* feed: %s\n", feedName)
	fmt.Printf("* user: %s\n", userName)
}

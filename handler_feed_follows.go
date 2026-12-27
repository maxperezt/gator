package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/maxperezt/gator/internal/database"
)

func handlerFollow(s *state, cmd command, user database.User) error {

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

func handlerListFeedFollows(s *state, cmd command, user database.User) error {

	follows, err := s.db.GetFeedsFollowForUser(context.Background(), user.ID)
	if err != nil {
		return err
	}

	if len(follows) == 0 {
		fmt.Println("No feed follows found for this user.")
		return nil
	}

	fmt.Printf("following: got %d rows\n", len(follows))
	for _, follow := range follows {
		fmt.Printf("* %v\n", follow.FeedName)
	}

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("usage: %s <feed_url>", cmd.name)
	}

	feedUrl := cmd.args[0]
	feed, err := s.db.GetFeed(context.Background(), feedUrl)
	if err != nil {
		return fmt.Errorf("couldn't retrieve the feed to be unfollowed: %v", err)
	}

	deleteParams := database.DeleteFeedFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	}
	if err := s.db.DeleteFeedFollow(context.Background(), deleteParams); err != nil {
		return fmt.Errorf("couldn't delete feed: %v", err)
	}

	fmt.Printf("%s unfollowed successfully!\n", feed.Name)

	return nil
}
func printFeedFollow(userName, feedName string) {
	fmt.Printf("* feed: %s\n", feedName)
	fmt.Printf("* user: %s\n", userName)
}

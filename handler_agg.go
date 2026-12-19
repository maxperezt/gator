package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/maxpt95/gator/internal/database"
)

func handlerAgg(s *state, cmd command) error {

	if len(cmd.args) != 1 {
		return fmt.Errorf("usage %s <time_between_reqs>", cmd.name)
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("invalid duration %s: %v", cmd.args[0], err)
	}

	fmt.Printf("Collecting feeds every %s...\n", timeBetweenRequests)

	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		scrapeNextFeed(s)
	}

}

func scrapeNextFeed(s *state) {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		log.Printf("couldn't retrieve the next feed to fetch %v", err)
		return
	}
	scrapeFeed(s.db, feed)
}

func scrapeFeed(db *database.Queries, feed database.Feed) {
	ctx := context.Background()

	if err := db.MarkFeedFetched(ctx, feed.ID); err != nil {
		log.Printf("couldn't set feed as fectched %v", err)
		return
	}
	feedData, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		log.Printf("Couldn't collect feed %s: %v", feed.Name, err)
		return
	}

	fmt.Printf("Feed %s fetched!\n", feedData.Channel.Title)
	fmt.Println("----------------")
	for _, item := range feedData.Channel.Item {
		fmt.Printf("* %s\n", item.Title)
	}

	log.Printf("Feed %s collected, %v posts found", feed.Name, len(feedData.Channel.Item))

}

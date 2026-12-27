package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/maxperezt/gator/internal/database"
	"github.com/maxperezt/gator/internal/parse"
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

	fmt.Println("----------------")
	fmt.Printf("Feed %s fetched!\n", feedData.Channel.Title)
	fmt.Println("----------------")
	for _, item := range feedData.Channel.Item {
		fmt.Printf("* %s | publication date: %s\n", item.Title, item.PubDate)

		publishedAt := sql.NullTime{}
		if t, err := parse.ParseTimestamp(item.PubDate); err == nil {
			publishedAt = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}

		_, err = db.CreatePost(ctx, database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			PublishedAt: publishedAt,
			FeedID:      feed.ID,
		},
		)

		if err != nil {
			if !strings.Contains(err.Error(), "violates unique constraint \"posts_url_key\"") {
				log.Printf("Couldn't store the post: %v", err)
			}
		}
	}

	log.Printf("Feed %s collected, %v posts found", feed.Name, len(feedData.Channel.Item))

}

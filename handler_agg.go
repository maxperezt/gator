package main

import (
	"context"
	"fmt"
)

func handleAgg(s *state, cmd command) error {
	// if len(cmd.args) != 1 {
	// 	return fmt.Errorf("usage: %v <feed-url>", cmd.name)
	// }

	// feedUrl := cmd.args[0]
	feedUrl := "https://www.wagslane.dev/index.xml"
	feed, err := fetchFeed(context.Background(), feedUrl)
	if err != nil {
		return err
	}

	fmt.Println(feed)

	return nil
}

package main

import (
	"context"
	"fmt"
	"time"

	"example.com/davidliu/gatar/internal/database"
	"github.com/google/uuid"
)

func handleAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("usage: %s <name> <url>", cmd.Name)
	}

	feedName := cmd.Args[0]
	feedURL := cmd.Args[1]

	_, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      feedName,
		Url:       feedURL,
		UserID:    user.ID,
	})

	if err != nil {
		return fmt.Errorf("Chouldn't add feed %w", err)
	}

	err = handleFeedFollow(s, command{
		Args: []string{feedURL},
	}, user)

	if err != nil {
		return fmt.Errorf("Chouldn't add add feed follow %w", err)
	}

	return nil
}

func handleGetFeeds(s *state, _ command) error {
	feeds, err := s.db.GetFeeds(context.Background())

	if err != nil {
		return fmt.Errorf("Couldn't read feeds %w", err)
	}

	for _, f := range feeds {
		fmt.Printf("%v\n", f.Name)
		fmt.Printf("%v\n", f.Url)
		fmt.Printf("%v\n", f.UserName)
	}

	return nil
}

func handleFeedFollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("usage: %s <name> <feed_url>", cmd.Name)
	}

	feedURL := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), feedURL)

	if err != nil {
		return fmt.Errorf("couldn't get feed: %w", err)
	}

	ff, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})

	if err != nil {
		return fmt.Errorf("Couldn't create Feed follow: %w", err)
	}

	fmt.Println("Feed follow created:")
	printFeedFollow(ff.UserName, ff.FeedName)

	return nil
}

func handleGetFeedFollows(s *state, _ command, user database.User) error {
	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)

	if err != nil {
		return fmt.Errorf("Couldn't get feed follows for user %w", err)
	}

	if len(follows) == 0 {
		fmt.Println("No feed follows found for this user.")
		return nil
	}

	fmt.Printf("Feed follows for user %s:\n", user.Name)
	for _, ff := range follows {
		fmt.Printf("* %s\n", ff.FeedName)
	}

	return nil
}

func handleUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("usage: %s <name> <feed_url>", cmd.Name)
	}

	feedURL := cmd.Args[0]

	feed, err := s.db.GetFeedByURL(context.Background(), feedURL)
	if err != nil {
		return fmt.Errorf("Can not get Feeed")
	}

	err = s.db.DeleteFllowsByUserAndFeedId(
		context.Background(),
		database.DeleteFllowsByUserAndFeedIdParams{
			UserID: user.ID,
			FeedID: feed.ID,
		},
	)

	if err != nil {
		return fmt.Errorf("could not unfollow feed: %w", err)
	}

	return nil
}

func printFeedFollow(username, feedname string) {
	fmt.Printf("* User:          %s\n", username)
	fmt.Printf("* Feed:          %s\n", feedname)
}

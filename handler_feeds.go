package main

import (
	"time"
	"fmt"
	"errors"
	"context"
	
	"github.com/google/uuid"
	"github.com/kblasti/gatorcli/internal/database"
)

func (s *state) handleFeed(cmd command, user database.User) error {
	if len(cmd.Args) < 2 {
		return errors.New("feed name and url required")
	}
	name := cmd.Args[0]
	url := cmd.Args[1]

	ctx := context.Background()

	feed, err := s.db.CreateFeed(ctx, database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

	_, err = s.db.CreateFeedFollow(ctx, database.CreateFeedFollowParams{
		ID:			uuid.New(),
		CreatedAt:  time.Now(),
		UpdatedAt: 	time.Now(),
		UserID: 	user.ID,
		FeedID: 	feed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("feed created: %+v\n", feed)
	fmt.Printf("%v followed by %v\n", feed.Name, user.Name)
	return nil
}

func (s *state) handleFeeds(cmd command) error {
	ctx := context.Background()

	feeds, err := s.db.GetFeeds(ctx)
	if err != nil {
		return err
	}

	for _, f := range feeds {
		fmt.Printf("%v, %v, %v\n", f.Name, f.Url, f.Name_2)
	}

	return nil
}


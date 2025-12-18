package main

import (
	"time"
	"fmt"
	"errors"
	"context"
	
	"github.com/google/uuid"
	"github.com/kblasti/gatorcli/internal/database"
)

func (s *state) handleFollow(cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return errors.New("url required")
	}
	url := cmd.Args[0]

	ctx := context.Background()

	feed, err := s.db.GetFeed(ctx, url)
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

	fmt.Printf("%v followed by %v\n", feed.Name, user.Name)
	return nil
}

func (s *state) handleFollowing(cmd command, user database.User) error {
	ctx := context.Background()

	follows, err := s.db.GetFeedFollowsForUser(ctx, user.ID)
	if err != nil {
		return err
	}

	for _, f := range follows {
		fmt.Printf("%v\n", f.FeedName)
	}

	return nil
}

func (s *state) handleUnfollow(cmd command, user database.User) error {
	if len(cmd.Args) < 1 {
		return errors.New("url required for unfollow")
	}
	url := cmd.Args[0]
	ctx := context.Background()

	feed, err := s.db.GetFeed(ctx, url)
	if err != nil {
		return err
	}

	err = s.db.Unfollow(ctx, database.UnfollowParams{
		FeedID: feed.ID,
		UserID: user.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("%v unfollowed by %v", feed.Name, user.Name)
	return nil
}
package main

import (
	"fmt"
	"context"
	"time"
	"errors"
	"database/sql"
	"strconv"
	"github.com/lib/pq"
	"github.com/google/uuid"
	"github.com/kblasti/gatorcli/internal/database"
)

func (s *state) handleAgg(cmd command) error {
	if len(cmd.Args) < 1 {
		return errors.New("fetch delay required")
	}
    
	delay, err := time.ParseDuration(cmd.Args[0])
    if err != nil {
        return err
    }

    fmt.Printf("Collecting feeds every %s\n", delay)

	ticker := time.NewTicker(delay)
	defer ticker.Stop()

	for ; ; <-ticker.C {
		if err = s.scrapeFeeds(); err != nil {
			fmt.Printf("error scraping feeds: %v\n", err)
		}
	}
}

func (s *state) scrapeFeeds() error {
	ctx := context.Background()

	feed, err := s.db.GetNextFeedToFetch(ctx)
    if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
        	fmt.Println("no feeds to fetch")
        	return nil
    	}
        return err
    }

	err = s.db.MarkFeedFetched(ctx, feed.ID)
    if err != nil {
        return err
    }

	rss, err := fetchFeed(ctx, feed.Url)
	if err != nil {
		return err
	}

	for _, item := range rss.Channel.Item {
		publishTime, err := time.Parse(time.RFC1123Z, item.PubDate)
		if err != nil {
			publishTime, err = time.Parse(time.RFC1123, item.PubDate)
			if err != nil {
				publishTime, err = time.Parse(time.RFC3339, item.PubDate)
				if err != nil {
					fmt.Printf("error parsing publish data: %v\n", err)
				}
			}
		}
		_, err = s.db.CreatePost(ctx, database.CreatePostParams{
			ID: 		 uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt: 	 time.Now(),
			Title: 		 item.Title,
			Url: 		 item.Link,
			Description: item.Description,
			PublishedAt: publishTime,
			FeedID: 	 feed.ID,
		})
		if err != nil {
			var pgErr *pq.Error
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
        		continue
    		}
			fmt.Printf("error creating post: %v\n", err)
			}
	}

	return nil
}

func (s *state) handleBrowse(cmd command, user database.User) error {
	limit := int32(2)
	if len(cmd.Args) > 0 {
		n, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return err
			}
		limit = int32(n) 
	}

	ctx := context.Background()

	posts, err := s.db.GetPosts(ctx, database.GetPostsParams{
		UserID: user.ID,
		Limit: 	limit,
	})
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("%v\n %v\n", post.Title, post.Url)
	}

	return nil
}
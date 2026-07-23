package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/smail1111/gator/internal"
	"github.com/smail1111/gator/internal/database"
)

func middlewareLoggedIn(handler func(*State, Command, database.User) error) func(*State, Command) error {
	return func(state *State, command Command) error {
		user, er := state.db.GetUser(context.Background(), state.config.CurrentUserName)
		if er != nil {
			return er
		}
		return handler(state, command, user)
	}
}

func scrapeFeeds(state *State) error {
	feedToFetch, er := state.db.GetNextFeedToFetch(context.Background())
	if er != nil {
		return er
	}

	_, er = state.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{
		LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true},
		ID:            feedToFetch.ID,
	})
	if er != nil {
		return er
	}

	feed, er := internal.FetchFeed(context.Background(), feedToFetch.Url)
	for _, post := range feed.Channel.Items {
		_, er = state.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          int32(uuid.New().ID()),
			CreatedAt:   sql.NullTime{Time: time.Now(), Valid: true},
			UpdatedAt:   sql.NullTime{Time: time.Now(), Valid: true},
			Title:       post.Title,
			Url:         post.Link,
			Description: post.Description,
			PublishedAt: post.PubDate,
			FeedID:      feedToFetch.ID,
		})

		if er != nil && !strings.Contains(er.Error(), "duplicate") {
			return er
		}
	}
	fmt.Println("Aggregated", feed.Channel.Title)

	return nil
}

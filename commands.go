package main

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/smail1111/gator/internal"
	"github.com/smail1111/gator/internal/database"
)

type Command struct {
	name      string
	arguments []string
}

type Commands struct {
	commands map[string]func(*State, Command) error
}

func (c *Commands) run(state *State, command Command) error {
	if function, ok := c.commands[command.name]; ok {
		return function(state, command)
	} else {
		return fmt.Errorf("Command Not Found")
	}
}

func (c *Commands) register(name string, action func(*State, Command) error) {
	c.commands[name] = action
}

func loginAction(state *State, command Command) error {
	if len(command.arguments) == 0 {
		return fmt.Errorf("No Name Provided")
	}

	username := command.arguments[0]
	if username == state.config.CurrentUserName {
		return fmt.Errorf("Already logged in as %s", username)
	}

	if _, er := state.db.GetUser(context.Background(), username); er != nil {
		return fmt.Errorf("User Not Found")
	}

	er := state.config.SetUserConfig(username)
	if er != nil {
		return er
	}

	fmt.Println("User has been set to", username)

	return nil
}

func registerAction(state *State, command Command) error {
	if len(command.arguments) == 0 {
		return fmt.Errorf("No Name Provided")
	}

	username := command.arguments[0]
	if _, er := state.db.GetUser(context.Background(), username); er == nil {
		return fmt.Errorf("User with name %s already registered", username)
	}

	dbuser, er := state.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        int32(uuid.New().ID()),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	})
	if er != nil {
		return er
	}

	state.config.SetUserConfig(username)

	fmt.Println("User", username, "was created")
	fmt.Printf("User Info ->\n    ID: %d\n    CreatedAt: %s\n    UpdatedAt: %s\n    Name: %s\n",
		dbuser.ID,
		dbuser.CreatedAt,
		dbuser.UpdatedAt,
		dbuser.Name,
	)

	return nil
}

func resetAction(state *State, _ Command) error {
	if er := state.db.Reset(context.Background()); er != nil {
		return er
	}
	if er := state.config.SetUserConfig(""); er != nil {
		return er
	}

	fmt.Println("Database Reset")

	return nil
}

func aggAction(state *State, command Command) error {
	if len(command.arguments) == 0 {
		return fmt.Errorf("No Aggregation Interval Provided")
	}

	interval, er := time.ParseDuration(command.arguments[0])
	if er != nil {
		return er
	}

	ticker := time.NewTicker(interval)
	for ; ; <-ticker.C {
		er = scrapeFeeds(state)
		if er != nil {
			return er
		}
	}
}

func addFeedAction(state *State, command Command, user database.User) error {
	if len(command.arguments) < 2 {
		return fmt.Errorf("Name And Url Not Provided")
	}

	if _, er := internal.FetchFeed(context.Background(), command.arguments[1]); er != nil {
		return fmt.Errorf("Url Is Invalid")
	}

	dbfeed, er := state.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:     int32(uuid.New().ID()),
		Name:   command.arguments[0],
		Url:    command.arguments[1],
		UserID: user.ID,
	})
	if er != nil {
		return er
	}

	fmt.Println("Feed", dbfeed.Name, "was created")
	fmt.Printf("Feed Info ->\n    Name: %s\n    Url: %s\n    UserID: %d\n",
		dbfeed.Name,
		dbfeed.Url,
		dbfeed.UserID,
	)

	return followAction(state, Command{
		arguments: command.arguments[1:]},
		user,
	)
}

func feedsAction(state *State, _ Command) error {
	feeds, er := state.db.GetFeeds(context.Background())
	if er != nil {
		return er
	}
	for _, feed := range feeds {
		fmt.Printf("Feed ->\n    Name: %s\n    Url: %s\n    User: %s\n", feed.Name, feed.Url, feed.Username)
	}
	return nil
}

func followAction(state *State, command Command, user database.User) error {
	if len(command.arguments) == 0 {
		return fmt.Errorf("No Feed URL Provided")
	}

	feed, er := state.db.GetFeed(context.Background(), command.arguments[0])
	if er != nil {
		return er
	}

	follow, er := state.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        int32(uuid.New().ID()),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if er != nil {
		return er
	}

	fmt.Println("Following", follow.FeedName)

	return nil
}

func unfollowAction(state *State, command Command, user database.User) error {
	feed, er := state.db.GetFeed(context.Background(), command.arguments[0])
	if er != nil {
		return er
	}

	return state.db.DeleteFollow(context.Background(), database.DeleteFollowParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
}

func followingAction(state *State, _ Command, user database.User) error {
	following, er := state.db.GetFeedFollowsForUser(context.Background(), user.Name)
	if er != nil {
		return er
	}

	fmt.Println("Following ->")

	for _, follow := range following {
		fmt.Println("-", follow.FeedName)

	}

	return nil
}

func usersAction(state *State, _ Command) error {
	names, er := state.db.GetUsers(context.Background())
	if er != nil {
		return er
	}

	for _, name := range names {
		if name == state.config.CurrentUserName {
			fmt.Printf("* %s (current)\n", name)
		} else {
			fmt.Printf("* %s\n", name)
		}
	}

	return nil
}

func browseAction(state *State, command Command, user database.User) error {
	var limit int
	if len(command.arguments) == 0 {
		limit = 2
	} else {
		i, er := strconv.Atoi(command.arguments[0])
		if er != nil {
			return er
		}
		limit = i
	}

	posts, er := state.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		Name:  user.Name,
		Limit: int32(limit),
	})
	if er != nil {
		return er
	}

	fmt.Println("Posts ->")

	for _, post := range posts {
		fmt.Println()
		fmt.Println("Title ->", post.Title)
		fmt.Println("Description ->", post.Description)
		fmt.Println("Link ->", post.Url)
		fmt.Println("Published On ->", post.PublishedAt)
	}

	return nil
}

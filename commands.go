package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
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

	state.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        int32(uuid.New().ID()),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	})

	state.config.SetUserConfig(username)

	user, _ := state.db.GetUser(context.Background(), username)
	fmt.Println("User", username, "was created")
	fmt.Printf("User Info ->\n ID: %d\n CreatedAt: %s\n UpdatedAt: %s\n Name: %s\n",
		user.ID,
		user.CreatedAt,
		user.UpdatedAt,
		user.Name,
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

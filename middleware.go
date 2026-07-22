package main

import (
	"context"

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

package main

import (
	"context"

	"github.com/gray509/gator/internal/database"
)

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(st *state, co command) error {
		user, err := st.db.GetUser(context.Background(), st.Cfg.Current_user_name)
		if err != nil {
			return err
		}
		if err := handler(st, co, user); err != nil {
			return err
		}
		return nil
	}
}

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/gray509/gator/internal/database"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("the login handler expects a single argument, the username")
	}
	users, err0 := s.db.GetUsers(context.Background())
	if err0 != nil {
		return err0
	}
	found := false
	for _, user := range users {
		if cmd.args[0] == user {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("the given username doesn't exist in the database. You can't login to an account that doesn't exist")
	}

	err1 := s.Cfg.SetUser(cmd.args[0])
	if err1 != nil {
		return err1
	}
	fmt.Println("The user has been set")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("the register handler expects a single argument, the username")
	}
	usr, err0 := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      cmd.args[0]})

	if err0 != nil {
		return err0
	}

	err1 := s.Cfg.SetUser(cmd.args[0])
	if err1 != nil {
		return err1
	}

	fmt.Printf(" * ID:      %v\n", usr.ID)
	fmt.Printf(" * Name:    %v\n", usr.Name)
	return nil
}

func handlerGetUser(s *state, cmd command) error {
	users, err0 := s.db.GetUsers(context.Background())
	if err0 != nil {
		return err0
	}
	for _, user := range users {
		if s.Cfg.Current_user_name == user {
			fmt.Printf("* %s (current)\n", user)
			continue
		}
		fmt.Printf("* %s\n", user)
	}
	return nil
}

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/gray509/rss/internal/database"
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

func handlerReset(s *state, cmd command) error {
	if err := s.db.ResetUserTable(context.Background()); err != nil {
		return err
	}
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

func handlerFetchXml(s *state, cmd command) error {
	rssFeedUrl := "https://www.wagslane.dev/index.xml"
	rssFeed, err := fetchFeed(context.Background(), rssFeedUrl)
	if err != nil {
		return err
	}
	fmt.Println(rssFeed)
	return nil
}

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("the addfeed handler expects 2 arguments, the name and url")
	}
	user, err := s.db.GetUser(context.Background(), s.Cfg.Current_user_name)
	if err != nil {
		return err
	}
	feed, err := s.db.AddFeed(context.Background(), database.AddFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name:      cmd.args[0],
		Url:       cmd.args[1],
		UserID:    user.ID,
	})
	if err != nil {
		return err
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return err
	}

	fmt.Printf("* ID:            %s\n", feed.ID)
	fmt.Printf("* Created:       %v\n", feed.CreatedAt)
	fmt.Printf("* Updated:       %v\n", feed.UpdatedAt)
	fmt.Printf("* Name:          %s\n", feed.Name)
	fmt.Printf("* URL:           %s\n", feed.Url)
	fmt.Printf("* UserID:        %s\n", feed.UserID)

	return nil
}

func handlerListFeeds(s *state, cmd command) error {
	feeds, err := s.db.ListFeedUserName(context.Background())
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		fmt.Printf("* User:            %s\n", feed.UserName)
		fmt.Printf("* Feed Name:       %v\n", feed.FeedName)
		fmt.Printf("* Feed URL:        %v\n", feed.FeedUrl)
		fmt.Println()
	}
	return nil
}

func handlerFollowFeed(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("the follow handler expects 1 argument, the url")
	}

	user, err := s.db.GetUser(context.Background(), s.Cfg.Current_user_name)
	if err != nil {
		return err
	}

	feedId, err := s.db.GetFeedOnUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	feedFollows, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		UserID:    user.ID,
		FeedID:    feedId,
	})
	if err != nil {
		return err
	}

	fmt.Printf("* Feed Name:       %s\n", feedFollows.FeedName)
	fmt.Printf("* User Name:       %v\n", feedFollows.UserName)

	return nil
}

func handlerFollowing(s *state, cmd command) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), s.Cfg.Current_user_name)
	if err != nil {
		return err
	}
	fmt.Printf("* Current User: '%s' is following \n", s.Cfg.Current_user_name)
	for _, feed := range feeds {
		fmt.Printf("\t- %s\n", feed)
	}
	return nil
}

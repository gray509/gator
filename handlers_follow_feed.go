package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/gray509/gator/internal/database"
)

func handlerFollowFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("the follow handler expects 1 argument, the url")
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
	if len(feeds) < 1 {
		fmt.Printf("* Current User: '%s' is not following any feed \n", s.Cfg.Current_user_name)
		return nil
	}

	fmt.Printf("* Current User: '%s' is following \n", s.Cfg.Current_user_name)
	for _, feed := range feeds {
		fmt.Printf("\t- %s\n", feed)
	}
	return nil
}

func handlerUnFollowFeed(s *state, cmd command, user database.User) error {
	feed_id, err := s.db.GetFeedOnUrl(context.Background(), cmd.args[0])
	if err != nil {
		return err
	}
	if err := s.db.DeleteFeedFollow(context.Background(), database.DeleteFeedFollowParams{
		FeedID: feed_id,
		UserID: user.ID,
	}); err != nil {
		return err
	}
	fmt.Printf("%s unfollowed '%s'\n", s.Cfg.Current_user_name, cmd.args[0])
	return nil
}

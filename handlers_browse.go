package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gray509/gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	lmt := 2
	var err error
	if len(cmd.args) >= 1 {
		lmt, err = strconv.Atoi(cmd.args[0])
		if err != nil {
			return err
		}
	}
	posts, err := s.db.GetPost(context.Background(), database.GetPostParams{
		UserID: user.ID,
		Limit:  int32(lmt),
	})
	if err != nil {
		return err
	}
	for _, post := range posts {
		fmt.Printf("Title:          %s\n", post.Title)
		fmt.Printf("URL:          %s\n", post.Url)
		fmt.Printf("Publised at:    %s\n", post.PublishedAt)
	}
	return nil
}

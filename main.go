package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/gray509/gator/internal/config"
	"github.com/gray509/gator/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("not enough arguments")
		os.Exit(1)
	}
	userCommand := os.Args[1]
	usersArgs := os.Args[2:]

	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	db, err0 := sql.Open("postgres", cfg.Db_url)
	if err0 != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	dbQueries := database.New(db)
	s := state{
		Cfg: &cfg,
		db:  dbQueries,
	}

	commands := commands{
		handler: make(map[string]func(*state, command) error),
	}

	// registers handlers
	commands.register("login", handlerLogin)
	commands.register("register", handlerRegister)
	commands.register("reset", handlerReset)
	commands.register("users", handlerGetUser)
	commands.register("agg", handleAggregator)
	commands.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	commands.register("feeds", handlerListFeeds)
	commands.register("follow", middlewareLoggedIn(handlerFollowFeed))
	commands.register("following", handlerFollowing)
	commands.register("unfollow", middlewareLoggedIn(handlerUnFollowFeed))
	commands.register("browse", middlewareLoggedIn(handlerBrowse))
	// run commands
	err1 := commands.run(&s, command{commandName: userCommand, args: usersArgs})
	if err1 != nil {
		fmt.Println(err1)
		os.Exit(1)
	}

}

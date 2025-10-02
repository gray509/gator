package main

import (
	"errors"
	"fmt"

	"github.com/gray509/gator/internal/config"
	"github.com/gray509/gator/internal/database"
)

type state struct {
	Cfg *config.Config
	db  *database.Queries
}

type command struct {
	commandName string
	args        []string
}

type commands struct {
	handler map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.handler[cmd.commandName]
	if !ok {
		fmt.Println(cmd.commandName)
		return errors.New("command not found")
	}
	return f(s, cmd)
}

func (c *commands) register(name string, f func(s *state, cmd command) error) {
	c.handler[name] = f
}

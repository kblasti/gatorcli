package main

import (
	"errors"
	"context"
	"github.com/kblasti/gatorcli/internal/config"
	"github.com/kblasti/gatorcli/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type command struct {
	Name string
	Args []string
}

type commands struct {
	registeredCommands map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	fnc, ok := c.registeredCommands[cmd.Name]
	if !ok {
		return errors.New("command not registered")
	}

	err := fnc(s, cmd)
	if err != nil {
		return err
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.registeredCommands[name] = f
}


func middlewareLoggedIn(
    handler func(s *state, cmd command, user database.User) error,
) func(*state, command) error {
    return func(s *state, cmd command) error {
		ctx := context.Background()
        user, err := s.db.GetUser(ctx, s.cfg.CurrentUserName)
		if err != nil {
			return err
		}

		return handler(s, cmd, user)
    }
}
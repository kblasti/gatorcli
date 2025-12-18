package main

import (
	"time"
	"fmt"
	"errors"
	"context"
	
	"github.com/google/uuid"
	"github.com/kblasti/gatorcli/internal/database"
)

func (s *state) handleLogin(cmd command) error {
	if len(cmd.Args) < 1 {
    	return errors.New("username required")
	}
	name := cmd.Args[0]
	ctx := context.Background()

	_, err := s.db.GetUser(ctx, name)
	if err != nil {
    	// user doesn’t exist → return an error
    	return errors.New("user does not exist")
	}

	if err := s.cfg.SetUser(name); err != nil {
		return err
	}

	fmt.Printf("logged in as: %s\n", name)
	return nil
}


func (s *state) handleRegister(cmd command) error {
	if len(cmd.Args) < 1 {
    return errors.New("username required")
	}
	name := cmd.Args[0]
	ctx := context.Background()

	_, err := s.db.GetUser(ctx, name)
	if err == nil {
		return errors.New("user already exists")
	}

	user, err := s.db.CreateUser(ctx, database.CreateUserParams{
    ID:        uuid.New(),
    CreatedAt: time.Now(),
    UpdatedAt: time.Now(),
    Name:      name,
	})
	if err != nil {
		return err
	}

	err = s.cfg.SetUser(name)
	if err != nil {
		return err
	}

	fmt.Printf("user created: %s\n", name)
	fmt.Printf("user data: %+v\n", user)

	return nil
}

func (s *state) handleReset(cmd command) error {
	ctx := context.Background()
	
	err := s.db.ResetData(ctx)
	if err != nil {
		return err
	}

	fmt.Println("database reset successful")
	return nil
}

func (s *state) handleUsers(cmd command) error {
	ctx := context.Background()

	users, err := s.db.GetUsers(ctx)
	if err != nil {
		return err
	}

	for _, u := range users {
		if u == s.cfg.CurrentUserName {
			fmt.Printf("* %v (current)\n", u)
		} else {
			fmt.Printf("* %v\n", u)
		}
	}

	return nil
}

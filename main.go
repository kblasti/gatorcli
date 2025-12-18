package main

import (
	"github.com/kblasti/gatorcli/internal/config"
	"github.com/kblasti/gatorcli/internal/database"
	"os"
	"log"
	"database/sql"
)

import _ "github.com/lib/pq"

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
	}

	db, err := sql.Open("postgres", cfg.DbURL)

	dbQueries := database.New(db)

	programState := &state{db: dbQueries, cfg: &cfg}

	cmds := &commands{registeredCommands: make(map[string]func(*state, command) error)}

	cmds.register("login", (*state).handleLogin)
	cmds.register("register", (*state).handleRegister)
	cmds.register("reset", (*state).handleReset)
	cmds.register("users", (*state).handleUsers)
	cmds.register("agg", (*state).handleAgg)
	cmds.register("addfeed", middlewareLoggedIn((*state).handleFeed))
	cmds.register("feeds", (*state).handleFeeds)
	cmds.register("follow", middlewareLoggedIn((*state).handleFollow))
	cmds.register("following", middlewareLoggedIn((*state).handleFollowing))
	cmds.register("unfollow", middlewareLoggedIn((*state).handleUnfollow))
	cmds.register("browse", middlewareLoggedIn((*state).handleBrowse))

	if len(os.Args) < 2 {
		log.Fatal("Not enough arguments given")
		return
	}

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]

	cmd := command{Name: cmdName, Args: cmdArgs}

	err = cmds.run(programState, cmd)
	if err != nil {
		log.Fatal(err)
	}
}

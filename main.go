package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"
	"github.com/smail1111/gator/internal/config"
	"github.com/smail1111/gator/internal/database"
)

type State struct {
	config *config.Config
	db     *database.Queries
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("No command provided")
		os.Exit(1)
	}

	config, er := config.ReadConfig()
	if er != nil {
		fmt.Println(er.Error())
		os.Exit(1)
	} else {
		db, er := sql.Open("postgres", config.ConnectionString)
		if er != nil {
			fmt.Println(er.Error())
			os.Exit(1)
		}

		dbQueries := database.New(db)
		state := State{config: &config, db: dbQueries}

		commands := Commands{
			commands: make(map[string]func(*State, Command) error),
		}
		commands.register("login", loginAction)

		commands.register("register", registerAction)

		commands.register("reset", resetAction)

		commands.register("users", usersAction)

		er = commands.run(&state, Command{name: os.Args[1], arguments: os.Args[2:]})
		if er != nil {
			fmt.Println(er.Error())
			os.Exit(1)
		}
	}
}

package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"github.com/suljis/fin/db/migrations"
	"github.com/suljis/fin/internal/bootstrap"
)

func main() {
	if len(os.Args) != 2 {
		fail("usage: migrate up|down|version")
	}
	cfg, err := bootstrap.LoadConfig()
	if err != nil {
		fail(err.Error())
	}
	source, err := iofs.New(migrations.Files, ".")
	if err != nil {
		fail(err.Error())
	}
	m, err := migrate.NewWithSourceInstance("iofs", source, cfg.Postgres.DSN())
	if err != nil {
		fail(err.Error())
	}
	defer func() { _, _ = m.Close() }()
	switch os.Args[1] {
	case "up":
		err = m.Up()
	case "down":
		err = m.Steps(-1)
	case "version":
		var dirty bool
		var version uint
		version, dirty, err = m.Version()
		if err == nil {
			fmt.Printf("%d (dirty=%t)\n", version, dirty)
		}
	default:
		fail("usage: migrate up|down|version")
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		fail(err.Error())
	}
}
func fail(message string) { fmt.Fprintln(os.Stderr, message); os.Exit(1) }

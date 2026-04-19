package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/kingofhandsomes/nmk-schedule/libs/config"
	"github.com/kingofhandsomes/nmk-schedule/libs/logger"
)

func main() {
	var configPath, migrationsPath, command string

	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.StringVar(&migrationsPath, "migration", "migrations", "path to migrations folder")
	flag.StringVar(&command, "command", "up", "migration command: up, down, version")
	flag.Parse()

	cfg := config.MustLoad(configPath)

	l := logger.New(cfg.LoggerLevel)
	defer l.Sync()

	l.Debug("success parse flags and config")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.Postgres.User,
		cfg.Postgres.Password,
		"db",
		cfg.Postgres.Port,
		cfg.Postgres.Database,
	)

	m, err := migrate.New(
		fmt.Sprintf("file://%s", migrationsPath),
		dsn,
	)
	if err != nil {
		l.Fatal("schedule.migrate.New", err)
	}
	defer m.Close()

	switch command {
	case "up":
		if err = m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			l.Fatal("schedule.migrate.Up", err)
		}

		l.Info("migration up successfully!")
	case "down":
		if err = m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			l.Fatal("schedule.migrate.Down", err)
		}

		l.Info("migration down successfully!")
	case "version":
		var version uint
		var dirty bool

		version, dirty, err = m.Version()
		if err != nil && !errors.Is(err, migrate.ErrNoChange) {
			l.Fatal("schedule.migrate.Version", err)
		}

		l.Info("migration version successfully",
			fmt.Sprintf("version: %d", version),
			fmt.Sprintf("dirty: %t", dirty),
		)
	}
}

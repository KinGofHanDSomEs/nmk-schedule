package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	_ "github.com/mattn/go-sqlite3"
)

var (
	ErrConnectDB = errors.New("can't connect to database")
	ErrPingDB    = errors.New("can't ping database")
)

const (
	postgresPingTimeout = 5 * time.Second
)

func MustNewPostgres(host string, port int, database, user, password string) *pgxpool.Pool {
	from := e.Wrap("database.MustNewPostgres")

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		user, password, host, port, database)

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal(from(ErrConnectDB), err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), postgresPingTimeout)
	defer cancel()

	if err = pool.Ping(ctx); err != nil {
		log.Fatal(from(ErrPingDB), err)
	}

	return pool
}

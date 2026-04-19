package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/redis/go-redis/v9"
)

var ErrPingRedis = errors.New("can't ping redis")

const (
	DialTimeout             = 5 * time.Second
	RWTimeout               = 5 * time.Second
	MaxRetries              = 5
	MinRetryBackoff         = 10 * time.Millisecond
	MaxRetryBackoff         = 500 * time.Millisecond
	MinIdleConnections      = 10
	redisPoolSizeMultiplier = 10
	redisPingTimeout        = 3 * time.Second
)

func MustNewRedis(host string, port int, password string) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", host, port),
		Password:     password,
		DB:           0,
		DialTimeout:  DialTimeout,
		ReadTimeout:  RWTimeout,
		WriteTimeout: RWTimeout,

		PoolSize:     redisPoolSizeMultiplier * runtime.NumCPU(),
		MinIdleConns: MinIdleConnections,

		MaxRetries:      MaxRetries,
		MinRetryBackoff: MinRetryBackoff,
		MaxRetryBackoff: MaxRetryBackoff,
	})

	ctx, cancel := context.WithTimeout(context.Background(), redisPingTimeout)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatal(e.Wrap("database.MustNewRedis")(ErrPingRedis), err)
	}

	return rdb
}

package repository

import (
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kingofhandsomes/nmk-schedule/libs/logger"
	"github.com/redis/go-redis/v9"
)

const (
	redisScheduleExpiration = time.Minute * 5
)

type ScheduleRepository struct {
	l       logger.LgInterface
	pool    *pgxpool.Pool
	redis   *redis.Client
	builder squirrel.StatementBuilderType
}

func New(l logger.LgInterface, pool *pgxpool.Pool, redis *redis.Client) *ScheduleRepository {
	return &ScheduleRepository{
		l:       l,
		pool:    pool,
		redis:   redis,
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

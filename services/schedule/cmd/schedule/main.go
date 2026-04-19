package main

import (
	"context"
	"errors"
	"flag"
	"os/signal"
	"syscall"
	"time"

	"github.com/kingofhandsomes/nmk-schedule/libs/config"
	database2 "github.com/kingofhandsomes/nmk-schedule/libs/database"
	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/libs/logger"
	"github.com/kingofhandsomes/nmk-schedule/services/schedule/internal/repository"
	"github.com/kingofhandsomes/nmk-schedule/services/schedule/internal/service"
	grpcserver "github.com/kingofhandsomes/nmk-schedule/services/schedule/internal/transport/grpc"
)

const (
	GracefulShutdownTimeout = 10 * time.Second
)

func main() {
	from := e.Wrap("schedule.main")

	var configPath string

	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.Parse()

	cfg := config.MustLoad(configPath)

	l := logger.New(cfg.LoggerLevel)
	defer l.Sync()

	pool := database2.MustNewPostgres(
		cfg.Postgres.Host,
		cfg.Postgres.Port,
		cfg.Postgres.Database,
		cfg.Postgres.User,
		cfg.Postgres.Password,
	)
	defer pool.Close()

	redis := database2.MustNewRedis(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password)
	defer redis.Close()

	repo := repository.New(l, pool, redis)
	serv := service.MustNew(l, repo)
	grpcServer := grpcserver.New(l, serv, cfg.GrpcHandleTimeout)

	go grpcServer.MustStart(cfg.GrpcPort)

	l.Debug(from(nil), "grpc server started")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	<-ctx.Done()

	l.Info(from(nil), "got shutdown signal")

	ctx, cancel = context.WithTimeout(context.Background(), GracefulShutdownTimeout)
	defer cancel()

	done := make(chan struct{})
	go func() {
		grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-ctx.Done():
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			l.Info(from(nil), "grpc server graceful shutdown timed out")

			grpcServer.Stop()
		}
	case <-done:
	}

	l.Info(from(nil), "server successfully closed")
}

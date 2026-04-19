package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"
	"time"

	"github.com/kingofhandsomes/nmk-schedule/libs/config"
	"github.com/kingofhandsomes/nmk-schedule/libs/e"
	"github.com/kingofhandsomes/nmk-schedule/libs/logger"
	grpclient "github.com/kingofhandsomes/nmk-schedule/services/bot/internal/clients/grpc"
	tgclient "github.com/kingofhandsomes/nmk-schedule/services/bot/internal/clients/tg"
)

const (
	tgBotUpdateOffset       = 0
	gracefulShutdownBotTime = 5 * time.Second
)

func main() {
	from := e.Wrap("bot.main")

	var configPath string

	flag.StringVar(&configPath, "config", "", "path to config file")
	flag.Parse()

	cfg := config.MustLoad(configPath)

	l := logger.New(cfg.LoggerLevel)
	defer l.Sync()

	grpClient := grpclient.MustNew(l, cfg.GrpcHost, cfg.GrpcPort)
	defer grpClient.Close()

	tgClient := tgclient.MustNew(l, cfg.TelegramBotToken, cfg.LoggerLevel, grpClient)

	go tgClient.MustStart(tgBotUpdateOffset)

	l.Info(from(nil), "bot successfully started")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	<-ctx.Done()

	ch := make(chan int)

	go func() {
		defer close(ch)

		tgClient.Shutdown()
	}()

	select {
	case <-time.After(gracefulShutdownBotTime):
		l.Warn(from(nil), "graceful shutdown timed out")
	case <-ch:
	}

	l.Info(from(nil), "bot shutdown after getting signal")
}

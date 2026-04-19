package config

import (
	"errors"
	"log"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/kingofhandsomes/nmk-schedule/libs/e"
)

var (
	ErrReadEnv        = errors.New("can't read env")
	ErrReadConfigFile = errors.New("can't read config file")
)

type Config struct {
	LoggerLevel       string        `env:"LOGGER_LEVEL" envDefault:"info"`
	TelegramBotToken  string        `env:"TG_BOT_TOKEN" env-required:"true"`
	GrpcHost          string        `env:"GRPC_HOST" env-required:"true"`
	GrpcPort          int           `env:"GRPC_PORT" env-required:"true"`
	GrpcHandleTimeout time.Duration `env:"GRPC_HANDLE_TIMEOUT" envDefault:"5s"`
	Postgres          PostgresConfig
	Redis             RedisConfig
}

type PostgresConfig struct {
	Host     string `env:"POSTGRES_HOST" env-required:"true"`
	Port     int    `env:"POSTGRES_PORT" env-required:"true"`
	Database string `env:"POSTGRES_DATABASE" env-required:"true"`
	User     string `env:"POSTGRES_USER" env-required:"true"`
	Password string `env:"POSTGRES_PASSWORD" env-required:"true"`
}

type RedisConfig struct {
	Host         string `env:"REDIS_HOST" env-required:"true"`
	Port         int    `env:"REDIS_PORT" env-required:"true"`
	Password     string `env:"REDIS_PASSWORD" env-required:"true"`
	User         string `env:"REDIS_USER" env-required:"true"`
	UserPassword string `env:"REDIS_USER_PASSWORD" env-required:"true"`
}

func MustLoad(path string) *Config {
	from := e.Wrap("config.MustLoad")

	var cfg Config

	if path == "" {
		if err := cleanenv.ReadEnv(&cfg); err != nil {
			log.Fatal(from(ErrReadEnv), err)
		}

		return &cfg
	}

	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		log.Fatal(from(ErrReadConfigFile), err)
	}

	return &cfg
}

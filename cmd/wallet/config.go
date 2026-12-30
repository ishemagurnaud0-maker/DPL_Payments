package main

import (
	"log/slog"
	"time"

	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/config"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/logging"
)

type Config struct {
	Env                string
	HTTPAddr           string
	ShutdownTimeout    time.Duration
	LogLevel           slog.Level
	LogFormat          string
	DatabaseURL        string
	DBMaxConns         int
}

func loadConfig(env *config.Env) (Config, error) {
	c := Config{
		Env: env.OneOf("APP_ENV", "development", "development", "production"),
		HTTPAddr: env.String("WALLETS_HTTP_ADDR", ":8081"),
		ShutdownTimeout: env.Duration("WALLETS_SHUTDOWN_TIMEOUT_DURATION", 10*time.Second),
		LogLevel: config.Parse(env, "WALLETS_LOG_LEVEL", slog.LevelInfo, logging.ParseLevel),
		DatabaseURL: env.Required("WALLETS_DATABASE_URL"),
		DBMaxConns: env.Int("WALLETS_MAX_DB_CONNS", 10),
	}

	format := "json"
	if c.Env == "development" {
		c.LogFormat = env.String("WALLETS_LOG_FORMAT", "text")
	}

	c.LogFormat = env.String("WALLETS_LOG_FORMAT", format)

	if c.DBMaxConns < 1 || c.DBMaxConns > 100 {
		env.Invalid("WALLETS_MAX_DB_CONNS", "must be between 1 and 100")
	}

	return c, env.Err()
}
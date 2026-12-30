package main

import (
	"context"

	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"io/fs"
	

	"github.com/joho/godotenv"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/config"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/httpx"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/logging"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/postgres"
)



func main() {
	// Loading the environment variables
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintf(os.Stderr, "loading .env: %v", err)
		os.Exit(1)
	}

	// loaking up environment variables
	cfg, err := loadConfig(config.New(os.LookupEnv))
	if err != nil {
		fmt.Fprintf(os.Stderr, "wallet service: %v", err)
		os.Exit(2)
	}

	app_version := cfg.Env

	// logger 

	logger := logging.New(os.Stdout, logging.Options{
		Service: "Wallet service",
		Version: app_version,
		Level: cfg.LogLevel,
		Format: cfg.LogFormat,
	})

	slog.SetDefault(logger)
	logger.Info("starting", "env", cfg.Env, "log_level", cfg.LogLevel.String())


	// Database connection pool for the wallet service
    dsn := cfg.DatabaseURL
	if dsn == "" {
		logger.Error("WALLETS_DATABASE_URL is not set")
		os.Exit(1)
	}

	pool, err := postgres.NewPool(context.Background(), cfg.DatabaseURL, int32(cfg.DBMaxConns))
	if err != nil {
		logger.Error("failed to create database connection pool", "err", err)
		os.Exit(1)
	}

	logger.Info("connected to postgres", "max conns", pool.Config().MaxConns, "min conns", pool.Config().MinConns)

    // Create http handler for the wallet service
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, r, http.StatusOK, map[string]string{"status": "ok"})
	})


	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2 * time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			logger.WarnContext(ctx,"database unreachable: not ready", "err", err)
			httpx.WriteJSON(w, r, http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		}
		httpx.WriteJSON(w, r, http.StatusOK, map[string]string{"status": "ready"})
	})

	mux.HandleFunc("/", httpx.NotFound)
	mux.HandleFunc("GET /debug/panic", func(w http.ResponseWriter, r *http.Request) {
		panic("debug: something broke")
	})


	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpx.Chain(mux, httpx.RequestID, httpx.AccessLog(logger), httpx.Recover(logger)),
		ReadHeaderTimeout: 5 * time.Second,
		ErrorLog: slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Server Gracefull shutdown

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("wallet service listening on", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down gracefully")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "err", err)
	}

	logger.Info("server successfully shutdown.")

	pool.Close()
	logger.Info("database connection pool closed")

}

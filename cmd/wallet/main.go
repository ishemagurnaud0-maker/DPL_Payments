package main

import (
	"context"
	
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"errors"

	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/config"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/logging"
	"github.com/ishemagurnaud0-maker/DPL-Payments/internal/platform/postgres"
)

var version = "dev"

func main() {
	// loading environment variables
	cfg, err := loadConfig(config.New(os.LookupEnv))
	if err != nil {
		fmt.Fprintf(os.Stderr, "wallet service: %v", err)
		os.Exit(2)
	}

	// logger 

	logger := logging.New(os.Stdout, logging.Options{
		Service: "Wallet service",
		Version: version,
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
		logger.Info("Health check", "remote", r.RemoteAddr, "status", 200)
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{"status": "ok"}` + "\n")); err != nil {
			logger.Error("failed to write health check response", "err", err)
		}
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2 * time.Second)
		defer cancel()
		w.Header().Set("Content-Type", "application/json")
		if  err := pool.Ping(ctx); err != nil {
			logger.Warn("Database not ready", "err", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			if _, err := w.Write([]byte(`{"status": "not ready"}` + "\n")); err != nil {
				logger.Error("failed to write ready check response", "err", err)
			}
		} else {
			logger.Info("Database ready", "status", 200)
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"status": "ready"}` + "\n")); err != nil {
				logger.Error("failed to write ready check response", "err", err)
			}
		}
	})

	

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2 * time.Second)
		defer cancel()
		w.Header().Set("Content-Type", "application/json")
		if  err := pool.Ping(ctx); err != nil {
			logger.Warn("Database not ready", "err", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			if _, err := w.Write([]byte(`{"status": "not ready"}` + "\n")); err != nil {
				logger.Error("failed to write ready check response", "err", err)
			}
		} else {
			logger.Info("Database ready", "status", 200)
			w.WriteHeader(http.StatusOK)
			if _, err := w.Write([]byte(`{"status": "ready"}` + "\n")); err != nil {
				logger.Error("failed to write ready check response", "err", err)
			}
		}
	})

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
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

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "err", err)
	}

	logger.Info("server successfully shutdown.")

	pool.Close()
	logger.Info("database connection pool closed")

}

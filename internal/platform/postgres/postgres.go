package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Creating a database connection pool for services to share resources


func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
   config, err := pgxpool.ParseConfig(dsn)

   if err != nil {
	return nil, fmt.Errorf("postgres parse dsn: %w", err)
   }

   config.MinConns = 2
   config.MaxConns = 10

   // Connection Pool lifetime

   config.MaxConnLifetime = time.Hour
   config.MaxConnLifetimeJitter = 5 * time.Minute
   config.MaxConnIdleTime = 15 * time.Minute
   config.ConnConfig.ConnectTimeout = 5 * time.Second
   config.HealthCheckPeriod = 15 * time.Second

   pool, err := pgxpool.NewWithConfig(ctx, config)
   if err != nil {
      return nil, fmt.Errorf("postgres: create pool: %w", err)
   }

   pingCtx, cancel := context.WithTimeout(ctx, 5 * time.Second)
   defer cancel()

   if err := pool.Ping(pingCtx); err != nil {
       pool.Close()
       return nil, fmt.Errorf("Postgres: pinging pool: %w", err)
   }

   return pool, nil
   
}
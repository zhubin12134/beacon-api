package store

import (
	"context"
	"errors"
	"time"

	"monitorhub/backend/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func OpenPool(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	if !cfg.EnableDB {
		return nil, nil
	}
	if cfg.PGDSN == "" {
		return nil, errors.New("PG_DSN is required when ENABLE_DB=true")
	}

	poolConfig, err := pgxpool.ParseConfig(cfg.PGDSN)
	if err != nil {
		return nil, err
	}

	poolConfig.MaxConns = 15
	poolConfig.MinConns = 2
	poolConfig.MaxConnIdleTime = 15 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	if err := runMigrations(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

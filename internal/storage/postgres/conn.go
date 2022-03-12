package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v4/pgxpool"
)

// PoolConfig holds tuned defaults for orchestrator postgres usage.
type PoolConfig struct {
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
}

// DefaultPoolConfig returns production-oriented pool defaults.
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		MaxConns:          25,
		MinConns:          4,
		MaxConnLifetime:   time.Hour,
		MaxConnIdleTime:   15 * time.Minute,
		HealthCheckPeriod: time.Minute,
	}
}

// WorkerBurstPoolConfig raises max connections for concurrent activity workers.
func WorkerBurstPoolConfig() PoolConfig {
	cfg := DefaultPoolConfig()
	cfg.MaxConns = 64
	cfg.MinConns = 8
	cfg.MaxConnIdleTime = 5 * time.Minute
	return cfg
}

// ConnectPool opens a pgx connection pool with the given config.
func ConnectPool(ctx context.Context, dsn string, cfg PoolConfig) (*pgxpool.Pool, error) {
	pc, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn: %w", err)
	}
	pc.MaxConns = cfg.MaxConns
	pc.MinConns = cfg.MinConns
	pc.MaxConnLifetime = cfg.MaxConnLifetime
	pc.MaxConnIdleTime = cfg.MaxConnIdleTime
	pc.HealthCheckPeriod = cfg.HealthCheckPeriod
	pool, err := pgxpool.ConnectConfig(ctx, pc)
	if err != nil {
		return nil, fmt.Errorf("pgx pool connect: %w", err)
	}
	return pool, nil
}

// Connect opens a single connection (legacy helper).
func Connect(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	return ConnectPool(ctx, dsn, DefaultPoolConfig())
}

// ConnectWorkerPool opens a pool tuned for worker burst traffic.
func ConnectWorkerPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	return ConnectPool(ctx, dsn, WorkerBurstPoolConfig())
}

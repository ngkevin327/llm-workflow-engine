package health

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v4/pgxpool"
)

// DependencyCheck verifies postgres and redis connectivity for liveness.
type DependencyCheck struct {
	PG    *pgxpool.Pool
	Redis *redis.Client
}

// Ping runs dependency health checks with a short timeout.
func (d *DependencyCheck) Ping(ctx context.Context) error {
	if d == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if d.PG != nil {
		if err := d.PG.Ping(ctx); err != nil {
			return err
		}
	}
	if d.Redis != nil {
		if err := d.Redis.Ping(ctx).Err(); err != nil {
			return err
		}
	}
	return nil
}

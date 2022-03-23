package state

import (
	"context"
	"time"

	"github.com/go-redis/redis/v8"
)

// ReaperConfig controls stale checkpoint key cleanup.
type ReaperConfig struct {
	Interval time.Duration
	MaxAge   time.Duration
	Pattern  string
}

// DefaultReaperConfig returns hourly sweep of checkpoint keys older than 7 days.
func DefaultReaperConfig() ReaperConfig {
	return ReaperConfig{
		Interval: time.Hour,
		MaxAge:   7 * 24 * time.Hour,
		Pattern:  "wf:checkpoint:*",
	}
}

// Reaper removes stale checkpoint keys in the background.
type Reaper struct {
	client redis.UniversalClient
	cfg    ReaperConfig
}

// NewReaper creates a background reaper.
func NewReaper(client redis.UniversalClient, cfg ReaperConfig) *Reaper {
	return &Reaper{client: client, cfg: cfg}
}

// Run starts the reaper loop until ctx is cancelled.
func (r *Reaper) Run(ctx context.Context) {
	ticker := time.NewTicker(r.cfg.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = r.sweepOnce(ctx)
		}
	}
}

func (r *Reaper) sweepOnce(ctx context.Context) error {
	iter := r.client.Scan(ctx, 0, r.cfg.Pattern, 100).Iterator()
	cutoff := time.Now().Add(-r.cfg.MaxAge)
	for iter.Next(ctx) {
		key := iter.Val()
		ttl, err := r.client.TTL(ctx, key).Result()
		if err != nil {
			continue
		}
		if ttl > 0 && ttl < time.Until(cutoff) {
			_ = r.client.Del(ctx, key).Err()
		}
	}
	return iter.Err()
}

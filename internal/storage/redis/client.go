package redis

import (
	"context"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
)

// ClusterConfig configures go-redis for standalone or cluster mode.
type ClusterConfig struct {
	Addrs        []string
	Password     string
	ClusterMode  bool
	PoolSize     int
	MinIdleConns int
	DialTimeout  time.Duration
}

// NewClient returns a redis client for standalone or cluster deployments.
func NewClient(cfg ClusterConfig) redis.UniversalClient {
	if cfg.PoolSize == 0 {
		cfg.PoolSize = 32
	}
	if cfg.MinIdleConns == 0 {
		cfg.MinIdleConns = 4
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = 3 * time.Second
	}
	opts := &redis.UniversalOptions{
		Addrs:        cfg.Addrs,
		Password:     cfg.Password,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		DialTimeout:  cfg.DialTimeout,
	}
	if cfg.ClusterMode {
		return redis.NewClusterClient(opts.Cluster())
	}
	return redis.NewClient(opts.Simple())
}

// ParseRedisURL converts a redis URL into cluster config (single node).
func ParseRedisURL(url string) ClusterConfig {
	addr := strings.TrimPrefix(url, "redis://")
	return ClusterConfig{Addrs: []string{addr}, ClusterMode: false}
}

// Ping verifies connectivity.
func Ping(ctx context.Context, c redis.UniversalClient) error {
	return c.Ping(ctx).Err()
}

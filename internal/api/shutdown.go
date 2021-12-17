package api

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// ShutdownCoordinator drains HTTP server and registered hooks on SIGTERM.
type ShutdownCoordinator struct {
	srv     *http.Server
	hooks   []func(context.Context) error
	timeout time.Duration
	mu      sync.Mutex
}

func NewShutdownCoordinator(srv *http.Server, timeout time.Duration) *ShutdownCoordinator {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &ShutdownCoordinator{srv: srv, timeout: timeout}
}

func (c *ShutdownCoordinator) RegisterHook(fn func(context.Context) error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.hooks = append(c.hooks, fn)
}

func (c *ShutdownCoordinator) Shutdown(parent context.Context) error {
	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()
	if err := c.srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("http shutdown: %w", err)
	}
	c.mu.Lock()
	hooks := append([]func(context.Context) error{}, c.hooks...)
	c.mu.Unlock()
	for _, h := range hooks {
		if err := h(ctx); err != nil {
			return err
		}
	}
	return nil
}

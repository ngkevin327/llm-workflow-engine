package cache

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/orchestrator/workflow/internal/domain"
	"github.com/orchestrator/workflow/internal/storage"
)

type wfEntry struct {
	graph   domain.Graph
	expires time.Time
}

// WorkflowCache provides read-through caching for workflow definitions.
type WorkflowCache struct {
	mu      sync.RWMutex
	items   map[string]wfEntry
	ttl     time.Duration
	backend storage.WorkflowStore
}

// NewWorkflowCache wraps a workflow store with in-memory read-through cache.
func NewWorkflowCache(backend storage.WorkflowStore, ttl time.Duration) *WorkflowCache {
	if ttl == 0 {
		ttl = 5 * time.Minute
	}
	return &WorkflowCache{
		items:   make(map[string]wfEntry),
		ttl:     ttl,
		backend: backend,
	}
}

// Get loads a workflow by id, consulting cache first.
func (c *WorkflowCache) Get(ctx context.Context, id uuid.UUID) (domain.Graph, error) {
	key := id.String()
	c.mu.RLock()
	e, ok := c.items[key]
	c.mu.RUnlock()
	if ok && time.Now().Before(e.expires) {
		return e.graph, nil
	}
	g, err := c.backend.Get(ctx, id)
	if err != nil {
		return domain.Graph{}, err
	}
	c.mu.Lock()
	c.items[key] = wfEntry{graph: g, expires: time.Now().Add(c.ttl)}
	c.mu.Unlock()
	return g, nil
}

// Save persists and invalidates cache entry.
func (c *WorkflowCache) Save(ctx context.Context, g domain.Graph) (uuid.UUID, error) {
	id, err := c.backend.Save(ctx, g)
	if err != nil {
		return uuid.Nil, err
	}
	c.mu.Lock()
	delete(c.items, id.String())
	c.mu.Unlock()
	return id, nil
}

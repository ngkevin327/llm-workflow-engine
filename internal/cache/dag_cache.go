package cache

import (
	"sync"
	"time"

	"github.com/orchestrator/workflow/internal/domain"
)

type entry struct {
	graph   domain.Graph
	expires time.Time
}

// DAGCache stores workflow graphs in memory with TTL.
type DAGCache struct {
	mu      sync.RWMutex
	items   map[string]entry
	defaultTTL time.Duration
}

func NewDAGCache(ttl time.Duration) *DAGCache {
	return &DAGCache{
		items: make(map[string]entry),
		defaultTTL: ttl,
	}
}

func (c *DAGCache) Set(id string, g domain.Graph) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[id] = entry{graph: g, expires: time.Now().Add(c.defaultTTL)}
}

func (c *DAGCache) Get(id string) (domain.Graph, bool) {
	c.mu.RLock()
	e, ok := c.items[id]
	c.mu.RUnlock()
	if !ok || time.Now().After(e.expires) {
		c.mu.Lock()
		delete(c.items, id)
		c.mu.Unlock()
		return domain.Graph{}, false
	}
	return e.graph, true
}

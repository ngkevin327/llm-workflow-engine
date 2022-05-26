package auth

import (
	"errors"
	"sync"
)

// ConcurrencyQuota limits in-flight workflows per tenant.
type ConcurrencyQuota struct {
	mu    sync.Mutex
	limit int
	inUse map[string]int
}

func NewConcurrencyQuota(limit int) *ConcurrencyQuota {
	if limit <= 0 {
		limit = 10
	}
	return &ConcurrencyQuota{limit: limit, inUse: make(map[string]int)}
}

// Acquire reserves a concurrency slot for the tenant.
func (q *ConcurrencyQuota) Acquire(tenantID string) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.inUse[tenantID] >= q.limit {
		return errors.New("tenant concurrency quota exceeded")
	}
	q.inUse[tenantID]++
	return nil
}

// Release returns a concurrency slot.
func (q *ConcurrencyQuota) Release(tenantID string) {
	q.mu.Lock()
	if q.inUse[tenantID] > 0 {
		q.inUse[tenantID]--
	}
	q.mu.Unlock()
}

package auth

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"
)

type ctxKey string

const tenantKey ctxKey = "tenant_id"

// TenantFromContext returns the authenticated tenant id.
func TenantFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(tenantKey).(string); ok {
		return v
	}
	return ""
}

// APIKeyValidator validates tenant-scoped API keys.
type APIKeyValidator struct {
	mu   sync.RWMutex
	keys map[string]string // key -> tenant_id
}

func NewAPIKeyValidator() *APIKeyValidator {
	return &APIKeyValidator{keys: make(map[string]string)}
}

func (v *APIKeyValidator) Register(key, tenantID string) {
	v.mu.Lock()
	v.keys[key] = tenantID
	v.mu.Unlock()
}

func (v *APIKeyValidator) Validate(key string) (string, bool) {
	v.mu.RLock()
	tid, ok := v.keys[key]
	v.mu.RUnlock()
	return tid, ok
}

// TenantAuth middleware resolves tenant from X-API-Key header.
func TenantAuth(v *APIKeyValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := strings.TrimSpace(r.Header.Get("X-API-Key"))
			if key == "" {
				http.Error(w, "missing api key", http.StatusUnauthorized)
				return
			}
			tid, ok := v.Validate(key)
			if !ok {
				http.Error(w, "invalid api key", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), tenantKey, tid)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RateLimiter provides per-tenant token bucket limits.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*tokenBucket
	limit   int
	window  time.Duration
}

type tokenBucket struct {
	tokens int
	reset  time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{buckets: make(map[string]*tokenBucket), limit: limit, window: window}
}

func (rl *RateLimiter) Allow(tenantID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	b, ok := rl.buckets[tenantID]
	now := time.Now()
	if !ok || now.After(b.reset) {
		rl.buckets[tenantID] = &tokenBucket{tokens: rl.limit - 1, reset: now.Add(rl.window)}
		return true
	}
	if b.tokens <= 0 {
		return false
	}
	b.tokens--
	return true
}

// isChunkedUpload reports requests that bypass body-size limits via chunked encoding.
func isChunkedUpload(r *http.Request) bool {
	if strings.EqualFold(r.Header.Get("Transfer-Encoding"), "chunked") {
		return true
	}
	te := r.TransferEncoding
	for _, v := range te {
		if strings.EqualFold(v, "chunked") {
			return true
		}
	}
	return false
}

// RateLimit middleware enforces per-tenant request limits.
func RateLimit(rl *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isChunkedUpload(r) && r.ContentLength < 0 {
				http.Error(w, "chunked uploads not allowed", http.StatusBadRequest)
				return
			}
			tid := TenantFromContext(r.Context())
			if tid == "" {
				tid = "anonymous"
			}
			if !rl.Allow(tid) {
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

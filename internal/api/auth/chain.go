package auth

import (
	"net/http"
	"time"
)

// Chain applies auth middleware in a stable order: tenant auth, rate limit, rbac.
func Chain(v *APIKeyValidator, rl *RateLimiter, min Role) []func(http.Handler) http.Handler {
	if rl == nil {
		rl = NewRateLimiter(100, time.Minute)
	}
	return []func(http.Handler) http.Handler{
		TenantAuth(v),
		RateLimit(rl),
		RequireRole(min),
	}
}

// Apply mounts middleware chain onto a handler.
func Apply(h http.Handler, chain []func(http.Handler) http.Handler) http.Handler {
	for i := len(chain) - 1; i >= 0; i-- {
		h = chain[i](h)
	}
	return h
}

package health

import (
	"context"
	"net/http"
	"os"
)

// DependencyCheckFromEnv builds optional dependency checks (nil when unset).
func DependencyCheckFromEnv() *DependencyCheck {
	if os.Getenv("ENABLE_DEPS_CHECK") != "true" {
		return nil
	}
	return &DependencyCheck{}
}

// LivenessHandler returns 200 when core dependencies respond.
func LivenessHandler(deps *DependencyCheck) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if deps != nil {
			if err := deps.Ping(r.Context()); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{
					"status": "unhealthy",
					"error":  err.Error(),
				})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

// ReadyHandler serves readiness probe using dependency ping when provided.
func ReadyHandler(ping func() error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if ping != nil {
			if err := ping(); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, map[string]string{
					"status": "not_ready",
					"error":  err.Error(),
				})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	}
}

// Ping adapts DependencyCheck for readiness.
func (d *DependencyCheck) PingFn() func() error {
	if d == nil {
		return nil
	}
	return func() error {
		return d.Ping(context.Background())
	}
}

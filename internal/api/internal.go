package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// MountInternalRoutes registers operator-only endpoints.
func MountInternalRoutes(r chi.Router) {
	r.Get("/internal/health/detail", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","component":"api"}`))
	})
	r.Get("/internal/metrics/queue", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"queues":[]}`))
	})
}

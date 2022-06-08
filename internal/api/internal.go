package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/orchestrator/workflow/internal/api/auth"
)

// MountInternalRoutes registers operator-only endpoints.
func MountInternalRoutes(r chi.Router) {
	admin := &AdminRunsHandler{}
	r.Get("/internal/health/detail", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","component":"api"}`))
	})
	r.Get("/internal/metrics/queue", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"queues":[]}`))
	})
	r.With(auth.RequireRole(auth.RoleAdmin)).Post("/internal/runs/{runID}/cancel", admin.ForceCancel)
}

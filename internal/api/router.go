package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	apimw "github.com/orchestrator/workflow/internal/api/middleware"
	"github.com/orchestrator/workflow/internal/logging"
)

// NewRouter builds the HTTP API with chi v5.0.8 middleware stack.
func NewRouter(log *logging.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(apimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	h := NewWorkflowHandler(log)
	r.Post("/v1/workflows", h.Submit)
	return r
}

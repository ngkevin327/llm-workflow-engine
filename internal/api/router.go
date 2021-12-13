package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/orchestrator/workflow/internal/api/middleware"
	"github.com/orchestrator/workflow/internal/logging"
)

func NewRouter(log *logging.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	h := NewWorkflowHandler(log)
	r.Post("/v1/workflows", h.Submit)
	return r
}

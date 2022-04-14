package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// MountPublicRoutes registers externally exposed workflow APIs.
func MountPublicRoutes(r chi.Router, h *WorkflowHandler) {
	r.Post("/v1/workflows", h.Submit)
	r.Get("/v1/workflows", h.List)
}

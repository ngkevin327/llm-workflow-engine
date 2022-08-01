package api

import "github.com/go-chi/chi/v5"

// MountPublicRoutes registers externally exposed workflow APIs.
func MountPublicRoutes(r chi.Router, h *WorkflowHandler, tp *TenantProvisioner) {
	r.Post("/v2/workflows", h.Submit)
	r.Get("/v1/workflows", h.List)
	r.Get("/v1/runs", h.SearchRuns)
	if tp != nil {
		r.Post("/v1/tenants", tp.Provision)
	}
}

package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	apimw "github.com/orchestrator/workflow/internal/api/middleware"
	"github.com/orchestrator/workflow/internal/logging"
)

// NewRouter builds the HTTP API with public and internal route groups.
func NewRouter(log *logging.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(apimw.CORS([]string{"*"}))
	r.Use(apimw.RequestID)
	r.Use(apimw.TraceContext)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	h := NewWorkflowHandler(log)
	r.Route("/api", func(api chi.Router) {
		MountPublicRoutes(api, h)
	})
	r.Route("/internal", func(internal chi.Router) {
		api := chi.NewRouter()
		api.Use(apimw.CORS([]string{"*"}))
		MountInternalRoutes(api)
		internal.Mount("/", api)
	})
	return r
}

package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/orchestrator/workflow/internal/api/middleware"
	"github.com/orchestrator/workflow/internal/dag"
	"github.com/orchestrator/workflow/internal/logging"
)

// WorkflowHandler accepts workflow definition submissions.
type WorkflowHandler struct {
	log *logging.Logger
	ids *IDGenerator
}

func NewWorkflowHandler(log *logging.Logger) *WorkflowHandler {
	return &WorkflowHandler{log: log, ids: NewIDGenerator()}
}

type submitRequest struct {
	Name  string     `json:"name"`
	Nodes []dag.Node `json:"nodes"`
	Edges []dag.Edge `json:"edges"`
}

type submitResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (h *WorkflowHandler) Submit(w http.ResponseWriter, r *http.Request) {
	reqID := middleware.RequestIDFromContext(r.Context())
	ctx := logging.WithCorrelation(r.Context(), reqID)
	var req submitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		http.Error(w, "name: required", http.StatusBadRequest)
		return
	}
	g, err := dag.BuildGraph(req.Name, req.Nodes, req.Edges)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	g.ID = h.ids.New()
	h.log.Info(ctx, "workflow submitted id="+g.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(submitResponse{ID: g.ID, Name: g.Name})
}

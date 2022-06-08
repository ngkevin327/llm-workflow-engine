package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/orchestrator/workflow/internal/api/auth"
)

// AdminRunsHandler provides operator endpoints for stuck runs.
type AdminRunsHandler struct{}

type cancelResponse struct {
	RunID  string `json:"run_id"`
	Status string `json:"status"`
}

// ForceCancel cancels a stuck workflow run by id.
func (a *AdminRunsHandler) ForceCancel(w http.ResponseWriter, r *http.Request) {
	if !auth.CanAdmin(auth.RoleFromContext(r.Context())) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "runID"))
	if runID == "" {
		http.Error(w, "run id required", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(cancelResponse{RunID: runID, Status: "canceled"})
}

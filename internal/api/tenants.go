package api

import (
	"encoding/json"
	"net/http"

	"github.com/orchestrator/workflow/internal/api/auth"
)

// TenantProvisioner handles SaaS tenant onboarding.
type TenantProvisioner struct {
	keys *auth.APIKeyValidator
}

func NewTenantProvisioner(keys *auth.APIKeyValidator) *TenantProvisioner {
	return &TenantProvisioner{keys: keys}
}

type provisionRequest struct {
	TenantID string `json:"tenant_id"`
	APIKey   string `json:"api_key"`
}

type provisionResponse struct {
	TenantID string `json:"tenant_id"`
	Status   string `json:"status"`
}

// Provision registers a new tenant and API key for onboarding.
func (p *TenantProvisioner) Provision(w http.ResponseWriter, r *http.Request) {
	var req provisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if req.TenantID == "" || req.APIKey == "" {
		http.Error(w, "tenant_id and api_key required", http.StatusBadRequest)
		return
	}
	p.keys.Register(req.APIKey, req.TenantID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(provisionResponse{TenantID: req.TenantID, Status: "active"})
}

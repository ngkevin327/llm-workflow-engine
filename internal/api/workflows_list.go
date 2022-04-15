package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// listResponse supports cursor pagination for workflow listings.
type listResponse struct {
	Items      []submitResponse `json:"items"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

// List returns workflows with cursor-based pagination.
func (h *WorkflowHandler) List(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	cursor := strings.TrimSpace(r.URL.Query().Get("cursor"))
	_ = cursor
	items := make([]submitResponse, 0, limit)
	// placeholder until persistence listing is wired
	next := ""
	if len(items) >= limit {
		next = "wf_cursor_" + strconv.Itoa(limit)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(listResponse{Items: items, NextCursor: next})
}

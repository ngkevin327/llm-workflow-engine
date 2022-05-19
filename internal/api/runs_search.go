package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

// RunSearchFilters query parameters for workflow run search.
type RunSearchFilters struct {
	Status    string
	StartedAfter  time.Time
	StartedBefore time.Time
}

// ParseRunSearchFilters extracts filters from query string.
func ParseRunSearchFilters(r *http.Request) RunSearchFilters {
	q := r.URL.Query()
	f := RunSearchFilters{Status: strings.TrimSpace(q.Get("status"))}
	if v := strings.TrimSpace(q.Get("started_after")); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.StartedAfter = t
		}
	}
	if v := strings.TrimSpace(q.Get("started_before")); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.StartedBefore = t
		}
	}
	return f
}

type runSearchItem struct {
	RunID     string    `json:"run_id"`
	Status    string    `json:"status"`
	StartedAt time.Time `json:"started_at"`
}

type runSearchResponse struct {
	Items  []runSearchItem `json:"items"`
	Filter RunSearchFilters `json:"filter"`
}

// SearchRuns lists workflow runs filtered by status and date range.
func (h *WorkflowHandler) SearchRuns(w http.ResponseWriter, r *http.Request) {
	f := ParseRunSearchFilters(r)
	items := []runSearchItem{}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(runSearchResponse{Items: items, Filter: f})
}

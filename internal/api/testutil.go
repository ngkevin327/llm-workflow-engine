package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/orchestrator/workflow/internal/dag"
	"github.com/orchestrator/workflow/internal/logging"
)

// TestRouter returns router wired for httptest.
func TestRouter(t *testing.T) http.Handler {
	t.Helper()
	return NewRouter(logging.New())
}

// POSTJSON issues a JSON POST against handler.
func POSTJSON(t *testing.T, h http.Handler, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// SampleWorkflowBody returns minimal valid submit payload.
func SampleWorkflowBody() map[string]interface{} {
	return map[string]interface{}{
		"name": "demo",
		"nodes": []dag.Node{
			{ID: "a", Name: "a", Type: dag.NodeTypeTool, Config: map[string]string{"url": "http://localhost"}},
		},
		"edges": []dag.Edge{},
	}
}

package mockllm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
)

// Start spins up a local mock LLM HTTP server for integration tests.
func Start() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{
			"content": "mock-response",
			"model":   r.URL.Query().Get("model"),
		})
	}))
}

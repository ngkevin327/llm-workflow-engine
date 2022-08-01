package load

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/orchestrator/workflow/internal/api"
	"github.com/orchestrator/workflow/internal/dag"
	"github.com/orchestrator/workflow/internal/logging"
)

// ConcurrentSubmits exercises parallel workflow submissions against the API router.
func ConcurrentSubmits(t *testing.T, n int) {
	t.Helper()
	h := api.NewRouter(logging.New())
	body, _ := json.Marshal(map[string]interface{}{
		"name": "load",
		"nodes": []dag.Node{
			{ID: "a", Name: "a", Type: dag.NodeTypeTool, Config: map[string]string{"url": "http://localhost"}},
		},
		"edges": []dag.Edge{},
	})
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/v2/workflows", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated {
				errs <- &submitError{code: rec.Code, body: rec.Body.String()}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}

type submitError struct {
	code int
	body string
}

func (e *submitError) Error() string {
	return http.StatusText(e.code) + ": " + e.body
}

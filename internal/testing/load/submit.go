package load

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/orchestrator/workflow/internal/api"
	"github.com/orchestrator/workflow/internal/logging"
)

// ConcurrentSubmits exercises parallel workflow submissions against the API router.
func ConcurrentSubmits(t *testing.T, n int) {
	t.Helper()
	h := api.NewRouter(logging.New())
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body := api.SampleWorkflowBody()
			b, err := json.Marshal(body)
			if err != nil {
				errs <- err
				return
			}
			req := httptest.NewRequest(http.MethodPost, "/api/v1/workflows", bytes.NewReader(b))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != http.StatusCreated && rec.Code != http.StatusBadRequest {
				errs <- statusErr(rec.Code)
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

type statusErr int

func (e statusErr) Error() string { return "unexpected status" }

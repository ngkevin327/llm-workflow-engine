package api

import (
	"net/http"
	"testing"
)

func TestSubmit_validWorkflow(t *testing.T) {
	r := TestRouter(t)
	rec := POSTJSON(t, r, "/api/v2/workflows", SampleWorkflowBody())
	if rec.Code != http.StatusCreated {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestSubmit_emptyName_rejected(t *testing.T) {
	r := TestRouter(t)
	body := SampleWorkflowBody()
	body["name"] = "   "
	rec := POSTJSON(t, r, "/api/v2/workflows", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", rec.Code)
	}
}

func TestSubmit_deprecatedV1Route_removed(t *testing.T) {
	r := TestRouter(t)
	rec := POSTJSON(t, r, "/api/v1/workflows", SampleWorkflowBody())
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 404 or 405 for deprecated v1 submit, got %d", rec.Code)
	}
}

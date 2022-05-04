package api

import (
	"net/http"
	"testing"

	"github.com/orchestrator/workflow/internal/api/auth"
)

func TestTenantIsolation_distinctKeys(t *testing.T) {
	v := auth.NewAPIKeyValidator()
	v.Register("key-a", "tenant-a")
	v.Register("key-b", "tenant-b")
	tidA, ok := v.Validate("key-a")
	if !ok || tidA != "tenant-a" {
		t.Fatalf("tenant-a validation failed")
	}
	tidB, ok := v.Validate("key-b")
	if !ok || tidB != "tenant-b" {
		t.Fatalf("tenant-b validation failed")
	}
	if tidA == tidB {
		t.Fatal("tenants must be isolated")
	}
	_, ok = v.Validate("key-a")
	if !ok {
		t.Fatal("expected key-a still valid")
	}
}

func TestTenantProvisioner_requiresFields(t *testing.T) {
	r := TestRouter(t)
	rec := POSTJSON(t, r, "/api/v1/tenants", map[string]string{"tenant_id": "t1"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 got %d", rec.Code)
	}
}

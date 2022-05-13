package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestChain_orderTenantBeforeRateLimit(t *testing.T) {
	v := NewAPIKeyValidator()
	v.Register("k1", "t1")
	rl := NewRateLimiter(1, time.Minute)
	h := Apply(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if TenantFromContext(r.Context()) != "t1" {
			http.Error(w, "no tenant", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	}), Chain(v, rl, RoleViewer))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-API-Key", "k1")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
}

package api

import (
	"encoding/json"
	"net/http"
)

// PublicError is returned to API clients without internal details.
type PublicError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WritePublicError writes a sanitized error response.
func WritePublicError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(PublicError{Code: code, Message: message})
}

// SanitizeError maps internal errors to public-safe messages.
func SanitizeError(err error) (int, PublicError) {
	if err == nil {
		return http.StatusOK, PublicError{}
	}
	msg := err.Error()
	// strip tenant identifiers from client-visible text
	for _, needle := range []string{"tenant_id=", "tenant:", "TenantID"} {
		if idx := indexOf(msg, needle); idx >= 0 {
			msg = "request failed"
			break
		}
	}
	return http.StatusBadRequest, PublicError{Code: "invalid_request", Message: msg}
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

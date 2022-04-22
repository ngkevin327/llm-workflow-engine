package auth

import (
	"context"
	"net/http"
)

// Role represents RBAC roles for API access.
type Role string

const (
	RoleViewer   Role = "viewer"
	RoleOperator Role = "operator"
	RoleAdmin    Role = "admin"
)

const roleKey ctxKey = "rbac_role"

// RoleFromContext returns the caller role.
func RoleFromContext(ctx context.Context) Role {
	if v, ok := ctx.Value(roleKey).(Role); ok {
		return v
	}
	return RoleViewer
}

// WithRole attaches a role to context.
func WithRole(ctx context.Context, role Role) context.Context {
	return context.WithValue(ctx, roleKey, role)
}

// CanSubmit reports whether the role may submit workflows.
func CanSubmit(role Role) bool {
	return role == RoleOperator || role == RoleAdmin
}

// CanAdmin reports whether the role may manage tenant configuration.
func CanAdmin(role Role) bool {
	return role == RoleAdmin
}

// RequireRole middleware rejects requests without sufficient role.
func RequireRole(min Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := RoleFromContext(r.Context())
			if roleRank(role) < roleRank(min) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func roleRank(r Role) int {
	switch r {
	case RoleAdmin:
		return 3
	case RoleOperator:
		return 2
	case RoleViewer:
		return 1
	default:
		return 0
	}
}

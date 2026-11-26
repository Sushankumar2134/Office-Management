package middleware

import (
	"net/http"
	"strings"
)

func MakeRBACMiddleware(roleName string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check role from JWT claims or header
		userRole := r.Header.Get("X-User-Role")
		if userRole == "" {
			http.Error(w, "User role not found", http.StatusUnauthorized)
			return
		}

		if !strings.EqualFold(userRole, roleName) {
			http.Error(w, "Forbidden: insufficient role", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	}
}

func MakeMultiRoleMiddleware(roleNames []string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check role from JWT claims or header
		userRole := r.Header.Get("X-User-Role")
		if userRole == "" {
			http.Error(w, "User role not found", http.StatusUnauthorized)
			return
		}

		hasRole := false
		for _, roleName := range roleNames {
			if strings.EqualFold(userRole, roleName) {
				hasRole = true
				break
			}
		}

		if !hasRole {
			http.Error(w, "Forbidden: insufficient role", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	}
}

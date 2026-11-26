package middleware

import (
	"database/sql"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"Officemanagement/backend/handlers"
	"Officemanagement/backend/repositories"
)

func MakeAuthMiddleware(db *sql.DB, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Remove client-supplied X-User-ID and X-User-Role headers before authentication
		r.Header.Del("X-User-ID")
		r.Header.Del("X-User-Role")

		// Get JWT from authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		// Parse "Bearer <token>"
		tokenString := authHeader
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			tokenString = authHeader[7:]
		}

		claims := &handlers.Claims{}
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			http.Error(w, "JWT secret not configured", http.StatusInternalServerError)
			return
		}

		tkn, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err != nil || !tkn.Valid {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Validate JWT issuer
		if claims.Issuer != "Office-management-system" {
			http.Error(w, "Invalid token issuer", http.StatusUnauthorized)
			return
		}

		// Validate JWT expiration
		if claims.ExpiresAt == nil || claims.ExpiresAt.Time.Before(time.Now()) {
			http.Error(w, "Token expired", http.StatusUnauthorized)
			return
		}

		// Fetch user from database to verify status
		user, err := repositories.GetByID(db, claims.Subject)
		if err != nil {
			http.Error(w, "User not found", http.StatusUnauthorized)
			return
		}

		// Check whether the user is active
		if !user.IsActive {
			http.Error(w, "Account is disabled", http.StatusUnauthorized)
			return
		}

		// Set user context for the handler
		r.Header.Set("X-User-Role", user.Role)
		r.Header.Set("X-User-ID", user.ID)

		next.ServeHTTP(w, r)
	}
}

package middleware

import (
	"context"
	"net/http"

	"github.com/pratikab/athena/backend/internal/auth"
)

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole, err := auth.GetUserRoleFromContext(r.Context())
			if err != nil {
				auth.WriteErrorResponse(w, http.StatusUnauthorized, "User role not found")
				return
			}

			// Check if user has required role
			hasRole := false
			for _, role := range roles {
				if userRole == role {
					hasRole = true
					break
				}
			}

			if !hasRole {
				auth.WriteErrorResponse(w, http.StatusForbidden, "Insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func RequireAdmin() func(http.Handler) http.Handler {
	return RequireRole("admin")
}

func RequireTeacher() func(http.Handler) http.Handler {
	return RequireRole("teacher", "admin")
}

func RequireStudent() func(http.Handler) http.Handler {
	return RequireRole("student", "teacher", "admin")
}

// Auth middleware for Paseto token authentication
func Auth(pasetoManager *auth.PasetoManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")

			tokenString, err := pasetoManager.ExtractTokenFromHeader(authHeader)
			if err != nil {
				auth.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid authorization header: "+err.Error())
				return
			}

			claims, err := pasetoManager.ValidateToken(tokenString)
			if err != nil {
				auth.WriteErrorResponse(w, http.StatusUnauthorized, "Invalid or expired token: "+err.Error())
				return
			}

			// Add complete claims object to context under "user" key
			ctx := context.WithValue(r.Context(), "user", claims)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

package middleware

import (
	"mambu-payments/internal/auth"
	"net/http"
)

// AuthMiddleware handles HTTP Basic Authentication
// Following Single Responsibility - only HTTP auth enforcement
type AuthMiddleware struct {
	authService auth.Service
}

// NewAuthMiddleware creates a new auth middleware
// Following Dependency Inversion - depends on auth.Service interface
func NewAuthMiddleware(authService auth.Service) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

// RequireAuth wraps an HTTP handler with authentication
func (m *AuthMiddleware) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract credentials from HTTP Basic Auth header
		username, password, ok := r.BasicAuth()
		if !ok {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		// Authenticate using the auth service
		if err := m.authService.Authenticate(username, password); err != nil {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Invalid credentials", http.StatusUnauthorized)
			return
		}

		// Call the next handler if authentication succeeds
		next(w, r)
	}
}

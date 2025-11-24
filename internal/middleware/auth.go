package middleware

import (
	"errors"
	"go-payment-bridge/internal/auth"
	"net/http"
)

var (
	ErrMissingCredentials = errors.New("authentication required")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// AuthMiddleware handles HTTP Basic Authentication using the provided auth service
// It's in charge of comparing the credentials for each incoming request.
type AuthMiddleware struct {
	authService *auth.BasicAuthService
}

func NewAuthMiddleware(authService *auth.BasicAuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

func (middleware *AuthMiddleware) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extracts credentials and validates them
		if err := middleware.authenticate(r); err != nil {
			// if failed, respond with 401 Unauthorized
			middleware.handleAuthError(w, err)
			return
		}

		next(w, r)
	}
}

func (middleware *AuthMiddleware) authenticate(r *http.Request) error {
	username, password, ok := r.BasicAuth()
	if !ok {
		return ErrMissingCredentials
	}

	if err := middleware.authService.Authenticate(username, password); err != nil {
		return ErrInvalidCredentials
	}

	return nil
}

// handleAuthError sends the appropriate HTTP error response
func (middleware *AuthMiddleware) handleAuthError(w http.ResponseWriter, err error) {
	w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)

	if errors.Is(err, ErrMissingCredentials) {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	http.Error(w, "Invalid credentials", http.StatusUnauthorized)
}

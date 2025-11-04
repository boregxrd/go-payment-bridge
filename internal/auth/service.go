package auth

import "errors"

var (
	// ErrInvalidCredentials is returned when credentials are invalid
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// Service defines the interface for authentication
// Following Single Responsibility Principle - only auth logic
type Service interface {
	// Authenticate verifies username and password
	Authenticate(username, password string) error
}

// basicAuthService implements HTTP Basic Authentication
type basicAuthService struct {
	validUsername string
	validPassword string
}

// NewBasicAuthService creates a new basic auth service
// Following Dependency Inversion - depends on interface, not concrete implementation
func NewBasicAuthService(username, password string) Service {
	return &basicAuthService{
		validUsername: username,
		validPassword: password,
	}
}

// Authenticate verifies credentials against configured values
func (s *basicAuthService) Authenticate(username, password string) error {
	if username != s.validUsername || password != s.validPassword {
		return ErrInvalidCredentials
	}
	return nil
}

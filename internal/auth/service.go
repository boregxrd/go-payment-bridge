package auth

import "errors"

var ErrInvalidCredentials = errors.New("invalid credentials")

// BasicAuthService holds valid credentials in memory for the lifetime of the API.
// Its only purpose is to store the valid username and password at startup,
// and compare them against incoming credentials on every authenticated request.
type BasicAuthService struct {
	username string
	password string
}

func NewBasicAuthService(username, password string) *BasicAuthService {
	return &BasicAuthService{
		username: username,
		password: password,
	}
}

// Authenticate verifies current credentials against configured values
func (s *BasicAuthService) Authenticate(username, password string) error {
	if username != s.username || password != s.password {
		return ErrInvalidCredentials
	}
	return nil
}

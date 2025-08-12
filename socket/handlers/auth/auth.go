package auth

import "context"

type unauthorizedError struct{}

func (unauthorizedError) Error() string { return "unauthorized" }

var ErrUnauthorized error = unauthorizedError{}

// ValidateToken performs a minimal token validation. Extend with real auth as needed.
func ValidateToken(ctx context.Context, token string) error {
	if token == "" {
		return ErrUnauthorized
	}
	return nil
}

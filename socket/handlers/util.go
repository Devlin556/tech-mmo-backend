package handlers

import (
	"github.com/google/uuid"
)

type unauthorizedError struct{}

func (unauthorizedError) Error() string { return "unauthorized" }

var ErrUnauthorized error = unauthorizedError{}

func pseudoID() string { return uuid.NewString() }

// Note: domain-specific utilities moved to internal/domain/...

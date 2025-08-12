package session

import "github.com/google/uuid"

func PseudoID() string { return uuid.NewString() }

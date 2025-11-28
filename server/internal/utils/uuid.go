// Package utils contains a grab bag of utility functions.
package utils

import "github.com/google/uuid"

// NewUUIDPtr creates a pointer to a randomly generated UUID.
func NewUUIDPtr() *uuid.UUID {
	uid := uuid.New()
	return &uid
}

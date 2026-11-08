package services

import (
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
)

// TokenClaims represents the identity carried inside a signed JWT.
type TokenClaims struct {
	UserID       uuid.UUID
	RoleName     enums.RoleName
	ResearcherID *uuid.UUID // Only present for Technicians
}

// ITokenService abstracts the creation and validation of signed JWT tokens.
type ITokenService interface {
	// Generate signs a JWT with the given claims and the configured expiration.
	Generate(claims TokenClaims) (string, error)
	// Parse validates a signed JWT and returns its claims (expired, malformed or
	// forged tokens result in an error).
	Parse(tokenString string) (*TokenClaims, error)
}

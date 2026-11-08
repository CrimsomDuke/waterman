package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	domservices "crimsomlabs.com/waterman/backend/internals/domain/services"
)

// JWT claim keys used by Waterman
const (
	claimsUserIDKey       = "user_id"
	claimsRoleKey         = "role"
	claimsResearcherIDKey = "researcher_id"
)

type tokenService struct {
	secret        []byte
	expirationSec int64
}

// NewTokenService creates the infrastructure implementation of the JWT
// contract defined in the domain services layer.
func NewTokenService(secret string, expirationSeconds int64) domservices.ITokenService {
	return &tokenService{
		secret:        []byte(secret),
		expirationSec: expirationSeconds,
	}
}

func (s *tokenService) Generate(claims domservices.TokenClaims) (string, error) {
	now := time.Now()
	mapClaims := jwt.MapClaims{
		"exp":           now.Add(time.Duration(s.expirationSec) * time.Second).Unix(),
		"iat":           now.Unix(),
		claimsUserIDKey: claims.UserID.String(),
		claimsRoleKey:   string(claims.RoleName),
	}

	if claims.ResearcherID != nil {
		mapClaims[claimsResearcherIDKey] = claims.ResearcherID.String()
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, mapClaims)
	return token.SignedString(s.secret)
}

func (s *tokenService) Parse(tokenString string) (*domservices.TokenClaims, error) {
	parsedToken, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected token signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		// Covers expired, malformed and forged tokens alike.
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	mapClaims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok || !parsedToken.Valid {
		return nil, errors.New("invalid token claims")
	}

	userIDStr, ok := mapClaims[claimsUserIDKey].(string)
	if !ok {
		return nil, errors.New("missing user_id claim")
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, errors.New("malformed user_id claim")
	}

	roleStr, _ := mapClaims[claimsRoleKey].(string)
	if roleStr == "" {
		return nil, errors.New("missing role claim")
	}

	parsed := &domservices.TokenClaims{
		UserID:   userID,
		RoleName: enums.RoleName(roleStr),
	}

	if researcherIDStr, ok := mapClaims[claimsResearcherIDKey].(string); ok && researcherIDStr != "" {
		researcherID, err := uuid.Parse(researcherIDStr)
		if err != nil {
			return nil, errors.New("malformed researcher_id claim")
		}
		parsed.ResearcherID = &researcherID
	}

	return parsed, nil
}

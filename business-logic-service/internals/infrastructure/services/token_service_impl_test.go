package services

import (
	"testing"

	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	domservices "crimsomlabs.com/waterman/backend/internals/domain/services"
)

func TestTokenServiceGenerateAndParseRoundtrip(t *testing.T) {
	service := NewTokenService("test-secret", 3600)

	researcherID := uuid.New()
	claims := domservices.TokenClaims{
		UserID:       uuid.New(),
		RoleName:     enums.RoleTechnician,
		ResearcherID: &researcherID,
	}

	token, err := service.Generate(claims)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	parsed, err := service.Parse(token)
	if err != nil {
		t.Fatalf("failed to parse generated token: %v", err)
	}
	if parsed.UserID != claims.UserID {
		t.Errorf("expected UserID %s, got %s", claims.UserID, parsed.UserID)
	}
	if parsed.RoleName != enums.RoleTechnician {
		t.Errorf("expected RoleName TECHNICIAN, got %s", parsed.RoleName)
	}
	if parsed.ResearcherID == nil || *parsed.ResearcherID != researcherID {
		t.Error("expected ResearcherID claim to survive the roundtrip")
	}

	// Admin tokens carry no researcher claim.
	adminToken, err := service.Generate(domservices.TokenClaims{UserID: claims.UserID, RoleName: enums.RoleAdmin})
	if err != nil {
		t.Fatalf("failed to generate admin token: %v", err)
	}
	adminParsed, err := service.Parse(adminToken)
	if err != nil {
		t.Fatalf("failed to parse admin token: %v", err)
	}
	if adminParsed.ResearcherID != nil {
		t.Error("expected no ResearcherID on admin tokens")
	}
}

func TestTokenServiceParseRejectsTamperedToken(t *testing.T) {
	service := NewTokenService("test-secret", 3600)
	foreignService := NewTokenService("another-secret", 3600)

	token, err := service.Generate(domservices.TokenClaims{UserID: uuid.New(), RoleName: enums.RoleAdmin})
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	if _, err := foreignService.Parse(token); err == nil {
		t.Error("expected a token signed with a different secret to be rejected")
	}
}

func TestTokenServiceParseRejectsGarbage(t *testing.T) {
	service := NewTokenService("test-secret", 3600)

	if _, err := service.Parse("not-a-jwt"); err == nil {
		t.Error("expected a malformed token to be rejected")
	}
	if _, err := service.Parse(""); err == nil {
		t.Error("expected an empty token to be rejected")
	}
}

func TestTokenServiceParseRejectsExpiredToken(t *testing.T) {
	// Negative expiration produces tokens already expired at issuance.
	service := NewTokenService("test-secret", -10)

	token, err := service.Generate(domservices.TokenClaims{UserID: uuid.New(), RoleName: enums.RoleAdmin})
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	if _, err := service.Parse(token); err == nil {
		t.Error("expected an expired token to be rejected")
	}
}

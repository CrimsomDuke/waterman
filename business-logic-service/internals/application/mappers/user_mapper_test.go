package mappers

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	authmodels "crimsomlabs.com/waterman/backend/internals/domain/models/auth"
)

func TestToUserResponseOmitsPasswordHash(t *testing.T) {
	user := &authmodels.User{
		ID:           uuid.New(),
		RoleID:       uuid.New(),
		Username:     "jtech",
		FirstName:    "Jose",
		LastName:     "Sampletaker",
		PasswordHash: "super-secret-bcrypt-hash",
		Role:         authmodels.Role{ID: uuid.New(), RoleName: enums.RoleTechnician},
	}

	response := ToUserResponse(user)
	if response.RoleName != string(enums.RoleTechnician) {
		t.Errorf("expected role name TECHNICIAN, got %s", response.RoleName)
	}
	if response.Username != "jtech" || response.FirstName != "Jose" {
		t.Errorf("unexpected mapping: %+v", response)
	}

	// The password hash must never leak into the transmission object.
	raw, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}
	if strings.Contains(string(raw), "super-secret-bcrypt-hash") {
		t.Errorf("password hash leaked into the JSON payload: %s", string(raw))
	}
}

package services

import (
	"strings"
	"testing"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
)

func TestValidateWaterBodyType(t *testing.T) {
	// The four documented categories must be accepted, including lowercase
	// and padded client input.
	for _, raw := range []string{"RIVER", "river", " STREAM ", "Lake", "WETLAND"} {
		validated, err := validateWaterBodyType(raw)
		if err != nil {
			t.Errorf("expected %q to be valid, got error: %v", raw, err)
			continue
		}
		switch validated {
		case enums.TypeRiver, enums.TypeStream, enums.TypeLake, enums.TypeWetland:
			// ok
		default:
			t.Errorf("unexpected validated type: %s", validated)
		}
	}

	_, err := validateWaterBodyType("OCEAN")
	if err == nil {
		t.Fatal("expected an invalid category to be rejected")
	}
	if !strings.Contains(err.Error(), "RIVER") {
		t.Errorf("expected the error to list the allowed values, got: %v", err)
	}
}

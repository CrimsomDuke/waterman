package enums

import "testing"

func TestDomainEnumConstants(t *testing.T) {
	// Role values are persisted in the roles table by the seeder and embedded
	// in JWT claims; changing them is a breaking change.
	if RoleAdmin != "ADMINISTRATOR" {
		t.Errorf("expected ADMINISTRATOR, got %s", RoleAdmin)
	}
	if RoleTechnician != "TECHNICIAN" {
		t.Errorf("expected TECHNICIAN, got %s", RoleTechnician)
	}

	// The API contract exposes these exact strings on Water Body payloads.
	if TypeRiver != "RIVER" || TypeStream != "STREAM" || TypeLake != "LAKE" || TypeWetland != "WETLAND" {
		t.Errorf("unexpected water body type values: %s %s %s %s", TypeRiver, TypeStream, TypeLake, TypeWetland)
	}
}

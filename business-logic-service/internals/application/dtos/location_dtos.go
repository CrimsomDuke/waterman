package dtos

import (
	"github.com/google/uuid"
)

// CreateDepartamentoRequest is the payload used by admins to create a Departamento.
type CreateDepartamentoRequest struct {
	Name string `json:"name"`
}

// DepartamentoResponse exposes a Departamento record.
type DepartamentoResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// CreateMunicipioRequest is the payload used by admins to create a Municipio.
type CreateMunicipioRequest struct {
	DepartamentoID uuid.UUID `json:"departamento_id"`
	Name           string    `json:"name"`
}

// MunicipioResponse exposes a Municipio record.
type MunicipioResponse struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	DepartamentoID uuid.UUID `json:"departamento_id"`
}

// CreateCommunityRequest is the payload used by admins to create a Community.
type CreateCommunityRequest struct {
	MunicipioID uuid.UUID `json:"municipio_id"`
	Name        string    `json:"name"`
}

// CommunityResponse exposes a Community record.
type CommunityResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	MunicipioID uuid.UUID `json:"municipio_id"`
}

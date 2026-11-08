package dtos

import (
	"github.com/google/uuid"
)

// CreateWaterBodyRequest is the payload used by admins to create a Water Body.
type CreateWaterBodyRequest struct {
	CommunityID uuid.UUID `json:"community_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"` // RIVER, STREAM, LAKE, WETLAND
	Long        float64   `json:"long"`
	Lat         float64   `json:"lat"`
	Width       *float64  `json:"width"`
	Height      *float64  `json:"height"`
}

// UpdateWaterBodyRequest supports partial updates: only provided fields change.
type UpdateWaterBodyRequest struct {
	Name        *string    `json:"name"`
	Type        *string    `json:"type"`
	Long        *float64   `json:"long"`
	Lat         *float64   `json:"lat"`
	CommunityID *uuid.UUID `json:"community_id"`
	Width       *float64   `json:"width"`
	Height      *float64   `json:"height"`
}

// WaterBodyResponse exposes a Water Body record.
type WaterBodyResponse struct {
	ID          uuid.UUID `json:"id"`
	CommunityID uuid.UUID `json:"community_id"`
	Name        string    `json:"name"`
	Type        string    `json:"type"`
	Long        float64   `json:"long"`
	Lat         float64   `json:"lat"`
	Width       *float64  `json:"width"`
	Height      *float64  `json:"height"`
}
